package words

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestLists(t *testing.T) {
	forms := [...]*regexp.Regexp{English: regexp.MustCompile(`^[a-z]{3,8}$`), Indonesian: regexp.MustCompile(`^[a-z]{4,8}$`)}
	for l, list := range lists {
		name := List(l).String()
		if len(list) != 2048 {
			t.Fatalf("%s: %d words", name, len(list))
		}
		if !slices.IsSorted(list) {
			t.Error(name, "is not sorted")
		}
		seen := map[string]string{}
		for _, w := range list {
			if !forms[l].MatchString(w) {
				t.Errorf("%s: odd word %q", name, w)
			}
			p := w[:min(4, len(w))]
			if other, dup := seen[p]; dup {
				t.Errorf("%s: %q and %q share a prefix", name, w, other)
			}
			seen[p] = w
		}
	}
	if English.Other() != Indonesian || Indonesian.Other() != English {
		t.Error("Other")
	}
}

func TestNew(t *testing.T) {
	for _, l := range []List{English, Indonesian} {
		a, err := New(l)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := New(l)
		if a == b {
			t.Error("two passphrases are the same")
		}
		if n, got, err := Normalize(a, l.Other()); err != nil || n != a || got != l {
			t.Errorf("Normalize(New(%s)) = %q, %s, %v", l, n, got, err)
		}
	}
}

func TestNormalize(t *testing.T) {
	good := strings.TrimSpace(strings.Repeat("zoo ", 16))
	baik := strings.TrimSpace(strings.Repeat("zona ", 16))
	both := strings.TrimSpace(strings.Repeat("radio planet ", 8))
	for _, c := range []struct {
		in     string
		prefer List
		want   string
		list   List
		err    string
	}{
		{"  ZOO\t" + strings.Repeat("Zoo\r\n", 15), Indonesian, good, English, ""},
		{" Zona\n" + strings.Repeat("ZONA  ", 15), English, baik, Indonesian, ""},
		{both, English, both, English, ""},
		{both, Indonesian, both, Indonesian, ""},
		{"zoo zoo", English, "", 0, "has 2"},
		{"zoo zona", English, "", 0, "has 2"},
		{good + " zoo", English, "", 0, "has 17"},
		{"", English, "", 0, "has 0"},
		{"zoo zooo able", English, "", 0, `word 2, "zooo"`},
		{strings.Replace(good, "zoo zoo", "zoo zona", 1), Indonesian, "", 0, `word 2, "zona", is not in the English list`},
		{"zoo able " + strings.Repeat("zona ", 14), English, "", 0, `word 1, "zoo", is not in the Indonesian list`},
		{"radio zoo " + strings.Repeat("zona ", 14), English, "", 0, `word 2, "zoo", is not in the Indonesian list`},
		{strings.Repeat("zoo zona ", 8), Indonesian, "", 0, `word 1, "zoo", is not in the Indonesian list`},
	} {
		got, list, err := Normalize(c.in, c.prefer)
		if got != c.want || (c.err == "") != (err == nil) || (err == nil && list != c.list) {
			t.Errorf("Normalize(%q, %s) = %q, %s, %v", c.in, c.prefer, got, list, err)
		}
		if c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("Normalize(%q) error %v, want %q", c.in, err, c.err)
		}
	}
	_, _, err := Normalize(strings.Repeat("zona ", 15)+"zoo", English)
	var mixed *MixedError
	if !errors.As(err, &mixed) || *mixed != (MixedError{16, "zoo", Indonesian}) {
		t.Error(err)
	}
}

func TestComplete(t *testing.T) {
	if got := Complete(English, "act"); !slices.Equal(got, []string{"act", "action", "actor", "actress", "actual"}) {
		t.Error(got)
	}
	if got := Complete(English, "aban"); !slices.Equal(got, []string{"abandon"}) {
		t.Error(got)
	}
	if got := Complete(Indonesian, "zam"); !slices.Equal(got, []string{"zamrud"}) {
		t.Error(got)
	}
	if Complete(English, "") != nil || len(Complete(English, "zzz")) != 0 || len(Complete(Indonesian, "zoo")) != 0 {
		t.Error("want nothing")
	}
}

func TestSeal(t *testing.T) {
	for l, list := range lists {
		l := List(l)
		first, last := list[0], list[2047]
		if got := Seal(l, [8]byte{}); got != [4]string{first, first, first, first} {
			t.Error(got)
		}
		if got := Seal(l, [8]byte{255, 255, 255, 255, 255, 240, 0, 0}); got != [4]string{last, last, last, last} {
			t.Error(got)
		}
		// 1, 2, 3, 4 as 11 bit numbers, then zeros.
		v := uint64(1)<<53 | 2<<42 | 3<<31 | 4<<20
		var b [8]byte
		for i := range b {
			b[i] = byte(v >> (56 - 8*i))
		}
		if got := Seal(l, b); got != [4]string{list[1], list[2], list[3], list[4]} {
			t.Error(got)
		}
	}
}
