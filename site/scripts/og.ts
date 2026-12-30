// Draws the share image of every page into src/assets/og. Run it after a title or the look changed:
//   bun scripts/og.ts     (needs google-chrome)
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { $ } from "bun";
import { COPY, FIXED } from "../src/copy";
import { MARK } from "../src/page";
import { html, LANGS, PAGES, shareImage } from "../src/site";

const ASSETS = join(import.meta.dir, "../src/assets");
const work = mkdtempSync(join(process.env.OG_WORK ?? tmpdir(), "safecomms-og-"));
mkdirSync(join(ASSETS, "og"), { recursive: true });
const font = (name: string) =>
    `url(data:font/woff2;base64,${readFileSync(join(ASSETS, `${name}.woff2`)).toString("base64")})`;
const style = `@font-face{font-family:A;src:${font("archivo")};font-weight:400 800;font-stretch:62% 100%}@font-face{font-family:M;src:${font("chivo-mono")};font-weight:400 700}
body{margin:0;width:1200px;height:630px;background:#0c0d0e;color:#ecece8;font-family:A;position:relative;overflow:hidden}
.strip{position:absolute;left:0;right:0;background:#ffb000;color:#0e0f10;font:700 21px/44px M;text-align:center}
b{position:absolute;left:64px;top:92px;display:flex;align-items:center;gap:16px;font-size:38px;font-stretch:75%}
svg{width:52px;height:52px}.party{fill:none;stroke:#ecece8;stroke-width:2.5}.shared{fill:#ffb000}
h1{position:absolute;left:64px;bottom:150px;margin:0;font-stretch:62%;font-weight:700;line-height:.95;letter-spacing:-.012em;word-spacing:.09em;text-wrap:balance}
ol{position:absolute;left:64px;right:64px;bottom:78px;margin:0;padding:0;list-style:none;display:flex;gap:14px}li{height:30px;background:#ecece8}`;

for (const lang of LANGS)
    for (const key of PAGES) {
        const t = COPY[lang];
        const title = key === "home" ? t.hero.h1.map(html).join("<br>") : html(t.pages[key].title);
        const words = FIXED.words
            .slice(0, 11)
            .map((_, i) => `<li id="w${i}"></li>`)
            .join("");
        const widths = FIXED.words
            .slice(0, 11)
            .map((w, i) => `#w${i}{flex:${w.length}}`)
            .join("");
        const file = join(work, `${lang}-${key}`);
        writeFileSync(
            `${file}.html`,
            `<!doctype html><meta charset="utf-8"><style>${style}${widths}h1{font-size:${key === "home" ? 148 : 100}px;width:${key === "home" ? 1072 : 1000}px}</style><p class="strip" style="top:0;margin:0">${FIXED.banner}</p><b>${MARK}SafeComms</b><h1>${title}</h1><ol>${words}</ol><p class="strip" style="bottom:0;margin:0">${FIXED.banner}</p>`,
        );
        await $`google-chrome --headless=new --user-data-dir=${work}/chrome --profile-directory=Default --hide-scrollbars --window-size=1200,630 --screenshot=${join(ASSETS, shareImage(key, lang))} file://${file}.html`.quiet();
    }
rmSync(work, { force: true, recursive: true });
