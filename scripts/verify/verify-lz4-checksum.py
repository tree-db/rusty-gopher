#!/usr/bin/env python3
"""Verify TreeDB's pinned LZ4 checksum production and a separately labeled original Go test."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN = "8812da3e29e498be1750ed3d1f821cb6fd3aac75"
PROFILE = "go1.26.3-linux-amd64-v1-heap-purego"
FILES = {
    "internal/xxh32/xxh32zero_other.go": "80c8b28e8ad1f798502f0ed2f66ab60a54b63e5c",
    "internal/xxh32/xxh32zero.go": "3f1e1063676a0d3289e8ae13b675c0625acf5fe7"
}
PACKAGE = "internal/xxh32"
ORIGINAL = "xxh32zero_test.go"
ORIGINAL_BLOB = "350658b2888397d01317895ed85bfe9b3e16c73b"
GOMOD_BLOB = "d85c955cdab2baab735fe860bbe37bf2f693ea05"
ROOT = "TestZeroChecksum"
HEAP = "-gcflags=all=-d=variablemakethreshold=0"
LICENSE = "bd899d8353dd51ab4bdee80db83e0dacad1357ff"
WANT = b"46947589 1701717937 3267648361 1118732365\n"
DRIVER = "package main\n\nimport (\n\t\"fmt\"\n\n\t\"github.com/pierrec/lz4/v4/internal/xxh32\"\n)\n\nfunc main() {\n\tfmt.Println(xxh32.ChecksumZero([]byte(\"\")), xxh32.ChecksumZero([]byte(\"TreeDB\")), xxh32.ChecksumZero([]byte(\"0123456789abcdef\")), xxh32.ChecksumZero([]byte(\"abcdefghijklmnopqrstuvwxyz0123456789\")))\n}\n"
BINUTILS = ("cc", "gcc", "as", "ld", "ar")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def output(argv, cwd=None, env=None):
    return subprocess.check_output(list(map(str, argv)), cwd=cwd, env=env, timeout=120)


def from_pin(repo, path, blob):
    assert output(["git", "-C", repo, "rev-parse", f"{PIN}:{path}"]).decode().strip() == blob
    data = output(["git", "-C", repo, "cat-file", "blob", blob])
    assert hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest() == blob
    return data


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--compiler-head", required=True)
    parser.add_argument("--lz4", required=True, type=Path)
    parser.add_argument("--out", required=True, type=Path)
    args = parser.parse_args()
    binary, repo, report = (arg.resolve() for arg in (args.binary, args.lz4, args.out))
    assert output(["git", "-C", repo, "rev-parse", "HEAD"]).decode().strip() == PIN
    report.mkdir()
    (report / "LICENSE").write_bytes(from_pin(repo, "LICENSE", LICENSE))
    env = dict(os.environ, GOENV="off", GOFLAGS="-tags=purego", GOEXPERIMENT="", GOAMD64="v1",
               CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local")
    assert output(["go", "env", "GOVERSION", "GOOS", "GOARCH"], env=env) == b"go1.26.3\nlinux\namd64\n"
    assert shutil.which("rustfmt", path=env["PATH"])
    graph = json.loads(output(["go", "list", "-json", f"./{PACKAGE}"], cwd=repo, env=env))
    assert set(graph["GoFiles"]) == {Path(path).name for path in FILES}
    assert not graph.get("CgoFiles") and not graph.get("SFiles")
    # Verify this named external original, not the checkout\u0027s entire test suite.
    assert ORIGINAL in graph.get("XTestGoFiles", [])
    with tempfile.TemporaryDirectory(prefix="lz4-checksum-", dir=report.parent) as tmp_dir:
        tmp = Path(tmp_dir)
        source = tmp / "source"
        source.mkdir()
        source_hashes = {}
        for path, blob in FILES.items():
            data = from_pin(repo, path, blob)
            target = source / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(data)
            source_hashes[path] = digest(data)
        (source / "go.mod").write_bytes(from_pin(repo, "go.mod", GOMOD_BLOB))
        test_path = f"{PACKAGE}/{ORIGINAL}"
        original = from_pin(repo, test_path, ORIGINAL_BLOB)
        (source / test_path).write_bytes(original)
        root = subprocess.run(["go", "test", HEAP, "-count=1", "-v", "-run", f"^{ROOT}$",
                               f"./{PACKAGE}"], cwd=source, env=env,
                              capture_output=True, timeout=120)
        (report / "original-go.stdout").write_bytes(root.stdout)
        (report / "original-go.stderr").write_bytes(root.stderr)
        assert root.returncode == 0 and not root.stderr
        assert [line.split()[2].decode() for line in root.stdout.splitlines()
                if line.startswith(b"--- PASS: ")] == [ROOT]
        assert not any(line.startswith((b"--- SKIP:", b"--- FAIL:")) for line in root.stdout.splitlines())
        (source / "main.go").write_text(DRIVER)
        source_hashes["main.go"] = digest(DRIVER.encode())
        go = tmp / "go-oracle"
        subprocess.run(["go", "build", "-trimpath", HEAP,
                        "-o", str(go), "."], cwd=source, env=env, check=True, timeout=120)
        crate = report / "generated"
        subprocess.run([str(binary), "translate", "--source", str(source), "--package", ".",
                        "--append-profile", PROFILE, "--tests", "omit", "--out", str(crate)],
                       env=env, check=True, timeout=120)
        postprocess = json.loads((crate / "go2rust-postprocess.json").read_text())
        assert postprocess["mode"] == "fix" and postprocess["rustfmt"].startswith("rustfmt ")
        manifest = json.loads((crate / "go2rust-manifest.json").read_text())
        assert manifest["schema"] == "go2rust-manifest/v1"
        assert {row["go"]: row["sha256"] for row in manifest["files"]} == source_hashes
        assert len(manifest["files"]) == len(source_hashes)
        for row in manifest["files"]:
            emitted = (crate / row["rust"]).resolve()
            assert emitted.is_relative_to(crate) and emitted.suffix == ".rs" and emitted.is_file()
        shutil.rmtree(source)
        build_path, run_path, cargo_home = (tmp / x for x in ("tools", "empty", "cargo-home"))
        for path in (build_path, run_path, cargo_home):
            path.mkdir()
        rust_sysroot = Path(output(["rustc", "--print", "sysroot"], env=env).decode().strip())
        for name in ("rustc", "rustdoc", "cargo"):
            tool = rust_sysroot / "bin" / name
            assert tool.is_file(), tool
            (build_path / name).symlink_to(tool)
        for name in BINUTILS:
            tool = shutil.which(name, path=env["PATH"])
            assert tool is not None, name
            (build_path / name).symlink_to(tool)
        no_go = {k: v for k, v in env.items() if not k.startswith("GO")}
        for key in ("RUSTC", "RUSTDOC", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER", "RUSTFLAGS",
                    "CARGO_ENCODED_RUSTFLAGS", "CARGO_BUILD_TARGET"):
            no_go.pop(key, None)
        rust_env = dict(no_go, PATH=str(build_path), CARGO_HOME=str(cargo_home),
                        CARGO_TARGET_DIR=str(tmp / "target"))
        run_env = dict(no_go, PATH=str(run_path))
        assert shutil.which("go", path=rust_env["PATH"]) is None
        assert shutil.which("go", path=run_env["PATH"]) is None
        assert not source.exists()
        result = {}
        for label, exe in (("go", go), ("rust-debug", None), ("rust-release", None)):
            if exe is None:
                cmd = ["cargo", "build", "--locked", "--offline", "--message-format=json"]
                if label == "rust-release":
                    cmd.append("--release")
                rows = [json.loads(row) for row in output(cmd, cwd=crate, env=rust_env).splitlines()]
                [exe] = [row["executable"] for row in rows
                         if row.get("reason") == "compiler-artifact" and row.get("executable")]
            proc = subprocess.run([exe], env=run_env, cwd=tmp, capture_output=True, timeout=10)
            (report / f"{label}.stdout").write_bytes(proc.stdout)
            (report / f"{label}.stderr").write_bytes(proc.stderr)
            assert (proc.returncode, proc.stdout, proc.stderr) == (0, WANT, b""), (label, proc)
            result[label] = dict(exit=0, stdout_sha256=digest(proc.stdout), stderr_bytes=0)
        assert not source.exists()
    receipt = dict(scope="entire active upstream portable package, external four-input driver",
                   rust_original_tests_run=0, native_go_original_test=ROOT,
                   native_go_original_test_git_blob=ORIGINAL_BLOB,
                   native_go_original_test_sha256=digest(original),
                   lz4=PIN, source_git_blobs=FILES,
                   source_sha256=source_hashes, append_profile=PROFILE,
                   compiler_head=args.compiler_head, compiler_sha256=digest(binary.read_bytes()),
                   verifier_sha256=digest(Path(__file__).read_bytes()),
                   no_go_on_rust_build_or_run_path=True, staged_go_source_removed=True,
                   default_postprocess=postprocess, runs=result)
    (report / "results.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")


if __name__ == "__main__":
    main()
