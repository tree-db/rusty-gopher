#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 COMPILER FRESH_OUTPUT" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.."; pwd -P)
p="$d/oracle/native-byte-trim"
c=$(realpath -e "$1"); mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{source,semantics,home,tools}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(go version -m "$c" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
for q in source semantics; do printf 'module proof.local/byte-trim\n\ngo 1.26.3\n' > "$w/$q/go.mod"; done
cp "$p/main.go.in" "$w/source/main.go"
cp "$p/cutset.go.in" "$w/source/cutset.go"
cp "$p/callback-live.go.in" "$w/semantics/main.go"
(cd "$w/source"; go run -p 1 -buildvcs=false .) > "$out/go.stdout"
cmp "$p/expected" "$out/go.stdout"
(cd "$w/semantics"; go run -p 1 -buildvcs=false .) > "$out/go-runtime-only.stdout"
printf 'rune 65533\nrune 97\nreturned 2 2 c2a0\n' | cmp - "$out/go-runtime-only.stdout"
translate(){ "$c" translate --source "$1" --package . --tests omit --postprocess none --out "$2"; }
translate "$w/source" "$w/rust"; translate "$w/source" "$w/twin"
diff -rq "$w/rust" "$w/twin"
cp -a "$w/rust" "$out/generated"
rm -rf "$w/source" "$w/semantics" "$w/twin"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 (cd "$w/rust"; env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@" )
}
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 native run --offline --locked --quiet "${flags[@]}" >"$out/rust-$mode.stdout"
 cmp "$out/go.stdout" "$out/rust-$mode.stdout"
done
# Runtime contract, not compiler support for source closures: the actual
# generated runtime receives a test closure mutating its live shared bytes.
cp "$w/rust/src/go_std.rs" "$w/go_std.pristine"
cat "$p/callback-live-test.rs.in" >> "$w/rust/src/go_std.rs"
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 native test --offline --locked --quiet "${flags[@]}" rechecks_width_after_callback >"$out/mutable-callback-$mode.log"
 grep -Fq '1 passed; 0 failed' "$out/mutable-callback-$mode.log"
done
cp "$w/go_std.pristine" "$w/rust/src/go_std.rs"
python3 -I -B - "$w/rust/src/go_std.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
assert s.count('if !discard(r)')==1
p.write_text(s.replace('if !discard(r)','if discard(r)',1))
PY
native run --offline --locked --quiet --release >"$out/predicate-mutant.stdout"
grep -Fqx 'right 6 7 false' "$out/predicate-mutant.stdout"
if cmp -s "$out/go.stdout" "$out/predicate-mutant.stdout"; then exit 1; fi
atomic() {
 local n=$1 expected=$2 rc=0; local q="$w/control-$n"
 mkdir -p "$q"; printf 'module proof.local/reject-byte-trim\n\ngo 1.26.3\n' >"$q/go.mod"; cat >"$q/p.go"
 (cd "$q"; go build -p 1 -buildvcs=false .)
 translate "$q" "$w/refused-$n" >"$out/refused-$n.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/refused-$n" && ! -L "$w/refused-$n" ]]
 grep -Fq -- "$expected" "$out/refused-$n.log"
}
atomic inline "bytes.TrimRightFunc requires a direct private Go rune predicate" <<'GO'
package p
import "bytes"
func F(s []byte) []byte { return bytes.TrimRightFunc(s,func(r rune)bool{return r==' '}) }
GO
atomic dynamic-cutset "bytes.TrimLeft requires a string constant or a proved private read-only global cutset" <<'GO'
package p
import "bytes"
func F(s []byte, c string) []byte { return bytes.TrimLeft(s,c) }
GO
cutset_refusal="bytes.TrimLeft requires a string constant or a proved private read-only global cutset"
for n in rebound-cutset addressed-cutset ranged-cutset; do
 mkdir "$w/control-$n"
done
cat >"$w/control-rebound-cutset/z_effect.go" <<'GO'
package p
func Rebind() { cut += "x" }
GO
cat >"$w/control-addressed-cutset/z_effect.go" <<'GO'
package p
func Alias() *string { return &(cut) }
GO
cat >"$w/control-ranged-cutset/z_effect.go" <<'GO'
package p
func RebindByRange(a []string) { for _, (cut) = range a {} }
GO
for n in rebound-cutset addressed-cutset ranged-cutset; do
 atomic "$n" "$cutset_refusal" <<'GO'
package p
import "bytes"
var cut = "\t"
func F(s []byte) []byte { return bytes.TrimLeft(s, cut) }
GO
done
atomic exported-cutset "$cutset_refusal" <<'GO'
package p
import "bytes"
var Cut = "\t"
func F(s []byte) []byte { return bytes.TrimLeft(s, Cut) }
GO
mkdir "$w/control-runtime-init-cutset"
cat >"$w/control-runtime-init-cutset/z_effect.go" <<'GO'
package p
var cut = Init()
func Init() string { return " " }
GO
atomic runtime-init-cutset "$cutset_refusal" <<'GO'
package p
import "bytes"
func F(s []byte) []byte { return bytes.TrimLeft(s, cut) }
GO
atomic grouped "parenthesized builtin is not lowered with native live byte trim adapters" <<'GO'
package p
import "bytes"
func F(s []byte) []byte { return bytes.TrimLeft(s," ") }
func L(s string) int { return (len)(s) }
GO
atomic uncaptured-cap "dynamic string-to-byte conversion may expose unmodeled slice capacity" <<'GO'
package p
import "bytes"
//go:noinline
func F(s string) int { return cap(bytes.TrimLeft([]byte(s), " ")) }
GO
goroot=$(go env GOROOT)
(cd "$goroot/src/mime/quotedprintable"; sha256sum -c "$p/mime-source.sha256")
go test -p 1 -count=1 -v mime/quotedprintable > "$out/mime-go-original.log"
for mode in omit unit-examples; do
 rc=0
 "$c" translate --stock-stdlib --source "$goroot/src" --package ./mime/quotedprintable --tests "$mode" --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$out/mime-$mode" >"$out/mime-$mode.log" 2>&1 || rc=$?
 if [[ $rc != 0 ]]; then [[ $rc == 2 && ! -e "$out/mime-$mode" && ! -L "$out/mime-$mode" ]]; fi
 printf '%s %d\n' "$mode" "$rc"
done | tee "$out/mime-probe-status"
echo "PASS: byte trim witness and callback mutation; stock MIME probe recorded separately (emission is not native qualification)"
