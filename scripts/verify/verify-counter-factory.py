#!/usr/bin/env python3
"""Replay the pinned upstream Closures example and qualification controls.

Usage: verify-counter-factory.py /path/to/go2rust /path/to/gobyexample [--go-only]
Requires Go 1.26.3 Linux/amd64 v1. Native replay needs Rust 1.93.1 and a
host C linker; its PATH has no Go and the source module is already gone.
"""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


FEATURE = "stateful counter factories"
SCOPE = "stateful counter factory requires straight-line local"
UPSTREAM_SHA = "0f2810ab24f1db02e2492105409e75c035fee4f75fd11416cc7d86a5ce997b66"
FACTORIES = """
func makeNext() func() int {
	n := 9223372036854775806
	return func() int { n += 2; return n }
}
func lower() func() int {
	n := -9223372036854775808
	return func() int { n--; return n }
}
func sub() func() int {
	n := 0
	return func() int { n -= -3; return n }
}
"""


def run(argv, cwd, env, expected=0):
    proc = subprocess.run(argv, cwd=cwd, env=env, capture_output=True, timeout=90)
    if proc.returncode != expected:
        raise AssertionError((argv, proc.returncode, proc.stdout, proc.stderr))
    return proc


def stable_env():
    env = dict(os.environ, GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", CGO_ENABLED="0", GOFLAGS="", GOEXPERIMENT="",
               GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local", GOMAXPROCS="1",
               CARGO_NET_OFFLINE="true")
    for name in ("GODEBUG", "GOCOMPILEDEBUG", "CARGO_TARGET_DIR", "RUSTC", "RUSTDOC",
                 "RUSTFLAGS", "CARGO_HOME", "RUSTUP_HOME", "RUSTC_WRAPPER",
                 "RUSTC_WORKSPACE_WRAPPER", "CARGO_ENCODED_RUSTFLAGS",
                 "CARGO_BUILD_TARGET", "RUSTDOCFLAGS"):
        env.pop(name, None)
    return env


def rust_without_go(base, env):
    if run(["rustc", "--version"], base, env).stdout.split()[1] != b"1.93.1":
        raise AssertionError("qualification requires rustc 1.93.1")
    sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], base, env).stdout.strip())) / "bin"
    bin_dir, home = base / "rust-tools", base / "rust-home"
    bin_dir.mkdir()
    home.mkdir()
    for tool in ("cargo", "rustc", "rustdoc"):
        (bin_dir / tool).symlink_to((sysroot / tool).resolve(strict=True))
    for tool in ("cc", "gcc", "as", "ar", "ld"):
        found = shutil.which(tool)
        if not found:
            raise AssertionError(f"missing required linker tool: {tool}")
        (bin_dir / tool).symlink_to(Path(found).resolve(strict=True))
    rust_env = dict(env, PATH=str(bin_dir), HOME=str(home), RUSTFLAGS="-Awarnings")
    rust_env.pop("GOROOT", None)
    if shutil.which("go", path=rust_env["PATH"]) is not None:
        raise AssertionError("Go leaked into native Rust replay")
    return rust_env


def go(src):
    return src.encode()


def program(body, extra=""):
    return go(f'package main\nimport "fmt"\n{FACTORIES}{extra}\nfunc main() {{\n{body}\n}}\n')


def check_manifest(src, out, sources):
    manifest = json.loads((out / "go2rust-manifest.json").read_text())
    entries = {row["go"]: row for row in manifest["files"]}
    assert len(entries) == len(manifest["files"]) and set(entries) == set(sources)
    for filename, value in sources.items():
        entry = entries[filename]
        assert entry["role"] == "production"
        assert entry["sha256"] == hashlib.sha256(value).hexdigest()
        assert (out / entry["rust"]).is_file()
    symbols = ("g_intSeq",) if "closures.go" in sources else ("g_makeNext", "g_lower", "g_sub")
    lines = [line for path in (out / "src").rglob("*.rs") for line in path.read_text().splitlines()]
    for symbol in symbols:
        assert any(line.startswith(f"pub(crate) fn {symbol}(") for line in lines)
        assert any(line.startswith("pub(crate) use ") and symbol in line for line in lines)
        assert not any(line.startswith(("pub fn ", "pub use ")) and symbol in line for line in lines)
    shutil.rmtree(src)


def main():
    go_only = len(sys.argv) == 4 and sys.argv[3] == "--go-only"
    if len(sys.argv) != 3 and not go_only:
        raise SystemExit(__doc__)
    binary, upstream = (Path(arg).resolve() for arg in sys.argv[1:3])
    original = (upstream / "examples/closures/closures.go").read_bytes()
    if hashlib.sha256(original).hexdigest() != UPSTREAM_SHA:
        raise AssertionError("unexpected upstream Closures source")
    env = stable_env()
    if run(["go", "env", "GOVERSION"], Path.cwd(), env).stdout.strip() != b"go1.26.3":
        raise AssertionError("qualification requires Go 1.26.3")

    control = {
        "a_factories.go": go("package main\n" + FACTORIES),
        "b_ordinary.go": go("package main\nfunc len(s string) int { return 77 }\n"),
        "z_main.go": go('''package main
import report "fmt"
func main() {
	orig := ((makeNext))()
	alias := (orig)
	independent := makeNext()
	(report.Println)((orig)(),alias(),independent(),orig())
	alias()
	value := orig()
	report.Println(value)
	_ = orig()
	value = orig()
	report.Println("rebound", value)
	d := lower()
	s := sub()
	report.Println(d(),s(),d(),s())
	{ orig := 4; report.Println(orig) }
	report.Println((len)("ordinary shadow"))
}
'''),
    }
    positives = {
        "upstream": ({"closures.go": original}, b"1\n2\n3\n1\n"),
        "aliases_wrap_assign_clash": (control, (
            b"-9223372036854775808 -9223372036854775806 -9223372036854775808 -9223372036854775804\n"
            b"-9223372036854775800\nrebound -9223372036854775796\n9223372036854775807 3 9223372036854775806 6\n4\n77\n"
        )),
    }

    bad = {}
    def refusal(name, source, reason=SCOPE):
        bad[name] = ({"z_main.go": source}, "z_main.go", reason, "omit", None)

    refusal("rebind", program("f := makeNext(); a := f; f = a; fmt.Println(f())"))
    refusal("callback", program("f := makeNext(); use(f); fmt.Println(f())", "func use(f func() int){}"))
    refusal("nested_capture", program("f := makeNext(); relay := func() int {return f()}; fmt.Println(relay())"))
    refusal("effectful_print", program("f := makeNext(); fmt.Println(f(),side())", "func side() int {return 73}"))
    refusal("float_print", program("f := makeNext(); fmt.Println(f(),1.25)"))
    refusal("global_escape", program("f := makeNext(); fmt.Println(f())", "var escaped = makeNext()"))
    refusal("generic_consumer", program("relay[int](); fmt.Println(0)", "func relay[T any]() { f := makeNext(); fmt.Println(f()) }"))
    refusal("method_consumer", program("var r receiver; r.relay(); fmt.Println(0)", """
type receiver struct{}
func (r receiver) relay() { f := makeNext(); fmt.Println(f()) }
"""))
    refusal("promoted_print", program("f := makeNext(); var p promoted; p.Println(f()); fmt.Println(0)", """
type fakePrinter struct{}
func (fakePrinter) Println(v int) {}
type promoted struct{fakePrinter}
"""))
    refusal("interface_assignment", program("f := makeNext(); var value any; value = f(); fmt.Println(value)"))
    refusal("arbitrary_factory_body", program("f := makeNext(); fmt.Println(f())").replace(
        b"n += 2; return n", b"n += 2; fmt.Println(n); return n"), "non-scalar or named type: func() int")
    bad["exported_library"] = ({"counter.go": go("package counter\n" + FACTORIES.replace("makeNext", "MakeNext"))},
                               "counter.go", "stateful counter factory must be unexported", "omit", None)
    bad["factory_in_test_context"] = ({
        "z_main.go": program("fmt.Println(0)"),
        "counter_test.go": go('''package main
import "testing"
func TestCounter(t *testing.T) { f := makeNext(); if f() == 0 { t.Fatal("zero") } }
'''),
    }, "counter_test.go", SCOPE, "include", "TestCounter")

    def early_refusal(name, helper, reason, guard_oracle=None):
        sources = {"a_earlier.go": go("package main\n" + helper), "z_main.go": program("f := makeNext(); fmt.Println(f())")}
        if guard_oracle is not None:
            sources["a_earlier_test.go"] = go('''package main
import "testing"
func TestGoOrder(t *testing.T) {
	b := []byte{0}
	defer func() {
		if v := recover(); v == nil || b[0] != 7 { t.Fatalf("panic=%v mutation=%d", v, b[0]) }
	}()
	earlier(0,b)
}
''')
        bad[name] = (sources, "a_earlier.go", reason, "omit", guard_oracle)

    early_refusal("early_grouped_len", "func earlier(s string) int { return ((len))(s) }",
                  f"parenthesized builtin is not lowered with {FEATURE}: len")
    early_refusal("early_grouped_cap", "func earlier(b []byte) int { return (cap)(b) }",
                  f"parenthesized builtin is not lowered with {FEATURE}: cap")
    early_refusal("early_dynamic_cap", "func earlier(s string) int { return cap([]byte(s)) }",
                  f"dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using {FEATURE}")
    early_refusal("early_trap_before_call", """
func poke(b []byte) int { b[0] = 7; return 3 }
func earlier(n int, b []byte) int { return 10/n + poke(b) }
""", f"{FEATURE} graph mixes calls with potentially trapping operands", "TestGoOrder")
    early_refusal("early_call_before_trap", """
func poke(b []byte) int { b[0] = 7; return 3 }
func pair(a int, b int) int { return a+b }
func earlier(n int, b []byte) int { return pair(poke(b),10/n) }
""", f"{FEATURE} graph mixes calls with potentially trapping operands", "TestGoOrder")

    with tempfile.TemporaryDirectory(prefix="counter-factory-") as tmp:
        work = Path(tmp)
        rust_env = None if go_only else rust_without_go(work, env)
        fixtures = [(name, sources, want, None) for name, (sources, want) in positives.items()]
        fixtures += [(name, files, None, (path, reason, mode, oracle)) for name, (files, path, reason, mode, oracle) in bad.items()]
        for name, files, want, refuse in fixtures:
            base = work / name
            src, out = base / "go", base / "rust"
            src.mkdir(parents=True)
            (src / "go.mod").write_text(f"module example.invalid/counter/{name}\n\ngo 1.26.3\n")
            for filename, value in files.items():
                (src / filename).write_bytes(value)
            mode = "omit" if refuse is None else refuse[2]
            translate = [str(binary), "translate", "--source", str(src), "--package", ".",
                         "--tests", mode, "--postprocess", "none", "--out", str(out)]
            if refuse is not None:
                path, reason, _, oracle = refuse
                run(["go", "build", "-buildvcs=false", "-o", str(base / "go-reference"), "."], src, env)
                if oracle is not None:
                    run(["go", "test", "-run", f"^{oracle}$", "-count=1", "."], src, env)
                if go_only:
                    continue
                proc = run(translate, base, env, expected=2)
                diagnostic = json.loads(proc.stderr)
                assert diagnostic["code"] == "unsupported" and diagnostic["path"] == path, diagnostic
                assert reason in diagnostic["detail"], diagnostic
                assert not os.path.lexists(out)
                continue
            result = run(["go", "run", "-buildvcs=false", "."], src, env)
            assert (result.stdout, result.stderr) == (want, b""), (name, result, want)
            if go_only:
                continue
            run(translate, base, env)
            check_manifest(src, out, files)
            assert rust_env is not None
            for flags in ([], ["--release"]):
                result_rs = run(["cargo", "run", "--quiet", "--offline", "--locked", *flags], out, rust_env)
                assert (result_rs.stdout, result_rs.stderr) == (want, b""), (name, flags, result_rs, want)
    if go_only:
        print(f"PASS: {len(positives)} Go stdout oracles; {len(bad)} Go-valid negatives, including recovered order witnesses")
    else:
        print(f"PASS: {len(positives)} Go-free Rust debug and release exact stdout replays; {len(bad)} explicit valid-Go refusals")


if __name__ == "__main__":
    main()
