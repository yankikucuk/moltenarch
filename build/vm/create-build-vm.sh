#!/usr/bin/env bash
# Creates the MoltenArch build VM from scratch.
#
# Steps:
#   1. download and verify the Alpine virt ISO and the Arch Linux ARM tarball
#   2. generate an SSH key pair for reaching the VM as root
#   3. create the VM disk, the UEFI variable store and a FAT "seed" image that
#      carries the tarball, the SSH public key and bootstrap-alarm.sh
#   4. boot the Alpine ISO under QEMU and let drive-bootstrap.expect run the
#      bootstrap over the serial console
#
# Afterwards run-build-vm.sh boots the installed system and
# provision-build-vm.sh installs the build tooling over SSH.
#
# Re-running is safe: downloads are cached, and an existing VM disk is left
# alone unless --recreate is given.

set -euo pipefail

# shellcheck source-path=SCRIPTDIR
# shellcheck source=vm.conf.sh
source "$(dirname "${BASH_SOURCE[0]}")/vm.conf.sh"

RECREATE=false
for argument in "$@"; do
	case "$argument" in
		--recreate) RECREATE=true ;;
		-h|--help)
			sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
			exit 0
			;;
		*) die "unknown argument: $argument" ;;
	esac
done

require_command "$QEMU_BIN" "Install with: brew install qemu"
require_command qemu-img "Install with: brew install qemu"
require_command expect "It ships with macOS."
require_command hdiutil "It ships with macOS."
require_command ssh-keygen "It ships with macOS."
[ -f "$EDK2_CODE" ] || die "UEFI firmware not found at $EDK2_CODE"

mkdir -p "$CACHE_DIR" "$STATE_DIR" "$KEYS_DIR"

# Download a URL to the cache unless the file is already there.
fetch() {
	local url="$1" destination="$2"
	if [ -f "$destination" ]; then
		log "cached: $(basename "$destination")"
		return
	fi
	log "downloading $(basename "$destination")"
	curl --fail --location --progress-bar --output "$destination.partial" "$url"
	mv "$destination.partial" "$destination"
}

# Verify a sha256 checksum, aborting on mismatch.
verify_sha256() {
	local file="$1" expected="$2"
	local actual
	actual="$(shasum -a 256 "$file" | cut -d' ' -f1)"
	[ "$actual" = "$expected" ] || die "sha256 mismatch for $file: got $actual, expected $expected"
	log "verified sha256: $(basename "$file")"
}

# Verify an md5 checksum against the ".md5" file published next to the tarball.
verify_md5_file() {
	local file="$1" md5_file="$2"
	local expected actual
	expected="$(cut -d' ' -f1 "$md5_file")"
	actual="$(md5 -q "$file")"
	[ "$actual" = "$expected" ] || die "md5 mismatch for $file: got $actual, expected $expected"
	log "verified md5: $(basename "$file")"
}

# 1. Inputs -------------------------------------------------------------------

ALPINE_ISO="$CACHE_DIR/$ALPINE_ISO_NAME"
ALARM_TARBALL="$CACHE_DIR/$ALARM_TARBALL_NAME"

fetch "$ALPINE_ISO_URL" "$ALPINE_ISO"
verify_sha256 "$ALPINE_ISO" "$ALPINE_ISO_SHA256"

# The "latest" tarball changes upstream; always refresh the md5 so a stale
# cached tarball is detected and re-downloaded.
curl --fail --silent --location --output "$ALARM_TARBALL.md5" "$ALARM_TARBALL_MD5_URL"
if [ -f "$ALARM_TARBALL" ] && ! verify_md5_file "$ALARM_TARBALL" "$ALARM_TARBALL.md5" 2>/dev/null; then
	log "cached tarball is stale, re-downloading"
	rm -f "$ALARM_TARBALL"
fi
fetch "$ALARM_TARBALL_URL" "$ALARM_TARBALL"
verify_md5_file "$ALARM_TARBALL" "$ALARM_TARBALL.md5"

# 2. SSH key -------------------------------------------------------------------

if [ ! -f "$VM_SSH_KEY" ]; then
	log "generating SSH key $VM_SSH_KEY"
	ssh-keygen -q -t ed25519 -N '' -C "moltenarch build vm" -f "$VM_SSH_KEY"
fi

# 3. Disk, firmware variables and seed image ----------------------------------

if [ -f "$VM_DISK" ] && [ "$RECREATE" = false ]; then
	die "VM disk already exists at $VM_DISK. Use --recreate to start over."
fi
rm -f "$VM_DISK" "$VM_EFI_VARS" "$VM_SEED_IMAGE"

log "creating $VM_DISK_SIZE disk image"
qemu-img create -q -f qcow2 "$VM_DISK" "$VM_DISK_SIZE"
# The variable store must match the firmware image size (64 MiB); qemu-img
# is used because macOS has no truncate command.
qemu-img create -q -f raw "$VM_EFI_VARS" "$(stat -f %z "$EDK2_CODE")"

log "building seed image"
SEED_SOURCE="$(mktemp -d "${TMPDIR:-/tmp}/moltenarch-seed.XXXXXX")"
trap 'rm -rf "$SEED_SOURCE"' EXIT
cp "$ALARM_TARBALL" "$SEED_SOURCE/"
cp "$VM_DIR/bootstrap-alarm.sh" "$SEED_SOURCE/"
cp "$VM_SSH_KEY.pub" "$SEED_SOURCE/authorized_keys"
printf 'VM_HOSTNAME=%s\nALPINE_BRANCH=%s\n' "$VM_HOSTNAME" "$ALPINE_BRANCH" >"$SEED_SOURCE/bootstrap.conf"
# hdiutil writes a raw FAT32 filesystem (no partition table) when -layout NONE
# is given; QEMU attaches it as a plain virtio disk.
hdiutil create -quiet -fs "MS-DOS FAT32" -volname MOLTENSEED -layout NONE \
	-format UDRW -srcfolder "$SEED_SOURCE" "$VM_SEED_IMAGE.dmg"
mv "$VM_SEED_IMAGE.dmg" "$VM_SEED_IMAGE"

# 4. Bootstrap under QEMU ------------------------------------------------------

BOOTSTRAP_LOG="$STATE_DIR/bootstrap.log"
: >"$BOOTSTRAP_LOG"
log "booting Alpine to install Arch Linux ARM (log: $BOOTSTRAP_LOG)"

qemu_args=()
while IFS= read -r line; do qemu_args+=("$line"); done < <(qemu_base_args)
# shellcheck disable=SC2054  # commas are inside quoted QEMU option strings
qemu_args+=(
	-drive "if=virtio,format=raw,file=$VM_SEED_IMAGE"
	-drive "if=none,id=cd0,format=raw,media=cdrom,readonly=on,file=$ALPINE_ISO"
	-device virtio-scsi-pci
	-device scsi-cd,drive=cd0
)

"$VM_DIR/drive-bootstrap.expect" "$BOOTSTRAP_LOG" "$QEMU_BIN" "${qemu_args[@]}"

rm -f "$VM_SEED_IMAGE"
log "build VM created. Next: ./run-build-vm.sh, then ./provision-build-vm.sh"
