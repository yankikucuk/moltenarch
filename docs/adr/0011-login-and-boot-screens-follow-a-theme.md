# 11. The login screen and the boot splash follow a chosen theme through one root command

Date: 2026-10-11 (decision taken 2026-10-03). Status: accepted.

## Context

Themes are per user (ADR 8): `moltenarch-theme` renders templates into the
user's home. The SDDM greeter and the Plymouth splash run before any user
exists and read nothing from a home directory, so they stayed on the Rose
accent whatever the user chose.

## Decision

`moltenarch-system-theme <name>` (root) makes both follow a theme:

- SDDM reads `theme.conf.user` next to the MoltenArch greeter theme; the
  command writes accent, accent variant and wallpaper there. A wallpaper
  from a user theme (made from a picture) is copied to `/var/lib/moltenarch`
  because the greeter runs as the `sddm` user.
- Plymouth has no colour variables: the command re-renders the wordmark
  and the progress bar from SVG sources shipped with the splash theme,
  rewrites three accent lines in the script and rebuilds the initramfs,
  which carries the splash.
- The choice is kept in `/etc/moltenarch/system-theme`; a pacman hook
  re-applies it after the greeter or splash package upgrades.

Entry points: the installer (the live session's theme carries over before
the initramfs is built), the "Login and boot screens" row of the welcome
window and the first-run wizard (both run the command with sudo in a
terminal), and the command itself.

## Consequences

- One deliberate action changes the pre-login look; themes stay per user.
- The command rebuilds the initramfs, so it takes a moment and needs root.
- Package upgrades cannot undo the choice.
