package media

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"html"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ViewerError means that the viewer could not start.
type ViewerError struct{ Err error }

func (e *ViewerError) Error() string { return "the viewer could not start: " + e.Err.Error() }

func (e *ViewerError) Unwrap() error { return e.Err }

// PageText is what the pages of the viewer say, in the language Lang ("en").
type PageText struct{ Lang, Download, Note string }

// Viewer shows received files in the browser, from memory, on 127.0.0.1 only.
type Viewer struct {
	host  string
	text  PageText
	srv   *http.Server
	mu    sync.Mutex
	files map[string]viewed
}

type viewed struct {
	name, mime string
	data       []byte
}

// NewViewer starts the viewer on a random port.
func NewViewer(text PageText) (*Viewer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, &ViewerError{err}
	}
	v := &Viewer{host: ln.Addr().String(), text: text, files: map[string]viewed{}}
	v.srv = &http.Server{Handler: v, ReadHeaderTimeout: 10 * time.Second, ErrorLog: log.New(io.Discard, "", 0)}
	go v.srv.Serve(ln)
	return v, nil
}

// Add makes one file available and returns the address of its page.
func (v *Viewer) Add(name, mimeType string, data []byte) string {
	var b [16]byte
	rand.Read(b[:])
	id := hex.EncodeToString(b[:])
	v.mu.Lock()
	v.files[id] = viewed{CleanName(name), safeType(mimeType), data}
	v.mu.Unlock()
	return "http://" + v.host + "/" + id + "/"
}

// Close stops the viewer and forgets the files.
func (v *Viewer) Close() {
	v.srv.Close()
	v.mu.Lock()
	clear(v.files)
	v.mu.Unlock()
}

// safeType keeps only types a browser shows without running anything in them.
func safeType(t string) string {
	const other = "application/octet-stream"
	t, _, err := mime.ParseMediaType(t)
	if err != nil || strings.Contains(t, "svg") || strings.Contains(t, "xml") || strings.Contains(t, "html") {
		return other
	}
	for _, p := range []string{"image/", "video/", "audio/"} {
		if strings.HasPrefix(t, p) {
			return t
		}
	}
	return other
}

func (v *Viewer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; media-src 'self'; style-src 'unsafe-inline'")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	// Another host name here means a web page is trying to reach us by DNS rebinding.
	if r.Host != v.host {
		http.Error(w, "wrong host", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "read only", http.StatusMethodNotAllowed)
		return
	}
	id, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	v.mu.Lock()
	f, ok := v.files[id]
	v.mu.Unlock()
	switch {
	case ok && rest == "raw":
		h.Set("Content-Type", f.mime)
		if f.mime == "application/octet-stream" {
			h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.name}))
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(f.data))
	case ok && rest == "" && strings.HasSuffix(r.URL.Path, "/"):
		h.Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, f.page(v.text))
	default:
		http.Error(w, "nothing here", http.StatusNotFound)
	}
}

func (f viewed) page(t PageText) string {
	name := html.EscapeString(f.name)
	var body string
	switch kind, _, _ := strings.Cut(f.mime, "/"); kind {
	case "image":
		body = `<img src="raw" alt="` + name + `">`
	case "video":
		body = `<video src="raw" controls autoplay></video>`
	case "audio":
		body = `<audio src="raw" controls></audio>`
	default:
		body = `<a href="raw" download="` + name + `">` + html.EscapeString(t.Download) + ` ` + name + ` (` + Size(int64(len(f.data))) + `)</a>`
	}
	return `<!doctype html><html lang="` + t.Lang + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>SafeComms</title><style>
html,body{height:100%;margin:0;background:#080808;color:#d8d8d8;font:15px ui-monospace,Consolas,monospace}
body{display:grid;grid-template-rows:auto 1fr auto;place-items:center;gap:12px;padding:12px;box-sizing:border-box}
img,video{max-width:100%;max-height:calc(100vh - 90px)}a{color:#ffb000}p{margin:0;color:#8a8a8a;overflow-wrap:anywhere}
</style></head><body><p>` + name + `</p>` + body + `<p>` + html.EscapeString(t.Note) + `</p></body></html>`
}
