#!/usr/bin/env python3
"""Qualify stock sync.ExampleOnce and an independent positive scoped control."""

import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import runpy
import shutil
import stat
import tempfile

REPO = Path(__file__).resolve().parents[2]
BASE = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-io-limit-reader.py")))
archive_project, read_project = BASE["archive_project"], BASE["read_project"]
capture, module, require, sha = BASE["capture"], BASE["module"], BASE["require"], BASE["sha"]
GO_REF = "2dc996f71b0ebafb77e64433e58333e049488a3c"
ORIGINAL = "src/sync/example_test.go"
AUTHENTIC = {
    ORIGINAL: ("a019beebc5d26c470995fa7636f3c5aa51f36eac",
               "64bea84e5604afbe0b640bed13e63ee1346e6bfbe8d241fa102a5f63ab0a5509", 2682),
    "LICENSE": ("2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4",
                "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad", 1453),
    "PATENTS": ("733099041f84fa1e58611ab2e11af51c1f26d1d2",
                "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc", 1303),
}
CONTROL_FILE = "internal/compiler/example_sync_once_test.go"
CONTROL_SHA = "e3d0d8e286afe93aaa2f1544ccc72118f4db66117f4767790f37bea3e87abeb7"
CASES = (
    ("stock", "sync", "ExampleOnce", b"Only once", 1, 1),
    ("control", "once_example", "Example_onceScopes", "first é\nsecond\n終".encode("utf-8"), 2, 3),
)


def git_blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()


def positive_control():
    raw = (REPO / CONTROL_FILE).read_bytes()
    matches = re.findall(rb"(?m)^const exampleOnceScopeControl = \x60([^\x60]+)\x60$", raw)
    require(len(matches) == 1 and sha(matches[0]) == CONTROL_SHA,
            "authored Go control is not the admitted typed unit's pinned source")
    return matches[0]


def tool_environment(work, dest):
    for name in ("tmp", "run", "tools", "cargo-home", "empty-path"):
        (work / name).mkdir()
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOCOMPILEDEBUG": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(work / "tmp"),
    }
    gover = capture(["go", "version"], work, host, dest, "tool-go").decode().strip()
    rustver = capture(["rustc", "--version"], work, host, dest, "tool-rustc").decode().strip()
    require(gover == "go version go1.26.3 linux/amd64" and rustver.startswith("rustc 1.93.1 "),
            "expected pinned Go 1.26.3 and Rust 1.93.1")
    sysroot = Path(capture(["rustc", "--print", "sysroot"], work, host, dest,
                           "tool-rust-sysroot").decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (work / "tools" / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        binpath = shutil.which(name)
        require(binpath is not None, f"required linker tool not found: {name}")
        (work / "tools" / name).symlink_to(Path(binpath).resolve(strict=True))
    rust = {
        "PATH": str(work / "tools"), "HOME": str(work / "run"), "LANG": "C",
        "TMPDIR": str(work / "tmp"), "CARGO_HOME": str(work / "cargo-home"),
        "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    runner = rust | {"PATH": str(work / "empty-path")}
    require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=runner["PATH"]),
            "the build or run path is not Go-free")
    cargo = work / "tools" / "cargo"
    cargover = capture([cargo, "--version"], work, rust, dest, "tool-cargo").decode().strip()
    require(cargover.startswith("cargo 1.93.1 "), "expected pinned Cargo")
    goroot = Path(capture(["go", "env", "GOROOT"], work, host, dest, "tool-goroot").decode().strip())
    return host, rust, runner, cargo, goroot, {"go": gover, "rust": rustver, "cargo": cargover}


def trusted_inputs(goroot, dest):
    payloads = {}
    for path, pin in AUTHENTIC.items():
        data = (goroot / path).read_bytes()
        require((git_blob(data), sha(data), len(data)) == pin, f"unexpected exact Go input: {path}")
        payloads[path] = data
    (dest / "LICENSE-Go").write_bytes(payloads["LICENSE"])
    (dest / "PATENTS-Go").write_bytes(payloads["PATENTS"])
    (dest / "original-example_test.go").write_bytes(payloads[ORIGINAL])
    control = positive_control()
    (dest / "control-example_test.go").write_bytes(control)
    return {"stock": payloads[ORIGINAL], "control": control}


def go_test(work, dest, host, cwd, package, root, prefix):
    exe = work / f"{prefix}.go-test"
    capture(["go", "test", "-c", "-p", "1", "-o", exe, package],
            cwd, host, dest, f"{prefix}-compile")
    require(exe.is_file() and not exe.is_symlink(), f"{prefix}: no fresh normal Go test binary")
    stdout = capture([exe, "-test.count=1", f"-test.run=^{root}$", "-test.v"],
                     work / "run", host, dest, prefix, direct=True)
    exe.unlink()
    require(re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [root.encode()]
            and f"--- PASS: {root} ".encode() in stdout,
            f"{prefix}: exact Go Example did not pass its own capture assertion")


def inventory(project):
    return [{"path": "/".join(path), "bytes": len(data), "sha256": sha(data)}
            for path, data in sorted(project.items())]


def readonly_physical_read(path, max_bytes):
    desc = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(desc, "rb") as f:
        before = os.fstat(f.fileno())
        require(stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 <= before.st_size <= max_bytes,
                f"not bounded ordinary data: {path}")
        data = f.read(before.st_size + 1)
        after = os.fstat(f.fileno())
        require(len(data) == before.st_size and
                (before.st_ino, before.st_size, before.st_mtime_ns, before.st_ctime_ns) ==
                (after.st_ino, after.st_size, after.st_mtime_ns, after.st_ctime_ns),
                f"ordinary evidence changed during read: {path}")
        return data


def mapped_source(project, source, selected, expected, cells, groups):
    rows = json.loads(project[("go2rust-manifest.json",)])["files"]
    rows = [r for r in rows if r["go"] == "example_test.go" and r["role"] == "test"]
    require(len(rows) == 1 and rows[0]["sha256"] == sha(source), "lost exact physical Go test identity")
    row = rows[0]
    mapped = PurePosixPath(row["rust"])
    require(not mapped.is_absolute() and ".." not in mapped.parts and mapped.parts[:1] == ("src",)
            and mapped.as_posix() == row["rust"] and mapped.suffix == ".rs" and mapped.parts in project,
            "invalid physical Rust test counterpart")
    report = json.loads(project[("go2rust-test-selection.json",)])
    retained = [r["name"] for r in report["roots"] if r["selected"]]
    require(retained == [selected], f"unexpected original root selection: {retained}")
    leaf = project[mapped.parts]
    compare = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", leaf)
    require(len(compare) == 1 and
            bytes(int(n) for n in compare[0].split(b",") if n.strip()) == expected,
            "retained Example does not assert exact original capture bytes")
    require(leaf.count(b"std::sync::Once::new()") == cells
            and leaf.count(b"crate::go_example::append(") == 1
            and leaf.index(b"crate::go_example::append(") > leaf.rindex(b"_g_done_rx.recv()")
            and all(leaf.count(x) == groups for x in (
                b"std::thread::scope(", b"sync_channel::<bool>(0)", b"_g_once_cell.call_once(",
                b"_g_done_tx.send(true)", b"_g_done_rx.recv()",
            )), "emitted crate did not preserve real Once cells, completion scopes, and post-join capture")
    return mapped, row, leaf


def rust_build(cargo, target, frozen, project, mapped, profile, env, dest, prefix):
    command = [cargo, "test", "--no-run", "--offline", "--locked", "--message-format=json"]
    if profile == "release":
        command.append("--release")
    env = env | {"CARGO_TARGET_DIR": str(target)}
    transcript = capture(command, frozen, env, dest, f"{prefix}-compile")
    parsed = [json.loads(line) for line in transcript.splitlines()]
    matches = [x for x in parsed if x.get("reason") == "compiler-artifact" and x.get("executable")
               and x["profile"]["test"] and x.get("fresh") is False]
    require(len(matches) == 1 and not any(x.get("reason") == "compiler-message"
            and x.get("message", {}).get("level") == "error" for x in parsed),
            f"{prefix}: expected one newly built Rust test executable")
    row = matches[0]
    built = Path(row["executable"])
    deps_dir = target / profile / "deps"
    require(not deps_dir.is_symlink() and not built.is_symlink()
            and built.parent == deps_dir and built.is_file()
            and re.fullmatch(r"go2rust_output-[0-9a-f]+", built.name),
            f"{prefix}: invalid fresh Rust executable")
    crate_root = (frozen / "src" / "lib.rs").resolve(strict=True)
    require(row.get("manifest_path") == str(frozen / "Cargo.toml") and "lib" in row["target"]["kind"]
            and Path(row["target"]["src_path"]).resolve(strict=True) == crate_root,
            f"{prefix}: test artifact is not from the frozen generated library")
    dep = readonly_physical_read(built.with_suffix(".d"), 1 << 20)
    (dest / f"{prefix}.dep-info").write_bytes(dep)
    target_rule = str(built).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    make = dep.decode().replace("\\\n", "")
    rules = [line[len(target_rule):] for line in make.splitlines() if line.startswith(target_rule)]
    require(len(rules) == 1, f"{prefix}: missing unique dependency rule for the linked test executable")
    linked_sources = set()
    for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", rules[0]):
        path = Path(re.sub(r"\\(.)", r"\1", token))
        linked_sources.add((frozen / path).resolve())
    frozen_sources = {frozen.joinpath(*path).resolve(strict=True)
                      for path in project if path[0] == "src" and path[-1].endswith(".rs")}
    expected_path = frozen.joinpath(*mapped.parts).resolve(strict=True)
    linked_rust = {path for path in linked_sources if path.suffix == ".rs"}
    require({expected_path, crate_root} <= linked_rust <= frozen_sources,
            f"{prefix}: exact executable Rust dependencies leave sealed crate or omit mapped source")
    return built, sha(dep)

def one_case(label, pkg, root, expected, cells, groups, source, compiler, work, dest, host, rust, runner, cargo):
    incoming = module(work / f"{label}-go", f"scoped-once-{label}", pkg)
    copied = incoming / "example_test.go"
    copied.write_bytes(source)
    go_test(work, dest, host, incoming, ".", root, f"go-{label}-copied")
    generated = work / f"{label}-generated"
    capture([compiler, "translate", "--source", incoming, "--package", ".", "--out", generated,
             "--tests", "examples", "--postprocess", "none", "--example-root", root],
            incoming, host, dest, f"translate-{label}")
    files = read_project(generated)
    archived = dest / f"{label}-snapshot"
    archive_project(archived, files)
    require(read_project(archived) == files, f"{label}: evidence archive changed while freezing")
    mapped, row, leaf = mapped_source(files, source, root, expected, cells, groups)
    require(copied.read_bytes() == source, f"{label}: original Go source changed")
    shutil.rmtree(incoming)
    shutil.rmtree(generated)
    require(not incoming.exists() and not generated.exists(),
            f"{label}: original Go or live emitted Rust remains at the translation path")

    modes = {}
    for profile in ("debug", "release"):
        prefix = f"rust-{label}-{profile}"
        build = work / f"{label}-{profile}-frozen"
        target = work / f"{label}-{profile}-target"
        require(not target.exists() and read_project(archived) == files,
                f"{prefix}: build is not fresh or evidence archive changed")
        archive_project(build, read_project(archived))
        require(read_project(build) == files, f"{prefix}: build clone differs from archived source")
        exe, dep = rust_build(cargo, target, build, files, mapped, profile, rust, dest, prefix)
        require(read_project(build) == files and read_project(archived) == files,
                f"{prefix}: Rust build changed the clone or evidence archive")
        listing = capture([exe, "--list", "--format", "terse"], work / "run", runner,
                          dest, f"{prefix}-listing", direct=True).decode().splitlines()
        entries = [line for line in listing if line.strip() and not re.fullmatch(r"1 tests?, 0 benchmarks?", line)]
        require(len(entries) == 1 and entries[0].endswith(": test") and
                entries[0][:-6].rsplit("::", 1)[-1].lower() == ("g_" + root).lower(),
                f"{prefix}: listing does not contain exactly the intended test and no benches")
        selected = entries[0][:-6]
        stdout = capture([exe, "--exact", selected, "--nocapture", "--test-threads", "1"],
                         work / "run", runner, dest, prefix, direct=True)
        require(b"running 1 test" in stdout and b"1 passed; 0 failed" in stdout and
                f"test {selected} ... ok".encode() in stdout,
                f"{prefix}: exact Example test or its capture assertion failed")
        require(read_project(build) == files and read_project(archived) == files,
                f"{prefix}: Rust test changed the clone or evidence archive")
        modes[profile] = {"root": selected, "run_stream_prefix": prefix, "dep_info_sha256": dep,
                          "exit_status": 0, "runtime_stderr_bytes": 0}

    return {"root": root, "original": label == "stock", "source_sha256": sha(source),
            "physical": {"original_map_row": row, "compiled_rust_sha256": sha(leaf)},
            "snapshot": inventory(files), "expected_capture_utf8": expected.decode(),
            "scope": {"cells": cells, "spawn_and_drain_groups": groups},
            "direct_go": f"go-{label}-copied", "direct_rust": modes}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_evidence", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    dest = args.fresh_evidence.absolute()
    dest.mkdir(mode=0o700)
    provenance = {"go_source_ref": GO_REF, "original_scope": ORIGINAL + " only ExampleOnce",
                  "pin": AUTHENTIC, "control_sha256": CONTROL_SHA, "compiler_sha256": sha(compiler.read_bytes())}
    (dest / "provenance.json").write_text(json.dumps(provenance, indent=2) + "\n")
    with tempfile.TemporaryDirectory(prefix="rg-stock-once-", dir=dest.parent) as temp:
        work = Path(temp)
        host, rust, runner, cargo, goroot, versions = tool_environment(work, dest)
        source = trusted_inputs(goroot, dest)
        go_test(work, dest, host, work, "sync", "ExampleOnce", "go-stock-canonical")
        examples = {}
        for label, pkg, root, expected, cells, groups in CASES:
            examples[label] = one_case(label, pkg, root, expected, cells, groups, source[label],
                                       compiler, work, dest, host, rust, runner, cargo)
        receipt = {"provenance": provenance, "tools": versions, "examples": examples,
                   "canonical_stock_stream_prefix": "go-stock-canonical",
                   "output_scope": "Actual test-host streams are retained; exact inner stdout is compared "
                                   "inside the unchanged Go Example and emitted Rust Example harness. "
                                   "Separate authored control is not stock coverage."}
        (dest / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
        print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
