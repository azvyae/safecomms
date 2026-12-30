// Package media makes what the other side sent safe to show and open: clean
// text, links, picture previews, file names and the viewer on 127.0.0.1.
package media

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Clean removes everything that could steer a terminal: escape sequences,
// control characters and text direction overrides. A line break becomes a space.
func Clean(text string) string {
	rs := []rune(strings.ToValidUTF8(text, "\uFFFD"))
	var b strings.Builder
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; {
		case r == '\n' || r == '\t' || r == '\u2028' || r == '\u2029':
			b.WriteByte(' ')
		case r == 0x1b || (r >= 0x80 && r <= 0x9f):
			i += sequence(rs[i:]) - 1
		case unicode.IsControl(r), r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// sequence returns how many runes the escape sequence at the start of rs has.
// One that never ends counts as its first characters only.
func sequence(rs []rune) int {
	kind, n := rs[0], 1
	if kind == 0x1b {
		if len(rs) == 1 || rs[1] < 0x20 || rs[1] > 0x7e {
			return 1
		}
		kind, n = rs[1]+0x40, 2 // ESC [ is the same as 0x9b, and so on
	}
	switch kind {
	case 0x9b: // CSI: parameters, then one final character
		for i := n; i < len(rs); i++ {
			if rs[i] >= 0x40 && rs[i] <= 0x7e {
				return i + 1
			}
			if rs[i] < 0x20 || rs[i] > 0x7e {
				return i
			}
		}
		return len(rs)
	case 0x9d, 0x90, 0x98, 0x9e, 0x9f: // OSC, DCS, SOS, PM, APC: up to BEL or ST
		for i := n; i < len(rs); i++ {
			if rs[i] == 0x07 || rs[i] == 0x9c {
				return i + 1
			}
			if rs[i] == 0x1b && i+1 < len(rs) && rs[i+1] == '\\' {
				return i + 2
			}
		}
	}
	if n == 2 && rs[1] <= 0x2f { // ESC, intermediates, final
		for n < len(rs) && rs[n] >= 0x20 && rs[n] <= 0x2f {
			n++
		}
		if n < len(rs) && rs[n] >= 0x30 && rs[n] <= 0x7e {
			n++
		}
	}
	return n
}

var linkForm = regexp.MustCompile(`(?i)\bhttps?://[^\s<>"]+`)

// Links finds the http and https addresses in clean text, in order.
func Links(text string) []string {
	var out []string
	for _, m := range linkForm.FindAllString(text, -1) {
		m = strings.TrimRight(m, ".,;:!?'*_")
		for _, p := range []string{"()", "[]", "{}"} {
			for strings.HasSuffix(m, p[1:]) && strings.Count(m, p[1:]) > strings.Count(m, p[:1]) {
				m = strings.TrimRight(m[:len(m)-1], ".,;:!?'*_")
			}
		}
		if webURL(m) {
			out = append(out, m)
		}
	}
	return out
}

func webURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Hostname() != "" && (strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https"))
}

// Hyperlink makes label clickable in terminals that know OSC 8.
func Hyperlink(address, label string) string {
	var b strings.Builder
	for _, c := range []byte(address) {
		if c <= 0x20 || c > 0x7e {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return "\x1b]8;;" + b.String() + "\x1b\\" + label + "\x1b]8;;\x1b\\"
}

var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\..*)?$`)

// CleanName reduces a file name from the other side to a harmless base name
// that works on every system.
func CleanName(name string) string {
	name = Clean(name)
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"|?*`, r) {
			return '_'
		}
		return r
	}, name)
	name = strings.TrimRight(strings.TrimLeft(name, " .-"), " .")
	const limit = 150
	if len(name) > limit {
		ext := ""
		if i := strings.LastIndexByte(name, '.'); i > 0 && len(name)-i <= 20 {
			ext = name[i:]
		}
		cut := limit - len(ext)
		for !utf8.RuneStart(name[cut]) {
			cut--
		}
		name = strings.TrimRight(name[:cut], " .") + ext
	}
	if name == "" {
		return "file"
	}
	if reserved.MatchString(name) {
		return "_" + name
	}
	return name
}

// Size writes a number of bytes for people.
func Size(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
}
