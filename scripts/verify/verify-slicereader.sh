#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION)" = go1.26.3
p=internal/coverage/slicereader
stock=$(go env GOROOT)/src/$p
check() {
 (cd "$1"; printf '%s\n' \
  'a2dbfa8c8d8d9c58f664e0e5b2d12c52f802bacc8c4576fec94328b73a19ed64  slicereader.go' \
  'dd4fc4e7262b894342ddca2f2654cb631c4fcb5ac543b8894f66890da8ddeb55  slr_test.go' | sha256sum -c)
}
check "$stock"; check "$d/upstream/go-slicereader"
go test -buildvcs=false -count=1 -v "$p" >"$w/go-stock"
grep -q '^--- PASS: TestSliceReader' "$w/go-stock"
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/$p" "$w/go/cmd/oracle"
printf 'module example.org/port-slicereader\ngo 1.26.0\n' >"$w/go/go.mod"
install -m0644 "$d/upstream/go-slicereader/"*.go "$w/go/$p/"
install -m0644 "$d/oracle/slicereader/main.go.in" "$w/go/cmd/oracle/main.go"
profile=go1.26.3-linux-amd64-v1-heap
goflag=-gcflags=all=-d=variablemakethreshold=0
(cd "$w/go";go test -buildvcs=false "$goflag" -count=1 -v "./$p") >"$w/go-test"
grep -q '^--- PASS: TestSliceReader' "$w/go-test"
for out in rust repeat; do
 "$w/rusty" translate --source "$w/go" --package "./$p" --append-profile "$profile" --out "$w/$out"
done
diff -ru "$w/rust" "$w/repeat"
if [ -d "$d/generated/slicereader" ];then diff -ru "$d/generated/slicereader" "$w/rust";fi
pkg=$(python3 - "$w/rust" "$p" <<'PY'
import hashlib,json,pathlib,sys
base=pathlib.Path(sys.argv[1]);p=sys.argv[2]
m=json.loads((base/'go2rust-manifest.json').read_text())['files']
assert [(r['go'],r['role']) for r in m]== [(p+'/slicereader.go','production'),(p+'/slr_test.go','test')]
r=(base/'src/ported'/p/'slicereader.rs').read_text()
assert 'assert!(_g_bs.len() != 0' in r and '_g_bs.with_values(crate::go_string::Str::new)' in r and 'unsafe {' not in r
print('p_'+hashlib.sha256(m[0]['package'].encode()).hexdigest()[:16])
PY
)
mkdir -p "$w/rust/src/bin"
sed "s/@PKG@/$pkg/g" "$d/oracle/slicereader/main.rs.in" >"$w/rust/src/bin/oracle.rs"
(cd "$w/go";go run -buildvcs=false "$goflag" ./cmd/oracle) >"$w/go-oracle"
python3 - "$w/go-oracle" <<'PY'
import collections,pathlib,sys
rows=pathlib.Path(sys.argv[1]).read_text().splitlines()
assert collections.Counter(line.split()[0] for line in rows)=={'cursor':192,'tail':192,'seek':192,'uleb':512,'alias':32}
PY
for mode in debug release;do
 flags=();if [[ "$mode" = release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml" -- --exact "$pkg::$(grep -oE 'f_[0-9a-f]+;$' "$w/rust/src/groups/$pkg/mod.rs" | tail -1 | tr -d ';')::g_TestSliceReader" >"$w/rust-test-$mode"
 grep -q '1 passed; 0 failed' "$w/rust-test-$mode"
 cargo build --offline --locked "${flags[@]}" --bin oracle --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/usr/bin:/bin "$w/rust/target/$mode/oracle" >"$w/rust-oracle-$mode"
 diff -u "$w/go-oracle" "$w/rust-oracle-$mode"
done
# Fault detection: erase only the generated owned copy. The unchanged
# original tests include readonly mode and must fail on the wrong string.
sed -i 's/_g_bs.with_values(crate::go_string::Str::new)/crate::go_string::Str::new(\&[])/' "$w/repeat/src/ported/$p/slicereader.rs"
if cargo test --offline --locked --lib --manifest-path "$w/repeat/Cargo.toml" >"$w/mutant" 2>&1;then exit 1;fi
grep -q 'g_TestSliceReader.*FAILED' "$w/mutant"
grep -Fq 'readStr got ' "$w/mutant"
# Go-valid, out-of-scope unsafe source must not publish anything.
cat >"$w/go/$p/outside.go" <<'GO'
package slicereader
import "unsafe"
func OtherBytes(b, associated []byte) string {
 return unsafe.String(&b[0],len(associated))
}
GO
(cd "$w/go";go test -run '^$' -count=1 "./$p")
if "$w/rusty" translate --source "$w/go" --package "./$p" --append-profile "$profile" --out "$w/rejected" >"$w/diag" 2>&1;then exit 1;fi
grep -q 'unsupported import unsafe' "$w/diag"
test ! -e "$w/rejected"
# Check the two generic storage-cursor operations on independent data too.
mkdir "$w/control"
printf 'module example.org/cursor-control
go 1.26.0
' >"$w/control/go.mod"
cat >"$w/control/offset.go" <<'GO'
package control
type cursor struct{ offset uint8; count int64 }
func advance(c *cursor) { c.offset++; c.count-- }
func flags(x uint8) (uint8, uint8, uint8, uint8) {
 x |= 0x90
 a := x
 x &= 0xbe
 b := x
 x ^= 0x16
 c := x
 x &^= 0x80
 return a,b,c,x
}
GO
cat >"$w/control/offset_test.go" <<'GO'
package control
import "testing"
func TestUpdates(t *testing.T) {
 c := &cursor{offset:255, count:-9223372036854775808}
 alias := c
 advance(c)
 if alias.offset!=0 || alias.count!=9223372036854775807 { t.Fatalf("pointer increment did not wrap through alias") }
 a,b,c2,d:=flags(0x43)
 if a!=0xd3 || b!=0x92 || c2!=0x84 || d!=0x04 { t.Fatalf("bitwise updates lost their typed value") }
}
GO
(cd "$w/control";go test -buildvcs=false -count=1 .)
"$w/rusty" translate --source "$w/control" --package . --out "$w/control-rust"
cargo test --offline --locked --lib --manifest-path "$w/control-rust/Cargo.toml"
cargo test --offline --locked --release --lib --manifest-path "$w/control-rust/Cargo.toml"
echo 'PASS: unchanged Go slicereader and original test; 1,120 cursor, LE, ULEB, short/zero reads, seek and alias records in each native profile; copy fault and noncertified unsafe rejected'
