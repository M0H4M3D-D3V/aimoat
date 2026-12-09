#!/bin/sh
# AIMoat launcher for Linux, macOS and WSL.
# Downloads the generator for this computer from the latest release, checks its
# SHA-256 checksum, runs it in the current folder, and removes the download.
#
#   curl -fsSL https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.sh | sh -s -- --offline
set -eu

REPO="${AIMOAT_REPO:-M0H4M3D-D3V/aimoat}"
BASE="${AIMOAT_BASE:-https://github.com/$REPO/releases/latest/download}"

die() {
	printf 'AIMoat: %s\n' "$1" >&2
	exit 1
}

case "$(uname -s)" in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) die "unsupported system $(uname -s); on Windows use run.ps1 in PowerShell" ;;
esac
case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) die "unsupported CPU $(uname -m)" ;;
esac
name="aimoat_${os}_${arch}"

fetch() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$1" -o "$2"
	elif command -v wget >/dev/null 2>&1; then
		wget -q "$1" -O "$2"
	else
		die "needs curl or wget"
	fi
}

tmp=$(mktemp -d 2>/dev/null || mktemp -d -t aimoat)
trap 'rm -rf "$tmp"' EXIT INT TERM

fetch "$BASE/$name" "$tmp/aimoat" || die "download failed: $BASE/$name"
fetch "$BASE/SHA256SUMS" "$tmp/SHA256SUMS" || die "download failed: $BASE/SHA256SUMS"

expected=$(grep " \*\{0,1\}$name\$" "$tmp/SHA256SUMS" | cut -d' ' -f1)
[ -n "$expected" ] || die "no checksum listed for $name"
if command -v sha256sum >/dev/null 2>&1; then
	actual=$(sha256sum "$tmp/aimoat" | cut -d' ' -f1)
else
	actual=$(shasum -a 256 "$tmp/aimoat" | cut -d' ' -f1)
fi
[ "$expected" = "$actual" ] || die "checksum mismatch for $name: refusing to run it"

chmod +x "$tmp/aimoat"
# The script itself arrives on stdin under "curl | sh", so give the questions the terminal.
if (: </dev/tty) 2>/dev/null; then
	"$tmp/aimoat" "$@" </dev/tty
else
	"$tmp/aimoat" "$@"
fi
