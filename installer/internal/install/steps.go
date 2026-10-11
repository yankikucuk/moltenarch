package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yankikucuk/moltenarch/installer/internal/system"
)

// Default locations on the live system.
const (
	DefaultLiveRoot = "/run/archiso/airootfs"
	// LiveThemeFile holds the name of the theme the live user applied last.
	LiveThemeFile = "/home/liveuser/.config/moltenarch/current-theme"
	// DefaultTheme is used when the live choice is unknown or not packaged.
	DefaultTheme      = "rose"
	DefaultLiveKernel = "/run/archiso/bootmnt/moltenarch/boot/aarch64/vmlinuz-linux-aarch64"
	DefaultTarget     = "/mnt/moltenarch"
)

// Progress is reported to the UI while the installation runs.
type Progress struct {
	Step    string  // short name of the current step
	Message string  // latest line of detail
	Percent float64 // 0..1 estimate over the whole installation
	Done    bool
	Err     error
}

// Installer carries out a Plan.
type Installer struct {
	Plan       Plan
	Runner     system.Runner
	LiveRoot   string
	LiveKernel string
	Target     string
	LogPath    string
	// WriteFile lets tests capture written files; nil means os.WriteFile.
	WriteFile func(path string, data []byte, mode os.FileMode) error
	// Report receives progress; nil discards it.
	Report func(Progress)

	rootDevice string // device holding the root filesystem (partition or mapper)
}

type step struct {
	name   string
	weight float64
	run    func() error
}

// Run executes every step in order and reports progress. It stops at the
// first failure; the log explains what happened.
func (i *Installer) Run() error {
	if i.LiveRoot == "" {
		i.LiveRoot = DefaultLiveRoot
	}
	if i.LiveKernel == "" {
		i.LiveKernel = DefaultLiveKernel
	}
	if i.Target == "" {
		i.Target = DefaultTarget
	}
	if i.WriteFile == nil {
		i.WriteFile = os.WriteFile
	}
	if err := i.Plan.Validate(); err != nil {
		// Reported like a failed step, otherwise the progress screen would
		// wait forever for an event that never comes.
		wrapped := fmt.Errorf("checking the plan: %w", err)
		i.report(Progress{Step: "Checking the plan", Err: wrapped})
		return wrapped
	}

	steps := []step{
		{"Joining Wi-Fi", 0.02, i.wifi},
		{"Partitioning", 0.05, i.partition},
		{"Encrypting", 0.05, i.encrypt},
		{"Formatting", 0.05, i.format},
		{"Mounting", 0.02, i.mount},
		{"Copying system", 0.55, i.copySystem},
		{"Configuring", 0.10, i.configure},
		{"Building initramfs", 0.10, i.initramfs},
		{"Installing bootloader", 0.05, i.bootloader},
		{"Finishing", 0.03, i.finish},
	}
	completed := 0.0
	for _, current := range steps {
		i.report(Progress{Step: current.name, Percent: completed})
		if err := current.run(); err != nil {
			wrapped := fmt.Errorf("%s: %w", strings.ToLower(current.name), err)
			i.report(Progress{Step: current.name, Percent: completed, Err: wrapped})
			return wrapped
		}
		completed += current.weight
	}
	i.report(Progress{Step: "Done", Percent: 1, Done: true})
	return nil
}

func (i *Installer) report(p Progress) {
	if i.Report != nil {
		i.Report(p)
	}
}

func (i *Installer) detail(step, message string, percent float64) {
	i.report(Progress{Step: step, Message: message, Percent: percent})
}

func (i *Installer) espDevice() string {
	if i.Plan.DiskMode == UsePartitions {
		return i.Plan.ESPPartition.Path
	}
	return system.PartitionPath(i.Plan.Disk.Path, espPartition)
}

func (i *Installer) rootPartitionDevice() string {
	if i.Plan.DiskMode == UsePartitions {
		return i.Plan.RootPartition.Path
	}
	return system.PartitionPath(i.Plan.Disk.Path, rootPartition)
}

func (i *Installer) partition() error {
	if i.Plan.DiskMode == UsePartitions {
		// Existing layout: nothing to partition, only settle device nodes.
		_, err := i.Runner.Run("udevadm", "settle")
		return err
	}
	disk := i.Plan.Disk.Path
	if _, err := i.Runner.Run("sgdisk", "--zap-all", disk); err != nil {
		return err
	}
	if _, err := i.Runner.Run("sgdisk",
		fmt.Sprintf("--new=%d:0:+512M", espPartition), fmt.Sprintf("--typecode=%d:%s", espPartition, espTypeCode), fmt.Sprintf("--change-name=%d:ESP", espPartition),
		fmt.Sprintf("--new=%d:0:0", rootPartition), fmt.Sprintf("--typecode=%d:%s", rootPartition, rootTypeCode), fmt.Sprintf("--change-name=%d:MoltenArch", rootPartition),
		disk); err != nil {
		return err
	}
	if _, err := i.Runner.Run("partprobe", disk); err != nil {
		return err
	}
	_, err := i.Runner.Run("udevadm", "settle")
	return err
}

func (i *Installer) wifi() error {
	if i.Plan.WifiNetwork.SSID == "" {
		return nil
	}
	return system.ConnectWifi(i.Runner, i.Plan.WifiNetwork, i.Plan.WifiPassword)
}

func (i *Installer) encrypt() error {
	i.rootDevice = i.rootPartitionDevice()
	if !i.Plan.Encrypt {
		return nil
	}
	passphrase := i.Plan.Passphrase
	if _, err := i.Runner.RunInput(passphrase, "cryptsetup", "luksFormat", "--type", "luks2", "--batch-mode", "--key-file", "-", i.rootPartitionDevice()); err != nil {
		return err
	}
	if _, err := i.Runner.RunInput(passphrase, "cryptsetup", "open", "--key-file", "-", i.rootPartitionDevice(), cryptMapperName); err != nil {
		return err
	}
	i.rootDevice = "/dev/mapper/" + cryptMapperName
	return nil
}

func (i *Installer) format() error {
	// A reused EFI system partition keeps its contents (other boot entries);
	// a fresh one is formatted.
	if i.Plan.DiskMode != UsePartitions {
		if _, err := i.Runner.Run("mkfs.fat", "-F", "32", "-n", "ESP", i.espDevice()); err != nil {
			return err
		}
	}
	switch i.Plan.Filesystem {
	case Btrfs:
		if _, err := i.Runner.Run("mkfs.btrfs", "-f", "-L", "MoltenArch", i.rootDevice); err != nil {
			return err
		}
		// Subvolumes for root and home, created through a temporary mount
		// of the volume's top level (the target directory is made here;
		// mount() comes later).
		if _, err := i.Runner.Run("mkdir", "-p", i.Target); err != nil {
			return err
		}
		if _, err := i.Runner.Run("mount", i.rootDevice, i.Target); err != nil {
			return err
		}
		subvolumes := []string{"@", "@home"}
		if i.Plan.Snapshots {
			subvolumes = append(subvolumes, "@snapshots")
		}
		for _, subvolume := range subvolumes {
			if _, err := i.Runner.Run("btrfs", "subvolume", "create", filepath.Join(i.Target, subvolume)); err != nil {
				return err
			}
		}
		_, err := i.Runner.Run("umount", i.Target)
		return err
	default:
		_, err := i.Runner.Run("mkfs.ext4", "-F", "-L", "MoltenArch", i.rootDevice)
		return err
	}
}

func (i *Installer) mount() error {
	if _, err := i.Runner.Run("mkdir", "-p", i.Target); err != nil {
		return err
	}
	if i.Plan.Filesystem == Btrfs {
		if _, err := i.Runner.Run("mount", "-o", "subvol=@,compress=zstd,noatime", i.rootDevice, i.Target); err != nil {
			return err
		}
		if _, err := i.Runner.Run("mkdir", "-p", filepath.Join(i.Target, "home"), filepath.Join(i.Target, "boot")); err != nil {
			return err
		}
		if _, err := i.Runner.Run("mount", "-o", "subvol=@home,compress=zstd,noatime", i.rootDevice, filepath.Join(i.Target, "home")); err != nil {
			return err
		}
		if i.Plan.Snapshots {
			if _, err := i.Runner.Run("mkdir", "-p", filepath.Join(i.Target, ".snapshots")); err != nil {
				return err
			}
			if _, err := i.Runner.Run("mount", "-o", "subvol=@snapshots,compress=zstd,noatime", i.rootDevice, filepath.Join(i.Target, ".snapshots")); err != nil {
				return err
			}
		}
	} else {
		if _, err := i.Runner.Run("mount", i.rootDevice, i.Target); err != nil {
			return err
		}
		if _, err := i.Runner.Run("mkdir", "-p", filepath.Join(i.Target, "boot")); err != nil {
			return err
		}
	}
	_, err := i.Runner.Run("mount", i.espDevice(), filepath.Join(i.Target, "boot"))
	return err
}

func (i *Installer) copySystem() error {
	base := 0.17
	// rsync prints a progress line for every file, thousands per second.
	// Reporting each one would flood the UI (and a serial console), so only
	// whole-percent changes are passed on, at most a few times per second.
	lastPercent := -1.0
	lastReport := time.Time{}
	err := i.Runner.Stream(func(line string) {
		// rsync --info=progress2 prints "  1,234,567  42%  12.3MB/s  0:01:02".
		fields := strings.Fields(line)
		for _, field := range fields {
			if strings.HasSuffix(field, "%") {
				var percent float64
				if _, scanErr := fmt.Sscanf(field, "%f%%", &percent); scanErr == nil {
					if percent != lastPercent && time.Since(lastReport) > 250*time.Millisecond {
						lastPercent, lastReport = percent, time.Now()
						i.detail("Copying system", line, base+0.55*percent/100)
					}
				}
				return
			}
		}
	}, "rsync", RsyncArguments(i.LiveRoot, i.Target)...)
	if err != nil {
		return err
	}
	// The live squashfs has no kernel (mkarchiso moves it to the ISO); take
	// it from the boot medium.
	_, err = i.Runner.Run("install", "-m", "644", i.LiveKernel, filepath.Join(i.Target, "boot", "Image"))
	return err
}

func (i *Installer) chroot(args ...string) error {
	_, err := i.Runner.Run("arch-chroot", append([]string{i.Target}, args...)...)
	return err
}

func (i *Installer) write(relative string, content string, mode os.FileMode) error {
	path := filepath.Join(i.Target, relative)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && i.WriteFile != nil && i.Target != "" {
		// Directory creation only matters on a real target; tests write into a temp dir.
		if !os.IsPermission(err) {
			return err
		}
	}
	return i.WriteFile(path, []byte(content), mode)
}

func (i *Installer) blkidUUID(device string) (string, error) {
	output, err := i.Runner.Run("blkid", "-s", "UUID", "-o", "value", device)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

func (i *Installer) configure() error {
	plan := i.Plan
	rootUUID, err := i.blkidUUID(i.rootDevice)
	if err != nil {
		return err
	}
	espUUID, err := i.blkidUUID(i.espDevice())
	if err != nil {
		return err
	}
	if err := i.write("/etc/fstab", Fstab(plan.Filesystem, "UUID="+rootUUID, espUUID, plan.Snapshots, plan.Swap), 0o644); err != nil {
		return err
	}
	if err := i.swap(); err != nil {
		return err
	}
	if err := i.write("/etc/hostname", plan.Hostname+"\n", 0o644); err != nil {
		return err
	}
	hosts := fmt.Sprintf("127.0.0.1  localhost\n::1        localhost\n127.0.1.1  %s\n", plan.Hostname)
	if err := i.write("/etc/hosts", hosts, 0o644); err != nil {
		return err
	}
	if err := i.write("/etc/locale.conf", "LANG="+plan.Locale+"\n", 0o644); err != nil {
		return err
	}
	if err := i.write("/etc/vconsole.conf", "KEYMAP="+plan.Keymap+"\n", 0o644); err != nil {
		return err
	}
	// locale.gen: enable the chosen locale and en_US as a fallback.
	if err := i.chroot("sed", "-i", fmt.Sprintf("s/^#\\(%s\\|en_US.UTF-8\\)/\\1/", strings.ReplaceAll(plan.Locale, ".", "\\.")), "/etc/locale.gen"); err != nil {
		return err
	}
	if err := i.chroot("locale-gen"); err != nil {
		return err
	}
	if err := i.chroot("ln", "-sf", "/usr/share/zoneinfo/"+plan.Timezone, "/etc/localtime"); err != nil {
		return err
	}
	if err := i.chroot("systemd-machine-id-setup"); err != nil {
		return err
	}
	// Live-only accounts and units.
	_ = i.chroot("userdel", "-r", "liveuser")
	_ = i.chroot("systemctl", "disable", "serial-getty@ttyAMA0.service")
	// User account: wheel for sudo, the usual hardware groups.
	if err := i.chroot("useradd", "-m", "-G", "wheel,audio,video,input,storage,network", "-s", "/bin/bash", plan.Username); err != nil {
		return err
	}
	if _, err := i.Runner.RunInput(fmt.Sprintf("%s:%s\n", plan.Username, plan.UserPassword), "arch-chroot", i.Target, "chpasswd"); err != nil {
		return err
	}
	if plan.RootPassword != "" {
		if _, err := i.Runner.RunInput("root:"+plan.RootPassword+"\n", "arch-chroot", i.Target, "chpasswd"); err != nil {
			return err
		}
	} else if err := i.chroot("passwd", "-l", "root"); err != nil {
		return err
	}
	if err := i.write("/etc/sudoers.d/10-wheel", "%wheel ALL=(ALL:ALL) ALL\n", 0o440); err != nil {
		return err
	}
	// pacman keyring for future updates (works offline).
	if err := i.chroot("pacman-key", "--init"); err != nil {
		return err
	}
	if err := i.chroot("pacman-key", "--populate", "archlinuxarm", "moltenarch"); err != nil {
		return err
	}
	// The theme chosen in the live session carries over: the first user's
	// home gets it rendered, and the login screen and boot splash follow it
	// (the initramfs step that embeds the splash comes next).
	theme := i.liveTheme()
	if err := i.chroot("sudo", "-u", plan.Username, "-H", "bash", "-c", "cd ~ && moltenarch-theme apply "+theme+" >/dev/null 2>&1 || true"); err != nil {
		return err
	}
	return i.chroot("moltenarch-system-theme", "--no-initramfs", theme)
}

// liveTheme is the theme the live user picked before installing, when it is
// one of the packaged themes; a theme made from a picture lives only in the
// live user's home, so the default is used instead.
func (i *Installer) liveTheme() string {
	name := DefaultTheme
	if chosen, err := os.ReadFile(LiveThemeFile); err == nil {
		candidate := strings.TrimSpace(string(chosen))
		if _, err := os.Stat(filepath.Join(i.Target, "usr/share/moltenarch/themes", candidate, "theme.conf")); err == nil && candidate != "" {
			name = candidate
		}
	}
	return name
}

// swap sets up the chosen swap: zram through zram-generator's config, or
// a swap file on the root filesystem (ext4; btrfs needs special handling
// and is refused by Validate).
func (i *Installer) swap() error {
	switch i.Plan.Swap {
	case SwapFile:
		swapfile := filepath.Join(i.Target, "swapfile")
		if _, err := i.Runner.Run("fallocate", "-l", SwapFileSize, swapfile); err != nil {
			return err
		}
		if _, err := i.Runner.Run("chmod", "600", swapfile); err != nil {
			return err
		}
		_, err := i.Runner.Run("mkswap", swapfile)
		return err
	case SwapNone:
		return nil
	default:
		return i.write("/etc/systemd/zram-generator.conf", ZramGeneratorConf, 0o644)
	}
}

func (i *Installer) kernelVersion() (string, error) {
	output, err := i.Runner.Run("ls", filepath.Join(i.Target, "usr/lib/modules"))
	if err != nil {
		return "", err
	}
	versions := strings.Fields(output)
	if len(versions) == 0 {
		return "", fmt.Errorf("no kernel modules found in the copied system")
	}
	return versions[len(versions)-1], nil
}

func (i *Installer) initramfs() error {
	version, err := i.kernelVersion()
	if err != nil {
		return err
	}
	if err := i.write("/etc/mkinitcpio.conf.d/moltenarch.conf", MkinitcpioHooks(i.Plan.Encrypt), 0o644); err != nil {
		return err
	}
	if err := i.write("/etc/mkinitcpio.d/linux-aarch64.preset", MkinitcpioPreset(version), 0o644); err != nil {
		return err
	}
	return i.chroot("mkinitcpio", "-p", "linux-aarch64")
}

func (i *Installer) bootloader() error {
	rootUUID, err := i.blkidUUID(i.rootDevice)
	if err != nil {
		return err
	}
	luksUUID := ""
	if i.Plan.Encrypt {
		if luksUUID, err = i.blkidUUID(i.rootPartitionDevice()); err != nil {
			return err
		}
	}
	options := KernelOptions(i.Plan.Filesystem, i.Plan.Encrypt, "UUID="+rootUUID, luksUUID)
	if err := i.chroot("bootctl", "--esp-path=/boot", "install"); err != nil {
		// Some firmware refuses NVRAM writes; the removable path still boots.
		if err = i.chroot("bootctl", "--esp-path=/boot", "--no-variables", "install"); err != nil {
			return err
		}
	}
	if err := i.write("/boot/loader/loader.conf", LoaderConf, 0o644); err != nil {
		return err
	}
	if err := i.write("/boot/loader/entries/moltenarch.conf", LoaderEntry(options), 0o644); err != nil {
		return err
	}
	return i.write("/boot/loader/entries/moltenarch-fallback.conf", LoaderFallbackEntry(options), 0o644)
}

func (i *Installer) finish() error {
	// Keep the transcript on the installed system. The log may also be a
	// character device (tests point it at a virtio console), which cannot be
	// copied, so only regular files are taken.
	if info, err := os.Stat(i.LogPath); err == nil && info.Mode().IsRegular() {
		_, _ = i.Runner.Run("install", "-D", "-m", "600", i.LogPath, filepath.Join(i.Target, "var/log/moltenarch-install.log"))
	}
	if _, err := i.Runner.Run("umount", "-R", i.Target); err != nil {
		return err
	}
	if i.Plan.Encrypt {
		_, err := i.Runner.Run("cryptsetup", "close", cryptMapperName)
		return err
	}
	return nil
}
