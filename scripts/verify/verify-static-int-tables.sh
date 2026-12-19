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
printf 'module example.org/static-int-table-replay\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/static-int-tables/api.go.in" "$w/go/probe/api.go"
cp "$d/oracle/static-int-tables/native.go.in" "$w/go/main.go"
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go run "${flags[@]}" .) >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 1177
grep -Fxq 'M 0 0 true 0 0 0' "$w/go.out"
grep -Fxq 'M -1 -1 false 0 0 0' "$w/go.out"
grep -Fxq 'M 7 -9 true 34 0 -11' "$w/go.out"
grep -Fxq 'X true 34 0 -11 1' "$w/go.out"
g=${STATIC_INT_TABLE_COMPILER:-"$w/gopher"}
if [[ -z ${STATIC_INT_TABLE_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$g" .)
fi
translate() {
 "$g" translate --source "$w/go" --package ./probe --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$1"
}
translate rust
translate repeat
diff -rq "$w/rust" "$w/repeat"
grep -Fq 'pub(crate) static g_rows' "$w/rust/src/ported/probe/api.rs"
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/static-int-tables/probe.rs" >"$w/rust/src/bin/xyz.rs"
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
 native run --offline --locked --quiet --bin xyz "${opt[@]}" >"$w/rust-$profile"
 cmp "$w/go.out" "$w/rust-$profile"
done
sed -i 's/_ => (\[0i64; 3\], false)/_ => ([0i64; 3], true)/' "$w/rust/src/ported/probe/api.rs"
native run --offline --locked --quiet --bin xyz >"$w/mutant.out"
test "$(wc -l <"$w/mutant.out")" -eq 1177
grep -Fxq 'M -1 -1 true 0 0 0' "$w/mutant.out"
if cmp -s "$w/mutant.out" "$w/go.out"; then exit 1; fi
cp "$w/go/probe/api.go" "$w/good"
for bad in \
 'func Bad(){rows[0][0]=17}' \
 'func Bad(){transitions[[2]int{8,9}]=[3]int{}}' \
 'func Bad() [][3]int{return rows}' \
 'func Bad() int{ n:=0; for k,v:=range transitions{n+=k[0]+v[0]}; return n }' \
 'var Exported = [][3]int{{0,1,2}}' \
 'func makeRow() [3]int{return [3]int{2}}; var bad = [][3]int{makeRow()}'; do
 cat "$w/good" >"$w/go/probe/api.go"
 printf '\n%s\n' "$bad" >>"$w/go/probe/api.go"
 (cd "$w/go"; go test "${flags[@]}" ./probe) >/dev/null
 if translate should-refuse >"$w/rej" 2>&1; then
   echo "unproved static table shape entered Rust: $bad" >&2
   exit 1
 fi
 test ! -e "$w/should-refuse"
done
echo 'PASS: 1,177 Go/Rust rows per native profile, exact private table dispatch and rune count, duplicate/zero/bounds/copy, mutant and six valid-Go refusals'
