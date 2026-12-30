package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"

	"golang.org/x/term"

	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/update"
)

// updateFirst looks for a newer version before a session, installs it and runs
// it. stop means this process is over, with code. No failure blocks the start.
func updateFirst(out io.Writer, u *update.Updater) (code int, stop bool) {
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
	if !install(ctx, out, u, latest) {
		return 1, ctx.Err() != nil
	}
	done()
	if code, err = u.Restart(); err != nil {
		updateFailed(out, latest, err)
		return 0, false
	}
	return code, true
}

// updateNow is the command: safecomms update.
func updateNow(out io.Writer, u *update.Updater) int {
	if !update.Released(version) {
		fmt.Fprintf(out, "This is SafeComms %s, not a released version. It does not update itself.\n", version)
		return 1
	}
	ctx, done := signal.NotifyContext(context.Background(), os.Interrupt)
	defer done()
	latest, newer, err := u.Check(ctx, version)
	switch {
	case err != nil:
		fmt.Fprintf(out, "The newest version could not be looked up: %s.\n", media.Clean(err.Error()))
		return 1
	case !newer:
		fmt.Fprintf(out, "SafeComms %s is already the newest version.\n", version)
		return 0
	case !install(ctx, out, u, latest):
		return 1
	}
	fmt.Fprintf(out, "SafeComms %s is installed.\n", latest)
	return 0
}

func install(ctx context.Context, out io.Writer, u *update.Updater, latest string) bool {
	fmt.Fprintf(out, "SafeComms %s is available, updating from %s...\n", latest, version)
	f, ok := out.(*os.File)
	live := ok && term.IsTerminal(int(f.Fd())) // a log gets no moving line
	shown := int64(-1)
	err := u.Apply(ctx, latest, func(done, total int64) {
		if total == 0 || !live {
			return
		}
		if p := done * 100 / total; p != shown {
			shown = p
			fmt.Fprintf(out, "\rDownloading %d%%", p)
		}
	})
	if shown >= 0 {
		fmt.Fprintln(out)
	}
	if err != nil {
		updateFailed(out, latest, err)
	}
	return err == nil
}

func updateFailed(out io.Writer, latest string, err error) {
	fmt.Fprintf(out, "update to %s failed: %s. Install again with the line on https://safecomms.azvya.dev\n", latest, media.Clean(err.Error()))
}
