#!/usr/bin/env bash
# Uses an existing exact compiler. No Go compiler build is performed here.
set -euo pipefail
[[ $# = 1 || $# = 2 ]] || { echo 'usage: verify-fresh-literal-test-append.sh /candidate/compiler [/previous/compiler]' >&2; exit 2; }
candidate=$(realpath "$1")
base=
[[ $# = 1 ]] || base=$(realpath "$2")
here=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
if [[ ${RG_FRESH_LITERAL_KEEP_WORK:-0} = 1 ]]; then
   printf 'Retained fresh literal receipts: %s\n' "$w"
else
   trap 'rm -rf -- "$w"' EXIT
fi
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOTOOLCHAIN=local GOPROXY=off GOFLAGS='' GOEXPERIMENT='' GOMAXPROCS=1 CARGO_NET_OFFLINE=true
go version | grep -Fx 'go version go1.26.3 linux/amd64'
rustbin=$(rustc --print sysroot)/bin
"$rustbin/rustc" --version | grep -E '^rustc 1\.93\.1 '
mkdir "$w/native-tools" "$w/positive"
for n in cc as ar ld; do ln -s "$(command -v "$n")" "$w/native-tools/$n"; done
env PATH="$w/native-tools" /bin/sh -c '! command -v go && ! command -v gofmt'
cp "$here/oracle/mvcc-units/fresh-literal.go.in" "$w/positive/fixture.go"
cp "$here/oracle/mvcc-units/fresh-literal_test.go.in" "$w/positive/fixture_test.go"
printf 'module example.invalid/fresh-literal\ngo 1.26.3\n' >"$w/positive/go.mod"
t(){ local bin=$1 dir=$2 out=$3; "$bin" translate --source "$dir" --package . --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$out"; }
atomic_order_refusal(){
    local bin=$1 src=$2 out=$3 label=$4 rc=0
    t "$bin" "$src" "$out" >"$w/$label.log" 2>&1 || rc=$?
    [[ $rc = 2 && ! -e "$out" && ! -L "$out" ]] || { cat "$w/$label.log"; exit 1; }
    grep -E 'mixes calls with potentially trapping operands|separate a map, pointer or slice read from sibling calls' "$w/$label.log"
}
flag=-gcflags=all=-d=variablemakethreshold=0
(cd "$w/positive"; go test -mod=readonly "$flag" -count=1 -v -run '^TestFreshLiteralAndNilCopy$') |tee "$w/go-fresh.log"
grep -Fxq -- '--- PASS: TestFreshLiteralAndNilCopy (0.00s)' "$w/go-fresh.log" || grep -q '^--- PASS: TestFreshLiteralAndNilCopy ' "$w/go-fresh.log"
rc=0
(cd "$w/positive"; go test -mod=readonly "$flag" -count=1 -v -run '^TestBoundsPanic$') >"$w/go-panic.log" 2>&1 || rc=$?
[[ $rc = 1 ]]
grep -Fq 'slice bounds out of range' "$w/go-panic.log"
if [[ -n $base ]]; then
   atomic_order_refusal "$base" "$w/positive" "$w/prior" prior
fi
t "$candidate" "$w/positive" "$w/native"
for profile in debug release; do
    args=(); [[ $profile = debug ]] || args+=(--release)
    native() {
        env PATH="$w/native-tools" RUSTC="$rustbin/rustc" RUSTDOC="$rustbin/rustdoc" CARGO_HOME="$w/cargo-home" CARGO_TARGET_DIR="$w/target" \
          "$rustbin/cargo" test --offline --locked -j1 --manifest-path "$w/native/Cargo.toml" "${args[@]}" "$@"
    }
    native g_TestFreshLiteralAndNilCopy >"$w/$profile-fresh.log" 2>&1 || { cat "$w/$profile-fresh.log"; exit 1; }
    grep -E 'test .*g_TestFreshLiteralAndNilCopy \.\.\. ok$' "$w/$profile-fresh.log"
    rc=0
    native g_TestBoundsPanic >"$w/$profile-panic.log" 2>&1 || rc=$?
    [[ $rc = 101 ]]
    grep -E 'slice bound(s)? out of range' "$w/$profile-panic.log"
    grep -Fq 'test result: FAILED. 0 passed; 1 failed;' "$w/$profile-panic.log"
done

for n in alias effect spread later-effect native-production; do cp -a "$w/positive" "$w/$n"; done
python3 - "$w" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1])
anchor='append([]byte("raw-key"), 0, 255)'
for name,repl in [('alias','append(s, 0, 255)'),
                  ('effect','append([]byte("raw-key"), observed(s), 255)'),
                  ('spread','append([]byte("raw-key"), []byte{0,255}...)')]:
    p=w/name/'fixture_test.go'
    s=p.read_text()
    assert s.count(anchor)==1
    p.write_text(s.replace(anchor,repl)+ ('\nfunc observed(s []byte) byte { if len(s) != 0 {s[0] = 42}; return 0 }\n' if name=='effect' else ''))
d=w/'later-effect'
p=d/'fixture_test.go'
s=p.read_text()
before='append([]byte(nil), s[:len(s)-1]...),'
assert s.count(before)==1
p.write_text(s.replace(before,before+'\n\t\tlater(s),')+'\nfunc later(s []byte) []byte { if len(s) != 0 {s[0] = 42}; return s }\n')
d=w/'native-production'
test=d/'fixture_test.go'
s=test.read_text()
lo,hi=s.index('func probe('),s.index('func TestFreshLiteralAndNilCopy(')
with (d/'fixture.go').open('a') as f:f.write('\n'+s[lo:hi])
test.write_text(s[:lo]+s[hi:])
PY
for n in alias effect spread later-effect native-production; do
    (cd "$w/$n"; go test -mod=readonly -run '^$')
    atomic_order_refusal "$candidate" "$w/$n" "$w/$n-output" "$n"
done
