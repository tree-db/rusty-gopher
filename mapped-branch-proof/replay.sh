#!/usr/bin/env bash
set -eu -o pipefail
c=$(realpath "$1"); new=$2; mkdir "$new"; w=$(realpath "$new"); d=$(cd "$(dirname "$0")";pwd)
u=$d/upstream
for p in 'ternary.go 9339264cb1a3ad87a7b58ec99652ef5b0abc011f' 'ternary_test.go 863d6f5c04a930cc6c9db0c65de20a4414efe089' 'LICENSE 8a32ae2b5314a919ad565ec29445a1010222571e' 'go.mod 0a44c410712f5182564d5785cdb0a8d933002a3b'; do read -r f h <<<"$p"; test "$(git hash-object "$u/$f")" = "$h"; done
test "$(go env GOVERSION)" = go1.26.3; rustc --version | grep -q '^rustc 1.93.1 '
(cd "$u" && go test -count=1 -v -buildvcs=false .) > "$w/go-tests"
test "$(grep -c '^    --- PASS:' "$w/go-tests")" = 48
"$c" translate --source "$u" --package . --tests omit --postprocess none --out "$w/port"
"$c" translate --source "$u" --package . --tests omit --postprocess none --out "$w/repeat"
diff -ru "$w/port" "$w/repeat"
if "$c" translate --source "$u" --package . --tests unit-examples --postprocess none --out "$w/original-suite" > "$w/suite.log" 2>&1; then echo 'original suite now translates; run it before updating scope'; exit 1; fi
grep -q '"code":"unsupported"' "$w/suite.log"; test ! -e "$w/original-suite"
mkdir -p "$w/go" "$w/rust/src" "$w/tools" "$w/home"
printf 'module sample.test/oracle\ngo 1.26\nrequire github.com/julien040/go-ternary v0.0.0\nreplace github.com/julien040/go-ternary => %s\n' "$u" > "$w/go/go.mod"
cp "$d/oracle/go.in" "$w/go/main.go"; (cd "$w/go"; go run -buildvcs=false .) > "$w/go.out"; test "$(wc -l < "$w/go.out")" = 4096
printf '[package]\nname="witness"\nversion="0.1.0"\nedition="2021"\n[dependencies]\nkg={package="go2rust-output",path="../port"}\n' > "$w/rust/Cargo.toml"
cp "$d/oracle/rust.in" "$w/rust/src/main.rs"
for a in cargo rustc rustdoc;do ln -s "$(rustc --print sysroot)/bin/$a" "$w/tools/$a";done
for a in cc ld gcc as ar;do ln -s "$(command -v "$a")" "$w/tools/$a";done
cargo_clean() { env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target" CARGO_INCREMENTAL=0 "$w/tools/cargo" "$@"; }
for m in debug release;do flags=(); [[ $m = debug ]] || flags=(--release); cargo_clean run --manifest-path "$w/rust/Cargo.toml" --offline --quiet "${flags[@]}" > "$w/$m.out"; cmp "$w/go.out" "$w/$m.out"; done
echo "Pinned upstream: c5574f0ca910c0c7e48c766bd8bafd1c416c6c80; all 48 original subtests in Go only; all 3 exported production APIs; 4096 native Go vs Go-free Rust records per build."
cat "$w/suite.log"
source "$d/callers.sh"
