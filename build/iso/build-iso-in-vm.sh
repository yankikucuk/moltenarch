#!/usr/bin/env bash
# Builds the ISO inside the build VM from the Mac and copies it back.
#
# Steps: sync the repository into the VM, run build-iso.sh there, fetch the
# resulting ISO into build/iso/out/ on the Mac. The VM must be running
# (run-build-vm.sh --daemon) and provisioned (provision-build-vm.sh).
#
# Usage: build-iso-in-vm.sh

set -euo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VM_DIR="$ISO_DIR/../vm"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$VM_DIR/vm.conf.sh"

REPO_ROOT="$(cd "$ISO_DIR/../.." && pwd)"
GUEST_REPO="/srv/moltenarch"
OUTPUT_DIR="$ISO_DIR/out"

# ssh takes the port as -p, scp as -P; everything else is shared.
SSH_COMMON_OPTIONS="-i $VM_SSH_KEY -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR"

log "syncing repository into the VM"
rsync -az --delete \
	--exclude '/build/vm/cache' --exclude '/build/vm/state' --exclude '/build/vm/keys' \
	--exclude '/build/iso/out' --exclude '/.git' \
	-e "ssh $SSH_COMMON_OPTIONS -p $VM_SSH_PORT" "$REPO_ROOT/" "root@localhost:$GUEST_REPO/"

log "building (this takes several minutes; output follows)"
# MOLTENARCH_VERSION (set by make-release.sh) names the ISO after the release.
"$VM_DIR/ssh-build-vm.sh" "MOLTENARCH_VERSION='${MOLTENARCH_VERSION:-}' bash $GUEST_REPO/build/iso/build-iso.sh $GUEST_REPO/build/iso/profile $GUEST_REPO/build/iso/out"

log "fetching ISO"
mkdir -p "$OUTPUT_DIR"
# rsync keeps the build time of each ISO (scp stamped every copied file
# with the copy time, so the test scripts' "newest ISO" could pick an
# older build) and skips the ISOs already fetched.
rsync -at --include='*.iso' --exclude='*' \
	-e "ssh $SSH_COMMON_OPTIONS -p $VM_SSH_PORT" "root@localhost:$GUEST_REPO/build/iso/out/" "$OUTPUT_DIR/"
find "$OUTPUT_DIR" -maxdepth 1 -name "*.iso" -exec ls -lht {} + | head -3
