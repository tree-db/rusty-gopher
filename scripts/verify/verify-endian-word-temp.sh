#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); c=$(realpath "${1:?pass exact go2rust compiler}")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local CGO_ENABLED=0 GOPROXY=off GOMAXPROCS=1
[[ $(go version|awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
mkdir -p "$w/go/words" "$w/go/cmd/run"; printf 'module example.invalid/temp\ngo 1.26.0\n' > "$w/go/go.mod"
s="$d/oracle/endian-word-temp"; cp "$s/source.go.in" "$w/go/words/words.go";cp "$s/go.go.in" "$w/go/cmd/run/main.go"
(cd "$w/go";go run -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 ./cmd/run) >"$w/expect";[[ $(wc -l <"$w/expect") == 4050 ]]
"$c" translate --source "$w/go" --package ./words --append-profile go1.26.3-linux-amd64-v1-heap --tests omit --postprocess none --out "$w/crate"
python3 -IB - "$w/crate/src/ported/words/words.rs" <<'PY'
import sys,pathlib,re
s=pathlib.Path(sys.argv[1]).read_text()
for k in ['Big16','Big32','Big64','Little16','Little32','Little64','ReadAfter','Alias','Truncated']:
 body=re.split(r'\npub fn ',s.split('pub fn g_'+k+'(',1)[1],1)[0]
 assert ('std::cell::Cell::new(' in body)==(k not in ['ReadAfter','Alias','Truncated']),k
PY
pkg=$(grep -oE 'pub mod p_[0-9a-f]+' "$w/crate/src/lib.rs"|awk '{print $3}'); test -n "$pkg"
mkdir "$w/crate/src/bin";sed "s/PKG as p/$pkg as p/" "$s/rust.rs.in" >"$w/crate/src/bin/oracle.rs"
for p in debug release;do flags=();if [[ $p == release ]];then flags=(--release);fi
 cargo build --quiet --locked --offline --manifest-path "$w/crate/Cargo.toml" --bin oracle "${flags[@]}"
 env -i PATH=/usr/bin:/bin "$w/crate/target/$p/oracle" > "$w/got";cmp "$w/expect" "$w/got";done
echo 'PASS: 4,050 Go/native Rust observations per profile; all widths and orders, nil/displaced/growing destinations, shared or reread temporaries and panic-without-partial-write.'
