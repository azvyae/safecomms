import { afterAll, beforeAll, expect, test } from "bun:test";
import {
    chmodSync,
    closeSync,
    existsSync,
    mkdirSync,
    mkdtempSync,
    openSync,
    readdirSync,
    readFileSync,
    rmSync,
    writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

// Runs install.sh for real against a curl that hands out files from a folder.
const work = mkdtempSync(join(tmpdir(), "safecomms-test-"));
const script = join(import.meta.dir, "../src/install.sh");
const PROGRAM = "#!/bin/sh\necho safecomms 0.2.0\n";
const sum = new Bun.CryptoHasher("sha256").update(PROGRAM).digest("hex");

beforeAll(() => {
    mkdirSync(join(work, "bin"));
    const tool = (name: string, body: string) => {
        writeFileSync(join(work, "bin", name), `#!/bin/sh\n${body}\n`);
        chmodSync(join(work, "bin", name), 0o755);
    };
    tool("curl", `[ "$1 $2" = "-fsSL -o" ] && cp "${work}/$(basename "$4")" "$3"`);
    tool("uname", '[ "$1" = -s ] && echo "$TEST_SYSTEM" || echo "$TEST_PROCESSOR"');
});
afterAll(() => rmSync(work, { recursive: true }));

const run = (system: string, processor: string, checksums: string, folder: string) => {
    const name = `safecomms-${system === "Darwin" ? "darwin" : "linux"}-${processor === "x86_64" ? "amd64" : "arm64"}`;
    writeFileSync(join(work, name), PROGRAM);
    writeFileSync(join(work, "checksums.txt"), checksums.replace("NAME", name));
    const env = {
        HOME: work,
        PATH: `${work}/bin:${process.env.PATH}`,
        SAFECOMMS_DIR: join(work, folder),
        TEST_PROCESSOR: processor,
        TEST_SYSTEM: system,
    };
    const { exitCode, stderr, stdout } = Bun.spawnSync(["sh", script], { env });
    return { exitCode, said: String(stdout) + String(stderr), target: join(work, folder, "safecomms") };
};

test("installs the checked program for each system and says how to start it", () => {
    for (const [system, processor] of [
        ["Linux", "x86_64"],
        ["Linux", "aarch64"],
        ["Darwin", "arm64"],
        ["Darwin", "x86_64"],
    ]) {
        const { exitCode, said, target } = run(
            system,
            processor,
            `${"0".repeat(64)}  other\n${sum}  NAME\n`,
            `${system}-${processor}`,
        );
        expect(said).toContain("not on your PATH yet");
        expect(exitCode).toBe(0);
        expect(readFileSync(target, "utf8")).toBe(PROGRAM);
        expect(String(Bun.spawnSync([target]).stdout)).toBe("safecomms 0.2.0\n");
    }
});

test("replaces an existing program, says which version, and leaves nothing else in the folder", () => {
    for (const [index, [old, said]] of [
        ["#!/bin/sh\necho safecomms 0.1.0\n", "Replaced 0.1.0 with 0.2.0"],
        ["#!/bin/sh\nexit 1\n", "Replaced the old version with 0.2.0"],
    ].entries()) {
        const folder = `existing-${index}`;
        const target = join(work, folder, "safecomms");
        mkdirSync(join(work, folder));
        writeFileSync(target, old);
        chmodSync(target, 0o755);
        // A running program holds its file open; it must keep the old one.
        const running = openSync(target, "r");
        const result = run("Linux", "x86_64", `${sum}  NAME\n`, folder);
        expect(result.said).toContain(said);
        expect(result.exitCode).toBe(0);
        expect(readFileSync(target, "utf8")).toBe(PROGRAM);
        expect(readFileSync(running, "utf8")).toBe(old);
        closeSync(running);
        expect(readdirSync(join(work, folder))).toEqual(["safecomms"]);
    }
    expect(run("Linux", "x86_64", `${sum}  NAME\n`, "first").said).not.toContain("Replaced");
});

test("a failed check keeps the program that was there", () => {
    const target = join(work, "kept", "safecomms");
    mkdirSync(join(work, "kept"));
    writeFileSync(target, "old");
    expect(run("Linux", "x86_64", `${"0".repeat(64)}  NAME\n`, "kept").exitCode).toBe(1);
    expect(readFileSync(target, "utf8")).toBe("old");
    expect(readdirSync(join(work, "kept"))).toEqual(["safecomms"]);
});

// PowerShell itself runs only in the install-check workflow, so here only the order of the steps is checked.
test("install.ps1 renames an existing program after the checksum and before the new one moves in", () => {
    const ps1 = readFileSync(join(import.meta.dir, "../src/install.ps1"), "utf8");
    const steps = [
        "if ($actual -ne $expected) { throw",
        "if (Test-Path -LiteralPath $target)",
        "Remove-Item -Force -LiteralPath $old",
        "Rename-Item -LiteralPath $target -NewName 'safecomms.exe.old'",
        "Close every SafeComms window",
        "Move-Item -Force -LiteralPath $exe -Destination $target",
    ].map((step) => ps1.indexOf(step));
    expect(steps).not.toContain(-1);
    expect(steps).toEqual(steps.toSorted((a, b) => a - b));
    expect(ps1.lastIndexOf("Remove-Item -Force -LiteralPath $old")).toBeGreaterThan(steps[5]);
});

test("installs nothing when the checksum is wrong, missing, or there is no build", () => {
    for (const [system, checksums, reason] of [
        ["Linux", `${"0".repeat(64)}  NAME\n`, "does not match"],
        ["Linux", `${sum}  other\n`, "does not list"],
        ["FreeBSD", `${sum}  NAME\n`, "no build"],
    ]) {
        const { exitCode, said, target } = run(system, "x86_64", checksums, "nothing");
        expect(exitCode).toBe(1);
        expect(said).toContain(reason);
        expect(existsSync(target)).toBe(false);
    }
});
