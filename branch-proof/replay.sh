#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/.."; pwd -P); c=$(realpath "$1"); w=$(mktemp -d)
echo "branch replay: $w"
bash "$d/branch-proof/original.sh" "$w" "$c"
bash "$d/branch-proof/conformance.sh" "$w" "$c"
python3 "$d/branch-proof/guards.py" "$w" "$c"
