#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
c=$(realpath "${1:?pass exact go2rust compiler}")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local CGO_ENABLED=0 GOPROXY=off GOMAXPROCS=1
[[ $(go version|awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
mkdir -p "$w/go/sample" "$w/go/cmd/run"
printf 'module example.invalid/arrayproof\ngo 1.26.0\n' > "$w/go/go.mod"
cp "$d/oracle/static-byte-append/source.go.in" "$w/go/sample/source.go"
cp "$d/oracle/static-byte-append/go.go.in" "$w/go/cmd/run/main.go"
(cd "$w/go";go run -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 ./cmd/run) >"$w/expected"
[[ $(wc -l <"$w/expected") == 1344 ]]
"$c" translate --source "$w/go" --package ./sample --append-profile go1.26.3-linux-amd64-v1-heap --tests omit --postprocess none --out "$w/crate"
python3 -IB - "$w/crate/src/ported/sample/source.rs" <<'PY'
import sys,re,pathlib
s=pathlib.Path(sys.argv[1]).read_text()
for name,expect in [('Whole',True),('EmptyTail',True),('AtBound',True),('FromCall',True),('OverBound',False),('Sub',False),('Local',False)]:
 part=re.split(r'\npub fn ',s.split('pub fn g_'+name+'(',1)[1],1)[0]
 assert ('.append_borrowed_values(' in part)==expect,name
PY
pkg=$(grep -oE 'pub mod p_[0-9a-f]+' "$w/crate/src/lib.rs" | awk '{print $3}');test -n "$pkg"
mkdir "$w/crate/src/bin";sed "s/PKG as p/$pkg as p/" "$d/oracle/static-byte-append/rust.rs.in" >"$w/crate/src/bin/oracle.rs"
for profile in debug release;do flags=();if [[ $profile == release ]];then flags=(--release);fi
 cargo build --quiet --locked --offline --manifest-path "$w/crate/Cargo.toml" --bin oracle "${flags[@]}"
 env -i PATH=/usr/bin:/bin "$w/crate/target/$profile/oracle" >"$w/actual"; cmp "$w/expected" "$w/actual";done
echo 'PASS: 1,344 whole-array append observations/profile, with nil, capacities, alias windows, 64/65 width and lower-bound controls.'
