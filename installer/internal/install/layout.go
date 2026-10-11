package install

import (
	"fmt"
	"strings"
)

// Partition numbers on the target disk.
const (
	espPartition  = 1
	rootPartition = 2
)

// GPT type codes used by sgdisk.
const (
	espTypeCode  = "ef00" // EFI system partition
	rootTypeCode = "8305" // Linux root (arm64), lets systemd discover it
)

// cryptMapperName is the device-mapper name of the unlocked root.
const cryptMapperName = "cryptroot"

// Fstab renders /etc/fstab for the installed system from partition UUIDs.
// rootIdentifier is "UUID=..." of the filesystem (inside LUKS when
// encrypted), espUUID the UUID of the FAT filesystem.
// Fstab renders /etc/fstab. snapshots adds the @snapshots subvolume on
// btrfs; swap adds the swap file line when SwapFile was chosen.
func Fstab(filesystem Filesystem, rootIdentifier, espUUID string, snapshots bool, swap SwapMode) string {
	var lines []string
	lines = append(lines, "# /etc/fstab, written by the MoltenArch installer.")
	lines = append(lines, "# <device>  <mount>  <type>  <options>  <dump>  <pass>")
	switch filesystem {
	case Btrfs:
		lines = append(lines,
			fmt.Sprintf("%s  /      btrfs  subvol=@,compress=zstd,noatime  0 0", rootIdentifier),
			fmt.Sprintf("%s  /home  btrfs  subvol=@home,compress=zstd,noatime  0 0", rootIdentifier),
		)
		if snapshots {
			lines = append(lines, fmt.Sprintf("%s  /.snapshots  btrfs  subvol=@snapshots,compress=zstd,noatime  0 0", rootIdentifier))
		}
	default:
		lines = append(lines, fmt.Sprintf("%s  /  ext4  defaults,noatime  0 1", rootIdentifier))
	}
	lines = append(lines, fmt.Sprintf("UUID=%s  /boot  vfat  defaults,umask=0077  0 2", espUUID))
	if swap == SwapFile {
		lines = append(lines, "/swapfile  none  swap  defaults  0 0")
	}
	return strings.Join(lines, "\n") + "\n"
}

// ZramGeneratorConf configures zram-generator: one device, half the memory
// up to 4 GiB, zstd compressed.
const ZramGeneratorConf = "# Written by the MoltenArch installer; zram-generator reads it at boot.\n[zram0]\nzram-size = min(ram / 2, 4096)\ncompression-algorithm = zstd\n"

// KernelOptions builds the kernel command line for the boot entry.
// luksUUID is the UUID of the LUKS container when encryption is on.
func KernelOptions(filesystem Filesystem, encrypt bool, rootIdentifier, luksUUID string) string {
	var options []string
	if encrypt {
		options = append(options, fmt.Sprintf("cryptdevice=UUID=%s:%s", luksUUID, cryptMapperName))
		options = append(options, "root=/dev/mapper/"+cryptMapperName)
	} else {
		options = append(options, "root="+rootIdentifier)
	}
	if filesystem == Btrfs {
		options = append(options, "rootflags=subvol=@")
	}
	// Boards and virtual machines often expose a serial console through the
	// device tree; without the ignore flag Plymouth would switch to text mode.
	options = append(options, "rw", "quiet", "splash", "plymouth.ignore-serial-consoles")
	return strings.Join(options, " ")
}

// LoaderEntry renders the systemd-boot entry for the installed kernel.
func LoaderEntry(options string) string {
	return strings.Join([]string{
		"title   MoltenArch",
		"linux   /Image",
		"initrd  /initramfs-linux.img",
		"options " + options,
		"",
	}, "\n")
}

// LoaderFallbackEntry renders the entry for the fallback initramfs.
func LoaderFallbackEntry(options string) string {
	return strings.Join([]string{
		"title   MoltenArch (fallback initramfs)",
		"linux   /Image",
		"initrd  /initramfs-linux-fallback.img",
		"options " + options,
		"",
	}, "\n")
}

// LoaderConf is /boot/loader/loader.conf.
const LoaderConf = "default moltenarch.conf\ntimeout 3\nconsole-mode max\neditor no\n"

// MkinitcpioHooks returns the HOOKS line for the installed system. The
// encrypt hook is added before filesystems when the root is LUKS.
func MkinitcpioHooks(encrypt bool) string {
	// plymouth sits right after udev so the splash covers the whole boot,
	// including the passphrase prompt of the encrypt hook.
	hooks := []string{"base", "udev", "plymouth", "autodetect", "modconf", "kms", "keyboard", "keymap", "consolefont", "block"}
	if encrypt {
		hooks = append(hooks, "encrypt")
	}
	hooks = append(hooks, "filesystems", "fsck")
	return "HOOKS=(" + strings.Join(hooks, " ") + ")\n"
}

// MkinitcpioPreset renders the preset that builds the default and fallback
// images for the given kernel version.
func MkinitcpioPreset(kernelVersion string) string {
	return strings.Join([]string{
		"# mkinitcpio preset for the 'linux-aarch64' package, written by the MoltenArch installer.",
		fmt.Sprintf("ALL_kver=%q", kernelVersion),
		"PRESETS=('default' 'fallback')",
		"default_image=\"/boot/initramfs-linux.img\"",
		"fallback_image=\"/boot/initramfs-linux-fallback.img\"",
		"fallback_options=\"-S autodetect\"",
		"",
	}, "\n")
}

// liveOnlyPaths are excluded when the live root is copied to the target:
// they exist only to make the ISO boot into a ready desktop.
var liveOnlyPaths = []string{
	"/etc/sddm.conf.d/10-moltenarch-live.conf",
	"/etc/sudoers.d/10-liveuser",
	"/etc/systemd/system/getty@tty1.service.d",
	"/etc/systemd/system/serial-getty@ttyAMA0.service.d",
	"/etc/systemd/system/pacman-init.service",
	"/etc/systemd/system/etc-pacman.d-gnupg.mount",
	"/etc/systemd/system/multi-user.target.wants/pacman-init.service",
	"/etc/systemd/system/getty.target.wants/serial-getty@ttyAMA0.service",
	"/etc/mkinitcpio.conf.d/archiso.conf",
	"/etc/mkinitcpio.d/linux-aarch64.preset",
	"/etc/motd",
	"/etc/machine-id",
	"/etc/ssh/ssh_host_*",
	"/root/customize_airootfs.sh",
	"/home/liveuser",
	"/var/cache/pacman/pkg/*",
	"/var/log/*",
	"/boot/*",
}

// RsyncArguments builds the copy command from the live root to the target.
func RsyncArguments(source, target string) []string {
	args := []string{"-aAXH", "--info=progress2", "--no-inc-recursive"}
	for _, path := range liveOnlyPaths {
		args = append(args, "--exclude="+path)
	}
	return append(args, strings.TrimSuffix(source, "/")+"/", strings.TrimSuffix(target, "/")+"/")
}
