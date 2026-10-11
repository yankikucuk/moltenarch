package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yankikucuk/moltenarch/installer/internal/system"
)

// TestInstallerDryRun walks every step with a recording runner and checks
// the command sequence and the files the installer writes.
func TestInstallerDryRun(t *testing.T) {
	target := t.TempDir()
	runner := &system.DryRunner{Outputs: map[string]string{
		"blkid": "0000-UUID\n",
		"ls":    "7.2.8-1-aarch64-ARCH\n",
	}}
	written := map[string]string{}
	installer := &Installer{
		Plan: Plan{
			Disk: system.Disk{Path: "/dev/nvme0n1", SizeBytes: 64 << 30}, Filesystem: Btrfs, Snapshots: true, Swap: SwapZram, Encrypt: true, Passphrase: "correct horse",
			Hostname: "wonder", Username: "yanki", UserPassword: "secret", Locale: "tr_TR.UTF-8", Keymap: "trq", Timezone: "Europe/Istanbul",
		},
		Runner:   runner,
		LiveRoot: "/run/archiso/airootfs",
		Target:   target,
		WriteFile: func(path string, data []byte, _ os.FileMode) error {
			relative, _ := filepath.Rel(target, path)
			written["/"+relative] = string(data)
			return nil
		},
	}
	if err := installer.Run(); err != nil {
		t.Fatalf("dry run failed: %v", err)
	}
	commands := strings.Join(runner.Commands, "\n")
	for _, want := range []string{
		"sgdisk --zap-all /dev/nvme0n1",
		"cryptsetup luksFormat --type luks2 --batch-mode --key-file - /dev/nvme0n1p2",
		"mkfs.btrfs -f -L MoltenArch /dev/mapper/cryptroot",
		"btrfs subvolume create " + filepath.Join(target, "@home"),
		"btrfs subvolume create " + filepath.Join(target, "@snapshots"),
		"mount -o subvol=@snapshots,compress=zstd,noatime /dev/mapper/cryptroot " + filepath.Join(target, ".snapshots"),
		"mkfs.fat -F 32 -n ESP /dev/nvme0n1p1",
		"rsync -aAXH",
		"arch-chroot " + target + " useradd -m -G wheel,audio,video,input,storage,network -s /bin/bash yanki",
		"arch-chroot " + target + " mkinitcpio -p linux-aarch64",
		"arch-chroot " + target + " bootctl --esp-path=/boot install",
		"cryptsetup close cryptroot",
	} {
		if !strings.Contains(commands, want) {
			t.Errorf("command sequence lacks %q\n%s", want, commands)
		}
	}
	if !strings.Contains(written["/etc/fstab"], "subvol=@home") {
		t.Errorf("fstab not written for btrfs: %q", written["/etc/fstab"])
	}
	if !strings.Contains(written["/boot/loader/entries/moltenarch.conf"], "cryptdevice=UUID=0000-UUID:cryptroot") {
		t.Errorf("boot entry lacks cryptdevice: %q", written["/boot/loader/entries/moltenarch.conf"])
	}
	if !strings.Contains(written["/etc/mkinitcpio.conf.d/moltenarch.conf"], "encrypt") {
		t.Errorf("mkinitcpio hooks lack encrypt")
	}
	if written["/etc/hostname"] != "wonder\n" {
		t.Errorf("hostname = %q", written["/etc/hostname"])
	}
}

// TestInstallerReusesPartitions checks that the partition-reuse mode leaves
// the disk layout and the EFI system partition alone.
func TestInstallerReusesPartitions(t *testing.T) {
	target := t.TempDir()
	runner := &system.DryRunner{Outputs: map[string]string{"blkid": "0000-UUID\n", "ls": "7.2.8-1-aarch64-ARCH\n"}}
	installer := &Installer{
		Plan: Plan{
			Disk:          system.Disk{Path: "/dev/sda", SizeBytes: 256 << 30},
			DiskMode:      UsePartitions,
			RootPartition: system.Partition{Path: "/dev/sda5", SizeBytes: 64 << 30, Filesystem: "ext4"},
			ESPPartition:  system.Partition{Path: "/dev/sda1", SizeBytes: 512 << 20, Filesystem: "vfat", TypeName: "EFI System"},
			Filesystem:    Ext4,
			WifiNetwork:   system.WifiNetwork{SSID: "Home", Security: "WPA2"},
			WifiPassword:  "wifi-secret",
			Hostname:      "wonder", Username: "yanki", UserPassword: "secret", Locale: "en_US.UTF-8", Keymap: "us", Timezone: "UTC",
		},
		Runner: runner, Target: target,
		WriteFile: func(string, []byte, os.FileMode) error { return nil },
	}
	if err := installer.Run(); err != nil {
		t.Fatalf("dry run failed: %v", err)
	}
	commands := strings.Join(runner.Commands, "\n")
	for _, forbidden := range []string{"sgdisk", "mkfs.fat"} {
		if strings.Contains(commands, forbidden) {
			t.Errorf("partition reuse must not run %s:\n%s", forbidden, commands)
		}
	}
	for _, want := range []string{"nmcli device wifi connect Home password wifi-secret", "mkfs.ext4 -F -L MoltenArch /dev/sda5", "mount /dev/sda1 " + filepath.Join(target, "boot")} {
		if !strings.Contains(commands, want) {
			t.Errorf("command sequence lacks %q\n%s", want, commands)
		}
	}
}

func TestPlanValidateUsePartitions(t *testing.T) {
	plan := Plan{
		Disk: system.Disk{Path: "/dev/sda", SizeBytes: 64 << 30}, DiskMode: UsePartitions, Filesystem: Ext4,
		RootPartition: system.Partition{Path: "/dev/sda2", SizeBytes: 32 << 30},
		ESPPartition:  system.Partition{Path: "/dev/sda2", Filesystem: "ext4"},
		Hostname:      "h", Username: "u", UserPassword: "pass", Locale: "en_US.UTF-8", Keymap: "us", Timezone: "UTC",
	}
	err := plan.Validate()
	if err == nil || !strings.Contains(err.Error(), "must differ") || !strings.Contains(err.Error(), "not FAT") {
		t.Errorf("expected partition problems, got %v", err)
	}
}

// TestSwapChoices checks what each swap mode writes and runs.
func TestSwapChoices(t *testing.T) {
	for _, tc := range []struct {
		swap        SwapMode
		wantCommand string
		wantFile    string
	}{
		{SwapZram, "", "/etc/systemd/zram-generator.conf"},
		{SwapFile, "mkswap", ""},
		{SwapNone, "", ""},
	} {
		target := t.TempDir()
		runner := &system.DryRunner{Outputs: map[string]string{"blkid": "0000-UUID\n", "ls": "7.2.8-1-aarch64-ARCH\n"}}
		written := map[string]string{}
		installer := &Installer{
			Plan: Plan{
				Disk: system.Disk{Path: "/dev/vda", SizeBytes: 64 << 30}, Filesystem: Ext4, Swap: tc.swap,
				Hostname: "wonder", Username: "yanki", UserPassword: "secret", Locale: "en_US.UTF-8", Keymap: "us", Timezone: "UTC",
			},
			Runner: runner, LiveRoot: "/run/archiso/airootfs", Target: target,
			WriteFile: func(path string, data []byte, _ os.FileMode) error {
				relative, _ := filepath.Rel(target, path)
				written["/"+relative] = string(data)
				return nil
			},
		}
		if err := installer.Run(); err != nil {
			t.Fatalf("%s: %v", tc.swap, err)
		}
		commands := strings.Join(runner.Commands, "\n")
		if tc.wantCommand != "" && !strings.Contains(commands, tc.wantCommand) {
			t.Errorf("%s: commands lack %q", tc.swap, tc.wantCommand)
		}
		if tc.swap != SwapFile && strings.Contains(commands, "mkswap") {
			t.Errorf("%s: a swap file was made", tc.swap)
		}
		if tc.wantFile != "" && written[tc.wantFile] == "" {
			t.Errorf("%s: %s not written", tc.swap, tc.wantFile)
		}
		if tc.swap != SwapZram && written["/etc/systemd/zram-generator.conf"] != "" {
			t.Errorf("%s: zram config written", tc.swap)
		}
	}
}
