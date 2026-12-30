// The order of a session, drawn as an SVG that stays readable on a phone: three lifelines, 400 units wide.
import { COPY } from "./copy";
import { html, type Lang } from "./site";

const X = { a: 48, server: 200, b: 352 };

export function diagram(lang: Lang): string {
    const t = COPY[lang].security.flow;
    const s = t.steps;
    const text = (x: number, y: number, words: string, kind = "") =>
        `<text x="${x}" y="${y}"${kind && ` class="${kind}"`}>${html(words)}</text>`;
    /** An arrow with its words above it. */
    const arrow = (from: number, to: number, y: number, words: string, kind = "") => {
        const way = Math.sign(to - from);
        const tip = to - way * 5;
        return `<g${kind && ` class="${kind}"`}><path class="arrow" d="M${from + way * 5} ${y}H${tip}m${-way * 7} -4l${way * 7} 4l${-way * 7} 4"/>${words && text((from + to) / 2, y - 8, words)}</g>`;
    };
    const both = (y: number, words: string, kind = "") =>
        `<g class="direct ${kind}"><path class="arrow" d="M${X.a + 5} ${y}H${X.b - 5}m-7 -4l7 4l-7 4M${X.a + 12} ${y - 4}l-7 4l7 4"/><path class="gap" d="M${200 - words.length * 4.4} ${y}h${words.length * 8.8}"/>${text(200, y + 4, words)}</g>`;
    const end = 492;
    return `<figure class="diagram"><svg viewBox="0 0 400 ${end}" role="img" aria-label="${html(t.alt)}">
<path class="life" d="M${X.a} 40V${end - 30}M${X.b} 40V${end - 30}"/><path class="life" d="M${X.server} 40V244"/>
<path class="party" d="M${X.a - 40} 8h80v30h-80zM${X.b - 40} 8h80v30h-80z"/><path class="third" d="M${X.server - 40} 8h80v30h-80z"/>
${text(X.a, 28, t.a, "name")}${text(X.server, 28, t.server, "name third-name")}${text(X.b, 28, t.b, "name")}
<path class="window" d="M${X.a - 4} 62h8v52h-8zM${X.b - 4} 62h8v52h-8z"/>
${arrow(X.a, X.server, 82, s.channel)}${arrow(X.b, X.server, 104, s.channel)}
${text(X.a + 10, 126, s.window, "start")}
${arrow(X.a, X.server, 160, s.offer)}${arrow(X.server, X.b, 160, "")}
${arrow(X.b, X.server, 200, s.answer)}${arrow(X.server, X.a, 200, "")}
<path class="cut" d="M${X.server - 7} 240l14 14m0 -14l-14 14"/>${text(X.server, 272, s.gone, "quiet")}
${both(306, s.keys)}${both(346, s.seal)}${both(386, s.chat, "chat")}${both(426, s.burn, "end")}
<path class="struck" d="M${X.a - 40} 454h80v14h-80zM${X.b - 40} 454h80v14h-80z"/>
${text(200, 466, s.wiped, "quiet")}
</svg></figure>`;
}
