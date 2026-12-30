# apple2e demo

## Build and clean

Make sure `picogo` is on `PATH`. Run the scripts from `demo/apple2e`.

| Platform | Build | Clean |
|---|---|---|
| Linux / macOS | `./build.sh` | `./clean.sh` |
| Windows Command Prompt | `build.bat` | `clean.bat` |

The build runs `picogo tidy` to fetch the pinned [GitHub Apple IIe package](https://github.com/picogo-org/package/tree/979a650057299c8309f3146820e1c1393e78dde7/apple2e) into the ignored `picogo_pkg/` directory. Package sync needs Git and network access.

The logo demo needs a Picogo build with multi-line `//picogo:string` support.
To build the CLI from this checkout, run `go build -o picogo ./cmd/picogo`
from the repository root (use `-o picogo.exe` on Windows), then put that
binary on `PATH` ahead of older installations.

The build creates eight `.po` files in this directory for `addpkg`,
`cancatcatch`, `grpkg`, `logo`, `primepkg`, `starpkg`, `tigerpkg`, and `tttpkg`.

The clean script removes those outputs, intermediate binaries, publish lock
files, and temporary build directories.

## Test in an emulator

With MAME, boot a generated disk image from drive 1. Run this command from the
Apple IIe demo directory. [MAME documentation](https://docs.mamedev.org/usingmame/usingmame.html)

```sh
mame apple2e -flop1 grpkg.po
```

On Windows, select an Apple IIe model in AppleWin, insert a generated `.po`
image into drive 1, and boot the machine. [AppleWin](https://github.com/AppleWin/AppleWin)

## Music demos

`tigerpkg` calls `toy.PlayDemo()` to repeat the built-in Two Tigers melody.
`starpkg` calls `toy.Play(melody)` to repeat Twinkle, Twinkle, Little Star
from its own `//picogo:tinyscore` score.
The playback/restart loop, callable `tone.asm` routine and private zero-page
interface are owned by the GitHub Apple IIe `toy` package. Play never returns: it reads
(note, duration) pairs and restarts at the (0, 0) stop marker. Note zero with
nonzero duration is a silent rest; duration units are approximately 0.125
seconds at 1 MHz.

## Notes

- `primepkg` counts the primes through 255 and displays `PRIMES: 54` using the same Go source as the mp1000 demo.

## PICOGO logo

`logo` draws a 32×24 logo using `toy.Gr()`, `toy.Color()`, and `toy.Plot()`.
`logo/main.go` embeds the original palette indices from `0` to `F`. Each source row is a `//picogo:string` directive. The compiler joins the rows
into one read-only slice, which the demo reads in screen order. Boot `logo.po` to see the finished image.

## Animated GR color bars

`grpkg` uses `toy.Line` to sweep diagonal stripes across a 32×24 logical grid.
Each cell is two pixels tall, with four black columns on each side.
It advances through palette colors 1–15 and pauses in a counting loop after
each line. Each sweep recolors the previous stripes in place.

To build only `grpkg`, run these commands from this directory.

```sh
picogo tidy
picogo packer apple2 -o grpkg.po grpkg/main.go
```

Package APIs now use the independent `toy -> raw` entry. The chip/pro packages retain separate state. See
[package details](https://github.com/picogo-org/package/tree/979a650057299c8309f3146820e1c1393e78dde7/apple2e).

## Addition game

`addpkg` draws an addition problem in GR with two digits from 0 to 9.
A/D select the tens or ones digit, W/S increase or decrease it, and Z
submits the answer. A wrong answer displays a red X and can be edited.
A correct answer displays a smile and plays a short tune. Press any key
after the tune for the next problem.

To build only `addpkg`, run these commands from this directory.

```sh
picogo tidy
picogo packer apple2 -o addpkg.po addpkg/main.go
```

## Tic-tac-toe

`tttpkg` is a single-player GR game. Use W/S/A/D to move and Z to
place X. The computer plays O after you. It first tries to complete its own
line, then tries to block an immediate X win, and otherwise chooses a random
empty square. A framed mark
shows the winner, and a framed equals sign shows a draw. A player win
plays a short tune. Press Z after the result to start a new round.

To build only `tttpkg`, run these commands from this directory.

```sh
picogo tidy
picogo packer apple2 -o tttpkg.po tttpkg/main.go
```

## Can Cat Catch? (CCC)

Play as the mouse and eat all the cheese while the cat chases you. The
mouse runs counterclockwise and the cat runs clockwise. Press **A** to
queue an inward lane change or **D** to queue an outward one. Lane changes
can only happen at gaps in the walls. An X means the cat caught the mouse,
and a check means the mouse ate all the cheese. Press **Z** or **Return**
to replay.

To build only `cancatcatch`, run these commands from this directory.

```sh
picogo tidy
picogo packer apple2 -o cancatcatch.po cancatcatch/main.go
```
