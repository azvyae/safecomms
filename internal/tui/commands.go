// Package tui is the full screen interface, and the commands it shares with
// the plain line mode.
package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/azvyae/safecomms/internal/lang"
	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/session"
)

// Command is one parsed slash command.
type Command struct {
	Name string // in English: send, open, save, cancel, burn or help
	N    int    // with open, save and cancel, where 0 means the one that is moving
	Path string // with send and save
}

// Parse reads a line. The second result says whether it is a command at all. The
// names of both languages work, and errors are in language l.
func Parse(l *lang.Language, line string) (Command, bool, error) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "/") {
		return Command{}, false, nil
	}
	name, rest, _ := strings.Cut(line[1:], " ")
	rest = strings.TrimSpace(rest)
	c := Command{Name: lang.Command(name)}
	switch c.Name {
	case "help", "burn":
		return c, true, nil
	case "send":
		if rest == "" {
			return c, true, errors.New(l.SayFile)
		}
		c.Path = localPath(rest)
		return c, true, nil
	case "cancel":
		if rest == "" {
			return c, true, nil
		}
		fallthrough
	case "open", "save":
		num, path, _ := strings.Cut(rest, " ")
		n, err := strconv.Atoi(strings.Trim(num, "[]"))
		if err != nil || n < 1 {
			return c, true, fmt.Errorf(l.SayNumber, l.CommandName(c.Name))
		}
		c.N = n
		if path = strings.TrimSpace(path); path != "" && c.Name == "save" {
			c.Path = localPath(path)
		}
		return c, true, nil
	}
	return c, true, fmt.Errorf(l.NoCommand, media.Clean(name))
}

// localPath reads a path as typed, quoted or dragged into the terminal.
func localPath(p string) string {
	if n := len(p); n >= 2 && (p[0] == '"' || p[0] == '\'') && p[n-1] == p[0] {
		p = p[1 : n-1]
	} else if runtime.GOOS != "windows" && strings.Contains(p, `\`) {
		// macOS and some Linux terminals write a dragged path as a\ b.
		if _, err := os.Stat(p); err != nil {
			var b strings.Builder
			for i := 0; i < len(p); i++ {
				if p[i] == '\\' && i+1 < len(p) {
					i++
				}
				b.WriteByte(p[i])
			}
			p = b.String()
		}
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[1:])
		}
	}
	return p
}

// Item is something with a number: a link, or a file of either side.
type Item struct {
	URL    string // of a link
	File   session.File
	Data   []byte
	Ready  bool // a link, or a received file that is all here
	Moving bool // a file on its way
}

// Items keeps the numbered links and files of one session, and shows them.
type Items struct {
	Lang    *lang.Language
	OpenURL func(string) error
	list    []*Item
	files   map[fileKey]int // the numbers of the files
	viewer  *media.Viewer
}

// Add gives an item the next number.
func (s *Items) Add(it *Item) int {
	s.list = append(s.list, it)
	return len(s.list)
}

// fileKey names a file: both sides count from 1.
type fileKey struct {
	out bool
	id  uint32
}

// Track keeps the item of a file event up to date and returns its number. The
// first event of a file gives it the next one.
func (s *Items) Track(e session.Event) int {
	key := fileKey{e.File.Out, e.File.ID}
	n := s.files[key]
	if n == 0 {
		n = s.Add(&Item{})
		if s.files == nil {
			s.files = map[fileKey]int{}
		}
		s.files[key] = n
	}
	it := s.list[n-1]
	it.File = e.File
	it.Moving = e.Kind == session.FileOffered || e.Kind == session.FileProgress
	if e.Kind == session.FileCompleted && !e.File.Out {
		it.Data, it.Ready = e.Data, true
	}
	return n
}

func (s *Items) at(n int) (*Item, error) {
	if n < 1 || n > len(s.list) {
		return nil, fmt.Errorf(s.Lang.NoItem, n)
	}
	return s.list[n-1], nil
}

func (s *Items) get(n int) (*Item, error) {
	it, err := s.at(n)
	switch {
	case err != nil:
		return nil, err
	case it.Ready:
		return it, nil
	case it.File.Out:
		return nil, fmt.Errorf(s.Lang.OwnFile, it.File.Name)
	case it.Moving:
		return nil, fmt.Errorf(s.Lang.Arriving, it.File.Name)
	}
	return nil, fmt.Errorf(s.Lang.NotArrived, it.File.Name)
}

// Cancel stops file n with cancel, or with n 0 the only one that is moving.
func (s *Items) Cancel(n int, cancel func(out bool, id uint32) error) error {
	if n == 0 {
		var moving []string
		for i, it := range s.list {
			if it.Moving {
				n = i + 1
				moving = append(moving, fmt.Sprintf("/%s %d", s.Lang.CmdCancel, n))
			}
		}
		if len(moving) == 0 {
			return errors.New(s.Lang.NoneMoving)
		}
		if len(moving) > 1 {
			return fmt.Errorf(s.Lang.ManyMoving, len(moving), strings.Join(moving, s.Lang.Or))
		}
	}
	it, err := s.at(n)
	switch {
	case err != nil:
		return err
	case it.URL != "":
		return fmt.Errorf(s.Lang.NotAFile, n)
	case !it.Moving:
		return fmt.Errorf(s.Lang.NotMoving, it.File.Name)
	}
	return cancel(it.File.Out, it.File.ID)
}

// Open shows item n in the browser and returns the address.
func (s *Items) Open(n int) (string, error) {
	it, err := s.get(n)
	if err != nil {
		return "", err
	}
	address := it.URL
	if address == "" {
		if s.viewer == nil {
			if s.viewer, err = media.NewViewer(media.PageText{Lang: s.Lang.Code, Download: s.Lang.PageDownload, Note: s.Lang.PageNote}); err != nil {
				return "", err
			}
		}
		address = s.viewer.Add(it.File.Name, it.File.MIME, it.Data)
	}
	return address, s.OpenURL(address)
}

// File returns received file n.
func (s *Items) File(n int) (*Item, error) {
	it, err := s.get(n)
	if err == nil && it.URL != "" {
		err = fmt.Errorf(s.Lang.NotAFile, n)
	}
	return it, err
}

// Close stops the viewer and drops every file.
func (s *Items) Close() {
	if s.viewer != nil {
		s.viewer.Close()
		s.viewer = nil
	}
	s.list, s.files = nil, nil
}
