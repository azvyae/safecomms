import { expect, test } from "bun:test";
import { FRAME_BYTES, type Peer, Rendezvous } from "../src/rendezvous";

/** A socket that remembers what it was sent and how it was closed, and a clock moved by hand. */
class Socket implements Peer {
    got: unknown[] = [];
    code?: number;
    send(data: string | ArrayBuffer) {
        this.got.push(typeof data === "string" ? JSON.parse(data) : data);
    }
    close(code: number) {
        this.code = code;
    }
}
function channel() {
    let now = 0;
    const timers = new Set<{ at: number; run: () => void }>();
    const room = new Rendezvous((run, ms) => {
        const timer = { at: now + ms, run };
        timers.add(timer);
        return () => timers.delete(timer);
    });
    return {
        room,
        join() {
            const socket = new Socket();
            room.join(socket);
            return socket;
        },
        pass(seconds: number) {
            now += seconds * 1000;
            for (const timer of [...timers])
                if (timer.at <= now) {
                    timers.delete(timer);
                    timer.run();
                }
        },
    };
}
function pair() {
    const c = channel();
    return { ...c, a: c.join(), b: c.join() };
}
const frame = (bytes: number) => new Uint8Array(bytes).fill(7).buffer;
const WAIT = { t: "wait", role: "a", ttl: 30 };

test("the first socket waits, the second makes a pair, each with its role", () => {
    const { a, b } = pair();
    expect(a.got).toEqual([WAIT, { t: "paired", role: "a" }]);
    expect(b.got).toEqual([{ t: "paired", role: "b" }]);
    expect([a.code, b.code]).toEqual([undefined, undefined]);
});

test("after 30 seconds alone: timeout, 4408, and the channel is empty again", () => {
    const { join, pass } = channel();
    const a = join();
    pass(29.9);
    expect(a.code).toBeUndefined();
    pass(0.1);
    expect(a.got.at(-1)).toEqual({ t: "timeout" });
    expect(a.code).toBe(4408);
    expect(join().got).toEqual([WAIT]);
});

test("a third socket is told it is full, 4409, and cannot disturb the pair", () => {
    const { room, join, a, b } = pair();
    const c = join();
    expect(c.got).toEqual([{ t: "full" }]);
    expect(c.code).toBe(4409);
    room.message(c, "text");
    room.message(c, frame(8));
    room.left(c);
    expect([a.got.length, b.got.length, a.code, b.code]).toEqual([2, 1, undefined, undefined]);
    room.message(a, frame(8));
    expect(b.got.at(-1)).toEqual(frame(8));
});

test("when one leaves a pair the other hears it, 4410, and the channel is empty again", () => {
    for (const first of ["a", "b"] as const) {
        const { room, join, a, b } = pair();
        const [gone, stays] = first === "a" ? [a, b] : [b, a];
        room.left(gone);
        expect(stays.got.at(-1)).toEqual({ t: "left" });
        expect(stays.code).toBe(4410);
        room.left(stays);
        expect(join().got).toEqual([WAIT]);
    }
});

test("60 seconds after pairing both are done, 4000, whatever they do", () => {
    const { room, pass, join } = channel();
    const a = join();
    pass(20);
    const b = join();
    pass(59);
    room.message(a, frame(1));
    expect(a.code).toBeUndefined();
    pass(1);
    for (const socket of [a, b]) {
        expect(socket.got.at(-1)).toEqual({ t: "done" });
        expect(socket.code).toBe(4000);
    }
});

test("frames go to the other side unchanged, up to 65536 bytes and 16 from each", () => {
    const { room, a, b } = pair();
    const largest = frame(FRAME_BYTES);
    for (let i = 0; i < 16; i++) {
        room.message(a, largest);
        room.message(b, frame(i));
    }
    expect(b.got.slice(1)).toEqual(Array(16).fill(largest));
    expect(a.got.length).toBe(2 + 16);
    expect([a.code, b.code]).toEqual([undefined, undefined]);
});

test("a text frame, a frame over 65536 bytes and a 17th frame close both with 4400 and nothing else", () => {
    const wrongs: ((room: Rendezvous, a: Socket) => void)[] = [
        (room, a) => room.message(a, '{"t":"paired"}'),
        (room, a) => room.message(a, frame(FRAME_BYTES + 1)),
        (room, a) => {
            for (let i = 0; i < 17; i++) room.message(a, frame(1));
        },
    ];
    for (const [i, wrong] of wrongs.entries()) {
        const { room, join, a, b } = pair();
        wrong(room, a);
        expect([a.code, b.code]).toEqual([4400, 4400]);
        expect(b.got.length).toBe(i === 2 ? 17 : 1);
        expect(a.got.length).toBe(2);
        expect(join().got).toEqual([WAIT]);
    }
});

test("a frame before pairing closes the lone socket with 4400", () => {
    const { room, join } = channel();
    const a = join();
    room.message(a, frame(8));
    expect(a.code).toBe(4400);
    expect(a.got).toEqual([WAIT]);
    expect(join().got).toEqual([WAIT]);
});

test("when the first leaves alone, the next one starts a new 30 seconds as a", () => {
    const { room, join, pass } = channel();
    const early = join();
    pass(20);
    room.left(early);
    const next = join();
    expect(next.got).toEqual([WAIT]);
    pass(20);
    expect(next.code).toBeUndefined();
    pass(10);
    expect(next.code).toBe(4408);
});

test("a socket that breaks while being written to does not stop the other from being told", () => {
    const { room, join } = channel();
    const broken: Peer = {
        close() {
            throw new Error("closed");
        },
        send() {
            throw new Error("closed");
        },
    };
    room.join(broken);
    const b = join();
    expect(b.got).toEqual([{ t: "paired", role: "b" }]);
    room.message(b, frame(1));
    room.left(broken);
    expect(b.code).toBe(4410);
});
