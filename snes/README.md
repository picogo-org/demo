# SNES Demos

SNES demo programs for the picogo multi-architecture MCU toolchain. These demos progressively showcase SNES PPU programming using both hand-written 65816 assembly and picogo's Go subset.

## Build and clean

Make sure `picogo` is on `PATH`. Run the scripts from `snes`.

| Platform | Build | Clean |
|---|---|---|
| Linux / macOS | `./build.sh` | `./clean.sh` |
| Windows Command Prompt | `build.bat` | `clean.bat` |

The build runs `picogo tidy` to fetch the pinned [GitHub SNES package](https://github.com/picogo-org/package/tree/979a650057299c8309f3146820e1c1393e78dde7/snes) into the ignored `picogo_pkg/` directory. Package sync needs Git and network access. The package supplies the embedded CHR font and SPC700 driver.

The logo demo needs a Picogo build with multi-line `//picogo:string` support.
To build the CLI from this checkout, run `go build -o picogo ./cmd/picogo`
from the repository root (use `-o picogo.exe` on Windows), then put that
binary on `PATH` ahead of older installations.

The build creates eight `.sfc` files in this directory for `addpkg`,
`cancatcatch`, `grpkg`, `logo`, `primepkg`, `starpkg`, `tigerpkg`, and `tttpkg`.

The clean script removes those outputs, intermediate binaries, publish lock
files, and temporary build directories.

## Demos

| Target | Output | Language | Description |
|--------|--------|----------|-------------|
| `tigerpkg` | `tigerpkg.sfc` | Go + SPC700 ASM | Repeats Two Tigers with `toy.PlayDemo()` |
| `starpkg` | `starpkg.sfc` | Go + SPC700 ASM | Repeats Twinkle, Twinkle, Little Star with `toy.Play(melody)` |
| `grpkg` | `grpkg.sfc` | Go | Animated color bars, Mode 1 with 4bpp BG1 |
| `logo` | `logo.sfc` | Go | PICOGO logo on the 32×24 GR grid |
| `primepkg` | `primepkg.sfc` | Go | Prime counter |
| `addpkg` | `addpkg.sfc` | Go | Addition quiz |
| `tttpkg` | `tttpkg.sfc` | Go | Tic-tac-toe |
| `cancatcatch` | `cancatcatch.sfc` | Go | Can Cat Catch? game |

## Test in an emulator

With MAME, run this command from the repository root. [MAME documentation](https://docs.mamedev.org/usingmame/usingmame.html)

```sh
mame snes -cart grpkg.sfc
```

In Mesen 2, open a generated `.sfc` ROM, such as `grpkg.sfc`. [Mesen](https://www.mesen.ca/)

You can also open the ROMs in bsnes or Snes9x.

## Tools

### Font CHR

The GitHub SNES toy package supplies the embedded Press Start 2P font (SIL OFL 1.1).

## picogo Directives

| Directive | Purpose |
|-----------|---------|
| `//picogo:sfr 0xADDR` | Map Go variable to SNES hardware register address |
| `//picogo:readonly` | Store string/byte data in ROM |
| `//picogo:bank 0x40` | Place data in a specific SNES HiROM bank |
| `//picogo:embed "file"` | Embed binary file into the ROM |
| `//picogo:fast` | Place function variables in Direct Page for performance |

## Mode 1 graphics demo

The demo draws animated diagonal color bars in a centered 32×24 tile grid. The toy graphics backend uses Mode 1 with a 4bpp BG1, generates solid tiles $F0–$FF at initialization, and uses a shared 16-color palette.

To build only `grpkg`, run these commands from this directory.

```sh
picogo tidy
picogo packer snes -o grpkg.sfc grpkg/main.go
```

To run the automated graphics checks using the repository's CPU simulator:

```sh
go test ./render/asm/6502 -run '^TestConsoleTileAssemblyGraphics$/^snes$'
```

The local `toy` package now references `raw` directly and owns the text,
graphics, input, and sound implementations itself. See
[package details](https://github.com/picogo-org/package/tree/979a650057299c8309f3146820e1c1393e78dde7/snes)
for the package layout and assets.

## Addition game

In `addpkg`, use the D-pad to select and change a digit, and press A
to submit. After a correct answer, press a button for the next problem.
