package kex

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/mlkem"
	"crypto/rand"
	"crypto/sha256"

	"github.com/azvyae/safecomms/internal/words"
)

const (
	helloByte   = 0x01
	confirmByte = 0x02

	helloALen  = 1 + 32 + mlkem.EncapsulationKeySize768
	helloBLen  = 1 + 32 + mlkem.CiphertextSize768
	confirmLen = 1 + sha256.Size
)

// Session is the result of a finished handshake.
type Session struct {
	Send, Recv *Cipher
	SealWords  [4]string
}

// Wipe overwrites both record keys.
func (s *Session) Wipe() {
	s.Send.Wipe()
	s.Recv.Wipe()
}

// secrets is everything derived from the transcript.
type secrets struct {
	a2b, b2a, ca, cb [32]byte
	seal             [8]byte
	th               [32]byte
}

func (s *secrets) wipe() { *s = secrets{} }

func newSecrets(psk []byte, channel string, helloA, helloB, x, kem []byte) *secrets {
	h := sha256.New()
	h.Write([]byte("safecomms/v1/transcript" + channel))
	h.Write(helloA)
	h.Write(helloB)
	s := &secrets{}
	h.Sum(s.th[:0])

	ikm := append(append(make([]byte, 0, len(x)+len(kem)), x...), kem...)
	prk := must(hkdf.Extract(sha256.New, ikm, psk))
	clear(ikm)
	th := string(s.th[:])
	expand(s.a2b[:], prk, "safecomms/v1/key/a2b"+th)
	expand(s.b2a[:], prk, "safecomms/v1/key/b2a"+th)
	expand(s.ca[:], prk, "safecomms/v1/confirm/a"+th)
	expand(s.cb[:], prk, "safecomms/v1/confirm/b"+th)
	expand(s.seal[:], prk, "safecomms/v1/seal"+th)
	clear(prk)
	return s
}

func (s *secrets) confirm(key [32]byte) []byte {
	m := hmac.New(sha256.New, key[:])
	m.Write(s.th[:])
	return m.Sum([]byte{confirmByte})
}

func (s *secrets) check(key [32]byte, msg []byte) bool {
	return len(msg) == confirmLen && hmac.Equal(msg, s.confirm(key))
}

// Initiator is the handshake of peer a: Hello, HandleHello, HandleConfirm.
type Initiator struct {
	psk     [32]byte
	channel string
	x       *ecdh.PrivateKey
	kem     *mlkem.DecapsulationKey768
	hello   []byte
	sec     *secrets
}

// NewInitiator makes fresh key pairs for one session.
func NewInitiator(psk []byte, channel string) (*Initiator, error) {
	x, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	kem, err := mlkem.GenerateKey768()
	if err != nil {
		return nil, err
	}
	i := &Initiator{channel: channel, x: x, kem: kem}
	copy(i.psk[:], psk)
	i.hello = append([]byte{helloByte}, x.PublicKey().Bytes()...)
	i.hello = append(i.hello, kem.EncapsulationKey().Bytes()...)
	return i, nil
}

// Hello is hello_a.
func (i *Initiator) Hello() []byte { return i.hello }

// HandleHello takes hello_b and returns confirm_a.
func (i *Initiator) HandleHello(helloB []byte) ([]byte, error) {
	if i.x == nil || len(helloB) != helloBLen || helloB[0] != helloByte {
		return nil, ErrTamper
	}
	x, err := sharedX(i.x, helloB[1:33])
	if err != nil {
		return nil, err
	}
	kem, err := i.kem.Decapsulate(helloB[33:])
	if err != nil {
		return nil, ErrTamper
	}
	i.sec = newSecrets(i.psk[:], i.channel, i.hello, helloB, x, kem)
	clear(x)
	clear(kem)
	i.x, i.kem = nil, nil
	return i.sec.confirm(i.sec.ca), nil
}

// HandleConfirm takes confirm_b and returns the open session.
func (i *Initiator) HandleConfirm(confirmB []byte) (*Session, error) {
	defer i.Wipe()
	if i.sec == nil || !i.sec.check(i.sec.cb, confirmB) {
		return nil, ErrTamper
	}
	return &Session{NewCipher(i.sec.a2b), NewCipher(i.sec.b2a), words.Seal(i.sec.seal)}, nil
}

// Wipe forgets everything the handshake holds.
func (i *Initiator) Wipe() {
	clear(i.psk[:])
	i.x, i.kem = nil, nil
	if i.sec != nil {
		i.sec.wipe()
		i.sec = nil
	}
}

// Responder is the handshake of peer b: HandleHello, HandleConfirm.
type Responder struct {
	psk     [32]byte
	channel string
	sec     *secrets
}

// NewResponder starts the handshake of peer b.
func NewResponder(psk []byte, channel string) *Responder {
	r := &Responder{channel: channel}
	copy(r.psk[:], psk)
	return r
}

// HandleHello takes hello_a and returns hello_b.
func (r *Responder) HandleHello(helloA []byte) ([]byte, error) {
	if r.sec != nil || len(helloA) != helloALen || helloA[0] != helloByte {
		return nil, ErrTamper
	}
	ek, err := mlkem.NewEncapsulationKey768(helloA[33:])
	if err != nil {
		return nil, ErrTamper
	}
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	x, err := sharedX(priv, helloA[1:33])
	if err != nil {
		return nil, err
	}
	kem, ct := ek.Encapsulate()
	hello := append([]byte{helloByte}, priv.PublicKey().Bytes()...)
	hello = append(hello, ct...)
	r.sec = newSecrets(r.psk[:], r.channel, helloA, hello, x, kem)
	clear(x)
	clear(kem)
	return hello, nil
}

// HandleConfirm takes confirm_a and returns confirm_b and the open session.
func (r *Responder) HandleConfirm(confirmA []byte) ([]byte, *Session, error) {
	defer r.Wipe()
	if r.sec == nil || !r.sec.check(r.sec.ca, confirmA) {
		return nil, nil, ErrTamper
	}
	s := &Session{NewCipher(r.sec.b2a), NewCipher(r.sec.a2b), words.Seal(r.sec.seal)}
	return r.sec.confirm(r.sec.cb), s, nil
}

// Wipe forgets everything the handshake holds.
func (r *Responder) Wipe() {
	clear(r.psk[:])
	if r.sec != nil {
		r.sec.wipe()
		r.sec = nil
	}
}

func sharedX(priv *ecdh.PrivateKey, pub []byte) ([]byte, error) {
	p, err := ecdh.X25519().NewPublicKey(pub)
	if err != nil {
		return nil, ErrTamper
	}
	// ECDH itself refuses a result of all zeros.
	x, err := priv.ECDH(p)
	if err != nil {
		return nil, ErrTamper
	}
	return x, nil
}
