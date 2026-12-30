package lang

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"

	"github.com/azvyae/safecomms/internal/kex"
	"github.com/azvyae/safecomms/internal/link"
	"github.com/azvyae/safecomms/internal/media"
	"github.com/azvyae/safecomms/internal/rendezvous"
	"github.com/azvyae/safecomms/internal/session"
	"github.com/azvyae/safecomms/internal/update"
	"github.com/azvyae/safecomms/internal/words"
)

type known struct {
	err  error
	text string
}

// known lists the errors that are one fixed sentence.
func (l *Language) known() []known {
	return []known{
		{rendezvous.ErrTimeout, l.ErrTimeout},
		{rendezvous.ErrFull, l.ErrFull},
		{rendezvous.ErrLeft, l.ErrLeft},
		{rendezvous.ErrDone, l.ErrDone},
		{rendezvous.ErrProtocol, l.ErrProtocol},
		{rendezvous.ErrServer, l.ErrServer},
		{rendezvous.ErrBroke, l.ErrServerBroke},
		{rendezvous.ErrStrange, l.ErrServerStrange},
		{rendezvous.ErrBigFrame, l.ErrBigFrame},
		{link.ErrNoPath, l.ErrNoPath},
		{link.ErrClosed, l.ErrLinkClosed},
		{link.ErrStopped, l.Stopped},
		{kex.ErrTamper, l.ErrTamper},
		{session.ErrStopped, l.ErrHandshake},
		{session.ErrByYou, l.ErrByYou},
		{session.ErrByThem, l.ErrByThem},
		{session.ErrChanged, l.ErrChanged},
		{session.ErrOverLimit, fmt.Sprintf(l.ErrOverLimit, media.Size(session.MaxFile))},
		{session.ErrMemory, fmt.Sprintf(l.ErrMemory, media.Size(session.MaxHeld))},
		{session.ErrExtraData, l.ErrExtraData},
		{session.ErrDamaged, l.ErrDamaged},
		{session.ErrLaneBroken, l.ErrLaneBroken},
		{session.ErrSilent, l.ErrSilent},
		{session.ErrBroken, l.ErrBroken},
		{session.ErrBadRecord, l.ErrBadRecord},
		{session.ErrEnded, l.ErrEnded},
		{session.ErrNotText, l.ErrNotText},
		{update.ErrNoVersion, l.ErrNoVersion},
		{update.ErrNoAnswer, l.ErrNoAnswer},
		{update.ErrNotVersion, l.ErrNotVersion},
		{update.ErrTooBig, l.ErrBigDownload},
		{update.ErrWrite, l.ErrWrite},
		{update.ErrExecutable, l.ErrExecutable},
		{update.ErrChecksum, l.ErrChecksum},
		{update.ErrNoChecksum, l.ErrNoChecksum},
		{update.ErrRedirects, l.ErrRedirects},
		{update.ErrLeavesHTTPS, l.ErrLeavesHTTPS},
		{update.ErrReplace, l.ErrReplace},
		{media.ErrNames, l.ErrNames},
		{media.ErrNotWeb, l.ErrNotWeb},
	}
}

// Error says an error in this language. An error nobody knows here, such as one
// of the operating system, keeps its own words. Clean the result before it is
// shown: names in it may come from the other side.
func (l *Language) Error(err error) string {
	if err == nil {
		return ""
	}
	if s := l.typed(err); s != "" {
		return s
	}
	for _, k := range l.known() {
		if errors.Is(err, k.err) {
			return k.text
		}
	}
	var dns *net.DNSError
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return l.ErrNoAnswer
	case errors.As(err, &dns) && dns.IsNotFound:
		return fmt.Sprintf(l.ErrNoHost, dns.Name)
	case errors.Is(err, fs.ErrPermission):
		return l.ErrPermission
	case errors.Is(err, fs.ErrNotExist):
		return l.ErrNoFolder
	}
	return err.Error()
}

// typed says the errors that carry details, or "".
func (l *Language) typed(err error) string {
	var (
		unknown  *words.UnknownError
		mixed    *words.MixedError
		count    *words.CountError
		server   *rendezvous.ServerError
		status   *rendezvous.StatusError
		address  *rendezvous.AddressError
		network  *link.NetworkError
		offer    *link.OfferError
		long     *session.LongTextError
		file     *session.FileError
		answered *update.StatusError
		folder   *update.FolderError
		save     *media.SaveError
		browser  *media.BrowserError
		viewer   *media.ViewerError
	)
	switch {
	case errors.As(err, &unknown):
		return fmt.Sprintf(l.ErrWordUnknown, unknown.Pos, unknown.Word)
	case errors.As(err, &mixed):
		return fmt.Sprintf(l.ErrWordMixed, mixed.Pos, mixed.Word, l.ListInText(mixed.List))
	case errors.As(err, &count):
		return fmt.Sprintf(l.ErrWordCount, words.Count, count.Got)
	case errors.As(err, &server):
		return l.ErrServer + ": " + l.Error(server.Why)
	case errors.As(err, &status):
		return fmt.Sprintf(l.ErrServerStatus, status.Status)
	case errors.As(err, &address):
		return fmt.Sprintf(l.ErrServerAddress, address.Address)
	case errors.As(err, &network):
		return fmt.Sprintf(l.ErrNetwork, l.Error(network.Err))
	case errors.As(err, &offer):
		return fmt.Sprintf(l.ErrOffer, l.Error(offer.Err))
	case errors.As(err, &long):
		return fmt.Sprintf(l.ErrLongText, long.Size, session.MaxText)
	case errors.As(err, &file):
		switch file.Why {
		case session.ErrNoFile:
			return fmt.Sprintf(l.ErrNoFile, file.Name)
		case session.ErrNotFile:
			return fmt.Sprintf(l.ErrNotFile, file.Name)
		case session.ErrTooBig:
			return fmt.Sprintf(l.ErrTooBig, file.Name, media.Size(file.Size), media.Size(session.MaxFile))
		}
		return fmt.Sprintf(l.ErrUnreadable, file.Name)
	case errors.As(err, &answered):
		return fmt.Sprintf(l.ErrUpdateStatus, answered.Code)
	case errors.As(err, &folder):
		return fmt.Sprintf(l.ErrFolder, folder.Path)
	case errors.As(err, &save):
		return fmt.Sprintf(l.ErrSave, l.Error(save.Err))
	case errors.As(err, &browser):
		return fmt.Sprintf(l.ErrBrowser, browser.Address)
	case errors.As(err, &viewer):
		return fmt.Sprintf(l.ErrViewer, l.Error(viewer.Err))
	}
	return ""
}

// ListInText is the name of a word list inside a sentence.
func (l *Language) ListInText(list words.List) string {
	if list == words.Indonesian {
		return l.ListInTextIndonesian
	}
	return l.ListInTextEnglish
}

// Hint is one line of advice for an error of session.Open, or "".
func (l *Language) Hint(err error) string {
	switch {
	case errors.Is(err, rendezvous.ErrTimeout):
		return l.HintTimeout
	case errors.Is(err, rendezvous.ErrLeft):
		return l.HintLeft
	case errors.Is(err, link.ErrNoPath), errors.Is(err, rendezvous.ErrDone):
		return l.HintNoPath
	case errors.Is(err, kex.ErrTamper), errors.Is(err, session.ErrStopped):
		return l.HintTamper
	case errors.Is(err, rendezvous.ErrFull):
		return l.HintFull
	case errors.Is(err, rendezvous.ErrServer):
		return l.HintServer
	case errors.Is(err, rendezvous.ErrProtocol):
		return l.HintProtocol
	}
	return ""
}
