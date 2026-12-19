#!/usr/bin/env bash
set -euo pipefail
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P); old=$(realpath "$1"); new=$(realpath "$2"); w=$(realpath -m "$3"); mkdir "$w"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]; [[ $(rustc --version) == 'rustc 1.93.1 '* ]]
p="$root/oracle/receiver-byte-index-read"
mkdir -p "$w/source/cmd/probe"; printf 'module example.invalid/bytewindow\n\ngo 1.26\n' > "$w/source/go.mod"
cp "$p/cursor.go.in" "$w/source/cursor.go"; cp "$p/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go build -buildvcs=false -o "$w/go-bin" ./cmd/probe)
PATH=/nonexistent "$w/go-bin" > "$w/go.txt"; [[ $(wc -l < "$w/go.txt") == 110593 ]]
for lane in old new; do
 c=$old; [[ $lane != new ]]||c=$new
 "$c" translate --source "$w/source" --package . --tests omit --postprocess none --out "$w/$lane"
 m=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/$lane/src/lib.rs"); [[ -n "$m" ]]; mkdir "$w/$lane/examples"
 sed "s/MODULE/$m/g" "$p/probe.rs.in" > "$w/$lane/examples/probe.rs"
 for mode in debug release; do
  flags=(); [[ $mode != release ]] || flags+=(--release)
  (cd "$w/$lane"; cargo build --offline --locked -q "${flags[@]}" --example probe)
  PATH=/nonexistent "$w/$lane/target/$mode/examples/probe" > "$w/$lane-$mode.txt"
  cmp "$w/go.txt" "$w/$lane-$mode.txt"
 done
done
python3 - "$w" <<'PY'
import re,sys
from pathlib import Path
p=Path(sys.argv[1]); old,new=[(p/x/'src/ported/cursor.rs').read_text() for x in ('old','new')]
plan='g_c.with(|_g_byte_index_row| _g_byte_index_row.g_data.get(usize::try_from(_g_byte_index_row.g_pos).expect("slice bound out of range")))'
assert new.count(plan)==2 and '_g_byte_index_row' not in old
for n in ('Dynamic','Other','Rebound'):
 rexp=rf'(?ms)^pub fn g_{n}\(.*?(?=^impl |\Z)'
 a,b=[re.findall(rexp,s) for s in (old,new)]
 assert len(a)==1 and a==b,n
PY
mkdir "$w/effect"; printf 'module example.invalid/effect\n\ngo 1.26\n' > "$w/effect/go.mod"
cat > "$w/effect/effect.go" <<'GO'
package window
type Cursor struct { data []byte; pos int }
func (c *Cursor) Step() int { c.pos+=1;return c.pos }
func (c *Cursor) Effect() byte { return c.data[c.Step()] }
func (c *Cursor) Store(v byte) { c.data[c.pos]=v }
func (c *Cursor) Compound(i byte) byte { i+=c.data[c.pos]; return i }
GO
(cd "$w/effect"; go test .)
for lane in old new; do
 c=$old; [[ $lane != new ]]||c=$new
 status=0; "$c" translate --source "$w/effect" --package . --tests omit --postprocess none --out "$w/effect-$lane" > "$w/effect-$lane.log" 2>&1 || status=$?
 printf '%s\n' "$status" > "$w/effect-$lane.status"
done
cmp "$w/effect-old.status" "$w/effect-new.status"
if [[ -d "$w/effect-old" ]]; then
 diff -rq "$w/effect-old" "$w/effect-new"
else
 [[ $(cat "$w/effect-new.status") == 2 && ! -e "$w/effect-new" && ! -L "$w/effect-new" ]]
 cmp "$w/effect-old.log" "$w/effect-new.log"
fi
# Execute stores and compound RHS as separate valid packages, so the earlier
# effectful-call refusal cannot mask their baseline behavior.
for shape in Store Compound; do
 mkdir "$w/$shape"; cp "$w/effect/go.mod" "$w/$shape/go.mod"
 head -n 2 "$w/effect/effect.go" > "$w/$shape/one.go"
 grep -F " $shape(" "$w/effect/effect.go" >> "$w/$shape/one.go"
 (cd "$w/$shape"; go test .)
 for lane in old new; do
  c=$old; [[ $lane != new ]]||c=$new
  status=0; "$c" translate --source "$w/$shape" --package . --tests omit --postprocess none --out "$w/$shape-$lane" > "$w/$shape-$lane.log" 2>&1 || status=$?
  printf '%s\n' "$status" > "$w/$shape-$lane.status"
 done
 cmp "$w/$shape-old.status" "$w/$shape-new.status"
 if [[ -d "$w/$shape-old" ]]; then
  diff -rq "$w/$shape-old" "$w/$shape-new"
 else
  [[ $(cat "$w/$shape-new.status") == 2 && ! -e "$w/$shape-new" && ! -L "$w/$shape-new" ]]
  cmp "$w/$shape-old.log" "$w/$shape-new.log"
 fi
done
printf '%s\n' 'PASS: 110593 exact byte-load/nil/clipped/alias observations with fallback expressions and effect behavior unchanged.'
