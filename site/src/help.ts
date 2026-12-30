// The help page without its words: which entries there are, the exact message each answers, and what to type.
// The title, cause and fix of an entry are in copy.ts under the same key.
// The chat commands of the home page are here too, with what each does in copy.ts under its English name.
import type { COPY } from "./copy";
import { INSTALL } from "./releases";
import type { Lang } from "./site";

/** The commands inside a chat, by name in each language, and what follows the name. */
export const CHAT: ({ [L in Lang]: string } & {
    key: keyof (typeof COPY)["en"]["send"]["chat"];
    rest?: string;
})[] = [
    { key: "send", en: "/send", id: "/kirim", rest: "<path>" },
    { key: "cancel", en: "/cancel", id: "/batal", rest: "<n>" },
    { key: "open", en: "/open", id: "/buka", rest: "<n>" },
    { key: "save", en: "/save", id: "/simpan", rest: "<n> [path]" },
    { key: "burn", en: "/burn", id: "/bakar" },
    { key: "help", en: "/help", id: "/bantuan" },
];

export type HelpKey = keyof (typeof COPY)["en"]["help"]["items"];
export type HelpGroup = keyof (typeof COPY)["en"]["help"]["groups"];
interface Entry {
    key: HelpKey;
    /** What the screen says, word for word. */
    says?: string;
    /** Each is copied on its own. The label is a program's name, the same in both languages. */
    type?: [label: string, command: string][];
}

const FOLDER = "$env:LOCALAPPDATA\\Programs\\SafeComms";
const HASH: [string, string] = ["PowerShell", "Get-FileHash .\\safecomms.exe -Algorithm SHA256"];
/** The install lines, for a fix that is to run them again. */
const AGAIN: [string, string][] = [
    ["PowerShell", INSTALL.powershell],
    ["cmd", INSTALL.cmd],
    ["macOS / Linux", INSTALL.unix],
];

export const HELP: Record<HelpGroup, Entry[]> = {
    install: [
        { key: "irm", says: "irm : The term 'irm' is not recognized", type: [["cmd", INSTALL.cmd]] },
        { key: "curl", type: [["PowerShell", "curl.exe --version"]] },
        { key: "scripts", says: "running scripts is disabled on this system" },
        {
            key: "tls",
            says: "Could not create SSL/TLS secure channel",
            type: [
                [
                    "PowerShell",
                    `[Net.ServicePointManager]::SecurityProtocol = 'Tls12'\n${INSTALL.powershell}`,
                ],
            ],
        },
        {
            key: "path",
            says: "'safecomms' is not recognized",
            type: [
                ["cmd", '"%LOCALAPPDATA%\\Programs\\SafeComms\\safecomms.exe"'],
                ["PowerShell", `& "${FOLDER}\\safecomms.exe"`],
            ],
        },
        { key: "smartscreen", says: "Windows protected your PC", type: [HASH] },
        { key: "antivirus", type: [HASH] },
    ],
    screen: [
        {
            key: "squares",
            type: [
                ["Windows Terminal", "wt"],
                ["cmd", "chcp 65001"],
                ["SafeComms", "safecomms --ascii"],
            ],
        },
        { key: "paste" },
        { key: "preview", type: [["SafeComms", "safecomms --no-preview"]] },
    ],
    language: [
        {
            key: "changeLanguage",
            type: [
                ["SafeComms", "safecomms --lang id"],
                ["cmd", "set SAFECOMMS_LANG=id"],
                ["PowerShell", "$env:SAFECOMMS_LANG='id'"],
                ["macOS / Linux", "export SAFECOMMS_LANG=id"],
            ],
        },
    ],
    connect: [
        { key: "nobody", says: "the other side did not come in time" },
        { key: "words", says: "wrong words or tampering" },
        { key: "oldWords", type: [["SafeComms", "safecomms version"]] },
        { key: "mixedWords" },
        {
            key: "direct",
            says: "no direct path to the other side",
            type: [["SafeComms", "safecomms doctor"]],
        },
        { key: "firewall" },
        {
            key: "proxy",
            type: [
                ["cmd", "set HTTPS_PROXY=http://proxy:port"],
                ["PowerShell", "$env:HTTPS_PROXY='http://proxy:port'"],
            ],
        },
    ],
    files: [
        { key: "slow", type: [["SafeComms", "safecomms version"]] },
        { key: "arriving", says: "<name> is still arriving, wait for READY" },
    ],
    updates: [
        { key: "oldVersion", type: AGAIN },
        { key: "updateFailed", says: "update to X.Y.Z failed", type: AGAIN },
        {
            key: "updateOff",
            type: [
                ["SafeComms", "safecomms --no-update"],
                ["cmd", "set SAFECOMMS_NO_UPDATE=1"],
                ["PowerShell", "$env:SAFECOMMS_NO_UPDATE='1'"],
                ["macOS / Linux", "export SAFECOMMS_NO_UPDATE=1"],
            ],
        },
        { key: "oldFile" },
    ],
    remove: [
        {
            key: "windowsRemove",
            type: [
                ["PowerShell", `Remove-Item -Recurse "${FOLDER}"`],
                [
                    "PowerShell",
                    `[Environment]::SetEnvironmentVariable('Path', (([Environment]::GetEnvironmentVariable('Path','User') -split ';' | Where-Object { $_ -and $_ -ne "${FOLDER}" }) -join ';'), 'User')`,
                ],
            ],
        },
    ],
    mac: [
        {
            key: "macPath",
            says: "zsh: command not found: safecomms",
            type: [["macOS", `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc`]],
        },
        {
            key: "macVerify",
            says: "cannot be opened because the developer cannot be verified",
            type: [
                [
                    "macOS",
                    "xattr -d com.apple.quarantine ./safecomms-darwin-arm64\nchmod +x ./safecomms-darwin-arm64",
                ],
            ],
        },
        { key: "macRemove", type: [["macOS", "rm ~/.local/bin/safecomms"]] },
    ],
    linux: [
        {
            key: "linuxPath",
            says: "safecomms: command not found",
            type: [["Linux", `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc`]],
        },
        { key: "linuxRemove", type: [["Linux", "rm ~/.local/bin/safecomms"]] },
    ],
};
