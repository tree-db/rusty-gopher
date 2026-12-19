#!/usr/bin/env bash
set -euo pipefail
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
source "$root/scripts/verify/replay-output.sh"
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w/source/src" "$w/shim" "$w/out"
printf 'rust source\n' > "$w/source/src/lib.rs"
printf 'driver\n' > "$w/run.rs"
printf 'input\n' > "$w/input"
printf 'expected\n' > "$w/go.out"
mkdir "$w/out/.rusty-replay.sentinel"
printf 'do not remove unrelated directories\n' > "$w/out/.rusty-replay.sentinel/marker"
export REAL_CP; REAL_CP=$(command -v cp)
export REAL_MV; REAL_MV=$(command -v mv)
cat > "$w/shim/cp" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
if [[ ${REPLAY_COPY_FAIL:-} == yes && $1 == -a ]]; then
    mkdir -- "$4"
    printf 'partial payload\n' > "$4/partial"
    echo 'injected copy failure' >&2
    exit 73
fi
exec "$REAL_CP" "$@"
STUB
cat > "$w/shim/mv" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
case ${REPLAY_MOVE_FAIL:-} in
    error) echo 'injected move failure' >&2; exit 73 ;;
    race)
        mkdir -- "$4"
        printf 'concurrent owner\n' > "$4/marker"
        ;;
    link-race) ln -s -- "$REPLAY_LINK_TARGET" "$4" ;;
esac
exec "$REAL_MV" "$@"
STUB
chmod +x "$w/shim/"{cp,mv}
export PATH="$w/shim:$PATH"
publish() { publish_rust_replay "$w/out/$1" "$w/source" "$w/run.rs" "$w/input" "$w/go.out"; }
no_stage() {
    if [[ -n $(find "$w/out" -maxdepth 1 -type d -name '.rusty-replay.*' ! -name '.rusty-replay.sentinel' -print -quit) ]]; then
        echo 'publication leaked a temporary directory' >&2
        exit 1
    fi
    grep -Fxq 'do not remove unrelated directories' "$w/out/.rusty-replay.sentinel/marker"
}
refuse() { if publish "$1" >"$w/$1.log" 2>&1; then echo "unexpectedly published $1" >&2; exit 1; fi; no_stage; }
publish success
cmp "$w/source/src/lib.rs" "$w/out/success/generated-rust/src/lib.rs"
cmp "$w/run.rs" "$w/out/success/generated-rust/src/bin/run.rs"
cmp "$w/input" "$w/out/success/input"
cmp "$w/go.out" "$w/out/success/go.out"
no_stage
printf 'existing\n' > "$w/out/occupied"
refuse occupied; grep -Fxq existing "$w/out/occupied"
ln -s "$w/missing" "$w/out/dangling"
refuse dangling; [[ -L $w/out/dangling && ! -e $w/out/dangling && ! -e $w/missing ]]
REPLAY_COPY_FAIL=yes refuse copy-failure; [[ ! -e $w/out/copy-failure && ! -L $w/out/copy-failure ]]
grep -Fxq 'injected copy failure' "$w/copy-failure.log"
REPLAY_MOVE_FAIL=error refuse move-failure; [[ ! -e $w/out/move-failure && ! -L $w/out/move-failure ]]
grep -Fxq 'injected move failure' "$w/move-failure.log"
REPLAY_MOVE_FAIL=race refuse race
[[ $(find "$w/out/race" -mindepth 1 -maxdepth 1 -printf '%f\n') == marker ]]
grep -Fxq 'concurrent owner' "$w/out/race/marker"
REPLAY_MOVE_FAIL=link-race REPLAY_LINK_TARGET="$w/missing" refuse link-race
[[ -L $w/out/link-race && $(readlink -- "$w/out/link-race") == "$w/missing" && ! -e $w/missing ]]
echo 'PASS: complete export, existing/dangling destination preservation, copy/move cleanup, and concurrent destination no-clobber'
