# Releasing MoltenArch

A release is a tested ISO with a version number, checksums and signatures,
published as a GitHub release. One script does it; this page says what it
does, what it needs and what is still manual.

## Versions

Releases are dated: `2026.10.10`, with a `.1`, `.2` suffix for a second
release on the same day. The version names the ISO
(`moltenarch-2026.10.10-aarch64.iso`), the git tag (`v2026.10.10`) and the
GitHub release. Development builds keep the build date as their version.

## The script

```sh
cd build/release
./make-release.sh 2026.10.10            # build, full test matrix, assemble and sign
./make-release.sh 2026.10.10 --quick    # same with the short test matrix
./make-release.sh 2026.10.10 --publish  # also tag, push the tag, draft the GitHub release
```

Steps, in order:

1. **Preconditions.** Clean working tree, no existing tag, the release key
   in the local GPG keyring, the build VM reachable, `gh` logged in when
   publishing.
2. **Build.** Every package (`build/repo/build-packages-in-vm.sh`), then the
   ISO with `MOLTENARCH_VERSION` set so the profile names it after the
   release (`build/iso/build-iso-in-vm.sh`).
3. **Test.** `build/iso/run-all-tests.sh` on that ISO: boot test, theme
   tours in the three sessions, plain, encrypted and partition-reuse
   installs. A failure stops the release. `--quick` runs the three fastest
   tests for a rehearsal; a real release uses the full matrix.
4. **Assemble.** `build/release/out/<version>/` gets the ISO, `SHA256SUMS`,
   detached ASCII signatures of both (`.sig`), `PACKAGES.txt` from the
   repository database, the test report and `RELEASE_NOTES.md` (install and
   verification instructions, package list, commits since the previous tag,
   test table).
5. **Publish** (only with `--publish`). A signed tag `v<version>`, pushed
   to the repository, and a *draft* GitHub release holding the assets. The
   draft is reviewed and published by hand on GitHub; the script never
   publishes directly.

Settings are in `build/release/release.conf`.

## Keys

Two keys are involved and they stay apart:

- The **package signing key** lives in the build VM and signs every package
  and the repository database (`docs/build-environment.md`, ADR 9). Its
  public part ships in `moltenarch-keyring`, so installed systems verify
  packages with it.
- The **release signing key** is Yankı's own GPG key on the Mac
  (`RELEASE_SIGNING_KEY` in `release.conf`). It signs the tag, the ISO and
  `SHA256SUMS`. Users verify a download with
  `gpg --verify SHA256SUMS.sig SHA256SUMS` after importing the public key.

The package signing key is still the development key; swapping it for a
key Yankı controls is a matter of regenerating `moltenarch-keyring` and
re-provisioning the VM, as ADR 9 describes.

## The package repository on the ISO

Installed systems need the `[moltenarch]` repository to update or reinstall
MoltenArch packages. There is no public mirror yet, so every ISO carries a
snapshot of the repository under `/var/lib/moltenarch/repo`; the installer
copies it along with the rest of the system and
`/etc/pacman.d/moltenarch-mirrorlist` points at it. `pacman -Syu` therefore
works offline for the MoltenArch packages and online for Arch Linux ARM.

When a mirror exists, set `PACKAGE_MIRROR_URL` in `release.conf` (it goes
into the release notes) and add a `Server = ...` line above the local one in
the mirrorlist shipped by the profile. The snapshot stays as the fallback.

## Still manual

- Publishing the draft release on GitHub after a look at the assets.
- Making the repository public, and with it the first public download.
- Hosting a package mirror.
- Real hardware: every test runs in QEMU; a release candidate should also
  boot on at least one physical arm64 machine before the draft is published.
