#!/usr/bin/env bash
# Opens an SSH session to the build VM, or runs a command in it.
#
# Usage:
#   ssh-build-vm.sh                 interactive root shell
#   ssh-build-vm.sh <command...>    run a command and return its exit code
#   ssh-build-vm.sh --wait          block until SSH answers (up to 5 minutes)
#
# Host key checking is disabled on purpose: the VM is local, reachable only on
# localhost, and is recreated from scratch regularly.

set -euo pipefail

# shellcheck source-path=SCRIPTDIR
# shellcheck source=vm.conf.sh
source "$(dirname "${BASH_SOURCE[0]}")/vm.conf.sh"

SSH_OPTIONS=(
	-i "$VM_SSH_KEY"
	-p "$VM_SSH_PORT"
	-o StrictHostKeyChecking=no
	-o UserKnownHostsFile=/dev/null
	-o LogLevel=ERROR
	-o ConnectTimeout=5
)

if [ "${1:-}" = "--wait" ]; then
	for _ in $(seq 1 60); do
		if ssh "${SSH_OPTIONS[@]}" root@localhost true 2>/dev/null; then
			exit 0
		fi
		sleep 5
	done
	die "SSH did not answer within 5 minutes"
fi

exec ssh "${SSH_OPTIONS[@]}" root@localhost "$@"
