#!/usr/bin/env bash
set -euo pipefail
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
c=$(realpath "$1"); w=$(realpath -m "$2"); mkdir "$w"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local CARGO_INCREMENTAL=0
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
p="$root/oracle/receiver-index-byte"
mkdir -p "$w/source/cmd/probe"
printf 'module example.invalid/window\n\ngo 1.26\n' > "$w/source/go.mod"
cp "$p/package.go.in" "$w/source/window.go"
cp "$p/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go build -buildvcs=false -trimpath -o "$w/go-probe" ./cmd/probe)
PATH=/nonexistent "$w/go-probe" > "$w/go.txt"
"$c" translate --source "$w/source" --package . --tests omit --postprocess none --out "$w/native"
generated="$w/native/src/ported/window.rs"
[[ $(grep -c 'go_std::index_byte_values' "$generated") == 2 ]]
[[ $(grep -c 'go_std::index_byte(' "$generated") == 3 ]]
m=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/native/src/lib.rs")
[[ -n "$m" ]]; mkdir "$w/native/examples"
sed "s/MODULE/$m/g" "$p/probe.rs.in" > "$w/native/examples/verifier.rs"
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 (cd "$w/native"; cargo build --offline --locked --quiet "${flags[@]}" --example verifier)
 PATH=/nonexistent "$w/native/target/$mode/examples/verifier" > "$w/$mode.txt"
 cmp "$w/go.txt" "$w/$mode.txt"
done
printf '%s\n' "$(wc -l < "$w/go.txt") exactly matched visible-window, nil and panic records in both generated profiles."
cp -a "$root/upstream/jackc-pgx-pgio-e2af963" "$w/pgio"
(cd "$w/pgio"; sha256sum -c SHA256SUMS > "$w/checksums.log"; go test '-gcflags=all=-d=variablemakethreshold=0' -count=1 -v ./internal/pgio > "$w/pgio-go.log")
[[ $(grep -c '^--- PASS: Test' "$w/pgio-go.log") == 23 ]]
"$c" translate --source "$w/pgio" --package ./internal/pgio --append-profile go1.26.3-linux-amd64-v1-heap --tests unit --test-file read_test.go --test-file write_test.go --postprocess none --out "$w/pgio-rust"
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 (cd "$w/pgio-rust"; cargo test --offline --locked --quiet "${flags[@]}" --no-run --message-format=json) > "$w/pgio-build-$mode.json"
 test_bin=$(python3 - "$w/pgio-build-$mode.json" <<'PY'
import json, sys
rows=[json.loads(x) for x in open(sys.argv[1])]
bins=[x['executable'] for x in rows if x.get('executable') and x['profile']['test']]
assert len(bins)==1,bins
print(bins[0])
PY
)
 PATH=/nonexistent "$test_bin" --test-threads=1 > "$w/pgio-$mode.log"
 grep -F '23 passed' "$w/pgio-$mode.log"
done
