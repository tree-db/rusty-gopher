#!/usr/bin/env python3
"""Qualify four unchanged encoding/binary examples and a separate signed-runtime boundary trace."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile

HERE = Path(__file__).resolve().parent
H = runpy.run_path(str(HERE.parent / "scanner" / "verify.py"))
run, require, sha = H["run"], H["require"], H["sha"]
ROOTS = {"ExamplePutVarint", "ExampleVarint", "ExamplePutUvarint", "ExampleUvarint"}
EXAMPLE_SHA = "14ca37dd27392a401ec509a2a3f83b55d3afdb0d5029870b4f9252aabbc204d3"
ORACLE_SHA = "8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726"
TRACE_SHA = "88e853c39e9ef7da1308b06cdb7617454c16368edd5d18dd4a3608540d97ce48"


def verify(cli, w, out):
    tmp, empty, tools = (w / n for n in ["tmp", "empty", "tools"])
    for path in (tmp, empty, tools):
        path.mkdir()
    host = os.environ | dict(GOENV="off", GOTOOLCHAIN="local", GOWORK="off", GOFLAGS="",
                             GOEXPERIMENT="", GODEBUG="", GOOS="linux", GOARCH="amd64",
                             GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off",
                             GOMAXPROCS="1", GOTELEMETRY="off", GOTMPDIR=str(tmp))
    version = run(["go", "version"], w, host).stdout.decode().strip()
    require(version == "go version go1.26.3 linux/amd64", version)
    rs = run(["rustc", "-vV"], w, host).stdout.decode().splitlines()
    require("release: 1.93.1" in rs and "host: x86_64-unknown-linux-gnu" in rs, str(rs))
    rb = Path(run(["rustc", "--print", "sysroot"], w, host).stdout.decode().strip()) / "bin"
    for name in ("rustc", "cargo", "rustdoc"):
        (tools / name).symlink_to((rb / name).resolve(strict=True))
    for name in ("cc", "as", "ld", "ar"):
        (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
    rust = dict(PATH=str(tools), HOME=str(w), LANG="C", TMPDIR=str(tmp), CARGO_NET_OFFLINE="true",
                CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1", CARGO_TARGET_DIR=str(w / "target"))
    runtime = dict(PATH=str(empty), HOME=str(w), LANG="C")
    require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=runtime["PATH"]), "Go leaked")
    goroot = Path(run(["go", "env", "GOROOT"], w, host).stdout.decode().strip())
    pkg = goroot / "src/encoding/binary"
    original = (pkg / "example_test.go").read_bytes()
    require(sha(original) == EXAMPLE_SHA and sha((pkg / "varint.go").read_bytes()) == ORACLE_SHA,
            "upstream source pin mismatch")
    source = H["module"](w / "source", "encoding-binary-varints", "binary")
    (source / "example_test.go").write_bytes(original)
    pat = "^(" + "|".join(sorted(ROOTS)) + ")$"
    for name, package in (("canonical", "encoding/binary"), ("isolated", ".")):
        result = run(["go", "test", "-p", "1", "-count=1", "-run", pat, "-v", package], source, host)
        (out / f"go-{name}.log").write_bytes(result.stdout)
        seen = [line.split()[2] for line in result.stdout.decode().splitlines() if line.startswith("--- PASS: ")]
        require(not result.stderr and sorted(seen) == sorted(ROOTS), f"{name} roots: {seen}")
    generated = w / "generated"
    args = [a for name in sorted(ROOTS) for a in ("--example-root", name)]
    H["translate"](cli, source, generated, host, "examples", *args)
    repeat = w / "repeat"
    H["translate"](cli, source, repeat, host, "examples", *args)
    def tree(path):
        return {f.relative_to(path): sha(f.read_bytes()) for f in path.rglob("*") if f.is_file()}
    require(tree(generated) == tree(repeat), "nondeterministic Rust output")
    H["counterpart"](generated, "example_test.go", EXAMPLE_SHA)
    sels = json.loads((generated / "go2rust-test-selection.json").read_bytes())["roots"]
    selected = [r["name"] for r in sels if r["selected"]]
    require(sorted(selected) == sorted(ROOTS) and len(sels) == 10, "incorrect stock root selection")
    stamp = json.loads((generated / "go2rust-stdlib-adapters.json").read_bytes())["provided"]
    require(all("encoding/binary." + r[7:] in stamp for r in ROOTS), "missing adapter")
    for name in ("go2rust-manifest.json", "go2rust-test-selection.json", "go2rust-stdlib-adapters.json"):
        shutil.copyfile(generated / name, out / name)
    # Not a new generic varint surface: unsupported allocating AppendVarint remains atomic.
    control = H["module"](w / "unsupported", "no-append-varint")
    (control / "main.go").write_text('package main\nimport "encoding/binary"\nfunc main() { _ = binary.AppendVarint(nil,-1) }\n')
    refusal = H["translate"](cli, control, w / "refused", host, "omit", status=2)
    require(b"nonlocal selector or field/method" in refusal.stderr and not (w / "refused").exists(), "unexpected refusal")
    (out / "refusal.log").write_bytes(refusal.stderr)
    # Oracle and Rust boundary programs are independent direct callers of their respective runtimes.
    oracle = w / "oracle.go"
    oracle.write_bytes((HERE / "boundary.go.txt").read_bytes())
    trace = run(["go", "run", oracle], w, host)
    require(not trace.stderr and sha(trace.stdout) == TRACE_SHA, "boundary oracle changed")
    (out / "go-boundary.log").write_bytes(trace.stdout)
    # Kill a deliberately wrong expected stdout byte in a separate test-only copy.
    # The signed code, inputs and original positive outputs above remain untouched.
    old, wrong = b"// 8101\n", b"// 8100\n"
    require(original.count(old) == 1, "expected one pinned signed-output line")
    mutant_src = H["module"](w / "wrong-expectation-src", "binary-varint-oracle-mutant", "binary")
    (mutant_src / "example_test.go").write_bytes(original.replace(old, wrong, 1))
    negative_go = run(["go", "test", "-p", "1", "-count=1", "-run", "^ExamplePutVarint$", "-v", "."],
                      mutant_src, host, status=1)
    require(b"--- FAIL: ExamplePutVarint " in negative_go.stdout and b"got:\n8101" in negative_go.stdout
            and b"want:\n8100" in negative_go.stdout, "wrong-Go-expected-output mutant was not killed")
    (out / "go-mutant.log").write_bytes(negative_go.stdout)
    mutant = w / "wrong-expectation"
    H["translate"](cli, mutant_src, mutant, host, "examples", "--example-root", "ExamplePutVarint")
    shutil.rmtree(mutant_src)
    oracle.unlink()
    shutil.rmtree(source)
    shutil.rmtree(control)
    testcrate = w / "probe"
    (testcrate / "src").mkdir(parents=True)
    (testcrate / "Cargo.toml").write_text('[package]\nname="boundary"\nversion="0.0.0"\nedition="2021"\n'
                                        '[dependencies]\ngo2rust-output={path="../generated"}\n')
    shutil.copyfile(HERE / "boundary.rs", testcrate / "src/main.rs")
    cargo = tools / "cargo"
    run([cargo, "generate-lockfile", "--offline"], testcrate, rust)
    for profile, flags in (("debug", []), ("release", ["--release"])):
        exe = H["cargo_program"](cargo, ["test", "--no-run", "--offline", "--locked", *flags], generated, rust, True)
        listing = run([exe, "--list", "--format", "terse"], empty, runtime).stdout.decode().splitlines()
        found = {}
        for root in ROOTS:
            found[root] = [s[:-6] for s in listing if s.endswith(": test") and s[:-6].split("::")[-1] == "g_" + root]
            require(len(found[root]) == 1, "missing/ambiguous " + root)
            result = run([exe, "--exact", found[root][0], "--test-threads=1"], empty, runtime)
            require(not result.stderr and b"1 passed; 0 failed" in result.stdout, root)
            (out / f"{profile}-{root}.log").write_bytes(result.stdout)
        probe = H["cargo_program"](cargo, ["build", "--offline", "--locked", *flags], testcrate, rust, False)
        result = run([probe], empty, runtime)
        require(not result.stderr and result.stdout == trace.stdout, "signed boundary row mismatch in " + profile)
        (out / f"{profile}-boundary.log").write_bytes(result.stdout)
    exe = H["cargo_program"](cargo, ["test", "--no-run", "--offline", "--locked"], mutant, rust, True)
    rows = run([exe, "--list", "--format", "terse"], empty, runtime).stdout.decode().splitlines()
    names = [r[:-6] for r in rows if r.endswith("::g_ExamplePutVarint: test")]
    require(len(names) == 1, "signed put mutant test absent")
    rejected = run([exe, "--exact", names[0], "--test-threads=1"], empty, runtime, status=101)
    require(b"Go Example stdout differs" in rejected.stdout and b"0 passed; 1 failed" in rejected.stdout,
            "Rust test did not kill the wrong signed output")
    (out / "debug-mutant.log").write_bytes(rejected.stdout)
    receipt = {"scope": "four selected stock Examples using adapters; not production emission or full suite",
               "upstream": "2dc996f71b0ebafb77e64433e58333e049488a3c", "go": version,
               "rust": rs, "compiler_sha256": sha(cli.read_bytes()), "stock_example_sha256": EXAMPLE_SHA,
               "varint_go_sha256": ORACLE_SHA, "go_and_rust_debug_release": sorted(ROOTS),
               "boundary_trace_sha256": TRACE_SHA, "killed_wrong_stdout": "ExamplePutVarint: 8101 -> 8100"}
    (out / "receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    output = args.fresh_output.absolute()
    output.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-varint-") as scratch:
        verify(args.compiler.resolve(strict=True), Path(scratch), output)
