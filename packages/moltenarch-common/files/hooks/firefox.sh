#!/usr/bin/env bash
# Theme hook: copy the generated Firefox userChrome.css into every Firefox
# profile of this user, so the browser chrome follows the theme after its
# next start. Profiles that do not exist yet get the file on first launch
# through the next theme change.
#
# Firefox 156 and later keep profiles under $XDG_CONFIG_HOME/mozilla;
# older releases and LibreWolf use the dot directories in $HOME. All of
# them are searched so that an upgraded system keeps working.
set -euo pipefail
CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
source_css="$CONFIG_HOME/moltenarch/firefox/userChrome.css"
[[ -f "$source_css" ]] || exit 0
profile_roots=(
	"$CONFIG_HOME/mozilla/firefox"
	"$CONFIG_HOME/librewolf"
	"$HOME/.mozilla/firefox"
	"$HOME/.librewolf"
)
for profiles_root in "${profile_roots[@]}"; do
	[[ -d "$profiles_root" ]] || continue
	for profile in "$profiles_root"/*/; do
		[[ -f "$profile/prefs.js" ]] || continue
		install -Dm644 "$source_css" "$profile/chrome/userChrome.css"
	done
done
