#!/usr/bin/env python3
"""Selected unchanged scanner words Example and scoped runtime parity."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
helpers = runpy.run_path(str(HERE / "verify.py"))
require, sha, run, module, counterpart, translate, cargo_program = (
    helpers[n] for n in ("require", "sha", "run", "module", "counterpart", "translate", "cargo_program")
)
WORDS = "ExampleScanner_words"
ERROR = "Example_errorOutput"
ERR_BYTES = b"reading input: bufio.Scanner: token too long\n"
EXPECT = b"alpha\nbeta\n\xff\nlast\nfalse\n\xe2\x80\x8bword\xef\xbb\xbftail\xe2\x80\nfalse\nafter\nwhitespace\nfalse\ntrue\n"


def exact_test(binary, work, empty, function, stderr=b""):
    listed = run([binary, "--list", "--format", "terse"], work, empty)
    goal = function.lower().replace("_", "")
    found = [s[:-6] for s in listed.stdout.decode().splitlines() if s.endswith(": test")
             and s[:-6].rsplit("::", 1)[-1].lower().replace("_", "").endswith(goal)]
    require(len(found) == 1, f"expected one {function} Rust test, found {found}")
    run_native = run([binary, "--exact", found[0], "--nocapture", "--test-threads=1"], work, empty)
    require(b"1 passed; 0 failed" in run_native.stdout and run_native.stderr == stderr,
            f"{function}: Rust runtime receipt differs: {run_native.stdout!r}, {run_native.stderr!r}")
    return found[0]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    opts = parser.parse_args()
    cli, out = opts.compiler.resolve(strict=True), opts.fresh_output.absolute()
    out.mkdir()
    for d in ("empty-path", "tmp"):
        (out / d).mkdir()
    empty = {"PATH": str(out / "empty-path"), "LANG":"C", "HOME":str(out), "RUST_BACKTRACE":"0"}
    env = os.environ | {"GOENV":"off", "GOTOOLCHAIN":"local", "GOWORK":"off", "GOEXPERIMENT":"",
                        "GOFLAGS":"", "GOPROXY":"off", "GOOS":"linux", "GOARCH":"amd64", "GOAMD64":"v1",
                        "CGO_ENABLED":"0", "CARGO_NET_OFFLINE":"true", "CARGO_INCREMENTAL":"0",
                        "CARGO_TARGET_DIR":str(out / "target"), "GOTMPDIR":str(out / "tmp")}
    go, cargo = shutil.which("go", path=env["PATH"]), shutil.which("cargo", path=env["PATH"])
    require(go and cargo and shutil.which("go", path=empty["PATH"]) is None, "missing pins or Go-free path")
    require(run([go, "version"], out, env).stdout.strip() == b"go version go1.26.3 linux/amd64", "unexpected Go")
    require(run(["rustc", "--version"], out, env).stdout.startswith(b"rustc 1.93.1 "), "unexpected Rust")
    require(run([cargo, "--version"], out, env).stdout.startswith(b"cargo 1.93.1 "), "unexpected Cargo")
    stock_dir = Path(run([go, "env", "GOROOT"], out, env).stdout.decode().strip()) / "src" / "bufio"
    original = (stock_dir / "example_test.go").read_bytes()
    require(sha(original) == helpers["GO_EXAMPLE"] and sha((stock_dir / "scan.go").read_bytes()) == helpers["GO_SCAN"],
            "unchanged stock source or ScanWords oracle drift")
    words = module(out / "words-input", "rg-scanner-stock-words", "bufio")
    (words / "example_test.go").write_bytes(original)
    stock_go = run([go, "test", "-p", "2", "-run", f"^{WORDS}$", "-v", "."], words, env)
    require(f"--- PASS: {WORDS} ".encode() in stock_go.stdout and stock_go.stderr == b"", "stock Go words receipt differs")
    stock = out / "stock-generated"
    translate(cli, words, stock, env, "examples", "--example-root", WORDS)
    counterpart(stock, "example_test.go", helpers["GO_EXAMPLE"])
    roots = json.loads((stock / "go2rust-test-selection.json").read_text())["roots"]
    require([r["name"] for r in roots if r["selected"]] == [WORDS], "wrong stock Example selection")
    require(any(b"ScannerSplit::Words" in r.read_bytes() for r in (stock / "src" / "ported").rglob("*.rs")),
            "stock Example did not use the typed Words mode")

    controlled = module(out / "words-probe-input", "rg-scanner-word-controls")
    raw_probe = (HERE / "words_probe.go.txt").read_bytes()
    (controlled / "main.go").write_bytes(raw_probe)
    run([go, "build", "-p", "2", "-o", out / "go-words", "."], controlled, env)
    word_go = run([out / "go-words"], out, empty)
    require((word_go.stdout, word_go.stderr) == (EXPECT, b""), f"word controls drifted: {word_go.stdout!r}")
    probe = out / "words-probe-generated"
    translate(cli, controlled, probe, env, "omit")
    counterpart(probe, "main.go", sha(raw_probe))

    error = module(out / "stderr-source", "rg-scanner-stderr-control", "wordsproof")
    diagnostic = (HERE / "words_error_example.go.txt").read_bytes()
    (error / "stderr_test.go").write_bytes(diagnostic)
    # Testing redirects package stdout for Example comparison. Go's test
    # launcher can merge child stderr into its own stdout, so count the
    # literal independently across both captured streams.
    error_go = run([go, "test", "-p", "2", "-run", f"^{ERROR}$", "-v", "."], error, env)
    require(f"--- PASS: {ERROR} ".encode() in error_go.stdout and
            (error_go.stdout + error_go.stderr).count(ERR_BYTES) == 1, "Go error-path receipt differs")
    stderr_generated = out / "stderr-generated"
    translate(cli, error, stderr_generated, env, "examples", "--example-root", ERROR)
    counterpart(stderr_generated, "stderr_test.go", sha(diagnostic))

    rows = {}
    for profile in ("debug", "release"):
        flags = ["--release"] if profile == "release" else []
        test_args = ["test", "--no-run", "--offline", "--locked", *flags]
        stock_rust = cargo_program(cargo, test_args, stock, env, True)
        stock_test = exact_test(stock_rust, out, empty, WORDS)
        control_test = exact_test(stock_rust, out, empty, "scanner_words_offsets_and_fragmented_delimiters")
        stderr_rust = cargo_program(cargo, test_args, stderr_generated, env, True)
        error_test = exact_test(stderr_rust, out, empty, ERROR, ERR_BYTES)
        probe_rust = cargo_program(cargo, ["build", "--offline", "--locked", *flags], probe, env, False)
        rust = run([probe_rust], out, empty)
        require((rust.stdout, rust.stderr) == (word_go.stdout, word_go.stderr), "word probe Go/Rust wire bytes mismatch")
        rows[profile] = {"stock":stock_test, "runtime_control":control_test, "stderr_control":error_test,
                         "probe_sha256":sha(rust.stdout)}
    receipt = {"scope":"One unchanged stock ExampleScanner_words, plus first-party controls",
               "stock_source_sha256":sha(original), "native":rows, "go_free_runtime":True}
    (out / "words-receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2)+"\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
