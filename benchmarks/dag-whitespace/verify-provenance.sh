#!/usr/bin/env bash
# Exercise the clean-checkout gate without building or starting any timings.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
baseline=$(cd "${1:?pass the exact baseline checkout used by replay.sh}" && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
r="$w/candidate"
mkdir -p "$r/benchmarks/dag-whitespace" "$w/bin"
cp "$here/replay.sh" "$r/benchmarks/dag-whitespace/"
script="$r/benchmarks/dag-whitespace/replay.sh"
printf 'package main\nfunc main() {}\n' >"$r/main.go"
git -C "$r" init -q
git -C "$r" add .
git -C "$r" -c user.name=Control -c user.email=control@example.invalid commit -qm fixture
export REPLAY_PROBE="$w/go-called"
cat >"$w/bin/go" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$REPLAY_PROBE"
printf 'not a benchmark toolchain\n'
exit 44
STUB
chmod +x "$w/bin/go"
export PATH="$w/bin:$PATH"

refuse() {
    if bash "$script" "$baseline" "$1" >"$w/error" 2>&1; then exit 1; fi
    grep -Fxq 'candidate compiler checkout must be clean before benchmarking' "$w/error"
    test ! -e "$REPLAY_PROBE"
}

printf '// dirty tracked source\n' >>"$r/main.go"
refuse "$w/new-tracked"
test ! -e "$w/new-tracked"
git -C "$r" restore main.go

printf 'package main\nvar extra = 1\n' >"$r/extra.go"
refuse "$w/new-untracked"
test ! -e "$w/new-untracked"

# Ignore the otherwise compilable source locally, and prove the dirty
# candidate path still refuses without changing pre-existing output.
printf '/extra.go\n' >>"$r/.git/info/exclude"
test -z "$(git -C "$r" status --porcelain=v1 --untracked-files=all)"
mkdir "$w/existing"
printf 'keep exact output\n' >"$w/sentinel"
cp "$w/sentinel" "$w/existing/paired.tsv"
refuse "$w/existing"
cmp "$w/sentinel" "$w/existing/paired.tsv"
test "$(ls -A "$w/existing")" = paired.tsv
rm "$r/extra.go"

# A clean candidate still follows the original empty-receipt rule and
# reaches toolchain validation for a fresh destination, not any build.
if bash "$script" "$baseline" "$w/existing" >"$w/error" 2>&1; then exit 1; fi
test ! -e "$REPLAY_PROBE"
cmp "$w/sentinel" "$w/existing/paired.tsv"
if bash "$script" "$baseline" "$w/clean" >"$w/error" 2>&1; then exit 1; fi
grep -Fxq 'env GOVERSION GOOS GOARCH' "$REPLAY_PROBE"
test -d "$w/clean"
test -z "$(ls -A "$w/clean")"
# The pinned baseline is built too. Its local ignores are not a safe
# substitute for checking which Go sources the compiler can see.
git clone -q --shared --no-checkout "$baseline" "$w/baseline-copy"
git -C "$w/baseline-copy" checkout -q --detach "$(git -C "$baseline" rev-parse HEAD)"
printf 'package main\nvar extra = 1\n' >"$w/baseline-copy/extra.go"
printf '/extra.go\n' >>"$w/baseline-copy/.git/info/exclude"
test -z "$(git -C "$w/baseline-copy" status --porcelain=v1 --untracked-files=all)"
rm "$REPLAY_PROBE"
if bash "$script" "$w/baseline-copy" "$w/dirty-baseline" >"$w/error" 2>&1; then exit 1; fi
grep -Fxq 'baseline compiler checkout must be clean before benchmarking' "$w/error"
test ! -e "$w/dirty-baseline"
test ! -e "$REPLAY_PROBE"
if bash "$script" "$w/baseline-copy" "$w/existing" >"$w/error" 2>&1; then exit 1; fi
grep -Fxq 'baseline compiler checkout must be clean before benchmarking' "$w/error"
cmp "$w/sentinel" "$w/existing/paired.tsv"
test "$(ls -A "$w/existing")" = paired.tsv
test ! -e "$REPLAY_PROBE"
echo 'PASS: dirty candidate and ignored baseline Go sources refused before writes; clean and existing-receipt controls preserved'
