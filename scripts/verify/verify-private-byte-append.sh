#!/usr/bin/env bash
# Usage: [PRIVATE_BYTE_APPEND_REPLAY_OUT=NEW_DIR] ./verify-private-byte-append.sh [candidate] [old-candidate]
set -euo pipefail
(( $# <= 2 ))
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tmp,tools,proof}
# Use real toolchain cargo/rustc with Go-free PATH, even if caller uses
# rustup under HOME and does not explicitly export RUSTUP_HOME.
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do test -x "$sys/$x"; done
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/config"
export GOENV=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
c=${1:-"$w/go2rust"}
old=${2:-}
if (( $# == 0 )); then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e -- "$c")
if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
gr=$(go env GOROOT)
heap=go1.26.3-linux-amd64-v1-heap
o="$d/oracle/stock-path"
(
 cd "$gr/src"
 printf '%s\n' \
  '0c6f2ce8e03bd945c71e669e129e65c555917192e054b962e0ca7c473defe959  path/match.go' \
  '0a5024c364387eeea9ab5fe0b285f0d62355e8cd181cdbddfdfa227f6916d94c  path/path.go' \
  '5ce72aa4b38bff290034cb14afb43f2f4d213b71aebaa5f23eb5888fe8003ef0  path/match_test.go' \
  'd3c7f291142cfa966055df68b5d55950adca0572f9dc3814b5e8f1b7cf8c43d5  path/path_test.go' \
  '0bd713d2717fecbbeabc8996711cdc7675d39c5e0cf8be1fff1302616e6d7594  path/example_test.go' | sha256sum -c
) | tee "$w/proof/stock-hashes"
stock() {
 local binary=$1 pkg=$2 out=$3; shift 3
 "$binary" translate --source "$gr/src" --package "./$pkg" --stock-stdlib --tests omit --postprocess none --out "$out" "$@"
}
stock "$c" path "$w/path"
stock "$c" path "$w/path-repeated"
diff -rq "$w/path" "$w/path-repeated"
if [[ -n "$old" ]]; then
 status=0
 stock "$old" path "$w/old-default-path" >"$w/proof/old-default-path.log" 2>&1 || status=$?
 test "$status" == 2
 test ! -e "$w/old-default-path"
 test ! -L "$w/old-default-path"
 grep -Fxq '{"code":"unsupported","path":"path/path.go","line":167,"column":11,"detail":"unsupported builtin append"}' "$w/proof/old-default-path.log"
 stock "$old" path "$w/old-pinned-path" --append-profile "$heap"
 stock "$c" path "$w/new-pinned-path" --append-profile "$heap"
 diff -rq "$w/old-pinned-path" "$w/new-pinned-path"
 echo 'PASS: previous default refusal reproduced; pinned Rust output byte-identical' | tee "$w/proof/pinned-identity"
fi
python3 -I - "$gr/src" "$w/path" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
g,r=map(Path,sys.argv[1:])
man=json.loads((r/'go2rust-manifest.json').read_text())
assert {x['go'] for x in man['files']} == {'path/match.go','path/path.go'}
public=set()
for f in man['files']:
    go=(g/f['go']).read_bytes()
    assert f['package']=='path' and f['role']=='production'
    assert hashlib.sha256(go).hexdigest()==f['sha256']
    assert f['rust']=='src/ported/'+f['go'][:-3]+'.rs'
    names=set(re.findall(rb'^func ([A-Z]\w*)\(',go,re.M))
    target=(r/f['rust']).read_bytes()
    assert set(re.findall(rb'^pub fn g_([A-Z]\w*)\(',target,re.M))==names
    public |= names
assert public==set(b'Match Clean Split Join Ext Base IsAbs Dir'.split())
assert not list(r.rglob('*.go'))
assert not (r/'go2rust-append-profile.json').exists()
assert (r/'src/ported/path/path.rs').read_text().count('.append_private_bytes(')==2
rt=(r/'src/go_slice.rs').read_text()
assert rt.count('fn append_private_bytes(')==1
assert 'GO_CLASSES' not in rt
PY

# Rebuild the Go oracle from the archived recipe using the actual untouched
# stock package and its checked original test tables.
cp "$o"/original_tables.go.in "$w/original_tables.go"
cp "$o"/probe.go.in "$w/probe.go"
(cd "$gr/src"; go run -p 1 "$w/original_tables.go" "$gr/src/path" "$w/original-tape" "$w/original-expected") >"$w/proof/original-counters"
grep -Fxq 'official table rows 145' "$w/proof/original-counters"
test "$(python3 -I "$o/cases.py" "$w/original-tape" "$w/original-expected" "$w/tape" "$w/masked-expected" "$w/proof/counts.json")" = 18461
(cd "$gr/src"; go build -p 1 -buildvcs=false -o "$w/go-probe" "$w/probe.go")
"$w/go-probe" <"$w/tape" >"$w/proof/path-go"
test "$(wc -l <"$w/proof/path-go")" = 18461
printf '%s  %s\n' '4829b3f396f5b740cddf2d2e6a44fa0ca45c7f42b78c7913b5aa2ebf8a122cff' "$w/proof/path-go" | sha256sum -c
python3 -I - "$w/proof/path-go" "$w/masked-expected" <<'PY'
from pathlib import Path
import sys
got,want=[Path(p).read_bytes().splitlines() for p in sys.argv[1:]]
assert len(got)==len(want)==18461
assert sum(x!=b'?' for x in want)==14261
for a,b in zip(got,want):
 assert b==b'?' or a==b,(a,b)
PY

for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 local crate=$1; shift
 (cd "$crate"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
mkdir -p "$w/path"/{src/bin,tests}
python3 -I - "$o" "$w/path" <<'PY'
from pathlib import Path
import hashlib,sys
o,r=map(Path,sys.argv[1:])
path='p_'+hashlib.sha256(b'path').hexdigest()[:16]
for source,dest in [('probe.rs.in','src/bin/probe.rs'),('native_callers.rs.in','tests/native_callers.rs')]:
 (r/dest).write_text((o/source).read_text().replace('__PATH__',path))
PY

mkdir "$w/control"
printf 'module example.invalid/private-byte-append\n\ngo 1.26.0\n' >"$w/control/go.mod"
cat >"$w/control/main.go" <<'GO'
package main

import "fmt"

func nilOwner(s string) {
 var b []byte
 b=append(b)
 fmt.Println(b==nil)
 b=append(b,s...)
 fmt.Println(nil==b,len(b))
 before:=string(b)
 b=append(b,0,255)
 fmt.Println(before,string(b))
}

func madeOwner(s string) {
 b:=make([]byte,0,1)
 fmt.Println(b==nil)
 b=append(b,s...)
 b=append(b,byte(len(b)))
 fmt.Println(len(b),string(b))
}

func withCopy(s string) string {
 b:=make([]byte,1,2)
 b=append(b,s...)
 b=append(b,string(b)...)
 return string(b)
}

func main(){
 nilOwner("")
 nilOwner("a\x00\xff")
 madeOwner("a\x00\xfe")
 fmt.Println(withCopy("a"))
}
GO
mod() {
 local src=$1 out=$2; shift 2
 "$c" translate --source "$src" --package . --tests omit --postprocess none --out "$out" "$@"
}
(cd "$w/control"; go run -p 1 -buildvcs=false .) >"$w/proof/control-go"
python3 -I - "$w/proof/control-go" <<'PY'
from pathlib import Path
import sys
assert Path(sys.argv[1]).read_bytes() == b'true\ntrue 0\n \x00\xff\ntrue\nfalse 3\na\x00\xff a\x00\xff\x00\xff\nfalse\n4 a\x00\xfe\x03\n\x00a\x00a\n'
PY
mod "$w/control" "$w/control-rust"
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
 native "$w/path" test --offline --locked --test native_callers "${flags[@]}" >"$w/proof/path-native-$profile.log" 2>&1 ||
  { cat "$w/proof/path-native-$profile.log" >&2; exit 1; }
 grep -Fq '3 passed; 0 failed; 0 ignored' "$w/proof/path-native-$profile.log"
 native "$w/path" run --offline --locked --quiet --bin probe "${flags[@]}" <"$w/tape" >"$w/proof/path-$profile"
 cmp "$w/proof/path-go" "$w/proof/path-$profile"
 native "$w/control-rust" run --offline --locked --quiet "${flags[@]}" >"$w/proof/control-$profile"
 cmp "$w/proof/control-go" "$w/proof/control-$profile"
done
echo 'PASS: unchanged stock Path default production, 18,461 results and three native callers per Go-free profile, private nil/bytes/growth/snapshot controls'

mkdir -p "$w/neg"
printf 'module example.invalid/byte-owner-refusal\n\ngo 1.26.0\n' >"$w/neg/go.mod"
reject() {
 local name=$1 detail=$2 status=0; shift 2
 mod "$w/neg" "$w/reject-$name" "$@" >"$w/proof/$name.log" 2>&1 || status=$?
 if [[ "$status" != 2 || -e "$w/reject-$name" || -L "$w/reject-$name" ]] ||
    ! grep -Eq -- "$detail" "$w/proof/$name.log"; then
  cat "$w/proof/$name.log" >&2; echo "expected $name atomic refusal; status $status" >&2; exit 1
 fi
}
negative() {
 local name=$1; shift
 printf '%s\n' 'package example' "$@" >"$w/neg/example.go"
 (cd "$w/neg"; go build -p 1 -buildvcs=false .)
 reject "$name" 'unsupported builtin append|variadic spread requires a translated direct function or method'
}
negative cap 'func F() int { var b []byte; b=append(b, 1); return cap(b) }'
negative view 'func F() string { var b []byte; b=append(b, 1); return string(b[:len(b)]) }'
negative alias 'func F() string { b:=make([]byte,1,2); a:=b; b=append(b, 1); return string(a) }'
negative escape 'func F() []byte { var b []byte; b=append(b, 1); return b }'
negative address 'func F() string { var b []byte; b=append(b, 1); _=&b; return string(b) }'
negative argument 'func read(b []byte) int { return len(b) }' \
 'func F() int { var b []byte; b=append(b, 1); return read(b) }'
negative slice-tail 'func F(t []byte) string { var b []byte; b=append(b,t...); return string(b) }'
negative parameter 'func F(b []byte) string { b=append(b,1); return string(b) }'

# Merely admitting a new private buffer must not also admit an unrelated
# old conversion with an observable and different capacity.
cat >"$w/neg/example.go" <<'GO'
package main
import "fmt"

func hidden(s string) string { var b []byte; b=append(b,s...); return string(b) }
func capacity(s string) int { b:=[]byte(s); b[0]=100; return cap(b) }
func main() { fmt.Println(hidden("admitted")); fmt.Println(capacity("abc")) }
GO
(cd "$w/neg"; go run -p 1 -buildvcs=false .) >"$w/proof/capacity-go"
diff -u <(printf 'admitted\n32\n') "$w/proof/capacity-go"
reject cross-capacity 'unmodeled slice capacity in a graph using contents-only private byte append'

# Probe calls and traps in an enclosing sibling expression, not just
# an isolated append. The Go oracle calls leaf before the plain divide.
cat >"$w/neg/example.go" <<'GO'
package main
import "fmt"

//go:noinline
func leaf() int {
 fmt.Println("append helper reached")
 var b []byte
 b=append(b,1)
 return len(b)
}
func run(k int) int { return (1/k)+leaf() }
func main() { _=run(0) }
GO
if (cd "$w/neg"; go run -p 1 -buildvcs=false .) >"$w/proof/order-go.out" 2>"$w/proof/order-go.err"; then exit 1; fi
grep -Fxq 'append helper reached' "$w/proof/order-go.out"
grep -Fq 'integer divide by zero' "$w/proof/order-go.err"
reject enclosing-order 'private byte append graph mixes calls with potentially trapping operands'

# A separate real package with a similar Join remains outside this patch on
# the separate []string append in Split, unless other work changes that gate.
status=0
stock "$c" cmd/internal/quoted "$w/quoted" >"$w/proof/quoted-scope.log" 2>&1 || status=$?
if [[ "$status" != 2 || -e "$w/quoted" || -L "$w/quoted" ]]; then
 echo 'Quoted scope changed; qualify separately (no default package claim from this script)' >&2; exit 1
fi
grep -Fq '"path":"cmd/internal/quoted/quoted.go"' "$w/proof/quoted-scope.log"
grep -Fq 'unsupported builtin append' "$w/proof/quoted-scope.log"
echo 'PASS: ten Go-valid atomic refusals and separate quoted Split gate'

if [[ -n "${PRIVATE_BYTE_APPEND_REPLAY_OUT:-}" ]]; then
 out=$(realpath -m -- "$PRIVATE_BYTE_APPEND_REPLAY_OUT")
 mkdir "$out"
 mkdir -p "$out"/{path-rust,control-rust,path-go,control-go,proof}
 cp -R "$w/path"/{Cargo.lock,Cargo.toml,src,tests,go2rust-*} "$out/path-rust/"
 cp -R "$w/control-rust"/{Cargo.lock,Cargo.toml,src,go2rust-*} "$out/control-rust/"
 cp -R "$w/control/." "$out/control-go/"
 cp "$gr"/{LICENSE,PATENTS} "$gr/src/path/"*.go "$out/path-go/"
 cp "$w"/{tape,original-tape,original-expected,masked-expected} "$out/"
 cp -R "$w/proof/." "$out/proof/"
fi
