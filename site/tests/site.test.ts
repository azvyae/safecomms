import { expect, test } from "bun:test";
import { render } from "../scripts/build";
import { COPY, FIXED } from "../src/copy";
import { CHAT } from "../src/help";
import { FILES, INSTALL, RUN_ONCE } from "../src/releases";
import { fileOf, LANGS, ORIGIN, other, PAGES, PATHS, shareImage } from "../src/site";

const files = await render();
const read = (path: string) => String(files.get(path));
const pages = LANGS.flatMap((lang) =>
    PAGES.map((key) => ({
        lang,
        key,
        path: PATHS[key][lang],
        ...COPY[lang].pages[key],
        html: read(fileOf(PATHS[key][lang])),
    })),
);
const lost = LANGS.map((lang) => ({ path: `404 ${lang}`, html: read(`${PATHS.home[lang]}404.html`) }));
/** The text of a page as a browser would copy it. */
const plain = (html: string) =>
    html
        .replace(/<[^>]+>/g, "")
        .replaceAll("&lt;", "<")
        .replaceAll("&gt;", ">")
        .replaceAll("&quot;", '"')
        .replaceAll("&amp;", "&");
/** Every sentence with the path of its slot. */
const slots = (value: unknown, at = ""): [string, string][] =>
    typeof value === "string"
        ? [[at, value]]
        : Object.entries(value as object).flatMap(([key, inner]) => slots(inner, `${at}.${key}`));

test("every page has one heading, its own title and description, and names both languages", () => {
    for (const key of ["title", "description"] as const)
        expect(new Set(pages.map((p) => p[key])).size).toBe(pages.length);
    for (const { lang, key, path, title, description, html } of pages) {
        expect(html.match(/<h1/g)?.length, path).toBe(1);
        expect(html).toStartWith(`<!doctype html>\n<html lang="${lang}">`);
        expect(title.length, path).toBeLessThanOrEqual(60);
        expect(description.length, path).toBeGreaterThanOrEqual(120);
        expect(description.length, path).toBeLessThanOrEqual(160);
        expect(html).toContain(`<link rel="canonical" href="${ORIGIN}${path}">`);
        for (const l of LANGS) expect(html).toContain(`hreflang="${l}" href="${ORIGIN}${PATHS[key][l]}"`);
        expect(html, path).toContain(`<a href="${PATHS[key][other(lang)]}" hreflang`);
        expect(html).toContain(`og:image" content="${ORIGIN}${shareImage(key, lang)}"`);
        expect(files.has(shareImage(key, lang)), path).toBe(true);
    }
});

test("every link, file and anchor inside the site exists", () => {
    for (const { path, html } of [...pages, ...lost]) {
        for (const [, to] of html.matchAll(/(?:href|src|data-demo)="(\/[^"#]*)"/g))
            expect(files.has(to) || files.has(fileOf(to)), `${path} -> ${to}`).toBe(true);
        for (const [, id] of html.matchAll(/href="#([^"]+)"/g))
            expect(html, `${path} #${id}`).toContain(`id="${id}"`);
        const ids = [...html.matchAll(/ id="([^"]+)"/g)].map((m) => m[1]);
        expect(new Set(ids).size, path).toBe(ids.length);
    }
    for (const [, to] of read([...files.keys()].find((f) => f.endsWith(".css")) ?? "").matchAll(
        /url\(([^)]+)\)/g,
    ))
        expect(files.has(to), to).toBe(true);
});

test("nothing on a page breaks its own content policy", () => {
    for (const { path, html } of [...pages, ...lost]) {
        expect(html, path).not.toMatch(/ style=| on[a-z]+="|<style/);
        for (const [, kind] of html.matchAll(/<script([^>]*)>/g)) expect(kind).toMatch(/src="\/|ld\+json/);
    }
    const loose = read("/_headers")
        .trim()
        .split("\n\n")
        .filter((block) => block.includes("unsafe"));
    expect(loose.map((block) => block.split("\n")[0])).toEqual(["/sitemap.xml", "/en/sitemap.xml"]);
});

test("both languages have the same slots, none empty and none left untranslated", () => {
    const [id, en] = LANGS.map((lang) => slots(COPY[lang]));
    expect(id.map(([at]) => at)).toEqual(en.map(([at]) => at));
    for (const [at, text] of [...id, ...en]) expect(text.trim(), at).not.toBe("");
    const same = id.filter(([, text], i) => text === en[i][1] && text.includes(" ") && text.length > 24);
    expect(same).toEqual([]);
});

test("the copy keeps to its rules: no dashes, no hype, no agency, no vendor", () => {
    const all = [...slots(COPY), ...slots(FIXED)];
    for (const [at, text] of all) {
        expect(text, at).not.toMatch(/[\u2012-\u2015]/);
        expect(text, at).not.toMatch(
            /military|militer|unbreakable|100 ?%|unhackable|bulletproof|anti ?sadap/i,
        );
        expect(text, at).not.toMatch(/\b(NSA|FBI|CIA|top secret|classified|U\.?S\.? government)\b/i);
        expect(text, at).not.toMatch(/\b(GPT|OpenAI|Claude|Anthropic|Gemini|Codex)\b/i);
        expect(text, at).not.toMatch(/\bbukan\b.*\b(tapi|melainkan)\b/i);
    }
});

test("the limits are on the home and security pages in both languages", () => {
    for (const lang of LANGS)
        for (const key of ["home", "security"] as const)
            for (const [name, text] of COPY[lang].limits.items)
                for (const part of [name, text])
                    expect(plain(read(fileOf(PATHS[key][lang])))).toContain(part.replaceAll("`", ""));
});

test("the install commands are exact, on the page and in what the button copies", () => {
    expect(INSTALL).toEqual({
        cmd: String.raw`curl.exe -fsSLo "%TEMP%\safecomms-install.ps1" https://safecomms.azvya.dev/install.ps1 && powershell -NoProfile -ExecutionPolicy Bypass -File "%TEMP%\safecomms-install.ps1"`,
        powershell: "irm https://safecomms.azvya.dev/install.ps1 | iex",
        unix: "curl -fsSL https://safecomms.azvya.dev/install.sh | sh",
    });
    expect(RUN_ONCE).toEqual([
        "curl.exe -fsSLo safecomms.exe https://safecomms.azvya.dev/dl/safecomms-windows-amd64.exe",
        String.raw`.\safecomms.exe`,
    ]);
    for (const { path, html } of pages) {
        const shown = [
            ...html.matchAll(/<pre><code>(.*?)<\/code><\/pre><button[^>]*? data-copy="(.*?)"/gs),
        ].map(([, face, copied]) => [plain(face), plain(copied)]);
        for (const [face, copied] of shown) expect(copied, path).toBe(face);
        if (path === "/" || path === "/en/")
            for (const line of [...Object.values(INSTALL), ...RUN_ONCE, "safecomms"])
                expect(shown.map(([face]) => face)).toContain(line);
    }
});

test("the install scripts are served as text, whole, and name exactly the files of a release", () => {
    const ps1 = read("/install.ps1");
    const sh = read("/install.sh");
    for (const name of ["ps1", "sh"])
        expect(read("/_headers")).toContain(`/install.${name}\n  Content-Type: text/plain; charset=utf-8`);
    // The shell script puts its name together from the system and the processor.
    expect(sh).toContain('file="safecomms-$system-$processor"');
    const systems = [...sh.matchAll(/system=(\w+)/g)].map((m) => m[1]);
    const processors = [...sh.matchAll(/processor=(\w+)/g)].map((m) => m[1]);
    const named = [
        ...new Set([...ps1.matchAll(/safecomms-windows-\w+\.exe/g)].map((m) => m[0])),
        ...systems.flatMap((s) => processors.map((p) => `safecomms-${s}-${p}`)),
    ];
    expect([...named, "checksums.txt"].sort()).toEqual([...FILES].sort());
    for (const script of [ps1, sh]) {
        expect(script).toContain("https://github.com/azvyae/safecomms/releases/latest/download");
        expect(script).toContain("checksums.txt");
        // Windows PowerShell 5.1 reads a file without a mark as an old code page.
        expect(script).toMatch(/^[\t\n\x20-\x7e]*$/);
    }
    // Nothing runs until the last line has arrived.
    expect(ps1.trimEnd().split("\n").at(-1)).toBe("Install-SafeComms");
    expect(sh.trimEnd().split("\n").at(-1)).toBe('main "$@"');
});

test("each language has its own sitemap, and robots.txt lists both", () => {
    for (const lang of LANGS) {
        const file = `${PATHS.home[lang]}sitemap.xml`;
        expect([...read(file).matchAll(/<loc>([^<]+)/g)].map((m) => m[1])).toEqual(
            PAGES.map((key) => ORIGIN + PATHS[key][lang]),
        );
        expect(read("/robots.txt")).toContain(`Sitemap: ${ORIGIN}${file}\n`);
    }
});

test("the home page lists every chat command in its own language, the Indonesian one with the English name too", () => {
    expect(CHAT.map(({ id, en }) => [id, en])).toEqual([
        ["/kirim", "/send"],
        ["/batal", "/cancel"],
        ["/buka", "/open"],
        ["/simpan", "/save"],
        ["/bakar", "/burn"],
        ["/bantuan", "/help"],
    ]);
    for (const lang of LANGS) {
        const names = [...read(fileOf(PATHS.home[lang])).matchAll(/<dt>(.*?)<\/dt>/g)]
            .map(([, name]) => plain(name))
            .filter((name) => name.startsWith("/"));
        expect(names).toEqual(
            CHAT.map(({ rest, ...name }) =>
                [name[lang], rest, lang === "id" && name.en].filter(Boolean).join(" "),
            ),
        );
    }
});
