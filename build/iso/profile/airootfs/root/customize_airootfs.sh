#!/usr/bin/env bash
# Runs inside the airootfs chroot after all packages are installed
# (mkarchiso calls it from _make_customize_airootfs). Anything that cannot be
# expressed as a file under airootfs/ goes here.

set -euo pipefail

# The Arch Linux ARM kernel package owns /etc/mkinitcpio.d/linux-aarch64.preset
# without marking it as a config file, so the profile cannot pre-seed it (pacstrap
# would report a file conflict). Replace it here and build the archiso
# initramfs explicitly against the one installed kernel.
kernel_version="$(find /usr/lib/modules -mindepth 1 -maxdepth 1 -type d -exec basename {} \; | head -1)"
[[ -n "$kernel_version" ]] || { echo "no kernel modules directory found" >&2; exit 1; }
cat >/etc/mkinitcpio.d/linux-aarch64.preset <<PRESET
# mkinitcpio preset for the MoltenArch live system (written by customize_airootfs.sh).
PRESETS=('archiso')
ALL_kver='$kernel_version'
archiso_config='/etc/mkinitcpio.conf.d/archiso.conf'
archiso_image='/boot/initramfs-linux.img'
PRESET
plymouth-set-default-theme moltenarch
mkinitcpio -p linux-aarch64
# The package's default preset may already have produced a fallback image;
# mkarchiso would copy every initramfs-*.img into the ISO.
rm -f /boot/initramfs-linux-fallback.img

# mkarchiso copies "/boot/vmlinuz-*" into the ISO and the GRUB entries refer to
# that name. The kernel package installs /boot/Image instead, so provide the
# expected name without touching mkarchiso.
[[ -f /boot/Image ]] || { echo "/boot/Image is missing" >&2; exit 1; }
cp /boot/Image /boot/vmlinuz-linux-aarch64

# A live image must never stop at systemd-firstboot's interactive questions.
# Give it nothing to ask (timezone, locale and hostname are set) and mask it.
ln -sf /usr/share/zoneinfo/UTC /etc/localtime
systemctl mask systemd-firstboot.service

# Live user for the desktop session: no password, sudo without password,
# home populated from /etc/skel (which the MoltenArch packages fill).
useradd -m -G wheel,audio,video,input,storage,network -s /bin/bash liveuser
passwd -d liveuser >/dev/null
chmod 440 /etc/sudoers.d/10-liveuser

# Services for the live session. NetworkManager owns networking (Wi-Fi menu
# and tray applet depend on it); systemd-resolved provides DNS.
systemctl enable pacman-init.service
systemctl enable NetworkManager.service
systemctl enable systemd-resolved.service
systemctl enable systemd-timesyncd.service
systemctl enable bluetooth.service
systemctl enable power-profiles-daemon.service
systemctl enable sshd.service
systemctl enable qemu-guest-agent.service
systemctl enable serial-getty@ttyAMA0.service
systemctl enable sddm.service
systemctl set-default graphical.target
