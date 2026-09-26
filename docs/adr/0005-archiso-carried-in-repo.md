# 5. archiso carried in-repo, adapted at the profile level

Date: 2026-09-26. Status: accepted.

## Context

Upstream archiso targets x86_64 and Arch Linux ARM does not package it. The
community aarch64 forks date from 2021, while upstream has moved on (v90 at
the time of writing) and already maps `aarch64` to GRUB's `arm64-efi` target
and to the `BOOTAA64.EFI` boot path.

## Decision

The repository carries the upstream `mkarchiso` script under
`build/iso/archiso/`, with its version and upstream checksum recorded.
aarch64-specific differences are handled inside the MoltenArch profile
wherever possible: the kernel file name (`/boot/Image`), the explicit
initramfs build, the `uefi.grub` boot mode, and the Arch Linux ARM pacman
configuration. Patches to mkarchiso are allowed only when a profile-level fix
is impossible, and then live as numbered `.patch` files next to the script.
One such patch exists: the hard-coded GRUB module list contains x86-only
modules, so the script now skips modules absent for the target platform.
The 2021 forks are studied as reference only.

## Consequences

- Upgrading archiso means copying one script and re-running the boot test.
- The profile documents each deviation from a stock Arch profile
  (`docs/iso-build.md`), so they stay reviewable.
