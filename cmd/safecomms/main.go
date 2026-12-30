// Command safecomms is a chat for exactly two people who know the same 16 words.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/muesli/termenv"
	"golang.org/x/term"

	"github.com/azvyae/safecomms/internal/lang"
	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/session"
	"github.com/azvyae/safecomms/internal/tui"
	"github.com/azvyae/safecomms/internal/update"
	"github.com/azvyae/safecomms/internal/words"
)

var version = "dev" // set by the release build

const (
	defaultServer = "https://safecomms.azvya.dev"
	defaultSTUN   = "stun.cloudflare.com:3478"
)

type config struct {
	server    string
	stun      []string
	noPreview bool
	ascii     bool
	plain     bool
	showAddr  bool
	lanes     int
	noUpdate  bool
	lang      *lang.Language
	loopback  bool            // tests
	updater   *update.Updater // nil means no update check
	args      []string
}

type list []string

func (l *list) String() string { return strings.Join(*l, ",") }
func (l *list) Set(s string) error {
	*l = append(*l, s)
	return nil
}

var errLang = errors.New("lang")

// flagError says an error of package flag, which has only text, in language l.
func flagError(l *lang.Language, err error) error {
	text := err.Error()
	if errors.Is(err, flag.ErrHelp) {
		return err
	}
	if strings.HasSuffix(text, ": "+errLang.Error()) {
		return errors.New(l.FlagLang)
	}
	for _, f := range [][2]string{{lang.English.FlagUnknown, l.FlagUnknown}, {lang.English.FlagEmpty, l.FlagEmpty}} {
		if name, ok := strings.CutPrefix(text, strings.TrimSuffix(f[0], "%s")); ok {
			return fmt.Errorf(f[1], name)
		}
	}
	return err
}

// parse reads options and words in any order.
func parse(args []string, env func(string) string) (config, error) {
	c := config{lang: lang.Default(env), server: env("SAFECOMMS_SERVER"), noUpdate: env("SAFECOMMS_NO_UPDATE") == "1"}
	if c.server == "" {
		c.server = defaultServer
	}
	fs := flag.NewFlagSet("safecomms", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var stun list
	fs.StringVar(&c.server, "server", c.server, "")
	fs.Var(&stun, "stun", "")
	fs.BoolVar(&c.noPreview, "no-preview", false, "")
	fs.BoolVar(&c.ascii, "ascii", false, "")
	fs.BoolVar(&c.plain, "plain", false, "")
	fs.IntVar(&c.lanes, "lanes", session.MaxLanes, "")
	fs.Func("lang", "", func(s string) error {
		l := lang.ByCode(s)
		if l == nil {
			return errLang
		}
		c.lang = l
		return nil
	})
	fs.BoolVar(&c.noUpdate, "no-update", c.noUpdate, "")
	fs.BoolVar(&c.showAddr, "show-address", false, "")
	showVersion := fs.Bool("version", false, "")
	for {
		if err := fs.Parse(args); err != nil {
			return c, flagError(c.lang, err)
		}
		if fs.NArg() == 0 {
			break
		}
		c.args = append(c.args, fs.Arg(0))
		args = fs.Args()[1:]
	}
	if c.lanes < 0 || c.lanes > session.MaxLanes {
		return c, fmt.Errorf(c.lang.FlagLanes, session.MaxLanes)
	}
	if *showVersion {
		c.args = []string{"version"}
	}
	if stun == nil {
		stun = list{defaultSTUN}
	}
	for _, s := range stun {
		if s != "" { // --stun "" means none
			c.stun = append(c.stun, s)
		}
	}
	return c, nil
}

func main() { os.Exit(run()) }

func run() int {
	noCoreDumps()
	c, err := parse(os.Args[1:], os.Getenv)
	l := c.lang
	if errors.Is(err, flag.ErrHelp) {
		c.args = []string{"help"}
	} else if err != nil {
		fmt.Fprintf(os.Stderr, l.SeeHelp+"\n", err)
		return 2
	}
	updater, updaterErr := update.New()
	if updaterErr == nil {
		updater.Clean()
		if !c.noUpdate {
			c.updater = updater
		}
	}
	command := strings.Join(c.args, " ")
	switch {
	case command == "version":
		fmt.Println("safecomms", version)
		return 0
	case command == "help":
		fmt.Println(l.Usage + "\n  " + strings.ReplaceAll(l.Help, "\n", "\n  "))
		return 0
	case command == "doctor":
		return doctor(os.Stdout, c)
	case command == "update":
		if updaterErr != nil {
			fmt.Fprintf(os.Stderr, l.NoOwnFile+"\n", l.Error(updaterErr))
			return 1
		}
		return updateNow(os.Stdout, l, updater)
	case c.plain && command == "new":
		return plainNew(os.Stdout, l)
	case command != "":
		// The arguments may be the 16 words, so they are not repeated here.
		fmt.Fprintln(os.Stderr, l.NotCommand)
		return 2
	case c.plain:
		if code, stop := updateFirst(os.Stderr, l, c.updater); stop {
			return code
		}
		return plain(os.Stdin, os.Stdout, c, os.Getenv("SAFECOMMS_PASSPHRASE"))
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) || !consoleReady() {
		fmt.Fprintln(os.Stderr, l.NoTerminal)
		return 1
	}
	if code, stop := updateFirst(os.Stderr, l, c.updater); stop {
		return code
	}
	err = tui.Run(tui.Options{
		Open: func(ctx context.Context, phrase string, list words.List, onStage func(session.Stage, int)) (tui.Chat, error) {
			s, err := session.Open(ctx, phrase, session.Options{List: list, Server: c.server, STUN: c.stun, Lanes: c.lanes, OnStage: onStage})
			if err != nil {
				return nil, err
			}
			return s, nil
		},
		OpenURL:   media.OpenURL,
		NoPreview: c.noPreview,
		ASCII:     c.ascii || !utf8Terminal(runtime.GOOS, os.Getenv),
		Profile:   termenv.NewOutput(os.Stdout).EnvColorProfile(),
		Version:   version,
		Lang:      l,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, l.NoScreen+"\n", l.Error(err))
		return 1
	}
	return 0
}

// utf8Terminal guesses from the locale. Go writes UTF-16 to a Windows console,
// so there the code page does not matter.
func utf8Terminal(goos string, env func(string) string) bool {
	if goos == "windows" {
		return true
	}
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := strings.ToLower(env(k)); v != "" {
			return strings.Contains(v, "utf-8") || strings.Contains(v, "utf8")
		}
	}
	return false
}
