#!/usr/bin/env bash
# Installs the build tooling inside a running build VM over SSH.
#
# Run after create-build-vm.sh and run-build-vm.sh. Idempotent: every step
# checks its own result, so re-running only updates what changed.
#
# What it installs:
#   - a full system update
#   - base-devel, git, and the archiso runtime dependencies
#   - a checkout of this repository at /root/moltenarch, synced from the Mac
#     with rsync (the VM has no GitHub credentials on purpose)

set -euo pipefail

# shellcheck source-path=SCRIPTDIR
# shellcheck source=vm.conf.sh
source "$(dirname "${BASH_SOURCE[0]}")/vm.conf.sh"

REPO_ROOT="$(cd "$VM_DIR/../.." && pwd)"
GUEST_REPO="/root/moltenarch"

ssh_vm() {
	"$VM_DIR/ssh-build-vm.sh" "$@"
}

require_command rsync "Install with: brew install rsync"

log "waiting for SSH"
ssh_vm --wait

log "waiting for the first-boot service (pacman keyring)"
# shellcheck disable=SC2016  # the loop is meant to expand on the guest
ssh_vm 'for _ in $(seq 1 120); do [ -f /var/lib/moltenarch-firstboot.done ] && exit 0; sleep 5; done; echo "first-boot did not finish" >&2; journalctl -u moltenarch-firstboot --no-pager >&2; exit 1'

log "updating the system"
ssh_vm 'pacman -Syu --noconfirm --needed'

log "installing build dependencies"
# archiso needs these at build time; the package itself is carried in-repo.
ssh_vm 'pacman -S --noconfirm --needed \
	base-devel git rsync \
	arch-install-scripts dosfstools e2fsprogs erofs-utils libarchive libisoburn mtools squashfs-tools \
	grub openssl python \
	pacman-contrib devtools-alarm'

log "syncing repository to $GUEST_REPO"
rsync -az --delete \
	--exclude '/build/vm/cache' --exclude '/build/vm/state' --exclude '/build/vm/keys' \
	--exclude '/.git' \
	-e "ssh -i $VM_SSH_KEY -p $VM_SSH_PORT -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR" \
	"$REPO_ROOT/" "root@localhost:$GUEST_REPO/"

# A kernel upgrade leaves the VM running an old kernel whose modules are gone,
# which breaks loop and filesystem mounts during an ISO build. Reboot once.
running_kernel="$(ssh_vm 'uname -r')"
installed_kernel="$(ssh_vm 'find /usr/lib/modules -mindepth 1 -maxdepth 1 -type d -exec basename {} \; | sort -V | tail -1')"
if [ "$running_kernel" != "$installed_kernel" ]; then
	log "kernel changed ($running_kernel -> $installed_kernel), rebooting the VM"
	ssh_vm 'systemctl reboot' || true
	sleep 10
	ssh_vm --wait
fi

log "provisioned. Versions:"
ssh_vm 'uname -r; pacman -Q linux-aarch64 systemd git'
