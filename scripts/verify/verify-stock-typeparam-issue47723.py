#!/usr/bin/env python3
"""Qualify the unchanged official Go generic fixed-array read in issue47723.go."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import tempfile
from types import FunctionType


if not __debug__:
    raise SystemExit("qualification assertions must be enabled; do not use Python -O")


HERE = Path(__file__).resolve().parent
helper = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
Capture, pin_input, sha = helper["Capture"], helper["pin_input"], helper["sha"]
read_project, archive_project = helper["read_project"], helper["archive_project"]
write_json, linked_binary = helper["write_json"], helper["linked_binary"]
REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
ORIGINAL = "test/typeparam/issue47723.go"
INPUT_SHA = "69b0a9c973eb5135862b98afab23ff7c415ac6f658c6a0c5c61def3d46ca8733"
MODULE = "example.invalid/official-generic-owned-array"


def actual_chain(frozen):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    name = Path(ORIGINAL).name
    entry = Path("src/main.rs")
    leaf = Path("src/ported/issue47723.rs")
    mod = "p_" + sha(MODULE.encode())[:16]
    unit = "f_" + sha(name.encode())[:16]
    group = Path("src/groups", mod, "mod.rs")
    [row] = manifest["files"]
    assert (row["go"], row["package"], row["rust"], row["role"], row["sha256"]) == (
        name, MODULE, leaf.as_posix(), "production", INPUT_SHA)
    [spec] = json.loads(frozen[("go2rust-specializations.json",)])
    assert (spec["package"], spec["function"], spec["go_type_args"]) == (MODULE, "f", ["int"])
    assert not spec.get("test_only")
    symbol = spec["rust_symbol"]
    assert re.fullmatch(r"[A-Za-z_][A-Za-z_0-9]*", symbol)
    assert frozen[group.parts].decode().splitlines() == [
        f'#[path="../../{leaf.relative_to("src").as_posix()}"] mod {unit};',
        f"pub use {unit}::{{g_main}};",
        f"pub(crate) use {unit}::{{{symbol}}};",
    ]
    top = frozen[entry.parts].decode().splitlines()
    assert top == [
        "#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
        "non_upper_case_globals, unreachable_code)]",
        "pub mod go_string;",
        f'#[path="groups/{mod}/mod.rs"] pub mod {mod};',
        f"fn main() {{ crate::{mod}::g_main(); }}",
    ]
    body = frozen[leaf.parts].decode()
    assert f"pub(crate) fn {symbol}() -> i64" in body
    assert "let mut g_a: [i64; 1] = std::array::from_fn(|_| Default::default());" in body
    expected_load = ('return ((g_a).clone())[usize::try_from({ (0i64) })'
                     '.expect("slice bound out of range")].clone();')
    assert sum(line.strip() == expected_load for line in body.splitlines()) == 1
    assert body.count(f"crate::{mod}::{symbol}()") == 1
    return entry, group, leaf, Path("src/go_string.rs")


def linked_owned_array_binary(log, target, mode, crate, frozen, chain):
    _, group, leaf, _ = chain
    # Rust's active #[path] can leave one literal ../../ hop in dep-info.
    # Accept that spelling only for our checked group-to-leaf relationship.
    alias = group.parent / "../.." / leaf.relative_to("src")
    assert crate.is_absolute()
    assert set(chain) <= {Path(*parts) for parts in frozen if parts[-1].endswith(".rs")}

    def escape(path):
        return str(path).replace("\\", "\\\\").replace(" ", "\\ ")

    spellings = {source: source for source in chain}
    spellings[alias] = leaf
    allowed = {}
    for spelling, physical in spellings.items():
        allowed[escape(spelling)] = physical
        allowed[escape(crate / spelling)] = physical
    checked = []

    def read_scoped(path):
        assert not checked
        raw = helper["read_deps"](path)
        rule = escape(path.with_suffix("")) + ": "
        [inputs] = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
        tokens = re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)
        assert " ".join(tokens) == inputs
        assert len(tokens) == len(chain) and all(token in allowed for token in tokens)
        assert {allowed[token] for token in tokens} == set(chain)
        checked.append(raw)
        return raw

    # Keep the established binary selection and physical binding. This private
    # function instance sees exactly the bytes checked above before it can
    # resolve any source token, with no reread or mutation of the shared helper.
    scoped = FunctionType(linked_binary.__code__, linked_binary.__globals__ | {"read_deps": read_scoped},
                          linked_binary.__name__, linked_binary.__defaults__, linked_binary.__closure__)
    binary, raw = scoped(log, target, mode, crate, frozen, chain)
    assert checked == [raw]
    return binary, raw


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    cli, evidence = args.binary.resolve(strict=True), args.evidence.resolve()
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
    provider = host | {k: os.environ[k] for k in ("RUSTUP_HOME", "RUSTUP_TOOLCHAIN") if k in os.environ}
    provider.setdefault("RUSTUP_TOOLCHAIN", "1.93.1")
    assert provider["RUSTUP_TOOLCHAIN"] == "1.93.1"
    sysroot = Path(subprocess.check_output([rustc, "--print", "sysroot"], env=provider, timeout=10).decode().strip())
    sysbin = (sysroot / "bin").resolve(strict=True)
    rust_version = subprocess.check_output([sysbin / "rustc", "--version"], env=host, timeout=10)
    cargo_version = subprocess.check_output([sysbin / "cargo", "--version"], env=host, timeout=10)
    assert rust_version.startswith(b"rustc 1.93.1 ") and cargo_version.startswith(b"cargo 1.93.1 ")
    rev = subprocess.check_output(["git", "-C", HERE, "rev-parse", "HEAD"], timeout=10).decode().strip()
    tree = subprocess.check_output(["git", "-C", HERE, "rev-parse", "HEAD^{tree}"], timeout=10).decode().strip()
    assert os.environ.get("GITHUB_SHA", rev) == rev
    with cli.open("rb") as r:
        compiler = hashlib.file_digest(r, "sha256").hexdigest()
    write_json(evidence / "provenance.json", {"commit": rev, "tree": tree, "compiler_sha256": compiler,
        "go_source_revision": REVISION, "go": "go1.26.3/linux/amd64/v1", "rust": "1.93.1",
        "rustc": rust_version.decode().strip(), "cargo": cargo_version.decode().strip()})
    stock = pin_input(goroot / ORIGINAL, INPUT_SHA)
    for notice in ("LICENSE", "PATENTS"):
        (evidence / (notice + "-Go")).write_bytes(pin_input(goroot / notice, helper["PINS"][notice]))
    with tempfile.TemporaryDirectory(prefix="rg-official-typeparam-issue47723-") as temp:
        work = Path(temp).resolve()
        capture = Capture(work)
        source, generated, native = (work / n for n in ("source", "generated", "native-go"))
        source.mkdir()
        input_path = source / Path(ORIGINAL).name
        input_path.write_bytes(stock)
        module = f"module {MODULE}\n\ngo 1.26.3\n".encode()
        (source / "go.mod").write_bytes(module)
        (evidence / "input.go.source").write_bytes(stock)
        (evidence / "input.go.mod").write_bytes(module)
        capture.run([go, "build", "-p", "1", "-buildvcs=false", "-o", native, "."], source, host, evidence / "go-build")
        native_streams = capture.run([native], work, host, evidence / "go-runtime")
        assert native_streams == (b"", b"")
        native.unlink()
        capture.run([cli, "translate", "--source", source, "--package", ".", "--tests", "omit",
                     "--postprocess", "none", "--out", generated], work, host, evidence / "translate")
        frozen = read_project(generated)
        retained = evidence / "generated"
        archive_project(retained, frozen)
        write_json(evidence / "snapshot.json", {"/".join(k): sha(v) for k, v in sorted(frozen.items())})
        assert pin_input(input_path, INPUT_SHA) == stock and pin_input(source / "go.mod") == module
        chain = actual_chain(frozen)
        shutil.rmtree(source)
        shutil.rmtree(generated)
        tools, home = work / "rust-tools", work / "rust-home"
        tools.mkdir()
        home.mkdir()
        for tool in ("cargo", "rustc", "rustdoc"):
            (tools / tool).symlink_to((sysbin / tool).resolve(strict=True))
        for tool in ("cc", "gcc", "as", "ar", "ld"):
            location = shutil.which(tool, path=host["PATH"])
            assert location
            (tools / tool).symlink_to(Path(location).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0",
                "CARGO_PROFILE_DEV_DEBUG": "0", "RUSTFLAGS": "-Awarnings"}
        for mode in ("debug", "release"):
            record = evidence / mode
            record.mkdir()
            crate, target = (work / f"{name}-{mode}" for name in ("sealed", "target"))
            assert not target.exists() and not target.is_symlink() and not native.exists() and not source.exists()
            archive_project(crate, frozen)
            assert read_project(retained) == read_project(crate) == frozen
            release = ["--release"] if mode == "release" else []
            log, _ = capture.run(["cargo", "build", "--locked", "--offline", *release, "--message-format=json"],
                                 crate, rust | {"CARGO_TARGET_DIR": str(target)}, record / "cargo-build")
            assert read_project(retained) == read_project(crate) == frozen
            try:
                binary, raw = linked_owned_array_binary(log, target, mode, crate, frozen, chain)
                capture.keep(record / "rustc-dep-info.txt", raw)
            except (AssertionError, OSError, ValueError):
                write_json(record / "rustc-dep-info.omitted.json",
                           {"reason": "fresh linked source evidence missing, inconsistent, or over budget"})
                raise
            assert capture.run([binary], work, {"PATH": "", "HOME": str(home)}, record / "rust-runtime") == native_streams
            assert read_project(retained) == read_project(crate) == frozen
            write_json(record / "receipt.json", {"profile": mode, "exit_status": 0,
                "same_raw_streams": True, "verified_archive_and_private_clone": True,
                "linked_sources": {s.as_posix(): sha(frozen[s.parts]) for s in chain},
                "dep_inputs_lexically_scoped": True,
                "rustc_dep_info_sha256": sha(raw)})
            print(f"issue47723.go {mode}: exact native and Go-free Rust streams, exit 0", flush=True)


if __name__ == "__main__":
    main()
