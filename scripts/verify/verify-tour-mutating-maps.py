"""Replay unchanged Go Tour mutating-maps.go as a named command."""
# Upstream golang/tour 32dc98293039864d9aa3abaee017588d00a77a05,
# content/prog/tour/mutating-maps.go (Git blob 8147ab4171753672264614416224b5dc3c4d7639).
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

DIGEST = "ef2c89d5a5beefac7739be83e75a22a5281d3dfec4e5941f32d747468387fbbc"


def run(args, cwd, env, limit=120):
    return subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=limit)


def capture(report, name, result):
    (report / (name + ".stdout")).write_bytes(result.stdout)
    (report / (name + ".stderr")).write_bytes(result.stderr)
    (report / (name + ".status")).write_text(str(result.returncode) + "\n")
    if result.returncode:
        raise RuntimeError(f"{name} returned {result.returncode}: {result.stderr.decode(errors='replace')}")


def verify(cli, origin, report):
    assert __debug__
    report.mkdir()
    cwd = Path.cwd()
    env = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                            GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                            GOTOOLCHAIN="local", GOTELEMETRY="off", GOPROXY="off",
                            GOSUMDB="off", CARGO_NET_OFFLINE="true")
    gov = run(["go", "version"], cwd, env)
    assert gov.returncode == 0 and gov.stdout.strip() == b"go version go1.26.3 linux/amd64"
    raw = origin.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == DIGEST
    (report / "mutating-maps.go").write_bytes(raw)
    shutil.copyfile(Path(__file__).resolve().parents[2] / "oracle/go-tour-workers/LICENSE",
                    report / "LICENSE-Go-Tour")
    identity = run(["git", "show", "-s", "--format=%H%n%T", "HEAD"], cwd, env)
    assert identity.returncode == 0
    commit, tree = identity.stdout.decode().splitlines()
    (report / "PROVENANCE.json").write_text(json.dumps(
        dict(commit=commit, tree=tree, sha256=hashlib.sha256(cli.read_bytes()).hexdigest(),
             go=gov.stdout.decode().strip(), original_sha256=DIGEST), indent=2) + "\n")
    with tempfile.TemporaryDirectory(prefix="rg-tour-maps-") as tmp:
        w = Path(tmp)
        source, target, tools = (w / n for n in ("source", "generated", "tools"))
        source.mkdir()
        tools.mkdir()
        (source / "go.mod").write_text("module upstream.invalid/tour-maps\n\ngo 1.26.3\n")
        nested = source / "lesson"
        nested.mkdir()
        (nested / "mutating-maps.go").write_bytes(raw)
        native = run(["go", "run", "./lesson/mutating-maps.go"], source, env)
        capture(report, "go", native)
        expected = b"The value: 42\nThe value: 48\nThe value: 0\nThe value: 0 Present? false\n"
        assert (native.stdout, native.stderr) == (expected, b"")
        translated = run([cli, "translate", "--source", source, "--entry-file",
                          "./lesson/mutating-maps.go", "--out", target], source, env)
        if translated.returncode and target.exists():
            raise RuntimeError("failed translation published a crate")
        capture(report, "translate", translated)
        manifest = json.loads((target / "go2rust-manifest.json").read_bytes())
        [row] = manifest["files"]
        assert (row["go"], row["sha256"]) == ("lesson/mutating-maps.go", DIGEST)
        counterpart = (target / row["rust"]).resolve(strict=True)
        assert counterpart.is_relative_to(target / "src") and counterpart.suffix == ".rs"
        post = json.loads((target / "go2rust-postprocess.json").read_bytes())
        assert post["mode"] == "fix"
        code = re.sub(r"(?m)^\s*//[^\n]*", "", counterpart.read_text())
        [main] = re.findall(r"(?ms)^\s*(?:pub(?:\(crate\))?\s+)?fn g_main\s*\(\s*\)[^{]*\{(.*?)^\}", code)
        ops = re.findall(r"\.\s*(put|get|delete|get_ok)\s*\(", main)
        assert ops == ["put", "get", "put", "get", "delete", "get", "get_ok"], ops
        (report / "static-map-operations.json").write_text(json.dumps(ops) + "\n")
        shutil.copytree(target, report / "generated")
        shutil.rmtree(source)
        rust_root = run(["rustc", "--print", "sysroot"], cwd, env)
        assert rust_root.returncode == 0
        rust = Path(os.fsdecode(rust_root.stdout.strip())) / "bin"
        rustv = run([rust / "rustc", "--version"], cwd, env)
        assert rustv.returncode == 0 and rustv.stdout.startswith(b"rustc 1.93.1 ")
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to(rust / name)
        for name in ("cc", "gcc", "as", "ar", "ld"):
            (tools / name).symlink_to(shutil.which(name))
        assert shutil.which("go", path=str(tools)) is None
        home = w / "home"
        home.mkdir()
        rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                        CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")
        for profile in ("debug", "release"):
            result = run(["cargo", "run", "--offline", "--locked", "--quiet",
                          *(["--release"] if profile == "release" else [])], target, rust_env)
            capture(report, profile, result)
            assert (result.stdout, result.stderr) == (native.stdout, native.stderr)
    print("Original Go Tour mutating-maps.go: exact native Go and Go-free Rust debug/release match.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("original", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    verify(args.compiler.resolve(strict=True), args.original.resolve(strict=True), args.evidence.resolve())
