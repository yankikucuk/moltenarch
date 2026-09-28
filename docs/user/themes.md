# Themes

Every theme shares the same dark base (near-black background, white text)
and changes only the pastel accent: Rose, Mint, Lavender, Peach, Sky, Lemon,
Coral, Lilac, Sage and Sand. A theme sets the accent everywhere at once:
window borders, the bar, the launcher and menus, terminal colours,
notifications, GTK applications, the lock screen and the wallpaper. The
typeface is Roboto Mono (its Nerd Font build) system-wide.

## Switching

- **Super+T** opens the theme menu, **Super+Shift+T** jumps to the next one.
- The welcome window (Super+F1 shows the key list; the window is in the
  application menu as *Welcome*) has a theme picker with swatches.
- From a terminal: `moltenarch-theme list`, `moltenarch-theme apply mint`,
  `moltenarch-theme next`.

Changes apply immediately to the running session. Terminals already open
keep their colours until reopened.

## What a theme is

A theme is one file, `/usr/share/moltenarch/themes/<name>/theme.conf`,
with `KEY=value` lines (accent colours, terminal palette, fonts, wallpaper).
`moltenarch-theme` renders templates from `/usr/share/moltenarch/templates/`
into your `~/.config` (files marked *generated*) and runs hooks that reload
the window manager and the bar. Your own edits belong in the other
configuration files, which a theme change never touches.

## Adding a theme

1. Copy an existing directory under `/usr/share/moltenarch/themes/` (or
   `~/.local/share/moltenarch/themes/` is not read; themes are system-wide)
   and edit the accent colours and the wallpaper path.
2. `moltenarch-theme apply <name>`.

In the source repository, themes and wallpapers are generated from
`artwork/palette/palette.json`; add an entry there and run both generators.
