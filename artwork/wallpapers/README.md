# Wallpapers

`generate-wallpapers.py` writes one SVG per theme from
`artwork/palette/palette.json`. The SVGs are committed and are the package
sources; `packages/moltenarch-wallpapers` renders them to 3840x2160 PNG with
`rsvg-convert` at build time.

Regenerate after changing the palette or the generator:

```sh
./generate-wallpapers.py
```
