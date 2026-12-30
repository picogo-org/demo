@echo off
setlocal
pushd "%~dp0" || exit /b 1

set "status=0"
for %%D in (addpkg cancatcatch grpkg logo primepkg starpkg tigerpkg tttpkg) do (
    for %%F in ("%%D.pce" "%%D\main.bin" "%%D\main.bin.publish.lock") do (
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
