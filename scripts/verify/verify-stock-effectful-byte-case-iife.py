#!/usr/bin/env python3
"""Qualify unchanged issue24937.go and a separately authored lazy-case control."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import tempfile


if not __debug__:
    raise SystemExit("qualification assertions must be enabled; do not use Python -O")


HERE = Path(__file__).resolve().parent
support = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
Capture = support["Capture"]
read_project, archive_project = support["read_project"], support["archive_project"]
pin_input, sha, write_json = support["pin_input"], support["sha"], support["write_json"]
linked_binary = support["linked_binary"]
REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
ORIGINAL = "test/fixedbugs/issue24937.go"
ORIGINAL_SHA = "180a807334714950dfb39cb7d7eb83ec4fbcae4cf263f6f71c9450809610ee08"
MODULE = "example.invalid/effectful-byte-case"

WITNESS = b"""package main

func main() {
	skipped := []byte{'a', 'q'}
	switch string(skipped) {
	case "aq":
		println("early")
	case func() string { skipped[1] = 'x'; return "ax" }():
		println("late")
	}
	println(skipped[1])

	written := []byte{'b', 'y'}
	switch string(written) {
	case "never":
		println("unexpected")
	case func() string { written[1] = 'z'; return "bz" }():
		println("changed tag")
	default:
		println("snapshot")
	}
	println(written[1])
}
"""
WITNESS_STDERR = b"early\n113\nsnapshot\n122\n"


def source_chain(frozen, name, data, expected_cases):
    assert frozen[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                       b'edition = "2021"\npublish = false\n')
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    [row] = manifest["files"]
    leaf = Path("src/ported", Path(name).stem + ".rs")
    entry = Path("src/main.rs")
    module = "p_" + sha(MODULE.encode())[:16]
    unit = "f_" + sha(name.encode())[:16]
    group = Path("src/groups", module, "mod.rs")
    assert (row["go"], row["sha256"], row["package"], row["role"], row["rust"]) == (
        name, sha(data), MODULE, "production", leaf.as_posix())
    assert frozen[group.parts].decode().splitlines() == [
        f'#[path="../../{leaf.relative_to("src").as_posix()}"] mod {unit};',
        f"pub use {unit}::{{g_main}};",
    ]
    top = frozen[entry.parts].decode().splitlines()
    assert top.count(f'#[path="groups/{module}/mod.rs"] pub mod {module};') == 1
    runtime = (Path("src/go_string.rs"), Path("src/go_slice.rs"))
    if ("src", "go_terminal_text_panic.rs") in frozen:
        assert top.count("mod go_terminal_text_panic;") == 1
        dispatch = f"fn main() {{ crate::go_terminal_text_panic::run(crate::{module}::g_main); }}"
        runtime += (Path("src/go_terminal_text_panic.rs"),)
    else:
        dispatch = f"fn main() {{ crate::{module}::g_main(); }}"
    assert [line for line in top if line.startswith("fn main(")] == [dispatch]
    body = frozen[leaf.parts]
    # These names come from the existing typed snapshot/switch/store lowering.
    # Each selected case's physical store has to follow its own snapshot.
    snapshots = body.split(b"let _g_switch_tag: ")[1:]
    assert len(snapshots) == expected_cases
    for arm in snapshots:
        [tag, after] = arm.split(b".with_values(crate::go_string::Str::new)", 1)
        assert b"_g_slice_target.set(" not in tag and after.count(b"_g_slice_target.set(") == 1
    return entry, group, leaf, *runtime


def qualify(work, proof, capture, label, name, data, want, cli, go, host, rust):
    source = work / (label + "-source")
    source.mkdir()
    root = proof / label
    root.mkdir()
    module_bytes = f"module {MODULE}\n\ngo 1.26.3\n".encode()
    (source / "go.mod").write_bytes(module_bytes)
    (source / name).write_bytes(data)
    (root / "input.go.source").write_bytes(data)
    (root / "input.go.mod").write_bytes(module_bytes)
    native = work / (label + "-go")
    capture.run([go, "build", "-p", "1", "-buildvcs=false", "-o", native, "."], source, host, root / "go-build")
    actual = capture.run([native], work, host, root / "go-runtime")
    assert actual == (b"", want)
    native.unlink()
    generated = work / (label + "-generated")
    capture.run([cli, "translate", "--source", source, "--package", ".", "--tests", "omit",
                 "--postprocess", "none", "--out", generated], work, host, root / "translate")
    frozen = read_project(generated)
    retained = root / "generated"
    archive_project(retained, frozen)
    write_json(root / "snapshot.json", {"/".join(k): sha(v) for k, v in sorted(frozen.items())})
    assert pin_input(source / name) == data and pin_input(source / "go.mod") == module_bytes
    chain = source_chain(frozen, name, data, 1 if label == "stock" else 2)
    shutil.rmtree(source)
    shutil.rmtree(generated)
    for mode in ("debug", "release"):
        crate = work / (label + "-sealed-" + mode)
        target = work / (label + "-target-" + mode)
        assert not target.exists() and not target.is_symlink() and not source.exists() and not native.exists()
        archive_project(crate, frozen)
        assert read_project(retained) == read_project(crate) == frozen
        receipt = root / mode
        receipt.mkdir()
        release = ["--release"] if mode == "release" else []
        log, _ = capture.run(["cargo", "build", "--locked", "--offline", *release, "--message-format=json"],
                             crate, rust | {"CARGO_TARGET_DIR": str(target)}, receipt / "cargo-build")
        assert read_project(retained) == read_project(crate) == frozen
        try:
            binary, raw = linked_binary(log, target, mode, crate, frozen, chain)
            capture.keep(receipt / "rustc-dep-info.txt", raw)
        except (OSError, ValueError, AssertionError):
            write_json(receipt / "rustc-dep-info.omitted.json",
                       {"reason": "fresh linked source evidence missing, inconsistent, or over budget"})
            raise
        assert capture.run([binary], work, {"PATH": "", "HOME": rust["HOME"]},
                           receipt / "rust-runtime") == actual
        assert read_project(retained) == read_project(crate) == frozen
        write_json(receipt / "receipt.json", {
            "mode": mode, "exit_status": 0, "same_raw_streams": True,
            "sources": {s.as_posix(): sha(frozen[s.parts]) for s in chain},
            "rustc_dep_info_sha256": sha(raw), "verified_archive_and_private_clone": True,
        })
        print(f"{label}/{mode}: exact native Go and Go-free Rust streams; exit 0", flush=True)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", type=Path, required=True)
    p.add_argument("--evidence", type=Path, required=True)
    a = p.parse_args()
    cli, evidence = a.binary.resolve(strict=True), a.evidence.resolve()
    evidence.mkdir(mode=0o700)
    host = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LC_ALL": "C",
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOTOOLCHAIN": "local",
            "GOARCH": "amd64", "GOAMD64": "v1", "GOOS": "linux", "GODEBUG": "", "CGO_ENABLED": "0",
            "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "1"}
    go = shutil.which("go", path=host["PATH"])
    rustc = shutil.which("rustc", path=host["PATH"])
    assert go and rustc
    assert subprocess.check_output([go, "version"], env=host, timeout=10) == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(subprocess.check_output([go, "env", "GOROOT"], env=host, timeout=10).decode().strip()).resolve()
    provider = host | {key: os.environ[key] for key in ("RUSTUP_HOME", "RUSTUP_TOOLCHAIN") if key in os.environ}
    provider.setdefault("RUSTUP_TOOLCHAIN", "1.93.1")
    assert provider["RUSTUP_TOOLCHAIN"] == "1.93.1"
    chosen = Path(subprocess.check_output([rustc, "--print", "sysroot"], env=provider, timeout=10).decode().strip())
    sysbin = (chosen / "bin").resolve(strict=True)
    rust_version = subprocess.check_output([sysbin / "rustc", "--version"], env=host, timeout=10)
    cargo_version = subprocess.check_output([sysbin / "cargo", "--version"], env=host, timeout=10)
    assert rust_version.startswith(b"rustc 1.93.1 ") and cargo_version.startswith(b"cargo 1.93.1 ")
    rev = subprocess.check_output(["git", "-C", HERE, "rev-parse", "HEAD"], timeout=10).decode().strip()
    tree = subprocess.check_output(["git", "-C", HERE, "rev-parse", "HEAD^{tree}"], timeout=10).decode().strip()
    assert os.environ.get("GITHUB_SHA", rev) == rev
    with cli.open("rb") as stream:
        compiler = hashlib.file_digest(stream, "sha256").hexdigest()
    write_json(evidence / "provenance.json", {"commit": rev, "tree": tree, "compiler_sha256": compiler,
        "go_source_revision": REVISION, "go": "go1.26.3/linux/amd64/v1", "rust": "1.93.1",
        "rustc": rust_version.decode().strip(), "cargo": cargo_version.decode().strip()})
    for notice in ("LICENSE", "PATENTS"):
        (evidence / (notice + "-Go")).write_bytes(pin_input(goroot / notice, support["PINS"][notice]))
    original = pin_input(goroot / ORIGINAL, ORIGINAL_SHA)
    with tempfile.TemporaryDirectory(prefix="rg-effectful-byte-case-") as temp:
        work = Path(temp).resolve()
        tools, home = work / "tools", work / "home"
        tools.mkdir()
        home.mkdir()
        for tool in ("cargo", "rustc", "rustdoc"):
            (tools / tool).symlink_to((sysbin / tool).resolve(strict=True))
        for tool in ("cc", "gcc", "as", "ar", "ld"):
            path = shutil.which(tool, path=host["PATH"])
            assert path is not None
            (tools / tool).symlink_to(Path(path).resolve(strict=True))
        assert shutil.which("go", path=str(tools)) is None
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_INCREMENTAL": "0",
                "CARGO_PROFILE_DEV_DEBUG": "0", "CARGO_BUILD_JOBS": "1", "RUSTFLAGS": "-Awarnings"}
        capture = Capture(work)
        qualify(work, evidence, capture, "stock", Path(ORIGINAL).name, original, b"", cli, go, host, rust)
        qualify(work, evidence, capture, "authored", "main.go", WITNESS, WITNESS_STDERR, cli, go, host, rust)


if __name__ == "__main__":
    main()
