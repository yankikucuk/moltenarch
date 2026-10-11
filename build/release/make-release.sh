#!/usr/bin/env bash
# Produces a MoltenArch release from a clean checkout: packages, ISO, test
# matrix, checksums, signatures and release notes, optionally tagged and
# uploaded to GitHub as a draft release.
#
# Usage: make-release.sh <version> [--quick] [--skip-build] [--skip-tests] [--publish]
#   version       the release number, YYYY.MM.DD or YYYY.MM.DD.N (ISO name,
#                 git tag v<version>, release title)
#   --quick       run the quick test matrix instead of the full one
#   --skip-build  reuse the packages and ISO already in build/*/out
#   --skip-tests  do not run the test matrix (never for a real release)
#   --publish     create the signed tag, push it and open a DRAFT GitHub
#                 release with the assets; without it everything stays local
#
# Output: build/release/out/<version>/ with the ISO, <iso>.sig, SHA256SUMS,
# SHA256SUMS.sig, RELEASE_NOTES.md, the package list and the test report.
#
# Needs: the build VM running (build/vm/run-build-vm.sh --daemon), gpg with
# RELEASE_SIGNING_KEY from release.conf, and gh logged in for --publish.
# Settings live in release.conf next to this script; see docs/release.md.

set -euo pipefail

RELEASE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$RELEASE_DIR/../.." && pwd)"
ISO_DIR="$REPO_ROOT/build/iso"
PACKAGES_OUT="$REPO_ROOT/build/repo/out"
# shellcheck source=release.conf
source "$RELEASE_DIR/release.conf"

log() {
	printf '[%s] %s\n' "$(date '+%H:%M:%S')" "$*" >&2
}

die() {
	log "error: $*"
	exit 1
}

usage() {
	sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

VERSION=""
QUICK=false
SKIP_BUILD=false
SKIP_TESTS=false
PUBLISH=false
for argument in "$@"; do
	case "$argument" in
		--quick) QUICK=true ;;
		--skip-build) SKIP_BUILD=true ;;
		--skip-tests) SKIP_TESTS=true ;;
		--publish) PUBLISH=true ;;
		-h|--help) usage; exit 0 ;;
		-*) die "unknown option $argument" ;;
		*) VERSION="$argument" ;;
	esac
done
[[ -n "$VERSION" ]] || { usage; exit 1; }
[[ "$VERSION" =~ ^[0-9]{4}\.[0-9]{2}\.[0-9]{2}(\.[0-9]+)?$ ]] || die "version must look like 2026.10.10 or 2026.10.10.1"
TAG="v$VERSION"
OUTPUT_DIR="$RELEASE_DIR/out/$VERSION"

# Preconditions ---------------------------------------------------------------

cd "$REPO_ROOT"
[[ -z "$(git status --porcelain)" ]] || die "the working tree is not clean; commit or stash first"
"$REPO_ROOT/build/lint.sh" || die "lint failed; fix the findings first"
! git rev-parse -q --verify "refs/tags/$TAG" >/dev/null || die "tag $TAG already exists"
gpg --list-secret-keys "$RELEASE_SIGNING_KEY" >/dev/null 2>&1 || die "release signing key $RELEASE_SIGNING_KEY is not in the local GPG keyring"
if [[ "$PUBLISH" = true ]]; then
	gh auth status >/dev/null 2>&1 || die "gh is not logged in"
fi
if [[ "$SKIP_BUILD" = false ]]; then
	"$REPO_ROOT/build/vm/ssh-build-vm.sh" true >/dev/null 2>&1 || die "the build VM is not reachable; start it with build/vm/run-build-vm.sh --daemon"
fi

# Build -------------------------------------------------------------------------

if [[ "$SKIP_BUILD" = false ]]; then
	log "building every package"
	"$REPO_ROOT/build/repo/build-packages-in-vm.sh" >"$RELEASE_DIR/build-packages.log" 2>&1 || die "package build failed, see build/release/build-packages.log"
	log "building the ISO as $VERSION"
	MOLTENARCH_VERSION="$VERSION" "$ISO_DIR/build-iso-in-vm.sh" >"$RELEASE_DIR/build-iso.log" 2>&1 || die "ISO build failed, see build/release/build-iso.log"
fi
ISO_FILE="$ISO_DIR/out/moltenarch-$VERSION-aarch64.iso"
[[ -f "$ISO_FILE" ]] || die "expected ISO not found: $ISO_FILE"

# Test ---------------------------------------------------------------------------

if [[ "$SKIP_TESTS" = false ]]; then
	log "running the $([[ "$QUICK" = true ]] && echo quick || echo full) test matrix"
	test_options=()
	[[ "$QUICK" = true ]] && test_options+=(--quick)
	# ${test_options[@]+...}: an empty array is an unbound variable for macOS bash 3.2.
	"$ISO_DIR/run-all-tests.sh" "$ISO_FILE" ${test_options[@]+"${test_options[@]}"} || die "the test matrix failed; see build/iso/out/test/report/"
fi

# Assemble ----------------------------------------------------------------------

rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"
cp "$ISO_FILE" "$OUTPUT_DIR/"
ISO_NAME="$(basename "$ISO_FILE")"
[[ -f "$ISO_DIR/out/test/report/report.md" ]] && cp "$ISO_DIR/out/test/report/report.md" "$OUTPUT_DIR/TEST_REPORT.md"

# Package list from the repository database: "name version" per package.
if [[ -f "$PACKAGES_OUT/moltenarch.db.tar.gz" ]]; then
	tar -tzf "$PACKAGES_OUT/moltenarch.db.tar.gz" | grep '/$' | sed 's#/$##' |
		sed -E 's/^(.*)-([^-]+-[^-]+)$/\1 \2/' | sort >"$OUTPUT_DIR/PACKAGES.txt"
fi

previous_tag="$(git describe --tags --abbrev=0 2>/dev/null || true)"
{
	echo "# MoltenArch $VERSION"
	echo
	echo "Arch Linux ARM based, arm64 (generic UEFI). Make some wonders."
	echo
	echo "## Install"
	echo
	echo "Write \`$ISO_NAME\` to a USB stick or attach it to a virtual machine, boot"
	echo "it through UEFI and follow the welcome window. The user guide is in"
	echo "\`docs/user/\` of the repository."
	echo
	echo "## Verify"
	echo
	echo '```sh'
	echo "sha256sum -c SHA256SUMS"
	echo "gpg --verify SHA256SUMS.sig SHA256SUMS"
	echo "gpg --verify $ISO_NAME.sig $ISO_NAME"
	echo '```'
	echo
	echo "Signed with GPG key \`$RELEASE_SIGNING_KEY\`."
	echo
	echo "## Packages"
	echo
	echo "The ISO carries the \`[moltenarch]\` repository snapshot under"
	echo "\`/var/lib/moltenarch/repo\`; installed systems use it offline."
	if [[ -n "$PACKAGE_MIRROR_URL" ]]; then
		echo "Public mirror: \`$PACKAGE_MIRROR_URL\` (add it to"
		echo "\`/etc/pacman.d/moltenarch-mirrorlist\`)."
	else
		echo "No public mirror yet."
	fi
	echo
	if [[ -f "$OUTPUT_DIR/PACKAGES.txt" ]]; then
		sed 's/^/- /' "$OUTPUT_DIR/PACKAGES.txt"
		echo
	fi
	echo "## Changes"
	echo
	if [[ -n "$previous_tag" ]]; then
		echo "Since $previous_tag:"
		echo
		git log --no-merges --format='- %s' "$previous_tag..HEAD"
	else
		echo "First release. $(git rev-list --count HEAD) commits on main."
	fi
	echo
	if [[ -f "$OUTPUT_DIR/TEST_REPORT.md" ]]; then
		echo "## Tests"
		echo
		sed -n '/^| Test/,/^$/p' "$OUTPUT_DIR/TEST_REPORT.md"
	fi
} >"$OUTPUT_DIR/RELEASE_NOTES.md"

# Checksums and signatures ---------------------------------------------------------

log "signing with $RELEASE_SIGNING_KEY"
(
	cd "$OUTPUT_DIR"
	shasum -a 256 "$ISO_NAME" >SHA256SUMS
	gpg --batch --yes --local-user "$RELEASE_SIGNING_KEY" --detach-sign --armor --output "$ISO_NAME.sig" "$ISO_NAME"
	gpg --batch --yes --local-user "$RELEASE_SIGNING_KEY" --detach-sign --armor --output SHA256SUMS.sig SHA256SUMS
	gpg --verify "$ISO_NAME.sig" "$ISO_NAME" 2>/dev/null
	gpg --verify SHA256SUMS.sig SHA256SUMS 2>/dev/null
)
log "release assembled in $OUTPUT_DIR"
ls -lh "$OUTPUT_DIR"

# Publish --------------------------------------------------------------------------

if [[ "$PUBLISH" = false ]]; then
	log "not published (no --publish): nothing was tagged or uploaded"
	exit 0
fi
log "tagging $TAG"
git tag --sign --local-user "$RELEASE_SIGNING_KEY" -m "MoltenArch $VERSION" "$TAG"
git push origin "$TAG"
log "creating the draft release on $GITHUB_REPOSITORY"
gh release create "$TAG" --repo "$GITHUB_REPOSITORY" --draft --title "MoltenArch $VERSION" \
	--notes-file "$OUTPUT_DIR/RELEASE_NOTES.md"
# Assets go up one by one with retries: the ISO is large and GitHub's
# upload endpoint has timed out on inactivity before.
for asset in "$ISO_NAME" "$ISO_NAME.sig" SHA256SUMS SHA256SUMS.sig PACKAGES.txt TEST_REPORT.md; do
	uploaded=false
	for attempt in 1 2 3; do
		if gh release upload "$TAG" --repo "$GITHUB_REPOSITORY" --clobber "$OUTPUT_DIR/$asset"; then
			uploaded=true
			break
		fi
		log "upload of $asset failed (attempt $attempt), retrying"
		sleep 15
	done
	[[ "$uploaded" = true ]] || die "could not upload $asset; the draft release exists, upload it by hand with gh release upload"
done
log "draft release created with its assets; review it on GitHub before publishing"
