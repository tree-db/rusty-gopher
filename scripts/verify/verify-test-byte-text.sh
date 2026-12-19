#!/usr/bin/env bash
# Exact Go diagnostic %s for byte slices, with side effects and failure scope.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_PROFILE_TEST_DEBUG=0
export RUSTFLAGS=-Awarnings
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/testbytetext\ngo 1.26.0\n' >"$w/go/go.mod"
printf 'package sample\n' >"$w/go/sample.go"
cat >"$w/go/sample_test.go" <<'GO'
package sample
import("fmt";"testing")
func later(b []byte) []byte {
    fmt.Println("LATER-ONCE")
    b[1]=255
    return b[1:2]
}
func TestByteText(t *testing.T) {
    b:=[]byte{65,66,0,254}
    r:=t.Run("byte-errors",func(c *testing.T) {
        var nilByte []byte
        c.Errorf("OBS-ERROR [%s]|[%s]|[%s]|[%s]|%s%%", b, later(b), nilByte, []byte{}, "text")
        fmt.Println("NONFATAL CONTINUED")
    })
    s:=t.Run("byte-fatal",func(c *testing.T) {
        c.Fatalf("OBS-FATAL [%s]", b[2:])
        fmt.Println("FATAL CONTINUED")
    })
    t.Logf("OBS-LOGF [%s]", b)
    fmt.Println("RESULT",r,s)
}
GO
if (cd "$w/go"; go test -buildvcs=false -count=1 -v .) >"$w/go.log" 2>&1; then
    echo 'Go test should fail' >&2; exit 1
fi
"$w/gopher" translate --source "$w/go" --package . --postprocess none --out "$w/rust"
for mode in debug release; do
    opts=()
    if [[ $mode == release ]]; then opts=(--release); fi
    if (cd "$w/empty"; cargo test --quiet --offline --locked --manifest-path "$w/rust/Cargo.toml" "${opts[@]}" -- --nocapture --test-threads=1) >"$w/$mode.log" 2>&1; then
        echo 'Rust test should fail' >&2; exit 1
    fi
    grep -aFq '0 passed; 1 failed' "$w/$mode.log"
done
python3 - "$w/go.log" "$w/debug.log" "$w/release.log" <<'PY'
import sys
expected=[
    b'LATER-ONCE',
    b'OBS-ERROR [A\xff\x00\xfe]|[\xff]|[]|[]|text%',
    b'NONFATAL CONTINUED',
    b'OBS-FATAL [\x00\xfe]',
    b'OBS-LOGF [A\xff\x00\xfe]',
    b'RESULT false false',
]
for path in sys.argv[1:]:
    d=open(path,'rb').read()
    for s in expected:
        assert d.count(s)==1,(path,s,d)
    assert b'\nFATAL CONTINUED' not in d,path
    assert d.index(expected[0])<d.index(expected[1])<d.index(expected[2])<d.index(expected[3]),path
PY
cat >"$w/go/sample_test.go" <<'GO'
package sample
import("testing")
func calls() []byte { return []byte("text") }
func TestHazard(t *testing.T) {
    var b []byte
    t.Errorf("%s %s", b[1:], calls())
}
GO
(cd "$w/go"; go test -buildvcs=false -run '^$' .) >/dev/null
if "$w/gopher" translate --source "$w/go" --package . --postprocess none --out "$w/trap" >"$w/trap.log" 2>&1; then
    echo 'unsupported trap/call ordering should refuse' >&2; exit 1
fi
grep -aFq 'formatted arguments mix calls with potentially trapping operands' "$w/trap.log"
test ! -e "$w/trap"
printf 'Test byte text: native Go/Rust raw bytes, staged backing effects and child failure status verified; ambiguous order refused\n'
