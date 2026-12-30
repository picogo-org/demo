#!/bin/sh
set -eu
cd "$(dirname "$0")"

if ! command -v picogo >/dev/null 2>&1; then
    echo "error: picogo not found on PATH. Install picogo from https://picogo.org and add it to PATH." >&2
    exit 1
fi

picogo tidy
picogo yaml2chr -o press_start_2p.chr press_start_2p.yaml
for demo in addpkg cancatcatch grpkg logo primepkg starpkg tigerpkg tttpkg; do
    rm -f -- "$demo.nes"
    set --
    case "$demo" in
        primepkg|starpkg|tigerpkg) set -- --chr press_start_2p.chr ;;
    esac
    picogo packer nes "$@" -o "$demo.nes" "$demo/main.go"
done
