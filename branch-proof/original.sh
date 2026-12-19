#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/.."; pwd -P); cd "$d"
p="$d/upstream/go-ifelse-4df63f1"; w=$1; c=$2; mkdir -p "$w"
for entry in 'ifelse.go da8d6f0b70ec1cec4e9e77d93243ce1dfbbd8066' 'ifelse_test.go 3c494e8e5ef7e634ef52b99dd008a2a83b9d6f91' 'go.mod da59b4488cf4b00e349bbfae8db64839579cee86' 'LICENSE 5b657d75170ffd904f4ac5420ef277029b370544'; do read -r fn sha <<< "$entry"; test "$(git hash-object "$p/$fn")" = "$sha"; done
[[ $(find "$p" -name '*.go' -type f -printf '%f\n'| LC_ALL=C sort|paste -sd ' ') == 'ifelse.go ifelse_test.go' ]]
(cd "$p"; go test -p 1 -buildvcs=false -v -count=1 .) > "$w/original.go.log"; grep -F -- '--- PASS: TestIf ' "$w/original.go.log"; grep -F -- '--- PASS: TestLazyIf ' "$w/original.go.log"
for m in omit unit-examples; do "$c" translate --source "$p" --package . --tests "$m" --postprocess none --out "$w/$m"; done
"$c" translate --source "$p" --package . --tests unit-examples --postprocess none --out "$w/repeat"; diff -ru "$w/unit-examples" "$w/repeat"
python3 - "$w/unit-examples/go2rust-manifest.json" "$p" <<'PY'
import hashlib,json,sys,pathlib
m,p=map(pathlib.Path,sys.argv[1:])
rows=json.loads(m.read_text())['files'];assert len(rows)==2 and {r['go'] for r in rows}=={'ifelse.go','ifelse_test.go'},rows
for r in rows:
 assert r['sha256']==hashlib.sha256((p/r['go']).read_bytes()).hexdigest() and (m.parent/r['rust']).is_file()
sel=json.loads((m.parent/'go2rust-test-selection.json').read_text())['roots']
assert sorted((r['name'],r['kind'],r['selected'])for r in sel)==[('TestIf','unit',True),('TestLazyIf','unit',True)]
PY
rbin=$(rustc --print sysroot)/bin
mkdir -p "$w/tools" "$w/empty-home"; for n in cargo rustc rustdoc; do ln -s "$rbin/$n" "$w/tools/$n"; done
for n in cc gcc ar as ld;do ln -s "$(command -v "$n")" "$w/tools/$n";done
[[ ! -x "$w/tools/go" ]]
for build in debug release;do flag=();[[ $build != release ]]||flag=(--release)
  env -i HOME="$w/empty-home" CARGO_HOME="$w/empty-home/cargo" PATH="$w/tools" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings      "$w/tools/cargo" test -q --offline --manifest-path "$w/unit-examples/Cargo.toml" "${flag[@]}" > "$w/original.$build.log"
  grep -F '2 passed; 0 failed' "$w/original.$build.log"
done
