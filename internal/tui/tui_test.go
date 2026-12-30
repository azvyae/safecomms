package tui

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/azvyae/safecomms/internal/lang"
	"github.com/azvyae/safecomms/internal/link"
	"github.com/azvyae/safecomms/internal/rendezvous"
	"github.com/azvyae/safecomms/internal/session"
	"github.com/azvyae/safecomms/internal/words"
)

const sixteen = "abandon ability able about above absent absorb abstract absurd abuse access accident account accuse achieve acid"

const enamBelas = "abad kopi meja jendela sepeda hujan laut pisang gunung lampu kertas burung sungai roti kunci pintu"

// sixteen is a phrase in the language of the screen.
func (b *bench) sixteen() string {
	if b.lang == lang.Indonesian {
		return enamBelas
	}
	return sixteen
}

type fakeChat struct {
	seal         [4]string
	texts, files []string
	cancelled    []fileKey
	burned       int
	events       chan session.Event
}

func (f *fakeChat) SendText(s string) error {
	if len(s) > session.MaxText {
		return errors.New("too long")
	}
	f.texts = append(f.texts, s)
	return nil
}
func (f *fakeChat) SendFile(p string) error { f.files = append(f.files, p); return nil }
func (f *fakeChat) Cancel(out bool, id uint32) error {
	f.cancelled = append(f.cancelled, fileKey{out, id})
	return nil
}
func (f *fakeChat) Burn()                        { f.burned++ }
func (f *fakeChat) Events() <-chan session.Event { return f.events }
func (f *fakeChat) Path() string                 { return "direct, same network" }
func (f *fakeChat) Seal() [4]string              { return f.seal }

type bench struct {
	*model
	chat   *fakeChat
	opened []string
}

func newBench(profile termenv.Profile, w, h int) *bench { return benchIn(lang.English, profile, w, h) }

func benchIn(l *lang.Language, profile termenv.Profile, w, h int) *bench {
	b := &bench{chat: &fakeChat{events: make(chan session.Event, 1), seal: [4]string{"orbit", "velvet", "canyon", "ladder"}}}
	if l == lang.Indonesian {
		b.chat.seal = [4]string{"sungai", "lampu", "kopi", "sepeda"}
	}
	b.model = newModel(Options{
		Open:    func(context.Context, string, words.List, func(session.Stage, int)) (Chat, error) { return b.chat, nil },
		OpenURL: func(u string) error { b.opened = append(b.opened, u); return nil },
		Profile: profile, Version: "test", Lang: l,
	})
	b.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return b
}

func (b *bench) press(keys ...string) tea.Cmd {
	named := map[string]tea.KeyType{"enter": tea.KeyEnter, "esc": tea.KeyEsc, "back": tea.KeyBackspace, "space": tea.KeySpace, "tab": tea.KeyTab, "ctrl+c": tea.KeyCtrlC, "down": tea.KeyDown, "left": tea.KeyLeft, "ctrl+l": tea.KeyCtrlL, "pgup": tea.KeyPgUp, "pgdn": tea.KeyPgDown}
	var cmd tea.Cmd
	for _, k := range keys {
		if t, ok := named[k]; ok {
			msg := tea.KeyMsg{Type: t}
			if t == tea.KeySpace {
				msg.Runes = []rune(" ")
			}
			_, cmd = b.Update(msg)
			continue
		}
		for _, r := range k {
			_, cmd = b.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}
	}
	return cmd
}

func (b *bench) paste(s string) {
	b.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s), Paste: true})
}

func (b *bench) say(s string) tea.Cmd { b.press(s); return b.press("enter") }

func (b *bench) openChat() {
	b.connect(sixteen, words.English)
	b.Update(openedMsg{gen: b.gen, chat: b.chat})
}

func (b *bench) get(e session.Event) { b.model.Update(eventMsg{b.chat, e}) }

func (b *bench) screenText() string { return ansi.Strip(b.View()) }

func (b *bench) sees(t *testing.T, want ...string) {
	t.Helper()
	s := b.screenText()
	for _, w := range want {
		if !strings.Contains(s, w) {
			t.Errorf("%q is not on the screen:\n%s", w, s)
		}
	}
}

func TestEntry(t *testing.T) {
	b := newBench(termenv.Ascii, 80, 24)
	b.press("j", "aban")
	b.sees(t, ">01 aban_(don)")
	b.press("space", "act")
	if b.entry.ghost(1) != "" {
		t.Error("act could still be action")
	}
	b.press("space", "acti", "tab")
	if got := b.entry.slots[:3]; !slices.Equal(got, []string{"abandon", "act", "action"}) || b.entry.cur != 3 {
		t.Error(got, b.entry.cur)
	}
	b.press("ab", "space")
	if b.entry.cur != 3 || b.notice == "" {
		t.Error("an unfinished word was accepted")
	}
	b.press("q")
	b.sees(t, "abq!")
	b.press("back", "back", "back", "back")
	if b.entry.cur != 2 {
		t.Error("backspace on an empty slot must go back", b.entry.cur)
	}
	b.press("back", "N")
	if b.entry.slots[2] != "action" {
		t.Error(b.entry.slots[2])
	}
	b.press("enter")
	if b.model.screen != screenEntry {
		t.Error("started with missing words")
	}
}

func TestPasteWords(t *testing.T) {
	b := newBench(termenv.Ascii, 80, 24)
	b.press("j", "zo")
	b.paste(strings.ToUpper(strings.ReplaceAll(sixteen, " ", "\r\n")) + "\n")
	if b.entry.phrase() != sixteen {
		t.Fatal(b.entry.phrase())
	}
	b.sees(t, "16 OF 16")
	b.press("enter")
	if b.model.screen != screenConnect || b.phrase != sixteen {
		t.Error("did not start")
	}

	// The grid as copied from the other screen, and one wrong word.
	b = newBench(termenv.Ascii, 80, 24)
	b.press("j")
	var numbered []string
	for i, w := range strings.Fields(sixteen) {
		if i == 4 {
			w = "abov\u00e9"
		}
		numbered = append(numbered, "0"+string(rune('0'+i%10))+" "+w)
	}
	b.paste(strings.Join(numbered, "   "))
	if b.entry.cur != 4 || !b.entry.bad(4) || b.entry.slots[5] != "absent" {
		t.Error(b.entry)
	}
	b.press("enter")
	if b.model.screen != screenEntry {
		t.Error("started with a wrong word")
	}
	// Consoles without bracketed paste send the text as keys.
	b = newBench(termenv.Ascii, 80, 24)
	b.press("j")
	b.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(sixteen)})
	if b.entry.phrase() != sixteen {
		t.Error(b.entry.phrase())
	}
	b.press("esc", "j")
	if b.entry != (entry{}) {
		t.Error("the words are still there after leaving")
	}
}

func TestNewWords(t *testing.T) {
	b := newBench(termenv.Ascii, 80, 24)
	b.press("n")
	first := b.fresh
	if _, _, err := words.Normalize(first, words.Indonesian); err != nil {
		t.Fatal(err)
	}
	b.press("r")
	if b.fresh == first {
		t.Error("R did not make other words")
	}
	b.sees(t, strings.Fields(b.fresh)[15], "30 seconds")
	want := b.fresh
	b.press("enter")
	if b.phrase != want || b.model.screen != screenConnect {
		t.Error("did not connect with the shown words")
	}
}

func TestConnect(t *testing.T) {
	b := newBench(termenv.Ascii, 80, 24)
	b.connect(sixteen, words.English)
	b.Update(stageMsg{b.gen, session.Waiting, 27})
	b.sees(t, "WAITING FOR THE OTHER SIDE  00:27", "[ OK ]  CONTACTING RENDEZVOUS")
	b.Update(openedMsg{gen: b.gen, err: rendezvous.ErrTimeout})
	b.sees(t, "[FAIL]", "did not come in time", "within the same 30 seconds")
	b.press("enter")
	if b.err != nil || b.phrase != sixteen {
		t.Error("no retry with the same words")
	}
	b.Update(openedMsg{gen: b.gen, err: link.ErrNoPath})
	b.sees(t, "phone hotspot")
	b.press("enter")
	old := b.gen
	b.press("esc")
	if b.model.screen != screenHome || b.phrase != "" {
		t.Error("esc did not go home")
	}
	// A session that opens after the person gave up is burned.
	_, cmd := b.Update(openedMsg{gen: old, chat: b.chat})
	if cmd == nil || b.model.screen != screenHome {
		t.Fatal("a late session was used")
	}
	cmd()
	if b.chat.burned != 1 {
		t.Error("a late session was not burned")
	}
}

func TestChat(t *testing.T) {
	b := newBench(termenv.Ascii, 80, 24)
	b.openChat()
	b.sees(t, "CHANNEL OPEN", "DIRECT, SAME NETWORK", "orbit velvet canyon ladder", "00:00:00")
	if b.phrase != "" {
		t.Error("the words are still in memory of the screen")
	}
	b.say("see https://a.example/1 and http://b.example.")
	b.get(session.Event{Kind: session.Text, Text: "then https://c.example/x"})
	b.sees(t, "https://a.example/1 [1] and http://b.example [2].", "THEM", "https://c.example/x [3]")
	if !slices.Equal(b.chat.texts, []string{"see https://a.example/1 and http://b.example."}) {
		t.Error(b.chat.texts)
	}
	b.say("/open 3")
	b.say("/open 9")
	b.sees(t, "nothing with the number 9")
	if !slices.Equal(b.opened, []string{"https://c.example/x"}) {
		t.Error(b.opened)
	}
	b.say("/wat")
	b.sees(t, "there is no command /wat")
	b.say(`/send "/tmp/my photo.jpg"`)
	if !slices.Equal(b.chat.files, []string{"/tmp/my photo.jpg"}) {
		t.Error(b.chat.files)
	}

	f := session.File{ID: 1, Name: "clip.mp4", MIME: "video/mp4", Size: 2 << 20}
	b.get(session.Event{Kind: session.FileOffered, File: f})
	b.say("/open 4")
	b.sees(t, "clip.mp4 is still arriving, wait for READY")
	f.Done = 1 << 20
	b.get(session.Event{Kind: session.FileProgress, File: f})
	b.sees(t, "[4] clip.mp4  2.0 MB  RECEIVING 50%")
	b.get(session.Event{Kind: session.FileCompleted, File: f, Data: []byte("data")})
	b.sees(t, "READY  /open 4  /save 4")
	b.say("/open 4")
	if len(b.opened) != 2 || !strings.HasPrefix(b.opened[1], "http://127.0.0.1:") {
		t.Error(b.opened)
	}
	dir := t.TempDir()
	b.Update(b.say("/save 4 " + dir)())
	b.sees(t, "Saved to")
	if data, err := os.ReadFile(filepath.Join(dir, "clip.mp4")); err != nil || string(data) != "data" {
		t.Error(err)
	}
	b.say("/save 1")
	b.sees(t, "is a link, not a file")

	b.say(strings.Repeat("x", session.MaxText)) // the input itself stops at the limit
	b.press("pgup")
	if b.model.chat.scroll == 0 {
		t.Error("no scrolling")
	}
	b.press("pgdn", "pgdn", "pgdn", "pgdn", "pgdn", "pgdn", "pgdn", "pgdn", "pgdn")
	if b.model.chat.scroll != 0 {
		t.Error("not at the end again")
	}

	b.press("ctrl+c")
	b.sees(t, "PRESS CTRL+C AGAIN")
	b.press("x", "ctrl+c")
	if b.model.chat.burning {
		t.Error("burned after one Ctrl+C")
	}
	b.press("ctrl+c")() // runs the burn
	if b.chat.burned != 1 {
		t.Error("not burned")
	}
	b.get(session.Event{Kind: session.YouBurned})
	b.sees(t, "YOU BURNED THE CHANNEL", "kept nothing", "Files you wrote with /save")
	if b.model.chat.conn != nil || b.model.chat.lines != nil || b.items() != 0 {
		t.Error("the conversation is still in memory")
	}
}

func TestCancel(t *testing.T) {
	b := newBench(termenv.Ascii, 100, 30)
	b.openChat()
	b.sees(t, "/cancel")
	b.say("/cancel")
	b.sees(t, "no file is moving")
	b.get(session.Event{Kind: session.LanesChanged, Lanes: 4})
	b.sees(t, "DIRECT, SAME NETWORK  LANES 4")

	in := session.File{ID: 1, Name: "clip.mp4", Size: 100, Done: 44, Rate: 3355443}
	out := session.File{ID: 1, Out: true, Name: "plan.pdf", Size: 100, Done: 10}
	b.get(session.Event{Kind: session.FileProgress, File: in})
	b.sees(t, "[1] clip.mp4  100 B  RECEIVING 44%  3.2 MB/s")
	b.say("/cancel")
	b.get(session.Event{Kind: session.FileOffered, File: out})
	b.sees(t, "[2] plan.pdf  100 B  SENDING 10%")
	b.say("/cancel")
	b.sees(t, "2 files are moving, say which: /cancel 1 or /cancel 2")
	b.say("/cancel 2")
	if !slices.Equal(b.chat.cancelled, []fileKey{{false, 1}, {true, 1}}) {
		t.Error(b.chat.cancelled)
	}
	b.get(session.Event{Kind: session.FileFailed, File: in, Err: session.ErrByThem})
	b.get(session.Event{Kind: session.FileFailed, File: out, Err: session.ErrByYou})
	b.sees(t, "CANCELLED BY THEM", "CANCELLED BY YOU")
	for line, want := range map[string]string{"/open 1": "clip.mp4 did not arrive", "/save 1": "clip.mp4 did not arrive", "/open 2": "plan.pdf is your own file", "/cancel 2": "plan.pdf is not moving", "/cancel 9": "nothing with the number 9"} {
		b.say(line)
		b.sees(t, want)
	}
}

func (b *bench) items() int { return len(b.model.chat.items.list) }

func TestHostileText(t *testing.T) {
	b := newBench(termenv.TrueColor, 100, 30)
	b.openChat()
	const evil = "\x1b]0;owned\x07\x1b[2J\x1b[31mhi\x07 \u202eexe\x1b]52;c;AAAA\x1b\\ \u009b5mend"
	b.get(session.Event{Kind: session.Text, Text: evil})
	b.get(session.Event{Kind: session.FileOffered, File: session.File{ID: 1, Name: "a.png", Size: 1}})
	b.get(session.Event{Kind: session.FileFailed, File: session.File{ID: 1, Name: "a.png", Size: 1}, Err: errors.New("x\x1b[2Jy")})
	v := b.View()
	for _, bad := range []string{"\x1b]0", "\x1b]52", "\x1b[2J", "\x1b[31m", "\x07", "\u202e", "\u009b", "owned"} {
		if strings.Contains(v, bad) {
			t.Errorf("%q reached the terminal", bad)
		}
	}
	b.sees(t, "hi exe end", "FAILED: xy")
	b.get(session.Event{Kind: session.LinkLost, Err: errors.New("z\x1b[2J")})
	if strings.Contains(b.View(), "\x1b[2J") {
		t.Error("an escape sequence reached the last screen")
	}
}

func TestParse(t *testing.T) {
	home, _ := os.UserHomeDir()
	dir := t.TempDir()
	dragged := strings.ReplaceAll(filepath.Join(dir, "my file.txt"), " ", `\ `)
	for _, c := range []struct {
		in   string
		want Command
		is   bool
		bad  bool
	}{
		{"hello /burn", Command{}, false, false},
		{" /burn ", Command{Name: "burn"}, true, false},
		{"/HELP", Command{Name: "help"}, true, false},
		{"/send", Command{}, true, true},
		{"/send  a b.jpg", Command{Name: "send", Path: "a b.jpg"}, true, false},
		{"/send 'a b.jpg'", Command{Name: "send", Path: "a b.jpg"}, true, false},
		{`/send "C:\x\y.jpg"`, Command{Name: "send", Path: `C:\x\y.jpg`}, true, false},
		{"/send ~/x.jpg", Command{Name: "send", Path: filepath.Join(home, "x.jpg")}, true, false},
		{"/open 3", Command{Name: "open", N: 3}, true, false},
		{"/open [3]", Command{Name: "open", N: 3}, true, false},
		{"/open", Command{}, true, true},
		{"/open x", Command{}, true, true},
		{"/save 0", Command{}, true, true},
		{"/save 2", Command{Name: "save", N: 2}, true, false},
		{`/save 2 "a b"`, Command{Name: "save", N: 2, Path: "a b"}, true, false},
		{"/cancel", Command{Name: "cancel"}, true, false},
		{"/cancel 4", Command{Name: "cancel", N: 4}, true, false},
		{"/cancel x", Command{}, true, true},
		{"/cancel 0", Command{}, true, true},
		{"/kirim a b.jpg", Command{Name: "send", Path: "a b.jpg"}, true, false},
		{"/Buka 3", Command{Name: "open", N: 3}, true, false},
		{"/simpan 2 x", Command{Name: "save", N: 2, Path: "x"}, true, false},
		{"/batal", Command{Name: "cancel"}, true, false},
		{"/batal 4", Command{Name: "cancel", N: 4}, true, false},
		{"/bakar", Command{Name: "burn"}, true, false},
		{"/bantuan", Command{Name: "help"}, true, false},
		{"/", Command{}, true, true},
		{"/nope", Command{}, true, true},
	} {
		got, is, err := Parse(lang.English, c.in)
		if is != c.is || (err != nil) != c.bad || (!c.bad && got != c.want) {
			t.Errorf("Parse(%q) = %+v %v %v", c.in, got, is, err)
		}
	}
	if got, _, _ := Parse(lang.English, "/send "+dragged); runtime.GOOS != "windows" && got.Path != filepath.Join(dir, "my file.txt") {
		t.Error(got.Path)
	}
}

func TestFlow(t *testing.T) {
	th := newTheme(termenv.TrueColor, false)
	addr := "https://example.com/" + strings.Repeat("a", 50)
	lines := th.flow([]span{{text: "one two  three ", style: th.text}, {text: addr, style: th.amber, address: addr}, {text: " [1] \u4f60\u597d\u4f60\u597d end", style: th.text}}, 20)
	all := ""
	for _, l := range lines {
		if w := ansi.StringWidth(l); w > 20 {
			t.Errorf("%d wide: %q", w, l)
		}
		if strings.Count(l, "\x1b]8;")%2 != 0 {
			t.Errorf("a link stays open: %q", l)
		}
		all += strings.TrimSpace(ansi.Strip(l))
	}
	if want := "one two  three" + addr + "[1] \u4f60\u597d\u4f60\u597dend"; strings.ReplaceAll(all, " ", "") != strings.ReplaceAll(want, " ", "") {
		t.Errorf("%q", all)
	}
	if got := th.flow([]span{{text: "\u4f60", style: th.text}}, 1); len(got) == 0 {
		t.Error("no line")
	}
}

func photo() []byte {
	m := image.NewRGBA(image.Rect(0, 0, 320, 200))
	for y := range 200 {
		for x := range 320 {
			sun := math.Hypot(float64(x-220), float64(y-90)) < 40
			switch {
			case sun:
				m.Set(x, y, color.RGBA{255, 210, 120, 255})
			case y > 140+int(12*math.Sin(float64(x)/30)):
				m.Set(x, y, color.RGBA{20, 40, 60, 255})
			default:
				m.Set(x, y, color.RGBA{uint8(200 - y/2), uint8(90 + y/4), uint8(90 + y/2), 255})
			}
		}
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}

// Every screen fills the window exactly, in every size and look. With
// SAFECOMMS_PICTURES=<folder> the 100x30 ones are written there as raw ANSI.
func TestScreens(t *testing.T) {
	scenes := map[string]func(*bench){
		"1-home": func(b *bench) {},
		"2-new":  func(b *bench) { b.press("n"); b.fresh = b.sixteen() },
		"3-enter": func(b *bench) {
			b.press("j")
			if b.lang == lang.Indonesian {
				b.paste("abad abang abdi abjaz abon")
				b.press("down", "aca")
				return
			}
			b.paste("abandon ability able abouz above")
			b.press("down", "abse")
		},
		"3-full": func(b *bench) { b.press("j"); b.paste(b.sixteen()) },
		"4-waiting": func(b *bench) {
			b.connect(sixteen, words.English)
			b.Update(stageMsg{b.gen, session.Waiting, 27})
		},
		"4-failed": func(b *bench) {
			b.connect(sixteen, words.English)
			b.Update(stageMsg{b.gen, session.Connecting, 0})
			b.Update(openedMsg{gen: b.gen, err: link.ErrNoPath})
		},
		"5-chat": func(b *bench) {
			b.openChat()
			b.say("are you there?")
			b.get(session.Event{Kind: session.Text, Text: "yes. read https://example.com/a/long/address?with=query first, it explains everything about the place and the time we meet"})
			f := session.File{ID: 1, Name: "sunset.png", MIME: "image/png", Size: 48213, Done: 48213}
			b.get(session.Event{Kind: session.FileOffered, File: f})
			_, cmd := b.Update(eventMsg{b.chat, session.Event{Kind: session.FileCompleted, File: f, Data: photo()}})
			for _, l := range b.model.chat.lines {
				if l.file != nil {
					if p := b.model.preview(l, b.model.chat.items.list[l.number-1]); p != nil {
						b.Update(p())
					}
				}
			}
			_ = cmd
			b.get(session.Event{Kind: session.FileProgress, File: session.File{ID: 1, Out: true, Name: "plan.pdf", Size: 9 << 20, Done: 4 << 20}})
			b.say("/open 7")
			b.press("on my w")
		},
		"5-help":  func(b *bench) { b.openChat(); b.say("/help"); b.press("ctrl+c") },
		"6-ended": func(b *bench) { b.openChat(); b.get(session.Event{Kind: session.PeerBurned}) },
	}
	dir := os.Getenv("SAFECOMMS_PICTURES")
	for name, scene := range scenes {
		for _, l := range []*lang.Language{lang.English, lang.Indonesian} {
			name := name
			if l == lang.Indonesian {
				name = "id-" + name
			}
			for _, size := range [][2]int{{100, 30}, {80, 24}, {60, 18}, {30, 5}, {200, 60}} {
				for _, p := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
					b := benchIn(l, p, size[0], size[1])
					scene(b)
					v := b.View()
					lines := strings.Split(v, "\n")
					if len(lines) != size[1] {
						t.Errorf("%s %v: %d lines", name, size, len(lines))
					}
					for _, l := range lines {
						if ansi.StringWidth(l) != size[0] {
							t.Errorf("%s %v: a line is %d wide: %q", name, size, ansi.StringWidth(l), ansi.Strip(l))
							break
						}
					}
					if p == termenv.Ascii && strings.Contains(v, "\x1b[") {
						t.Errorf("%s: colours without a colour terminal", name)
					}
					if dir != "" && p == termenv.TrueColor && size[0] == 100 {
						if err := os.WriteFile(filepath.Join(dir, name+".ans"), []byte(v), 0o600); err != nil {
							t.Fatal(err)
						}
					}
					b.forget()
				}
			}
			b := benchIn(l, termenv.Ascii, 80, 24)
			b.model.opts.ASCII, b.model.theme = true, newTheme(termenv.Ascii, true)
			scene(b)
			for _, r := range b.View() {
				if r > 0x7e {
					t.Errorf("%s: %q in ASCII mode", name, r)
					break
				}
			}
		}
	}
}

func TestResizeAndClock(t *testing.T) {
	b := newBench(termenv.Ascii, 100, 30)
	b.openChat()
	b.say(strings.Repeat("word ", 60))
	b.Update(tea.WindowSizeMsg{Width: 60, Height: 18})
	b.Update(tickMsg(b.model.chat.since.Add(time.Hour + 2*time.Minute + 3*time.Second)))
	b.sees(t, "01:02:03")
}

func TestLanguageSwitch(t *testing.T) {
	b := newBench(termenv.Ascii, 80, 24)
	b.sees(t, "MAKE NEW WORDS", "BAHASA INDONESIA", "safecomms --lang id", "TWO PARTIES")
	b.press("l")
	b.sees(t, "BUAT KATA BARU", "ENGLISH", "tidak disimpan", "SAFECOMMS // DUA PIHAK // TANPA CATATAN")
	b.press("n")
	if _, list, err := words.Normalize(b.fresh, words.English); err != nil || list != words.Indonesian {
		t.Error("the new words are not Indonesian", b.fresh, err)
	}
	b.press("enter")
	if b.list != words.Indonesian {
		t.Error("connects with the wrong list")
	}
	b.press("esc", "j", "zam")
	b.sees(t, ">01 zam_(rud)", "0 DARI 16", "DAFTAR KATA: INDONESIA")
	b.press("ctrl+l")
	b.sees(t, "01 zam!", "DAFTAR KATA: INGGRIS")
	b.press("space")
	b.sees(t, "DAFTAR LAIN, INDONESIA")
	b.press("ctrl+l", "space")
	if b.entry.slots[0] != "zamrud" {
		t.Error(b.entry)
	}
	b.paste(sixteen) // the words bring their list
	if b.entry.list != words.English || !b.entry.complete() {
		t.Error(b.entry)
	}
	b.press("enter")
	if b.list != words.English || b.phrase != sixteen {
		t.Error("connects with the wrong list")
	}
	b.press("esc", "down", "enter") // from J to L
	b.sees(t, "MAKE NEW WORDS")
}

func TestIndonesianChat(t *testing.T) {
	b := benchIn(lang.Indonesian, termenv.Ascii, 100, 40)
	b.openChat()
	b.sees(t, "SALURAN TERBUKA  LANGSUNG, JARINGAN YANG SAMA", "SEGEL  sungai lampu", "/kirim  /buka  /simpan  /batal  /bakar  /bantuan", "pesan, atau /bantuan")
	b.say("/bantuan")
	b.sees(t, "/simpan <nomor> [tujuan]", "akhiri chat di kedua sisi")
	f := session.File{ID: 1, Name: "clip.mp4", Size: 100, Done: 44}
	b.get(session.Event{Kind: session.FileProgress, File: f})
	b.sees(t, "MENERIMA 44%", "DIA  ")
	b.say("/open 1")
	b.sees(t, "clip.mp4 masih dalam perjalanan")
	b.get(session.Event{Kind: session.FileCompleted, File: f, Data: []byte("x")})
	b.sees(t, "SIAP  /buka 1  /simpan 1")
	f.ID = 2
	b.get(session.Event{Kind: session.FileFailed, File: f, Err: session.ErrByThem})
	b.sees(t, "DIBATALKAN LAWAN BICARA")
	b.say("/buka")
	b.sees(t, "sebutkan nomornya: /buka 1")
	b.say("/batal")
	b.sees(t, "tidak ada file yang sedang berjalan")
	b.say("/send x")
	if len(b.chat.files) != 1 {
		t.Error("the English name does not work")
	}
	b.get(session.Event{Kind: session.LinkLost, Err: session.ErrSilent})
	b.sees(t, "SAMBUNGAN TERPUTUS: terlalu lama tidak ada kabar")

	b = benchIn(lang.Indonesian, termenv.Ascii, 80, 24)
	b.connect(sixteen, words.English)
	b.Update(openedMsg{gen: b.gen, err: rendezvous.ErrTimeout})
	b.sees(t, "[GAGAL] MENYIAPKAN KUNCI", "Lawan bicara tidak datang tepat waktu.", "Kalian berdua harus menekan Enter")
}
