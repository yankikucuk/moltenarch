package system

import (
	"strings"
	"testing"
)

const sampleLsblk = `{"blockdevices": [
  {"path":"/dev/vda","size":34359738368,"type":"disk","model":null,"tran":"virtio","rm":false,"ro":false,"mountpoints":[null],"children":[
    {"path":"/dev/vda1","size":536870912,"type":"part","fstype":"vfat","parttypename":"EFI System","rm":false,"ro":false,"mountpoints":[null]},
    {"path":"/dev/vda2","size":33822867456,"type":"part","fstype":"ext4","parttypename":"Linux root (ARM-64)","rm":false,"ro":false,"mountpoints":[null]}]},
  {"path":"/dev/sr0","size":1490026496,"type":"rom","model":"QEMU CD-ROM","tran":"scsi","rm":true,"ro":true,"mountpoints":["/run/archiso/bootmnt"]},
  {"path":"/dev/sda","size":16000000000,"type":"disk","model":"Live USB","tran":"usb","rm":true,"ro":false,"mountpoints":[null],
   "children":[{"path":"/dev/sda1","size":16000000000,"type":"part","model":null,"tran":null,"rm":true,"ro":false,"mountpoints":["/run/archiso/bootmnt"]}]},
  {"path":"/dev/loop0","size":900000000,"type":"loop","model":null,"tran":null,"rm":false,"ro":true,"mountpoints":["/run/archiso/airootfs"]}
]}`

func TestParseDisksSkipsLiveMediumAndNonDisks(t *testing.T) {
	disks, err := ParseDisks(sampleLsblk)
	if err != nil {
		t.Fatal(err)
	}
	if len(disks) != 1 || disks[0].Path != "/dev/vda" {
		t.Fatalf("expected only /dev/vda, got %+v", disks)
	}
	if disks[0].Size() != "32.0 GiB" {
		t.Errorf("size = %q", disks[0].Size())
	}
	if len(disks[0].Partitions) != 2 || !disks[0].Partitions[0].IsEFISystem() || disks[0].Partitions[1].IsEFISystem() {
		t.Errorf("partitions parsed wrongly: %+v", disks[0].Partitions)
	}
}

// lsblk prints a flat list when the NAME column is not requested; the
// partitions must still land under their disk.
func TestParseDisksFlatList(t *testing.T) {
	const flat = `{"blockdevices": [
  {"path":"/dev/sr0","size":1647882240,"type":"rom","model":"QEMU DVD-ROM","tran":"scsi","rm":true,"ro":true,"fstype":"iso9660","parttypename":null,"mountpoints":["/run/archiso/bootmnt"]},
  {"path":"/dev/vda","size":34359738368,"type":"disk","model":null,"tran":"virtio","rm":false,"ro":false,"fstype":null,"parttypename":null,"mountpoints":[null]},
  {"path":"/dev/vda1","size":536870912,"type":"part","model":null,"tran":"virtio","rm":false,"ro":false,"fstype":"vfat","parttypename":"EFI System","mountpoints":[null]},
  {"path":"/dev/vda2","size":4294967296,"type":"part","model":null,"tran":"virtio","rm":false,"ro":false,"fstype":"ext4","parttypename":"Linux filesystem","mountpoints":[null]}
]}`
	disks, err := ParseDisks(flat)
	if err != nil {
		t.Fatal(err)
	}
	if len(disks) != 1 || disks[0].Path != "/dev/vda" {
		t.Fatalf("expected /dev/vda alone, got %+v", disks)
	}
	if len(disks[0].Partitions) != 2 || !disks[0].Partitions[0].IsEFISystem() || disks[0].Partitions[1].Path != "/dev/vda2" {
		t.Errorf("flat partitions not attached to the disk: %+v", disks[0].Partitions)
	}
}

// TestOtherSystems finds Windows by filesystem and Linux by os-release.
func TestOtherSystems(t *testing.T) {
	runner := &DryRunner{Outputs: map[string]string{"cat": "NAME=Ubuntu\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\n"}}
	disk := Disk{Path: "/dev/sda", Partitions: []Partition{
		{Path: "/dev/sda1", Filesystem: "vfat", TypeName: "EFI System"},
		{Path: "/dev/sda2", Filesystem: "ntfs", TypeName: "Microsoft basic data"},
		{Path: "/dev/sda3", Filesystem: "ext4", TypeName: "Linux filesystem"},
	}}
	found := OtherSystems(runner, disk)
	if len(found) != 2 || found[0] != "Windows on /dev/sda2" || found[1] != "Ubuntu 24.04 LTS on /dev/sda3" {
		t.Errorf("unexpected systems: %v", found)
	}
	commands := strings.Join(runner.Commands, "\n")
	if !strings.Contains(commands, "mount -o ro /dev/sda3 /run/moltenarch-probe") || !strings.Contains(commands, "umount /run/moltenarch-probe") {
		t.Errorf("the ext4 partition was not probed read-only:\n%s", commands)
	}
}
