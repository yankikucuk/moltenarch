// Package install holds the installation plan and the steps that carry it
// out. The plan is pure data with validation; the steps drive commands
// through a system.Runner so they can be dry-run and tested.
package install

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/yankikucuk/moltenarch/installer/internal/system"
)

// Filesystem is the root filesystem type.
type Filesystem string

// Supported root filesystems.
const (
	Ext4  Filesystem = "ext4"
	Btrfs Filesystem = "btrfs"
)

// DiskMode says how the target disk is used.
type DiskMode string

// Disk modes.
const (
	// EraseDisk wipes the disk and creates a fresh GPT layout.
	EraseDisk DiskMode = "erase"
	// UsePartitions formats an existing partition as root and reuses an
	// existing EFI system partition; nothing else on the disk is touched.
	UsePartitions DiskMode = "partitions"
)

// Plan describes one installation completely. It is filled in by the UI and
// validated before anything is written to disk.
type Plan struct {
	Disk          system.Disk
	DiskMode      DiskMode
	RootPartition system.Partition // UsePartitions only: formatted as root
	ESPPartition  system.Partition // UsePartitions only: kept, must be FAT
	Filesystem    Filesystem
	Encrypt       bool
	Passphrase    string

	// Optional Wi-Fi joined during installation; the connection profile is
	// copied to the installed system.
	WifiNetwork  system.WifiNetwork
	WifiPassword string

	Hostname     string
	Username     string
	UserPassword string
	RootPassword string // empty locks the root account

	Locale   string // en_US.UTF-8
	Keymap   string // us
	Timezone string // Europe/Istanbul
}

var (
	hostnamePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	usernamePattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
)

// Validate returns every problem with the plan, or nil when it can run.
func (p Plan) Validate() error {
	var problems []string
	if p.Disk.Path == "" {
		problems = append(problems, "no disk selected")
	}
	if p.Disk.SizeBytes > 0 && p.Disk.SizeBytes < 8<<30 {
		problems = append(problems, "the disk is smaller than 8 GiB")
	}
	switch p.DiskMode {
	case EraseDisk, "":
	case UsePartitions:
		if p.RootPartition.Path == "" {
			problems = append(problems, "no root partition selected")
		} else if p.RootPartition.SizeBytes > 0 && p.RootPartition.SizeBytes < 8<<30 {
			problems = append(problems, "the root partition is smaller than 8 GiB")
		}
		if p.ESPPartition.Path == "" {
			problems = append(problems, "no EFI system partition selected")
		} else if !p.ESPPartition.IsEFISystem() {
			problems = append(problems, "the chosen EFI system partition is not FAT formatted")
		}
		if p.RootPartition.Path != "" && p.RootPartition.Path == p.ESPPartition.Path {
			problems = append(problems, "root and EFI system partition must differ")
		}
	default:
		problems = append(problems, fmt.Sprintf("unknown disk mode %q", p.DiskMode))
	}
	if p.Filesystem != Ext4 && p.Filesystem != Btrfs {
		problems = append(problems, fmt.Sprintf("unsupported filesystem %q", p.Filesystem))
	}
	if p.Encrypt && len(p.Passphrase) < 8 {
		problems = append(problems, "the encryption passphrase needs at least 8 characters")
	}
	if !hostnamePattern.MatchString(p.Hostname) {
		problems = append(problems, "hostname must be lowercase letters, digits and hyphens")
	}
	if !usernamePattern.MatchString(p.Username) {
		problems = append(problems, "username must start with a letter and use lowercase letters, digits, - or _")
	}
	if p.Username == "root" || p.Username == "liveuser" {
		problems = append(problems, "that username is reserved")
	}
	if len(p.UserPassword) < 4 {
		problems = append(problems, "the user password needs at least 4 characters")
	}
	if p.Locale == "" || p.Keymap == "" || p.Timezone == "" {
		problems = append(problems, "locale, keymap and timezone must be chosen")
	}
	if len(problems) == 0 {
		return nil
	}
	return errors.New(strings.Join(problems, "; "))
}

// Summary lists what the installer will do, for the confirmation screen.
func (p Plan) Summary() []string {
	encryption := "no"
	if p.Encrypt {
		encryption = "LUKS2"
	}
	root := "locked (use sudo)"
	if p.RootPassword != "" {
		root = "set"
	}
	var diskLines []string
	if p.DiskMode == UsePartitions {
		diskLines = []string{
			fmt.Sprintf("Disk:        %s  (%s, %s), existing partitions kept", p.Disk.Path, p.Disk.Size(), strings.TrimSpace(p.Disk.Model)),
			fmt.Sprintf("Root:        %s — FORMATTED as %s, its data is erased", p.RootPartition.Path, p.Filesystem),
			fmt.Sprintf("EFI:         %s — kept, boot entry added", p.ESPPartition.Path),
		}
	} else {
		diskLines = []string{
			fmt.Sprintf("Disk:        %s  (%s, %s) — ALL DATA WILL BE ERASED", p.Disk.Path, p.Disk.Size(), strings.TrimSpace(p.Disk.Model)),
			fmt.Sprintf("Layout:      GPT, 512 MiB EFI system partition, %s root", p.Filesystem),
		}
	}
	wifi := "not configured"
	if p.WifiNetwork.SSID != "" {
		wifi = p.WifiNetwork.SSID
	}
	return append(diskLines,
		fmt.Sprintf("Encryption:  %s", encryption),
		fmt.Sprintf("Hostname:    %s", p.Hostname),
		fmt.Sprintf("User:        %s (sudo via wheel)", p.Username),
		fmt.Sprintf("Root:        %s", root),
		fmt.Sprintf("Locale:      %s, keymap %s, timezone %s", p.Locale, p.Keymap, p.Timezone),
		fmt.Sprintf("Wi-Fi:       %s", wifi),
		"Bootloader:  systemd-boot (UEFI)",
	)
}
