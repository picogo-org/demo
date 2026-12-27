# picogo Demos

Demo programs for the picogo Go-subset toolchain, covering four platforms.
Each platform directory contains the same seven demos — `tigerpkg`,
`starpkg`, `grpkg`, `primepkg`, `addpkg`, `tttpkg`, and `cancatcatch` —
built with `picogo packer` and tested in an emulator.

| Platform | Directory | Output | README |
|----------|-----------|--------|--------|
| Apple IIe | [`apple2e/`](apple2e/) | `.po` disk images | [apple2e/README.md](apple2e/README.md) |
| NES | [`nes/`](nes/) | `.nes` ROMs | [nes/README.md](nes/README.md) |
| PC Engine / TurboGrafx-16 | [`pce/`](pce/) | `.pce` ROMs | [pce/README.md](pce/README.md) |
| SNES | [`snes/`](snes/) | `.sfc` ROMs | [snes/README.md](snes/README.md) |

## Build

Each platform has `build.sh`/`build.bat` and `clean.sh`/`clean.bat` scripts.
Make sure `picogo` is on `PATH`, then run the script from the platform
directory. See the linked README in each directory for emulator commands
and per-demo details.
