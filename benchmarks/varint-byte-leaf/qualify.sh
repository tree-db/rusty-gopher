#!/usr/bin/env bash
set -euo pipefail
ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"
HEAD_SHA=$(git rev-parse HEAD)
[[ "$HEAD_SHA" == "${VARINT_HEAD_SHA:?Set to exact checkout SHA}" ]]
PAIRED=${VARINT_HISTORICAL_PAIRED:-false}
case "$PAIRED" in true|false) ;; *) echo "VARINT_HISTORICAL_PAIRED must be true or false" >&2; exit 2 ;; esac
OUT=${1:?Provide a new evidence path}
mkdir "$OUT"; OUT=$(realpath "$OUT")
E=$(mktemp -d)
trap 'if [[ -d "$E/base" ]]; then
  git -C "$ROOT" worktree remove --force "$E/base" >/dev/null 2>&1 || true
fi; rm -rf "$E"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0
unset GODEBUG GOCOMPILEDEBUG GOGC GOMEMLIMIT CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
build(){ GOGC=15 GOMEMLIMIT=320MiB go build -p 1 -trimpath -buildvcs=false '-gcflags=example.invalid/go2rust/internal/compiler=-N -l -dwarf=false' -o "$1" .; }
build "$E/after"
printf 'head=%s\nhistorical_paired_requested=%s\n' "$HEAD_SHA" "$PAIRED" > "$OUT/commits.txt"
{ go version; rustc --version; cargo --version; grep -m1 'model name' /proc/cpuinfo; } > "$OUT/environment.txt"
(cd "$E"; sha256sum after) > "$OUT/compilers.sha256"
profile=go1.26.3-linux-amd64-v1-heap
tr(){ "$E/after" translate --source "$ROOT/upstream/$1" --package . --append-profile "$profile" --postprocess none --out "$E/$2-after" "${@:3}"; }
tr go-varint legacy --tests include
tr go-varint-v007 replay --tests include --bench-replay 7
tr go-varint-v007 examples --tests unit-examples
diff -rq -x target "$ROOT/generated/go-varint" "$E/legacy-after"
diff -rq -x target "$ROOT/generated/go-varint-v007" "$E/replay-after"
diff -rq -x target "$ROOT/generated/go-varint-v007-unit-examples" "$E/examples-after"
VARINT_BENCH_COMPILER="$E/after" bash scripts/verify/verify-benchmark-replay.sh 2>&1 | tee "$OUT/stock-replay.log"
H="$ROOT/benchmarks/varint-byte-leaf"
if [[ "$PAIRED" == false ]]; then
  bash "$H/verify-scope.sh" --current "$E/after" "$OUT/scope" 2>&1 | tee "$OUT/scope.log"
  # A future PR whose base already contains this lowering should still run
  # this correctness/eligibility job with no historical compiler or timer.
  exit 0
fi
# This immutable reference produced the unoptimized leaf in the recorded
# local evidence; the moving PR base is deliberately not a comparator.
BASE=27a4758ba9c03c88b5a1d36f09f1d9926679fe37
git worktree add --detach "$E/base" "$BASE"
(cd "$E/base"; build "$E/before")
printf 'historical_base=%s\n' "$BASE" >> "$OUT/commits.txt"
(cd "$E"; sha256sum before) >> "$OUT/compilers.sha256"
bash "$H/verify-scope.sh" "$E/before" "$E/after" "$OUT/scope" 2>&1 | tee "$OUT/scope.log"
mkdir "$E/bin"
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
