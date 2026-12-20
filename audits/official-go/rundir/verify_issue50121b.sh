#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}
mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
root="$(go env GOROOT)"
python3 -IB audits/official-go/rundir/verify_rundir.py --catalog audits/official-go/rundir/package-graphs.json --goroot "$root" --out "$report/original" --case issue50121b --native
for tree in generated repeated; do
  "$cli" translate --source "$root/test/typeparam" --official-rundir issue50121b --postprocess none --out "$scratch/$tree"
done
diff -rq -- "$scratch/generated" "$scratch/repeated"
cp -R -- "$scratch/generated" "$report/generated"
cp -- "$root/LICENSE" "$report/GO-LICENSE"
python3 -IB - "$report/generated" "$scratch/reached" <<'PY'
import json, re, shutil, sys
from pathlib import Path
original, changed = map(Path, sys.argv[1:])
m = json.loads((original / 'go2rust-manifest.json').read_bytes())
assert len(m['files']) == 5, m
assert {Path(row['go']).name for row in m['files']} == {'a.go','b.go','c.go','d.go','main.go'}
dir = original / 'src/ported/issue50121b.dir'
a, b, c, d, main = ((dir / (stem+'.rs')).read_text() for stem in ['a','b','c','d','main'])
assert re.search(r'pub\(crate\) struct _g_rec_[0-9a-f]{64}', a)
assert re.search(r'impl crate::p_[0-9a-f]+::_g_rec_[0-9a-f]{64}\s*\{.*?fn g_New\(self\)', a, re.S)
assert '_g_zero_word_global_' in b and 'std::thread_local!' in b and '_g_rec_' in b
assert re.search(r'IntBuilder\.with\(.*?\.clone\(\)\)\)\.g_New\(\)', c, re.S)
assert re.search(r'crate::p_[0-9a-f]+::g_BuildInt\(\)', d)
assert re.search(r'crate::p_[0-9a-f]+::g_BuildInt\(\)', main)
shutil.copytree(original, changed)
impl = changed / 'src/ported/issue50121b.dir/a.rs'
code, count = re.subn(r'\b42i64\b', '43i64', a)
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
    cmp -- "$report/original/issue50121b.stdout" "$report/$tree-$profile.stdout"
    if [[ "$tree" == generated ]]; then
      test "$status" -eq 0
      cmp -- "$report/original/issue50121b.stderr" "$report/$tree-$profile.stderr"
    else
      test "$status" -ne 0
      test "$status" -ne 124
      grep -F 'got 43, want 42' "$report/$tree-$profile.stderr"
    fi
  done
done
