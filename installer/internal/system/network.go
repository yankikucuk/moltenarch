package system

import (
	"fmt"
	"strings"
)

// WifiNetwork is one access point reported by NetworkManager.
type WifiNetwork struct {
	SSID     string
	Security string // "" for open networks
	Signal   int    // 0..100
	InUse    bool
}

// Label is the one-line description shown in the network picker.
func (n WifiNetwork) Label() string {
	security := n.Security
	if security == "" {
		security = "open"
	}
	marker := "  "
	if n.InUse {
		marker = "* "
	}
	return fmt.Sprintf("%s%-32s %3d%%  %s", marker, n.SSID, n.Signal, security)
}

// ScanWifi asks NetworkManager for the visible networks (a rescan is
// requested first so a fresh live system shows something).
func ScanWifi(runner Runner) ([]WifiNetwork, error) {
	_, _ = runner.Run("nmcli", "device", "wifi", "rescan")
	output, err := runner.Run("nmcli", "--terse", "--fields", "IN-USE,SSID,SECURITY,SIGNAL", "device", "wifi", "list")
	if err != nil {
		return nil, err
	}
	return ParseWifiList(output), nil
}

// ParseWifiList turns `nmcli --terse` output into networks, strongest
// first and without duplicates or hidden networks. Split out for tests.
func ParseWifiList(output string) []WifiNetwork {
	seen := map[string]bool{}
	var networks []WifiNetwork
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		fields := splitTerse(line)
		if len(fields) < 4 || fields[1] == "" || seen[fields[1]] {
			continue
		}
		var signal int
		fmt.Sscanf(fields[3], "%d", &signal)
		seen[fields[1]] = true
		networks = append(networks, WifiNetwork{
			SSID: fields[1], Security: strings.TrimSpace(fields[2]), Signal: signal, InUse: strings.TrimSpace(fields[0]) == "*",
		})
	}
	// Insertion sort by signal, strongest first; the list is short.
	for i := 1; i < len(networks); i++ {
		for j := i; j > 0 && networks[j].Signal > networks[j-1].Signal; j-- {
			networks[j], networks[j-1] = networks[j-1], networks[j]
		}
	}
	return networks
}

// splitTerse splits one nmcli --terse line on unescaped colons.
func splitTerse(line string) []string {
	var fields []string
	var current strings.Builder
	escaped := false
	for _, character := range line {
		switch {
		case escaped:
			current.WriteRune(character)
			escaped = false
		case character == '\\':
			escaped = true
		case character == ':':
			fields = append(fields, current.String())
			current.Reset()
		default:
			current.WriteRune(character)
		}
	}
	fields = append(fields, current.String())
	return fields
}

// ConnectWifi joins a network; the password goes through stdin-free nmcli
// arguments because nmcli has no other channel, so it may appear in the
// process list for the duration of the call. The saved connection profile
// is copied to the installed system with the rest of /etc.
func ConnectWifi(runner Runner, network WifiNetwork, password string) error {
	args := []string{"device", "wifi", "connect", network.SSID}
	if password != "" {
		args = append(args, "password", password)
	}
	_, err := runner.Run("nmcli", args...)
	return err
}
