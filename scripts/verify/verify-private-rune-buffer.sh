#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd -P);c=$(realpath "${1:?exact compiler}");w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
mkdir -p "$w/module/decode";printf 'module example.invalid/decode\ngo 1.26.0\n' >"$w/module/go.mod";s="$d/oracle/private-rune-buffer"
cp "$s/source.go.in" "$w/module/decode/decode.go";cp "$s/go.go.in" "$w/module/main.go"
python3 -IB - >"$w/tape" <<'CASES'
print('')
for i in range(256): print('%02x' % i)
for i in range(65536): print('%04x' % i)
for h in ('00','7f','80','c2a2','dfbf','e0a080','efbfbd','f0908080','f48fbfbf','c0af','e08080','eda080','f08080af','f4908080','f5808080','feff','e282','f09f98'):
 for prefix in ('','6162','0001ff'):
  for suffix in ('','80','7879','f09f9880'): print(prefix+h+suffix)
for good in (b'a'*15,b'a'*16,b'a'*17,'漢'.encode()*6,'😀'.encode()*8):
 for bad in (b'\xff',b'\xf0\x90',b'\xe6\xbc\xff',b'\xc0\xaf'):
  for rest in (b'',b'\x80',b'b'*14,b'c'*15,b'd'*16,b'e'*17,'漢'.encode()*12):
   print((good+bad+rest).hex())
CASES
n=$(wc -l < "$w/tape");test "$n" = 66149
(cd "$w/module";go run -p 1 -buildvcs=false . < "$w/tape") >"$w/go"
"$c" translate --source "$w/module" --package ./decode --tests omit --postprocess none --out "$w/crate"
pkg=$(grep -oE 'pub mod p_[0-9a-f]+' "$w/crate/src/lib.rs"|awk '{print $3}');test -n "$pkg";mkdir "$w/crate/src/bin";sed "s/PKG as d/$pkg as d/" "$s/rust.rs.in" >"$w/crate/src/bin/oracle.rs"
for mode in debug release;do flags=();if [[ $mode == release ]];then flags=(--release);fi;cargo build --quiet --offline --locked --manifest-path "$w/crate/Cargo.toml" --bin oracle "${flags[@]}";env -i PATH=/usr/bin:/bin "$w/crate/target/$mode/oracle" <"$w/tape" >"$w/rust";cmp "$w/go" "$w/rust";done
echo "PASS: $n exact rune vectors and nil/length observations per Rust profile, including every two-byte input and valid, malformed, truncated, and mixed Unicode."
