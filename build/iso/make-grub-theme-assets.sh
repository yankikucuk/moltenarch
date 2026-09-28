#!/usr/bin/env bash
# Generates the binary assets of the GRUB theme in profile/grub/themes/
# moltenarch: pf2 fonts from Roboto Mono (grub-mkfont) and the small
# pixmaps for the selected item, the progress bar and the terminal box
# (rendered from inline SVG with rsvg-convert). Runs INSIDE the build VM;
# the results are committed so an ISO build needs no extra step.
#
# Usage: make-grub-theme-assets.sh [theme dir]

set -euo pipefail

THEME_DIR="${1:-$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/profile/grub/themes/moltenarch}"
FONT_DIR="/usr/share/fonts/TTF"
REGULAR="$FONT_DIR/RobotoMonoNerdFont-Regular.ttf"
BOLD="$FONT_DIR/RobotoMonoNerdFont-Bold.ttf"

for tool in grub-mkfont rsvg-convert; do
	command -v "$tool" >/dev/null || { echo "$tool is missing" >&2; exit 1; }
done
[ -f "$REGULAR" ] && [ -f "$BOLD" ] || { echo "Roboto Mono Nerd Font not installed (ttf-roboto-mono-nerd)" >&2; exit 1; }

mkdir -p "$THEME_DIR"
grub-mkfont --size=16 --output="$THEME_DIR/robotomono_regular_16.pf2" "$REGULAR"
grub-mkfont --size=32 --bold --output="$THEME_DIR/robotomono_bold_32.pf2" "$BOLD"
grub-mkfont --size=16 --bold --output="$THEME_DIR/robotomono_bold_16.pf2" "$BOLD"

# A styled box is nine pixmaps: corners, edges and centre. One flat colour
# per box keeps the look calm; the selected item gets the accent.
render_box() {
	local prefix="$1" colour="$2"
	local part
	for part in nw n ne w c e sw s se; do
		rsvg-convert --format png --output "$THEME_DIR/${prefix}_${part}.png" <(printf '<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8" fill="%s"/></svg>' "$colour")
	done
}
render_box select "#f5b8c8"
render_box terminal_box "#151517"
render_box progress_bar "#2a2a30"
render_box progress_highlight "#f5b8c8"
echo "assets written to $THEME_DIR"
