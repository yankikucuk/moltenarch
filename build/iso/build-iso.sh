#!/usr/bin/env bash
# Builds the MoltenArch ISO with mkarchiso.
#
# Runs INSIDE the aarch64 build VM as root (mkarchiso needs root for pacstrap
# and file ownership). From the Mac use build-iso-in-vm.sh, which syncs the
# repository, runs this script over SSH and copies the ISO back. mkarchiso is
# the vendored copy in ./archiso (see archiso/README.md).
#
# Usage: build-iso.sh [profile dir] [output dir]
#   profile dir  defaults to ./profile next to this script
#   output dir   defaults to ./out next to this script
#
# The work directory is recreated on every run so that a build never reuses a
# stale pacstrap tree; package downloads stay cached by pacman.

set -euo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROFILE_DIR="${1:-$ISO_DIR/profile}"
OUTPUT_DIR="${2:-$ISO_DIR/out}"
# Kept outside the repository so rsync --delete never removes it mid-build.
WORK_DIR="${WORK_DIR:-/var/tmp/moltenarch-iso-work}"

log() {
	printf '[%s] %s\n' "$(date '+%H:%M:%S')" "$*" >&2
}

[ "$(id -u)" -eq 0 ] || { log "must run as root"; exit 1; }
[ "$(uname -m)" = "aarch64" ] || { log "must run on an aarch64 host, this is $(uname -m)"; exit 1; }
MKARCHISO="$ISO_DIR/archiso/mkarchiso"
[ -x "$MKARCHISO" ] || { log "vendored mkarchiso missing at $MKARCHISO"; exit 1; }
[ -f "$PROFILE_DIR/profiledef.sh" ] || { log "no profiledef.sh in $PROFILE_DIR"; exit 1; }

rm -rf "$WORK_DIR"
mkdir -p "$WORK_DIR" "$OUTPUT_DIR"

# mkarchiso installs from the host's package cache when a file of the same
# name is there. MoltenArch packages are rebuilt often without a version
# bump during development, so drop cached copies and let pacstrap fetch the
# fresh ones from the local repository.
rm -f /var/cache/pacman/pkg/moltenarch-*

log "building ISO from $PROFILE_DIR"
"$MKARCHISO" -v -w "$WORK_DIR" -o "$OUTPUT_DIR" "$PROFILE_DIR"

log "done:"
ls -lh "$OUTPUT_DIR"/*.iso
