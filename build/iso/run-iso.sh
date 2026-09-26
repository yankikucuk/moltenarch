#!/usr/bin/env bash
# Boots a MoltenArch ISO in QEMU on the Mac for testing.
#
# Usage: run-iso.sh [iso file] [--graphical]
#   Defaults to the newest ISO in build/iso/out/. Without --graphical the
#   serial console is attached to this terminal (choose the "serial console"
#   menu entry in GRUB; Ctrl-a x quits QEMU). With --graphical a display
#   window opens and the serial console still goes to this terminal.
#
# The ISO is attached as a virtio-scsi CD-ROM behind UEFI firmware, the same
# way a physical arm64 machine would see a USB stick or optical disc. A
# throwaway blank disk is attached too so the installer can be tested later.

set -euo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$ISO_DIR/../vm/vm.conf.sh"

ISO_FILE=""
GRAPHICAL=false
for argument in "$@"; do
	case "$argument" in
		--graphical) GRAPHICAL=true ;;
		-h|--help)
			sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
			exit 0
			;;
		*) ISO_FILE="$argument" ;;
	esac
done
if [ -z "$ISO_FILE" ]; then
	ISO_FILE="$(find "$ISO_DIR/out" -maxdepth 1 -name '*.iso' -print0 2>/dev/null | xargs -0 ls -t 2>/dev/null | head -1 || true)"
fi
[ -f "$ISO_FILE" ] || die "no ISO found; pass a path or run build-iso-in-vm.sh"

TEST_DIR="$ISO_DIR/out/test"
mkdir -p "$TEST_DIR"
TEST_DISK="$TEST_DIR/target.qcow2"
TEST_VARS="$TEST_DIR/efi-vars.fd"
[ -f "$TEST_DISK" ] || qemu-img create -q -f qcow2 "$TEST_DISK" 32G
[ -f "$TEST_VARS" ] || qemu-img create -q -f raw "$TEST_VARS" "$(stat -f %z "$EDK2_CODE")"

# shellcheck disable=SC2054  # commas are inside quoted QEMU option strings
qemu_args=(
	-machine virt,accel=hvf,highmem=on
	-cpu host
	-smp 4
	-m 4G
	-drive "if=pflash,format=raw,readonly=on,file=$EDK2_CODE"
	-drive "if=pflash,format=raw,file=$TEST_VARS"
	-drive "if=virtio,format=qcow2,file=$TEST_DISK"
	-drive "if=none,id=cd0,format=raw,media=cdrom,readonly=on,file=$ISO_FILE"
	-device virtio-scsi-pci
	-device scsi-cd,drive=cd0
	-device virtio-rng-pci
	-netdev "user,id=net0,hostfwd=tcp:127.0.0.1:2223-:22"
	-device virtio-net-pci,netdev=net0
)
if [ "$GRAPHICAL" = true ]; then
	qemu_args+=(
		-device virtio-gpu-pci
		-device qemu-xhci -device usb-kbd -device usb-tablet
		-display cocoa
		-serial mon:stdio
	)
else
	qemu_args+=(-nographic)
fi

log "booting $(basename "$ISO_FILE") (ssh to the live system: port 2223)"
exec "$QEMU_BIN" "${qemu_args[@]}"
