# 1. arm64 only, on Arch Linux ARM

Date: 2026-09-26. Status: accepted.

## Context

MoltenArch targets arm64 machines first. Official Arch Linux ships x86_64
only; the aarch64 port is the separate Arch Linux ARM project with its own
package repositories, release cadence and tooling.

## Decision

The base distribution is Arch Linux ARM (aarch64). No x86_64 edition is built
for now. Scripts and profiles treat the architecture as a variable so other
architectures can be added later without a rewrite.

## Consequences

- Packages come from `mirror.archlinuxarm.org`; some AUR packages need
  aarch64 fixes or are unavailable.
- Every build runs on an aarch64 host (see ADR 6).
- Arch Linux ARM sometimes lags upstream Arch; version pins are checked
  against its repositories, not Arch's.
