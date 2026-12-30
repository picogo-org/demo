#!/bin/sh
set -eu
cd "$(dirname "$0")"

rm -f -- press_start_2p.chr

for demo in addpkg cancatcatch grpkg logo primepkg starpkg tigerpkg tttpkg; do
    rm -f -- "$demo.nes" "$demo/main.bin" "$demo/main.bin.publish.lock"
    rm -rf -- "$demo"/.picogo-build-*
done
