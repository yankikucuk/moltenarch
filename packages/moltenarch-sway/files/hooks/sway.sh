#!/usr/bin/env bash
# Theme hook for the Sway edition, run by moltenarch-theme after rendering.
# Receives the theme as THEME_* environment variables. Sets the wallpaper
# and reloads sway and waybar when they are running.
set -euo pipefail
[[ -n "${WAYLAND_DISPLAY:-}" ]] || exit 0
[[ -n "${SWAYSOCK:-}" ]] || exit 0
if [[ -f "${THEME_WALLPAPER:-}" ]]; then
	swaymsg -q "output * bg \"$THEME_WALLPAPER\" fill" || true
fi
swaymsg -q reload || true
pkill -u "$(id -u)" -x waybar 2>/dev/null || true
for _ in $(seq 1 20); do pgrep -u "$(id -u)" -x waybar >/dev/null || break; sleep 0.1; done
(waybar >/dev/null 2>&1 &)
pkill -x dunst >/dev/null 2>&1 || true
