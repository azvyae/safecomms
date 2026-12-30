// Writes the whole site into ./build: pages, hashed assets, install scripts, sitemaps, robots and headers.
import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, extname, join } from "node:path";
import { COPY } from "../src/copy";
import { corePage, ICON, lostPage } from "../src/page";
import { photo } from "../src/photo";
import { INSTALL } from "../src/releases";
import { fileOf, LANGS, link, ORIGIN, PAGES, PATHS, REPO, shareImage, UPDATED } from "../src/site";

const SITE = join(import.meta.dir, "..");
const read = (path: string) => readFileSync(join(SITE, path));

// Chrome styles an XML file with inline CSS of its own, so the sitemaps need a policy that allows it and its small arrows.
const SITEMAP_POLICY = `  ! Content-Security-Policy
  Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'`;
const HEADERS = `/*
  Strict-Transport-Security: max-age=31536000; includeSubDomains
  X-Content-Type-Options: nosniff
  X-Frame-Options: DENY
  Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'
  Referrer-Policy: strict-origin-when-cross-origin
  Permissions-Policy: camera=(), geolocation=(), microphone=(), payment=()

/assets/*
  Cache-Control: public, max-age=31536000, immutable

/install.ps1
  Content-Type: text/plain; charset=utf-8

/install.sh
  Content-Type: text/plain; charset=utf-8

/sitemap.xml
${SITEMAP_POLICY}

/en/sitemap.xml
${SITEMAP_POLICY}
`;

/** The site in a few lines, for programs that read rather than look. */
const overview = () =>
    `# SafeComms\n\n> ${COPY.en.pages.home.description}\n${LANGS.map(
        (lang) =>
            `\n## ${{ id: "Bahasa Indonesia", en: "English" }[lang]}\n\n${PAGES.map((k) => `- [${COPY[lang].pages[k].title}](${link(k, lang)}): ${COPY[lang].pages[k].description}`).join("\n")}\n`,
    ).join(
        "",
    )}\n## Install\n\n- PowerShell: \`${INSTALL.powershell}\`\n- cmd: \`${INSTALL.cmd}\`\n- macOS and Linux: \`${INSTALL.unix}\`\n\n## Limits\n\n${COPY.en.limits.items.map(([name, text]) => `- ${name}. ${text}`).join("\n")}\n\n## Source\n\n- [GitHub](${REPO}): MIT\n- [Protocol](${REPO}/blob/main/docs/PROTOCOL.md)\n`;

async function bundle(entry: string): Promise<string> {
    const { outputs } = await Bun.build({
        entrypoints: [join(SITE, "src", entry)],
        minify: true,
        target: "browser",
    });
    return outputs[0].text();
}

/** The whole site, as the path of each file and what is in it. */
export async function render(): Promise<Map<string, string | Uint8Array>> {
    const files = new Map<string, string | Uint8Array>();
    const served = new Map<string, string>();
    const publish = (name: string, data: string | Uint8Array) => {
        const ext = extname(name);
        const hash = new Bun.CryptoHasher("sha256").update(data).digest("hex").slice(0, 8);
        const path = `/assets/${name.slice(0, -ext.length)}.${hash}${ext}`;
        files.set(path, data);
        served.set(name, path);
    };
    const asset = (name: string) => {
        const path = served.get(name);
        if (!path) throw new Error(`No asset named ${name}`);
        return path;
    };
    for (const name of ["archivo.woff2", "chivo-mono.woff2"]) publish(name, read(`src/assets/${name}`));
    publish("photo.png", photo());
    publish("icon.svg", ICON);
    publish(
        "styles.css",
        read("src/styles.css")
            .toString()
            .replace(/[\w-]+\.woff2/g, asset),
    );
    publish("main.js", await bundle("main.js"));
    // Loaded by main.js once the page stands, because GSAP is larger than everything else together.
    publish("demo.js", await bundle("demo.js"));

    for (const lang of LANGS) {
        for (const key of PAGES) {
            files.set(fileOf(PATHS[key][lang]), corePage(key, lang, asset));
            const image = shareImage(key, lang);
            if (existsSync(join(SITE, "src/assets", image))) files.set(image, read(`src/assets${image}`));
        }
        files.set(`${PATHS.home[lang]}404.html`, lostPage(lang, asset));
        // One sitemap per language, like the other azvya.dev sites.
        files.set(
            `${PATHS.home[lang]}sitemap.xml`,
            `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${PAGES.map((key) => `<url><loc>${link(key, lang)}</loc><lastmod>${UPDATED}</lastmod></url>`).join("")}</urlset>\n`,
        );
    }
    for (const name of ["install.ps1", "install.sh"]) files.set(`/${name}`, read(`src/${name}`).toString());
    files.set("/llms.txt", overview());
    files.set(
        "/robots.txt",
        `User-agent: *\nAllow: /\n\nSitemap: ${ORIGIN}/sitemap.xml\nSitemap: ${ORIGIN}/en/sitemap.xml\n`,
    );
    files.set("/_headers", HEADERS);
    return files;
}

if (import.meta.main) {
    const out = join(SITE, "build");
    rmSync(out, { force: true, recursive: true });
    for (const [path, data] of await render()) {
        mkdirSync(dirname(join(out, path)), { recursive: true });
        writeFileSync(join(out, path), data);
    }
    console.log("Built ./build");
}
