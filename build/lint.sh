#!/usr/bin/env bash
# Static checks for the whole repository, run on the Mac before a release
# (make-release.sh refuses to continue when they fail) and by hand any time:
#
#   bash     shellcheck on every bash script (build tools, commands, hooks)
#   python   byte-compiles every Python file and command
#   go       gofmt and go vet on the installer
#
# Usage: lint.sh
# Exit code 0 means everything passed; findings are printed as they come.

set -uo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT" || exit 1
failures=0

log() {
	printf '[lint] %s\n' "$*" >&2
}

# Bash scripts: anything with a bash shebang, plus *.sh, outside outputs.
bash_scripts() {
	git ls-files | grep -vE '^build/(iso|repo|release)/out/' | while read -r file; do
		[[ -f "$file" ]] || continue
		if [[ "$file" == *.sh ]] || head -1 "$file" 2>/dev/null | grep -qE '^#!.*\bbash\b'; then
			printf '%s\n' "$file"
		fi
	done
}

python_scripts() {
	git ls-files | while read -r file; do
		[[ -f "$file" ]] || continue
		if [[ "$file" == *.py ]] || head -1 "$file" 2>/dev/null | grep -qE '^#!.*\bpython3?\b'; then
			printf '%s\n' "$file"
		fi
	done
}

if command -v shellcheck >/dev/null; then
	scripts=()
	while read -r file; do scripts+=("$file"); done < <(bash_scripts)
	log "shellcheck on ${#scripts[@]} scripts"
	# SC1091 (sourced files not followed) is noise here: every script sources
	# a config next to it that shellcheck cannot see without -x.
	if ! shellcheck --exclude=SC1091 "${scripts[@]}"; then
		failures=$((failures + 1))
	fi
else
	log "shellcheck not installed; skipped"
fi

scripts=()
while read -r file; do scripts+=("$file"); done < <(python_scripts)
log "python compile on ${#scripts[@]} files"
if ! python3 -m py_compile "${scripts[@]}"; then
	failures=$((failures + 1))
fi
find . -name __pycache__ -type d -prune -exec rm -rf {} + 2>/dev/null || true

if command -v go >/dev/null && [[ -d installer ]]; then
	log "gofmt and go vet on the installer"
	unformatted="$(cd installer && gofmt -l .)"
	if [[ -n "$unformatted" ]]; then
		log "gofmt would change: $unformatted"
		failures=$((failures + 1))
	fi
	if ! (cd installer && go vet ./...); then
		failures=$((failures + 1))
	fi
else
	log "go not installed; skipped"
fi

if [[ "$failures" -eq 0 ]]; then
	log "all checks passed"
	exit 0
fi
log "$failures check(s) failed"
exit 1
