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
# Each result must feed the corresponding original assertion, not merely
# invoke the right specialization. Change one value at a time in a disposable
# generated copy. The original binary and archived source remain untouched.
python3 -IB - "$report/generated" "$scratch/assertion-mutant" "$report/assertion-cases.json" <<'PY'
import json, re, shutil, sys
from pathlib import Path

original, mutant, receipt = map(Path, sys.argv[1:])
shutil.copytree(original, mutant)
main = mutant / "src/ported/minimp.dir/main.rs"
lines = main.read_text().splitlines(keepends=True)
sites = [(i, m) for i, line in enumerate(lines) if (m := re.fullmatch(
    r"(let mut g_got: (i64|f64|crate::go_string::Str) = )"
    r"(crate::p_[0-9a-f]+::_g_spec_[0-9a-f]{64}\(.+\));\n", line))]
assert [site[1][2] for site in sites] == ["i64", "i64", "f64", "f64", "crate::go_string::Str", "crate::go_string::Str"]
bad = ["101i64", "102i64", "103.25f64", "104.25f64",
       'crate::go_string::Str::new(b"wrong5")', 'crate::go_string::Str::new(b"wrong6")']
payloads = ["got 101, want 2", "want 2, got 102",
            "got %!d(float64=103.25), want 2", "got %!d(float64=104.25), want 2",
            "got %!d(string=wrong5), want %!d(string=ay)", "got %!d(string=wrong6), want %!d(string=ay)"]
cases = []
for n, ((i, site), value, payload) in enumerate(zip(sites, bad, payloads), 1):
    assert lines[i+1].startswith("if ") and lines[i+2].startswith("panic!(")
    cases.append({"position": n, "rust_panic_line": i+3, "payload": payload})
    # Preserve line numbers and evaluate the actual generated Min once even
    # for the bad value. Never replace the branch, panic, or expected operand.
    lines[i] = (site[1] + "{ let _min_original = " + site[3]
                + f'; eprintln!("min-check:{n}"); if std::env::var("RG_MINIMPCHECK").as_deref() == Ok("{n}") '
                + "{ " + value + " } else { _min_original } };\n")
main.write_text("".join(lines))
receipt.write_text(json.dumps(cases, indent=2) + "\n")
PY
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/assertion-mutant"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${opt[@]}")
  exe="$scratch/assertion-mutant/target/$profile/go2rust-output"
  for pos in 0 1 2 3 4 5 6; do
    base="$report/assertions-$profile-$pos"
    status=0
    timeout 15s env -i "PATH=$tools" "HOME=$home" "RG_MINIMPCHECK=$pos" "$exe" >"$base.stdout" 2>"$base.stderr" || status=$?
    printf '%s\n' "$status" >"$base.status"
  done
done
python3 -IB - "$report" <<'PY'
import json, re, sys
from pathlib import Path

report = Path(sys.argv[1])
cases = json.loads((report / "assertion-cases.json").read_bytes())
for profile in ("debug", "release"):
    for case in [{"position": 0}] + cases:
        pos = case["position"]
        base = report / f"assertions-{profile}-{pos}"
        stdout, stderr, status = (Path(str(base) + "." + ext).read_bytes()
                                  for ext in ("stdout", "stderr", "status"))
        assert not stdout, (base, stdout)
        marks = re.findall(rb"(?m)^min-check:([1-6])$", stderr)
        assert marks == [str(i).encode() for i in range(1, (pos or 6)+1)], (base, stderr)
        if pos == 0:
            assert status == b"0\n" and len(stderr.splitlines()) == 6, (base, status, stderr)
            continue
        assert status == b"101\n", (base, status, stderr)
        location = rb"panicked at [^\n]*minimp\.dir/main\.rs:" + str(case["rust_panic_line"]).encode() + rb":[0-9]+:"
        assert len(re.findall(location, stderr)) == 1, (base, stderr)
        assert case["payload"].encode() in stderr.splitlines(), (base, stderr)
PY
# The compiler's source pin includes the absence of a sibling .out.
# Check a scratch GOROOT so the installed originals are never altered.
shadow="$scratch/shadow-goroot"
shadow_src="$shadow/test/typeparam"
mkdir -p -- "$shadow_src"
for part in bin lib pkg src; do ln -s "$root/$part" "$shadow/$part"; done
cp -- "$root/test/typeparam/minimp.go" "$shadow_src/"
cp -R -- "$root/test/typeparam/minimp.dir" "$shadow_src/"
for kind in empty dangling; do
  file="$shadow_src/minimp.out"
  if [[ "$kind" == empty ]]; then : >"$file"; else ln -s absent.out "$file"; fi
  # The native verifier must reject the same inventory before copying sources.
  python3 -IB - "$shadow" "$scratch/native-rejected-$kind" >"$report/native-unexpected-out-$kind.log" <<'PY'
import json
from pathlib import Path
import runpy
import sys

root, dest = map(Path, sys.argv[1:])
rundir = Path("audits/official-go/rundir")
stage = runpy.run_path(str(rundir / "verify_rundir.py"))["stage"]
frozen = json.loads((rundir / "package-graphs.json").read_text())
dest.mkdir()
try:
    stage(root, dest, ["minimp"], frozen)
except ValueError as exc:
    assert str(exc) == "minimp: this cohort requires the expected-output sibling to be absent"
    assert not list(dest.iterdir()), list(dest.iterdir())
    print(exc)
else:
    raise AssertionError("native verifier admitted an unexpected minimp.out")
PY
  rejected="$scratch/rejected-output-$kind"
  status=0
  GOROOT="$shadow" "$cli" translate --source "$shadow_src" --official-rundir minimp --postprocess none --out "$rejected" >"$report/unexpected-out-$kind.stdout" 2>"$report/unexpected-out-$kind.stderr" || status=$?
  printf '%s\n' "$status" >"$report/unexpected-out-$kind.status"
  test "$status" -eq 2
  [[ ! -e "$rejected" && ! -L "$rejected" ]]
  test ! -s "$report/unexpected-out-$kind.stdout"
  printf '%s\n' '{"code":"official-rundir","path":"","line":0,"column":0,"detail":"unexpected expected-output sibling: minimp.out"}' | cmp -- - "$report/unexpected-out-$kind.stderr"
  rm -- "$file"
done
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
python3 -IB - "$format/generated/go2rust-float-profile.json" <<'PY'
import json
from pathlib import Path
import sys

profile = json.loads(Path(sys.argv[1]).read_text())
assert profile["go_profile"] == "go1.26.3-linux-amd64-v1", profile
assert not profile.get("test_only", False), profile
assert profile["adapters"].count("stock fmt.Sprintf bare %d mismatch for exact builtin binary64") == 1, profile
assert "production float formatting outside the explicitly listed adapters" in profile["exclusions"], profile
PY
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/format-generated"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$format/$profile.stdout" 2>"$format/$profile.stderr"
  cmp -- "$format/go.stdout" "$format/$profile.stdout"
  cmp -- "$format/go.stderr" "$format/$profile.stderr"
done
# A mismatch is valid fmt behavior, but it must not admit a graph that
# changes whether a Go call's effect occurs before an unordered trap.
for kind in string float64; do
  if [[ $kind == string ]]; then result='"abc"'; else result='-1.5'; fi
  for shape in direct helper; do
    name="order-$kind-$shape"
    src="$scratch/$name"; own="$report/$name"
    mkdir -- "$src" "$own"
    cp -- "$module/go.mod" "$src/go.mod"
    {
      printf 'package main\nimport "fmt"\nfunc f() %s { fmt.Println("called"); return %s }\n' "$kind" "$result"
      if [[ $shape == helper ]]; then
        printf 'func formatted() string { return fmt.Sprintf("%%d", f()) }\nfunc main(){ var d int; _ = 1/d + len(formatted()) }\n'
      else
        printf 'func main(){ var d int; _ = 1/d + len(fmt.Sprintf("%%d", f())) }\n'
      fi
    } >"$src/main.go"
    (cd "$src"; go build -p 1 -o "$scratch/go-$name" .)
    go_status=0; GOTRACEBACK=none "$scratch/go-$name" >"$own/go.stdout" 2>"$own/go.stderr" || go_status=$?
    printf '%s\n' "$go_status" >"$own/go.status"
    printf 'called\n' | cmp - "$own/go.stdout"
    printf 'panic: runtime error: integer divide by zero\n' | cmp - "$own/go.stderr"
    test "$go_status" = 2
    status=0
    rejected="$scratch/rust-$name"
    "$cli" translate --source "$src" --package . --tests omit --postprocess none --out "$rejected" >"$own/translate.stdout" 2>"$own/translate.stderr" || status=$?
    printf '%s\n' "$status" >"$own/translate.status"
    test "$status" = 2; test ! -s "$own/translate.stdout"
    [[ ! -e "$rejected" && ! -L "$rejected" ]]
    grep -Fq 'decimal format mismatch sibling expressions mix calls with potentially trapping operands' "$own/translate.stderr"
  done
done
src="$scratch/sequenced-format"
own="$report/sequenced-format"
mkdir -- "$src" "$own"
cp -- "$module/go.mod" "$src/go.mod"
cat >"$src/main.go" <<'GO'
package main
import "fmt"
func text() string { fmt.Println("string called"); return "abc" }
func number() float64 { fmt.Println("float called"); return -1.5 }
func formatted() string { return fmt.Sprintf("%d %d", text(), number()) }
func main(){ x := formatted(); var d = 2; fmt.Println(6/d); fmt.Println(x) }
GO
(cd "$src"; go build -p 1 -o "$scratch/go-sequenced-format" .)
"$scratch/go-sequenced-format" >"$own/go.stdout" 2>"$own/go.stderr"
printf 'string called\nfloat called\n3\n%%!d(string=abc) %%!d(float64=-1.5)\n' | cmp - "$own/go.stdout"
"$cli" translate --source "$src" --package . --tests omit --postprocess none --out "$scratch/rust-sequenced-format"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$scratch/rust-sequenced-format"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$own/$profile.stdout" 2>"$own/$profile.stderr"
  cmp -- "$own/go.stdout" "$own/$profile.stdout"
  cmp -- "$own/go.stderr" "$own/$profile.stderr"
done

printf 'Tested commit: %s\nTested tree: %s\n' "$(git rev-parse HEAD)" "$(git rev-parse HEAD^{tree})" >"$report/PROVENANCE.txt"
(cd "$report"; find . -type f -print0 | sort -z | xargs -0 sha256sum) >"$scratch/SHA256SUMS"
mv -- "$scratch/SHA256SUMS" "$report/"
