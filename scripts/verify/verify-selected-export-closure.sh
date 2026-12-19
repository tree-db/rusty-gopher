#!/usr/bin/env bash
# An explicit Go package selection must not request unrelated stdlib test roots.
set -euo pipefail
bin=$(realpath "${1:?pass the Rusty Gopher executable}")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
mkdir -p "$w/go/chosen" "$w/go/helper" "$w/path"
printf 'module example.org/rg/export-closure\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/helper/format.go" <<'GO'
package helper
import "strconv"
func Format(n int64)string{return strconv.FormatInt(n,10)}
GO
cat >"$w/go/chosen/item.go" <<'GO'
package chosen
import "example.org/rg/export-closure/helper"
func Name(n int64)string{return "item"+helper.Format(n)}
GO
cat >"$w/go/chosen/item_test.go" <<'GO'
package chosen
import("strings";"testing")
func TestName(t *testing.T){
 if !strings.Contains(Name(7),"item7"){t.Fatalf("bad name")}
}
GO
(cd "$w/go";go test ./...)
export REAL_GO GO_LIST_TRACE="$w/list.trace"
REAL_GO=$(command -v go)
cat >"$w/path/go" <<'SH'
#!/usr/bin/env bash
if [[ "$1" == list ]];then printf '%s\n' "$*" >>"$GO_LIST_TRACE";fi
exec "$REAL_GO" "$@"
SH
chmod +x "$w/path/go"
for mode in include omit unit;do
 : >"$GO_LIST_TRACE"
 flags=();if [[ "$mode" == unit ]];then flags=(--test-file item_test.go);fi
 PATH="$w/path:$PATH" "$bin" translate --source "$w/go" --package ./chosen \
   --tests "$mode" "${flags[@]}" --out "$w/$mode" --postprocess none
 expected='list -buildvcs=false -deps -export -json'
 if [[ "$mode" != omit ]];then expected+=' -test';fi
 expected+=' ./chosen'
 test "$(cat "$GO_LIST_TRACE")" = "$expected"
done
: >"$GO_LIST_TRACE"
PATH="$w/path:$PATH" "$bin" translate --source "$w/go" --out "$w/whole" --postprocess none
grep -Fxq 'list -buildvcs=false -deps -export -json ./... fmt testing errors bytes unicode/utf8 encoding/json strconv sort strings' "$GO_LIST_TRACE"
python3 - "$w" <<'PY'
import json,sys
from pathlib import Path
root=Path(sys.argv[1])
for mode in ('include','omit','unit','whole'):
    entries=json.loads((root/mode/'go2rust-manifest.json').read_text())['files']
    expected={'chosen/item.go','helper/format.go'}
    if mode!='omit':expected.add('chosen/item_test.go')
    assert {e['go'] for e in entries}==expected,(mode,entries)
PY
cargo test --offline --locked --quiet --lib --manifest-path "$w/include/Cargo.toml" --target-dir "$w/native"
echo 'PASS: selected graph native tests, production/selected test files and exports preserved; whole-module fallback unchanged'
