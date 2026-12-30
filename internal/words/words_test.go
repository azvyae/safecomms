package words

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	if len(list) != 2048 {
		t.Fatalf("%d words", len(list))
	}
	if !slices.IsSorted(list) {
		t.Error("not sorted")
	}
	ok := regexp.MustCompile(`^[a-z]{3,8}$`)
	seen := map[string]string{}
	for _, w := range list {
		if !ok.MatchString(w) {
			t.Errorf("odd word %q", w)
		}
		p := w[:min(4, len(w))]
		if other, dup := seen[p]; dup {
			t.Errorf("%q and %q share a prefix", w, other)
		}
		seen[p] = w
	}
}

func TestNew(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := New()
	if a == b {
		t.Error("two passphrases are the same")
	}
	if n, err := Normalize(a); err != nil || n != a {
		t.Errorf("Normalize(New()) = %q, %v", n, err)
	}
}

func TestNormalize(t *testing.T) {
	good := strings.TrimSpace(strings.Repeat("zoo ", 16))
	for _, c := range []struct{ in, want, err string }{
		{"  ZOO\t" + strings.Repeat("Zoo\r\n", 15), good, ""},
		{"zoo zoo", "", "has 2"},
		{good + " zoo", "", "has 17"},
		{"", "", "has 0"},
		{"zoo zooo able", "", `word 2, "zooo"`},
	} {
		got, err := Normalize(c.in)
		if got != c.want {
			t.Errorf("Normalize(%q) = %q", c.in, got)
		}
		if c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("Normalize(%q) error %v, want %q", c.in, err, c.err)
		}
	}
}

func TestComplete(t *testing.T) {
	if got := Complete("act"); !slices.Equal(got, []string{"act", "action", "actor", "actress", "actual"}) {
		t.Error(got)
	}
	if got := Complete("aban"); !slices.Equal(got, []string{"abandon"}) {
		t.Error(got)
	}
	if Complete("") != nil || len(Complete("zzz")) != 0 {
		t.Error("want nothing")
	}
}

func TestSeal(t *testing.T) {
	if got := Seal([8]byte{}); got != [4]string{"abandon", "abandon", "abandon", "abandon"} {
		t.Error(got)
	}
	if got := Seal([8]byte{255, 255, 255, 255, 255, 240, 0, 0}); got != [4]string{"zoo", "zoo", "zoo", "zoo"} {
		t.Error(got)
	}
	// 1, 2, 3, 4 as 11 bit numbers, then zeros.
	v := uint64(1)<<53 | 2<<42 | 3<<31 | 4<<20
	var b [8]byte
	for i := range b {
		b[i] = byte(v >> (56 - 8*i))
	}
	if got := Seal(b); got != [4]string{list[1], list[2], list[3], list[4]} {
		t.Error(got)
	}
}
