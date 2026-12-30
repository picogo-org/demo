# PC Engine / TurboGrafx-16 Demos

PC Engine / TurboGrafx-16 demo programs for the picogo toolchain.

## Build and clean

Make sure `picogo` is on `PATH`. Run the scripts from `demo/pce`.

| Platform | Build | Clean |
|---|---|---|
| Linux / macOS | `./build.sh` | `./clean.sh` |
| Windows Command Prompt | `build.bat` | `clean.bat` |

The build runs `picogo tidy` to fetch the pinned [GitHub PCE package](https://github.com/picogo-org/package/tree/979a650057299c8309f3146820e1c1393e78dde7/pce) into the ignored `picogo_pkg/` directory. Package sync needs Git and network access. The GitHub toy package supplies the embedded CHR font.

The logo demo needs a Picogo build with multi-line `//picogo:string` support.
To build the CLI from this checkout, run `go build -o picogo ./cmd/picogo`
from the repository root (use `-o picogo.exe` on Windows), then put that
binary on `PATH` ahead of older installations.

The build creates eight `.pce` files in this directory for `addpkg`,
`cancatcatch`, `grpkg`, `logo`, `primepkg`, `starpkg`, `tigerpkg`, and `tttpkg`.

The clean script removes those outputs, intermediate binaries, publish lock
files, and temporary build directories.

## Demos

| Target | Output | Language | Description |
|--------|--------|----------|-------------|
| `grpkg` | `grpkg.pce` | Go | Native 4bpp tiles $F0–$FF, 32×24 animated color bars, shared 16-color palette |
| `logo` | `logo.pce` | Go | PICOGO logo on the 32×24 GR grid |
| `tigerpkg` | `tigerpkg.pce` | Go | Repeats Two Tigers with `toy.PlayDemo()` |
| `starpkg` | `starpkg.pce` | Go | Repeats Twinkle, Twinkle, Little Star with `toy.Play(melody)` |
| `primepkg` | `primepkg.pce` | Go | Prime counter |
| `addpkg` | `addpkg.pce` | Go | Addition quiz |
| `tttpkg` | `tttpkg.pce` | Go | Tic-tac-toe |
| `cancatcatch` | `cancatcatch.pce` | Go | Can Cat Catch? game |

`tigerpkg` uses a 32-step square wave on PSG channel 0, disables the other
channels, and controls note durations by polling the hardware timer; all IRQ
sources are masked and playback blocks the main program. Each duration unit
is approximately 0.1252 seconds, note 0 is a rest, and `(0, 0)` restarts from
the beginning. Notes outside the PSG pitch range are rendered as rests.
Playback uses the PSG and the hardware timer.

## Test in an emulator

With MAME, run this command from the repository root. [MAME documentation](https://docs.mamedev.org/usingmame/usingmame.html)

```sh
mame pce -cart grpkg.pce
```

In Mesen 2, open a generated `.pce` ROM, such as `grpkg.pce`. [Mesen](https://www.mesen.ca/)

You can also open the ROMs in Mednafen.

## Tile graphics demo

`grpkg/main.go` uses the GitHub toy package’s embedded CHR font. It
contains 256 native PCE 4bpp tiles (8192 bytes), preserving the ASCII font
and filling tiles $F0..$FF with color `tile & $0F`. Each tile stores
interleaved planes 0/1 followed by interleaved planes 2/3 (32 bytes).

The demo animates diagonal color bars in a centered 32×24 logical tile grid on a 256×224 display. The 32×32 BAT uses palette 0. Asset tile n is loaded at VRAM word `$1000+n*16`, so its BAT tile code is `$0100+n`.

The shared VCE palette uses these 3-bit channel values:

```text
B = (i & 1) << 2
G = ((i >> 1) & 1) << 2
R = ((i >> 2) & 3) << 1
VCE word (GGGRRRBBB) = (G << 6) | (R << 3) | B
```

Color 0 is black. The chip loader copies all four bitplanes in a
continuous transfer; the existing text API still uses monochrome pens 0/1.
See the [VDC implementation](https://github.com/mamedev/mame/blob/master/src/devices/video/huc6270.cpp)
and [VCE implementation](https://github.com/mamedev/mame/blob/master/src/devices/video/huc6260.cpp).

To build only `grpkg`, run these commands from this directory.

```sh
picogo tidy
picogo packer pce -o grpkg.pce grpkg/main.go
```

To run the automated graphics checks using the repository's CPU simulator:

```sh
go test ./render/asm/6502 -run '^TestConsoleTileAssemblyGraphics$/^pce$'
```

The GitHub toy package owns text, graphics, input, sound, and assembly directly over raw.
The keyboard demo uses toy.SetCursor with toy.PutChar, without chip/pro state.
See [package details](https://github.com/picogo-org/package/tree/979a650057299c8309f3146820e1c1393e78dde7/pce).

## Addition game

Use controller 1 in `addpkg`. Up/down change the selected digit,
left/right select the tens or ones digit, and I submits the answer.
After a correct answer, press a button for the next problem.
