#!/usr/bin/env bash
# Reproduce competing math calls outside the adapters themselves. An optional
# old compiler shows the original Go/Rust panic-side-effect mismatch.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
if [[ -n $old ]]; then old=$(realpath "$old"); fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
mkdir -p "$w/go/core" "$w/empty"
printf 'module example.org/float-enclosing\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/float_math/enclosing_core.go.in" "$w/go/core/core.go"
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt"; "math"; "os"; "strconv"; "example.org/float-enclosing/core")
func main() {
  n,_:=strconv.Atoi(os.Args[1])
  for _,r:=range []struct{name string; f func(int,[]int)float64}{
    {"Binary",core.Binary},{"Call",core.Call},{"Tuple",core.Tuple},{"Literal",core.Literal},
    {"Staged",core.Staged},{"Division",core.Division},{"Dead",core.Dead},
  } {
    t:=[]int{0}
    func() {
      defer func(){if recover()!=nil{fmt.Printf("%s trap %d\n",r.name,t[0])}}()
      value:=r.f(n,t)
      fmt.Printf("%s %016x %d\n",r.name,math.Float64bits(value),t[0])
    }()
  }
}
GO
(cd "$w/go"; go build -p 1 -buildvcs=false -o "$w/go-native" .)
for i in 0 1; do "$w/go-native" "$i" >"$w/go-$i"; done
grep -Fxq 'Binary trap 7' "$w/go-0"
grep -Fxq 'Call trap 8' "$w/go-0"
grep -Fxq 'Tuple trap 9' "$w/go-0"
grep -Fxq 'Literal trap 6' "$w/go-0"
grep -Fxq 'Staged trap 7' "$w/go-0"
grep -Fxq 'Division 7ff0000000000000 4' "$w/go-0"
grep -Fxq 'Division 4014000000000000 4' "$w/go-1"
grep -Fxq 'Dead 4000000000000000 0' "$w/go-0"
python3 - "$w/go" <<'PY'
from pathlib import Path
import re,sys
root=Path(sys.argv[1])
prefix,*bodies=re.split(r"(?m)^func ",(root/"core/core.go").read_text())
f={s.split("(",1)[0]:"func "+s for s in bodies}
def pkg(path, names):
    dst=root/path
    dst.mkdir(parents=True)
    (dst/"value.go").write_text(prefix+f["mark"]+f["choose"]+''.join(f[n] for n in names))
for k,names in {"binary":["Binary"], "call":["Call"], "tuple":["tuple","Tuple"], "literal":["Literal"]}.items():
    pkg(Path("deny")/k, names)
pkg(Path("safe"), ("Staged","Division","Dead"))
pkg(Path("old-siblings"),("Binary","Call","tuple","Tuple","Literal"))
PY
compiler=${FLOAT_ENCLOSING_COMPILER:-"$w/gopher"}
if [[ -z ${FLOAT_ENCLOSING_COMPILER:-} ]]; then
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
use go2rust_output::{go_slice::Slice, $mod::*};
use std::panic::{catch_unwind,AssertUnwindSafe};
fn main() {
    std::panic::set_hook(Box::new(|_|{}));
    let d:i64=std::env::args().nth(1).unwrap().parse().unwrap();
    let calls:&[(&str,fn(i64,Slice<i64>)->f64)]=&[$links];
    for (label,f) in calls {
        let trace=Slice::literal(vec![0]);
        match catch_unwind(AssertUnwindSafe(||f(d,trace.clone()))) {
            Ok(v)=>println!("{label} {:016x} {}",v.to_bits(),trace.get(0)),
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
    translate "$old" ./old-siblings old
    native old debug 0 'Binary Call Tuple Literal' >"$w/old-0"
    for name in Binary Call Tuple Literal; do grep -Fxq "$name trap 0" "$w/old-0"; done
    echo 'Confirmed previous Rust lost all four Go-ordered effects before trapping'
fi
for name in binary call tuple literal; do
    if translate "$compiler" "./deny/$name" "refused-$name" >"$w/diag-$name" 2>&1; then
        echo "translated ambiguous enclosing math $name" >&2; exit 1
    fi
    grep -Fq 'math adapter sibling expressions mix calls with potentially trapping operands' "$w/diag-$name"
    test ! -e "$w/refused-$name"
done
translate "$compiler" ./safe safe
rm -rf "$w/go"
for mode in debug release; do
    for i in 0 1; do
        native safe "$mode" "$i" 'Staged Division Dead' >"$w/got"
        grep -E '^(Staged|Division|Dead) ' "$w/go-$i" >"$w/want"
        cmp "$w/want" "$w/got"
    done
done
printf 'PASS: binary, call, tuple, and record enclosing math traps refused; sequenced effects, binary64 division and unexecuted branches match Go in both native Rust profiles\n'
