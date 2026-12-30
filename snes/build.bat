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
    if exist "%%D.sfc" del /q "%%D.sfc"
    if exist "%%D.sfc" goto fail
    call :pack %%D
    if errorlevel 1 goto fail
)
popd
exit /b 0

:fail
popd
exit /b 1

:pack
if "%~1"=="cancatcatch" (
    picogo packer snes --title "Can Cat Catch?" -o "%~1.sfc" "%~1\main.go"
    exit /b
)
picogo packer snes -o "%~1.sfc" "%~1\main.go"
exit /b
