#!/usr/bin/env bash
# Compile pinned native facts for original typed tests, not hosted artifacts.
set -euo pipefail
cd "$(dirname "$0")/../.."
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
export GOAMD64=v1 GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS=
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$scratch/target"
test "$(go env GOVERSION)" = go1.26.3
go test -p 1 -v -count=1 -run '^TestCompilerCapacityFactsFailClosed$' ./internal/compiler | tee "$scratch/compiler-capacity-test.log"
grep -q '^--- PASS: TestCompilerCapacityFactsFailClosed ' "$scratch/compiler-capacity-test.log"
go build -p 1 -buildvcs=false -o "$scratch/go2rust" .
mkdir -p "$scratch/source" "$scratch/tools"
cat >"$scratch/source/go.mod" <<'GO'
module example.invalid/checkedtestbytes

go 1.26.3
GO
cat >"$scratch/source/marker.go" <<'GO'
package capfixture

type Cell struct { Words [2]uint32 }
func Marker() uint32 {var c Cell; p:=&c.Words; p[1]=77; return c.Words[1]}
GO
cat >"$scratch/source/capacity_test.go" <<'GO'
package capfixture

import "testing"

const width32 = "0123456789abcdefghijklmnopqrstuv"

func TestReadOnlyCapacity(t *testing.T) {
	if Marker()!=77 { t.Fatal("field alias") }
	for _, text := range []string{"","z",width32,width32+"w"} {
		b := []byte(text)
		if b==nil || len(b)!=len(text) || cap(b)!=len(text) {
			t.Fatalf("read conversion capacity %d %d",len(b),cap(b))
		}
		if string(b)!=text { t.Fatal("read conversion bytes") }
	}
}

func TestMutatedCapacity(t *testing.T) {
	for _, text := range []string{"","z",width32,width32+"w"} {
		b := []byte(text)
		want := 32
		if len(text)>32 {want=48}
		if b==nil || len(b)!=len(text) || cap(b)!=want {
			t.Fatalf("mutating conversion capacity %d %d",len(b),cap(b))
		}
		alias:=b[:]
		if len(b)>0 {
			b[0]='@'
			if alias[0]!='@' || text[0]=='@' {t.Fatal("borrowed copy isolation")}
		}
		if len(b)<cap(b) {
			old:=b[:len(b)+1]
			added:=append(b,byte(91))
			if len(added)!=len(b)+1 || old[len(b)]!=91 {t.Fatal("spare storage alias")}
		}
	}
}
GO
translate() {
    local src=$1 out=$2
    shift 2
    "$scratch/go2rust" translate --source "$src" --package . --tests include \
        --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$out" "$@"
}
native_go() {
    (cd "$1" && go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 .)
}
native_go "$scratch/source"
translate "$scratch/source" "$scratch/native" --test-byte-capacity
translate "$scratch/source" "$scratch/copy" --test-byte-capacity
diff -r "$scratch/native" "$scratch/copy"
python3 - "$scratch/native/go2rust-test-byte-capacity.json" <<'PY'
import json,sys
x=json.load(open(sys.argv[1]))
assert [s["cap_rule"] for s in x["sites"]] == [
    "zero-copy-classified-length","nonescaping-temp32-or-heap"]
assert len(x["go_capacity_source_sha256"]) == 3
PY
for tool in cargo rustc cc as ld; do ln -s "$(command -v "$tool")" "$scratch/tools/$tool"; done
! PATH="$scratch/tools" command -v go
native_rust() {
    PATH="$scratch/tools" RUSTFLAGS=-Awarnings cargo test --offline --locked --quiet \
        --manifest-path "$scratch/native/Cargo.toml" --lib "$@"
}
native_rust | tee "$scratch/rust.log"
native_rust --release | tee "$scratch/release.log"
for file in "$scratch/rust.log" "$scratch/release.log"; do
    grep -Fq '2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$file"
done
sed -i 's/if n <= 32 {32}/if n <= 32 {n}/' "$scratch/native/src/go_slice.rs"
if native_rust >"$scratch/bad-helper.log" 2>&1; then echo 'wrong capacity survived' >&2; exit 1; fi
grep -Fq 'mutating conversion capacity' "$scratch/bad-helper.log"

reject() {
    local name=$1 expected=$2
    shift 2
    if translate "$scratch/$name" "$scratch/$name-output" "$@" >"$scratch/$name.log" 2>&1; then
        echo "unexpected acceptance $name" >&2; exit 1
    fi
    grep -Fq "$expected" "$scratch/$name.log"
    test ! -e "$scratch/$name-output"
}
cp -R "$scratch/source" "$scratch/default"
reject default 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
for variant in escaping multiple production helper; do cp -R "$scratch/source" "$scratch/$variant"; done
cat >>"$scratch/escaping/capacity_test.go" <<'GO'
var leaked []byte
func TestEscaping(t *testing.T) {
	for _, s := range []string{"x"} {
		leaked=[]byte(s)
	}
}
GO
native_go "$scratch/escaping"
reject escaping 'unambiguous native nonescaping conversion' --test-byte-capacity
cat >>"$scratch/multiple/capacity_test.go" <<'GO'
func TestMultiple(t *testing.T) {
	for _, s := range []string{"x"} {
	  a:=[]byte(s); b:=[]byte(s)
	  if len(a)!=len(b) {t.Fatal("size")}
	}
}
GO
native_go "$scratch/multiple"
reject multiple 'multiple conversions on one physical source line' --test-byte-capacity
cat >>"$scratch/production/marker.go" <<'GO'
func Outside(s string) []byte {return []byte(s)}
GO
native_go "$scratch/production"
reject production 'dynamic string-to-byte conversion may expose unmodeled slice capacity' --test-byte-capacity
cat >>"$scratch/helper/capacity_test.go" <<'GO'
func certainBytes(s string) []byte {return []byte(s)}
func TestHelperEscape(t *testing.T) {
	b:=certainBytes("x")
	if len(b)!=1 {t.Fatal("size")}
}
GO
native_go "$scratch/helper"
reject helper 'dynamic string-to-byte conversion may expose unmodeled slice capacity' --test-byte-capacity
echo "PASS: pinned compiler proof, 0/1/32/33 capacities, live alias versus original string, cap mutation, five prepublication refusals"
