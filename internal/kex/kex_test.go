package kex

import (
	"bytes"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

var phrase = strings.TrimSpace(strings.Repeat("abandon ", 16))

const channel = "00000000000000000000000000000000000000000000000000000000000000ff"

// The same values come out of OpenSSL (argon2id) and Python (hmac).
func TestVectors(t *testing.T) {
	k := Derive(phrase)
	for _, c := range []struct{ name, got, want string }{
		{"rv", hex.EncodeToString(k.RV[:]), "49bf19c3d4b2a12d5784b14be744246d6a59f535d6678d4e50672d54285b42a2"},
		{"sig", hex.EncodeToString(k.Sig[:]), "e8d086e599f389e7d89d140c3f8c31621ac4b82c01c2bdb3b7dd204b88f6840b"},
		{"psk", hex.EncodeToString(k.PSK[:]), "b9ae7f12c7d3dbb0a5057477d7c09e5d6a7bc40411252c077ec15c025aec0248"},
		{"channel", Channel(k.RV[:], "2026-12-30"), "8d42dbd6535952bcb7ef49f3c6ae023de6741d745ec61ebd67f809f7ad1949ff"},
	} {
		if c.got != c.want {
			t.Errorf("%s = %s, want %s", c.name, c.got, c.want)
		}
	}
	if Channel(k.RV[:], "2026-12-30") == Channel(k.RV[:], "2026-12-31") {
		t.Error("the channel must change with the day")
	}
	k.Wipe()
	if *k != (Keys{}) {
		t.Error("keys are not wiped")
	}
}

func TestSignal(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	f, err := SealSignal(key, "a", []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := OpenSignal(key, "a", f); err != nil || string(got) != "hello" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := OpenSignal(key, "b", f); !errors.Is(err, ErrTamper) {
		t.Error("a frame of a opened as b")
	}
	if _, err := OpenSignal(bytes.Repeat([]byte{8}, 32), "a", f); !errors.Is(err, ErrTamper) {
		t.Error("opened with another key")
	}
	for n := range len(f) {
		if _, err := OpenSignal(key, "a", f[:n]); !errors.Is(err, ErrTamper) {
			t.Fatalf("truncated to %d bytes: %v", n, err)
		}
	}
}

func open(t *testing.T) (a, b *Session) {
	t.Helper()
	psk := make([]byte, 32)
	i, err := NewInitiator(psk, channel)
	if err != nil {
		t.Fatal(err)
	}
	r := NewResponder(psk, channel)
	hb, err := r.HandleHello(i.Hello())
	if err != nil {
		t.Fatal(err)
	}
	ca, err := i.HandleHello(hb)
	if err != nil {
		t.Fatal(err)
	}
	cb, b, err := r.HandleConfirm(ca)
	if err != nil {
		t.Fatal(err)
	}
	if a, err = i.HandleConfirm(cb); err != nil {
		t.Fatal(err)
	}
	if len(i.Hello()) != 1217 || len(hb) != 1121 || len(ca) != 33 || len(cb) != 33 {
		t.Error("message sizes differ from the protocol")
	}
	return a, b
}

func TestHandshake(t *testing.T) {
	a, b := open(t)
	if a.Send.key != b.Recv.key || a.Recv.key != b.Send.key {
		t.Error("the two sides have different keys")
	}
	if a.Send.key == a.Recv.key {
		t.Error("both directions share a key")
	}
	if a.SealWords != b.SealWords || a.SealWords[0] == "" {
		t.Error("the seals differ")
	}
	c, _ := open(t)
	if c.Send.key == a.Send.key {
		t.Error("two sessions share a key")
	}
}

func TestLaneKeys(t *testing.T) {
	a, b := open(t)
	seen := map[[32]byte]bool{a.Send.key: true, a.Recv.key: true}
	for n := byte(1); n <= 4; n++ {
		as, ar := a.Lane("a", n)
		bs, br := b.Lane("b", n)
		if as.key != br.key || ar.key != bs.key {
			t.Error("the two sides have different keys for lane", n)
		}
		if seen[as.key] || seen[ar.key] || as.key == ar.key {
			t.Error("a key of lane", n, "is used twice")
		}
		seen[as.key], seen[ar.key] = true, true
		m, err := as.Seal(FilePart, []byte("part"))
		if err != nil || (len(m)-16)%256 != 0 {
			t.Error("not padded", len(m), err)
		}
		if typ, body, err := br.Open(m); err != nil || typ != FilePart || string(body) != "part" {
			t.Error(typ, body, err)
		}
	}
	a.Wipe()
	if a.lanes != [32]byte{} {
		t.Error("the lane secret is not wiped")
	}
	if s, _ := a.Lane("a", 1); s.key != [32]byte{} {
		t.Error("a wiped session gives lane keys")
	} else if _, err := s.Seal(Text, nil); err == nil {
		t.Error("a wiped session seals on a lane")
	}
}

func TestHandshakeFails(t *testing.T) {
	psk, other := make([]byte, 32), bytes.Repeat([]byte{1}, 32)

	t.Run("other passphrase", func(t *testing.T) {
		i, _ := NewInitiator(psk, channel)
		r := NewResponder(other, channel)
		hb, err := r.HandleHello(i.Hello())
		if err != nil {
			t.Fatal(err)
		}
		ca, err := i.HandleHello(hb)
		if err != nil {
			t.Fatal(err)
		}
		if _, s, err := r.HandleConfirm(ca); !errors.Is(err, ErrTamper) || s != nil {
			t.Error("b accepted", err)
		}
	})
	t.Run("other channel", func(t *testing.T) {
		i, _ := NewInitiator(psk, channel)
		r := NewResponder(psk, strings.Repeat("0", 64))
		hb, _ := r.HandleHello(i.Hello())
		ca, _ := i.HandleHello(hb)
		if _, _, err := r.HandleConfirm(ca); !errors.Is(err, ErrTamper) {
			t.Error("b accepted")
		}
	})
	// One changed bit anywhere in either hello must stop the session.
	for _, at := range []int{0, 1, 20, 33, 600} {
		i, _ := NewInitiator(psk, channel)
		r := NewResponder(psk, channel)
		ha := bytes.Clone(i.Hello())
		ha[at] ^= 1
		hb, err := r.HandleHello(ha)
		if err == nil {
			var ca []byte
			if ca, err = i.HandleHello(hb); err == nil {
				_, _, err = r.HandleConfirm(ca)
			}
		}
		if !errors.Is(err, ErrTamper) {
			t.Errorf("hello_a changed at %d: %v", at, err)
		}

		r = NewResponder(psk, channel)
		hb, _ = r.HandleHello(i.Hello())
		hb[at] ^= 1
		ca, err := i.HandleHello(hb)
		if err == nil {
			_, _, err = r.HandleConfirm(ca)
		}
		if !errors.Is(err, ErrTamper) {
			t.Errorf("hello_b changed at %d: %v", at, err)
		}
	}
	t.Run("sizes and order", func(t *testing.T) {
		i, _ := NewInitiator(psk, channel)
		for _, n := range []int{0, 1, 33, 1120, 1122} {
			if _, err := i.HandleHello(bytes.Repeat([]byte{1}, n)); !errors.Is(err, ErrTamper) {
				t.Error("hello_b of", n, err)
			}
			if _, err := NewResponder(psk, channel).HandleHello(bytes.Repeat([]byte{1}, n)); !errors.Is(err, ErrTamper) {
				t.Error("hello_a of", n, err)
			}
		}
		// All zero X25519 point.
		zero := bytes.Clone(i.Hello())
		clear(zero[1:33])
		if _, err := NewResponder(psk, channel).HandleHello(zero); !errors.Is(err, ErrTamper) {
			t.Error("zero point accepted", err)
		}
		if _, err := i.HandleConfirm(make([]byte, 33)); !errors.Is(err, ErrTamper) {
			t.Error("confirm before hello accepted")
		}
		if _, _, err := NewResponder(psk, channel).HandleConfirm(nil); !errors.Is(err, ErrTamper) {
			t.Error("confirm before hello accepted")
		}
	})
}

func TestRecords(t *testing.T) {
	a, b := open(t)
	for _, c := range []struct {
		typ  byte
		size int
		want int
	}{{Text, 0, 256}, {Text, 251, 256}, {Text, 252, 512}, {Text, 8192, 8448}, {Ping, 0, 256}, {FileChunk, 16388, 16393}} {
		body := bytes.Repeat([]byte{9}, c.size)
		key := a.Send.key
		m, err := a.Send.Seal(c.typ, body)
		if err != nil {
			t.Fatal(err)
		}
		if a.Send.key == key {
			t.Error("the key did not move on")
		}
		if len(m)-16 != c.want {
			t.Errorf("type %d with %d bytes: plaintext of %d, want %d", c.typ, c.size, len(m)-16, c.want)
		}
		typ, got, err := b.Recv.Open(m)
		if err != nil || typ != c.typ || !bytes.Equal(got, body) {
			t.Fatalf("%d %d bytes %v", typ, len(got), err)
		}
	}
	if _, err := a.Send.Seal(Text, make([]byte, maxPlain)); err == nil {
		t.Error("a record over the limit was sealed")
	}
}

func TestRecordsFail(t *testing.T) {
	replay := func(ms [][]byte) [][]byte { return [][]byte{ms[0], ms[0]} }
	swap := func(ms [][]byte) [][]byte { return [][]byte{ms[1], ms[0]} }
	drop := func(ms [][]byte) [][]byte { return [][]byte{ms[0], ms[2]} }
	flip := func(ms [][]byte) [][]byte { ms[0][3] ^= 1; return ms }
	for name, f := range map[string]func([][]byte) [][]byte{"replay": replay, "swap": swap, "drop": drop, "flip": flip} {
		a, b := open(t)
		var ms [][]byte
		for range 3 {
			m, _ := a.Send.Seal(Text, []byte("x"))
			ms = append(ms, m)
		}
		var err error
		for _, m := range f(ms) {
			if _, _, err = b.Recv.Open(m); err != nil {
				break
			}
		}
		if !errors.Is(err, ErrTamper) {
			t.Errorf("%s: %v", name, err)
		}
		if _, _, err := b.Recv.Open(ms[0]); err == nil {
			t.Errorf("%s: the cipher still works after a failure", name)
		}
		if b.Recv.key != [32]byte{} {
			t.Errorf("%s: the key is still there", name)
		}
	}
}

func TestRecordTruncated(t *testing.T) {
	m, _ := NewCipher([32]byte{1}).Seal(Text, []byte("hello"))
	for n := range len(m) {
		if _, _, err := NewCipher([32]byte{1}).Open(m[:n]); err == nil {
			t.Fatalf("%d bytes opened", n)
		}
	}
	if _, _, err := NewCipher([32]byte{1}).Open(make([]byte, maxPlain+17)); err == nil {
		t.Error("an oversized record opened")
	}
}

func TestCounterLimitAndWipe(t *testing.T) {
	c := NewCipher([32]byte{1})
	c.n = maxCounter
	if _, err := c.Seal(Text, nil); err == nil {
		t.Error("sealed past the last counter")
	}
	c = NewCipher([32]byte{1})
	c.Wipe()
	if _, err := c.Seal(Text, nil); err == nil || c.key != [32]byte{} {
		t.Error("a wiped cipher still works")
	}
}

func FuzzOpen(f *testing.F) {
	m, _ := NewCipher([32]byte{1}).Seal(Text, []byte("hello"))
	f.Add(m)
	f.Fuzz(func(t *testing.T, b []byte) {
		NewCipher([32]byte{1}).Open(b)
		OpenSignal(make([]byte, 32), "a", b)
		NewResponder(make([]byte, 32), channel).HandleHello(b)
	})
}
