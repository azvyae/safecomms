package session

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/azvyae/safecomms/internal/kex"
	"github.com/azvyae/safecomms/internal/rendezvous"
	"github.com/azvyae/safecomms/internal/sigtest"
	"github.com/azvyae/safecomms/internal/words"
)

func server(t *testing.T, wait time.Duration) string {
	h := httptest.NewServer(&sigtest.Server{Wait: wait})
	t.Cleanup(h.Close)
	return h.URL
}

func phrase(t *testing.T) string {
	p, err := words.New(words.English)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func pair(t *testing.T, oa, ob Options) (a, b *Session) {
	t.Helper()
	p := phrase(t)
	a, b, ea, eb := both(t, p, oa, ob)
	if ea != nil || eb != nil {
		t.Fatal(ea, eb)
	}
	t.Cleanup(a.Burn)
	t.Cleanup(b.Burn)
	return a, b
}

func both(t *testing.T, p string, oa, ob Options) (a, b *Session, ea, eb error) {
	base := server(t, 5*time.Second)
	oa.Server, ob.Server, oa.Loopback, ob.Loopback = base, base, true, true
	var wg sync.WaitGroup
	wg.Go(func() { a, ea = Open(t.Context(), p, oa) })
	wg.Go(func() { b, eb = Open(t.Context(), "  "+strings.ToUpper(p)+"\n", ob) })
	wg.Wait()
	return
}

// next returns the next event that is not progress and not about lanes.
func next(t *testing.T, s *Session, want Kind) Event {
	t.Helper()
	limit := time.After(20 * time.Second)
	for {
		select {
		case e := <-s.Events():
			if e.Kind != want && (e.Kind == FileProgress || e.Kind == LanesChanged) {
				continue
			}
			if e.Kind != want {
				t.Fatalf("event %d (%q, %v), want %d", e.Kind, e.Text, e.Err, want)
			}
			return e
		case <-limit:
			t.Fatalf("no event %d", want)
		}
	}
}

func TestConversation(t *testing.T) {
	var mu sync.Mutex
	var stages []Stage
	a, b := pair(t, Options{OnStage: func(s Stage, _ int) {
		mu.Lock()
		if len(stages) == 0 || stages[len(stages)-1] != s {
			stages = append(stages, s)
		}
		mu.Unlock()
	}}, Options{})
	if a.Seal() != b.Seal() || a.Path() != "direct, same network" {
		t.Error(a.Seal(), b.Seal(), a.Path())
	}
	if stages[0] != Deriving || stages[len(stages)-1] != Opened || len(stages) < 6 {
		t.Error("stages", stages)
	}

	a.SendText("hello")
	b.SendText("\u4f60\u597d")
	if e := next(t, b, Text); e.Text != "hello" {
		t.Error(e.Text)
	}
	if e := next(t, a, Text); e.Text != "\u4f60\u597d" {
		t.Error(e.Text)
	}
	if a.SendText(strings.Repeat("x", MaxText)) != nil || a.SendText(strings.Repeat("x", MaxText+1)) == nil {
		t.Error("the text limit is wrong")
	}
	next(t, b, Text)

	data := make([]byte, 3<<20)
	rand.Read(data)
	path := filepath.Join(t.TempDir(), "photo one.mov")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(filepath.Dir(path), "empty")
	os.WriteFile(empty, nil, 0o600)
	if err := a.SendFile(path); err != nil {
		t.Fatal(err)
	}
	if err := a.SendFile(empty); err != nil {
		t.Fatal(err)
	}
	if e := next(t, b, FileOffered); e.File.Name != "photo one.mov" || e.File.Size != 3<<20 || e.File.Out {
		t.Errorf("%+v", e.File)
	}
	// Text passes while the file is on its way.
	a.SendText("while sending")
	if e := next(t, b, Text); e.Text != "while sending" {
		t.Error(e.Text)
	}
	if e := next(t, b, FileCompleted); !bytes.Equal(e.Data, data) || e.File.MIME == "" {
		t.Error("the file differs")
	}
	next(t, b, FileOffered)
	if e := next(t, b, FileCompleted); len(e.Data) != 0 || e.File.Name != "empty" {
		t.Error("the empty file differs")
	}
	next(t, a, FileOffered)
	if e := next(t, a, FileCompleted); !e.File.Out {
		t.Errorf("%+v", e.File)
	}

	a.Burn()
	if a.ks.Send.Wipe(); a.SendText("x") == nil {
		t.Error("text after burn")
	}
	next(t, b, PeerBurned)
	for {
		if e := <-a.Events(); e.Kind == YouBurned {
			break
		}
	}
}

func TestIndonesianPassphrase(t *testing.T) {
	p, err := words.New(words.Indonesian)
	if err != nil {
		t.Fatal(err)
	}
	// The interface of b is in English. The words decide.
	a, b, ea, eb := both(t, p, Options{List: words.Indonesian}, Options{List: words.English})
	if ea != nil || eb != nil {
		t.Fatal(ea, eb)
	}
	defer a.Burn()
	if a.Seal() != b.Seal() || a.List() != words.Indonesian || b.List() != words.Indonesian {
		t.Error(a.Seal(), b.Seal(), a.List(), b.List())
	}
	for _, w := range b.Seal() {
		if !words.Has(words.Indonesian, w) {
			t.Errorf("%q is not an Indonesian seal word", w)
		}
	}
	a.SendText("halo")
	if e := next(t, b, Text); e.Text != "halo" {
		t.Error(e.Text)
	}
}

func TestSendFileRefused(t *testing.T) {
	a, _ := pair(t, Options{}, Options{})
	dir := t.TempDir()
	big := filepath.Join(dir, "big")
	f, _ := os.Create(big)
	f.Truncate(MaxFile + 1)
	f.Close()
	for p, why := range map[string]error{dir: ErrNotFile, big: ErrTooBig, filepath.Join(dir, "none"): ErrNoFile} {
		if err := a.SendFile(p); !errors.Is(err, why) {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestDifferentKeys(t *testing.T) {
	sig := func(k *kex.Keys) { k.Sig[0] ^= 1 }
	psk := func(k *kex.Keys) { k.PSK[0] ^= 1 }
	for name, change := range map[string]func(*kex.Keys){"signal": sig, "psk": psk} {
		_, _, ea, eb := both(t, phrase(t), Options{changeKeys: change}, Options{})
		if ea == nil || eb == nil {
			t.Fatal(name, "the session opened")
		}
		if !errors.Is(ea, kex.ErrTamper) && !errors.Is(eb, kex.ErrTamper) {
			t.Errorf("%s: %v and %v", name, ea, eb)
		}
		for _, err := range []error{ea, eb} { // the interface has advice for these
			if !errors.Is(err, kex.ErrTamper) && !errors.Is(err, ErrStopped) && !errors.Is(err, rendezvous.ErrLeft) {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
}

func TestAloneAndFull(t *testing.T) {
	base := server(t, time.Second)
	left := -1
	_, err := Open(t.Context(), phrase(t), Options{Server: base, Loopback: true, OnStage: func(s Stage, n int) {
		if s == Waiting && left < 0 {
			left = n
		}
	}})
	if !errors.Is(err, rendezvous.ErrTimeout) || left != 1 {
		t.Error(err, left)
	}

	// Two people sit on the channel; a third with the same words is told.
	p := phrase(t)
	k := kex.Derive(p)
	day, _ := rendezvous.Day(t.Context(), base)
	for range 2 {
		c, err := rendezvous.Join(t.Context(), base, kex.Channel(k.RV[:], day))
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.Next(t.Context())
	}
	if _, err := Open(t.Context(), p, Options{Server: base, Loopback: true}); !errors.Is(err, rendezvous.ErrFull) {
		t.Error(err)
	}
}

func TestOpenStops(t *testing.T) {
	if _, err := Open(t.Context(), "too short", Options{}); err == nil {
		t.Error("a bad passphrase was accepted")
	}
	base := server(t, 30*time.Second)
	ctx, cancel := context.WithCancel(t.Context())
	_, err := Open(ctx, phrase(t), Options{Server: base, OnStage: func(s Stage, _ int) {
		if s == Waiting {
			cancel()
		}
	}})
	if !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
}

func TestKeepalive(t *testing.T) {
	quick := Options{silence: 50 * time.Millisecond, dead: 400 * time.Millisecond}
	a, b := pair(t, quick, quick)
	time.Sleep(time.Second)
	if a.ended() || b.ended() {
		t.Fatal("a quiet session ended")
	}
	// A side that says nothing at all is given up.
	a, _ = pair(t, quick, Options{})
	a.mu.Lock() // no PING leaves, so no PONG comes
	time.Sleep(600 * time.Millisecond)
	a.mu.Unlock()
	next(t, a, LinkLost)
}

func TestLinkBreaks(t *testing.T) {
	a, b := pair(t, Options{}, Options{})
	a.l.Close()
	next(t, b, LinkLost)
	next(t, a, LinkLost)
}

// Records that only a hostile or broken program would send.
func TestHostileRecords(t *testing.T) {
	bad := []record{
		{kex.Text, make([]byte, MaxText+1)}, {kex.Text, []byte{0xff}},
		{kex.FileOffer, []byte("{")}, {kex.FileOffer, []byte(`{"id":7,"name":"a","size":1}`)}, {kex.FileOffer, []byte(`{"id":1,"name":"a","size":-1}`)},
		{kex.FileChunk, []byte{1, 2}}, {kex.FileChunk, make([]byte, 5+chunkSize)}, {kex.FileEnd, id(1)}, {kex.FileCancel, nil},
		{kex.LaneOffer, nil}, {kex.LaneAnswer, []byte{1, 0xff}}, {kex.LaneReady, nil}, {kex.FilePart, make([]byte, 20)},
	}
	for _, r := range bad {
		s := newSession(Options{Lanes: 4})
		if err := s.handle(r.typ, r.body); err == nil {
			t.Errorf("type %d with %d bytes was accepted", r.typ, len(r.body))
		}
	}

	s := newSession(Options{Lanes: 4})
	offered := func(id uint32, name string, size int64) {
		b, _ := json.Marshal(offer{id, name, size, "text/html"})
		if err := s.handle(kex.FileOffer, b); err != nil {
			t.Fatal(err)
		}
		if e := <-s.events; e.Kind != FileOffered || strings.ContainsAny(e.File.Name, "/\x1b") {
			t.Fatalf("%+v", e)
		}
	}
	failed := func(what string) {
		t.Helper()
		select {
		case e := <-s.events:
			if e.Kind != FileFailed {
				t.Fatalf("%s: event %d", what, e.Kind)
			}
		default:
			t.Fatal(what, "was accepted")
		}
		if len(s.in) != 0 || s.held != 0 {
			t.Error(what, "left something behind")
		}
	}
	offered(1, "../\x1b[31mx", MaxFile+1)
	failed("a file that is too big")
	if len(s.queue) != 1 || s.queue[0].typ != kex.FileCancel || !bytes.Equal(s.queue[0].body, id(1)) {
		t.Error("no FILE_CANCEL", s.queue)
	}
	offered(2, "a", 3)
	s.handle(kex.FileChunk, append(id(2), "abcd"...))
	failed("a chunk past the end")
	offered(3, "a", 3)
	s.handle(kex.FileChunk, append(id(3), "abc"...))
	<-s.events // progress
	s.handle(kex.FileEnd, append(id(3), make([]byte, 32)...))
	failed("a wrong hash")
	offered(4, "a", 3)
	s.handle(kex.FileCancel, id(4))
	failed("a cancelled file")
	for _, r := range []record{{kex.FileChunk, append(id(9), "abc"...)}, {kex.FileCancel, id(9)}, {0x77, nil}, {kex.Pong, nil}, {kex.LaneAnswer, []byte("\x01nobody asked")}, {kex.LaneOffer, []byte("\x09x")}} {
		if err := s.handle(r.typ, r.body); err != nil || len(s.events) != 0 {
			t.Error(r.typ, err)
		}
	}
}
