package rendezvous

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/azvyae/safecomms/internal/sigtest"
)

var id = strings.Repeat("ab", 32)

func server(t *testing.T, s *sigtest.Server) string {
	h := httptest.NewServer(s)
	t.Cleanup(h.Close)
	return h.URL
}

func join(t *testing.T, base string) *Conn {
	t.Helper()
	c, err := Join(t.Context(), base, id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c
}

func want(t *testing.T, c *Conn, typ, role string) Event {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	e, err := c.Next(ctx)
	if err != nil || e.Type != typ || e.Role != role {
		t.Fatalf("got %+v %v, want %s %s", e, err, typ, role)
	}
	return e
}

func wantErr(t *testing.T, c *Conn, target error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if _, err := c.Next(ctx); !errors.Is(err, target) {
		t.Fatalf("got %v, want %v", err, target)
	}
}

func TestDay(t *testing.T) {
	base := server(t, &sigtest.Server{Day: "2026-12-30"})
	if d, err := Day(t.Context(), base+"/"); err != nil || d != "2026-12-30" {
		t.Error(d, err)
	}
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("<html>login</html>")) }))
	defer other.Close()
	if _, err := Day(t.Context(), other.URL); !errors.Is(err, ErrServer) {
		t.Error(err)
	}
	if _, err := Day(t.Context(), "safecomms.azvya.dev"); err == nil {
		t.Error("an address without a scheme was accepted")
	}
}

func TestUnreachable(t *testing.T) {
	h := httptest.NewServer(&sigtest.Server{})
	h.Close()
	_, err := Join(t.Context(), h.URL, id)
	if !errors.Is(err, ErrServer) || strings.Contains(err.Error(), id) {
		t.Error(err)
	}
}

func TestPairAndForward(t *testing.T) {
	base := server(t, &sigtest.Server{})
	a := join(t, base)
	if e := want(t, a, "wait", "a"); e.TTL != 30 {
		t.Error("ttl", e.TTL)
	}
	b := join(t, base)
	want(t, a, "paired", "a")
	want(t, b, "paired", "b")

	third := join(t, base)
	wantErr(t, third, ErrFull)

	if err := a.Send(t.Context(), []byte{1, 2}); err != nil {
		t.Fatal(err)
	}
	if e := want(t, b, "frame", ""); string(e.Frame) != "\x01\x02" {
		t.Error(e)
	}
	a.Close()
	wantErr(t, b, ErrLeft)
}

func TestTimeout(t *testing.T) {
	base := server(t, &sigtest.Server{Wait: 50 * time.Millisecond})
	a := join(t, base)
	want(t, a, "wait", "a")
	wantErr(t, a, ErrTimeout)
	wantErr(t, a, ErrTimeout)
}

func TestDone(t *testing.T) {
	base := server(t, &sigtest.Server{After: 50 * time.Millisecond})
	a, b := join(t, base), join(t, base)
	for _, c := range []*Conn{a, b} {
		for {
			e, err := c.Next(t.Context())
			if err != nil {
				if !errors.Is(err, ErrDone) {
					t.Error(err)
				}
				break
			}
			_ = e
		}
	}
}

func TestEarlyFrame(t *testing.T) {
	a := join(t, server(t, &sigtest.Server{}))
	want(t, a, "wait", "a")
	a.Send(t.Context(), []byte("too early"))
	wantErr(t, a, ErrProtocol)
}

func TestEmptyAgain(t *testing.T) {
	base := server(t, &sigtest.Server{})
	a := join(t, base)
	want(t, a, "wait", "a")
	a.Close()
	time.Sleep(100 * time.Millisecond)
	want(t, join(t, base), "wait", "a")
}

func TestCloseCodesAlone(t *testing.T) {
	for code, target := range closeErrors {
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ws, err := websocket.Accept(w, r, nil); err == nil {
				ws.Close(code, "")
			}
		}))
		wantErr(t, join(t, h.URL), target)
		h.Close()
	}
}

func TestStatus(t *testing.T) {
	base := server(t, &sigtest.Server{})
	for path, code := range map[string]int{"/api/channel/xyz": 400, "/api/channel/" + id: 426, "/": 404} {
		res, err := http.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != code {
			t.Errorf("%s: %d, want %d", path, res.StatusCode, code)
		}
	}
}
