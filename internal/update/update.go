// Package update replaces the program with the newest release on GitHub:
// docs/PROTOCOL.md section 10.
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	releases  = "https://github.com/azvyae/safecomms/releases"
	envMark   = "SAFECOMMS_UPDATED"
	maxBinary = 100 << 20
)

// Why a check or an update failed, besides errors of the network.
var (
	ErrNoVersion   = errors.New("the releases page gave no version")
	ErrNoAnswer    = errors.New("no answer in time")
	ErrNotVersion  = errors.New("that is not a version")
	ErrTooBig      = errors.New("the download is too big")
	ErrWrite       = errors.New("the new file could not be written")
	ErrExecutable  = errors.New("the new file could not be made executable")
	ErrChecksum    = errors.New("the checksum does not match")
	ErrNoChecksum  = errors.New("the release has no checksum for this computer")
	ErrRedirects   = errors.New("too many redirects")
	ErrLeavesHTTPS = errors.New("the download leaves HTTPS")
	ErrReplace     = errors.New("the program file could not be replaced")
)

// StatusError is an HTTP answer that is not 200.
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("the server answered %d", e.Code) }

// FolderError is the folder of the program when nothing can be written there.
type FolderError struct{ Path string }

func (e *FolderError) Error() string { return e.Path + " cannot be written" }

// Updater knows where releases come from and which file to replace.
type Updater struct {
	base         string // address of the releases page
	path         string // the running program, without links
	goos, goarch string

	checkLimit, loadLimit time.Duration
}

// New is the updater of the running program.
func New() (*Updater, error) {
	path, err := os.Executable()
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return nil, err
	}
	return For(releases, path), nil
}

// For is an updater with another releases page and another program file, for tests.
func For(base, path string) *Updater {
	return &Updater{strings.TrimRight(base, "/"), path, runtime.GOOS, runtime.GOARCH, 3 * time.Second, 60 * time.Second}
}

// Restarted says whether this process was started by Restart.
func Restarted() bool { return os.Getenv(envMark) == "1" }

// parse reads X.Y.Z, with or without v.
func parse(v string) (out [3]uint64, ok bool) {
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 32)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

func newer(latest, current string) bool {
	l, ok1 := parse(latest)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

// Released says whether version is one that can be updated, not "dev".
func Released(version string) bool {
	_, ok := parse(version)
	return ok
}

// Check asks once which release is the newest. It takes at most 3 seconds. A
// version that is not a released one is never updated.
func (u *Updater) Check(ctx context.Context, current string) (latest string, isNewer bool, err error) {
	if !Released(current) {
		return "", false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, u.checkLimit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.base+"/latest", nil)
	if err != nil {
		return "", false, err
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return "", false, plainError(err)
	}
	res.Body.Close()
	_, tag, ok := strings.Cut(res.Header.Get("Location"), "/tag/v")
	if _, good := parse("v" + tag); !ok || !good {
		return "", false, ErrNoVersion
	}
	return tag, newer(tag, current), nil
}

// plainError leaves out the address that net/http puts in front.
func plainError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrNoAnswer
	}
	var u *url.Error
	if errors.As(err, &u) {
		return u.Err
	}
	return err
}

// Apply downloads release latest, checks it and puts it in the place of the
// program. progress may be nil; total is 0 when it is not known. When anything
// fails the old file stays.
func (u *Updater) Apply(ctx context.Context, latest string, progress func(done, total int64)) (err error) {
	if !Released(latest) {
		return ErrNotVersion
	}
	ctx, cancel := context.WithTimeout(ctx, u.loadLimit)
	defer cancel()
	// The new file is made first: a folder that cannot be written shows before the download.
	f, err := os.CreateTemp(filepath.Dir(u.path), ".safecomms-*.new")
	if err != nil {
		return &FolderError{filepath.Dir(u.path)}
	}
	temp := f.Name()
	defer func() {
		f.Close()
		if err != nil {
			os.Remove(temp)
		}
	}()

	name := "safecomms-" + u.goos + "-" + u.goarch
	if u.goos == "windows" {
		name += ".exe"
	}
	base := u.base + "/download/v" + strings.TrimPrefix(latest, "v") + "/"
	want, err := u.checksum(ctx, base+"checksums.txt", name)
	if err != nil {
		return err
	}
	res, err := u.get(ctx, base+name)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	h := sha256.New()
	total := max(res.ContentLength, 0)
	var done int64
	buf := make([]byte, 64<<10)
	for {
		n, rerr := res.Body.Read(buf)
		if done += int64(n); done > maxBinary {
			return ErrTooBig
		}
		h.Write(buf[:n])
		if _, err := f.Write(buf[:n]); err != nil {
			return ErrWrite
		}
		if progress != nil && n > 0 {
			progress(done, total)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return plainError(rerr)
		}
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return ErrChecksum
	}
	if f.Chmod(0o755) != nil && u.goos != "windows" {
		return ErrExecutable
	}
	if f.Sync() != nil || f.Close() != nil {
		return ErrWrite
	}
	return u.replace(temp)
}

// checksum finds the SHA-256 of name in the list of a release.
func (u *Updater) checksum(ctx context.Context, address, name string) (string, error) {
	res, err := u.get(ctx, address)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	sc := bufio.NewScanner(io.LimitReader(res.Body, 1<<20))
	for sc.Scan() {
		p := strings.Fields(sc.Text())
		if len(p) == 2 && strings.TrimPrefix(p[1], "*") == name && len(p[0]) == 2*sha256.Size {
			return p[0], nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", plainError(err)
	}
	return "", ErrNoChecksum
}

func (u *Updater) get(ctx context.Context, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{CheckRedirect: func(to *http.Request, via []*http.Request) error {
		if len(via) > 9 {
			return ErrRedirects
		}
		if via[0].URL.Scheme == "https" && to.URL.Scheme != "https" {
			return ErrLeavesHTTPS
		}
		return nil
	}}
	res, err := client.Do(req)
	if err != nil {
		return nil, plainError(err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, &StatusError{res.StatusCode}
	}
	return res, nil
}

func (u *Updater) old() string { return u.path + ".old" }

func (u *Updater) replace(temp string) error {
	if u.goos != "windows" {
		if os.Rename(temp, u.path) != nil {
			return ErrReplace
		}
		return nil
	}
	// Windows lets a running program be renamed, but not replaced.
	os.Remove(u.old())
	if os.Rename(u.path, u.old()) != nil {
		return ErrReplace
	}
	if os.Rename(temp, u.path) != nil {
		os.Rename(u.old(), u.path)
		return ErrReplace
	}
	return nil
}

// Clean removes the old program that an update leaves behind on Windows.
func (u *Updater) Clean() {
	if u.goos == "windows" {
		os.Remove(u.old())
	}
}

// Restart runs the new program with the same arguments. It returns only when it
// could not, or on Windows with the exit code of the new process.
func (u *Updater) Restart() (code int, err error) {
	return restart(u.path, os.Args, append(os.Environ(), envMark+"=1"))
}

// child runs a program in this terminal and waits for it.
func child(path string, args, env []string) (int, error) {
	// Ctrl+C reaches both processes. The new one decides what it means.
	// Notify, because on Windows Ignore would leave the default, which is to exit.
	ignored := make(chan os.Signal, 1)
	signal.Notify(ignored, os.Interrupt)
	defer signal.Stop(ignored)
	cmd := exec.Command(path, args[1:]...)
	cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = env, os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	return 0, err
}
