#!/usr/bin/env python3
"""Replay unchanged stock io.MultiReader and a separate shared-cursor observation."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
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
    "io/multi.go": "acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e",
    "io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
}
LICENSE_SHA256 = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
STOCK_ROOT = "ExampleMultiReader"
CONTROL_ROOT = "Example_closedMultiReaderCursor"
STOCK_BLOB = "818020e9dec6dd1b11456d996f123403b8b9bcdf"
STOCK_DONOR = "2dc996f71b0ebafb77e64433e58333e049488a3c"
CONTROL = r"""package bounded_test

import (
    "fmt"
    stream "io"
    console "os"
    "strings"
)

func Example_closedMultiReaderCursor() {
    left := strings.NewReader("AB")
    empty := strings.NewReader("")
    right := strings.NewReader("éZΩ")
    prefix := make([]byte, 1)
    lead, leadErr := left.Read(prefix)
    fmt.Println(string(prefix), lead, leadErr == nil)

    combined := stream.MultiReader(left, empty, right, left)
    wide := make([]byte, 4)
    n1, err1 := combined.Read(wide)
    first := wide[:1]
    fmt.Println(string(first), n1, err1 == nil)
    next := make([]byte, 2)
    n2, err2 := combined.Read(next)
    fmt.Println(string(next), n2, err2 == nil)

    written, copyErr := stream.Copy(console.Stdout, combined)
    fmt.Print("\n")
    fmt.Println(written, copyErr == nil)
    after, afterErr := right.Read(next)
    fmt.Println(after, afterErr == stream.EOF)
    exhausted, exhaustedErr := combined.Read(next)
    fmt.Println(exhausted, exhaustedErr == stream.EOF)

    // Output:
    // A 1 true
    // B 1 true
    // é 2 true
    // ZΩ
    // 3 true
    // 0 true
    // 0 true
}
""".encode()


EXPECTED = {
    "stock": b"first reader second reader third reader",
    "control": "A 1 true\nB 1 true\né 2 true\nZΩ\n3 true\n0 true\n0 true".encode(),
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
    binary.unlink()


def rust_test_program(cargo, profile, proved, mapped, rust, dest, label):
    target = dest / (label + "-target")
    require(not target.exists() and not target.is_symlink(), f"{label}: private target already exists")
    flags = ["--release"] if profile == "release" else []
    log = capture([cargo, "test", "--no-run", "--offline", "--locked",
                   "--message-format=json", *flags], proved,
                  rust | {"CARGO_TARGET_DIR": str(target)}, dest, label + "-compile")
    artifacts = []
    for line in log.splitlines():
        item = json.loads(line)
        if item.get("reason") == "compiler-artifact" and item.get("executable") and item["profile"]["test"] is True:
            artifacts.append(item)
    require(len(artifacts) == 1, f"{label}: exact executable missing or ambiguous")
    artifact = artifacts[0]
    exe = Path(artifact["executable"])
    expected_parent = target / profile / "deps"
    crate = artifact["target"]["name"].replace("-", "_")
    require(artifact.get("fresh") is False and artifact.get("manifest_path") == str(proved / "Cargo.toml") and
            exe.parent == expected_parent and expected_parent.resolve(strict=True) == expected_parent and
            re.fullmatch(re.escape(crate) + r"-[0-9a-f]+", exe.name) and
            not exe.is_symlink() and exe.is_file(), f"{label}: not one fresh executable from the checked test crate")
    entry = Path(artifact["target"]["src_path"])
    require(entry.is_relative_to(proved / "src") and not entry.is_symlink() and entry.is_file(),
            f"{label}: invalid declared Rust test target entry")
    dep = exe.with_suffix(".d")
    limit = 1024 * 1024
    fd = os.open(dep, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as stream:
        opened = os.fstat(stream.fileno())
        require(stat.S_ISREG(opened.st_mode) and opened.st_nlink == 1 and 0 < opened.st_size <= limit,
                f"{label}: invalid or oversized rustc dep-info for the exact test executable")
        data = stream.read(opened.st_size + 1)
        after = os.fstat(stream.fileno())
        require(len(data) == opened.st_size and (after.st_size, after.st_mtime_ns, after.st_ctime_ns) ==
                (opened.st_size, opened.st_mtime_ns, opened.st_ctime_ns),
                f"{label}: dep-info changed during its bounded read")
    (dest / f"{label}.rustc-dep-info").write_bytes(data)
    # rustc writes the linked output path as the Make target and escapes the
    # input filenames on the right. A .d beside an unrelated artifact is not proof.
    rule = str(exe) + ": "
    sources = [line[len(rule):] for line in data.decode().splitlines() if line.startswith(rule)]
    require(len(sources) == 1, f"{label}: missing unique linked test executable dep-info rule")
    deps = {(proved / Path(re.sub(r"\\(.)", r"\1", token))).resolve()
            for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", sources[0])}
    require(mapped.resolve(strict=True) in deps and entry.resolve(strict=True) in deps and
            all(p.is_relative_to(proved / "src") for p in deps if p.suffix == ".rs"),
            f"{label}: mapped test or entry missing, or an external Rust source was read")
    return exe, data

def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("compiler", type=Path)
    arg.add_argument("fresh_output", type=Path)
    options = arg.parse_args()
    compiler = options.compiler.resolve(strict=True)
    dest = options.fresh_output.absolute()
    dest.mkdir()
    dest = dest.resolve(strict=True)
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
        "CARGO_NET_OFFLINE": "true",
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
    original = raw["io/example_test.go"]
    header = f"blob {len(original)}\0".encode()
    require(len(original) == 5668 and hashlib.sha1(header + original).hexdigest() == STOCK_BLOB,
            "stock Example source is not the exact upstream Git blob")
    notice = (goroot.parent / "LICENSE").read_bytes()
    require(sha(notice) == LICENSE_SHA256, "stock Go BSD notice changed")
    (dest / "LICENSE-Go-Website").write_bytes(notice)
    go_example(dest, host, dest, "go-stock-canonical", "io", STOCK_ROOT, "go-stock-canonical")

    evidence = {}
    for label, pkg, name, root, source in (
        ("stock", "io", "example_test.go", STOCK_ROOT, raw["io/example_test.go"]),
        ("control", "bounded", "example_test.go", CONTROL_ROOT, CONTROL)
    ):
        (dest / f"{label}-example_test.go.source").write_bytes(source)
        cwd = module(dest / f"{label}-input", f"closed-multi-reader-{label}", pkg)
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
        snapshot = dest / f"{label}-generated"
        archive_project(snapshot, emitted)
        require(read_project(snapshot) == emitted, f"{label}: retained snapshot differs from authenticated byte map")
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
        require("io.MultiReader and io.Copy (closed local strings.Reader inputs to captured Example stdout)" in adapters and
                leaf.count(b"crate::go_io::MultiStringReader::new(vec![") == 1 and
                leaf.count(b".write_to_captured_example_stdout()") == 1 and
                b"source.read(buf.clone())" in runtime and
                b"source.copy_to_captured_example_stdout()" in runtime and
                b"self.0.borrow_mut().pop_front();" in runtime,
                f"{label}: archived code did not keep an ordered concrete MultiReader")
        if label == "control":
            require(leaf.count(b".read(") == 5, "shared-cursor witness omitted a direct component or composite read")
        require(file.read_bytes() == source, f"{label}: translator changed the original input")
        shutil.rmtree(out)
        shutil.rmtree(cwd)
        require(not out.exists() and not cwd.exists(), f"{label}: original translation or Go input worktree remains")

        outcomes = {}
        for profile in ("debug", "release"):
            prefix = f"rust-{label}-{profile}"
            proved = dest / f"{prefix}-verified-rust"
            archive_project(proved, emitted)
            require(read_project(proved) == emitted and read_project(snapshot) == emitted,
                    f"{prefix}: fresh private clone or retained snapshot differs from checked byte map")
            exe, dep_info = rust_test_program(cargo, profile, proved, proved.joinpath(*mapped.parts), rust, dest, prefix)
            require(read_project(proved) == emitted and read_project(snapshot) == emitted,
                    f"{prefix}: Rust build changed the private clone or retained snapshot")
            names = capture([exe, "--list", "--format", "terse"], dest / "run", runner,
                            dest, f"rust-{label}-{profile}-listing", direct=True).decode().splitlines()
            roots = [line[:-6] for line in names if line.endswith(": test")]
            require(len(roots) == 1 and roots[0].rsplit("::", 1)[-1].lower() == ("g_" + root).lower()
                    and not any(line.endswith(": benchmark") for line in names),
                    f"{label}/{profile}: expected only the selected example: {names}")
            result = capture([exe, "--exact", roots[0], "--nocapture", "--test-threads", "1"], dest / "run", runner,
                             dest, f"rust-{label}-{profile}", direct=True)
            require(b"1 passed; 0 failed" in result, f"{label}/{profile}: Example output parity failed")
            require(read_project(proved) == emitted and read_project(snapshot) == emitted,
                    f"{prefix}: Rust test changed the private clone or retained snapshot")
            outcomes[profile] = {"root": roots[0], "exit_status": 0, "stderr_bytes": 0,
                                 "run_stream_prefix": prefix,
                                 "compile_stream_prefix": prefix + "-compile",
                                 "rustc_dep_info_file": prefix + ".rustc-dep-info",
                                 "rustc_dep_info_sha256": sha(dep_info),
                                 "authenticated_clone_unchanged": True,
                                 "fresh_private_clone_for_profile": True}
        evidence[label] = {"original": label == "stock", "root": root, "source_sha256": sha(source),
                           "files": file_rows, "physical_test": {"row": row, "rust_sha256": sha(leaf)},
                           "generated_snapshot": inventory, "expected_capture_utf8": expected.decode(),
                           "rust_build_source": "fresh private byte-identical snapshot clone and target per profile",
                           "original_translation_and_go_inputs_removed": True,
                           "expected_capture_sha256": sha(expected),
                           "go_selected": {"exit_status": 0, "stderr_bytes": 0,
                                           "run_stream_prefix": f"go-{label}-selected",
                                           "compile_stream_prefix": f"go-{label}-compile"},
                           "native": outcomes}

    receipt = {"compiler_sha256": sha(compiler.read_bytes()), "stock_sources": PINNED, "tools": versions,
               "stock_donor_commit": STOCK_DONOR, "stock_original_blob": STOCK_BLOB,
               "control_sha256": sha(CONTROL),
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
