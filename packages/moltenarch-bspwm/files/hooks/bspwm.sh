#!/usr/bin/env bash
# Theme hook for the bspwm edition: wallpaper, X resources, reload colours.
set -euo pipefail
[[ -n "${DISPLAY:-}" ]] || exit 0
pgrep -x bspwm >/dev/null || exit 0
CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
[[ -f "${THEME_WALLPAPER:-}" ]] && hsetroot -cover "$THEME_WALLPAPER" >/dev/null 2>&1 || true
[[ -f "$CONFIG_HOME/moltenarch/Xresources" ]] && xrdb -merge "$CONFIG_HOME/moltenarch/Xresources" || true
# Re-run the rc so bspc picks up the regenerated theme.conf colours.
"$CONFIG_HOME/bspwm/bspwmrc" >/dev/null 2>&1 || true
"$CONFIG_HOME/polybar/launch.sh" >/dev/null 2>&1 || true
pkill -x dunst >/dev/null 2>&1 || true
