#!/usr/bin/env bash
# Verify the exact backward reference of an immutable value in a record table.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/flat-global\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/a_table.go" <<'GO'
package flat
var rows = []row{{"head",1}, later, {}, later}
func Summary() string {
 result:=""
 for _, r := range rows { result += r.label }
 return result
}
func CopySum() int {
 r:=later
 r.weight=800
 sum:=0
 for _, entry := range rows {sum+=entry.weight}
 return sum + later.weight + r.weight
}
GO
cat >"$w/go/z_value.go" <<'GO'
package flat
type row struct{ label string; weight int }
var later = row{weight: 100/4, label: "π" + "\x00"}
GO
cat >"$w/go/table_test.go" <<'GO'
package flat
import "testing"
func TestImmutable(t *testing.T) {
 if Summary()!="headπ\x00π\x00" || CopySum()!=876 { t.Fatal("wrong read-only row or copy semantics") }
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .)
for suffix in rust repeat; do "$w/rusty" translate --source "$w/go" --out "$w/$suffix"; done
diff -ru "$w/rust" "$w/repeat"
for mode in debug release;do
 args=();if [[ "$mode" == release ]];then args=(--release);fi
 cargo test --offline --locked "${args[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
done
# Removing the frozen row's payload compiles but must change test behavior.
sed -i 's/(25i64)/25i64/g;s/: 25i64,/: 24i64,/' "$w/repeat/src/ported/z_value.rs"
if cargo test --offline --locked --lib --manifest-path "$w/repeat/Cargo.toml" >"$w/mutant" 2>&1;then
 echo 'constant row mutation not detected'; exit 1
fi
grep -Fq 'wrong read-only row or copy semantics' "$w/mutant"
reject(){
 printf 'package flat\n%s\n' "$1" >"$w/go/check.go"
 (cd "$w/go";go test -run '^$' -buildvcs=false -count=1 .)
 if "$w/rusty" translate --source "$w/go" --out "$w/no-$2" >"$w/diag" 2>&1;then
  echo "unexpected acceptance: $2";exit 1
 fi
 grep -Fq "$3" "$w/diag"
 test ! -e "$w/no-$2"
}
reject 'func change() {later.weight=4}' write 'global writes are not lowered'
reject 'func address() *row {return &later}' address 'address requires a local struct slot or struct literal'
reject 'func value() row{return row{label:"call"}};var extra=value()' dynamic-record 'global record requires a flat literal with constant fields'
reject 'func value() row{return row{label:"call"}};var extra=[]row{value()}' dynamic-row 'record table rows must be unindexed records with constant fields'
reject 'type referent struct{ data []byte };var leaves=referent{data:[]byte{1}}' shared 'non-scalar or named type'
reject 'var Exported = row{weight:1}' exported 'non-scalar or named type'
echo 'PASS: flat immutable record global + exact forward row reference, fresh value copies, mutation and Go-valid exclusions'
