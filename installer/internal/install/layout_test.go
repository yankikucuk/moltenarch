package install

import (
	"strings"
	"testing"

	"github.com/yankikucuk/moltenarch/installer/internal/system"
)

func TestFstabExt4(t *testing.T) {
	got := Fstab(Ext4, "UUID=root-uuid", "esp-uuid", false, SwapZram)
	for _, want := range []string{"UUID=root-uuid  /  ext4", "UUID=esp-uuid  /boot  vfat"} {
		if !strings.Contains(got, want) {
			t.Errorf("fstab missing %q:\n%s", want, got)
		}
	}
}

func TestFstabBtrfsHasSubvolumes(t *testing.T) {
	got := Fstab(Btrfs, "UUID=root-uuid", "esp-uuid", true, SwapZram)
	if !strings.Contains(got, "subvol=@,") || !strings.Contains(got, "subvol=@home,") || !strings.Contains(got, "subvol=@snapshots,") {
		t.Errorf("btrfs fstab lacks subvolumes:\n%s", got)
	}
	if strings.Contains(Fstab(Btrfs, "UUID=root-uuid", "esp-uuid", false, SwapZram), "@snapshots") {
		t.Error("fstab mounts @snapshots although snapshots are off")
	}
}

func TestFstabSwapFile(t *testing.T) {
	got := Fstab(Ext4, "UUID=root-uuid", "esp-uuid", false, SwapFile)
	if !strings.Contains(got, "/swapfile  none  swap") {
		t.Errorf("fstab lacks the swap file:\n%s", got)
	}
	if strings.Contains(Fstab(Ext4, "UUID=root-uuid", "esp-uuid", false, SwapZram), "swapfile") {
		t.Error("fstab has a swap file line with zram")
	}
}

func TestKernelOptions(t *testing.T) {
	cases := []struct {
		name       string
		filesystem Filesystem
		encrypt    bool
		want       []string
	}{
		{"plain ext4", Ext4, false, []string{"root=UUID=root-uuid", "rw", "splash", "plymouth.ignore-serial-consoles"}},
		{"btrfs", Btrfs, false, []string{"rootflags=subvol=@"}},
		{"encrypted", Ext4, true, []string{"cryptdevice=UUID=luks-uuid:cryptroot", "root=/dev/mapper/cryptroot"}},
	}
	for _, c := range cases {
		got := KernelOptions(c.filesystem, c.encrypt, "UUID=root-uuid", "luks-uuid")
		for _, want := range c.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: options %q lack %q", c.name, got, want)
			}
		}
	}
}

func TestMkinitcpioHooksEncrypt(t *testing.T) {
	if !strings.Contains(MkinitcpioHooks(true), " encrypt filesystems") {
		t.Errorf("encrypt hook must precede filesystems: %s", MkinitcpioHooks(true))
	}
	if strings.Contains(MkinitcpioHooks(false), "encrypt") {
		t.Errorf("unencrypted hooks must not contain encrypt")
	}
}

func TestRsyncExcludesLiveOnlyPaths(t *testing.T) {
	args := strings.Join(RsyncArguments("/run/archiso/airootfs", "/mnt/moltenarch"), " ")
	for _, want := range []string{"--exclude=/home/liveuser", "--exclude=/etc/machine-id", "/run/archiso/airootfs/ /mnt/moltenarch/"} {
		if !strings.Contains(args, want) {
			t.Errorf("rsync arguments lack %q: %s", want, args)
		}
	}
}

func TestPlanValidate(t *testing.T) {
	valid := Plan{
		Disk: system.Disk{Path: "/dev/vda", SizeBytes: 32 << 30}, Filesystem: Ext4,
		Hostname: "moltenarch", Username: "yanki", UserPassword: "secret",
		Locale: "en_US.UTF-8", Keymap: "us", Timezone: "Europe/Istanbul",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid plan rejected: %v", err)
	}
	invalid := valid
	invalid.Username = "Root User"
	invalid.Encrypt = true
	invalid.Passphrase = "short"
	err := invalid.Validate()
	if err == nil {
		t.Fatal("invalid plan accepted")
	}
	for _, want := range []string{"username", "passphrase"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("validation error lacks %q: %v", want, err)
		}
	}
}

func TestPartitionPath(t *testing.T) {
	cases := map[string]string{"/dev/sda": "/dev/sda2", "/dev/vda": "/dev/vda2", "/dev/nvme0n1": "/dev/nvme0n1p2", "/dev/mmcblk0": "/dev/mmcblk0p2"}
	for disk, want := range cases {
		if got := system.PartitionPath(disk, 2); got != want {
			t.Errorf("PartitionPath(%s) = %s, want %s", disk, got, want)
		}
	}
}
