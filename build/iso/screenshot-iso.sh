#!/usr/bin/env bash
# Boots a MoltenArch ISO headlessly with a virtual display and saves
# screenshots of what a user would see, for checking the desktop without a
# window. Usage: screenshot-iso.sh [iso file] [--wait SECONDS]
#
# QEMU renders the guest display into a virtio-gpu framebuffer even with
# `-display none`; the monitor's screendump command writes it as PNG. The
# default GRUB entry (graphical) boots automatically after its timeout.
# Screenshots land in out/test/screenshots/ as <seconds>.png; the VM is
# powered off at the end.

set -euo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$ISO_DIR/../vm/vm.conf.sh"

ISO_FILE=""
WAIT_SECONDS=90
INTERVAL=30
while [ $# -gt 0 ]; do
	case "$1" in
		--wait) WAIT_SECONDS="$2"; shift 2 ;;
		--interval) INTERVAL="$2"; shift 2 ;;
		-h|--help) sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
		*) ISO_FILE="$1"; shift ;;
	esac
done
if [ -z "$ISO_FILE" ]; then
	ISO_FILE="$(find "$ISO_DIR/out" -maxdepth 1 -name '*.iso' -print0 2>/dev/null | xargs -0 ls -t 2>/dev/null | head -1 || true)"
fi
[ -f "$ISO_FILE" ] || die "no ISO found; pass a path or run build-iso-in-vm.sh"

SHOT_DIR="$ISO_DIR/out/test/screenshots"
rm -rf "$SHOT_DIR"; mkdir -p "$SHOT_DIR"
MONITOR_SOCKET="$ISO_DIR/out/test/screenshot-monitor.sock"
CONSOLE_LOG="$ISO_DIR/out/test/screenshot-console.log"
TEST_VARS="$ISO_DIR/out/test/efi-vars-screenshot.fd"
qemu-img create -q -f raw "$TEST_VARS" "$(stat -f %z "$EDK2_CODE")"
rm -f "$MONITOR_SOCKET"

# shellcheck disable=SC2054  # commas are inside quoted QEMU option strings
qemu_args=(
	-machine virt,accel=hvf,highmem=on
	-cpu host
	-smp 4
	-m 4G
	-drive "if=pflash,format=raw,readonly=on,file=$EDK2_CODE"
	-drive "if=pflash,format=raw,file=$TEST_VARS"
	-drive "if=none,id=cd0,format=raw,media=cdrom,readonly=on,file=$ISO_FILE"
	-device virtio-scsi-pci
	-device scsi-cd,drive=cd0
	-device virtio-rng-pci
	-device virtio-gpu-pci,xres=1920,yres=1080
	-device qemu-xhci -device usb-kbd -device usb-tablet
	-netdev "user,id=net0"
	-device virtio-net-pci,netdev=net0
	-display none
	-serial "file:$CONSOLE_LOG"
	-monitor "unix:$MONITOR_SOCKET,server,nowait"
)

monitor() {
	printf '%s\n' "$1" | nc -U "$MONITOR_SOCKET" >/dev/null
}

log "booting $(basename "$ISO_FILE") headless; screenshots every $INTERVAL s for $WAIT_SECONDS s"
"$QEMU_BIN" "${qemu_args[@]}" &
qemu_pid=$!
trap 'kill "$qemu_pid" 2>/dev/null || true' EXIT

elapsed=0
while [ "$elapsed" -lt "$WAIT_SECONDS" ]; do
	sleep "$INTERVAL"
	elapsed=$(( elapsed + INTERVAL ))
	[ -S "$MONITOR_SOCKET" ] || continue
	monitor "screendump $SHOT_DIR/${elapsed}.png -f png"
	log "screenshot at ${elapsed}s"
done
monitor "system_powerdown"
sleep 5
kill "$qemu_pid" 2>/dev/null || true
trap - EXIT
ls -la "$SHOT_DIR"
