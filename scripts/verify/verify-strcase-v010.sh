#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off CGO_ENABLED=0 GOFLAGS= GOAMD64=v1 GOEXPERIMENT= GOPROXY=off GOTOOLCHAIN=local
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = '1.93.1'
mkdir -p "$w/source" "$w/tools" "$w/home/tmp"
cp -R "$d/upstream/strcase-v010/." "$w/source/"
profile=go1.26.3-linux-amd64-v1-heap
heap=-gcflags=all=-d=variablemakethreshold=0
(
 cd "$w/source"
 sha256sum -c SHA256SUMS
 go test -p 1 "$heap" -count=1 -v . >"$w/go-tests"
)
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" -eq 10
c=${STRCASE_COMPILER:-"$w/gopher"}
if [[ -z ${STRCASE_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
translate(){ "$c" translate --source "$1" --package . --tests unit-examples --append-profile "$profile" --postprocess none --out "$2"; }
translate "$w/source" "$w/rust"
translate "$w/source" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
diff -rq "$d/generated/strcase-v010" "$w/rust"
python3 -I - "$w" <<'PY'
import hashlib,json,pathlib,re,sys
w=pathlib.Path(sys.argv[1]); r=w/'rust'; source=w/'source'
data=json.loads((r/'go2rust-test-selection.json').read_text())
units={x['name'] for x in data['roots'] if x['selected']}
go_units=set(re.findall(r'^--- PASS: (Test\w+)',(w/'go-tests').read_text(),re.M))
assert units==go_units and len(units)==10
assert all(x['kind']=='unit' or (x['kind']=='benchmark' and not x['selected']) for x in data['roots'])
assert sum(x['kind']=='benchmark' for x in data['roots'])==10
assert {x['name'] for x in data['omitted_benchmark_helpers']}=={'benchmarkCamelTest','benchmarkSnakeTest'}
assert all(not x['selected'] for x in data['omitted_benchmark_helpers'])
want={'camel.go':'production','snake.go':'production','acronyms.go':'production','doc.go':'production','camel_test.go':'test','snake_test.go':'test'}
manifest=json.loads((r/'go2rust-manifest.json').read_text())
assert {x['go']:x['role'] for x in manifest['files']}==want and not manifest.get('not_selected')
for row in manifest['files']:
    assert row['rust']=='src/ported/'+row['go'][:-3]+'.rs'
    assert (r/row['rust']).is_file()
    assert hashlib.sha256((source/row['go']).read_bytes()).hexdigest()==row['sha256']
PY

mkdir -p "$w/source/cmd/probe" "$w/rust/src/bin"
cp "$d/oracle/strcase-v010/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go build -p 1 "$heap" -buildvcs=false -o "$w/native-go" ./cmd/probe)
python3 -I "$d/oracle/strcase-v010/tape.py" >"$w/tape"
"$w/native-go" <"$w/tape" >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 4096
mod=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/rust/src/lib.rs" | tail -1)
test -n "$mod"
sed "s/PACKAGE/$mod/" "$d/oracle/strcase-v010/probe.rs.in" >"$w/rust/src/bin/probe.rs"
rm -rf "$w/source"
for p in cargo rustc rustdoc; do ln -s "$sys/$p" "$w/tools/$p"; done
for p in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$p")")" "$w/tools/$p"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$1"; shift
  env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" RUSTFLAGS=-Awarnings \
    CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 "$w/tools/cargo" "$@")
}
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native "$w/rust" test --offline --locked --lib "${args[@]}" >"$w/$mode.tests"
 grep -Fq '10 passed; 0 failed; 0 ignored' "$w/$mode.tests"
 native "$w/rust" run --offline --locked --quiet --bin probe "${args[@]}" <"$w/tape" >"$w/$mode.output"
 cmp "$w/expected" "$w/$mode.output"
done

mkdir "$w/map-shadow"
printf 'module example.invalid/map-shadow\n\ngo 1.26\n' >"$w/map-shadow/go.mod"
cat >"$w/map-shadow/p.go" <<'GO'
package fixture
var rows=map[string]string{"x":"yes","empty":""}
func Read(k string)(string,bool){v,ok:=rows[k];return v,ok}
func Echo(rows string)string{return rows}
GO
cat >"$w/map-shadow/p_test.go" <<'GO'
package fixture
import "testing"
func TestShadow(t *testing.T){
 a,okA:=Read("x")
 b,okB:=Read("empty")
 c,okC:=Read("absent")
 if a!="yes" || !okA || b!="" || !okB || c!="" || okC || Echo("other")!="other" {t.Fatalf("incorrect static lookup or local shadow")}
}
GO
(cd "$w/map-shadow"; go test -p 1 "$heap" -count=1 .)
translate "$w/map-shadow" "$w/map-shadow-rust"
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native "$w/map-shadow-rust" test --offline --locked --lib "${args[@]}" >"$w/map-shadow-$mode"
 grep -Fq '1 passed; 0 failed; 0 ignored' "$w/map-shadow-$mode"
done

# Keep these graphs separate from the live-lookup control. Otherwise its
# evaluation-order flag masks a lexical collision in unevaluated code.
for f in map-dead-shadow map-dead-len-shadow; do
 mkdir "$w/$f"
 printf 'module example.invalid/%s\n\ngo 1.26\n' "$f" >"$w/$f/go.mod"
 cat >"$w/$f/p.go" <<'GO'
package fixture
var rows=map[string]string{"a":"x"}
func Echo(rows string)string{return rows}
GO
 if [[ $f == map-dead-shadow ]]; then
  printf '%s\n' 'func Dead(k string)bool{return false && rows[k]=="x"}' 'func Expected()bool{return false}' >>"$w/$f/p.go"
 else
  printf '%s\n' 'func Dead(k string)int{return len([1]string{rows[k]})}' 'func Expected()int{return 1}' >>"$w/$f/p.go"
 fi
 cat >"$w/$f/p_test.go" <<'GO'
package fixture
import "testing"
func TestDeadShadow(t *testing.T){
 if Dead("a")!=Expected() || Echo("other")!="other" {t.Fatalf("incorrect dead lookup or local shadow")}
}
GO
 (cd "$w/$f"; go test -p 1 "$heap" -count=1 .)
 translate "$w/$f" "$w/$f-rust"
 for mode in debug release; do
  args=(); [[ "$mode" != release ]] || args+=(--release)
  native "$w/$f-rust" test --offline --locked --lib "${args[@]}" >"$w/$f-$mode"
  grep -Fq '1 passed; 0 failed; 0 ignored' "$w/$f-$mode"
 done
done

for f in map-write map-order builder-copy tb-nil benchmark-used; do
 mkdir "$w/$f"
 printf 'module example.invalid/%s\n\ngo 1.26\n' "$f" >"$w/$f/go.mod"
 printf 'package fixture\n' >"$w/$f/p.go"
done
cat >>"$w/map-write/p.go" <<'GO'
var table=map[string]string{"abc":"def"}
func Read(k string) string { return table[k] }
func Mutate(k string) {table[k]="bad"}
GO
cat >>"$w/map-order/p.go" <<'GO'
var table=map[string]string{"abc":"def"}
func Read(k string) string {return table[k]}
func Touch(b []byte) int {b[0]=7;return 4}
func Mixed(b []byte,d int) int {return 10/d+Touch(b)}
GO
cat >>"$w/builder-copy/p.go" <<'GO'
import "strings"
func Bad() string {
 b:=strings.Builder{}
 b.WriteByte(1)
 c:=b
 return c.String()
}
GO
cat >"$w/tb-nil/p_test.go" <<'GO'
package fixture
import "testing"
func helper(t testing.TB){t.Errorf("unexpected")}
func TestFixture(t *testing.T){helper(nil)}
GO
cat >"$w/benchmark-used/p_test.go" <<'GO'
package fixture
import "testing"
func benchHelper(b *testing.B){}
func BenchmarkOne(b *testing.B){benchHelper(b)}
func TestSame(t *testing.T){benchHelper(nil)}
GO
for f in map-write map-order builder-copy tb-nil benchmark-used; do
 (cd "$w/$f"; go test -p 1 -run '^$' .) >/dev/null
 args=(--tests omit)
 if [[ $f == tb-nil || $f == benchmark-used ]]; then args=(--tests unit-examples); fi
 if "$c" translate --source "$w/$f" --package . "${args[@]}" --append-profile "$profile" --postprocess none --out "$w/refused-$f" >"$w/$f.log" 2>&1; then
  echo "unexpected acceptance: $f" >&2; exit 1
 fi
 test ! -e "$w/refused-$f"
done
grep -Fq 'global table must be used in a read-only operation' "$w/map-write.log"
grep -Fq 'binary operands mix calls with potentially trapping operands' "$w/map-order.log"
grep -Fq 'strings.Builder cannot be copied by value' "$w/builder-copy.log"
grep -Fq 'test helper can only receive the active testing.T handle' "$w/tb-nil.log"
grep -Fq '*testing.B' "$w/benchmark-used.log"

mut=$(sed -n 's/^test \(.*::g_TestToCamel\) .* ok$/\1/p' "$w/debug.tests")
test -n "$mut"
python3 -I - "$w/rust/src/ported/camel_test.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
marker='Str::new(&[84,101,115,116,67,97,115,101,])'
assert marker in s
p.write_text(s.replace(marker,'Str::new(&[88,101,115,116,67,97,115,101,])',1))
PY
rc=0
native "$w/rust" test --offline --locked --lib -- "$mut" --exact >"$w/mutation" 2>&1 || rc=$?
test "$rc" = 101
grep -Fq "$mut ... FAILED" "$w/mutation"
printf '4,096 inputs × 9 strcase exports; exact output SHA256 '; sha256sum "$w/expected" | cut -d' ' -f1
printf '%s\n' '10 untouched original units in Go and Go-free Rust debug/release; 10 benchmarks and their two private helpers omitted; live/dead shadow, mutation and five atomic refusals confirmed'
