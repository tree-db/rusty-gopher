#!/usr/bin/env bash
# Run unchanged Go inputs through #391's runner without changing its denominators.
set -euo pipefail
cli=${1:?compiler}; revision=${2:?compiler source revision}; out=${3:?new receipt directory}
mkdir -- "$out"
dir=audits/official-go/cohorts
rc=0
for cohort in primary function-values; do
  file=value-semantics.json
  [[ "$cohort" == primary ]] || file=value-semantics.function-values.json
  python3 -IB audits/go-testdir-run/run.py --manifest "$dir/$file" --compiler "$cli" \
    --compiler-revision "$revision" --out "$out/$cohort" --jobs 1 || rc=1
done
(( rc == 0 )) || exit "$rc"

# The upstream runner permits a clean pre-output refusal, so enforce the real
# supplemental pass separately. Do not freeze current refusals against improvement.
python3 -IB - "$out" "$cli" "$revision" <<'PY'
import hashlib
import json
from pathlib import Path
import sys

out, cli, revision = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
digest = hashlib.sha256(cli.read_bytes()).hexdigest()
for group, names, holdouts in (
    ("primary", {"append.go", "range.go"}, ["mapclear.go"]),
    ("function-values", {"closure4.go", "func6.go"}, []),
):
    summary = json.loads((out / group / "summary.json").read_bytes())
    rows = summary["results"]
    if (summary["compiler_sha256"] != digest or summary["compiler_source_revision"] != revision
            or summary["unexecuted_holdout"] != holdouts or summary["selected"] != len(names)
            or len(rows) != len(names) or {r["name"] for r in rows} != names):
        sys.exit(f"{group}: unexpected compiler, original cohort or holdout")
    for row in rows:
        if row["role"] != "selected" or row["official"] != "pass":
            sys.exit(f"{row['name']}: missing official Go pass")
        if row["status"] == "translator_refused" and row["name"] != "func6.go":
            continue
        profiles = row.get("profiles", {})
        if (row["status"] != "pass" or row.get("source_mapping") != "pass"
                or set(profiles) != {"debug", "release"} or
                any(p.get("status") != "pass" or p.get("compiled_as_rust") != "proved"
                    for p in profiles.values())):
            sys.exit(f"{row['name']}: missing expected native Rust execution")
PY
