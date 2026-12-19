#!/usr/bin/env bash
# Exercise both directions, disjoint and identical windows, zero lengths and
# split ring writes. Preserve the exact retained bytes as well as logical order.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOWORK=off GOFLAGS='' GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 CARGO_INCREMENTAL=0
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
s="$d/upstream/go-circbuf"
(cd "$s"; sha256sum -c SHA256SUMS >/dev/null)
mkdir -p "$w/go/cmd/views"; cp "$s/"{go.mod,circbuf.go,circbuf_test.go} "$w/go/"
cp "$d/oracle/circbuf-copy/views.go.in" "$w/go/cmd/views/main.go"
(cd "$w/go"; go run -p 1 -buildvcs=false ./cmd/views) >"$w/go.out"
compiler=${CIRCBUF_COMPILER:-"$w/compiler"}
if [[ -z ${CIRCBUF_COMPILER:-} ]];then (cd "$d"; go build -p 1 -buildvcs=false -o "$compiler" .);fi
"$compiler" translate --source "$w/go" --package . --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/rust"
diff -rq -x target "$d/generated/circbuf" "$w/rust"
m=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
mkdir -p "$w/rust/src/bin"; sed "s/MODULE/$m/" "$d/oracle/circbuf-copy/views.rs" >"$w/rust/src/bin/views.rs"
(cd "$w/rust"; for profile in debug release; do flags=(); [[ $profile == debug ]]||flags=(--release); RUSTFLAGS=-Awarnings cargo build --quiet --offline --locked "${flags[@]}" --bin views; "target/$profile/views" >"$w/$profile.out"; cmp "$w/go.out" "$w/$profile.out"; done)
rows=$(wc -l <"$w/go.out"); want=$(python3 -c 'print(sum(k*(k+1)*(k+2)//2 for k in range(1,20)))'); test "$rows" -eq "$want"
# Both one-direction copies corrupt data for the opposite overlap. Require
# each executable mutant to finish with different answers (not simply fail).
for dir in forward reverse; do
  pyfile="$w/rust/src/go_slice.rs"
  test "$dir" != forward || cp "$pyfile" "$w/original"
  cp "$w/original" "$pyfile"
  python3 - "$pyfile" "$dir" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();key="dst.borrow_mut().copy_within(other.off..other.off+n,self.off);";assert s.count(key)==1
seq="0..n" if sys.argv[2]=="forward" else "(0..n).rev()"
p.write_text(s.replace(key, "let mut data=dst.borrow_mut(); for i in "+seq+" {data[self.off+i]=data[other.off+i];}"))
PY
  (cd "$w/rust"; RUSTFLAGS=-Awarnings cargo build --quiet --locked --offline --release --bin views; target/release/views) >"$w/mut-$dir"
  if cmp -s "$w/go.out" "$w/mut-$dir";then echo "$dir mutant survived" >&2; exit 1; fi
done
echo "$rows exact retained/logical ring views matched each profile; both one-direction copy mutants rejected"
