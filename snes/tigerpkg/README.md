# SNES Two Tigers

This demo shares the Apple IIe `tigerpkg` `main.go` and `toy.Play` API.
The chip loads the hetasm-generated SPC700 driver via the IPL ROM before
`main`; `toy.Play` repeats Two Tigers in a blocking loop with a single voice.

Build from the repository root:

```sh
(cd private/demo/snes && ../../../picogo tidy)
./picogo packer snes -o private/demo/snes/tigerpkg.sfc private/demo/snes/tigerpkg/main.go
```

Alternatively, use `go run ./pritools/gendemos snes`. The playback program
does not need to call `toy.Init` first.

Headless recording verification (requires the local MAME SNES firmware):

```sh
SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy mame snes \
  -rompath "$HOME/.mame/roms" -cart private/demo/snes/tigerpkg.sfc \
  -video none -sound none -nothrottle -seconds_to_run 8 \
  -skip_gameinfo -noplugins -wavwrite /tmp/tigerpkg-snes.wav
```

The dual-CPU test `go test ./render/asm/65816 -run 'TestSNES'` exercises
the IPL ROM, checks the uploaded bytes and initialization before `main`,
and verifies notes, rests, durations, score replay, and command-counter
wrapping.
