#!/usr/bin/env bash
# Test standard strings.Builder with a same-package type alias and helper.
set -euo pipefail
test "$#" = 1
cli=$(realpath -e "$1")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w/src" "$w/path" "$w/home"
export GOWORK=off GOENV=off GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=
test "$(go version)" = 'go version go1.26.3 linux/amd64'
cat >"$w/src/go.mod" <<'GO'
module example.org/buildertext

go 1.26.0
GO
cat >"$w/src/builder.go" <<'GO'
package buildertext

import "strings"

type buffer = strings.Builder

func fresh() *buffer { return &buffer{} }
func put(b *buffer, s string) (int, error) { return b.WriteString(s) }
func putRune(b *buffer, r rune) (int, error) { return b.WriteRune(r) }
GO
cat >"$w/src/builder_test.go" <<'GO'
package buildertext

import "testing"

func TestBuilderText(t *testing.T) {
    b := fresh()
    if b.Len() != 0 { t.Fatal("new length") }
    n, err := put(b, "")
    if n != 0 || err != nil { t.Fatal("empty write") }
    n, err = put(b, "A\x00")
    if n != 2 || err != nil { t.Fatal("string count") }
    before := b.String()
    n, err = putRune(b, '界')
    if n != 3 || err != nil { t.Fatal("rune byte count") }
    n, err = put(b, before)
    if n != 2 || err != nil { t.Fatal("snapshot write") }
    if before != "A\x00" || b.String() != "A\x00界A\x00" || b.Len() != 7 {
        t.Fatal("content or snapshots")
    }
}
GO
(cd "$w/src"; go test -count=1 -run '^TestBuilderText$' -v .) | tee "$w/go.log"
grep -Eq '^--- PASS: TestBuilderText \(' "$w/go.log"
"$cli" translate --source "$w/src" --package . --tests unit-examples --postprocess none --out "$w/rust"
rm -r -- "$w/src"
rustbin="$(rustc --print sysroot)/bin"
for exe in cargo rustc rustdoc; do ln -s "$rustbin/$exe" "$w/path/$exe"; done
for exe in cc gcc as ar ld; do ln -s "$(command -v "$exe")" "$w/path/$exe"; done
if PATH="$w/path" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
    flags=(); [[ $profile != release ]] || flags=(--release)
    (cd "$w/rust"; env -i "PATH=$w/path" "HOME=$w/home" "TMPDIR=$w" CARGO_NET_OFFLINE=true CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
        cargo test --offline --locked --lib "${flags[@]}" -- --nocapture) | tee "$w/$profile.log"
    grep -Eq 'test [^ ]*TestBuilderText \.\.\. ok' "$w/$profile.log"
    grep -Fq '1 passed; 0 failed; 0 ignored;' "$w/$profile.log"
done
