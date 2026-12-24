#!/usr/bin/env bash
# Checks the annotate example on a temporary copy, because `--write` creates files.
# Usage: scripts/check-annotate.sh [gon]
set -eu
gon=${1:-gon}
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/internal/store" "$tmp/cmd/app"
cd "$root/annotate"
cp go.mod suggestions.json "$tmp/"
cp internal/store/store.go "$tmp/internal/store/"
cp cmd/app/main.go "$tmp/cmd/app/"
cd "$tmp"

# want <text>: the report in $out has it.
want() {
  case "$out" in
    *"$1"*) echo "ok   $1" ;;
    *) echo "FAIL missing: $1"; printf '%s\n' "$out" | sed 's/^/    | /'; exit 1 ;;
  esac
}

# The preview writes nothing.
out=$($gon annotate ./... 2>&1)
want "proven 4 (2 results, 1 parameters, 1 fields)"
want "claim, not written: parameter it of Store.Put"
want "contradicted: parameter it of Label"
test ! -e internal/store/store.gon

# Suggestions go through the same gate.
out=$($gon annotate --suggestions suggestions.json ./... 2>&1)
want "proven 4 (2 results, 1 parameters, 1 fields)"
want "claim, not written: parameter it of Store.Put"
want "rejected: result 1 of First"
want "contradicted: parameter it of Label"

# --write adds only `!`: the result passes, and transpiles back to the same Go.
cp internal/store/store.go before.txt
$gon annotate --write ./... >/dev/null 2>&1
grep -q '^func New() !\*Store {' internal/store/store.gon
$gon check --strict ./...
$gon transpile ./... >/dev/null
cmp before.txt internal/store/store.go
echo "annotate example checked"
