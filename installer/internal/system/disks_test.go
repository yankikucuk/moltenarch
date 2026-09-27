package system

import "testing"

const sampleLsblk = `{"blockdevices": [
  {"path":"/dev/vda","size":34359738368,"type":"disk","model":null,"tran":"virtio","rm":false,"ro":false,"mountpoints":[null],"children":[]},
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
}
