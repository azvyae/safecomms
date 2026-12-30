package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pion/stun/v4"

	"github.com/azvyae/safecomms/internal/lang"
	"github.com/azvyae/safecomms/internal/sigtest"
	"github.com/azvyae/safecomms/internal/update"
	"github.com/azvyae/safecomms/internal/words"
)

func noEnv(string) string { return "" }

func TestFlags(t *testing.T) {
	c, err := parse([]string{"doctor", "--show-address", "--server", "http://x", "--stun", "a:1", "--stun=b:2"}, noEnv)
	if err != nil || !c.showAddr || c.server != "http://x" || !slices.Equal(c.stun, []string{"a:1", "b:2"}) || !slices.Equal(c.args, []string{"doctor"}) {
		t.Errorf("%+v %v", c, err)
	}
	c, _ = parse([]string{"--plain", "new"}, func(string) string { return "http://env" })
	if !c.plain || c.server != "http://env" || c.stun[0] != defaultSTUN || c.args[0] != "new" {
		t.Errorf("%+v", c)
	}
	if c, _ = parse([]string{"--stun", ""}, noEnv); c.stun != nil || c.server != defaultServer {
		t.Errorf("%+v", c)
	}
	if c.lanes != 4 || c.noUpdate {
		t.Errorf("%+v", c)
	}
	if c, _ = parse([]string{"--lanes", "0", "--no-update"}, noEnv); c.lanes != 0 || !c.noUpdate {
		t.Errorf("%+v", c)
	}
	if c, _ = parse(nil, func(k string) string { return map[string]string{"SAFECOMMS_NO_UPDATE": "1"}[k] }); !c.noUpdate {
		t.Error("SAFECOMMS_NO_UPDATE is ignored")
	}
	if _, err := parse([]string{"--lanes", "5"}, noEnv); err == nil {
		t.Error("5 lanes were accepted")
	}
	if _, err := parse([]string{"--nope"}, noEnv); err == nil {
		t.Error("an unknown option was accepted")
	}
}

func TestLanguageFlag(t *testing.T) {
	env := func(k string) string { return map[string]string{"SAFECOMMS_LANG": "id"}[k] }
	if c, err := parse([]string{"doctor"}, env); err != nil || c.lang != lang.Indonesian {
		t.Error("SAFECOMMS_LANG is ignored", err)
	}
	if c, err := parse([]string{"doctor", "--lang", "en"}, env); err != nil || c.lang != lang.English {
		t.Error("--lang is weaker than SAFECOMMS_LANG", err)
	}
	for _, c := range []struct{ args, want string }{
		{"--lang fr", "--lang hanya menerima id atau en"},
		{"--nope", "pilihan -nope tidak dikenal"},
		{"--server", "pilihan -server butuh isi"},
		{"--lanes 9", "--lanes hanya menerima angka 0 sampai 4"},
	} {
		if _, err := parse(strings.Fields(c.args), env); err == nil || err.Error() != c.want {
			t.Errorf("%s: %v", c.args, err)
		}
	}
	if _, err := parse([]string{"--nope", "--lang", "en"}, noEnv); err == nil {
		t.Error("no error")
	}
}

func TestPlainIndonesian(t *testing.T) {
	h := httptest.NewServer(&sigtest.Server{})
	defer h.Close()
	phrase, _ := words.New(words.Indonesian)
	begin := func(l *lang.Language) (*io.PipeWriter, *screen, chan int) {
		r, w := io.Pipe()
		out, code := &screen{}, make(chan int, 1)
		go func() { code <- plain(r, out, config{lang: l, server: h.URL, loopback: true}, phrase) }()
		return w, out, code
	}
	in, a, codeA := begin(lang.Indonesian)
	_, b, codeB := begin(lang.English)
	seal := a.wait(t, `\[open\] seal: [a-z ]+ path: langsung, jaringan yang sama`)
	other := b.wait(t, `\[open\] seal: [a-z ]+ path: direct, same network`)
	sealed := strings.Fields(seal)[2:6]
	if !slices.Equal(sealed, strings.Fields(other)[2:6]) || !words.Has(words.Indonesian, sealed[0]) {
		t.Error(seal, other)
	}
	a.wait(t, `\[status\] menyiapkan kunci`)
	a.wait(t, `\[status\] bertukar kunci`)
	fmt.Fprintln(in, "/bantuan")
	a.wait(t, `\[help\] /kirim <file> .*`)
	fmt.Fprintln(in, "/buka 9")
	a.wait(t, `\[error\] tidak ada apa pun dengan nomor 9`)
	fmt.Fprintln(in, "/bakar")
	a.wait(t, `\[ended\] kamu membakar saluran`)
	b.wait(t, `\[ended\] the other side burned the channel`)
	if x, y := <-codeA, <-codeB; x != 0 || y != 0 {
		t.Error("exit codes", x, y)
	}

	var out screen
	if plain(strings.NewReader("satu dua\n"), &out, config{lang: lang.Indonesian, server: h.URL}, "") != 1 {
		t.Error("exit code")
	}
	out.wait(t, `\[error\] frasa sandi terdiri dari 16 kata, yang ini 2 kata|\[error\] kata ke-1, "satu", tidak ada di daftar kata|\[error\] kata ke-2, "dua", tidak ada di daftar kata`)
	var list bytes.Buffer
	plainNew(&list, lang.Indonesian)
	if _, l, err := words.Normalize(list.String(), words.English); err != nil || l != words.Indonesian {
		t.Error(list.String(), err)
	}
}

func TestDoctorIndonesian(t *testing.T) {
	var out bytes.Buffer
	if doctor(&out, config{lang: lang.Indonesian, server: "ftp://x"}) != 1 {
		t.Error("exit code")
	}
	for _, want := range []string{"OK    Ini SafeComms", "GAGAL ftp://x (alamat server", "AWAS  Tidak ada server STUN"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is missing:\n%s", want, out.String())
		}
	}
}

func TestUTF8(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if !utf8Terminal("linux", env(map[string]string{"LANG": "en_US.UTF-8"})) || utf8Terminal("linux", env(map[string]string{"LC_ALL": "C", "LANG": "en_US.UTF-8"})) || utf8Terminal("darwin", noEnv) || !utf8Terminal("windows", noEnv) {
		t.Error("wrong guess")
	}
}

// screen collects output and waits for lines in it.
type screen struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *screen) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *screen) wait(t *testing.T, pattern string) string {
	t.Helper()
	re := regexp.MustCompile("(?m)^" + pattern + "$")
	for range 1000 {
		s.mu.Lock()
		text := s.b.String()
		s.mu.Unlock()
		if m := re.FindString(text); m != "" {
			return m
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%q did not come. Output:\n%s", pattern, s.b.String())
	return ""
}

func TestPlain(t *testing.T) {
	t.Setenv("SAFECOMMS_NO_OPEN", "1")
	h := httptest.NewServer(&sigtest.Server{})
	defer h.Close()
	phrase, _ := words.New(words.English)
	c := config{lang: lang.English, server: h.URL, loopback: true, lanes: 4}
	type side struct {
		in   *io.PipeWriter
		out  *screen
		code chan int
	}
	begin := func(phrase string) side {
		r, w := io.Pipe()
		s := side{w, &screen{}, make(chan int, 1)}
		go func() { s.code <- plain(r, s.out, c, phrase) }()
		return s
	}
	a, b := begin(phrase), begin("")
	b.out.wait(t, `\[status\] type the 16 words and press Enter`)
	fmt.Fprintln(b.in, phrase)
	seal := a.out.wait(t, `\[open\] seal: [a-z]+ [a-z]+ [a-z]+ [a-z]+ path: direct, same network`)
	if b.out.wait(t, `\[open\] .*`) != seal {
		t.Error("the seals differ")
	}
	for _, l := range []string{"deriving keys", "contacting rendezvous", "paired", "connecting", "handshake"} {
		a.out.wait(t, `\[status\] `+l)
	}

	fmt.Fprintln(a.in, "hello https://example.com/x")
	b.out.wait(t, `\[them\] hello https://example.com/x`)
	b.out.wait(t, `\[link\] 1 https://example.com/x`)
	fmt.Fprintln(b.in, "/open 1")
	b.out.wait(t, `\[opened\] https://example.com/x`)

	dir := t.TempDir()
	data := make([]byte, 200_000)
	rand.Read(data)
	os.WriteFile(filepath.Join(dir, "my photo.jpg"), data, 0o600)
	fmt.Fprintf(a.in, "/send \"%s\"\n", filepath.Join(dir, "my photo.jpg"))
	a.out.wait(t, `\[sending\] 1 my photo.jpg 200000`)
	b.out.wait(t, `\[receiving\] 2 my photo.jpg 200000`)
	b.out.wait(t, `\[file\] 2 my photo.jpg 200000`)
	a.out.wait(t, `\[sent\] my photo.jpg 200000`)
	fmt.Fprintf(b.in, "/save 2 %s\n", dir)
	b.out.wait(t, `\[saved\] .*my photo \(1\)\.jpg`)
	if got, _ := os.ReadFile(filepath.Join(dir, "my photo (1).jpg")); !bytes.Equal(got, data) {
		t.Error("the saved file differs")
	}
	big := filepath.Join(dir, "big.bin")
	os.WriteFile(big, make([]byte, 100<<20), 0o600)
	a.out.wait(t, `\[lanes\] 4`)
	b.out.wait(t, `\[lanes\] 4`)
	fmt.Fprintf(a.in, "/send %s\n", big)
	b.out.wait(t, `\[receiving\] 3 big.bin 104857600`)
	fmt.Fprintln(b.in, "/cancel")
	b.out.wait(t, `\[cancelled\] 3 big.bin by you`)
	a.out.wait(t, `\[cancelled\] 2 big.bin by them`)
	fmt.Fprintln(b.in, "/cancel 3")
	b.out.wait(t, `\[error\] big.bin is not moving`)
	b.out.mu.Lock()
	text := b.out.b.String()
	b.out.mu.Unlock()
	if strings.Index(text, "[lanes]") < strings.Index(text, "[open]") {
		t.Error("[lanes] came before [open]")
	}
	fmt.Fprintln(b.in, "/what")
	b.out.wait(t, `\[error\] there is no command /what.*`)

	a.in.Close() // the end of the input burns
	a.out.wait(t, `\[ended\] you burned the channel`)
	b.out.wait(t, `\[ended\] the other side burned the channel`)
	if x, y := <-a.code, <-b.code; x != 0 || y != 0 {
		t.Error("exit codes", x, y)
	}
}

func TestPlainFails(t *testing.T) {
	h := httptest.NewServer(&sigtest.Server{Wait: time.Second})
	defer h.Close()
	phrase, _ := words.New(words.English)
	var out screen
	if plain(strings.NewReader(""), &out, config{lang: lang.English, server: h.URL, loopback: true}, phrase) != 1 {
		t.Error("exit code")
	}
	out.wait(t, `\[status\] waiting for the other side 1s`)
	out.wait(t, `\[error\] the other side did not come in time`)
	out.wait(t, `\[hint\] Both must press Enter.*`)
	if plain(strings.NewReader("one two\n"), &out, config{lang: lang.English, server: h.URL}, "") != 1 {
		t.Error("exit code")
	}
	out.wait(t, `\[error\] word 1, "one", is not .*|\[error\] word 2, .*|\[error\] a passphrase has 16 words, this one has 2`)
}

// stunServer answers binding requests with the sender's address, port plus add.
func stunServer(t *testing.T, add int) string {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			m := &stun.Message{Raw: append([]byte(nil), buf[:n]...)}
			if m.Decode() != nil {
				continue
			}
			res := stun.MustBuild(stun.NewTransactionIDSetter(m.TransactionID), stun.BindingSuccess, &stun.XORMappedAddress{IP: net.IPv4(203, 0, 113, 77), Port: from.Port + add})
			conn.WriteToUDP(res.Raw, from)
		}
	}()
	return conn.LocalAddr().String()
}

func TestDoctor(t *testing.T) {
	h := httptest.NewServer(&sigtest.Server{Day: "2026-12-30"})
	defer h.Close()
	old := natServers
	defer func() { natServers = old }()

	same := stunServer(t, 0)
	natServers = [3]string{same, stunServer(t, 0)}
	var out bytes.Buffer
	if code := doctor(&out, config{lang: lang.English, server: h.URL, stun: []string{same}}); code != 0 {
		t.Error("exit code", code)
	}
	for _, want := range []string{"Its day is 2026-12-30", "opens channels", "203.0.x.x", "direct links should work"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is missing:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "203.0.113.77") {
		t.Error("the whole address was printed")
	}

	natServers[1] = stunServer(t, 5)
	out.Reset()
	if doctor(&out, config{lang: lang.English, server: h.URL, stun: []string{same}, showAddr: true}) != 0 || !strings.Contains(out.String(), "Strict NAT") || !strings.Contains(out.String(), "203.0.113.77") {
		t.Error(out.String())
	}

	h.Close()
	out.Reset()
	if doctor(&out, config{lang: lang.English, server: h.URL}) != 1 || !strings.Contains(out.String(), "FAIL") {
		t.Error(out.String())
	}
}

func TestMask(t *testing.T) {
	if got := maskAddress(netip.MustParseAddr("2001:db8:1::1")); got != "2001:db8:..." {
		t.Error(got)
	}
}

// Needs the internet: SAFECOMMS_REAL_STUN=1 go test -run RealSTUN -v ./cmd/safecomms
func TestRealSTUN(t *testing.T) {
	if os.Getenv("SAFECOMMS_REAL_STUN") != "1" {
		t.Skip("SAFECOMMS_REAL_STUN is not set")
	}
	var out bytes.Buffer
	checkNetwork(func(s state, format string, a ...any) {
		fmt.Fprintf(&out, "%d "+format+"\n", append([]any{s}, a...)...)
	}, config{lang: lang.English, stun: []string{defaultSTUN}})
	t.Log(out.String())
	if strings.Contains(out.String(), fmt.Sprint(bad, " ")) {
		t.Error("no answer from the real STUN server")
	}
}

func TestUpdateCommand(t *testing.T) {
	old := version
	defer func() { version = old }()
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			http.Redirect(w, r, "/tag/v0.2.0", http.StatusFound)
			return
		}
		http.NotFound(w, r) // so an update always fails here
	}))
	defer h.Close()
	path := filepath.Join(t.TempDir(), "safecomms")
	os.WriteFile(path, []byte("old"), 0o700)
	u := update.For(h.URL, path)
	first := func() string {
		var out bytes.Buffer
		if code, stop := updateFirst(&out, lang.English, u); code != 0 && stop {
			t.Error("the start was blocked", code)
		}
		return out.String()
	}
	now := func(want int) string {
		var out bytes.Buffer
		if code := updateNow(&out, lang.English, u); code != want {
			t.Error("exit code", code)
		}
		return out.String()
	}
	doctorLine := func() string {
		var out bytes.Buffer
		checkVersion(func(_ state, format string, a ...any) { fmt.Fprintf(&out, format, a...) }, lang.English, u)
		return out.String()
	}

	version = "0.1.0"
	const failed = "SafeComms 0.2.0 is available, updating from 0.1.0...\nupdate to 0.2.0 failed: the server answered 404. Install again with the line on https://safecomms.azvya.dev\n"
	if got := first(); got != failed {
		t.Errorf("%q", got)
	}
	if got := now(1); got != failed {
		t.Errorf("%q", got)
	}
	if got := doctorLine(); !strings.Contains(got, "SafeComms 0.2.0 is available") {
		t.Error(got)
	}
	t.Run("restarted", func(t *testing.T) {
		t.Setenv("SAFECOMMS_UPDATED", "1")
		if got := first(); got != "" {
			t.Error("checked again after an update:", got)
		}
	})
	version = "0.2.0"
	if got := first() + now(0) + doctorLine(); got != "SafeComms 0.2.0 is already the newest version.\nThis is the newest version." {
		t.Errorf("%q", got)
	}
	version = "dev"
	if got := first(); got != "" {
		t.Error(got)
	}
	now(1)
	h.Close()
	version = "0.1.0"
	if got := first(); got != "" {
		t.Error("a dead server is not worth a line:", got)
	}
	if got := now(1); !strings.Contains(got, "could not be looked up") {
		t.Error(got)
	}
	if code, stop := updateFirst(io.Discard, lang.English, nil); code != 0 || stop {
		t.Error("updates that are off did something")
	}
	if data, _ := os.ReadFile(path); string(data) != "old" {
		t.Error("the program changed")
	}
}
