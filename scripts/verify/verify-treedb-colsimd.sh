#!/usr/bin/env bash
# Usage: ./verify-treedb-colsimd.sh [current-go2rust]
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [current-go2rust]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{go-home,native-home,tmp,tools,src/cmd/observe}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == '1.93.1' ]]
src="$d/upstream/treedb-colsimd-22da8809"
oracles="$d/oracle/treedb-colsimd"
(cd "$src"; sha256sum -c "$oracles/sources.sha256")
cmp <(awk '{print $2}' "$oracles/sources.sha256" | LC_ALL=C sort) \
    <(cd "$src"; find . -type f -printf '%P\n' | LC_ALL=C sort)
cp -a "$src/internal" "$w/src/"
# Preserve the upstream module identity. This purego package needs no external dependency.
printf 'module treedb.dev\n\ngo 1.26.0\n' >"$w/src/go.mod"
cp "$oracles/observe.go.in" "$w/src/cmd/observe/main.go"
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
heap=-gcflags=all=-d=variablemakethreshold=0
translate() {
 GOFLAGS=-tags=purego "$c" translate --source "$w/src" --package ./internal/colsimd \
  --append-profile go1.26.3-linux-amd64-v1-heap-purego --postprocess none "$@"
}
(cd "$w/src"; go test -p 1 -tags=purego "$heap" -count=1 -v ./internal/colsimd) | tee "$w/go-original"
[[ $(grep -c '^--- PASS: Test' "$w/go-original") = 9 ]]
translate --tests omit --out "$w/portable"
translate --tests omit --out "$w/repeat"
diff -rq "$w/portable" "$w/repeat"
diff -rq "$w/portable" "$d/generated/treedb-colsimd-purego"
python3 -I - "$src" "$w/portable" <<'PY'
import hashlib, json, sys
from pathlib import Path
src, out = map(Path, sys.argv[1:])
data = json.loads((out/"go2rust-manifest.json").read_text())
names = ("colsimd", "dispatch_generic")
assert [(r["go"], r["rust"]) for r in data["files"]] == [
    (f"internal/colsimd/{name}.go", f"src/ported/internal/colsimd/{name}.rs") for name in names
], data
for r in data["files"]:
    assert r["role"] == "production"
    assert r["sha256"] == hashlib.sha256((src/r["go"]).read_bytes()).hexdigest()
assert len(list(out.rglob("*.go"))) == 0
provided = json.loads((out/"go2rust-stdlib-adapters.json").read_text())["provided"]
for symbol in ("OnesCount64", "TrailingZeros64"):
    assert any(s.startswith(f"math/bits.{symbol} (") for s in provided), provided
PY
rc=0
translate --tests unit-examples --out "$w/original-native" >"$w/original-native.log" 2>&1 || rc=$?
if [[ "$rc" != 2 || -e "$w/original-native" || -L "$w/original-native" ]]; then
 cat "$w/original-native.log" >&2; exit 1
fi
grep -F 'internal/colsimd/colsimd_test.go' "$w/original-native.log"
grep -Fq 'native legacy Rand local cannot escape, rebind, or use unsupported methods' "$w/original-native.log"
python3 -I "$oracles/cases.py" >"$w/cases"
(cd "$w/src"; go run -p 1 -tags=purego -buildvcs=false "$heap" ./cmd/observe) <"$w/cases" >"$w/expected"
[[ $(wc -l <"$w/expected") == 2048 ]]
printf '5a509f22847e36726927a487a9a508854418ec50f7d0cf3be64a57143b45f8d0  %s\n' "$w/expected" | sha256sum -c

# Directed typed-name and evaluation-order controls. Rust's real bits alias
# must map; a same-leaf project package must remain an ordinary package.
mkdir -p "$w/control"/{fakebits,names,badpop,badtz,folded,cmd/observe}
printf 'module replay.invalid/colbits\n\ngo 1.26.0\n' >"$w/control/go.mod"
cat >"$w/control/fakebits/fake.go" <<'GO'
package fakebits
func OnesCount64(x uint64) int { return 29 }
func TrailingZeros64(x uint64) int { return 37 }
GO
cat >"$w/control/names/names.go" <<'GO'
package names
import (mb "math/bits"; bits "replay.invalid/colbits/fakebits")
func Inspect(x uint64) (int,int,int,int) {
 return mb.OnesCount64(x), mb.TrailingZeros64(x), bits.OnesCount64(x), bits.TrailingZeros64(x)
}
GO
cat >"$w/control/badpop/bad.go" <<'GO'
package badpop
import mb "math/bits"
func mark(b []byte) int { b[0]=9; return 4 }
func Run(d int,b []byte) int { return mb.OnesCount64(uint64(10/d+mark(b))) }
GO
cat >"$w/control/badtz/bad.go" <<'GO'
package badtz
import mb "math/bits"
func mark(b []byte) int { b[0]=9; return 4 }
func Run(d int,b []byte) int {
 if false && mb.TrailingZeros64(0)!=0 { return 1 }
 return 10/d+mark(b)
}
GO
cat >"$w/control/folded/folded.go" <<'GO'
package folded
import mb "math/bits"
const N = len([1]func() int{func()int { return mb.OnesCount64(9) }})
func Call(v []byte) int { return len(v) }
func Folded(k int,v []byte) int { return N+10/k+Call(v) }
GO
cat >"$w/control/cmd/observe/main.go" <<'GO'
package main
import ("fmt"; "replay.invalid/colbits/folded"; "replay.invalid/colbits/names"; "replay.invalid/colbits/badpop"; "replay.invalid/colbits/badtz")
func observe(run func(int,[]byte)int) {
 b:=[]byte{7}
 defer func(){ fmt.Println(recover()!=nil,b[0]) }()
 run(0,b)
}
func main() {
 for _,x:=range []uint64{0,1<<63,^uint64(0)} { fmt.Println(names.Inspect(x)) }
 fmt.Println(folded.Folded(2,[]byte{1,2}))
 observe(badpop.Run); observe(badtz.Run)
}
GO
(cd "$w/control"; go run -p 1 -buildvcs=false ./cmd/observe) >"$w/controls.go"
cmp "$w/controls.go" <(printf '0 64 29 37\n1 63 29 37\n64 0 29 37\n8\ntrue 9\ntrue 9\n')
ctl() {
 "$c" translate --source "$w/control" --package "./$1" --tests omit --postprocess none --out "$w/$2"
}
for name in badpop badtz; do
 rc=0
 ctl "$name" "refused-$name" >"$w/$name.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/refused-$name" || -L "$w/refused-$name" ]]; then
  cat "$w/$name.log" >&2; exit 1
 fi
 grep -Fq 'native bit count graph mixes calls with potentially trapping operands' "$w/$name.log"
done
ctl folded folded-rust
[[ ! -e "$w/folded-rust/go2rust-stdlib-adapters.json" && ! -L "$w/folded-rust/go2rust-stdlib-adapters.json" ]]
ctl names names-rust
python3 -I - "$w/names-rust" "$w/folded-rust" <<'PY'
import json, sys
from pathlib import Path
for folder,symbol,args in (
    (sys.argv[1], "Inspect", """for x in [0,1<<63,u64::MAX] {
        let (a,b,c,d)=F(x); println!("{a} {b} {c} {d}");
    }"""),
    (sys.argv[2], "Folded", """println!("{}", F(2, go2rust_output::go_slice::Slice::literal(vec![1,2])));"""),
):
    p=Path(folder)
    key, = (f.parent.name for f in p.glob("src/groups/*/mod.rs")
            if f"g_{symbol}" in f.read_text())
    dst=p/"src/bin/observe.rs"
    dst.parent.mkdir(parents=True)
    dst.write_text(f"use go2rust_output::{key}::g_{symbol} as F;\nfn main() {{ {args} }}\n")
PY

# The Rust runtime receives only the observations and a Rust-only tool PATH.
rm -rf -- "$w/src" "$w/control"
sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go found on native tool PATH' >&2; exit 1; fi
native() {
 local folder=$1 profile=$2 mode=()
 if [[ "$profile" == release ]]; then mode=(--release); fi
 (cd "$folder"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 \
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run \
  --quiet --offline --locked "${mode[@]}" --bin observe)
}
native "$w/names-rust" debug | cmp - <(head -n 3 "$w/controls.go")
native "$w/folded-rust" debug | cmp - <(sed -n '4p' "$w/controls.go")
mkdir "$w/portable/src/bin"
cp "$oracles/observe.rs.in" "$w/portable/src/bin/observe.rs"
for profile in debug release; do
 native "$w/portable" "$profile" <"$w/cases" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
for name in wrong-pop wrong-tz; do
 cp -a "$w/repeat" "$w/$name"
 mkdir "$w/$name/src/bin"
 cp "$oracles/observe.rs.in" "$w/$name/src/bin/observe.rs"
 src_file="$w/$name/src/ported/internal/colsimd/colsimd.rs"
 case "$name" in
  wrong-pop) old='u64::count_ones('; new='u64::count_zeros(';;
  wrong-tz) old='u64::trailing_zeros('; new='u64::leading_zeros(';;
 esac
 grep -Fq "$old" "$src_file"
 sed -i "s/$old/$new/g" "$src_file"
 native "$w/$name" release <"$w/cases" >"$w/$name.out"
 rc=0; cmp -s "$w/expected" "$w/$name.out" || rc=$?
 [[ "$rc" == 1 ]] || { echo "unexpected $name comparator result: $rc" >&2; exit 1; }
done
echo 'TreeDB purego colsimd: 9 original Go tests; 2,048 portable production observations per Go-free Rust profile; full native original suite refused'
