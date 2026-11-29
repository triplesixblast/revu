#!/bin/sh
set -eu

fail() {
    printf 'revu: %s\n' "$*" >&2
    exit 1
}

bootstrap_go() (
    version=go1.27.4
    # SHA-256 checksums from https://go.dev/dl/ for this release.
    system="$(uname -s)/$(uname -m)"
    case "$system" in
        Linux/x86_64)
            platform=linux-amd64
            checksum=7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840
            ;;
        Linux/aarch64|Linux/arm64)
            platform=linux-arm64
            checksum=3392582988a273a87ab5043ee1b2c9c17a2c3c00580bf9326c47a2e0aaaeac92
            ;;
        Darwin/x86_64)
            platform=darwin-amd64
            checksum=2b799377704ef12db39bd254995d5c348c9cc8d86562ca817724390e56c38f43
            ;;
        Darwin/arm64)
            platform=darwin-arm64
            checksum=91a44a2b8a716600ad94a4f143e156116620db8828086a6e3602291be9bd0bb4
            ;;
        *) fail "Automatic Go installation is unavailable on $system. Install a version that satisfies go.mod and retry." ;;
    esac

    cache_dir="${XDG_CACHE_HOME:-${HOME:?Set HOME or XDG_CACHE_HOME}/.cache}/revu/toolchains/$version.$platform"
    mkdir -p -- "$cache_dir"
    cache_dir=$(CDPATH='' cd -- "$cache_dir" && pwd -P)
    go_path="$cache_dir/go/bin/go"
    if [ ! -x "$go_path" ]; then
        command -v curl >/dev/null 2>&1 || fail 'curl is required to download Go.'
        command -v tar >/dev/null 2>&1 || fail 'tar is required to extract Go.'
        if command -v sha256sum >/dev/null 2>&1; then
            set -- sha256sum
        elif command -v shasum >/dev/null 2>&1; then
            set -- shasum -a 256
        else
            fail 'sha256sum or shasum is required to verify Go.'
        fi

        stage=$(mktemp -d "$cache_dir/.download.XXXXXXXX")
        trap 'rm -rf -- "$stage"' 0
        trap 'exit 1' HUP INT TERM

        archive="$stage/$version.$platform.tar.gz"
        printf 'Downloading %s for %s...\n' "$version" "$platform" >&2
        curl --disable --fail --silent --show-error --location --retry 2 --connect-timeout 15 \
            --proto '=https' --proto-redir '=https' --output "$archive" "https://go.dev/dl/${archive##*/}"

        actual=$("$@" < "$archive")
        [ "${actual%% *}" = "$checksum" ] || fail 'Go archive checksum mismatch.'
        tar -xzf "$archive" -C "$stage"
        [ -x "$stage/go/bin/go" ] || fail 'The Go archive is missing its compiler.'
        if ! mv -f -- "$stage/go" "$cache_dir/" 2>/dev/null && [ ! -x "$go_path" ]; then
            fail "Could not install Go in $cache_dir."
        fi
    fi
    printf '%s\n' "$go_path"
)

source_dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd -P)
go_cmd=go
if ! command -v go >/dev/null 2>&1 || ! GOTOOLCHAIN=local go -C "$source_dir" list -m >/dev/null 2>&1; then
    go_cmd=$(bootstrap_go)
    unset GOROOT
fi

install_dir="${REVU_INSTALL_DIR:-${HOME:?Set HOME or REVU_INSTALL_DIR}/.local/bin}"
mkdir -p -- "$install_dir"
install_dir=$(CDPATH='' cd -- "$install_dir" && pwd -P)

GOTOOLCHAIN=local GOBIN="$install_dir" "$go_cmd" -C "$source_dir" install .

printf 'Installed revu to %s/revu\n' "$install_dir"
if [ "$(command -v revu || true)" != "$install_dir/revu" ]; then
    printf 'Put %s first in PATH to run this installation as revu.\n' "$install_dir"
fi
