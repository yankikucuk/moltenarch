#!/usr/bin/env bash
# archiso profile definition for the MoltenArch live ISO.
#
# Read by mkarchiso. Only the values that differ from a stock Arch profile are
# commented; see `man 7 archiso` (upstream docs/README.profile.rst) for the
# full list. The architecture is a variable so that another edition can reuse
# the profile later.
#
# shellcheck disable=SC2034  # variables are consumed by mkarchiso

iso_name="moltenarch"
iso_label="MOLTENARCH_$(date --date="@${SOURCE_DATE_EPOCH:-$(date +%s)}" +%Y%m)"
iso_publisher="MoltenArch <https://github.com/yankikucuk/moltenarch>"
iso_application="MoltenArch Live"
# Development builds are dated; a release sets MOLTENARCH_VERSION (see
# build/release/make-release.sh) so the ISO name carries the release number.
iso_version="${MOLTENARCH_VERSION:-$(date --date="@${SOURCE_DATE_EPOCH:-$(date +%s)}" +%Y.%m.%d)}"
install_dir="moltenarch"
# Arch Linux ARM: mkarchiso would otherwise default to the host architecture.
arch="aarch64"
buildmodes=('iso')
# arm64 machines boot through UEFI only; there is no BIOS mode to support.
# GRUB is used because mkarchiso already knows the arm64-efi target.
bootmodes=('uefi.grub')
pacman_conf="pacman.conf"
airootfs_image_type="squashfs"
airootfs_image_tool_options=('-comp' 'xz' '-Xbcj' 'arm64' '-b' '1M' '-Xdict-size' '1M')
bootstrap_tarball_compression=('zstd' '-c' '-T0' '--auto-threads=logical' '--long' '-19')
file_permissions=(
  ["/etc/shadow"]="0:0:400"
  ["/root"]="0:0:750"
  ["/root/customize_airootfs.sh"]="0:0:755"
)
