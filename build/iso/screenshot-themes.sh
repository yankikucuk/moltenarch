#!/usr/bin/env bash
# Boots the ISO with a virtual display, applies every theme in the live
# session and screenshots each one with a terminal and the launcher open.
#
# Usage: screenshot-themes.sh [iso file] [--session i3|sway|bspwm] [theme...]
# Output: out/test/themes[-<session>]/<theme>.png (desktop with kitty) and
#         <theme>-launcher.png (launcher open).
#
# The serial console (unix socket) is used to run commands as root; the QEMU
# monitor (unix socket) takes the screenshots. drive-themes.py does the work.

set -euo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$ISO_DIR/../vm/vm.conf.sh"

ISO_FILE=""
SESSION="i3"
THEMES=()
while [ $# -gt 0 ]; do
	case "$1" in
		--session) SESSION="$2"; shift 2 ;;
		*) if [ -f "$1" ]; then ISO_FILE="$1"; else THEMES+=("$1"); fi; shift ;;
	esac
done
if [ -z "$ISO_FILE" ]; then
	ISO_FILE="$(find "$ISO_DIR/out" -maxdepth 1 -name '*.iso' -print0 2>/dev/null | xargs -0 ls -t 2>/dev/null | head -1 || true)"
fi
[ -f "$ISO_FILE" ] || die "no ISO found; pass a path or run build-iso-in-vm.sh"

TEST_DIR="$ISO_DIR/out/test"
OUT_DIR="$TEST_DIR/themes"
[ "$SESSION" = "i3" ] || OUT_DIR="$TEST_DIR/themes-$SESSION"
mkdir -p "$OUT_DIR"
SERIAL_SOCKET="$TEST_DIR/themes-serial.sock"
MONITOR_SOCKET="$TEST_DIR/themes-monitor.sock"
VARS="$TEST_DIR/efi-vars-themes.fd"
rm -f "$SERIAL_SOCKET" "$MONITOR_SOCKET"
qemu-img create -q -f raw "$VARS" "$(stat -f %z "$EDK2_CODE")"

# shellcheck disable=SC2054  # commas are inside quoted QEMU option strings
qemu_args=(
	-machine virt,accel=hvf,highmem=on
	-cpu host
	-smp 4
	-m 4G
	-drive "if=pflash,format=raw,readonly=on,file=$EDK2_CODE"
	-drive "if=pflash,format=raw,file=$VARS"
	-drive "if=none,id=cd0,format=raw,media=cdrom,readonly=on,file=$ISO_FILE"
	-device virtio-scsi-pci
	-device scsi-cd,drive=cd0
	-device virtio-rng-pci
	-device virtio-gpu-pci,xres=1920,yres=1080
	-device qemu-xhci -device usb-kbd -device usb-tablet
	-netdev "user,id=net0"
	-device virtio-net-pci,netdev=net0
	-display none
	-serial "unix:$SERIAL_SOCKET,server,nowait"
	-monitor "unix:$MONITOR_SOCKET,server,nowait"
)

log "booting $(basename "$ISO_FILE") for the theme tour"
"$QEMU_BIN" "${qemu_args[@]}" 2>"$TEST_DIR/themes-qemu-stderr.log" &
qemu_pid=$!
trap 'kill "$qemu_pid" 2>/dev/null || true' EXIT
for _ in $(seq 1 50); do [ -S "$SERIAL_SOCKET" ] && [ -S "$MONITOR_SOCKET" ] && break; sleep 0.2; done

python3 "$ISO_DIR/drive-themes.py" "$SERIAL_SOCKET" "$MONITOR_SOCKET" "$OUT_DIR" "$SESSION" "${THEMES[@]+"${THEMES[@]}"}"

printf 'system_powerdown\n' | nc -U "$MONITOR_SOCKET" >/dev/null || true
sleep 5
kill "$qemu_pid" 2>/dev/null || true
trap - EXIT
ls "$OUT_DIR"
