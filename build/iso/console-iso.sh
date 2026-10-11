#!/usr/bin/env bash
# Runs a shell command inside a booted MoltenArch ISO and prints its output.
#
# Usage: console-iso.sh [iso file] [--wait SECONDS] [--screenshot FILE]
#                       [--type TEXT] -- <command...>
#
# Boots the ISO headlessly with a virtual display (so the desktop session
# starts as it would for a user), waits for the root shell on the serial
# console, waits the given number of seconds for the desktop to settle, runs
# the command as root and powers off. Useful for reading session logs:
#   console-iso.sh --wait 60 -- cat /home/liveuser/.local/share/sddm/xorg-session.log
#
# --screenshot FILE saves the display after the command (and, with --type,
# a second FILE-after.png once the text and Enter were typed on the guest's
# keyboard through the QEMU monitor). That is how the login screen is tested.

set -euo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$ISO_DIR/../vm/vm.conf.sh"

ISO_FILE=""
WAIT_SECONDS=45
SCREENSHOT=""
TYPE_TEXT=""
while [ $# -gt 0 ]; do
	case "$1" in
		--wait) WAIT_SECONDS="$2"; shift 2 ;;
		--screenshot) SCREENSHOT="$2"; shift 2 ;;
		--type) TYPE_TEXT="$2"; shift 2 ;;
		--) shift; break ;;
		-h|--help) sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
		*) ISO_FILE="$1"; shift ;;
	esac
done
[ $# -gt 0 ] || die "no command given after --"
COMMAND="$*"
if [ -z "$ISO_FILE" ]; then
	ISO_FILE="$(find "$ISO_DIR/out" -maxdepth 1 -name '*.iso' -print0 2>/dev/null | xargs -0 ls -t 2>/dev/null | head -1 || true)"
fi
[ -f "$ISO_FILE" ] || die "no ISO found; pass a path or run build-iso-in-vm.sh"
require_command expect "It ships with macOS."

TEST_DIR="$ISO_DIR/out/test"
mkdir -p "$TEST_DIR"
TEST_LOG="$TEST_DIR/console-command.log"
TEST_VARS="$TEST_DIR/efi-vars-console.fd"
qemu-img create -q -f raw "$TEST_VARS" "$(stat -f %z "$EDK2_CODE")"
MONITOR_SOCKET="$TEST_DIR/console-monitor.sock"
rm -f "$MONITOR_SOCKET"
# A fresh blank disk each run, so commands that partition /dev/vda can be tried.
SCRATCH_DISK="$TEST_DIR/console-disk.qcow2"
rm -f "$SCRATCH_DISK"
qemu-img create -q -f qcow2 "$SCRATCH_DISK" 32G
: >"$TEST_LOG"

# shellcheck disable=SC2054  # commas are inside quoted QEMU option strings
qemu_args=(
	-machine virt,accel=hvf,highmem=on
	-cpu host
	-smp 4
	-m 4G
	-drive "if=pflash,format=raw,readonly=on,file=$EDK2_CODE"
	-drive "if=pflash,format=raw,file=$TEST_VARS"
	-drive "if=virtio,format=qcow2,file=$SCRATCH_DISK"
	-drive "if=none,id=cd0,format=raw,media=cdrom,readonly=on,file=$ISO_FILE"
	-device virtio-scsi-pci
	-device scsi-cd,drive=cd0
	-device virtio-rng-pci
	-device virtio-gpu-pci,xres=1920,yres=1080
	-device qemu-xhci -device usb-kbd -device usb-tablet
	# A sound card, so the audio device menu has something to list.
	-device intel-hda -device hda-duplex
	-netdev "user,id=net0"
	-device virtio-net-pci,netdev=net0
	-display none
	-nographic
	-monitor "unix:$MONITOR_SOCKET,server,nowait"
)

# Encoded so quoting survives expect (Tcl) and the serial line unchanged.
COMMAND_BASE64="$(printf '%s' "$COMMAND" | base64 | tr -d '\n')"
"$ISO_DIR/drive-console.expect" "$TEST_LOG" "$WAIT_SECONDS" "$COMMAND_BASE64" "$SCREENSHOT" "$TYPE_TEXT" "$MONITOR_SOCKET" "$QEMU_BIN" "${qemu_args[@]}"
