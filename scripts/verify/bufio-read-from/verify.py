#!/usr/bin/env python3
"""Qualify ordinary in-memory bufio.Writer.ReadFrom Go/Rust parity."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE.parent / "scanner" / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart, cargo_program = (
    BASE["module"], BASE["translate"], BASE["counterpart"], BASE["cargo_program"]
)
NATIVE_FEATURE = "bufio.Writer.ReadFrom (local bytes.Buffer and strings.Reader)"
TRACE = "5596d88099fae5d201eb171fb380863350904b370ebe12af2eacbc97c67f8c4e"


def run_with_evidence(args, cwd, env, evidence, label):
    result = subprocess.run([str(arg) for arg in args], cwd=cwd, env=env,
                            capture_output=True, timeout=125)
    (evidence / f"{label}.stdout").write_bytes(result.stdout)
    (evidence / f"{label}.stderr").write_bytes(result.stderr)
    require(result.returncode == 0, f"{label}: expected exit 0, got {result.returncode}")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    out = args.fresh_output.absolute()
    out.mkdir()
    for name in ("tmp", "run", "tools", "cargo-home", "empty-path"):
        (out / name).mkdir()
    go_env = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOEXPERIMENT": "",
        "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(out / "tmp"),
    }
    go_version = run(["go", "version"], out, go_env).stdout.decode().strip()
    rust_version = run(["rustc", "--version"], out, go_env).stdout.decode().strip()
    require(go_version == "go version go1.26.3 linux/amd64", f"unexpected Go: {go_version}")
    require(rust_version.startswith("rustc 1.93.1 "), f"unexpected Rust: {rust_version}")
    rust_bin = Path(run(["rustc", "--print", "sysroot"], out, go_env).stdout.decode().strip()) / "bin"
    for name in ("cargo", "rustc", "rustdoc"):
        (out / "tools" / name).symlink_to((rust_bin / name).resolve(strict=True))
    for name in ("gcc", "cc", "ld", "as", "ar"):
        tool = shutil.which(name)
        require(tool is not None, f"missing linker tool: {name}")
        (out / "tools" / name).symlink_to(Path(tool).resolve(strict=True))
    rust_env = {
        "PATH": str(out / "tools"), "HOME": str(out / "run"), "LANG": "C",
        "TMPDIR": str(out / "tmp"), "CARGO_HOME": str(out / "cargo-home"),
        "CARGO_TARGET_DIR": str(out / "target"), "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    run_env = rust_env | {"PATH": str(out / "empty-path")}
    require(shutil.which("go", path=rust_env["PATH"]) is None and
            shutil.which("go", path=run_env["PATH"]) is None, "Go on Rust build/run PATH")
    cargo = out / "tools" / "cargo"
    cargo_version = run([cargo, "--version"], out, rust_env).stdout.decode().strip()
    require(cargo_version.startswith("cargo 1.93.1 "), f"unexpected Cargo: {cargo_version}")

    source = module(out / "input", "typed-read-from")
    fixture = (HERE / "ordinary.go.txt").read_bytes()
    (source / "main.go").write_bytes(fixture)
    native = out / "go-ordinary"
    run(["go", "build", "-p", "1", "-o", native, "."], source, go_env)
    oracle = run_with_evidence([native], out / "run", run_env, out, "go")
    require(not oracle.stderr and len(oracle.stdout.splitlines()) == 24 and
            sha(oracle.stdout) == TRACE, "ordinary stock Go trace differs")
    generated = out / "generated"
    translate(compiler, source, generated, go_env, "omit")
    counterpart(generated, "main.go", sha(fixture))
    stamp = json.loads((generated / "go2rust-stdlib-adapters.json").read_text())
    require(NATIVE_FEATURE in stamp["provided"], "missing typed ReadFrom adapter")
    source.rename(out / "go-source-evidence")
    require(not source.exists(), "Go source stays at its original path")

    receipts = {}
    for profile in ("debug", "release"):
        flags = ["--release"] if profile == "release" else []
        executable = cargo_program(cargo, ["build", "--offline", "--locked", *flags], generated, rust_env, False)
        actual = run_with_evidence([executable], out / "run", run_env, out, f"rust-{profile}")
        require((actual.stdout, actual.stderr) == (oracle.stdout, oracle.stderr),
                f"{profile}: translated in-memory transfer differs")
        receipts[profile] = {"rows": len(actual.stdout.splitlines()), "stdout_sha256": sha(actual.stdout)}
    test_name = "go_io::read_from_buffer_controls::readfrom_reuses_consumed_prefix"
    tests = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked"], generated, rust_env, True)
    compact = run_with_evidence([tests, "--exact", test_name, "--test-threads=1"],
                                out / "run", run_env, out, "rust-backing-control")
    require(not compact.stderr and b"1 passed; 0 failed" in compact.stdout,
            "ordinary ReadFrom backing-reuse control did not pass")
    report = {
        "scope": "authored ordinary in-memory holdout; not original stock example coverage",
        "cases": 7, "compiler_sha256": sha(compiler.read_bytes()), "source_sha256": sha(fixture),
        "backing_control": {"test": test_name, "profile": "debug", "bounded_rounds": 8},
        "go_version": go_version, "rust_version": rust_version, "cargo_version": cargo_version,
        "native": receipts,
    }
    (out / "receipt.json").write_text(json.dumps(report, sort_keys=True, indent=2) + "\n")
    print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()
