package kex

import (
	"encoding/binary"
	"errors"
	"sync"

	"golang.org/x/crypto/chacha20poly1305"
)

// Record types.
const (
	Text       = 0x01
	FileOffer  = 0x02
	FileChunk  = 0x03
	FileEnd    = 0x04
	FileCancel = 0x05
	Burn       = 0x06
	Ping       = 0x07
	Pong       = 0x08
	LaneOffer  = 0x09
	LaneAnswer = 0x0A
	LaneReady  = 0x0B
	FilePart   = 0x0C
)

const (
	recordAAD    = "safecomms/v1/record"
	recordHeader = 5
	padTo        = 256
	maxPlain     = 65536
	maxCounter   = 1 << 63
)

var (
	errClosed = errors.New("the session is closed")
	errBig    = errors.New("the message is too big")
)

// Cipher seals or opens the records of one direction. After every record the
// key moves on and the old one is gone. After any failure it stays closed.
type Cipher struct {
	mu   sync.Mutex
	key  [32]byte
	n    uint64
	dead bool
}

// NewCipher starts at record 0.
func NewCipher(key [32]byte) *Cipher { return &Cipher{key: key} }

// Wipe overwrites the key. The cipher cannot be used after it.
func (c *Cipher) Wipe() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.wipe()
}

func (c *Cipher) wipe() {
	clear(c.key[:])
	c.dead = true
}

func (c *Cipher) nonce() []byte {
	var b [chacha20poly1305.NonceSize]byte
	binary.BigEndian.PutUint64(b[4:], c.n)
	return b[:]
}

func (c *Cipher) step() {
	expand(c.key[:], c.key[:], "safecomms/v1/ratchet")
	c.n++
}

// Seal makes the next record.
func (c *Cipher) Seal(typ byte, body []byte) ([]byte, error) {
	size := recordHeader + len(body)
	if typ != FileChunk {
		size = (size + padTo - 1) / padTo * padTo
	}
	if size > maxPlain {
		return nil, errBig
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dead || c.n >= maxCounter {
		return nil, errClosed
	}
	plain := make([]byte, size, size+chacha20poly1305.Overhead)
	plain[0] = typ
	binary.BigEndian.PutUint32(plain[1:], uint32(len(body)))
	copy(plain[recordHeader:], body)
	aead, err := chacha20poly1305.New(c.key[:])
	if err != nil {
		return nil, err
	}
	out := aead.Seal(plain[:0], c.nonce(), plain, []byte(recordAAD))
	c.step()
	return out, nil
}

// Open reads the next record. Any failure is fatal for the session.
func (c *Cipher) Open(msg []byte) (typ byte, body []byte, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dead || c.n >= maxCounter {
		return 0, nil, errClosed
	}
	if len(msg) < recordHeader+chacha20poly1305.Overhead || len(msg) > maxPlain+chacha20poly1305.Overhead {
		c.wipe()
		return 0, nil, ErrTamper
	}
	aead, err := chacha20poly1305.New(c.key[:])
	if err != nil {
		return 0, nil, err
	}
	plain, err := aead.Open(nil, c.nonce(), msg, []byte(recordAAD))
	if err != nil {
		c.wipe()
		return 0, nil, ErrTamper
	}
	n := binary.BigEndian.Uint32(plain[1:])
	if uint64(n) > uint64(len(plain)-recordHeader) {
		c.wipe()
		return 0, nil, ErrTamper
	}
	c.step()
	return plain[0], plain[recordHeader : recordHeader+int(n)], nil
}
