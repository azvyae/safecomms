// Package kex holds all the cryptography of SafeComms: keys from the passphrase,
// sealed signal frames, the session handshake and the records of a session.
// docs/PROTOCOL.md sections 3, 5, 6 and 7 are the contract.
package kex

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

// ErrTamper is every failed check: the words differ or someone changed the bytes.
var ErrTamper = errors.New("wrong words or tampering")

// Keys are the three keys made from the passphrase.
type Keys struct {
	RV, Sig, PSK [32]byte
}

// Wipe overwrites the keys.
func (k *Keys) Wipe() {
	clear(k.RV[:])
	clear(k.Sig[:])
	clear(k.PSK[:])
}

// Derive makes the keys from a passphrase in normal form. It takes 64 MiB of
// memory and a moment, on purpose.
func Derive(phrase string) *Keys {
	pw := []byte(phrase)
	master := argon2.IDKey(pw, []byte("safecomms/v1/passphrase"), 3, 64*1024, 4, 32)
	clear(pw)
	prk := must(hkdf.Extract(sha256.New, master, nil))
	clear(master)
	k := &Keys{}
	expand(k.RV[:], prk, "safecomms/v1/rendezvous")
	expand(k.Sig[:], prk, "safecomms/v1/signal")
	expand(k.PSK[:], prk, "safecomms/v1/psk")
	clear(prk)
	return k
}

// Channel is the rendezvous channel name of one day (YYYY-MM-DD).
func Channel(rv []byte, day string) string {
	m := hmac.New(sha256.New, rv)
	m.Write([]byte("safecomms/v1/channel/" + day))
	return hex.EncodeToString(m.Sum(nil))
}

const signalAAD = "safecomms/v1/signal/"

// SealSignal seals one rendezvous frame. role is the sender's, "a" or "b".
func SealSignal(sigKey []byte, role string, plaintext []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(sigKey)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize(), aead.NonceSize()+len(plaintext)+aead.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plaintext, []byte(signalAAD+role)), nil
}

// OpenSignal opens a frame that the peer with this role sealed.
func OpenSignal(sigKey []byte, role string, frame []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(sigKey)
	if err != nil {
		return nil, err
	}
	if len(frame) < aead.NonceSize()+aead.Overhead() {
		return nil, ErrTamper
	}
	n := aead.NonceSize()
	out, err := aead.Open(nil, frame[:n], frame[n:], []byte(signalAAD+role))
	if err != nil {
		return nil, ErrTamper
	}
	return out, nil
}

// expand fills dst with HKDF-Expand(SHA-256, prk, info).
func expand(dst, prk []byte, info string) {
	out := must(hkdf.Expand(sha256.New, prk, info, len(dst)))
	copy(dst, out)
	clear(out)
}

// must is for calls that fail only on sizes fixed in this package.
func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
