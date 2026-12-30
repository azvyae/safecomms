// The drawn session: two screens and what the server sees of them. This is the markup of the frame that stands still;
// demo.js plays up to it. Without JavaScript or with reduced motion this frame is all there is.
import { COPY, FIXED } from "./copy";
import { html, type Lang } from "./site";

const T = FIXED.terminal;
type Side = "a" | "b";
/** Who says each of the messages in copy.ts, and after which one the photo is sent. */
const SAYS: Side[] = ["a", "b", "a", "a", "b"];
const PHOTO_AFTER = 2;

const bar = '<i class="bar"></i>';
const line = (html: string, name = "") => `<p class="line ${name}">${html}${bar}</p>`;

function screen(side: Side, lang: Lang, photo: string): string {
    const t = COPY[lang].demo;
    const said = (who: Side, text: string) =>
        line(
            `<b class="${who === side ? "you" : "them"}">${who === side ? T.you : T.them}</b><span lang="${lang}">${html(text)}</span>`,
            "said",
        );
    const talk = SAYS.map((who, i) => {
        const message = said(who, t.messages[i]);
        if (i !== PHOTO_AFTER) return message;
        return `${message}<div class="line shot"><b class="${side === "a" ? "you" : "them"}">${side === "a" ? T.you : T.them}</b><span><small>${T.file} ${t.photo}</small><img src="${photo}" alt="${html(t.photoAlt)}" width="64" height="36"></span>${bar}</div>`;
    }).join("");
    return `<div class="screen ${side}"><p class="owner" lang="${lang}">${html(side === "a" ? t.you : t.them)}</p>
<div class="tty">
<div class="scene open">${line(`<mark>${T.open}</mark><span>${T.keys}</span>`, "status")}${line(`<b>${T.seal}</b><span>${FIXED.seal}</span>`, "seal")}${talk}<p class="line prompt"><b>&gt;</b><span class="typed"></span><i class="caret"></i></p></div>
<div class="scene words" aria-hidden="true"><p class="line"><b>${T.title}</b></p><ol>${FIXED.words.map((w) => `<li><span>${w}</span></li>`).join("")}</ol><p class="line meet"><span class="left">30</span> <span>${T.meet}</span></p><p class="ticks">${"<i></i>".repeat(30)}</p><p class="line wait">${T.waiting}</p></div>
<div class="scene over" aria-hidden="true"><p class="line">${T.over}</p><p class="line">${T.kept}</p></div>
</div></div>`;
}

export function demo(lang: Lang, photo: string, script: string): string {
    const t = COPY[lang].demo;
    const w = t.wire;
    const field = (name: string, value: string, kind = "") =>
        `<div${kind && ` class="${kind}"`}><dt>${html(name)}</dt><dd>${value}</dd></div>`;
    return `<figure class="session" data-demo="${script}" aria-label="${html(t.label)}">
<div class="screens" lang="en">
${screen("a", lang, photo)}
<div class="wire" lang="${lang}"><p>${html(w.title)}</p><dl>
${field(w.channel, "<span>9f41c07e</span>", "w-channel")}
${field(w.addresses, "<span>203.0.113.7</span><span>198.51.100.24</span>", "w-address")}
${field(w.frames, `<span>${html(w.sealed)}</span>`, "w-frames")}
${field(w.chat, `<span class="covered"><span class="hide">${html(w.hidden)}</span></span>`)}
${field(w.status, `<span>${html(w.closed)}</span>`, "w-status")}
</dl></div>
${screen("b", lang, photo)}
</div>
<figcaption><span>${html(t.note)}</span><button type="button" class="pause" data-pause="${html(t.pause)}" data-play="${html(t.play)}" hidden>${html(t.pause)}</button></figcaption>
</figure>`;
}
