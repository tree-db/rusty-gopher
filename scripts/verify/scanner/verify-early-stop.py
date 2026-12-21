#!/usr/bin/env python3
"""Qualify the unchanged Scanner early-stop Example and positive stop-token observations."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart, cargo_program = (
    BASE["module"], BASE["translate"], BASE["counterpart"], BASE["cargo_program"]
)
ROOT = "ExampleScanner_earlyStop"
ORIGINAL_SHA = "6be5652e8a8b3e5de234a078f82aec40a6d992249b143331f071396995dfa163"
FEATURE = "bufio.Scanner.Split (proved delimiter and literal stop token)"
TRACE = (
    "first <> true false true true\n"
    "middle <[alpha]> true false true true\n"
    "at-eof <[alpha][halt]> false false false true\n"
    "prefix <[halting][good]> false false false true\n"
    "empty-token <[]> true false true true\n"
    "trailing <[β][]> false false false true\n"
).encode()


def run_with_evidence(args, cwd, env, proof, label):
    result = subprocess.run([str(arg) for arg in args], cwd=cwd, env=env,
                            capture_output=True, timeout=125)
    (proof / f"{label}.stdout").write_bytes(result.stdout)
    (proof / f"{label}.stderr").write_bytes(result.stderr)
    require(result.returncode == 0, f"{label}: expected exit 0, got {result.returncode}")
    return result


def verify_callback_refusals(compiler, dst, env, fixture):
    def edited(source, old, new):
        require(source.count(old) == 1, f"ambiguous assigned-callback anchor: {old!r}")
        return source.replace(old, new, 1)

    first_use = b"\tscanner.Split(split)"
    supplied_marker = edited(fixture, b"func scannerFor(text string)",
                             b"func scannerFor(text, marker string)")
    variants = {
        "non-nil-stop-token": edited(
            fixture, b"return pos + 1, nil, bufio.ErrFinalToken",
            b"return pos + 1, raw[:pos], bufio.ErrFinalToken"),
        "dynamic-marker": edited(supplied_marker, b"scannerFor(input)", b"scannerFor(input, label)"),
        "second-callback-use": edited(
            fixture, first_use,
            first_use + b'\n\tother := bufio.NewScanner(strings.NewReader("halt;tail"))'
                        b"\n\tother.Split(split)\n\tother.Scan()"),
    }
    receipts = {}
    for label, source in variants.items():
        root = module(dst / f"refusal-{label}-input", f"scanner-refusal-{label}")
        (root / "main.go").write_bytes(source)
        # Only compile the valid Go source; never run a refusal probe.
        run(["go", "build", "-p", "1", "-o", dst / "run" / f"go-valid-{label}", "."], root, env)
        rejected = dst / f"refusal-{label}-generated"
        result = translate(compiler, root, rejected, env, "omit", status=2)
        (dst / f"refusal-{label}.stdout").write_bytes(result.stdout)
        (dst / f"refusal-{label}.stderr").write_bytes(result.stderr)
        require(not os.path.lexists(rejected) and not result.stdout,
                f"{label}: rejected translation emitted an output")
        # Without the typed plan, a bound closure passed as a value is
        # refused at its first use, before Scanner.Split's inline fallback.
        expected = {
            "code": "unsupported", "path": "main.go",
            "line": source.splitlines().index(first_use) + 1,
            "column": first_use.index(b"(split)") + 2,
            "detail": "local inline closure can only be called directly",
        }
        actual = json.loads(result.stderr)
        require(actual == expected, f"{label}: expected {expected!r}, got {actual!r}")
        receipts[label] = {"source_sha256": sha(source), "diagnostic": actual}
    return receipts


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    dst = args.fresh_output.absolute()
    dst.mkdir()
    for d in ("tmp", "run", "tools", "cargo-home", "empty-path"):
        (dst / d).mkdir()
    host_env = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOEXPERIMENT": "",
        "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(dst / "tmp"),
    }
    go_version = run(["go", "version"], dst, host_env).stdout.decode().strip()
    rust_version = run(["rustc", "--version"], dst, host_env).stdout.decode().strip()
    require(go_version == "go version go1.26.3 linux/amd64", f"unexpected Go: {go_version}")
    require(rust_version.startswith("rustc 1.93.1 "), f"unexpected Rust: {rust_version}")
    rust_sysroot = Path(run(["rustc", "--print", "sysroot"], dst, host_env).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (dst / "tools" / name).symlink_to((rust_sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        tool = shutil.which(name)
        require(tool is not None, f"missing linker tool: {name}")
        (dst / "tools" / name).symlink_to(Path(tool).resolve(strict=True))
    rust_env = {
        "PATH": str(dst / "tools"), "HOME": str(dst / "run"), "LANG": "C",
        "TMPDIR": str(dst / "tmp"), "CARGO_HOME": str(dst / "cargo-home"),
        "CARGO_TARGET_DIR": str(dst / "target"), "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    run_env = rust_env | {"PATH": str(dst / "empty-path")}
    require(shutil.which("go", path=rust_env["PATH"]) is None and
            shutil.which("go", path=run_env["PATH"]) is None, "Go on Rust build/run PATH")
    cargo = dst / "tools" / "cargo"
    cargo_version = run([cargo, "--version"], dst, rust_env).stdout.decode().strip()
    require(cargo_version.startswith("cargo 1.93.1 "), f"unexpected Cargo: {cargo_version}")

    goroot = Path(run(["go", "env", "GOROOT"], dst, host_env).stdout.decode().strip())
    original = (goroot / "src" / "bufio" / "example_test.go").read_bytes()
    require(sha(original) == ORIGINAL_SHA, "the full stock example file changed")
    stock = module(dst / "stock-input", "stock-bufio-delimiter-stop", "bufio")
    (stock / "example_test.go").write_bytes(original)
    for label, target in (("canonical", "bufio"), ("selected-file", ".")):
        result = run_with_evidence(["go", "test", "-count=1", "-p", "1", "-run", f"^{ROOT}$", "-v", target],
                                   stock, host_env, dst, f"go-{label}")
        require(not result.stderr and f"--- PASS: {ROOT} ".encode() in result.stdout,
                f"{label}: untouched Go example not run")
    example = dst / "stock-generated"
    translate(compiler, stock, example, host_env, "examples", "--example-root", ROOT)
    counterpart(example, "example_test.go", ORIGINAL_SHA)
    selection = json.loads((example / "go2rust-test-selection.json").read_text())
    require([r["name"] for r in selection["roots"] if r["selected"]] == [ROOT],
            "unexpected retained stock roots")

    ordinary = module(dst / "ordinary-input", "ordinary-bufio-delimiter-stop")
    fixture = (HERE / "early-stop.go.txt").read_bytes()
    (ordinary / "main.go").write_bytes(fixture)
    go_exe = dst / "go-ordinary"
    run(["go", "build", "-p", "1", "-o", go_exe, "."], ordinary, host_env)
    oracle = run_with_evidence([go_exe], dst / "run", run_env, dst, "go-ordinary")
    require((oracle.stdout, oracle.stderr) == (TRACE, b""), "ordinary Go delimiter-stop trace differs")
    proof = dst / "ordinary-generated"
    translate(compiler, ordinary, proof, host_env, "omit")
    counterpart(proof, "main.go", sha(fixture))
    for crate in (example, proof):
        stamp = json.loads((crate / "go2rust-stdlib-adapters.json").read_text())
        require(FEATURE in stamp["provided"], "missing typed Scanner delimiter-stop mode")
        lowered = b"\n".join(p.read_bytes() for p in (crate / "src").rglob("*.rs") if p.name != "go_io.rs")
        require(b".set_delimiter_stop(" in lowered, "the retained program did not emit the proved split")
    require((stock / "example_test.go").read_bytes() == original, "stock source was rewritten")
    stock.rename(dst / "stock-source-evidence")
    ordinary.rename(dst / "ordinary-source-evidence")
    require(not stock.exists() and not ordinary.exists(), "Go source stays at its original path")

    callback_refusals = verify_callback_refusals(compiler, dst, host_env, fixture)
    records = {}
    for profile in ("debug", "release"):
        flags = ["--release"] if profile == "release" else []
        exe = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags], example, rust_env, True)
        listing = run_with_evidence([exe, "--list", "--format", "terse"], dst / "run",
                                    run_env, dst, f"rust-{profile}-stock-list")
        listed = listing.stdout.decode().splitlines()
        selected = [row[:-6] for row in listed if row.endswith(": test") and
                    row[:-6].rsplit("::", 1)[-1].lower() == ("g_" + ROOT).lower()]
        require(len(selected) == 1, f"{profile}: original root missing or ambiguous: {listed}")
        result = run_with_evidence([exe, "--exact", selected[0], "--test-threads", "1"],
                                   dst / "run", run_env, dst, f"rust-{profile}-stock")
        require(not result.stderr and b"1 passed; 0 failed" in result.stdout, f"{profile}: original example failed")
        program = cargo_program(cargo, ["build", "--offline", "--locked", *flags], proof, rust_env, False)
        native = run_with_evidence([program], dst / "run", run_env, dst, f"rust-{profile}-ordinary")
        require((native.stdout, native.stderr) == (oracle.stdout, oracle.stderr),
                f"{profile}: translated ordinary delimiter-stop trace differs")
        records[profile] = {"original": ROOT, "ordinary_rows": len(native.stdout.splitlines()),
                            "ordinary_stdout_sha256": sha(native.stdout)}
    receipt = {
        "compiler_sha256": sha(compiler.read_bytes()), "original_file_sha256": ORIGINAL_SHA,
        "ordinary_fixture_sha256": sha(fixture), "go_version": go_version,
        "rust_version": rust_version, "cargo_version": cargo_version, "native": records,
        "assigned_callback_refusals": callback_refusals,
    }
    (dst / "receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
