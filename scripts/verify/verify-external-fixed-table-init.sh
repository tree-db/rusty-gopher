#!/usr/bin/env bash
# Usage: verify-external-fixed-table-init.sh /path/to/go2rust [baseline-go2rust]
set -euo pipefail
[[ $# -ge 1 && $# -le 2 ]]
d=$(cd "$(dirname "$0")/../.." && pwd -P)
c=$(realpath -e -- "$1")
before=
if [[ $# == 2 ]]; then before=$(realpath -e -- "$2"); fi
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{go-home,tools,native-home,tmp,results}
export HOME="$w/go-home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/go-home/config"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
source_dir="$d/fixtures/external-table-init"
translate() {
 local command=$1 out=$2 source=$3
 "$command" translate --source "$source" --package ./sample --tests unit-examples --out "$out" --postprocess none
}
refuse() {
 local command=$1 mode=$2 source=$3 detail=$4 rc=0
 translate "$command" "$w/$mode" "$source" >"$w/results/$mode.out" 2>"$w/results/$mode.err" || rc=$?
 if [[ "$rc" != 2 || -e "$w/$mode" || -L "$w/$mode" || -s "$w/results/$mode.out" ]] || ! grep -Fq -- "$detail" "$w/results/$mode.err"; then
  cat "$w/results/$mode.err" >&2
  echo "Expected atomic refusal ($mode), got $rc" >&2
  return 1
 fi
 printf '%s: ' "$mode"
 cat "$w/results/$mode.err"
}
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly available on the native Rust PATH' >&2
 exit 1
fi
native() {
 (cd -- "$w/seeded-rust"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}

# The independent external package uses an anonymous record alias,
# narrower signed/unsigned computations, a different table length and both
# same-file and cross-file checked field reads. Test every field of every row.
mkdir -p "$w/seeded/sample"
cp "$source_dir/go.mod" "$w/seeded/"
cp "$source_dir/sample/sample.go" "$w/seeded/sample/"
cat >"$w/seeded/sample/seeded_test.go" <<'GO'
package sample_test

type measurement = struct {
 doubled uint16
 odd uint8
 signed int8
}

var calculated [17]measurement

func init() {
 calculated[0] = measurement{odd: 1, signed: -1, doubled: 37}
 for row := 1; row < len(calculated); row++ {
  source := uint8(row)
  width := uint16(0)
  for source != 0 {
   source >>= 1
   width += 2
  }
  calculated[row].doubled = width
  low := uint8(row)
  low <<= 7
  low >>= 7
  calculated[row].odd = low
  signed := int8(row)
  signed <<= 7
  signed >>= 200
  calculated[row].signed = signed
 }
}

func widthAt(row int) uint16 { return calculated[row].doubled }
GO
cat >"$w/seeded/sample/checked_test.go" <<'GO'
package sample_test

import "testing"

func TestSeededTable(t *testing.T) {
 for row := range len(calculated) {
  width := uint16(0)
  odd := uint8(row % 2)
  signed := -int8(odd)
  if row == 0 {
   width = 37
   odd = 1
   signed = -1
  } else {
   for bound := 1; bound <= row; bound *= 2 { width += 2 }
  }
  if widthAt(row) != width || calculated[row].odd != odd || calculated[row].signed != signed {
   t.Fatal("seeded table field mismatch")
  }
 }
}
GO
if [[ -n $before ]]; then
 refuse "$before" seeded-before "$w/seeded" 'external test init is not lowered: want one bounded integer range'
fi
(cd "$w/seeded"; go test -p 1 -buildvcs=false -count=1 -v ./sample) >"$w/results/seeded-go"
grep -Fq -- '--- PASS: TestSeededTable ' "$w/results/seeded-go"
translate "$c" "$w/seeded-rust" "$w/seeded"
translate "$c" "$w/seeded-repeat" "$w/seeded"
diff -rq "$w/seeded-rust" "$w/seeded-repeat"
python3 -E - "$w" <<'PY'
import hashlib,json,pathlib,sys
w=pathlib.Path(sys.argv[1]); src=w/'seeded'; out=w/'seeded-rust'
manifest=json.loads((out/'go2rust-manifest.json').read_text())
assert {f['go'] for f in manifest['files']}=={'sample/sample.go','sample/seeded_test.go','sample/checked_test.go'}
for row in manifest['files']:
    assert row['sha256']==hashlib.sha256((src/row['go']).read_bytes()).hexdigest(),row
    assert row['rust']=='src/ported/'+row['go'].removesuffix('.go')+'.rs',row
assert not list(out.rglob('*.go'))
roots=json.loads((out/'go2rust-test-selection.json').read_text())['roots']
assert [r['name'] for r in roots if r['selected']]==['TestSeededTable'],roots
decl=(out/'src/ported/sample/seeded_test.rs').read_text()
assert 'Original Go init lowered as a certified immutable fixture' in decl
assert 'static _g_external_fixed_' in decl and 'fn g_init(' not in decl
PY
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args=(--release)
 native test --offline --locked "${args[@]}" >"$w/results/seeded-$mode" 2>&1 || { cat "$w/results/seeded-$mode" >&2; exit 1; }
 grep -Fq 'test result: ok. 1 passed; 0 failed; 0 ignored' "$w/results/seeded-$mode"
 grep -F '::g_TestSeededTable ... ok' "$w/results/seeded-$mode"
done

for mode in pre-init-current pre-init-helper writes address array-escape wrong-row shadow divergent constant-divergent effect budget; do
 probe="$w/seeded-$mode-source"
 cp -R "$w/seeded" "$probe"
 file="$probe/sample/seeded_test.go"
 checks="$probe/sample/checked_test.go"
 detail='private fixed table permits only builtin len and indexed scalar field reads after init'
 case "$mode" in
  pre-init-current) printf '\nvar before = calculated[3].odd\n' >>"$file" ;;
  pre-init-helper)
   printf '\nvar before = widthAt(3)\n' >>"$file"
   detail='unproved package initializer call could observe the pre-init fixture'
   ;;
  writes) printf '\nfunc TestWrite(t *testing.T) { (calculated[3].odd)++ }\n' >>"$checks" ;;
  address) printf '\nfunc TestAddress(t *testing.T) { p := &(calculated[3].odd); if *p > 1 { t.Fatal("unexpected value") } }\n' >>"$checks" ;;
  array-escape) printf '\nfunc TestView(t *testing.T) { view := calculated[:]; if view[3].odd > 1 { t.Fatal("unexpected value") } }\n' >>"$checks" ;;
  wrong-row)
   sed -i 's/calculated\[row\].odd = low/calculated[row+17].odd = low/' "$file"
   detail='only initialize fields of the current row'
   ;;
  shadow)
   sed -i 's/source >>= 1/source := source; source >>= 1; _ = source/' "$file"
   detail='only update its own integer locals without shadowing'
   ;;
  divergent)
   sed -i 's/source >>= 1/source >>= 0/' "$file"
   detail='inner loop did not terminate within its bound'
   ;;
  constant-divergent)
   sed -i 's/width := uint16(0)/width := uint16(0); for 0 < 1<<63 { width += 1 }/' "$file"
   detail='inner loop did not terminate within its bound'
   ;;
  effect)
   sed -i 's/width += 2/width += 2; println(source)/' "$file"
   detail='only update its own locals and current row fields'
   ;;
  budget)
   sed -i 's/\[17\]measurement/[4097]measurement/' "$file"
   detail='fixed table row budget exceeded'
   ;;
 esac
 (cd "$probe"; go test -p 1 -c -buildvcs=false -o "$w/seeded-$mode-go-test" ./sample)
 refuse "$c" "seeded-negative-$mode" "$probe" "$detail"
done
echo 'PASS: seeded fixed table with all 51 fields compared by the original unit in Go and Go-free Rust debug/release, 11 Go-valid atomic negatives'
