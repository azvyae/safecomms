package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/azvyae/safecomms/internal/lang"
	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/session"
	"github.com/azvyae/safecomms/internal/tui"
	"github.com/azvyae/safecomms/internal/words"
)

func plainNew(out io.Writer, l *lang.Language) int {
	p, err := words.New(l.Words)
	if err != nil {
		fmt.Fprintln(out, "[error]", l.Error(err))
		return 1
	}
	fmt.Fprintln(out, p)
	return 0
}

// plain is the line mode. Its output is read by tests and scripts: every line
// starts with a fixed word in brackets. Keep it stable: only what follows the
// word is in the language of the person.
func plain(in io.Reader, out io.Writer, c config, phrase string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	l := c.lang
	say := func(tag, format string, a ...any) {
		fmt.Fprintf(out, "["+tag+"] "+format+"\n", a...)
	}

	lines := make(chan string)
	done := make(chan struct{})
	defer close(done)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(in)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			select {
			case lines <- sc.Text():
			case <-done:
				return
			}
		}
	}()

	if phrase == "" {
		say("status", "%s", l.PlainType)
		select {
		case phrase = <-lines:
		case <-ctx.Done():
			return 1
		}
	}

	last := session.Stage(-1)
	s, err := session.Open(ctx, phrase, session.Options{List: l.Words, Server: c.server, STUN: c.stun, Loopback: c.loopback, Lanes: c.lanes, OnStage: func(st session.Stage, left int) {
		if st == last {
			return
		}
		last = st
		switch st {
		case session.Deriving:
			say("status", "%s", l.PlainKeys)
		case session.Contacting:
			say("status", "%s", l.PlainContact)
		case session.Waiting:
			say("status", l.PlainWait, left)
		case session.Paired:
			say("status", "%s", l.PlainPaired)
		case session.Connecting:
			say("status", "%s", l.PlainConnecting)
		case session.Handshake:
			say("status", "%s", l.PlainHandshake)
		}
	}})
	if ctx.Err() != nil && err != nil {
		say("error", "%s", l.Stopped)
		return 1
	}
	if err != nil {
		say("error", "%s", media.Clean(l.Error(err)))
		if h := l.Hint(err); h != "" {
			say("hint", "%s", h)
		}
		return 1
	}
	seal := s.Seal()
	say("open", "seal: %s path: %s", strings.Join(seal[:], " "), l.Path(s.Path()))

	items := tui.Items{Lang: l, OpenURL: media.OpenURL}
	defer items.Close()
	input, interrupt := lines, ctx.Done()
	burn := func() {
		input, interrupt = nil, nil
		go s.Burn()
	}
	for {
		select {
		case <-interrupt:
			burn()
		case line, ok := <-input:
			if !ok {
				burn()
				break
			}
			if plainLine(s, &items, say, line) {
				burn()
			}
		case e := <-s.Events():
			if code, ended := plainEvent(&items, say, e); ended {
				return code
			}
		}
	}
}

// plainLine handles one typed line and says whether to burn.
func plainLine(s *session.Session, items *tui.Items, say func(string, string, ...any), line string) bool {
	if strings.TrimSpace(line) == "" {
		return false
	}
	l := items.Lang
	cmd, is, err := tui.Parse(items.Lang, line)
	switch {
	case !is:
		err = s.SendText(line)
	case err != nil:
	case cmd.Name == "burn":
		return true
	case cmd.Name == "help":
		for h := range strings.SplitSeq(l.Help, "\n") {
			say("help", "%s", h)
		}
	case cmd.Name == "send":
		err = s.SendFile(cmd.Path)
	case cmd.Name == "cancel":
		err = items.Cancel(cmd.N, s.Cancel)
	case cmd.Name == "open":
		var address string
		if address, err = items.Open(cmd.N); err == nil {
			say("opened", "%s", address)
		}
	case cmd.Name == "save":
		var it *tui.Item
		if it, err = items.File(cmd.N); err == nil {
			var path string
			if path, err = media.Save(cmd.Path, it.File.Name, it.Data); err == nil {
				say("saved", "%s", path)
			}
		}
	}
	if err != nil {
		say("error", "%s", media.Clean(l.Error(err)))
	}
	return false
}

func plainEvent(items *tui.Items, say func(string, string, ...any), e session.Event) (code int, ended bool) {
	l := items.Lang
	switch e.Kind {
	case session.Text:
		text := media.Clean(e.Text)
		say("them", "%s", text)
		for _, u := range media.Links(text) {
			say("link", "%d %s", items.Add(&tui.Item{URL: u, Ready: true}), u)
		}
	case session.LanesChanged:
		say("lanes", "%d", e.Lanes)
	case session.FileOffered:
		way := "receiving"
		if e.File.Out {
			way = "sending"
		}
		say(way, "%d %s %d", items.Track(e), e.File.Name, e.File.Size)
	case session.FileCompleted:
		n := items.Track(e)
		if e.File.Out {
			say("sent", "%s %d", e.File.Name, e.File.Size)
			break
		}
		say("file", "%d %s %d", n, e.File.Name, e.File.Size)
	case session.FileFailed:
		n := items.Track(e)
		switch {
		case errors.Is(e.Err, session.ErrByYou):
			say("cancelled", "%d %s %s", n, e.File.Name, l.ByYou)
		case errors.Is(e.Err, session.ErrByThem):
			say("cancelled", "%d %s %s", n, e.File.Name, l.ByThem)
		default:
			say("error", "%s: %s", e.File.Name, media.Clean(l.Error(e.Err)))
		}
	case session.YouBurned:
		say("ended", "%s", l.PlainEndYou)
		return 0, true
	case session.PeerBurned:
		say("ended", "%s", l.PlainEndThem)
		return 0, true
	case session.LinkLost:
		say("ended", l.PlainLost, media.Clean(l.Error(e.Err)))
		return 1, true
	}
	return 0, false
}
