#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 CANDIDATE FRESH_OUTPUT" >&2; exit 2; }
bin=$(realpath -e -- "$1")
mkdir -- "$2"; out=$(realpath -e -- "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{src,tools,home}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOPROXY=off GOSUMDB=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
cat >"$w/src/go.mod" <<'GO'
module example.invalid/local-byte-record-test

go 1.26.3
GO
printf 'package fixture\n' >"$w/src/fixture.go"
cat >"$w/src/fixture_test.go" <<'GO'
package fixture
import "testing"

func TestShared(t *testing.T) {
    type row struct {
        key []byte
        id uint64
        encoded []byte
    }
    owner:=[]byte{91,2,3,4,92}
    a:=row{key:owner[1:4:4],id:7}
    b:=a
    rows:=make([]row,0,2)
    rows=append(rows,a,b)
    zero:= ([]row)(nil)
    present:=[]row{}
    empty:=append([]row(nil),present...)
    if zero!=nil || len(zero)!=0 || cap(zero)!=0 || present==nil || empty!=nil { t.Fatal("typed nil or empty spread was allocated") }
    copied:=append([]row(nil),rows...)
    b.key=b.key[:1:1]
    owner[1]=22
    if len(b.key)!=1 || cap(b.key)!=1 || len(a.key)!=3 || cap(a.key)!=3 { t.Fatal("record headers must copy by value") }
    if len(copied[0].key)!=3 || copied[0].key[0]!=22 || b.key[0]!=22 || a.key[0]!=22 { t.Fatal("record payload alias lost") }
    copied[0].key[1]=71
    if owner[2]!=71 || rows[0].key[1]!=71 || copied[1].key[1]!=71 { t.Fatal("stored row does not see shared mutation") }
    if owner[0]!=91 || owner[4]!=92 || copied[0].id!=7 || copied[0].encoded!=nil { t.Fatal("sentinel/scalar/zero value changed") }
    var z row
    if z.key!=nil || z.encoded!=nil || z.id!=0 { t.Fatal("Go zero value differs") }
}
GO
(cd "$w/src"; go test -p 1 -count=1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -v .) >"$out/original-go.log"
grep -F -- '--- PASS: TestShared ' "$out/original-go.log" >/dev/null
translate(){
 "$bin" translate --source "$w/src" --package . --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$1"
}
translate "$out/rust"
translate "$w/repeat"
diff -rq "$out/rust" "$w/repeat"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags+=(--release); fi
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 \
  CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$w/target" TMPDIR="$w" "$w/tools/cargo" test --lib --offline --locked \
  --manifest-path "$out/rust/Cargo.toml" "${flags[@]}" >"$out/$profile.log" 2>&1
 grep -Eq '^test .*::g_TestShared \.\.\. ok$' "$out/$profile.log"
done
# The local row shape alone must not admit escaping headers.
for kind in box capture address shadowed-nil; do
 case "$kind" in
   box) expr='var v any = a; _=v';;
   capture) expr='_ = func() []byte {return a.key}';;
   address) expr='_ = &a.key[0]';;
   shadowed-nil) expr='nil:=[]row{a}; _ = []row(nil)';;
 esac
 cat >"$w/src/fixture_test.go" <<GO
package fixture
import "testing"
func TestEscape(t *testing.T) {type row struct{key []byte}; a:=row{[]byte{1}}; $expr}
GO
 (cd "$w/src"; go test -p 1 -count=1 -buildvcs=false .) >"$out/$kind-go.log"
 rc=0
 translate "$w/deny-$kind" >"$out/$kind.log" 2>&1 || rc=$?
 [[ "$rc" == 2 && ! -e "$w/deny-$kind" && ! -L "$w/deny-$kind" ]]
 grep -F 'local test types require a method-free flat scalar struct' "$out/$kind.log" >/dev/null
done
echo 'Checked lexical Go record copies: exact shared byte payload, independent headers, nil defaults and atomic escapes.'
