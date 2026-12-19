#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd)
rust_version=$(rustc --version 2>/dev/null) || rust_version="not found"
case "$rust_version" in
    "rustc 1.93.1 "*) ;;
    *) printf 'kr/text replay requires Rust 1.93.1; found %s\n' "$rust_version" >&2; exit 2 ;;
esac
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS=
test "$(go env GOVERSION):$(go env GOOS):$(go env GOARCH)" = go1.26.3:linux:amd64
profile=go1.26.3-linux-amd64-v1-heap-noinline
goflag='-gcflags=all=-d=variablemakethreshold=0 -l'
mkdir -p "$w/go/cmd/oracle" "$w/empty"
cp "$d/upstream/go-kr-text/"*.go "$w/go/"
(cd "$w/go"; sha256sum -c <<'SUMS'
e0e03bff9f335dc09e45b7dcc4a2fa4cda2728007140facfb1fb9ccf7934d4bd  doc.go
a8130a139bac59170bfbe2f27f55ef634d56a6f88586c234e66db3a5cfc857d1  indent.go
1a587df351713f3778fc97869c27d92dace59a99ce7e6b2783f49d6e01f7d669  indent_test.go
49120ca9b10c8a57bdc03de4bc4c03a8e8b1f92d8bf555a55413e40618b453ea  wrap.go
7bad83644f5a0c6a5b082a992edc84f7f5f30c277563e64e16d8da728dc81774  wrap_test.go
SUMS
)
# The selected root library has no external imports; the upstream repository
# also ships a separate command that requires a tty dependency.
printf 'module github.com/kr/text\ngo 1.26.3\n' >"$w/go/go.mod"
cp "$d/oracle/kr-text/go.go.txt" "$w/go/cmd/oracle/main.go"
(cd "$w/go"; go test -pgo=off -buildvcs=false "$goflag" -count=1 -v .) >"$w/go-tests.log"
grep '^--- PASS: Test' "$w/go-tests.log" | awk '{print $3}' | sort >"$w/go-tests.list"
printf 'TestIndent\nTestIndentWriter\nTestWrap\nTestWrapBug1\nTestWrapNarrow\nTestWrapOneLine\n' | cmp - "$w/go-tests.list"
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
for out in crate repeat; do
    "$w/rusty" translate --source "$w/go" --package . --tests unit --test-file indent_test.go \
        --test-file wrap_test.go --append-profile "$profile" --postprocess none --out "$w/$out"
done
diff -ru "$w/crate" "$w/repeat"
# A launch-directory lookup can select a different Go under toolchain
# auto-selection. Reuse the source-module GOROOT obtained during the
# profile check rather than asking for GOROOT again from this directory.
mkdir "$w/go-wrapper" "$w/launch"
cat >"$w/go-wrapper/go" <<'SH'
#!/bin/sh
if [ "$#" -eq 3 ] && [ "$1" = env ] && [ "$2" = -json ] &&
    [ "$3" = GOROOT ] && [ "${PWD}" != "$RG_GO_SOURCE" ]; then
    printf '{"GOROOT":"%s"}\n' "$RG_WRONG_GO_ROOT"
    exit 0
fi
exec "$RG_PINNED_GO" "$@"
SH
chmod +x "$w/go-wrapper/go"
pinned_go=$(command -v go)
(cd "$w/launch"; RG_PINNED_GO="$pinned_go" RG_GO_SOURCE="$w/go" RG_WRONG_GO_ROOT="$w/unavailable-toolchain" \
    PATH="$w/go-wrapper:$PATH" "$w/rusty" translate --source "$w/go" --package . --tests unit \
    --test-file indent_test.go --test-file wrap_test.go --append-profile "$profile" \
    --postprocess none --out "$w/from-launch")
diff -ru "$w/crate" "$w/from-launch"
# Ignore only Cargo's root build cache, not nested emitted source.
mkdir "$w/archive"
(
    shopt -s dotglob nullglob
    for entry in "$d/generated/kr-text/"*; do
        if [ "$entry" = "$d/generated/kr-text/target" ] && [ -d "$entry" ]; then continue; fi
        cp -a -- "$entry" "$w/archive/"
    done
)
diff -ru "$w/archive" "$w/crate"
mkdir -p "$w/crate/src/bin"
cp "$d/oracle/kr-text/rust.rs" "$w/crate/src/bin/oracle.rs"
(cd "$w/go"; go build -pgo=off -buildvcs=false "$goflag" -o "$w/go-oracle" ./cmd/oracle)
python3 "$d/oracle/kr-text/cases.py" >"$w/cases"
"$w/go-oracle" "$w/cases" >"$w/go.out"
test "$(wc -l < "$w/go.out")" -eq 3774
printf '%s  %s\n' 2c7ad630d7949ad31a63adce6d724e46fea287129ceb47f666036d356cbca5d6 "$w/go.out" | sha256sum -c
mkdir "$w/refuse"
printf 'module example.org/byte-capacity-control\ngo 1.26.3\n' >"$w/refuse/go.mod"
cat >"$w/refuse/source.go" <<'GO'
package controls
import "bytes"
func Escape(s string) [][]byte { return bytes.Split([]byte(s), []byte(",")) }
GO
(cd "$w/refuse"; go test -pgo=off -buildvcs=false "$goflag" .)
if "$w/rusty" translate --source "$w/refuse" --package . --tests omit --postprocess none \
    --append-profile "$profile" --out "$w/refused" >"$w/refuse.log" 2>&1; then
    echo 'unproved split source capacity accepted'; exit 1
fi
grep -q 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/refuse.log"
test ! -e "$w/refused"
cat >"$w/refuse/source.go" <<'GO'
package controls
func Heap(x []string) [][]byte {
    a := make([][]byte,1)
    a[0] = []byte(x[0])
    return a
}
GO
(cd "$w/refuse"; go test -pgo=off -buildvcs=false .)
if "$w/rusty" translate --source "$w/refuse" --package . --tests omit --postprocess none \
    --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/refused" >"$w/refuse.log" 2>&1; then
    echo 'stored dynamic copy admitted without no-inline profile'; exit 1
fi
grep -q 'stored string-to-byte copy requires the pinned no-inline append profile' "$w/refuse.log"
test ! -e "$w/refused"
cat >"$w/refuse/source.go" <<'GO'
package controls
import ("bytes"; "io")
type writer struct{}
func (w *writer) Write(p []byte) (int,error) { return cap(p),nil }
func open() io.Writer { return &writer{} }
func makeActive(b []byte) [][]byte { return bytes.Split(b, []byte(",")) }
func Bad(s string) (int,error) { w:=open(); return w.Write([]byte(s)) }
GO
(cd "$w/refuse"; go test -pgo=off -buildvcs=false "$goflag" .)
if "$w/rusty" translate --source "$w/refuse" --package . --tests omit --postprocess none \
    --append-profile "$profile" --out "$w/refused" >"$w/refuse.log" 2>&1; then
    echo 'capacity-observing writer was treated as contents-only'; exit 1
fi
grep -q 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/refuse.log"
test ! -e "$w/refused"
cat >"$w/refuse/source.go" <<'GO'
package controls
import "bytes"
func Mark(s []byte) []byte { s[0]='x'; return s }
func Bad(d int, s []byte) [][]byte { return bytes.Split([]byte{byte(10/d)},Mark(s)) }
GO
(cd "$w/refuse"; go test -pgo=off -buildvcs=false "$goflag" .)
if "$w/rusty" translate --source "$w/refuse" --package . --tests omit --postprocess none \
    --append-profile "$profile" --out "$w/refused" >"$w/refuse.log" 2>&1; then
    echo 'unordered Split arguments accepted'; exit 1
fi
grep -q 'mix.*calls.*potentially trapping operands' "$w/refuse.log"
test ! -e "$w/refused"
cat >"$w/refuse/source.go" <<'GO'
package controls
func Other(s string) []byte { return []byte(s) }
func Same(a [][]byte, x []string) bool {
    a[0] = []byte(x[0])
    return cap(a[0]) == cap(Other(x[0]))
}
GO
cat >"$w/refuse/source_test.go" <<'GO'
package controls
import "testing"
func TestSame(t *testing.T) {
    if !Same(make([][]byte, 1), []string{"abc"}) { t.Fatal("native capacities differ") }
}
GO
(cd "$w/refuse"; go test -pgo=off -buildvcs=false "$goflag" .)
if "$w/rusty" translate --source "$w/refuse" --package . --tests omit --postprocess none \
    --append-profile "$profile" --out "$w/refused" >"$w/refuse.log" 2>&1; then
    echo 'standalone stored string copy did not activate capacity checking'; exit 1
fi
grep -q 'unmodeled slice capacity in a graph using checked stored string-to-byte conversions' "$w/refuse.log"
test ! -e "$w/refused"
cat >"$w/refuse/source.go" <<'GO'
package controls
func Other(s string) []byte { return []byte(s) }
GO
cat >"$w/refuse/source_test.go" <<'GO'
package controls
import "testing"
func TestLogCap(t *testing.T) {
    t.Log("plain diagnostic")
    if cap(Other("abc")) != 8 { t.Fatal("native capacity differs") }
}
GO
(cd "$w/refuse"; go test -pgo=off -buildvcs=false "$goflag" .)
if "$w/rusty" translate --source "$w/refuse" --package . --tests unit --test-file source_test.go --postprocess none \
    --append-profile "$profile" --out "$w/refused" >"$w/refuse.log" 2>&1; then
    echo 'standalone plain test control did not activate capacity checking'; exit 1
fi
grep -q 'unmodeled slice capacity in a graph using new plain test diagnostics or failure control' "$w/refuse.log"
test ! -e "$w/refused"
cat >"$w/refuse/source.go" <<'GO'
package controls
var suffix = []byte{33}
func Other(s string) []byte { return []byte(s) }
func ResultCap(s string) int {
    b := Other(s)
    b = append(b, suffix...)
    return cap(b)
}
GO
cat >"$w/refuse/source_test.go" <<'GO'
package controls
import "testing"
func TestResultCap(t *testing.T) {
    if ResultCap("1234567") != 8 { t.Fatal("native append capacity differs") }
}
GO
(cd "$w/refuse"; go test -pgo=off -buildvcs=false "$goflag" .)
if "$w/rusty" translate --source "$w/refuse" --package . --tests omit --postprocess none \
    --append-profile "$profile" --out "$w/refused" >"$w/refuse.log" 2>&1; then
    echo 'constant byte literal did not activate capacity checking'; exit 1
fi
grep -q 'unmodeled slice capacity in a graph using private constant byte data' "$w/refuse.log"
test ! -e "$w/refused"
echo 'Seven capacity and ordering refusals: PASS'
for mode in debug release; do
    flags=(); if [[ $mode == release ]]; then flags=(--release); fi
    cargo test --offline --locked --manifest-path "$w/crate/Cargo.toml" --target-dir "$w/build" \
        --lib --no-run --message-format=json "${flags[@]}" >"$w/cargo.jsonl"
    test_bin=$(python3 - "$w/cargo.jsonl" <<'PY'
import json,sys
b=[]
for l in open(sys.argv[1]):
    p=json.loads(l)
    if p.get("reason")=="compiler-artifact" and p.get("executable") and p["profile"]["test"]:
        b.append(p["executable"])
assert len(b)==1,b
print(b[0])
PY
)
    (cd "$w/empty"; env -i PATH= "$test_bin" --list) |
      sed -n 's/^.*::g_\(Test[^:]*\): test$/\1/p' | sort >"$w/rust-tests.list"
    cmp "$w/go-tests.list" "$w/rust-tests.list"
    (cd "$w/empty"; env -i PATH= "$test_bin" --test-threads=1)
    cargo build --offline --locked --manifest-path "$w/crate/Cargo.toml" --target-dir "$w/build" \
        --bin oracle "${flags[@]}"
    (cd "$w/empty"; env -i PATH= "$w/build/$mode/oracle" "$w/cases") >"$w/$mode.out"
    cmp "$w/go.out" "$w/$mode.out"
    printf '%s: six original tests and 3,774 independently compared Go/Rust records\n' "$mode"
done

# Detect a wrong aliasing implementation while preserving contents/length.
python3 - "$w/crate/src/go_std.rs" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1])
s=p.read_text()
source="parts.push(src.view(Some(start), Some(end), Some(end)));"
assert s.count(source)==2
p.write_text(s.replace(source,"parts.push(Slice::literal(s[start..end].to_vec()));"))
PY
cargo build --offline --locked --manifest-path "$w/crate/Cargo.toml" --target-dir "$w/build" --bin oracle
(cd "$w/empty"; env -i PATH= "$w/build/debug/oracle" "$w/cases") >"$w/mutant.out"
grep ' alias ' "$w/go.out" >"$w/go-alias.out"
grep ' alias ' "$w/mutant.out" >"$w/rust-alias.out"
alias_cmp=0
cmp -s "$w/go-alias.out" "$w/rust-alias.out" || alias_cmp=$?
if [ "$alias_cmp" -ne 1 ]; then
    echo "alias-specific mutation must change parity (cmp exit $alias_cmp)" >&2
    exit 1
fi

bash "$d/scripts/verify/verify-stored-byte-capacity.sh" "$w/rusty"

echo 'kr/text v0.2.0, five original source files, pinned no-inline Linux/amd64: PASS'
