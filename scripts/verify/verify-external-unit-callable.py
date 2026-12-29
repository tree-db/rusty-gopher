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
PAIR_FIXTURE = "next_mul_test.go"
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
PAIR_STOCK_RED = dict(STOCK_RED, line=934, column=13,
                      detail="non-scalar or named type: func(x uint, y uint) (hi uint, lo uint)")
PAIR_RED = dict(PAIR_STOCK_RED, path=str(OWNER / PAIR_FIXTURE), line=10, column=11,
                detail="non-scalar or named type: func(uint64, uint64) (uint64, uint64)")
PAIR_ROOTS = Counter(("TestPrivateTwoInputTuple", "TestPairUint32", "TestPairUint64", "TestPairWord", "Example"))
PAIR_WIDTHS = (("Uint32", "uint32"), ("Uint64", "uint64"), ("Word", "uint"))
PAIR_ORDER = [f"pair-{name}-{event}" for name, _ in PAIR_WIDTHS
              for _ in range(3) for event in ("first", "second", "invoke")]
PAIR_SOURCE = '''package bits_test

import (
	"fmt"
	. "math/bits"
	"testing"
)

func TestPrivateTwoInputTuple(t *testing.T) {
	check := func(f func(uint64, uint64) (uint64, uint64), x, y uint64) {
		hi, lo := f(x, y)
		if hi != 1 || lo != 0 {
			t.Errorf("want 1 0, got %d %d", hi, lo)
		}
	}
	check(Mul64, 1<<63, 2)
}

func Example() {
	fmt.Println(uint(1))
	// Output: 1
}
'''
PAIR_TEMPLATE = '''
func arg$NAME(marker string, n $TYPE) $TYPE {
	println(marker)
	return n
}

func pair$NAME(x, y $TYPE) (hi, lo $TYPE) {
	println("pair-$NAME-invoke")
	return x - y, y
}

func TestPair$NAME(t *testing.T) {
	check := func(msg string, f func($TYPE, $TYPE) ($TYPE, $TYPE), x, y, wantHi, wantLo $TYPE) {
		hi, lo := f(arg$NAME("pair-$NAME-first", x), arg$NAME("pair-$NAME-second", y))
		if hi != wantHi || lo != wantLo {
			t.Errorf("%s: got %d %d; want %d %d", msg, hi, lo, wantHi, wantLo)
		}
	}
	check("direct", pair$NAME, 17, 4, 13, 4)
	check("reverse operands", pair$NAME, 4, 17, ^$TYPE(0) - 12, 17)
	check("reverse forwarding", func(x, y $TYPE) ($TYPE, $TYPE) {
		return pair$NAME(y, x)
	}, 17, 4, ^$TYPE(0) - 12, 17)
}
'''


def translate(compiler, stock, out, env, refusal=None, *, fixture=FIXTURE):
    result = run([compiler, "translate", "--source", stock, "--stock-stdlib",
                  "--package", "./math/bits", "--tests", "unit-examples",
                  "--append-profile", PROFILE, "--postprocess", "none", "--out", out],
                 env, status=2 if refusal else 0)
    if refusal:
        assert not out.exists() and not out.is_symlink() and not result.stdout, result
        assert json.loads(result.stderr) == refusal, result
        print(result.stderr.strip())
    else:
        assert (out / "src/ported/math/bits" / fixture.replace(".go", ".rs")).is_file()


def traces(text, order):
    markers = "|".join(re.escape(marker) for marker in dict.fromkeys(order))
    return re.findall(rf"^(?:test \S+ \.\.\. )?({markers})$", text, re.MULTILINE)


def runs_native(go, env, *, roots=ROOTS, order=ORDER, failure=None):
    result = run([go, "test", "-p", "1", "-count=1", "-buildvcs=false", "-v", "math/bits"], env,
                 status=1 if failure else 0)
    print(result.stdout, end="")
    assert traces(result.stdout + result.stderr, order) == order, result
    ok = Counter(re.findall(r"^--- PASS: (\w+) ", result.stdout, re.MULTILINE))
    failed = Counter(re.findall(r"^--- FAIL: (\w+) ", result.stdout, re.MULTILINE))
    if failure:
        name, detail = failure
        assert failed == Counter((name,)) and ok == roots - failed, result
        assert detail in result.stdout, result
    else:
        assert ok == roots and not failed, result


def runs_rust(product, env, *, roots=ROOTS, order=ORDER, failure=None):
    for profile in ([], ["--release"]):
        result = run(["cargo", "test", "--lib", "--offline", "--locked", *profile,
                      "--", "--nocapture", "--test-threads=1"], env, cwd=product,
                      status=101 if failure else 0)
        print(result.stdout, end="")
        output = result.stdout + result.stderr
        assert traces(output, order) == order, result
        verdicts = re.findall(r"^test \S+::g_(\w+) \.\.\. (?:[\w-]+\n)*(ok|FAILED)$",
                              result.stdout, re.MULTILINE)
        ok = Counter(name for name, status in verdicts if status == "ok")
        failed = Counter(name for name, status in verdicts if status == "FAILED")
        if failure:
            name, detail = failure
            assert failed == Counter((name,)) and ok == roots - failed, result
            assert detail in output, result
            print(detail)
        else:
            assert ok == roots and not failed, result


def qualify_pair(compiler, baseline, private, work, go, env, rust_env):
    test = private / "src" / OWNER / PAIR_FIXTURE
    source = PAIR_SOURCE + "".join(PAIR_TEMPLATE.replace("$NAME", name).replace("$TYPE", word)
                                   for name, word in PAIR_WIDTHS)
    options = dict(roots=PAIR_ROOTS, order=PAIR_ORDER)
    test.write_text(source)
    runs_native(go, env, **options)
    if baseline:
        translate(baseline, private / "src", work / "pair-red", env, PAIR_RED)
    translate(compiler, private / "src", work / "pair", env, fixture=PAIR_FIXTURE)
    runs_rust(work / "pair", rust_env, **options)

    # Check the generated alias uses the two-input ABI at every width.
    aliased = source
    for name, word in PAIR_WIDTHS:
        formal = f"func({word}, {word}) ({word}, {word})"
        aliased = aliased.replace("f " + formal, "f Operation" + name)
        aliased += f"\ntype Scalar{name} = {word}\n"
        aliased += f"type Operation{name} = " + formal.replace(word, "Scalar" + name) + "\n"
    test.write_text(aliased)
    runs_native(go, env, **options)
    translate(compiler, private / "src", work / "pair-alias", env, fixture=PAIR_FIXTURE)
    runs_rust(work / "pair-alias", rust_env, **options)

    check = 'check("direct", pairUint32, 17, 4, 13, 4)'
    test.write_text(replace(source, check, check.replace("13, 4)", "12, 4)")))
    wrong = ("TestPairUint32", "direct: got 13 4; want 12 4")
    runs_native(go, env, **options, failure=wrong)
    translate(compiler, private / "src", work / "pair-wrong", env, fixture=PAIR_FIXTURE)
    runs_rust(work / "pair-wrong", rust_env, **options, failure=wrong)

    # Ensure the oracle notices loss of the checked forwarding permutation.
    swapped = ("TestPairUint32", "reverse forwarding: got 13 4; want 4294967283 17")
    test.write_text(replace(source, "return pairUint32(y, x)", "return pairUint32(x, y)"))
    runs_native(go, env, **options, failure=swapped)
    test.write_text(source)
    output = work / "pair-injected-swap"
    translate(compiler, private / "src", output, env, fixture=PAIR_FIXTURE)
    rust = output / "src/ported/math/bits" / PAIR_FIXTURE.replace(".go", ".rs")
    rust.write_text(replace(rust.read_text(), "g_pairUint32(_g_callable_1, _g_callable_0)",
                            "g_pairUint32(_g_callable_0, _g_callable_1)"))
    runs_rust(output, rust_env, **options, failure=swapped)

    formal = "func(uint32, uint32) (uint32, uint32)"
    arity_four = "func(uint32, uint32, uint32, uint32) (uint32, uint32)"
    call = 'hi, lo := f(argUint32("pair-Uint32-first", x), argUint32("pair-Uint32-second", y))'
    negative_line = source[:source.index("\tcheck := func(msg string, f " + formal)].count("\n") + 1
    refused_formal = dict(PAIR_RED, line=negative_line, detail=f"non-scalar or named type: {formal}")
    capture = replace(source, check, "outside := uint32(4)\n\t" + check)
    escape = replace(source, check, "escape := check\n\t" + check.replace("check(", "escape("))
    escape_line = escape[:escape.index("escape := check")].count("\n") + 1
    four = replace(source, formal, arity_four)
    four = replace(four, call, call[:-1] + ", 0, 0)")
    four = replace(four, "func(x, y uint32) (uint32, uint32)", "func(x, y, z, w uint32) (uint32, uint32)")
    four = four.replace("pairUint32,", "pairUint32Four,")
    four += "\nfunc pairUint32Four(x, y, z, w uint32) (uint32, uint32) { return pairUint32(x, y) }\n"
    method = replace(source, check, check.replace("pairUint32", "pairReceiver(0).pair")) + """
type pairReceiver uint32
func (pairReceiver) pair(x, y uint32) (uint32, uint32) { return x, y }
"""
    controls = (
        ("pair-nil", replace(source, check, check.replace("pairUint32", "nil")), refused_formal),
        ("pair-method", method, refused_formal),
        ("pair-shadow", replace(source, check, "{ pairUint32 := pairUint32; " + check + " }"), refused_formal),
        ("pair-mutation", replace(source, call, call + "\n\t\tf = pairUint32"), refused_formal),
        ("pair-capture", replace(capture, "return pairUint32(y, x)", "return pairUint32(outside, x)"), refused_formal),
        ("pair-escape", escape, dict(PAIR_RED, line=escape_line, column=12,
                                     detail="local inline closure can only be called directly")),
        ("pair-arity", four, dict(refused_formal, detail=f"non-scalar or named type: {arity_four}")),
    )
    for name, edited, refusal in controls:
        test.write_text(edited)
        discovered = run([go, "test", "-p", "1", "-count=1", "-buildvcs=false", "-list", ".", "math/bits"], env)
        assert Counter(re.findall(r"^(Test\w+|Example)$", discovered.stdout, re.MULTILINE)) == PAIR_ROOTS
        translate(compiler, private / "src", work / name, env, refusal)
    test.unlink()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=lambda path: Path(path).resolve(strict=True))
    parser.add_argument("--baseline", type=lambda path: Path(path).resolve(strict=True),
                        help="compiler before three-input callback support")
    parser.add_argument("--pair-baseline", type=lambda path: Path(path).resolve(strict=True),
                        help="compiler with overflow support before two-input callbacks")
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
    if args.pair_baseline:
        with tempfile.TemporaryDirectory(prefix="rg-pair-baseline-") as temp:
            translate(args.pair_baseline, sdk / "src", Path(temp) / "stock", env, PAIR_STOCK_RED)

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
        failure = ("TestWordCallable", BAD_EXPECTATION)
        runs_native(go, native_env, failure=failure)
        translate(args.compiler, private / "src", work / "wrong", native_env)
        runs_rust(work / "wrong", rust_env, failure=failure)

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
        qualify_pair(args.compiler, args.pair_baseline, private, work, go, native_env, rust_env)
        assert hashes(pkg) == retained
    assert hashes(baseline_stock) == input_hashes


if __name__ == "__main__":
    main()
