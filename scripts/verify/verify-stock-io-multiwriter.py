#!/usr/bin/env python3
"""Replay unchanged stock io.MultiWriter and an independent Builder fan-out witness."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess

BASE = runpy.run_path(str(Path(__file__).resolve().parent / "scanner" / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, cargo_program = BASE["module"], BASE["translate"], BASE["cargo_program"]
PROJECT = runpy.run_path(str(Path(__file__).resolve().with_name("verify-gbe-original-builtins.py")))
read_project, archive_project = PROJECT["readable_project_files"], PROJECT["archive_readable_project"]
PINNED = {
    "io/example_test.go": "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf",
    "io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
    "io/multi.go": "acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e",
    "strings/reader.go": "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
    "strings/builder.go": "02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
    "testing/run_example.go": "eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38",
}
LICENSE_SHA256 = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
STOCK_ROOT = "ExampleMultiWriter"
CONTROL_ROOT = "Example_builderFanout"
CONTROL = r"""package fanout_test

import (
    "fmt"
    stream "io"
    "strings"
)

func Example_builderFanout() {
    var left, right strings.Builder
    left.WriteString("left:")
    right.WriteString("right:")
    r := strings.NewReader("abcafé ☕")
    prefix := make([]byte, 2)
    prefixN, prefixErr := r.Read(prefix)
    w := stream.MultiWriter(&left, &right, &left)
    copyN, copyErr := stream.Copy(w, r)
    endN, endErr := stream.Copy(w, r)
    writeN, writeErr := w.Write([]byte("!"))
    fmt.Println(string(prefix), prefixN, prefixErr == nil, copyN, copyErr == nil, endN, endErr == nil, writeN, writeErr == nil)
    fmt.Print(left.String())
    fmt.Print(" + ")
    fmt.Print(right.String())
    fmt.Print("\n")
    // Output:
    // ab 2 true 9 true 0 true 1 true
    // left:café ☕café ☕!! + right:café ☕!
}
""".encode()


def capture(cmd, cwd, env, dest, label):
    result = subprocess.run([str(a) for a in cmd], cwd=cwd, env=env,
                            capture_output=True, timeout=110)
    (dest / f"{label}.stdout").write_bytes(result.stdout)
    (dest / f"{label}.stderr").write_bytes(result.stderr)
    require(result.returncode == 0, f"{label}: wanted exit 0, got {result.returncode}")
    require(not result.stderr, f"{label}: unexpected stderr: {result.stderr!r}")
    return result.stdout


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("compiler", type=Path)
    arg.add_argument("fresh_output", type=Path)
    options = arg.parse_args()
    compiler = options.compiler.resolve(strict=True)
    dest = options.fresh_output.absolute()
    dest.mkdir()
    for name in ("tmp", "run", "tools", "cargo-home", "empty-path"):
        (dest / name).mkdir()
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(dest / "tmp"),
    }
    versions = {}
    versions["go"] = run(["go", "version"], dest, host).stdout.decode().strip()
    versions["rustc"] = run(["rustc", "--version"], dest, host).stdout.decode().strip()
    require(versions["go"] == "go version go1.26.3 linux/amd64", "unpinned Go compiler")
    require(versions["rustc"].startswith("rustc 1.93.1 "), "unpinned Rust compiler")
    sysroot = Path(run(["rustc", "--print", "sysroot"], dest, host).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (dest / "tools" / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        binary = shutil.which(name)
        require(binary is not None, f"missing linker tool: {name}")
        (dest / "tools" / name).symlink_to(Path(binary).resolve(strict=True))
    rust = {
        "PATH": str(dest / "tools"), "HOME": str(dest / "run"), "LANG": "C",
        "TMPDIR": str(dest / "tmp"), "CARGO_HOME": str(dest / "cargo-home"),
        "CARGO_TARGET_DIR": str(dest / "target"), "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    runner = rust | {"PATH": str(dest / "empty-path")}
    require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=runner["PATH"]),
            "Go must not be on the Rust build or run path")
    cargo = dest / "tools" / "cargo"
    versions["cargo"] = run([cargo, "--version"], dest, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unpinned Cargo")

    goroot = Path(run(["go", "env", "GOROOT"], dest, host).stdout.decode().strip()) / "src"
    raw = {name: (goroot / name).read_bytes() for name in PINNED}
    require({name: sha(source) for name, source in raw.items()} == PINNED,
            "stock Go source/harness identity changed")
    notice = (goroot.parent / "LICENSE").read_bytes()
    require(sha(notice) == LICENSE_SHA256, "stock Go BSD notice changed")
    (dest / "LICENSE-Go-Website").write_bytes(notice)
    before = capture(["go", "test", "-p", "1", "-count=1", "-v", "-run", f"^{STOCK_ROOT}$", "io"],
                     dest, host, dest, "go-stock-canonical")
    require(f"--- PASS: {STOCK_ROOT} ".encode() in before, "canonical Go Example did not run")

    evidence = {}
    for label, pkg, name, root, source in (
        ("stock", "io", "example_test.go", STOCK_ROOT, raw["io/example_test.go"]),
        ("control", "fanout", "example_test.go", CONTROL_ROOT, CONTROL)
    ):
        cwd = module(dest / f"{label}-input", f"builder-fanout-{label}", pkg)
        file = cwd / name
        file.write_bytes(source)
        report = capture(["go", "test", "-p", "1", "-count=1", "-v", "-run", f"^{root}$", "."],
                         cwd, host, dest, f"go-{label}-selected")
        require(f"--- PASS: {root} ".encode() in report, f"{label}: selected Go Example did not run")
        out = dest / f"{label}-rust"
        translate(compiler, cwd, out, host, "examples", "--example-root", root)
        # Preserve only bounded regular generated Project files before any
        # mapping, scope checks, or native build can fail. The archive step
        # consumes this exact named snapshot and never walks the working crate.
        emitted = read_project(out)
        archive_project(dest / f"{label}-generated", emitted)
        inventory = [{"path": "/".join(parts), "bytes": len(payload), "sha256": sha(payload)}
                     for parts, payload in sorted(emitted.items())]
        (dest / f"{label}-generated.json").write_text(
            json.dumps(inventory, indent=2, sort_keys=True) + "\n")
        file_rows = json.loads(emitted[("go2rust-manifest.json",)])["files"]
        mapping = [row for row in file_rows if row["go"] == name]
        require(len(mapping) == 1 and mapping[0]["role"] == "test" and mapping[0]["sha256"] == sha(source),
                f"{label}: original test identity lost")
        row = mapping[0]
        mapped = Path(row["rust"])
        require(not mapped.is_absolute() and ".." not in mapped.parts and mapped.parts[:1] == ("src",)
                and mapped.as_posix() == row["rust"] and mapped.suffix == ".rs" and mapped.parts in emitted,
                f"{label}: invalid physical counterpart in bounded snapshot")
        leaf = emitted[mapped.parts]
        runtime = emitted[("src", "go_io.rs")]
        selection = json.loads(emitted[("go2rust-test-selection.json",)])
        require([r["name"] for r in selection["roots"] if r["selected"]] == [root],
                f"{label}: unexpected original root selection")
        require(b"BuilderFanout::new(vec![" in leaf and b".copy_from(&(" in leaf and
                b"crate::go_example::append(_g_example_print_string.bytes())" in leaf and
                b"out.0.with_mut(|s| s.append_raw(bytes))" in runtime and
                b"s.data.clone(), s.remaining_offset()" in runtime and
                b"let Some(start) = start else { return (0, None); };" in runtime and
                b"self.append(&data.bytes()[start..])" in runtime and
                b"src.0.with_mut(|s| s.pos = data.len() as i64)" in runtime,
                f"{label}: no live typed fan-out and selected string capture in archived emitted bytes")
        require(file.read_bytes() == source, f"{label}: translator changed the original input")
        cwd.rename(dest / f"{label}-source-evidence")
        require(not cwd.exists(), "original Go inputs remain at translation path")

        outcomes = {}
        for profile in ("debug", "release"):
            flags = ["--release"] if profile == "release" else []
            exe = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags],
                                out, rust, True)
            names = capture([exe, "--list", "--format", "terse"], dest / "run", runner,
                            dest, f"rust-{label}-{profile}-listing").decode().splitlines()
            roots = [line[:-6] for line in names if line.endswith(": test") and
                     line[:-6].rsplit("::", 1)[-1].lower() == ("g_" + root).lower()]
            require(len(roots) == 1, f"{label}/{profile}: exact example missing or ambiguous: {names}")
            result = capture([exe, "--exact", roots[0], "--nocapture", "--test-threads", "1"], dest / "run", runner,
                             dest, f"rust-{label}-{profile}")
            require(b"1 passed; 0 failed" in result, f"{label}/{profile}: original output parity failed")
            outcomes[profile] = {"root": roots[0], "status": "pass",
                                 "stderr_bytes": 0, "test_capture": "emitted exact Go Example"}
        evidence[label] = {"original": label == "stock", "root": root, "source_sha256": sha(source),
                           "files": file_rows, "physical_test": {"row": row, "rust_sha256": sha(leaf)},
                           "generated_snapshot": inventory,
                           "go_selected": "pass", "native": outcomes}

    receipt = {"compiler_sha256": sha(compiler.read_bytes()), "stock_sources": PINNED,
               "tools": versions, "canonical_go_original": "pass", "go_bsd_notice_sha256": LICENSE_SHA256,
               "examples": evidence}
    (dest / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
