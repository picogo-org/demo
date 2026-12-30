#!/bin/sh
set -eu
cd "$(dirname "$0")"

if ! command -v picogo >/dev/null 2>&1; then
    echo "error: picogo not found on PATH. Install picogo from https://picogo.org and add it to PATH." >&2
    exit 1
fi

picogo tidy
for demo in addpkg cancatcatch grpkg logo primepkg starpkg tigerpkg tttpkg; do
    rm -f -- "$demo.sfc"
    set --
    case "$demo" in
        cancatcatch) set -- --title "Can Cat Catch?" ;;
    esac
    picogo packer snes "$@" -o "$demo.sfc" "$demo/main.go"
done
