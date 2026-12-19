#!/usr/bin/env bash
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [go2rust]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
sys=$(rustc --print sysroot)/bin
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' && $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}; s="$d/upstream/tidwall-match-v111"; o="$d/oracle/tidwall-match-v111"
if (( $# == 0 )); then (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
goflag=-gcflags=all=-d=variablemakethreshold=0
(cd "$s"; sha256sum -c SHA256SUMS; go test -p 1 -buildvcs=false "$goflag" -count=1 -v .) >"$w/go.log"
# Report the separate unchanged Go-only unit suite, not native coverage.
gocount=$(grep -Ec '^--- PASS: Test' "$w/go.log")
[[ $gocount == 8 ]]
translate() {
 local mode=$1 path=$2; shift 2
 "$c" translate --source "$s" --package . --tests "$mode" --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$path" "$@"
}
# This receipt intentionally tracks the actual current cutoff, with benches
# either replayed explicitly or omitted by selecting original units.
check_cutoff() {
 local mode=$1 path=$2 rc=0; shift 2
 translate "$mode" "$path" "$@" >"$path.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$path" && ! -L "$path" ]]
 cat "$path.log"
 grep -Fq '"path":"match_test.go"' "$path.log"
 grep -Fq '"detail":"unsupported import math/rand"' "$path.log"
}
check_cutoff include "$w/full" --bench-replay 7
check_cutoff unit-examples "$w/units"
translate omit "$w/rust"
translate omit "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
rows=$(python3 -I "$o/tape.py" "$w/tape")
python3 -I - "$w" "$s" "$o" <<'PY'
import hashlib, json, sys
from pathlib import Path
w,src,o = map(Path,sys.argv[1:])
pkg="p_"+hashlib.sha256(b"github.com/tidwall/match").hexdigest()[:16]
for r in (w/"rust",w/"repeat"):
    rows=json.loads((r/"go2rust-manifest.json").read_text())["files"]
    assert len(rows)==1 and rows[0]["go"]=="match.go" and rows[0]["rust"]=="src/ported/match.rs", rows
    assert rows[0]["sha256"]==hashlib.sha256((src/"match.go").read_bytes()).hexdigest()
    assert not list(r.rglob("*.go"))
    (r/"examples").mkdir()
    (r/"examples/probe.rs").write_text((o/"probe.rs.in").read_text().replace("PKG",pkg))
PY
mkdir "$w/go"
printf 'module gopher.example/match-oracle\n\ngo 1.26.3\n\nrequire github.com/tidwall/match v1.1.1\nreplace github.com/tidwall/match => %s\n' "$s" >"$w/go/go.mod"
cp "$o/probe.go.in" "$w/go/main.go"
(cd "$w/go"; go run -p 1 -buildvcs=false "$goflag" .) <"$w/tape" >"$w/expected"
[[ $(wc -l <"$w/expected") == "$rows" ]]
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local path=$1; shift
 (cd "$path"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --locked --offline --quiet "$@" --example probe) <"$w/tape"
}
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags+=(--release); fi
 native "$w/rust" "${flags[@]}" >"$w/$profile"
 cmp "$w/expected" "$w/$profile"
done
sed -i '/^pub fn g_IsPattern(.*-> bool {/a\return false;' "$w/repeat/src/ported/match.rs"
native "$w/repeat" --release >"$w/mutant"
if cmp -s "$w/expected" "$w/mutant"; then echo "broken wildcard detection escaped the oracle" >&2; exit 1; fi
if [[ -n ${TIDWALL_MATCH_OUTPUT:-} ]]; then
 archive=$(realpath -m -- "$TIDWALL_MATCH_OUTPUT")
 mkdir -p -- "$archive"
 [[ ! -e "$archive/generated-rust" && ! -L "$archive/generated-rust" ]]
 mkdir "$archive/generated-rust"
 (cd "$w/rust"; tar --exclude=target -cf - .) | (cd "$archive/generated-rust"; tar -xf -)
 cp "$w"/{go,full,units}.log "$archive/"
fi
echo "PASS: 1 unchanged production file, all four public APIs over $rows records/profile, deterministic file map, $gocount unchanged Go-only roots, mutant detected."
