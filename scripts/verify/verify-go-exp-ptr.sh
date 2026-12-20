#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 GO2RUST PINNED_GO_EXP_GIT_CHECKOUT NEW_RESULTS" >&2; exit 2; }
cli=$(realpath "$1")
checkout=$(realpath "$2")
out=$3
pin=6f3686660aeea92f6340fbebc4c99578334fa568
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1
export CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
if [[ -n ${RG_PTR_GOCACHEPROG:-} ]]; then export GOCACHEPROG="$RG_PTR_GOCACHEPROG"; fi
[[ $(go version) == "go version go1.26.3 linux/amd64" && $(go version "$cli") == *': go1.26.3' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
mkdir "$out"
out=$(realpath "$out")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w/module/ptr" "$w/bin" "$w/home"
python3 -I - "$checkout" "$pin" "$w/module" <<'PY'
import hashlib, pathlib, subprocess, sys
checkout, pin, dest = sys.argv[1:]
files = {
    "go.mod": "e84dcc36b9f915eaebec7c9493258909a0c9e137",
    "LICENSE": "f49a4e16e68b128803cc2dcea614603632b04eac",
    "ptr/ptr.go": "eca073577151cc31e689d1f3f44cfb0103a29ecb",
    "ptr/example_ptr_test.go": "b0454acf476ee01668ccc871b541565732c85d2e",
}
tracked = subprocess.check_output(["git","-C",checkout,"ls-tree","-r","--name-only",pin,"ptr"]).decode().splitlines()
assert set(tracked) == {f for f in files if f.startswith("ptr/")}, tracked
for file, oid in files.items():
    raw = subprocess.check_output(["git","-C",checkout,"show",f"{pin}:{file}"])
    assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest() == oid, file
    (pathlib.Path(dest)/file).write_bytes(raw)
PY
(cd "$w/module"; go test -p 1 -count=1 -v -run '^Example(New|Value|ValueOr|Clone)$' ./ptr) >"$out/original-go.log" 2>&1
for n in New Value ValueOr Clone; do grep -Ex -- "--- PASS: Example$n \([0-9]+\.[0-9]+s\)" "$out/original-go.log"; done
args=(--package ./ptr --tests examples --example-root ExampleNew --example-root ExampleValue --example-root ExampleValueOr --example-root ExampleClone --postprocess none)
"$cli" translate --source "$w/module" "${args[@]}" --out "$out/native"
"$cli" translate --source "$w/module" "${args[@]}" --out "$w/repeat"
diff -r "$out/native" "$w/repeat"
"$cli" translate --source "$w/module" --package ./ptr --tests omit --postprocess none --out "$out/production"
python3 -I - "$w/module" "$out" <<'PY'
import hashlib,json,pathlib,sys
root,out = map(pathlib.Path,sys.argv[1:])
expected={"ptr/ptr.go":"production","ptr/example_ptr_test.go":"test"}
for mode in ("native","production"):
    crate=out/mode
    rows=json.loads((crate/"go2rust-manifest.json").read_text())["files"]
    want=expected if mode=="native" else {"ptr/ptr.go":"production"}
    assert len(rows)==len(want) and {x["go"]:x["role"] for x in rows}==want, rows
    for row in rows:
        assert (crate/row["rust"]).is_file() and row["sha256"]==hashlib.sha256((root/row["go"]).read_bytes()).hexdigest(),row
rows=json.loads((out/"native/go2rust-test-selection.json").read_text())["roots"]
assert sorted((r["name"],r["kind"],r["selected"]) for r in rows)==[
    (f"Example{n}","example",True) for n in ("Clone","New","Value","ValueOr")],rows
PY

# A Go-valid fallback call and a behavior-changing aliasing Clone must
# refuse before publish, not produce a subtly wrong library.
for control in fallback-call clone-alias; do
    module="$w/$control"
    cp -r "$w/module" "$module"
    python3 -I - "$module" "$control" <<'CONTROL'
import pathlib,sys
root,name=pathlib.Path(sys.argv[1]),sys.argv[2]
if name=="fallback-call":
    path=root/"ptr/example_ptr_test.go"
    raw=path.read_text()
    needle="ptr.ValueOr(&n, -1)"
    assert raw.count(needle)==1
    path.write_text(raw.replace(needle,"ptr.ValueOr(&n, fallback())")+"\nfunc fallback() int { return -1 }\n")
else:
    path=root/"ptr/ptr.go"
    raw=path.read_text()
    needle="\tv := *p\n\n\treturn &v"
    assert raw.count(needle)==1
    path.write_text(raw.replace(needle,"\treturn p"))
CONTROL
    # Typecheck each full Go test package without requiring the intentionally
    # aliased Clone to satisfy the authentic ExampleClone expected output.
    (cd "$module"; go test -p 1 -run '^$' ./ptr) >"$out/$control-go.log" 2>&1
    dest="$w/refused-$control"
    rc=0
    "$cli" translate --source "$module" "${args[@]}" --out "$dest" >"$out/$control.json" 2>&1 || rc=$?
    [[ $rc == 2 && ! -e "$dest" && ! -L "$dest" ]]
    python3 -I - "$out/$control.json" "$control" <<'REFUSAL'
import json,pathlib,sys
diag=json.loads(pathlib.Path(sys.argv[1]).read_text())
assert diag["code"]=="unsupported",diag
path,detail={
    "fallback-call":("ptr/example_ptr_test.go","generic scalar pointer helpers require a constant scalar fallback"),
    "clone-alias":("ptr/ptr.go","generic function must be a private local function with a body unless it has a certified Go ABI Sizeof body"),
}[sys.argv[2]]
assert diag["path"]==path and diag["detail"]==detail,diag
REFUSAL
done
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/bin/$x"; done
for x in cc gcc ld as ar; do ln -s "$(command -v "$x")" "$w/bin/$x"; done
! PATH="$w/bin" command -v go
native() {
    local op=$1 manifest=$2
    shift 2
    env -i HOME="$w/home" PATH="$w/bin" CARGO_HOME="$w/home" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/bin/cargo" "$op" --offline --locked --manifest-path "$manifest" "$@"
}
for mode in debug release; do
    flags=(); [[ $mode != release ]] || flags+=(--release)
    native build "$out/production/Cargo.toml" "${flags[@]}" --lib >"$out/production-rust-$mode.log" 2>&1
    native test "$out/native/Cargo.toml" "${flags[@]}" --lib -- --list >"$out/rust-$mode-list.log" 2>&1
    [[ $(grep -Ec ': test$' "$out/rust-$mode-list.log") == 4 ]]
    for n in New Value ValueOr Clone; do grep -E "(^|::)g_Example$n: test$" "$out/rust-$mode-list.log"; done
    native test "$out/native/Cargo.toml" "${flags[@]}" --lib >"$out/rust-$mode.log" 2>&1
    grep -F '4 passed; 0 failed' "$out/rust-$mode.log"
done
printf '%s\n' 'PASS: whole pinned ptr library and all four original examples in unchanged Go and Go-free Rust'
