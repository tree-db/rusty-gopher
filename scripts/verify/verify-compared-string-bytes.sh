#!/usr/bin/env bash
set -euo pipefail
root=$(cd -- "$(dirname -- "$0")/../.."; pwd -P);w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOWORK=off GOENV=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1 CGO_ENABLED=0
unset RUSTFLAGS CARGO_ENCODED_RUSTFLAGS CARGO_TARGET_DIR GODEBUG
c=${1:-"$w/go2rust"};if (( $#==0 ));then (cd "$root";go build -p 1 -trimpath -buildvcs=false -o "$c" .);fi;c=$(realpath "$c")
cp -a "$root/oracle/compared-string-bytes/fixture" "$w/src"
mkdir -p "$w/src/cmd/obs";cp "$root/oracle/compared-string-bytes/go.in" "$w/src/cmd/obs/main.go"
(cd "$w/src";go run -gcflags=all=-d=variablemakethreshold=0 ./cmd/obs) >"$w/go.rows"
"$c" translate --source "$w/src" --package . --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/rust"
python3 -I - "$w/rust" "$root/oracle/compared-string-bytes/rust.in" <<'PY'
import re,sys
from pathlib import Path
r,t=map(Path,sys.argv[1:])
code=(r/'src/ported/compare.rs').read_text()
blocks={k:s for k,s in re.findall(r'pub fn g_(\w+)\(.*?\) -> bool \{(.*?)(?=pub fn g_|\Z)',code,re.S)}
for k in ('Equal','Rebound','Skipped'):
 assert 'g_a.get(' in blocks[k] and 'g_b.get(' in blocks[k],k
for k in ('Computed','NonPair','PtrIndex'):
 assert '((g_a).clone()).get(' in blocks[k],k
group,=re.findall(r'pub mod (p_[0-9a-f]+)',(r/'src/lib.rs').read_text())
(r/'src/bin').mkdir();(r/'src/bin/probe.rs').write_text(t.read_text().replace('MODULE',group))
PY
for mode in debug release; do flags=(); [[ $mode != release ]] || flags+=(--release)
 (cd "$w/rust";cargo run --offline --locked --quiet --bin probe "${flags[@]}") >"$w/$mode.rows"
 cmp "$w/go.rows" "$w/$mode.rows"
done
grep -q 'panic' "$w/go.rows";grep -q 'true true' "$w/go.rows";echo "$(wc -l <"$w/go.rows") exact byte-pair rows/profile; checked comparisons, rebind, short circuit, computed/ordinary index and pointer-index fallback"
