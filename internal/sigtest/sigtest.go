// Package sigtest is the rendezvous of docs/PROTOCOL.md section 4 in Go, for
// tests only. The real one is the Worker in site/.
package sigtest

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Server is an http.Handler. Set the times before the first request.
type Server struct {
	Wait  time.Duration // how long the first socket waits, 30 s by default
	After time.Duration // how long a pair may stay, 60 s by default
	Day   string        // answer of /api/time, today by default

	mu       sync.Mutex
	channels map[string]*channel
}

type channel struct {
	socks  [2]*sock
	paired bool
	timer  *time.Timer
}

type sock struct {
	ws     *websocket.Conn
	frames int
}

var name = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, isChannel := strings.CutPrefix(r.URL.Path, "/api/channel/")
	switch {
	case r.URL.Path == "/api/time":
		day := s.Day
		if day == "" {
			day = time.Now().UTC().Format(time.DateOnly)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, `{"day":%q}`, day)
	case !isChannel:
		http.NotFound(w, r)
	case !name.MatchString(id):
		http.Error(w, "bad channel", http.StatusBadRequest)
	case !strings.EqualFold(r.Header.Get("Upgrade"), "websocket"):
		http.Error(w, "websocket only", http.StatusUpgradeRequired)
	default:
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		ws.SetReadLimit(1 << 20)
		s.serve(id, ws)
	}
}

func or(d, def time.Duration) time.Duration {
	if d == 0 {
		return def
	}
	return d
}

func (s *Server) serve(id string, ws *websocket.Conn) {
	me := &sock{ws: ws}
	s.mu.Lock()
	if s.channels == nil {
		s.channels = map[string]*channel{}
	}
	c := s.channels[id]
	switch {
	case c == nil:
		wait := or(s.Wait, 30*time.Second)
		c = &channel{socks: [2]*sock{me}}
		s.channels[id] = c
		text(ws, fmt.Sprintf(`{"t":"wait","role":"a","ttl":%d}`, int(wait/time.Second)))
		c.timer = time.AfterFunc(wait, func() { s.end(id, c, false, `{"t":"timeout"}`, 4408) })
	case !c.paired:
		c.paired = true
		c.socks[1] = me
		c.timer.Stop()
		text(c.socks[0].ws, `{"t":"paired","role":"a"}`)
		text(ws, `{"t":"paired","role":"b"}`)
		c.timer = time.AfterFunc(or(s.After, 60*time.Second), func() { s.end(id, c, true, `{"t":"done"}`, 4000) })
	default:
		s.mu.Unlock()
		text(ws, `{"t":"full"}`)
		ws.Close(4409, "")
		return
	}
	s.mu.Unlock()

	for {
		typ, data, err := ws.Read(context.Background())
		s.mu.Lock()
		live := s.channels[id] == c
		paired := c.paired
		me.frames++
		other := c.socks[0]
		if other == me {
			other = c.socks[1]
		}
		s.mu.Unlock()
		if !live {
			return
		}
		if err != nil {
			s.end(id, c, paired, `{"t":"left"}`, 4410)
			ws.CloseNow()
			return
		}
		if typ != websocket.MessageBinary || !paired || len(data) > 65536 || me.frames > 16 {
			s.end(id, c, paired, "", 4400)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		other.ws.Write(ctx, websocket.MessageBinary, data)
		cancel()
	}
}

// end empties the channel and closes its sockets, if it is still in the given state.
func (s *Server) end(id string, c *channel, paired bool, msg string, code websocket.StatusCode) {
	s.mu.Lock()
	if s.channels[id] != c || c.paired != paired {
		s.mu.Unlock()
		return
	}
	delete(s.channels, id)
	c.timer.Stop()
	s.mu.Unlock()
	for _, k := range c.socks {
		if k != nil {
			if msg != "" {
				text(k.ws, msg)
			}
			go k.ws.Close(code, "")
		}
	}
}

func text(ws *websocket.Conn, msg string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ws.Write(ctx, websocket.MessageText, []byte(msg))
}
