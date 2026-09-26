# 6. Build VM on macOS, bootstrapped through Alpine

Date: 2026-09-26. Status: accepted.

## Context

`mkarchiso` and `makepkg` need an aarch64 Linux host. The development
machine is a Mac with Apple silicon, which runs aarch64 Linux at native speed
through QEMU and HVF. Arch Linux ARM publishes only a root filesystem
tarball for generic machines, not a bootable image, and turning it into a
bootable disk needs Linux tools. Requiring Docker to be running was rejected
as an extra moving part.

## Decision

`build/vm/create-build-vm.sh` boots the Alpine Linux virt ISO once under
QEMU, drives it over the serial console and installs Arch Linux ARM onto the
VM disk with systemd-boot. The VM is then booted, provisioned and used over
SSH. The VM is never configured by hand; every change goes into the scripts.

## Consequences

- No second machine and no x86 hardware are needed.
- The VM can be thrown away and rebuilt in minutes.
- Bootstrap steps are visible in `build/vm/state/bootstrap.log` when they
  fail.
