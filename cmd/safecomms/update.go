package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"

	"golang.org/x/term"

	"github.com/azvyae/safecomms/internal/lang"
	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/update"
)

// updateFirst looks for a newer version before a session, installs it and runs
// it. stop means this process is over, with code. No failure blocks the start.
func updateFirst(out io.Writer, l *lang.Language, u *update.Updater) (code int, stop bool) {
	if u == nil || update.Restarted() || !update.Released(version) {
		return 0, false
	}
	// Ctrl+C stops the download without leaving half a file behind.
	ctx, done := signal.NotifyContext(context.Background(), os.Interrupt)
	defer done()
	latest, newer, err := u.Check(ctx, version)
	if ctx.Err() != nil {
		return 1, true
	}
	if err != nil || !newer {
		return 0, false
	}
	if !install(ctx, out, l, u, latest) {
		return 1, ctx.Err() != nil
	}
	done()
	if code, err = u.Restart(); err != nil {
		updateFailed(out, l, latest, err)
		return 0, false
	}
	return code, true
}

// updateNow is the command: safecomms update.
func updateNow(out io.Writer, l *lang.Language, u *update.Updater) int {
	if !update.Released(version) {
		fmt.Fprintf(out, l.UpdateDev+"\n", version)
		return 1
	}
	ctx, done := signal.NotifyContext(context.Background(), os.Interrupt)
	defer done()
	latest, newer, err := u.Check(ctx, version)
	switch {
	case err != nil:
		fmt.Fprintf(out, l.UpdateNoLook+"\n", media.Clean(l.Error(err)))
		return 1
	case !newer:
		fmt.Fprintf(out, l.UpdateNewest+"\n", version)
		return 0
	case !install(ctx, out, l, u, latest):
		return 1
	}
	fmt.Fprintf(out, l.UpdateDone+"\n", latest)
	return 0
}

func install(ctx context.Context, out io.Writer, l *lang.Language, u *update.Updater, latest string) bool {
	fmt.Fprintf(out, l.UpdateFound+"\n", latest, version)
	f, ok := out.(*os.File)
	live := ok && term.IsTerminal(int(f.Fd())) // a log gets no moving line
	shown := int64(-1)
	err := u.Apply(ctx, latest, func(done, total int64) {
		if total == 0 || !live {
			return
		}
		if p := done * 100 / total; p != shown {
			shown = p
			fmt.Fprintf(out, "\r"+l.UpdatePercent, p)
		}
	})
	if shown >= 0 {
		fmt.Fprintln(out)
	}
	if err != nil {
		updateFailed(out, l, latest, err)
	}
	return err == nil
}

func updateFailed(out io.Writer, l *lang.Language, latest string, err error) {
	fmt.Fprintf(out, l.UpdateFailed+"\n", latest, media.Clean(l.Error(err)))
}
