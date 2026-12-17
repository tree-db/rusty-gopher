#!/usr/bin/env bash
# Performance diagnostic only; timing variability is never a test failure.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$d/../.." && pwd)
old=$(cd "${1:?pass exact #14 baseline compiler checkout}" && pwd)
dst=$(realpath "${2:?pass a new empty receipt directory}")
test "$(git -C "$old" rev-parse HEAD)" = 809ba69babafb3421e3257e713ca62cae9e7ca20
check_clean_compiler() {
    local checkout=$1 role=$2 status extra_go
    status=$(git -C "$checkout" status --porcelain=v1 --untracked-files=all)
    # An ignored .go file at the compiler root can still participate in go build.
    extra_go=$(git -C "$checkout" ls-files --others -- ':(top,glob)*.go')
    if [[ -n "$status" || -n "$extra_go" ]]; then
        printf '%s compiler checkout must be clean before benchmarking\n' "$role" >&2
        exit 1
    fi
}
check_clean_compiler "$old" baseline
check_clean_compiler "$repo" candidate
mkdir -p "$dst"
test -z "$(ls -A "$dst")"
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR CARGO_ENCODED_RUSTFLAGS
export RUSTFLAGS=-Awarnings
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
test "$(rustc --version)" = 'rustc 1.93.1 (01f6ddf75 2026-02-11)'
mkdir -p "$w/go/internal/dag"
printf 'module example.org/dag-replay\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$repo/upstream/go-dag/"*.go "$w/go/internal/dag/"
stock=$(go env GOROOT)/src/internal/dag
for f in "$w/go/internal/dag/"*.go;do cmp "$f" "$stock/${f##*/}";done
for mode in old new;do
 build=$repo
 if [[ $mode == old ]];then build=$old;fi
 (cd "$build";go build -buildvcs=false -trimpath -o "$w/gopher-$mode" .)
 "$w/gopher-$mode" translate --source "$w/go" --package ./internal/dag --tests include \
   --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$mode"
 sym=$(python3 - "$w/$mode/go2rust-manifest.json" <<'PY'
import hashlib, json, sys
manifest=json.load(open(sys.argv[1]))['files']
assert len(manifest)==4 and len({x['package'] for x in manifest})==1
print('p_'+hashlib.sha256(manifest[0]['package'].encode()).hexdigest()[:16])
PY
 )
 mkdir "$w/$mode/src/bin"
 sed "s/PACKAGE as dag/$sym as dag/" "$d/main.rs.in" >"$w/$mode/src/bin/dag_spaces.rs"
 printf '\n[features]\ncount_alloc = []\n' >>"$w/$mode/Cargo.toml"
 for metric in timing alloc;do
   flags=()
   if [[ $metric == alloc ]];then flags+=(--features count_alloc);fi
   cargo build --quiet --offline --locked --release --bin dag_spaces --target-dir "$w/$mode-$metric" \
     --manifest-path "$w/$mode/Cargo.toml" "${flags[@]}"
 done
done
cpu=$(python3 - <<'PY'
import os,time
allowed=os.sched_getaffinity(0)
def idle():
    stats={}
    for l in open('/proc/stat'):
        s,*f=l.split()
        if s.startswith('cpu') and s[3:].isdigit() and int(s[3:]) in allowed:
            t=list(map(int,f[:8]))
            stats[int(s[3:])]=(sum(t),t[3]+t[4])
    return stats
a=idle();time.sleep(.3);b=idle()
print(min(allowed,key=lambda i:(1-(b[i][1]-a[i][1])/max(1,b[i][0]-a[i][0]),i)))
PY
)
printf 'cpu=%s\ngo=%s\nrustc=%s\nbaseline=%s\ncandidate=%s\n' "$cpu" "$(go version)" "$(rustc --version)" \
    "$(git -C "$old" rev-parse HEAD)" "$(git -C "$repo" rev-parse HEAD)" >"$dst/environment.txt"
python3 - "$w" "$cpu" "$dst" <<'PY'
import csv,os,subprocess,sys
from pathlib import Path
w,cpu,dst=Path(sys.argv[1]),int(sys.argv[2]),Path(sys.argv[3])
os.sched_setaffinity(0,{cpu})
sizes=(0,50000,100000,200000,400000)
def run(mode,kind,n):
    ns,calls,size=map(int,subprocess.check_output([w/f'{mode}-{kind}/release/dag_spaces',str(n)]).split())
    return ns,calls,size
for s in sizes:
    for mode in ('old','new'):
        run(mode,'timing',s)
with (dst/'paired.tsv').open('w',newline='') as f:
    out=csv.writer(f,delimiter='\t',lineterminator='\n')
    out.writerow(('spaces','rep','pair_order','variant','elapsed_ns'))
    for i in range(8):
        for j,s in enumerate(sizes):
            order=('old','new') if (i+j)%2==0 else ('new','old')
            for k,mode in enumerate(order,1):
                out.writerow((s,i+1,k,mode,run(mode,'timing',s)[0]))
with (dst/'alloc.tsv').open('w',newline='') as f:
    out=csv.writer(f,delimiter='\t',lineterminator='\n')
    out.writerow(('spaces','variant','requests','requested_bytes'))
    for s in sizes:
        for mode in ('old','new'):
            traces=[run(mode,'alloc',s)[1:] for _ in range(2)]
            assert traces[0]==traces[1],(s,mode,traces)
            out.writerow((s,mode,*traces[0]))
PY
printf 'PASS: both emitted graphs matched for every whitespace size; non-instrumented timing and separate allocator receipts written\n'
