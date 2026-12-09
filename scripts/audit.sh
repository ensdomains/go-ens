#!/usr/bin/env bash
# Structural audit of the hand-written code: functions no test reaches, weak
# types, and imports that break the package layering. It reports and exits 0;
# set AUDIT_STRICT=1 to fail when any count is non-zero.
set -euo pipefail
cd "$(dirname "$0")/.."

module=github.com/ensdomains/go-ens/v5
deadcode_version=v0.53.0
fail=0

# Hand-written, non-test Go: everything but generated bindings and dev tools.
handwritten=(-- '*.go' ':!contracts' ':!*_test.go' ':!internal/cmd' ':!internal/simchain' ':!internal/livetest' ':!internal/revert/reverttest')

echo "== functions unreachable from any test"
dead=$(go run "golang.org/x/tools/cmd/deadcode@${deadcode_version}" -test ./... | grep -v '^contracts/' || true)
dead_count=$(printf '%s' "$dead" | grep -c . || true)
printf '%s\n' "$dead" | awk -F: 'NF {print $1}' | sort | uniq -c | sort -rn
echo "total: ${dead_count}"
[ "$dead_count" -eq 0 ] || fail=1

echo
# A line that must use any because an external API does carries a trailing
# "// audit:any <reason>" comment and is not counted.
echo "== weak types (any, interface{}) outside generic constraints and fmt-style variadics"
weak=$({ git grep -nw 'any' "${handwritten[@]}"; git grep -nF 'interface{}' "${handwritten[@]}"; } \
	| grep -vE '^[^:]+:[0-9]+:[[:space:]]*//' \
	| grep -v 'audit:any ' \
	| grep -vE '\[[A-Za-z, ]* any\]|args \.\.\.any\) error \{$' || true)
weak_count=$(printf '%s' "$weak" | grep -c . || true)
printf '%s\n' "$weak" | awk -F: 'NF {print $1}' | sort | uniq -c | sort -rn
echo "total: ${weak_count}"
[ "$weak_count" -eq 0 ] || fail=1

echo
echo "== layering"
# forbid <package> <import prefix> <reason>
forbid() {
	local hits
	hits=$(go list -deps "./$1" | grep -E "^$2" || true)
	if [ -n "$hits" ]; then
		echo "./$1 must not depend on $2 ($3):"
		printf '%s\n' "$hits" | sed 's/^/  /'
		fail=1
	fi
}
forbid names "github.com/ethereum/go-ethereum" "names is chain-independent"
forbid names "${module}/(v1|v2|ccipread|internal)" "names is the bottom layer"
forbid names "${module}\$" "names is the bottom layer"
forbid ccipread "${module}\$" "ccipread sits below the root package"
forbid ccipread "${module}/(v1|v2)" "ccipread sits below the contract packages"
forbid internal/revert "${module}\$" "internal packages sit below the root package"
forbid internal/chain "${module}\$" "internal packages sit below the root package"
echo "checked"

if [ "${AUDIT_STRICT:-0}" = 1 ] && [ "$fail" -ne 0 ]; then
	exit 1
fi
