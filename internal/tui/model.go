package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"

	"github.com/azvyae/safecomms/internal/lang"
	"github.com/azvyae/safecomms/internal/session"
	"github.com/azvyae/safecomms/internal/words"
)

// Chat is an open session, as far as the screen needs it.
type Chat interface {
	SendText(string) error
	SendFile(string) error
	Cancel(out bool, id uint32) error
	Burn()
	Events() <-chan session.Event
	Path() string
	Seal() [4]string
}

// Options of Run.
type Options struct {
	// Open meets the other side. list is for a phrase that is in both lists.
	Open      func(ctx context.Context, phrase string, list words.List, onStage func(session.Stage, int)) (Chat, error)
	OpenURL   func(string) error
	NoPreview bool
	ASCII     bool
	Profile   termenv.Profile
	Version   string
	Lang      *lang.Language // to start in
}

type screen int

const (
	screenHome screen = iota
	screenNew
	screenEntry
	screenConnect
	screenChat
	screenEnded
)

type model struct {
	opts   Options
	theme  theme
	lang   *lang.Language
	w, h   int
	screen screen
	notice string

	choice int
	fresh  string // the 16 new words
	entry  entry

	phrase string     // being connected, kept for a retry
	list   words.List // of phrase
	gen    int        // number of the attempt, to ignore late messages of older ones
	cancel context.CancelFunc
	stages chan stageMsg
	stage  session.Stage
	left   int
	err    error

	chat chatState

	reason string
	saved  int
}

type (
	tickMsg  time.Time
	stageMsg struct {
		gen   int
		stage session.Stage
		left  int
	}
	openedMsg struct {
		gen  int
		chat Chat
		err  error
	}
	goneMsg struct{}
)

func newModel(opts Options) *model {
	m := &model{opts: opts, theme: newTheme(opts.Profile, opts.ASCII)}
	in := textinput.New()
	in.Prompt = "> "
	in.PromptStyle, in.TextStyle, in.PlaceholderStyle = m.theme.strong, m.theme.text, m.theme.dim
	in.Cursor.Style, in.Cursor.TextStyle = m.theme.amber, m.theme.text
	in.Cursor.SetMode(cursor.CursorStatic)
	in.CharLimit = session.MaxText
	in.Focus()
	m.chat.input = in
	m.speak(opts.Lang)
	return m
}

// speak changes the language, for this run only.
func (m *model) speak(l *lang.Language) {
	m.lang = l
	m.chat.input.Placeholder = l.Placeholder
}

// Run shows the interface until the person leaves.
func Run(opts Options) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP)
	defer stop()
	m := newModel(opts)
	_, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(ctx)).Run()
	m.leave()
	// Nothing may stay in the scrollback.
	fmt.Fprint(os.Stdout, "\x1b[3J\x1b[2J\x1b[H")
	if errors.Is(err, tea.ErrProgramKilled) || errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}

// leave ends whatever still runs. It is safe to call twice.
func (m *model) leave() {
	if m.cancel != nil {
		m.cancel()
	}
	if m.chat.conn != nil {
		m.chat.conn.Burn()
	}
	m.forget()
}

// forget drops everything about the session.
func (m *model) forget() {
	m.chat.items.Close()
	m.chat = chatState{input: m.chat.input}
	m.chat.input.Reset()
	m.phrase, m.fresh, m.entry, m.notice = "", "", entry{}, ""
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m *model) Init() tea.Cmd { return tick() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.chat.input.Width = max(1, m.w-6)
	case tickMsg:
		m.chat.now = time.Time(msg)
		return m, tick()
	case stageMsg:
		if msg.gen == m.gen && m.screen == screenConnect {
			m.stage, m.left = msg.stage, msg.left
		}
		return m, waitStage(m.stages)
	case openedMsg:
		return m, m.opened(msg)
	case eventMsg:
		if msg.chat == m.chat.conn {
			return m, m.event(msg.event)
		}
	case previewMsg:
		msg.line.preview, msg.line.width = msg.picture, 0
	case savedMsg:
		m.savedFile(msg)
	case tea.KeyMsg:
		return m, m.key(msg)
	}
	return m, nil
}

func (m *model) key(k tea.KeyMsg) tea.Cmd {
	if m.screen == screenChat {
		return m.updateChat(k)
	}
	if k.Type == tea.KeyCtrlC || m.screen == screenEnded {
		return tea.Quit
	}
	switch m.screen {
	case screenHome:
		return m.updateHome(k)
	case screenNew:
		switch k.String() {
		case "r", "R":
			m.makeWords()
		case "esc":
			m.fresh, m.screen = "", screenHome
		case "enter":
			if m.fresh != "" {
				return m.connect(m.fresh, m.lang.Words)
			}
		}
	case screenEntry:
		return m.updateEntry(k)
	case screenConnect:
		switch k.String() {
		case "esc":
			m.cancel()
			m.gen++
			m.forget()
			m.screen = screenHome
		case "enter":
			if m.err != nil {
				return m.connect(m.phrase, m.list)
			}
		}
	}
	return nil
}

func (m *model) updateHome(k tea.KeyMsg) tea.Cmd {
	key := k.String()
	if key == "enter" {
		key = []string{"n", "j", "l", "q"}[m.choice]
	}
	switch key {
	case "up", "shift+tab":
		m.choice = (m.choice + 3) % 4
	case "down", "tab":
		m.choice = (m.choice + 1) % 4
	case "n", "N":
		m.choice, m.screen = 0, screenNew
		m.makeWords()
	case "j", "J":
		m.choice, m.screen, m.entry = 1, screenEntry, entry{list: m.lang.Words}
	case "l", "L":
		m.choice = 2
		m.speak(m.lang.Other())
	case "q", "Q", "esc":
		return tea.Quit
	}
	return nil
}

func (m *model) makeWords() {
	m.notice = ""
	var err error
	if m.fresh, err = words.New(m.lang.Words); err != nil {
		m.notice = m.lang.Error(err)
	}
}

func (m *model) connect(phrase string, list words.List) tea.Cmd {
	if m.cancel != nil {
		m.cancel()
	}
	m.gen++
	m.screen, m.phrase, m.list, m.err, m.notice = screenConnect, phrase, list, nil, ""
	m.stage, m.left = session.Deriving, 0
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	gen, ch := m.gen, make(chan stageMsg, 256)
	m.stages = ch
	open := func() tea.Msg {
		defer close(ch)
		c, err := m.opts.Open(ctx, phrase, list, func(s session.Stage, left int) {
			select {
			case ch <- stageMsg{gen, s, left}:
			default:
			}
		})
		return openedMsg{gen, c, err}
	}
	return tea.Batch(open, waitStage(ch))
}

func waitStage(ch chan stageMsg) tea.Cmd {
	return func() tea.Msg {
		if s, ok := <-ch; ok {
			return s
		}
		return nil
	}
}

func (m *model) opened(msg openedMsg) tea.Cmd {
	if msg.gen != m.gen || m.screen != screenConnect {
		if msg.err == nil { // opened just after the person gave up
			return func() tea.Msg { msg.chat.Burn(); return goneMsg{} }
		}
		return nil
	}
	m.cancel()
	if msg.err != nil {
		m.err = msg.err
		return nil
	}
	// The words are not needed any more.
	m.phrase, m.fresh, m.entry = "", "", entry{}
	m.screen = screenChat
	now := time.Now()
	m.chat.conn, m.chat.since, m.chat.now = msg.chat, now, now
	m.chat.path, m.chat.seal = msg.chat.Path(), msg.chat.Seal()
	m.chat.items.Lang, m.chat.items.OpenURL = m.lang, m.opts.OpenURL
	m.say(lineNote, m.lang.Welcome)
	return waitEvent(msg.chat)
}
