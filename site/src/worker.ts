// The Worker in front of the static pages: the clock, the rendezvous and the downloads.
// It writes no log and stores nothing. The contract is docs/PROTOCOL.md, section 4.
import { FILES, LATEST } from "./releases";
import { type Peer, Rendezvous } from "./rendezvous";

/** The parts of the Workers runtime used here. */
interface Socket extends Peer {
    binaryType: "arraybuffer" | "blob";
    accept(): void;
    addEventListener(type: "close" | "error", listener: () => void): void;
    addEventListener(type: "message", listener: (event: { data: string | ArrayBuffer }) => void): void;
}
declare const WebSocketPair: new () => { 0: Socket; 1: Socket };
interface Env {
    ASSETS: { fetch(request: Request): Promise<Response> };
    CHANNEL: {
        idFromName(name: string): unknown;
        get(id: unknown): { fetch(request: Request): Promise<Response> };
    };
}

const HEADERS = {
    "Cache-Control": "no-store",
    "Strict-Transport-Security": "max-age=31536000; includeSubDomains",
    "X-Content-Type-Options": "nosniff",
};
const refuse = (status: number, headers = {}) =>
    new Response(null, { headers: { ...HEADERS, ...headers }, status });

export default {
    async fetch(request: Request, env: Env): Promise<Response> {
        const { pathname } = new URL(request.url);
        if (pathname === "/api/time")
            return Response.json({ day: new Date().toISOString().slice(0, 10) }, { headers: HEADERS });
        if (pathname.startsWith("/api/channel/")) {
            const channel = pathname.slice("/api/channel/".length);
            if (!/^[0-9a-f]{64}$/.test(channel)) return refuse(400);
            if (request.headers.get("Upgrade")?.toLowerCase() !== "websocket")
                return refuse(426, { Upgrade: "websocket" });
            return env.CHANNEL.get(env.CHANNEL.idFromName(channel)).fetch(request);
        }
        if (pathname.startsWith("/dl/")) {
            const name = pathname.slice("/dl/".length);
            return FILES.includes(name) ? refuse(302, { Location: LATEST + name }) : refuse(404);
        }
        return env.ASSETS.fetch(request);
    },
};

/** One channel: the two sockets that meet under one name. Lives as long as they do, 90 seconds at most. */
export class Channel {
    #rendezvous = new Rendezvous((run, ms) => {
        const timer = setTimeout(run, ms);
        return () => clearTimeout(timer);
    });

    async fetch(): Promise<Response> {
        const { 0: client, 1: server } = new WebSocketPair();
        // Since March 2026 the runtime hands out a Blob unless told otherwise.
        server.binaryType = "arraybuffer";
        server.accept();
        server.addEventListener("message", ({ data }) => this.#rendezvous.message(server, data));
        for (const type of ["close", "error"] as const)
            server.addEventListener(type, () => this.#rendezvous.left(server));
        this.#rendezvous.join(server);
        return new Response(null, { status: 101, webSocket: client } as ResponseInit);
    }
}
