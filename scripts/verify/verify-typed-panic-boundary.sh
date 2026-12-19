#!/usr/bin/env bash
# Test-only panic scope and original typed panic text at the terminal test root.
# Optional argument: exact unpatched translator for independent reproduction.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_PROFILE_TEST_DEBUG=0
unset CARGO_TARGET_DIR RUSTFLAGS
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/testhook" "$w/prod" "$w/empty"
printf 'module example.org/panic-scope\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/panicmodel.go" <<'GO'
package panicmodel
type Syntax string
func(e Syntax) Error()string{return string(e)}
type Foreign string
func(e Foreign) Error()string{return string(e)}
func Stable()int{return 7}
GO
cat >"$w/go/testhook/hook.go" <<'GO'
package testhook
import p "example.org/panic-scope"
func Raise(message string){panic(p.Syntax(message))}
func Recovered() (err error) {
 defer func(){x:=recover();switch x:=x.(type){case nil:return;case p.Syntax:err=x;default:panic(x)}}()
 Raise("QUIET-RECOVERED-DETAIL")
 return nil
}
func Unmatched() (err error) {
 defer func(){x:=recover();switch x:=x.(type){case nil:return;case p.Syntax:err=x;default:panic(x)}}()
 panic(p.Foreign("NESTED-ESCAPE-DETAIL"))
}
GO
cat >"$w/go/panicmodel_test.go" <<'GO'
package panicmodel_test
import (
 "fmt"
 "testing"
 p "example.org/panic-scope"
 "example.org/panic-scope/testhook"
)
func TestDirect(t *testing.T){panic(p.Syntax("DIRECT-ESCAPE-DETAIL\xff\x00-END"))}
func TestNested(t *testing.T){
 t.Run("outer",func(c *testing.T){
  c.Run("inner",func(k *testing.T){_=testhook.Unmatched()})
  fmt.Println("CHILD-CONTINUED")
 })
 fmt.Println("PARENT-CONTINUED")
}
func TestQuiet(t *testing.T){
 err:=testhook.Recovered()
 if err==nil||err.Error()!="QUIET-RECOVERED-DETAIL"||p.Stable()!=7{t.Fatal("typed recovery lost")}
}
func TestOrdinary(t *testing.T){panic("ORDINARY-DETAIL")}
GO
for kind in Direct Nested Quiet;do
 if (cd "$w/go";go test -buildvcs=false -count=1 -run "^Test$kind$" -v .) >"$w/go-$kind" 2>&1;then
  [[ "$kind" == Quiet ]]
 else
  [[ "$kind" != Quiet ]]
 fi
done
grep -aFq 'DIRECT-ESCAPE-DETAIL' "$w/go-Direct"
grep -aFq 'NESTED-ESCAPE-DETAIL' "$w/go-Nested"
if grep -aEq 'CHILD-CONTINUED|PARENT-CONTINUED' "$w/go-Nested";then exit 1;fi
if grep -aFq 'QUIET-RECOVERED-DETAIL' "$w/go-Quiet";then exit 1;fi
translate() {
 local cli=$1 out=$2 mode=$3
 "$cli" translate --source "$w/go" --package . --tests "$mode" --postprocess none --out "$out"
}
build_test() {
 local project=$1 mode=$2 opt=()
 if [[ "$mode" == release ]];then opt=(--release);fi
 cargo test --offline --locked --lib --no-run --message-format=json "${opt[@]}" --manifest-path "$project/Cargo.toml" >"$w/cargo.json"
 python3 - "$w/cargo.json" <<'PY'
import json,sys
from pathlib import Path
records=[json.loads(line) for line in Path(sys.argv[1]).read_text().splitlines()]
paths=[o["executable"] for o in records if o.get("executable") and o.get("profile",{}).get("test")]
assert len(paths)==1,paths
print(paths[0])
PY
}
if [[ -n "$old" ]];then
 translate "$old" "$w/old" include
 if RUSTFLAGS="-C panic=abort" cargo build --quiet --offline --locked --lib --manifest-path "$w/old/Cargo.toml" >"$w/old-abort.log" 2>&1;then exit 1;fi
 grep -Fq 'Go typed recovery requires Rust panic=unwind' "$w/old-abort.log"
 bin=$(build_test "$w/old" debug)
 for kind in Direct Nested;do
  if (cd "$w/empty"; env -i PATH="$w/empty" "$bin" "g_Test$kind") >"$w/old-$kind" 2>&1;then exit 1;fi
  if grep -aFq 'ESCAPE-DETAIL' "$w/old-$kind";then exit 1;fi
 done
 printf 'Pre-fix: test-only source blocks library panic=abort; escaped panic text missing\n'
 rm -rf "$w/old/target"
fi

translate "$w/gopher" "$w/include" include
translate "$w/gopher" "$w/no-tests" omit
grep -B1 -F 'pub mod go_typed_panic;' "$w/include/src/lib.rs" | grep -Fxq '#[cfg(test)]'
test ! -e "$w/no-tests/src/go_typed_panic.rs"
for dir in include no-tests;do
 RUSTFLAGS="-C panic=abort" cargo build --quiet --offline --locked --lib --manifest-path "$w/$dir/Cargo.toml"
done
mv "$w/go" "$w/original-go"
# native Rust: one typed diagnostic on either capture setting; no terminal
# print for handled panic or extra print for an ordinary Rust panic.
for mode in debug release;do
 bin=$(build_test "$w/include" "$mode")
 for capture in default nocapture;do
  opts=()
  if [[ "$capture" == nocapture ]];then opts=(--nocapture);fi
  for kind in Direct Nested Quiet Ordinary;do
   if (cd "$w/empty"; env -i PATH="$w/empty" "$bin" "g_Test$kind" "${opts[@]}") >"$w/$mode-$capture-$kind" 2>&1;then
    [[ "$kind" == Quiet ]]
   else
    [[ "$kind" != Quiet ]]
   fi
  done
 done
done
python3 - "$w" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1])
for mode in ('debug','release'):
  for capture in ('default','nocapture'):
    out={k:(w/f'{mode}-{capture}-{k}').read_bytes() for k in ('Direct','Nested','Quiet','Ordinary')}
    for k,expected in (
      ('Direct',b'Go panic (example.org/panic-scope.Syntax): DIRECT-ESCAPE-DETAIL\xff\0-END\n'),
      ('Nested',b'Go panic (example.org/panic-scope.Foreign): NESTED-ESCAPE-DETAIL\n'),
    ):
      assert out[k].count(expected)==1,(k,mode,capture,out[k])
      assert out[k].count(b'Go panic (')==1,out[k]
    assert b'CHILD-CONTINUED' not in out['Nested'] and b'PARENT-CONTINUED' not in out['Nested']
    assert b'QUIET-RECOVERED-DETAIL' not in out['Quiet'] and b'Go panic (' not in out['Quiet']
    assert b'ORDINARY-DETAIL' in out['Ordinary'] and b'Go panic (' not in out['Ordinary']
PY

# Real production typed panic is still an unwind-profile requirement.
printf 'module example.org/panic-prod\ngo 1.26.0\n' >"$w/prod/go.mod"
cat >"$w/prod/panic.go" <<'GO'
package mustunwind
type Syntax string
func(e Syntax) Error()string{return string(e)}
func Raise(v string){panic(Syntax(v))}
GO
"$w/gopher" translate --source "$w/prod" --package . --tests omit --postprocess none --out "$w/production"
if grep -B1 -F 'pub mod go_typed_panic;' "$w/production/src/lib.rs" | grep -Fxq '#[cfg(test)]';then exit 1;fi
if RUSTFLAGS="-C panic=abort" cargo build --quiet --offline --locked --lib --manifest-path "$w/production/Cargo.toml" >"$w/production-abort.log" 2>&1;then exit 1;fi
grep -Fq 'Go typed recovery requires Rust panic=unwind' "$w/production-abort.log"
cargo build --quiet --offline --locked --lib --manifest-path "$w/production/Cargo.toml"
echo 'PASS: test-only dependency and test body permit abort library builds; exactly one raw typed diagnostic at the outer test, never during recovery; production unwind requirement retained'
