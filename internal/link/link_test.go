package link

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/azvyae/safecomms/internal/kex"
)

type pipe struct {
	in  <-chan []byte
	out chan<- []byte
}

func (p pipe) Send(_ context.Context, f []byte) error { p.out <- f; return nil }
func (p pipe) Recv(ctx context.Context) ([]byte, error) {
	select {
	case f := <-p.in:
		return f, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func pipes() (a, b pipe) {
	x, y := make(chan []byte, 4), make(chan []byte, 4)
	return pipe{x, y}, pipe{y, x}
}

func pair(t *testing.T) (a, b *Link) {
	t.Helper()
	key := make([]byte, 32)
	pa, pb := pipes()
	done := make(chan error, 1)
	go func() {
		var err error
		b, err = Dial(t.Context(), "b", key, pb, Options{Loopback: true})
		done <- err
	}()
	a, err := Dial(t.Context(), "a", key, pa, Options{Loopback: true})
	if e := <-done; err != nil || e != nil {
		t.Fatal(err, e)
	}
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	return a, b
}

func TestLink(t *testing.T) {
	a, b := pair(t)
	if a.Path() != "direct, same network" || b.Path() != "direct, same network" {
		t.Errorf("paths %q and %q", a.Path(), b.Path())
	}
	// More than the buffer limit, read slowly at first: Send must wait, not fail.
	const n = 400
	go func() {
		for i := range n {
			if a.Send(bytes.Repeat([]byte{byte(i)}, 16409)) != nil {
				return
			}
			if got := a.dc.BufferedAmount(); got > maxBuffered {
				t.Errorf("%d bytes are waiting", got)
			}
		}
	}()
	time.Sleep(200 * time.Millisecond)
	for i := range n {
		m, err := b.Recv()
		if err != nil || len(m) != 16409 || m[0] != byte(i) {
			t.Fatalf("message %d: %d bytes, %v", i, len(m), err)
		}
	}
	// What was sent before the end still arrives.
	b.Send([]byte("last"))
	b.Flush(time.Second)
	b.Close()
	if m, err := a.Recv(); err != nil || string(m) != "last" {
		t.Fatalf("%q %v", m, err)
	}
	start := time.Now()
	if _, err := a.Recv(); !errors.Is(err, ErrClosed) {
		t.Error(err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Error("the end was noticed only after", d)
	}
	if a.Send([]byte("x")) == nil && a.Send([]byte("x")) == nil {
		time.Sleep(time.Second)
		if a.Send([]byte("x")) == nil {
			t.Error("a dead link still sends")
		}
	}
}

func TestWrongKey(t *testing.T) {
	pa, pb := pipes()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go Dial(ctx, "a", make([]byte, 32), pa, Options{Loopback: true})
	_, err := Dial(ctx, "b", bytes.Repeat([]byte{1}, 32), pb, Options{Loopback: true})
	if !errors.Is(err, kex.ErrTamper) {
		t.Error(err)
	}
}

func TestHostileSignals(t *testing.T) {
	key := make([]byte, 32)
	for _, plain := range []string{"", "{", `{"v":2,"type":"offer","sdp":""}`, `{"v":1,"type":"answer","sdp":""}`, `{"v":1,"type":"offer","sdp":"nonsense"}`, `{"v":1,"type":"offer","sdp":""}`} {
		pa, pb := pipes()
		f, _ := kex.SealSignal(key, "a", []byte(plain))
		pa.out <- f
		if l, err := Dial(t.Context(), "b", key, pb, Options{Loopback: true}); err == nil {
			l.Close()
			t.Errorf("%q was accepted", plain)
		}
	}
}

func TestNoAnswer(t *testing.T) {
	pa, _ := pipes()
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	if _, err := Dial(ctx, "a", make([]byte, 32), pa, Options{Loopback: true}); !errors.Is(err, ErrNoPath) {
		t.Error(err)
	}
}

func TestLane(t *testing.T) {
	offers, answers := make(chan string, 1), make(chan string, 1)
	from := func(c chan string) func(context.Context) (string, error) {
		return func(ctx context.Context) (string, error) {
			select {
			case s := <-c:
				return s, nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
	}
	to := func(c chan string) func(string) error { return func(s string) error { c <- s; return nil } }
	type result struct {
		l   *Link
		err error
	}
	done := make(chan result, 1)
	go func() {
		l, err := Lane(t.Context(), "b", 3, Options{Loopback: true}, to(answers), from(offers))
		done <- result{l, err}
	}()
	a, err := Lane(t.Context(), "a", 3, Options{Loopback: true}, to(offers), from(answers))
	b := <-done
	if err != nil || b.err != nil {
		t.Fatal(err, b.err)
	}
	defer a.Close()
	defer b.l.Close()
	if a.dc.Label() != "safecomms-lane-3" || b.l.dc.Label() != "safecomms-lane-3" {
		t.Error(a.dc.Label(), b.l.dc.Label())
	}

	// The other side does not read, so the buffer fills. Waiting for room ends at once on stop.
	stop := make(chan struct{})
	full := make(chan error, 1)
	go func() {
		for {
			if err := a.Room(17000, stop); err != nil {
				full <- err
				return
			}
			a.Send(make([]byte, 17000))
		}
	}()
	time.Sleep(500 * time.Millisecond)
	close(stop)
	select {
	case err := <-full:
		if !errors.Is(err, ErrStopped) {
			t.Error(err)
		}
	case <-time.After(time.Second):
		t.Fatal("still waiting after stop")
	}
	go func() {
		for {
			if _, err := b.l.Recv(); err != nil {
				return
			}
		}
	}()
	if err := a.Drain(nil); err != nil || a.dc.BufferedAmount() != 0 {
		t.Error(err, a.dc.BufferedAmount())
	}

	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	if _, err := Lane(ctx, "a", 1, Options{Loopback: true}, to(offers), from(answers)); !errors.Is(err, context.DeadlineExceeded) {
		t.Error("a lane without an answer:", err)
	}
}
