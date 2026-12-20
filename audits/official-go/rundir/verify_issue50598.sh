#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}
mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
root="$(go env GOROOT)"
python3 -IB audits/official-go/rundir/verify_rundir.py --catalog audits/official-go/rundir/package-graphs.json --goroot "$root" --out "$report/original" --case issue50598 --native
for tree in generated repeated; do
  "$cli" translate --source "$root/test/typeparam" --official-rundir issue50598 --postprocess none --out "$scratch/$tree"
done
diff -rq -- "$scratch/generated" "$scratch/repeated"
cp -R -- "$scratch/generated" "$report/generated"
cp -- "$root/LICENSE" "$report/GO-LICENSE"
python3 -IB - "$report/generated" "$scratch/reached" <<'PY'
import json, re, shutil, sys
from pathlib import Path
original, changed = map(Path, sys.argv[1:])
m = json.loads((original / 'go2rust-manifest.json').read_bytes())
assert len(m['files']) == 4, m
assert {Path(row['go']).name for row in m['files']} == {'a0.go','a1.go','a2.go','main.go'}
dir = original / 'src/ported/issue50598.dir'
a0, a1, a2, main = ((dir / (stem+'.rs')).read_text() for stem in ['a0','a1','a2','main'])
assert re.search(r'pub\(crate\) struct _g_rec_[0-9a-f]{64}', a0)
assert '.g_New1()' in a2 and '.g_New2()' in a0
assert re.search(r'::g_IntBuilder::g_New\(_g_receiver\)', a1), a1
wrapper = re.findall(r'(?ms)^(?:pub(?:\(crate\))?\s+)?fn g_New\(\)[^{]*\{(.*?)^\}', main)
assert len(wrapper) == 1, main
imports = re.findall(r'crate::(p_[0-9a-f]+)::g_New\(\)', wrapper[0])
assert len(imports) == 2 and len(set(imports)) == 2, wrapper[0]
for i in ['1', '2']:
    dest = changed.with_name(changed.name+i)
    shutil.copytree(original, dest)
    impl = dest / 'src/ported/issue50598.dir/a0.rs'
    code, count = re.subn(r'(fn g_New'+i+r'\(self\)\s*->\s*i64\s*\{\s*\(?)0i64\b', r'\g<1>1i64', a0)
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
  for tree in generated reached1 reached2; do
    status=0
    (cd "$scratch/$tree"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/$tree-$profile.stdout" 2>"$report/$tree-$profile.stderr" || status=$?
    printf '%s\n' "$status" >"$report/$tree-$profile.status"
    cmp -- "$report/original/issue50598.stdout" "$report/$tree-$profile.stdout"
    if [[ "$tree" == generated ]]; then
      test "$status" -eq 0
      cmp -- "$report/original/issue50598.stderr" "$report/$tree-$profile.stderr"
    else
      test "$status" -ne 0
      test "$status" -ne 124
      grep -F 'got 1, want 0' "$report/$tree-$profile.stderr"
    fi
  done
done
