#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?compiled go2rust}")
report=${2:?new evidence directory}; mkdir -- "$report"; report=$(realpath "$report")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
root="$(go env GOROOT)"
python3 -IB audits/official-go/rundir/verify_rundir.py --catalog audits/official-go/rundir/package-graphs.json --goroot "$root" --out "$scratch/native" --case minimp --native
"$cli" translate --source "$root/test/typeparam" --official-rundir minimp --postprocess none --out "$scratch/generated"
"$cli" translate --source "$root/test/typeparam" --official-rundir minimp --postprocess none --out "$scratch/repeated"
diff -rq -- "$scratch/generated" "$scratch/repeated"
python3 -IB - "$scratch/generated/go2rust-manifest.json" <<'PY'
import json, sys
from pathlib import Path
r=json.loads(Path(sys.argv[1]).read_text())
assert len(r['files']) == 2
assert {Path(f['go']).name for f in r['files']} == {'a.go', 'main.go'}
assert any(f['package']=='test/a' for f in r['files'])
PY
tools="$scratch/tools"; home="$scratch/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for s in cargo rustc rustdoc; do ln -s "$sys/$s" "$tools/$s"; done
for s in cc gcc as ar ld; do ln -s "$(command -v "$s")" "$tools/$s"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
cp -R -- "$scratch/generated" "$report/generated"
cp -R -- "$scratch/native" "$report/original"
cp -- "$root/LICENSE" "$report/GO-LICENSE"
rm -rf -- "$scratch/native" "$scratch/repeated"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/generated"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/$profile.stdout" 2>"$report/$profile.stderr"
  cmp -- "$report/original/minimp.stdout" "$report/$profile.stdout"
  cmp -- "$report/original/minimp.stderr" "$report/$profile.stderr"
done
# Empty byte streams alone cannot prove the six checked calls were retained.
# Instrument only a scratch copy of generated implementations, plus a compiled
# empty-entry negative. Neither original Go nor archived Rust is modified.
python3 -IB - "$report/generated" "$scratch/trace" "$scratch/empty-main" "$report/specializations.expected" <<'PY'
import json, re, shutil, sys
from pathlib import Path

generated, trace, empty, expected = map(Path, sys.argv[1:])
rows = json.loads((generated / "go2rust-specializations.json").read_bytes())
types = {"int", "float64", "string"}
assert len(rows) == 3 and {tuple(row["go_type_args"]) for row in rows} == {(t,) for t in types}, rows
assert all(row["package"] == "test/a" and row["function"] == "Min" and not row.get("test_only") for row in rows), rows
symbols = {row["rust_symbol"]: row["go_type_args"][0] for row in rows}
assert len(symbols) == 3 and all(re.fullmatch(r"_g_spec_[0-9a-f]{64}", s) for s in symbols), symbols
name = r"src/ported/minimp.dir/main.rs"
impl = r"src/ported/minimp.dir/a.rs"
calls = re.findall(r"crate::p_[0-9a-f]+::(_g_spec_[0-9a-f]{64})\(", (generated / name).read_text())
sequence = ["int", "int", "float64", "float64", "string", "string"]
assert [symbols.get(s) for s in calls] == sequence, calls
expected.write_bytes(b"".join(("rundir-min:" + t + "\n").encode() for t in sequence))

shutil.copytree(generated, trace)
real = (trace / impl).read_text()
for symbol, typ in symbols.items():
    real, count = re.subn(r"(fn " + symbol + r"\([^\n]+\) -> [^\n]+ \{)\n",
                         lambda match: match[0] + 'eprintln!("rundir-min:' + typ + '");\n', real)
    assert count == 1, symbol
(trace / impl).write_text(real)
shutil.copytree(trace, empty)
(empty / name).write_text("pub fn g_main() {}\n")
PY
for variant in trace empty-main; do
  for profile in debug release; do
    opt=(); [[ "$profile" != release ]] || opt=(--release)
    (cd "$scratch/$variant"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/$variant-$profile.stdout" 2>"$report/$variant-$profile.stderr"
    test ! -s "$report/$variant-$profile.stdout"
    if [[ "$variant" == trace ]]; then
      cmp -- "$report/specializations.expected" "$report/$variant-$profile.stderr"
    else
      test ! -s "$report/$variant-$profile.stderr"
      if cmp --silent -- "$report/specializations.expected" "$report/$variant-$profile.stderr"; then
        echo "empty entry point passed the specialization execution gate" >&2; exit 2
      fi
    fi
  done
done
for candidate in valimp structinit; do
  rejected="$scratch/rejected-$candidate"
  status=0
  "$cli" translate --source "$root/test/typeparam" --official-rundir "$candidate" --postprocess none --out "$rejected" >"$report/$candidate-refusal.stdout" 2>"$report/$candidate-refusal.stderr" || status=$?
  test "$status" -eq 2
  test ! -e "$rejected"
  test ! -s "$report/$candidate-refusal.stdout"
done
python3 -IB - "$report" <<'PY'
import json, sys
from pathlib import Path

report = Path(sys.argv[1])
for case, file, line, col, detail in (
    ("valimp", "a.go", 15, 1, "generic function must be a private local function with a body unless it has a certified Go ABI Sizeof body"),
    ("structinit", "a.go", 7, 6, "generic record must be a private named type, not an alias"),
):
    row = json.loads((report / (case + "-refusal.stderr")).read_bytes())
    assert row == dict(code="unsupported", path=f"{case}.dir/{file}", line=line, column=col, detail=detail), row
PY
# The original success path does not execute its intentional bad-format error
# branches. Execute those reachable runtime diagnostics in a normal module.
module="$scratch/format-control"
mkdir -- "$module"
cat >"$module/go.mod" <<'EOF'
module example.test/fmt-mismatch-control

go 1.26.3
EOF
cat >"$module/main.go" <<'EOF'
package main

import "fmt"

func main() {
	var zero float64
	a := fmt.Sprintf("got %d!,", -zero)
	b := fmt.Sprintf("got %d %d %d %d!", -1.5, 1.7976931348623157e308, 5e-324, 5.0)
	c := fmt.Sprintf("%d", "\xff\000A")
	fmt.Println(a + b + c)
}
EOF
format="$report/format-control"
mkdir -- "$format"
# go run deliberately does not vet this valid, intentionally mismatched format.
(cd "$module"; timeout 90s env GOWORK=off GOTOOLCHAIN=local go run .) >"$format/go.stdout" 2>"$format/go.stderr"
test ! -s "$format/go.stderr"
# Assert the semantic payload, not just agreement between two empty streams.
printf 'got %%!d(float64=-0)!,got %%!d(float64=-1.5) %%!d(float64=1.7976931348623157e+308) %%!d(float64=5e-324) %%!d(float64=5)!%%!d(string=\377\000A)\n' >"$format/expected.stdout"
cmp -- "$format/expected.stdout" "$format/go.stdout"
"$cli" translate --source "$module" --package . --tests omit --postprocess none --out "$scratch/format-generated"
cp -R -- "$module" "$format/original"
cp -R -- "$scratch/format-generated" "$format/generated"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/format-generated"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$format/$profile.stdout" 2>"$format/$profile.stderr"
  cmp -- "$format/go.stdout" "$format/$profile.stdout"
  cmp -- "$format/go.stderr" "$format/$profile.stderr"
done
printf 'Tested commit: %s\nTested tree: %s\n' "$(git rev-parse HEAD)" "$(git rev-parse HEAD^{tree})" >"$report/PROVENANCE.txt"
(cd "$report"; find . -type f -print0 | sort -z | xargs -0 sha256sum) >"$scratch/SHA256SUMS"
mv -- "$scratch/SHA256SUMS" "$report/"
