#!/usr/bin/env bash
# Fault-inject the verifier's PATH and mutation guards. The optional second
# argument is the old verifier (in its original checkout), to reproduce
# the faulty PASS for each injection without keeping an old copy in source.
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [compiler] [old-verifier]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w/shims"
c=${1:-"$w/compiler"}
before=${2:-}
if (( $# == 0 )); then (cd "$d"; GOENV=off GOWORK=off GOMAXPROCS=1 go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
if [[ -n "$before" ]]; then before=$(realpath -e "$before"); fi
export ULEB_TEST_LN="$(realpath -e "$(command -v ln)")"
export ULEB_TEST_GO="$(realpath -e "$(command -v go)")"
export ULEB_TEST_CMP="$(realpath -e "$(command -v cmp)")"
export ULEB_TEST_CP="$(realpath -e "$(command -v cp)")"
export ULEB_TEST_RM="$(realpath -e "$(command -v rm)")"
cat >"$w/shims/ln" <<'SH'
#!/bin/bash
set -euo pipefail
"$ULEB_TEST_LN" "$@"
# Install the real Go executable in the reduced Rust PATH immediately
# after the last linker-tool symlink, with the other shims unaffected.
target=${@: -1}
if [[ $ULEB_TEST_MODE == go-on-path && $target == */tools/ld ]]; then
 "$ULEB_TEST_LN" -s "$ULEB_TEST_GO" "${target%/ld}/go"
fi
SH
cat >"$w/shims/cmp" <<'SH'
#!/bin/bash
set -euo pipefail
if [[ $# == 3 && $1 == -s && $2 == */mutant.go && $3 == */mutant.rust ]]; then
 case "$ULEB_TEST_MODE" in
  surviving-mutant) "$ULEB_TEST_CP" "$2" "$3";;
  comparison-error) "$ULEB_TEST_RM" "$3";;
 esac
fi
exec "$ULEB_TEST_CMP" "$@"
SH
chmod +x "$w/shims/ln" "$w/shims/cmp"
fault(){
 local mode=$1 verify=$2
 env -u STOCK_ULEB128_OUTPUT PATH="$w/shims:$PATH" ULEB_TEST_MODE="$mode" bash "$verify" "$c"
}
for mode in go-on-path surviving-mutant comparison-error; do
 case "$mode" in
  go-on-path) want='Go unexpectedly available on the native Rust PATH';;
  surviving-mutant) want='ULEB128 mutation survived the native comparison';;
  comparison-error) want='ULEB128 mutation comparison failed (cmp exit 2)';;
 esac
 if [[ -n "$before" ]]; then
  fault "$mode" "$before" >"$w/old-$mode.log" 2>&1 ||
   { cat "$w/old-$mode.log" >&2; exit 1; }
  grep -Fq 'PASS: unchanged stock ULEB128 production' "$w/old-$mode.log"
 fi
 rc=0; fault "$mode" "$d/scripts/verify/verify-stock-coverage-uleb128.sh" >"$w/$mode.log" 2>&1 || rc=$?
 if [[ "$rc" != 1 ]] || grep -Fq 'PASS: unchanged stock ULEB128 production' "$w/$mode.log" ||
    ! grep -Fxq "$want" "$w/$mode.log"; then
  cat "$w/$mode.log" >&2; exit 1
 fi
 echo "PASS guard $mode (explicit exit 1)"
done
