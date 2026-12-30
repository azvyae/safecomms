package session

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/azvyae/safecomms/internal/kex"
	"github.com/azvyae/safecomms/internal/link"
)

// Lanes are more connections between the same two sides, only for the parts of
// files. docs/PROTOCOL.md section 9.

// MaxLanes is the highest lane number.
const MaxLanes = 4

const (
	laneLimit = 15 * time.Second // from the offer until the lane is ready
	maxSDP    = 32 << 10
	partHead  = 4 + 8
	// partRoom is more than one FILE_PART takes on the wire.
	partRoom = partHead + chunkSize + 1024
)

var errLaneBroke = errors.New("one of the connections broke")

type lane struct {
	n          byte
	l          *link.Link
	send, recv *kex.Cipher
}

func (ln *lane) close() {
	ln.send.Wipe()
	ln.recv.Wipe()
	ln.l.Close()
}

// takeLane handles LANE_OFFER and LANE_ANSWER. What this side cannot use is
// ignored: a second offer would start the keys of that lane again.
func (s *Session) takeLane(typ byte, body []byte) error {
	if len(body) < 2 || !utf8.Valid(body[1:]) {
		return errBadRecord
	}
	n, sdp := body[0], string(body[1:])
	if n < 1 || int(n) > s.opts.Lanes || (typ == kex.LaneOffer) != (s.role == "b") {
		return nil
	}
	if typ == kex.LaneAnswer {
		select {
		case s.answers[n] <- sdp:
		default:
		}
		return nil
	}
	if !s.offered[n] {
		s.offered[n] = true
		go s.runLane(n, sdp)
	}
	return nil
}

// runLane makes lane n and reads it until it ends. Peer b passes the offer it got.
func (s *Session) runLane(n byte, offer string) {
	ln := s.openLane(n, offer)
	if ln == nil {
		return
	}
	s.mu.Lock()
	if s.ended() {
		s.mu.Unlock()
		ln.close()
		return
	}
	s.lanes = append(s.lanes, ln)
	s.mu.Unlock()
	s.tellLanes()

	err := s.readLane(ln)
	s.mu.Lock()
	for i, x := range s.lanes {
		if x == ln {
			s.lanes = append(s.lanes[:i:i], s.lanes[i+1:]...)
			break
		}
	}
	s.mu.Unlock()
	ln.close()
	if err != nil {
		s.lost(err)
		return
	}
	// When the other side leaves, its lanes may end a moment before main does.
	select {
	case <-s.done:
		return
	case <-time.After(500 * time.Millisecond):
	}
	s.inMu.Lock()
	for _, f := range s.in {
		if f.via[n] { // more of it may be lost with the lane
			s.refuse(f, errLaneBroke)
		}
	}
	s.inMu.Unlock()
	s.tellLanes()
}

func (s *Session) tellLanes() {
	s.laneMu.Lock()
	defer s.laneMu.Unlock()
	s.mu.Lock()
	n := len(s.lanes)
	s.mu.Unlock()
	if n != s.told {
		s.told = n
		s.emit(Event{Kind: LanesChanged, Lanes: n})
	}
}

// openLane returns nil when the lane does not get ready in time.
func (s *Session) openLane(n byte, offer string) *lane {
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()
	limit := time.AfterFunc(laneLimit, cancel)
	defer limit.Stop()

	l, err := link.Lane(ctx, s.role, n, s.opts.link(), func(sdp string) error {
		if len(sdp) > maxSDP {
			return errors.New("the offer is too long")
		}
		body := append([]byte{n}, sdp...)
		if s.role == "b" {
			s.push(kex.LaneAnswer, body)
			return nil
		}
		s.push(kex.LaneOffer, body)
		limit.Reset(laneLimit) // the time counts from the offer
		return nil
	}, func(ctx context.Context) (string, error) {
		if s.role == "b" {
			return offer, nil
		}
		select {
		case sdp := <-s.answers[n]:
			return sdp, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	})
	if err != nil {
		return nil
	}

	ln := &lane{n: n, l: l}
	ln.send, ln.recv = s.ks.Lane(s.role, n)
	stop := context.AfterFunc(ctx, l.Close)
	ready := func() bool {
		m, err := ln.send.Seal(kex.LaneReady, nil)
		if err != nil || l.Send(m) != nil {
			return false
		}
		if m, err = l.Recv(); err != nil {
			return false
		}
		typ, _, err := ln.recv.Open(m)
		if err == nil && typ != kex.LaneReady {
			err = errBadRecord
		}
		if err != nil {
			s.lost(err)
		}
		return err == nil
	}()
	if !stop() || !ready {
		ln.close()
		return nil
	}
	return ln
}

// readLane returns nil when the connection ends and an error when the other
// side breaks the protocol.
func (s *Session) readLane(ln *lane) error {
	for {
		m, err := ln.l.Recv()
		if err != nil {
			return nil
		}
		typ, body, err := ln.recv.Open(m)
		if err != nil {
			if s.ended() {
				return nil
			}
			return err
		}
		switch {
		case typ == kex.FilePart:
			if err := s.takePart(ln.n, body); err != nil {
				return err
			}
		case typ < kex.FilePart: // these belong on main
			return errBadRecord
		}
	}
}

// takePart puts one FILE_PART in its place.
func (s *Session) takePart(lane byte, body []byte) error {
	if len(body) <= partHead || len(body) > partHead+chunkSize {
		return errBadRecord
	}
	n, off, part := binary.BigEndian.Uint32(body), binary.BigEndian.Uint64(body[4:]), body[partHead:]
	if !s.waitOffer(n) {
		return nil
	}
	s.inMu.Lock()
	defer s.inMu.Unlock()
	f := s.in[n]
	if f == nil {
		return nil // cancelled
	}
	size := uint64(f.Size)
	if f.chunks || off%chunkSize != 0 || off >= size || uint64(len(part)) != min(chunkSize, size-off) {
		return errBadRecord
	}
	if f.filled == nil {
		f.filled = make([]uint64, (size/chunkSize)/64+1)
	}
	word, bit := off/chunkSize/64, uint64(1)<<(off/chunkSize%64)
	if f.filled[word]&bit != 0 {
		return errBadRecord
	}
	f.filled[word] |= bit
	f.via[lane] = true
	copy(f.data[off:], part)
	f.Done += int64(len(part))
	// The hash follows as far as there is no gap.
	for f.hashed < f.Size {
		i := f.hashed / chunkSize
		if f.filled[i/64]&(1<<(i%64)) == 0 {
			break
		}
		end := min(f.hashed+chunkSize, f.Size)
		f.hash.Write(f.data[f.hashed:end])
		f.hashed = end
	}
	if f.Done == f.Size && f.sum != nil {
		s.complete(f)
	} else if f.meter.tick(&f.File) {
		s.emit(Event{Kind: FileProgress, File: f.File})
	}
	return nil
}

// waitOffer waits until FILE_OFFER n was handled: main is another connection, so
// parts can overtake it. It says false for a file that is never offered.
func (s *Session) waitOffer(n uint32) bool {
	limit := time.NewTimer(s.dead) // main would be given up after this too
	defer limit.Stop()
	for {
		s.inMu.Lock()
		last, offers := s.last, s.offers
		s.inMu.Unlock()
		if n <= last {
			return true
		}
		select {
		case <-offers:
		case <-limit.C:
			return false
		case <-s.done:
			return false
		}
	}
}

// sendLanes sends files[0] over lanes after its offer went out on main.
func (s *Session) sendLanes(f *outFile, lanes []*lane) {
	var next int64
	var wg sync.WaitGroup
	for _, ln := range lanes {
		wg.Go(func() {
			if err := s.sendParts(f, ln, &next); err != nil {
				f.halt(err)
			}
		})
	}
	wg.Wait()
	if !f.halted() {
		s.push(kex.FileEnd, f.hash.Sum(id(f.ID)))
		// It is sent only when the other side has it: a lane can still break.
		for _, ln := range lanes {
			if ln.l.Drain(f.stop) != nil {
				f.halt(errLaneBroke)
			}
		}
	}
	if f.halted() {
		s.fail(f, f.why)
		return
	}
	s.finish(f, nil)
}

// sendParts takes the next part again and again, until the file is through or stops.
func (s *Session) sendParts(f *outFile, ln *lane, next *int64) error {
	for {
		// Room first: a slow lane must not sit on a part, and a sealed record must leave.
		switch err := ln.l.Room(partRoom, f.stop); {
		case errors.Is(err, link.ErrStopped):
			return nil
		case err != nil:
			return errLaneBroke
		}
		f.mu.Lock()
		off := *next
		if off >= f.Size {
			f.mu.Unlock()
			return nil
		}
		body := make([]byte, partHead+min(chunkSize, f.Size-off))
		binary.BigEndian.PutUint32(body, f.ID)
		binary.BigEndian.PutUint64(body[4:], uint64(off))
		if _, err := io.ReadFull(f.f, body[partHead:]); err != nil {
			f.mu.Unlock()
			return errUnreadable
		}
		f.hash.Write(body[partHead:])
		*next = off + int64(len(body)-partHead)
		f.mu.Unlock()

		m, err := ln.send.Seal(kex.FilePart, body)
		if err != nil || ln.l.Send(m) != nil {
			return errLaneBroke
		}
		f.mu.Lock()
		f.Done += int64(len(body) - partHead)
		if f.meter.tick(&f.File) {
			s.emit(Event{Kind: FileProgress, File: f.File})
		}
		f.mu.Unlock()
	}
}
