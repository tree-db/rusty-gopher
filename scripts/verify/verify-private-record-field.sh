#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
t=$(mktemp -d); trap 'rm -rf -- "$t"' EXIT
cd "$root"; export GOWORK=off GOENV=off GOTOOLCHAIN=local GOPROXY=off
c=${1:-"$t/compiler"}; if (($#==0)); then go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .;fi
src=benchmarks/path-join/private-field-probe
(cd "$src"; go test -p 1 -count=1 .)
"$c" translate --source "$src" --package . --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$t/rust"
python3 -B - "$t/rust/src/ported/fields.rs" <<'PY'
import re,sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
def segment(f):return re.split(r'\npub fn |\nimpl |\n#\[',s.split('pub fn g_'+f+'(',1)[1],1)[0]
assert '(g_p).with(|_g_ptr| _g_ptr.g_b.clone())' in segment('Mark')
assert '(g_s).with(|_g_ptr| _g_ptr.g_x.clone())' in segment('NilRead')
assert '((g_p).clone()).with(|_g_ptr| _g_ptr.g_x.clone())' in segment('NoWitness')
assert 'g_s.clone()).with(|_g_ptr| _g_ptr.g_x.clone())' in segment('PublicRead')
assert '::g_through(' in segment('Through') and ').with(|_g_ptr|' in segment('Through')
PY
mod=$(sed -n 's|^.*pub mod \(p_[a-f0-9]*\);.*$|\1|p' "$t/rust/src/lib.rs" |tail -1)
mkdir -p "$t/rust/tests"
cat >"$t/rust/tests/nil.rs" <<RS
#[test]
#[should_panic(expected = "nil Go pointer")]
fn nil_is_not_forgiven() { let _ = go2rust_output::${mod}::g_NilRead(); }
RS
(cd "$t/rust"; export CARGO_TARGET_DIR="$t/target" CARGO_HOME="$t/cargo" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings; cargo test --offline --locked; cargo test --offline --locked --release)
