#!/usr/bin/env bash
# Qualify the sole original stdout Example in the pinned Zyedidia Stack package.
# The separate original TestSimple unit remains unqualified.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 EXACT_COMPILER NEW_EVIDENCE_DIR" >&2; exit 2; }
repo=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
compiler=$(realpath -e -- "$1")
mkdir -- "$2"
out=$(realpath -e -- "$2")
work=$(mktemp -d)
phase=setup
finish() {
    local status=$?
    printf '%s\t%s\n' "$phase" "$status" >"$out/status.tsv"
    rm -rf -- "$work"
}
trap finish EXIT

mkdir -- "$work"/{tmp,tools,home,gomodcache,run,empty-path}
input="$work/input"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT=
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off GOMAXPROCS=2
export GOMODCACHE="$work/gomodcache" GOTMPDIR="$work/tmp" TMPDIR="$work/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
go version >"$out/go-version.txt"
[[ $(cat -- "$out/go-version.txt") == 'go version go1.26.3 linux/amd64' ]]
rustbin="$(rustc --print sysroot)/bin"
"$rustbin/rustc" -vV >"$out/rustc-version.txt"
grep -Fxq 'release: 1.93.1' "$out/rustc-version.txt"
grep -Fxq 'host: x86_64-unknown-linux-gnu' "$out/rustc-version.txt"
for name in rustc rustdoc cargo; do ln -s -- "$rustbin/$name" "$work/tools/$name"; done
for name in cc gcc ld as ar; do ln -s -- "$(realpath -e -- "$(command -v "$name")")" "$work/tools/$name"; done
if PATH="$work/tools" command -v go >/dev/null; then exit 2; fi
printf 'checkout_commit=%s\ncheckout_tree=%s\ndonor_commit=%s\ndonor_tree=%s\nstack_tree=%s\n' \
    "$(git --no-replace-objects -C "$repo" rev-parse HEAD)" \
    "$(git --no-replace-objects -C "$repo" rev-parse 'HEAD^{tree}')" \
    fa8e3265198be8ef21f42badd2a087cb042f82f9 ed26913c3cedf3869c0bc92ba3e4ac9ee5fe1590 \
    f507ef82ff9b000a717bbf7a6108b4349e53da0f >"$out/provenance.txt"
sha256sum -- "$compiler" >"$out/compiler.sha256"
go version -m "$compiler" >"$out/compiler-build-info.txt"

run() {
    local name=$1 status=0
    shift
    "$@" >"$out/$name.stdout" 2>"$out/$name.stderr" || status=$?
    printf '%s\n' "$status" >"$out/$name.status"
    return "$status"
}
phase=donor
cat >"$out/input-git-blobs.txt" <<'PINS'
356e2699305191964d1989bacd5dce66c0680398  LICENSE
90e6b35f9ca9435c0028c092d4d3df836807107e  go.mod
7a864c0b31e3418bcae414901c9933594aa27e82  go.sum
fcf75f5a0c6cd3479c30d9bb2acefdbcc9856792  stack/stack.go
3cd55952b750f652893914e8a405f3cc707ee4f1  stack/stack_test.go
PINS
# Copy through directory descriptors into fresh directories. The archive
# contains only new regular files, never compiler-supplied links or metadata.
snapshot() {
    python3 -IB - "$out/input-git-blobs.txt" "$@" <<'SNAPSHOT'
from contextlib import contextmanager
import hashlib
import os
from pathlib import Path
import stat
import sys

pins, kind, root, *destinations = sys.argv[1:]
dir_flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
file_flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
max_file = 4 * 1024 * 1024
max_bytes = 16 * 1024 * 1024
kept = visited = 0
files = {}


@contextmanager
def directory(path, parent=None):
    fd = os.open(path, dir_flags, dir_fd=parent)
    try:
        yield fd
    finally:
        os.close(fd)


def entries(fd):
    global visited
    names = []
    with os.scandir(fd) as listing:
        for entry in listing:
            visited += 1
            if visited > 256:
                raise ValueError("archive snapshot exceeds 256 entries")
            names.append(entry.name)
    return sorted(names)


def single_regular(info):
    return stat.S_ISREG(info.st_mode) and info.st_nlink == 1


def identity(info):
    return info.st_dev, info.st_ino, info.st_size, info.st_mtime_ns, info.st_ctime_ns


def read_regular(parent, name):
    global kept
    before = os.stat(name, dir_fd=parent, follow_symlinks=False)
    if not single_regular(before) or not 0 <= before.st_size <= min(max_file, max_bytes - kept):
        raise ValueError(f"archive input is not a bounded single-link regular file: {name!r}")
    with os.fdopen(os.open(name, file_flags, dir_fd=parent), "rb") as source:
        opened = os.fstat(source.fileno())
        if not single_regular(opened) or identity(opened) != identity(before):
            raise ValueError(f"archive input changed before read: {name!r}")
        data = source.read(opened.st_size + 1)
        after = os.fstat(source.fileno())
        if not single_regular(after) or identity(after) != identity(opened) or len(data) != opened.st_size:
            raise ValueError(f"archive input changed during read: {name!r}")
    kept += len(data)
    return data


def rs_sources(parent, prefix):
    if len(prefix) > 12:
        raise ValueError("archive source paths exceed 12 directory levels")
    for name in entries(parent):
        meta = os.stat(name, dir_fd=parent, follow_symlinks=False)
        if stat.S_ISDIR(meta.st_mode):
            with directory(name, parent) as child:
                rs_sources(child, (*prefix, name))
        elif not single_regular(meta):
            raise ValueError(f"non-regular archive source entry: {name!r}")
        elif name.endswith(".rs"):
            files[(*prefix, name)] = read_regular(parent, name)


def original_sources(donor):
    rows = [tuple(line.split()) for line in Path(pins).read_text().splitlines()]
    allowed = {"LICENSE", "go.mod", "go.sum", "stack/stack.go", "stack/stack_test.go"}
    if len(rows) != len(allowed) or {path for _, path in rows} != allowed:
        raise ValueError("unexpected Stack input pin set")
    with directory("stack", donor) as stack:
        for expected, path in rows:
            parts = tuple(path.split("/"))
            data = read_regular(stack if len(parts) == 2 else donor, parts[-1])
            actual = hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest()
            if actual != expected:
                raise ValueError(f"Stack input bytes differ from pin: {path}")
            files[parts] = data


with directory(root) as top:
    if kind == "original":
        with directory("upstream", top) as upstream, directory("zyedidia-stack-fa8e326", upstream) as donor:
            original_sources(donor)
    elif kind == "input":
        original_sources(top)
    elif kind == "generated":
        with directory("generated", top) as crate:
            for name in entries(crate):
                if name in {"Cargo.toml", "Cargo.lock"} or (name.startswith("go2rust-") and name.endswith(".json")):
                    files[(name,)] = read_regular(crate, name)
            with directory("src", crate) as rust_sources:
                rs_sources(rust_sources, ("src",))
    else:
        raise ValueError(f"unexpected Stack archive mode: {kind}")

for dest in map(Path, destinations):
    dest.mkdir(mode=0o700)
    created = {()}
    for parts, data in files.items():
        for depth in range(1, len(parts)):
            parent = parts[:depth]
            if parent not in created:
                dest.joinpath(*parent).mkdir(mode=0o700)
                created.add(parent)
        with dest.joinpath(*parts).open("xb") as copied:
            copied.write(data)
SNAPSHOT
}

snapshot original "$repo" "$input" "$out/original"
snapshot input "$input"
phase=go-package
(cd -- "$input"; run go-list timeout 60s go list -mod=readonly -buildvcs=false -json ./stack)
(cd -- "$input"; run go-roots timeout 60s go test -mod=readonly -buildvcs=false -p=1 -list '^(Example|Test)' ./stack)
phase=go-example
goflag=-gcflags=all=-d=variablemakethreshold=0
(cd -- "$input"; run go-example timeout 90s go test -mod=readonly -buildvcs=false -p=1 -count=1 \
    "$goflag" -run '^Example$' -json ./stack)
# Go's Example wrapper captures stdout, not stderr. Keep build
# diagnostics out of the direct original Example runtime receipt.
phase=go-example-build
(cd -- "$input"; run go-example-build timeout 90s go test -mod=readonly -buildvcs=false -p=1 \
    "$goflag" -c -o "$work/go-example.test" ./stack)
phase=go-example-runtime
(cd -- "$work/run"; run go-example-runtime timeout 60s env -i "PATH=$work/empty-path" "HOME=$work/home" \
    "TMPDIR=$work/tmp" "$work/go-example.test" -test.run '^Example$' -test.v -test.count=1)
rm -- "$work/go-example.test"
snapshot input "$input"
phase=translate
profile=go1.26.3-linux-amd64-v1-heap
rust="$work/generated"
run translate timeout 90s "$compiler" translate --source "$input" --package ./stack \
    --tests examples --example-root Example --append-profile "$profile" --postprocess none --out "$rust"
phase=archive-generated
snapshot generated "$work" "$out/generated"
snapshot input "$input"

phase=selection-and-mapping
python3 -IB - "$out" "$input" "$rust" "$profile" "$goflag" <<'PY'
import hashlib
import json
from pathlib import Path
import re
import sys

out, source, crate = map(Path, sys.argv[1:4])
profile, goflag = sys.argv[4:]
runtime = "github.com/zyedidia/generic/stack"
active = json.loads((out / "go-list.stdout").read_bytes())
assert active["ImportPath"] == runtime and active["GoFiles"] == ["stack.go"], active
assert active.get("TestGoFiles", []) == [] and active["XTestGoFiles"] == ["stack_test.go"], active
listed = (out / "go-roots.stdout").read_text().splitlines()
assert sorted(x for x in listed if re.fullmatch(r"(?:Example|Test)\w*", x)) == ["Example", "TestSimple"], listed
go = [json.loads(line) for line in (out / "go-example.stdout").read_text().splitlines()]
assert not any(row["Action"] in {"fail", "skip"} for row in go), go
assert [(row["Action"], row["Test"]) for row in go if "Test" in row and row["Action"] in {"run", "pass"}] == [
    ("run", "Example"), ("pass", "Example")
], go
assert [row["Package"] for row in go if row["Action"] == "pass" and "Test" not in row] == [runtime], go
native = (out / "go-example-runtime.stdout").read_text()
assert re.findall(r"^=== RUN   (.+)$", native, re.M) == ["Example"], native
assert re.findall(r"^--- PASS: (\S+) \(", native, re.M) == ["Example"], native
assert (out / "go-example-runtime.stderr").read_bytes() == b"", "original Example unexpectedly wrote stderr"
assert {str(x.relative_to(source)) for x in source.rglob("*.go")} == {"stack/stack.go", "stack/stack_test.go"}
selection = json.loads((crate / "go2rust-test-selection.json").read_bytes())
assert selection["mode"] == "examples" and len(selection["roots"]) == 2, selection
assert all(row["go"] == "stack/stack_test.go" for row in selection["roots"]), selection
assert {(row["name"], row["kind"], row["selected"]) for row in selection["roots"]} == {
    ("Example", "example", True), ("TestSimple", "unit", False)
}, selection
assert next(row["reason"] for row in selection["roots"] if row["name"] == "TestSimple") == "unit test excluded by --tests examples"
assert any(row["name"] == "assert" and row["go"] == "stack/stack_test.go" and not row["selected"]
           for row in selection["omitted_example_helpers"]), selection
report = json.loads((crate / "go2rust-append-profile.json").read_bytes())
assert report["profile"] == profile and report["oracle_go_flag"] == goflag, report
pairs = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
scopes = {"stack/stack.go": "production", "stack/stack_test.go": "test"}
assert len(pairs) == len(scopes) and {row["go"] for row in pairs} == set(scopes), pairs
assert len({row["rust"] for row in pairs}) == len(scopes)
for row in pairs:
    gofile = row["go"]
    leaf = (crate / row["rust"]).resolve(strict=True)
    assert leaf.is_file() and leaf.is_relative_to((crate / "src").resolve(strict=True)), row
    assert row["role"] == scopes[gofile] and row["sha256"] == hashlib.sha256((source / gofile).read_bytes()).hexdigest(), row
assert not list(crate.rglob("*.go"))
test = (crate / next(row["rust"] for row in pairs if row["role"] == "test")).read_text()
assert re.search(r"\bfn g_Example\b", test) and not re.search(r"\bfn g_TestSimple\b", test), test
PY
rm -r -- "$input"

for mode in debug release; do
    phase="rust-$mode-build"
    args=()
    if [[ $mode == release ]]; then args=(--release); fi
    target="$work/target-$mode"
    (cd -- "$rust"; run "$mode-build" timeout 90s env -i "PATH=$work/tools" "HOME=$work/home" \
        "CARGO_HOME=$work/home/cargo" "TMPDIR=$work/tmp" "CARGO_TARGET_DIR=$target" CARGO_NET_OFFLINE=true \
        CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 "$work/tools/cargo" test --offline --locked \
        --lib --no-run --message-format=json "${args[@]}")
    binary=$(python3 -IB - "$out/$mode-build.stdout" "$target" "$mode" <<'PY'
import json
from pathlib import Path
import sys

stream, target = map(Path, sys.argv[1:3])
events = [json.loads(line) for line in stream.read_text().splitlines()]
assert [row["success"] for row in events if row["reason"] == "build-finished"] == [True]
[executable] = [Path(row["executable"]) for row in events if row["reason"] == "compiler-artifact"
                and row.get("executable") and row["profile"]["test"] and row["target"]["kind"] == ["lib"]]
resolved = executable.resolve(strict=True)
assert executable.is_absolute() and not executable.is_symlink() and resolved.is_file()
assert resolved.is_relative_to(target.resolve(strict=True) / sys.argv[3] / "deps"), resolved
print(resolved)
PY
)
    phase="rust-$mode-root"
    (cd -- "$work/run"; run "$mode-list" timeout 30s env -i "PATH=$work/empty-path" "HOME=$work/home" \
        "TMPDIR=$work/tmp" "$binary" --list --format terse)
    root=$(python3 -IB - "$out/$mode-list.stdout" <<'PY'
from pathlib import Path
import re
import sys

lines = [line.removesuffix(": test") for line in Path(sys.argv[1]).read_text().splitlines()
         if line.endswith(": test")]
[root] = lines
assert re.fullmatch(r"(?:[A-Za-z_]\w*::)*g_Example", root), root
print(root)
PY
)
    printf '%s\n' "$root" >"$out/$mode.root"
    phase="rust-$mode-runtime"
    # --nocapture leaves stderr on the process stream. Go's translated
    # Example stdout still uses the assertion in its generated wrapper.
    (cd -- "$work/run"; run "$mode" timeout 60s env -i "PATH=$work/empty-path" "HOME=$work/home" \
        "TMPDIR=$work/tmp" "$binary" --exact "$root" --nocapture --test-threads=1)
    python3 -IB - "$out/$mode.stdout" "$root" <<'PY'
from pathlib import Path
import re
import sys

log = Path(sys.argv[1]).read_text()
assert re.findall(r"^test ([^\n]+) \.\.\. ok$", log, re.M) == [sys.argv[2]], log
assert "test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in log, log
PY
    if ! cmp -s -- "$out/go-example-runtime.stderr" "$out/$mode.stderr"; then
        printf '%s: Example runtime stderr differs from native Go\n' "$mode" >&2
        exit 1
    fi
done
phase=donor-final
snapshot original "$repo"
phase=complete
echo 'PASS: untouched Zyedidia Stack Example stdout assertion and runtime stderr in Go and both Rust profiles; TestSimple not selected'
