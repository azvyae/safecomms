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
	return spread(" "+m.theme.strong.Render("SAFECOMMS")+m.theme.muted.Render(m.lang.Tagline), m.theme.dim.Render(m.opts.Version+" "), m.w)
}

func (m *model) View() string {
	t, l := m.theme, m.lang
	if m.w == 0 || m.h == 0 {
		return ""
	}
	if m.w < minWidth || m.h < minHeight {
		return t.paint([]string{t.amber.Render("SAFECOMMS"), fmt.Sprintf(l.TooSmall, minWidth, minHeight)}, m.w, m.h)
	}
	var body []string
	var keys string
	switch m.screen {
	case screenHome:
		body, keys = m.viewHome(), l.KeysHome
	case screenNew:
		body, keys = m.viewNew(), l.KeysNew
	case screenEntry:
		body, keys = m.viewEntry(), l.KeysEntry
	case screenConnect:
		body, keys = m.viewConnect(), l.KeysConnect
		if m.err != nil {
			keys = l.KeysRetry
		}
	case screenChat:
		return m.viewChat()
	case screenEnded:
		body, keys = m.viewEnded(), l.KeysEnded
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
	t, l := m.theme, m.lang
	lines := []string{
		t.strong.Render("S A F E C O M M S"),
		"",
		t.text.Render(l.HomeLead),
		t.muted.Render(l.HomeNote),
		"",
	}
	for i, c := range [][3]string{
		{"N", l.HomeNew, l.HomeNewWhat},
		{"J", l.HomeJoin, l.HomeJoinWhat},
		{"L", l.HomeLang, l.HomeLangWhat},
		{"Q", l.HomeQuit, l.HomeQuitWhat},
	} {
		mark, name := "  ", t.text
		if i == m.choice {
			mark, name = t.strong.Render("> "), t.strong
		}
		lines = append(lines, mark+pad(t.amber.Render(c[0])+"  "+name.Render(c[1]), 21)+t.muted.Render(c[2]), "")
	}
	return append(lines, t.dim.Render(l.HomeLangNote))
}

func (m *model) viewNew() []string {
	t, l := m.theme, m.lang
	all := strings.Fields(m.fresh)
	lines := []string{t.strong.Render(l.NewTitle), ""}
	if len(all) == 16 {
		lines = append(lines, grid(func(i int) string {
			return t.dim.Render(fmt.Sprintf("%02d ", i+1)) + t.text.Bold(true).Render(all[i])
		})...)
	}
	return append(lines, "",
		t.text.Render(l.NewGive),
		t.red.Render(l.NewNever)+t.text.Render(l.NewWhy),
		t.text.Render(l.NewWhy2),
		"",
		t.amber.Render(l.NewReady),
		t.muted.Render(l.NewWait))
}

func (m *model) viewConnect() []string {
	t, l := m.theme, m.lang
	steps := []struct {
		stage session.Stage
		label string
	}{
		{session.Deriving, l.StepKeys},
		{session.Contacting, l.StepContact},
		{session.Waiting, l.StepWait},
		{session.Connecting, l.StepPath},
		{session.Handshake, l.StepHandshake},
	}
	lines := []string{t.strong.Render(l.ConnectTitle), ""}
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
			mark, label = t.muted.Render(l.MarkOK), t.muted.Render(s.label)
		case i == current && m.err != nil:
			mark, label = t.red.Render(l.MarkFail), t.red.Render(s.label)
		case i == current:
			mark, label = t.strong.Render("[ .. ]"), t.strong.Render(s.label)
			if s.stage == session.Waiting {
				label += t.amber.Render(fmt.Sprintf("  00:%02d", m.left))
			}
		}
		lines = append(lines, pad(mark, 8)+label)
	}
	lines = append(lines, "")
	if m.err != nil {
		text := media.Clean(l.Error(m.err))
		if text != "" {
			text = strings.ToUpper(text[:1]) + text[1:] + "."
		}
		w := min(blockWidth, m.w-2)
		lines = append(lines, t.flow([]span{{text: text, style: t.red}}, w)...)
		if hint := l.Hint(m.err); hint != "" {
			lines = append(lines, "")
			lines = append(lines, t.flow([]span{{text: hint, style: t.text}}, w)...)
		}
	}
	return lines
}

func (m *model) viewEnded() []string {
	t, l := m.theme, m.lang
	lines := append([]string{t.strong.Render(l.EndTitle), ""}, t.flow([]span{{text: media.Clean(m.reason), style: t.red}}, min(blockWidth, m.w-2))...)
	lines = append(lines, "", t.text.Render(l.EndWiped))
	if m.saved > 0 {
		lines = append(lines, t.muted.Render(l.EndSaved))
	}
	return lines
}
