# SafeComms · AGENTS.md

A command line chat for exactly two people: end to end encrypted, peer to peer, no history. Both type the same 16 words and have 30 seconds to meet. The contract between the program and the rendezvous Worker is `docs/PROTOCOL.md`; change it there first.

## Where things are

| Path | Holds |
| --- | --- |
| `cmd/safecomms` | The program's entry: flags, `version`, `update`, `doctor`, `--plain` |
| `internal/words` | The 2048 word list, new passphrases, checking and completing words |
| `internal/kex` | Keys from the passphrase, signal sealing, the session handshake, records |
| `internal/rendezvous` | Client of the Worker's `/api/time` and `/api/channel/<id>` |
| `internal/link` | The WebRTC data channels (pion), main and lanes, offer and answer |
| `internal/session` | Text, files, cancel, burn, keepalive over a link; lanes for files (`lanes.go`) |
| `internal/update` | The check for a newer release, the download and the replacement of the program |
| `internal/media` | Picture preview in the terminal, the in-memory viewer on 127.0.0.1, opening links |
| `internal/tui` | The full screen interface (Bubble Tea) |
| `internal/sigtest` | The rendezvous in Go, for tests only |
| `site/` | safecomms.azvya.dev: static pages, install scripts, and the rendezvous Durable Object (Worker `safecomms-web`) |

## Rules

- Nothing is written to disk except by `/save` and by an update, which replaces the program file. No settings file, no log, no telemetry.
- At start the program checks GitHub releases for a newer version and installs it. `SAFECOMMS_NO_UPDATE=1` or `--no-update` turns that off. Tests never reach GitHub.
- The passphrase never comes from a command line argument.
- No relay and no TURN: if the two cannot reach each other directly, the session fails and says so.
- Text from the other side is cleaned of control characters before it reaches the terminal.
- The site says only what the code does. SafeComms has had no outside security audit; the site says that too.
- Instruction files are `AGENTS.md` only.

## Commands

- Go lives in `~/sdk/go1.27.5/bin`. Tests: `go test ./internal/<package>`.
- Site: in `site/`, `bun install`, `bun run dev`, `bun test`, `bun run build`. Wrangler runs under Node.
- Releases: pushing a `v*` tag builds the six binaries and `checksums.txt` in GitHub Actions. The site's `/dl/<file>` and both install scripts point at `releases/latest/download/`, so a release must never be a prerelease.
- After a release, the `install-check` workflow runs the site's install lines on real Windows (PowerShell 5.1, PowerShell 7, cmd), macOS and Linux and lets two clients talk through the live rendezvous. Run it by hand with `gh workflow run install-check.yml`.
- The Worker goes live on every push to `main` through Cloudflare Workers Builds (root `/site`).
