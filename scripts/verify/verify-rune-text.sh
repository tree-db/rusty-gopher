#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
mkdir -p "$w/go/probe" "$w/tools" "$w/home/tmp"
printf 'module example.org/rune-text-replay\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/rune-text/api.go.in" "$w/go/probe/api.go"
cp "$d/oracle/rune-text/native.go.in" "$w/go/main.go"
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go run "${flags[@]}" .) >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 282
grep -Fxq 'B 255 c3bf' "$w/go.out"
grep -Fxq 'R 55296 efbfbd' "$w/go.out"
grep -Fxq 'A 61cc81 efbfbdcc81 -7' "$w/go.out"
g=${RUNE_TEXT_COMPILER:-"$w/gopher"}
if [[ -z ${RUNE_TEXT_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$g" .)
fi
translate() {
 "$g" translate --source "$w/go" --package ./probe --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$1"
}
translate rust
translate repeat
diff -rq "$w/rust" "$w/repeat"
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/rune-text/probe.rs" >"$w/rust/src/bin/replay.rs"
tool=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$tool/$x" "$w/tools/$x"; done
for x in cc gcc ar as ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 opt=(); [[ "$profile" != release ]] || opt+=(--release)
 native run --offline --locked --quiet --bin replay "${opt[@]}" >"$w/rust-$profile"
 cmp "$w/go.out" "$w/rust-$profile"
done
sed -i "s/unwrap_or('\\\\u{fffd}')/unwrap_or('?')/" "$w/rust/src/go_string.rs"
native run --offline --locked --quiet --bin replay >"$w/mutant.out"
test "$(wc -l <"$w/mutant.out")" -eq 282
grep -Fxq 'R 55296 3f' "$w/mutant.out"
if cmp -s "$w/go.out" "$w/mutant.out"; then exit 1; fi
cp "$w/go/probe/api.go" "$w/good"
for bad in \
 'func Bad(rs []rune) []byte {return []byte(string(rs))}' \
 'func Mut(rs []rune) int {rs[0]=1;return 1}; func Bad(rs []rune)(string,int){return string(rs),Mut(rs)}' \
 'func Bad(r uint64)string{return string(r)}'; do
 cat "$w/good" >"$w/go/probe/api.go"
 printf '\n%s\n' "$bad" >>"$w/go/probe/api.go"
 (cd "$w/go"; go test -vet=off "${flags[@]}" ./probe) >/dev/null
 if translate should-refuse >"$w/rej" 2>&1; then
   echo "unproved rune conversion shape entered Rust: $bad" >&2
   exit 1
 fi
 test ! -e "$w/should-refuse"
done
echo 'PASS: 282 exact character/rune-slice observations per profile including invalids and immutable snapshot; replacement mutant and scope refusals'
