package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/azvyae/safecomms/internal/media"
)

// theme is the look: black, one amber, greys, and red for burn and errors.
type theme struct {
	profile                         termenv.Profile
	text, muted, dim, amber, strong lipgloss.Style
	red                             lipgloss.Style
	base                            string // sets our colours again after every reset
	rule                            string
	links                           bool // OSC 8
}

func newTheme(p termenv.Profile, ascii bool) theme {
	r := lipgloss.NewRenderer(nil)
	r.SetColorProfile(p)
	c := func(hex string) lipgloss.Style { return r.NewStyle().Foreground(lipgloss.Color(hex)) }
	t := theme{
		profile: p,
		text:    c("#D8D8D8"), muted: c("#8F8F8F"), dim: c("#707070"),
		amber: c("#FFB000"), strong: c("#FFB000").Bold(true), red: c("#FF5F56"),
		rule: "\u2500", links: !ascii,
	}
	if ascii {
		t.rule = "-"
	}
	if p != termenv.Ascii {
		t.base = termenv.CSI + p.Color("#080808").Sequence(true) + "m" + termenv.CSI + p.Color("#D8D8D8").Sequence(false) + "m"
	}
	return t
}

// paint makes a full screen of w x h out of lines, on our background.
func (t theme) paint(lines []string, w, h int) string {
	var b strings.Builder
	for i := range h {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		line = ansi.Truncate(line, w, "")
		pad := strings.Repeat(" ", max(0, w-ansi.StringWidth(line)))
		if i > 0 {
			b.WriteByte('\n')
		}
		if t.base == "" {
			b.WriteString(line + pad)
			continue
		}
		b.WriteString(t.base + strings.ReplaceAll(line, "\x1b[0m", "\x1b[0m"+t.base) + pad + "\x1b[0m")
	}
	return b.String()
}

// spread puts left and right at the two ends of a line of width w.
func spread(left, right string, w int) string {
	gap := w - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < 1 {
		return left
	}
	return left + strings.Repeat(" ", gap) + right
}

// span is a piece of text with one look. address makes it a link.
type span struct {
	text    string
	style   lipgloss.Style
	address string
}

func (t theme) render(s span) string {
	out := s.style.Render(s.text)
	if s.address != "" && t.links {
		return media.Hyperlink(s.address, out)
	}
	return out
}

// flow wraps spans to width w. Every line closes its own colours and links.
func (t theme) flow(spans []span, w int) []string {
	w = max(w, 1)
	var lines []string
	var line strings.Builder
	used := 0
	newline := func() {
		lines = append(lines, line.String())
		line.Reset()
		used = 0
	}
	for _, s := range spans {
		for rest := s.text; rest != ""; {
			word := rest
			space := rest[0] == ' '
			if i := strings.IndexFunc(rest, func(r rune) bool { return (r == ' ') != space }); i > 0 {
				word = rest[:i]
			}
			rest = rest[len(word):]
			n := ansi.StringWidth(word)
			if used+n > w && used > 0 {
				newline()
				if space {
					continue
				}
			}
			for n > w { // longer than a whole line
				head := ansi.Truncate(word, w, "")
				if head == "" {
					head = string([]rune(word)[:1])
				}
				line.WriteString(t.render(span{head, s.style, s.address}))
				newline()
				word = word[len(head):]
				n = ansi.StringWidth(word)
			}
			if word != "" {
				line.WriteString(t.render(span{word, s.style, s.address}))
				used += n
			}
		}
	}
	if used > 0 || len(lines) == 0 {
		newline()
	}
	return lines
}
