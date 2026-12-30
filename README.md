# SafeComms

A command line chat for exactly two people. Both type the same 16 words within 30 seconds, and a direct, encrypted link opens between the two computers. Text, links, photos, videos and any other file. No account and no history: when the chat closes, it is gone.

It runs in Windows cmd and PowerShell, and in macOS and Linux terminals.

## Install

Windows, PowerShell:

```powershell
irm https://safecomms.azvya.dev/install.ps1 | iex
```

Windows, cmd (downloads one file and starts it):

```bat
curl.exe -fsSLo safecomms.exe https://safecomms.azvya.dev/dl/safecomms-windows-amd64.exe && safecomms.exe
```

macOS and Linux:

```sh
curl -fsSL https://safecomms.azvya.dev/install.sh | sh
```

The files and their checksums are also on the releases page of this repository.

## A session

1. One person starts `safecomms` and presses `N` for 16 new words.
2. That person gives the words to the other one face to face or on a call. Never in a chat app or an email.
3. The other person starts `safecomms`, presses `J` and types the words. The first letters of each word are enough.
4. Both press Enter within the same 30 seconds.
5. The chat opens. Both screens show the same four seal words. You can read them to each other as an extra check.
6. Either side types `/burn`. The chat closes on both sides.

## Commands in the chat

| Command | What it does |
| --- | --- |
| `/send <file>` | Sends a picture, a video or any other file, up to 256 MB. You can drag a file into the window |
| `/open <number>` | Opens a link, or a received file, in the browser |
| `/save <number> [to]` | Writes a received file to this computer. It never replaces a file |
| `/cancel [number]` | Stops a file that is moving, yours or theirs. The chat goes on |
| `/burn` | Ends the chat on both sides |
| `/help` | Shows the list |

Files travel over up to four extra direct connections at once, so they arrive faster and never hold up the chat.

On the command line: `safecomms doctor` checks your terminal and network and says what to do. `safecomms help` lists the options.

## Bahasa Indonesia

SafeComms speaks English and Indonesian. It starts in the language of your system.

- Press `L` on the first screen to switch, or start with `safecomms --lang id` (or `--lang en`). `SAFECOMMS_LANG=id` does the same.
- Nothing is saved: a switch with `L` lasts until you close SafeComms.
- In Indonesian the 16 new words are Indonesian too. Both sides must type the same words, but each may use another language on the screen. While you type words, `Ctrl+L` changes the word list. Pasting all 16 finds the list by itself.
- The commands have Indonesian names. Both sets always work: `/kirim` (send), `/buka` (open), `/simpan` (save), `/batal` (cancel), `/bakar` (burn), `/bantuan` (help).

## Updates

When it starts, SafeComms asks GitHub whether there is a newer release. If there is, it downloads it, checks its SHA-256 checksum, replaces its own file and starts again. When GitHub cannot be reached, it starts as usual.

- Turn it off with `safecomms --no-update` or `SAFECOMMS_NO_UPDATE=1`.
- `safecomms update` updates now and says the result.

## How it is protected

- The 16 words carry 176 random bits. Argon2id turns them into keys on your computer. The words never leave it.
- A small server at safecomms.azvya.dev introduces the two sides. It passes on two sealed notes that it cannot read, and stores nothing.
- The chat itself goes straight from one computer to the other over WebRTC. It never passes through the server.
- Every session makes new keys with X25519 and ML-KEM-768 together. Both must be broken to read a session. Someone who learns the words later cannot read an earlier one.
- Every message has its own key, and the old key is thrown away.
- Text from the other side is cleaned before it is shown, so it cannot control your terminal.
- Received files stay in memory until you write them with `/save`. The only other thing SafeComms writes is its own program file, when it updates.

The exact design is in [docs/PROTOCOL.md](docs/PROTOCOL.md).

## Limits

- No outside security audit has been done yet.
- The link is peer to peer, so each side learns the other's IP address.
- The server sees both IP addresses and a channel name that changes every day. It sees nothing else.
- There is no relay. Some networks block direct links, and then the chat cannot open. Another network or a phone hotspot often helps.
- Whoever has the 16 words can take the place of one of you.
- A compromised computer, or someone who watches the screen, defeats any encryption.
- `/open` on a file leaves a dead `127.0.0.1` address in the browser history. On a link, the browser visits and remembers the site as usual.
- `/save` writes a normal file that stays after the chat.
- The update check shows GitHub your IP address, like any visit to its site. The checksum comes from the same release as the program, so an update is as trustworthy as this GitHub repository.
- Memory can be written to disk by the operating system, for example when a laptop hibernates.

## Build it yourself

You need Go, in the version that `go.mod` names.

```sh
go test ./...
go build ./cmd/safecomms
```

MIT licence, except the Indonesian word list, which is CC BY-SA 4.0 ([NOTICE](internal/words/NOTICE)). To report a weakness, see [SECURITY.md](SECURITY.md).
