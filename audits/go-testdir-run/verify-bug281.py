#!/usr/bin/env python3
"""Standalone original for nested method returns and indexing; no census changes."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile

AUDIT = runpy.run_path(str(Path(__file__).with_name("run.py")))
SHA, RUN = AUDIT["sha"], AUDIT["run_recorded"]
UPSTREAM = "2dc996f71b0ebafb77e64433e58333e049488a3c"
TEST = "fixedbugs/bug281.go"
SOURCE_SHA = "eea9a757ebeb90c5fb316c470e46c447d0cc56d65e494f2fabd4a65978711272"
HARNESS_SHA = "a51e70082b44e158392dc4d99dfbd73b2abf2eb75caf17c8c99cd5f2035c781b"
REGEX = r"^Test$/^fixedbugs$/^bug281\.go$"
COMMON = b"""package main

type Item struct{ n int }
type Box struct{ lo, hi Item }

func (x Item) sub(y Item) int { println("body"); return x.n - y.n }
func (b *Box) pair() [2]Item { println("pair"); return [2]Item{b.lo, b.hi} }
func left() Item { println("left"); return Item{42} }
func index() int { println("index"); return 1 }
func side() int { panic("side") }
func choose(l, r int) int { return l+r }

func main() {
    b := &Box{Item{3}, Item{8}}
"""
TRACE = b"left\npair\nindex\nbody\n34\n"
SAFE = COMMON + b"    p := left()\n    println(p.sub(b.pair()[index()]))\n}\n"
COMPOUND = COMMON + b"    println(left().sub(b.pair()[index()]))\n}\n"
TRAP = COMMON + b"    z := 0\n    println(left().sub(b.pair()[choose(1/z, side())]))\n}\n"


def checked(args, cwd, env):
    return AUDIT["checked"](args, cwd, env).decode().strip()


def replay(label, role, source, expected, work, cli, go, rust, out):
    row = AUDIT["replay_case"](
        {"name": label + ".go", "role": role, "sha256": SHA(source)},
        source, expected, work, cli, go, rust, out)
    assert row["status"] == row["source_mapping"] == "pass", row
    assert set(row["profiles"]) == {"debug", "release"}
    for profile in ("go", "debug", "release"):
        logs = out / label
        assert (logs / (profile + "-split.stdout")).read_bytes() == b""
        assert (logs / (profile + "-split.stderr")).read_bytes() == expected
    if role != "original":
        # The shared replay helper normally has a separate stock admission.
        # Do not label synthetic controls as passing the official Go harness.
        row["official"] = "not applicable"
    return row


def boundary(label, source, line, work, cli, go, direct, out):
    logs, package = out / label, work / label
    logs.mkdir()
    package.mkdir()
    (package / "go.mod").write_text("module example.invalid/operand-boundary\n\ngo 1.26.3\n")
    (package / "main.go").write_bytes(source)
    native, translated = work / (label + "-go"), work / (label + "-rust")
    build = RUN(logs, "go-build", ["go", "build", "-p", "1", "-o", native, "."], package, go)
    assert build is not None and build.returncode == 0
    run = RUN(logs, "go-run", [native], package, direct)
    assert run is not None and run.stdout == b""
    if label == "compound":
        assert run.returncode == 0 and run.stderr == TRACE
    else:
        assert run.returncode != 0 and run.stderr.startswith(b"left\npair\npanic: side\n")
    result = RUN(logs, "translate",
                 [cli, "translate", "--source", package, "--package", ".", "--tests", "omit",
                  "--postprocess", "none", "--out", translated], package, go)
    assert result is not None
    diag = AUDIT["clean_refusal"](result, translated, "main.go")
    assert not translated.exists()
    assert diag == {"code": "unsupported", "path": "main.go", "line": line, "column": 24,
                    "detail": "record array sibling expressions mix calls with potentially trapping operands"}, diag
    return {"label": label, "source_sha256": SHA(source), "first_diagnostic": diag}


def main():
    if not __debug__:
        raise SystemExit("qualification assertions must remain enabled")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compiler", type=Path, required=True)
    parser.add_argument("--compiler-revision", required=True, help="externally verified exact compiler source revision")
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    out, cli = args.out.resolve(), args.compiler.resolve(strict=True)
    out.mkdir()
    go = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LC_ALL": "C",
          "GOTOOLCHAIN": "local", "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
          "GOPROXY": "off", "GOSUMDB": "off", "CGO_ENABLED": "0", "GOMAXPROCS": "2",
          "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1"}
    go_version, rust_version = (checked([tool, ver], out, go) for tool, ver in
                                (("go", "version"), ("rustc", "--version")))
    assert go_version == "go version go1.26.3 linux/amd64"
    assert rust_version.startswith("rustc 1.93.1 ")
    goroot = Path(checked(["go", "env", "GOROOT"], out, go))
    stock = goroot / "test" / TEST
    raw = stock.read_bytes()
    assert SHA(raw) == SOURCE_SHA and raw.startswith(b"// run\n")
    assert not stock.with_suffix(".out").exists()
    assert SHA((goroot / "src/cmd/internal/testdir/testdir_test.go").read_bytes()) == HARNESS_SHA
    compiler_sha = SHA(cli.read_bytes())
    official = RUN(out, "official", ["go", "test", "-p", "1", "-count=1", "-parallel", "1", "-json",
                                    "-run", REGEX, "cmd/internal/testdir"], goroot / "src", go, timeout=300)
    assert official is not None and official.returncode == 0
    AUDIT["assert_official_admission"](official.stdout, [TEST])
    with tempfile.TemporaryDirectory(prefix="stock-bug281-") as temp:
        work = Path(temp)
        tools, home = work / "tools", work / "home"
        tools.mkdir()
        home.mkdir()
        sysbin = Path(checked(["rustc", "--print", "sysroot"], out, go)) / "bin"
        for t in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            (tools / t).symlink_to(sysbin / t if t in ("cargo", "rustc", "rustdoc") else shutil.which(t))
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
                "RUSTFLAGS": "-Awarnings"}
        assert shutil.which("go", path=rust["PATH"]) is None
        mutant = raw.replace(b"q.Y != 300", b"q.Y != 301", 1)
        assert mutant != raw
        passing = [replay(label, role, source, expected, work, cli, go, rust, out)
                   for label, role, source, expected in (
                       ("bug281", "original", raw, b""),
                       ("bug281-mutant", "semantic mutant", mutant, b"BUG dot:  0 300\n"),
                       ("callorder", "authored control", SAFE, TRACE))]
        direct = {"PATH": "", "HOME": str(home)}
        refusals = [boundary(label, source, line, work, cli, go, direct, out)
                    for label, source, line in (("compound", COMPOUND, 15), ("trap", TRAP, 16))]
    assert SHA(cli.read_bytes()) == compiler_sha and stock.read_bytes() == raw
    report = {"upstream_revision": UPSTREAM, "stock_path": TEST, "stock_sha256": SOURCE_SHA,
              "go": go_version, "rustc": rust_version, "compiler_source_revision": args.compiler_revision,
              "compiler_sha256": compiler_sha, "stock_log_sha256": SHA(official.stdout),
              "passes": passing, "refusals": refusals}
    (out / "summary.json").write_text(json.dumps(report, indent=2) + "\n")
    print("Verified untouched bug281, semantic mutant, call-order control, and two guarded refusals.")


if __name__ == "__main__":
    main()
