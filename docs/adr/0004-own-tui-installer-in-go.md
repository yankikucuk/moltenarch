# 4. Own text-mode installer, written in Go

Date: 2026-09-26. Status: accepted (language choice proposed, awaiting confirmation).

## Context

Calamares is not packaged by Arch Linux ARM and pulls a large Qt and KDE
dependency chain when built from the AUR. A text-mode installer is enough for
the target audience and far easier to keep working on aarch64.

## Decision

MoltenArch ships its own text-mode installer. It is written in Go: a static
binary that cross-compiles from the Mac, with a mature terminal UI library
and testable installation steps. Shell is used only for glue.

## Consequences

- Installation logic (partitioning, encryption, bootloader, user setup) lives
  in `installer/` as testable Go code, not in a monolithic shell script.
- Calamares can still be added later as an optional graphical front end.
