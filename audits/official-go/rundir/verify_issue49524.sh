#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}
mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
root="$(go env GOROOT)"
python3 -IB audits/official-go/rundir/verify_rundir.py --catalog audits/official-go/rundir/package-graphs.json --goroot "$root" --out "$report/original" --case issue49524 --native
for tree in generated repeated; do
  "$cli" translate --source "$root/test/typeparam" --official-rundir issue49524 --postprocess none --out "$scratch/$tree"
done
diff -rq -- "$scratch/generated" "$scratch/repeated"
cp -R -- "$scratch/generated" "$report/generated"
cp -- "$root/LICENSE" "$report/GO-LICENSE"
python3 -IB - "$report/generated" "$scratch/reached" <<'PY'
import json, re, shutil, sys
from pathlib import Path
original, changed = map(Path, sys.argv[1:])
m = json.loads((original / 'go2rust-manifest.json').read_bytes())
assert len(m['files']) == 2
assert {Path(row['go']).name for row in m['files']} == {'a.go', 'main.go'}
assert any(row['package'] == 'test/a' for row in m['files'])
rows = json.loads((original / 'go2rust-specializations.json').read_bytes())
assert len(rows) == 1, rows
row = rows[0]
assert row['package'] == 'test/a' and row['function'] == 'F' and row['go_type_args'] == ['int'] and not row.get('test_only'), row
sym = row['rust_symbol']
assert re.fullmatch(r'_g_spec_[0-9a-f]{64}', sym)
main = original / 'src/ported/issue49524.dir/main.rs'
assert len(re.findall(r'crate::p_[a-f0-9]+::' + sym + r'\(\)', main.read_text())) == 1
shutil.copytree(original, changed)
impl = changed / 'src/ported/issue49524.dir/a.rs'
regex = r'(fn ' + sym + r'\(\)(?: -> \(\))? \{)'
code, count = re.subn(regex, lambda m: m[0] + '\nstd::process::exit(67);', impl.read_text())
assert count == 1
impl.write_text(code)
PY
tools="$scratch/tools"; home="$scratch/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$tools/$tool"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  for tree in generated reached; do
    status=0
    (cd "$scratch/$tree"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/$tree-$profile.stdout" 2>"$report/$tree-$profile.stderr" || status=$?
    printf '%s\n' "$status" >"$report/$tree-$profile.status"
    cmp -- "$report/original/issue49524.stdout" "$report/$tree-$profile.stdout"
    cmp -- "$report/original/issue49524.stderr" "$report/$tree-$profile.stderr"
    if [[ "$tree" == generated ]]; then test "$status" -eq 0; else test "$status" -eq 67; fi
  done
done
