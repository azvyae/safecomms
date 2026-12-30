// Draws the photo that is sent in the demo, three keys on a table, as small as the program previews it in a terminal.
import { deflateSync } from "node:zlib";

const WIDTH = 64;
const HEIGHT = 36;
type Colour = [number, number, number];
const mix = (a: Colour, b: Colour, t: number) => a.map((v, i) => v + (b[i] - v) * t) as Colour;

/** Whether a point is on a key lying upright with its ring at the top, `x` and `y` measured from the ring's centre. */
const onKey = (x: number, y: number) => {
    const ring = Math.hypot(x, y);
    if (ring < 5.2) return ring > 2.3;
    if (Math.abs(x) < 1.3 && y > 0 && y < 21) return true;
    return x > 0 && x < 4.6 && ((y > 13.5 && y < 16) || (y > 18 && y < 21));
};
const KEYS: { x: number; y: number; turn: number; metal: Colour }[] = [
    { x: 14, y: 8, turn: 0.16, metal: [235, 178, 72] },
    { x: 32, y: 9, turn: -0.1, metal: [184, 194, 200] },
    { x: 49, y: 8, turn: -0.3, metal: [205, 112, 70] },
];

function colour(x: number, y: number): Colour {
    const grain = Math.sin(y * 1.9 + Math.sin(x * 0.13) * 2.4) * 0.5 + Math.sin(y * 0.55 + x * 0.04) * 0.5;
    const light = 1 - Math.hypot(x - 20, (y - 8) * 1.4) / 62;
    let out = mix([38, 30, 40], [128, 74, 52], Math.max(0, light) * 0.85 + grain * 0.09);
    for (const { x: kx, y: ky, turn, metal } of KEYS) {
        const at = (dx: number, dy: number) => {
            const [px, py] = [x - kx - dx, y - ky - dy];
            return [
                px * Math.cos(turn) + py * Math.sin(turn),
                py * Math.cos(turn) - px * Math.sin(turn),
            ] as const;
        };
        if (onKey(...at(1.6, 1.8))) out = mix(out, [14, 10, 18], 0.65);
        const [px, py] = at(0, 0);
        if (onKey(px, py))
            out = mix(
                mix(metal, [255, 246, 220], Math.max(0, 0.55 - (px + 3) * 0.12)),
                [40, 22, 26],
                Math.max(0, px * 0.09 + py * 0.012),
            );
    }
    return out.map((v) => Math.max(0, Math.min(255, Math.round(v)))) as Colour;
}

function chunk(type: string, data: Uint8Array): Buffer {
    const body = Buffer.concat([Buffer.from(type), data]);
    const out = Buffer.alloc(body.length + 8);
    out.writeUInt32BE(data.length);
    body.copy(out, 4);
    out.writeUInt32BE(Bun.hash.crc32(body), body.length + 4);
    return out;
}

export function photo(): Uint8Array {
    const rows = Buffer.alloc(HEIGHT * (WIDTH * 3 + 1));
    for (let y = 0; y < HEIGHT; y++)
        for (let x = 0; x < WIDTH; x++) rows.set(colour(x, y), y * (WIDTH * 3 + 1) + 1 + x * 3);
    const size = Buffer.alloc(13);
    size.writeUInt32BE(WIDTH);
    size.writeUInt32BE(HEIGHT, 4);
    size.set([8, 2], 8);
    return Buffer.concat([
        Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
        chunk("IHDR", size),
        chunk("IDAT", deflateSync(rows, { level: 9 })),
        chunk("IEND", new Uint8Array()),
    ]);
}
