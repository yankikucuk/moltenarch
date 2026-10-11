#!/usr/bin/env bash
# Starts one polybar per connected monitor; re-run to restart after changes
# (the theme hook does this). Existing bars of this user are stopped by
# process, which works from any environment, unlike polybar-msg which needs
# the session's IPC socket.
# Right-side modules chosen with moltenarch-bar; config.ini reads the variable.
if [[ -f "${XDG_CONFIG_HOME:-$HOME/.config}/moltenarch/bar.conf" ]]; then
	POLYBAR_MODULES_RIGHT="$(moltenarch-bar write)"
	export POLYBAR_MODULES_RIGHT
fi
pkill -u "$(id -u)" -x polybar 2>/dev/null || true
for _ in $(seq 1 20); do
	pgrep -u "$(id -u)" -x polybar >/dev/null || break
	sleep 0.1
done
if command -v xrandr >/dev/null 2>&1 && xrandr --query | grep -q ' connected'; then
	for monitor in $(xrandr --query | awk '/ connected/ {print $1}'); do
		MONITOR="$monitor" polybar --quiet main &
	done
else
	polybar --quiet main &
fi
