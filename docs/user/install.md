# Installing MoltenArch

MoltenArch installs from its live ISO on any generic UEFI arm64 machine
(virtual machines, Ampere servers, Raspberry Pi 4/5 with EDK2 firmware).

1. Write the ISO to a USB stick (or attach it to a virtual machine) and boot
   it. The live desktop starts as the user `liveuser` with no password.
2. Open the installer: press **Super+Shift+I**, click **Install** in the
   welcome window, or run `sudo moltenarch-install` in a terminal.
3. Walk through the screens. Every screen can go back with **Esc**:
   - language and keyboard layout, timezone;
   - target disk, then the layout: erase the whole disk, or use existing
     partitions (one is formatted as root, an existing EFI system partition
     is kept, everything else on the disk survives);
   - root filesystem (ext4 or btrfs with `@` and `@home`), swap (zram in
     memory, a swap file on ext4, or none), snapshots on btrfs (a
     `@snapshots` subvolume and a snapshot before every package
     operation), optional LUKS2 encryption with a passphrase asked at boot;
   - Wi-Fi (optional): the connection you join here is saved into the
     installed system;
   - hostname, user name and passwords (leaving the root password empty
     locks root; use `sudo`).
4. The summary lists exactly what will be erased. Type `install` and press
   Enter. The live system is copied to the disk (no download needed), then
   the boot loader is installed.
5. Remove the medium and reboot. The login screen shows your user; pick the
   i3, Sway or bspwm session from the bottom left.

The installer writes a log to `/var/log/moltenarch-install.log` on the
installed system.
