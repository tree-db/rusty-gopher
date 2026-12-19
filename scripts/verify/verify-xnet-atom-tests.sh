#!/usr/bin/env bash
# Run pinned x/net atom unit roots and deterministic language controls.
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
s="$d/upstream/xnet-atom-v0400"
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{tools,home,capacity,mutable,diagnostic,hook}
export HOME="$w/home" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go env GOVERSION) == go1.26.3 && $(rustc --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
translate() {
  local src=$1 pkg=$2 out=$3
  "$c" translate --source "$src" --package "$pkg" --tests unit-examples --postprocess none --out "$out"
}
refuse() {
  local src=$1 name=$2 expected=$3 rc=0
  translate "$src" . "$w/$name" >"$w/$name.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/$name" && ! -L "$w/$name" ]]
  grep -Fq "$expected" "$w/$name.log"
}
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
  local src=$1; shift
  (cd "$src"; env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home"      CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" test --offline --locked "$@")
}
if [[ -n "${2:-}" ]]; then
  old=$(realpath -e "$2"); rc=0
  "$old" translate --source "$s" --package ./html/atom --tests unit-examples --postprocess none --out "$w/old" >"$w/old.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/old" ]]
  grep -Fq 'global table must be used in a read-only operation' "$w/old.log"
fi
(cd "$s"; sha256sum -c SHA256SUMS; go test -v -count=1 ./html/atom) >"$w/go"
translate "$s" ./html/atom "$w/rust"
translate "$s" ./html/atom "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
for profile in debug release; do
  flags=(); if [[ "$profile" == release ]]; then flags+=(--release); fi
  native "$w/rust" "${flags[@]}" >"$w/rust-$profile.log" 2>&1
done
python3 -I - "$w" "$s" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
w,s=map(Path,sys.argv[1:])
expected={"TestKnown","TestHits","TestMisses","TestForeignObject"}
assert set(re.findall(r'^--- PASS: (\w+) ', (w/'go').read_text(), re.M))==expected
for mode in ("debug","release"):
    assert set(re.findall(r'^test (?:[\w]+::)+g_(\w+) \.\.\. ok$', (w/f"rust-{mode}.log").read_text(), re.M))==expected
r=w/"rust"
m=json.loads((r/"go2rust-manifest.json").read_text())["files"]
names={row["go"] for row in m}
assert names=={"html/atom/atom.go","html/atom/table.go","html/atom/atom_test.go","html/atom/table_test.go"}
for row in m:
    n=row["go"]
    assert row["sha256"]==hashlib.sha256((s/n).read_bytes()).hexdigest()
    assert row["rust"]=="src/ported/"+n.removesuffix(".go")+".rs"
assert not list(r.rglob("*.go"))
target=w/"repeat/src/ported/html/atom/atom.rs"
a=target.read_text()
a,n=re.subn(r"(^pub fn g_Lookup\([^\n]+\) -> u32 \{\n)",r"\1return 0u32;\n",a,flags=re.M)
assert n==1
target.write_text(a)
PY
if native "$w/repeat" --release >"$w/mutant.log" 2>&1; then
  echo 'Broken Lookup returned zero without detection' >&2; exit 1
fi
grep -Eq 'g_TestKnown .*FAILED' "$w/mutant.log"

for n in capacity mutable diagnostic hook; do printf 'module example.invalid/atom-lang-proof\n\ngo 1.26.3\n' >"$w/$n/go.mod"; done
cat >"$w/diagnostic/check_test.go" <<'GO'
package proof
import "testing"
type code uint32
func (c code) String() string { return "string fallback" }
func TestMessage(t *testing.T) { t.Errorf("proof: %#v/%d/%#x", code(162), code(162), uint32(162)) }
GO
if (cd "$w/diagnostic"; go test .) >"$w/diagnostic-go.log" 2>&1; then exit 1; fi
translate "$w/diagnostic" . "$w/diagnostic-rust"
if native "$w/diagnostic-rust" >"$w/diagnostic-rust.log" 2>&1; then exit 1; fi
for l in go rust; do grep -Fq 'proof: 0xa2/162/0xa2' "$w/diagnostic-$l.log"; done

sed 's/) String()/) GoString()/' "$w/diagnostic/check_test.go" >"$w/hook/check_test.go"
if (cd "$w/hook"; go test .) >"$w/hook-go.log" 2>&1; then exit 1; fi
grep -Fq 'proof: string fallback/162/0xa2' "$w/hook-go.log"
refuse "$w/hook" denied-hook 'without a custom formatting hook'

cat >"$w/mutable/check_test.go" <<'GO'
package proof
import "testing"
var table = []int{1,2,3}
func TestMutate(t *testing.T) { for i := range table { table[i] = 42 } }
GO
(cd "$w/mutable"; go test .)
refuse "$w/mutable" denied-mutation 'global table must be used in a read-only operation'

cat >"$w/capacity/check_test.go" <<'GO'
package proof
import "testing"
var table = []string{"xyz"}
func terminal(b []byte) int { b[0]=0; return cap(b) }
//go:noinline
func expose(s string) int { return terminal([]byte(s)) }
func TestCap(t *testing.T) { for _, v := range table { if expose(v) != 32 { t.Fatal("capacity lost") } } }
GO
(cd "$w/capacity"; go test .)
refuse "$w/capacity" denied-capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
echo 'PASS: all four unchanged x/net atom tests in Go-free Rust debug/release, deterministic file mapping, Lookup mutant detection, exact native diagnostics, and fail-closed capacity/alias/hook controls.'
