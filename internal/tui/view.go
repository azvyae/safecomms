package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/session"
)

const (
	minWidth, minHeight = 60, 18
	blockWidth          = 74
)

func pad(s string, w int) string {
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

func (m *model) strip() string {
	return spread(" "+m.theme.strong.Render("SAFECOMMS")+m.theme.muted.Render(" // TWO PARTIES // NO RECORD"), m.theme.dim.Render(m.opts.Version+" "), m.w)
}

func (m *model) View() string {
	t := m.theme
	if m.w == 0 || m.h == 0 {
		return ""
	}
	if m.w < minWidth || m.h < minHeight {
		return t.paint([]string{t.amber.Render("SAFECOMMS"), fmt.Sprintf("Make this window at least %d x %d.", minWidth, minHeight)}, m.w, m.h)
	}
	var body []string
	var keys string
	switch m.screen {
	case screenHome:
		body, keys = m.viewHome(), "N NEW WORDS   J ENTER WORDS   Q QUIT"
	case screenNew:
		body, keys = m.viewNew(), "ENTER CONNECT   R OTHER WORDS   ESC BACK"
	case screenEntry:
		body, keys = m.viewEntry(), "SPACE NEXT WORD   ARROWS MOVE   CTRL+U CLEAR   ESC BACK"
	case screenConnect:
		body, keys = m.viewConnect(), "ESC STOP"
		if m.err != nil {
			keys = "ENTER TRY AGAIN WITH THE SAME WORDS   ESC HOME"
		}
	case screenChat:
		return m.viewChat()
	case screenEnded:
		body, keys = m.viewEnded(), "ANY KEY CLOSES THIS SCREEN"
	}

	rule := t.dim.Render(strings.Repeat(t.rule, m.w))
	room := m.h - 4
	left := strings.Repeat(" ", max(1, (m.w-blockWidth)/2))
	lines := []string{m.strip(), rule}
	for range max(0, (room-len(body))/3) {
		lines = append(lines, "")
	}
	for _, b := range body {
		lines = append(lines, left+b)
	}
	for len(lines) < m.h-2 {
		lines = append(lines, "")
	}
	status := t.muted.Render(" " + keys)
	if m.notice != "" {
		status = t.red.Render(" " + m.notice)
	}
	return t.paint(append(lines[:m.h-2], rule, status), m.w, m.h)
}

func (m *model) viewHome() []string {
	t := m.theme
	lines := []string{
		t.strong.Render("S A F E C O M M S"),
		"",
		t.text.Render("A direct, encrypted line between two people who know the same 16 words."),
		t.muted.Render("No account. No history. When it closes, it is gone."),
		"",
		"",
	}
	for i, c := range [][3]string{
		{"N", "MAKE NEW WORDS", "You start. Give the 16 words to the other person."},
		{"J", "ENTER WORDS", "You already have 16 words from the other person."},
		{"Q", "QUIT", "Close SafeComms."},
	} {
		mark, name := "  ", t.text
		if i == m.choice {
			mark, name = t.strong.Render("> "), t.strong
		}
		lines = append(lines, mark+pad(t.amber.Render(c[0])+"  "+name.Render(c[1]), 21)+t.muted.Render(c[2]), "")
	}
	return lines
}

func (m *model) viewNew() []string {
	t := m.theme
	all := strings.Fields(m.fresh)
	lines := []string{t.strong.Render("YOUR 16 WORDS"), ""}
	if len(all) == 16 {
		lines = append(lines, grid(func(i int) string {
			return t.dim.Render(fmt.Sprintf("%02d ", i+1)) + t.text.Bold(true).Render(all[i])
		})...)
	}
	return append(lines, "",
		t.text.Render("Give them to the other person face to face or on a call."),
		t.red.Render("Never in a chat app or an email.")+t.text.Render(" Whoever has the words can take the place"),
		t.text.Render("of one of you."),
		"",
		t.amber.Render("WHEN BOTH ARE READY, PRESS ENTER."),
		t.muted.Render("The channel waits 30 seconds for the other side."))
}

func (m *model) viewConnect() []string {
	t := m.theme
	steps := []struct {
		stage session.Stage
		label string
	}{
		{session.Deriving, "DERIVING KEYS"},
		{session.Contacting, "CONTACTING RENDEZVOUS"},
		{session.Waiting, "WAITING FOR THE OTHER SIDE"},
		{session.Connecting, "DIRECT PATH"},
		{session.Handshake, "HANDSHAKE X25519 + ML-KEM-768"},
	}
	lines := []string{t.strong.Render("OPENING THE CHANNEL"), ""}
	current := 0
	for i, s := range steps {
		if m.stage >= s.stage {
			current = i
		}
	}
	for i, s := range steps {
		mark, label := t.dim.Render("[    ]"), t.dim.Render(s.label)
		switch {
		case i < current:
			mark, label = t.muted.Render("[ OK ]"), t.muted.Render(s.label)
		case i == current && m.err != nil:
			mark, label = t.red.Render("[FAIL]"), t.red.Render(s.label)
		case i == current:
			mark, label = t.strong.Render("[ .. ]"), t.strong.Render(s.label)
			if s.stage == session.Waiting {
				label += t.amber.Render(fmt.Sprintf("  00:%02d", m.left))
			}
		}
		lines = append(lines, mark+"  "+label)
	}
	lines = append(lines, "")
	if m.err != nil {
		text := media.Clean(m.err.Error())
		if text != "" {
			text = strings.ToUpper(text[:1]) + text[1:] + "."
		}
		w := min(blockWidth, m.w-2)
		lines = append(lines, t.flow([]span{{text: text, style: t.red}}, w)...)
		if hint := session.Hint(m.err); hint != "" {
			lines = append(lines, "")
			lines = append(lines, t.flow([]span{{text: hint, style: t.text}}, w)...)
		}
	}
	return lines
}

func (m *model) viewEnded() []string {
	t := m.theme
	lines := append([]string{t.strong.Render("CHANNEL CLOSED"), ""}, t.flow([]span{{text: media.Clean(m.reason), style: t.red}}, min(blockWidth, m.w-2))...)
	lines = append(lines, "", t.text.Render("The keys are wiped. SafeComms kept nothing."))
	if m.saved > 0 {
		lines = append(lines, t.muted.Render("Files you wrote with /save are still where you put them."))
	}
	return lines
}
