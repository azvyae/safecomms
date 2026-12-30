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

	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/session"
)

// Command is one parsed slash command.
type Command struct {
	Name string // send, open, save, burn or help
	N    int    // with open and save
	Path string // with send and save
}

// Help lists the commands, one per line.
var Help = []string{
	"/send <file>          send a picture, a video or any other file",
	"/open <number>        open a link or a received file in the browser",
	"/save <number> [to]   write a received file to this computer",
	"/burn                 end the chat on both sides",
	"/help                 show this list",
}

// Parse reads a line. The second result says whether it is a command at all.
func Parse(line string) (Command, bool, error) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "/") {
		return Command{}, false, nil
	}
	name, rest, _ := strings.Cut(line[1:], " ")
	rest = strings.TrimSpace(rest)
	c := Command{Name: strings.ToLower(name)}
	switch c.Name {
	case "help", "burn":
		return c, true, nil
	case "send":
		if rest == "" {
			return c, true, errors.New("say which file: /send <file>. You can drag a file into this window")
		}
		c.Path = localPath(rest)
		return c, true, nil
	case "open", "save":
		num, path, _ := strings.Cut(rest, " ")
		n, err := strconv.Atoi(strings.Trim(num, "[]"))
		if err != nil || n < 1 {
			return c, true, fmt.Errorf("say which number: /%s 1", c.Name)
		}
		c.N = n
		if path = strings.TrimSpace(path); path != "" && c.Name == "save" {
			c.Path = localPath(path)
		}
		return c, true, nil
	}
	return c, true, fmt.Errorf("there is no command /%s. Type /help for the list", media.Clean(name))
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

// Item is something with a number: a link or a received file.
type Item struct {
	URL   string // of a link
	File  session.File
	Data  []byte
	Ready bool // false while a file is on its way or when it failed
}

// Items keeps the numbered links and files of one session, and shows them.
type Items struct {
	OpenURL func(string) error
	list    []*Item
	viewer  *media.Viewer
}

// Add gives an item the next number.
func (s *Items) Add(it *Item) int {
	s.list = append(s.list, it)
	return len(s.list)
}

func (s *Items) get(n int) (*Item, error) {
	if n < 1 || n > len(s.list) {
		return nil, fmt.Errorf("there is nothing with the number %d", n)
	}
	it := s.list[n-1]
	if !it.Ready {
		return nil, fmt.Errorf("%s is not here", it.File.Name)
	}
	return it, nil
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
			if s.viewer, err = media.NewViewer(); err != nil {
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
		err = fmt.Errorf("number %d is a link, not a file", n)
	}
	return it, err
}

// Close stops the viewer and drops every file.
func (s *Items) Close() {
	if s.viewer != nil {
		s.viewer.Close()
		s.viewer = nil
	}
	s.list = nil
}
