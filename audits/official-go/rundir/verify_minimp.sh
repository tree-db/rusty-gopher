#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}; mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
root="$(go env GOROOT)"
python3 -IB audits/official-go/rundir/verify_rundir.py --catalog audits/official-go/rundir/package-graphs.json --goroot "$root" --out "$scratch/native" --case minimp --native
"$cli" translate --source "$root/test/typeparam" --official-rundir minimp --postprocess none --out "$scratch/generated"
"$cli" translate --source "$root/test/typeparam" --official-rundir minimp --postprocess none --out "$scratch/repeated"
diff -rq -- "$scratch/generated" "$scratch/repeated"
python3 -IB - "$scratch/generated/go2rust-manifest.json" <<'PY'
import json, sys
from pathlib import Path
r=json.loads(Path(sys.argv[1]).read_text())
assert len(r['files']) == 2
assert {Path(f['go']).name for f in r['files']} == {'a.go', 'main.go'}
assert any(f['package']=='test/a' for f in r['files'])
PY
tools="$scratch/tools"; home="$scratch/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for s in cargo rustc rustdoc; do ln -s "$sys/$s" "$tools/$s"; done
for s in cc gcc as ar ld; do ln -s "$(command -v "$s")" "$tools/$s"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
cp -R -- "$scratch/generated" "$report/generated"
cp -R -- "$scratch/native" "$report/original"
cp -- "$root/LICENSE" "$report/GO-LICENSE"
rm -rf -- "$scratch/native" "$scratch/repeated"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/generated"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/$profile.stdout" 2>"$report/$profile.stderr"
  cmp -- "$report/original/minimp.stdout" "$report/$profile.stdout"
  cmp -- "$report/original/minimp.stderr" "$report/$profile.stderr"
done
printf 'Tested commit: %s\nTested tree: %s\n' "$(git rev-parse HEAD)" "$(git rev-parse HEAD^{tree})" >"$report/PROVENANCE.txt"
(cd "$report"; find . -type f -print0 | sort -z | xargs -0 sha256sum) >"$scratch/SHA256SUMS"
mv -- "$scratch/SHA256SUMS" "$report/"
