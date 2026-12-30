// Serves the site from memory on :4188, drawn anew for each page, with the real headers and a working rendezvous,
// so the program can be tried with `safecomms --server http://localhost:4188`.
import type { ServerWebSocket } from "bun";
import { type Peer, Rendezvous } from "../src/rendezvous";
import worker from "../src/worker";
import { render } from "./build";

let files = await render();

async function page(request: Request): Promise<Response> {
    const { pathname } = new URL(request.url);
    if (!pathname.startsWith("/assets/")) files = await render();
    const path = [pathname, `${pathname}index.html`, `${pathname}.html`].find((p) => files.has(p));
    const lost = pathname.startsWith("/en/") ? "/en/404.html" : "/404.html";
    const headers = new Headers({
        "Content-Type": /\/install\.\w+$/.test(path ?? "")
            ? "text/plain; charset=utf-8"
            : Bun.file(path ?? lost).type,
    });
    for (const [, name, value] of String(files.get("/_headers"))
        .split("\n\n")[0]
        .matchAll(/^ {2}([\w-]+): (.+)$/gm))
        if (name !== "Strict-Transport-Security") headers.set(name, value);
    return new Response(files.get(path ?? lost), { headers, status: path ? 200 : 404 });
}

type Socket = ServerWebSocket<{ channel: string; peer?: Peer }>;
const channels = new Map<string, Rendezvous>();
const channelOf = ({ data }: Socket) => {
    const found =
        channels.get(data.channel) ??
        new Rendezvous((run, ms) => {
            const timer = setTimeout(run, ms);
            return () => clearTimeout(timer);
        });
    channels.set(data.channel, found);
    return found;
};
const server = Bun.serve({
    port: 4188,
    fetch(request) {
        const env = {
            ASSETS: { fetch: page },
            CHANNEL: {
                idFromName: (name: string) => name,
                get: (channel: unknown) => ({
                    async fetch(upgrade: Request) {
                        return server.upgrade(upgrade, { data: { channel: String(channel) } })
                            ? (undefined as unknown as Response)
                            : new Response(null, { status: 426 });
                    },
                }),
            },
        };
        return worker.fetch(request, env);
    },
    websocket: {
        open(socket: Socket) {
            socket.data.peer = {
                close: (code) => socket.close(code),
                send: (data) => void socket.send(data),
            };
            channelOf(socket).join(socket.data.peer);
        },
        message(socket: Socket, data) {
            const frame =
                typeof data === "string"
                    ? data
                    : (data.buffer.slice(data.byteOffset, data.byteOffset + data.byteLength) as ArrayBuffer);
            if (socket.data.peer) channelOf(socket).message(socket.data.peer, frame);
        },
        close(socket: Socket) {
            if (socket.data.peer) channelOf(socket).left(socket.data.peer);
        },
    },
});
console.log("http://localhost:4188");
