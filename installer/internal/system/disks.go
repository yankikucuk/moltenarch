package system

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Disk is a whole block device that can hold an installation.
type Disk struct {
	Path       string // /dev/sda, /dev/nvme0n1, /dev/vda
	SizeBytes  int64
	Model      string
	Transport  string // sata, nvme, usb, virtio, ...
	Removable  bool
	Partitions []Partition
}

// Partition is an existing partition on a disk.
type Partition struct {
	Path       string // /dev/vda2
	SizeBytes  int64
	Filesystem string // ext4, vfat, ... or "" when unformatted
	TypeName   string // GPT partition type name, e.g. "EFI System"
}

// IsEFISystem reports whether the partition can serve as the EFI system
// partition: typed as such, or at least formatted FAT.
func (p Partition) IsEFISystem() bool {
	return strings.Contains(strings.ToLower(p.TypeName), "efi") || p.Filesystem == "vfat"
}

// Label is the one-line description shown in the partition pickers.
func (p Partition) Label() string {
	filesystem := p.Filesystem
	if filesystem == "" {
		filesystem = "unformatted"
	}
	typeName := p.TypeName
	if typeName == "" {
		typeName = "unknown type"
	}
	return fmt.Sprintf("%s  %s  %s (%s)", p.Path, HumanSize(p.SizeBytes), filesystem, typeName)
}

// Size returns a human-readable size such as "64.0 GiB".
func (d Disk) Size() string {
	return HumanSize(d.SizeBytes)
}

// Label is the one-line description shown in the disk picker.
func (d Disk) Label() string {
	model := strings.TrimSpace(d.Model)
	if model == "" {
		model = "unknown model"
	}
	extra := d.Transport
	if d.Removable {
		extra += ", removable"
	}
	return fmt.Sprintf("%s  %s  %s (%s)", d.Path, d.Size(), model, strings.Trim(extra, ", "))
}

// HumanSize formats bytes with binary units.
func HumanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	value := float64(bytes)
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	index := -1
	for value >= unit && index < len(units)-1 {
		value /= unit
		index++
	}
	return fmt.Sprintf("%.1f %s", value, units[index])
}

// lsblkOutput mirrors the JSON that `lsblk -J` prints.
type lsblkOutput struct {
	BlockDevices []lsblkDevice `json:"blockdevices"`
}

type lsblkDevice struct {
	Path        string        `json:"path"`
	Size        int64         `json:"size"`
	Type        string        `json:"type"`
	Model       *string       `json:"model"`
	Transport   *string       `json:"tran"`
	Removable   bool          `json:"rm"`
	ReadOnly    bool          `json:"ro"`
	Filesystem  *string       `json:"fstype"`
	PartType    *string       `json:"parttypename"`
	Mountpoints []*string     `json:"mountpoints"`
	Children    []lsblkDevice `json:"children"`
}

// ListDisks returns the disks an installation may target: whole devices
// that are not read-only and do not hold the running live system.
func ListDisks(runner Runner) ([]Disk, error) {
	// --tree is explicit: lsblk nests partitions under their disk only when
	// the NAME column is printed, and this output uses PATH instead.
	output, err := runner.Run("lsblk", "--json", "--bytes", "--tree", "--output", "PATH,SIZE,TYPE,MODEL,TRAN,RM,RO,FSTYPE,PARTTYPENAME,MOUNTPOINTS")
	if err != nil {
		return nil, err
	}
	return ParseDisks(output)
}

// ParseDisks turns lsblk JSON into candidate disks. Split out for tests.
func ParseDisks(lsblkJSON string) ([]Disk, error) {
	var parsed lsblkOutput
	if err := json.Unmarshal([]byte(lsblkJSON), &parsed); err != nil {
		return nil, fmt.Errorf("parsing lsblk output: %w", err)
	}
	var disks []Disk
	for _, device := range nestPartitions(parsed.BlockDevices) {
		if device.Type != "disk" || device.ReadOnly || device.Size == 0 {
			continue
		}
		if holdsLiveSystem(device) {
			continue
		}
		disk := Disk{Path: device.Path, SizeBytes: device.Size, Removable: device.Removable}
		if device.Model != nil {
			disk.Model = *device.Model
		}
		if device.Transport != nil {
			disk.Transport = *device.Transport
		}
		for _, child := range device.Children {
			if child.Type != "part" {
				continue
			}
			partition := Partition{Path: child.Path, SizeBytes: child.Size}
			if child.Filesystem != nil {
				partition.Filesystem = *child.Filesystem
			}
			if child.PartType != nil {
				partition.TypeName = *child.PartType
			}
			disk.Partitions = append(disk.Partitions, partition)
		}
		disks = append(disks, disk)
	}
	return disks, nil
}

// nestPartitions accepts both shapes lsblk can print: a tree (partitions as
// children of their disk) and a flat list (every device at the top level,
// as lsblk prints without --tree when the NAME column is absent). Flat
// partitions are attached to the last disk whose path prefixes theirs.
func nestPartitions(devices []lsblkDevice) []lsblkDevice {
	var nested []lsblkDevice
	for _, device := range devices {
		if device.Type == "part" && len(nested) > 0 {
			parent := &nested[len(nested)-1]
			if parent.Type == "disk" && strings.HasPrefix(device.Path, parent.Path) {
				parent.Children = append(parent.Children, device)
				continue
			}
		}
		nested = append(nested, device)
	}
	return nested
}

// holdsLiveSystem reports whether the device or one of its partitions is
// mounted as the live medium; installing over it would destroy the source.
func holdsLiveSystem(device lsblkDevice) bool {
	for _, mount := range device.Mountpoints {
		if mount != nil && strings.HasPrefix(*mount, "/run/archiso") {
			return true
		}
	}
	for _, child := range device.Children {
		if holdsLiveSystem(child) {
			return true
		}
	}
	return false
}

// OtherSystems names the operating systems found on a disk's partitions:
// Windows on NTFS partitions, and Linux systems by the PRETTY_NAME of their
// /etc/os-release, read through a read-only mount. Partitions that cannot
// be mounted or hold no system are skipped. Used for the summary only.
func OtherSystems(runner Runner, disk Disk) []string {
	var found []string
	for _, partition := range disk.Partitions {
		switch partition.Filesystem {
		case "ntfs":
			found = append(found, "Windows on "+partition.Path)
		case "ext4", "btrfs", "xfs", "f2fs":
			if name := linuxSystemName(runner, partition.Path); name != "" {
				found = append(found, name+" on "+partition.Path)
			}
		}
	}
	return found
}

// linuxSystemName mounts the partition read-only and reads PRETTY_NAME.
func linuxSystemName(runner Runner, device string) string {
	const probe = "/run/moltenarch-probe"
	if _, err := runner.Run("mkdir", "-p", probe); err != nil {
		return ""
	}
	if _, err := runner.Run("mount", "-o", "ro", device, probe); err != nil {
		return ""
	}
	defer runner.Run("umount", probe) //nolint:errcheck
	// A btrfs root usually lives in a subvolume; look there too.
	for _, candidate := range []string{probe + "/etc/os-release", probe + "/@/etc/os-release"} {
		output, err := runner.Run("cat", candidate)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(output, "\n") {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
			}
		}
	}
	return ""
}

// PartitionPath returns the device path of partition number on disk,
// following the kernel naming rule: devices whose name ends in a digit
// (nvme0n1, mmcblk0) get a "p" separator.
func PartitionPath(disk string, number int) string {
	last := disk[len(disk)-1]
	if last >= '0' && last <= '9' {
		return fmt.Sprintf("%sp%d", disk, number)
	}
	return fmt.Sprintf("%s%d", disk, number)
}
