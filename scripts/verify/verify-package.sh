#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
root=$(cd "${1:?pass the unmodified TreeDB source checkout}" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
(cd "$root/internal/strictjson"; sha256sum -c "$d/oracle/source.sha256")
(cd "$root"; go test -buildvcs=false ./internal/strictjson)
for dir in rust repeat; do "$w/go2rust" translate --source "$root" --package ./internal/strictjson --out "$w/$dir"; done
diff -ru "$w/rust" "$w/repeat"
python3 - "$root" "$w/rust" <<'PY'
from pathlib import Path
import hashlib,json,sys
root,out=map(Path,sys.argv[1:])
rows=json.loads((out/'go2rust-manifest.json').read_text())['files']
assert {r['go'] for r in rows} == {'internal/strictjson/valid.go','internal/strictjson/valid_test.go'}
for r in rows:
    assert hashlib.sha256((root/r['go']).read_bytes()).hexdigest() == r['sha256']
    assert (out/r['rust']).is_file()
PY
cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline
cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline --release
mkdir -p "$w/module/"{chosen,support,other}
printf 'module selector.test\ngo 1.26.0\n' > "$w/module/go.mod"
printf 'package chosen\nfunc N() int { return 7 }\n' > "$w/module/chosen/n.go"
printf 'package support\nfunc Want() int { return 7 }\n' > "$w/module/support/want.go"
printf 'package support\nimport "testing"\nfunc TestSkip(t *testing.T) { _ = make(chan int) }\n' > "$w/module/support/want_test.go"
printf 'package other\nvar Unsupported = make(chan int)\n' > "$w/module/other/other.go"
cat > "$w/module/chosen/n_test.go" <<'GO'
package chosen
import ("testing"; "selector.test/support")
func TestChosen(t *testing.T) { if N() != support.Want() { t.Fatal("bad result") } }
GO
"$w/go2rust" translate --source "$w/module" --package ./chosen --out "$w/chosen"
cargo test --manifest-path "$w/chosen/Cargo.toml" --locked --offline
test -f "$w/chosen/src/ported/support/want.rs"
test ! -e "$w/chosen/src/ported/other"
grep -q 'support/want_test.go' "$w/chosen/go2rust-manifest.json"
test ! -e "$w/chosen/src/ported/support/want_test.rs"
for x in './...' '../chosen' '-m' './chosen/../chosen' './absent'; do
 if "$w/go2rust" translate --source "$w/module" --package="$x" --out "$w/rejected"; then exit 1; fi
 test ! -e "$w/rejected"
done
echo 'PASS: deterministic direct full-checkout selection, test-only local dependency, and rejected selectors'
