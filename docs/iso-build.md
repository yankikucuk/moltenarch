# Building and testing the ISO

The live ISO is produced by upstream `mkarchiso` from the profile in
`build/iso/profile/`. The build runs inside the aarch64 build VM (see
[build-environment.md](build-environment.md)); testing runs on the Mac.

## Commands

```sh
cd build/repo
./build-packages-in-vm.sh   # build packages/* into the local moltenarch repository
cd ../iso
./build-iso-in-vm.sh        # sync repo into the VM, build, fetch the ISO to out/
./test-iso.sh               # automated boot test over the serial console
./screenshot-iso.sh         # headless boot with screenshots of the desktop
./screenshot-iso.sh --interval 2 --wait 40   # early screenshots (boot splash)
./screenshot-themes.sh      # apply every theme in the live session, screenshot each
./screenshot-themes.sh --session sway rose mint   # same in the Sway session (or bspwm)
./test-install.sh --encrypt # installation with LUKS2, passphrase typed at boot
./test-install.sh --reuse   # pre-partitioned disk, "use existing partitions", data kept
./test-install.sh           # drive the installer onto a blank disk, boot the result
./console-iso.sh -- <cmd>   # run one command as root inside the booted ISO
./console-iso.sh --screenshot FILE --type ENTER -- 'rm /etc/sddm.conf.d/10-moltenarch-live.conf; systemctl restart sddm'
                            # show the login screen, screenshot it, log in with Enter, screenshot again
./run-iso.sh                # boot the newest ISO in QEMU, serial console here
./run-iso.sh --graphical    # same with a display window
```

The ISO installs MoltenArch's own packages from the repository that
`build/repo` produces, so packages are built first (ADR 9).

Inside the VM, `build-iso.sh` can be run directly; it is what the wrapper
calls over SSH.

## Profile layout

| Path | Purpose |
|------|---------|
| `profiledef.sh` | Name, label, architecture (`aarch64`), boot modes (`uefi.grub`), squashfs options |
| `packages.aarch64` | Packages installed into the live system |
| `pacman.conf` | Arch Linux ARM repositories, fixed `Architecture = aarch64` |
| `airootfs/` | Files copied verbatim into the live root before packages are installed |
| `airootfs/root/customize_airootfs.sh` | Runs in the chroot after installation: kernel file name, enabled services |
| `grub/grub.cfg` | Boot menu; a serial-console entry exists for headless machines |
| `grub/themes/moltenarch/` | Menu theme (`theme.txt`, Roboto Mono `pf2` fonts, pixmaps); binary assets are regenerated with `make-grub-theme-assets.sh` inside the VM |
| `grub/loopback.cfg` | Booting the ISO file from another GRUB |

## What differs from a stock Arch profile

- **Kernel file name.** Arch Linux ARM installs the kernel as `/boot/Image`
  while mkarchiso copies `/boot/vmlinuz-*`. `customize_airootfs.sh` copies
  the kernel under the expected name and the GRUB entries reference it. This
  avoids patching mkarchiso.
- **mkinitcpio preset.** The kernel package owns its preset file without
  marking it as configuration, so the profile cannot pre-seed one.
  `customize_airootfs.sh` rewrites the preset to build only the archiso
  image, runs mkinitcpio, and drops the fallback image. The x86 `microcode`
  hook is not used.
- **Boot modes.** Only `uefi.grub`; arm64 has no BIOS. mkarchiso already
  maps `aarch64` to GRUB's `arm64-efi` target and to `BOOTAA64.EFI`. Its
  GRUB module list is x86-centric, so the vendored script carries one patch
  that skips modules missing for the target (see `build/iso/archiso/`).
- **Keyring.** `pacman-init.service` populates `archlinuxarm` instead of
  `archlinux`.
- **Serial console.** Root autologin on `ttyAMA0` mirrors the tty1 autologin
  so the live system is usable from `run-iso.sh` without a display.
- **Live desktop.** SDDM logs `liveuser` (no password, passwordless sudo)
  into the i3 session automatically; NetworkManager owns networking so the
  Wi-Fi menu and tray applet work. Root is still available on the serial
  console and over SSH.
- **Local repository.** `pacman.conf` lists `[moltenarch]` with a `file://`
  server pointing at `build/repo/out` inside the VM, unsigned for now.

## Verifying a build

`test-iso.sh` boots the ISO under UEFI in QEMU, selects the serial-console
GRUB entry, waits for the root shell and checks the kernel architecture, the
hostname, DHCP networking and the package count, then powers off. The
transcript lands in `out/test/boot-test.log`. `screenshot-iso.sh` boots the
default graphical entry headlessly and saves PNG screenshots of the display
to `out/test/screenshots/`. `test-install.sh` runs the installer over the
serial console with default answers onto a blank virtual disk, then boots
that disk alone and screenshots it. `console-iso.sh` boots the ISO with a
display attached and runs one command on the serial console, which is how
session logs and process state are inspected without a window.

`screenshot-themes.sh` applies every theme in the running live session
(as the live user, through the serial console) and screenshots each one
with a terminal and the launcher open, into `out/test/themes/`.

A build counts as done when the boot test passes, the screenshots show the
i3 desktop with the bar and wallpaper, every theme renders in the tour, and
the installation test reaches the installed system's login screen.
