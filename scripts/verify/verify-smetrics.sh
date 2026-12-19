#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ $# == 0 ]]; then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -- "$c")
u="$d/upstream/smetrics-39c47d93"; p="$d/oracle/smetrics"
(cd "$u"; sha256sum -c SHA256SUMS)
python3 -I - "$u" <<'PY'
import hashlib,sys
from pathlib import Path
u=Path(sys.argv[1])
known={}
for line in (u/'GIT-BLOBS').read_text().splitlines():
    sha, mode, rel=line.split()
    assert rel not in known
    known[rel]=(sha,mode)
assert len(known)==19
assert set(known)=={'.travis.yml','LICENSE','README.md','go.mod','tests/Makefile',
    'doc.go','hamming.go','jaro-winkler.go','jaro.go','soundex.go','ukkonen.go','wagner-fischer.go',
    'tests/testcases.go','tests/hamming_test.go','tests/jaro-winkler_test.go','tests/jaro_test.go',
    'tests/soundex_test.go','tests/ukkonen_test.go','tests/wagner-fischer_test.go'}
assert set(f.relative_to(u).as_posix() for f in u.rglob('*') if f.is_file())==set(known)|{'GIT-BLOBS','SHA256SUMS'}
def oid(kind,data):
    return hashlib.sha1(kind+b' '+str(len(data)).encode()+b'\0'+data).digest()
def tree(f):
    rows={}
    if f==u:
        # Canonical docs subtree consists only of PDFs, not Go inputs.
        rows['docs/']=b'40000 docs\0'+bytes.fromhex('b194fd11dab803e0cd8fc6952d9387e14015ad40')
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
assert tree(u).hex()=='1d0d0eb936ae80ba6d938d93a3f2616276414e6b'
PY
translate() {
 "$c" translate --source "$1" --package "$2" --tests "$3" --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$4"
}
cp -a "$u" "$w/source"
(cd "$w/source"; go test -p 1 -count=1 -v -gcflags=all=-d=variablemakethreshold=0 ./tests) > "$w/go-test.log"
for pair in test:./tests:unit-examples prod:.:omit; do
 IFS=: read -r key pkg mode <<< "$pair"
 for stage in rust twin; do translate "$w/source" "$pkg" "$mode" "$w/$key-$stage"; done
 diff -rq "$w/$key-rust" "$w/$key-twin"
done
diff -rq "$d/generated/smetrics-index-range" "$w/test-rust"
translate "$w/source" ./tests include "$w/default-rust"
diff -rq "$w/test-rust/src/ported" "$w/default-rust/src/ported"
python3 -I - "$w" <<'PY'
from pathlib import Path
import hashlib,json,sys
w=Path(sys.argv[1]);src=w/'source'
pairs={'TestHamming':'hamming','TestHammingError':'hamming','TestJaroWinkler':'jaro-winkler','TestJaro':'jaro',
       'TestSoundex':'soundex','TestUkkonen':'ukkonen','TestWagnerFischer':'wagner-fischer'}
for key in ('test','prod'):
    r=w/(key+'-rust')
    m=json.loads((r/'go2rust-manifest.json').read_text())
    exp={f.relative_to(src).as_posix() for f in (src.rglob('*.go') if key=='test' else src.glob('*.go'))}
    assert {x['go'] for x in m['files']}==exp and not m['not_selected']
    assert len(m['files'])==(14 if key=='test' else 7)
    for x in m['files']:
        assert hashlib.sha256((src/x['go']).read_bytes()).hexdigest()==x['sha256']
        assert (r/x['rust']).is_file()
        assert x['role']==('test' if x['go'].endswith('_test.go') else 'production')
    assert not list(r.rglob('*.go'))
roots=json.loads((w/'test-rust'/'go2rust-test-selection.json').read_text())['roots']
assert {(x['kind'],x['name'],x['go']) for x in roots}=={('unit',name,f'tests/{file}_test.go') for name,file in pairs.items()}
assert len(roots)==7 and all(x['selected'] for x in roots)
default=json.loads((w/'default-rust'/'go2rust-manifest.json').read_text())
units=json.loads((w/'test-rust'/'go2rust-manifest.json').read_text())
assert default['files']==units['files'] and not default['not_selected']
all_pass={(x.split()[2]) for x in (w/'go-test.log').read_text().splitlines() if x.startswith('--- PASS: ')}
assert all_pass==set(pairs)
PY
mkdir -p "$w/source/cmd/probe" "$w/prod-rust/src/bin"
cp "$p/probe.go.in" "$w/source/cmd/probe/main.go"
cp "$p/probe.rs.in" "$w/prod-rust/src/bin/probe.rs"
(cd "$w/source"; go build -p 1 -trimpath -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-probe" ./cmd/probe)
python3 -I "$p/cases.py" "$w/input"
timeout 25s "$w/go-probe" < "$w/input" > "$w/go-result"
[[ "$(wc -l < "$w/go-result")" == 4096 ]]
printf '%s\n' '3b7e5c737b2ea834e3129897a2944a725e787d011c7473767319ba38deb732bd  go-result' | (cd "$w"; sha256sum -c)
rm -rf -- "$w/source"
sys="$(rustc --print sysroot)/bin"; mkdir "$w/tools" "$w/home"
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
if PATH="$w/tools" command -v go >/dev/null;then exit 1;fi
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags=(--release);fi
 native test --manifest-path "$w/test-rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/$profile-original.log"
 [[ "$(grep -c 'g_Test.* ... ok' "$w/$profile-original.log")" == 7 ]]
 native test --manifest-path "$w/default-rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/$profile-default.log"
 [[ "$(grep -c 'g_Test.* ... ok' "$w/$profile-default.log")" == 7 ]]
 timeout 25s env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --manifest-path "$w/prod-rust/Cargo.toml" --offline --locked --quiet --bin probe "${flags[@]}" < "$w/input" > "$w/$profile-result"
 cmp "$w/go-result" "$w/$profile-result"
done
mkdir "$w/control"
printf '%s\n' 'module replay.local/pointerrows' '' 'go 1.26.3' > "$w/control/go.mod"
cat > "$w/control/p.go" <<'GO'
package pointerrows
type row struct{ Number float64; Title string }
var table=[]*row{{1.25,"first"}, {Title:"second"}}
func EchoTable(table string) string {return table}
GO
cat > "$w/control/p_test.go" <<'GO'
package pointerrows
import ("math"; "testing")
func TestPositive(t *testing.T){
	addresses:=0
	total:=0.0
	for i,v:=range (table){
		addresses += i
		total += (v).Number
		if i==1 && v.Title!="second" {t.Fatal("title")}
	}
	total++
	total--
	if addresses!=1 || total!=1.25 || EchoTable("same file")!="same file" {t.Fatal("iteration")}
	f:=0.0
	f--
	if f!=-1 {t.Fatal("decrement")}
	big:=float64(9007199254740992)
	big++
	if big!=float64(9007199254740992) {t.Fatal("round to even")}
	inf:=math.Inf(1)
	inf--
	if inf!=math.Inf(1) {t.Fatal("infinity")}
}
GO
(cd "$w/control";go test -p 1 -count=1 .) > "$w/control.go.log"
translate "$w/control" . unit-examples "$w/control-rust"
for profile in debug release;do
 flags=(); if [[ "$profile" == release ]];then flags=(--release);fi
 native test --manifest-path "$w/control-rust/Cargo.toml" --locked --offline --lib "${flags[@]}" > "$w/control.$profile.log"
 grep -Fq 'g_TestPositive ... ok' "$w/control.$profile.log"
done
cp "$w/control/p.go" "$w/positive.go"
negative() {
 local name=$1 detail=$2 rc=0
 translate "$w/control" . unit-examples "$w/negative-$name" > "$w/negative-$name.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/negative-$name" && ! -L "$w/negative-$name" ]]
 grep -Fq -- "$detail" "$w/negative-$name.log"
}
reject_row() {
 printf 'package pointerrows\nimport "testing"\nfunc TestBad(t *testing.T){ for _,r:=range table { %s } }\n' "$2" > "$w/control/p_test.go"
 negative "$1" 'non-scalar or named type: *'
}
reject_row write 'r.Number++'
reject_row field-address '_ = &r.Title'
reject_row identity 'if r==nil {t.Fatal("nil")}'
reject_row value-escape 'var x *row; x=r; if x==nil {t.Fatal("nil")}'
reject_row closure 't.Run("copy",func(t *testing.T){if r.Title=="" {t.Fatal("empty")}})'
cp "$w/positive.go" "$w/control/p.go"
echo 'func ReadFirst() float64{for _,r:=range table{return r.Number};return 0}' >> "$w/control/p.go"
reject_row production 'if r.Number==0 {t.Log("zero")}'
sed 's/{1.25,"first"}/nil/' "$w/positive.go" > "$w/control/p.go"
reject_row nil-row 'if r.Number==0 {t.Log("zero")}'
cat > "$w/control/p.go" <<'GO'
package pointerrows
type Named float64
func Run(f Named) Named {f++;return f}
GO
cat > "$w/control/p_test.go" <<'GO'
package pointerrows
import "testing"
func TestBad(t *testing.T){if Run(1)!=2{t.Fatal("step")}}
GO
negative named-step 'binary64 increment requires a plain builtin float64 local'
cat > "$w/control/p.go" <<'GO'
package pointerrows
var f float64
func Run() float64 {f++;return f}
GO
cat > "$w/control/p_test.go" <<'GO'
package pointerrows
import "testing"
func TestBad(t *testing.T){if Run()!=1{t.Fatal("step")}}
GO
negative global-step 'binary64 increment requires a plain builtin float64 local'
cat > "$w/control/p.go" <<'GO'
package pointerrows
func Step(f float64) float64 {f++;return f}
func Eff(v []int) int {v[0]=9;return 3}
func Mixed(d int,v []int)int{return 10/d+Eff(v)}
func Run() int {return 1}
GO
negative order 'fixture projection or binary64 step graph mixes calls with potentially trapping operands'
cat > "$w/control/p.go" <<'GO'
package pointerrows
func Run() int {f:=1.0;f++;return int(f)}
//go:noinline
func Capacity(s string) int {b:=[]byte(s);b[0]=3;return cap(b)}
GO
negative capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
cat > "$w/control/p.go" <<'GO'
package pointerrows
func step[T ~float64](x T) T {x++;return x}
func Step(x float64) float64 {return step(x)}
func Eff(v []int) int {v[0]=9;return 3}
func Mixed(d int,v []int)int{return 10/d+Eff(v)}
func Run() int {return 1}
GO
# The original Go graph remains valid. In a generic specialization, the
# substituted leaf must not open this graph without a raw-AST order proof.
(cd "$w/control"; go test -p 1 -count=1 .) > "$w/generic-order.go.log"
negative generic-step 'binary64 increment is not admitted inside generic specializations'
python3 -I - "$w/test-rust/src/ported/jaro.rs" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1]); s=p.read_text()
i=s.index('pub fn g_Jaro(')
j=s.index('-> f64 {',i)+len('-> f64 {')
p.write_text(s[:j]+'\nreturn 0.0f64;\n'+s[j:])
PY
rc=0
native test --manifest-path "$w/test-rust/Cargo.toml" --offline --locked --lib > "$w/mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
# Translated Go diagnostics write directly to stdout, delaying Rust's status
# marker. Check the failed-test listing and the run summary independently.
grep -Eq '^    [^[:space:]]+::g_TestJaro$' "$w/mutant.log"
grep -Eq '^test result: FAILED\. [0-9]+ passed; [1-9][0-9]* failed;' "$w/mutant.log"
grep -Eq '^    [^[:space:]]+::g_TestJaroWinkler$' "$w/mutant.log"
if [[ -n ${SMETRICS_REPLAY_OUT:-} ]]; then
 parent=$(cd -- "$(dirname -- "$SMETRICS_REPLAY_OUT")" && pwd -P)
 out="$parent/$(basename -- "$SMETRICS_REPLAY_OUT")"
 [[ ! -e "$out" && ! -L "$out" ]]
 stage=$(mktemp -d "$parent/.smetrics-proof.XXXXXXXX")
 trap 'rm -rf -- "$w" "$stage"' EXIT
 cp -a "$w/test-twin" "$stage/generated-rust-tests"
 cp -a "$w/prod-twin" "$stage/generated-rust-production"
 cp -a "$u" "$stage/upstream-go"
 cp "$w/"*.log "$stage/"
 (cd "$w"; sha256sum go-result) > "$stage/RESULT-SHA256SUMS"
 mv -nT "$stage" "$out"
 [[ ! -e "$stage" ]]
fi
echo 'PASS: original smetrics source + 7 unchanged native tests; 4096 all-API rows/profile; exact atomically refused shapes; original-test mutant caught'
