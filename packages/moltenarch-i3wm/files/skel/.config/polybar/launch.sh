#!/usr/bin/env bash
# Starts one polybar per connected monitor; re-run to restart after changes.
polybar-msg cmd quit >/dev/null 2>&1 || true
sleep 0.2
if command -v xrandr >/dev/null 2>&1 && xrandr --query | grep -q ' connected'; then
	for monitor in $(xrandr --query | awk '/ connected/ {print $1}'); do
		MONITOR="$monitor" polybar --quiet main &
	done
else
	polybar --quiet main &
fi
