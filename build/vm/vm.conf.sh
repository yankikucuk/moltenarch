#!/usr/bin/env bash
# Shared configuration for the MoltenArch build VM scripts.
# shellcheck disable=SC2034  # variables are consumed by the sourcing scripts
#
# Every script in build/vm/ sources this file. Values can be overridden from
# the environment (for example `VM_MEMORY=16G ./run-build-vm.sh`). Paths are
# resolved relative to this file so the scripts work from any directory.
#
# The build VM is an aarch64 Arch Linux ARM system running under QEMU with the
# macOS Hypervisor framework (HVF). It is where mkarchiso and makepkg run,
# because both need a Linux host of the target architecture.

# Directory layout ----------------------------------------------------------

VM_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Downloaded artefacts that can be re-fetched at any time (git-ignored).
CACHE_DIR="${CACHE_DIR:-$VM_DIR/cache}"
# Mutable VM state: disk image, UEFI variable store, seed image (git-ignored).
STATE_DIR="${STATE_DIR:-$VM_DIR/state}"
# SSH key pair used to reach the VM as root (git-ignored).
KEYS_DIR="${KEYS_DIR:-$VM_DIR/keys}"

# Upstream inputs ------------------------------------------------------------

# Alpine Linux "virt" ISO: a 90 MB live system used only once, to partition the
# VM disk and unpack Arch Linux ARM onto it. Update the version and checksum
# together from https://dl-cdn.alpinelinux.org/alpine/latest-stable/releases/aarch64/latest-releases.yaml
ALPINE_VERSION="${ALPINE_VERSION:-3.24.2}"
ALPINE_BRANCH="v${ALPINE_VERSION%.*}"
ALPINE_ISO_NAME="alpine-virt-${ALPINE_VERSION}-aarch64.iso"
ALPINE_ISO_URL="https://dl-cdn.alpinelinux.org/alpine/${ALPINE_BRANCH}/releases/aarch64/${ALPINE_ISO_NAME}"
ALPINE_ISO_SHA256="${ALPINE_ISO_SHA256:-a57ba668b5f6b17a670fcf8e799d5d7fe43766ed086d6ce2927b0625bf43dbf6}"

# Arch Linux ARM generic aarch64 root filesystem. The project publishes an md5
# next to the tarball; that is the only checksum they offer.
ALARM_TARBALL_NAME="ArchLinuxARM-aarch64-latest.tar.gz"
ALARM_TARBALL_URL="http://os.archlinuxarm.org/os/${ALARM_TARBALL_NAME}"
ALARM_TARBALL_MD5_URL="${ALARM_TARBALL_URL}.md5"

# QEMU ------------------------------------------------------------------------

QEMU_BIN="${QEMU_BIN:-qemu-system-aarch64}"
# UEFI firmware shipped with the Homebrew QEMU package.
EDK2_CODE="${EDK2_CODE:-/opt/homebrew/share/qemu/edk2-aarch64-code.fd}"

VM_NAME="moltenarch-build"
VM_CPUS="${VM_CPUS:-6}"
VM_MEMORY="${VM_MEMORY:-8G}"
VM_DISK_SIZE="${VM_DISK_SIZE:-64G}"
# Host port forwarded to the VM's SSH port; only bound on localhost.
VM_SSH_PORT="${VM_SSH_PORT:-2222}"

VM_DISK="$STATE_DIR/${VM_NAME}.qcow2"
VM_EFI_VARS="$STATE_DIR/efi-vars.fd"
VM_SEED_IMAGE="$STATE_DIR/seed.img"
VM_SSH_KEY="$KEYS_DIR/${VM_NAME}_ed25519"

# Guest ------------------------------------------------------------------------

VM_HOSTNAME="moltenarch-build"

# Helpers ----------------------------------------------------------------------

# Print a timestamped progress line to stderr.
log() {
	printf '[%s] %s\n' "$(date '+%H:%M:%S')" "$*" >&2
}

# Abort with a message and a non-zero exit code.
die() {
	log "error: $*"
	exit 1
}

# Ensure a command exists on PATH, otherwise abort with an install hint.
require_command() {
	command -v "$1" >/dev/null 2>&1 || die "missing command '$1'. $2"
}

# Base QEMU argument list shared by the bootstrap and the normal run.
# Extra device arguments are appended by the caller.
qemu_base_args() {
	printf '%s\n' \
		-machine virt,accel=hvf,highmem=on \
		-cpu host \
		-smp "$VM_CPUS" \
		-m "$VM_MEMORY" \
		-drive "if=pflash,format=raw,readonly=on,file=$EDK2_CODE" \
		-drive "if=pflash,format=raw,file=$VM_EFI_VARS" \
		-drive "if=virtio,format=qcow2,file=$VM_DISK" \
		-device virtio-rng-pci \
		-netdev "user,id=net0,hostfwd=tcp:127.0.0.1:${VM_SSH_PORT}-:22" \
		-device virtio-net-pci,netdev=net0 \
		-nographic
}
