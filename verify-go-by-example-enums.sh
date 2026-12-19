#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 EXACT_GO2RUST PINNED_ENUMS_GO" >&2; exit 2; }
compiler=$(realpath -e -- "$1")
original=$(realpath -e -- "$2")
[[ -x $compiler ]]
[[ $(git hash-object --no-filters -- "$original") == c0cf90c4211b412edde92692dad2d1df4e048944 ]]
[[ $(sha256sum "$original" | awk '{print $1}') == 67a2aac8d10eed0ece95e5354dda5ca9d6e6aa0023454444562c4255d17829f2 ]]
unset GOCACHEPROG GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR GOTRACEBACK
if [[ -n ${RG_ENUM_GOCACHEPROG:-} ]]; then export GOCACHEPROG="$RG_ENUM_GOCACHEPROG"; fi
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 GOEXPERIMENT= GOFLAGS= GOWORK=off CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off GOPROXY=off GOSUMDB=off
[[ $(go env GOVERSION) == go1.26.3 && $(go version -m "$compiler" | awk 'NR == 1 { print $NF }') == go1.26.3 ]]
sys=$(rustc --print sysroot)/bin
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/tools" "$w/home" "$w/run"
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$t")")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 2; fi
module() {
 mkdir "$w/$1"
 printf 'module example.invalid/enums/%s\n\ngo 1.26.3\n' "$1" >"$w/$1/go.mod"
}
translate() {
 timeout 45s "$compiler" translate --source "$w/$1" --package . --tests omit --postprocess none --out "$w/$1-rust"
}
go_program() {
 (cd "$w/$1"; timeout 45s go build -p 1 -buildvcs=false -o "$w/native" .)
}
compare() {
 local sample=$1 status=$2 rc=0 profile
 local -a flags
 go_program "$sample"
 GOTRACEBACK=none timeout 10s "$w/native" >"$w/$sample.go-out" 2>"$w/$sample.go-err" || rc=$?
 [[ $rc == "$status" ]]
 translate "$sample"
 [[ -f "$w/$sample-rust/src/go_terminal_text_panic.rs" ]]
 if [[ $sample == unchanged ]]; then cmp "$original" "$w/$sample/enums.go"; fi
 rm -rf -- "$w/$sample" "$w/native"
 for profile in debug release; do
  flags=(); if [[ $profile == release ]]; then flags+=(--release); fi
  (cd "$w/$sample-rust"; timeout 45s env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" build --offline --locked --quiet "${flags[@]}")
  rc=0
  (cd "$w/run"; timeout 10s env -i PATH="$w/run" HOME="$w/home" "$w/$sample-rust/target/$profile/go2rust-output") >"$w/$sample.rust-out" 2>"$w/$sample.rust-err" || rc=$?
  [[ $rc == "$status" ]]
  cmp "$w/$sample.go-out" "$w/$sample.rust-out"
  cmp "$w/$sample.go-err" "$w/$sample.rust-err"
  rm -rf -- "$w/$sample-rust/target"
 done
}
module unchanged
cp -- "$original" "$w/unchanged/enums.go"
compare unchanged 0
printf 'connected\nidle\n' | cmp - "$w/unchanged.go-out"
[[ ! -s "$w/unchanged.go-err" ]]
module terminal
cat >"$w/terminal/main.go" <<'GO'
package main
import f "fmt"
type Phase int32
type Alias = Phase
var names = map[Phase]string{7:"payload\x00\xff\nlast\n"}
func (p Phase) String() string { return names[p] }
func argument(p Phase) Phase { f.Println("evaluated"); return p }
func main() {
 f.Println("before")
 var p Alias = 7
 f.Println(f.Errorf("normal %% %s", p))
 panic(f.Errorf("bad %% %s", argument(p)))
 f.Println("unreachable")
}
GO
compare terminal 2
python3 -I - "$w" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
if (p / "terminal.go-out").read_bytes() != b"before\nnormal % payload\x00\xff\nlast\n\nevaluated\n":
    raise SystemExit("unexpected Go output before panic")
if (p / "terminal.go-err").read_bytes() != b"panic: bad % payload\x00\xff\n\tlast\n\t\n":
    raise SystemExit("unexpected Go diagnostic bytes")
PY
input() {
 module "$1"
 printf 'package main\nimport "fmt"\ntype V int\nfunc (V) String() string { return "err" }\n' >"$w/$1/main.go"
 cat >>"$w/$1/main.go"
}
refuse() {
 local case=$1 expected=$2 rc=0
 go_program "$case"
 rm -- "$w/native"
 translate "$case" >"$w/diag" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/$case-rust" && ! -L "$w/$case-rust" ]] || { cat "$w/diag" >&2; exit 1; }
 python3 -I - "$w/diag" "$expected" <<'PY'
import json
from pathlib import Path
import sys
d = json.loads(Path(sys.argv[1]).read_text())
if d.get("code") != "unsupported" or sys.argv[2] not in d.get("detail", ""):
    raise SystemExit(f"unexpected refusal: {d}")
PY
}
input recoverable <<'GO'
func fail() { panic(fmt.Errorf("%s", V(1))) }
func main() {
 defer func() {
  r := recover()
  err, ok := r.(error)
  if !ok { panic("this panic value must not become a string") }
  fmt.Println(err.Error())
 }()
 fail()
}
GO
go_program recoverable
GOTRACEBACK=none timeout 10s "$w/native" >"$w/catch"
printf 'err\n' | cmp - "$w/catch"
refuse recoverable 'standalone terminal stock text error panic requires'
input deferred <<'GO'
func fail() { panic(fmt.Errorf("%s", V(1))) }
func main() { defer fmt.Println("deferred"); fail() }
GO
refuse deferred 'standalone terminal stock text error panic requires'
input wrapped <<'GO'
func main() { panic(fmt.Errorf("%s: %w", V(1), fmt.Errorf("cause"))) }
GO
refuse wrapped 'unsupported builtin panic'
input nil_error <<'GO'
func main() { var e error; fmt.Println("before"); panic(e) }
GO
refuse nil_error 'unsupported builtin panic'
input formatter <<'GO'
func main() { fmt.Println(fmt.Errorf("%s", V(1))) }
func (V) Format(s fmt.State, c rune) { s.Write([]byte("priority")) }
GO
refuse formatter 'format supports exact builtin scalars'
input error_method <<'GO'
func (V) Error() string { return "priority" }
func main() { fmt.Println(fmt.Errorf("%s", V(1))) }
GO
refuse error_method 'format supports exact builtin scalars'
printf '%s\n' 'PASS: unchanged Enums, exact no-trace terminal error bytes/status, six Go-valid refusal controls.'
