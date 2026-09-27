#!/usr/bin/env bash
# Builds the packages inside the build VM from the Mac.
#
# Syncs the repository into the VM, runs build-packages.sh there and copies
# the resulting repository (database and packages) back to build/repo/out/.
# The VM must be running (run-build-vm.sh --daemon) and provisioned.
#
# Usage: build-packages-in-vm.sh [package name...]

set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VM_DIR="$REPO_DIR/../vm"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$VM_DIR/vm.conf.sh"

REPO_ROOT="$(cd "$REPO_DIR/../.." && pwd)"
GUEST_REPO="/srv/moltenarch"
OUTPUT_DIR="$REPO_DIR/out"
SSH_COMMON_OPTIONS="-i $VM_SSH_KEY -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR"

log "syncing repository into the VM"
rsync -az --delete \
	--exclude '/build/vm/cache' --exclude '/build/vm/state' --exclude '/build/vm/keys' \
	--exclude '/build/iso/out' --exclude '/build/repo/out' --exclude '/.git' \
	-e "ssh $SSH_COMMON_OPTIONS -p $VM_SSH_PORT" "$REPO_ROOT/" "root@localhost:$GUEST_REPO/"

log "building packages"
"$VM_DIR/ssh-build-vm.sh" "chown -R builder:builder $GUEST_REPO && bash $GUEST_REPO/build/repo/build-packages.sh $GUEST_REPO/packages $GUEST_REPO/build/repo/out $*"

log "fetching repository"
mkdir -p "$OUTPUT_DIR"
rsync -az --delete -e "ssh $SSH_COMMON_OPTIONS -p $VM_SSH_PORT" "root@localhost:$GUEST_REPO/build/repo/out/" "$OUTPUT_DIR/"
ls -1 "$OUTPUT_DIR"
