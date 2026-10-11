# Troubleshooting

Things that went wrong while building MoltenArch and what fixed them. Most
apply to arm64 machines and virtual machines in general.

## Boot

- **The boot splash shows text instead of the wordmark.** A serial console
  in the device tree (`ttyAMA0` on QEMU, many boards) makes Plymouth fall
  back to text mode. The live and installed kernel lines carry
  `plymouth.ignore-serial-consoles`; keep it when you edit the boot entry.
- **GRUB shows a plain menu without the theme.** mkarchiso's GRUB keeps
  `${prefix}` on an embedded memdisk, so theme paths must be absolute on
  the ISO (`/boot/grub/themes/moltenarch/...`). The profile already does
  this; a hand-made `grub.cfg` must too.
- **No display after boot on a headless machine.** Use the "serial console"
  entry of the GRUB menu; a root shell appears on the serial port, and
  `moltenarch-install` runs there as well.

## Installer

- **The partition pickers are empty on "use existing partitions".** The
  installer lists disks with `lsblk --tree`; without the NAME column lsblk
  prints a flat list that older versions ignored. Update the live ISO.
- **The progress screen never moves.** A plan that fails validation is
  reported on the progress screen; if the message is missing, the log at
  `/var/log/moltenarch-install.log` (also on the serial port with
  `--log /dev/hvc0`) has the reason.

## Desktop

- **The Bluetooth module or menu hangs.** `bluetoothctl` blocks for good
  on a machine without an adapter; MoltenArch wraps every call in a
  timeout and hides the module, so a hang means an outdated package.
- **Firefox does not take the theme.** Firefox 156 keeps profiles under
  `~/.config/mozilla/firefox`; the theme hook copies `userChrome.css`
  into every profile that has a `prefs.js`, at the next theme change. Text
  colours stay Firefox's own on purpose: any explicit text colour renders
  the selected tab dimmed.
- **The bar lost its right side.** waybar reads the module list from
  `~/.config/moltenarch/waybar-modules.jsonc`; `moltenarch-bar write`
  recreates it, `moltenarch-bar reset` restores the default set.
- **The drop-down terminal does not appear.** The first press starts the
  terminal and waits up to ten seconds for its window; on a slow machine
  press again once it is up. The window must keep the class `scratchpad`.
- **Sway scripting from outside the session finds no socket.** sway's own
  environment lacks `WAYLAND_DISPLAY` and `SWAYSOCK`; read them from a
  child such as waybar (`/proc/<pid>/environ`).
- **The greeter and splash ignore the theme.** They follow a theme only
  through `sudo moltenarch-system-theme <name>` (welcome window row "Login
  and boot screens"); a theme made from a picture is not carried into an
  installed system.

## Packages and updates

- **"not enough free disk space" on the live system.** The live system
  writes into a layer in memory; MoltenArch sets it to 1 GB
  (`cow_spacesize=1G` on the kernel line), enough to try a few packages.
  Edit the GRUB entry for more when the machine has the memory.
- **`pacman -Syu` cannot reach the MoltenArch repository.** Installed
  systems use the snapshot the ISO carries at `/var/lib/moltenarch/repo`
  (`/etc/pacman.d/moltenarch-mirrorlist`). If the directory is missing,
  copy it from the ISO or add a mirror line.
- **An update broke the system (btrfs with snapshots).** Boot the live
  ISO and follow `moltenarch-snapshot rollback-help`: the current root is
  moved aside and a snapshot becomes the new root.
- **The bar says "restart" after an update.** The running kernel is older
  than the installed `linux-aarch64`; restart when convenient.

## Building

- **Scripts fail with "unbound variable" on macOS.** Bash 3.2 treats an
  empty array as unset under `set -u`; the build scripts use
  `${array[@]+"${array[@]}"}`. Do the same in new scripts.
- **A test "fails" while you edit a script.** Bash reads scripts
  incrementally; never edit one while it runs.
- **i3 IPC matches fail.** `i3-msg` prints compact JSON (`"key":"value"`),
  `swaymsg` pretty JSON; match with an optional space after the colon.
