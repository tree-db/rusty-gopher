#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOPROXY=off GOSUMDB=off GOMAXPROCS=1
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local CARGO_BUILD_JOBS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
c=${1:-"$w/go2rust"}
if [[ $# == 0 ]]; then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
mkdir -p "$w/local" "$w/tools" "$w/home"
printf 'module example.invalid/benchmarkgraph\n\ngo 1.26.3\n' >"$w/local/go.mod"
for n in exact retained init unused outside order cap wrapped; do
  mkdir "$w/local/$n"
  printf 'package %s\n' "$n" >"$w/local/$n/doc.go"
  printf 'package %s\nimport "testing"\n' "$n" >"$w/local/$n/root_test.go"
  if [[ $n != init && $n != retained ]]; then
    printf 'func TestKeep(t *testing.T) { if 2+3 != 5 { t.Fatal("arithmetic") } }\n' >>"$w/local/$n/root_test.go"
  fi
done
for n in exact retained init unused; do
  cat >"$w/local/$n/helpers_test.go" <<GO
package $n
import rng "math/rand"
type generator struct { src *rng.Rand }
func (g *generator) Item() int { return g.src.Intn(1) }
func (g *generator) Value() int { return g.Item() }
func newGenerator() *generator { return &generator{rng.New(rng.NewSource(3))} }
func work() int { return newGenerator().Value() }
GO
  printf 'func BenchmarkLoad(b *testing.B) { for i:=0; i<b.N; i++ { _=work() } }\n' >>"$w/local/$n/root_test.go"
done
cat >>"$w/local/retained/root_test.go" <<'GO'
func TestKeep(t *testing.T) {
  var item interface{ Value() int } = newGenerator()
  if item.Value() != 0 { t.Fatal("retained method must run") }
}
GO
cat >>"$w/local/init/helpers_test.go" <<'GO'
var observed int
func init() { observed = 7 + work() }
GO
cat >>"$w/local/init/root_test.go" <<'GO'
func TestKeep(t *testing.T) { if observed != 7 { t.Fatal("benchmark helper is reachable from init") } }
GO
cat >>"$w/local/unused/root_test.go" <<'GO'
func neverUsedButStillEmitted() *generator { return newGenerator() }
GO
cat >"$w/local/outside/helpers_test.go" <<'GO'
package outside
import "encoding/csv"
func work() { _ = csv.NewReader(nil) }
GO
printf 'func BenchmarkLoad(b *testing.B) { for i:=0; i<b.N; i++ { work() } }\n' >>"$w/local/outside/root_test.go"
# These three cases have no packages to omit. Merely admitting new
# test syntax must not bypass other Go-evaluation safety guards.
for n in order cap wrapped; do
  cat >>"$w/local/$n/root_test.go" <<'GO'
type workload struct { value int }
func work() workload { return workload{17} }
func BenchmarkLoad(b *testing.B) { for i:=0; i<b.N; i++ { _=work() } }
GO
done
cat >>"$w/local/order/doc.go" <<'GO'
func mark(b []byte) int { b[0] = 9; return 4 }
func Run(d int, b []byte) int { return 10/d+mark(b) }
GO
cat >>"$w/local/cap/doc.go" <<'GO'
//go:noinline
func Spare(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }
GO
cat >>"$w/local/wrapped/doc.go" <<'GO'
func Wrapped(b []byte) int { return (len)(b) }
GO
(cd "$w/local"; go test -p 1 -buildvcs=false -count=1 ./...) >"$w/go.all"
grep -Fxq math/rand < <(go list -deps testing)
if go list -deps testing | grep -Fxq encoding/csv; then echo 'test exclusion no longer outside the harness' >&2; exit 1; fi
"$c" translate --source "$w/local" --package ./exact --tests unit-examples --postprocess none --out "$w/rust"
python3 -I - "$w/rust" <<'PY'
from pathlib import Path
import json,sys
p=Path(sys.argv[1]); l=json.loads((p/'go2rust-test-selection.json').read_text())
got={r['name'] for r in l['omitted_benchmark_fixture_graph']}
assert got=={'generator','generator.Item','generator.Value','newGenerator','work'},got
assert {(r['name'],r['selected']) for r in l['roots']}=={('TestKeep',True),('BenchmarkLoad',False)}
assert len(l['omitted_benchmark_imports'])==1
q=l['omitted_benchmark_imports'][0]
assert q['import_path']=='math/rand' and q['go']=='exact/helpers_test.go' and 'already in' in q['init_proof']
assert 'dependency_go' not in q
assert not set(p.glob('src/*rand*'))
PY
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo "unexpected Go executable on the native Rust PATH" >&2
 exit 1
fi
for mode in debug release; do
  flags=(); if [[ $mode == release ]]; then flags=(--release); fi
  PATH="$w/tools" HOME="$w/home" cargo test --offline --locked --lib "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" >"$w/$mode.log" 2>&1
  grep -Eq '^test .*::g_TestKeep .* ok$' "$w/$mode.log"
done
for n in retained init unused outside order cap wrapped; do
  rc=0; out="$w/refused-$n"
  "$c" translate --source "$w/local" --package "./$n" --tests unit-examples --postprocess none --out "$out" >"$w/$n.log" 2>&1 || rc=$?
  if [[ $rc != 2 || -e $out || -L $out ]]; then cat "$w/$n.log" >&2; exit 1; fi
  case "$n" in
    retained|unused) want='unsupported import math/rand';;
    init) want='unsupported import math/rand';;
    outside) want='unsupported import encoding/csv';;
    order) want='benchmark fixture selection mixes calls with potentially trapping operands';;
    cap) want='unmodeled slice capacity';;
    wrapped) want='parenthesized builtin is not lowered with benchmark fixture selection';;
  esac
  if ! grep -Fq "$want" "$w/$n.log"; then cat "$w/$n.log" >&2; exit 1; fi
done
printf 'benchmark-only graph: checked closure, redundant harness import, native retained test, seven Go-valid atomic refusals\n'
