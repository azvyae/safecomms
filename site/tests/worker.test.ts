import { expect, test } from "bun:test";
import { FILES } from "../src/releases";
import worker, { Channel } from "../src/worker";

const asked: string[] = [];
const env = {
    ASSETS: { fetch: async () => new Response("asset") },
    CHANNEL: {
        idFromName: (name: string) => name,
        get: (id: unknown) => ({
            async fetch() {
                asked.push(String(id));
                return new Response("channel");
            },
        }),
    },
};
const get = (path: string, headers = {}) =>
    worker.fetch(new Request(`https://safecomms.azvya.dev${path}`, { headers }), env);
const NAME = "0f".repeat(32);

test("/api/time gives the UTC day and is never cached", async () => {
    const response = await get("/api/time");
    expect(await response.json()).toEqual({ day: new Date().toISOString().slice(0, 10) });
    expect(response.headers.get("Cache-Control")).toBe("no-store");
    expect(response.headers.get("Content-Type")).toStartWith("application/json");
});

test("a channel needs 64 lower case hex characters, then a WebSocket", async () => {
    const socket = { Upgrade: "websocket" };
    for (const name of ["", "abc", NAME.toUpperCase(), `${NAME}0`, `${NAME}/`, "z".repeat(64)])
        expect((await get(`/api/channel/${name}`, socket)).status, name).toBe(400);
    expect((await get(`/api/channel/${NAME}`)).status).toBe(426);
    expect(asked).toEqual([]);
    expect(await (await get(`/api/channel/${NAME}`, socket)).text()).toBe("channel");
    expect(asked).toEqual([NAME]);
});

test("/dl sends only the files of a release on to GitHub", async () => {
    for (const name of FILES) {
        const response = await get(`/dl/${name}`);
        expect(response.status).toBe(302);
        expect(response.headers.get("Location")).toBe(
            `https://github.com/azvyae/safecomms/releases/latest/download/${name}`,
        );
    }
    for (const name of ["", "other.exe", "../x", "checksums.txt/"])
        expect((await get(`/dl/${name}`)).status, name).not.toBe(302);
});

test("everything else is a page", async () => {
    expect(await (await get("/bantuan")).text()).toBe("asset");
});

test("the Durable Object asks for bytes, accepts, and passes frames between its sockets", async () => {
    const servers: {
        got: unknown[];
        on: Record<string, (event?: unknown) => void>;
        binaryType?: string;
        code?: number;
    }[] = [];
    Object.assign(globalThis, {
        WebSocketPair: class {
            0 = {};
            1: unknown;
            constructor() {
                const server = {
                    got: [] as unknown[],
                    on: {} as Record<string, (event?: unknown) => void>,
                    accept() {},
                    addEventListener(type: string, listener: () => void) {
                        this.on[type] = listener;
                    },
                    close(code: number) {
                        Object.assign(this, { code });
                    },
                    send(data: unknown) {
                        this.got.push(data);
                    },
                };
                servers.push(server);
                this[1] = server;
            }
        },
    });
    // Bun refuses to make a 101 response by hand; what matters here happens before it.
    const channel = new Channel();
    for (let i = 0; i < 2; i++) await channel.fetch().catch(() => {});
    const [a, b] = servers;
    expect([a.binaryType, b.binaryType]).toEqual(["arraybuffer", "arraybuffer"]);
    const data = new Uint8Array([1, 2, 3]).buffer;
    a.on.message({ data });
    expect(b.got).toEqual(['{"t":"paired","role":"b"}', data]);
    a.on.close();
    expect([b.got.at(-1), b.code]).toEqual(['{"t":"left"}', 4410]);
});

test("the Worker's code writes no log and stores nothing", async () => {
    for (const file of ["worker", "rendezvous"])
        expect(await Bun.file(`${import.meta.dir}/../src/${file}.ts`).text()).not.toMatch(
            /console\.|storage/,
        );
    const config = await Bun.file(`${import.meta.dir}/../wrangler.jsonc`).text();
    expect(JSON.parse(config).observability).toEqual({ enabled: false });
});
