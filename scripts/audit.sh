#!/usr/bin/env bash
# Structural audit of the hand-written code: functions no test reaches, weak
# types, and imports that break the package layering. It fails when any count
# is non-zero; set AUDIT_STRICT=0 to report only.
set -euo pipefail
cd "$(dirname "$0")/.."

module=github.com/ensdomains/go-ens/v5
deadcode_version=v0.53.0
fail=0

# Hand-written, non-test Go: everything but generated bindings and dev tools.
handwritten=(-- '*.go' ':!internal/bindings' ':!*_test.go' ':!internal/cmd' ':!internal/simchain' ':!internal/livetest' ':!internal/revert/reverttest')

echo "== functions unreachable from any test"
# The tool's own failure must fail the audit; only grep finding nothing may not.
dead_all=$(go run "golang.org/x/tools/cmd/deadcode@${deadcode_version}" -test ./...)
dead=$(printf '%s\n' "$dead_all" | grep -v '^internal/bindings/' || true)
dead_count=$(printf '%s' "$dead" | grep -c . || true)
printf '%s\n' "$dead"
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
printf '%s\n' "$weak"
echo "total: ${weak_count}"
[ "$weak_count" -eq 0 ] || fail=1

echo
echo "== layering"
# forbid <package> <import prefix> <reason>
forbid() {
	local deps hits
	deps=$(go list -deps "./$1")
	hits=$(printf '%s\n' "$deps" | grep -E "^$2" || true)
	if [ -n "$hits" ]; then
		echo "./$1 must not depend on $2 ($3):"
		printf '%s\n' "$hits" | sed 's/^/  /'
		fail=1
	fi
}
contracts="${module}/(registry|registrar|resolver)"
# Layer 0: names and internal/revert import nothing of the module.
forbid names "github.com/ethereum/go-ethereum" "names is chain-independent"
forbid names "${module}/(ccipread|registry|registrar|resolver|internal)|${module}\$" "names is the bottom layer"
forbid internal/revert "${module}/(names|ccipread|registry|registrar|resolver|internal/(chain|bindings|legacy))" "internal/revert is the bottom layer"
forbid internal/revert "${module}\$" "internal/revert is the bottom layer"
# Layer 1: internal/chain and ccipread sit on layer 0 only.
forbid internal/chain "${module}\$" "internal/chain sits below the root package"
forbid internal/chain "${contracts}|${module}/internal/(bindings|legacy)" "internal/chain sits below the contract packages"
forbid ccipread "${module}\$" "ccipread sits below the root package"
forbid ccipread "${contracts}|${module}/internal/(bindings|legacy)" "ccipread sits below the contract packages"
# Layer 3: the contract packages never import the root package; registry is
# the base of the three and imports neither of the others.
for pkg in registry registrar resolver internal/legacy; do
	forbid "$pkg" "${module}\$" "contract packages sit below the root package"
done
forbid registry "${module}/(registrar|resolver|internal/legacy)" "registry is the base contract package"
forbid registrar "${module}/(resolver|internal/legacy)" "registrar depends only on registry"
forbid resolver "${module}/(registrar|internal/legacy)" "resolver depends only on registry"
forbid internal/legacy "${contracts}" "internal/legacy is independent of the v2 packages"
echo "checked"

if [ "${AUDIT_STRICT:-1}" = 1 ] && [ "$fail" -ne 0 ]; then
	exit 1
fi
