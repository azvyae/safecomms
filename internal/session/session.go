package session

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/azvyae/safecomms/internal/kex"
	"github.com/azvyae/safecomms/internal/link"
	"github.com/azvyae/safecomms/internal/media"
)

// Limits of the protocol and of this program.
const (
	MaxText = 8192
	MaxFile = 256 << 20

	chunkSize = 16384
	maxHeld   = 512 << 20 // all received files of a session together
)

// Kind says what an Event is.
type Kind int

// The events. The File events carry File, and Out says whether it is ours.
const (
	Text          Kind = iota
	FileOffered        // a file starts
	FileProgress       // File.Done moved on
	FileCompleted      // all there and the hash is right; Data holds a received file
	FileFailed         // Err says why
	// These end the session. Nothing follows them.
	YouBurned
	PeerBurned
	LinkLost // Err says why
)

// File describes one file on its way.
type File struct {
	ID   uint32
	Out  bool
	Name string // a harmless base name
	MIME string
	Size int64
	Done int64
}

// Event is something that happened in the session.
type Event struct {
	Kind Kind
	Text string // as received: clean it before showing it
	File File
	Data []byte
	Err  error
}

type offer struct {
	ID   uint32 `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	MIME string `json:"mime"`
}

type record struct {
	typ  byte
	body []byte
}

type outFile struct {
	File
	f         *os.File
	hash      hash.Hash
	started   atomic.Bool // the offer is out
	cancelled atomic.Bool // by the other side
	echo      atomic.Bool // the other side must hear about the cancel too
	shown     time.Time
}

type inFile struct {
	File
	data  []byte
	hash  hash.Hash
	shown time.Time
}

// Session is an open conversation. All methods may be called from anywhere.
type Session struct {
	l      *link.Link
	ks     *kex.Session
	seal   [4]string
	path   string
	events chan Event
	done   chan struct{}
	once   sync.Once

	silence, dead time.Duration
	lastIn        atomic.Int64 // UnixNano
	lastOut       atomic.Int64

	mu     sync.Mutex // guards what waits to be sent
	queue  []record
	files  []*outFile // files[0] is on its way
	ping   bool
	pong   bool
	burn   bool
	nextID uint32
	wake   chan struct{}

	in   map[uint32]*inFile // only the reader uses these
	last uint32
	held int64
}

func start(l *link.Link, ks *kex.Session, opts Options) *Session {
	s := &Session{
		l: l, ks: ks, seal: ks.SealWords, path: l.Path(),
		events: make(chan Event, 256), done: make(chan struct{}), wake: make(chan struct{}, 1),
		silence: opts.silence, dead: opts.dead, in: map[uint32]*inFile{},
	}
	if s.silence == 0 {
		s.silence = 15 * time.Second
	}
	if s.dead == 0 {
		s.dead = 45 * time.Second
	}
	now := time.Now().UnixNano()
	s.lastIn.Store(now)
	s.lastOut.Store(now)
	go s.read()
	go s.write()
	go s.keepalive()
	return s
}

// Seal is the four words both sides see.
func (s *Session) Seal() [4]string { return s.seal }

// Path says how the two sides are connected.
func (s *Session) Path() string { return s.path }

// Events delivers everything that happens. Keep reading it: a full channel
// slows the other side down. The last event is YouBurned, PeerBurned or LinkLost.
func (s *Session) Events() <-chan Event { return s.events }

var errEnded = errors.New("the channel is closed")

func (s *Session) ended() bool {
	select {
	case <-s.done:
		return true
	default:
		return false
	}
}

// SendText sends one message.
func (s *Session) SendText(text string) error {
	if len(text) > MaxText {
		return fmt.Errorf("this message is too long: %d bytes, the limit is %d", len(text), MaxText)
	}
	if !utf8.ValidString(text) {
		return errors.New("this message is not valid text")
	}
	if s.ended() {
		return errEnded
	}
	s.mu.Lock()
	s.queue = append(s.queue, record{kex.Text, []byte(text)})
	s.mu.Unlock()
	s.nudge()
	return nil
}

// SendFile queues a file. Files go one after another. Progress comes as events.
func (s *Session) SendFile(path string) error {
	if s.ended() {
		return errEnded
	}
	name := filepath.Base(path)
	st, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("there is no file at %s", path)
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file", name)
	}
	if st.Size() > MaxFile {
		return fmt.Errorf("%s is too big: %s, the limit is %s", name, media.Size(st.Size()), media.Size(MaxFile))
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%s cannot be read", name)
	}
	head := make([]byte, 512)
	n, err := f.ReadAt(head, 0)
	if err != nil && err != io.EOF {
		f.Close()
		return fmt.Errorf("%s cannot be read", name)
	}
	head = head[:n]
	s.mu.Lock()
	s.nextID++
	s.files = append(s.files, &outFile{
		File: File{ID: s.nextID, Out: true, Name: media.CleanName(name), MIME: media.Type(name, head), Size: st.Size()},
		f:    f, hash: sha256.New(),
	})
	s.mu.Unlock()
	s.nudge()
	return nil
}

// Burn tells the other side and ends the session. Messages already queued go
// out first, files do not. It returns when everything is closed.
func (s *Session) Burn() {
	s.mu.Lock()
	s.burn = true
	s.mu.Unlock()
	s.nudge()
	select {
	case <-s.done:
	case <-time.After(4 * time.Second):
		s.end(Event{Kind: YouBurned})
	}
}

func (s *Session) nudge() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Session) emit(e Event) {
	if s.ended() {
		return
	}
	select {
	case s.events <- e:
	case <-s.done:
	}
}

// end closes everything once and delivers the last event.
func (s *Session) end(last Event) {
	s.once.Do(func() {
		s.ks.Wipe()
		s.l.Close()
		close(s.done)
		s.mu.Lock()
		s.queue = nil
		s.mu.Unlock()
		s.nudge()
		go func() { s.events <- last }()
	})
}

func (s *Session) lost(err error) {
	s.mu.Lock()
	burning := s.burn
	s.mu.Unlock()
	if burning { // the other side closes as soon as our BURN arrives
		s.end(Event{Kind: YouBurned})
		return
	}
	s.end(Event{Kind: LinkLost, Err: err})
}

func (s *Session) keepalive() {
	t := time.NewTicker(max(s.silence/15, 10*time.Millisecond))
	defer t.Stop()
	var pinged time.Time
	for {
		select {
		case <-s.done:
			return
		case <-t.C:
		}
		in, out := time.Since(time.Unix(0, s.lastIn.Load())), time.Since(time.Unix(0, s.lastOut.Load()))
		if in > s.dead {
			s.lost(errors.New("nothing came from the other side for too long"))
			return
		}
		if (in >= s.silence || out >= s.silence) && time.Since(pinged) >= s.silence {
			pinged = time.Now()
			s.mu.Lock()
			s.ping = true
			s.mu.Unlock()
			s.nudge()
		}
	}
}

// write is the only place that seals and sends. Everything small passes
// between the chunks of a file.
func (s *Session) write() {
	defer func() {
		s.mu.Lock()
		for _, f := range s.files {
			f.f.Close()
		}
		s.files = nil
		s.mu.Unlock()
	}()
	for !s.ended() {
		s.mu.Lock()
		var r record
		var f *outFile
		switch {
		case len(s.queue) > 0:
			r, s.queue = s.queue[0], s.queue[1:]
		case s.burn:
			r.typ = kex.Burn
		case s.pong:
			s.pong, r.typ = false, kex.Pong
		case s.ping:
			s.ping, r.typ = false, kex.Ping
		case len(s.files) > 0:
			f = s.files[0]
		}
		s.mu.Unlock()

		switch {
		case f != nil:
			if s.sendPart(f) {
				f.f.Close()
				s.mu.Lock()
				if len(s.files) > 0 {
					s.files = s.files[1:]
				}
				s.mu.Unlock()
			}
		case r.typ == 0:
			select {
			case <-s.wake:
			case <-s.done:
			}
		case !s.send(r.typ, r.body):
			return
		case r.typ == kex.Burn:
			s.l.Flush(2 * time.Second)
			s.end(Event{Kind: YouBurned})
			return
		}
	}
}

func (s *Session) send(typ byte, body []byte) bool {
	m, err := s.ks.Send.Seal(typ, body)
	if err == nil {
		err = s.l.Send(m)
	}
	if err != nil {
		// The reader may still find a BURN that came before the end.
		time.AfterFunc(time.Second, func() { s.lost(errors.New("the connection to the other side broke")) })
		return false
	}
	s.lastOut.Store(time.Now().UnixNano())
	return true
}

// sendPart sends the next piece of a file and says whether the file is finished.
func (s *Session) sendPart(f *outFile) bool {
	fail := func(err error) bool {
		s.emit(Event{Kind: FileFailed, File: f.File, Err: err})
		return true
	}
	if f.cancelled.Load() {
		if f.echo.Load() {
			s.send(kex.FileCancel, id(f.ID))
		}
		return fail(errors.New("the other side stopped it"))
	}
	if !f.started.Load() {
		body, _ := json.Marshal(offer{f.ID, f.Name, f.Size, f.MIME})
		if !s.send(kex.FileOffer, body) {
			return true
		}
		f.started.Store(true)
		s.emit(Event{Kind: FileOffered, File: f.File})
	}
	if f.Done < f.Size {
		body := append(id(f.ID), make([]byte, min(chunkSize, f.Size-f.Done))...)
		if _, err := io.ReadFull(f.f, body[4:]); err != nil {
			s.send(kex.FileCancel, id(f.ID))
			return fail(errors.New("the file changed or could not be read"))
		}
		f.hash.Write(body[4:])
		if !s.send(kex.FileChunk, body) {
			return true
		}
		f.Done += int64(len(body) - 4)
		if time.Since(f.shown) > 100*time.Millisecond {
			f.shown = time.Now()
			s.emit(Event{Kind: FileProgress, File: f.File})
		}
		return false
	}
	if !s.send(kex.FileEnd, f.hash.Sum(id(f.ID))) {
		return true
	}
	s.emit(Event{Kind: FileCompleted, File: f.File})
	return true
}

func id(n uint32) []byte { return binary.BigEndian.AppendUint32(nil, n) }

func (s *Session) read() {
	defer func() { s.in = nil }()
	for {
		m, err := s.l.Recv()
		if err != nil {
			s.lost(errors.New("the connection to the other side broke"))
			return
		}
		typ, body, err := s.ks.Recv.Open(m)
		if err != nil {
			s.lost(err)
			return
		}
		s.lastIn.Store(time.Now().UnixNano())
		if typ == kex.Burn {
			s.end(Event{Kind: PeerBurned})
			return
		}
		if err := s.handle(typ, body); err != nil {
			s.lost(err)
			return
		}
	}
}

var errBadRecord = errors.New("the other side sent something that breaks the protocol")

func (s *Session) handle(typ byte, body []byte) error {
	switch typ {
	case kex.Text:
		if len(body) > MaxText || !utf8.Valid(body) {
			return errBadRecord
		}
		s.emit(Event{Kind: Text, Text: string(body)})
	case kex.Ping:
		s.mu.Lock()
		s.pong = true
		s.mu.Unlock()
		s.nudge()
	case kex.FileOffer:
		return s.takeOffer(body)
	case kex.FileChunk:
		if len(body) < 4 || len(body) > 4+chunkSize {
			return errBadRecord
		}
		if f := s.in[binary.BigEndian.Uint32(body)]; f != nil {
			s.takeChunk(f, body[4:])
		}
	case kex.FileEnd:
		if len(body) != 4+sha256.Size {
			return errBadRecord
		}
		if f := s.in[binary.BigEndian.Uint32(body)]; f != nil {
			s.takeEnd(f, body[4:])
		}
	case kex.FileCancel:
		if len(body) != 4 {
			return errBadRecord
		}
		s.takeCancel(binary.BigEndian.Uint32(body))
	}
	// PONG only shows that the other side is there. Unknown types are left for later versions.
	return nil
}

func (s *Session) takeOffer(body []byte) error {
	var o offer
	if json.Unmarshal(body, &o) != nil || o.ID != s.last+1 || o.Size < 0 {
		return errBadRecord
	}
	s.last = o.ID
	f := &inFile{File: File{ID: o.ID, Name: media.CleanName(o.Name), Size: o.Size, MIME: "application/octet-stream"}, hash: sha256.New()}
	s.emit(Event{Kind: FileOffered, File: f.File})
	if o.Size > MaxFile {
		s.refuse(f, fmt.Errorf("it is bigger than %s", media.Size(MaxFile)))
		return nil
	}
	if s.held+o.Size > maxHeld {
		s.refuse(f, fmt.Errorf("the files of this session would take more than %s of memory", media.Size(maxHeld)))
		return nil
	}
	s.held += o.Size
	s.in[o.ID] = f
	return nil
}

// refuse drops an incoming file and tells the other side.
func (s *Session) refuse(f *inFile, why error) {
	s.drop(f, why)
	s.mu.Lock()
	s.queue = append(s.queue, record{kex.FileCancel, id(f.ID)})
	s.mu.Unlock()
	s.nudge()
}

func (s *Session) drop(f *inFile, why error) {
	if s.in[f.ID] != nil {
		s.held -= f.Size
		delete(s.in, f.ID)
	}
	f.data = nil
	s.emit(Event{Kind: FileFailed, File: f.File, Err: why})
}

func (s *Session) takeChunk(f *inFile, b []byte) {
	if f.Done+int64(len(b)) > f.Size {
		s.refuse(f, errors.New("more data came than was offered"))
		return
	}
	if f.data == nil {
		f.data = make([]byte, 0, f.Size)
	}
	f.data = append(f.data, b...)
	f.hash.Write(b)
	f.Done += int64(len(b))
	if time.Since(f.shown) > 100*time.Millisecond {
		f.shown = time.Now()
		s.emit(Event{Kind: FileProgress, File: f.File})
	}
}

func (s *Session) takeEnd(f *inFile, sum []byte) {
	if f.Done != f.Size || !bytes.Equal(f.hash.Sum(nil), sum) {
		s.drop(f, errors.New("it arrived damaged"))
		return
	}
	delete(s.in, f.ID)
	f.MIME = media.Type(f.Name, f.data[:min(512, len(f.data))])
	s.emit(Event{Kind: FileCompleted, File: f.File, Data: f.data})
}

// takeCancel stops the file with this number. The record does not say whose
// file it means and both sides count from 1, so it stops ours and theirs. When
// both existed the other side is told, so that it stops both as well.
func (s *Session) takeCancel(n uint32) {
	theirs := s.in[n]
	if theirs != nil {
		s.drop(theirs, errors.New("the other side stopped it"))
	}
	s.mu.Lock()
	for _, f := range s.files {
		if f.ID == n && f.started.Load() {
			f.echo.Store(theirs != nil)
			f.cancelled.Store(true)
		}
	}
	s.mu.Unlock()
}
