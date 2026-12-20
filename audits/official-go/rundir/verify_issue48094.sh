#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}
mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
root="$(go env GOROOT)"
python3 -IB audits/official-go/rundir/verify_rundir.py --catalog audits/official-go/rundir/package-graphs.json --goroot "$root" --out "$report/original" --case issue48094 --native
for tree in generated repeated; do
  "$cli" translate --source "$root/test/typeparam" --official-rundir issue48094 --postprocess none --out "$scratch/$tree"
done
diff -rq -- "$scratch/generated" "$scratch/repeated"
cp -R -- "$scratch/generated" "$report/generated"
cp -- "$root/LICENSE" "$report/GO-LICENSE"
python3 -IB - "$report/generated" <<'PY'
import json, re, sys
from pathlib import Path
original = Path(sys.argv[1])
m = json.loads((original / 'go2rust-manifest.json').read_bytes())
assert len(m['files']) == 2
assert {Path(row['go']).name for row in m['files']} == {'a.go', 'main.go'}
assert any(row['package'] == 'test/a' for row in m['files'])
rows = json.loads((original / 'go2rust-specializations.json').read_bytes())
assert len(rows) == 2, rows
spec = {r['function']: r for r in rows}
assert set(spec) == {'F', 'G'}, rows
main = (original / 'src/ported/issue48094.dir/main.rs').read_text()
impl = (original / 'src/ported/issue48094.dir/a.rs').read_text()
for name, ty, key, val in [('F', 'int64', 'go_abi_sizes_bytes', 8), ('G', 'int8', 'go_abi_alignments_bytes', 1)]:
    row = spec[name]
    assert row['package'] == 'test/a' and row['go_type_args'] == [ty] and row[key] == [val], row
    assert not row.get('test_only'), row
    sym = row['rust_symbol']
    assert re.fullmatch(r'_g_spec_[0-9a-f]{64}', sym)
    assert len(re.findall(r'crate::p_[a-f0-9]+::' + sym + r'\(\)', main)) == 1
    assert re.search(r'\bfn ' + sym + r'\(\)\s*->\s*u64\s*\{.*?\b' + str(val) + 'u64', impl, re.S)
PY
tools="$scratch/tools"; home="$scratch/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$tools/$tool"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  for tree in generated; do
    status=0
    (cd "$scratch/$tree"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/$tree-$profile.stdout" 2>"$report/$tree-$profile.stderr" || status=$?
    printf '%s\n' "$status" >"$report/$tree-$profile.status"
    cmp -- "$report/original/issue48094.stdout" "$report/$tree-$profile.stdout"
    cmp -- "$report/original/issue48094.stderr" "$report/$tree-$profile.stderr"
    test "$status" -eq 0
  done
done
