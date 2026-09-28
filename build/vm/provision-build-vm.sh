#!/usr/bin/env bash
# Installs the build tooling inside a running build VM over SSH.
#
# Run after create-build-vm.sh and run-build-vm.sh. Idempotent: every step
# checks its own result, so re-running only updates what changed.
#
# What it installs:
#   - a full system update
#   - base-devel, git, and the archiso runtime dependencies
#   - a checkout of this repository at /srv/moltenarch, synced from the Mac
#     with rsync (the VM has no GitHub credentials on purpose)

set -euo pipefail

# shellcheck source-path=SCRIPTDIR
# shellcheck source=vm.conf.sh
source "$(dirname "${BASH_SOURCE[0]}")/vm.conf.sh"

REPO_ROOT="$(cd "$VM_DIR/../.." && pwd)"
# Outside /root so the unprivileged package builder can read and write it.
GUEST_REPO="/srv/moltenarch"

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

log "creating the unprivileged package build user"
# makepkg refuses to run as root; builder may run pacman through sudo without
# a password so that --syncdeps can install build dependencies.
ssh_vm 'id builder >/dev/null 2>&1 || useradd -m -s /bin/bash builder
	install -m 440 /dev/stdin /etc/sudoers.d/10-builder <<SUDOERS
builder ALL=(ALL) NOPASSWD: /usr/bin/pacman
SUDOERS
	visudo -c -q'

log "registering the local moltenarch repository with pacman"
# build-packages.sh refreshes this repository after every package so that
# makepkg --syncdeps can install moltenarch-* dependencies.
ssh_vm "grep -q '^\[moltenarch\]' /etc/pacman.conf || printf '\n[moltenarch]\nSigLevel = Optional TrustAll\nServer = file://%s/build/repo/out\n' '$GUEST_REPO' >>/etc/pacman.conf
	install -d -o builder -g builder '$GUEST_REPO/build/repo/out'
	[ -e '$GUEST_REPO/build/repo/out/moltenarch.db.tar.gz' ] || { sudo -u builder tar -czf '$GUEST_REPO/build/repo/out/moltenarch.db.tar.gz' --files-from /dev/null; ln -sf moltenarch.db.tar.gz '$GUEST_REPO/build/repo/out/moltenarch.db'; }"

log "installing the package signing key"
# The secret key (build/vm/keys, git-ignored) signs packages as the builder
# user; pacman on the VM trusts the public key so signed packages install.
SIGNING_SECRET="$VM_DIR/keys/moltenarch-packages.secret.asc"
SIGNING_FINGERPRINT="$(cut -d: -f1 "$REPO_ROOT/packages/moltenarch-keyring/files/moltenarch-trusted")"
[ -f "$SIGNING_SECRET" ] || die "no signing key at $SIGNING_SECRET (see docs/adr/0009-local-package-repository.md)"
scp -q -i "$VM_SSH_KEY" -P "$VM_SSH_PORT" -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR \
	"$SIGNING_SECRET" "root@localhost:/tmp/moltenarch-packages.secret.asc"
ssh_vm "install -d -m 700 -o builder -g builder /home/builder/.gnupg
	chown builder:builder /tmp/moltenarch-packages.secret.asc
	sudo -u builder -H gpg --batch --quiet --import /tmp/moltenarch-packages.secret.asc
	printf '%s:6:\\n' '$SIGNING_FINGERPRINT' | sudo -u builder -H gpg --batch --quiet --import-ownertrust
	rm -f /tmp/moltenarch-packages.secret.asc
	sudo -u builder -H gpg --batch --export '$SIGNING_FINGERPRINT' > /tmp/moltenarch-packages.pub.gpg
	pacman-key --add /tmp/moltenarch-packages.pub.gpg >/dev/null 2>&1
	pacman-key --lsign-key '$SIGNING_FINGERPRINT' >/dev/null 2>&1
	rm -f /tmp/moltenarch-packages.pub.gpg
	sed -i 's/^SigLevel = Optional TrustAll$/SigLevel = Required DatabaseOptional/' /etc/pacman.conf"

log "installing package build dependencies"
ssh_vm 'pacman -S --noconfirm --needed librsvg imagemagick'

log "syncing repository to $GUEST_REPO"
rsync -az --delete \
	--exclude '/build/vm/cache' --exclude '/build/vm/state' --exclude '/build/vm/keys' \
	--exclude '/build/iso/out' --exclude '/build/repo/out' --exclude '/.git' \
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

ssh_vm "chown -R builder:builder $GUEST_REPO"

log "provisioned. Versions:"
ssh_vm 'uname -r; pacman -Q linux-aarch64 systemd git'
