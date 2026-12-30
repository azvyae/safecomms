// Package session runs one conversation: meeting, handshake, then text, files,
// burn and keepalive over the direct link. docs/PROTOCOL.md section 7.
package session

import (
	"context"
	"errors"
	"time"

	"github.com/azvyae/safecomms/internal/kex"
	"github.com/azvyae/safecomms/internal/link"
	"github.com/azvyae/safecomms/internal/rendezvous"
	"github.com/azvyae/safecomms/internal/words"
)

// Stage is a step on the way to an open session.
type Stage int

// The stages, in order.
const (
	Deriving Stage = iota
	Contacting
	Waiting
	Paired
	Connecting
	Handshake
	Opened
)

// Options of Open.
type Options struct {
	Server string   // https://...
	STUN   []string // host:port
	// OnStage hears about progress. left is the seconds left in Waiting.
	OnStage func(stage Stage, left int)
	// Lanes is how many extra connections may carry files, 0 to MaxLanes.
	Lanes int

	Loopback   bool            // tests: no network but 127.0.0.1
	changeKeys func(*kex.Keys) // tests: a side with other keys on the same channel
	silence    time.Duration   // PING after this, 15 s
	dead       time.Duration   // give up after this, 45 s
}

func (o Options) link() link.Options { return link.Options{STUN: o.STUN, Loopback: o.Loopback} }

const connectLimit = 20 * time.Second

var errStopped = errors.New("the other side stopped the handshake, its words may differ or someone is interfering")

// Open meets the other side and returns an open session. phrase may have any
// spacing and case. ctx ends the attempt, not the session.
func Open(ctx context.Context, phrase string, opts Options) (*Session, error) {
	stage := func(s Stage, left int) {
		if opts.OnStage != nil {
			opts.OnStage(s, left)
		}
	}
	phrase, err := words.Normalize(phrase)
	if err != nil {
		return nil, err
	}
	stage(Deriving, 0)
	keys := kex.Derive(phrase)
	defer keys.Wipe()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	stage(Contacting, 0)
	day, err := rendezvous.Day(ctx, opts.Server)
	if err != nil {
		return nil, err
	}
	channel := kex.Channel(keys.RV[:], day)
	if opts.changeKeys != nil {
		opts.changeKeys(keys)
	}
	rv, err := rendezvous.Join(ctx, opts.Server, channel)
	if err != nil {
		return nil, err
	}
	defer rv.Close()
	role, err := meet(ctx, rv, stage)
	if err != nil {
		return nil, err
	}

	stage(Paired, 0)
	cctx, cancel := context.WithTimeout(ctx, connectLimit)
	defer cancel()
	stage(Connecting, 0)
	l, err := link.Dial(cctx, role, keys.Sig[:], rv, opts.link())
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}

	stage(Handshake, 0)
	stop := context.AfterFunc(cctx, l.Close)
	ks, err := shake(l, role, keys.PSK[:], channel)
	if !stop() {
		err = link.ErrNoPath
		if ctx.Err() != nil {
			err = ctx.Err()
		}
	}
	if err != nil {
		l.Close()
		if ks != nil {
			ks.Wipe()
		}
		return nil, err
	}
	s := start(l, ks, role, opts)
	stage(Opened, 0)
	return s, nil
}

// meet waits for the other side and returns our role.
func meet(ctx context.Context, rv *rendezvous.Conn, stage func(Stage, int)) (string, error) {
	limit := time.Now().Add(15 * time.Second) // for the first answer
	waiting := false
	for {
		step := time.Until(limit)
		if waiting {
			left := int((time.Until(limit) + time.Second - 1) / time.Second)
			stage(Waiting, max(0, left))
			// The server decides when the time is over. This is only for a silent one.
			step = time.Second
			if left < -5 {
				return "", rendezvous.ErrTimeout
			}
		}
		sctx, cancel := context.WithTimeout(ctx, step)
		e, err := rv.Next(sctx)
		cancel()
		switch {
		case ctx.Err() != nil:
			return "", ctx.Err()
		case errors.Is(err, context.DeadlineExceeded):
			if !waiting {
				return "", rendezvous.ErrServer
			}
		case err != nil:
			return "", err
		case e.Type == "wait":
			waiting = true
			limit = time.Now().Add(time.Duration(min(max(e.TTL, 1), 300)) * time.Second)
		case e.Type == "paired" && (e.Role == "a" || e.Role == "b"):
			return e.Role, nil
		default:
			return "", rendezvous.ErrProtocol
		}
	}
}

// shake is the handshake of section 6 over the link.
func shake(l *link.Link, role string, psk []byte, channel string) (*kex.Session, error) {
	recv := func() ([]byte, error) {
		m, err := l.Recv()
		if err != nil {
			return nil, errStopped
		}
		return m, nil
	}
	if role == "a" {
		i, err := kex.NewInitiator(psk, channel)
		if err != nil {
			return nil, err
		}
		defer i.Wipe()
		if err := l.Send(i.Hello()); err != nil {
			return nil, errStopped
		}
		hello, err := recv()
		if err != nil {
			return nil, err
		}
		confirm, err := i.HandleHello(hello)
		if err != nil {
			return nil, err
		}
		if err := l.Send(confirm); err != nil {
			return nil, errStopped
		}
		if confirm, err = recv(); err != nil {
			return nil, err
		}
		return i.HandleConfirm(confirm)
	}
	r := kex.NewResponder(psk, channel)
	defer r.Wipe()
	hello, err := recv()
	if err != nil {
		return nil, err
	}
	reply, err := r.HandleHello(hello)
	if err != nil {
		return nil, err
	}
	if err := l.Send(reply); err != nil {
		return nil, errStopped
	}
	confirm, err := recv()
	if err != nil {
		return nil, err
	}
	reply, s, err := r.HandleConfirm(confirm)
	if err != nil {
		return nil, err
	}
	if err := l.Send(reply); err != nil {
		return s, errStopped
	}
	return s, nil
}

// Hint is one line of advice for an error of Open, or "".
func Hint(err error) string {
	switch {
	case errors.Is(err, rendezvous.ErrTimeout):
		return "Both must press Enter within the same 30 seconds, with exactly the same 16 words."
	case errors.Is(err, rendezvous.ErrLeft):
		return "Agree on a moment and let both sides try again. Check that the words are the same."
	case errors.Is(err, link.ErrNoPath), errors.Is(err, rendezvous.ErrDone):
		return "One network blocks direct links. Try another network or a phone hotspot, or turn off the VPN."
	case errors.Is(err, kex.ErrTamper), errors.Is(err, errStopped):
		return "Compare the 16 words. If they are the same, make new words and share them another way."
	case errors.Is(err, rendezvous.ErrFull):
		return "If that was not you two, someone else knows the words. Make new ones."
	case errors.Is(err, rendezvous.ErrServer):
		return "Check the internet connection, then run: safecomms doctor"
	case errors.Is(err, rendezvous.ErrProtocol):
		return "Install the newest version on both sides."
	}
	return ""
}
