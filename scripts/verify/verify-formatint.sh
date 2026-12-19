#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd);w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/cmd/oracle"
printf 'module example.org/format-decimal\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/format.go" <<'GO'
package decimal
import "strconv"
func Format(v int64) string { return strconv.FormatInt(v,2*5) }
func value(trace []int64, v int64) int64 {trace[0]++;return v}
func Count(trace []int64, v int64) string {return strconv.FormatInt(value(trace,v),10)}
GO
cat >"$w/go/format_test.go" <<'GO'
package decimal
import "testing"
func TestDecimal(t *testing.T){
 trace:=[]int64{0}
 if Count(trace,-9223372036854775808)!="-9223372036854775808" || trace[0]!=1 {t.Fatalf("wrong decimal or argument evaluation")}
 if Format(9223372036854775807)!="9223372036854775807" || Format(0)!="0" || Format(-9)!="-9" {t.Fatalf("wrong signed decimal")}
}
GO
cat >"$w/go/cmd/oracle/main.go" <<'GO'
package main
import("fmt";"example.org/format-decimal")
func record(x int64){fmt.Printf("%d:%s\n",x,decimal.Format(x))}
func main(){
 for _,v:=range []int64{0,1,-1,9223372036854775807,-9223372036854775808}{record(v)}
 p:=int64(1)
 for k:=0;k<19;k++{
  for j:=int64(-1);j<=1;j++ {record(p+j);record(-p-j)}
  if k<18{p*=10}
 }
 for i:=0;i<1024;i++{record(int64(uint64(i)*0x9e3779b97f4a7c15))}
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .;go run -buildvcs=false ./cmd/oracle >"$w/oracle-go")
test "$(wc -l <"$w/oracle-go")" -eq 1143
for out in rust repeat;do
 "$w/rusty" translate --source "$w/go" --package . --out "$w/$out"
done
diff -ru "$w/rust" "$w/repeat"
grp=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,pathlib,sys
x=json.loads(pathlib.Path(sys.argv[1]).read_text())['files'][0]['package']
print('p_'+hashlib.sha256(x.encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PORTPKG/$grp/g" >"$w/rust/src/bin/oracle.rs" <<'RS'
use go2rust_output::PORTPKG::g_Format;
fn record(v:i64){println!("{v}:{}",g_Format(v));}
fn main(){
 for v in [0,1,-1,i64::MAX,i64::MIN]{record(v)}
 let mut p=1i64;
 for k in 0..19{
  for j in -1..=1{record(p+j);record(-p-j);}
  if k<18{p*=10}
 }
 for i in 0u64..1024{record(i.wrapping_mul(0x9e3779b97f4a7c15) as i64);}
}
RS
for mode in debug release;do
 flags=();if [[ "$mode" == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml" --target-dir "$w/rust/target"
 cargo build --offline --locked "${flags[@]}" --bin oracle --manifest-path "$w/rust/Cargo.toml" --target-dir "$w/rust/target"
 env -i PATH=/usr/bin:/bin "$w/rust/target/$mode/oracle" >"$w/oracle-$mode"
 diff -u "$w/oracle-go" "$w/oracle-$mode"
done
grep -q '"constant_base": 10' "$w/rust/go2rust-formatint.json"
sed -i 's/if value < 0 {/if value > 0 {/' "$w/repeat/src/go_string.rs"
if cargo test --offline --locked --lib --manifest-path "$w/repeat/Cargo.toml" --target-dir "$w/repeat/target" >"$w/mutant" 2>&1;then exit 1;fi
grep -q 'wrong decimal or argument evaluation' "$w/mutant"
for mode in dynamic hexadecimal;do
 case "$mode" in dynamic) warg='base';; hexadecimal) warg=16;; esac
 printf 'package decimal\nimport "strconv"\nfunc Unsupported(v int64,base int)string{return strconv.FormatInt(v,%s)}\n' "$warg" >"$w/go/unsupported.go"
 (cd "$w/go";go test -buildvcs=false -count=1 .)
 if "$w/rusty" translate --source "$w/go" --package . --out "$w/rejected-$mode" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq 'strconv.FormatInt requires constant decimal base 10' "$w/diag"
 test ! -e "$w/rejected-$mode"
done
echo 'PASS: 1,143 stock Go decimal observations in both Rust profiles, typed limits and argument evaluation, sign mutation, dynamic/nondecimal refusals'
