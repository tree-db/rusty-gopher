#!/usr/bin/env python3
"""Compile-only admission controls for the deliberately narrow zero-token bridge.

All controls are ordinary, terminating Go programs. Build Go to establish legality,
then test the translator's refusal; never launch the Go fixture or any emitted Rust.
The original zero-sized channel and eight positive cases stay in their own verifier.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
from textwrap import dedent


STOCK = "690f0d35dac9b6643165724c29f0b2176a4dae8977f30ce73c2457588d265a51"
PREFIX = "bounded channel proof: "
SCALAR = PREFIX + "only builtin string, bool and int values are admitted"
FRESH = PREFIX + "only fresh single local bindings are admitted"


# Each case preserves a terminating reference behavior. The exact sentinel is a
# unique piece of the expected diagnostic's source line, not a compiler hint.
CASES = {
    "extra-buffered-signal": (
        """\
        package main
        import "fmt"
        func main() {
            ready := make(chan struct{}, 2)
            go func() {
                ready <- struct{}{} // first token
                ready <- struct{}{}
            }()
            <-ready
            <-ready
            fmt.Println("two observed")
        }
        """,
        "// first token",
        PREFIX + "range and select bodies may only print side-effect-free scalar arguments",
    ),
    "signal-before-final-worker-observation": (
        """\
        package main
        import "fmt"
        func main() {
            ready := make(chan struct{}, 1)
            go func() {
                close(ready)
                fmt.Println("after close")
            }()
            <-ready
            fmt.Println("observed")
        }
        """,
        "ready := make",
        SCALAR,
    ),
    "receive-on-distinct-ready-channel": (
        """\
        package main
        func main() {
            ready := make(chan struct{}, 1)
            go func() {
                ready <- struct{}{}
            }()
            <-func() chan struct{} {
                other := make(chan struct{}, 1)
                other <- struct{}{}
                return other
            }()
            <-ready
        }
        """,
        "ready := make",
        SCALAR,
    ),
    "discarded-capacity-evaluates-ready-receive": (
        """\
        package main
        import "fmt"
        func main() {
            size := make(chan int, 1)
            size <- 1
            _ = make(chan struct{}, <-size)
            fmt.Println(len(size))
        }
        """,
        "_ = make",
        FRESH,
    ),
    "fresh-capacity-evaluates-ordinary-call": (
        """\
        package main
        import "fmt"
        func main() {
            ready := make(chan [0]byte, func() int {
                fmt.Println("capacity")
                return 1
            }())
            go func() {
                ready <- [0]byte{}
            }()
            <-ready
        }
        """,
        "ready := make",
        SCALAR,
    ),
    "discarded-capacity-exceeds-proof-bound": (
        """\
        package main
        func main() {
            _ = make(chan [0]byte, 65)
        }
        """,
        "_ = make",
        FRESH,
    ),
}


def record(path, value):
    path.write_text(json.dumps(value, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def run(evidence, label, argv, cwd, env):
    with (evidence / f"{label}.stdout").open("xb") as stdout, (evidence / f"{label}.stderr").open("xb") as stderr:
        try:
            code = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                                  stdout=stdout, stderr=stderr, timeout=60).returncode
        except subprocess.TimeoutExpired:
            code = 124
    (evidence / f"{label}.exit-status").write_text(f"{code}\n", encoding="ascii")
    return code


def check(go, compiler, out, work):
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
               GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
               GOMAXPROCS="2", GOMODCACHE=str(work / "modcache"))
    env["PATH"] = os.pathsep.join((str(go.parent), env.get("PATH", "")))
    for name in ("GOROOT", "GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG"):
        env.pop(name, None)
    assert run(out, "go-version", [go, "version"], work, env) == 0
    assert (out / "go-version.stdout").read_bytes() == b"go version go1.26.3 linux/amd64\n"
    assert run(out, "go-root", [go, "env", "GOROOT"], work, env) == 0
    goroot = Path((out / "go-root.stdout").read_text().strip()).resolve(strict=True)
    source_pin = hashlib.sha256((goroot / "test/chan/zerosize.go").read_bytes()).hexdigest()
    assert source_pin == STOCK
    record(out / "provenance.json", {
        "compiler_sha256": hashlib.sha256(compiler.read_bytes()).hexdigest(),
        "stock_positive_sha256": source_pin,
        "scope": "compile Go and verify admission refusal; no fixture or generated binary runs",
    })
    accepted = []
    for name, (text, anchor, detail) in CASES.items():
        source = dedent(text)
        [line] = [index for index, row in enumerate(source.splitlines(), 1) if anchor in row]
        case, evidence = work / name, out / name
        case.mkdir()
        evidence.mkdir()
        (case / "go.mod").write_text("module example.invalid/zero-admission\n\ngo 1.26\n", encoding="ascii")
        (case / "main.go").write_text(source, encoding="utf-8")
        (evidence / "main.go.source").write_text(source, encoding="utf-8")
        assert run(evidence, "go-build", [go, "build", "-p", "1", "-buildvcs=false", "-mod=readonly",
                                          "-o", case / "type-ok-only", "."], case, env) == 0, name
        (case / "type-ok-only").unlink()
        generated = case / "generated"
        assert run(evidence, "translate", [compiler, "translate", "--source", case, "--package", ".",
                                           "--tests", "omit", "--postprocess", "none", "--out", generated],
                   case, env) == 2, name
        assert not os.path.lexists(generated), name
        diagnostic = json.loads((evidence / "translate.stderr").read_text().strip().splitlines()[-1])
        assert (diagnostic.get("code"), diagnostic.get("path"), diagnostic.get("line"), diagnostic.get("detail")) == (
            "unsupported", "main.go", line, detail,
        ), (name, diagnostic)
        record(evidence / "receipt.json", {"case": name, "expected_line": line, "diagnostic": diagnostic})
        accepted.append(name)
    record(out / "status.json", {"status": "pass", "refused": accepted, "executed_fixtures": 0})


def main():
    if not __debug__:
        raise RuntimeError("admission verifier requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--go", type=Path, required=True)
    parser.add_argument("--compiler", type=Path, required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    go = args.go.resolve(strict=True)
    compiler = args.compiler.resolve(strict=True)
    out = args.evidence.absolute()
    out.mkdir(mode=0o700)
    try:
        with tempfile.TemporaryDirectory(prefix="zero-admission-") as work:
            check(go, compiler, out, Path(work))
    except Exception:
        record(out / "status.json", {"status": "failed", "executed_fixtures": 0})
        raise
    print("PASS: six Go-compilable zero-token controls refused without output or execution")


if __name__ == "__main__":
    main()
