#!/usr/bin/env bash
set -euo pipefail
bin=$1; source=$2
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
src="$w/input with spaces"
cp -a "$source" "$src"
cp -a "$source" "$w/expected"
mkdir "$w/bin"
export REAL_CARGO; REAL_CARGO=$(command -v cargo)
cat > "$w/bin/cargo" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$1" >> "$CALL_LOG"
if [[ "$FAULT" == fail-fmt && "$1" == fmt ]]; then exit 42; fi
if [[ "$FAULT" == fail-fix && "$1" == fix ]]; then exit 42; fi
if [[ "$FAULT" == fail-check && "$1" == check ]]; then exit 42; fi
if [[ "$FAULT" == mutate && "$1" == check ]] || [[ "$FAULT" == tamper && "$1" == fix ]]; then
  args=("$@")
  for ((i=0;i<$#-1;i++)); do
    if [[ "${args[$i]}" == --manifest-path ]];then
      p=${args[$((i+1))]}
      if [[ "$FAULT" == mutate ]];then printf '\n// changed by fake check\n' >> "${p%/*}/src/main.rs"
      else printf '\n# tampered\n' >> "$p"; fi
    fi
  done
fi
exec "$REAL_CARGO" "$@"
FAKE
chmod +x "$w/bin/cargo"
export CALL_LOG="$w/calls" FAULT=ignore
: > "$CALL_LOG"
PATH="$w/bin:$PATH" "$bin" translate --source "$src" --out "$w/raw" --postprocess none
test ! -s "$CALL_LOG"
test ! -e "$w/raw/go2rust-postprocess.json"
for mode in fmt check fix; do
  PATH="$w/bin:$PATH" "$bin" translate --source "$src" --out "$w/$mode" --postprocess "$mode"
  test ! -e "$w/$mode/target"
done
python3 - "$w" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1]); receipts={m:json.loads((p/m/'go2rust-postprocess.json').read_text()) for m in ('fmt','check','fix')}
assert receipts['fmt']['fixed_files']==receipts['check']['fixed_files']==[]
assert any(w['code']=='unused_mut' for w in receipts['check']['warnings'])
assert all(w['code']!='unused_mut' for w in receipts['fix']['warnings'])
assert receipts['fix']['fixed_files']
for m in receipts:
 assert receipts[m]['mode']==m
 assert (p/m/'go2rust-manifest.json').read_bytes()==(p/'raw/go2rust-manifest.json').read_bytes()
for f in receipts['fix']['fixed_files']:
 assert (p/'check'/f).read_bytes()!=(p/'fix'/f).read_bytes()
assert all('..' not in Path(x['path']).parts for x in receipts['fix']['warnings'])
PY
for fault in fail-fmt fail-fix fail-check mutate tamper;do
 if PATH="$w/bin:$PATH" FAULT="$fault" "$bin" translate --source "$src" --out "$w/out-$fault" --postprocess fix 2>"$w/$fault.log";then
  echo "accepted injected $fault" >&2; exit 1
 fi
 test ! -e "$w/out-$fault"
 grep -q 'postprocess' "$w/$fault.log"
done
! find "$w" -maxdepth 1 -name '.go2rust-stage-*' | grep -q .
diff -ru "$w/expected" "$src"
echo 'PASS: postprocessor changes emitted Rust only; real fix removes unused mut; injected failures never publish'
