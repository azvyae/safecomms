// Every page as HTML. No sentence is written here: words come from copy.ts, commands from releases.ts and help.ts.
import { COPY, FIXED } from "./copy";
import { demo } from "./demo";
import { diagram } from "./diagram";
import { CHAT, HELP, type HelpGroup } from "./help";
import { INSTALL, RUN_ONCE, SYSTEMS } from "./releases";
import {
    AZVYA,
    html,
    LANGS,
    type Lang,
    link,
    ORIGIN,
    PAGES,
    PATHS,
    type PageKey,
    REPO,
    rich,
    shareImage,
} from "./site";

export type Asset = (name: string) => string;

/** Two parties, and what only they share. */
const shape =
    '<path class="party" d="M3 3h17v17H3zM12 12h17v17H12z"/><path class="shared" d="M12 12h8v8h-8z"/>';
export const MARK = `<svg class="mark" viewBox="0 0 32 32" aria-hidden="true">${shape}</svg>`;
export const ICON = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><path fill="#0c0d0e" d="M0 0h32v32H0z"/><path fill="none" stroke="#ecece8" stroke-width="2.5" d="M5 5h14v14H5zM13 13h14v14H13z"/><path fill="#ffb000" d="M13 13h6v6h-6z"/></svg>`;
/** Registration marks, as on a printed sheet. */
const CROSS =
    '<svg class="cross" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 0v24M0 12h24"/><circle cx="12" cy="12" r="6"/></svg>';

const NAMES = { id: "Bahasa Indonesia", en: "English" };
const PERSON = { "@type": "Person", name: "Azvya Erstevan", url: AZVYA.en };
const PROTOCOL = `${REPO}/blob/main/docs/PROTOCOL.md`;
const RELEASES = `${REPO}/releases/latest`;

/** A command and its copy button. */
const command = (text: string, lang: Lang, label = "") =>
    `<div class="command${label && " named"}">${label && `<span class="label">${html(label)}</span>`}<pre><code>${html(text)}</code></pre><button type="button" data-copy="${html(text)}" data-done="${COPY[lang].copied}" data-failed="${COPY[lang].copyFailed}"><span>${COPY[lang].copy}</span></button></div>`;

interface Page {
    lang: Lang;
    key?: PageKey;
    title: string;
    description: string;
    main: string;
    data?: object[];
}

function head({ lang, key, title, description, data }: Page, asset: Asset): string {
    const search = key
        ? `<link rel="canonical" href="${link(key, lang)}">
${LANGS.map((l) => `<link rel="alternate" hreflang="${l}" href="${link(key, l)}">`).join("\n")}
<link rel="alternate" hreflang="x-default" href="${link(key, "en")}">
<meta property="og:type" content="website">
<meta property="og:site_name" content="SafeComms">
<meta property="og:locale" content="${lang === "id" ? "id_ID" : "en_US"}">
<meta property="og:title" content="${html(title)}">
<meta property="og:description" content="${html(description)}">
<meta property="og:url" content="${link(key, lang)}">
<meta property="og:image" content="${ORIGIN}${shareImage(key, lang)}">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="${html(title)}">
<meta name="twitter:card" content="summary_large_image">`
        : '<meta name="robots" content="noindex">';
    const facts = data
        ? `\n<script type="application/ld+json">${JSON.stringify({ "@context": "https://schema.org", "@graph": data }).replaceAll("<", "\\u003c")}</script>`
        : "";
    return `<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${html(title)}</title>
<meta name="description" content="${html(description)}">
<meta name="theme-color" content="#ffb000">
<meta name="color-scheme" content="dark">
${search}
<link rel="icon" type="image/svg+xml" href="${asset("icon.svg")}">
<link rel="preload" href="${asset("archivo.woff2")}" as="font" type="font/woff2" crossorigin>
<link rel="preload" href="${asset("chivo-mono.woff2")}" as="font" type="font/woff2" crossorigin>
<link rel="stylesheet" href="${asset("styles.css")}">
<script type="module" src="${asset("main.js")}"></script>${facts}
</head>`;
}

function document(page: Page, asset: Asset): string {
    const { lang, key, main } = page;
    const t = COPY[lang];
    const there = PATHS[key ?? "home"];
    const tongues = LANGS.map((l) =>
        l === lang
            ? `<span aria-current="true">${l.toUpperCase()}</span>`
            : `<a href="${there[l]}" hreflang="${l}" lang="${l}" aria-label="${l.toUpperCase()}, ${NAMES[l]}">${l.toUpperCase()}</a>`,
    ).join("");
    const links = PAGES.filter((k) => k !== "home")
        .map((k) => `<a href="${PATHS[k][lang]}"${k === key ? ' aria-current="page"' : ""}>${t.nav[k]}</a>`)
        .join("");
    const brand = `<a class="brand" href="${PATHS.home[lang]}"${key === "home" ? ' aria-current="page"' : ""}>${MARK}SafeComms</a>`;
    const sheet = key ? PAGES.indexOf(key) + 1 : 0;
    const banner = `<p class="banner" lang="en">${sheet ? `<span>${FIXED.file} ${sheet}</span>` : ""}<b>${FIXED.banner}</b>${sheet ? `<span>${sheet} / ${PAGES.length}</span>` : ""}</p>`;
    const feet = [
        [t.foot.report, `${REPO}/issues`],
        [t.foot.releases, RELEASES],
        [t.foot.protocol, PROTOCOL],
        [t.foot.license, `${REPO}/blob/main/LICENSE`],
        [t.foot.by, AZVYA[lang]],
    ];
    return `<!doctype html>
<html lang="${lang}">
${head(page, asset)}
<body class="${key ?? "lost"}">
<a class="skip" href="#main">${t.skip}</a>
${banner}
<header class="top wrap">${brand}
<nav aria-label="${t.menu}">${links}<a href="${REPO}">GitHub</a></nav>
<div class="tongue" role="group" aria-label="${t.language}">${tongues}</div></header>
<main id="main">
${main}
</main>
<footer class="foot wrap"><div>${brand}<p>${html(t.foot.line)}</p></div>
<ul>${feet.map(([name, to]) => `<li><a href="${to}">${html(name)}</a></li>`).join("")}</ul></footer>
${banner}
<p class="hide" role="status"></p>
</body>
</html>
`;
}

function home(lang: Lang, asset: Asset): string {
    const t = COPY[lang];
    const { install, session, send, record, keys, limits, close } = t;
    const quick = (["powershell", "unix"] as const)
        .map((system) => {
            const label = system === "unix" ? t.hero.label.unix : t.hero.label.windows;
            return `<div data-quick="${system}"${system === "unix" ? " hidden" : ""}>${command(INSTALL[system], lang, label)}</div>`;
        })
        .join("");
    // The Indonesian page names each chat command in both languages.
    const chat = CHAT.map(({ key, rest, ...name }) => [
        rest ? `${name[lang]} ${rest}` : name[lang],
        send.chat[key],
        lang === "en" ? "" : name.en,
    ]);
    const table = (title: string, rows: string[][]) =>
        `<h3>${html(title)}</h3><dl>${rows.map(([name, text, also]) => `<div><dt><code>${html(name)}</code>${also ? ` <code class="also">${html(also)}</code>` : ""}</dt><dd>${rich(text)}</dd></div>`).join("")}</dl>`;

    // What each line of the record says, and who can read it.
    const [first, second, , fourth, fifth] = t.demo.messages;
    const rows: [keyof typeof record.rows, string, string][] = [
        ["words", FIXED.words.join(" "), "two finder"],
        ["channel", "9f41c07e", "two server finder"],
        ["addresses", "203.0.113.7, 198.51.100.24", "two server"],
        ["seal", FIXED.seal, "two"],
        ["messages", `${first}|${second}|${fourth}|${fifth}`, "two"],
        ["file", record.file, "two"],
    ];
    const readers = Object.entries(record.readers);
    const value = (text: string) =>
        `<span class="value"><span><span>${html(text)}</span></span><em>${html(record.hidden)}</em></span>`;

    return `<section class="hero wrap">
<h1><span>${html(t.hero.h1[0])}</span> <span>${html(t.hero.h1[1])}</span></h1>
<div class="pitch"><p>${html(t.hero.lead)}</p>${quick}<p class="small">${html(t.hero.free)} <a href="#install">${html(t.hero.others)}</a></p></div>
${demo(lang, asset("photo.png"), asset("demo.js"))}
</section>

<section class="install wrap" id="install"><div class="say"><h2>${html(install.title)}</h2><p>${html(install.lead)}</p></div>
<div class="tabs"><fieldset><legend class="hide">${html(install.title)}</legend>${SYSTEMS.map((s, i) => `<input type="radio" name="system" id="on-${s}"${i ? "" : " checked"}><label for="on-${s}">${html(install.tabs[s])}</label>`).join("")}</fieldset>
<div class="panels">${SYSTEMS.map((s) => `<div class="panel" data-system="${s}">${command(INSTALL[s], lang)}<p class="small">${rich(install.where[s])}</p></div>`).join("")}</div>
<div class="then"><p>${html(install.next)}</p>${command("safecomms", lang)}</div></div>
<div class="once"><h3>${html(install.onceTitle)}</h3><p>${html(install.once)}</p>${RUN_ONCE.map((c) => command(c, lang)).join("")}<p><a href="${PATHS.help[lang]}">${html(install.trouble)}</a></p></div>
</section>

<section class="steps" id="session"><div class="wrap"><h2>${html(session.title)}</h2><p>${rich(session.language)}</p></div>
<ol>${session.steps
        .map(
            ([title, text], i) =>
                `<li${i === 2 ? ' class="window"' : ""}><div class="wrap"><h3>${html(title)}</h3><p>${rich(text)}</p>${i === 2 ? `<p class="ruler"><b>30</b> <span>${html(session.window)}</span><span class="ticks" aria-hidden="true">${"<i></i>".repeat(30)}</span></p>` : ""}</div></li>`,
        )
        .join("")}</ol></section>

<section class="send wrap"><div class="say"><h2>${html(send.title)}</h2><p>${html(send.lead)}</p>${send.moving.map((p) => `<p>${rich(p)}</p>`).join("")}</div>
<div class="orders"><div>${table(send.inside, chat)}<p class="small">${rich(send.names)}</p></div><div>${table(send.outside, send.shell)}</div></div></section>

<section class="paper"><div class="wrap sheet">${CROSS}${CROSS}${CROSS}${CROSS}
<div class="say"><h2>${html(record.title)}</h2><p>${html(record.lead)}</p>
<fieldset class="readers"><legend>${html(record.pick)}</legend>${readers.map(([k, [name]]) => `<span><input type="radio" name="reader" id="read-${k}"${k === "server" ? " checked" : ""}><label for="read-${k}">${html(name)}</label></span>`).join("")}</fieldset>
<div class="notes" aria-live="polite">${readers.map(([k, [, note]]) => `<p data-reader="${k}">${html(note)}</p>`).join("")}</div></div>
<dl class="record">${rows.map(([k, text, who]) => `<div data-for="${who}"><dt>${html(record.rows[k])}</dt><dd>${text.split("|").map(value).join("")}</dd></div>`).join("")}</dl>
<div class="keys"><h2>${html(keys.title)}</h2><p><a href="${PATHS.security[lang]}">${html(keys.more)}</a></p><dl>${keys.items.map(([name, text]) => `<div><dt>${html(name)}</dt><dd>${rich(text)}</dd></div>`).join("")}</dl></div>
</div></section>

<section class="limits wrap"><div class="say"><h2>${html(limits.title)}</h2><p class="stamp">${html(limits.stamp)}</p></div>
${limitList(lang, 3)}</section>

<section class="close"><div class="wrap"><h2>${html(close.title)}</h2><div><p>${rich(close.body)}</p><p class="go"><a class="button" href="#install">${html(close.install)}</a><a href="${PATHS.help[lang]}">${html(close.help)}</a></p></div></div></section>`;
}

const limitList = (lang: Lang, level: 3) =>
    `<ul class="limit-list">${COPY[lang].limits.items.map(([name, text]) => `<li><h${level}>${rich(name)}</h${level}><p>${rich(text)}</p></li>`).join("")}</ul>`;

/** A document with its list of contents beside it. */
const reading = (title: string, lead: string, contents: string, list: string, body: string) =>
    `<div class="wrap reading"><header><h1>${html(title)}</h1><p>${html(lead)}</p></header>
<nav class="contents" aria-label="${html(contents)}"><details open><summary>${html(contents)}</summary>${list}</details></nav>
<div class="column">${CROSS}${CROSS}${CROSS}${CROSS}${body}</div></div>`;

function help(lang: Lang): string {
    const t = COPY[lang].help;
    const groups = Object.entries(HELP) as [HelpGroup, (typeof HELP)[HelpGroup]][];
    const list = `<ul><li><a href="#doctor">${html(t.doctor.title)}</a></li>${groups
        .map(
            ([g, entries]) =>
                `<li><a href="#${g}">${html(t.groups[g])}</a><ul>${entries.map((e) => `<li><a href="#${e.key}"><span>${rich(t.items[e.key].title)}</span></a></li>`).join("")}</ul></li>`,
        )
        .join("")}</ul>`;
    const entry = ({ key, says, type = [] }: (typeof HELP)[HelpGroup][number]) => {
        const item = t.items[key];
        return `<article class="entry" id="${key}"><h3>${rich(item.title)}</h3>
${says ? `<p class="says"><span class="hide">${html(t.says)} </span><samp lang="en">${html(says)}</samp></p>` : ""}
<dl><div><dt>${html(t.cause)}</dt><dd><p>${rich(item.cause)}</p></dd></div><div><dt>${html(t.fix)}</dt><dd><p>${rich(item.fix)}</p>${type.map(([label, text]) => command(text, lang, label)).join("")}</dd></div></dl></article>`;
    };
    return reading(
        t.title,
        t.lead,
        t.contents,
        list,
        `<section id="doctor"><h2>${html(t.doctor.title)}</h2><p>${html(t.doctor.body)}</p>${command("safecomms doctor", lang)}
<dl class="checks">${t.doctor.checks.map(([name, text]) => `<div><dt>${html(name)}</dt><dd>${html(text)}</dd></div>`).join("")}</dl></section>
${groups.map(([g, entries]) => `<section id="${g}"><h2>${html(t.groups[g])}</h2>${entries.map(entry).join("")}</section>`).join("\n")}
<section class="still"><h2>${html(t.stillTitle)}</h2><p>${html(t.still)}</p><p class="go"><a class="button" href="${REPO}/issues/new">${html(t.report)}</a><a href="${RELEASES}">${html(t.releases)}</a></p></section>`,
    );
}

function security(lang: Lang): string {
    const t = COPY[lang].security;
    const paragraphs = (body: string[]) => body.map((p) => `<p>${rich(p)}</p>`).join("");
    const items = (list: string[]) => `<ul>${list.map((i) => `<li>${html(i)}</li>`).join("")}</ul>`;
    const { server, source } = t;
    const parts: [string, string, string][] = [
        ["words", t.words.title, paragraphs(t.words.body)],
        [
            "server",
            server.title,
            `${paragraphs(server.body)}<div class="sight"><div><h3>${html(server.sees)}</h3>${items(server.seesItems)}</div><div class="blind"><h3>${html(server.blind)}</h3>${items(server.blindItems)}</div></div><p>${html(server.after)}</p>`,
        ],
        ["flow", t.flow.title, `${paragraphs(t.flow.body)}${diagram(lang)}`],
        ["handshake", t.handshake.title, paragraphs(t.handshake.body)],
        ["records", t.records.title, paragraphs(t.records.body)],
        ["lanes", t.lanes.title, paragraphs(t.lanes.body)],
        ["memory", t.memory.title, paragraphs(t.memory.body)],
        ["updates", t.updates.title, paragraphs(t.updates.body)],
        ["limits", t.limits.title, limitList(lang, 3)],
        [
            "source",
            source.title,
            `${paragraphs(source.body)}<p class="go"><a class="button" href="${PROTOCOL}">${html(source.protocol)}</a><a href="${REPO}">${html(source.code)}</a></p>`,
        ],
    ];
    return reading(
        t.title,
        t.lead,
        t.contents,
        `<ol>${parts.map(([id, title]) => `<li><a href="#${id}">${html(title)}</a></li>`).join("")}</ol>`,
        parts
            .map(([id, title, body]) => `<section id="${id}"><h2>${html(title)}</h2>${body}</section>`)
            .join("\n"),
    );
}

const app = (lang: Lang) => ({
    "@type": "SoftwareApplication",
    name: "SafeComms",
    description: COPY[lang].pages.home.description,
    applicationCategory: "CommunicationApplication",
    operatingSystem: "Windows, macOS, Linux",
    url: link("home", lang),
    downloadUrl: RELEASES,
    license: `${REPO}/blob/main/LICENSE`,
    offers: { "@type": "Offer", price: 0, priceCurrency: "USD" },
    author: PERSON,
});
const trail = (key: PageKey, lang: Lang) => ({
    "@type": "BreadcrumbList",
    itemListElement: (["home", key] as const).map((k, i) => ({
        "@type": "ListItem",
        position: i + 1,
        name: k === "home" ? "SafeComms" : COPY[lang].nav[k],
        item: link(k, lang),
    })),
});

export function corePage(key: PageKey, lang: Lang, asset: Asset): string {
    const main = { home: () => home(lang, asset), help: () => help(lang), security: () => security(lang) }[
        key
    ]();
    const data = key === "home" ? [app(lang)] : [trail(key, lang)];
    return document({ lang, key, ...COPY[lang].pages[key], main, data }, asset);
}

export function lostPage(lang: Lang, asset: Asset): string {
    const t = COPY[lang].lost;
    const main = `<section class="missing wrap"><h1>${html(t.title)}</h1><p>${html(t.body)}</p><p class="go"><a class="button" href="${PATHS.home[lang]}">${html(t.home)}</a><a href="${PATHS.help[lang]}">${COPY[lang].nav.help}</a></p></section>`;
    return document({ lang, ...COPY[lang].pages.lost, main }, asset);
}
