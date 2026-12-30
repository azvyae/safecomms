// The pairing rules of docs/PROTOCOL.md, section 4. Knows nothing about Workers: it gets sockets and a timer.

/** What it needs from a socket. */
export interface Peer {
    send(data: string | ArrayBuffer): void;
    close(code: number, reason?: string): void;
}
/** Runs `run` after `ms`, unless the returned function is called first. */
export type Timer = (run: () => void, ms: number) => () => void;

export const WAIT_SECONDS = 30;
export const PAIR_SECONDS = 60;
export const FRAME_BYTES = 65536;
export const FRAMES = 16;
export const CLOSE = { done: 4000, broken: 4400, timeout: 4408, full: 4409, left: 4410 } as const;

export class Rendezvous {
    /** The sockets of this channel, at most two, each with how many frames it has sent. The first is `a`. */
    #peers = new Map<Peer, number>();
    #cancel = () => {};
    #timer: Timer;

    constructor(timer: Timer) {
        this.#timer = timer;
    }

    join(peer: Peer) {
        if (this.#peers.size === 2) {
            tell(peer, { t: "full" });
            hangUp(peer, CLOSE.full);
            return;
        }
        this.#peers.set(peer, 0);
        this.#cancel();
        if (this.#peers.size === 1) {
            tell(peer, { t: "wait", role: "a", ttl: WAIT_SECONDS });
            this.#cancel = this.#timer(() => this.#end(CLOSE.timeout, "timeout"), WAIT_SECONDS * 1000);
            return;
        }
        const [a, b] = this.#peers.keys();
        tell(a, { t: "paired", role: "a" });
        tell(b, { t: "paired", role: "b" });
        this.#cancel = this.#timer(() => this.#end(CLOSE.done, "done"), PAIR_SECONDS * 1000);
    }

    message(peer: Peer, data: string | ArrayBuffer) {
        const sent = this.#peers.get(peer);
        // A socket that was turned away, or whose channel is over.
        if (sent === undefined) return;
        const other = [...this.#peers.keys()].find((p) => p !== peer);
        if (!other || typeof data === "string" || data.byteLength > FRAME_BYTES || sent === FRAMES) {
            this.#end(CLOSE.broken);
            return;
        }
        this.#peers.set(peer, sent + 1);
        attempt(() => other.send(data));
    }

    left(peer: Peer) {
        if (this.#peers.delete(peer)) this.#end(CLOSE.left, "left");
    }

    /** Closes whoever is here and leaves the channel empty, so the next socket starts anew. */
    #end(code: number, t?: string) {
        this.#cancel();
        const peers = [...this.#peers.keys()];
        this.#peers.clear();
        for (const peer of peers) {
            if (t) tell(peer, { t });
            hangUp(peer, code);
        }
    }
}

/** A socket may already be gone when it is written to; its own close event deals with that. */
function attempt(act: () => void) {
    try {
        act();
    } catch {}
}
const tell = (peer: Peer, frame: object) => attempt(() => peer.send(JSON.stringify(frame)));
const hangUp = (peer: Peer, code: number) => attempt(() => peer.close(code));
