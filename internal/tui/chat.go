package tui

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"

	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/session"
)

type lineKind int

const (
	lineYou lineKind = iota
	lineThem
	lineNote
	lineError
)

// line is one entry of the conversation.
type line struct {
	kind    lineKind
	at      time.Time
	spans   []span // text
	file    *session.File
	number  int    // of a file
	state   string // of a file
	failed  bool
	preview string

	drawn []string // for this width, 0 when it must be drawn again
	width int
}

type chatState struct {
	conn    Chat
	path    string
	lanes   int
	seal    [4]string
	since   time.Time
	now     time.Time
	lines   []*line
	files   map[int]*line // by number
	items   Items
	input   textinput.Model
	scroll  int // lines up from the newest
	asked   bool
	burning bool
}

type (
	eventMsg struct {
		chat  Chat
		event session.Event
	}
	previewMsg struct {
		line    *line
		picture string
	}
	savedMsg struct {
		path string
		err  error
	}
)

func waitEvent(c Chat) tea.Cmd {
	return func() tea.Msg { return eventMsg{c, <-c.Events()} }
}

const labelWidth = 12 // "THEM 14:03  "

func (m *model) textWidth() int { return max(10, m.w-labelWidth-2) }

// add appends a line and keeps the view still when the person looks at older ones.
func (m *model) add(l *line) {
	l.at = time.Now()
	m.chat.lines = append(m.chat.lines, l)
	if m.chat.scroll > 0 {
		m.chat.scroll += len(m.draw(l))
	}
}

func (m *model) say(kind lineKind, text string) {
	style := m.theme.muted
	if kind == lineError {
		style = m.theme.red
	}
	m.add(&line{kind: kind, spans: []span{{text: media.Clean(text), style: style}}})
}

// message adds a text of either side, with its links numbered.
func (m *model) message(kind lineKind, text string) {
	text = media.Clean(text)
	var spans []span
	for _, address := range media.Links(text) {
		before, after, _ := strings.Cut(text, address)
		n := m.chat.items.Add(&Item{URL: address, Ready: true})
		spans = append(spans, span{text: before, style: m.theme.text},
			span{text: address, style: m.theme.amber.Underline(true), address: address},
			span{text: fmt.Sprintf(" [%d]", n), style: m.theme.muted})
		text = after
	}
	m.add(&line{kind: kind, spans: append(spans, span{text: text, style: m.theme.text})})
}

func (m *model) event(e session.Event) tea.Cmd {
	c := &m.chat
	switch e.Kind {
	case session.Text:
		m.message(lineThem, e.Text)
	case session.FileOffered, session.FileProgress, session.FileCompleted, session.FileFailed:
		return tea.Batch(m.fileEvent(e), waitEvent(c.conn))
	case session.LanesChanged:
		c.lanes = e.Lanes
	case session.YouBurned:
		m.end(m.lang.EndYou)
		return nil
	case session.PeerBurned:
		m.end(m.lang.EndThem)
		return nil
	case session.LinkLost:
		reason := m.lang.EndLost
		if e.Err != nil {
			reason += ": " + m.lang.Error(e.Err)
		}
		m.end(reason)
		return nil
	}
	return waitEvent(c.conn)
}

func (m *model) end(reason string) {
	m.forget()
	m.reason, m.screen = reason, screenEnded
}

func (m *model) fileEvent(e session.Event) tea.Cmd {
	c := &m.chat
	n := c.items.Track(e)
	l := c.files[n]
	if l == nil {
		l = &line{kind: lineThem, number: n}
		if e.File.Out {
			l.kind = lineYou
		}
		l.file = &e.File
		if c.files == nil {
			c.files = map[int]*line{}
		}
		c.files[n] = l
		m.add(l)
	}
	l.file, l.width = &e.File, 0
	percent := int64(0)
	if e.File.Size > 0 {
		percent = e.File.Done * 100 / e.File.Size
	}
	verb := m.lang.StateReceiving
	if e.File.Out {
		verb = m.lang.StateSending
	}
	switch e.Kind {
	case session.FileFailed:
		l.failed, l.state = true, m.lang.StateFailed
		switch {
		case errors.Is(e.Err, session.ErrByYou):
			l.state = m.lang.StateByYou
		case errors.Is(e.Err, session.ErrByThem):
			l.state = m.lang.StateByThem
		case e.Err != nil:
			l.state += ": " + media.Clean(m.lang.Error(e.Err))
		}
	case session.FileCompleted:
		if e.File.Out {
			l.state = m.lang.StateSent
			return nil
		}
		l.state = fmt.Sprintf("%s  /%s %d  /%s %d", m.lang.StateReady, m.lang.CmdOpen, l.number, m.lang.CmdSave, l.number)
		return m.preview(l, c.items.list[n-1])
	default:
		l.state = fmt.Sprintf("%s %d%%", verb, percent)
		if e.File.Rate > 0 {
			l.state += "  " + media.Size(e.File.Rate) + "/s"
		}
	}
	return nil
}

// preview draws a picture away from the screen loop.
func (m *model) preview(l *line, it *Item) tea.Cmd {
	draw := media.Preview
	switch m.theme.profile {
	case termenv.TrueColor:
	case termenv.ANSI256:
		draw = media.Preview256
	default:
		return nil
	}
	if m.opts.NoPreview || m.opts.ASCII {
		return nil
	}
	cols, rows := min(40, m.textWidth()), min(16, m.listHeight()-2)
	data, mime := it.Data, it.File.MIME
	return func() tea.Msg {
		if p, ok := draw(data, mime, cols, rows); ok {
			return previewMsg{l, p}
		}
		return nil
	}
}

func (m *model) savedFile(msg savedMsg) {
	if msg.err == nil {
		m.saved++
	}
	if m.screen != screenChat {
		return
	}
	if msg.err != nil {
		m.say(lineError, m.lang.Error(msg.err))
		return
	}
	m.say(lineNote, fmt.Sprintf(m.lang.Saved, msg.path))
}

func (m *model) updateChat(k tea.KeyMsg) tea.Cmd {
	c := &m.chat
	if c.burning {
		return nil
	}
	if k.Type == tea.KeyCtrlC {
		if c.asked {
			return m.burn()
		}
		c.asked = true
		return nil
	}
	c.asked = false
	page := max(1, m.listHeight()-1)
	switch k.Type {
	case tea.KeyPgUp:
		c.scroll = min(c.scroll+page, max(0, len(m.allLines())-m.listHeight()))
		return nil
	case tea.KeyPgDown:
		c.scroll = max(0, c.scroll-page)
		return nil
	case tea.KeyEnter:
		return m.enter()
	}
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(k)
	return cmd
}

func (m *model) burn() tea.Cmd {
	m.chat.burning = true
	conn := m.chat.conn
	return func() tea.Msg { conn.Burn(); return goneMsg{} }
}

func (m *model) enter() tea.Cmd {
	c := &m.chat
	text := strings.TrimSpace(c.input.Value())
	if text == "" {
		return nil
	}
	cmd, is, err := Parse(m.lang, text)
	if !is {
		if err := c.conn.SendText(text); err != nil {
			m.say(lineError, m.lang.Error(err))
			return nil // the text stays in the input
		}
		m.message(lineYou, text)
	}
	c.input.Reset()
	c.scroll = 0
	if !is {
		return nil
	}
	if err != nil {
		m.say(lineError, m.lang.Error(err))
		return nil
	}
	switch cmd.Name {
	case "help":
		for h := range strings.SplitSeq(m.lang.Help, "\n") {
			m.say(lineNote, h)
		}
	case "burn":
		return m.burn()
	case "send":
		if err := c.conn.SendFile(cmd.Path); err != nil {
			m.say(lineError, m.lang.Error(err))
		}
	case "cancel":
		if err := c.items.Cancel(cmd.N, c.conn.Cancel); err != nil {
			m.say(lineError, m.lang.Error(err))
		}
	case "open":
		address, err := c.items.Open(cmd.N)
		if err != nil {
			m.say(lineError, m.lang.Error(err))
			return nil
		}
		m.say(lineNote, fmt.Sprintf(m.lang.Opened, address))
	case "save":
		it, err := c.items.File(cmd.N)
		if err != nil {
			m.say(lineError, m.lang.Error(err))
			return nil
		}
		return func() tea.Msg {
			path, err := media.Save(cmd.Path, it.File.Name, it.Data)
			return savedMsg{path, err}
		}
	}
	return nil
}

// draw returns the screen lines of one entry.
func (m *model) draw(l *line) []string {
	if l.width == m.w {
		return l.drawn
	}
	t := m.theme
	label, style := "", t.muted
	switch l.kind {
	case lineYou:
		label = m.lang.LabelYou
	case lineThem:
		label, style = m.lang.LabelThem, t.strong
	case lineError:
		label, style = "!", t.red
	}
	var body []string
	if l.file == nil {
		body = t.flow(l.spans, m.textWidth())
	} else {
		var spans []span
		if l.number > 0 {
			spans = append(spans, span{text: fmt.Sprintf("[%d] ", l.number), style: t.muted})
		}
		state := t.muted
		if l.failed {
			state = t.red
		}
		spans = append(spans, span{text: l.file.Name, style: t.text}, span{text: "  " + media.Size(l.file.Size) + "  ", style: t.muted}, span{text: l.state, style: state})
		body = t.flow(spans, m.textWidth())
		if l.preview != "" {
			body = append(body, strings.Split(l.preview, "\n")...)
		}
	}
	head := style.Render(fmt.Sprintf("%-5s", label)) + t.dim.Render(l.at.Format("15:04"))
	out := make([]string, len(body))
	for i, b := range body {
		out[i] = " " + pad(head, labelWidth) + b
		head = ""
	}
	l.drawn, l.width = out, m.w
	return out
}

func (m *model) allLines() []string {
	var all []string
	for _, l := range m.chat.lines {
		all = append(all, m.draw(l)...)
	}
	return all
}

// listHeight is what the header (4), rule, input and status leave.
func (m *model) listHeight() int { return max(1, m.h-8) }

func (m *model) viewChat() string {
	t, l, c := m.theme, m.lang, &m.chat
	rule := t.dim.Render(strings.Repeat(t.rule, m.w))
	since := c.now.Sub(c.since).Round(time.Second)
	clock := fmt.Sprintf("%02d:%02d:%02d", int(since.Hours()), int(since.Minutes())%60, int(since.Seconds())%60)
	path := strings.ToUpper(l.Path(c.path))
	if c.lanes > 0 {
		path += "  " + fmt.Sprintf(l.Lanes, c.lanes)
	}
	lines := []string{
		m.strip(),
		spread(" "+t.strong.Render(l.ChannelOpen)+t.muted.Render("  "+path), t.muted.Render(clock+" "), m.w),
		spread(" "+t.muted.Render(l.Seal+"  ")+t.amber.Render(strings.Join(c.seal[:], " ")), t.dim.Render(l.SealSame+" "), m.w),
		rule,
	}
	all, height := m.allLines(), m.listHeight()
	c.scroll = max(0, min(c.scroll, len(all)-height))
	end := len(all) - c.scroll
	shown := all[max(0, end-height):end]
	lines = append(lines, shown...)
	for range height - len(shown) {
		lines = append(lines, "")
	}
	status := t.muted.Render(" /" + strings.Join([]string{l.CmdSend, l.CmdOpen, l.CmdSave, l.CmdCancel, l.CmdBurn, l.CmdHelp}, "  /"))
	right := t.dim.Render(l.Scroll + " ")
	switch {
	case c.burning:
		status = t.red.Render(" " + l.Burning)
	case c.asked:
		status = t.red.Render(" " + l.BurnAsk)
	case c.scroll > 0:
		status = t.amber.Render(" " + l.Older)
	}
	lines = append(lines, rule, " "+c.input.View(), rule, spread(status, right, m.w))
	return t.paint(lines, m.w, m.h)
}
