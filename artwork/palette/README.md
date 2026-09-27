# Palette

`palette.json` is the single source of truth for MoltenArch colours, fonts
and appearance settings (decision 13: black-dominant base, white text,
pastel accents). Two generators consume it:

- `generate-themes.py` writes `packages/moltenarch-common/files/themes/<name>/theme.conf`
- `../wallpapers/generate-wallpapers.py` writes the wallpaper SVGs

Run both after editing `palette.json`; the generated files are committed.
