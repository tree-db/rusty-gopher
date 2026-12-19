#!/usr/bin/env bash
# Usage: [FIXED_TEST_OUTPUT=/dir] ./verify-ximage-fixed-tests.sh [compiler] [pre-legacy]
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [compiler] [pre-legacy]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
# Resolve rustup shims before dropping the caller's Rust home.
sys=$(rustc --print sysroot)/bin
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp,seeded/cmd/oracle,bad}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' && $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}; s="$d/upstream/ximage-fixed-e7e23ba5"
if (( $# == 0 )); then (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
translate() { "$1" translate --source "$2" --package "$3" --tests "$4" --postprocess none --out "$5"; }
refuse() {
 local cli=$1 src=$2 pkg=$3 tests=$4 name=$5 pattern=$6 rc=0
 translate "$cli" "$src" "$pkg" "$tests" "$w/$name" >"$w/$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/$name" || -L "$w/$name" ]] || ! grep -Fq "$pattern" "$w/$name.log"; then
  cat "$w/$name.log" >&2; echo "expected atomic refusal ($name), got $rc" >&2; exit 1
 fi
}
(cd "$s"; sha256sum -c SHA256SUMS
 while read -r blob file; do [[ $(git hash-object "$file") == "$blob" ]]; done < GIT-BLOBS
 go test -p 1 -buildvcs=false -count=1 -v ./math/fixed) >"$w/go.log"
if [[ -n "${2:-}" ]]; then
 refuse "$(realpath -e -- "$2")" "$s" ./math/fixed include old 'unsupported import math/rand'
fi
translate "$c" "$s" ./math/fixed include "$w/rust"
translate "$c" "$s" ./math/fixed include "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
translate "$c" "$s" ./math/fixed omit "$w/prod"
diff -rq "$w/prod" "$d/generated/ximage-fixed"

python3 -I - "$s" "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
source,w=map(Path,sys.argv[1:])
r=w/'rust'
m=json.loads((r/'go2rust-manifest.json').read_text())['files']
assert len(m)==2 and {x['go'] for x in m}=={'math/fixed/fixed.go','math/fixed/fixed_test.go'}
assert {x['role'] for x in m}=={'production','test'}
for x in m:
    assert x['rust']=='src/ported/'+x['go'].removesuffix('.go')+'.rs'
    assert x['sha256']==hashlib.sha256((source/x['go']).read_bytes()).hexdigest()
assert not list(r.rglob('*.go'))
roots=set('TestInt26_6 TestInt52_12 TestInt26_6Mul TestInt52_12Mul TestInt26_6MulByOneMinusIota TestInt52_12MulByOneMinusIota TestInt26_6MulVsMul TestMuli32 TestMulu32'.split())
assert set(re.findall(r'^--- PASS: (\w+) ',(w/'go.log').read_text(),re.M))==roots
assert not (r/'go2rust-test-selection.json').exists() # default include, no omission
body=(r/'src/ported/math/fixed/fixed_test.rs').read_text()
assert body.count('go_legacy_rand::Seeded::new(')==3
assert '0x{:08x}' in body and '0x{:016x}' in body
mutant=w/'repeat/src/ported/math/fixed/fixed_test.rs'
body,n=re.subn(r'(^pub fn g_mulu32\([^\n]+\) -> \(u32, u32\) \{\n)', r'\1return (0u32,0u32);\n',body,flags=re.M)
assert n==1
mutant.write_text(body)
PY
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local path=$1; shift
 (cd "$path"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags+=(--release); fi
 native "$w/rust" test --lib --locked --offline "${flags[@]}" >"$w/$profile.log" 2>&1
done
python3 -I - "$w" <<'PY'
import re,sys
from pathlib import Path
w=Path(sys.argv[1])
roots=set(re.findall(r'^--- PASS: (\w+) ',(w/'go.log').read_text(),re.M))
for profile in ('debug','release'):
    seen=re.findall(r'^test \S+::g_(\w+) \.\.\. ok$',(w/f'{profile}.log').read_text(),re.M)
    assert len(seen)==9 and set(seen)==roots
PY
if native "$w/repeat" test --lib --locked --offline --release >"$w/mutant.log" 2>&1; then
 echo "broken copy of real multiplication test escaped detection" >&2; exit 1
fi
grep -E 'TestMulu32 .*FAILED' "$w/mutant.log"
grep -Eq 'u=0x[0-9a-f]{8}, v=0x[0-9a-f]{8}: got 0x0000000000000000, want 0x[0-9a-f]{16}' "$w/mutant.log"

cat >"$w/seeded/go.mod" <<'GO'
module example.org/legacy-seeded

go 1.26.3
GO
cat >"$w/seeded/seeded.go" <<'GO'
package seeded
import "math/rand"
func Words(seed int64, out []uint32) {
 rng := rand.New(rand.NewSource(seed))
 for i := range out {
  word := rng.Uint32()
  out[i] = word
 }
}
GO
cat >"$w/seeded/cmd/oracle/main.go" <<'GO'
package main
import ("bufio"; "fmt"; "math/rand"; "os")
func main() {
 in:=bufio.NewReader(os.Stdin); out:=bufio.NewWriter(os.Stdout); defer out.Flush()
 var seed int64
 for { if _, err := fmt.Fscan(in, &seed); err != nil { return }
  r := rand.New(rand.NewSource(seed))
  for i:=0;i<1400;i++ { fmt.Fprintf(out,"%08x\n",r.Uint32()) }
 }
}
GO
python3 -I - "$w/seeds" <<'PY'
import random,sys
r=random.Random(375194)
s=[-2**63,-2**31-1,-2**31,-2**31+1,-2**31+2,-3,-1,0,1,2,3,2**31-2,2**31-1,2**31,2**63-1]
for _ in range(10):
    s.append(r.randrange(-2**63,2**63))
open(sys.argv[1],"w").write("".join(f"{x}\n" for x in s))
PY
(cd "$w/seeded"; go run -p 1 -buildvcs=false ./cmd/oracle) <"$w/seeds" >"$w/words-go"
[[ $(wc -l <"$w/words-go") == 35000 ]]
translate "$c" "$w/seeded" . omit "$w/seeded-rust"
mkdir "$w/seeded-rust/examples"
pkg=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/seeded-rust/src/lib.rs")
sed "s/PKG/$pkg/" >"$w/seeded-rust/examples/probe.rs" <<'RS'
use go2rust_output::{go_slice::Slice, PKG::g_Words};
use std::io::{self,BufRead};
fn main() {
 let out = Slice::literal(vec![0u32;1400]);
 for l in io::stdin().lock().lines() {
  g_Words(l.unwrap().parse().unwrap(), out.clone());
  for i in 0..1400 { println!("{:08x}", out.get(i)); }
 }
}
RS
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags+=(--release); fi
 native "$w/seeded-rust" run --locked --offline --quiet "${flags[@]}" --example probe <"$w/seeds" >"$w/words-$profile"
 cmp "$w/words-go" "$w/words-$profile"
done

probe() {
 local case=$1 extra=$2 pattern=$3
 mkdir "$w/bad/$case"
 cp "$w/seeded/go.mod" "$w/bad/$case/"
 printf 'package seeded\nimport "math/rand"\n%s\n' "$extra" >"$w/bad/$case/probe.go"
 (cd "$w/bad/$case"; go build -p 1 -buildvcs=false .)
 refuse "$c" "$w/bad/$case" . omit "deny-$case" "$pattern"
}
probe global 'func Read() uint32 { rand.Seed(42); return rand.Uint32() }' 'unsupported import math/rand'
probe alias 'func Read() uint32 { rng:=rand.New(rand.NewSource(1)); copy:=rng; return copy.Uint32() }' 'native legacy Rand local cannot escape'
probe other 'func Read() uint64 { rng:=rand.New(rand.NewSource(1)); return rng.Uint64() }' 'native legacy Rand local cannot escape'
probe trap 'func touch(a []int)int{a[0]=9;return 4}; func Run(d int,a []int)int { r:=rand.New(rand.NewSource(42)); _=r.Uint32(); return 10/d+touch(a) }' 'seeded legacy rand graph mixes calls with potentially trapping operands'
probe cap '//go:noinline
func Run(s string) (uint32,int) { r:=rand.New(rand.NewSource(42)); out:=[]byte(s); out[0]=3; return r.Uint32(),cap(out) }' 'in a graph using seeded local math/rand'
# Go parameters can shadow the test table in its own source file;
# external visibility must still go through the Go package-level name.
mkdir "$w/shadow"
cp "$w/seeded/go.mod" "$w/shadow/"
cat >"$w/shadow/p.go" <<'GO'
package p
func Label() int { return 1 }
GO
cat >"$w/shadow/p_test.go" <<'GO'
package p
import "testing"
var rows=[]struct{X float64}{{1},{2}}
func Local(rows int) int { return rows + Label() }
func TestShadow(t *testing.T) {
 got:=0.0
 for _, r:=range rows { got+=r.X }
 if got!=3 || Local(2)!=3 { t.Fatal("table shadowing changed result") }
}
GO
(cd "$w/shadow"; go test -p 1 -count=1 .)
translate "$c" "$w/shadow" . include "$w/shadow-rust"
native "$w/shadow-rust" test --lib --locked --offline --release >"$w/shadow.log" 2>&1
grep -Eq '::g_TestShadow \.\.\. ok$' "$w/shadow.log"
if [[ -n ${FIXED_TEST_OUTPUT:-} ]]; then
 archive=$(realpath -m -- "$FIXED_TEST_OUTPUT")
 mkdir -p -- "$archive"
 [[ ! -e "$archive/test-rust" && ! -L "$archive/test-rust" ]]
 mkdir "$archive/test-rust"
 (cd "$w/rust"; tar --exclude=target -cf - .) | (cd "$archive/test-rust"; tar -xf -)
fi
echo 'PASS: all nine unchanged x/image fixed unit roots in both Go-free Rust profiles, 35,000 exact seeded Uint32 results per Rust profile, deterministic emission, unchanged production, failing arithmetic mutation, same-file table shadowing, and fail-closed global/escape/method/order/capacity controls.'
