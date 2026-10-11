# Themes

Every theme shares the same dark base (near-black background, white text)
and changes only the pastel accent. Twenty ship with MoltenArch: Rose, Mint,
Lavender, Peach, Sky, Lemon, Coral, Lilac, Sage, Sand, Aqua, Teal,
Pistachio, Honey, Mauve, Orchid, Periwinkle, Slate, Moss and Cocoa; more
come from your own pictures (below). A theme sets the accent everywhere at once:
window borders, the bar, the launcher and menus, terminal colours (kitty,
alacritty, foot), notifications, GTK and Qt applications (through qt6ct),
btop, lazygit, git's delta pager, zathura, neovim, tmux, Firefox, the lock
screen and the wallpaper. The
typeface is Roboto Mono (its Nerd Font build) system-wide.

## Switching

- **Super+T** opens the theme menu, **Super+Shift+T** jumps to the next one.
- The welcome window (Super+F1 shows the key list; the window is in the
  application menu as *Welcome*) has a theme picker with swatches.
- From a terminal: `moltenarch-theme list`, `moltenarch-theme apply mint`,
  `moltenarch-theme next`.

Changes apply immediately to the running session. Terminals already open
keep their colours until reopened.

## Login screen and boot splash

Both run before you log in, so they do not follow your theme by themselves.
The installer gives them the theme that was active in the live session. To
change them later, use the *Login and boot screens* row in the welcome
window or run `sudo moltenarch-system-theme <name>`; it rebuilds the
initramfs because the splash lives inside it, so it takes a moment. The
choice survives package upgrades.

## What a theme is

A theme is one file, `/usr/share/moltenarch/themes/<name>/theme.conf`,
with `KEY=value` lines (accent colours, terminal palette, fonts, wallpaper).
`moltenarch-theme` renders templates from `/usr/share/moltenarch/templates/`
into your `~/.config` (files marked *generated*) and runs hooks that reload
the window manager and the bar. Your own edits belong in the other
configuration files, which a theme change never touches.

## Adding a theme

- From a picture: `moltenarch-theme-from-image photo.jpg [name]` takes the
  dominant colour as the accent, builds the sixteen terminal colours from
  the picture's hues (kept readable on the dark base), uses the picture as
  wallpaper and applies the result. Such themes live in `~/.local/share/moltenarch/themes/`.
- By hand: copy a directory from `/usr/share/moltenarch/themes/` into
  `~/.local/share/moltenarch/themes/`, edit the accent colours and the
  wallpaper path, then `moltenarch-theme apply <name>`. A user theme with
  the same name as a packaged one wins.

In the source repository, themes and wallpapers are generated from
`artwork/palette/palette.json`; add an entry there and run both generators.
