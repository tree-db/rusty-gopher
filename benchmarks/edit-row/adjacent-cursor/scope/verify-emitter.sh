#!/usr/bin/env bash
# Compare the pinned baseline and candidate compiler executables from endpoints.json.
# No compiler building, network I/O, or timing in this source-shape verifier.
set -euo pipefail
[[ $# == 5 ]] || { echo 'usage: verify-actual-emitter.sh BEFORE AFTER SOURCE_GIT_ROOT PROOF_TEST_GO NEW_OUTPUT' >&2; exit 2; }
before=$(realpath -e -- "$1")
after=$(realpath -e -- "$2")
repo=$(realpath -e -- "$3")
proof=$(realpath -e -- "$4")
out=$5
mkdir -- "$out"
out=$(realpath -e -- "$out")
mkdir "$out"/{fixtures,results}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
(
 cd "$repo/upstream/levenshtein-v102"
 sha256sum -c SHA256SUMS
 while read -r blob f; do test "$(git hash-object "$f")" = "$blob"; done < GIT-BLOBS
) > "$out/results/source.sha256"
python3 -I - "$proof" "$out/fixtures" <<'PY'
from pathlib import Path
import sys
p, d = map(Path,sys.argv[1:])
code = p.read_text().split('const source = `',1)[1].split('`',1)[0]
changes = {
"renamed":"none",
"reverse":("north[horizon-1]==south[column-1]","south[column-1]!=north[horizon-1]"),
"stale-rune-length":("height:=len(north)", "height:=len(north); south,north=north,south"),
"not-rune-length":("height:=len(north)", "height:=len(bb)"),
"wrong-extent":("span+1)", "span)"),
"changed-tail":("trace[span]=register", "trace[span-1]=register"),
"changed-step":("column++", "column+=2"),
"changed-bound":("column<=span", "column<span"),
"trap-operation":("future=trace[column-1]", "future=trace[column-1]/register"),
"effectful-call":("smaller(smaller(", "effect(smaller("),
}
for name, change in changes.items():
    dst = d/name
    dst.mkdir()
    if change != "none":
        x,y = change
        if x not in code:
            raise SystemExit(f"{name}: missing mutation anchor")
        source = code.replace(x,y,1)
    else:
        source = code
    if name != "effectful-call":
        source = source.replace("var hidden int\n", "").replace("func effect(u,v int) int { hidden++; return u }\n", "")
    (dst/"go.mod").write_text(f"module example.invalid/{name}\n\ngo 1.26.0\n")
    (dst/"window.go").write_text(source)
PY
compare_pair() {
 local label=$1 source=$2 tests=$3 intended=$4 profile=$5
 local old="$out/results/$label-old" new="$out/results/$label-new" oldrc=0 newrc=0
 local opt=()
 [[ "$profile" != heap ]] || opt+=(--append-profile go1.26.3-linux-amd64-v1-heap)
 "$before" translate --source "$source" --package . --tests "$tests" --postprocess none --stdlib-calls "${opt[@]}" --out "$old" >"$old.log" 2>&1 || oldrc=$?
 if [[ ${BASELINE_PREFLIGHT:-0} == 1 ]]; then
    if [[ "$intended" != fallback ]]; then [[ "$oldrc" == 0 ]]; fi
    if [[ "$oldrc" != 0 ]]; then [[ "$oldrc" == 2 && ! -e "$old" && ! -L "$old" ]]; fi
    printf '%s\t%d\t%s\n' "$label" "$oldrc" "$(head -1 "$old.log")"
    return
 fi
 "$after"  translate --source "$source" --package . --tests "$tests" --postprocess none --stdlib-calls "${opt[@]}" --out "$new" >"$new.log" 2>&1 || newrc=$?
 if [[ "$oldrc" != "$newrc" ]]; then
     echo "$label: dispatch changed status $oldrc -> $newrc" >&2; cat "$old.log" "$new.log" >&2; exit 1
 fi
 if [[ "$oldrc" != 0 ]]; then
    [[ "$oldrc" == 2 && "$intended" == fallback && ! -e "$old" && ! -L "$old" && ! -e "$new" && ! -L "$new" ]]
    diff -u "$old.log" "$new.log"
 else
    python3 -I - "$old" "$new" "$intended" <<'PY'
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3])
want=sys.argv[3]
def tree(p): return {str(x.relative_to(p)):x.read_bytes() for x in p.rglob("*") if x.is_file()}
old,new=tree(a),tree(b)
assert old.keys()==new.keys()
changed=[x for x in old if old[x]!=new[x]]
if want=="fallback":
    assert changed==[], changed
else:
    assert changed==[want], changed
    assert b"_g_adj_cells" not in old[want]
    assert new[want].count(b"iter().zip(_g_adj_cells)") == 1
    assert new[want].count(b"*_g_adj_left = ") == 2
    assert new[want].count(b"let mut _g_adj_cells = ") == 1
PY
 fi
 printf '%s\t%d\t%s\n' "$label" "$oldrc" "$intended"
}
for profile in default heap; do
 compare_pair "upstream-$profile" "$repo/upstream/levenshtein-v102" unit-examples src/ported/levenshtein.rs "$profile"
 compare_pair "renamed-$profile" "$out/fixtures/renamed" omit src/ported/window.rs "$profile"
 compare_pair "reverse-$profile" "$out/fixtures/reverse" omit src/ported/window.rs "$profile"
 for name in stale-rune-length not-rune-length wrong-extent changed-tail changed-step changed-bound trap-operation effectful-call; do
    compare_pair "$name-$profile" "$out/fixtures/$name" omit fallback "$profile"
 done
 compare_pair "old-rune-control-$profile" "$repo/fixtures/local-runes" omit fallback "$profile"
done | tee "$out/shape.tsv"
