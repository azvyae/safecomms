package session

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/azvyae/safecomms/internal/kex"
)

// roles opens a session whose first side is certainly peer a.
func roles(t *testing.T, oa, ob Options) (a, b *Session) {
	t.Helper()
	base, p := server(t, 10*time.Second), phrase(t)
	oa.Server, ob.Server, oa.Loopback, ob.Loopback = base, base, true, true
	waiting, opened := make(chan struct{}), make(chan error, 1)
	oa.OnStage = func(s Stage, _ int) {
		if s == Waiting && waiting != nil {
			close(waiting)
			waiting = nil
		}
	}
	first := waiting
	go func() {
		var err error
		a, err = Open(t.Context(), p, oa)
		opened <- err
	}()
	<-first
	b, err := Open(t.Context(), p, ob)
	if e := <-opened; e != nil || err != nil {
		t.Fatal(e, err)
	}
	if a.role != "a" || b.role != "b" {
		t.Fatal("roles", a.role, b.role)
	}
	t.Cleanup(a.Burn)
	t.Cleanup(b.Burn)
	return a, b
}

func (s *Session) ready() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.lanes)
}

func waitLanes(t *testing.T, n int, all ...*Session) {
	t.Helper()
	for _, s := range all {
		for limit := time.Now().Add(20 * time.Second); s.ready() != n; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(limit) {
				t.Fatalf("peer %s has %d lanes, want %d", s.role, s.ready(), n)
			}
		}
	}
}

func randomFile(t *testing.T, name string, size int) (string, []byte) {
	t.Helper()
	data := make([]byte, size)
	rand.Read(data)
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path, data
}

// follow checks that a new file and a text still pass from one side to the other.
func follow(t *testing.T, from, to *Session) {
	t.Helper()
	path, data := randomFile(t, "next.bin", 300_000)
	if err := from.SendFile(path); err != nil {
		t.Fatal(err)
	}
	next(t, to, FileOffered)
	if e := next(t, to, FileCompleted); !bytes.Equal(e.Data, data) {
		t.Error("the following file differs")
	}
	next(t, from, FileOffered)
	next(t, from, FileCompleted)
	from.SendText("still here")
	if e := next(t, to, Text); e.Text != "still here" {
		t.Error(e.Text)
	}
}

func TestLanes(t *testing.T) {
	a, b := roles(t, Options{Lanes: 4}, Options{Lanes: 4})
	waitLanes(t, 4, a, b)
	fromA, dataA := randomFile(t, "a.bin", 20<<20)
	fromB, dataB := randomFile(t, "b.bin", 20<<20+5)
	if a.SendFile(fromA) != nil || b.SendFile(fromB) != nil {
		t.Fatal("not queued")
	}
	// Both directions at once, and a text overtakes the files.
	type result struct {
		got  []byte
		text bool // before the file was there
		sent bool
		most int
		err  error
	}
	watch := func(s, other *Session, c chan<- result) {
		var r result
		limit := time.After(60 * time.Second)
		for r.got == nil || !r.sent {
			select {
			case e := <-s.Events():
				switch e.Kind {
				case LanesChanged:
					r.most = max(r.most, e.Lanes)
				case FileOffered:
					if !e.File.Out {
						other.SendText("passing")
					}
				case Text:
					r.text = r.got == nil
				case FileCompleted:
					if e.File.Out {
						r.sent = true
					} else {
						r.got = e.Data
					}
				case FileProgress:
				default:
					r.err = errors.Join(errors.New("unexpected event"), e.Err)
					c <- r
					return
				}
			case <-limit:
				r.err = errors.New("too slow")
				c <- r
				return
			}
		}
		c <- r
	}
	ca, cb := make(chan result, 1), make(chan result, 1)
	go watch(a, b, ca)
	go watch(b, a, cb)
	for name, c := range map[string]struct {
		r    result
		want []byte
	}{"a": {<-ca, dataB}, "b": {<-cb, dataA}} {
		if c.r.err != nil || sha256.Sum256(c.r.got) != sha256.Sum256(c.want) || !c.r.text || c.r.most != 4 {
			t.Errorf("%s: %v, %d bytes of %d, text while moving %v, lanes %d", name, c.r.err, len(c.r.got), len(c.want), c.r.text, c.r.most)
		}
	}

	empty, _ := randomFile(t, "empty", 0)
	a.SendFile(empty)
	next(t, b, FileOffered)
	if e := next(t, b, FileCompleted); e.File.Name != "empty" || len(e.Data) != 0 {
		t.Errorf("%+v", e.File)
	}
}

// Lanes 0 is also how an older program behaves: LANE_OFFER gets no answer.
func TestWithoutLanes(t *testing.T) {
	for _, c := range [][2]int{{4, 0}, {0, 4}} {
		a, b := roles(t, Options{Lanes: c[0]}, Options{Lanes: c[1]})
		follow(t, a, b)
		follow(t, b, a)
		if a.ready() != 0 || b.ready() != 0 {
			t.Error("lanes", a.ready(), b.ready())
		}
	}
}

func TestCancel(t *testing.T) {
	for _, lanes := range []int{4, 0} {
		for _, bySender := range []bool{true, false} {
			a, b := roles(t, Options{Lanes: lanes}, Options{Lanes: lanes})
			waitLanes(t, lanes, a, b)
			path, _ := randomFile(t, "big.bin", 60<<20)
			a.SendFile(path)
			next(t, b, FileOffered)
			n := next(t, b, FileProgress).File.ID
			mine, other := a, b
			if !bySender {
				mine, other = b, a
			}
			start := time.Now()
			if err := mine.Cancel(bySender, n); err != nil {
				t.Fatal(err)
			}
			for _, s := range []*Session{mine, other} {
				if s == a { // b had it before the progress
					next(t, s, FileOffered)
				}
				want := ErrByYou
				if s == other {
					want = ErrByThem
				}
				if e := next(t, s, FileFailed); !errors.Is(e.Err, want) || e.File.ID != n {
					t.Errorf("lanes %d, by sender %v: %v", lanes, bySender, e.Err)
				}
			}
			if d := time.Since(start); d > 3*time.Second {
				t.Error("the cancel took", d)
			}
			b.inMu.Lock()
			if len(b.in) != 0 || b.held != 0 {
				t.Error("the bytes are still held", b.held)
			}
			b.inMu.Unlock()
			mine.Cancel(bySender, n) // twice does nothing
			follow(t, a, b)
			follow(t, b, a)
			a.Burn()
			b.Burn()
		}
	}
}

func TestBadPartIsFatal(t *testing.T) {
	a, b := roles(t, Options{Lanes: 1}, Options{Lanes: 1})
	waitLanes(t, 1, a, b)
	body, _ := json.Marshal(offer{1, "x", 40000, ""})
	a.push(kex.FileOffer, body)
	a.mu.Lock()
	ln := a.lanes[0]
	a.mu.Unlock()
	m, _ := ln.send.Seal(kex.FilePart, part(1, 100, chunkSize))
	ln.l.Send(m)
	next(t, b, FileOffered)
	if e := next(t, b, LinkLost); !errors.Is(e.Err, errBadRecord) {
		t.Error(e.Err)
	}
	next(t, a, LinkLost)
}

func TestLaneBreaks(t *testing.T) {
	a, b := roles(t, Options{Lanes: 2}, Options{Lanes: 2})
	waitLanes(t, 2, a, b)
	path, _ := randomFile(t, "big.bin", 60<<20)
	a.SendFile(path)
	next(t, a, FileOffered)
	next(t, a, FileProgress)
	a.mu.Lock()
	ln := a.lanes[0]
	a.mu.Unlock()
	ln.l.Close()
	next(t, a, FileFailed)
	next(t, b, FileOffered)
	next(t, b, FileFailed)
	waitLanes(t, 1, a, b)
	follow(t, a, b)
	follow(t, b, a)
}

func part(n uint32, off uint64, size int) []byte {
	return append(binary.BigEndian.AppendUint64(id(n), off), make([]byte, size)...)
}

func TestParts(t *testing.T) {
	const size = 2*chunkSize + 10
	fresh := func() *Session {
		s := newSession(Options{Lanes: 4})
		b, _ := json.Marshal(offer{1, "x", size, ""})
		if err := s.handle(kex.FileOffer, b); err != nil {
			t.Fatal(err)
		}
		return s
	}
	bad := map[string][]byte{
		"no bytes": part(1, 0, 0), "too long": part(1, 0, chunkSize+1), "no multiple": part(1, 1, chunkSize), "short": part(1, 0, 10),
		"past the end": part(1, 3*chunkSize, chunkSize), "longer than the rest": part(1, 2*chunkSize, 11), "overflow": part(1, 1<<63, chunkSize),
	}
	for name, p := range bad {
		if err := fresh().takePart(1, p); err == nil {
			t.Error(name, "was accepted")
		}
	}
	s := fresh()
	if s.takePart(1, part(1, 0, chunkSize)) != nil || s.takePart(2, part(1, 0, chunkSize)) == nil {
		t.Error("a place was filled twice")
	}
	if s.handle(kex.FileChunk, append(id(1), 1)) == nil {
		t.Error("a chunk in a file of parts was accepted")
	}

	// Any order, FILE_END in the middle.
	s = fresh()
	sum := sha256.Sum256(make([]byte, size))
	for i, err := range []error{s.takePart(1, part(1, 2*chunkSize, 10)), s.handle(kex.FileEnd, append(id(1), sum[:]...)), s.takePart(1, part(1, 0, chunkSize)), s.takePart(4, part(1, chunkSize, chunkSize))} {
		if err != nil {
			t.Error(i, err)
		}
	}
	last := Event{}
	for len(s.events) > 0 {
		last = <-s.events
	}
	if last.Kind != FileCompleted || len(last.Data) != size {
		t.Error("not complete", last.Kind, last.Err)
	}
	if err := s.takePart(1, part(1, 0, chunkSize)); err != nil || len(s.events) != 0 {
		t.Error("a part of a file that is over must be dropped", err)
	}

	// A part that overtakes its offer waits for it.
	s = newSession(Options{Lanes: 4})
	got := make(chan error, 1)
	go func() { got <- s.takePart(1, part(1, 0, 5)) }()
	time.Sleep(50 * time.Millisecond)
	b, _ := json.Marshal(offer{1, "x", 5, ""})
	s.handle(kex.FileOffer, b)
	if err := <-got; err != nil || s.in[1].Done != 5 {
		t.Error("the early part is gone", err)
	}
	s = newSession(Options{Lanes: 4, dead: 20 * time.Millisecond})
	if err := s.takePart(1, part(7, 0, 5)); err != nil {
		t.Error("a part of an unknown file must be dropped", err)
	}
}

// Both sides move a file with the same number: one FILE_CANCEL stops both, on
// both sides, and the answer to it stops nothing newer.
func TestCancelSameNumber(t *testing.T) {
	a, b := roles(t, Options{Lanes: 2}, Options{Lanes: 2})
	waitLanes(t, 2, a, b)
	path, _ := randomFile(t, "big.bin", 60<<20)
	a.SendFile(path)
	b.SendFile(path)
	count := func(s *Session) (you, them int) {
		started := 0
		limit := time.After(20 * time.Second)
		for you+them < 2 {
			select {
			case e := <-s.Events():
				switch {
				case e.Kind == FileOffered:
					if started++; started == 2 && s == a {
						a.Cancel(true, 1)
					}
				case e.Kind == FileFailed && errors.Is(e.Err, ErrByYou):
					you++
				case e.Kind == FileFailed && errors.Is(e.Err, ErrByThem):
					them++
				}
			case <-limit:
				t.Error("not both stopped at", s.role)
				return
			}
		}
		return
	}
	done := make(chan [2]int)
	go func() { y, th := count(b); done <- [2]int{y, th} }()
	if y, th := count(a); y != 2 || th != 0 {
		t.Error("a", y, th)
	}
	if got := <-done; got != [2]int{0, 2} {
		t.Error("b", got)
	}
	follow(t, b, a)
	follow(t, a, b)
}
