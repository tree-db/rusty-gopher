#!/usr/bin/env bash
# Usage: ./verify-padded-order-scaling.sh [--observe] PREBUILT_GO2RUST
# --observe records the pre-fix numbers without asserting the repair budget.
set -euo pipefail
observe=0
if [[ ${1:-} == --observe ]]; then observe=1; shift; fi
[[ $# == 1 ]]
cmd=$(realpath -e -- "$1")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/config"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
python3 -I - "$cmd" "$w" "$observe" <<'PY'
from pathlib import Path
import subprocess,sys,time

tool,w,observe=sys.argv[1:]
w=Path(w)
def case(n,kind):
    src=w/f"{kind}{n}"
    src.mkdir()
    (src/"go.mod").write_text("module example.invalid/padded-scale\n\ngo 1.26\n")
    fmt="%d" if kind=="plain" else "%02d"
    (src/"main.go").write_text('package main\nimport "fmt"\n'
        f'func show(x int) string {{ return fmt.Sprintf("{fmt}",x) }}\n'
        'func main(){fmt.Println(show(1));fmt.Println(arithmetic(1))}\n')
    first="len(show(x))" if kind=="reaches" else "x"
    (src/"arithmetic.go").write_text("package main\nfunc arithmetic(x int) int { return "
        + first + "+x"*n + " }\n")
    out=w/f"out-{kind}{n}"
    t=time.perf_counter()
    r=subprocess.run([tool,"translate","--source",str(src),"--package",".","--tests","omit",
                      "--postprocess","none","--out",str(out)],capture_output=True,timeout=60)
    elapsed=time.perf_counter()-t
    if r.returncode:
        raise SystemExit(r.stderr.decode())
    print(f"{kind}\t{n}\t{elapsed:.4f}",flush=True)
    return elapsed,(out/"src/ported/arithmetic.rs").read_bytes()

print("program\tadditions\tseconds", flush=True)
plain={}
padded={}
for n in (400,800):
    plain[n],src=case(n,"plain")
    padded[n],pad_src=case(n,"padded")
    if src!=pad_src:
        raise SystemExit("padding changed unrelated generated arithmetic")
if observe=="0":
    reached,src=case(800,"reaches")
    if b"::g_show(" not in src:
        raise SystemExit("reachable control did not emit the helper call")
    # Deliberately generous and host-relative. Only catch the reported
    # extra recursive pass; do not impose a general compiler speed target.
    ceiling=max(2.0,plain[800]*8)
    if max(padded[800],reached)>ceiling:
        raise SystemExit(f"unexpected padded order scaling: ceiling {ceiling:.3f}s")
PY
