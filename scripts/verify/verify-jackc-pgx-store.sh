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
src="$d/upstream/jackc-pgx-pgio-e2af963"
p="$d/oracle/jackc-pgx-store"
u="$w/verified-pristine"
cp -a "$src" "$u"
[[ -z "$(find "$u" ! -type f ! -type d -print -quit)" ]]
(cd "$u"; sha256sum -c SHA256SUMS)
while read -r sha f; do [[ "$(git hash-object "$u/$f")" == "$sha" ]]; done < "$u/GIT-BLOBS"
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
cp -a "$u" "$w/upstream"
translate(){
 "$c" translate --source "$w/upstream" --package ./internal/pgio --append-profile "$profile" --postprocess none "$@"
}
(cd "$w/upstream"; go test -p 1 "$flag" -count=1 -v ./internal/pgio) > "$w/upstream-go-test.log"
for gen in a b;do
 translate --tests omit --out "$w/prod-$gen"
 translate --tests unit --test-file write_test.go --out "$w/write-$gen"
 translate --tests unit --test-file read_test.go --test-file write_test.go --out "$w/all-$gen"
done
diff -rq "$w/prod-a" "$w/prod-b"
diff -rq "$w/write-a" "$w/write-b"
diff -rq "$w/all-a" "$w/all-b"
# Compare the whole committed crate except Cargo's root-local build output.
mkdir "$w/golden"
(cd "$d/generated/jackc-pgx-pgio-all" && tar --anchored --exclude=./target -cf - .) | tar -xf - -C "$w/golden"
diff -rq "$w/all-a" "$w/golden"
rc=0
translate --tests unit --test-file read_test.go --out "$w/read-only-refusal" > "$w/read-only-init-frontier.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/read-only-refusal" && ! -L "$w/read-only-refusal" ]]
grep -Fq '"path":"internal/pgio/write_test.go","line":4' "$w/read-only-init-frontier.log"
grep -Fq 'omitted-only test import may initialize a package' "$w/read-only-init-frontier.log"
python3 -I - "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
w=Path(sys.argv[1]);u=w/'upstream'
dir='internal/pgio/'
prod={dir+f+'.go' for f in ('doc','read','write')}
all_go=prod|{dir+'read_test.go',dir+'write_test.go'}
assert {f.relative_to(u).as_posix() for f in u.rglob('*.go')}==all_go
blobs={line.split()[1] for line in (u/'GIT-BLOBS').read_text().splitlines()}
assert blobs==all_go|{'LICENSE','go.mod','go.sum'}
assert {f.relative_to(u).as_posix() for f in u.rglob('*') if f.is_file()}==blobs|{'SHA256SUMS','GIT-BLOBS','SOURCE.md'}
for key in ('prod','write','all'):
    r=w/(key+'-a')
    m=json.loads((r/'go2rust-manifest.json').read_text())
    include=all_go if key=='all' else prod|({dir+'write_test.go'} if key=='write' else set())
    assert len(m['files'])==len(include)=={'all':5,'write':4,'prod':3}[key]
    assert {x['go'] for x in m['files']}==include
    assert not list(r.rglob('*.go'))
    for f in m['files']:
        assert f['role']==('test' if f['go'].endswith('_test.go') else 'production')
        assert hashlib.sha256((u/f['go']).read_bytes()).hexdigest()==f['sha256']
        assert (r/f['rust']).is_file()
expected={name:set(re.findall(r'^func (Test\w+)\(t \*testing\.T\)',(u/(dir+name)).read_text(),re.M))
          for name in ('read_test.go','write_test.go')}
assert (len(expected['read_test.go']),len(expected['write_test.go']))==(14,9)
for subset in ('write','all'):
    m=json.loads((w/(subset+'-a')/'go2rust-test-files.json').read_text())
    assert len(m['files'])==2
    for f in m['files']:
        base=f['go'].split('/')[-1]
        assert f['selected']==(subset=='all' or base=='write_test.go')
        assert {x['name'] for x in f['roots']}==expected[base]
        assert all(x['kind']=='unit' for x in f['roots'])
        assert f['sha256']==hashlib.sha256((u/f['go']).read_bytes()).hexdigest()
go_roots=set(re.findall(r'^--- PASS: (Test\w+)',(w/'upstream-go-test.log').read_text(),re.M))
assert go_roots==set.union(*expected.values())
PY
cp -a "$p/order" "$w/order"
for gen in a b;do
 "$c" translate --source "$w/order" --package . --tests omit --postprocess none --out "$w/order-$gen"
done
diff -rq "$w/order-a" "$w/order-b"
mkdir -p "$w/upstream/cmd/probe" "$w/order/cmd/probe"
cp "$p/wire.go.in" "$w/upstream/cmd/probe/main.go"
cp "$p/order.go.in" "$w/order/cmd/probe/main.go"
(cd "$w/upstream"; go build -p 1 "$flag" -trimpath -buildvcs=false -o "$w/wire-go" ./cmd/probe)
(cd "$w/order"; go build -p 1 "$flag" -trimpath -buildvcs=false -o "$w/order-go" ./cmd/probe)
python3 -I "$p/cases.py" "$w/inputs"
"$w/wire-go" < "$w/inputs" > "$w/wire-expected"
"$w/order-go" > "$w/order-expected"
[[ "$(wc -l < "$w/wire-expected")" == 4096 && "$(wc -l < "$w/order-expected")" == 61 ]]
grep -Fq '0 1 0 string:left [1] 0102030405060708 0/6' "$w/order-expected"
grep -Fq '0 2 0 string:right [12] 63024e0405060708 0/6' "$w/order-expected"
grep -Fq '0 0 0 runtime.boundsError:runtime error: cannot convert slice with length 0 to array or pointer to array with length 4 [12] 63024e0405060708 0/6' "$w/order-expected"
grep -Fq '4 0 0 ok [12] 6302050607080708 4/6' "$w/order-expected"
(cd "$w"; sha256sum -c <<'HASHES'
35e6b1cfeddd1a25cbcb619aa2f6e12631434ba535e2ac19db9d1644d49e1989  wire-expected
b7cf21035933a7c1468f7773a541b694a4a4c01c151952fb96788abd25f09725  order-expected
HASHES
)
# Remove the working Go trees. The native harnesses have only their generated
# crates, and the verified pristine snapshot is reserved for proof export.
rm -rf -- "$w/upstream" "$w/order"
sys="$(rustc --print sysroot)/bin"
mkdir "$w/tools" "$w/home"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native(){
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
install_probe(){
 local crate="$1" src="$2" name
 name=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);$/\1/p' "$crate/src/lib.rs")
 [[ "$name" =~ ^p_[0-9a-f]{16}$ ]]
 mkdir -p "$crate/src/bin"
 sed "s/__PACKAGE__/$name/" "$src" > "$crate/src/bin/probe.rs"
}
install_probe "$w/prod-a" "$p/wire.rs.in"
install_probe "$w/order-a" "$p/order.rs.in"
for profile in debug release;do
 opts=(); if [[ "$profile" == release ]];then opts=(--release);fi
 native test --manifest-path "$w/write-a/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/pgx-original-$profile.log"
 grep -Fq '9 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/pgx-original-$profile.log"
 native test --manifest-path "$w/all-a/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/pgx-all-original-$profile.log"
 grep -Fq '23 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/pgx-all-original-$profile.log"

 native run --manifest-path "$w/prod-a/Cargo.toml" --locked --offline --quiet --bin probe "${opts[@]}" < "$w/inputs" > "$w/wire-$profile"
 native run --manifest-path "$w/order-a/Cargo.toml" --locked --offline --quiet --bin probe "${opts[@]}" < /dev/null > "$w/order-$profile"
 cmp "$w/wire-expected" "$w/wire-$profile"
 cmp "$w/order-expected" "$w/order-$profile"
done

mkdir "$w/control"
cp "$p/order/go.mod" "$w/control/go.mod"
reject(){
 local name="$1" expectation="$2" rc=0
 (cd "$w/control"; go test -p 1 -count=1 .) > "$w/$name-go.log"
 "$c" translate --source "$w/control" --package . --tests omit --postprocess none --out "$w/refused-$name" > "$w/refused-$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/refused-$name" || -L "$w/refused-$name" ]] || ! grep -Fq -- "$expectation" "$w/refused-$name.log"; then
   printf 'Unexpected compiler result for %s (status %s):\n' "$name" "$rc" >&2
   cat "$w/refused-$name.log" >&2
   return 1
 fi
}
single(){
 printf 'package order\nfunc Store(b %s){*(*[%s]%s)(b)=[%s]%s{}}\n' "$1" "$2" "$3" "$2" "$3" > "$w/control/p.go"
}
single '[]byte' 0 byte
reject zero 'only named scalar assignment'
single '[]byte' 65 byte
reject large 'only named scalar assignment'
single '[]int32' 4 int32
reject non-byte 'only named scalar assignment'
cat > "$w/control/p.go" <<'GO'
package order
type Named []byte
func Store(b Named){*(*[4]byte)(b)=[4]byte{}}
GO
reject named-storage 'only named scalar assignment'
cat > "$w/control/p.go" <<'GO'
package order
func Store(b []byte){*(*[4]byte)(b)=[4]byte{}}
func Escape(b []byte)*[4]byte{return (*[4]byte)(b)}
GO
reject escape 'non-scalar or named type: *[4]byte'
cat > "$w/control/p.go" <<'GO'
package order
func Store(b []byte,v int){ *(*[4]byte)(host(b))=[4]byte{b[v]} }
func host(b []byte)[]byte{b[0]=9;return b}
GO
reject sibling-order 'fixed byte-array store mixes calls with potentially trapping operands'
cat > "$w/control/p.go" <<'GO'
package order
type State struct{ B []byte }
func effect(s *State, next []byte)[4]byte{s.B=next;return [4]byte{9}}
func Store(a,next []byte){s:=State{B:a};*(*[4]byte)(s.B)=effect(&s,next)}
GO
cat > "$w/control/p_test.go" <<'GO'
package order
import "testing"
func TestFieldRebind(t *testing.T){
    a:=[]byte{1,2,3,4}
    next:=[]byte{5,6,7,8}
    Store(a,next)
    if a[0]!=1 || a[3]!=4 || next[0]!=9 || next[3]!=0 {t.Fatal(a,next)}
}
GO
reject field-rebind 'fixed byte-array store requires an unaddressed local slice header or a direct compiled Go call'
rm -- "$w/control/p_test.go"
cat > "$w/control/p.go" <<'GO'
package order
func Store(b []byte){*(*[4]byte)(b)=[4]byte{}}
func Mark(v []int)int{v[0]=9;return 1}
func Mixed(v []int,d int)int{return 10/d+Mark(v)}
GO
reject graph-order 'fixed byte-array store graph mixes calls with potentially trapping operands'
cat > "$w/control/p.go" <<'GO'
package order
func Store(b []byte){*(*[4]byte)(b)=[4]byte{}}
//go:noinline
func Capacity(s string)int{b:=[]byte(s);b[0]=3;return cap(b)}
GO
reject capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
cat > "$w/control/p.go" <<'GO'
package order
func helper[T ~int](n T) byte {b:=[]byte{0,0,0,0};*(*[4]byte)(b)=[4]byte{byte(n)};return b[0]}
func Store(n int) byte {return helper(n)}
GO
# The scalar-specialization preflight currently catches this before the
# store emitter's own defensive rejection.
reject specialization 'generic scalar body does not lower *ast.CompositeLit'

# Callback functions still run as real typed handles. Force one to return
# a false successful result and require the original reader unit to fail.
mkdir -p "$w/callback-mutant"
cp -a "$w/all-b/Cargo.toml" "$w/all-b/Cargo.lock" "$w/all-b/src" "$w/callback-mutant/"
python3 -I - "$w/callback-mutant/src/ported/internal/pgio/read_test.rs" <<'PYMUT'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index('fn g_TestUintExactWrongLength')
prefix, tail=s[:a], s[a:]
site='return (g_err).clone();'
assert tail.count(site)==3
p.write_text(prefix+tail.replace(site,'return None;',1))
PYMUT
rc=0
native test --manifest-path "$w/callback-mutant/Cargo.toml" --locked --offline --lib g_TestUintExactWrongLength > "$w/callback-mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
# Raw Go diagnostics can appear between Rust's test header and FAILED.
grep -Eq '^    p_[0-9a-f]{16}::f_[0-9a-f]{16}::g_TestUintExactWrongLength$' "$w/callback-mutant.log"
grep -Eq '^test result: FAILED\. 0 passed; 1 failed; 0 ignored; 0 measured;' "$w/callback-mutant.log"
grep -Fq 'want ErrInvalidLength' "$w/callback-mutant.log"

# These are legal Go but not closed immediate rosters.
mkdir "$w/callback-control"
cp "$p/order/go.mod" "$w/callback-control/go.mod"
printf 'package order\n' > "$w/callback-control/p.go"
reject_callback(){
 local name=$1 expected=$2 go_failure=${3:-} rc=0
 cat > "$w/callback-control/p_test.go"
 if [[ -n $go_failure ]]; then
   (cd "$w/callback-control"; go test -p 1 -count=5 .) > "$w/callback-$name-go.log" 2>&1 || rc=$?
   [[ $rc == 1 && $(grep -Fc -- "$go_failure" "$w/callback-$name-go.log") == 5 ]]
   rc=0
 else
   (cd "$w/callback-control"; go test -p 1 -count=1 .) > "$w/callback-$name-go.log"
 fi
 "$c" translate --source "$w/callback-control" --package . --tests unit --test-file p_test.go --postprocess none --out "$w/refused-callback-$name" > "$w/refused-callback-$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/refused-callback-$name" || -L "$w/refused-callback-$name" ]] ||
    ! grep -Fq -- "$expected" "$w/refused-callback-$name.log"; then
   printf 'Unexpected callback verifier result for %s (status %s):\n' "$name" "$rc" >&2
   cat "$w/refused-callback-$name.log" >&2
   return 1
 fi
}
reject_callback capture 'literal callback range requires a noncapturing function' <<'GO'
package order
import "testing"
func TestCapture(t *testing.T) {
 seen := []byte{0}
 for _,f := range map[string]func([]byte){"capture":func(b []byte){seen[0]=b[0]}} {f([]byte{1})}
 if seen[0]!=1{t.Fatal("capture")}
}
GO
reject_callback escape 'literal callback range binding requires a direct call' <<'GO'
package order
import "testing"
func TestEscape(t *testing.T) {
 b:=[]byte{0}
 for _,f := range map[string]func([]byte){"local":func(b []byte){b[0]=1}} {keep:=f;keep(b)}
 if b[0]!=1{t.Fatal("escape")}
}
GO
reject_callback variable-map 'non-scalar or named type: func([]byte)' <<'GO'
package order
import "testing"
func TestVariableMap(t *testing.T) {
 roster:=map[string]func([]byte){"local":func(b []byte){b[0]=1}}
 b:=[]byte{0}
 for _,f := range roster {f(b)}
 if b[0]!=1{t.Fatal("map")}
}
GO

reject_callback first-wins 'literal callback range cannot prove iteration order independence' <<'GO'
package order
import "testing"
func TestFirstWins(t *testing.T) {
 a,b:=false,false
 for i:=0;i<256;i++ {
  for name, f := range map[string]func([]byte){"a":func(b []byte){b[0]=1},"b":func(b []byte){b[0]=2}} {
   fresh:=[]byte{0}
   f(fresh)
   if name=="a"{a=true}else{b=true}
   break
  }
 }
 if !a||!b {t.Fatal("expected both Go first-entry observations")}
}
GO
reject_callback last-writer 'literal callback range cannot prove iteration order independence' 'b did not overwrite a' <<'GO'
package order
import "testing"
func TestLastWriter(t *testing.T) {
 for i:=0;i<256;i++ {
  shared:=[]byte{0}
  for _,f := range map[string]func([]byte){"a":func(b []byte){b[0]=1},"b":func(b []byte){b[0]=2}} {f(shared)}
  if shared[0]!=2{t.Fatal("b did not overwrite a")}
 }
}
GO
reject_callback helper-global 'global writes are not lowered' <<'GO'
package order
import "testing"
var unsafeResult byte
func touch(b []byte) {unsafeResult=b[0]}
func TestHelperEffects(t *testing.T) {
 for _,f := range map[string]func([]byte){"a":func(b []byte){touch(b)},"b":func(b []byte){touch(b)}} {f([]byte{1})}
 if unsafeResult!=1{t.Fatal("missing result")}
}
GO
cat > "$w/callback-control/p.go" <<'GO'
package order
func Mark(b []int) int {b[0]=7;return 1}
func Mixed(b []int,d int) int {return 10/d + Mark(b)}
GO
reject_callback line-directive 'literal test callback range graph mixes calls with potentially trapping operands' <<'GO'
//line generated.go:1
package order
import "testing"
func TestRows(t *testing.T) {
 for k,f := range map[string]func([]byte){"A":func(b []byte){b[0]='A'},"B":func(b []byte){b[0]='B'}} {
  fresh:=[]byte{0}; f(fresh); if fresh[0]!=k[0]{t.Errorf("%s",k)}
 }
}
GO
cat > "$w/callback-control/p.go" <<'GO'
package order
func ViaAlias(s string) int { b:=[]byte(s); a:=b; return cap(a) }
GO
reject_callback capacity-alias 'dynamic string-to-byte conversion may expose unmodeled slice capacity' <<'GO'
package order
import "testing"
func TestRows(t *testing.T) {
 for k,f := range map[string]func([]byte){"A":func(b []byte){b[0]='A'},"B":func(b []byte){b[0]='B'}} {
  fresh:=[]byte{0}; f(fresh); if fresh[0]!=k[0]{t.Errorf("%s",k)}
 }
}
GO
cat > "$w/callback-control/p.go" <<'GO'
package order
func Source() string {return "abc"}
GO
reject_callback capacity-through-callback 'dynamic string-to-byte conversion may expose unmodeled slice capacity' <<'GO'
package order
import "testing"
func TestCapCallback(t *testing.T) {
 for _,f := range map[string]func([]byte){"A":func(b []byte){b[0]=byte(cap(b))}} {
  fresh:=[]byte(Source()); f(fresh)
  if fresh[0]<3{t.Error("capacity shorter than input")}
 }
}
GO
cat > "$w/callback-control/p.go" <<'GO'
package order
func Length(s string) int { b:=[]byte(s); return (len)(b) }
GO
reject_callback parenthesized-len-callee 'dynamic string-to-byte conversion may expose unmodeled slice capacity' <<'GO'
package order
import "testing"
func TestRows(t *testing.T) {
 if Length("abc")!=3{t.Error("length")}
 for k,f := range map[string]func([]byte){"A":func(b []byte){b[0]='A'}, "B":func(b []byte){b[0]='B'}} {
  fresh:=[]byte{0}; f(fresh); if fresh[0]!=k[0]{t.Errorf("%s",k)}
 }
}
GO
cat > "$w/callback-control/p.go" <<'GO'
package order
func Length(s string) int { b:=([]byte(s)); return len((b)) }
GO
cat > "$w/callback-control/p_test.go" <<'GO'
package order
import "testing"
func set(b []byte, v byte) {b[0]=v}
func TestAllRowsSelfContained(t *testing.T) {
 if n:=Length("a\xff\x00z"); n!=4 {t.Errorf("converted length: %d",n)}
 for key,f := range map[string]func([]byte){"A":func(b []byte){set(b,'A')},"B":func(b []byte){set(b,'B')}} {
  fresh:=[]byte{0}
  f(fresh)
  if fresh[0]!=key[0]{t.Errorf("%s => %d",key,fresh[0])}
 }
}
GO
(cd "$w/callback-control"; go test -p 1 -count=20 .)
"$c" translate --source "$w/callback-control" --package . --tests unit --test-file p_test.go --postprocess none --out "$w/order-isolated"
native test --manifest-path "$w/order-isolated/Cargo.toml" --lib --locked --offline
native test --release --manifest-path "$w/order-isolated/Cargo.toml" --lib --locked --offline

# A mutant using capacity instead of length must be killed by the exact wire
# tape, not just by Rust's own borrow/index checks.
install_probe "$w/prod-b" "$p/wire.rs.in"
python3 -I - "$w/prod-b/src/go_slice.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
pattern='if self.len < N {'
assert s.count(pattern)==1
p.write_text(s.replace(pattern,'if self.cap < N {'))
PY
native run --manifest-path "$w/prod-b/Cargo.toml" --locked --offline --quiet --bin probe < "$w/inputs" > "$w/mutant-wire"
python3 -I - "$w" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1])
a=(w/'wire-expected').read_text().splitlines()
b=(w/'mutant-wire').read_text().splitlines()
cases=(w/'inputs').read_text().splitlines()
hits=[]
for x,y,case in zip(a,b,cases,strict=True):
    op,mode,off,n,cap,_,_=case.split()
    if x!=y:
        assert int(op)==6 and int(mode)==2 and int(n)<4<=int(cap)
        assert x.startswith('runtime.boundsError:') and y.startswith('ok|')
        hits.append(case)
assert hits
(w/'mutant-detected.log').write_text(f'{len(hits)} wrong-capacity stores detected\n')
PY

if [[ -n ${PGX_FIXED_STORE_REPLAY_OUT:-} ]];then
 parent=$(cd -- "$(dirname -- "$PGX_FIXED_STORE_REPLAY_OUT")" && pwd -P)
 out="$parent/$(basename -- "$PGX_FIXED_STORE_REPLAY_OUT")"
 [[ ! -e "$out" && ! -L "$out" ]]
 stage=$(mktemp -d "$parent/.pgx-fixed-proof.XXXXXXXX")
 trap 'rm -rf -- "$w" "$stage"' EXIT
 cp -a "$w/write-b" "$stage/generated-rust-original-write-tests"
 cp -a "$w/all-b" "$stage/generated-rust-all-original-tests"
 for pair in prod:production order:ordering-probe;do
   IFS=: read -r key dst <<<"$pair"
   mkdir "$stage/generated-rust-$dst"
   cp -a "$w/$key-a/Cargo.toml" "$w/$key-a/Cargo.lock" "$w/$key-a/"go2rust-*.json "$w/$key-a/src" "$stage/generated-rust-$dst/"
 done
 cp -a "$u" "$stage/upstream-go"
 cp "$w/"*.log "$stage/"
 (cd "$w"; sha256sum wire-expected order-expected) > "$stage/RESULT-SHA256SUMS"
 mv -nT "$stage" "$out"
 [[ ! -e "$stage" ]]
fi
echo 'PASS: unchanged modern pgx pgio production (3 files), all 23 original read and write tests, 4096 wire/read and 61 staged-order rows per profile'
