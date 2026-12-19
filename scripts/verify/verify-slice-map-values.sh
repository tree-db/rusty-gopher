#!/usr/bin/env bash
set -euo pipefail
(( $# <= 1 )) || exit 2
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
work=$(mktemp -d); trap 'rm -rf -- "$work"' EXIT
oracle="$root/oracle/slice-map-values"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' && "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
compiler=${1:-"$work/compiler"}
if (( $# == 0 )); then (cd "$root"; go build -p 1 -trimpath -buildvcs=false -o "$compiler" .); fi
compiler=$(realpath -e "$compiler")
profile=go1.26.3-linux-amd64-v1-heap
heap=-gcflags=all=-d=variablemakethreshold=0
new() {
 mkdir "$work/$1"
 printf 'module example.invalid/slicemap\n\ngo 1.26.3\n' > "$work/$1/go.mod"
}
trans() { "$compiler" translate --source "$work/$1" --package . --tests omit --append-profile "$profile" --postprocess none --out "$work/$2"; }
new src
cp "$oracle/core.in" "$work/src/core.go"
trans src rust
trans src twin
diff -rq "$work/rust" "$work/twin"
mkdir "$work/src/cmd" "$work/rust/src/bin" "$work/tools" "$work/home"
cp "$oracle/go.in" "$work/src/cmd/main.go"
mod=$(sed -n 's/^.*pub mod \(p_[0-9a-f]*\);$/\1/p' "$work/rust/src/lib.rs")
crate=$(sed -n 's/^name = "\(.*\)"$/\1/p' "$work/rust/Cargo.toml" | head -1)
[[ $mod =~ ^p_[a-f0-9]{16}$ && -n $crate ]]
sed -e "s/PACKAGE/${crate//-/_}/g" -e "s/MODULE/$mod/g" "$oracle/rust.in" > "$work/rust/src/bin/drive.rs"
python3 -I - <<'PY' > "$work/input"
import random
r=random.Random(17029351)
for k in [0,1,2,256,65534,65535,2147483647,4294967294,4294967295]:
    for v in [0,1,2,65530,65531,65532,65533,65534,65535]: print(k,v)
for _ in range(8192): print(r.getrandbits(32),r.getrandbits(16))
PY
(cd "$work/src"; go run -p 1 "$heap" ./cmd) < "$work/input" > "$work/go.out"
[[ $(wc -l < "$work/go.out") == 8274 ]]
printf '%s  %s\n' 5f6b9a4142769cbd24832d3dd247b59b24313c1b7ca234eb6bdb9f5e47b6eb72 "$work/go.out" | sha256sum -c -
sys=$(dirname "$(command -v rustc)")
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$work/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$work/tools/$t"; done
if PATH="$work/tools" command -v go >/dev/null; then echo 'Go visible in native replay' >&2; exit 1; fi
native() {
 (cd "$work/rust"; env -i HOME="$work/home" PATH="$work/tools" CARGO_HOME="$work/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$work/tools/cargo" "$@")
}
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags=(--release)
 native run --offline --quiet --locked "${flags[@]}" --bin drive < "$work/input" > "$work/$mode.out"
 cmp "$work/go.out" "$work/$mode.out"
done
# A deeply copied lookup breaks alias semantics even if lengths and values
# matched at the instant of the original map read.
python3 -I - "$work/rust/src/ported/core.rs" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]); a=p.read_text(); rows=a.splitlines(keepends=True)
# Replace the one lookup feeding the borrowed alias with a fresh slice.
hits=[i for i,l in enumerate(rows) if 'let mut g_borrowed' in l and '.get(' in l]
assert len(hits)==1, hits
j=hits[0]; line=rows[j]; head,rhs=line.rstrip().split(' = ',1); assert rhs.endswith(';'),line
rows[j]=head+' = crate::go_slice::Slice::literal(('+rhs[:-1]+').to_vec());\n'
p.write_text(''.join(rows))
PY
native run --offline --quiet --locked --bin drive < "$work/input" > "$work/mutant.out"
if cmp -s "$work/go.out" "$work/mutant.out"; then echo 'deep copy mutant survived' >&2; exit 1; fi
while IFS='|' read -r label reason; do
 new "$label"; cp "$oracle/$label.in" "$work/$label/p.go"
 (cd "$work/$label"; go test -p 1 .) >/dev/null
 rc=0; trans "$label" old-refusal > "$work/$label.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $work/old-refusal && ! -L $work/old-refusal ]]
 grep -Fq "$reason" "$work/$label.log" || { cat "$work/$label.log"; exit 1; }
done <<'CASES'
unnamed-order|slice-valued map graph mixes calls with potentially trapping operands
named-alias-order|separate a map, pointer or slice read from sibling calls
grouped-len|parenthesized builtin is not lowered with slice-valued maps
capacity|dynamic string-to-byte conversion may expose unmodeled slice capacity
float|binary64 map keys are not lowered
namedvalue|non-scalar or named type
literal|slice-valued map literals require constant keys
global|non-scalar or named type
CASES
if [[ -n ${SLICE_MAP_OUTPUT:-} ]]; then
    source "$root/scripts/verify/replay-output.sh"
    publish_rust_replay "$SLICE_MAP_OUTPUT" "$work/twin" "$work/rust/src/bin/drive.rs" "$work/input" "$work/go.out"
fi
echo 'PASS: 8,274 Go/Rust slice-map rows/profile, deep-copy mutant, eight atomic scope refusals'
