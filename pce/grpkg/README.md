# PC Engine GR demo

Build from the repository root:

```sh
(cd private/demo/pce && ../../../picogo tidy)
./picogo packer pce -o private/demo/pce/grpkg.pce private/demo/pce/grpkg/main.go
```

The demo draws on a 32×24 logical tile grid. It fills the width and
leaves two black tile rows above and below. The solid tiles use palette 0.
Black, red, green, and white repeat across its 16 pens.
