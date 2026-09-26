#!/usr/bin/env bash
# Automated boot test of a MoltenArch ISO in QEMU (UEFI, serial console).
#
# Usage: test-iso.sh [iso file]
#   Defaults to the newest ISO in build/iso/out/.
#
# What it checks, driven by drive-test.expect over the serial console:
#   1. GRUB appears and the "serial console" entry boots
#   2. the live system reaches the autologin root shell
#   3. the kernel, hostname and DHCP network look right
# The full console transcript is written to out/test/boot-test.log. Exit code
# 0 means every step passed.

set -euo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$ISO_DIR/../vm/vm.conf.sh"

ISO_FILE="${1:-}"
if [ -z "$ISO_FILE" ]; then
	ISO_FILE="$(find "$ISO_DIR/out" -maxdepth 1 -name '*.iso' -print0 2>/dev/null | xargs -0 ls -t 2>/dev/null | head -1 || true)"
fi
[ -f "$ISO_FILE" ] || die "no ISO found; pass a path or run build-iso-in-vm.sh"
require_command expect "It ships with macOS."

TEST_DIR="$ISO_DIR/out/test"
mkdir -p "$TEST_DIR"
TEST_LOG="$TEST_DIR/boot-test.log"
TEST_VARS="$TEST_DIR/efi-vars-test.fd"
# Fresh variable store each run so a previous run's boot entries cannot skip GRUB.
qemu-img create -q -f raw "$TEST_VARS" "$(stat -f %z "$EDK2_CODE")"
: >"$TEST_LOG"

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
	-netdev "user,id=net0"
	-device virtio-net-pci,netdev=net0
	-nographic
)

log "boot-testing $(basename "$ISO_FILE") (transcript: $TEST_LOG)"
"$ISO_DIR/drive-test.expect" "$TEST_LOG" "$QEMU_BIN" "${qemu_args[@]}"
log "boot test passed"
