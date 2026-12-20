#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}
mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
root="$(go env GOROOT)"
python3 -IB audits/official-go/rundir/verify_rundir.py --catalog audits/official-go/rundir/package-graphs.json --goroot "$root" --out "$report/original" --case factimp --native
for tree in generated repeated; do
  "$cli" translate --source "$root/test/typeparam" --official-rundir factimp --postprocess none --out "$scratch/$tree"
done
diff -rq -- "$scratch/generated" "$scratch/repeated"
cp -R -- "$scratch/generated" "$report/generated"
cp -- "$root/LICENSE" "$report/GO-LICENSE"
python3 -IB - "$report/generated" <<'PY'
import json, re, sys
from pathlib import Path
original = Path(sys.argv[1])
m = json.loads((original / 'go2rust-manifest.json').read_bytes())
assert len(m['files']) == 2
assert {Path(row['go']).name for row in m['files']} == {'a.go', 'main.go'}
assert any(row['package'] == 'test/a' for row in m['files'])
rows = json.loads((original / 'go2rust-specializations.json').read_bytes())
assert len(rows) == 3, rows
assert {tuple(row['go_type_args']) for row in rows} == {('int',), ('int64',), ('float64',)}, rows
main = (original / 'src/ported/factimp.dir/main.rs').read_text()
impl = (original / 'src/ported/factimp.dir/a.rs').read_text()
for row in rows:
    assert row['package'] == 'test/a' and row['function'] == 'Fact' and not row.get('test_only'), row
    sym = row['rust_symbol']
    assert re.fullmatch(r'_g_spec_[0-9a-f]{64}', sym), row
    assert len(re.findall(r'crate::p_[a-f0-9]+::' + sym + r'\(', main)) == 1
    assert len(re.findall(r'\bfn ' + sym + r'\(', impl)) == 1
    assert len(re.findall(r'crate::p_[a-f0-9]+::' + sym + r'\(', impl)) == 1
assert '%!f(int={})' in main  # emission receipt, not reached panic status
PY
tools="$scratch/tools"; home="$scratch/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$tools/$tool"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  for tree in generated; do
    status=0
    (cd "$scratch/$tree"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/$tree-$profile.stdout" 2>"$report/$tree-$profile.stderr" || status=$?
    printf '%s\n' "$status" >"$report/$tree-$profile.status"
    cmp -- "$report/original/factimp.stdout" "$report/$tree-$profile.stdout"
    cmp -- "$report/original/factimp.stderr" "$report/$tree-$profile.stderr"
    test "$status" -eq 0
  done
done

# Ordinary code must not acquire the new pinned-case diagnostic.
trap 'echo "factimp verifier failed at line $LINENO" >&2; for f in ordinary-go.stderr ordinary-translator.stdout ordinary-translator.stderr ordinary-decimal.stderr; do if [[ -f "$report/$f" ]]; then printf "%s:\n" "$f" >&2; cat -- "$report/$f" >&2; fi; done' ERR
mkdir "$scratch/general" "$scratch/decimal"
printf 'module example.invalid/general-float-mismatch\n\ngo 1.26.3\n' >"$scratch/general/go.mod"
cat >"$scratch/general/main.go" <<'GO'
package main
import "fmt"
func main() {
    n := -7
    s := fmt.Sprintf("number=%f", n)
    println(s)
}
GO
(cd "$scratch/general"; go build -o "$scratch/ordinary-go" .)
"$scratch/ordinary-go" >"$report/ordinary-go.stdout" 2>"$report/ordinary-go.stderr"
printf '%s\n' 'number=%!f(int=-7)' | cmp - "$report/ordinary-go.stderr"
cp -- "$scratch/general/go.mod" "$scratch/decimal/go.mod"
sed 's/number=%f/number=%d/' "$scratch/general/main.go" >"$scratch/decimal/main.go"
"$cli" translate --source "$scratch/decimal" --package . --tests omit --postprocess none --out "$scratch/decimal-rust" \
  >"$report/ordinary-decimal.stdout" 2>"$report/ordinary-decimal.stderr"
test -f "$scratch/decimal-rust/Cargo.toml"
status=0
"$cli" translate --source "$scratch/general" --package . --tests omit --postprocess none --out "$scratch/general-rust" \
  >"$report/ordinary-translator.stdout" 2>"$report/ordinary-translator.stderr" || status=$?
printf 'ordinary float format returned %s\n' "$status"
if [[ "$status" != 2 || -e "$scratch/general-rust" ]] ||
    ! grep -Fq 'format %f requires builtin binary64' "$report/ordinary-translator.stderr"; then
  cat "$report/ordinary-translator.stdout" "$report/ordinary-translator.stderr" >&2
  exit 1
fi
printf '%s\n' 'matched unchanged factimp in Go and both Rust profiles; ordinary float mismatch refused at the format gate'
