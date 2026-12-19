#!/usr/bin/env bash
# Use an explicitly supplied compiler. Do not silently qualify another binary.
set -euo pipefail
[[ $# = 1 ]] || { echo 'usage: verify-logos-text.sh /absolute/path/to/go2rust' >&2; exit 2; }
compiler=$(realpath "$1")
here=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
if [[ ${RG_LOGOS_KEEP_WORK:-0} = 1 ]]; then
    printf 'Retained evidence directory: %s\n' "$w"
else
    trap 'rm -rf "$w"' EXIT
fi
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOTOOLCHAIN=local GOPROXY=off GOFLAGS='' GOEXPERIMENT='' GOMAXPROCS=1
export CARGO_NET_OFFLINE=true
gob=$(command -v go); car=$(command -v cargo)
rc=$(command -v rustc); rd=$(command -v rustdoc)
"$gob" version |grep -Fx 'go version go1.26.3 linux/amd64'
for t in car rc rd; do
    # Use real toolchain binaries, not PATH aliases or rustup shims.
    printf -v "$t" '%s' "$(realpath "${!t}")"
    [[ "${!t}" = /* && -x "${!t}" ]]
done
"$rc" --version |grep -Eq '^rustc 1\.93\.1 '
"$car" --version |grep -Eq '^cargo 1\.93\.1 '
mkdir -p "$w/native-tools"
for tool in cc as ld ar; do
    ln -s "$(command -v "$tool")" "$w/native-tools/$tool"
done
# This is a constructed PATH, not a claim about a system directory.
env PATH="$w/native-tools" /bin/sh -c '! command -v go && ! command -v gofmt'
sha256sum "$compiler"
cd "$here/upstream/logos-text"
sha256sum -c SHA256SUMS
"$gob" test -v ./internal/text -count=1 |tee "$w/gotest.log"
for n in TestEllipsizeNeverSplitsAMultibyteRune TestEllipsizeLeavesAShortStringAlone TestTruncateNeverSplitsAMultibyteRune; do
    grep -Fq -- "--- PASS: $n " "$w/gotest.log"
done
"$compiler" translate --source "$here/upstream/logos-text" --package ./internal/text --tests unit-examples --postprocess none --out "$w/logos"
"$compiler" translate --source "$here/fixtures/logos-text-primitives" --package . --tests omit --postprocess none --out "$w/primitive"
python3 - "$w/logos/go2rust-test-selection.json" <<'PY'
import json, pathlib, sys
j=json.loads(pathlib.Path(sys.argv[1]).read_text())
r=j["roots"]
assert len(r)==3 and all(x["selected"] and x["kind"]=="unit" for x in r),r
PY
env_rust() {
    local name=$1; shift
    env PATH="$w/native-tools" RUSTC="$rc" RUSTDOC="$rd" CARGO_HOME="$w/cargo-home" CARGO_TARGET_DIR="$w/targets/$name" \
        "$car" "$@" --offline --locked -j1 --manifest-path "$w/$name/Cargo.toml"
}
for m in debug release; do
    flags=()
    [[ $m = debug ]] || flags+=(--release)
    env_rust logos test "${flags[@]}" >"$w/logos-$m.tests" 2>&1 || { cat "$w/logos-$m.tests"; exit 1; }
    grep -F '3 passed; 0 failed; 0 ignored' "$w/logos-$m.tests"
done
mkdir -p "$w/go-probe"
cp "$here/oracle/logos-text/oracle.go.in" "$w/go-probe/main.go"
cat >"$w/go-probe/go.mod" <<MOD
module github.com/Coder8124/logos/qualification

go 1.26.0
require (
github.com/Coder8124/logos v0.0.0
example.invalid/logos-text-primitives v0.0.0
)
replace github.com/Coder8124/logos => $here/upstream/logos-text
replace example.invalid/logos-text-primitives => $here/fixtures/logos-text-primitives
MOD
(cd "$w/go-probe"; "$gob" build -mod=readonly -buildvcs=false -o "$w/go-oracle" .)
python3 "$here/oracle/logos-text/tape.py" >"$w/tape"
"$w/go-oracle" <"$w/tape" >"$w/go.rows"
test "$(wc -l <"$w/go.rows")" -eq 76776
python3 - "$w" "$here/oracle/logos-text/probe.rs.in" <<'PY'
import pathlib, re, sys
w, template=map(pathlib.Path,sys.argv[1:])
source=template.read_text()
exprs={
  "logos":'let _ = b; writeln!(out,"{}\\t{}",encode(&g::g_Ellipsize(a.clone(),n)),encode(&g::g_Truncate(a,n)))?;',
  "primitive":'''
let (valid, suffix, events)=g::g_EvaluateOnce(a.clone(),b.clone());
assert_eq!(valid,g::g_Valid(a.clone()));
assert_eq!(suffix,g::g_HasSuffix(a.clone(),b));
assert_eq!(events,123);
let observed=|r:std::thread::Result<Str>|r.map_or_else(|_|"P".to_string(), |s|format!("O{}",encode(&s)));
let plain=observed(std::panic::catch_unwind(std::panic::AssertUnwindSafe(||g::g_Bounded(a.clone(),n))));
let minus=observed(std::panic::catch_unwind(std::panic::AssertUnwindSafe(||g::g_BoundedMinus(a,n))));
writeln!(out,"{}\\t{}\\t{}\\t{}\\t{}",valid,suffix,events,plain,minus)?;
''',
}
for name,expr in exprs.items():
    d=w/name
    groups=re.findall(r"pub mod (p_[a-f0-9]+);",(d/"src/lib.rs").read_text())
    assert len(groups)==1,groups
    (d/"src/probe.rs").write_text(source.replace("__GO_GROUP__",groups[0]).replace("__OBSERVE__",expr))
    with (d/"Cargo.toml").open("a") as manifest:
        manifest.write('\n[[bin]]\nname="probe"\npath="src/probe.rs"\n')
PY
for m in debug release; do
    flags=()
    [[ $m = debug ]] || flags+=(--release)
    for n in logos primitive; do
        env_rust "$n" run --bin probe "${flags[@]}" <"$w/tape" >"$w/$n-$m.rows" 2>"$w/$n-$m.log" || { cat "$w/$n-$m.log"; exit 1; }
    done
    paste "$w/logos-$m.rows" "$w/primitive-$m.rows" >"$w/rust-$m.rows"
    cmp "$w/go.rows" "$w/rust-$m.rows"
done
sha256sum "$w/tape" "$w/go.rows" "$w/rust-debug.rows" "$w/rust-release.rows"
python3 "$here/oracle/logos-text/refusals.py" "$compiler" "$w"
