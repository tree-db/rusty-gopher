#!/usr/bin/env bash
set -euo pipefail
ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"
BASE=$(git rev-parse "${VARINT_BASE_SHA:?Set to current base SHA}^{commit}")
HEAD_SHA=$(git rev-parse HEAD)
[[ "$HEAD_SHA" == "${VARINT_HEAD_SHA:?Set to exact PR head SHA}" ]]
git merge-base --is-ancestor "$BASE" "$HEAD_SHA"
OUT=${1:?Provide a new evidence path}
mkdir "$OUT"; OUT=$(realpath "$OUT")
E=$(mktemp -d)
mkdir "$E/bin"
trap 'git -C "$ROOT" worktree remove --force "$E/base" >/dev/null 2>&1 || true; rm -rf "$E"' EXIT
git worktree add --detach "$E/base" "$BASE"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0
unset GODEBUG GOCOMPILEDEBUG GOGC GOMEMLIMIT CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
build(){ GOGC=15 GOMEMLIMIT=320MiB go build -p 1 -trimpath -buildvcs=false '-gcflags=example.invalid/go2rust/internal/compiler=-N -l -dwarf=false' -o "$1" .; }
(cd "$E/base"; build "$E/before")
build "$E/after"
printf 'base=%s\nhead=%s\n' "$BASE" "$HEAD_SHA" > "$OUT/commits.txt"
{ go version; rustc --version; cargo --version; grep -m1 'model name' /proc/cpuinfo; } > "$OUT/environment.txt"
(cd "$E"; sha256sum before after) > "$OUT/compilers.sha256"
profile=go1.26.3-linux-amd64-v1-heap
for lane in before after; do
 root="$ROOT"; [[ "$lane" != before ]] || root="$E/base"
 tr(){ "$E/$lane" translate --source "$root/upstream/$1" --package . --append-profile "$profile" --postprocess none --out "$E/$2-$lane" "${@:3}"; }
 tr go-varint legacy --tests include
 tr go-varint-v007 replay --tests include --bench-replay 7
 tr go-varint-v007 examples --tests unit-examples
 diff -rq -x target "$root/generated/go-varint" "$E/legacy-$lane"
 diff -rq -x target "$root/generated/go-varint-v007" "$E/replay-$lane"
 diff -rq -x target "$root/generated/go-varint-v007-unit-examples" "$E/examples-$lane"
done
VARINT_BENCH_COMPILER="$E/after" bash scripts/verify/verify-benchmark-replay.sh 2>&1 | tee "$OUT/stock-replay.log"
H="$ROOT/benchmarks/varint-byte-leaf"
bash "$H/verify-scope.sh" "$E/before" "$E/after" "$OUT/scope" 2>&1 | tee "$OUT/scope.log"
cp -a "$ROOT/upstream/go-varint-v007" "$E/go-src"
(cd "$E/go-src"; sha256sum -c SHA256SUMS)
mkdir -p "$E/go-src/cmd/probe"
cp "$H/main.go.in" "$E/go-src/cmd/probe/main.go"
(cd "$E/go-src"; go build -p 1 -trimpath -buildvcs=false -o "$E/bin/actual-go" ./cmd/probe)
for lane in before after; do
 "$E/$lane" translate --source "$ROOT/upstream/go-varint-v007" --package . --tests omit --postprocess none --out "$E/timed-$lane"
 grep -q 'pub fn g_FromUvarint' "$E/timed-$lane/src/ported/varint.rs"
 if [[ "$lane" == after ]]; then
   grep -qF 'with_values(|_g_leaf_bytes|' "$E/timed-$lane/src/ported/varint.rs"
 else
   bash "$H/require-baseline.sh" "$E/timed-$lane/src/ported/varint.rs"
 fi
 mkdir -p "$E/timed-$lane/src/bin"
 mod=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$E/timed-$lane/src/lib.rs" | tail -1)
 [[ "$mod" =~ ^p_[a-f0-9]{16}$ ]]
 sed "s/MODULE/$mod/" "$H/main.rs.in" > "$E/timed-$lane/src/bin/probe.rs"
 (cd "$E/timed-$lane"; RUSTFLAGS=-Awarnings cargo build --quiet --offline --locked --release --bin probe; cp target/release/probe "$E/bin/actual-$lane")
done
# Seed the regression with actual optimized emitted source. The same check
# must fail before any benchmark can report a comparison against it.
rc=0
bash "$H/require-baseline.sh" "$E/timed-after/src/ported/varint.rs" > "$OUT/optimized-baseline-rejection.log" 2>&1 || rc=$?
[[ "$rc" == 1 ]]
grep -Fxq 'Baseline already uses the optimized leaf-byte borrow' "$OUT/optimized-baseline-rejection.log"
cp "$E/timed-before/src/ported/varint.rs" "$OUT/generated-varint-before.rs"
cp "$E/timed-after/src/ported/varint.rs" "$OUT/generated-varint-after.rs"
python3 -IB "$H/measure.py" "$OUT" "$E/bin" | tee "$OUT/paired-summary.txt"
(cd "$E/bin"; sha256sum actual-{go,before,after}) > "$OUT/executables.sha256"
(cd "$OUT"; sha256sum paired-actual.tsv generated-varint-before.rs generated-varint-after.rs) > "$OUT/SHA256SUMS"
