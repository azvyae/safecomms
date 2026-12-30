// Package rendezvous is the client of the server that introduces the two
// sides: docs/PROTOCOL.md section 4.
package rendezvous

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// The ways a meeting can end, as sentences for the person.
var (
	ErrTimeout  = errors.New("the other side did not come in time")
	ErrFull     = errors.New("two people are already on this channel")
	ErrLeft     = errors.New("the other side left before the link was made")
	ErrDone     = errors.New("the rendezvous closed the channel because connecting took too long")
	ErrProtocol = errors.New("the rendezvous refused what was sent, the two programs may have different versions")
	ErrServer   = errors.New("the rendezvous server cannot be reached")
)

// What is wrong with the server: ServerError.Why, besides errors of the network.
var (
	ErrBroke   = errors.New("the connection to it broke")
	ErrStrange = errors.New("something else answered at this address")
)

// ErrBigFrame is an offer or answer over the limit of the server.
var ErrBigFrame = errors.New("the connection offer is too big to send")

// ServerError is ErrServer with the reason.
type ServerError struct{ Why error }

func (e *ServerError) Error() string { return ErrServer.Error() + ": " + e.Why.Error() }

// Unwrap gives only ErrServer: a time limit in Why is not one of the caller.
func (e *ServerError) Unwrap() error { return ErrServer }

// StatusError is an HTTP answer that is not 200.
type StatusError struct{ Status string }

func (e *StatusError) Error() string { return "it answered " + e.Status }

// AddressError is a server address that cannot be used.
type AddressError struct{ Address string }

func (e *AddressError) Error() string {
	return fmt.Sprintf("the server address %q must start with https:// or http://", e.Address)
}

var closeErrors = map[websocket.StatusCode]error{
	4408: ErrTimeout, 4409: ErrFull, 4410: ErrLeft, 4000: ErrDone, 4400: ErrProtocol,
}

const maxFrame = 65536

var dayForm = regexp.MustCompile(`^\d{4}-\d\d-\d\d$`)

// Day asks the server for its UTC date.
func Day(ctx context.Context, base string) (string, error) {
	u, err := address(base, "/api/time")
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", &ServerError{err}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", unreachable(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", &ServerError{&StatusError{res.Status}}
	}
	var body struct {
		Day string `json:"day"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&body); err != nil || !dayForm.MatchString(body.Day) {
		return "", &ServerError{ErrStrange}
	}
	return body.Day, nil
}

// unreachable gives the reason without the address, which holds the channel name.
func unreachable(err error) error {
	var u *url.Error
	if errors.As(err, &u) {
		err = u.Err
	}
	return &ServerError{err}
}

func address(base, path string) (string, error) {
	u, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", &AddressError{base}
	}
	return u.String() + path, nil
}

// Event is one thing the server or the other side said.
type Event struct {
	Type  string // "wait", "paired" or "frame"
	Role  string // with "wait" and "paired"
	TTL   int    // seconds, with "wait"
	Frame []byte // with "frame"
}

// Conn is a place in a channel.
type Conn struct {
	ws     *websocket.Conn
	events chan Event
	gone   chan struct{}
	err    error // valid once gone is closed
	once   sync.Once
	cancel context.CancelFunc
}

// Join opens the channel. Read what happens with Next.
func Join(ctx context.Context, base, channel string) (*Conn, error) {
	u, err := address(base, "/api/channel/"+channel)
	if err != nil {
		return nil, err
	}
	dctx, done := context.WithTimeout(ctx, 15*time.Second)
	defer done()
	// The scheme is http or https here, so this makes ws or wss.
	ws, _, err := websocket.Dial(dctx, "ws"+strings.TrimPrefix(u, "http"), nil)
	if err != nil {
		return nil, unreachable(err)
	}
	ws.SetReadLimit(maxFrame)
	rctx, cancel := context.WithCancel(context.Background())
	c := &Conn{ws: ws, events: make(chan Event, 32), gone: make(chan struct{}), cancel: cancel}
	go c.read(rctx)
	return c, nil
}

func (c *Conn) read(ctx context.Context) {
	defer close(c.gone)
	for {
		typ, data, err := c.ws.Read(ctx)
		if err != nil {
			c.err = closeErrors[websocket.CloseStatus(err)]
			if c.err == nil {
				c.err = &ServerError{ErrBroke}
			}
			return
		}
		e := Event{Type: "frame", Frame: data}
		if typ == websocket.MessageText {
			var m struct {
				T, Role string
				TTL     int
			}
			if json.Unmarshal(data, &m) != nil {
				continue
			}
			switch m.T {
			case "wait", "paired":
				e = Event{Type: m.T, Role: m.Role, TTL: m.TTL}
			case "timeout":
				c.err = ErrTimeout
			case "full":
				c.err = ErrFull
			case "left":
				c.err = ErrLeft
			case "done":
				c.err = ErrDone
			default:
				continue
			}
			if c.err != nil {
				return
			}
		}
		select {
		case c.events <- e:
		case <-ctx.Done():
			c.err = ctx.Err()
			return
		}
	}
}

// Next waits for the next event. After an end it returns the reason, every time.
func (c *Conn) Next(ctx context.Context) (Event, error) {
	select {
	case e := <-c.events:
		return e, nil
	default:
	}
	select {
	case e := <-c.events:
		return e, nil
	case <-ctx.Done():
		return Event{}, ctx.Err()
	case <-c.gone:
		select {
		case e := <-c.events:
			return e, nil
		default:
			return Event{}, c.err
		}
	}
}

// Recv waits for the next frame of the other side.
func (c *Conn) Recv(ctx context.Context) ([]byte, error) {
	for {
		e, err := c.Next(ctx)
		if err != nil {
			return nil, err
		}
		if e.Type == "frame" {
			return e.Frame, nil
		}
	}
}

// Send passes one frame to the other side.
func (c *Conn) Send(ctx context.Context, frame []byte) error {
	if len(frame) > maxFrame {
		return ErrBigFrame
	}
	if err := c.ws.Write(ctx, websocket.MessageBinary, frame); err != nil {
		select {
		case <-c.gone:
			return c.err
		default:
			return &ServerError{ErrBroke}
		}
	}
	return nil
}

// Close leaves the channel (code 1000). It does not wait for the server.
func (c *Conn) Close() {
	c.once.Do(func() {
		go func() {
			c.ws.Close(websocket.StatusNormalClosure, "")
			c.cancel()
		}()
	})
}
