#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P); w=$(mktemp -d);trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local CARGO_INCREMENTAL=0
unset GODEBUG CARGO_TARGET_DIR RUSTFLAGS
c=${1:-"$w/compiler"};if (($#==0));then (cd "$d";go build -p 1 -trimpath -buildvcs=false -o "$c" .);fi;c=$(realpath "$c")
p="$d/oracle/reserved-string-map"; cp -a "$p/source" "$w/src";mkdir -p "$w/src/cmd/obs";cp "$p/go.in" "$w/src/cmd/obs/main.go";(cd "$w/src";go run -p 1 ./cmd/obs) >"$w/expected"
for lane in default shared range other clone;do
 rm -f "$w/src/extra.go"
 [[ $lane == default ]] || cp "$p/$lane.go.in" "$w/src/extra.go"
 "$c" translate --source "$w/src" --package . --tests omit --postprocess none --out "$w/$lane"
 rt="$w/$lane/src/go_map.rs"
 if [[ $lane == default || $lane == shared ]];then grep -q 'HashMap' "$rt";else grep -q 'BTreeMap' "$rt"; if grep -q 'HashMap' "$rt";then echo "unexpected hash backend for $lane" >&2;exit 1;fi;fi
 if [[ $lane == shared ]];then grep -Fq 'Str(Rc<Vec<u8>>, usize, usize)' "$w/shared/src/go_string.rs";fi
 python3 -I - "$p/rust.in" "$w/$lane" <<'PY'
import re,sys
from pathlib import Path
t,r=map(Path,sys.argv[1:]);m,=re.findall(r'pub mod (p_[0-9a-f]+)',(r/'src/lib.rs').read_text());(r/'src/bin').mkdir();(r/'src/bin/obs.rs').write_text(t.read_text().replace('MODULE',m))
PY
 for profile in debug release;do flags=();[[ $profile != release ]]||flags+=(--release)
  (cd "$w/$lane";cargo run --offline --locked --quiet --bin obs "${flags[@]}") >"$w/out";cmp "$w/expected" "$w/out"
 done
done
echo "$(wc -l <"$w/expected") exact map rows/profile/layout; alias, duplicate, overwrite, clear, visible-byte hash, capacity boundary and ordered, mixed-key and clone fallbacks passed."
