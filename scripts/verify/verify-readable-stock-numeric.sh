#!/usr/bin/env bash
# Usage: ./verify-readable-stock-numeric.sh after-compiler fresh-output [#327-compiler]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
compiler=$(realpath -e -- "$1")
mkdir "$2"; out=$(realpath -e -- "$2")
before=${3:-}
[[ -z $before ]] || before=$(realpath -e -- "$before")
src="$d/upstream/go-jump-ba001c3"
oracle="$d/oracle/go-jump-casts"
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{tools,native,tmp,jump,negative,source}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
unset GOCOMPILEDEBUG GODEBUG
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == '1.93.1' ]]
for tool in rustc rustdoc cargo cc gcc ld as ar; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
! PATH="$w/tools" command -v go
native() {
 env -i PATH="$w/tools" HOME="$w/native" CARGO_HOME="$w/native/cargo" TMPDIR="$w/tmp" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$@"
}
translate() {
 local c=$1 source=$2 layout=$3 tests=$4 dest=$5
 "$c" translate --source "$source" --package . --tests "$tests" --rust-layout "$layout" --postprocess none --out "$dest"
}
refuse() {
 local c=$1 source=$2 tests=$3 label=$4 phrase=$5 rc=0
 translate "$c" "$source" readable "$tests" "$w/refused-$label" >"$out/$label.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/refused-$label" && ! -L "$w/refused-$label" ]]
 grep -Fq -- "$phrase" "$out/$label.log"
}
(cd "$src"; sha256sum -c SHA256SUMS; while read -r blob path; do [[ $(git hash-object "$path") == "$blob" ]]; done < GIT-BLOBS) >"$out/inputs.log"
if [[ -n $before ]]; then
 refuse "$before" "$src" omit baseline 'readable layout does not yet support this callable or adapter'
 grep -Fq '"path":"jump.go","line":19,"column":13' "$out/baseline.log"
 translate "$before" "$src" legacy omit "$w/legacy-before"
fi
translate "$compiler" "$src" legacy omit "$w/legacy-after"
[[ -z $before ]] || diff -rq "$w/legacy-before" "$w/legacy-after"
translate "$compiler" "$src" readable omit "$w/generated"
cp -a "$src/." "$w/source/"
translate "$compiler" "$w/source" readable omit "$w/repeat"
diff -rq "$w/generated" "$w/repeat"
cp -a "$w/generated" "$out/generated"
refuse "$compiler" "$src" unit-examples original-tests-readable 'readable layout does not yet support adapter import strconv'
translate "$compiler" "$src" legacy unit-examples "$w/legacy-tests"
grep -F 'pub fn hash(mut key: u64, mut num_buckets: i64) -> i32 {' "$w/generated/src/ported/jump.rs"
python3 -I -B - "$w/generated" <<'PY'
from pathlib import Path
import json,sys
d=Path(sys.argv[1])
fp=json.loads((d/"go2rust-float-profile.json").read_bytes())
assert fp["go_profile"]=="go1.26.3-linux-amd64-v1" and not fp.get("test_only")
assert set(fp["numeric_casts"])=={"int/int64 to float64","uint/uint64 to float64","float64 to int/int64"}
layout=json.loads((d/"go2rust-rust-layout.json").read_bytes())
assert [(row["go"],row["rust"]) for row in layout["files"]]==[("jump.go","src/ported/jump.rs")]
assert [(row["go_name"],row["rust_name"]) for row in layout["symbols"] if row["kind"]=="function"]==[("Hash","hash")]
assert not list(d.rglob("*.go"))
PY
cp -a "$src/." "$w/jump/"
mkdir -p "$w/jump/cmd/oracle" "$w/generated/examples"
cp "$oracle/jump-driver.go.in" "$w/jump/cmd/oracle/main.go"
sed -e 's/::MODULE::g_Hash/::jump::hash/' -e 's/\bg_Hash(/hash(/g' "$oracle/jump-driver.rs.in" >"$w/generated/examples/oracle.rs"
(cd "$w/jump"; go test -count=1 -buildvcs=false -v .; go build -buildvcs=false -o "$w/go-bin" ./cmd/oracle) >"$out/go-originals.log"
for name in TestHash TestGolden; do grep -Fq -- "--- PASS: $name " "$out/go-originals.log"; done
python3 -I -B "$oracle/cases.py" "$out"
for split in nominal heldout; do
 "$w/go-bin" <"$out/jump-$split.cases" >"$out/jump-$split.go"
done
probe="$w/negative"
printf 'module example.invalid/stock-casts\n\ngo 1.26.3\n' >"$probe/go.mod"
for key in float-storage float-signature narrow-int binary32; do
 case "$key" in
 float-storage) body='func main(){ x := float64(9); _ = x }'; expected='builtin scalar bindings';;
 float-signature) body='func f(x float64) float64 { return x }; func main() {}'; expected='builtin scalar function signatures';;
 narrow-int) body='func main(){ x := int16(9); _ = float64(x) }'; expected='does not yet support this callable or adapter';;
 binary32) body='func main(){ x := int32(9); _ = float32(x) }'; expected='does not yet support this callable or adapter';;
 esac
 printf 'package main\n%s\n' "$body" >"$probe/main.go"
 (cd "$probe"; go build -buildvcs=false -o "$w/negative-go" .)
 refuse "$compiler" "$probe" omit "$key" "$expected"
done
cat >"$probe/main.go" <<'GO'
package main
import "fmt"
func nextValue() uint64 { fmt.Println("evaluated once"); return 9007199254740995 }
func main() {
 _g_cast_f64 := int64(17)
 result := int64(float64(nextValue()) + float64(0.75))
 fmt.Println(_g_cast_f64, result)
}
GO
(cd "$probe"; go run -buildvcs=false .) >"$out/once.go"
printf 'evaluated once\n17 9007199254740996\n' | cmp - "$out/once.go"
translate "$compiler" "$probe" readable omit "$w/once"
grep -F 'g_cast_f64: i64' "$w/once/src/ported/main.rs"
for profile in debug release; do
 flags=(); [[ $profile == debug ]] || flags+=(--release)
 native "$w/tools/cargo" test --quiet --offline --locked --manifest-path "$w/legacy-tests/Cargo.toml" --lib "${flags[@]}" >"$out/originals-legacy-$profile.log"
 grep -Fq '2 passed; 0 failed' "$out/originals-legacy-$profile.log"
 native "$w/tools/cargo" build --quiet --offline --locked --manifest-path "$w/generated/Cargo.toml" --example oracle "${flags[@]}"
 for split in nominal heldout; do
  native "$w/target/$profile/examples/oracle" <"$out/jump-$split.cases" >"$out/jump-$split.$profile"
  cmp "$out/jump-$split.go" "$out/jump-$split.$profile"
 done
 native "$w/tools/cargo" run --quiet --offline --locked --manifest-path "$w/once/Cargo.toml" "${flags[@]}" >"$out/once.$profile"
 cmp "$out/once.go" "$out/once.$profile"
done
# A valid Rust mutation using rounding instead of truncation is detected.
python3 -I -B - "$w/generated/src/ported/jump.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
assert s.count("_g_cast_f64 as i64")==1
p.write_text(s.replace("_g_cast_f64 as i64","_g_cast_f64.ceil() as i64"))
PY
native "$w/tools/cargo" build --quiet --offline --locked --manifest-path "$w/generated/Cargo.toml" --example oracle
native "$w/target/debug/examples/oracle" <"$out/jump-nominal.cases" >"$out/jump-mutation.debug"
! cmp -s "$out/jump-nominal.go" "$out/jump-mutation.debug"
(cd "$out"; sha256sum jump-{nominal,heldout}.{cases,go,debug,release} once.{go,debug,release} > SHA256SUMS)
wc -l "$out"/jump-*.cases
echo 'PASS: unchanged Jump production readable, paired Rust debug/release, original Go/legacy tests separate, exact atomic controls and rounding mutant'
