package system

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Disk is a whole block device that can hold an installation.
type Disk struct {
	Path      string // /dev/sda, /dev/nvme0n1, /dev/vda
	SizeBytes int64
	Model     string
	Transport string // sata, nvme, usb, virtio, ...
	Removable bool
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
	Mountpoints []*string     `json:"mountpoints"`
	Children    []lsblkDevice `json:"children"`
}

// ListDisks returns the disks an installation may target: whole devices
// that are not read-only and do not hold the running live system.
func ListDisks(runner Runner) ([]Disk, error) {
	output, err := runner.Run("lsblk", "--json", "--bytes", "--output", "PATH,SIZE,TYPE,MODEL,TRAN,RM,RO,MOUNTPOINTS")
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
	for _, device := range parsed.BlockDevices {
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
		disks = append(disks, disk)
	}
	return disks, nil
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
