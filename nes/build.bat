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
picogo yaml2chr -o press_start_2p.chr press_start_2p.yaml
if errorlevel 1 goto fail
for %%D in (addpkg cancatcatch grpkg logo primepkg starpkg tigerpkg tttpkg) do (
    if exist "%%D.nes" del /q "%%D.nes"
    if exist "%%D.nes" goto fail
    call :pack %%D
    if errorlevel 1 goto fail
)
popd
exit /b 0

:fail
popd
exit /b 1

:pack
for %%D in (primepkg starpkg tigerpkg) do (
    if "%~1"=="%%D" (
        picogo packer nes --chr press_start_2p.chr -o "%~1.nes" "%~1\main.go"
        exit /b
    )
)
picogo packer nes -o "%~1.nes" "%~1\main.go"
exit /b
