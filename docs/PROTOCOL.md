# SafeComms protocol, version 1

This is the contract between the command line program (`cmd/`, `internal/`) and the rendezvous Worker (`site/`). Change it here first, then in both.

All labels are ASCII byte strings. `||` joins bytes. Integers are big endian. "Close" always means: wipe keys, close the peer link, close the rendezvous socket.

## 1. What each party is

- **Peer a, peer b**: the two people. Whoever reaches the rendezvous first is `a`.
- **Rendezvous**: a Cloudflare Worker with one Durable Object per channel. It introduces two sockets and carries at most a few sealed frames between them. It never sees a passphrase, a key, an address inside a frame, or a message. It stores nothing and logs nothing.
- **Peer link**: a WebRTC data channel straight between the two peers (ICE with STUN, no TURN, no relay). If no direct path exists the session fails. Chat never travels through the rendezvous.

## 2. Passphrase

- 16 words from the BIP39 English list (2048 words, the first four letters of each word are unique), chosen with `crypto/rand`. 16 × 11 = 176 bits.
- Since 0.3.0 there is a second list, Indonesian (2048 words, the same rules: lower case a to z, unique first four letters). A passphrase is 16 words that are all in one list. If all 16 are in both lists, either reading gives the same string, so nothing changes. The two sides may show different interface languages; they only have to type the same words.
- The seal words of section 6 come from the list the passphrase is in.
- Normal form: lower case, split on any white space, joined with one space. Anything that is not exactly 16 list words is refused before any network use.
- The passphrase is never accepted as a command line argument and never written anywhere. `SAFECOMMS_PASSPHRASE` is read only in `--plain` mode, for tests.

## 3. Keys from the passphrase

```
master  = Argon2id(password = phrase, salt = "safecomms/v1/passphrase",
                   time = 3, memory = 64 MiB, threads = 4, length = 32)
rv_key  = HKDF-SHA256(master, salt = none, info = "safecomms/v1/rendezvous", 32)
sig_key = HKDF-SHA256(master, salt = none, info = "safecomms/v1/signal", 32)
psk     = HKDF-SHA256(master, salt = none, info = "safecomms/v1/psk", 32)
channel = lowercase hex of HMAC-SHA256(rv_key, "safecomms/v1/channel/" || day)   (64 characters)
```

`day` is the rendezvous server's UTC date, `YYYY-MM-DD`, from `GET /api/time`. The channel name therefore changes every day, so the server cannot tell that the same passphrase was used on two days. Two people who start on different sides of midnight UTC miss each other once and try again.

Different words give a different channel, so a wrong word normally ends as a timeout; "wrong words or tampering" appears only when two sides on one channel hold different keys.

## 4. Rendezvous API

Base address: `https://safecomms.azvya.dev` (the program takes another with `--server` or `SAFECOMMS_SERVER`; `http://` becomes `ws://`, `https://` becomes `wss://`).

### `GET /api/time`

`200`, `Content-Type: application/json`, `Cache-Control: no-store`, body `{"day":"2026-12-30"}`.

### `GET /api/channel/<channel>` (WebSocket)

- `<channel>` must match `^[0-9a-f]{64}$`, otherwise `400`. Without `Upgrade: websocket`, `426`.
- One Durable Object per `<channel>` (`idFromName(channel)`).

Server to client: **text** frames, one JSON object each.

| Frame | When |
| --- | --- |
| `{"t":"wait","role":"a","ttl":30}` | First socket of a channel. The 30 seconds start now. |
| `{"t":"paired","role":"a"}` / `{"t":"paired","role":"b"}` | Second socket arrived; sent to both with each one's role. |
| `{"t":"timeout"}` then close `4408` | 30 seconds passed without a second socket. |
| `{"t":"full"}` then close `4409` | A third socket; the two paired ones are not touched. |
| `{"t":"left"}` then close `4410` | The other socket closed after pairing. |
| `{"t":"done"}` then close `4000` | 60 seconds after pairing, both are closed whatever their state. |
| close `4400` | A text frame from a client, a frame before pairing, a frame over 65536 bytes, or more than 16 frames from one socket. Both sockets are closed. |

Client to server: **binary** frames only, only after `paired`. The server forwards each one unchanged to the other socket. A peer closes its socket (code `1000`) as soon as the session handshake of section 6 is done.

If the first socket closes before a second arrives, or after a pair has ended, the channel is empty again and a later socket starts a new 30 seconds as `a`. A request with a bad channel name gets `400` even without `Upgrade`. Close `4400` comes without a JSON frame.

A peer ignores `left` once it has both the offer and the answer: the faster side closes its socket first, and that is the normal ending.

The Worker must not log, must not store channel names, and has observability off.

## 5. Signal frames (through the rendezvous)

Each binary frame is

```
nonce (24 random bytes) || XChaCha20-Poly1305(key = sig_key, nonce, plaintext, aad = "safecomms/v1/signal/" || sender role)
```

`plaintext` is JSON: `{"v":1,"type":"offer"|"answer","sdp":"..."}`. A frame that does not open is a fatal error ("wrong words or tampering").

Flow, without trickle ICE:

1. `a` creates the peer connection (STUN `stun:stun.cloudflare.com:3478`, mDNS candidates off), creates the ordered, reliable data channel `safecomms`, makes an offer, waits until ICE gathering is complete (at most 5 seconds, then takes what there is) and sends it sealed.
2. `b` opens it, answers the same way.
3. Both wait for the data channel to open. If it is not open 20 seconds after `paired`, the session fails with "no direct path".

Because the offer and answer are sealed with a key from the passphrase, the rendezvous can neither read the candidates nor swap the DTLS fingerprints.

## 6. Session handshake (over the data channel)

One data channel message each:

```
hello_a   = 0x01 || X25519 public key of a (32) || ML-KEM-768 encapsulation key of a (1184)
hello_b   = 0x01 || X25519 public key of b (32) || ML-KEM-768 ciphertext for a (1088)

th        = SHA-256("safecomms/v1/transcript" || channel (64 ASCII bytes) || hello_a || hello_b)
ikm       = X25519 shared secret (32) || ML-KEM shared secret (32)
prk       = HKDF-Extract(SHA-256, salt = psk, ikm)
okm(l, n) = HKDF-Expand(SHA-256, prk, info = l || th, n)

k_a2b     = okm("safecomms/v1/key/a2b", 32)
k_b2a     = okm("safecomms/v1/key/b2a", 32)
c_a       = okm("safecomms/v1/confirm/a", 32)
c_b       = okm("safecomms/v1/confirm/b", 32)
seal      = okm("safecomms/v1/seal", 8)
lanes     = okm("safecomms/v1/lanes", 32)        section 9

confirm_a = 0x02 || HMAC-SHA256(c_a, th)      a sends after hello_b
confirm_b = 0x02 || HMAC-SHA256(c_b, th)      b sends after a valid confirm_a
```

- Both key pairs are made new for every session and wiped after it: a passphrase that leaks later does not open an earlier session.
- A wrong version byte, a wrong length, an X25519 result of all zeros or a confirm that does not match (compared in constant time) is fatal: "wrong words or tampering".
- The whole handshake must finish within the 20 seconds of section 5.
- **Seal**: the first 44 bits of `seal`, as four words of the passphrase list (11 bits each). Both screens show the same four words. Reading them to each other is an optional extra check.

Both secrets have to be broken to read a session: X25519 (classical) and ML-KEM-768 (post-quantum, FIPS 203). The `psk` adds the passphrase on top.

## 7. Records

After the handshake every data channel message is one record, in each direction with its own key and counter `n` starting at 0:

```
record     = ChaCha20-Poly1305(key = k, nonce = 0x00000000 || n (8 bytes), plaintext, aad = "safecomms/v1/record")
plaintext  = type (1) || length of body (4) || body || zero padding
k          = HKDF-Expand(SHA-256, k, info = "safecomms/v1/ratchet", 32)     after every record; the old key is wiped
```

- Padding: every type except `FILE_CHUNK` is padded so that the plaintext length is a multiple of 256.
- A record that does not open, a counter past 2^63, or a plaintext over 65536 bytes is fatal.

| Type | Name | Body |
| --- | --- | --- |
| `0x01` | `TEXT` | UTF-8, at most 8192 bytes |
| `0x02` | `FILE_OFFER` | JSON `{"id":1,"name":"photo.jpg","size":123,"mime":"image/jpeg"}`; `id` counts up from 1 per sender |
| `0x03` | `FILE_CHUNK` | `id` (4) || at most 16384 bytes |
| `0x04` | `FILE_END` | `id` (4) || SHA-256 of the whole file (32) |
| `0x05` | `FILE_CANCEL` | `id` (4); either side may send it. The side that cancels stops every moving file with that id, in both directions. The receiver of the record does the same and answers with the same record once if it dropped an incoming file |
| `0x06` | `BURN` | empty; the receiver closes at once |
| `0x07` | `PING` | empty, every 15 seconds of silence |
| `0x08` | `PONG` | empty |
| `0x09` | `LANE_OFFER` | lane number (1) || SDP offer, UTF-8 (section 9) |
| `0x0A` | `LANE_ANSWER` | lane number (1) || SDP answer, UTF-8 |
| `0x0B` | `LANE_READY` | empty; the first record each side sends on a lane |
| `0x0C` | `FILE_PART` | `id` (4) || offset (8) || at most 16384 bytes; only on a lane |

- `PING` goes out when nothing was sent, or nothing was received, for 15 seconds. No record for 45 seconds: close ("link lost").
- An unknown record type is ignored. A body that does not fit its type, text that is not UTF-8 and a file id out of order are fatal.
- All received files of one session together take at most 512 MiB of memory; a file past that is refused with `FILE_CANCEL`.
- A file is at most 256 MiB. The receiver refuses more with `FILE_CANCEL`, and refuses chunks past the offered size. The receiver checks the SHA-256 at `FILE_END`.
- The sender keeps the data channel's buffered amount under 1 MiB and lets `TEXT` records pass between chunks.
- `name` is used only for display and as a suggestion for `/save`: the receiver reduces it to a base name without path or control characters.

## 8. What the program does with what it receives

- Received text is shown with every control character removed (no escape sequence from the other side ever reaches the terminal).
- Only `http://` and `https://` links are ever opened.
- Received files stay in memory. `/open` serves one from `127.0.0.1` on a random port under a random 128 bit path with `Cache-Control: no-store`; `/save` writes a file, and only where the person says.
- Besides `/save`, only an update (section 10) writes to disk, and it replaces the program's own file. No settings file, no log, no history.

## 9. Lanes (since 0.2.0)

A file moves faster over several connections at once, each with its own congestion window. A lane is one more WebRTC peer connection between the same two peers, made after the session is open. Chat and every control record stay on the first data channel ("main").

1. Right after the handshake peer `a` starts lanes 1 to 4. For each it makes a new peer connection with the settings of section 5, an ordered, reliable data channel `safecomms-lane-<n>`, gathers candidates as in section 5 and sends `LANE_OFFER` on main. `b` answers with `LANE_ANSWER` on main. No rendezvous is involved: the offers travel inside the encrypted session, so nobody else can add a lane.
2. Each lane has its own record keys and runs the record layer of section 7 with its own counters:

```
k_lane(n, dir) = HKDF-Expand(SHA-256, lanes, info = "safecomms/v1/lane/" || n (1 byte) || dir, 32)     dir is "a2b" or "b2a"
```

3. When a lane's data channel opens, each side sends `LANE_READY` on it. A side may send on a lane once it has received `LANE_READY` there.
4. A lane that is not ready 15 seconds after its offer, or whose connection closes, is dropped; the session goes on without it. A record on a lane that does not open is fatal for the whole session, as on main. A peer that does not know lanes ignores `LANE_OFFER` (unknown record types are ignored), so a newer program still talks to an older one, without lanes.
5. Files. When the sender has at least one ready lane at the moment a file starts, it sends `FILE_OFFER` on main, then the file as `FILE_PART` records spread over the ready lanes (each lane kept under 1 MiB of buffered data), then `FILE_END` on main. Without a ready lane it uses `FILE_CHUNK` on main as before. One file uses one way from start to end.
   - Every `FILE_PART` offset is a multiple of 16384 and every part except the last is 16384 bytes long. A part outside the offered size, or one whose place is already filled, is fatal.
   - Parts arrive in any order. The file is complete when `FILE_END` has arrived and every byte is there; then the SHA-256 is checked.
   - A `FILE_PART` for a file that was cancelled or has finished is dropped without error. One for an id not offered yet waits up to 45 seconds for its `FILE_OFFER` (the two travel on different connections), then is dropped.
   - `FILE_CHUNK` and `FILE_PART` in one file, `FILE_PART` or `LANE_READY` on main, and any other record type on a lane are fatal.
   - The sender counts a file as sent only when every lane has handed over its parts. The receiver cancels a file when a lane that carried parts of it is dropped.
   - If a lane is dropped while a file is moving on it, the sender cancels that file with `FILE_CANCEL`.
6. `FILE_CANCEL` works as in section 7 for both ways of sending. Either side may cancel a file that is moving, in either direction; it stops at once on both sides and the session stays open.

## 10. Updates (since 0.2.0)

At start, before anything else, the program asks `https://github.com/azvyae/safecomms/releases/latest` without following the redirect and reads the version from the `Location` header. If it is newer, it downloads `safecomms-<os>-<arch>[.exe]` and `checksums.txt` of that release, checks the SHA-256, replaces its own file and starts again. A failed check or download never blocks a start (3 seconds for the check). `SAFECOMMS_NO_UPDATE=1` or `--no-update` turns it off. This is the one time besides `/save` that the program writes to disk, and it sends nothing but the request itself.
