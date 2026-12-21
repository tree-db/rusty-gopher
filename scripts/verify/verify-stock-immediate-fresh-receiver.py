#!/usr/bin/env python3
"""Replay an untouched Go run test and a separate lexical dispatch witness."""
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
import tempfile

if not __debug__:
    raise SystemExit("qualification assertions must be enabled; do not use Python -O")


HERE = Path(__file__).resolve().parent
shared = runpy.run_path(str(HERE / "verify-gbe-original-builtins.py"))
read_project, archive_project = shared["readable_project_files"], shared["archive_readable_project"]
read_deps = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))["regular_dep_info"]
GO_REV = "2dc996f71b0ebafb77e64433e58333e049488a3c"
SOURCE = "test/fixedbugs/issue57309.go"
PINS = {
    SOURCE: "ea0e6975d6d395c247bc73474be837e45582f998321e379129fd3a002a53ffe7",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
MODULE = "example.invalid/immediate-fresh-receiver"
WITNESS = b"""package main

type Axis interface{ Touch() }
type Face struct{ n int }
type Rim struct{}

func (*Face) Touch() {
	println(17)
}

func (*Rim) Touch() {
	println(23)
}

func main() {
	println(11)
	func() {
		Axis(&Face{}).Touch()
	}()
	func() {
		func() {
			Axis(&Rim{}).Touch()
		}()
	}()
	println(19)
}
"""
RAW_FILE, RAW_TOTAL = 256 * 1024, 4 * 1024 * 1024


def sha(data):
    return hashlib.sha256(data).hexdigest()


def pin_input(path, digest=None):
    data = read_deps(path)  # Regular stable single-link file, bounded before reading.
    if digest is not None:
        assert sha(data) == digest
    return data


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2, sort_keys=True) + "\n")


def identity(info):
    return info.st_dev, info.st_ino, info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns


class Capture:
    def __init__(self, scratch):
        self.scratch = scratch
        self.remaining = RAW_TOTAL

    def keep(self, destination, data):
        assert len(data) <= min(RAW_FILE, self.remaining)
        receipt = destination.open("xb")
        try:
            with receipt:
                written = receipt.write(data)
                if written != len(data):
                    raise OSError("short write to bounded qualification receipt")
        except (OSError, AssertionError):
            destination.unlink(missing_ok=True)
            raise
        self.remaining -= len(data)

    def run(self, argv, cwd, env, stem):
        with tempfile.TemporaryFile(dir=self.scratch) as out, tempfile.TemporaryFile(dir=self.scratch) as err:
            try:
                proc = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                                      stdout=out, stderr=err, timeout=90, check=False)
                status, recorded = proc.returncode, str(proc.returncode)
            except subprocess.TimeoutExpired:
                status, recorded = 124, "timeout"
            except OSError:
                status, recorded = 125, "launch-error"
            stem.with_suffix(".exit-status").write_text(recorded + "\n")
            outputs, omitted = {}, {}
            for name, handle in (("stdout", out), ("stderr", err)):
                before = os.fstat(handle.fileno())
                if (not stat.S_ISREG(before.st_mode) or before.st_nlink != 0
                        or not 0 <= before.st_size <= min(RAW_FILE, self.remaining)):
                    omitted[name] = "anonymous stable-file or byte-budget check refused"
                    continue
                handle.seek(0)
                data = handle.read(before.st_size + 1)
                if len(data) != before.st_size or identity(os.fstat(handle.fileno())) != identity(before):
                    omitted[name] = "private stream changed during bounded read"
                    continue
                try:
                    self.keep(stem.with_suffix("." + name), data)
                except (OSError, AssertionError):
                    omitted[name] = "bounded receipt could not be copied"
                    continue
                outputs[name] = data
            if omitted:
                write_json(stem.with_suffix(".omitted.json"), omitted)
            if status:
                print(f"{stem.name}: {recorded}; see scoped receipt", flush=True)
                raise SystemExit(status if status >= 0 else 128 - status)
            assert not omitted, (stem.name, omitted)
            return outputs["stdout"], outputs["stderr"]


def source_chain(snapshot, name, digest, method, expected_calls):
    manifest = json.loads(snapshot[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    assert not manifest.get("test_only_packages")
    assert snapshot[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                         b'edition = "2021"\npublish = false\n')
    [row] = manifest["files"]
    entry = Path("src/main.rs")
    leaf = Path("src/ported", Path(name).stem + ".rs")
    module = "p_" + sha(MODULE.encode())[:16]
    unit = "f_" + sha(name.encode())[:16]
    group = Path("src/groups", module, "mod.rs")
    assert (row["go"], row["sha256"], row["package"], row["role"], row["rust"]) == (
        name, digest, MODULE, "production", leaf.as_posix())
    root = snapshot[entry.parts].decode().splitlines()
    assert root.count(f'#[path="groups/{module}/mod.rs"] pub mod {module};') == 1
    assert root.count(f"fn main() {{ crate::{module}::g_main(); }}") == 1
    [load_leaf, reexports] = snapshot[group.parts].decode().splitlines()
    assert load_leaf == f'#[path="../../{leaf.relative_to("src").as_posix()}"] mod {unit};'
    imported = re.fullmatch(r"pub use " + unit + r"::\{([a-zA-Z0-9_,]+)\};", reexports)
    assert imported and imported[1].split(",").count("g_main") == 1
    body = snapshot[leaf.parts]
    assert body.count(b"let _g_iface = crate::go_scalar_iface::Closed_") == expected_calls
    assert body.count(("; _g_iface.g_" + method + "()").encode()) == expected_calls
    return entry, group, leaf, Path("src/go_scalar_iface.rs"), Path("src/go_ptr.rs")


def linked_binary(log, target, mode, crate, snapshot, chain):
    records = [json.loads(line) for line in log.splitlines()]
    assert [r["success"] for r in records if r["reason"] == "build-finished"] == [True]
    [row] = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")]
    assert (row["target"]["kind"], row["target"]["name"], row["profile"]["test"], row["fresh"]) == (
        ["bin"], "go2rust-output", False, False)
    assert row["manifest_path"] == str(crate / "Cargo.toml")
    assert Path(row["target"]["src_path"]) == crate / chain[0]
    binary = target / mode / "go2rust-output"
    assert Path(row["executable"]) == binary and binary.is_file() and binary.resolve(strict=True) == binary
    deps = binary.parent / "deps"
    assert deps.resolve(strict=True) == deps
    matches = []
    for n, path in enumerate(deps.iterdir()):
        assert n < 64
        if (re.fullmatch(r"go2rust_output-[0-9a-f]+", path.name)
                and not path.is_symlink() and path.is_file() and path.samefile(binary)):
            matches.append(path)
    [exact] = matches
    raw = read_deps(exact.with_suffix(".d"))
    rule = str(exact).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [inputs] = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
    sources = {(crate / re.sub(r"\\(.)", r"\1", token)).resolve(strict=True)
               for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)}
    assert {crate / rel for rel in chain} <= sources
    assert {p for p in sources if p.suffix == ".rs"} <= {
        crate.joinpath(*parts) for parts in snapshot if parts[-1].endswith(".rs")}
    return binary, raw


def replay(work, evidence, capture, label, name, source, expected, method, expected_calls, cli, go, native_env, rust_env):
    proof = evidence / label
    proof.mkdir()
    module = work / label
    module.mkdir()
    go_source = module / name
    go_mod = f"module {MODULE}\n\ngo 1.26.3\n".encode()
    go_source.write_bytes(source)
    (module / "go.mod").write_bytes(go_mod)
    (proof / "input.go.source").write_bytes(source)
    (proof / "input.go.mod").write_bytes(go_mod)
    native = work / (label + "-native")
    capture.run([go, "build", "-p", "1", "-buildvcs=false", "-o", native, "."],
                module, native_env, proof / "go-build")
    actual = capture.run([native], work, native_env, proof / "go-runtime")
    assert actual == expected
    native.unlink()
    emitted = work / (label + "-generated")
    capture.run([cli, "translate", "--source", module, "--package", ".", "--tests", "omit",
                 "--postprocess", "none", "--out", emitted], work, native_env, proof / "translate")
    frozen = read_project(emitted)
    archive = proof / "generated"
    archive_project(archive, frozen)
    write_json(proof / "snapshot.json", {"/".join(k): sha(v) for k, v in sorted(frozen.items())})
    assert pin_input(go_source) == source and pin_input(module / "go.mod") == go_mod
    chain = source_chain(frozen, name, sha(source), method, expected_calls)
    shutil.rmtree(module)
    shutil.rmtree(emitted)
    for mode in ("debug", "release"):
        crate = work / (label + "-sealed-" + mode)
        target = work / (label + "-target-" + mode)
        assert not target.exists() and not target.is_symlink() and not native.exists() and not module.exists()
        archive_project(crate, frozen)
        assert read_project(archive) == read_project(crate) == frozen
        mode_proof = proof / mode
        mode_proof.mkdir()
        release = ["--release"] if mode == "release" else []
        log, _ = capture.run(["cargo", "build", "--offline", "--locked", *release, "--message-format=json"],
                             crate, rust_env | {"CARGO_TARGET_DIR": str(target)}, mode_proof / "cargo-build")
        assert read_project(archive) == read_project(crate) == frozen
        try:
            binary, raw = linked_binary(log, target, mode, crate, frozen, chain)
            capture.keep(mode_proof / "rustc-dep-info.txt", raw)
        except (AssertionError, OSError, ValueError):
            write_json(mode_proof / "rustc-dep-info.omitted.json",
                       {"reason": "fresh linked source evidence missing, inconsistent, or over budget"})
            raise
        result = capture.run([binary], work, {"PATH": "", "HOME": rust_env["HOME"]}, mode_proof / "rust-runtime")
        assert result == actual == expected
        assert read_project(archive) == read_project(crate) == frozen
        write_json(mode_proof / "receipt.json", {
            "profile": mode, "exit_status": 0, "same_raw_streams": True,
            "required_physical_rust": {path.as_posix(): sha(frozen[path.parts]) for path in chain},
            "rustc_dep_info_sha256": sha(raw), "verified_archive_and_private_clone": True,
        })
        print(f"{label}/{mode} exact native-vs-Go-free Rust stdout/stderr; exit 0", flush=True)


def main():
    argp = argparse.ArgumentParser(description=__doc__)
    argp.add_argument("--binary", type=Path, required=True)
    argp.add_argument("--evidence", type=Path, required=True)
    args = argp.parse_args()
    cli = args.binary.resolve(strict=True)
    evidence = args.evidence.resolve()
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
    # The repository toolchain action selects rustup 1.93.1. Preserve
    # its provider environment for discovery, not in the Go-free build.
    provider = host | {key: os.environ[key] for key in ("RUSTUP_HOME", "RUSTUP_TOOLCHAIN") if key in os.environ}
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
    with cli.open("rb") as stream:
        compiler_sha = hashlib.file_digest(stream, "sha256").hexdigest()
    write_json(evidence / "provenance.json", {"commit": rev, "tree": tree, "compiler_sha256": compiler_sha,
        "go": "go1.26.3/linux/amd64/v1", "go_source_revision": GO_REV, "rust": "1.93.1",
        "rustc": rust_version.decode().strip(), "cargo": cargo_version.decode().strip()})
    for notice in ("LICENSE", "PATENTS"):
        (evidence / (notice + "-Go")).write_bytes(pin_input(goroot / notice, PINS[notice]))
    original = pin_input(goroot / SOURCE, PINS[SOURCE])
    with tempfile.TemporaryDirectory(prefix="rg-immediate-fresh-") as temp:
        work = Path(temp).resolve()
        tools = work / "rust-tools"
        home = work / "rust-home"
        tools.mkdir()
        home.mkdir()
        for tool in ("cargo", "rustc", "rustdoc"):
            (tools / tool).symlink_to((sysbin / tool).resolve(strict=True))
        for tool in ("cc", "gcc", "as", "ar", "ld"):
            location = shutil.which(tool, path=host["PATH"])
            assert location is not None
            (tools / tool).symlink_to(location)
        assert shutil.which("go", path=str(tools)) is None
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_INCREMENTAL": "0",
                "CARGO_PROFILE_DEV_DEBUG": "0", "CARGO_BUILD_JOBS": "1", "RUSTFLAGS": "-Awarnings"}
        capture = Capture(work)
        replay(work, evidence, capture, "stock", Path(SOURCE).name, original,
               (b"", b""), "M", 1, cli, go, host, rust)
        replay(work, evidence, capture, "authored", "main.go", WITNESS,
               (b"", b"11\n17\n23\n19\n"), "Touch", 2, cli, go, host, rust)


if __name__ == "__main__":
    main()
