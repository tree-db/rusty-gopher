#!/usr/bin/env bash
# The baseline already contains the selected-Example fixture proof.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 FIXTURE_ONLY_COMPILER NAN_COMPILER FRESH_OUTPUT" >&2; exit 2; }
base=$(realpath -e "$1"); candidate=$(realpath -e "$2")
repo=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
evidence="$repo/evidence/stock-cmp-nan-examples"
mkdir "$3"; out=$(realpath "$3")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{home,rust-only,carrier,driver}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
s="$(go env GOROOT)/src"
(cd "$s"; sha256sum -c <<'HASH'
9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b  cmp/cmp.go
e6b076d02183cec141cd4ede570942623c20e0e5e50604c0b5fea2987a6a2795  cmp/cmp_test.go
HASH
)
flags=(--stock-stdlib --source "$s" --package ./cmp --postprocess none)
for name in ExampleLess ExampleCompare; do
  rc=0
  "$base" translate "${flags[@]}" --tests examples --example-root "$name" --out "$w/refused-$name" >"$out/before-$name.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/refused-$name" && ! -L "$w/refused-$name" ]]
  grep -Fq 'nonlocal selector or field/method' "$out/before-$name.log"
done
go test -p 1 -v -count=1 -run '^Example(Or|Less|Compare)$' cmp >"$out/go-original.log"
for name in Or Less Compare; do grep -Fq -- "--- PASS: Example${name}" "$out/go-original.log"; done
roots=(--tests examples --example-root ExampleOr --example-root ExampleLess --example-root ExampleCompare)
for target in "$out/original" "$w/repeat"; do
  "$candidate" translate "${flags[@]}" "${roots[@]}" --out "$target"
done
diff -rq "$out/original" "$w/repeat"
python3 -I -B - "$out/original" <<'PY'
from pathlib import Path
import json
import sys
if not __debug__:
    raise SystemExit("assertions required")
d=Path(sys.argv[1])
data=json.loads((d/"go2rust-test-selection.json").read_text())
assert len(data["roots"])==8
assert {r["name"] for r in data["roots"] if r["selected"]}=={"ExampleOr","ExampleLess","ExampleCompare"}
test=(d/"src/ported/cmp/cmp_test.rs").read_text()
assert test.count("f64::from_bits(0x7ff8000000000001u64)") == 3
assert test.count("::g_Less::<")==4 and test.count("::g_Compare::<")==4
assert "math.NaN" in (d/"go2rust-float-profile.json").read_text()
PY
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/rust-only/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -e "$(command -v "$t")")" "$w/rust-only/$t"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 1; fi
native() {
  local target=$1
  shift
  env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/.cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings CARGO_TARGET_DIR="$w/target-$target" "$w/rust-only/cargo" "$@"
}
mkdir -p "$w/carrier/cmd/probe" "$w/driver/src"
printf 'module example.invalid/stock-nan\n\ngo 1.26.3\n' >"$w/carrier/go.mod"
cat >"$w/carrier/carrier.go" <<'GO'
package constructor
import "math"
func Value() float64 { return math.NaN() }
GO
cat >"$w/carrier/cmd/probe/main.go" <<'GO'
package main
import ("fmt"; "math"; c "example.invalid/stock-nan")
func main(){ fmt.Printf("%016x\n", math.Float64bits(c.Value())) }
GO
(cd "$w/carrier"; go run -p 1 -buildvcs=false ./cmd/probe >"$out/go-bits")
cmp <(printf '7ff8000000000001\n') "$out/go-bits"
"$candidate" translate --source "$w/carrier" --package . --tests omit --postprocess none --out "$out/carrier"
pkg=$(python3 -I -B - "$out/carrier" <<'PY'
from pathlib import Path
import hashlib
import json
import sys
p=Path(sys.argv[1]); data=json.loads((p/"go2rust-manifest.json").read_bytes())
print("p_"+hashlib.sha256(data["files"][0]["package"].encode()).hexdigest()[:16])
PY
)
printf '[package]\nname="cmp-nan-native-driver"\nversion="0.0.0"\nedition="2021"\n[dependencies]\ngo2rust-output={path="%s"}\n' "$out/carrier" >"$w/driver/Cargo.toml"
printf 'fn main() { println!("{:016x}", go2rust_output::%s::g_Value().to_bits()); }\n' "$pkg" >"$w/driver/src/main.rs"
for mode in debug release; do
  args=(); [[ $mode != release ]] || args=(--release)
  native original test --offline --locked --lib --manifest-path "$out/original/Cargo.toml" "${args[@]}" -- g_Example >"$out/rust-$mode.log" 2>&1
  grep -Fq '3 passed; 0 failed' "$out/rust-$mode.log"
  native driver run --quiet --offline --manifest-path "$w/driver/Cargo.toml" "${args[@]}" >"$out/rust-$mode-bits"
  cmp "$out/go-bits" "$out/rust-$mode-bits"
done
guard() {
  local name=$1 source=$2 marker=$3 rc=0
  mkdir "$w/$name"
  cp "$w/carrier/go.mod" "$w/$name/go.mod"
  cp "$w/carrier/carrier.go" "$w/$name/carrier.go"
  printf 'package constructor\n%s\n' "$source" >"$w/$name/control.go"
  (cd "$w/$name"; go test -p 1 -buildvcs=false -count=1 .) >"$out/go-$name.log" 2>&1
  "$candidate" translate --source "$w/$name" --package . --tests omit --postprocess none --out "$w/refused-$name" >"$out/$name.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/refused-$name" && ! -L "$w/refused-$name" ]]
  grep -Fq "$marker" "$out/$name.log"
}
guard grouped 'func Other(s string) int { return (len)(s) }' 'parenthesized builtin is not lowered with canonical math.NaN'
guard capacity '//go:noinline
func Other(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }' 'unmodeled slice capacity'
guard order 'import "fmt"
func Effect() int { fmt.Println("effect"); return 7 }
func Other(divisor int) int { return 27/divisor+Effect() }' 'math classification graph mixes calls with potentially trapping operands'
for scope in production example-or; do
  selectors=(--tests omit)
  if [[ $scope == example-or ]]; then selectors=(--tests examples --example-root ExampleOr); fi
  "$base" translate "${flags[@]}" "${selectors[@]}" --out "$w/$scope-before"
  "$candidate" translate "${flags[@]}" "${selectors[@]}" --out "$w/$scope-after"
  diff -rq "$w/$scope-before" "$w/$scope-after"
done
for scope in full callback mixed; do
  case "$scope" in
    full) selectors=(--tests unit-examples);;
    callback) selectors=(--tests examples --example-root ExampleOr_sort);;
    mixed) selectors=(--tests examples --example-root ExampleCompare --example-root ExampleOr_sort);;
  esac
  rc=0
  "$candidate" translate "${flags[@]}" "${selectors[@]}" --out "$w/refused-$scope" >"$out/deny-$scope.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/refused-$scope" && ! -L "$w/refused-$scope" ]]
  grep -Fq 'unsupported import unsafe' "$out/deny-$scope.log"
done
python3 -I -B - "$out" "$s" >"$out/REPLAY.json" <<'PYTHON'
from pathlib import Path
from hashlib import sha256
import json
import re
import sys

if not __debug__:
    raise SystemExit("assertions required")
d, stock = map(Path, sys.argv[1:])
selected = ["ExampleCompare", "ExampleLess", "ExampleOr"]
go = sorted(re.findall(r"^--- PASS: (Example[\w_]+) ", (d / "go-original.log").read_text(), re.M))
assert go == selected
runs = {}
for mode in ("debug", "release"):
    runs[mode] = sorted(re.findall(r"^test .*::g_(Example[\w_]+) \.\.\. ok$", (d / f"rust-{mode}.log").read_text(), re.M))
    assert runs[mode] == selected
    assert (d / f"rust-{mode}-bits").read_bytes() == (d / "go-bits").read_bytes()
root_selection = json.loads((d / "original/go2rust-test-selection.json").read_text())
omitted = sorted(row["name"] for row in root_selection["roots"] if not row["selected"])
assert omitted == ["ExampleOr_sort", "TestCompare", "TestLess", "TestOr", "TestSort"]
files = {}
for archive, source in (("selected-cmp", "original"), ("nan-constructor", "carrier")):
    tree = d / source
    for f in sorted(tree.rglob("*")):
        if not f.is_file():
            continue
        rel = f.relative_to(tree)
        assert not f.is_symlink() and rel.parts[0] != "target"
        raw = f.read_bytes()
        assert f.suffix in {".rs", ".json", ".toml", ".lock"}
        assert not any(private in raw for private in (b"/tmp/", b"/workspace/", b"/home/agent/"))
        files[f"{archive}/{rel.as_posix()}"] = sha256(raw).hexdigest()
print(json.dumps({
    "schema": "stock-cmp-nan-replay/v1",
    "go": "go1.26.3 linux/amd64",
    "rust": "1.93.1",
    "stock_go_sha256": {p: sha256((stock / p).read_bytes()).hexdigest() for p in ("cmp/cmp.go", "cmp/cmp_test.go", "math/bits.go")},
    "go_pass": go,
    "go_free_rust_pass": runs,
    "omitted_original_roots": omitted,
    "canonical_nan_bits": (d / "go-bits").read_text().strip(),
    "byte_identical_to_baseline": ["cmp production","cmp ExampleOr"],
    "atomic_refusals": ["grouped builtin","unmodeled slice capacity","trapping sibling order","full cmp suite","ExampleOr_sort","mixed ExampleCompare and ExampleOr_sort"],
    "generated_sha256": files,
}, indent=2, sort_keys=True))
PYTHON
diff -rq "$evidence/generated/selected-cmp" "$out/original"
diff -rq "$evidence/generated/nan-constructor" "$out/carrier"
cmp "$evidence/REPLAY.json" "$out/REPLAY.json"
echo 'PASS: three unchanged stock cmp stdout examples, exact native Go/Rust NaN bytes, scoped refusals, and byte-identical archived replay'
