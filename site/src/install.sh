#!/bin/sh
# Installs SafeComms for the current user. No administrator rights needed.
# Source: https://github.com/azvyae/safecomms
set -eu

fail() {
    echo "$1" >&2
    exit 1
}

fetch() {
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL -o "$2" "$1"
    elif command -v wget >/dev/null 2>&1; then
        wget -qO "$2" "$1"
    else
        fail "SafeComms needs curl or wget to download."
    fi
}

sum() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1"
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$1"
    else
        fail "SafeComms needs sha256sum or shasum to check the download."
    fi
}

# The version a program reports, or nothing when it cannot be told.
version_of() {
    said="$(SAFECOMMS_NO_UPDATE=1 "$1" version 2>/dev/null </dev/null)" || return 0
    case "$said" in
        "safecomms "*) echo "${said#safecomms }" ;;
    esac
}

main() {
    case "$(uname -s)" in
        Linux) system=linux ;;
        Darwin) system=darwin ;;
        *) fail "SafeComms has no build for $(uname -s). On Windows use PowerShell, see https://safecomms.azvya.dev" ;;
    esac
    case "$(uname -m)" in
        x86_64 | amd64) processor=amd64 ;;
        arm64 | aarch64) processor=arm64 ;;
        *) fail "SafeComms has no build for this processor ($(uname -m))." ;;
    esac
    file="safecomms-$system-$processor"
    from="https://github.com/azvyae/safecomms/releases/latest/download"
    folder="${SAFECOMMS_DIR:-$HOME/.local/bin}"

    # Next to the target, so the last step is a rename within one filesystem.
    mkdir -p "$folder"
    work="$(mktemp -d "$folder/.safecomms-XXXXXX")"
    trap 'rm -rf "$work"' EXIT
    trap 'exit 1' HUP INT TERM

    echo "Downloading $file"
    fetch "$from/$file" "$work/$file" || fail "Could not download $from/$file"
    fetch "$from/checksums.txt" "$work/checksums.txt" || fail "Could not download $from/checksums.txt"

    expected="$(awk -v name="$file" '$2 == name || $2 == "*" name { print $1; exit }' "$work/checksums.txt")"
    [ -n "$expected" ] || fail "checksums.txt does not list $file, so nothing was installed."
    actual="$(sum "$work/$file")"
    [ "${actual%% *}" = "$expected" ] || fail "The downloaded file does not match its SHA-256 checksum, so nothing was installed. Run the command again."

    chmod +x "$work/$file"
    existed=""
    before=""
    if [ -e "$folder/safecomms" ]; then
        existed=yes
        before="$(version_of "$folder/safecomms")"
    fi
    # A rename also works while the old program runs: that one keeps its own file until it ends.
    mv -f "$work/$file" "$folder/safecomms"
    after="$(version_of "$folder/safecomms")"

    echo
    if [ -n "$existed" ]; then
        echo "Replaced ${before:-the old version} with ${after:-the new version}"
    fi
    echo "SafeComms is installed in $folder/safecomms"
    case ":$PATH:" in
        *":$folder:"*) echo "Start it with:  safecomms" ;;
        *)
            echo "$folder is not on your PATH yet. Start it with:  $folder/safecomms"
            echo "To use the short name, add this line to your shell's startup file and open a new terminal:"
            echo "  export PATH=\"$folder:\$PATH\""
            ;;
    esac
    echo "To remove it:  rm \"$folder/safecomms\""
}

main "$@"
