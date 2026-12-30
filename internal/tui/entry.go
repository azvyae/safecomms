package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/azvyae/safecomms/internal/words"
)

// entry is the 16 slots a passphrase is typed into.
type entry struct {
	list  words.List
	slots [words.Count]string
	cur   int
}

// ghost is the rest of the only word that starts like slot i, or "".
func (e *entry) ghost(i int) string {
	if all := words.Complete(e.list, e.slots[i]); len(all) == 1 {
		return all[0][len(e.slots[i]):]
	}
	return ""
}

// bad says that no word starts like slot i, or that a slot left behind is no word.
func (e *entry) bad(i int) bool {
	s := e.slots[i]
	return s != "" && (len(words.Complete(e.list, s)) == 0 || (i != e.cur && !words.Has(e.list, s)))
}

// accept completes the current slot and says whether it now holds a word.
func (e *entry) accept() bool {
	e.slots[e.cur] += e.ghost(e.cur)
	return words.Has(e.list, e.slots[e.cur])
}

func (e *entry) complete() bool {
	for _, s := range e.slots {
		if !words.Has(e.list, s) {
			return false
		}
	}
	return true
}

func (e *entry) phrase() string { return strings.Join(e.slots[:], " ") }

// next moves to the following slot that still needs a word, else stays.
func (e *entry) next() {
	for d := 1; d <= words.Count; d++ {
		if i := (e.cur + d) % words.Count; !words.Has(e.list, e.slots[i]) {
			e.cur = i
			return
		}
	}
}

func (e *entry) typed(r rune) {
	if r = unicode.ToLower(r); r >= 'a' && r <= 'z' && len(e.slots[e.cur]) < 12 {
		e.slots[e.cur] += string(r)
	}
}

// paste fills the slots. Numbers, as in "1. word", are skipped. A whole
// passphrase brings its list with it.
func (e *entry) paste(text string) {
	var got []string
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len(w) > 12 {
			w = "?" // too long for any word, shown as wrong
		}
		got = append(got, w)
	}
	if len(got) >= words.Count {
		e.cur = 0
		e.list = words.Detect(got[:words.Count], e.list)
	}
	for _, w := range got {
		e.slots[e.cur] = w
		if e.cur == words.Count-1 {
			break
		}
		e.cur++
	}
	for i := range e.slots {
		if e.bad(i) {
			e.cur = i
			return
		}
	}
}

func (m *model) updateEntry(k tea.KeyMsg) tea.Cmd {
	e := &m.entry
	m.notice = ""
	switch k.Type {
	case tea.KeyEsc:
		*e = entry{}
		m.screen = screenHome
	case tea.KeySpace, tea.KeyTab, tea.KeyEnter:
		if k.Type == tea.KeyEnter && e.complete() {
			phrase := e.phrase()
			return m.connect(phrase, e.list)
		}
		switch {
		case e.accept():
			e.next()
		case e.slots[e.cur] == "":
		case len(words.Complete(e.list, e.slots[e.cur])) > 1:
			m.notice = fmt.Sprintf(m.lang.WordMany, strings.ToUpper(e.slots[e.cur]))
		case len(words.Complete(e.list.Other(), e.slots[e.cur])) == 1 || words.Has(e.list.Other(), e.slots[e.cur]):
			m.notice = fmt.Sprintf(m.lang.WordOther, m.lang.ListName(e.list.Other()))
		default:
			m.notice = m.lang.WordUnknown
		}
	case tea.KeyBackspace, tea.KeyCtrlH:
		if s := e.slots[e.cur]; s != "" {
			e.slots[e.cur] = s[:len(s)-1]
		} else if e.cur > 0 {
			e.cur--
		}
	case tea.KeyCtrlU:
		*e = entry{list: e.list}
	case tea.KeyCtrlL:
		e.list = e.list.Other()
	case tea.KeyLeft, tea.KeyShiftTab:
		e.cur = max(0, e.cur-1)
	case tea.KeyRight:
		e.cur = min(words.Count-1, e.cur+1)
	case tea.KeyUp:
		e.cur = max(e.cur%4, e.cur-4)
	case tea.KeyDown:
		e.cur = min(words.Count-4+e.cur%4, e.cur+4)
	case tea.KeyRunes:
		text := string(k.Runes)
		if k.Paste || strings.ContainsAny(text, " \t\r\n") {
			e.paste(text)
			break
		}
		for _, r := range k.Runes {
			e.typed(r)
		}
	}
	return nil
}

func (m *model) viewEntry() []string {
	t, l, e := m.theme, m.lang, &m.entry
	lines := []string{
		t.strong.Render(l.EntryTitle),
		"",
		t.muted.Render(l.EntryHow),
		t.muted.Render(l.EntryPaste),
		"",
	}
	lines = append(lines, grid(func(i int) string {
		num := t.dim.Render(fmt.Sprintf("%02d ", i+1))
		word := e.slots[i]
		switch {
		case e.bad(i):
			num, word = t.red.Render(fmt.Sprintf("%02d ", i+1)), t.red.Render(word+"!")
		case i == e.cur:
			word = t.strong.Render(word)
		default:
			word = t.text.Render(word)
		}
		if i != e.cur {
			return " " + num + word
		}
		ghost := e.ghost(i)
		if ghost != "" {
			ghost = t.dim.Render("(" + ghost + ")")
		}
		return t.strong.Render(">") + num + word + t.strong.Render("_") + ghost
	})...)
	have := 0
	for _, s := range e.slots {
		if words.Has(e.list, s) {
			have++
		}
	}
	lines = append(lines, "")
	if e.complete() {
		lines = append(lines, t.amber.Render(l.EntryReady),
			t.muted.Render(l.EntryWithin))
	} else {
		lines = append(lines, t.muted.Render(fmt.Sprintf(l.EntryCount, have)),
			t.dim.Render(fmt.Sprintf(l.EntryList, l.ListName(e.list))))
	}
	return lines
}

// grid lays 16 cells out as 4 x 4.
func grid(cell func(int) string) []string {
	var out []string
	for row := range 4 {
		line := ""
		for col := range 4 {
			line += pad(cell(row*4+col), 18)
		}
		out = append(out, line)
		if row < 3 {
			out = append(out, "")
		}
	}
	return out
}
