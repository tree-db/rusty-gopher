#!/usr/bin/env bash
# Replay three unchanged production packages. Only iter's selected example is a native upstream test.
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
(( $# == 1 )) || { echo "Usage: $0 PREBUILT_GO2RUST" >&2; exit 2; }
exe=$(realpath -e -- "$1")
test -x "$exe"
f="$d/upstream/breadth-fasthash"; i="$d/upstream/breadth-iter"; oracle="$d/oracle/breadth"
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w/path" "$w/home" "$w/cargo" "$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOPROXY=off GOTOOLCHAIN=local GOWORK=off GOFLAGS= GOEXPERIMENT=
unset GODEBUG GOCOMPILEDEBUG GOROOT GOTOOLDIR
[[ $(go env GOVERSION) == go1.26.3 ]]
rs=$(rustc --print sysroot)
[[ $("$rs/bin/rustc" --version | cut -d' ' -f2) == 1.93.1 ]]
[[ $("$rs/bin/rustc" -vV | sed -n 's/^host: //p') == x86_64-unknown-linux-gnu ]]
for x in cargo rustc rustdoc; do ln -s "$rs/bin/$x" "$w/path/$x"; done
for x in cc gcc ar as ld; do ln -s "$(command -v "$x")" "$w/path/$x"; done
if PATH="$w/path" command -v go >/dev/null 2>&1; then
 echo "Go unexpectedly present in native Rust PATH" >&2; exit 1
fi
native(){ (cd -- "$w"; env -i PATH="$w/path" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/cargo" CARGO_TARGET_DIR="$w/target" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 "$@"); }
verify_sources(){ (cd "$d" && sha256sum -c --quiet oracle/breadth/SOURCES.sha256); }
verify_sources
python3 -E "$oracle/tape.py" >"$w/tape.tsv"
[[ $(wc -l <"$w/tape.tsv") -eq 2974 ]]
for name in fnv1 fnv1a; do
 (cd "$f"; go test -count=1 -p 1 -buildvcs=false "./$name")
 "$exe" translate --source "$f" --package "./$name" --tests omit --postprocess none --out "$w/$name"
 diff -r "$d/generated/breadth-$name" "$w/$name"
 mkdir "$w/$name/src/bin"
 cp "$oracle/$name.rs" "$w/$name/src/bin/parity.rs"
 cp "$oracle/$name.go.in" "$w/$name.go"
 (cd "$f"; go run -p 1 -buildvcs=false "$w/$name.go" <"$w/tape.tsv") >"$w/$name.go.out"
 [[ $(wc -l <"$w/$name.go.out") -eq 2974 ]]
 for profile in debug release; do
  args=(); [[ $profile != release ]] || args=(--release)
  native "$w/path/cargo" run --quiet --offline --locked --manifest-path "$w/$name/Cargo.toml" "${args[@]}" --bin parity <"$w/tape.tsv" >"$w/$name.$profile.out"
  cmp "$w/$name.go.out" "$w/$name.$profile.out"
 done
 echo "PASS $name: 2,974 exact rows, 12 APIs and two constants, both Rust profiles; original tests passed in Go"
done
(cd "$i"; go test -count=1 -p 1 -buildvcs=false .)
"$exe" translate --source "$i" --package . --tests examples --postprocess none --out "$w/iter"
diff -r "$d/generated/breadth-iter" "$w/iter"
python3 -E - "$w/iter/go2rust-test-selection.json" <<'PY'
import json, pathlib, sys
r = json.loads(pathlib.Path(sys.argv[1]).read_text())
wanted = [('ExampleN', True), ('TestAllocs', False)]
if r['mode'] != 'examples' or [(x['name'], x['selected']) for x in r['roots']] != wanted:
    raise SystemExit('unexpected original test selection')
PY
for profile in debug release; do
 args=(); [[ $profile != release ]] || args=(--release)
 native "$w/path/cargo" test --offline --locked --lib --manifest-path "$w/iter/Cargo.toml" "${args[@]}" >"$w/iter.$profile.log" 2>&1 || { cat "$w/iter.$profile.log" >&2; exit 1; }
 grep -Eq '^test .+::g_ExampleN \.\.\. ok$' "$w/iter.$profile.log"
 grep -Fq 'test result: ok. 1 passed; 0 failed; 0 ignored;' "$w/iter.$profile.log"
done
verify_sources
echo 'PASS iter: unchanged ExampleN in both Rust profiles; TestAllocs is Go-only'
