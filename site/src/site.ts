// Addresses, and which page lives where in each language.
import { ORIGIN } from "./releases";

export { ORIGIN, REPO } from "./releases";
export const LANGS = ["id", "en"] as const;
export type Lang = (typeof LANGS)[number];
export const other = (lang: Lang): Lang => (lang === "id" ? "en" : "id");
export const AZVYA: Record<Lang, string> = { id: "https://azvya.dev/", en: "https://azvya.dev/en" };

export const PATHS = {
    home: { id: "/", en: "/en/" },
    help: { id: "/bantuan", en: "/en/help" },
    security: { id: "/keamanan", en: "/en/security" },
} as const satisfies Record<string, Record<Lang, string>>;
export type PageKey = keyof typeof PATHS;
export const PAGES = Object.keys(PATHS) as PageKey[];
export const link = (key: PageKey, lang: Lang) => ORIGIN + PATHS[key][lang];

/** Day the pages last changed in substance. */
export const UPDATED = "2026-12-30";

/** Where the file of an address is written. */
export const fileOf = (path: string) => (path.endsWith("/") ? `${path}index.html` : `${path}.html`);
export const shareImage = (key: PageKey, lang: Lang) => `/og/${lang}-${key}.png`;

export const html = (text: string) =>
    text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");
/** Text as HTML; what stands between backticks becomes code. */
export const rich = (text: string) => html(text).replace(/`([^`]+)`/g, "<code>$1</code>");
