#!/usr/bin/env python3
"""Qualify only the unchanged stock io.ExampleReadFull and its expected EOF."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "scanner" / "verify.py"))
PROJECT = runpy.run_path(str(HERE / "verify-gbe-original-builtins.py"))
require, run, sha, module = (BASE[name] for name in ("require", "run", "sha", "module"))
read_project, archive_project = PROJECT["readable_project_files"], PROJECT["archive_readable_project"]
ROOT, FILE = "ExampleReadFull", "example_test.go"
EXPECTED = b"some\nerror: unexpected EOF"
PINNED = {
    "io/example_test.go": "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf",
    "io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
    "strings/reader.go": "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
    "testing/run_example.go": "eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38",
}
NOTICE = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"


def capture(cmd, cwd, env, proof, label, *, direct=False):
    try:
        p = subprocess.run([str(x) for x in cmd], cwd=cwd, env=env, capture_output=True, timeout=110)
        stdout, stderr, status = p.stdout, p.stderr, p.returncode
    except subprocess.TimeoutExpired as exc:
        stdout, stderr, status = exc.stdout or b"", exc.stderr or b"", "timeout"
    (proof / f"{label}.stdout").write_bytes(stdout)
    (proof / f"{label}.stderr").write_bytes(stderr)
    (proof / f"{label}.exit-status").write_text(f"{status}\n")
    require(status == 0, f"{label}: expected exit 0; got {status}")
    if direct:
        require(not stderr, f"{label}: unexpected runtime stderr: {stderr!r}")
    return stdout


def go_example(pkg, source, proof, env, label):
    binary = proof / "run" / f"{label}.go-test"
    capture(["go", "test", "-c", "-p", "1", "-o", binary, pkg], source, env, proof, label + "-compile")
    require(binary.is_file() and not binary.is_symlink(), f"{label}: missing private Go test binary")
    out = capture([binary, "-test.count=1", f"-test.run=^{ROOT}$", "-test.v"],
                  proof / "run", env, proof, label, direct=True)
    require(re.findall(rb"(?m)^=== RUN   (\S+)$", out) == [ROOT.encode()] and
            f"--- PASS: {ROOT} ".encode() in out, f"{label}: did not run the one unchanged Example")


def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("compiler", type=Path)
    args.add_argument("fresh_output", type=Path)
    options = args.parse_args()
    cli = options.compiler.resolve(strict=True)
    proof = options.fresh_output.absolute()
    proof.mkdir()
    for p in ("tmp", "run", "tools", "cargo-home", "empty-path"):
        (proof / p).mkdir()
    go = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOTELEMETRY": "off",
        "GOPROXY": "off", "GOSUMDB": "off", "GOTOOLCHAIN": "local", "CGO_ENABLED": "0",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOTMPDIR": str(proof / "tmp"),
    }
    versions = {k: run([k, arg], proof, go).stdout.decode().strip()
                for k, arg in (("go", "version"), ("rustc", "--version"))}
    require(versions["go"] == "go version go1.26.3 linux/amd64", "unpinned Go")
    require(versions["rustc"].startswith("rustc 1.93.1 "), "unpinned Rust")
    sysroot = Path(run(["rustc", "--print", "sysroot"], proof, go).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (proof / "tools" / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        path = shutil.which(name)
        require(path is not None, f"missing linker tool: {name}")
        (proof / "tools" / name).symlink_to(Path(path).resolve(strict=True))
    rust = {
        "PATH": str(proof / "tools"), "HOME": str(proof / "run"), "TMPDIR": str(proof / "tmp"),
        "LANG": "C", "CARGO_HOME": str(proof / "cargo-home"), "CARGO_TARGET_DIR": str(proof / "target"),
        "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0",
        "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    direct = rust | {"PATH": str(proof / "empty-path")}
    require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"]),
            "unexpected Go in the Rust build or execution PATH")
    cargo = proof / "tools" / "cargo"
    versions["cargo"] = run([cargo, "--version"], proof, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unpinned Cargo")

    goroot = Path(run(["go", "env", "GOROOT"], proof, go).stdout.decode().strip())
    stock = {p: (goroot / "src" / p).read_bytes() for p in PINNED}
    require({p: sha(b) for p, b in stock.items()} == PINNED, "stock Go sources changed")
    original = stock["io/example_test.go"]
    notice = (goroot / "LICENSE").read_bytes()
    require(sha(notice) == NOTICE, "Go BSD notice changed")
    (proof / "LICENSE-Go-Website").write_bytes(notice)
    go_example("io", proof, proof, go, "go-canonical")
    source = module(proof / "source", "rg-stock-read-full", "io")
    (source / FILE).write_bytes(original)
    go_example(".", source, proof, go, "go-selected")

    out = proof / "generated"
    capture([cli, "translate", "--source", source, "--package", ".", "--out", out, "--tests",
             "examples", "--example-root", ROOT, "--postprocess", "none"], source, go, proof, "translate")
    frozen = read_project(out)
    archive_project(proof / "snapshot", frozen)
    inventory = [{"path": "/".join(p), "bytes": len(b), "sha256": sha(b)} for p, b in sorted(frozen.items())]
    (proof / "snapshot.json").write_text(json.dumps(inventory, indent=2, sort_keys=True) + "\n")
    selected = json.loads(frozen[("go2rust-test-selection.json",)])["roots"]
    require([r["name"] for r in selected if r["selected"]] == [ROOT], "only the intended stock root may run")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])["files"]
    rows = [r for r in manifest if r["go"] == FILE]
    require(len(rows) == 1 and rows[0]["role"] == "test" and rows[0]["sha256"] == sha(original),
            "original Go test file did not map physically")
    target = Path(rows[0]["rust"])
    require(not target.is_absolute() and ".." not in target.parts and target.parts[:1] == ("src",)
            and target.as_posix() == rows[0]["rust"] and target.suffix == ".rs" and target.parts in frozen,
            "missing bounded physical Rust test file")
    leaf = frozen[target.parts]
    wants = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", leaf)
    require(len(wants) == 1 and bytes(int(x) for x in wants[0].split(b",") if x.strip()) == EXPECTED,
            "captured Rust Example assertion does not match the authentic Go output comment")
    require(leaf.count(b"crate::go_io::read_full(") == 2 and b"_g_error_stdout_" in leaf,
            "emitted test does not call both native reads and the plain error renderer")
    require((source / FILE).read_bytes() == original, "original source changed during translation")
    source.rename(proof / "source-not-used")
    require(not source.exists(), "original source still at translation root")

    profiles = {}
    for profile in ("debug", "release"):
        prefix = f"rust-{profile}"
        flags = ["--release"] if profile == "release" else []
        build = capture([cargo, "test", "--offline", "--locked", "--no-run", "--message-format=json", *flags],
                        out, rust, proof, prefix + "-compile")
        exes = set()
        for line in build.splitlines():
            item = json.loads(line)
            if item.get("reason") == "compiler-artifact" and item.get("executable") and item["profile"]["test"]:
                exes.add(Path(item["executable"]).resolve(strict=True))
        require(len(exes) == 1, f"{profile}: expected exactly one Rust test binary")
        exe = exes.pop()
        require(exe.is_file() and exe.is_relative_to((proof / "target").resolve(strict=True)),
                "unexpected Rust executable outside assigned target directory")
        listing = capture([exe, "--list", "--format", "terse"], proof / "run", direct,
                          proof, prefix + "-listing", direct=True)
        roots = [ln[:-6].decode() for ln in listing.splitlines() if ln.endswith(b": test")
                 and ln[:-6].rsplit(b"::", 1)[-1] == ("g_" + ROOT).encode()]
        require(len(roots) == 1, f"{profile}: missing exact emitted Example")
        result = capture([exe, "--exact", roots[0], "--test-threads", "1", "--nocapture"],
                         proof / "run", direct, proof, prefix, direct=True)
        require(b"1 passed; 0 failed" in result, f"{profile}: the one unchanged Rust Example did not pass")
        profiles[profile] = {"root": roots[0], "exit_status": 0, "runtime_stderr_bytes": 0}

    receipt = {
        "root": ROOT, "original_source_sha256": sha(original), "upstream_sources": PINNED,
        "compiler_sha256": sha(cli.read_bytes()), "versions": versions, "go_notice_sha256": NOTICE,
        "physical_test": {"row": rows[0], "sha256": sha(leaf)}, "snapshot": inventory,
        "expected_captured_stdout_after_trim": EXPECTED.decode(),
        "output_scope": "Go and Rust direct stdout streams are test harness transcripts; the Example itself checks capture.",
        "go": {"canonical_exit_status": 0, "selected_exit_status": 0, "runtime_stderr_bytes": 0},
        "rust": profiles,
    }
    (proof / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
