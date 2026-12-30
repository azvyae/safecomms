package update

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		latest, current string
		want            bool
	}{
		{"0.2.0", "0.1.0", true}, {"0.10.0", "0.9.9", true}, {"1.0.0", "0.99.99", true}, {"v0.1.1", "0.1.0", true},
		{"0.1.0", "0.1.0", false}, {"0.1.0", "v0.1.0", false}, {"0.9.9", "0.10.0", false},
		{"0.2.0", "dev", false}, {"0.2.0", "", false}, {"0.2.0", "0.1.0-rc1", false}, {"0.2", "0.1.0", false},
		{"garbage", "0.1.0", false}, {"0.2.0.1", "0.1.0", false}, {"0.-2.0", "0.1.0", false}, {"0..1", "0.0.0", false}, {"+1.0.0", "0.1.0", false},
	} {
		if got := newer(c.latest, c.current); got != c.want {
			t.Errorf("newer(%q, %q) = %v", c.latest, c.current, got)
		}
	}
}

// release serves version 0.2.0 with a new program for this computer.
func release(t *testing.T, sums func(name, sum string) string) (*Updater, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "safecomms")
	if err := os.WriteFile(path, []byte("old program"), 0o700); err != nil {
		t.Fatal(err)
	}
	program := strings.Repeat("new program", 20_000)
	mux := http.NewServeMux()
	h := httptest.NewServer(mux)
	t.Cleanup(h.Close)
	u := For(h.URL+"/r/", path)
	name := "safecomms-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	mux.HandleFunc("/r/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, h.URL+"/r/tag/v0.2.0", http.StatusFound)
	})
	mux.HandleFunc("/r/tag/v0.2.0", func(http.ResponseWriter, *http.Request) { t.Error("the redirect was followed") })
	mux.HandleFunc("/r/download/v0.2.0/"+name, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/files/x", http.StatusFound) })
	mux.HandleFunc("/files/x", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(program)))
		fmt.Fprint(w, program)
	})
	mux.HandleFunc("/r/download/v0.2.0/checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, sums(name, fmt.Sprintf("%x", sha256.Sum256([]byte(program)))))
	})
	return u, program
}

func good(name, sum string) string {
	return strings.Repeat("0", 64) + "  safecomms-other-cpu\n" + sum + "  " + name + "\n"
}

func files(t *testing.T, u *Updater) map[string]string {
	t.Helper()
	out := map[string]string{}
	all, err := os.ReadDir(filepath.Dir(u.path))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range all {
		b, _ := os.ReadFile(filepath.Join(filepath.Dir(u.path), e.Name()))
		out[e.Name()] = string(b)
	}
	return out
}

func TestUpdate(t *testing.T) {
	u, program := release(t, good)
	latest, isNewer, err := u.Check(t.Context(), "0.1.0")
	if latest != "0.2.0" || !isNewer || err != nil {
		t.Fatal(latest, isNewer, err)
	}
	if latest, isNewer, err := u.Check(t.Context(), "0.2.0"); latest != "0.2.0" || isNewer || err != nil {
		t.Error(latest, isNewer, err)
	}
	var done, total int64
	if err := u.Apply(t.Context(), latest, func(d, n int64) { done, total = d, n }); err != nil {
		t.Fatal(err)
	}
	if done != int64(len(program)) || total != done {
		t.Error("progress", done, total)
	}
	if got := files(t, u); got["safecomms"] != program || (runtime.GOOS != "windows" && len(got) != 1) {
		t.Error("the program was not replaced, or something stayed", len(got))
	}
	if st, _ := os.Stat(u.path); runtime.GOOS != "windows" && st.Mode().Perm() != 0o755 {
		t.Error(st.Mode())
	}
}

// The renames of Windows work everywhere, so they are tested everywhere.
func TestReplaceOnWindows(t *testing.T) {
	u, _ := release(t, good)
	u.goos = "windows"
	temp := filepath.Join(filepath.Dir(u.path), "temp")
	os.WriteFile(temp, []byte("new"), 0o700)
	os.WriteFile(u.old(), []byte("older"), 0o700)
	if err := u.replace(temp); err != nil {
		t.Fatal(err)
	}
	if got := files(t, u); got["safecomms"] != "new" || got["safecomms.old"] != "old program" || len(got) != 2 {
		t.Error(got)
	}
	u.Clean()
	if got := files(t, u); len(got) != 1 {
		t.Error(got)
	}
	if u.replace(filepath.Join(filepath.Dir(u.path), "none")) == nil {
		t.Error("a missing file was accepted")
	}
	if got := files(t, u); got["safecomms"] != "new" {
		t.Error("the program is gone", got)
	}
}

func TestUpdateRefused(t *testing.T) {
	for name, sums := range map[string]func(string, string) string{
		"does not match":  func(name, _ string) string { return strings.Repeat("0", 64) + "  " + name + "\n" },
		"has no checksum": func(name, sum string) string { return sum + "  " + name + ".sig\n" },
	} {
		u, _ := release(t, sums)
		err := u.Apply(t.Context(), "0.2.0", nil)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
		if got := files(t, u); got["safecomms"] != "old program" || len(got) != 1 {
			t.Error(name, got)
		}
	}
	u, _ := release(t, good)
	if err := u.Apply(t.Context(), "0.3.0", nil); err == nil || !strings.Contains(err.Error(), "404") {
		t.Error(err)
	}
	if u.Apply(t.Context(), "../x", nil) == nil {
		t.Error("a strange version was accepted")
	}
	u.path = filepath.Join(filepath.Dir(u.path), "none", "safecomms")
	if err := u.Apply(t.Context(), "0.2.0", nil); err == nil || !strings.Contains(err.Error(), "cannot be written") {
		t.Error(err)
	}
}

func TestServerDown(t *testing.T) {
	stuck := make(chan struct{})
	h := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-stuck:
		case <-r.Context().Done():
		}
	}))
	u := For(h.URL, "x")
	u.checkLimit = 200 * time.Millisecond
	start := time.Now()
	if _, newer, err := u.Check(context.Background(), "0.1.0"); err == nil || newer {
		t.Error("a silent server gave a version")
	}
	close(stuck)
	h.Close()
	if _, newer, err := u.Check(context.Background(), "0.1.0"); err == nil || newer {
		t.Error("a dead server gave a version")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Error("it took", d)
	}
	// A version that never updates asks nothing.
	if _, newer, err := u.Check(context.Background(), "dev"); err != nil || newer {
		t.Error(newer, err)
	}

	plain := httptest.NewServer(http.NotFoundHandler())
	defer plain.Close()
	if _, newer, err := For(plain.URL, "x").Check(context.Background(), "0.1.0"); err == nil || newer {
		t.Error("a page without a redirect gave a version")
	}
}

func TestChild(t *testing.T) {
	if os.Getenv("SAFECOMMS_TEST_CHILD") == "1" {
		if !Restarted() {
			os.Exit(3)
		}
		os.Exit(7)
	}
	args := []string{os.Args[0], "-test.run=^TestChild$"}
	if code, err := child(os.Args[0], args, append(os.Environ(), "SAFECOMMS_TEST_CHILD=1", envMark+"=1")); code != 7 || err != nil {
		t.Error(code, err)
	}
	if _, err := child(filepath.Join(t.TempDir(), "none"), args, nil); err == nil {
		t.Error("a missing program was started")
	}
}
