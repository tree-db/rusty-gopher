#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 GO2RUST PINNED_GO_EXP_GIT_CHECKOUT NEW_RESULTS" >&2; exit 2; }
cli=$(realpath "$1")
gitroot=$(realpath "$2")
out=$3
fixtures="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/testdata/iterx-push-sequences"
pin=6f3686660aeea92f6340fbebc4c99578334fa568
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1
export CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
if [[ -n ${RG_PUSH_SEQ_GOCACHEPROG:-} ]]; then export GOCACHEPROG="$RG_PUSH_SEQ_GOCACHEPROG"; fi
[[ $(go version) == "go version go1.26.3 linux/amd64" && $(go version "$cli") == *': go1.26.3' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
mkdir "$out"
out=$(realpath "$out")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w/module/iterx" "$w/bin" "$w/home"
python3 -I - "$gitroot" "$pin" "$w/module" <<'PY'
import hashlib, pathlib, subprocess, sys
checkout, pin, dest = sys.argv[1:]
files = {
    "go.mod": "e84dcc36b9f915eaebec7c9493258909a0c9e137",
    "LICENSE": "f49a4e16e68b128803cc2dcea614603632b04eac",
    "iterx/iterx.go": "9016e72d231a11d8f550625b03956b1ed0290bb2",
    "iterx/example_iterx_test.go": "e3bcd7b0a2bef91ad2c2cd49ac4fdc5c7416dd7f",
}
tracked = subprocess.check_output(["git", "-C", checkout, "ls-tree", "-r", "--name-only", pin, "iterx"]).decode().splitlines()
assert set(tracked) == {p for p in files if p.startswith("iterx/")}, tracked
for path, oid in files.items():
    raw = subprocess.check_output(["git", "-C", checkout, "show", f"{pin}:{path}"])
    actual = hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()
    assert actual == oid, (path, actual)
    (pathlib.Path(dest) / path).write_bytes(raw)
PY
(cd "$w/module"; go test -p 1 -count=1 -v -gcflags=all=-d=variablemakethreshold=0 -run '^Example(Map|Filter)$' ./iterx) >"$out/original-go.log"
for n in Map Filter; do grep -Ex -- "--- PASS: Example$n \([0-9]+\.[0-9]+s\)" "$out/original-go.log"; done
profile=go1.26.3-linux-amd64-v1-heap
argv=(translate --source "$w/module" --package ./iterx --tests examples --example-root ExampleMap --example-root ExampleFilter --postprocess none)
"$cli" "${argv[@]}" --append-profile "$profile" --out "$out/native"
"$cli" "${argv[@]}" --append-profile "$profile" --out "$w/repeat"
diff -r "$out/native" "$w/repeat"
python3 -I - "$w/module" "$out/native" "$(go env GOROOT)" <<'PY'
import hashlib, json, pathlib, sys
root, native, goroot = map(pathlib.Path, sys.argv[1:])
profile = json.loads((native / "go2rust-push-sequence-profile.json").read_text())
assert profile["go_version"] == "go1.26.3" and profile["append_profile"] == "go1.26.3-linux-amd64-v1-heap", profile
sources = profile["active_go_source_sha256"]
assert len(sources) == 25, sources
for path in ("src/iter/iter.go", "src/slices/iter.go", "src/strconv/number.go", "src/internal/strconv/itoa.go"):
    assert path in sources, (path, sources)
for path, digest in sources.items():
    assert hashlib.sha256((goroot / path).read_bytes()).hexdigest() == digest, (path, digest)
rows = json.loads((native / "go2rust-manifest.json").read_text())["files"]
assert len(rows) == 2 and {r["go"]: r["role"] for r in rows} == {
    "iterx/iterx.go": "production", "iterx/example_iterx_test.go": "test"
}, rows
for r in rows:
    assert (native / r["rust"]).is_file() and hashlib.sha256((root / r["go"]).read_bytes()).hexdigest() == r["sha256"], r
roots = json.loads((native / "go2rust-test-selection.json").read_text())["roots"]
assert sorted((r["name"], r["kind"], r["selected"]) for r in roots) == [
    ("ExampleFilter", "example", True), ("ExampleMap", "example", True)
], roots
PY
rc=0
"$cli" "${argv[@]}" --out "$w/refused-default" > "$out/default.json" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/refused-default" && ! -L "$w/refused-default" ]]
grep -F 'Collect requires the pinned Go heap profile' "$out/default.json"

# A valid source variant with a reassigned sequence is outside the
# immutable-binding proof. It must not leave a partial output crate.
cp -r "$w/module" "$w/rebound"
python3 -I - "$w/rebound/iterx/example_iterx_test.go" <<'VARIANT'
import pathlib, sys
p = pathlib.Path(sys.argv[1])
s = p.read_text()
needle = "seq := slices.Values([]int{1, 2, 3})"
assert s.count(needle) == 1
p.write_text(s.replace(needle, needle + "\n\tseq = slices.Values([]int{99})"))
VARIANT
(cd "$w/rebound"; go test -p 1 -run '^$' -gcflags=all=-d=variablemakethreshold=0 ./iterx) >"$out/rebound-go-typecheck.log"
rc=0
"$cli" translate --source "$w/rebound" --package ./iterx --tests examples --example-root ExampleMap --example-root ExampleFilter \
    --postprocess none --append-profile "$profile" --out "$w/refused-rebound" > "$out/rebound.json" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/refused-rebound" && ! -L "$w/refused-rebound" ]]
python3 -I - "$out/rebound.json" <<'NEGATIVE'
import json, pathlib, sys
d = json.loads(pathlib.Path(sys.argv[1]).read_text())
assert d["code"] == "unsupported" and d["path"] == "iterx/example_iterx_test.go", d
assert "generic function values are not lowered" in d["detail"], d
NEGATIVE
# Provider-body negative controls. A separate Go-only consumer observes the
# changed semantics; each CLI probe still selects both unchanged example roots.
cat >"$w/provider-probe.go" <<'PROVIDER_ORACLE'
package main

import (
	"fmt"
	"slices"

	"github.com/min0625/go-exp/iterx"
)

func main() {
	seq := slices.Values([]int{1, 2, 3})
	maps, yields := 0, 0
	iterx.Map(seq, func(x int) int { maps++; return x })(func(int) bool {
		yields++
		return false
	})
	even := slices.Collect(iterx.Filter(seq, func(x int) bool { return x%2 == 0 }))
	fmt.Printf("%d:%d:%v\n", maps, yields, even)
}
PROVIDER_ORACLE
provider_go() {
    local module=$1 tag=$2 expected=$3
    mkdir "$module/provider_probe"
    cp "$w/provider-probe.go" "$module/provider_probe/main.go"
    (cd "$module"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./provider_probe) >"$out/provider-$tag-go.log" 2>"$out/provider-$tag-go.stderr"
    [[ ! -s "$out/provider-$tag-go.stderr" ]]
    printf '%s\n' "$expected" | cmp - "$out/provider-$tag-go.log"
}
provider_go "$w/module" original '1:1:[2]'
for mutant in ignore-yield stop-on-reject double-map; do
    module="$w/provider-$mutant"
    mkdir -p "$module/iterx"
    cp "$w/module/go.mod" "$w/module/LICENSE" "$module/"
    cp "$w/module/iterx/iterx.go" "$w/module/iterx/example_iterx_test.go" "$module/iterx/"
    python3 -I - "$module/iterx/iterx.go" "$mutant" <<'PROVIDER_MUTANT'
import pathlib, sys
path, name = pathlib.Path(sys.argv[1]), sys.argv[2]
raw = path.read_text()
original, replacement = {
    "ignore-yield": ("return yield(mapper(item))", "yield(mapper(item))\n\t\t\treturn true"),
    "stop-on-reject": ("return true", "return false"),
    "double-map": ("return yield(mapper(item))", "_ = mapper(item)\n\t\t\treturn yield(mapper(item))"),
}[name]
assert raw.count(original) == 1
path.write_text(raw.replace(original, replacement))
PROVIDER_MUTANT
    case "$mutant" in
        ignore-yield) expected='3:3:[2]'; line=10 ;;
        stop-on-reject) expected='1:1:[]'; line=19 ;;
        double-map) expected='2:1:[2]'; line=10 ;;
    esac
    provider_go "$module" "$mutant" "$expected"
    dest="$w/refused-provider-$mutant"
    rc=0
    "$cli" translate --source "$module" --package ./iterx --tests examples --example-root ExampleMap --example-root ExampleFilter \
        --postprocess none --append-profile "$profile" --out "$dest" >"$out/provider-$mutant-cli.json" 2>&1 || rc=$?
    [[ $rc == 2 && ! -e "$dest" && ! -L "$dest" ]]
    python3 -I - "$out/provider-$mutant-cli.json" "$line" <<'PROVIDER_REFUSAL'
import json, pathlib, sys
diag = json.loads(pathlib.Path(sys.argv[1]).read_text())
assert (diag["code"], diag["path"], diag["line"], diag["column"]) == (
    "unsupported", "iterx/iterx.go", int(sys.argv[2]), 1), diag
assert diag["detail"] == "generic function must be a private local function with a body unless it has a certified Go ABI Sizeof body", diag
PROVIDER_REFUSAL
done

# Separate witnessed static-composition contract: exercise the exact limit
# through both transforms, then prove stock-Go-valid over-depth examples
# fail atomically before Rust emission. The pinned originals are untouched.
for depth in 12 13 140; do
    module="$w/depth-$depth"
    mkdir -p "$module/iterx"
    cp "$w/module/go.mod" "$w/module/LICENSE" "$module/"
    cp "$w/module/iterx/iterx.go" "$module/iterx/"
    python3 -I - "$module/iterx/depth_test.go" "$depth" <<'DEPTH'
import pathlib, sys
dest, count = pathlib.Path(sys.argv[1]), int(sys.argv[2])
lines = [
    "package iterx_test", "",
    'import ("fmt"; "slices"; "github.com/min0625/go-exp/iterx")', "",
    "func ExampleMap_depth() {",
    "\ts0 := slices.Values([]int{1, 2, 3})",
]
increments = 0
for i in range(1, count + 1):
    if count == 140:
        transform, body = "Map", "func(x int) int { return x }"
    elif i % 2:
        transform, body = "Map", "func(x int) int { return x + 1 }"
        increments += 1
    else:
        transform, body = "Filter", "func(x int) bool { return x > 0 }"
    lines.append(f"\ts{i} := iterx.{transform}(s{i-1}, {body})")
lines += [f"\tfmt.Println(slices.Collect(s{count}))", "\t// Output:",
          f"\t// [{increments+1} {increments+2} {increments+3}]", "}"]
dest.write_text("\n".join(lines) + "\n")
DEPTH
    (cd "$module"; go test -p 1 -count=1 -v -gcflags=all=-d=variablemakethreshold=0 -run '^ExampleMap_depth$' ./iterx) >"$out/depth-$depth-go.log" 2>&1
    grep -Ex -- '--- PASS: ExampleMap_depth \([0-9]+\.[0-9]+s\)' "$out/depth-$depth-go.log"
    dest="$w/depth-$depth-rust"
    rc=0
    "$cli" translate --source "$module" --package ./iterx --tests examples --example-root ExampleMap_depth \
        --postprocess none --append-profile "$profile" --out "$dest" >"$out/depth-$depth-cli.json" 2>&1 || rc=$?
    if [[ $depth == 12 ]]; then
        [[ $rc == 0 && -f "$dest/Cargo.toml" ]]
    else
        [[ $rc == 2 && ! -e "$dest" && ! -L "$dest" ]]
        python3 -I - "$out/depth-$depth-cli.json" <<'DEPTH_REFUSAL'
import json, pathlib, sys
diag = json.loads(pathlib.Path(sys.argv[1]).read_text())
assert (diag["code"], diag["path"], diag["line"], diag["column"]) == (
    "unsupported", "iterx/depth_test.go", 19, 9), diag
assert diag["detail"] == "closed lazy generic push sequences: pipeline exceeds 12 Map/Filter transforms on one chain", diag
DEPTH_REFUSAL
    fi
done

# Supplemental ABI conformance only: Go executes a separate oracle against
# the same original package; Rust is a separate downstream binary linked to
# the actual generated library. These are not two more translated Go tests.
mkdir "$w/module/abi_oracle"
cp "$fixtures/abi-oracle.go" "$w/module/abi_oracle/main.go"
(cd "$w/module"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./abi_oracle) >"$out/abi-go.log"
[[ $(wc -l <"$out/abi-go.log") == 19 ]]
python3 -I - "$out/native/go2rust-manifest.json" "$fixtures/abi-consumer.rs" "$w/abi-consumer.rs" <<'PY'
import hashlib, json, pathlib, sys
manifest, source, dest = map(pathlib.Path, sys.argv[1:])
rows = json.loads(manifest.read_text())["files"]
pkg, = [r["package"] for r in rows if r["role"] == "production"]
assert pkg == "github.com/min0625/go-exp/iterx", rows
module = "p_" + hashlib.sha256(pkg.encode()).hexdigest()[:16]
body = source.read_text()
assert body.count("ITERX_MODULE") == 1
dest.write_text(body.replace("ITERX_MODULE", module))
PY
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/bin/$x"; done
for x in cc gcc ld as ar; do ln -s "$(command -v "$x")" "$w/bin/$x"; done
! PATH="$w/bin" command -v go
for mode in debug release; do
    flags=(); [[ $mode != release ]] || flags+=(--release)
    native_manifest="$out/native/Cargo.toml"
    native() {
        local op=$1
        shift
        env -i HOME="$w/home" PATH="$w/bin" CARGO_HOME="$w/home" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/bin/cargo" "$op" --offline --locked --manifest-path "$native_manifest" "${flags[@]}" "$@"
    }
    native test --lib -- --list >"$out/rust-$mode-list.log" 2>&1
    [[ $(grep -Ec ': test$' "$out/rust-$mode-list.log") == 2 ]]
    for n in Map Filter; do grep -E "(^|::)g_Example$n: test$" "$out/rust-$mode-list.log"; done
    native test --lib >"$out/rust-$mode.log" 2>&1
    grep -F '2 passed; 0 failed' "$out/rust-$mode.log"
    native build --lib >"$out/abi-rust-$mode-build.log" 2>&1
    opt=(); [[ $mode != release ]] || opt+=(-C opt-level=3)
    env -i HOME="$w/home" PATH="$w/bin" "$w/bin/rustc" --edition=2021 "${opt[@]}" \
        --extern "go2rust_output=$w/target/$mode/libgo2rust_output.rlib" -L "dependency=$w/target/$mode/deps" \
        "$w/abi-consumer.rs" -o "$w/abi-$mode" >>"$out/abi-rust-$mode-build.log" 2>&1
    env -i HOME="$w/home" PATH="$w/bin" "$w/abi-$mode" >"$out/abi-rust-$mode.log" 2>"$out/abi-rust-$mode.stderr"
    [[ ! -s "$out/abi-rust-$mode.stderr" ]]
    cmp "$out/abi-go.log" "$out/abi-rust-$mode.log"

    native_manifest="$w/depth-12-rust/Cargo.toml"
    native test --lib -- --list >"$out/depth-12-rust-$mode-list.log" 2>&1
    [[ $(grep -Ec ': test$' "$out/depth-12-rust-$mode-list.log") == 1 ]]
    grep -E '(^|::)g_ExampleMap_depth: test$' "$out/depth-12-rust-$mode-list.log"
    native test --lib >"$out/depth-12-rust-$mode.log" 2>&1
    grep -F '1 passed; 0 failed' "$out/depth-12-rust-$mode.log"
done
printf '%s\n' 'PASS: entire unchanged pinned iterx package, both original examples in Go and Go-free Rust debug/release'
printf '%s\n' 'PASS: separate downstream Rust ABI tape matches Go (19 rows/profile)'
printf '%s\n' 'PASS: mixed depth-12 pipeline native in both profiles; exact atomic refusal at depths 13 and 140'
printf '%s\n' 'PASS: three behavior-changing provider bodies refused atomically with the unchanged example roots'
