#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 GO2RUST LO_GIT_CHECKOUT NEW_RESULTS" >&2; exit 2; }
root=$(cd "$(dirname "$0")/../.." && pwd -P)
archive="$root/evidence/lo-open-live-slice"
if [[ ! -d "$root/evidence" || -L "$root/evidence" || ! -d "$archive" || -L "$archive" ]]; then
    printf '%s\n' 'required Lo replay archive must be a real directory: evidence/lo-open-live-slice' >&2
    exit 2
fi
(cd "$archive"; sha256sum -c --quiet --strict SHA256SUMS)
cli=$(realpath "$1")
upstream=$(realpath "$2")
results=$3
pin=64e89e4766791d3c22b053a1b898afb3a100043d
export GOENV=off GOWORK=off GOFLAGS=-trimpath GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1
export CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
if [[ -n ${RG_LIVE_SLICE_GOCACHEPROG:-} ]]; then
    export GOCACHEPROG="$RG_LIVE_SLICE_GOCACHEPROG"
fi
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(go version "$cli") == *': go1.26.3' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
mkdir "$results"
results=$(realpath "$results")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w/go/mutable" "$w/go/qual_integer" "$w/go/qual_words" "$w/external/src/bin" "$w/tools" "$w/home"

# Materialize only the package and module metadata from the authenticated
# commit. Both original test files are kept, never modified or substituted.
for path in go.mod go.sum LICENSE mutable/slice.go mutable/slice_test.go mutable/slice_example_test.go; do
    git -C "$upstream" show "$pin:$path" > "$w/go/$path"
done
[[ $(git hash-object "$w/go/mutable/slice.go") == 136cf42161c86ee4dba551319872ad9d8d092266 ]]
[[ $(git hash-object "$w/go/mutable/slice_test.go") == 67448fc67eea123c0fdcc46446fd75869685baf3 ]]
[[ $(git hash-object "$w/go/mutable/slice_example_test.go") == 21b94567e1b538c553925e934836dc683d9bf6ea ]]
fixtures="$root/oracle/open-live-slice"
for kind in integer words; do
    cp "$fixtures/$kind.go.in" "$w/go/qual_$kind/main.go"
done
(cd "$w/go/mutable"; go test -p 1 -count=1 -v -run '^ExampleReverse$' slice.go slice_example_test.go) >"$results/go-named-example.log"
grep -Ex -- '--- PASS: ExampleReverse \([0-9]+\.[0-9]+s\)' "$results/go-named-example.log"

translate() {
    "$cli" translate --source "$w/go" --package "$1" --tests omit --postprocess none --out "$2"
}
translate ./mutable "$results/native"
translate ./mutable "$w/repeated"
diff -r "$results/native" "$w/repeated"
for kind in integer words; do
    translate "./qual_$kind" "$results/generated-$kind"
    (cd "$w/go"; go run -buildvcs=false -p 1 "./qual_$kind") >"$results/$kind.go.stdout"
done
group=$(python3 -I - "$results" "$w/go" <<'PY'
import hashlib, json, pathlib, re, sys
out, upstream = map(pathlib.Path, sys.argv[1:])
for crate, expected in {"native": {"mutable/slice.go"}, "generated-integer": {"mutable/slice.go", "qual_integer/main.go"}, "generated-words": {"mutable/slice.go", "qual_words/main.go"}}.items():
    here = out / crate
    manifest = json.loads((here / "go2rust-manifest.json").read_text())["files"]
    assert len(manifest) == len(expected) and {r["go"] for r in manifest} == expected, manifest
    for r in manifest:
        assert r["role"] == "production" and (here / r["rust"]).is_file(), r
        assert r["sha256"] == hashlib.sha256((upstream / r["go"]).read_bytes()).hexdigest(), r
    assert not (here / "go2rust-specializations.json").exists(), crate
    assert (here / "src/ported/mutable/slice.rs").read_bytes() == (out / "native/src/ported/mutable/slice.rs").read_bytes(), crate
p, = re.findall(r'^#\[path="[^"]+"\] pub mod (p_[0-9a-f]+);$', (out / "native/src/lib.rs").read_text(), re.M)
leaf = (out / "native/src/ported/mutable/slice.rs").read_text()
assert leaf.count("pub fn g_Reverse<T: Clone + Default>") == 1 and ".sort_swap(" in leaf and "to_vec(" not in leaf, leaf
print(p)
PY
)
python3 -I - "$w/external/Cargo.toml" "$results/native" <<'PY'
import json, pathlib, sys
pathlib.Path(sys.argv[1]).write_text('[package]\nname="live-slice-external"\nversion="0.0.0"\nedition="2021"\n[dependencies]\ngo2rust-output={path=' + json.dumps(sys.argv[2]) + '}\n')
PY
for kind in integer words; do
    sed "s/PACKAGE/$group/g" "$fixtures/$kind.rs.in" > "$w/external/src/bin/$kind.rs"
done
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc ld as ar; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
    env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home" CARGO_TARGET_DIR="$w/target"       CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings       "$w/tools/cargo" "$@"
}
native generate-lockfile --offline --manifest-path "$w/external/Cargo.toml"
for mode in debug release; do
    flags=(); [[ $mode != release ]] || flags+=(--release)
    for kind in integer words; do
        manifest="$results/generated-$kind/Cargo.toml"
        native run --offline --quiet --manifest-path "$manifest" "${flags[@]}" >"$results/$kind.$mode.translated.stdout"
        native run --offline --locked --quiet --manifest-path "$w/external/Cargo.toml" --bin "$kind" "${flags[@]}" >"$results/$kind.$mode.external.stdout"
        cmp "$results/$kind.go.stdout" "$results/$kind.$mode.translated.stdout"
        cmp "$results/$kind.go.stdout" "$results/$kind.$mode.external.stdout"
    done
done

# Mutation on a disposable copy, never on the pristine shipped crate.
# Translation use below starts from original pinned text per control.
cp -r "$results/native" "$w/mutant"
cp -r "$w/external" "$w/mutant-consumer"
python3 -I - "$w/mutant/src/ported/mutable/slice.rs" "$w/mutant-consumer/Cargo.toml" "$results/native" "$w/mutant" <<'PY'
import json, pathlib, sys
leaf, cargo = map(pathlib.Path, sys.argv[1:3])
s = leaf.read_text()
original = "    collection.sort_swap(left as usize, (length - 1 - left) as usize);"
assert s.count(original) == 1
leaf.write_text(s.replace(original, "    let _ = left;"))
c = cargo.read_text()
assert c.count(json.dumps(sys.argv[3])) == 1
cargo.write_text(c.replace(json.dumps(sys.argv[3]), json.dumps(sys.argv[4])))
PY
CARGO_INCREMENTAL=0 native run --offline --quiet --manifest-path "$w/mutant-consumer/Cargo.toml" --bin integer >"$results/mutant.stdout"
rc=0; cmp -s "$results/integer.go.stdout" "$results/mutant.stdout" || rc=$?
[[ $rc == 1 ]]

for kind in shape value element grouped capacity order; do
    p="$w/go/qual_$kind"; mkdir "$p"
    cp "$w/go/mutable/slice.go" "$p/source.go"
    case "$kind" in
        shape) sed -i 's/length \/ 2/length \/ 3/' "$p/source.go"; diagnostic='generic function must be a private local function';;
        value) printf '\n%s\n' 'func use() func([]int) { return Reverse[int, []int] }' >>"$p/source.go"; diagnostic='generic function values are not lowered';;
        element) printf '\n%s\n' 'type Item string' 'func use(s []Item) { Reverse(s) }' >>"$p/source.go"; diagnostic='requires an admitted slice header with builtin scalar elements';;
        grouped) printf '\n%s\n' 'func Bad(xs []int) int {return (len)(xs)}' >>"$p/source.go"; diagnostic='parenthesized builtin is not lowered with open generic live slice reversal: len';;
        capacity) printf '\n%s\n' '//go:noinline' 'func Spare(s string) byte {b:=[]byte(s);b[0]=7;return b[:4][3]+b[0]}' >>"$p/source.go"; diagnostic='unmodeled slice capacity';;
        order) printf '\n%s\n' 'func mutate(s []int) int { Reverse(s); return 1 }' 'func Bad(d int, s []int) int { return 10/d + mutate(s) }' >>"$p/source.go"; diagnostic='open generic live slice reversal mixes calls with potentially trapping operands';;
    esac
    (cd "$w/go"; go build -buildvcs=false -p 1 "./qual_$kind")
    rc=0; translate "./qual_$kind" "$w/refused-$kind" >"$results/$kind.refused.json" 2>&1 || rc=$?
    [[ $rc == 2 && ! -e "$w/refused-$kind" && ! -L "$w/refused-$kind" ]]
    python3 -I - "$results/$kind.refused.json" "$diagnostic" "qual_$kind/source.go" <<'PY'
import json, pathlib, sys
r = json.loads(pathlib.Path(sys.argv[1]).read_text())
assert r["code"] == "unsupported" and r["path"] == sys.argv[3] and sys.argv[2] in r["detail"], r
PY
done
for c in native generated-integer generated-words; do
    diff -r "$archive/$c" "$results/$c"
done
for f in "$results"/*.stdout "$results"/*.refused.json; do
    cmp "$archive/observations/${f##*/}" "$f"
done
printf 'PASS: whole pinned production package, 2 typed Go consumers, 2 direct external Rust consumers, deterministic output, mutation and 6 atomic refusals; original ExampleReverse Go named-file oracle only\n'
