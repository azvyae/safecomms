package lang

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/azvyae/safecomms/internal/link"
	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/rendezvous"
	"github.com/azvyae/safecomms/internal/session"
	"github.com/azvyae/safecomms/internal/update"
	"github.com/azvyae/safecomms/internal/words"
)

var verbs = regexp.MustCompile(`%[^a-z%]*[a-z%]`)

// fits are the longest lines the screens can show at 80 columns.
func fits(name string) int {
	switch {
	case strings.HasPrefix(name, "Keys"), strings.HasPrefix(name, "Word"):
		return 78
	case strings.HasPrefix(name, "Home") && strings.HasSuffix(name, "What"):
		return 51
	case name == "HomeNew", name == "HomeJoin", name == "HomeLang", name == "HomeQuit":
		return 17
	case strings.HasPrefix(name, "Home"), strings.HasPrefix(name, "New"), strings.HasPrefix(name, "Entry"), name == "EndWiped", name == "EndSaved":
		return 74
	case name == "LabelYou", name == "LabelThem":
		return 4
	case name == "MarkOK", name == "MarkFail":
		return 7
	case name == "DocOK", name == "DocWarn", name == "DocFail":
		return 5
	}
	return 10000
}

func TestCatalogs(t *testing.T) {
	en, id := reflect.ValueOf(english), reflect.ValueOf(indonesian)
	for i := range en.NumField() {
		name, a, b := en.Type().Field(i).Name, en.Field(i).String(), id.Field(i).String()
		if a == "" || b == "" {
			t.Errorf("%s is missing in a catalog", name)
		}
		if x, y := verbs.FindAllString(a, -1), verbs.FindAllString(b, -1); !slices.Equal(x, y) {
			t.Errorf("%s has the verbs %q and %q", name, x, y)
		}
		for _, s := range []string{a, b} {
			if len(s) > fits(name) {
				t.Errorf("%s is %d wide: %q", name, len(s), s)
			}
			if strings.HasSuffix(s, "\n") || strings.ContainsFunc(s, func(r rune) bool { return r > 0x7e }) {
				t.Errorf("%s: %q", name, s)
			}
		}
	}
	for _, l := range []*Language{English, Indonesian} {
		if n := len(l.NewNever + l.NewWhy); n > 74 {
			t.Errorf("%s: the warning is %d wide", l.Code, n)
		}
		names := l.commands()
		help := strings.Split(l.Help, "\n")
		if len(help) != len(names) {
			t.Fatal(help)
		}
		for i, h := range help {
			if !strings.HasPrefix(h, "/"+names[i]+" ") {
				t.Errorf("help %d is %q", i, h)
			}
		}
	}
	if Command("BATAL") != "cancel" || Command("cancel") != "cancel" || Command("x") != "" || Indonesian.CommandName("open") != "buka" {
		t.Error("the names of the commands")
	}
}

// The catalog says every error of the lower packages as they do, and every one
// has another text in Indonesian.
func TestErrors(t *testing.T) {
	all := []error{
		&words.UnknownError{Pos: 3, Word: "zooo"}, &words.MixedError{Pos: 3, Word: "zoo", List: words.Indonesian}, &words.CountError{Got: 2},
		&rendezvous.ServerError{Why: rendezvous.ErrBroke}, &rendezvous.ServerError{Why: &rendezvous.StatusError{Status: "500 Oops"}}, &rendezvous.ServerError{Why: errors.New("x")},
		&rendezvous.AddressError{Address: "x"}, &link.NetworkError{Err: errors.New("x")}, &link.OfferError{Err: errors.New("x")},
		&session.LongTextError{Size: 9000}, &update.StatusError{Code: 404}, &update.FolderError{Path: "/x"},
		&media.SaveError{Err: media.ErrNames}, &media.BrowserError{Address: "x"}, &media.ViewerError{Err: errors.New("x")},
	}
	for _, why := range []error{session.ErrNoFile, session.ErrNotFile, session.ErrTooBig, session.ErrUnreadable} {
		all = append(all, &session.FileError{Why: why, Name: "a.jpg", Size: 300 << 20})
	}
	for _, k := range English.known() {
		all = append(all, k.err)
	}
	for _, err := range all {
		if got := English.Error(err); got != err.Error() {
			t.Errorf("%q and %q", got, err)
		}
		if got := Indonesian.Error(fmt.Errorf("around: %w", err)); got == "" || strings.Contains(got, err.Error()) {
			t.Errorf("%q is not translated: %q", err, got)
		}
	}
	strange := errors.New("strange")
	if Indonesian.Error(strange) != "strange" || Indonesian.Error(nil) != "" {
		t.Error("an unknown error keeps its text")
	}
	for err, want := range map[error]string{
		&rendezvous.ServerError{Why: context.DeadlineExceeded}:                  "server titik temu tidak bisa dihubungi: tidak ada jawaban tepat waktu",
		&media.SaveError{Err: &fs.PathError{Op: "open", Err: fs.ErrPermission}}: "file tidak bisa disimpan: tidak ada izin",
	} {
		if got := Indonesian.Error(err); got != want {
			t.Errorf("%q", got)
		}
	}
	for _, err := range []error{rendezvous.ErrTimeout, rendezvous.ErrLeft, link.ErrNoPath, session.ErrStopped, rendezvous.ErrFull, &rendezvous.ServerError{Why: strange}, rendezvous.ErrProtocol} {
		if English.Hint(err) == "" || English.Hint(err) == Indonesian.Hint(err) {
			t.Errorf("the hint for %v", err)
		}
	}
}

func TestDefault(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want *Language
	}{
		{nil, English},
		{map[string]string{"LANG": "id_ID.UTF-8"}, Indonesian},
		{map[string]string{"LANG": "id"}, Indonesian},
		{map[string]string{"LANG": "idx_ID"}, English},
		{map[string]string{"LANG": "en_ID.UTF-8"}, English},
		{map[string]string{"LC_ALL": "C", "LANG": "id_ID.UTF-8"}, English},
		{map[string]string{"LC_MESSAGES": "id_ID", "LANG": "en_US"}, Indonesian},
		{map[string]string{"SAFECOMMS_LANG": "en", "LANG": "id_ID"}, English},
		{map[string]string{"SAFECOMMS_LANG": "ID"}, Indonesian},
		{map[string]string{"SAFECOMMS_LANG": "fr", "LANG": "id_ID"}, Indonesian},
	} {
		env := func(k string) string { return c.env[k] }
		if got := choose(env, localeOf(env)); got != c.want {
			t.Errorf("%v: %s", c.env, got.Code)
		}
	}
	none := func(string) string { return "" }
	if choose(none, "id-ID") != Indonesian || choose(none, "en-US") != English { // Windows names
		t.Error("Windows names")
	}
	if Indonesian.Other() != English || English.Other() != Indonesian {
		t.Error("Other")
	}
}
