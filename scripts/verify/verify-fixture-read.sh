#!/usr/bin/env bash
# The opted-in fixture reader must be self-contained and preserve ordinary
# Go ReadFile bytes, nil/missing and capacity for captured regular files.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export RUSTFLAGS="-Awarnings" RUSTDOCFLAGS="-Awarnings"
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/testdata" "$w/empty/testdata"
printf 'module example.org/fixtureread\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/read.go" <<'GO'
package fixtureread
import "os"

func readFixture(path string) ([]byte,error) { return os.ReadFile(path) }
GO
cat >"$w/go/read_test.go" <<'GO'
package fixtureread
import "testing"

func TestFixtures(t *testing.T) {
    data, err := readFixture("testdata/raw.txt")
    if err!=nil {t.Fatal(err)}
    if data==nil || len(data)!=5 || cap(data)!=512 {
        t.Fatal("small fixture shape")
    }
    if data[0]!=0xff || data[2]!=0 || data[4]!='\n' {t.Fatal("raw fixture bytes")}
    data[1]=7
    visible:=data[:cap(data)]
    if visible[511]!=0 {t.Fatal("fixture tail must be writable zero storage")}
    visible[511]=19
    again,err:=readFixture("testdata/raw.txt")
    if err!=nil {t.Fatal(err)}
    if again[1]!=0x81 {t.Fatal("fixture reads must be fresh")}
    extra:=again[:cap(again)]
    if extra[511]!=0 {t.Fatal("separate fixture reads unexpectedly alias")}
    empty,err:=readFixture("testdata/empty.txt")
    if err!=nil {t.Fatal(err)}
    if empty==nil || len(empty)!=0 || cap(empty)!=512 {t.Fatal("empty is nonnil")}
    big,err:=readFixture("testdata/big.txt")
    if err!=nil {t.Fatal(err)}
    if len(big)!=4097 || cap(big)!=4098 || big[4096]!='z' {t.Fatal("large fixture shape")}
    none,err:=readFixture("testdata/ghost\xff.txt")
    if none!=nil || err==nil {t.Fatal("missing is nil with an error")}
    if err.Error()!="open testdata/ghost\xff.txt: no such file or directory" {t.Fatal(err)}
}
GO
printf '\377\201\000\376\n' >"$w/go/testdata/raw.txt"
: >"$w/go/testdata/empty.txt"
python3 - "$w/go/testdata/big.txt" <<'PY'
import sys
with open(sys.argv[1], "wb") as p: p.write(b"x"*4096+b"z")
PY
(cd "$w/go"; go test -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -count=1 -v .)
translate() {
    "$w/gopher" translate --source "$w/go" --package . --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none "$@"
}
if translate --out "$w/refused" >"$w/refusal" 2>&1; then
    echo 'ambient os.ReadFile must not be admitted' >&2; exit 1
fi
grep -F 'unsupported import os' "$w/refusal" >/dev/null
test ! -e "$w/refused"
translate --test-fixtures testdata --out "$w/rust"
python3 - "$w/rust/go2rust-fixture-read.json" <<'PY'
import json,sys
with open(sys.argv[1]) as f: p=json.load(f)
assert p["ambient_os_access"] is False
assert p["sha256"]=="85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"
PY
# Replay without the Go input tree where the harness expected it, and
# with an incorrect same-name file in the testing process's ambient cwd.
mv "$w/go" "$w/input-moved"
printf 'incorrect raw bytes' >"$w/empty/testdata/raw.txt"
(cd "$w/rust"; cargo test --lib --quiet --offline --locked -- --list)
for mode in debug release; do
    opt=()
    if [[ "$mode" == release ]]; then opt+=(--release); fi
    (cd "$w/rust"; cargo test --lib --no-run --quiet --offline --locked "${opt[@]}")
    mapfile -t executables < <(find "$w/rust/target/$mode/deps" -maxdepth 1 -type f -perm -100 -name 'go2rust_output-*')
    [[ ${#executables[@]} == 1 ]]
    (cd "$w/empty"; env -i PATH="$w/empty" "${executables[0]}" --nocapture) >"$w/$mode.log" 2>&1
    grep -F '1 passed; 0 failed' "$w/$mode.log" >/dev/null
done
# A plausible wrong capacity implementation must keep test state valid but
# fail the unchanged assertion. Keep the pre-mutation result as evidence.
grep -F '.max(512)' "$w/rust/src/go_slice.rs" >/dev/null
sed -i 's/expect("fixture too large").max(512)/expect("fixture too large").max(256)/' "$w/rust/src/go_slice.rs"
if (cd "$w/rust"; cargo test --lib --quiet --offline --locked -- --nocapture) >"$w/wrong" 2>&1; then
    echo 'fixture capacity mutation survived' >&2; exit 1
fi
grep -F 'small fixture shape' "$w/wrong" >/dev/null
# Qualify the synthetic scope rule separately: it intentionally does not
# pretend that file existence outside the captured directory was checked.
cat >>"$w/rust/src/lib.rs" <<'RUST'
#[test]
fn fixture_scope_is_closed() {
    use crate::go_slice::is_regular_fixture_path as in_scope;
    let root = crate::go_fixtures::ROOT;
    assert!(in_scope(b"testdata/raw.txt", root));
    assert!(in_scope(b"testdata/missing\xff.txt", root));
    for path in [b"../escape".as_slice(), b"testdata/", b"testdata", b"testdata/..",
        b"testdata/a/b", b"testdata/./raw.txt", b"testdata-match/a", b"testdata/a\0b"] {
        assert!(!in_scope(path,root));
    }
}
RUST
(cd "$w/rust"; cargo test --lib --quiet --offline --locked fixture_scope_is_closed)
printf 'fixture ReadFile: Go/native shape, raw bytes, nil and reslicing match; closed scope, ambient decoy and wrong-capacity checks passed\n'
