#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/..";pwd -P); w=$1; c=$2
mkdir -p "$w/evidence/choose" "$w/evidence/shadow"
p="$w/evidence"
printf 'module example.org/branches\ngo 1.26\n' > "$p/go.mod"
cp "$d/upstream/go-ifelse-4df63f1/ifelse.go" "$p/choose/choose.go"
sed -i 's/^package ifelse$/package choose/' "$p/choose/choose.go"
cp "$d/branch-proof/shadow.go.in" "$p/shadow/check.go"
cp "$d/branch-proof/other.go.in" "$p/other.go"
cp "$d/branch-proof/probe.go.in" "$p/probe.go";cp "$d/branch-proof/probe_test.go.in" "$p/probe_test.go"
(cd "$p"; go test -buildvcs=false -p 1 -v -count=1 .) > "$w/probe.go.log" 2>&1
assert_trace() { local obs; obs=$(grep -E "^BRANCH_[AB]$" "$1" | paste -sd " "); [[ $obs == "BRANCH_A BRANCH_B BRANCH_A BRANCH_B BRANCH_A BRANCH_B BRANCH_A" ]] || { echo "wrong call order: $obs"; return 1; }; }
assert_trace "$w/probe.go.log"
"$c" translate --source "$p" --package . --tests unit-examples --postprocess none --out "$w/probe-crate"
for m in debug release;do flag=(); [[ $m == debug ]]||flag=(--release); env -i HOME="$w/empty-home" CARGO_HOME="$w/empty-home/cargo" PATH="$w/tools" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings "$w/tools/cargo" test -q --offline "${flag[@]}" --manifest-path "$w/probe-crate/Cargo.toml" -- --nocapture > "$w/probe.$m.log" 2>&1; assert_trace "$w/probe.$m.log"; grep -F '1 passed; 0 failed' "$w/probe.$m.log"; done
for fn in 'LazyTrap(false)' 'EagerTrap(true)'; do
  printf 'package branches\nimport "testing"\nfunc TestTrap(t *testing.T){ _ = %s }\n' "$fn" > "$p/probe_test.go"
  if (cd "$p"; go test -p 1 -count=1 -run TestTrap .) > "$w/$fn.go.log" 2>&1;then echo "Go did not trap";exit 1;fi
  grep -F 'index out of range' "$w/$fn.go.log"
  "$c" translate --source "$p" --package . --tests unit-examples --postprocess none --out "$w/$fn-crate"
  if env -i HOME="$w/empty-home" CARGO_HOME="$w/empty-home/cargo" PATH="$w/tools" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings "$w/tools/cargo" test -q --offline --manifest-path "$w/$fn-crate/Cargo.toml" > "$w/$fn.rs.log" 2>&1; then echo "Rust did not trap";exit 1;fi
  grep -F 'slice index out of range' "$w/$fn.rs.log"; grep -F '1 failed' "$w/$fn.rs.log"
done
