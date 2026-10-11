# Installer

`moltenarch-install` is the text-mode installer that ships on the live ISO
(ADR 4). It is a Go program under `installer/`, built into the
`moltenarch-installer` package and started from the live session.

## How an installation works

The live ISO already contains the complete, configured system as a squashfs
image mounted at `/run/archiso/airootfs`. Installing means copying that
system to disk and turning it from a live system into an installed one, so
no network is needed:

1. **Disk.** Either the chosen disk gets a fresh GPT (a 512 MiB EFI system
   partition and one root partition), or an existing partition is formatted
   as root and an existing EFI system partition is kept, so other systems on
   the disk survive. Root is ext4, or btrfs with `@` and `@home` subvolumes.
   Optional LUKS2 encryption of the root partition.
0. **Wi-Fi (optional).** A network can be joined through NetworkManager
   before the copy; the saved connection travels to the installed system.
2. **Copy.** The live root is copied with `rsync` to the target, excluding
   live-only paths (`/run/archiso`, the live user, the autologin drop-ins,
   `pacman-init`, the live `motd`, SSH host keys).
3. **Configure.** `fstab` from partition UUIDs, hostname, locale, keymap,
   timezone, the user with `wheel` and passwordless-free sudo, root
   password, `machine-id` regenerated, the `moltenarch` repository entry
   left in `pacman.conf` for later updates.
4. **Boot.** `mkinitcpio` with the standard preset (plus `encrypt` when LUKS
   is used) and systemd-boot with one entry for the kernel image.
5. **Finish.** Unmount, offer reboot.

Every command is logged to `/var/log/moltenarch-install.log` on the live
system and copied into the installed system.

Swap defaults to zram (zram-generator, half the memory up to 4 GiB,
compressed in RAM); on ext4 a 4 GiB `/swapfile` is offered instead. With
btrfs and snapshots on, a `@snapshots` subvolume is mounted at
`/.snapshots`, and the installed system takes a read-only snapshot of the
root before every pacman transaction (`moltenarch-snapshot`, keeping the
newest five). The summary names other operating systems found on the
disk: Windows by its NTFS partition, Linux systems by their `os-release`
(read through a read-only mount); they are erased with the disk or, when
partitions are reused, kept, and those with an entry on the shared EFI
partition appear in the systemd-boot menu.

The theme applied in the live session carries over: the first user's home is
rendered with it and `moltenarch-system-theme` makes the login screen and
the boot splash follow it before the initramfs is built. A theme made from a
picture exists only in the live user's home, so the default (Rose) is used
in that case. The first login opens the first-run wizard of the welcome
window (docs/user/tools.md).

## User interface

A single full-screen bubbletea program that walks through steps:
welcome, language and keyboard, timezone, disk, disk layout (erase or reuse
partitions, with root and EFI partition pickers), filesystem, swap (zram,
a swap file on ext4, or none), snapshots (btrfs only), encryption, Wi-Fi,
user and hostname, summary, progress, done. Every step can go back. The
summary lists exactly what will be erased before anything is written.

## Code layout

| Path | Contents |
|------|----------|
| `installer/cmd/moltenarch-install/` | `main` package: flags, logging, starts the TUI |
| `installer/internal/ui/` | bubbletea models, one file per step |
| `installer/internal/system/` | wrappers around `lsblk`, `sgdisk`, `mkfs`, `cryptsetup`, `rsync`, `arch-chroot` |
| `installer/internal/install/` | the installation plan and the steps that execute it |

`go test ./...` covers the plan (partition layout, fstab, boot entry) with
no root and no disks; the system wrappers are exercised only in the VM.
