package lang

var english = Text{
	// The names of the chat commands. Both sets work in every language.
	CmdSend:   "send",
	CmdOpen:   "open",
	CmdSave:   "save",
	CmdCancel: "cancel",
	CmdBurn:   "burn",
	CmdHelp:   "help",

	// The full screen: frame and key strips.
	Tagline:     " // TWO PARTIES // NO RECORD",
	TooSmall:    "Make this window at least %d x %d.",
	KeysHome:    "N NEW WORDS   J ENTER WORDS   L LANGUAGE   Q QUIT",
	KeysNew:     "ENTER CONNECT   R OTHER WORDS   ESC BACK",
	KeysEntry:   "SPACE NEXT WORD   ARROWS MOVE   CTRL+U CLEAR   CTRL+L LIST   ESC BACK",
	KeysConnect: "ESC STOP",
	KeysRetry:   "ENTER TRY AGAIN WITH THE SAME WORDS   ESC HOME",
	KeysEnded:   "ANY KEY CLOSES THIS SCREEN",

	// Home.
	HomeLead:     "A direct, encrypted line between two people who know the same 16 words.",
	HomeNote:     "No account. No history. When it closes, it is gone.",
	HomeNew:      "MAKE NEW WORDS",
	HomeNewWhat:  "You start. Give the 16 words to the other person.",
	HomeJoin:     "ENTER WORDS",
	HomeJoinWhat: "You already have 16 words from the other person.",
	HomeLang:     "BAHASA INDONESIA",
	HomeLangWhat: "Ganti ke bahasa Indonesia.",
	HomeQuit:     "QUIT",
	HomeQuitWhat: "Close SafeComms.",
	HomeLangNote: "Language is not saved. Start in one: safecomms --lang id",

	// New words.
	NewTitle: "YOUR 16 WORDS",
	NewGive:  "Give them to the other person face to face or on a call.",
	NewNever: "Never in a chat app or an email.",
	NewWhy:   " Whoever has the words can take the place",
	NewWhy2:  "of one of you.",
	NewReady: "WHEN BOTH ARE READY, PRESS ENTER.",
	NewWait:  "The channel waits 30 seconds for the other side.",

	// Entering words. The %s of WordOther is ListEnglish or ListIndonesian.
	EntryTitle:     "ENTER THE 16 WORDS",
	EntryHow:       "The first letters are enough. Space takes the word and moves on.",
	EntryPaste:     "You can also paste all 16 at once.",
	EntryCount:     "%d OF 16",
	EntryList:      "WORD LIST: %s (CTRL+L)",
	EntryReady:     "16 OF 16. WHEN BOTH ARE READY, PRESS ENTER.",
	EntryWithin:    "The other side must press Enter within the same 30 seconds.",
	ListEnglish:    "ENGLISH",
	ListIndonesian: "INDONESIAN",
	WordMany:       "MORE THAN ONE WORD STARTS WITH %s, TYPE ANOTHER LETTER",
	WordUnknown:    "THAT WORD IS NOT IN THE LIST",
	WordOther:      "THAT WORD IS IN THE OTHER LIST, %s. CTRL+L CHANGES THE LIST",

	// Connecting.
	ConnectTitle:  "OPENING THE CHANNEL",
	StepKeys:      "DERIVING KEYS",
	StepContact:   "CONTACTING RENDEZVOUS",
	StepWait:      "WAITING FOR THE OTHER SIDE",
	StepPath:      "DIRECT PATH",
	StepHandshake: "HANDSHAKE X25519 + ML-KEM-768",
	MarkOK:        "[ OK ]",
	MarkFail:      "[FAIL]",

	// The chat.
	Placeholder:    "message, or /help",
	Welcome:        "Only you two are here. Nothing is stored. Type /help for the commands.",
	ChannelOpen:    "CHANNEL OPEN",
	Lanes:          "LANES %d",
	Seal:           "SEAL",
	SealSame:       "BOTH SIDES SEE THE SAME SEAL",
	LabelYou:       "YOU",
	LabelThem:      "THEM",
	Scroll:         "PGUP PGDN SCROLL",
	Burning:        "BURNING",
	BurnAsk:        "PRESS CTRL+C AGAIN TO BURN THE CHANNEL AND LEAVE",
	Older:          "OLDER MESSAGES. PGDN GOES TO THE NEWEST",
	Opened:         "Opened in the browser: %s",
	Saved:          "Saved to %s. It stays there after the chat.",
	StateReceiving: "RECEIVING",
	StateSending:   "SENDING",
	StateSent:      "SENT",
	StateReady:     "READY",
	StateFailed:    "FAILED",
	StateByYou:     "CANCELLED BY YOU",
	StateByThem:    "CANCELLED BY THEM",

	// How the two sides are connected.
	PathDirect: "direct",
	PathNAT:    "direct, through NAT",
	PathNoNAT:  "direct, no NAT",
	PathSame:   "direct, same network",

	// The end.
	EndTitle: "CHANNEL CLOSED",
	EndYou:   "YOU BURNED THE CHANNEL",
	EndThem:  "THE OTHER SIDE BURNED THE CHANNEL",
	EndLost:  "THE LINK WAS LOST",
	EndWiped: "The keys are wiped. SafeComms kept nothing.",
	EndSaved: "Files you wrote with /save are still where you put them.",

	// Received files in the browser.
	PageDownload: "Download",
	PageNote:     "From memory. Gone when the chat ends.",

	// Chat commands. Help has one command per line.
	Help: `/send <file>          send a picture, a video or any other file
/open <number>        open a link or a received file in the browser
/save <number> [to]   write a received file to this computer
/cancel [number]      stop a file that is moving, yours or theirs
/burn                 end the chat on both sides
/help                 show this list`,
	SayFile:    "say which file: /send <file>. You can drag a file into this window",
	SayNumber:  "say which number: /%s 1",
	NoCommand:  "there is no command /%s. Type /help for the list",
	NoItem:     "there is nothing with the number %d",
	OwnFile:    "%s is your own file",
	Arriving:   "%s is still arriving, wait for READY",
	NotArrived: "%s did not arrive",
	NoneMoving: "no file is moving",
	ManyMoving: "%d files are moving, say which: %s",
	Or:         " or ",
	NotAFile:   "number %d is a link, not a file",
	NotMoving:  "%s is not moving",

	// The line mode, --plain. The words in brackets in front are never translated.
	PlainType:       "type the 16 words and press Enter",
	PlainKeys:       "deriving keys",
	PlainContact:    "contacting rendezvous",
	PlainWait:       "waiting for the other side %ds",
	PlainPaired:     "paired",
	PlainConnecting: "connecting",
	PlainHandshake:  "handshake",
	Stopped:         "stopped",
	ByYou:           "by you",
	ByThem:          "by them",
	PlainEndYou:     "you burned the channel",
	PlainEndThem:    "the other side burned the channel",
	PlainLost:       "link lost: %s",

	// The command line.
	Usage: `SafeComms: a direct, encrypted chat for two people who know the same 16 words.

  safecomms                 open the chat
  safecomms doctor          check this computer and network
  safecomms update          install the newest version now
  safecomms version         show the version
  safecomms help            show this text

Options
  --server <url>            another rendezvous server (or SAFECOMMS_SERVER)
  --stun <host:port>        another STUN server, may be repeated
  --lang <id or en>         Bahasa Indonesia or English (or SAFECOMMS_LANG)
  --no-preview              do not draw received pictures in the terminal
  --ascii                   use plain ASCII characters only
  --plain                   line by line, without the full screen
                            ("safecomms --plain new" prints 16 new words)
  --lanes <0..4>            extra connections that make files faster (4)
  --no-update               do not look for a newer version at the start
                            (or SAFECOMMS_NO_UPDATE=1)
  --show-address            let doctor print the whole public address

In the chat`,
	SeeHelp:     "%s. See: safecomms help",
	FlagUnknown: "flag provided but not defined: %s",
	FlagEmpty:   "flag needs an argument: %s",
	FlagLanes:   "--lanes takes a number from 0 to %d",
	FlagLang:    "--lang takes id or en",
	NoOwnFile:   "This program cannot find its own file: %s",
	NotCommand:  "That is not a command. The 16 words are never given on the command line: start safecomms and type them there. See: safecomms help",
	NoTerminal:  "This is not a terminal that can show the full screen. Use another terminal, or: safecomms --plain",
	NoScreen:    "The screen could not be shown: %s",

	// Updates.
	UpdateDev:     "This is SafeComms %s, not a released version. It does not update itself.",
	UpdateNoLook:  "The newest version could not be looked up: %s.",
	UpdateNewest:  "SafeComms %s is already the newest version.",
	UpdateDone:    "SafeComms %s is installed.",
	UpdateFound:   "SafeComms %s is available, updating from %s...",
	UpdatePercent: "Downloading %d%%",
	UpdateFailed:  "update to %s failed: %s. Install again with the line on https://safecomms.azvya.dev",

	// The checklist of safecomms doctor.
	DocOK:           "OK",
	DocWarn:         "WARN",
	DocFail:         "FAIL",
	DocThis:         "This is SafeComms %s on %s/%s.",
	DocUpdateOff:    "The update check is turned off.",
	DocUpdateDev:    "This is not a released version, so it does not update itself.",
	DocUpdateFail:   "The newest version could not be looked up (%s).",
	DocUpdateNew:    "SafeComms %s is available. The next start installs it, or: safecomms update",
	DocUpdateGood:   "This is the newest version.",
	DocNoTerminal:   "The output is not a terminal. The full screen needs one, --plain does not.",
	DocOldConsole:   "This console does not understand escape sequences. Use Windows Terminal, or start with --plain.",
	DocTerminal:     "This is a terminal that can show the full screen.",
	DocUTF8:         "The terminal uses UTF-8.",
	DocNoUTF8:       "The language setting is not UTF-8, so lines are drawn in ASCII. Set LANG to a UTF-8 language to change that.",
	DocColour24:     "Colours: 24 bit.",
	DocColour256:    "Colours: 256. Picture previews are a little rougher.",
	DocColour16:     "Colours: 16 or none, so pictures have no preview in the terminal. /open still shows them.",
	DocServerFail:   "%s (%s). Check the internet connection, a firewall or a company proxy.",
	DocServer:       "%s answers. Its day is %s.",
	DocSocketAdvice: "A firewall or proxy may block WebSockets. Try another network.",
	DocChannelFail:  "A channel cannot be opened (%s). %s",
	DocChannelNone:  "The rendezvous did not offer a channel. %s",
	DocChannel:      "The rendezvous opens channels.",
	DocNoUDP:        "UDP cannot be used on this computer (%s). Direct links need it.",
	DocNoSTUN:       "No STUN server is set, so only links inside one network can work.",
	DocUDPFail:      "UDP does not get through to %s. Direct links will not work here: try another network or a phone hotspot, or turn off the VPN.",
	DocUDP:          "UDP works. The public address is %s: %s.",
	DocOwnAddress:   "this computer has it itself, there is no NAT",
	DocNATAddress:   "it belongs to the router (NAT)",
	DocNATUnknown:   "The kind of NAT could not be tested because a second STUN port did not answer.",
	DocNATGood:      "The router keeps one public port, direct links should work.",
	DocNATStrict:    "Strict NAT: a direct link only works if the other side's network is open. Try another network or a hotspot.",
	DocNoProxy:      "No proxy is set.",
	DocProxy:        "A proxy is set (%s). It is used to reach the rendezvous, never for the direct link.",

	// Errors. They start in lower case and have no full stop. errors.go says which is which.
	ErrWordUnknown:       "word %d, %q, is not in the word list",
	ErrWordMixed:         "word %d, %q, is not in the %s list like the others, all 16 must come from one list",
	ErrWordCount:         "a passphrase has %d words, this one has %d",
	ListInTextEnglish:    "English",
	ListInTextIndonesian: "Indonesian",
	ErrTimeout:           "the other side did not come in time",
	ErrFull:              "two people are already on this channel",
	ErrLeft:              "the other side left before the link was made",
	ErrDone:              "the rendezvous closed the channel because connecting took too long",
	ErrProtocol:          "the rendezvous refused what was sent, the two programs may have different versions",
	ErrServer:            "the rendezvous server cannot be reached",
	ErrServerBroke:       "the connection to it broke",
	ErrServerStrange:     "something else answered at this address",
	ErrServerStatus:      "it answered %s",
	ErrServerAddress:     "the server address %q must start with https:// or http://",
	ErrBigFrame:          "the connection offer is too big to send",
	ErrNoPath:            "no direct path to the other side",
	ErrLinkClosed:        "the link is closed",
	ErrNetwork:           "the network of this computer cannot be used: %s",
	ErrOffer:             "the other side sent a connection offer this program does not understand: %s",
	ErrTamper:            "wrong words or tampering",
	ErrHandshake:         "the other side stopped the handshake, its words may differ or someone is interfering",
	ErrByYou:             "you cancelled it",
	ErrByThem:            "the other side cancelled it",
	ErrChanged:           "the file changed or could not be read",
	ErrOverLimit:         "it is bigger than %s",
	ErrMemory:            "the files of this session would take more than %s of memory",
	ErrExtraData:         "more data came than was offered",
	ErrDamaged:           "it arrived damaged",
	ErrLaneBroken:        "one of the connections broke",
	ErrSilent:            "nothing came from the other side for too long",
	ErrBroken:            "the connection to the other side broke",
	ErrBadRecord:         "the other side sent something that breaks the protocol",
	ErrEnded:             "the channel is closed",
	ErrNotText:           "this message is not valid text",
	ErrLongText:          "this message is too long: %d bytes, the limit is %d",
	ErrNoFile:            "there is no file at %s",
	ErrNotFile:           "%s is not a file",
	ErrTooBig:            "%s is too big: %s, the limit is %s",
	ErrUnreadable:        "%s cannot be read",
	ErrNoVersion:         "the releases page gave no version",
	ErrNoAnswer:          "no answer in time",
	ErrNotVersion:        "that is not a version",
	ErrBigDownload:       "the download is too big",
	ErrWrite:             "the new file could not be written",
	ErrExecutable:        "the new file could not be made executable",
	ErrChecksum:          "the checksum does not match",
	ErrNoChecksum:        "the release has no checksum for this computer",
	ErrRedirects:         "too many redirects",
	ErrLeavesHTTPS:       "the download leaves HTTPS",
	ErrReplace:           "the program file could not be replaced",
	ErrUpdateStatus:      "the server answered %d",
	ErrFolder:            "%s cannot be written",
	ErrSave:              "the file could not be saved: %s",
	ErrNames:             "too many files with this name",
	ErrNotWeb:            "only http and https addresses can be opened",
	ErrBrowser:           "no browser could be started, open this address yourself: %s",
	ErrViewer:            "the viewer could not start: %s",
	ErrNoHost:            "the name %s cannot be found",
	ErrPermission:        "permission denied",
	ErrNoFolder:          "there is no such file or folder",

	// Advice for a failed start.
	HintTimeout:  "Both must press Enter within the same 30 seconds, with exactly the same 16 words.",
	HintLeft:     "Agree on a moment and let both sides try again. Check that the words are the same.",
	HintNoPath:   "One network blocks direct links. Try another network or a phone hotspot, or turn off the VPN.",
	HintTamper:   "Compare the 16 words. If they are the same, make new words and share them another way.",
	HintFull:     "If that was not you two, someone else knows the words. Make new ones.",
	HintServer:   "Check the internet connection, then run: safecomms doctor",
	HintProtocol: "Install the newest version on both sides.",
}
