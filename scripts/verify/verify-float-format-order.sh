#!/usr/bin/env bash
# Extended formatting must not move a trapping sibling ahead of a Go
# argument call. Optional older executables witness the pre-fixed-decimal
# and pre-Boolean-guard behavior, respectively.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
old_bool=${2:-}
if [[ -n $old ]]; then old=$(realpath "$old"); fi
if [[ -n $old_bool ]]; then old_bool=$(realpath "$old_bool"); fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
mkdir -p "$w/go/core" "$w/go/diagnostics" "$w/empty"
printf 'module example.org/float-format-order\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/float_math/format_order_core.go.in" "$w/go/core/core.go"
cp "$d/oracle/float_math/format_diagnostics.go.in" "$w/go/diagnostics/format_test.go"
printf "package diagnostics\n" >"$w/go/diagnostics/format.go"
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt"; "os"; "strconv"; "example.org/float-format-order/core")
func main() {
  n,_:=strconv.Atoi(os.Args[1])
  for _,r:=range []struct{name string; f func(int,[]int)string}{
    {"Sprintf",core.Sprintf},{"Errorf",core.Errorf},{"Nested",core.Nested},
    {"Before",core.Before},{"After",core.After},{"Legacy",core.Legacy},{"Dead",core.Dead},
    {"SprintfBool",core.SprintfBool},{"ErrorfBool",core.ErrorfBool},{"NestedBool",core.NestedBool},
    {"BeforeBool",core.BeforeBool},{"AfterBool",core.AfterBool},{"DeadBool",core.DeadBool},
    {"MethodShadow",core.MethodShadow},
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
grep -Fxq 'Legacy value=1:%f/%t:word trace=3' "$w/go-1"
grep -Fxq 'SprintfBool trap 17' "$w/go-0"
grep -Fxq 'ErrorfBool trap 18' "$w/go-0"
grep -Fxq 'NestedBool trap 19' "$w/go-0"
grep -Fxq 'BeforeBool trap 0' "$w/go-0"
grep -Fxq 'AfterBool trap 16' "$w/go-0"
grep -Fxq 'DeadBool value=dead trace=0' "$w/go-0"
grep -Fxq 'BeforeBool value=1:true:%t trace=14' "$w/go-1"
grep -Fxq 'AfterBool value=1:%true:-4.50:tag trace=16' "$w/go-1"
grep -Fxq 'SprintfBool value=true trace=17' "$w/go-1"
grep -Fxq 'ErrorfBool value=tag/%f/%true trace=18' "$w/go-1"
grep -Fxq 'MethodShadow value=1:%t trace=21' "$w/go-1"
if (cd "$w/go"; go test -p 1 -v ./diagnostics) >"$w/go-diagnostics" 2>&1; then
    echo 'expected Go diagnostics failure roots to fail' >&2; exit 1
fi
grep -Fq 'BOOL_LOG: false' "$w/go-diagnostics"
grep -Fq 'ERROR_MIX: [1.2,2.5]|[-1.2,2.5]|true|-4.50|%t|3' "$w/go-diagnostics"
grep -Fq 'FATAL_MIX: [1.2,2.5]|false|4' "$w/go-diagnostics"
if grep -Fq 'AFTER_FATAL:' "$w/go-diagnostics"; then
    echo 'Go Fatalf returned unexpectedly' >&2; exit 1
fi

python3 - "$w/go" <<'PY'
from pathlib import Path
import re,sys
root=Path(sys.argv[1])
prefix,*bodies=re.split(r"(?m)^func (?=[A-Za-z_]\w*\()",(root/"core/core.go").read_text())
f={s.split("(",1)[0]:"func "+s for s in bodies}
def pkg(path, names):
    dst=root/path; dst.mkdir(parents=True)
    (dst/"value.go").write_text(prefix+f["mark"]+f["word"]+f["join"]+f["boolMark"]+''.join(f[n] for n in names))
for k,names in {
    "sprintf":["sprintfPair","Sprintf"], "errorf":["errorfPair","Errorf"], "nested":["Nested"],
    "sprintfbool":["sprintfBoolPair","SprintfBool"], "errorfbool":["errorfBoolPair","ErrorfBool"],
    "nestedbool":["NestedBool"],
}.items():
    pkg(Path("deny")/k,names)
pkg(Path("safe"), ("Before","After","Legacy","Dead","BeforeBool","AfterBool","DeadBool","MethodShadow"))
pkg(Path("old-booleans"), ("sprintfBoolPair","SprintfBool","errorfBoolPair","ErrorfBool","NestedBool"))
for path,line in {
    "bad-bool": 'func Bad() string { return f.Sprintf("%t", 4) }',
    "bad-fixed": 'func Bad() string { return f.Sprintf("%.33f", 4.5) }',
    "bad-dynamic": 'func Bad(p int) string { return f.Sprintf("%.*f", p, 4.5) }',
}.items():
    dst=root/path
    dst.mkdir()
    (dst/"value.go").write_text(prefix+line+"\n")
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
if [[ -n $old_bool ]]; then
    translate "$old_bool" ./old-booleans old-bool
    native old-bool debug 0 'SprintfBool ErrorfBool NestedBool' >"$w/old-bool-0"
    for name in SprintfBool ErrorfBool NestedBool; do grep -Fxq "$name trap 0" "$w/old-bool-0"; done
    echo 'Confirmed Go preserves all 3 Boolean side effects before the trap and previous Rust loses every one'
fi
for name in sprintf errorf nested sprintfbool errorfbool nestedbool; do
    if translate "$compiler" "./deny/$name" "refused-$name" >"$w/diag-$name" 2>&1; then
        echo "translated ambiguous enclosing fixed-format $name" >&2; exit 1
    fi
    case "$name" in
        *bool) category=boolean ;;
        *) category='fixed binary64' ;;
    esac
    grep -Fq "$category format sibling expressions mix calls with potentially trapping operands" "$w/diag-$name"
    test ! -e "$w/refused-$name"
done
for spec in 'bad-bool:format %t requires boolean' 'bad-fixed:fixed binary64 precision exceeds 32' \
    'bad-dynamic:fixed binary64 format requires %f or a literal precision %.Nf'; do
    name=${spec%%:*}
    if translate "$compiler" "./$name" "refused-$name" >"$w/diag-$name" 2>&1; then
        echo "translated unsupported directive $name" >&2; exit 1
    fi
    grep -Fq "${spec#*:}" "$w/diag-$name"
    test ! -e "$w/refused-$name"
done
translate "$compiler" ./safe safe
"$compiler" translate --source "$w/go" --package ./diagnostics --postprocess none --out "$w/diagnostics"
rm -rf "$w/go"
for mode in debug release; do
    native safe "$mode" 0 'Before After Dead BeforeBool AfterBool DeadBool' >"$w/got"
    grep -E '^(Before|After|Dead)(Bool)? ' "$w/go-0" >"$w/want"
    cmp "$w/want" "$w/got"
    native safe "$mode" 1 'Before After Legacy Dead BeforeBool AfterBool DeadBool MethodShadow' >"$w/got"
    grep -E '^((Before|After|Legacy|Dead)(Bool)?|MethodShadow) ' "$w/go-1" >"$w/want"
    cmp "$w/want" "$w/got"
    flags=()
    if [[ $mode == release ]]; then flags+=(--release); fi
    RUSTFLAGS=-Awarnings cargo test --offline --locked --quiet "${flags[@]}" \
        --manifest-path "$w/diagnostics/Cargo.toml" --target-dir "$w/diagnostics/target" --lib --no-run
    bin=$(find "$w/diagnostics/target/$mode/deps" -maxdepth 1 -type f -executable -name 'go2rust_output-*')
    test -x "$bin"
    if (cd "$w/empty"; env -i PATH="$w/empty" "$bin" --nocapture) >"$w/rust-diagnostics" 2>&1; then
        echo 'expected native diagnostic failure roots to fail' >&2; exit 1
    fi
    for key in BOOL_LOG ERROR_MIX FATAL_MIX; do
        line=$(sed -n "s/^.*\($key:.*\)$/\1/p" "$w/go-diagnostics")
        grep -Fxq "$line" "$w/rust-diagnostics"
    done
    if grep -Fq 'AFTER_FATAL:' "$w/rust-diagnostics"; then
        echo 'native Fatalf returned unexpectedly' >&2; exit 1
    fi
done
printf 'PASS: all 6 fixed/Boolean enclosing traps rejected; staged/mixed formatting, legacy escapes, dead branches, diagnostics and proven Stringer match Go in both native Rust profiles\n'
