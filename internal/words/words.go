// Package words holds the 2048 word list and everything done with it: new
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
var raw string

// Count is the number of words in a passphrase.
const Count = 16

var list = strings.Fields(raw)

// New makes a passphrase of 16 random words (176 bits).
func New() (string, error) {
	var b [2 * Count]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("this computer could not make random words: %w", err)
	}
	out := make([]string, Count)
	for i := range out {
		// 2048 divides 65536, so keeping 11 bits has no bias.
		out[i] = list[binary.BigEndian.Uint16(b[2*i:])&0x7ff]
	}
	clear(b[:])
	return strings.Join(out, " "), nil
}

// Normalize returns the phrase in lower case with single spaces, or says what is wrong.
func Normalize(phrase string) (string, error) {
	got := strings.Fields(strings.ToLower(phrase))
	for i, w := range got {
		if i < Count && !Has(w) {
			return "", fmt.Errorf("word %d, %q, is not in the word list", i+1, w)
		}
	}
	if len(got) != Count {
		return "", fmt.Errorf("a passphrase has %d words, this one has %d", Count, len(got))
	}
	return strings.Join(got, " "), nil
}

// Has says whether word is in the list.
func Has(word string) bool {
	_, ok := slices.BinarySearch(list, word)
	return ok
}

// Complete returns every word that starts with prefix, in order.
func Complete(prefix string) []string {
	if prefix == "" {
		return nil
	}
	i, _ := slices.BinarySearch(list, prefix)
	j := i
	for j < len(list) && strings.HasPrefix(list[j], prefix) {
		j++
	}
	return slices.Clone(list[i:j])
}

// Seal turns the first 44 bits into four words, 11 bits each.
func Seal(b [8]byte) [4]string {
	v := binary.BigEndian.Uint64(b[:])
	var out [4]string
	for i := range out {
		out[i] = list[v>>(53-11*i)&0x7ff]
	}
	return out
}
