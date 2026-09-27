#!/usr/bin/env bash
# Theme hook for the i3 edition, run by moltenarch-theme after rendering.
# Receives the theme as THEME_* environment variables. Sets the wallpaper and
# X resources and reloads i3 and polybar when they are running.
set -euo pipefail
[[ -n "${DISPLAY:-}" ]] || exit 0

CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
if [[ -f "${THEME_WALLPAPER:-}" ]]; then
	hsetroot -cover "$THEME_WALLPAPER" >/dev/null 2>&1 || true
fi
[[ -f "$CONFIG_HOME/moltenarch/Xresources" ]] && xrdb -merge "$CONFIG_HOME/moltenarch/Xresources" || true
if pgrep -x i3 >/dev/null; then
	i3-msg -q reload || true
	"$CONFIG_HOME/polybar/launch.sh" >/dev/null 2>&1 || true
fi
pkill -x dunst >/dev/null 2>&1 || true
