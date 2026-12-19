#!/usr/bin/env bash
# ./verify-readable-scalar-condition.sh BEFORE AFTER NEW_OUTPUT
set -euo pipefail
base=$(realpath -e "$1"); after=$(realpath -e "$2")
mkdir "$3"; out=$(realpath -e "$3")
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{tools,home,tmp,prime,probe}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
unset GOCOMPILEDEBUG GODEBUG
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == '1.93.1' ]]
# Resolve rustup proxies before native() clears the toolchain environment.
rust_bin=$(rustc --print sysroot)/bin
for t in rustc rustdoc cargo; do ln -s "$rust_bin/$t" "$w/tools/$t"; done
for t in cc gcc ld as ar; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
! PATH="$w/tools" command -v go
translate() {
 local compiler=$1 input=$2 form=$3 dest=$4
 "$compiler" translate --source "$w/$input" --package . --tests omit --rust-layout "$form" --postprocess none --out "$dest"
}
native() {
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" TMPDIR="$w/tmp" CARGO_TARGET_DIR="$w/target-${case_name:?}" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$@"
}
cp "$d/oracle/readable-rust-layout/primes.go.in" "$w/prime/main.go"
cp "$d/oracle/readable-scalar-condition/main.go.in" "$w/probe/main.go"
for c in prime probe; do
 printf 'module example.invalid/condition-%s\n\ngo 1.26.3\n' "$c" >"$w/$c/go.mod"
 (cd "$w/$c"; go build -buildvcs=false -o "$w/go-$c" .)
 timeout 10s "$w/go-$c" >"$out/$c.go"
 if [[ $c == prime ]]; then
  # The original example's raw import is intentionally readable-only.
  for label in base after; do
   rc=0; translate "${!label}" "$c" legacy "$w/legacy-$label" >"$out/raw-prime-legacy-$label.log" 2>&1 || rc=$?
   [[ $rc == 2 && ! -e "$w/legacy-$label" ]]
  done
  cmp "$out/raw-prime-legacy-base.log" "$out/raw-prime-legacy-after.log"
 else
  translate "$base" "$c" legacy "$w/$c-before"
  translate "$after" "$c" legacy "$w/$c-after"
  diff -rq "$w/$c-before" "$w/$c-after"
 fi
 translate "$base" "$c" readable "$out/$c-before"
 translate "$after" "$c" readable "$out/$c-after"
 translate "$after" "$c" readable "$w/$c-repeat"
 diff -rq "$out/$c-after" "$w/$c-repeat"
 # Keep compiler symbol maps, file mappings and supporting files exact.
 for p in $(cd "$out/$c-before"; find . -type f | LC_ALL=C sort); do
  [[ $p == ./src/ported/main.rs ]] || cmp "$out/$c-before/$p" "$out/$c-after/$p"
 done
 for mode in debug release; do
  flags=(); [[ $mode == debug ]] || flags+=(--release)
  case_name=$c native "$w/tools/cargo" build --quiet --offline --locked --manifest-path "$out/$c-after/Cargo.toml" "${flags[@]}"
  timeout 10s env -i PATH="$w/tools" "$w/target-$c/$mode/go2rust-output" >"$out/$c.$mode"
  cmp "$out/$c.go" "$out/$c.$mode"
 done
done
# The stdout comparison above covers seven real short-circuit cases.
# Also record the expected order independently: some rows skip one or two
# predicates after a true value, others must reach the third.
grep '^chain ' "$out/probe.go" >"$w/go-chain-order"
cat >"$w/expected-chain-order" <<'ORDER'
chain first
chain second
chain hit
chain first
chain hit
chain first
chain hit
chain first
chain hit
chain first
chain second
chain third
chain hit
chain first
chain second
chain hit
chain first
chain hit
ORDER
cmp "$w/expected-chain-order" "$w/go-chain-order"
p="$out/prime-after/src/ported/main.rs"
grep -Fq 'if (n < (2i64)) {' "$out/prime-before/src/ported/main.rs"
grep -Fq 'if ((n).wrapping_rem(divisor) == (0i64)) {' "$out/prime-before/src/ported/main.rs"
grep -Fx 'if n < 2 {' "$p"
grep -Fx 'if n.wrapping_rem(divisor) == 0 {' "$p"
p="$out/probe-after/src/ported/main.rs"
for line in \
 'if 0 == n.wrapping_rem(divisor) {' \
 'if (left || middle) && right {' \
 'if left || middle && right {' \
 'if !(n < 2 || middle) {' \
 'if (n < 2) == (divisor >= 3) {' \
 'if n.wrapping_neg().wrapping_rem(divisor) == 0i64 {' \
 'if (!n).wrapping_rem(divisor) == 0i64 {' \
 'if (-1i64).wrapping_rem(divisor) == n {' \
 'if (small as i64).wrapping_rem(divisor) == 0i64 {' \
 'if (small as i64) < n {' \
 'if (small as u8) < 240u8 {' \
 'if n.wrapping_add(1) < n {'; do
 if ! grep -Fx -- "$line" "$p"; then
  printf 'Missing exact output: %s\n' "$line" >&2; grep '^if ' "$p" >&2; exit 1
 fi
done
# A test-only mutant removes a necessary boolean group. It still builds,
# but must fail the independent Go comparison. Never mutate canonical output.
cp -a "$out/probe-after" "$w/mutant"
p="$w/mutant/src/ported/main.rs"
sed -i 's/if (left || middle) \&\& right/if left || middle \&\& right/' "$p"
case_name=mutant native "$w/tools/cargo" build --quiet --offline --locked --manifest-path "$w/mutant/Cargo.toml"
timeout 10s env -i PATH="$w/tools" "$w/target-mutant/debug/go2rust-output" >"$out/probe-ungrouped.debug"
! cmp -s "$out/probe.go" "$out/probe-ungrouped.debug"
# A cast must remain grouped as a receiver. Test the actual Rust parser
# with a negative candidate, not just a grep for the positive spelling.
cp "$out/probe-after/src/ported/main.rs" "$p"
sed -i 's/(small as i64).wrapping_rem(divisor)/small as i64.wrapping_rem(divisor)/' "$p"
if case_name=mutant native "$w/tools/cargo" check --quiet --offline --locked --manifest-path "$w/mutant/Cargo.toml" >"$out/cast-ungrouped.log" 2>&1; then
 echo 'Ungrouped cast was not refused' >&2; exit 1
fi
grep -Fq 'cast cannot be followed by a method call' "$out/cast-ungrouped.log"
# The user's exact three-term chain, through separately compiled external tests.
mkdir "$w/external"
for f in primes.go primes_test.go; do
 cp "$d/oracle/readable-scalar-condition/prime-tests/$f.in" "$w/external/$f"
done
printf 'module example.invalid/condition-primes\n\ngo 1.26.3\n' >"$w/external/go.mod"
(cd "$w/external"; go test -buildvcs=false -count=1 -v .) >"$out/external.go.log"
for n in TestBelowTwo TestContextualWidths; do grep -Fq -- "--- PASS: $n " "$out/external.go.log"; done
for c in base after; do
 "${!c}" translate --source "$w/external" --package . --tests unit-examples --postprocess none --out "$w/external-legacy-$c"
 "${!c}" translate --source "$w/external" --package . --tests unit-examples --rust-layout readable --postprocess none --out "$out/external-$c"
done
diff -rq "$w/external-legacy-base" "$w/external-legacy-after"
before_test="$out/external-base/src/ported/primes_test.rs"
after_test="$out/external-after/src/ported/primes_test.rs"
grep -Fq 'if ((crate::primes::is_prime((-7i64)) || crate::primes::is_prime((0i64))) || crate::primes::is_prime((1i64))) {' "$before_test"
# Own argument spelling and precedence, not the chosen import/path spelling.
python3 -I -B - "$after_test" <<'PYTHON'
import re
import sys
from pathlib import Path

s = Path(sys.argv[1]).read_text()
prefix = r"(?:[A-Za-z_][A-Za-z0-9_]*::)*"
chain = r"^\s*if (" + prefix + r"is_prime)\(-7\) \|\| \1\(0\) \|\| \1\(1\) \{$"
m = re.search(chain, s, re.M)
assert m, s
assert re.search(prefix + r"is_min\(-9223372036854775808\)", s), s
assert re.search(prefix + r"is_byte\(\(-7i8\)\)", s), s
print(m.group().strip())
PYTHON
for mode in debug release; do
 flags=(); [[ $mode == debug ]] || flags+=(--release)
 case_name=external native "$w/tools/cargo" test --quiet --offline --locked --manifest-path "$out/external-after/Cargo.toml" "${flags[@]}" >"$out/external.$mode.log"
 grep -Fq '2 passed; 0 failed' "$out/external.$mode.log"
done
(cd "$out"; sha256sum {probe,prime}.{go,debug,release} > PAIRED.sha256)
wc -l "$out"/{probe,prime}.go
echo 'PASS: cleaner conditions for the prime example; Go/debug/release match; nested grouping mutant detected; legacy byte identity'
