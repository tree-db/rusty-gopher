#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
g="$w/go"; mkdir -p "$g"/{core,oracle,skip,internalunit,denied,linkscope,linkdep,linktarget.dot} "$w/tools" "$w/home/tmp"
v="$w/varint"; mkdir "$v"
printf 'module example.org/selection\ngo 1.26.0\n' >"$g/go.mod"
printf 'package skip\n' >"$g/skip/skip.go"
up="$d/upstream/go-external-examples"; gor="$(go env GOROOT)"
cmp "$up/cmd-go/test_skip.txt" "$gor/src/cmd/go/testdata/script/test_skip.txt"
python3 -E - "$up/cmd-go/test_skip.txt" "$up/cmd-go/skip_test.go" <<'PY'
from pathlib import Path
import sys
script, test = map(Path, sys.argv[1:])
assert script.read_bytes().split(b'-- skip_test.go --\n',1)[1]==test.read_bytes()
PY
cp "$up/cmd-go/skip_test.go" "$g/skip/"
cp "$d/upstream/go-varint-v007/"{go.mod,varint.go,varint_test.go,LICENSE,README.md} "$v/"
(cd "$v"; sha256sum -c "$d/upstream/go-varint-v007/SHA256SUMS")

cat >"$g/core/core.go" <<'GO'
package core

import "fmt"

func Display(n int) { fmt.Println("value", n) }
GO

cat >"$g/oracle/oracle.go" <<'GO'
package oracle

type Count int
const Want Count = 7
GO

cat >"$g/core/shared_test.go" <<'GO'
package core

import "testing"

var initial = [2]int{2, 3}

func Visible() int { return Benchmarkhelper(initial[1]) }
func TestMain(t *testing.T) { if Visible()!=7 { t.Fatal("unit TestMain") } }
func ExampleDisplay() {
	Display(Visible())
	// Output: value 7
}

func BenchmarkCore(b *testing.B) {
	b.ReportAllocs()
	ExampleDisplay() // Must not be seen as an ordinary call in the kept program.
}

func FuzzCore(f *testing.F) {
	f.Add(2)
	f.Fuzz(func(t *testing.T, n int) { if n+1==n { t.Fatal("unexpected sum") } })
}
GO

cat >"$g/core/bench_test.go" <<'GO'
package core

import "testing"

func Benchmarkhelper(n int) int { return n+4 } // A helper, not a registered root.
func BenchmarkOnly(b *testing.B) { b.SetBytes(1) }
GO

cat >"$g/core/public_test.go" <<'GO'
package core_test

import (
	"fmt"
	"example.org/selection/core"
	"example.org/selection/oracle"
	t "testing"
)

func TestPublic(tt *t.T) {
	var got oracle.Count = oracle.Count(core.Visible())
	if got!=oracle.Want { tt.Fatal("missing test export or oracle type") }
}

func Example_empty() {
	fmt.Println("    ")
	// Output:
}
func Example_docsOnly() { fmt.Println("not a test") }
func BenchmarkPublic(b *t.B) { b.ReportAllocs() }
func FuzzPublic(f *t.F) {
	f.Add("native")
	f.Fuzz(func(tt *t.T, s string) { if s=="wrong" { tt.Fatal("invalid seed") } })
}
GO

# External variants with only omitted roots still have a mapped file; the
# selected library really does have an internal unit test.
printf 'package internalunit\nfunc Answer() int {return 19}\n' >"$g/internalunit/run.go"
cat >"$g/internalunit/run_test.go" <<'GO'
package internalunit
import "testing"
func TestAnswer(t *testing.T) { if Answer()!=19 {t.Fatal("wrong answer")} }
GO
cat >"$g/internalunit/bench_test.go" <<'GO'
package internalunit_test
import "testing"
func BenchmarkAnswer(b *testing.B) { b.ReportAllocs() }
GO
printf 'package denied\n' >"$g/denied/main.go"

# These linknames denote their own dependency symbols, not the same-named
# omitted roots. The unsafe operand is the existing certified byte snapshot,
# independently exercised in the Go and Rust test bodies.
cat >"$g/linkdep/dep.go" <<'GO'
package linkdep

import "unsafe"

//go:linkname BenchmarkSkip
func BenchmarkSkip() int {
	b := []byte{'k'}
	return len(unsafe.String(&b[0], len(b)))
}

//go:linkname BenchmarkOther example.org/selection/linkdep.BenchmarkOther
func BenchmarkOther() int { return 11 }
GO
printf 'package linkscope\n' >"$g/linkscope/main.go"
cat >"$g/linkscope/main_test.go" <<'GO'
package linkscope

import (
	"testing"
	"example.org/selection/linkdep"
)

func TestUnrelatedLinknames(t *testing.T) {
	if linkdep.BenchmarkSkip() != 1 || linkdep.BenchmarkOther() != 11 {
		t.Fatal("unrelated dependency symbols changed")
	}
}

func BenchmarkSkip(b *testing.B) { b.ReportAllocs() }
func BenchmarkOther(b *testing.B) { b.ReportAllocs() }
GO

go_test() { (cd "$g"; go test -p 1 -buildvcs=false -count=1 "$@"); }
trans() {
 local src=$1 pkg=$2 out=$3; shift 3
 "$compiler" translate --source "$src" --package "$pkg" --postprocess none --out "$w/$out" "$@"
}
refuse() {
 local src=$1 pkg=$2 tag=$3 word=$4; shift 4
 if trans "$src" "$pkg" "$tag" "$@" >"$w/$tag.log" 2>&1;then
   echo "unexpectedly accepted $tag" >&2; exit 1
 else
   test "$?" -eq 2
 fi
 grep -Fq "$word" "$w/$tag.log" || { cat "$w/$tag.log" >&2;exit 1;}
 test ! -e "$w/$tag"
}
snap() { (cd "$1"; find . -type f -print0 | LC_ALL=C sort -z | xargs -0r sha256sum); }
snap "$g" >"$w/fixture-before"
snap "$v" >"$w/varint-before"
go_test -v ./core >"$w/go-default"
grep -Fq -- '--- PASS: FuzzCore/seed#0' "$w/go-default"
grep -Fq -- '--- PASS: FuzzPublic/seed#0' "$w/go-default"
for p in core skip internalunit linkscope; do
 go_test -list . "./$p" >"$w/$p.registered"
 go_test -v -run '^(Test|Example)' "./$p" >"$w/$p.go"
 for out in "$p" "$p-repeat";do trans "$g" "./$p" "$out" --tests unit-examples;done
 diff -rq "$w/$p" "$w/$p-repeat"
done
(cd "$v"; go test -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -count=1 -list . .) >"$w/varint.registered"
(cd "$v"; go test -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -count=1 -v -run '^(Test|Example)' .) >"$w/varint.go"
profile=(--append-profile go1.26.3-linux-amd64-v1-heap)
for out in varint-native varint-repeat; do trans "$v" . "$out" --tests unit-examples "${profile[@]}"; done
diff -rq "$w/varint-native" "$w/varint-repeat"
diff -rq --exclude=target "$d/generated/go-varint-v007-unit-examples" "$w/varint-native"
diff -q "$w/fixture-before" <(snap "$g")
diff -q "$w/varint-before" <(snap "$v")
if [[ -n ${UNIT_EXAMPLES_ARCHIVE:-} ]];then
 mkdir "$UNIT_EXAMPLES_ARCHIVE"
 mkdir -p "$UNIT_EXAMPLES_ARCHIVE/go-inputs/witness-module"
 cp -a "$v" "$UNIT_EXAMPLES_ARCHIVE/go-inputs/go-varint-v007"
 cp -a "$g"/{go.mod,core,internalunit,oracle,skip,linkscope,linkdep} "$UNIT_EXAMPLES_ARCHIVE/go-inputs/witness-module/"
fi

refuse "$v" . include 'original benchmark roots require explicit --bench-replay' "${profile[@]}"
refuse "$v" . unit 'selected file mixes unit tests with benchmark BenchmarkReadUvarint' --tests unit --test-file varint_test.go "${profile[@]}"
refuse "$g" ./core external-default 'external benchmark requires explicit --bench-replay: BenchmarkPublic'
refuse "$g" ./core file-mode 'unit-examples requires --package and no --test-file' --tests unit-examples --test-file shared_test.go
refuse "$g" ./core bench-mode 'requires a positive iteration count, explicit --package and --tests include' --tests unit-examples --bench-replay 7

python3 -E - "$w" <<'PY'
from pathlib import Path
import hashlib, json, re, sys
w=Path(sys.argv[1])
cases={'varint':(w/'varint',w/'varint-native',9,0,2,0),
       'core':(w/'go',w/'core',2,2,3,2),
       'skip':(w/'go',w/'skip',2,1,0,0),
       'internalunit':(w/'go',w/'internalunit',1,0,1,0),
       'linkscope':(w/'go',w/'linkscope',1,0,2,0)}
kinds={'Test':'unit','Example':'example','Benchmark':'benchmark','Fuzz':'fuzz'}
reasons={'benchmark':'benchmark workload excluded by --tests unit-examples',
         'fuzz':'fuzz target and its seed runs excluded by --tests unit-examples'}
for case,(source,r,units,examples,benches,fuzz) in cases.items():
    m=json.loads((r/'go2rust-manifest.json').read_text())
    sel=json.loads((r/'go2rust-test-selection.json').read_text())
    assert sel['schema']=='go2rust-test-selection/v1' and sel['mode']=='unit-examples'
    assert not (r/'go2rust-benchmark-replay.json').exists()
    registered={}
    for line in (w/(case+'.registered')).read_text().splitlines():
        match=re.fullmatch(r'(Test|Example|Benchmark|Fuzz)\w*',line)
        if match:
            registered[line]=kinds[match[1]]
    assert set(root['name'] for root in sel['roots'])==set(registered)
    assert tuple(list(registered.values()).count(kind) for kind in kinds.values())==(units,examples,benches,fuzz)
    expected=sorted(line.split()[2] for line in (w/(case+'.go')).read_text().splitlines()
                    if line.startswith('--- PASS:'))
    actual=sorted(root['name'] for root in sel['roots'] if root['selected'])
    assert actual==expected,(case,actual,expected)
    assert (len(sel['roots']),len(actual))==(units+examples+benches+fuzz,units+examples)
    files={row['go']:row for row in m['files']}
    for path,row in files.items():
        assert hashlib.sha256((source/path).read_bytes()).hexdigest()==row['sha256']
        assert row['rust']=='src/ported/'+path[:-3]+'.rs' and (r/row['rust']).is_file()
    for root in sel['roots']:
        file=files[root['go']]
        assert file['package']==root['package'] and file['role']=='test'
        original=(source/file['go']).read_text().splitlines()[root['line']-1]
        assert original.startswith('func '+root['name']+'(')
        assert ('fn g_'+root['name']+'(' in (r/file['rust']).read_text())==root['selected']
        kind=registered[root['name']]
        assert root['kind']==kind,(case,root['name'],root['kind'],kind)
        assert root['selected'] is (kind in ('unit','example'))
        if kind in reasons:
            assert root.get('reason')==reasons[kind],(case,root['name'],root.get('reason'))
        else:
            assert 'reason' not in root
    if case=='core':
        assert set(files)=={'core/bench_test.go','core/core.go','core/public_test.go','core/shared_test.go','oracle/oracle.go'}
        assert sel['package']=='example.org/selection/core'
        assert 'example.org/selection/oracle' in m['test_only_packages']
        assert 'fn g_Benchmarkhelper(' in (r/files['core/bench_test.go']['rust']).read_text()
        assert 'fn g_Example_docsOnly(' in (r/files['core/public_test.go']['rust']).read_text()
    if case=='internalunit':
        assert 'internalunit/bench_test.go' in files  # only an omitted root
    print(f"{case}: {units} units + {examples} examples, {benches} omitted benchmark roots, {fuzz} omitted fuzz roots")
    (w/(case+'.expected')).write_text(''.join(f'{name}\n' for name in actual))
PY

# Valid original Go, but the necessary initialization/anchor isn't lowered.
deny() {
 local tag=$1 word=$2
 go_test -run '^$' ./denied >/dev/null
 refuse "$g" ./denied "$tag" "$word" --tests unit-examples
}
cat >"$g/denied/a_test.go" <<'GO'
package denied
import "testing"
func TestOK(t *testing.T) {}
func TestMain(m *testing.M) { m.Run() }
func BenchmarkOmit(b *testing.B) {}
GO
deny main-effect 'TestMain(*testing.M) is not modeled'
cat >"$g/denied/a_test.go" <<'GO'
package denied
import "testing"
func TestOK(t *testing.T) {}
GO
cat >"$g/denied/bench_test.go" <<'GO'
package denied
import "testing"
func init() {}
func BenchmarkOmit(b *testing.B) {}
GO
deny package-init 'package init not emitted'
cat >"$g/denied/bench_test.go" <<'GO'
package denied
import ("fmt";"testing")
var tryInitialization = initialize()
func initialize() int { fmt.Println("initializing"); return 2 }
func BenchmarkOmit(b *testing.B) { _ = tryInitialization }
GO
deny initializer 'nonconstant global scalar'
cat >"$g/denied/bench_test.go" <<'GO'
package denied
import ("log";"testing")
func BenchmarkOmit(b *testing.B) { log.Print("benchmark-only reference") }
GO
deny import-effect 'unsupported import log'
cat >"$g/denied/bench_test.go" <<'GO'
package denied
import "testing"
func BenchmarkOmit(b *testing.B) {}
GO
cat >"$g/denied/external_test.go" <<'GO'
package denied_test
import ("testing";"example.org/selection/denied")
func TestExternal(t *testing.T) { _ = denied.BenchmarkOmit }
GO
deny cross-variant 'retained code references skipped test root BenchmarkOmit'
rm "$g/denied/external_test.go"
cat >"$g/denied/bench_test.go" <<'GO'
package denied
import ("testing";_ "unsafe")
//go:linkname BenchmarkOmit
func BenchmarkOmit(b *testing.B) {}
GO
deny linker-alias 'Go linkname may reference skipped test root BenchmarkOmit'

# A genuinely linked omitted function must not be removed, even when no
# typed identifier mentions its name. Also prove Go's encoded final path
# component, not a string suffix, is the symbol that actually links.
printf 'package linktarget\n' >"$g/linktarget.dot/main.go"
cat >"$g/linktarget.dot/main_test.go" <<'GO'
package linktarget

import (
	"testing"
	_ "unsafe"
)

//go:linkname callOmitted example.org/selection/linktarget%2edot.BenchmarkTarget
func callOmitted(b *testing.B)

func TestLinked(t *testing.T) { callOmitted(nil) }
func BenchmarkTarget(b *testing.B) {}
GO
go_test -run '^TestLinked$' ./linktarget.dot
refuse "$g" ./linktarget.dot linker-target 'Go linkname may reference skipped test root BenchmarkTarget' --tests unit-examples
cat >"$g/denied/a_test.go" <<'GO'
package denied
import ("fmt";"testing")
func TestOK(t *testing.T) {}
func Example() {
 fmt.Println("two")
 fmt.Println("one")
 // Unordered output:
 // one
 // two
}
GO
# Keep the unsafe alias restriction separate from unordered stdout.
sed -i 's@;_ "unsafe"@@; /\/\/go:linkname/d' "$g/denied/bench_test.go"
deny unordered 'only ordered Example roots'
rm "$g/denied/a_test.go"
deny no-units 'no registered Go unit tests or runnable stdout examples'

# The output remains test-asserting after root selection.
sed -i 's@// Output: value 7@// Output: value 8@' "$g/core/shared_test.go"
if go_test -run '^ExampleDisplay$' ./core >"$w/wrong-go" 2>&1;then exit 1;fi
grep -Fq -- '--- FAIL: ExampleDisplay' "$w/wrong-go"
trans "$g" ./core wrong-example --tests unit-examples

sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
! PATH="$w/tools" command -v go
rm -r "$g" "$v"
native() {
 (cd "$w/$1";shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]];then flags+=(--release);fi
 for p in core skip internalunit linkscope varint; do
   out=$p; [[ "$p" != varint ]] || out=varint-native
   native "$out" test --locked --offline --lib "${flags[@]}" >"$w/$p.$mode.out"
   grep -Fq "$(wc -l <"$w/$p.expected") passed; 0 failed; 0 ignored" "$w/$p.$mode.out"
   native "$out" test --locked --offline --lib "${flags[@]}" -- --list |
      awk '/: test$/ {n=split($1,a,"::"); print substr(a[n],3,length(a[n])-3)}' |
      LC_ALL=C sort >"$w/$p.$mode.names"
   cmp "$w/$p.expected" "$w/$p.$mode.names"
 done
 if native wrong-example test --locked --offline --lib "${flags[@]}" g_ExampleDisplay >"$w/wrong-rust" 2>&1;then exit 1;fi
 grep -Fq 'Go Example stdout differs' "$w/wrong-rust"
done
if [[ -n ${UNIT_EXAMPLES_ARCHIVE:-} ]];then
 for case in core skip internalunit linkscope varint-native; do
   mkdir "$UNIT_EXAMPLES_ARCHIVE/$case"
   (cd "$w/$case"; tar --exclude=target -cf - .) | (cd "$UNIT_EXAMPLES_ARCHIVE/$case"; tar -xf -)
 done
fi
echo 'PASS: unchanged varint source plus nine original units, authentic external examples, exact root selection, both Go-free Rust profiles, refusals and stdout mutation'
