// Package link makes the direct WebRTC data channel between the two sides:
// docs/PROTOCOL.md section 5. There is no relay and never a TURN server.
package link

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/pion/ice/v4"
	"github.com/pion/logging"
	"github.com/pion/webrtc/v4"

	"github.com/azvyae/safecomms/internal/kex"
)

var (
	// ErrNoPath means both sides met but no direct connection worked.
	ErrNoPath = errors.New("no direct path to the other side")
	// ErrClosed means the link is gone.
	ErrClosed = errors.New("the link is closed")
	// ErrStopped means the caller gave up waiting.
	ErrStopped = errors.New("stopped")
)

// NetworkError means this computer lets us make no connection at all.
type NetworkError struct{ Err error }

func (e *NetworkError) Error() string {
	return "the network of this computer cannot be used: " + e.Err.Error()
}

func (e *NetworkError) Unwrap() error { return e.Err }

// OfferError means the description of the other side makes no sense to us.
type OfferError struct{ Err error }

func (e *OfferError) Error() string {
	return "the other side sent a connection offer this program does not understand: " + e.Err.Error()
}

func (e *OfferError) Unwrap() error { return e.Err }

// What Path returns.
const (
	PathDirect = "direct"
	PathNAT    = "direct, through NAT"
	PathNoNAT  = "direct, no NAT"
	PathSame   = "direct, same network"
)

const (
	channelName = "safecomms"
	laneName    = "safecomms-lane-"
	maxBuffered = 1 << 20
	gatherLimit = 5 * time.Second
	linkLimit   = 20 * time.Second
)

// Signaler carries sealed frames to the other side and back.
type Signaler interface {
	Send(ctx context.Context, frame []byte) error
	Recv(ctx context.Context) ([]byte, error)
}

// Options of Dial.
type Options struct {
	STUN     []string // host:port, may be empty
	Loopback bool     // tests: use only addresses of this computer
}

// Link is a reliable, ordered pipe of messages.
type Link struct {
	pc *webrtc.PeerConnection
	dc *webrtc.DataChannel

	sendMu sync.Mutex
	low    chan struct{}
	recv   chan []byte
	open   chan struct{}
	gone   chan struct{} // the other side or the network ended it
	closed chan struct{} // Close was called

	openOnce, goneOnce, closeOnce sync.Once
}

type signal struct {
	V    int    `json:"v"`
	Type string `json:"type"`
	SDP  string `json:"sdp"`
}

// Dial makes the link. role is ours, "a" offers and "b" answers.
func Dial(ctx context.Context, role string, sigKey []byte, rv Signaler, opts Options) (*Link, error) {
	ctx, cancel := context.WithTimeout(ctx, linkLimit)
	defer cancel()
	l, err := dial(ctx, role, sigKey, rv, opts)
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, ErrNoPath
	}
	return l, err
}

func dial(ctx context.Context, role string, sigKey []byte, rv Signaler, opts Options) (*Link, error) {
	other := "a"
	if role == "a" {
		other = "b"
	}
	send := func(d webrtc.SessionDescription) error {
		msg, err := json.Marshal(signal{1, d.Type.String(), d.SDP})
		if err != nil {
			return err
		}
		frame, err := kex.SealSignal(sigKey, role, msg)
		if err != nil {
			return err
		}
		return rv.Send(ctx, frame)
	}
	recv := func(want webrtc.SDPType) (string, error) {
		frame, err := rv.Recv(ctx)
		if err != nil {
			return "", err
		}
		msg, err := kex.OpenSignal(sigKey, other, frame)
		if err != nil {
			return "", err
		}
		var s signal
		if json.Unmarshal(msg, &s) != nil || s.V != 1 || s.Type != want.String() {
			return "", kex.ErrTamper
		}
		return s.SDP, nil
	}
	return connect(ctx, role, channelName, opts, send, recv)
}

// Lane makes one more link between two sides that already have one, section 9.
// send gives our SDP to the other side and recv returns theirs.
func Lane(ctx context.Context, role string, n byte, opts Options, send func(sdp string) error, recv func(context.Context) (string, error)) (*Link, error) {
	return connect(ctx, role, fmt.Sprintf("%s%d", laneName, n), opts,
		func(d webrtc.SessionDescription) error { return send(d.SDP) },
		func(webrtc.SDPType) (string, error) { return recv(ctx) })
}

// connect makes a peer connection with one data channel and waits until it is
// open. The two callbacks carry our description out and the other one in.
func connect(ctx context.Context, role, label string, opts Options, send func(webrtc.SessionDescription) error, recv func(webrtc.SDPType) (string, error)) (_ *Link, err error) {
	l := &Link{
		low:    make(chan struct{}, 1),
		recv:   make(chan []byte, 64),
		open:   make(chan struct{}),
		gone:   make(chan struct{}),
		closed: make(chan struct{}),
	}
	if l.pc, err = peerConnection(opts); err != nil {
		return nil, &NetworkError{err}
	}
	defer func() {
		if err != nil {
			l.Close()
		}
	}()
	l.pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		if s == webrtc.PeerConnectionStateFailed {
			l.lost()
		}
	})

	if role == "a" {
		dc, err := l.pc.CreateDataChannel(label, nil)
		if err != nil {
			return nil, err
		}
		l.use(dc)
		offer, err := l.pc.CreateOffer(nil)
		if err != nil {
			return nil, err
		}
		if err := l.sendLocal(ctx, offer, send); err != nil {
			return nil, err
		}
		if err := l.takeRemote(webrtc.SDPTypeAnswer, recv); err != nil {
			return nil, err
		}
	} else {
		var once sync.Once
		l.pc.OnDataChannel(func(dc *webrtc.DataChannel) {
			if dc.Label() == label {
				once.Do(func() { l.use(dc) })
			}
		})
		if err := l.takeRemote(webrtc.SDPTypeOffer, recv); err != nil {
			return nil, err
		}
		answer, err := l.pc.CreateAnswer(nil)
		if err != nil {
			return nil, err
		}
		if err := l.sendLocal(ctx, answer, send); err != nil {
			return nil, err
		}
	}

	// From here the rendezvous is not needed: the other side may leave it first.
	select {
	case <-l.open:
		return l, nil
	case <-l.gone:
		return nil, ErrNoPath
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func peerConnection(opts Options) (*webrtc.PeerConnection, error) {
	se := webrtc.SettingEngine{}
	se.LoggerFactory = &logging.DefaultLoggerFactory{Writer: io.Discard, DefaultLogLevel: logging.LogLevelDisabled}
	se.SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
	se.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4, webrtc.NetworkTypeUDP6})
	// A short break heals by itself. The session gives up after 45 seconds.
	se.SetICETimeouts(15*time.Second, 45*time.Second, 2*time.Second)
	if opts.Loopback {
		se.SetIncludeLoopbackCandidate(true)
		se.SetIPFilter(net.IP.IsLoopback)
	}
	cfg := webrtc.Configuration{}
	for _, s := range opts.STUN {
		cfg.ICEServers = append(cfg.ICEServers, webrtc.ICEServer{URLs: []string{"stun:" + s}})
	}
	return webrtc.NewAPI(webrtc.WithSettingEngine(se)).NewPeerConnection(cfg)
}

func (l *Link) use(dc *webrtc.DataChannel) {
	l.dc = dc
	dc.SetBufferedAmountLowThreshold(maxBuffered / 2)
	dc.OnBufferedAmountLow(func() {
		select {
		case l.low <- struct{}{}:
		default:
		}
	})
	dc.OnMessage(func(m webrtc.DataChannelMessage) {
		// Waiting here fills the receive window, which slows the sender down.
		select {
		case l.recv <- m.Data:
		case <-l.closed:
		}
	})
	dc.OnClose(l.lost)
	dc.OnOpen(func() { l.openOnce.Do(func() { close(l.open) }) })
}

func (l *Link) lost() { l.goneOnce.Do(func() { close(l.gone) }) }

// sendLocal sets the local description, gathers candidates and sends it.
func (l *Link) sendLocal(ctx context.Context, d webrtc.SessionDescription, send func(webrtc.SessionDescription) error) error {
	gathered := webrtc.GatheringCompletePromise(l.pc)
	if err := l.pc.SetLocalDescription(d); err != nil {
		return err
	}
	select {
	case <-gathered:
	case <-time.After(gatherLimit): // take what there is
	case <-ctx.Done():
		return ctx.Err()
	}
	return send(*l.pc.LocalDescription())
}

func (l *Link) takeRemote(want webrtc.SDPType, recv func(webrtc.SDPType) (string, error)) error {
	sdp, err := recv(want)
	if err != nil {
		return err
	}
	if err := l.pc.SetRemoteDescription(webrtc.SessionDescription{Type: want, SDP: sdp}); err != nil {
		return &OfferError{err}
	}
	return nil
}

// Send queues one message. It blocks while 1 MiB is waiting to leave.
func (l *Link) Send(msg []byte) error {
	l.sendMu.Lock()
	defer l.sendMu.Unlock()
	if err := l.Room(len(msg), nil); err != nil {
		return err
	}
	if err := l.dc.Send(msg); err != nil {
		return ErrClosed
	}
	return nil
}

// Room waits until size more bytes fit under 1 MiB, or until stop closes. Who
// may stop between two records must ask before sealing: a sealed record that
// is not sent breaks the counter.
func (l *Link) Room(size int, stop <-chan struct{}) error {
	return l.waitBuffer(maxBuffered-uint64(size), stop)
}

// Drain waits until the other side has everything, or until stop closes.
func (l *Link) Drain(stop <-chan struct{}) error { return l.waitBuffer(0, stop) }

func (l *Link) waitBuffer(most uint64, stop <-chan struct{}) error {
	pause := 250 * time.Millisecond // a missed wake-up cannot hang us
	if most < maxBuffered/2 {
		pause = 5 * time.Millisecond // the wake-up comes at half
	}
	for {
		select {
		case <-stop:
			return ErrStopped
		default:
		}
		if l.dc.BufferedAmount() <= most {
			return nil
		}
		select {
		case <-l.low:
		case <-time.After(pause):
		case <-stop:
			return ErrStopped
		case <-l.gone:
			return ErrClosed
		case <-l.closed:
			return ErrClosed
		}
	}
}

// Flush waits until the other side has everything, at most for limit.
func (l *Link) Flush(limit time.Duration) {
	end := time.Now().Add(limit)
	for l.dc.BufferedAmount() > 0 && time.Now().Before(end) {
		select {
		case <-l.gone:
			return
		case <-l.closed:
			return
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// Recv returns the next message. Messages that came before the end still arrive.
func (l *Link) Recv() ([]byte, error) {
	select {
	case m := <-l.recv:
		return m, nil
	default:
	}
	select {
	case m := <-l.recv:
		return m, nil
	case <-l.closed:
		return nil, ErrClosed
	case <-l.gone:
		select {
		case m := <-l.recv:
			return m, nil
		default:
			return nil, ErrClosed
		}
	}
}

// Close ends the link at once.
func (l *Link) Close() {
	l.closeOnce.Do(func() {
		close(l.closed)
		l.pc.Close()
	})
}

// Path says how the two sides are connected, as one of the Path constants.
func (l *Link) Path() string {
	pair, err := l.pc.SCTP().Transport().ICETransport().GetSelectedCandidatePair()
	if err != nil || pair == nil || pair.Local == nil || pair.Remote == nil {
		return PathDirect
	}
	if pair.Local.Typ != webrtc.ICECandidateTypeHost || pair.Remote.Typ != webrtc.ICECandidateTypeHost {
		return PathNAT
	}
	if ip, err := netip.ParseAddr(pair.Remote.Address); err == nil && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
		// Two computers with public addresses, most often IPv6: not one network.
		return PathNoNAT
	}
	return PathSame
}
