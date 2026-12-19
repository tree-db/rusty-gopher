#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
if [[ -n ${PWL_REPLAY_OUT:-} ]]; then
 parent=$(cd -- "$(dirname -- "$PWL_REPLAY_OUT")" && pwd -P)
 out="$parent/$(basename -- "$PWL_REPLAY_OUT")"
 if [[ -e "$out" || -L "$out" ]]; then
  printf 'proof output already exists: %s\n' "$out" >&2
  exit 2
 fi
fi
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ $# -eq 0 ]]; then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -- "$c")
# Verify and export the same pristine source snapshot. The Go probe is
# added only to a separate working copy, never to this snapshot.
u="$w/upstream-pristine"; p="$d/oracle/piecewiselinear"
cp -a -- "$d/upstream/go-piecewiselinear-4258271" "$u"
python3 -I - "$u" <<'PY'
import hashlib
from pathlib import Path
import sys
u=Path(sys.argv[1])
assert u.is_dir() and not u.is_symlink()
assert all(not f.is_symlink() and (f.is_dir() or f.is_file()) for f in u.rglob('*'))
known={}
for line in (u/'GIT-BLOBS').read_text().splitlines():
    sha, mode, rel=line.split()
    assert rel not in known
    known[rel]=(sha,mode)
assert set(known)=={'.github/workflows/build.yml','LICENSE','README.md','go.mod',
                    'piecewiselinear.go','piecewiselinear_test.go','span.go'}
assert set(f.relative_to(u).as_posix() for f in u.rglob('*') if f.is_file())==set(known)|{'GIT-BLOBS','SHA256SUMS'}
def oid(kind,data):
    return hashlib.sha1(kind+b' '+str(len(data)).encode()+b'\0'+data).digest()
def tree(f):
    rows={}
    for child in f.iterdir():
        rel=child.relative_to(u).as_posix()
        if child.is_dir():
            rows[child.name+'/']=b'40000 '+child.name.encode()+b'\0'+tree(child)
        elif rel in known:
            sha,mode=known[rel]
            blob=oid(b'blob',child.read_bytes())
            assert blob.hex()==sha
            rows[child.name]=mode.encode()+b' '+child.name.encode()+b'\0'+blob
    return oid(b'tree',b''.join(rows[k] for k in sorted(rows)))
assert tree(u).hex()=='8289ddaa8398cdc795cf2ecac37408928e5fbc65'
PY
(cd "$u"; sha256sum -c SHA256SUMS)
translate() { "$c" translate --source "$1" --package . --tests "${3:-unit-examples}" --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$2"; }
cp -a "$u" "$w/source"
(cd "$w/source"; go test -p 1 -count=1 -v -gcflags=all=-d=variablemakethreshold=0 .) > "$w/go-test.log"
[[ "$(grep -c '^--- PASS: TestFunction_' "$w/go-test.log")" == 4 ]]
[[ "$(grep -c '^    --- PASS: TestFunction_' "$w/go-test.log")" == 32 ]]
grep -Fq -- '--- PASS: Example' "$w/go-test.log"
for g in rust twin; do translate "$w/source" "$w/$g"; done
diff -rq "$w/rust" "$w/twin"
translate "$w/source" "$w/default-rust" include
diff -rq "$w/rust/src" "$w/default-rust/src"
cmp "$w/rust/go2rust-manifest.json" "$w/default-rust/go2rust-manifest.json"
python3 -I - "$w" <<'PY'
from pathlib import Path
import hashlib,json,sys
w=Path(sys.argv[1]); r=w/'rust'
m=json.loads((r/'go2rust-manifest.json').read_text())
assert {(x['go'],x['role']) for x in m['files']}=={('piecewiselinear.go','production'),('span.go','production'),('piecewiselinear_test.go','test')}
assert len(m['files'])==3 and not m['not_selected']
for f in m['files']:
    assert hashlib.sha256((w/'source'/f['go']).read_bytes()).hexdigest()==f['sha256']
    assert (r/f['rust']).is_file()
roots=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
assert {(x['kind'],x['name']) for x in roots}=={('example','Example'),('unit','TestFunction_Area'),('unit','TestFunction_AreaUpTo'),('unit','TestFunction_At'),('unit','TestFunction_IsInterpolatedAt')}
assert len(roots)==5 and all(x['selected'] for x in roots)
assert not list(r.rglob('*.go'))
PY
mkdir -p "$w/source/cmd/probe" "$w/rust/src/bin"
cp "$p/probe.go.in" "$w/source/cmd/probe/main.go"
cp "$p/probe.rs.in" "$w/rust/src/bin/probe.rs"
cat "$p/render.rs.in" >> "$w/rust/src/lib.rs"
(cd "$w/source"; go build -p 1 -trimpath -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-probe" ./cmd/probe)
python3 -I "$p/cases.py" "$w"
"$w/go-probe" < "$w/api.inputs" > "$w/go-api.result"
"$w/go-probe" decimal < "$w/decimal.inputs" > "$w/go-decimal.result"
[[ "$(wc -l < "$w/go-api.result")" == 8192 ]]
[[ "$(wc -l < "$w/go-decimal.result")" == 131072 ]]
mkdir -p "$w/edge"
echo 'module replay.local/edge' > "$w/edge/go.mod"
cat >> "$w/edge/go.mod" <<'GO'

go 1.26.3
GO
cat > "$w/edge/p.go" <<'GO'
package edge
GO
cat > "$w/edge/p_test.go" <<'GO'
package edge
import ("fmt"; "math")
func field(c []int,i int,f float64) float64 {
	c[0]=c[0]*10+i
	return f
}
func bumpScalar(x *float64) float64 {
	*x = 2
	return 2
}
func Example() {
	a := []int{0}
	zero:=0.0
	fmt.Println("x",field(a,1,1e6),false,field(a,2,1e-5),17)
	calls := a[0]
	fmt.Println(calls,-zero, math.Inf(1),math.Inf(-1),zero/zero,"end")
	fmt.Println(0.0001,1e-5,999999.0,1e6,1e-323,0x1.6f79a7c7cb852p+46)
	x := 1.0
	y := bumpScalar(&x)
	fmt.Println(x,y)
	// Output:
	// x 1e+06 false 1e-05 17
	// 12 -0 +Inf -Inf NaN end
	// 0.0001 1e-05 999999 1e+06 1e-323 1.0101081833136128e+14
	// 2 2
}
GO
(cd "$w/edge"; go test -p 1 -count=1 -v .) > "$w/edge-go.log"
translate "$w/edge" "$w/edge-rust"
sys="$(rustc --print sysroot)/bin"
mkdir "$w/tools" "$w/home"
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
rm -rf -- "$w/source" "$w/edge"
native() { env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 PWL_DECIMAL_DIR="$w" RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
 native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/rust-$profile-test.log"
 [[ "$(grep -Ec 'g_(TestFunction_[[:alnum:]]+|Example) \.\.\. ok' "$w/rust-$profile-test.log")" == 5 ]]
 grep -Fq 'independent_decimal_corpus ... ok' "$w/rust-$profile-test.log"
 cmp "$w/go-decimal.result" "$w/rust-decimal.result"
 native test --manifest-path "$w/edge-rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/edge-$profile-test.log"
 grep -Fq 'g_Example ... ok' "$w/edge-$profile-test.log"
 native run --manifest-path "$w/rust/Cargo.toml" --offline --locked --quiet --bin probe "${flags[@]}" < "$w/api.inputs" > "$w/rust-api.result"
 cmp "$w/go-api.result" "$w/rust-api.result"
done
printf '%s\n' \
 'f94e643ac15122bf8cd6a6298c5e11233f2d7eb37be663d39c18ef56ee864c70  go-api.result' \
 'c484f93bccbe6cf58d24d58e4d7aced35174f366787091d4995c3376d0deb9a0  go-decimal.result' \
 | (cd "$w"; sha256sum -c)
mkdir -p "$w/negative"
printf 'module replay.local/negative\n\ngo 1.26.3\n' > "$w/negative/go.mod"
negative() {
 local name=$1 detail=$2 mode=${3:-unit-examples} rc=0
 translate "$w/negative" "$w/negative-$name" "$mode" > "$w/negative-$name.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/negative-$name" && ! -L "$w/negative-$name" ]]
 grep -Fq -- "$detail" "$w/negative-$name.log"
}
cat > "$w/negative/p.go" <<'GO'
package negative
import "fmt"
func Run() { fmt.Println(1.25) }
GO
negative production 'Go binary64 formatting not lowered' omit
cat > "$w/negative/p.go" <<'GO'
package negative
GO
cat > "$w/negative/p_test.go" <<'GO'
package negative
import "fmt"
type Named float64
func Example() {
	fmt.Println(1.25,Named(2))
	// Output:
	// 1.25 2
}
GO
negative named 'Example float fmt.Println accepts only builtin binary64'
cat > "$w/negative/p_test.go" <<'GO'
package negative
import "fmt"
func Example() {
	n,_:=fmt.Println(1.25)
	fmt.Println(n)
	// Output:
	// 1.25
	// 5
}
GO
negative result 'Go binary64 formatting not lowered'
cat > "$w/negative/p_test.go" <<'GO'
package negative
import "fmt"
func call() float64 { return 1.25 }
func Example() {
	a:=0
	fmt.Println(1/a,call())
	// Output:
	// unreachable
}
GO
negative operand-order 'arguments mix calls with potentially trapping operands'
cat > "$w/negative/p_test.go" <<'GO'
package negative
import "fmt"
func bump(x *float64) float64 { *x = 2; return 2 }
func Example() {
	x := 1.0
	fmt.Println(x,bump(&x))
	// Output:
	// 2 2
}
GO
# The plain x read is not ordered ahead of the mutating call in Go.
# Its observed output must agree in ordinary and non-inlined Go builds.
(cd "$w/negative"; go test -p 1 -count=1 -run '^Example$' -v .;
 go test -p 1 -count=1 -gcflags=-l -run '^Example$' -v .) > "$w/alias-go.log"
[[ "$(grep -c '^--- PASS: Example ' "$w/alias-go.log")" == 2 ]]
negative scalar-alias 'separate a map, pointer or slice read from sibling calls into separate statements'
rc=0
"$c" translate --source "$w/negative" --package . --tests unit-examples --postprocess none --out "$w/negative-scalar-alias-default" > "$w/negative-scalar-alias-default.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/negative-scalar-alias-default" && ! -L "$w/negative-scalar-alias-default" ]]
grep -Fq 'separate a map, pointer or slice read from sibling calls into separate statements' "$w/negative-scalar-alias-default.log"
python3 -I - "$w/rust/src/ported/piecewiselinear.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
i=s.index('pub fn g_At(')
j=s.index('-> f64 {',i)+len('-> f64 {')
p.write_text(s[:j]+'\nreturn 0.0f64;\n'+s[j:])
PY
rc=0
native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib > "$w/mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -Fq 'g_Example ... FAILED' "$w/mutant.log"
grep -Fq 'g_TestFunction_At ... FAILED' "$w/mutant.log"
if [[ -n ${PWL_REPLAY_OUT:-} ]]; then
 stage=$(mktemp -d "$parent/.pwl-proof.XXXXXXXX")
 trap 'rm -rf -- "$w" "$stage"' EXIT
 cp -a "$w/twin" "$stage/generated-rust"
 cp -a "$u" "$stage/upstream-go"
 cp "$w"/{go-test,edge-go,edge-debug-test,edge-release-test,alias-go,rust-debug-test,rust-release-test,mutant}.log "$stage/"
 cp "$w"/negative-*.log "$stage/"
 (cd "$w"; sha256sum go-api.result go-decimal.result) > "$stage/RESULT-SHA256SUMS"
 # The early check is only an optimization; the final commit must still
 # refuse a destination created while the replay was running.
 mv -nT -- "$stage" "$out"
 if [[ -e "$stage" || -L "$stage" ]]; then
  printf 'proof output already exists: %s\n' "$out" >&2
  exit 2
 fi
fi
echo 'PASS: unchanged interpolation package; 4 units / 32 subtests + original Example; 8192 API rows and 131072 exact decimal rows per profile; independent scope controls, scalar alias order and original-test mutant'
