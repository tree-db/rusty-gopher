#!/usr/bin/env bash
set -euo pipefail
base=$(git rev-parse '800c632^{commit}')
head=$(git rev-parse HEAD)
[[ $head == "${PGIO_CANDIDATE_SHA:?Set this to the exact PR head}" ]]
git merge-base --is-ancestor "$base" "$head"
out="${RUNNER_TEMP:?}/pgio-inline-evidence"
mkdir "$out"
w=$(mktemp -d)
trap 'git worktree remove --force "$w/base" 2>/dev/null || true; rm -rf "$w"' EXIT
git worktree add --detach "$w/base" "$base"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG GOGC GOMEMLIMIT CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
before="$w/go2rust-before"
(cd "$w/base"; go build -p 1 -trimpath -buildvcs=false -o "$before" .)
after="${1:-$w/go2rust-after}"
if [[ $# == 0 ]]; then go build -p 1 -trimpath -buildvcs=false -o "$after" .; fi
after=$(realpath "$after")
printf 'base=%s\nhead=%s\n' "$base" "$head" > "$out/commits.txt"
printf 'before %s\nafter %s\n' "$(sha256sum "$before" | cut -d' ' -f1)" "$(sha256sum "$after" | cut -d' ' -f1)" > "$out/compilers.sha256"
PGX_FIXED_STORE_REPLAY_OUT="$w/pinned-replay" bash scripts/verify/verify-jackc-pgx-store.sh "$after" 2>&1 | tee "$out/stock.log"
cp "$w/pinned-replay/RESULT-SHA256SUMS" "$out/"
cp "$w/pinned-replay"/{upstream-go-test,pgx-all-original-debug,pgx-all-original-release}.log "$out/"
cp "$w/pinned-replay/generated-rust-all-original-tests/src/ported/internal/pgio/read.rs" "$out/stock-read.rs"
python3 -IB - "$w" "$after" "$out" <<'PY'
from pathlib import Path
import json,re,shutil,subprocess,sys
w,cli,out=map(Path,sys.argv[1:])
src=w/'pinned-replay/upstream-go'
needle=re.compile(r'(?m)^func \(r \*Reader\) Uint64\(\) uint64 \{.*?^\}',re.S|re.M)
attrs=re.compile(r'(?m)^#\[inline\]\n(?:pub(?:\([^\n]*\))? )?fn g_(\w+)\(')
def seen(path):
    return sorted(attrs.findall(path.read_text()))
def audit(path, targets):
    assert seen(path)==targets,(path,seen(path),targets)
audit(out/'stock-read.rs',['Uint16','Uint32','Uint64'])
controls={
    'guard-width':('r.need(8)','r.need(7)'),
    'cursor-width':('r.rp += 8','r.rp += 7'),
    'extra-work':('return n','r.rp += 0\n\treturn n'),
    'other-return':('return n','return n+1'),
    'nonzero-failure':('return 0','return 1'),
}
results={}
for name,(old,new) in controls.items():
    copied=Path(shutil.copytree(src,w/('mut-'+name)))
    go=copied/'internal/pgio/read.go'
    raw=go.read_text()
    m,=needle.finditer(raw)
    assert m.group().count(old)==1,name
    go.write_text(raw[:m.start()]+m.group().replace(old,new)+raw[m.end():])
    generated=w/('out-'+name)
    subprocess.run([str(cli),'translate','--source',str(copied),'--package','./internal/pgio',
      '--tests','omit','--append-profile','go1.26.3-linux-amd64-v1-heap',
      '--postprocess','none','--out',str(generated)],check=True)
    target=generated/'src/ported/internal/pgio/read.rs'
    audit(target,['Uint16','Uint32'])
    results[name]=seen(target)
(out/'controls.json').write_text(json.dumps(results,indent=2)+'\n')
PY
python3 -IB benchmarks/pgio-reads/run.py --before "$before" --after "$after" --out "$w/paired" --rounds 12 --scale .35 | tee "$out/paired.log"
cp "$w/paired"/{raw.csv,environment.json} "$out/"
(cd "$out"; sha256sum raw.csv environment.json stock-read.rs controls.json > SHA256SUMS)
