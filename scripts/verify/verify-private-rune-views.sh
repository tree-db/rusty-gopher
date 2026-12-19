#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/gopher"}
if [[ $# -eq 0 ]]; then (cd -- "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
u="$d/upstream/levenshtein-v120"
oracle="$d/oracle/levenshtein-v120"
(cd -- "$u"; sha256sum -c SHA256SUMS)
python3 -I - "$u" <<'PY'
from pathlib import Path
import hashlib, sys
p=Path(sys.argv[1])
def digest(kind,data):
    return hashlib.sha1(kind.encode()+b' '+str(len(data)).encode()+b'\0'+data).hexdigest()
rows=[(mode,sha,name) for mode,sha,name in map(str.split,(p/'CANONICAL-ROOT').read_text().splitlines())]
assert {name for mode,_,name in rows if name.endswith('.go')} == {'levenshtein.go','levenshtein_test.go'}
assert {f.name for f in p.glob('*.go')} == {'levenshtein.go','levenshtein_test.go'}
payload=bytearray()
for mode,sha,name in sorted(rows,key=lambda r:r[2]+('/' if r[0]=='040000' else '')):
    if mode=='100644':
        assert digest('blob',(p/name).read_bytes())==sha, name
    payload.extend(mode.lstrip('0').encode()+b' '+name.encode()+b'\0'+bytes.fromhex(sha))
assert digest('tree',payload)=='f37948d236f095ea37cb0faedd8253430c9d2a6d'
for name,sha in {
 'vendor/github.com/arbovm/levenshtein/levenshtein.go':'7cccfe43201ff0d241670131bacfe3b7102e727c',
 'vendor/github.com/arbovm/levenshtein/LICENSE':'7474a3bd807f2a24e030dffd31d4f66843c1b37b',
 'vendor/github.com/dgryski/trifles/leven/leven.go':'08ae6d4a48277c4b35d9c2657a69c99815d8d70b',
 'vendor/github.com/dgryski/trifles/LICENSE':'f35c67b9a2f1459000ba94d6a7ade0c7f21b29bc',
}.items():
    assert digest('blob',(p/name).read_bytes())==sha, name
PY
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
cp -a -- "$u" "$w/go"
(cd -- "$w/go"; go test -p 1 "$flag" -count=1 -v .) > "$w/original-go.log"
[[ $(grep -c '^--- PASS:' "$w/original-go.log") == 2 ]]
grep -F -- '--- PASS: TestSanity ' "$w/original-go.log"
grep -F -- '--- PASS: TestUnicode ' "$w/original-go.log"
translate() {
 "$c" translate --source "$1" --package . --tests "$2" --append-profile "$profile" --postprocess none --out "$3"
}
refuse() {
 local src=$1 mode=$2 out=$3 why=$4 rc=0
 translate "$src" "$mode" "$w/$out" > "$w/$out.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/$out" && ! -L "$w/$out" ]]
 grep -F "$why" "$w/$out.log"
}
translate "$w/go" omit "$w/rust"
translate "$w/go" omit "$w/twin"
diff -rq "$w/rust" "$w/twin"
refuse "$w/go" unit-examples unqualified-tests 'not in source module: github.com/arbovm/levenshtein'
python3 -I - "$w" <<'PY'
from pathlib import Path
import hashlib, json, sys
w=Path(sys.argv[1])
f=json.loads((w/'twin/go2rust-manifest.json').read_text())['files']
assert len(f)==1
assert (f[0]['go'],f[0]['role'],f[0]['rust'])==('levenshtein.go','production','src/ported/levenshtein.rs')
assert f[0]['sha256']==hashlib.sha256((w/'go/levenshtein.go').read_bytes()).hexdigest()
assert not list((w/'twin').rglob('*.go'))
assert (w/'twin/src/ported/levenshtein.rs').read_text().count('_g_view_host.view(')>=4
PY
mkdir -p "$w/go/cmd/probe" "$w/rust/src/bin"
cp -- "$oracle/probe.go.in" "$w/go/cmd/probe/main.go"
pkg=$(python3 -I -c "import hashlib; print('p_'+hashlib.sha256(b'github.com/agnivade/levenshtein').hexdigest()[:16])")
sed "s/__PACKAGE__/$pkg/" "$oracle/probe.rs.in" > "$w/rust/src/bin/probe.rs"
(cd -- "$w/go"; go build -p 1 "$flag" -trimpath -buildvcs=false -o "$w/go-probe" ./cmd/probe)
python3 -I "$oracle/cases.py" "$w/tape"
"$w/go-probe" <"$w/tape" >"$w/go-output"
[[ $(wc -l < "$w/go-output") == 4096 ]]
[[ $(sha256sum "$w/go-output" | cut -d' ' -f1) == 380e3692f61f59dae4644acbf073c06a210485c1174e457fe29dd84a780399c6 ]]

# Input witness modules are independent of upstream; no upstream Go source
# is rewritten, neither here nor in the Rust oracle.
for x in bounded cap arbitrary rebind other capclone triple; do
 mkdir "$w/$x"
 printf 'module example.invalid/rune-%s\n\ngo 1.26\n' "$x" > "$w/$x/go.mod"
done
cat > "$w/bounded/view.go" <<'GO'
package p
func View(s string) int {
	a := []rune(s)
	b := a[:len(a)]
	c := b[1:]
	for i := 0; i < len(c); i++ {
		if i > 0 { c = c[:len(c)-i]; break }
	}
	q := c[:len(c)-1]
	return 100*len(q)+int(q[0])
}
GO
cat > "$w/bounded/view_test.go" <<'GO'
package p
import "testing"
func TestView(t *testing.T) {
	if View("zé中🙂")!=333 { t.Fatal("wrong live view") }
}
GO
cat > "$w/cap/view.go" <<'GO'
package p
//go:noinline
func View(s string) int {
	a := []rune(s)
	q := a[:len(a)+1]
	return len(q)
}
GO
cat > "$w/cap/view_test.go" <<'GO'
package p
import "testing"
func TestActualGoCapacity(t *testing.T) {
	if View("abc")!=4 { t.Fatal("Go stack extent was not visible") }
}
GO
cat > "$w/arbitrary/view.go" <<'GO'
package p
func View(s string, n int) int {
	a := []rune(s)
	q := a[:len(a)-n]
	return len(q)
}
GO
cat > "$w/rebind/view.go" <<'GO'
package p
func View(s string) int {
	a := []rune(s)
	for i:=0; i<len(a); i++ {
		i=-1
		a=a[:len(a)-i]
		break
	}
	return len(a)
}
GO
cat > "$w/other/view.go" <<'GO'
package p
func View(s,t string) int {
	a := []rune(s)
	b := []rune(t)
	q := a[:len(b)]
	return len(q)
}
GO
cat > "$w/capclone/view.go" <<'GO'
package p
func View(s string) int {
	a := []rune(s)
	b := a[1:]
	return cap(b)
}
GO
cat > "$w/triple/view.go" <<'GO'
package p
func View(s string) int {
	a := []rune(s)
	b := a[1:len(a):len(a)]
	return len(b)
}
GO
for x in bounded cap arbitrary rebind other capclone triple; do
 (cd "$w/$x"; go test -p 1 "$flag" -count=1 .)
done
translate "$w/bounded" unit-examples "$w/bounded-native"
for x in cap arbitrary rebind other capclone triple; do
 refuse "$w/$x" omit "rust-$x" 'string to []rune requires local contents-only uses'
done

sys="$(rustc --print sysroot)/bin"
mkdir "$w/tools" "$w/home"
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go unexpectedly on native PATH' >&2; exit 1; fi
rm -rf -- "$w/go" "$w/bounded" "$w/cap" "$w/arbitrary" "$w/rebind" "$w/other" "$w/capclone" "$w/triple"
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for cfg in debug release; do
 opts=(); [[ $cfg != release ]] || opts=(--release)
 native test --manifest-path "$w/bounded-native/Cargo.toml" --offline --locked --lib "${opts[@]}" >"$w/view-$cfg.log"
 grep -F 'g_TestView ... ok' "$w/view-$cfg.log"
 native run --manifest-path "$w/rust/Cargo.toml" --offline --locked --quiet --bin probe "${opts[@]}" <"$w/tape" >"$w/rust-$cfg"
 cmp "$w/go-output" "$w/rust-$cfg"
done
python3 -I - "$w/rust/src/ported/levenshtein.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
needle='g_s1 = {let _g_view_host = &((g_s1).clone()); let _g_view_bound0 = g_i;'
assert s.count(needle)==1
p.write_text(s.replace(needle,needle.replace('= g_i;', '= 0i64;')))
PY
native run --manifest-path "$w/rust/Cargo.toml" --offline --locked --quiet --bin probe <"$w/tape" >"$w/mutant"
rc=0
cmp -s "$w/go-output" "$w/mutant" || rc=$?
[[ $rc == 1 ]]
if [[ -n ${RUNE_VIEW_EVIDENCE:-} ]]; then
 parent=$(cd -- "$(dirname -- "$RUNE_VIEW_EVIDENCE")" && pwd -P)
 out="$parent/$(basename -- "$RUNE_VIEW_EVIDENCE")"
 [[ ! -e "$out" && ! -L "$out" ]]
 stage=$(mktemp -d "$parent/.rune-view-proof.XXXXXXXX")
 trap 'rm -rf -- "$w" "$stage"' EXIT
 cp -a "$u" "$stage/upstream-go"
 cp -a "$w/twin" "$stage/generated-rust"
 cp "$w/"{original-go,unqualified-tests,view-debug,view-release}.log "$stage/"
 mv -nT "$stage" "$out"
 [[ ! -e "$stage" ]]
fi
echo 'PASS: original v1.2.0 production, 4096 exact Go-free Rust comparisons per profile, live view and six capability refusals, and mutation detection; this verifier runs upstream v1.2 unit tests in Go'
