# Package repository

Scripts that build every package under `packages/` inside the build VM and
publish them as the `moltenarch` pacman repository consumed by the ISO
profile and by installed systems.

| File | Purpose |
|------|---------|
| `build-packages.sh` | Runs inside the VM as the `builder` user: dependency-ordered `makepkg --sign`, then `repo-add --sign` into `out/` |
| `build-packages-in-vm.sh [package...]` | From the Mac: syncs the repository, runs the script above over SSH, copies `out/` back |
| `out/` | The `moltenarch` repository: packages, signatures, database (git-ignored) |

Signing is described in ADR 9 and docs/build-environment.md; every ISO
carries a snapshot of `out/` (ADR 10).
