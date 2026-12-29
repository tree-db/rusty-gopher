#!/usr/bin/env python3
"""Check local callable dispatch and reporting in the stock external unit lane."""

import argparse
from collections import Counter
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


SIZEOF_VERIFIER = Path(__file__).with_name("verify-external-unit-sizeof.py")
helpers = runpy.run_path(str(SIZEOF_VERIFIER))
hashes = helpers["hashes"]
replace = helpers["replace"]
run = helpers["run"]
rust_environment = helpers["rust_environment"]

OWNER = Path("math/bits")
FIXTURE = "unit_callable_test.go"
PROFILE = "go1.26.3-linux-amd64-v1-heap"
ROOTS = Counter(("TestWordCallable", "TestUint32Callable", "TestUint64Callable", "Example"))
ORDER = ["first", "second", "third", "invoke"]
BAD_EXPECTATION = "ordered add: got 0 1; want 0 0"
CALL = 'verify("ordered add", observedAdd, observedArg("first", max), observedArg("second", 0), observedArg("third", 1), 0, 1)'
STOCK_RED = {"code": "unsupported", "path": str(OWNER / "bits_test.go"),
             "line": 716, "column": 10,
             "detail": "non-scalar or named type: func(x uint, y uint, c uint) (z uint, cout uint)"}
PILOT_RED = dict(STOCK_RED, path=str(OWNER / FIXTURE), line=20, column=12,
                 detail="non-scalar or named type: func(uint, uint, uint) (z uint, cout uint)")


def translate(compiler, stock, out, env, refusal=None):
    result = run([compiler, "translate", "--source", stock, "--stock-stdlib",
                  "--package", "./math/bits", "--tests", "unit-examples",
                  "--append-profile", PROFILE, "--postprocess", "none", "--out", out],
                 env, status=2 if refusal else 0)
    if refusal:
        assert not out.exists() and not out.is_symlink() and not result.stdout, result
        assert json.loads(result.stderr) == refusal, result
        print(result.stderr.strip())
    else:
        assert (out / "src/ported/math/bits/unit_callable_test.rs").is_file()


def traces(text):
    return re.findall(r"^(?:test \S+ \.\.\. )?(first|second|third|invoke)$", text, re.MULTILINE)


def runs_native(go, env, *, fail=False):
    result = run([go, "test", "-p", "1", "-count=1", "-buildvcs=false", "-v", "math/bits"], env,
                 status=1 if fail else 0)
    print(result.stdout, end="")
    assert traces(result.stdout + result.stderr) == ORDER, result
    ok = Counter(re.findall(r"^--- PASS: (\w+) ", result.stdout, re.MULTILINE))
    if fail:
        assert ok == ROOTS - Counter(("TestWordCallable",)), result
        assert "--- FAIL: TestWordCallable " in result.stdout and BAD_EXPECTATION in result.stdout, result
    else:
        assert ok == ROOTS, result


def runs_rust(product, env, *, fail=False):
    for profile in ([], ["--release"]):
        result = run(["cargo", "test", "--lib", "--offline", "--locked", *profile,
                      "--", "--nocapture", "--test-threads=1"], env, cwd=product,
                     status=101 if fail else 0)
        print(result.stdout, end="")
        output = result.stdout + result.stderr
        assert traces(output) == ORDER, result
        verdicts = re.findall(r"^test \S+::g_(\w+) \.\.\. (?:(?:first\nsecond\nthird\ninvoke)\n)?(ok|FAILED)$",
                              result.stdout, re.MULTILINE)
        ok = Counter(name for name, status in verdicts if status == "ok")
        if fail:
            assert ok == ROOTS - Counter(("TestWordCallable",)), result
            assert Counter(name for name, status in verdicts if status == "FAILED") == Counter(("TestWordCallable",)), result
            assert BAD_EXPECTATION in output, result
            print(BAD_EXPECTATION)
        else:
            assert ok == ROOTS, result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=lambda path: Path(path).resolve(strict=True))
    parser.add_argument("--baseline", type=lambda path: Path(path).resolve(strict=True))
    args = parser.parse_args()
    env = os.environ.copy()
    for key in ("GOFLAGS", "GOEXPERIMENT", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(key, None)
    env.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1")
    go = shutil.which("go")
    assert go and run([go, "version"], env).stdout.split()[2:] == ["go1.26.3", "linux/amd64"]
    assert run(["rustc", "--version"], env).stdout.split()[1] == "1.93.1"
    assert run(["cargo", "--version"], env).stdout.split()[1] == "1.93.1"
    sdk = Path(run([go, "env", "GOROOT"], env).stdout.strip()).resolve(strict=True)
    assert (sdk / "test/recover2.go").is_file()
    baseline_stock = sdk / "src" / OWNER
    input_hashes = hashes(baseline_stock)
    fixture = Path(__file__).resolve().parents[2] / "oracle" / "rebuilt-layout" / (FIXTURE + ".in")
    original = fixture.read_text()
    if args.baseline:
        with tempfile.TemporaryDirectory(prefix="rg-callable-baseline-") as temp:
            translate(args.baseline, sdk / "src", Path(temp) / "stock", env, STOCK_RED)

    with tempfile.TemporaryDirectory(prefix="rg-external-unit-callable-") as temp:
        work = Path(temp).resolve()
        private = work / "go"
        run(["cp", "-a", "--reflink=auto", "--", sdk, private], env)
        pkg = private / "src" / OWNER
        assert pkg.resolve(strict=True) == pkg
        pkg.chmod(pkg.stat().st_mode | 0o700)
        removed = ("bits_test.go", "example_test.go", "example_math_test.go")
        for name in removed:
            (pkg / name).unlink()
        retained = {name: digest for name, digest in input_hashes.items() if name not in removed}
        assert hashes(pkg) == retained
        test = pkg / FIXTURE
        test.write_text(original)
        native_env = dict(env, GOROOT=str(private))
        runs_native(go, native_env)
        if args.baseline:
            translate(args.baseline, private / "src", work / "pilot-red", native_env, PILOT_RED)
        translate(args.compiler, private / "src", work / "good", native_env)
        translate(args.compiler, private / "src", work / "repeat", native_env)
        run(["diff", "-rq", "--", work / "good", work / "repeat"], native_env)
        rust_env = rust_environment(work, env)
        runs_rust(work / "good", rust_env)

        # Exercise the first and subsequent slots, pair assignment, label,
        # wrapper, target, and a function alias through actual Rust emission.
        widths = {"uint": "Word", "uint32": "Word32", "uint64": "Word64"}
        aliases = re.sub(r"\buint(?:32|64)?\b(?!\()", lambda m: widths[m[0]], original)
        aliases = aliases.replace("msg string", "msg Label")
        aliases = replace(aliases, "f func(Word, Word, Word) (z, cout Word)", "f Operation")
        aliases += """
type Label = string
type Width = uint
type Word = Width
type Word32 = uint32
type Word64 = uint64
type Operation = func(Word, Word, Word) (Word, Word)
"""
        test.write_text(aliases)
        runs_native(go, native_env)
        translate(args.compiler, private / "src", work / "aliases", native_env)
        runs_rust(work / "aliases", rust_env)

        # No Sizeof expression is needed to authenticate either external
        # file. Split the target from its consumer and keep an unrelated
        # test file outside the strict proof limit.
        start = original.index("func observedAdd(")
        end = original.index("func TestWordCallable(", start)
        other = pkg / "target_test.go"
        other.write_text('package bits_test\nimport . "math/bits"\n' + original[start:end])
        test.write_text(original[:start] + original[end:])
        spare = pkg / "spare_test.go"
        spare.write_text("package bits_test\n//" + "x" * (1 << 20))
        runs_native(go, native_env)
        translate(args.compiler, private / "src", work / "split", native_env)
        runs_rust(work / "split", rust_env)
        # The same oversized file becomes mandatory when the target
        # depends on a value from it, even without a signature reference.
        spare.write_text("package bits_test\nfunc delta() uint { return 0 }\n//" + "x" * (1 << 20))
        other.write_text(replace(other.read_text(), "Add(x, y, c)", "Add(x + delta(), y, c)"))
        runs_native(go, native_env)
        # Splitting out observedAdd removed five lines from this file.
        translate(args.compiler, private / "src", work / "missing-body", native_env,
                  dict(PILOT_RED, line=PILOT_RED["line"] - original[start:end].count("\n")))
        other.unlink()
        spare.unlink()

        # The variable declarations alone do not explain the values folded
        # into callback arguments. Each initializer uses a separate source.
        ordinary = 'verify("ordinary borrow", Sub, 0, 1, 0, max, 1)'
        test.write_text(replace(original, ordinary, ordinary.replace("Sub, 0,", "Sub, table[0].word,")))
        other.write_text("""package bits_test
type row = struct{ word uint }
var table [2]row
func init() {
    table[0] = row{tableSeed}
    for i:=1;i<len(table);i++ { table[i].word = uint(i) }
}
""")

        def folded(name, seed):
            spare.write_text(seed)
            runs_native(go, native_env)
            translate(args.compiler, private / "src", work / name, native_env)
            runs_rust(work / name, rust_env)
            spare.write_text(seed + "//" + "x" * (1 << 20))
            runs_native(go, native_env)
            translate(args.compiler, private / "src", work / (name + "-missing"), native_env, PILOT_RED)

        folded("table", "package bits_test\nconst tableSeed uint = 0\n")
        # The rebuilt variant does not admit this strings import. Exercise
        # the external-only variant in the private SDK.
        export = pkg / "export_test.go"
        export.rename(work / export.name)
        test.write_text(replace(original, '"ordinary borrow"', "repeated"))
        other.write_text("""package bits_test
import s "strings"
var many string
var repeated string
func init() {
    const special = repeatText
    var b s.Builder
    for i := 0; b.Len() < 8; i++ {
        if i%3 == 0 { b.WriteString(special) } else { b.WriteString("abc") }
    }
    many = b.String()
    repeated = s.Repeat(special,8/len(special))
}
""")
        folded("strings", 'package bits_test\nconst repeatText = "s"\n')
        (work / export.name).rename(export)
        other.unlink()
        spare.unlink()

        test.write_text(replace(original, CALL, CALL[:-2] + "0)"))
        runs_native(go, native_env, fail=True)
        translate(args.compiler, private / "src", work / "wrong", native_env)
        runs_rust(work / "wrong", rust_env, fail=True)

        formal_call = "got, high := f(x, y, c)"
        controls = {
            "nil": replace(original, CALL, CALL.replace("observedAdd", "nil")),
            "unbounded": replace(original, CALL,
                                 "pick := observedAdd\n\tif max != 0 { pick = Sub }\n\t" +
                                 CALL.replace("observedAdd", "pick")),
            "mutated-formal": original.replace(formal_call, formal_call + "\n\t\tf = observedAdd", 1),
            "capture-in-wrapper": replace(original, "return Sub(y, x, c)", "return Sub(y, x, max)"),
            "captured-local": original.replace(formal_call, formal_call + "\n\t\tcarry = outside", 1).replace(
                "func TestWordCallable(t *testing.T) {", "func TestWordCallable(t *testing.T) {\n\toutside := uint(7)", 1),
            "defer": replace(original, CALL, "defer " + CALL),
            "async": replace(original, CALL, "go " + CALL),
        }
        for name, src in controls.items():
            assert src != original, name
            test.write_text(src)
            discovered = run([go, "test", "-p", "1", "-count=1", "-buildvcs=false", "-list", ".", "math/bits"],
                             native_env)
            assert Counter(re.findall(r"^(Test\w+|Example)$", discovered.stdout, re.MULTILINE)) == ROOTS
            refusal = dict(PILOT_RED, line=PILOT_RED["line"] + int(name == "captured-local"))
            translate(args.compiler, private / "src", work / name, native_env, refusal)
        test.unlink()
        assert hashes(pkg) == retained
    assert hashes(baseline_stock) == input_hashes


if __name__ == "__main__":
    main()
