package session

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/azvyae/safecomms/internal/kex"
	"github.com/azvyae/safecomms/internal/link"
	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/words"
)

// Limits of the protocol and of this program.
const (
	MaxText = 8192
	MaxFile = 256 << 20

	chunkSize = 16384
	// MaxHeld is for all received files of a session together.
	MaxHeld = 512 << 20
)

// Kind says what an Event is.
type Kind int

// The events. The File events carry File, and Out says whether it is ours.
const (
	Text          Kind = iota
	FileOffered        // a file starts
	FileProgress       // File.Done moved on
	FileCompleted      // all there and the hash is right; Data holds a received file
	FileFailed         // Err says why, ErrByYou and ErrByThem after a cancel
	LanesChanged       // Lanes is how many are ready now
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
	Rate int64 // bytes per second lately, 0 when not known yet
}

// Event is something that happened in the session.
type Event struct {
	Kind  Kind
	Text  string // as received: clean it before showing it
	File  File
	Data  []byte
	Err   error
	Lanes int
}

// Why a file stopped: Event.Err of FileFailed.
var (
	ErrByYou      = errors.New("you cancelled it")
	ErrByThem     = errors.New("the other side cancelled it")
	ErrChanged    = errors.New("the file changed or could not be read")
	ErrOverLimit  = fmt.Errorf("it is bigger than %s", media.Size(MaxFile))
	ErrMemory     = fmt.Errorf("the files of this session would take more than %s of memory", media.Size(MaxHeld))
	ErrExtraData  = errors.New("more data came than was offered")
	ErrDamaged    = errors.New("it arrived damaged")
	ErrLaneBroken = errors.New("one of the connections broke")
)

// Why the link was lost: Event.Err of LinkLost, or kex.ErrTamper.
var (
	ErrSilent    = errors.New("nothing came from the other side for too long")
	ErrBroken    = errors.New("the connection to the other side broke")
	ErrBadRecord = errors.New("the other side sent something that breaks the protocol")
)

// Why something could not be sent.
var (
	ErrEnded    = errors.New("the channel is closed")
	ErrNotText  = errors.New("this message is not valid text")
	ErrLongText = errors.New("this message is too long") // in a LongTextError

	ErrNoFile     = errors.New("there is no such file") // these are in a FileError
	ErrNotFile    = errors.New("it is not a file")
	ErrTooBig     = errors.New("it is too big")
	ErrUnreadable = errors.New("it cannot be read")
)

// LongTextError is a message over MaxText.
type LongTextError struct{ Size int }

func (e *LongTextError) Error() string {
	return fmt.Sprintf("this message is too long: %d bytes, the limit is %d", e.Size, MaxText)
}

func (e *LongTextError) Unwrap() error { return ErrLongText }

// FileError is a file that SendFile does not take.
type FileError struct {
	Why  error  // ErrNoFile, ErrNotFile, ErrTooBig or ErrUnreadable
	Name string // the whole path with ErrNoFile
	Size int64  // with ErrTooBig
}

func (e *FileError) Error() string {
	switch e.Why {
	case ErrNoFile:
		return "there is no file at " + e.Name
	case ErrNotFile:
		return e.Name + " is not a file"
	case ErrTooBig:
		return fmt.Sprintf("%s is too big: %s, the limit is %s", e.Name, media.Size(e.Size), media.Size(MaxFile))
	}
	return e.Name + " cannot be read"
}

func (e *FileError) Unwrap() error { return e.Why }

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
	f     *os.File
	hash  hash.Hash
	meter meter
	mu    sync.Mutex // guards File, f, hash and meter while lanes send

	started bool // the offer goes out now or is out. Session.mu guards it and over
	over    bool // nothing can be cancelled any more

	once sync.Once
	stop chan struct{} // closed when the file must stop
	why  error         // set before stop closes
}

// halt stops the file. The first reason counts.
func (f *outFile) halt(why error) {
	f.once.Do(func() {
		f.why = why
		close(f.stop)
	})
}

func (f *outFile) halted() bool {
	select {
	case <-f.stop:
		return true
	default:
		return false
	}
}

type inFile struct {
	File
	data  []byte
	hash  hash.Hash
	meter meter
	sum   []byte // from FILE_END, when it came before the last part

	chunks bool      // it comes as FILE_CHUNK on main
	filled []uint64  // it comes as FILE_PART: one bit for each part
	hashed int64     // the hash has everything up to here
	via    [256]bool // lanes that brought a part
}

// meter decides when progress is shown and measures the speed.
type meter struct {
	at   time.Time
	done int64
}

func (m *meter) tick(f *File) bool {
	now := time.Now()
	past := now.Sub(m.at)
	if past < 100*time.Millisecond {
		return false
	}
	if !m.at.IsZero() {
		rate := int64(float64(f.Done-m.done) / past.Seconds())
		if f.Rate > 0 {
			rate = (3*f.Rate + rate) / 4
		}
		f.Rate = rate
	}
	m.at, m.done = now, f.Done
	return true
}

// Session is an open conversation. All methods may be called from anywhere.
type Session struct {
	l      *link.Link
	ks     *kex.Session
	role   string // ours, "a" or "b"
	opts   Options
	ctx    context.Context // ends with the session
	cancel context.CancelFunc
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
	busy   bool       // lanes carry files[0]
	lanes  []*lane    // the ready ones
	ping   bool
	pong   bool
	burn   bool
	nextID uint32
	wake   chan struct{}

	answers [MaxLanes + 1]chan string // LANE_ANSWER for each lane number
	offered [MaxLanes + 1]bool        // LANE_OFFER came, only the main reader uses it

	laneMu sync.Mutex // orders the LanesChanged events
	told   int

	// inMu guards the incoming files. It may be held while an event waits for its
	// reader, so nothing that the reader of the events calls may take it. Take mu
	// only after it.
	inMu   sync.Mutex
	in     map[uint32]*inFile
	last   uint32
	offers chan struct{} // closed and replaced after every FILE_OFFER
	held   int64
}

func start(l *link.Link, ks *kex.Session, role string, opts Options) *Session {
	s := newSession(opts)
	s.l, s.ks, s.role, s.seal, s.path = l, ks, role, words.Seal(opts.List, ks.Seal), l.Path()
	go s.read()
	go s.write()
	go s.keepalive()
	if role == "a" {
		for n := 1; n <= s.opts.Lanes; n++ {
			go s.runLane(byte(n), "")
		}
	}
	return s
}

func newSession(opts Options) *Session {
	opts.Lanes = min(max(opts.Lanes, 0), MaxLanes)
	s := &Session{
		opts: opts, events: make(chan Event, 256), done: make(chan struct{}), wake: make(chan struct{}, 1),
		silence: opts.silence, dead: opts.dead, in: map[uint32]*inFile{}, offers: make(chan struct{}),
	}
	for n := range s.answers {
		s.answers[n] = make(chan string, 1)
	}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	if s.silence == 0 {
		s.silence = 15 * time.Second
	}
	if s.dead == 0 {
		s.dead = 45 * time.Second
	}
	now := time.Now().UnixNano()
	s.lastIn.Store(now)
	s.lastOut.Store(now)
	return s
}

// List is the word list the passphrase is in.
func (s *Session) List() words.List { return s.opts.List }

// Seal is the four words both sides see, from the list of the passphrase.
func (s *Session) Seal() [4]string { return s.seal }

// Path says how the two sides are connected.
func (s *Session) Path() string { return s.path }

// Events delivers everything that happens. Keep reading it: a full channel
// slows the other side down. The last event is YouBurned, PeerBurned or LinkLost.
func (s *Session) Events() <-chan Event { return s.events }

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
		return &LongTextError{len(text)}
	}
	if !utf8.ValidString(text) {
		return ErrNotText
	}
	if s.ended() {
		return ErrEnded
	}
	s.push(kex.Text, []byte(text))
	return nil
}

// push queues a record for main.
func (s *Session) push(typ byte, body []byte) {
	s.mu.Lock()
	s.queue = append(s.queue, record{typ, body})
	s.mu.Unlock()
	s.nudge()
}

// SendFile queues a file. Files go one after another. Progress comes as events.
func (s *Session) SendFile(path string) error {
	if s.ended() {
		return ErrEnded
	}
	name := filepath.Base(path)
	st, err := os.Stat(path)
	if err != nil {
		return &FileError{Why: ErrNoFile, Name: path}
	}
	if !st.Mode().IsRegular() {
		return &FileError{Why: ErrNotFile, Name: name}
	}
	if st.Size() > MaxFile {
		return &FileError{Why: ErrTooBig, Name: name, Size: st.Size()}
	}
	f, err := os.Open(path)
	if err != nil {
		return &FileError{Why: ErrUnreadable, Name: name}
	}
	head := make([]byte, 512)
	n, err := f.ReadAt(head, 0)
	if err != nil && err != io.EOF {
		f.Close()
		return &FileError{Why: ErrUnreadable, Name: name}
	}
	head = head[:n]
	s.mu.Lock()
	s.nextID++
	s.files = append(s.files, &outFile{
		File: File{ID: s.nextID, Out: true, Name: media.CleanName(name), MIME: media.Type(name, head), Size: st.Size()},
		f:    f, hash: sha256.New(), stop: make(chan struct{}),
	})
	s.mu.Unlock()
	s.nudge()
	return nil
}

// Cancel stops a file that is moving. out says whether it is one of ours. A
// FileFailed event with ErrByYou follows. Both sides number their files from 1
// and FILE_CANCEL says only the number, so when a file with this number moves
// in the other direction too, it stops as well. A file that does not move is
// left alone.
func (s *Session) Cancel(out bool, n uint32) error {
	if s.ended() {
		return ErrEnded
	}
	go func() { // because of inMu
		s.inMu.Lock()
		defer s.inMu.Unlock()
		theirs := s.in[n]
		s.mu.Lock()
		ours := s.sending(n)
		if (out && ours == nil) || (!out && theirs == nil) {
			s.mu.Unlock()
			return
		}
		if ours != nil {
			ours.halt(ErrByYou)
		}
		s.queue = append(s.queue, record{kex.FileCancel, id(n)})
		s.mu.Unlock()
		s.nudge()
		if theirs != nil {
			s.drop(theirs, ErrByYou)
		}
	}()
	return nil
}

// sending returns our file with this number if it is moving. Hold mu.
func (s *Session) sending(n uint32) *outFile {
	for _, f := range s.files {
		if f.ID == n && f.started && !f.over {
			return f
		}
	}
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
		s.cancel()
		s.mu.Lock()
		s.queue = nil
		lanes := s.lanes
		s.lanes = nil
		s.mu.Unlock()
		for _, ln := range lanes {
			go ln.close()
		}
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
			s.lost(ErrSilent)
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

// write is the only place that seals and sends on main. Everything small passes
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
		var lanes []*lane
		first := false
		switch {
		case len(s.queue) > 0:
			r, s.queue = s.queue[0], s.queue[1:]
		case s.burn:
			r.typ = kex.Burn
		case s.pong:
			s.pong, r.typ = false, kex.Pong
		case s.ping:
			s.ping, r.typ = false, kex.Ping
		case len(s.files) > 0 && !s.busy:
			f = s.files[0]
			if !f.started { // one way from start to end
				first, f.started = true, true
				lanes = slices.Clone(s.lanes)
				s.busy = len(lanes) > 0
			}
		}
		s.mu.Unlock()

		switch {
		case first:
			body, _ := json.Marshal(offer{f.ID, f.Name, f.Size, f.MIME})
			if !s.send(kex.FileOffer, body) {
				return
			}
			s.emit(Event{Kind: FileOffered, File: f.File})
			if len(lanes) > 0 {
				go s.sendLanes(f, lanes)
			}
		case f != nil:
			if !s.sendChunk(f) {
				return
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
		time.AfterFunc(time.Second, func() { s.lost(ErrBroken) })
		return false
	}
	s.lastOut.Store(time.Now().UnixNano())
	return true
}

// sendChunk sends the next piece of files[0] on main. It says whether main still works.
func (s *Session) sendChunk(f *outFile) bool {
	if f.halted() {
		s.finish(f, f.why)
		return true
	}
	if f.Done < f.Size {
		body := append(id(f.ID), make([]byte, min(chunkSize, f.Size-f.Done))...)
		if _, err := io.ReadFull(f.f, body[4:]); err != nil {
			s.fail(f, ErrChanged)
			return true
		}
		f.hash.Write(body[4:])
		if !s.send(kex.FileChunk, body) {
			return false
		}
		f.Done += int64(len(body) - 4)
		if f.meter.tick(&f.File) {
			s.emit(Event{Kind: FileProgress, File: f.File})
		}
		return true
	}
	if !s.send(kex.FileEnd, f.hash.Sum(id(f.ID))) {
		return false
	}
	s.finish(f, nil)
	return true
}

// fail ends files[0] for a reason of this side and tells the other one.
func (s *Session) fail(f *outFile, why error) {
	f.halt(why)
	if f.why != ErrByYou && f.why != ErrByThem { // those two were told already
		s.push(kex.FileCancel, id(f.ID))
	}
	s.finish(f, f.why)
}

// finish reports the end of files[0] and lets the next one go.
func (s *Session) finish(f *outFile, why error) {
	f.f.Close()
	s.mu.Lock()
	f.over = true
	s.mu.Unlock()
	if why == nil {
		s.emit(Event{Kind: FileCompleted, File: f.File})
	} else {
		s.emit(Event{Kind: FileFailed, File: f.File, Err: why})
	}
	s.mu.Lock()
	if len(s.files) > 0 {
		s.files = s.files[1:]
	}
	s.busy = false
	s.mu.Unlock()
	s.nudge()
}

func id(n uint32) []byte { return binary.BigEndian.AppendUint32(nil, n) }

func (s *Session) read() {
	defer func() {
		s.inMu.Lock()
		s.in = nil
		s.inMu.Unlock()
	}()
	for {
		m, err := s.l.Recv()
		if err != nil {
			s.lost(ErrBroken)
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

func (s *Session) handle(typ byte, body []byte) error {
	switch typ {
	case kex.Text:
		if len(body) > MaxText || !utf8.Valid(body) {
			return ErrBadRecord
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
			return ErrBadRecord
		}
		return s.takeChunk(binary.BigEndian.Uint32(body), body[4:])
	case kex.FileEnd:
		if len(body) != 4+sha256.Size {
			return ErrBadRecord
		}
		return s.takeEnd(binary.BigEndian.Uint32(body), body[4:])
	case kex.FileCancel:
		if len(body) != 4 {
			return ErrBadRecord
		}
		s.takeCancel(binary.BigEndian.Uint32(body))
	case kex.LaneOffer, kex.LaneAnswer:
		return s.takeLane(typ, body)
	case kex.LaneReady, kex.FilePart: // only on a lane
		return ErrBadRecord
	}
	// PONG only shows that the other side is there. Unknown types are left for later versions.
	return nil
}

func (s *Session) takeOffer(body []byte) error {
	var o offer
	if json.Unmarshal(body, &o) != nil || o.Size < 0 {
		return ErrBadRecord
	}
	s.inMu.Lock()
	defer s.inMu.Unlock()
	if s.in == nil || o.ID != s.last+1 {
		return ErrBadRecord
	}
	s.last = o.ID
	defer func() { // lanes may hold parts of this file already
		close(s.offers)
		s.offers = make(chan struct{})
	}()
	f := &inFile{File: File{ID: o.ID, Name: media.CleanName(o.Name), Size: o.Size, MIME: "application/octet-stream"}, hash: sha256.New()}
	s.emit(Event{Kind: FileOffered, File: f.File})
	if o.Size > MaxFile {
		s.refuse(f, ErrOverLimit)
		return nil
	}
	if s.held+o.Size > MaxHeld {
		s.refuse(f, ErrMemory)
		return nil
	}
	s.held += o.Size
	f.data = make([]byte, o.Size)
	s.in[o.ID] = f
	return nil
}

// refuse drops an incoming file and tells the other side. Hold inMu.
func (s *Session) refuse(f *inFile, why error) {
	s.push(kex.FileCancel, id(f.ID))
	s.drop(f, why)
}

// drop forgets an incoming file. Hold inMu.
func (s *Session) drop(f *inFile, why error) {
	if s.in[f.ID] != nil {
		s.held -= f.Size
		delete(s.in, f.ID)
	}
	f.data = nil
	s.emit(Event{Kind: FileFailed, File: f.File, Err: why})
}

func (s *Session) takeChunk(n uint32, b []byte) error {
	s.inMu.Lock()
	defer s.inMu.Unlock()
	f := s.in[n]
	if f == nil {
		return nil
	}
	if f.filled != nil || f.sum != nil {
		return ErrBadRecord // one file uses one way, and nothing follows FILE_END
	}
	f.chunks = true
	if f.Done+int64(len(b)) > f.Size {
		s.refuse(f, ErrExtraData)
		return nil
	}
	copy(f.data[f.Done:], b)
	f.hash.Write(b)
	f.Done += int64(len(b))
	if f.meter.tick(&f.File) {
		s.emit(Event{Kind: FileProgress, File: f.File})
	}
	return nil
}

func (s *Session) takeEnd(n uint32, sum []byte) error {
	s.inMu.Lock()
	defer s.inMu.Unlock()
	f := s.in[n]
	if f == nil {
		return nil
	}
	if f.sum != nil {
		return ErrBadRecord
	}
	f.sum = bytes.Clone(sum)
	// Parts may still be on their way on the lanes. Chunks came before this.
	if f.Done == f.Size || f.chunks || s.opts.Lanes == 0 {
		s.complete(f)
	}
	return nil
}

// complete checks a file that has everything it will get. Hold inMu.
func (s *Session) complete(f *inFile) {
	if f.Done != f.Size || !bytes.Equal(f.hash.Sum(nil), f.sum) {
		s.drop(f, ErrDamaged)
		return
	}
	delete(s.in, f.ID)
	f.MIME = media.Type(f.Name, f.data[:min(512, len(f.data))])
	s.emit(Event{Kind: FileCompleted, File: f.File, Data: f.data})
}

// takeCancel stops the file with this number. The record does not say whose
// file it means and both sides count from 1, so it stops ours and theirs. When
// theirs stopped the other side is told, so that it stops it as well.
func (s *Session) takeCancel(n uint32) {
	s.inMu.Lock()
	defer s.inMu.Unlock()
	theirs := s.in[n]
	s.mu.Lock()
	if ours := s.sending(n); ours != nil {
		ours.halt(ErrByThem)
	}
	if theirs != nil { // in one step with the above: a file that starts later is not meant
		s.queue = append(s.queue, record{kex.FileCancel, id(n)})
	}
	s.mu.Unlock()
	s.nudge()
	if theirs != nil {
		s.drop(theirs, ErrByThem)
	}
}
