# NES Demo - picogo

picogo Go-subset NES demo collection, with package-based text and music examples.

## Directory layout

| Directory | Purpose |
|------|------|
| `tigerpkg/` | Repeats Two Tigers with `toy.PlayDemo()` |
| `starpkg/` | Repeats Twinkle, Twinkle, Little Star with `toy.Play(melody)` |
| `grpkg/` | Animated color bars using solid background tiles |
| `logo/` | PICOGO logo on the 32×24 GR grid |
| `addpkg/` | Addition quiz via the toy stack |
| `tttpkg/` | Tic-tac-toe via the toy stack |
| `primepkg/` | Prime counter via the toy stack |
| `cancatcatch/` | Can Cat Catch? game |

The NES toy package uses APU pulse channel 1 only, disabling the other
channels, NMI, and APU IRQ, and polls the PPU vblank while playing; the main
program blocks during playback. The score format is `(note, duration)`,
`(0, 0)` restarts from the beginning, and note 0 is a rest. Each duration unit
alternately waits 7/8 NTSC frames, about 0.125 s; pitches outside the pulse
timer range are rendered as rests.

## Examples and outputs

| Source | Output | Purpose |
|---|---|---|
| `tigerpkg/main.go` | `tigerpkg.nes` | Play Two Tigers via `toy.PlayDemo()` |
| `starpkg/main.go` | `starpkg.nes` | Play Twinkle, Twinkle, Little Star via `toy.Play(melody)` |
| `grpkg/main.go` | `grpkg.nes` | Animated color bars using solid background tiles |
| `logo/main.go` | `logo.nes` | PICOGO logo on the 32×24 GR grid |
| `addpkg/main.go` | `addpkg.nes` | Addition quiz |
| `tttpkg/main.go` | `tttpkg.nes` | Tic-tac-toe |
| `primepkg/main.go` | `primepkg.nes` | Prime counter (54 primes in [2..254], shows `PRIMES: 54`) |
| `cancatcatch/main.go` | `cancatcatch.nes` | Can Cat Catch? game |

## Toolchain

### CHR generation flow

```
PNG font sheet → YAML manifest → picogo yaml2chr → CHR ROM (.chr)
```

### Compile flow

```
.go / .asm → picogo build → .asm → picogo packer nes → .nes ROM
```

## Build and clean

Make sure `picogo` is on `PATH`. Run the scripts from `demo/nes`.

| Platform | Build | Clean |
|---|---|---|
| Linux / macOS | `./build.sh` | `./clean.sh` |
| Windows Command Prompt | `build.bat` | `clean.bat` |

The build runs `picogo tidy` to fetch the pinned [GitHub NES package](https://github.com/picogo-org/package/tree/979a650057299c8309f3146820e1c1393e78dde7/nes) into the ignored `picogo_pkg/` directory. Package sync needs Git and network access.

The logo demo needs a Picogo build with multi-line `//picogo:string` support.
To build the CLI from this checkout, run `go build -o picogo ./cmd/picogo`
from the repository root (use `-o picogo.exe` on Windows), then put that
binary on `PATH` ahead of older installations.

The build creates eight `.nes` files in this directory for `addpkg`,
`cancatcatch`, `grpkg`, `logo`, `primepkg`, `starpkg`, `tigerpkg`, and `tttpkg`. It also
regenerates `press_start_2p.chr`.

The clean script removes the ROMs, the generated CHR, intermediate binaries,
publish lock files, and temporary build directories.

The `logo` demo uses the NES `toy` graphics palette, which maps the 16
input pen numbers to four visible colors.

## Test in an emulator

With MAME, run this command from the repository root. [MAME documentation](https://docs.mamedev.org/usingmame/usingmame.html)

```sh
mame nes -cart grpkg.nes
```

In Mesen 2, open a generated `.nes` ROM, such as `grpkg.nes`. [Mesen](https://www.mesen.ca/)

You can also open the ROMs in FCEUX.

## Font license

The canonical font source is embedded in picogo
(relative to this directory; SIL Open Font License v1.1, see
`OFL.txt`).

To regenerate the font CHR separately, run this command from this directory.

```sh
picogo yaml2chr -o press_start_2p.chr press_start_2p.yaml
```

## Font-table graphics demo

`grpkg/main.go` selects background pattern table $1000 (PPUCTRL=$10), using
the packer’s reserved solid-color tiles. The demo animates diagonal color
bars across a 32×24 logical tile grid, with three rows of margin above
and below.

Without `--chr`, the packer generates an 8 KiB CHR-ROM: PPU $0000–$0FFF
contains 256 solid tiles with pixel index `tile & 3`; PPU $1000–$1FFF
contains the embedded Press Start 2P font in tiles $00–$EF and solid
tiles $F0–$FF. Explicit `--chr` files still replace the complete CHR bank
unchanged. No additional graphics file is needed.
The build scripts pass `--chr press_start_2p.chr` for `tigerpkg`,
`starpkg`, and `primepkg`. The other four demos use the built-in CHR.

To build only `grpkg`, run these commands from this directory.

```sh
picogo tidy
picogo packer nes -o grpkg.nes grpkg/main.go
```

To run the automated graphics checks using the repository's CPU simulator:

```sh
go test ./render/asm/6502 -run '^TestConsoleTileAssemblyGraphics$/^nes$'
```

The NES `toy` package owns text, graphics, controller, and sound. See the [published package](https://github.com/picogo-org/package/tree/979a650057299c8309f3146820e1c1393e78dde7/nes).

## Addition game

In `addpkg`, use the D-pad to select and change a digit, and press A
to submit. After a correct answer, press a button for the next problem.
