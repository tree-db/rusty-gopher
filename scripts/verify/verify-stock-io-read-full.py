#!/usr/bin/env python3
"""Qualify only the unchanged stock io.ExampleReadFull and its expected EOF."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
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
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("compiler", type=Path)
    args.add_argument("fresh_output", type=Path)
    options = args.parse_args()
    cli = options.compiler.resolve(strict=True)
    proof = options.fresh_output.absolute()
    proof.mkdir()
    proof = proof.resolve(strict=True)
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
        "LANG": "C", "CARGO_HOME": str(proof / "cargo-home"),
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
    snapshot = proof / "snapshot"
    archive_project(snapshot, frozen)
    require(read_project(snapshot) == frozen, "retained snapshot differs from authenticated byte map")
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
    proved = proof / "verified-rust"
    archive_project(proved, frozen)
    require(read_project(proved) == frozen, "private build clone differs from authenticated byte map")
    shutil.rmtree(out)
    shutil.rmtree(source)
    require(not out.exists() and not source.exists(), "original translation or Go input worktree remains")

    profiles = {}
    for profile in ("debug", "release"):
        prefix = f"rust-{profile}"
        require(read_project(proved) == frozen, f"{profile}: build input differs from checked byte map")
        exe, dep_info = rust_test_program(cargo, profile, proved, proved.joinpath(*target.parts), rust, proof, prefix)
        require(read_project(proved) == frozen and read_project(snapshot) == frozen,
                f"{profile}: Rust build changed the private clone or retained snapshot")
        listing = capture([exe, "--list", "--format", "terse"], proof / "run", direct,
                          proof, prefix + "-listing", direct=True)
        roots = [ln[:-6].decode() for ln in listing.splitlines() if ln.endswith(b": test")
                 and ln[:-6].rsplit(b"::", 1)[-1] == ("g_" + ROOT).encode()]
        require(len(roots) == 1, f"{profile}: missing exact emitted Example")
        result = capture([exe, "--exact", roots[0], "--test-threads", "1", "--nocapture"],
                         proof / "run", direct, proof, prefix, direct=True)
        require(b"1 passed; 0 failed" in result, f"{profile}: the one unchanged Rust Example did not pass")
        require(read_project(proved) == frozen and read_project(snapshot) == frozen,
                f"{profile}: Rust test changed the private clone or retained snapshot")
        profiles[profile] = {"root": roots[0], "exit_status": 0, "runtime_stderr_bytes": 0,
                             "rustc_dep_info_file": prefix + ".rustc-dep-info",
                             "rustc_dep_info_sha256": sha(dep_info), "authenticated_clone_unchanged": True}

    receipt = {
        "root": ROOT, "original_source_sha256": sha(original), "upstream_sources": PINNED,
        "compiler_sha256": sha(cli.read_bytes()), "versions": versions, "go_notice_sha256": NOTICE,
        "physical_test": {"row": rows[0], "sha256": sha(leaf)}, "snapshot": inventory,
        "expected_captured_stdout_after_trim": EXPECTED.decode(),
        "rust_build_source": "private byte-identical snapshot clone, fresh target per profile",
        "original_translation_and_go_inputs_removed": True,
        "output_scope": "Go and Rust direct stdout streams are test harness transcripts; the Example itself checks capture.",
        "go": {"canonical_exit_status": 0, "selected_exit_status": 0, "runtime_stderr_bytes": 0},
        "rust": profiles,
    }
    (proof / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
