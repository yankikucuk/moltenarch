# 12. Session tools are small shell commands behind menus, shared by the editions

Date: 2026-10-11. Status: accepted.

## Context

MoltenArch ships three window managers. Every everyday action (network,
Bluetooth, audio devices, power, bar modules, themes, presets, updates)
needs the same behaviour in all of them, from a key binding, from a bar
click and from the welcome window.

## Decision

Each action is one `moltenarch-<name>` command in `moltenarch-common`,
written in bash with a usage block at the top, subcommands for scripting
(`status`, `list`, `set`, ...) and a `menu` subcommand that goes through
`moltenarch-menu` (rofi on X11, fuzzel on Wayland). Differences between
window managers stay inside the command (i3-msg, swaymsg, bspc; X11 and
Wayland helpers). Key bindings, bar modules and welcome rows only call the
command. State lives in `~/.config/moltenarch/<name>.conf` as `KEY=value`
lines that other commands and the autostarts can source.

## Consequences

- A feature is written once and verified once per edition in QEMU.
- Commands are testable over the serial console without a display, which
  is how the test matrix drives them.
- A GUI (the welcome window) stays thin: it launches commands instead of
  reimplementing them.
- The commands are the documented interface for users who prefer a
  terminal; `docs/user/tools.md` lists them.
