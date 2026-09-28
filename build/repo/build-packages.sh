#!/usr/bin/env bash
# Builds every MoltenArch package and publishes the local pacman repository.
#
# Runs INSIDE the build VM. makepkg refuses to run as root, so the packages
# are built as the unprivileged `builder` user (created by
# provision-build-vm.sh); this script may be started as root or as builder.
# From the Mac use build-packages-in-vm.sh.
#
# Usage: build-packages.sh [packages dir] [output dir] [package name...]
#   packages dir  defaults to ../../packages relative to this script
#   output dir    defaults to ./out next to this script
#   package names limit the build to those directories; default is all
#
# Output: <output dir>/moltenarch.db.tar.gz plus the *.pkg.tar.zst files, a
# repository that pacman can use with `Server = file://<output dir>`.
#
# Every package and the repository database are signed with the MoltenArch
# packaging key (fingerprint in packages/moltenarch-keyring/files/
# moltenarch-trusted); provisioning imports the secret key for the builder.
#
# Packages are built in dependency order: a package that depends on another
# moltenarch-* package waits until that one is in the repository, and the
# repository database is refreshed after every build so makepkg --syncdeps can
# install it. The VM's /etc/pacman.conf lists this repository (provisioning
# adds the entry).

set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Leave whatever directory the caller was in (an SSH session starts in /root,
# which the build user cannot enter; find and repo-add would fail to return).
cd "$REPO_DIR"
PACKAGES_DIR="${1:-$(cd "$REPO_DIR/../../packages" && pwd)}"
OUTPUT_DIR="${2:-$REPO_DIR/out}"
shift $(( $# > 2 ? 2 : $# )) || true
SELECTED=("$@")
REPO_NAME="moltenarch"
BUILD_USER="builder"
SIGNING_KEY="$(cut -d: -f1 "$REPO_DIR/../../packages/moltenarch-keyring/files/moltenarch-trusted")"

log() {
	printf '[%s] %s\n' "$(date '+%H:%M:%S')" "$*" >&2
}

[ "$(uname -m)" = "aarch64" ] || { log "must run on an aarch64 host, this is $(uname -m)"; exit 1; }
id "$BUILD_USER" >/dev/null 2>&1 || { log "user '$BUILD_USER' missing; run provision-build-vm.sh"; exit 1; }
[ -n "$SIGNING_KEY" ] || { log "no signing key fingerprint in packages/moltenarch-keyring"; exit 1; }

# Re-exec as the build user when started as root; the repository tree must be
# writable by that user, which provision-build-vm.sh guarantees.
if [ "$(id -u)" -eq 0 ]; then
	exec sudo -u "$BUILD_USER" -- "$0" "$PACKAGES_DIR" "$OUTPUT_DIR" "${SELECTED[@]}"
fi

mkdir -p "$OUTPUT_DIR"

package_dirs=()
if [ ${#SELECTED[@]} -gt 0 ]; then
	for name in "${SELECTED[@]}"; do
		package_dirs+=("$PACKAGES_DIR/$name")
	done
else
	while IFS= read -r pkgbuild; do
		package_dirs+=("$(dirname "$pkgbuild")")
	done < <(find "$PACKAGES_DIR" -mindepth 2 -maxdepth 2 -name PKGBUILD | sort)
fi
[ ${#package_dirs[@]} -gt 0 ] || { log "no PKGBUILD found under $PACKAGES_DIR"; exit 1; }

# Names of the moltenarch-* packages a PKGBUILD depends on (runtime or build).
package_dependencies() {
	bash -c 'source "$1/PKGBUILD"; printf "%s\n" "${depends[@]}" "${makedepends[@]}"' _ "$1" 2>/dev/null \
		| sed 's/[<>=].*//' | grep '^moltenarch-' || true
}

# pacman needs a database file even before the first package exists.
ensure_repository_database() {
	if [ ! -e "$OUTPUT_DIR/$REPO_NAME.db.tar.gz" ]; then
		tar -czf "$OUTPUT_DIR/$REPO_NAME.db.tar.gz" --files-from /dev/null
		ln -sf "$REPO_NAME.db.tar.gz" "$OUTPUT_DIR/$REPO_NAME.db"
	fi
}

refresh_repository() {
	repo-add --quiet --remove --sign --key "$SIGNING_KEY" "$OUTPUT_DIR/$REPO_NAME.db.tar.gz" "$@"
	sudo pacman -Sy --noconfirm >/dev/null
}

build_package() {
	local package_dir="$1"
	log "building $(basename "$package_dir")"
	# --syncdeps installs missing dependencies with sudo (passwordless for
	# builder, pacman only). --cleanbuild and --force keep rebuilds honest.
	( cd "$package_dir" && PKGDEST="$OUTPUT_DIR" makepkg --syncdeps --noconfirm --cleanbuild --force --clean --sign --key "$SIGNING_KEY" )
	local built=()
	while IFS= read -r file; do built+=("$file"); done < <(cd "$package_dir" && PKGDEST="$OUTPUT_DIR" makepkg --packagelist)
	refresh_repository "${built[@]}"
}

gpg --list-secret-keys "$SIGNING_KEY" >/dev/null 2>&1 || { log "signing key $SIGNING_KEY is not in $BUILD_USER's keyring; run provision-build-vm.sh"; exit 1; }
ensure_repository_database
sudo pacman -Sy --noconfirm >/dev/null

# Dependency-ordered build: repeat passes until every package is built.
declare -A built_names=()
remaining=("${package_dirs[@]}")
while [ ${#remaining[@]} -gt 0 ]; do
	progressed=false
	next_round=()
	for package_dir in "${remaining[@]}"; do
		[ -f "$package_dir/PKGBUILD" ] || { log "no PKGBUILD in $package_dir"; exit 1; }
		ready=true
		while IFS= read -r dependency; do
			[ -z "$dependency" ] && continue
			# A dependency that is not part of this build must already be in the repository.
			if [ -z "${built_names[$dependency]:-}" ] && [ -d "$PACKAGES_DIR/$dependency" ] && [[ " ${remaining[*]} " == *" $PACKAGES_DIR/$dependency "* ]]; then
				ready=false
			fi
		done < <(package_dependencies "$package_dir")
		if [ "$ready" = true ]; then
			build_package "$package_dir"
			built_names["$(basename "$package_dir")"]=1
			progressed=true
		else
			next_round+=("$package_dir")
		fi
	done
	remaining=("${next_round[@]+"${next_round[@]}"}")
	if [ "$progressed" = false ]; then
		log "dependency cycle or missing package among: ${remaining[*]}"
		exit 1
	fi
done

log "repository ready in $OUTPUT_DIR:"
find "$OUTPUT_DIR" -maxdepth 1 -name "*.pkg.tar.*" -exec basename {} \;
