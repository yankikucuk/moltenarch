#!/usr/bin/env bash
# Runs the whole QEMU verification matrix against one ISO and writes a report.
#
# Usage: run-all-tests.sh [iso file] [--quick] [--fail-fast]
#   iso file     defaults to the newest ISO in build/iso/out/
#   --quick      boot test, one theme in the i3 session and a plain install
#                only (about 15 minutes instead of well over an hour)
#   --fail-fast  stop at the first failure instead of running everything
#
# The matrix:
#   boot            test-iso.sh           serial console, kernel, network, packages
#   themes-i3       screenshot-themes.sh  Rose and Honey in the i3 session
#   themes-sway     screenshot-themes.sh  Rose in the Sway session
#   themes-bspwm    screenshot-themes.sh  Rose in the bspwm session
#   install-plain   test-install.sh       whole disk, ext4, login screen reached
#   install-encrypt test-install.sh       LUKS2, passphrase typed into Plymouth
#   install-reuse   test-install.sh       pre-partitioned disk, data kept
#   install-btrfs   test-install.sh       btrfs with snapshots, zram swap
#
# Each test's output goes to out/test/report/<name>.log; the summary is
# printed and written to out/test/report/report.md. Exit code 0 means every
# test passed. Tests run one after another because they share the QEMU
# monitor socket and the display.

set -uo pipefail

ISO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source-path=SCRIPTDIR/../vm
# shellcheck source=../vm/vm.conf.sh
source "$ISO_DIR/../vm/vm.conf.sh"

ISO_FILE=""
QUICK=false
FAIL_FAST=false
for argument in "$@"; do
	case "$argument" in
		--quick) QUICK=true ;;
		--fail-fast) FAIL_FAST=true ;;
		-h|--help) sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
		*) ISO_FILE="$argument" ;;
	esac
done
if [ -z "$ISO_FILE" ]; then
	ISO_FILE="$(find "$ISO_DIR/out" -maxdepth 1 -name '*.iso' -print0 2>/dev/null | xargs -0 ls -t 2>/dev/null | head -1 || true)"
fi
[ -f "$ISO_FILE" ] || die "no ISO found; pass a path or run build-iso-in-vm.sh"

REPORT_DIR="$ISO_DIR/out/test/report"
REPORT_FILE="$REPORT_DIR/report.md"
mkdir -p "$REPORT_DIR"
rm -f "$REPORT_DIR"/*.log "$REPORT_FILE"

# name | command (run from build/iso with the ISO as first argument)
if [ "$QUICK" = true ]; then
	TESTS=(
		"boot|./test-iso.sh"
		"themes-i3|./screenshot-themes.sh --session i3 rose"
		"install-plain|./test-install.sh"
	)
else
	TESTS=(
		"boot|./test-iso.sh"
		"themes-i3|./screenshot-themes.sh --session i3 rose honey"
		"themes-sway|./screenshot-themes.sh --session sway rose"
		"themes-bspwm|./screenshot-themes.sh --session bspwm rose"
		"install-plain|./test-install.sh"
		"install-encrypt|./test-install.sh --encrypt"
		"install-reuse|./test-install.sh --reuse"
		"install-btrfs|./test-install.sh --btrfs"
	)
fi

results=()
failed=0
matrix_start=$(date +%s)
log "ISO: $(basename "$ISO_FILE")"
log "running $(( ${#TESTS[@]} )) tests$([ "$QUICK" = true ] && echo ' (quick)')"
for entry in "${TESTS[@]}"; do
	name="${entry%%|*}"
	command="${entry#*|}"
	log "$name: $command"
	start=$(date +%s)
	# The ISO path is inserted right after the script; the options are a
	# word list on purpose, so they are split into an array first.
	read -r -a words <<<"$command"
	script="${words[0]}"
	options=("${words[@]:1}")
	# ${options[@]+...}: an empty array is an unbound variable for macOS bash 3.2.
	if (cd "$ISO_DIR" && "$script" "$ISO_FILE" ${options[@]+"${options[@]}"} >"$REPORT_DIR/$name.log" 2>&1); then
		status="PASS"
	else
		status="FAIL"
		failed=$((failed + 1))
	fi
	duration=$(( $(date +%s) - start ))
	results+=("$name|$status|$duration")
	log "$name: $status in ${duration}s"
	if [ "$status" = "FAIL" ] && [ "$FAIL_FAST" = true ]; then
		log "stopping at the first failure (--fail-fast)"
		break
	fi
done
total=$(( $(date +%s) - matrix_start ))

{
	echo "# MoltenArch test report"
	echo
	echo "- ISO: \`$(basename "$ISO_FILE")\`"
	echo "- Date: $(date '+%Y-%m-%d %H:%M')"
	echo "- Mode: $([ "$QUICK" = true ] && echo quick || echo full)"
	echo "- Result: $([ "$failed" -eq 0 ] && echo 'all passed' || echo "$failed failed")"
	echo "- Duration: $((total / 60)) min $((total % 60)) s"
	echo
	echo "| Test | Result | Duration |"
	echo "|------|--------|----------|"
	for result in "${results[@]}"; do
		IFS='|' read -r name status duration <<<"$result"
		echo "| $name | $status | $((duration / 60)) min $((duration % 60)) s |"
	done
	echo
	echo "Logs: \`build/iso/out/test/report/<test>.log\`; screenshots under \`build/iso/out/test/\`."
} >"$REPORT_FILE"

echo
sed -n '/^| Test/,$p' "$REPORT_FILE" | sed '/^$/,$d'
echo
log "report: $REPORT_FILE"
if [ "$failed" -eq 0 ]; then
	log "all ${#results[@]} tests passed in $((total / 60)) min"
	exit 0
fi
log "$failed of ${#results[@]} tests failed"
exit 1
