// Package words holds the two 2048 word lists and everything done with them: new
// passphrases, checking typed ones, completing a prefix, and the four seal words.
package words

import (
	"crypto/rand"
	_ "embed"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
)

// The BIP39 English list, MIT licence, unchanged from
// https://raw.githubusercontent.com/bitcoin/bips/master/bip-0039/english.txt
//
//go:embed english.txt
var rawEnglish string

// The Indonesian list was picked by hand for this program, with the same rules.
// The candidates were the words of a dictionary list, ranked by how often they
// are used (see NOTICE for the licences):
//
//   - https://github.com/geovedi/indonesian-wordlist, public domain
//   - https://github.com/hermitdave/FrequencyWords, content/2018/id, CC BY-SA 4.0
//
// Never change a word in it: people with another version could not meet.
//
//go:embed indonesian.txt
var rawIndonesian string

// Count is the number of words in a passphrase.
const Count = 16

// List names one of the word lists.
type List uint8

// The word lists.
const (
	English List = iota
	Indonesian
)

var lists = [...][]string{English: strings.Fields(rawEnglish), Indonesian: strings.Fields(rawIndonesian)}

// Other returns the list that is not l.
func (l List) Other() List { return Indonesian - l }

func (l List) String() string { return [...]string{"English", "Indonesian"}[l] }

// UnknownError is a word that is in no list.
type UnknownError struct {
	Pos  int // counted from 1
	Word string
}

func (e *UnknownError) Error() string {
	return fmt.Sprintf("word %d, %q, is not in the word list", e.Pos, e.Word)
}

// MixedError means that the words come from two lists. List is the one most of
// them are in, and Word is the first that is not.
type MixedError struct {
	Pos  int // counted from 1
	Word string
	List List
}

func (e *MixedError) Error() string {
	return fmt.Sprintf("word %d, %q, is not in the %s list like the others, all 16 must come from one list", e.Pos, e.Word, e.List)
}

// CountError is a phrase that has not 16 words.
type CountError struct{ Got int }

func (e *CountError) Error() string {
	return fmt.Sprintf("a passphrase has %d words, this one has %d", Count, e.Got)
}

// New makes a passphrase of 16 random words of the list (176 bits).
func New(list List) (string, error) {
	var b [2 * Count]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("this computer could not make random words: %w", err)
	}
	out := make([]string, Count)
	for i := range out {
		// 2048 divides 65536, so keeping 11 bits has no bias.
		out[i] = lists[list][binary.BigEndian.Uint16(b[2*i:])&0x7ff]
	}
	clear(b[:])
	return strings.Join(out, " "), nil
}

// Normalize returns the phrase in lower case with single spaces and the list its
// words are in, or says what is wrong. When every word is in both lists the
// phrase is the same either way, and the list is prefer.
func Normalize(text string, prefer List) (phrase string, list List, err error) {
	got := strings.Fields(strings.ToLower(text))
	for i, w := range got[:min(len(got), Count)] {
		if !Has(English, w) && !Has(Indonesian, w) {
			return "", prefer, &UnknownError{i + 1, w}
		}
	}
	if len(got) != Count {
		return "", prefer, &CountError{len(got)}
	}
	list = Detect(got, prefer)
	for i, w := range got {
		if !Has(list, w) {
			return "", prefer, &MixedError{i + 1, w, list}
		}
	}
	return strings.Join(got, " "), list, nil
}

// Detect returns the list that has more of the words, or prefer when both have
// the same number.
func Detect(words []string, prefer List) List {
	lead := 0
	for _, w := range words {
		if Has(prefer, w) {
			lead++
		}
		if Has(prefer.Other(), w) {
			lead--
		}
	}
	if lead < 0 {
		return prefer.Other()
	}
	return prefer
}

// Has says whether word is in the list.
func Has(list List, word string) bool {
	_, ok := slices.BinarySearch(lists[list], word)
	return ok
}

// Complete returns every word of the list that starts with prefix, in order.
func Complete(list List, prefix string) []string {
	if prefix == "" {
		return nil
	}
	all := lists[list]
	i, _ := slices.BinarySearch(all, prefix)
	j := i
	for j < len(all) && strings.HasPrefix(all[j], prefix) {
		j++
	}
	return slices.Clone(all[i:j])
}

// Seal turns the first 44 bits into four words of the list, 11 bits each.
func Seal(list List, b [8]byte) [4]string {
	v := binary.BigEndian.Uint64(b[:])
	var out [4]string
	for i := range out {
		out[i] = lists[list][v>>(53-11*i)&0x7ff]
	}
	return out
}
