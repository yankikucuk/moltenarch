package system

import "testing"

func TestParseWifiListSortsAndDeduplicates(t *testing.T) {
	output := "*:Home:WPA2:70\n :Cafe\\: Free:--:40\n :Home:WPA2:65\n ::WPA2:90\n :Office:WPA2 802.1X:88\n"
	networks := ParseWifiList(output)
	if len(networks) != 3 {
		t.Fatalf("expected 3 networks, got %+v", networks)
	}
	if networks[0].SSID != "Office" || networks[1].SSID != "Home" || networks[2].SSID != "Cafe: Free" {
		t.Errorf("wrong order: %+v", networks)
	}
	if !networks[1].InUse {
		t.Errorf("Home should be marked in use")
	}
}
