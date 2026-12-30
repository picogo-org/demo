@echo off
setlocal
pushd "%~dp0" || exit /b 1

set "status=0"
if exist press_start_2p.chr del /q press_start_2p.chr
if exist press_start_2p.chr set "status=1"
for %%D in (addpkg cancatcatch grpkg logo primepkg starpkg tigerpkg tttpkg) do (
    for %%F in ("%%D.nes" "%%D\main.bin" "%%D\main.bin.publish.lock") do (
        if exist %%F del /q %%F
        if exist %%F set "status=1"
    )
    for /d %%T in ("%%D\.picogo-build-*") do (
        rmdir /s /q "%%~T"
        if exist "%%~T" set "status=1"
    )
)
popd
exit /b %status%
