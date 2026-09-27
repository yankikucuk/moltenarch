package system

import (
	"bufio"
	"os"
	"sort"
	"strings"
)

// Locale is a glibc locale offered by the installer.
type Locale struct {
	Code string // en_US.UTF-8
	Name string // English (United States)
}

// Locales lists the locales the installer offers. The list is deliberately
// short; any other locale can be enabled after installation in locale.gen.
func Locales() []Locale {
	return []Locale{
		{"en_US.UTF-8", "English (United States)"},
		{"en_GB.UTF-8", "English (United Kingdom)"},
		{"tr_TR.UTF-8", "Türkçe"},
		{"de_DE.UTF-8", "Deutsch"},
		{"fr_FR.UTF-8", "Français"},
		{"es_ES.UTF-8", "Español"},
		{"it_IT.UTF-8", "Italiano"},
		{"pt_BR.UTF-8", "Português (Brasil)"},
		{"ru_RU.UTF-8", "Русский"},
		{"ja_JP.UTF-8", "日本語"},
	}
}

// Keymap is a console keyboard layout.
type Keymap struct {
	Code string // us, trq, de
	Name string
}

// Keymaps lists the console keymaps the installer offers.
func Keymaps() []Keymap {
	return []Keymap{
		{"us", "US (QWERTY)"},
		{"uk", "UK"},
		{"trq", "Turkish Q"},
		{"trf", "Turkish F"},
		{"de", "German"},
		{"fr", "French"},
		{"es", "Spanish"},
		{"it", "Italian"},
		{"br-abnt2", "Portuguese (Brazil)"},
		{"ru", "Russian"},
		{"jp106", "Japanese"},
	}
}

// Timezones reads the zone list from the tzdata table on the live system,
// falling back to a short built-in list when the file is missing.
func Timezones() []string {
	file, err := os.Open("/usr/share/zoneinfo/zone1970.tab")
	if err != nil {
		return []string{"UTC", "Europe/Istanbul", "Europe/Berlin", "Europe/London", "America/New_York", "Asia/Tokyo"}
	}
	defer file.Close()
	zones := []string{"UTC"}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) >= 3 {
			zones = append(zones, fields[2])
		}
	}
	sort.Strings(zones[1:])
	return zones
}
