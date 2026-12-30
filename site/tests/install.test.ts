import { afterAll, beforeAll, expect, test } from "bun:test";
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

// Runs install.sh for real against a curl that hands out files from a folder.
const work = mkdtempSync(join(tmpdir(), "safecomms-test-"));
const script = join(import.meta.dir, "../src/install.sh");
const PROGRAM = "#!/bin/sh\necho hello\n";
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
        expect(String(Bun.spawnSync([target]).stdout)).toBe("hello\n");
    }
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
