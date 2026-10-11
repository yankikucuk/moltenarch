# 10. Releases are produced by one script; the ISO carries the package repository

Date: 2026-10-10. Status: accepted.

## Context

Until now an ISO was whatever the last development build produced, tests
were run by hand one after another, and installed systems had no usable
`[moltenarch]` repository: the live system's `pacman.conf` listed none, so
MoltenArch packages could neither be reinstalled nor updated after
installation. The project has no public mirror and the GitHub repository is
private, so a classic HTTP mirror is not available yet.

## Decision

1. `build/release/make-release.sh <version>` is the only way a release is
   made. It builds every package and the ISO (named after the version through
   `MOLTENARCH_VERSION`), runs the QEMU test matrix
   (`build/iso/run-all-tests.sh`), writes `SHA256SUMS`, signs the ISO and the
   checksums with Yankı's GPG key, collects release notes from the git log,
   and with `--publish` creates a signed tag and a draft GitHub release. The
   draft is published by hand.
2. The test matrix is one command with a written report; a release ships
   only when every test passes.
3. Every ISO carries a snapshot of the `[moltenarch]` repository at
   `/var/lib/moltenarch/repo`. The live system and installed systems get a
   `pacman.conf` with the repository included through
   `/etc/pacman.d/moltenarch-mirrorlist`, whose first entry is that local
   path. A public mirror is added above it when one exists.
4. Two keys: the package signing key (build VM, ADR 9) and the release
   signing key (Yankı's own, on the Mac). They are never the same key.

## Consequences

- A release is reproducible from a tag plus the build VM; the steps are
  code, not a checklist.
- The ISO grows by the repository size (about 25 MB at the time of writing).
- Installed systems work offline for MoltenArch packages and gain a mirror
  by editing one file; the release notes tell users where it is.
- Publishing remains a deliberate manual click on GitHub, in line with
  decision 14/17 (nothing goes public without Yankı).
