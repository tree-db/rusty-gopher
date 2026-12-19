#!/usr/bin/env bash
# Explicitly require both already-built compiler binaries; never build a compiler here.
set -euo pipefail
[[ $# == 2 || $# == 3 ]] || { echo "usage: $0 <before compiler> <after compiler> [new receipt directory]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
o="$d/oracle/rune-header-move"
before=$(realpath -e -- "$1")
after=$(realpath -e -- "$2")
[[ -x $before && -x $after && $before != "$after" ]]
if [[ $# == 3 ]]; then
    mkdir -- "$3"; w=$(cd -- "$3" && pwd -P)
else
    w=$(mktemp -d); w=$(cd -- "$w" && pwd -P)
    trap 'rm -rf -- "$w"' EXIT
fi
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1   CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=1
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == '1.93.1' ]]
goroot=$(go env GOROOT)
heap=go1.26.3-linux-amd64-v1-heap
anchor="$d/upstream/anchor-name-v100"
colsimd="$d/upstream/treedb-colsimd-22da8809"
(cd -- "$colsimd"; sha256sum -c "$d/oracle/treedb-colsimd/sources.sha256")
(cd -- "$anchor"; sha256sum -c SHA256SUMS)
mkdir "$w/col-source"
cp -a "$colsimd/internal" "$w/col-source/"
printf 'module treedb.dev\n\ngo 1.26.0\n' >"$w/col-source/go.mod"
cp -a "$o/source" "$w/client"
sha256sum "$before" "$after" >"$w/compilers.sha256"
[[ $(awk '{print $1}' "$w/compilers.sha256"|sort -u|wc -l) == 2 ]] ||
  { echo "expected distinct compiler executables, not a projection" >&2; exit 4; }
for version in before after; do
    c=${!version}
    "$c" translate --source "$goroot/src" --stock-stdlib --package ./unicode/utf16 --tests omit \
      --append-profile "$heap" --postprocess none --out "$w/utf16-$version"
    "$c" translate --source "$anchor" --package . --tests unit-examples \
      --append-profile "$heap" --postprocess none --out "$w/anchor-$version"
    GOFLAGS=-tags=purego "$c" translate --source "$w/col-source" --package ./internal/colsimd --tests omit \
      --append-profile "$heap-purego" --postprocess none --out "$w/colsimd-$version"
    "$c" translate --source "$goroot/src" --stock-stdlib --package ./encoding/hex --tests omit \
      --append-profile "$heap" --postprocess none --out "$w/bare-$version"
    "$c" translate --source "$w/client" --package . --tests omit \
      --append-profile "$heap" --postprocess none --out "$w/fixture-$version"
done
args=()
for lane in utf16 anchor colsimd bare fixture; do
    for version in before after; do args+=("--$lane-$version" "$w/$lane-$version"); done
done
python3 -I "$o/shape.py" "${args[@]}"
# Reject any unrelated refresh on the three unchanged tracked crates.
for entry in anchor:anchor-name colsimd:treedb-colsimd-purego bare:go-stock-hex; do
    lane=${entry%:*}; crate=${entry#*:}
    diff -rq --exclude=target "$d/generated/$crate" "$w/$lane-after"
done
for kind in addressed captured deferred indexed selector; do
    src="$w/guard-$kind"; mkdir "$src"
    cp "$o/guards/$kind.go" "$src/guard.go"
    printf 'module example.invalid/runeguard\n\ngo 1.26.3\n' >"$src/go.mod"
    (cd -- "$src"; go test -p 1 -count=1 .) >"$w/$kind-go.log" 2>&1
    for version in before after; do
        status=0
        "${!version}" translate --source "$src" --package . --tests omit --append-profile "$heap" \
          --postprocess none --out "$w/$kind-$version" >"$w/$kind-$version.log" 2>&1 || status=$?
        printf '%d\n' "$status" >"$w/$kind-$version.status"
    done
    cmp "$w/$kind-before.status" "$w/$kind-after.status"
    case "$(cat "$w/$kind-before.status")" in
        0) diff -rq "$w/$kind-before" "$w/$kind-after"; printf '%s: unchanged admitted crate\n' "$kind";;
        2) [[ ! -e "$w/$kind-before" && ! -L "$w/$kind-before" && ! -e "$w/$kind-after" && ! -L "$w/$kind-after" ]]
           cmp "$w/$kind-before.log" "$w/$kind-after.log"; printf '%s: unchanged atomic refusal\n' "$kind";;
        *) cat "$w/$kind-before.log" >&2; exit 3;;
    esac
done
mkdir -p "$w/client/cmd/probe"
cp "$o/go.in" "$w/client/cmd/probe/main.go"
(cd -- "$w/client"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./cmd/probe) >"$w/go.out"
[[ $(wc -l <"$w/go.out") == 141 ]]
printf '%s  %s\n' 4a16f90c0d5aaff2879cc452269ae9e88a7f6cc2cb882f36858905f11473164f "$w/go.out" | sha256sum -c
for version in before after; do
    r="$w/fixture-$version"
    mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$r/src/lib.rs")
    [[ $mod =~ ^p_[a-f0-9]+$ ]]
    mkdir "$r/src/bin"
    sed "s/MODULE/$mod/g" "$o/rust.in" >"$r/src/bin/check.rs"
    for profile in debug release; do
        flags=(); [[ $profile == debug ]] || flags=(--release)
        (cd -- "$r"; cargo build -q --offline --locked "${flags[@]}" --bin check) >"$w/$version-$profile.log" 2>&1 ||
          { cat "$w/$version-$profile.log" >&2; exit 1; }
        env -i PATH=/usr/bin:/bin "$r/target/$profile/check" >"$w/$version-$profile.out"
        cmp "$w/go.out" "$w/$version-$profile.out"
    done
done
printf 'PASS: exact stock and synthetic move sites; all unrelated crates and guards unchanged; 141 Go/Rust differential rows/profile\n'
