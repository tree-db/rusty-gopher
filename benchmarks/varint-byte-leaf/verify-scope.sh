#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")" && pwd -P)
before=$(realpath -- "${1:?Baseline compiler required}")
after=$(realpath -- "${2:?Candidate compiler required}")
out=${3:?Provide a new evidence path}
mkdir "$out"
out=$(realpath -- "$out")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/source" "$w/tools" "$w/home"
cp "$d/controls.go.in" "$w/source/main.go"
printf 'module example.invalid/varint-byte-leaf-controls\n\ngo 1.26.3\n' > "$w/source/go.mod"
(cd "$w/source"; go build -p 1 -trimpath -buildvcs=false -o "$w/native-go" .)
"$w/native-go" > "$out/go.stdout" 2> "$out/go.stderr"
test ! -s "$out/go.stdout"
printf '124\n125\n126\n0 9 12 12\n27 77 1 11 12 90\n45 77 1 20 21 90\n' > "$out/expected.stderr"
cmp "$out/expected.stderr" "$out/go.stderr"
for lane in before after; do
    compiler=$before
    if [[ $lane == after ]]; then compiler=$after; fi
    "$compiler" translate --source "$w/source" --package . --tests omit --postprocess none --out "$w/$lane"
    cp "$w/$lane/src/ported/main.rs" "$out/$lane.rs"
done
bash "$d/require-baseline.sh" "$out/before.rs"
python3 -I - "$out" <<'PY'
from pathlib import Path
import re, sys
out = Path(sys.argv[1])
before = (out / "before.rs").read_text()
after = (out / "after.rs").read_text()

def body(source, name):
    marker = re.compile(r"(?m)^(?:pub )?fn g_" + re.escape(name) + r"\(")
    match, = marker.finditer(source)
    tail = source[match.start():]
    stop = re.search(r"(?m)^(?:pub )?fn ", tail[1:])
    return tail if stop is None else tail[:stop.start() + 1]

opt = "with_values(|_g_leaf_bytes|"
for name, eligible in [("Leaf", True), ("Callback", False), ("Write", False),
                       ("Alias", False), ("ExtraUse", False)]:
    baseline, candidate = body(before, name), body(after, name)
    assert "_grange.get(" in baseline, name
    assert (opt in candidate) == eligible, name
    if eligible:
        assert "_grange.get(" not in candidate, name
    else:
        assert baseline == candidate and "_grange.get(" in candidate, name
print("PASS: leaf optimized; callback, write, alias and additional source use retain exact baseline bodies")
PY
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
rm -rf -- "$w/source"
for lane in before after; do
    for profile in debug release; do
        args=()
        if [[ "$profile" == release ]]; then args=(--release); fi
        (
            cd "$w/$lane"
            env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
                CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
                "$w/tools/cargo" run --offline --locked --quiet "${args[@]}"
        ) > "$out/$lane-$profile.stdout" 2> "$out/$lane-$profile.stderr"
        cmp "$out/go.stdout" "$out/$lane-$profile.stdout"
        cmp "$out/go.stderr" "$out/$lane-$profile.stderr"
    done
done
printf 'PASS: native Go stdout/stderr match both Go-free Rust compilers in debug and release\n'
