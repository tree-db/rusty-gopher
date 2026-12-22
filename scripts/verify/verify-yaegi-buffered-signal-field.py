"""Replay untouched Yaegi select12.go plus a distinct valid queue identity control."""

import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import tempfile

ROOT = Path(__file__).resolve().parents[2]
PIN = "e622b4e3a12c394e0e784e0447a8bbfefb56b782"
DONOR_TREE = "5151bd0aa38b14345ca6bf6e2ab3f83a20f2f785"
ORIGINAL = "_test/select12.go"
PINS = {
    ORIGINAL: (
        "2db79c5f5b2c01c845b416fc25eaab2777806d99",
        "5fe100d19e764b764499d7939e3131f117924b04003da60318b48b6eacda1a69",
    ),
    "LICENSE": (
        "6b2b3331589de69f16d1fbcf4eb4b11db9bb859f",
        "9aaa5d967b90e8e460c31214618517a1fb49810fbc79ebc78df0c7c81259aff6",
    ),
}
CONTROL = b"""package main

type SignalBox struct {
	pending chan struct{}
}

func (owner *SignalBox) Try() {
	select {
	default:
		println("full")
	case owner.pending <- struct{}{}:
		println("accepted")
	}
}

func main() {
	first := &SignalBox{pending: make(chan struct{}, 1)}
	second := &SignalBox{pending: make(chan struct{}, 2)}
	first.Try()
	first.Try()
	second.Try()
	second.Try()
	second.Try()
	<-first.pending
	first.Try()
	println("done")
}
"""
EXPECTED_ORIGINAL = b"sent\nbye\n"
EXPECTED_CONTROL = b"accepted\nfull\naccepted\naccepted\nfull\naccepted\ndone\n"


def load(name, rel):
    spec = importlib.util.spec_from_file_location(name, ROOT / rel)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def replay(work, evidence, source_bytes, file, expected, capacities, receives,
           compiler, probe, snapshot, env, build_env, run_env):
    evidence.mkdir()
    source = work / "go"
    target = work / "translated"
    proved = work / "verified-rust"
    run_dir = work / "empty"
    source.mkdir(parents=True)
    run_dir.mkdir()
    (source / "go.mod").write_text("module upstream.invalid/signal-field\n\ngo 1.26.3\n")
    entry = source / file
    entry.write_bytes(source_bytes)
    (evidence / (file + ".source")).write_bytes(source_bytes)

    def command(name, args, cwd, cmd_env):
        p = probe.run_recorded(evidence, name, args, cwd, cmd_env, timeout=90)
        assert p is not None and p.returncode == 0, name
        return p

    go = work / "native"
    command("go-build", ["go", "build", "-trimpath", "-buildvcs=false", "-o", go, "./" + file], source, env)
    native = command("go", [go], run_dir, run_env)
    assert (native.stdout, native.stderr) == (b"", expected)
    command("translate", [compiler, "translate", "--source", source, "--entry-file", "./" + file,
                          "--postprocess", "none", "--out", target], source, env)
    # Freeze one descriptor-checked byte map. Neither Cargo invocation can
    # read from the original translation tree or mutate the evidence snapshot.
    files = snapshot.readable_project_files(target)
    archive = evidence / "generated"
    snapshot.archive_readable_project(archive, files)
    if snapshot.readable_project_files(archive) != files:
        raise ValueError("retained Rust project differs from the authenticated map")
    index = {"/".join(parts): {"bytes": len(data), "sha256": probe.sha(data)} for parts, data in sorted(files.items())}
    (evidence / "generated-index.json").write_text(json.dumps(index, indent=2) + "\n")
    manifest = json.loads(files[("go2rust-manifest.json",)])
    [mapped] = manifest["files"]
    assert (mapped["go"], mapped["role"], mapped["sha256"]) == (file, "production", probe.sha(source_bytes))
    rel = PurePosixPath(mapped["rust"])
    assert not rel.is_absolute() and rel.parts[0] == "src" and ".." not in rel.parts and rel.suffix == ".rs"
    code = files[rel.parts].decode()
    assert re.findall(r"crate::go_channel::Channel::<\(\)>::new\((\d+)\)", code) == [str(n) for n in capacities]
    assert "if _g_signal_queue.can_send()" in code and "_g_signal_queue.send(_g_signal_token)" in code
    assert code.count(".recv()") == receives
    snapshot.archive_readable_project(proved, files)
    if snapshot.readable_project_files(proved) != files:
        raise ValueError("fresh Rust build clone differs from the authenticated map")
    shutil.rmtree(target)
    shutil.rmtree(source)
    go.unlink()
    receipt = {"go": {"exit": 0, "stdout_bytes": len(native.stdout), "stderr_bytes": len(native.stderr)}}
    for mode in ("debug", "release"):
        build_dir = work / ("target-" + mode)
        args = ["cargo", "build", "--offline", "--locked", "--message-format=json"]
        if mode == "release":
            args.append("--release")
        if snapshot.readable_project_files(proved) != files:
            raise ValueError(f"{mode} build input differs from the authenticated Rust map")
        build = command(mode + "-build", args, proved, build_env | {"CARGO_TARGET_DIR": str(build_dir)})
        binary, dep_info = probe.freshly_compiled_rust_binary(
            build.stdout.splitlines(), build_dir, mode, proved, proved.joinpath(*rel.parts)
        )
        (evidence / (mode + ".rustc-dep-info")).write_bytes(dep_info)
        if snapshot.readable_project_files(proved) != files:
            raise ValueError(f"{mode} build changed the authenticated Rust map")
        result = command(mode, [binary], run_dir, run_env)
        assert (result.stdout, result.stderr) == (native.stdout, native.stderr), mode
        receipt[mode] = {"exit": 0, "stdout_bytes": len(result.stdout), "stderr_bytes": len(result.stderr),
                         "rustc_dep_info_sha256": probe.sha(dep_info)}
    return receipt


def verify(compiler, donor, evidence):
    assert __debug__
    probe = load("pinned_numeric_harness", "audits/go-testdir-run/run.py")
    snapshot = load("bounded_physical_snapshot", "scripts/verify/verify-gbe-original-builtins.py")
    evidence.mkdir()
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
               GOSUMDB="off", GOTELEMETRY="off")
    for key in ("GOCOMPILEDEBUG", "GODEBUG", "RUSTFLAGS", "RUSTC", "RUSTC_WRAPPER", "CARGO_ENCODED_RUSTFLAGS",
                "CARGO_TARGET_DIR"):
        env.pop(key, None)

    def read(name, cwd, args):
        p = probe.run_recorded(evidence, name, args, cwd, env, timeout=20)
        assert p is not None and p.returncode == 0, name
        return p.stdout

    checkout = read("checkout", ROOT, ["git", "--no-replace-objects", "show", "-s", "--format=%H%n%T", "HEAD"])
    commit, tree = checkout.decode().splitlines()
    (evidence / "provenance.json").write_text(json.dumps(
        dict(commit=commit, tree=tree, compiler_sha256=probe.sha(compiler.read_bytes()),
             donor=PIN, donor_tree=DONOR_TREE, fixture=ORIGINAL, pins=PINS, run=os.getenv("GITHUB_RUN_ID"),
             attempt=os.getenv("GITHUB_RUN_ATTEMPT")), indent=2) + "\n")
    donor_head = read("donor", donor, ["git", "--no-replace-objects", "show", "-s", "--format=%H%n%T", "HEAD"])
    assert donor_head.decode().splitlines() == [PIN, DONOR_TREE]
    pins = {}
    for file, (blob, digest) in PINS.items():
        raw = (donor / file).read_bytes()
        assert probe.sha(raw) == digest and hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest() == blob
        pins[file] = raw
    (evidence / "YAEGI-LICENSE").write_bytes(pins["LICENSE"])
    assert read("go-version", ROOT, ["go", "version"]) == b"go version go1.26.3 linux/amd64\n"
    rust = Path(os.fsdecode(read("rust-sysroot", ROOT, ["rustc", "--print", "sysroot"]).strip())).resolve() / "bin"
    rv = read("rust-version", ROOT, [rust / "rustc", "-vV"])
    assert b"release: 1.93.1" in rv.splitlines() and b"host: x86_64-unknown-linux-gnu" in rv.splitlines()
    with tempfile.TemporaryDirectory(prefix="rg-yaegi-signal-field-") as tmp:
        work = Path(tmp)
        tools, home, empty = (work / leaf for leaf in ("tools", "home", "empty-path"))
        for directory in (tools, home, empty):
            directory.mkdir()
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            path = rust / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            assert path
            (tools / name).symlink_to(path)
        assert shutil.which("go", path=str(tools)) is None
        run_env = {"PATH": str(empty), "HOME": str(home), "LC_ALL": "C"}
        build_env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                     "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0"}
        original = replay(work / "original", evidence / "original", pins[ORIGINAL], "select12.go",
                          EXPECTED_ORIGINAL, [1], 0, compiler, probe, snapshot, env, build_env, run_env)
        control = replay(work / "control", evidence / "control", CONTROL, "identity.go",
                         EXPECTED_CONTROL, [1, 2], 1, compiler, probe, snapshot, env, build_env, run_env)
    (evidence / "receipt.json").write_text(json.dumps(
        dict(original=original, authored_control=control, scopes=["Yaegi select12.go", "independent control"]),
        indent=2) + "\n")
    print("PASS: original Yaegi select12.go and separate buffered queue identity control.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "yaegi_checkout", "evidence"):
        parser.add_argument(name, type=Path)
    args = parser.parse_args()
    verify(args.compiler.resolve(strict=True), args.yaegi_checkout.resolve(strict=True), args.evidence.resolve())
