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
python3 -IB "$dir/value-semantics.test.py"
python3 -IB "$dir/value-semantics.check.py" "$out" "$cli" "$revision"
