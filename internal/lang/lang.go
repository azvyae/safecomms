// Package lang holds every sentence the program shows, in English and in
// Indonesian, and says which language to use. en.go and id.go are the two
// catalogs: a new sentence goes into Text and into both.
package lang

import (
	"strings"

	"github.com/azvyae/safecomms/internal/link"
	"github.com/azvyae/safecomms/internal/words"
)

// Language is one catalog and what belongs to it.
type Language struct {
	Code  string     // "en" or "id"
	Words words.List // for new passphrases
	Text
}

// The languages.
var (
	English    = &Language{"en", words.English, english}
	Indonesian = &Language{"id", words.Indonesian, indonesian}
)

// Other returns the language that is not l.
func (l *Language) Other() *Language {
	if l == Indonesian {
		return English
	}
	return Indonesian
}

// ByCode returns the language "en" or "id", or nil.
func ByCode(code string) *Language {
	switch strings.ToLower(code) {
	case "en":
		return English
	case "id":
		return Indonesian
	}
	return nil
}

// Default is the language when no option names one: SAFECOMMS_LANG, then the
// language of the system, then English. Nothing is ever stored.
func Default(env func(string) string) *Language {
	return choose(env, systemLocale(env))
}

func choose(env func(string) string, locale string) *Language {
	if l := ByCode(env("SAFECOMMS_LANG")); l != nil {
		return l
	}
	// "id", "id_ID.UTF-8" or "id-ID"
	if code, _, _ := strings.Cut(strings.NewReplacer("-", "_", ".", "_", "@", "_").Replace(locale), "_"); strings.EqualFold(code, "id") {
		return Indonesian
	}
	return English
}

// localeOf reads the language of messages from the environment, as programs on
// unix do.
func localeOf(env func(string) string) string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := env(k); v != "" {
			return v
		}
	}
	return ""
}

// Command returns the English name of a chat command in any language, or "".
func Command(name string) string {
	name = strings.ToLower(name)
	en := english.commands()
	for _, t := range []Text{english, indonesian} {
		for i, c := range t.commands() {
			if c == name {
				return en[i]
			}
		}
	}
	return ""
}

func (t *Text) commands() [6]string {
	return [6]string{t.CmdSend, t.CmdOpen, t.CmdSave, t.CmdCancel, t.CmdBurn, t.CmdHelp}
}

// CommandName is the name in this language of a command with this English name.
func (l *Language) CommandName(english string) string {
	for i, c := range English.commands() {
		if c == english {
			return l.commands()[i]
		}
	}
	return english
}

// ListName is the name of a word list.
func (l *Language) ListName(list words.List) string {
	if list == words.Indonesian {
		return l.ListIndonesian
	}
	return l.ListEnglish
}

// Path is how the two sides are connected, from Session.Path.
func (l *Language) Path(path string) string {
	switch path {
	case link.PathDirect:
		return l.PathDirect
	case link.PathNAT:
		return l.PathNAT
	case link.PathNoNAT:
		return l.PathNoNAT
	case link.PathSame:
		return l.PathSame
	}
	return path
}
