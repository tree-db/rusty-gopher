#!/usr/bin/env bash
# Fixed-decimal formatting must not move a trapping sibling ahead of a Go
# argument call. Optionally show the old behavior with the unpatched compiler.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
if [[ -n $old ]]; then old=$(realpath "$old"); fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
mkdir -p "$w/go/core" "$w/empty"
printf 'module example.org/float-format-order\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/float_math/format_order_core.go.in" "$w/go/core/core.go"
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt"; "os"; "strconv"; "example.org/float-format-order/core")
func main() {
  n,_:=strconv.Atoi(os.Args[1])
  for _,r:=range []struct{name string; f func(int,[]int)string}{
    {"Sprintf",core.Sprintf},{"Errorf",core.Errorf},{"Nested",core.Nested},
    {"Before",core.Before},{"After",core.After},{"Legacy",core.Legacy},{"Dead",core.Dead},
  } {
    t:=[]int{0}
    func() {
      defer func(){if recover()!=nil{fmt.Printf("%s trap %d\n",r.name,t[0])}}()
      s:=r.f(n,t)
      fmt.Printf("%s value=%s trace=%d\n",r.name,s,t[0])
    }()
  }
}
GO
(cd "$w/go"; go build -p 1 -buildvcs=false -o "$w/go-native" .)
for i in 0 1; do "$w/go-native" "$i" >"$w/go-$i"; done
grep -Fxq 'Sprintf trap 7' "$w/go-0"
grep -Fxq 'Errorf trap 8' "$w/go-0"
grep -Fxq 'Nested trap 9' "$w/go-0"
grep -Fxq 'Before trap 0' "$w/go-0"
grep -Fxq 'After trap 5' "$w/go-0"
grep -Fxq 'Dead value=dead trace=0' "$w/go-0"
grep -Fxq 'Before value=1 -4.50 %f trace=4' "$w/go-1"
grep -Fxq 'After value=1:-4.50 trace=5' "$w/go-1"
grep -Fxq 'Legacy value=1:%f:word trace=3' "$w/go-1"
python3 - "$w/go" <<'PY'
from pathlib import Path
import re,sys
root=Path(sys.argv[1])
prefix,*bodies=re.split(r"(?m)^func ",(root/"core/core.go").read_text())
f={s.split("(",1)[0]:"func "+s for s in bodies}
def pkg(path, names):
    dst=root/path; dst.mkdir(parents=True)
    (dst/"value.go").write_text(prefix+f["mark"]+f["word"]+f["join"]+''.join(f[n] for n in names))
for k,names in {"sprintf":["sprintfPair","Sprintf"],"errorf":["errorfPair","Errorf"],"nested":["Nested"]}.items():
    pkg(Path("deny")/k,names)
pkg(Path("safe"), ("Before","After","Legacy","Dead"))
pkg(Path("old-formats"),("sprintfPair","Sprintf","errorfPair","Errorf","Nested"))
PY
compiler=${FLOAT_FORMAT_ORDER_COMPILER:-"$w/gopher"}
if [[ -z ${FLOAT_FORMAT_ORDER_COMPILER:-} ]]; then
 (cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
translate() {
    "$1" translate --source "$w/go" --package "$2" --tests omit --postprocess none --out "$w/$3"
}
native() {
    local project=$1 mode=$2 divisor=$3 names=$4 flags=()
    local dir="$w/$project"
    local mod
    mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$dir/src/lib.rs")
    test -n "$mod"
    mkdir -p "$dir/src/bin"
    local links=""
    local name
    for name in $names; do links+="(\"$name\",g_$name),"; done
    cat >"$dir/src/bin/check.rs" <<RS
use go2rust_output::{go_slice::Slice, go_string::Str, $mod::*};
use std::panic::{catch_unwind,AssertUnwindSafe};
fn main() {
    std::panic::set_hook(Box::new(|_|{}));
    let d:i64=std::env::args().nth(1).unwrap().parse().unwrap();
    let calls:&[(&str,fn(i64,Slice<i64>)->Str)]=&[$links];
    for (label,f) in calls {
        let trace=Slice::literal(vec![0]);
        match catch_unwind(AssertUnwindSafe(||f(d,trace.clone()))) {
            Ok(v)=>println!("{label} value={} trace={}",String::from_utf8_lossy(v.bytes()),trace.get(0)),
            Err(_)=>println!("{label} trap {}",trace.get(0)),
        }
    }
}
RS
    if [[ $mode == release ]]; then flags+=(--release); fi
    RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${flags[@]}" \
        --manifest-path "$dir/Cargo.toml" --target-dir "$dir/target" --bin check
    (cd "$w/empty"; env -i PATH="$w/empty" "$dir/target/$mode/check" "$divisor")
}
if [[ -n $old ]]; then
    translate "$old" ./old-formats old
    native old debug 0 'Sprintf Errorf Nested' >"$w/old-0"
    for name in Sprintf Errorf Nested; do grep -Fxq "$name trap 0" "$w/old-0"; done
    echo 'Confirmed previous Rust lost the effects before all three formatting-related traps'
fi
for name in sprintf errorf nested; do
    if translate "$compiler" "./deny/$name" "refused-$name" >"$w/diag-$name" 2>&1; then
        echo "translated ambiguous enclosing fixed-format $name" >&2; exit 1
    fi
    grep -Fq 'fixed binary64 format sibling expressions mix calls with potentially trapping operands' "$w/diag-$name"
    test ! -e "$w/refused-$name"
done
translate "$compiler" ./safe safe
rm -rf "$w/go"
for mode in debug release; do
    native safe "$mode" 0 'Before After Dead' >"$w/got"
    grep -E '^(Before|After|Dead) ' "$w/go-0" >"$w/want"
    cmp "$w/want" "$w/got"
    native safe "$mode" 1 'Before After Legacy Dead' >"$w/got"
    grep -E '^(Before|After|Legacy|Dead) ' "$w/go-1" >"$w/want"
    cmp "$w/want" "$w/got"
done
printf 'PASS: fixed-format tuple and call traps refused; explicit sequencing, exact decimals, untouched nonfloat %% handling and skipped branch match Go in both native Rust profiles\n'
