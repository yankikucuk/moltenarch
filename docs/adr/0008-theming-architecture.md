# 8. Theming: one theme definition, per-application renderers

Date: 2026-09-27. Status: accepted.

## Context

The product promise is a desktop-environment-like experience on plain window
managers with many themes. Archcraft keeps a full copy of every application
config per theme and swaps them with a shell script, which multiplies files
and drifts quickly. MoltenArch needs the same user-facing result (switch a
theme, everything follows) with one source of truth per theme, shared
between i3wm and Sway (ADR 3), and inside the visual identity of decision 13:
black-dominant base, white text, pastel accents.

## Decision

- A theme is one file, `/usr/share/moltenarch/themes/<name>/theme.conf`,
  with `KEY=value` lines: base colours (identical dark base for every theme),
  the pastel accent colours that differ per theme, the sixteen terminal
  colours, wallpaper and font names.
- Applications read theme values from a generated file that their own config
  includes: i3 `config.d/00-theme.conf`, polybar `theme.ini`, rofi
  `theme.rasi`, kitty `theme.conf`, alacritty `theme.toml`, dunst
  `dunstrc.d/50-theme.conf`, X resources. Templates live under
  `/usr/share/moltenarch/templates/` and use `@KEY@` placeholders.
- `moltenarch-theme` (in `moltenarch-common`) lists, applies and cycles
  themes: it renders every template into the user's config directory, sets
  the wallpaper and runs the hook scripts that packages install under
  `/usr/share/moltenarch/hooks/` (for example "reload i3", "restart polybar").
- The user's own edits go into the non-generated config files, which are
  never overwritten by a theme change.

## Consequences

- Adding a theme is one `theme.conf` plus one wallpaper.
- Adding a window manager means templates and a hook, not a copy of every
  theme.
- Auto-generated themes (pywal-style) can be added later by writing a
  `theme.conf` from an image; nothing else changes.
