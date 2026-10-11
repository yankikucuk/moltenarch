#!/usr/bin/env python3
"""Drive moltenarch-install through every screen over the serial console.

Used by test-install.sh. Usage: drive-install.py <transcript> <serial socket> [--encrypt] [--reuse] [--btrfs]
Choices: defaults everywhere, timezone Europe/Istanbul, disk /dev/vda erased,
ext4, no encryption, Wi-Fi skipped, hostname "wonder", user "yanki". With
--reuse the disk is partitioned first (EFI, data, root) and the installer is
told to use the existing partitions; the data partition is checked afterwards.
The Teal theme is applied for the live user before installing, so the
installed system must show it. Prints PASS/FAIL lines and exits non-zero on
the first failure.
"""

from __future__ import annotations

import sys

from serial_console import SerialConsole

ENTER = "\r"
DOWN = "\x1b[B"
TAB = "\t"


def main() -> int:
    transcript, socket_path = sys.argv[1], sys.argv[2]
    encrypt = "--encrypt" in sys.argv[3:]
    reuse = "--reuse" in sys.argv[3:]
    btrfs = "--btrfs" in sys.argv[3:]
    console = SerialConsole(socket_path, transcript)

    def step(pattern: str, what: str, timeout: float) -> str:
        try:
            found = console.expect(pattern, timeout)
        except (TimeoutError, ConnectionError) as error:
            print(f"FAIL: {what} ({error})")
            raise SystemExit(1)
        print(f"PASS: {what}")
        return found

    step(r"MoltenArch live, serial console", "GRUB menu", 120)
    console.drain(1)
    console.send(DOWN, 0.5)
    console.send(ENTER)

    step(r"moltenarch[^\r\n]*# ", "live root shell", 300)
    # The live user's theme choice must reach the installed system.
    console.send("su - liveuser -c 'moltenarch-theme apply teal' >/dev/null 2>&1; echo THEME-$(cat /home/liveuser/.config/moltenarch/current-theme)" + ENTER)
    step(r"THEME-teal", "live theme set to teal", 60)
    data_uuid = ""
    if reuse:
        # EFI (1), a data partition that must survive (2), the future root (3).
        console.send("sgdisk --zap-all /dev/vda >/dev/null && sgdisk -n1:0:+512M -t1:ef00 -n2:0:+4G -t2:8300 -n3:0:0 -t3:8300 /dev/vda >/dev/null"
                     " && partprobe /dev/vda; udevadm settle; mkfs.fat -F32 /dev/vda1 >/dev/null; mkfs.ext4 -q -L keepme /dev/vda2; mkfs.ext4 -q /dev/vda3;"
                     " echo DATA-$(blkid -s UUID -o value /dev/vda2)-END" + ENTER)
        # expect() returns the first group: the UUID of the data partition.
        data_uuid = step(r"DATA-([0-9a-f-]{36})-END", "disk pre-partitioned", 120)
        # A fake Linux system on the data partition: the summary must name it.
        console.send("mkdir -p /mnt/keep && mount /dev/vda2 /mnt/keep && mkdir -p /mnt/keep/etc && printf 'PRETTY_NAME=\"Keepme Linux\"\\n' > /mnt/keep/etc/os-release && umount /mnt/keep && echo OSREL-END" + ENTER)
        step(r"OSREL-END", "fake system written on the data partition", 30)
    console.send("export TERM=xterm-256color; moltenarch-install --log /dev/hvc0" + ENTER)

    step(r"Welcome to MoltenArch", "welcome screen", 60)
    console.send(ENTER)
    step(r"Language", "language screen", 30)
    console.send(ENTER)
    step(r"Keyboard layout", "keyboard screen", 30)
    console.send(ENTER)
    step(r"Timezone", "timezone screen", 30)
    console.send("Istanbul", 0.5)
    console.send(ENTER)
    step(r"Target disk", "disk screen", 30)
    console.send(ENTER)
    step(r"Disk layout", "layout screen", 30)
    if reuse:
        console.send(DOWN, 0.5)
        console.send(ENTER)
        step(r"Root partition", "root partition screen", 30)
        console.send(DOWN, 0.3)
        console.send(DOWN, 0.3)
        console.send(ENTER)
        step(r"EFI system partition", "EFI partition screen", 30)
        console.send(ENTER)
    else:
        console.send(ENTER)
    step(r"Root filesystem", "filesystem screen", 30)
    if btrfs:
        console.send(DOWN, 0.5)
    console.send(ENTER)
    step(r"Swap", "swap screen", 30)
    console.send(ENTER)  # zram
    if btrfs:
        step(r"Snapshots", "snapshots screen", 30)
        console.send(ENTER)  # yes
    step(r"Disk encryption", "encryption screen", 30)
    if encrypt:
        console.send(DOWN, 0.5)
        console.send(ENTER)
        step(r"Encryption passphrase", "passphrase screen", 30)
        # Two fields: Tab moves to the second, Enter on the last field submits.
        console.send("correcthorse", 0.3)
        console.send(TAB, 0.3)
        console.send("correcthorse", 0.3)
        console.send(ENTER)
    else:
        console.send(ENTER)
    step(r"Wi-Fi \(optional\)", "wifi screen", 60)
    console.send(ENTER)
    step(r"Your account", "account screen", 30)
    for text in ("wonder", "yanki", "secret1", "secret1"):
        console.send(text, 0.3)
        console.send(TAB, 0.3)
    console.send(ENTER)
    step(r"Summary", "summary screen", 30)
    if reuse:
        step(r"Keepme Linux on /dev/vda2", "other system named in the summary", 10)
    console.send("install", 0.5)
    console.send(ENTER)

    # On failure the progress screen prints the error and a "details:" line
    # with the log path; the driver stops there instead of waiting it out.
    outcome = step(r"(MoltenArch is installed|details: /var/log)", "installation finished", 1200)
    if outcome.startswith("details:"):
        print("FAIL: the installer reported an error (see install-debug.log)")
        raise SystemExit(1)
    console.send(ENTER)
    console.drain(2)
    if reuse:
        console.send("echo DATA-$(blkid -s UUID -o value /dev/vda2)-$(blkid -s LABEL -o value /dev/vda2)-END" + ENTER)
        step(rf"DATA-{data_uuid}-keepme-END", "data partition untouched", 30)
    if not encrypt:
        # The installed root is readable again: check swap and snapshot setup.
        root = "/dev/vda3" if reuse else "/dev/vda2"
        options = " -o subvol=@" if btrfs else ""
        console.send(f"mkdir -p /mnt/check && mount{options} {root} /mnt/check && echo ZRAM-$(grep -c zram0 /mnt/check/etc/systemd/zram-generator.conf)-END" + ENTER)
        step(r"ZRAM-1-END", "zram configured on the installed system", 30)
        if btrfs:
            console.send("echo SNAP-$(grep -c '@snapshots' /mnt/check/etc/fstab)-$(btrfs subvolume list /mnt/check | grep -c 'path @snapshots$')-END" + ENTER)
            step(r"SNAP-1-1-END", "@snapshots subvolume exists and is in fstab", 30)
        console.send("umount /mnt/check; true" + ENTER)
    console.send("systemctl poweroff" + ENTER)
    try:
        console.drain(60)
    except ConnectionError:
        pass
    print("PASS: live system powered off")
    console.close()
    return 0


if __name__ == "__main__":
    sys.exit(main())
