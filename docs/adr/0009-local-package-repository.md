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

Package signing is deferred: the repository is only consumed locally by the
ISO build. Before any public release a signing key and `SigLevel = Required`
are mandatory; that decision is recorded here so it is not forgotten.

## Consequences

- One command rebuilds every package; the ISO build picks up the results.
- Installed systems have the `moltenarch` repository configured but it
  points nowhere public yet; a release needs hosting and signing first.
