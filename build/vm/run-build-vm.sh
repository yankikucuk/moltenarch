#!/usr/bin/env bash
# Boots the MoltenArch build VM.
#
# Usage:
#   run-build-vm.sh            foreground, serial console on this terminal
#   run-build-vm.sh --daemon   background; console log in state/console.log
#   run-build-vm.sh --stop     power off a background VM
#
# SSH is forwarded to localhost:$VM_SSH_PORT (default 2222); use
# ssh-build-vm.sh to connect. In the foreground, QEMU's monitor is on the
# same terminal: press Ctrl-a then x to quit.

set -euo pipefail

# shellcheck source-path=SCRIPTDIR
# shellcheck source=vm.conf.sh
source "$(dirname "${BASH_SOURCE[0]}")/vm.conf.sh"

PID_FILE="$STATE_DIR/${VM_NAME}.pid"
CONSOLE_LOG="$STATE_DIR/console.log"
MONITOR_SOCKET="$STATE_DIR/monitor.sock"

MODE="foreground"
case "${1:-}" in
	"") ;;
	--daemon) MODE="daemon" ;;
	--stop) MODE="stop" ;;
	-h|--help)
		sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
		exit 0
		;;
	*) die "unknown argument: $1" ;;
esac

# True when a VM started by --daemon is still running.
vm_is_running() {
	[ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null
}

if [ "$MODE" = "stop" ]; then
	vm_is_running || die "no background VM is running"
	log "sending ACPI power-off"
	printf 'system_powerdown\n' | nc -U "$MONITOR_SOCKET" >/dev/null
	for _ in $(seq 1 60); do
		vm_is_running || { log "VM stopped"; rm -f "$PID_FILE"; exit 0; }
		sleep 1
	done
	die "VM did not stop within 60 seconds"
fi

[ -f "$VM_DISK" ] || die "no VM disk at $VM_DISK. Run create-build-vm.sh first."
vm_is_running && die "VM already running (pid $(cat "$PID_FILE"))"

qemu_args=()
while IFS= read -r line; do qemu_args+=("$line"); done < <(qemu_base_args)

if [ "$MODE" = "daemon" ]; then
	# Replace -nographic (the last base argument) with a logged serial port and
	# a monitor socket so the VM has no terminal attached. The index arithmetic
	# is for macOS's Bash 3.2, which has no negative subscripts.
	unset "qemu_args[$(( ${#qemu_args[@]} - 1 ))]"
	qemu_args+=(
		-display none
		-serial "file:$CONSOLE_LOG"
		-monitor "unix:$MONITOR_SOCKET,server,nowait"
		-pidfile "$PID_FILE"
		-daemonize
	)
	log "starting VM in background (console: $CONSOLE_LOG, ssh: localhost:$VM_SSH_PORT)"
	"$QEMU_BIN" "${qemu_args[@]}"
	exit 0
fi

log "starting VM (ssh: localhost:$VM_SSH_PORT; Ctrl-a x quits)"
exec "$QEMU_BIN" "${qemu_args[@]}"
