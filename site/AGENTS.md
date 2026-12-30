# safecomms-web · AGENTS.md

The site of SafeComms at safecomms.azvya.dev and the Worker that introduces two people to each other. Pages are static. The Worker's API is fixed by `../docs/PROTOCOL.md`, section 4: change it there first. Facts are in `PRODUCT.md`, the look in `DESIGN.md`.

## Where things are

| Path | Holds |
| --- | --- |
| `src/copy.ts` | Every sentence, per slot, in `id` and `en`. `FIXED` holds the English words both languages share: the banner and the drawn program |
| `src/releases.ts` | Release file names, install commands, addresses. The Worker reads it too |
| `src/help.ts` | The help entries in order: exact messages and commands, and the chat commands of the home page. Their words are in `copy.ts` under the same key |
| `src/page.ts`, `src/demo.ts`, `src/diagram.ts`, `src/photo.ts` | The pages; the drawn session (its still frame); the security diagram; the photo in the session, drawn in code |
| `src/main.js`, `src/demo.js` | Picks the visitor's system, copies commands; the session's GSAP timeline, loaded after the page stands |
| `src/worker.ts`, `src/rendezvous.ts` | Routes and the `Channel` Durable Object; the pairing rules, which know nothing about Workers |
| `src/install.ps1`, `src/install.sh` | The install scripts, served as they are. ASCII only |
| `src/assets/` | Fonts with their licences, and `og/`, a share image per page |
| `scripts/` | `build.ts` renders the site (`render()`), `dev.ts` serves it, `og.ts` draws the share images |

## Commands

- `bun install`, `bun run dev` (port 4188, with a working rendezvous: `safecomms --server http://localhost:4188`), `bun test`, `bun run lint`, `bun run format`.
- `bun run build`, `bun run preview` (`wrangler dev`) and `bun run deploy` are heavy: ask the owner first.
- `bun scripts/og.ts` after a page title or the headline changes. Needs google-chrome.
- Bun is the package manager. Wrangler runs under Node, as the scripts do.

**Every push to `main` goes live by itself**: Cloudflare Workers Builds (Worker `safecomms-web`, root `/site`, build `bun run build`, deploy `npx wrangler deploy`). Look at the `Workers Builds: safecomms-web` check on the commit.

## Copy

- Claim only what is in the repository. No outside audit and no code signing until they exist.
- The limits stay on the home and security pages, readable and never covered.
- No em or en dashes, no "not X, but Y", no colon reveals, no hype ("military grade", "unbreakable", "100% secure"), no invented numbers, users or quotes. Never name an AI model or vendor.
- Indonesian uses "gw" and "lu".
- Both languages keep the same slots and list lengths. No sentence goes into a template.
- Never name or imitate a real agency, seal or classification marking.

## Rules

- The Worker writes no log and stores nothing. No `console`, no storage, observability off.
- The CSP allows only files from this origin: no inline script or style, no CDN.
- A page is complete without JavaScript and still with reduced motion. Lighthouse stays at 100 on phone and desktop.
- `/dl/<file>` and both install scripts name the seven files of a release. The tests compare them.
- Tests check behaviour, never looks.
- `AGENTS.md` only.
