@echo off
setlocal
pushd "%~dp0" || exit /b 1

where /q $PATH:picogo
if errorlevel 1 (
    echo error: picogo not found on PATH. Install picogo from https://picogo.org and add it to PATH. 1>&2
    goto fail
)

picogo tidy
if errorlevel 1 goto fail
for %%D in (addpkg cancatcatch grpkg logo primepkg starpkg tigerpkg tttpkg) do (
    if exist "%%D.pce" del /q "%%D.pce"
    if exist "%%D.pce" goto fail
    picogo packer pce -o "%%D.pce" "%%D\main.go"
    if errorlevel 1 goto fail
)
popd
exit /b 0

:fail
popd
exit /b 1
