package media

import (
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var (
	// ErrNames means that every name for a saved file is taken.
	ErrNames = errors.New("too many files with this name")
	// ErrNotWeb is an address that OpenURL does not take.
	ErrNotWeb = errors.New("only http and https addresses can be opened")
)

// SaveError means that Save wrote nothing.
type SaveError struct{ Err error }

func (e *SaveError) Error() string { return "the file could not be saved: " + e.Err.Error() }

func (e *SaveError) Unwrap() error { return e.Err }

// BrowserError means that no browser started for Address.
type BrowserError struct{ Address string }

func (e *BrowserError) Error() string {
	return "no browser could be started, open this address yourself: " + e.Address
}

// Types that http.DetectContentType does not know.
var byExtension = map[string]string{
	".mp4": "video/mp4", ".m4v": "video/mp4", ".mov": "video/quicktime", ".mkv": "video/x-matroska", ".webm": "video/webm",
	".avi": "video/x-msvideo", ".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".aac": "audio/aac", ".flac": "audio/flac",
	".ogg": "audio/ogg", ".opus": "audio/ogg", ".avif": "image/avif", ".heic": "image/heic", ".pdf": "application/pdf",
}

// Type is the MIME type of a file, from its first bytes and then its name.
func Type(name string, head []byte) string {
	t, _, _ := mime.ParseMediaType(http.DetectContentType(head))
	if t == "application/octet-stream" || t == "application/ogg" {
		if e, ok := byExtension[strings.ToLower(filepath.Ext(name))]; ok {
			return e
		}
	}
	return t
}

// Save writes data to a new file and returns its path. to may be empty (the
// current folder), a folder, or a file path. A file that exists is never replaced.
func Save(to, name string, data []byte) (string, error) {
	path := to
	if st, err := os.Stat(to); to == "" || (err == nil && st.IsDir()) || strings.HasSuffix(to, "/") || strings.HasSuffix(to, string(filepath.Separator)) {
		path = filepath.Join(to, CleanName(name))
	}
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(path, ext)
	for i := 1; i < 1000; i++ {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			path = fmt.Sprintf("%s (%d)%s", stem, i, ext)
			continue
		}
		if err != nil {
			return "", &SaveError{err}
		}
		_, err = f.Write(data)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(path)
			return "", &SaveError{err}
		}
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		return path, nil
	}
	return "", &SaveError{ErrNames}
}

// OpenURL opens an http or https address in the browser of this computer. It
// does nothing when SAFECOMMS_NO_OPEN=1.
func OpenURL(address string) error {
	if !webURL(address) {
		return ErrNotWeb
	}
	if os.Getenv("SAFECOMMS_NO_OPEN") == "1" {
		return nil
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	case "darwin":
		cmd = exec.Command("open", address)
	default:
		cmd = exec.Command("xdg-open", address)
	}
	if err := cmd.Start(); err != nil {
		return &BrowserError{address}
	}
	go cmd.Wait()
	return nil
}
