# 2. Generic UEFI arm64 as the first hardware target

Date: 2026-09-26. Status: accepted.

## Context

arm64 hardware boots in incompatible ways: generic UEFI (virtual machines,
servers, EDK2-firmware single-board computers), Apple silicon through the
Asahi kernel and m1n1, and Raspberry Pi through U-Boot disk images.

## Decision

The first target is generic UEFI arm64: QEMU and UTM virtual machines,
Ampere servers, Raspberry Pi 4/5 with EDK2 firmware. The deliverable is a
UEFI-bootable ISO with the stock `linux-aarch64` kernel. Apple silicon bare
metal and Pi-specific images are deferred.

## Consequences

- One kernel, one bootloader path, one ISO format.
- Every ISO is boot-tested in QEMU on the Mac before it counts as done.
- Adding Asahi later means a second kernel and a second image type.
