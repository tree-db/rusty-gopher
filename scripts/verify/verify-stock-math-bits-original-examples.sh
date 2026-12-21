#!/usr/bin/env bash
# Replay every original Go 1.26.3 math/bits stdout Example, not its unit suite.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 COMPILER NEW_EVIDENCE" >&2; exit 2; }
project=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
compiler=$(realpath -e -- "$1")
mkdir -- "$2"
report=$(realpath -e -- "$2")
work=$(mktemp -d)
phase=setup
finish() {
    status=$?
    printf '%s\t%s\n' "$phase" "$status" >"$report/status.tsv"
    if [[ -d "$work/go" && ! -L "$work/go" ]]; then
        find -P "$work/go" -type d -exec chmod u+w -- {} +
    fi
    rm -rf -- "$work"
}
trap finish EXIT

export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT=
export GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=2
unset GOCOMPILEDEBUG GODEBUG GOCACHEPROG
go version >"$report/go-version.txt"
[[ $(cat "$report/go-version.txt") == 'go version go1.26.3 linux/amd64' ]]
rustbin="$(rustc --print sysroot)/bin"
"$rustbin/rustc" -vV >"$report/rustc-version.txt"
grep -Fxq 'release: 1.93.1' "$report/rustc-version.txt"
grep -Fxq 'host: x86_64-unknown-linux-gnu' "$report/rustc-version.txt"
sha256sum "$compiler" >"$report/compiler.sha256"
go version -m "$compiler" >"$report/compiler-build-info.txt"

gr=$(go env GOROOT)
gr=$(cd -- "$gr" && pwd -P)
[[ $gr != / ]]
mkdir -- "$work"/{tmp,modcache,tools,home}
export GOMODCACHE="$work/modcache" GOTMPDIR="$work/tmp" TMPDIR="$work/tmp"
for t in rustc rustdoc cargo; do ln -s -- "$rustbin/$t" "$work/tools/$t"; done
for t in cc gcc ld as ar; do ln -s -- "$(realpath -e -- "$(command -v "$t")")" "$work/tools/$t"; done
if PATH="$work/tools" command -v go >/dev/null; then exit 2; fi

check_dirs() {
    local root=$1 d
    for d in "$root" "$root/src" "$root/src/math" "$root/src/math/bits"; do
        [[ -d "$d" && ! -L "$d" && $(cd -- "$d" && pwd -P) == "$d" ]]
    done
}

phase=stock-source
check_dirs "$gr"
awk -F '\t' '$1 ~ /^math\/bits\// { print $2 "  " $1 }' \
    "$project/audits/fixed-27/stock-files.tsv" >"$report/stock-files.sha256"
[[ $(wc -l <"$report/stock-files.sha256") == 10 ]]
(cd -- "$gr/src"; sha256sum --check --strict "$report/stock-files.sha256") >"$report/stock-files.stdout"
# Independent Go reference: actual, unmodified stock GOROOT and all original
# files. The ordinary Go test runner executes only the 36 Example roots.
phase=canonical-go
(cd -- "$gr/src"; GOROOT="$gr" go test -p 1 -count=1 -buildvcs=false -run '^Example' -json math/bits) \
    >"$report/go-canonical.jsonl" 2>"$report/go-canonical.stderr"

# The existing authenticated rebuilt-fmt owner operates in an explicitly
# Example-only GOROOT view. Keep every production source, export_test.go
# and BOTH unchanged Example files. No test/body/output comment is edited.
phase=examples-view
cp -a --reflink=auto -- "$gr" "$work/go"
check_dirs "$work/go"
chmod u+w -- "$work/go/src/math/bits"
rm -- "$work/go/src/math/bits/bits_test.go"
printf '%s\n' \
    'Stock Go build profile: Go 1.26.3 linux/amd64 v1 CGO_ENABLED=0' \
    'Canonical Go: untouched installed standard library, go test -run ^Example' \
    'Native inputs: all production, export_test.go, example_test.go, example_math_test.go unchanged' \
    'Private native view excludes only bits_test.go (26 original unit roots and workloads)' \
    'Claim: all 36 original stdout Examples, not full native math/bits unit/benchmark coverage' \
    >"$report/scope.txt"
while read -r digest relative; do
    if [[ $relative == math/bits/bits_test.go ]]; then continue; fi
    [[ ! -L "$work/go/src/$relative" ]]
    printf '%s  %s\n' "$digest" "$relative"
done <"$report/stock-files.sha256" >"$report/examples-view.sha256"
(cd -- "$work/go/src"; sha256sum --check --strict "$report/examples-view.sha256") >"$report/examples-view.stdout"
phase=examples-view-go
(cd -- "$work/go/src"; GOROOT="$work/go" go test -p 1 -count=1 -buildvcs=false -run '^Example' -json math/bits) \
    >"$report/go-view.jsonl" 2>"$report/go-view.stderr"

phase=translate
rust="$work/native"
GOROOT="$work/go" "$compiler" translate --source "$work/go/src" --package ./math/bits \
    --stock-stdlib --tests include --rust-layout legacy --postprocess none --out "$rust" \
    >"$report/translate.stdout" 2>"$report/translate.stderr"
mkdir -- "$report/generated"
cp -a -- "$rust/." "$report/generated/"
phase=verify-mapping
python3 -IB - "$report" "$rust" "$work/go/src" <<'PY'
import hashlib
import json
import re
import sys
from pathlib import Path

out, rust, source = map(Path, sys.argv[1:])
base = "math/bits/"
old = "example_test.go"
new = "example_math_test.go"
docs = {old, new}
rows = {
    file: set(re.findall(r"^func (Example\w*)\(\) \{$", (source / (base + file)).read_text(), re.M))
    for file in docs
}
assert len(rows[old]) == 28
assert rows[new] == {f"Example{op}{width}" for op in ("Add", "Sub", "Mul", "Div") for width in (32, 64)}
roots = rows[old] | rows[new]
assert len(roots) == 36
for profile in ("canonical", "view"):
    events = [json.loads(x) for x in (out / f"go-{profile}.jsonl").read_bytes().splitlines()]
    assert not any(x["Action"] in {"fail", "skip"} for x in events)
    names = [x["Test"] for x in events if x["Action"] == "pass" and "Test" in x]
    assert len(names) == len(roots) and set(names) == roots, names
    assert [e["Package"] for e in events if e["Action"] == "pass" and "Test" not in e] == ["math/bits"]
files = {base + name for name in docs | {"bits.go", "bits_errors.go", "bits_tables.go", "export_test.go"}}
manifest = json.loads((rust / "go2rust-manifest.json").read_bytes())
entries = manifest["files"]
assert len(entries) == len(files) and {e["go"] for e in entries} == files, entries
assert manifest["test_only_packages"] == ["math/bits_test [math/bits.test]"], manifest
for e in entries:
    path = e["go"]
    leaf = path.removeprefix(base)
    assert e["sha256"] == hashlib.sha256((source / path).read_bytes()).hexdigest(), e
    assert e["role"] == ("test" if leaf in docs | {"export_test.go"} else "production"), e
    assert e["package"] == ("math/bits_test [math/bits.test]" if leaf in docs else "math/bits"), e
    rustpath = "src/ported/" + path.removesuffix(".go") + ".rs"
    assert e["rust"] == rustpath and (rust / rustpath).is_file(), e
    if leaf in docs:
        body = (rust / rustpath).read_text()
        names = re.findall(r"^fn g_(Example\w*)\(\) \{$", body, re.M)
        assert len(names) == len(rows[leaf]) and set(names) == rows[leaf], names
        if leaf == new:
            assert body.count("crate::go_example::append(") == 16
            assert body.count(".with_values(|data|") == 32
assert not list(rust.rglob("*.go"))
(out / "original-example-roots.json").write_text(
    json.dumps({base + k: sorted(v) for k, v in rows.items()}, indent=2, sort_keys=True) + "\n"
)
PY

phase=verify-retained-source
(cd -- "$gr/src"; sha256sum --check --strict "$report/stock-files.sha256") >"$report/canonical-source-after.stdout"
(cd -- "$work/go/src"; sha256sum --check --strict "$report/examples-view.sha256") >"$report/view-source-after.stdout"
find -P "$work/go" -type d -exec chmod u+w -- {} +
rm -rf -- "$work/go"

for profile in debug release; do
    phase="rust-$profile"
    args=()
    if [[ $profile == release ]]; then args=(--release); fi
    (cd -- "$rust"; env -i "PATH=$work/tools" "HOME=$work/home" "CARGO_HOME=$work/home/cargo" \
        "TMPDIR=$work/tmp" CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 \
        "$work/tools/cargo" test --offline --locked --lib "${args[@]}" -- --test-threads=1) \
        >"$report/$profile.stdout" 2>"$report/$profile.stderr"
    python3 -IB - "$report" "$profile" <<'PY'
import json
import re
import sys
from pathlib import Path

out, profile = Path(sys.argv[1]), sys.argv[2]
rows = json.loads((out / "original-example-roots.json").read_bytes())
roots = set().union(*rows.values())
log = (out / f"{profile}.stdout").read_text()
names = re.findall(r"^test (?:[^\n]+::)?g_(Example\w*) \.\.\. ok$", log, re.M)
assert len(names) == len(roots) and set(names) == roots, log
assert "test result: ok. 36 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in log, log
PY
done

phase=complete
echo 'PASS: all 36 unchanged stock math/bits stdout Examples in canonical Go, bounded-view Go, and Go-free Rust debug/release'
