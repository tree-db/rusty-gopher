#!/usr/bin/env python3
"""Qualify one untouched stock io.ReadAll Example with the existing heap profile."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE.parent / "bufio-read-from" / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart, cargo_program = (
    BASE["module"], BASE["translate"], BASE["counterpart"], BASE["cargo_program"]
)
run_with_evidence = BASE["run_with_evidence"]
ROOT = "ExampleReadAll"
PROFILE = "go1.26.3-linux-amd64-v1-heap"
ORIGINAL = "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf"
IO_SOURCE = "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"
ADAPTER = "io.ReadAll (pinned Go 1.26.3 heap profile)"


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
    go = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOEXPERIMENT": "",
        "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(out / "tmp"),
    }
    go_version = run(["go", "version"], out, go).stdout.decode().strip()
    rust_version = run(["rustc", "--version"], out, go).stdout.decode().strip()
    require(go_version == "go version go1.26.3 linux/amd64", f"unexpected Go: {go_version}")
    require(rust_version.startswith("rustc 1.93.1 "), f"unexpected Rust: {rust_version}")
    sys_bin = Path(run(["rustc", "--print", "sysroot"], out, go).stdout.decode().strip()) / "bin"
    for name in ("cargo", "rustc", "rustdoc"):
        (out / "tools" / name).symlink_to((sys_bin / name).resolve(strict=True))
    for name in ("gcc", "cc", "ld", "as", "ar"):
        tool = shutil.which(name)
        require(tool is not None, f"missing linker tool: {name}")
        (out / "tools" / name).symlink_to(Path(tool).resolve(strict=True))
    rust = {
        "PATH": str(out / "tools"), "HOME": str(out / "run"), "LANG": "C",
        "TMPDIR": str(out / "tmp"), "CARGO_HOME": str(out / "cargo-home"),
        "CARGO_TARGET_DIR": str(out / "target"), "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    runtime = rust | {"PATH": str(out / "empty-path")}
    require(not shutil.which("go", path=rust["PATH"]) and
            not shutil.which("go", path=runtime["PATH"]), "Go on Rust build/run PATH")
    cargo = out / "tools" / "cargo"
    cargo_version = run([cargo, "--version"], out, rust).stdout.decode().strip()
    require(cargo_version.startswith("cargo 1.93.1 "), f"unexpected Cargo: {cargo_version}")

    io = Path(run(["go", "env", "GOROOT"], out, go).stdout.decode().strip()) / "src" / "io"
    original = (io / "example_test.go").read_bytes()
    require(sha(original) == ORIGINAL and sha((io / "io.go").read_bytes()) == IO_SOURCE,
            "stock example or io.ReadAll source drifted")
    source = module(out / "io-input", "stock-io-readall-example", "io")
    (source / "example_test.go").write_bytes(original)
    for label, target in (("canonical", "io"), ("selected-file", ".")):
        result = run_with_evidence(
            ["go", "test", "-count=1", "-p", "1", "-gcflags=all=-d=variablemakethreshold=0",
             "-run", f"^{ROOT}$", "-v", target], source, go, out, f"go-{label}")
        require(not result.stderr and f"--- PASS: {ROOT} ".encode() in result.stdout,
                f"pinned Go did not execute {label}")
    generated = out / "generated"
    translate(compiler, source, generated, go, "examples", "--example-root", ROOT, "--append-profile", PROFILE)
    counterpart(generated, "example_test.go", ORIGINAL)
    selection = json.loads((generated / "go2rust-test-selection.json").read_text())
    require([row["name"] for row in selection["roots"] if row["selected"]] == [ROOT],
            "wrong selected stock Example")
    readall = json.loads((generated / "go2rust-readall-profile.json").read_text())
    require(readall == {"source": "io/io.go", "sha256": IO_SOURCE, "append_profile": PROFILE},
            "ReadAll used the wrong stock-source or heap profile")
    stamp = json.loads((generated / "go2rust-stdlib-adapters.json").read_text())
    require(ADAPTER in stamp["provided"], "the typed stock io.ReadAll adapter was not emitted")
    lowered = b"\n".join(f.read_bytes() for f in (generated / "src").rglob("*.rs") if f.name != "go_io.rs")
    require(b"crate::go_io::read_all(" in lowered, "the retained Example did not call the existing adapter")
    require((source / "example_test.go").read_bytes() == original, "original selected Go file was rewritten")
    source.rename(out / "go-source-evidence")
    require(not source.exists(), "Go source is still at its original build path")

    records = {}
    for profile, flags in (("debug", []), ("release", ["--release"])):
        exe = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags], generated, rust, True)
        listing = run_with_evidence([exe, "--list", "--format", "terse"], out / "run", runtime,
                                    out, f"rust-{profile}-list")
        names = [row[:-6] for row in listing.stdout.decode().splitlines() if row.endswith(": test") and
                 row[:-6].rsplit("::", 1)[-1].lower() == ("g_" + ROOT).lower()]
        require(not listing.stderr and len(names) == 1, f"{profile}: exact original Example not listed")
        trace = run_with_evidence([exe, "--exact", names[0], "--test-threads=1"],
                                  out / "run", runtime, out, f"rust-{profile}")
        require(not trace.stderr and b"1 passed; 0 failed" in trace.stdout,
                f"{profile}: original Go output assertion did not pass")
        records[profile] = {"test": names[0], "trace_sha256": sha(trace.stdout)}
    receipt = {
        "scope": "one untouched original, existing explicit pinned io.ReadAll profile; not default",
        "original": ROOT, "append_profile": PROFILE, "example_file_sha256": ORIGINAL,
        "io_source_sha256": IO_SOURCE, "compiler_sha256": sha(compiler.read_bytes()),
        "go_version": go_version, "rust_version": rust_version, "cargo_version": cargo_version,
        "native": records,
    }
    (out / "receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
