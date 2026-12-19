#!/usr/bin/env bash
# Compare the real profiled Go conversions and mutate only their emitted helper.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=250MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
mkdir "$w/go" "$w/empty"
printf 'module example.org/storedbytecapacity\ngo 1.26.3\n' >"$w/go/go.mod"
oracle="$d/oracle/kr-text/stored_capacity.py"
python3 -I "$oracle" source >"$w/go/main.go"
(cd "$w/go"; go build -p 1 -pgo=off -buildvcs=false '-gcflags=all=-d=variablemakethreshold=0 -l' -o "$w/native" .)
(cd "$w/empty"; env -i PATH= "$w/native") >"$w/go.out"
"$compiler" translate --source "$w/go" --package . --tests omit --postprocess none \
  --append-profile go1.26.3-linux-amd64-v1-heap-noinline --out "$w/translated"
test -f "$w/translated/go2rust-stored-string-byte-profile.json"
for mask in clamp dirty; do
 cp -a "$w/translated" "$w/$mask"
 python3 -I - "$w/$mask/src/go_slice.rs" "$mask" <<'PY'
from pathlib import Path
import sys
path = Path(sys.argv[1])
whole = path.read_text()
begin = whole.index("pub(crate) fn stored_string_bytes(")
end = whole.index("\n}", begin)
scope = whole[begin:end]
before, after = {
 "clamp": ("let cap = go_heap_cap(len, 0, 1, false);", "let cap = len;"),
 "dirty": ("let mut out = vec![0; cap];", "let mut out = vec![0xa5; cap];"),
}[sys.argv[2]]
assert scope.count(before) == 1
path.write_text(whole[:begin] + scope.replace(before, after) + whole[end:])
PY
done
for mode in debug release; do
 flags=()
 if [[ "$mode" == release ]]; then flags+=(--release); fi
 for variant in translated clamp dirty; do
  cargo build --locked --offline --manifest-path "$w/$variant/Cargo.toml" \
    --target-dir "$w/build-$variant" "${flags[@]}" >"$w/build.log" 2>&1 || { cat "$w/build.log" >&2; exit 1; }
  (cd "$w/empty"; env -i PATH= "$w/build-$variant/$mode/go2rust-output") >"$w/$variant-$mode.out"
 done
 cmp "$w/go.out" "$w/translated-$mode.out"
 for mutant in clamp dirty; do
  result=0
  cmp -s "$w/go.out" "$w/$mutant-$mode.out" || result=$?
  if [[ $result != 1 ]]; then
   echo "$mode: $mutant must change native parity (cmp exit $result)" >&2
   exit 1
  fi
 done
 printf '%s: ' "$mode"
 python3 -I "$oracle" "$w/go.out" "$w/clamp-$mode.out" "$w/dirty-$mode.out"
done
