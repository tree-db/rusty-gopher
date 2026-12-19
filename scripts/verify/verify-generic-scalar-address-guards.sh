#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.."; pwd)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
c=${1:-"$w/compiler"}
if [[ -z ${1:-} ]]; then (cd "$d"; go build -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")

# A dangling symlink is occupied even when ordinary -e reports false.
ln -s nowhere "$w/dangling"
rc=0
GENERIC_SCALAR_ADDRESS_OUTPUT="$w/dangling" bash "$d/scripts/verify/verify-generic-scalar-address.sh" "$c" > "$w/dangling.log" 2>&1 || rc=$?
[[ $rc == 1 && -L "$w/dangling" && "$(readlink "$w/dangling")" = nowhere ]]
grep -F 'archive destination already exists:' "$w/dangling.log"

# Win a race after the precheck with an empty directory. A regular mv -T
# would quietly replace it; inode equality detects that even if empty.
mkdir "$w/bin"
cat > "$w/bin/mv" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
target="${@: -1}"
if [[ "$target" = "$RACE_TARGET" ]]; then
 mkdir -- "$target"
 stat -c '%i' -- "$target" > "$RACE_RECORD"
fi
exec "$REAL_MV" "$@"
SH
chmod +x "$w/bin/mv"
rc=0
real_mv=$(command -v mv)
PATH="$w/bin:$PATH" REAL_MV="$real_mv" RACE_TARGET="$w/race" RACE_RECORD="$w/raced-inode" \
  GENERIC_SCALAR_ADDRESS_OUTPUT="$w/race" bash "$d/scripts/verify/verify-generic-scalar-address.sh" "$c" > "$w/race.log" 2>&1 || rc=$?
[[ $rc == 1 && -d "$w/race" ]]
[[ "$(stat -c '%i' -- "$w/race")" = "$(cat "$w/raced-inode")" ]]
[[ -z "$(find "$w/race" -mindepth 1 -print -quit)" ]]
[[ -z "$(find "$w" -maxdepth 1 -name '.scalar-address.*' -print -quit)" ]]
grep -F 'archive destination appeared while publishing:' "$w/race.log"

# A worker or wrapper crash carrying copied refusal text is not a
# successful negative check, even if it leaves no output.
cat > "$w/false-refusal" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
for arg in "$@"; do
 if [[ "$arg" = ./aggregate ]]; then
  echo '{"code":"unsupported","detail":"generic fresh address constructor requires one exact builtin scalar"}' >&2
  exit 73
 fi
done
exec "$REAL_COMPILER" "$@"
SH
chmod +x "$w/false-refusal"
rc=0
REAL_COMPILER="$c" bash "$d/scripts/verify/verify-generic-scalar-address.sh" "$w/false-refusal" > "$w/false-refusal.log" 2>&1 || rc=$?
[[ $rc == 1 ]]
grep -F 'expected atomic translator refusal (exit 2) for aggregate, got 73' "$w/false-refusal.log"

echo 'PASS: dangling destination preserved, racing destination inode preserved and stage removed, non-2 refusal rejected'
