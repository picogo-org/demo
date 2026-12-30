#!/bin/sh
set -eu
cd "$(dirname "$0")"

for demo in addpkg cancatcatch grpkg logo primepkg starpkg tigerpkg tttpkg; do
    rm -f -- "$demo.pce" "$demo/main.bin" "$demo/main.bin.publish.lock"
    rm -rf -- "$demo"/.picogo-build-*
done
