# 9. Packages are built in the VM into a local pacman repository

Date: 2026-09-27. Status: accepted.

## Context

The ISO must install MoltenArch's own packages (configs, themes, wallpapers,
installer). mkarchiso installs from whatever repositories the profile's
`pacman.conf` lists, so the packages need to exist as a pacman repository
before the ISO is built.

## Decision

`build/repo/build-packages.sh` runs inside the build VM as an unprivileged
`builder` user (makepkg refuses root), builds every `packages/*/PKGBUILD`
and publishes the results with `repo-add` as the `moltenarch` repository
under `build/repo/out/`. The ISO profile lists that repository with a
`file://` server and `SigLevel = Optional TrustAll` for the build.

Packages and the database are signed. A dedicated ed25519 key ("MoltenArch
Package Signing") signs every package (`makepkg --sign`) and the database
(`repo-add --sign`); its public part ships in the `moltenarch-keyring`
package (`/usr/share/pacman/keyrings/moltenarch.gpg` plus the trusted
fingerprint), and `[moltenarch]` uses `SigLevel = Required DatabaseOptional`
everywhere: the build VM, the live ISO and installed systems. Provisioning
imports the secret key from `build/vm/keys/` (git-ignored) into the
builder's keyring and trusts the public key in the VM's pacman.

The current key is a development key without passphrase, generated on the
Mac. Before a public release it is replaced by a key Yankı controls (kept
offline, passphrase-protected) by regenerating `moltenarch-keyring` and
re-provisioning the VM.

## Consequences

- One command rebuilds every package; the ISO build picks up the results.
- Installed systems have the `moltenarch` repository configured but it
  points nowhere public yet; a release needs hosting and signing first.
