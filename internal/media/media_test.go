package media

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
)

func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"hello":              "hello",
		"a\nb\r\nc\td":       "a b c d",
		"\x1b[31mred\x1b[0m": "red",
		"\x1b]0;title\x07x":  "x",
		"\x1b]8;;http://e.vil\x1b\\y\x1b]8;;\x1b\\": "y",
		"\x1b]52;c;aGk=\x1b\\z":                     "z",
		"a\x07b\x08c\x7fd\x00":                      "abcd",
		"\u009b31mq\u009d0;t\u009cw":                "qw",
		"\x9b31m":                                   "\uFFFD31m",
		"\x1bPq#0\x1b\\p":                           "p",
		"\x1b(0x\x1bcy\x1b7":                        "xy",
		"\x1b]never ends":                           "never ends",
		"end\x1b":                                   "end",
		"end\x1b[":                                  "end",
		"\x1b[3\x1b[2Jk":                            "k",
		"\u202eabc\u202c\u2066d\u2069":              "abcd",
		"\u4f60\u597d \U0001F468\u200d\U0001F469":   "\u4f60\u597d \U0001F468\u200d\U0001F469",
	} {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func FuzzClean(f *testing.F) {
	f.Add("\x1b[31m\x1b]0;x\x07\u009b")
	f.Fuzz(func(t *testing.T, s string) {
		for _, r := range Clean(s) {
			if unicode.IsControl(r) {
				t.Fatalf("%q left in %q", r, s)
			}
		}
		CleanName(s)
		Links(Clean(s))
	})
}

func TestLinks(t *testing.T) {
	got := Links(`see https://a.example/x?y=1, (http://b.example/wiki/A_(b)) javascript:alert(1) file:///etc ftp://c HTTPS://D.example. "https://e.example" https:// http://[bad`)
	want := []string{"https://a.example/x?y=1", "http://b.example/wiki/A_(b)", "HTTPS://D.example", "https://e.example"}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	if h := Hyperlink("https://a.example/\x1b\u00e9 ", "x"); h != "\x1b]8;;https://a.example/%1B%C3%A9%20\x1b\\x\x1b]8;;\x1b\\" {
		t.Errorf("%q", h)
	}
}

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{
		"photo.jpg": "photo.jpg", "../../etc/passwd": "passwd", `C:\Windows\evil.exe`: "evil.exe", "": "file", "..": "file",
		"/": "file", ".bashrc": "bashrc", "a\x1b[31mb.txt": "ab.txt", "CON.txt": "_CON.txt", "a:b?.png": "a_b_.png", "x. ": "x",
		"\u202egnp.exe": "gnp.exe", "-rf": "rf",
	} {
		if got := CleanName(in); got != want {
			t.Errorf("CleanName(%q) = %q, want %q", in, got, want)
		}
	}
	long := CleanName(strings.Repeat("\u00e9", 300) + ".jpeg")
	if len(long) > 150 || !strings.HasSuffix(long, "\u00e9.jpeg") {
		t.Errorf("%d bytes, %q", len(long), long)
	}
}

func TestType(t *testing.T) {
	for _, c := range []struct{ name, head, want string }{
		{"a.txt", "\x89PNG\r\n\x1a\n", "image/png"}, {"a.mov", "\x00\x01\x02\x03", "video/quicktime"},
		{"a.png", "<html><script>", "text/html"}, {"a", "\x00\x01", "application/octet-stream"}, {"a.bin", "", "text/plain"},
	} {
		if got := Type(c.name, []byte(c.head)); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestSave(t *testing.T) {
	dir := t.TempDir()
	for _, want := range []string{"a.txt", "a (1).txt", "a (2).txt"} {
		p, err := Save(dir, "../a.txt", []byte("x"))
		if err != nil || p != filepath.Join(dir, want) {
			t.Errorf("%s %v", p, err)
		}
	}
	p, err := Save(filepath.Join(dir, "b.dat"), "a.txt", []byte("y"))
	if b, _ := os.ReadFile(p); err != nil || string(b) != "y" || filepath.Base(p) != "b.dat" {
		t.Error(p, err)
	}
	if _, err := Save(filepath.Join(dir, "none", "b"), "a", nil); err == nil {
		t.Error("saved into a folder that does not exist")
	}
	t.Chdir(dir)
	if p, err := Save("", "c.txt", nil); err != nil || filepath.Base(p) != "c.txt" {
		t.Error(p, err)
	}
}

func picture(w, h int) image.Image {
	m := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}})
	for i := range m.Pix {
		m.Pix[i] = byte(i % w * 2 / w)
	}
	return m
}

func TestPreview(t *testing.T) {
	enc := map[string]func(io.Writer) error{
		"image/png":  func(w io.Writer) error { return png.Encode(w, picture(400, 200)) },
		"image/jpeg": func(w io.Writer) error { return jpeg.Encode(w, picture(400, 200), nil) },
		"image/gif":  func(w io.Writer) error { return gif.Encode(w, picture(400, 200), nil) },
	}
	for mime, f := range enc {
		var b bytes.Buffer
		if err := f(&b); err != nil {
			t.Fatal(err)
		}
		s, ok := Preview(b.Bytes(), mime, 40, 16)
		lines := strings.Split(s, "\n")
		if !ok || len(lines) != 10 || strings.Count(lines[0], "\u2580") != 40 {
			t.Errorf("%s: %v, %d lines", mime, ok, len(lines))
		}
		if mime == "image/png" && !strings.HasPrefix(s, "\x1b[38;2;255;0;0;48;2;255;0;0m") {
			t.Errorf("wrong colour: %q", s[:40])
		}
		if s, ok := Preview256(b.Bytes(), mime, 40, 16); !ok || !strings.Contains(s, "38;5;") {
			t.Error("no 256 colour preview")
		}
		for n := 0; n < b.Len(); n += 1 + b.Len()/50 {
			Preview(b.Bytes()[:n], mime, 40, 16)
		}
	}
	if _, ok := Preview([]byte("hello"), "image/png", 40, 16); ok {
		t.Error("text is not a picture")
	}
	if s, ok := Preview(tiny(t, 1, 300), "image/png", 40, 16); !ok || strings.Count(s, "\n") != 15 {
		t.Error("a thin picture", ok)
	}
}

func TestPreviewWebP(t *testing.T) {
	b, _ := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if _, ok := Preview(b, "image/webp", 40, 16); !ok {
		t.Error("no preview")
	}
}

func tiny(t *testing.T, w, h int) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, picture(w, h)); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestPreviewBomb(t *testing.T) {
	b := tiny(t, 2, 2)
	binary.BigEndian.PutUint32(b[16:], 30000)
	binary.BigEndian.PutUint32(b[20:], 30000)
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
	if c, _, err := image.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width != 30000 {
		t.Fatal("bad test picture", err)
	}
	if _, ok := Preview(b, "image/png", 40, 16); ok {
		t.Error("a picture of 900 megapixels was decoded")
	}
}

func get(t *testing.T, url string, head map[string]string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", url, nil)
	for k, v := range head {
		if k == "Host" {
			req.Host = v
		}
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func TestViewer(t *testing.T) {
	v, err := NewViewer(PageText{Lang: "id", Download: "Unduh", Note: "Dari memori."})
	if err != nil {
		t.Fatal(err)
	}
	video := v.Add(`<script>"x".mp4`, "video/mp4", []byte("0123456789"))
	if !strings.HasPrefix(video, "http://127.0.0.1:") || len(video) != len("http://"+v.host)+34 {
		t.Error(video)
	}
	res, body := get(t, video, nil)
	if res.StatusCode != 200 || !strings.Contains(body, "<video") || strings.Contains(body, "<script") {
		t.Error(res.Status, body)
	}
	for k, want := range map[string]string{
		"Cache-Control": "no-store", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer",
		"Content-Security-Policy": "default-src 'none'; img-src 'self'; media-src 'self'; style-src 'unsafe-inline'",
	} {
		if got := res.Header.Get(k); got != want {
			t.Errorf("%s: %q", k, got)
		}
	}
	res, body = get(t, video+"raw", map[string]string{"Range": "bytes=2-4"})
	if res.StatusCode != 206 || body != "234" || res.Header.Get("Content-Type") != "video/mp4" || res.Header.Get("Cache-Control") != "no-store" {
		t.Error(res.Status, body, res.Header)
	}
	if res, _ := get(t, video, map[string]string{"Host": "evil.example"}); res.StatusCode != 403 {
		t.Error("another host name got", res.Status)
	}
	for _, p := range []string{"/", "/" + strings.Repeat("0", 32) + "/"} {
		if res, _ := get(t, "http://"+v.host+p, nil); res.StatusCode != 404 {
			t.Error(p, res.Status)
		}
	}
	if res, _ := get(t, video+"other", nil); res.StatusCode != 404 {
		t.Error(res.Status)
	}
	for _, m := range []string{"text/html", "image/svg+xml", "application/xhtml+xml", "text/xml", "application/pdf", "text/javascript", "", "image/;;"} {
		u := v.Add("x.html", m, []byte("<script>alert(1)</script>"))
		res, _ := get(t, u+"raw", nil)
		if res.Header.Get("Content-Type") != "application/octet-stream" || !strings.HasPrefix(res.Header.Get("Content-Disposition"), "attachment") {
			t.Errorf("%s is served as %s", m, res.Header.Get("Content-Type"))
		}
	}
	v.Close()
	if _, err := http.Get(video); err == nil {
		t.Error("still serving after Close")
	}
}

func TestOpenURL(t *testing.T) {
	t.Setenv("SAFECOMMS_NO_OPEN", "1")
	if err := OpenURL("https://example.com"); err != nil {
		t.Error(err)
	}
	for _, u := range []string{"file:///etc/passwd", "javascript:alert(1)", "-x", "", "http://"} {
		if OpenURL(u) == nil {
			t.Errorf("%q was accepted", u)
		}
	}
}
