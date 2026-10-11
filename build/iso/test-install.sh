#!/usr/bin/env bash
# End-to-end installation test: boots the ISO, drives moltenarch-install over
# the serial console onto a blank virtual disk, then boots that disk alone
# and takes a screenshot of the installed system's login screen.
#
# Usage: test-install.sh [iso file] [--encrypt] [--reuse]
#   --encrypt installs with LUKS2 and types the passphrase into the Plymouth
#   prompt on the second boot through the QEMU monitor.
#   --reuse partitions the disk first (EFI, a data partition, a root
#   partition) and installs with "use existing partitions"; the data
#   partition must survive untouched.
#   --btrfs chooses btrfs with snapshots; the @snapshots subvolume and
#   its fstab line are checked afterwards.
# The driver also applies the Teal theme in the live session before
# installing, so the installed login screen proves that the live choice
# carries over to the greeter and the boot splash.
# Outputs: out/test/install-test.log (console transcript) and
#          out/test/install-screenshot.png (the installed system after boot).
# Exit code 0 means the installer reported success and the installed disk
# booted to a display.

set -euo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$ISO_DIR/../vm/vm.conf.sh"

ISO_FILE=""
ENCRYPT=false
REUSE=false
BTRFS=false
for argument in "$@"; do
	case "$argument" in
		--encrypt) ENCRYPT=true ;;
		--reuse) REUSE=true ;;
		--btrfs) BTRFS=true ;;
		*) ISO_FILE="$argument" ;;
	esac
done
if [ -z "$ISO_FILE" ]; then
	ISO_FILE="$(find "$ISO_DIR/out" -maxdepth 1 -name '*.iso' -print0 2>/dev/null | xargs -0 ls -t 2>/dev/null | head -1 || true)"
fi
[ -f "$ISO_FILE" ] || die "no ISO found; pass a path or run build-iso-in-vm.sh"
require_command expect "It ships with macOS."

TEST_DIR="$ISO_DIR/out/test"
mkdir -p "$TEST_DIR"
LOG="$TEST_DIR/install-test.log"
DISK="$TEST_DIR/install-target.qcow2"
VARS="$TEST_DIR/efi-vars-install.fd"
SCREENSHOT="$TEST_DIR/install-screenshot.png"
MONITOR_SOCKET="$TEST_DIR/install-monitor.sock"
rm -f "$DISK" "$MONITOR_SOCKET" "$SCREENSHOT"
qemu-img create -q -f qcow2 "$DISK" 32G
qemu-img create -q -f raw "$VARS" "$(stat -f %z "$EDK2_CODE")"
: >"$LOG"

# shellcheck disable=SC2054  # commas are inside quoted QEMU option strings
common_args=(
	-machine virt,accel=hvf,highmem=on
	-cpu host
	-smp 4
	-m 4G
	-drive "if=pflash,format=raw,readonly=on,file=$EDK2_CODE"
	-drive "if=pflash,format=raw,file=$VARS"
	-drive "if=virtio,format=qcow2,file=$DISK"
	-device virtio-rng-pci
	-netdev "user,id=net0"
	-device virtio-net-pci,netdev=net0
)

log "phase 1: installing from $(basename "$ISO_FILE") onto a blank 32 GiB disk"
# QEMU runs detached with its serial port on a unix socket, and expect talks
# to that socket. QEMU therefore has no controlling terminal and cannot be
# hung up when the terminal side changes. A virtio console (/dev/hvc0 in the
# guest) carries the installer's own log to install-debug.log on the Mac, so
# it survives even if the guest dies; QEMU's stderr goes to a file as well.
SERIAL_SOCKET="$TEST_DIR/install-serial.sock"
rm -f "$SERIAL_SOCKET"
"$QEMU_BIN" "${common_args[@]}" \
	-drive "if=none,id=cd0,format=raw,media=cdrom,readonly=on,file=$ISO_FILE" \
	-device virtio-scsi-pci -device scsi-cd,drive=cd0 \
	-device virtio-serial-pci -chardev "file,id=debuglog,path=$TEST_DIR/install-debug.log" -device virtconsole,chardev=debuglog \
	-display none -monitor none \
	-serial "unix:$SERIAL_SOCKET,server,nowait" \
	2>"$TEST_DIR/install-qemu-stderr.log" &
install_qemu_pid=$!
trap 'kill "$install_qemu_pid" 2>/dev/null || true' EXIT
for _ in $(seq 1 50); do [ -S "$SERIAL_SOCKET" ] && break; sleep 0.2; done
[ -S "$SERIAL_SOCKET" ] || die "QEMU did not open the serial socket"
driver_options=()
[ "$ENCRYPT" = true ] && driver_options+=(--encrypt)
[ "$REUSE" = true ] && driver_options+=(--reuse)
[ "$BTRFS" = true ] && driver_options+=(--btrfs)
# ${driver_options[@]+...}: an empty array is an unbound variable for macOS bash 3.2.
python3 "$ISO_DIR/drive-install.py" "$LOG" "$SERIAL_SOCKET" ${driver_options[@]+"${driver_options[@]}"}
wait "$install_qemu_pid" || true
trap - EXIT

log "phase 2: booting the installed disk without the ISO"
"$QEMU_BIN" "${common_args[@]}" \
	-device virtio-gpu-pci,xres=1920,yres=1080 -device qemu-xhci -device usb-kbd -device usb-tablet \
	-display none -serial "file:$TEST_DIR/install-boot-console.log" \
	-monitor "unix:$MONITOR_SOCKET,server,nowait" &
qemu_pid=$!
trap 'kill "$qemu_pid" 2>/dev/null || true' EXIT
if [ "$ENCRYPT" = true ]; then
	# Wait for the Plymouth passphrase prompt, then type the passphrase.
	sleep 40
	for character in c o r r e c t h o r s e; do printf 'sendkey %s\n' "$character" | nc -U "$MONITOR_SOCKET" >/dev/null; sleep 0.15; done
	printf 'sendkey ret\n' | nc -U "$MONITOR_SOCKET" >/dev/null
	log "passphrase typed"
	sleep 45
else
	sleep 75
fi
printf 'screendump %s -f png\n' "$SCREENSHOT" | nc -U "$MONITOR_SOCKET" >/dev/null
sleep 2
printf 'system_powerdown\n' | nc -U "$MONITOR_SOCKET" >/dev/null
sleep 5
kill "$qemu_pid" 2>/dev/null || true
trap - EXIT
[ -s "$SCREENSHOT" ] || die "no screenshot of the installed system"
log "installed system screenshot: $SCREENSHOT"
