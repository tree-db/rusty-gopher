#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=250MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi

# Use the actual pinned stock package, not an extracted/editable lookalike.
src=$(go env GOROOT)/src
(cd "$src/unicode/utf16"; sha256sum -c <<'SUM'
790887a04d99aca2cb8347a3e9a6376ce80bc35d920daf7d0e6c69ec7b107dff  export_test.go
6b8b3037015f41351d4a323513b57b8ac90caa69f69be31eaf02ca2a4632d0cd  utf16.go
92b0a97f88bf05cdedf96b32aa2cc9d46a191c01303056c995ebd692aa8736d0  utf16_test.go
SUM
)
(cd "$src"; go list -buildvcs=false -deps -export -json -test ./unicode/utf16) >"$w/utf16-graph"
python3 - "$w/utf16-graph" <<'PY'
import json, pathlib, sys
s=pathlib.Path(sys.argv[1]).read_text()
decode=json.JSONDecoder()
g={}
while s:=s.lstrip():
    item,k=decode.raw_decode(s)
    key=item['ImportPath']
    assert key not in g
    g[key]=item
    s=s[k:]
p='unicode/utf16'
a=p+' ['+p+'.test]'
x=p+'_test ['+p+'.test]'
assert g[p]['GoFiles']==['utf16.go'] and not g[p].get('ForTest')
assert g[p]['TestGoFiles']==['export_test.go'] and g[p]['XTestGoFiles']==['utf16_test.go']
assert g[a]['GoFiles']==['utf16.go','export_test.go'] and g[a]['ForTest']==p
assert g[x]['GoFiles']==['utf16_test.go'] and g[x]['ForTest']==p
assert g[x]['ImportMap']=={p:a} and a in g[x]['Imports']
assert all(g[v]['Export'] for v in (p,a,x))
def variants(*roots):
    seen=set()
    todo=list(roots)
    while todo:
        key=todo.pop()
        if key not in seen:
            seen.add(key)
            todo.extend(g[key].get('Imports',[]))
    return {v for v in seen if g[v].get('ForTest')}
assert variants(p)==set()
assert variants(a,x)=={a,x}
assert variants(p+'.test')-variants(a,x)=={f'{d} [{p}.test]' for d in
    ('encoding/json','internal/fuzz','testing/internal/testdeps')}
PY
go test -p 1 -buildvcs=false -count=1 -v unicode/utf16 >"$w/utf16-native"
test "$(grep -c '^--- PASS: Test' "$w/utf16-native")" = 9
if "$compiler" translate --source "$src" --package ./unicode/utf16 --stock-stdlib --tests include  --append-profile go1.26.3-linux-amd64-v1-heap --bench-replay 1 --postprocess none --out "$w/utf16-unqualified" >"$w/utf16.log" 2>&1; then
 echo 'stock utf16 unexpectedly advanced: update its exact support receipt' >&2; exit 1
fi
grep -Fq '"path":"unicode/utf16/utf16_test.go"' "$w/utf16.log"
grep -Fq 'unsupported import internal/testenv' "$w/utf16.log"
test ! -e "$w/utf16-unqualified"

g="$w/go"
mkdir -p "$g"/{core,shared,internalonly,externalonly,transitive}
printf 'module example.org/mixed\ngo 1.26.0\n' >"$g/go.mod"
cat >"$g/core/core.go" <<'GO'
package core
import "example.org/mixed/shared"
const secret = 7
func Public(n int) int { return shared.Double(n)+secret }
GO
cat >"$g/shared/shared.go" <<'GO'
package shared
func Double(n int) int { return n*2 }
GO
cat >"$g/internalonly/internal.go" <<'GO'
package internalonly
import "example.org/mixed/shared"
func Extra() int { return shared.Double(3) }
GO
cat >"$g/externalonly/external.go" <<'GO'
package externalonly
import "example.org/mixed/transitive"
func Want() int { return transitive.Number() }
GO
cat >"$g/transitive/number.go" <<'GO'
package transitive
func Number() int { return 13 }
GO
cat >"$g/core/export_test.go" <<'GO'
package core
import ("testing"; "example.org/mixed/internalonly"; "example.org/mixed/shared")
const VisibleToExternalTests = secret
func VisibleDuringTests() int { return VisibleToExternalTests + internalonly.Extra() }
func TestInside(t *testing.T) {
 if VisibleDuringTests() != 13 || Public(2) != shared.Double(2)+secret { t.Fatal("internal test lost its Go bindings") }
}
GO
cat >"$g/core/public_test.go" <<'GO'
package core_test
import ("testing"; "example.org/mixed/core"; "example.org/mixed/externalonly")
func TestOutside(t *testing.T) {
 if core.VisibleToExternalTests != 7 || core.VisibleDuringTests() != externalonly.Want() || core.Public(8) != 23 {
  t.Fatal("external package must see the augmented library only during tests")
 }
}
GO
(cd "$g"; go build -p 1 -buildvcs=false ./core; go test -p 1 -buildvcs=false -count=1 -v ./core) >"$w/go-tests"
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" = 2
(cd "$g"; go list -buildvcs=false -deps -export -test -f '{{if eq .ImportPath "example.org/mixed/core [example.org/mixed/core.test]"}}{{range .Imports}}{{println .}}{{end}}{{end}}' ./core) >"$w/augmented-imports"
test "$(grep -Fxc 'example.org/mixed/shared' "$w/augmented-imports")" = 2
translate() {
 "$compiler" translate --source "$g" --package ./core --postprocess none "$@"
}
for o in rust repeat; do translate --tests include --out "$w/$o"; done
diff -rq "$w/rust" "$w/repeat"
translate --tests omit --out "$w/omit"
group=$(python3 - "$g" "$w/rust" "$w/omit" <<'PY'
import hashlib, json, pathlib, sys
go, r, o=map(pathlib.Path,sys.argv[1:])
p='example.org/mixed/'
def load(root):
    return json.loads((root/'go2rust-manifest.json').read_text())
m=load(r); om=load(o)
files={f['go']:f for f in m['files']}
assert set(files)=={'core/core.go','core/export_test.go','core/public_test.go',
                   'externalonly/external.go','internalonly/internal.go','shared/shared.go','transitive/number.go'}
assert sorted(f['go'] for f in om['files'])==['core/core.go','shared/shared.go']
assert m['test_only_packages']==[p+'core_test ['+p+'core.test]',p+'externalonly',p+'internalonly',p+'transitive']
assert not om.get('test_only_packages')
assert files['core/core.go']['package']==files['core/export_test.go']['package']==p+'core'
assert files['core/public_test.go']['package']==p+'core_test ['+p+'core.test]'
assert sorted(f['go'] for f in files.values() if f['role']=='test')==['core/export_test.go','core/public_test.go']
for fn,f in files.items():
    assert f['rust']=='src/ported/'+fn[:-3]+'.rs'
    assert hashlib.sha256((go/fn).read_bytes()).hexdigest()==f['sha256']
    assert (r/f['rust']).is_file()
for f in om['files']:
    assert (r/f['rust']).read_bytes()==(o/f['rust']).read_bytes()
top=(r/'src/lib.rs').read_text().splitlines()
group=lambda key: 'p_'+hashlib.sha256(key.encode()).hexdigest()[:16]
assert any(l.startswith('#[cfg(test)] ') and f'pub mod {group(p+"core_test ["+p+"core.test]")};' in l for l in top)
assert any(not l.startswith('#[cfg(test)] ') and f'pub mod {group(p+"core")};' in l for l in top)
print(group(p+'core'))
PY
)

# An otherwise valid external import of a helper can force Go to compile
# that transitive helper against its augmented copy of the tested library.
mkdir "$g/indirect"
cat >"$g/indirect/indirect.go" <<'GO'
package indirect
import "example.org/mixed/core"
func Twice() int { return core.Public(2) }
GO
cp "$g/core/public_test.go" "$w/external-clean.go"
sed -i 's|"testing";|"testing"; "example.org/mixed/indirect";|; s@if core.VisibleToExternalTests@if indirect.Twice() != 11 || core.VisibleToExternalTests@' "$g/core/public_test.go"
(cd "$g"; go test -p 1 -buildvcs=false -count=1 ./core)
if translate --tests include --out "$w/indirect-denied" >"$w/deny" 2>&1; then exit 1; fi
grep -Fq 'unsupported rebuilt Go test dependency: example.org/mixed/indirect [example.org/mixed/core.test]' "$w/deny"
test ! -e "$w/indirect-denied"
cp "$w/external-clean.go" "$g/core/public_test.go"
if translate --tests unit --test-file export_test.go --out "$w/unit-denied" >"$w/deny" 2>&1; then exit 1; fi
grep -Fq 'external tests require' "$w/deny"
test ! -e "$w/unit-denied"

# Build and run without the original files or a Go executable on PATH.
rm -rf "$g"
mkdir "$w/tools" "$w/home" "$w/home/tmp"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo"   CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
mkdir "$w/rust/src/bin"
probe="$w/rust/src/bin/ordinary.rs"
printf 'use go2rust_output::%s as core;\nfn main(){ assert_eq!(core::g_Public(8),23); }\n' "$group" >"$probe"
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native test --offline --locked --lib "${args[@]}" >"$w/tests-$mode"
 grep -Fq 'g_TestInside ... ok' "$w/tests-$mode"
 grep -Fq 'g_TestOutside ... ok' "$w/tests-$mode"
 grep -Fq '2 passed; 0 failed' "$w/tests-$mode"
 native run --offline --locked --quiet --bin ordinary "${args[@]}"
done
printf 'use go2rust_output::%s as core;\nfn main(){ let _ = core::g_VisibleToExternalTests; let _ = core::g_VisibleDuringTests(); }\n' "$group" >"$probe"
if native check --offline --locked --bin ordinary >"$w/private" 2>&1; then exit 1; fi
grep -Fq 'cannot find value `g_VisibleToExternalTests`' "$w/private"
grep -Fq 'cannot find function `g_VisibleDuringTests`' "$w/private"
rm "$probe"
for leaf in core/export_test core/public_test externalonly/external internalonly/internal transitive/number; do
 path="$w/rust/src/ported/$leaf.rs"
 cp "$path" "$w/clean.rs"
 printf '\ncompile_error!("test-only dependency poison");\n' >>"$path"
 native build --offline --locked --lib
 if native test --offline --locked --lib >"$w/test-poison" 2>&1; then exit 1; fi
 grep -Fq 'test-only dependency poison' "$w/test-poison"
 mv "$w/clean.rs" "$path"
done
echo 'PASS: exact stock utf16 graph advances to its independent testenv gate; mixed fixture passes natively with strict test-only visibility and rebuilt-dependency refusal'
