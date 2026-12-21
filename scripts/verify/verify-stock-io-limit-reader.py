#!/usr/bin/env python3
"""Replay unchanged stock io.LimitReader and a distinct quota/cursor observation."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess

BASE = runpy.run_path(str(Path(__file__).resolve().parent / "scanner" / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module = BASE["module"]
PROJECT = runpy.run_path(str(Path(__file__).resolve().with_name("verify-gbe-original-builtins.py")))
read_project, archive_project = PROJECT["readable_project_files"], PROJECT["archive_readable_project"]
PINNED = {
    "strings/reader.go": "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
    "io/example_test.go": "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf",
    "os/file.go": "85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139",
    "testing/run_example.go": "eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38",
    "os/zero_copy_linux.go": "6cada0ec33a15bc5be2710cf5404977d774525dc5150071d08f1e05f104c5e61",
    "io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
}
LICENSE_SHA256 = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
STOCK_ROOT = "ExampleLimitReader"
CONTROL_ROOT = "Example_boundedReaderCursor"
CONTROL = r"""package bounded_test

import (
    "fmt"
    stream "io"
    console "os"
    "strings"
)

func Example_boundedReaderCursor() {
    r := strings.NewReader("abécdXYZ")
    limited := stream.LimitReader(r, 5)
    prefix := make([]byte, 2)
    n, err := limited.Read(prefix)
    fmt.Println(string(prefix), n, err == nil)
    copied, copyErr := stream.Copy(console.Stdout, limited)
    fmt.Print("\n")
    fmt.Println(copied, copyErr == nil)
    after, afterErr := limited.Read(prefix)
    fmt.Println(after, afterErr == stream.EOF)
    rest := make([]byte, 4)
    originalN, originalErr := r.Read(rest)
    fmt.Println(string(rest), originalN, originalErr == nil)

    // Output:
    // ab 2 true
    // éc
    // 3 true
    // 0 true
    // dXYZ 4 true
}
""".encode()


EXPECTED = {
    "stock": b"some",
    "control": "ab 2 true\néc\n3 true\n0 true\ndXYZ 4 true".encode(),
}


def capture(cmd, cwd, env, dest, label, *, direct=False):
    def archive(stdout, stderr, status):
        (dest / f"{label}.stdout").write_bytes(stdout or b"")
        (dest / f"{label}.stderr").write_bytes(stderr or b"")
        (dest / f"{label}.exit-status").write_text(f"{status}\n")

    try:
        result = subprocess.run([str(a) for a in cmd], cwd=cwd, env=env,
                                capture_output=True, timeout=110)
    except subprocess.TimeoutExpired as err:
        archive(err.stdout, err.stderr, "timeout")
        raise
    archive(result.stdout, result.stderr, result.returncode)
    require(result.returncode == 0, f"{label}: wanted exit 0, got {result.returncode}")
    if direct:
        require(not result.stderr, f"{label}: unexpected runtime stderr: {result.stderr!r}")
    return result.stdout


def go_example(cwd, host, dest, label, pkg, root, output_label):
    binary = dest / "run" / f"{label}.go-test"
    capture(["go", "test", "-c", "-p", "1", "-o", binary, pkg],
            cwd, host, dest, f"{label}-compile")
    require(binary.is_file() and not binary.is_symlink(), f"{label}: missing private Go test binary")
    report = capture([binary, "-test.count=1", f"-test.run=^{root}$", "-test.v"],
                     dest / "run", host, dest, output_label, direct=True)
    selected = re.findall(rb"(?m)^=== RUN   (\S+)$", report)
    require(selected == [root.encode()] and f"--- PASS: {root} ".encode() in report,
            f"{label}: exact Go Example did not pass")


def rust_test_program(cargo, flags, cwd, rust, dest, label):
    log = capture([cargo, "test", "--no-run", "--offline", "--locked",
                   "--message-format=json", *flags], cwd, rust, dest, label)
    paths = set()
    for line in log.splitlines():
        item = json.loads(line)
        if item.get("reason") == "compiler-artifact" and item.get("executable") and item["profile"]["test"]:
            paths.add(Path(item["executable"]).resolve(strict=True))
    require(len(paths) == 1, f"{label}: exact test executable missing or ambiguous")
    exe = paths.pop()
    require(exe.is_relative_to((dest / "target").resolve(strict=True)) and exe.is_file(), f"{label}: invalid private executable")
    return exe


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
    go_example(dest, host, dest, "go-stock-canonical", "io", STOCK_ROOT, "go-stock-canonical")

    evidence = {}
    for label, pkg, name, root, source in (
        ("stock", "io", "example_test.go", STOCK_ROOT, raw["io/example_test.go"]),
        ("control", "bounded", "example_test.go", CONTROL_ROOT, CONTROL)
    ):
        cwd = module(dest / f"{label}-input", f"bounded-reader-{label}", pkg)
        file = cwd / name
        file.write_bytes(source)
        go_example(cwd, host, dest, f"go-{label}", ".", root, f"go-{label}-selected")
        out = dest / f"{label}-rust"
        capture([compiler, "translate", "--source", cwd, "--package", ".", "--out", out,
                 "--tests", "examples", "--postprocess", "none", "--example-root", root],
                cwd, host, dest, f"translate-{label}")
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
        expected = EXPECTED[label]
        expected_arrays = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", leaf)
        require(len(expected_arrays) == 1 and
                bytes(int(part) for part in expected_arrays[0].split(b",") if part.strip()) == expected,
                f"{label}: emitted Example capture expectation differs from the frozen output")
        runtime = emitted[("src", "go_io.rs")]
        selection = json.loads(emitted[("go2rust-test-selection.json",)])
        require([r["name"] for r in selection["roots"] if r["selected"]] == [root],
                f"{label}: unexpected original root selection")
        adapters = json.loads(emitted[("go2rust-stdlib-adapters.json",)])["provided"]
        require("io.LimitReader (concrete strings.Reader)" in adapters and
                "io.Copy (closed LimitedReader to captured Example stdout)" in adapters and
                b"crate::go_io::limit_string_reader(" in leaf and
                b"crate::go_io::copy_limited_to_captured_example_stdout(" in leaf and
                b"source.read(buf)" in runtime and
                b"remaining.set(remaining.get().wrapping_sub(n))" in runtime,
                f"{label}: missing typed bounded Reader/capture in archived emitted bytes")
        require(file.read_bytes() == source, f"{label}: translator changed the original input")
        cwd.rename(dest / f"{label}-source-evidence")
        require(not cwd.exists(), "original Go inputs remain at translation path")

        outcomes = {}
        for profile in ("debug", "release"):
            flags = ["--release"] if profile == "release" else []
            exe = rust_test_program(cargo, flags, out, rust, dest, f"rust-{label}-{profile}-compile")
            names = capture([exe, "--list", "--format", "terse"], dest / "run", runner,
                            dest, f"rust-{label}-{profile}-listing", direct=True).decode().splitlines()
            roots = [line[:-6] for line in names if line.endswith(": test") and
                     line[:-6].rsplit("::", 1)[-1].lower() == ("g_" + root).lower()]
            require(len(roots) == 1, f"{label}/{profile}: exact example missing or ambiguous: {names}")
            result = capture([exe, "--exact", roots[0], "--nocapture", "--test-threads", "1"], dest / "run", runner,
                             dest, f"rust-{label}-{profile}", direct=True)
            require(b"1 passed; 0 failed" in result, f"{label}/{profile}: original output parity failed")
            outcomes[profile] = {"root": roots[0], "exit_status": 0, "stderr_bytes": 0,
                                 "run_stream_prefix": f"rust-{label}-{profile}",
                                 "compile_stream_prefix": f"rust-{label}-{profile}-compile"}
        evidence[label] = {"original": label == "stock", "root": root, "source_sha256": sha(source),
                           "files": file_rows, "physical_test": {"row": row, "rust_sha256": sha(leaf)},
                           "generated_snapshot": inventory, "expected_capture_utf8": expected.decode(),
                           "expected_capture_sha256": sha(expected),
                           "go_selected": {"exit_status": 0, "stderr_bytes": 0,
                                           "run_stream_prefix": f"go-{label}-selected",
                                           "compile_stream_prefix": f"go-{label}-compile"},
                           "native": outcomes}

    receipt = {"compiler_sha256": sha(compiler.read_bytes()), "stock_sources": PINNED, "tools": versions,
               "canonical_go_original": {"exit_status": 0, "stderr_bytes": 0,
                                         "run_stream_prefix": "go-stock-canonical",
                                         "compile_stream_prefix": "go-stock-canonical-compile"},
               "go_bsd_notice_sha256": LICENSE_SHA256,
               "output_scope": "direct process stdout is a test harness transcript; each Example asserts captured stdout after the stock Example trimming rule",
               "examples": evidence}
    (dest / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
