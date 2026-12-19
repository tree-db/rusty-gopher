#!/usr/bin/env bash
# Directly test a throwing bare-index expression and a self-alias in the
# original algorithm, using copies of the verified source, never changing it.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf -- "$w"' EXIT
export GOWORK=off GOFLAGS= GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMAXPROCS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=1
unset CARGO_TARGET_DIR
s="$d/upstream/levenshtein-v102";(cd "$s";sha256sum -c SHA256SUMS >/dev/null)
compiler=${LEVEN_COMPILER:-"$w/compiler"}
if [[ -z ${LEVEN_COMPILER:-} ]];then (cd "$d";go build -p 1 -buildvcs=false -o "$compiler" .);fi
for case in panic alias;do
 src="$w/$case";mkdir -p "$src/cmd/probe";cp "$s/"*.go "$s/go.mod" "$src"
 python3 - "$src/levenshtein.go" "$case" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
if sys.argv[2]=='panic':
 k='_ = x[lenS1]';assert s.count(k)==1;s=s.replace(k,'trap := lenS1 + 100; if len(a)==3 {_ = x[trap]}; '+k)
else:
 k='return x[lenS1]';assert s.count(k)==1;s=s.replace(k,'alias := x; alias[lenS1] = 37; '+k)
p.write_text(s)
PY
 cat >"$src/cmd/probe/main.go" <<'GO'
package main
import ("fmt"; core "github.com/agnivade/levenshtein"; "os")
func main(){fmt.Println(core.ComputeDistance(os.Args[1],"tag"))}
GO
 (cd "$src";go build -p 1 -buildvcs=false -o "$w/go-$case" ./cmd/probe)
 "$compiler" translate --source "$src" --package . --tests omit --postprocess none --out "$w/rust-$case"
 r="$w/rust-$case"
 if [[ $case == panic ]];then grep -q 'g_x: Vec<i64>' "$r/src/ported/levenshtein.rs";else grep -q 'g_x: crate::go_slice::Slice<i64>' "$r/src/ported/levenshtein.rs";fi
 mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$r/src/lib.rs");test -n "$mod";mkdir -p "$r/src/bin"
 cat >"$r/src/bin/probe.rs" <<RS
use go2rust_output::{go_string::Str,$mod::g_ComputeDistance};
fn main(){let a=std::env::args().nth(1).unwrap();println!("{}",g_ComputeDistance(Str::new(a.as_bytes()),Str::new(b"tag")))}
RS
 for profile in debug release;do
   flags=();[[ "$profile" == debug ]]||flags=(--release)
   (cd "$r"; RUSTFLAGS=-Awarnings cargo build --quiet --offline --locked "${flags[@]}" --bin probe)
   bin="$r/target/$profile/probe"
   if [[ $case == panic ]];then
     if "$w/go-panic" bad >"$w/go-bad" 2>&1;then exit 1;fi
     if "$bin" bad >"$w/rust-bad" 2>&1;then exit 1;fi
     grep -qi 'index out of range' "$w/go-bad";grep -qi 'index out of bounds' "$w/rust-bad"
     cmp <("$w/go-panic" okay) <("$bin" okay)
   else
     test "$("$w/go-alias" bad)" = 37;test "$("$bin" bad)" = 37
   fi
 done
done
echo 'Private scalar discard preserved the bounds panic in both profiles; live alias fell back and preserved its write.'
