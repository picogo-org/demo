# NES GR demo

`main.go` is copied from the Apple IIe GR demo. Build from the repository
root with the NES packer's default CHR:

```sh
(cd private/demo/nes && ../../../picogo tidy)
./picogo packer nes -o private/demo/nes/grpkg.nes private/demo/nes/grpkg/main.go
```

The drawing area uses 32 by 24 background tiles. It fills the width and
leaves three black tile rows above and below. Solid tiles `0xF0` through
`0xFF` share palette 0, with black, red, green and white repeating every
four color indices. Drawing updates one cell per vertical blank.
