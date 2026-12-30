package lang

// Text is a catalog. The fields say where each sentence is shown.
type Text struct {
	// The names of the chat commands. Both sets work in every language.
	CmdSend, CmdOpen, CmdSave, CmdCancel, CmdBurn, CmdHelp string

	// The full screen: frame and key strips.
	Tagline, TooSmall, KeysHome, KeysNew, KeysEntry, KeysConnect, KeysRetry, KeysEnded string

	// Home.
	HomeLead, HomeNote, HomeNew, HomeNewWhat, HomeJoin, HomeJoinWhat, HomeLang, HomeLangWhat, HomeQuit,
	HomeQuitWhat, HomeLangNote string

	// New words.
	NewTitle, NewGive, NewNever, NewWhy, NewWhy2, NewReady, NewWait string

	// Entering words. The %s of WordOther is ListEnglish or ListIndonesian.
	EntryTitle, EntryHow, EntryPaste, EntryCount, EntryList, EntryReady, EntryWithin, ListEnglish,
	ListIndonesian, WordMany, WordUnknown, WordOther string

	// Connecting.
	ConnectTitle, StepKeys, StepContact, StepWait, StepPath, StepHandshake, MarkOK, MarkFail string

	// The chat.
	Placeholder, Welcome, ChannelOpen, Lanes, Seal, SealSame, LabelYou, LabelThem, Scroll, Burning,
	BurnAsk, Older, Opened, Saved, StateReceiving, StateSending, StateSent, StateReady, StateFailed,
	StateByYou, StateByThem string

	// How the two sides are connected.
	PathDirect, PathNAT, PathNoNAT, PathSame string

	// The end.
	EndTitle, EndYou, EndThem, EndLost, EndWiped, EndSaved string

	// Received files in the browser.
	PageDownload, PageNote string

	// Chat commands. Help has one command per line.
	Help, SayFile, SayNumber, NoCommand, NoItem, OwnFile, Arriving, NotArrived, NoneMoving, ManyMoving,
	Or, NotAFile, NotMoving string

	// The line mode, --plain. The words in brackets in front are never translated.
	PlainType, PlainKeys, PlainContact, PlainWait, PlainPaired, PlainConnecting, PlainHandshake,
	Stopped, ByYou, ByThem, PlainEndYou, PlainEndThem, PlainLost string

	// The command line.
	Usage, SeeHelp, FlagUnknown, FlagEmpty, FlagLanes, FlagLang, NoOwnFile, NotCommand, NoTerminal,
	NoScreen string

	// Updates.
	UpdateDev, UpdateNoLook, UpdateNewest, UpdateDone, UpdateFound, UpdatePercent, UpdateFailed string

	// The checklist of safecomms doctor.
	DocOK, DocWarn, DocFail, DocThis, DocUpdateOff, DocUpdateDev, DocUpdateFail, DocUpdateNew,
	DocUpdateGood, DocNoTerminal, DocOldConsole, DocTerminal, DocUTF8, DocNoUTF8, DocColour24,
	DocColour256, DocColour16, DocServerFail, DocServer, DocSocketAdvice, DocChannelFail,
	DocChannelNone, DocChannel, DocNoUDP, DocNoSTUN, DocUDPFail, DocUDP, DocOwnAddress, DocNATAddress,
	DocNATUnknown, DocNATGood, DocNATStrict, DocNoProxy, DocProxy string

	// Errors. They start in lower case and have no full stop. errors.go says which is which.
	ErrWordUnknown, ErrWordMixed, ErrWordCount, ListInTextEnglish, ListInTextIndonesian, ErrTimeout,
	ErrFull, ErrLeft, ErrDone, ErrProtocol, ErrServer, ErrServerBroke, ErrServerStrange,
	ErrServerStatus, ErrServerAddress, ErrBigFrame, ErrNoPath, ErrLinkClosed, ErrNetwork, ErrOffer,
	ErrTamper, ErrHandshake, ErrByYou, ErrByThem, ErrChanged, ErrOverLimit, ErrMemory, ErrExtraData,
	ErrDamaged, ErrLaneBroken, ErrSilent, ErrBroken, ErrBadRecord, ErrEnded, ErrNotText, ErrLongText,
	ErrNoFile, ErrNotFile, ErrTooBig, ErrUnreadable, ErrNoVersion, ErrNoAnswer, ErrNotVersion,
	ErrBigDownload, ErrWrite, ErrExecutable, ErrChecksum, ErrNoChecksum, ErrRedirects, ErrLeavesHTTPS,
	ErrReplace, ErrUpdateStatus, ErrFolder, ErrSave, ErrNames, ErrNotWeb, ErrBrowser, ErrViewer,
	ErrNoHost, ErrPermission, ErrNoFolder string

	// Advice for a failed start.
	HintTimeout, HintLeft, HintNoPath, HintTamper, HintFull, HintServer, HintProtocol string
}
