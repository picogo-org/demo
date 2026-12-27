# SNES GR demo

This demo uses the Apple IIe GR entry point with the SNES toy package.
From the repository root:

```sh
(cd private/demo/snes && ../../../picogo tidy)
./picogo packer snes -o private/demo/snes/grpkg.sfc private/demo/snes/grpkg/main.go
```

Mode 1 BG1 uses the same 4bpp layout as text. Solid tiles `$F0..$FF`
represent pens 0..15 and share one 16-color palette matching Genesis GR.
They are generated during initialization; no separate `gr.chr` is embedded.
The 32 by 24 tile drawing area fills the screen width, with two black tile
rows above and below. The toy API uses palette indices 0 through 15 and
updates one cell per vertical blank.
