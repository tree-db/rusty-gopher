#!/usr/bin/env bash
# Run a new benchmark without replacing any of the historical receipts.
set -euo pipefail
if [[ $# != 2 ]]; then
  echo 'usage: bash replay.sh REPO_ROOT NEW_OUTPUT_DIRECTORY (Linux/amd64 and CPU 7)' >&2
  exit 2
fi
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
repo=$(realpath -e -- "$1")
out=$2
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
rust="$(rustc --print sysroot)/bin/rustc"
python3 -I "$here/audit-timing.py" "$here"
python3 -I -c 'import os; assert 7 in os.sched_getaffinity(0), "requires the recorded CPU affinity index 7"'
mkdir -- "$out"
out=$(realpath -e -- "$out")
python3 -I "$here/materialize-endpoints.py" --repo "$repo" --out "$out/source"
cp -- "$here/bench.go" "$here/bench.rs" "$out/"
cp -r -- "$here/frozen" "$here/expected" "$out/"
bash "$here/build-apps.sh" "$out/source/old" "$out/source/new" "$out/source/go" "$out" "$rust"
python3 -I - "$here/plan.json" "$out" <<'PY'
import hashlib,json,sys
from pathlib import Path
historical,out=map(Path,sys.argv[1:])
plan=json.loads(historical.read_text())
apps={"go":"native-go","before":"before-time","after":"after-time","before_alloc":"before-alloc","after_alloc":"after-alloc"}
plan["apps"]={k:hashlib.sha256((out/v).read_bytes()).hexdigest() for k,v in apps.items()}
plan["methodology"]="fresh replay from pinned emitted source endpoints; not the committed historical measurement"
(out/"plan.json").write_text(json.dumps(plan,indent=2)+"\n")
PY
python3 -I "$here/run-paired.py" "$out"
python3 -I "$here/audit-timing.py" "$out"
