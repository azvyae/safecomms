// The files of a release, and how SafeComms is installed. The words around them are in copy.ts.

export const ORIGIN = "https://safecomms.azvya.dev";
export const REPO = "https://github.com/azvyae/safecomms";
export const LATEST = `${REPO}/releases/latest/download/`;
export const FILES = [
    "safecomms-windows-amd64.exe",
    "safecomms-windows-arm64.exe",
    "safecomms-linux-amd64",
    "safecomms-linux-arm64",
    "safecomms-darwin-amd64",
    "safecomms-darwin-arm64",
    "checksums.txt",
];

export const INSTALL = {
    powershell: `irm ${ORIGIN}/install.ps1 | iex`,
    cmd: `curl.exe -fsSLo "%TEMP%\\safecomms-install.ps1" ${ORIGIN}/install.ps1 && powershell -NoProfile -ExecutionPolicy Bypass -File "%TEMP%\\safecomms-install.ps1"`,
    unix: `curl -fsSL ${ORIGIN}/install.sh | sh`,
};
export type System = keyof typeof INSTALL;
export const SYSTEMS = Object.keys(INSTALL) as System[];
export const RUN_ONCE = [
    `curl.exe -fsSLo safecomms.exe ${ORIGIN}/dl/safecomms-windows-amd64.exe`,
    ".\\safecomms.exe",
];
