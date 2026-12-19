#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/gopher"}
if [[ $# -eq 0 ]]; then (cd -- "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")

fixture() {
 local kind=$1
 mkdir -p "$w/$kind"/{active,dep,trans}
 printf 'module example.invalid/benchdep\n\ngo 1.26\n' > "$w/$kind/dep/go.mod"
 printf 'module example.invalid/sideeffect\n\ngo 1.26\n' > "$w/$kind/trans/go.mod"
 cat >"$w/$kind/active/go.mod" <<'MOD'
module example.invalid/activebench

go 1.26

require example.invalid/benchdep v0.0.0

replace example.invalid/benchdep => ../dep
MOD
 printf 'package activebench\nfunc Good() int {return 19}\n' > "$w/$kind/active/good.go"
 cat >"$w/$kind/active/good_test.go" <<'GO'
package activebench_test
import (
	dep "example.invalid/benchdep"
	"example.invalid/activebench"
	"testing"
)
func TestGood(t *testing.T) {
	if activebench.Good()!=19 { t.Fatal("wrong result") }
}
func BenchmarkOnly(b *testing.B) { competitor(b) }
func competitor(b *testing.B) { dep.Read() }
GO
 printf 'package benchdep\nconst base=38\nfunc Read() int { return base+1 }\n' > "$w/$kind/dep/plain.go"
 printf 'package benchdep\ntype Row struct {N int}\nfunc (r Row) Value() int {return r.N}\n' > "$w/$kind/dep/second.go"
 printf 'package sideeffect\nfunc init() { panic("observed transitive initialization") }\n' > "$w/$kind/trans/effect.go"
}

for x in pure same-line local-init var-init transitive retained globals otherroot blank dotted annotated stock stock-init stock-blank stock-outside stock-chain; do fixture "$x"; done
cat >>"$w/local-init/dep/plain.go" <<'GO'
func init() { panic("observed direct initialization") }
GO
cat >>"$w/var-init/dep/plain.go" <<'GO'
var output = side()
func side() int { panic("observed variable initialization") }
GO
cat >"$w/transitive/dep/initializer.go" <<'GO'
package benchdep
import _ "example.invalid/sideeffect"
GO
cat >>"$w/transitive/dep/go.mod" <<'MOD'

require example.invalid/sideeffect v0.0.0
MOD
cat >>"$w/transitive/active/go.mod" <<'MOD'

require example.invalid/sideeffect v0.0.0 // indirect

replace example.invalid/sideeffect => ../trans
MOD
sed -i 's/activebench.Good()!=19/activebench.Good()!=19 || dep.Read()!=39/' "$w/retained/active/good_test.go"
cat >>"$w/globals/active/good_test.go" <<'GO'
var state = dep.Read()
GO
cat >>"$w/otherroot/active/good_test.go" <<'GO'
func FuzzRetainedReference(f *testing.F) { f.Add(dep.Read()) }
GO
sed -i 's/dep "example.invalid\/benchdep"/_ "example.invalid\/benchdep"/;s/dep.Read()/activebench.Good()/' "$w/blank/active/good_test.go"
sed -i 's/dep "example.invalid\/benchdep"/. "example.invalid\/benchdep"/;s/dep.Read()/Read()/' "$w/dotted/active/good_test.go"
# In an external package this directive can alter the native compilation or
# linkage. The scope promises to reject directives, not to infer their effects.
sed -i 's/func Read/\/\/go:noinline\nfunc Read/' "$w/annotated/dep/plain.go"
# Active Go selection drills: inactive tag-gated poison must not enter the
# proof unless the Go loader actually selected that file.
cat >"$w/pure/dep/only_tagged.go" <<'GO'
//go:build unsafeinit

package benchdep
func init() { panic("observed tag-selected initialization") }
GO

# Go permits multiple helper declarations on one physical source line.
# Their source order must win over unordered discovery/receipt iteration.
sed -i '/^func BenchmarkOnly/,$d' "$w/same-line/active/good_test.go"
cat >> "$w/same-line/active/good_test.go" <<'GO'
func BenchmarkOnly(b *testing.B) { first(b); second(b) }
func first(b *testing.B) int { return dep.Read() }; func second(b *testing.B) int { return dep.Read() }
GO
# The compiler's CU marker uses a raw final dotted path even though
# its Go function symbols escape that component.
sed -i 's@example.invalid/benchdep@example.invalid/benchdep.v2@g'  "$w/same-line/active/go.mod" "$w/same-line/active/good_test.go" "$w/same-line/dep/go.mod"

# A named stock leaf already in the Go harness does not add initialization.
# An import outside that closure, a deeper edge, and a blank import still
# refuse, even if the benchmark is unreachable from any selected unit.
for x in stock stock-init; do
cat >"$w/$x/dep/plain.go" <<'GO'
package benchdep
import utf "unicode/utf8"
func Read() int { return utf.RuneCountInString("€") + 38 }
GO
done
cat >>"$w/stock-init/dep/plain.go" <<'GO'
func init() { panic("observed direct initialization with stock import") }
GO
cat >"$w/stock-blank/dep/plain.go" <<'GO'
package benchdep
import _ "unicode/utf8"
func Read() int { return 39 }
GO
cat >"$w/stock-outside/dep/plain.go" <<'GO'
package benchdep
import "unicode/utf16"
func Read() int { return utf16.RuneLen('€') + 38 }
GO
cat >"$w/stock-chain/dep/plain.go" <<'GO'
package benchdep
import "strings"
func Read() int { return len(strings.TrimSpace(" a ")) + 38 }
GO

gotest() { (cd "$w/$1/active"; go test -p 1 -count=1 -run '^TestGood$' -v .); }
for x in pure same-line retained globals otherroot blank dotted annotated stock stock-blank stock-outside stock-chain; do gotest "$x" >"$w/go-$x.log"; grep -F -- '--- PASS: TestGood' "$w/go-$x.log"; done
for x in local-init var-init transitive stock-init; do
 rc=0
 gotest "$x" >"$w/go-$x.log" 2>&1 || rc=$?
 [[ $rc != 0 ]]
 grep -E 'panic: observed (direct|variable|transitive) initialization' "$w/go-$x.log"
done
if GOFLAGS=-tags=unsafeinit gotest pure >"$w/go-tagged.log" 2>&1; then exit 1; fi
grep -F 'panic: observed tag-selected initialization' "$w/go-tagged.log"

translate() { "$c" translate --source "$w/$1/active" --package . --tests "$2" --postprocess none --out "$w/$3"; }
translate pure unit-examples pure-rust
translate pure unit-examples pure-twin
diff -rq "$w/pure-rust" "$w/pure-twin"
translate stock unit-examples stock-rust
python3 -I - "$w/stock-rust/go2rust-test-selection.json" <<'PYSTOCK'
import json,sys
from pathlib import Path
entry,=json.loads(Path(sys.argv[1]).read_text())['omitted_benchmark_imports']
assert entry['import_path']=='example.invalid/benchdep'
assert entry['stock_test_harness_imports']==['unicode/utf8']
PYSTOCK
translate same-line unit-examples same-order
for i in {1..24}; do
 translate same-line unit-examples "again-$i"
 diff -rq "$w/same-order" "$w/again-$i"
done
python3 -I - "$w/same-order/go2rust-test-selection.json" <<'PYORDER'
import json, sys
from pathlib import Path
doc=json.loads(Path(sys.argv[1]).read_text())
edge,=doc['omitted_benchmark_imports']
assert edge['import_path']=='example.invalid/benchdep.v2'
a=doc['omitted_benchmark_helpers']
assert len(a)==2 and a[0]['line']==a[1]['line'] and [x['name'] for x in a]==['first','second']
PYORDER
python3 -I - "$w" <<'PY'
import hashlib,json,sys
from pathlib import Path
w=Path(sys.argv[1]); doc=json.loads((w/'pure-rust/go2rust-test-selection.json').read_text())
a,=doc['omitted_benchmark_imports']
assert a['import_path']=='example.invalid/benchdep' and a['go']=='good_test.go' and a['go_version']=='go1.26.3'
assert len(doc['omitted_benchmark_helpers'])==1 and doc['omitted_benchmark_helpers'][0]['name']=='competitor'
roots={x['name']:x['selected'] for x in doc['roots']}
assert roots == {'TestGood': True, 'BenchmarkOnly': False}
assert len(a['dependency_go'])==2
for f in a['dependency_go']:
    assert f['sha256']==hashlib.sha256((w/'pure/dep'/f['file']).read_bytes()).hexdigest()
assert {f['file'] for f in a['dependency_go']}=={'plain.go','second.go'}
src=w/'pure-rust/src'
assert not any('example.invalid/benchdep' in f.read_text() for f in src.rglob('*.rs'))
PY
refuse() {
 local src=$1 mode=$2 dst=$3 why=$4 rc=0
 translate "$src" "$mode" "$dst" > "$w/$dst.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/$dst" || -L "$w/$dst" ]] || ! grep -Fq "$why" "$w/$dst.log"; then
   printf "Unexpected atomic-refusal outcome for %s (status %s)\n" "$dst" "$rc" >&2
   cat "$w/$dst.log" >&2; exit 1
 fi
 grep -F "$why" "$w/$dst.log"
}
refuse local-init unit-examples reject-init 'explicit init'
refuse var-init unit-examples reject-var 'package variables or imports'
refuse transitive unit-examples reject-transitive 'import-free Go dependency'
refuse stock-init unit-examples reject-stock-init 'explicit init'
refuse stock-blank unit-examples reject-stock-blank 'unexpected source import'
refuse stock-outside unit-examples reject-stock-outside 'unexpected unicode/utf16'
refuse stock-chain unit-examples reject-stock-chain 'unexpected strings'
refuse retained unit-examples reject-retained 'unsupported import example.invalid/benchdep'
refuse globals unit-examples reject-global 'unsupported import example.invalid/benchdep'
refuse otherroot unit-examples reject-otherroot 'unsupported import example.invalid/benchdep'
refuse blank unit-examples reject-blank 'dot and side-effect imports'
refuse dotted unit-examples reject-dotted 'dot and side-effect imports'
refuse annotated unit-examples reject-annotation 'toolchain directive'
refuse pure include reject-not-unit 'external benchmark requires explicit --bench-replay'
GOFLAGS=-tags=unsafeinit refuse pure unit-examples reject-active-tag 'explicit init'
printf '{"Replace":{}}\n' > "$w/overlay.json"
GOFLAGS="-overlay=$w/overlay.json" gotest pure > "$w/overlay-go.log"
grep -F -- '--- PASS: TestGood' "$w/overlay-go.log"
GOFLAGS="-overlay=$w/overlay.json" refuse pure unit-examples reject-overlay 'requires empty GOFLAGS or a simple Go -tags selector'
refuse pure examples reject-examples 'no runnable stdout examples'

sys="$(rustc --print sysroot)/bin"
mkdir -- "$w/tools" "$w/home"
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go unexpectedly on native PATH' >&2; exit 1; fi
rm -rf "$w/"{pure,same-line,local-init,var-init,transitive,retained,globals,otherroot,blank,dotted,annotated,stock,stock-init,stock-blank,stock-outside,stock-chain}
for cfg in debug release; do
 opts=(); [[ $cfg != release ]] || opts=(--release)
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" test --manifest-path "$w/pure-rust/Cargo.toml" --offline --locked --lib "${opts[@]}" > "$w/native-$cfg.log"
 grep -F 'g_TestGood ... ok' "$w/native-$cfg.log"
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" test --manifest-path "$w/stock-rust/Cargo.toml" --offline --locked --lib "${opts[@]}" > "$w/stock-native-$cfg.log"
 grep -F 'g_TestGood ... ok' "$w/stock-native-$cfg.log"
done
echo 'PASS: live original external unit in Go-free Rust, exact excluded helper/alias and leaf pins; 17 atomic scopes including real Go init effects and matching build tags; stable same-line helper order with a dotted dependency path'
