#!/usr/bin/env bash
# Verify the complete original hello/reverse package at golang/example 7f05d217867b2af52b0a28c6d1c91df97e1b5b39.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BUILT_GO2RUST UPSTREAM_HELLO_MODULE FRESH_EVIDENCE_DIR" >&2; exit 2; }
mkdir -- "$3"
out=$(realpath -e "$3")
phase=setup
work=
printf 'phase\tstatus\n' >"$out/status.tsv"
finish() {
    local rc=$?
    if [[ -n $work ]] && ! rm -rf -- "$work"; then
        printf 'cleanup\t1\n' >>"$out/status.tsv" || :
        if [[ $rc == 0 ]]; then rc=1; fi
    fi
    printf 'exit:%s\t%d\n' "$phase" "$rc" >>"$out/status.tsv" || :
    if [[ -s "$out/driver.stderr.log" ]]; then cat -- "$out/driver.stderr.log" || :; fi
    exit "$rc"
}
trap finish EXIT
exec 2>"$out/driver.stderr.log"
pass() { printf '%s\t0\n' "$phase" >>"$out/status.tsv"; }

# The upload root is evidence only. Keep tool links, Cargo outputs, and temporary
# directories in freshly allocated sibling scratch that no upload glob reaches.
work=$(mktemp -d -- "$out.work.XXXXXXXX")
mkdir -p -- "$work"/{path,home,tmp}
compiler=$(realpath -e "$1")
src=$(realpath -e "$2")
verifier=$(realpath -e -- "$0")
snapshot_helper="$(dirname -- "$verifier")/verify-gbe-original-builtins.py"
upstream=7f05d217867b2af52b0a28c6d1c91df97e1b5b39
{
    printf 'upstream=golang/example\nupstream_commit=%s\npackage=hello/reverse\n' "$upstream"
    if [[ -n ${GITHUB_SHA:-} ]]; then
        checkout=$(git -C "$(dirname -- "$verifier")" rev-parse HEAD)
        test "$checkout" = "$GITHUB_SHA"
        test "$(git -C "$src" rev-parse HEAD)" = "$upstream"
        printf 'checkout_commit=%s\ncheckout_tree=%s\n' "$checkout" \
            "$(git -C "$(dirname -- "$verifier")" rev-parse 'HEAD^{tree}')"
    fi
} >"$out/PROVENANCE.txt"
sha256sum "$verifier" "$snapshot_helper" >"$out/verifier.sha256"
# The already pinned checkout also supplies the original Go example notices.
if [[ -n ${GITHUB_SHA:-} ]]; then
    git -C "$src" show "$upstream:LICENSE" >"$work/LICENSE-upstream"
    git -C "$src" show "$upstream:PATENTS" >"$work/PATENTS-upstream"
    (cd "$work"; sha256sum --check --strict <<'NOTICES'
911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad  LICENSE-upstream
96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc  PATENTS-upstream
NOTICES
    ) >"$out/notices.log" 2>&1
    cp -- "$work/LICENSE-upstream" "$work/PATENTS-upstream" "$out/"
fi

snapshot_project() {
    python3 -IB - "$snapshot_helper" "$work/$2" "$out/$2" "$1" <<'SNAPSHOT'
from pathlib import Path
import runpy, sys
helper, scratch, evidence, stage = sys.argv[1:]
common = runpy.run_path(helper)
snapshot = common["readable_project_files"]
files = snapshot(Path(scratch))
if stage == "freeze":
    common["archive_readable_project"](Path(evidence), files)
else:
    assert files == snapshot(Path(evidence)), "tested generated project differs from archive"
SNAPSHOT
}
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$work/tmp" GOTMPDIR="$work/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
phase=verify-original-sources
cat >"$out/original.sha256" <<'HASH'
871d21b1a308c410ed106ac91e69eb0a1d4870350c776aa92816854e371c6641  go.mod
b7c16bdd747b3decc81aaa59dbc0b77cadb2ee1b7e941f661155da3e4cc6d7c2  hello.go
85ae2b79687ba3a7b1475e9d859e830f0f85c1da716594fdb8ffbe9afdd2b6f9  reverse/example_test.go
4910698348676d13ee171255cef9b2414f22d97635619377ada81c93843699a1  reverse/reverse.go
1311adf3bca22a04146ead37a3b10f67a0c4ecf8b1a5bfa0e793c3e540662025  reverse/reverse_test.go
HASH
(cd "$src"; sha256sum -c "$out/original.sha256") >"$out/sources.log" 2>&1
(cd "$src"; go list -mod=readonly -f '{{.GoFiles}} {{.TestGoFiles}} {{.XTestGoFiles}}' ./reverse) >"$out/package-files.log"
[[ $(cat -- "$out/package-files.log") == '[reverse.go] [reverse_test.go] [example_test.go]' ]]
sha256sum "$compiler" >"$out/compiler.sha256"
go version -m "$compiler" >"$out/compiler-build-info"
pass
phase=go
(cd "$src"; go test -mod=readonly -p=1 -count=1 -v ./reverse) >"$out/go.log" 2>&1
pass
phase=verify-go-roots
for root in TestString ExampleString; do grep -Fq -- "--- PASS: $root (" "$out/go.log"; done
pass
for crate in generated-rust repeat; do
    phase="translate-$crate"
    "$compiler" translate --source "$src" --package ./reverse --tests unit-examples \
        --postprocess none --out "$work/$crate" >"$out/$crate.log" 2>&1
    pass
    phase="freeze-$crate"
    snapshot_project freeze "$crate" >"$out/freeze-$crate.log" 2>&1
    pass
done
phase=repeat-diff
diff -rq -- "$work/generated-rust" "$work/repeat" >"$out/repeat-diff.log" 2>&1
pass
phase=verify-original-mappings
python3 -IB - "$src" "$work/generated-rust" <<'PY' >"$out/mappings.log" 2>&1
import hashlib, json, sys
from pathlib import Path
source, crate = map(Path, sys.argv[1:])
manifest = json.loads((crate / "go2rust-manifest.json").read_bytes())
roles = {"reverse/reverse.go": "production", "reverse/reverse_test.go": "test", "reverse/example_test.go": "test"}
assert len(manifest["files"]) == len(roles)
assert manifest["not_selected"] is None
for row in manifest["files"]:
    assert roles.pop(row["go"]) == row["role"]
    assert row["sha256"] == hashlib.sha256((source / row["go"]).read_bytes()).hexdigest()
    assert row["rust"] == "src/ported/" + row["go"].removesuffix(".go") + ".rs"
    assert (crate / row["rust"]).is_file()
selection = json.loads((crate / "go2rust-test-selection.json").read_bytes())
assert selection["package"] == "golang.org/x/example/hello/reverse"
assert [(r["name"], r["kind"], r["selected"]) for r in selection["roots"]] == [
    ("ExampleString", "example", True), ("TestString", "unit", True)]
assert not list(crate.rglob("*.go"))
PY
pass
phase=go-free-tools
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$work/path/$x"; done
for x in gcc cc ld as ar; do ln -s "$(realpath -e "$(command -v "$x")")" "$work/path/$x"; done
! PATH="$work/path" command -v go
pass
for profile in debug release; do
    opts=(); [[ $profile != release ]] || opts+=(--release)
    phase="rust-$profile"
    (cd "$work/generated-rust"; env -i PATH="$work/path" HOME="$work/home" TMPDIR="$work/tmp" \
        CARGO_HOME="$work/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_TARGET_DIR="$work/target" \
        cargo test --offline --locked --lib "${opts[@]}") >"$out/rust-$profile.log" 2>&1
    pass
    phase="verify-rust-$profile-roots"
    for root in TestString ExampleString; do grep -Eq "^test (.*::)?g_$root [.][.][.] ok$" "$out/rust-$profile.log"; done
    grep -Fq '2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$out/rust-$profile.log"
    pass
done
phase=verify-frozen-crate
snapshot_project compare generated-rust >"$out/frozen-crate.log" 2>&1
pass
phase=complete
echo 'PASS: both original Go roots and all three file mappings in stock Go and Go-free Rust debug/release'
