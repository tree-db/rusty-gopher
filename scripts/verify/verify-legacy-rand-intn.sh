#!/usr/bin/env bash
# Usage: [INTN_OUTPUT=/dir] ./verify-legacy-rand-intn.sh [go2rust]
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [compiler]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
sys=$(rustc --print sysroot)/bin
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' && $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}; s="$d/fixtures/legacy-rand-intn"; o="$d/oracle/legacy-rand-intn"
if (( $# == 0 )); then (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
for name in rust repeat; do "$c" translate --source "$s" --package . --tests omit --postprocess none --out "$w/$name"; done
diff -rq -- "$w/rust" "$w/repeat"
echo 'package randprobe; import "math/rand"; func Escape() func(int) int { r := rand.New(rand.NewSource(2)); return r.Intn }' >"$w/bad.go"
mkdir "$w/bad"
cp "$s/go.mod" "$w/bad/"
mv "$w/bad.go" "$w/bad/intn.go"
rc=0
"$c" translate --source "$w/bad" --package . --tests omit --postprocess none --out "$w/rejected" >"$w/refusal" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/rejected" && ! -L "$w/rejected" ]]
grep -Fq 'native legacy Rand local cannot escape' "$w/refusal"
cp -R "$s" "$w/source"
mkdir -p "$w/source/cmd/probe"
cp "$o/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go run -p 1 -buildvcs=false ./cmd/probe) >"$w/expected"
[[ $(wc -l <"$w/expected") == 23223 ]]
python3 -I - "$w" "$s" "$o" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
w,s,o=map(Path,sys.argv[1:])
p='p_'+hashlib.sha256(b'example.invalid/rand-intn-probe').hexdigest()[:16]
for name in ('rust','repeat'):
    r=w/name
    rows=json.loads((r/'go2rust-manifest.json').read_text())['files']
    assert len(rows)==1 and rows[0]['go']=='intn.go' and rows[0]['rust']=='src/ported/intn.rs'
    assert rows[0]['sha256']==hashlib.sha256((s/'intn.go').read_bytes()).hexdigest()
    assert not list(r.rglob('*.go'))
    (r/'examples').mkdir()
    cargo=(r/'Cargo.toml').read_text()
    crate=re.search(r'^name = "([^"]+)"',cargo,re.M).group(1).replace('-','_')
    (r/'examples/probe.rs').write_text((o/'probe.rs.in').read_text().replace('PKG',p).replace('go2rust_output',crate))
PY
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local target=$1; shift
 (cd "$target"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --locked --offline --quiet "$@" --example probe)
}
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags+=(--release); fi
 native "$w/rust" "${flags[@]}" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
# Incorrectly taking modulo without rejection must perturb this tape.
sed -i 's/if v <= max { return (v % n) as i64; }/return (v % n) as i64;/' "$w/repeat/src/go_legacy_rand.rs"
native "$w/repeat" --release >"$w/mutant"
if cmp -s "$w/expected" "$w/mutant"; then echo "broken rejection loop escaped the Intn oracle" >&2; exit 1; fi
if [[ -n ${INTN_OUTPUT:-} ]]; then
 archive=$(realpath -m -- "$INTN_OUTPUT")
 mkdir -p -- "$archive"
 [[ ! -e "$archive/generated-rust" && ! -L "$archive/generated-rust" ]]
 mkdir "$archive/generated-rust"
 (cd "$w/rust"; tar --exclude=target -cf - .) | (cd "$archive/generated-rust"; tar -xf -)
fi
echo 'PASS: exact local legacy Intn over 23,220 rows and three string panics per Rust profile; nested and interleaved state, mutation detected, escaped method rejected.'
