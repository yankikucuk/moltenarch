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
			Disk: system.Disk{Path: "/dev/nvme0n1", SizeBytes: 64 << 30}, Filesystem: Btrfs, Encrypt: true, Passphrase: "correct horse",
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
