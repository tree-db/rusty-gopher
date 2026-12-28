#!/usr/bin/env python3
"""Replay unchanged Go by Example SHA256 and a separate ordinary streaming-state witness."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import tempfile

if not __debug__:
    raise SystemExit("qualification assertions must be enabled; do not use Python -O")

HERE = Path(__file__).resolve().parent
tools = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
linked = runpy.run_path(str(HERE / "verify-gojq-numbered-int64.py"))["linked"]
Capture, read_project, archive_project, pin_input, sha, record = (
    tools[k] for k in ("Capture", "read_project", "archive_project", "pin_input", "sha", "write_json")
)
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
NAME = "sha256-hashes.go"
SOURCE = "examples/sha256-hashes/" + NAME
BLOB = "0576060ed1af4b3ca705f94e795def85e70a2b92"
SOURCE_SHA = "757a285bc845b19cd85e53f7e5c5475b72fc898fa8da12db9b02d15baab2bab7"
MODULE = "example.invalid/native-sha256-proof"
approved = runpy.run_path(str(HERE.parents[1] / "tooling/ci/approved_cargo_graphs.py"))
CARGO_SHA, LOCK_SHA, CRATES, validate_pair = (
    approved[k] for k in ("CARGO_SHA", "LOCK_SHA", "CRATES", "validate_pair")
)
AUTHORED = br'''package main

import (
    "crypto/sha256"
    "fmt"
)

func main() {
    h := sha256.New()
    empty := h.Sum(nil)
    h.Write([]byte("ab"))
    prefix := h.Sum(nil)
    h.Write([]byte{99, 0, 255})
    both := h.Sum(nil)
    again := h.Sum(nil)
    fmt.Printf("%x\n", empty)
    fmt.Printf("%x\n", prefix)
    fmt.Printf("%x\n", both)
    fmt.Printf("%x\n", again)
}
'''
NATIVE_ORIGINAL = b"sha256 this string\n" + sha(b"sha256 this string").encode("ascii") + b"\n"
NATIVE_WITNESS = b"".join(sha(v).encode("ascii") + b"\n" for v in (b"", b"ab", b"abc\x00\xff", b"abc\x00\xff"))


def chain(snapshot, name, raw):
    entry = "src/main.rs"
    leaf = "src/ported/" + Path(name).with_suffix(".rs").as_posix()
    group = "p_" + sha(MODULE.encode())[:16]
    unit = "f_" + sha(name.encode())[:16]
    module = "src/groups/" + group + "/mod.rs"
    flat = {"/".join(p): data for p, data in snapshot.items()}
    [row] = json.loads(flat["go2rust-manifest.json"])["files"]
    assert (row["go"], row["rust"], row["sha256"], row["package"], row["role"]) == (
        name, leaf, sha(raw), MODULE, "production")
    validate_pair(flat["Cargo.toml"], flat["Cargo.lock"])
    declaration = f'#[path="groups/{group}/mod.rs"] pub mod {group};'
    top = flat[entry].decode().splitlines()
    assert top.count(declaration) == 1 and any(f"crate::{group}::g_main()" in l for l in top)
    route = f'#[path="../../ported/{Path(name).with_suffix(".rs").name}"] mod {unit};'
    assert flat[module].decode().splitlines().count(route) == 1
    original = flat[leaf]
    assert b"crate::go_native_sha256::State::new()" in original and b".sum()" in original
    assert b"use sha2::{Digest, Sha256};" in flat["src/go_native_sha256.rs"]
    all_sources = {p for p in flat if p.endswith(".rs")}
    assert {entry, leaf, module, "src/go_native_sha256.rs"} <= all_sources
    assert not any(p.endswith(".go") for p in flat)
    return entry, all_sources, {str(Path(module).parent / "../../ported" / Path(name).with_suffix(".rs")): leaf}


def registry_vendor(capture, output, vendor, crate, host, toolbin, cargohome):
    assert not os.path.lexists(vendor) and not os.path.lexists(cargohome)
    cargo = toolbin / "cargo"
    env = host | {"CARGO_HOME": str(cargohome), "CARGO_REGISTRIES_CRATES_IO_PROTOCOL": "sparse",
                  "CARGO_NET_RETRY": "1", "CARGO_HTTP_TIMEOUT": "20"}
    capture.run([cargo, "vendor", "--locked", "--versioned-dirs", vendor],
                crate, env, output / "pinned-registry-acquisition")
    # Shared exact graph/cache validator is also used by the tutorial
    # audit. Keep this verifier's acquisition and receipt scope intact.
    with tempfile.TemporaryDirectory(prefix="sha256-approved-archives-", dir=vendor.parent) as temporary:
        archives = Path(temporary) / "archives"
        approved["copy_archives"](cargohome, archives)
        approved["validate_vendor"](vendor, archives)
    (cargohome / "config.toml").write_bytes(approved["vendor_config"](vendor))
    record(output / "registry-receipt.json", {"locked_package_checksums": CRATES, "offline_builds": True})



def cold_default_preflight(capture, compiler, src, work, evidence, host, toolbin):
    """Exercise the unchanged command's real default against an empty Cargo home."""
    cargo_home, destination = (work / name for name in ("cold-cargo-home", "cold-destination"))
    for path in (cargo_home, destination):
        path.mkdir(mode=0o700)
    assert not list(cargo_home.iterdir()) and not list(destination.iterdir())
    out = destination / "generated"
    # Do not set CARGO_NET_OFFLINE here: this checks the CLI's own offline
    # policy. As a test backstop, any accidental online client sees only
    # an isolated loopback proxy address, never the real registry.
    env = host | {"PATH": str(toolbin) + os.pathsep + host["PATH"], "CARGO_HOME": str(cargo_home),
                  "CARGO_HTTP_PROXY": "http://127.0.0.1:9", "CARGO_NET_RETRY": "0", "CARGO_HTTP_TIMEOUT": "5"}
    assert "CARGO_NET_OFFLINE" not in env
    argv = [compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
            "--rust-layout", "legacy", "--out", out]
    assert "--postprocess" not in argv
    with tempfile.TemporaryFile(dir=work) as stdout, tempfile.TemporaryFile(dir=work) as stderr:
        p = subprocess.run(argv, cwd=src, env=env, stdin=subprocess.DEVNULL,
                           stdout=stdout, stderr=stderr, timeout=40, check=False)
        captured = []
        for f in (stdout, stderr):
            size = os.fstat(f.fileno()).st_size
            assert 0 <= size <= 16 * 1024
            f.seek(0)
            raw = f.read(size + 1)
            assert len(raw) == size
            captured.append(raw)
    o, e = captured
    capture.keep(evidence / "cold-default.stdout", o)
    capture.keep(evidence / "cold-default.stderr", e)
    capture.keep(evidence / "cold-default.exit-status", (str(p.returncode) + "\n").encode())
    assert p.returncode == 2 and not o and not list(destination.iterdir())
    for want in (b"postprocess ", b"no matching package named ",
                 b"sha2", b"offline mode", b"prefilled Cargo cache or vendor configuration",
                 b"--postprocess none", b"cargo fetch --locked", b"cargo vendor --locked"):
        assert want in e, e
    for part in ("cache", "src"):
        path = cargo_home / "registry" / part
        assert not path.exists() or (not path.is_symlink() and path.is_dir() and not list(path.iterdir()))
    record(evidence / "cold-default.json", {"mode": "implicit fix", "exit_status": p.returncode,
           "offline_dependency_diagnostic": True, "cargo_home_initially_empty": True,
           "output_and_staging_absent": True, "stdout_sha256": sha(o), "stderr_sha256": sha(e)})



def target_only_postprocess(capture, compiler, src, emitted, work, evidence, host, toolbin, source):
    """Use the exact native target's cache, not a full all-target vendor tree."""
    target = "x86_64-unknown-linux-gnu"
    home = work / "target-only-cargo-home"
    home.mkdir(mode=0o700)
    with (home / "config.toml").open("xb") as cfg:
        assert cfg.write(f'[build]\ntarget = "{target}"\n'.encode()) > 0
    env = host | {"PATH": str(toolbin) + os.pathsep + host["PATH"], "CARGO_HOME": str(home),
                  "CARGO_REGISTRIES_CRATES_IO_PROTOCOL": "sparse", "CARGO_NET_RETRY": "1",
                  "CARGO_HTTP_TIMEOUT": "20"}
    capture.run([toolbin / "cargo", "fetch", "--locked", "--target", target, "--manifest-path",
                 emitted / "Cargo.toml"], emitted, env, evidence / "target-only-fetch")
    # Verify that this really is an exact target-only cache: Cargo.lock
    # also names libc, but a source archive for it must be unavailable.
    expected = {f"{n}-{v}.crate" for n, (v, _) in CRATES.items() if n != "libc"}
    archives = list((home / "registry" / "cache").glob("*/*.crate"))
    assert {p.name for p in archives} == expected and len(archives) == len(expected)
    for archive in archives:
        [checksum] = [s for n, (v, s) in CRATES.items() if f"{n}-{v}.crate" == archive.name]
        # Source crates are regular bounded registry artifacts in this witness.
        info = archive.lstat()
        assert not archive.is_symlink() and archive.is_file() and 0 < info.st_size < 4 * 1024 * 1024
        assert sha(archive.read_bytes()) == checksum
    offline = env | {"CARGO_HTTP_PROXY": "http://127.0.0.1:9", "CARGO_NET_RETRY": "0",
                     "CARGO_HTTP_TIMEOUT": "5"}
    results = {}
    for mode, flags in (("default", []), ("check", ["--postprocess", "check"])):
        label = "target-only-" + mode
        output = work / (label + "-generated")
        assert not os.path.lexists(output)
        out, err = capture.run([compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                                "--rust-layout", "legacy", *flags, "--out", output],
                               src, offline, evidence / label)
        assert out == b"generated 1 Rust counterparts\n" and not err
        snap = read_project(output)
        assert sha(snap[("Cargo.toml",)]) == CARGO_SHA and sha(snap[("Cargo.lock",)]) == LOCK_SHA
        [row] = json.loads(snap[("go2rust-manifest.json",)])["files"]
        assert row["go"] == NAME and row["sha256"] == sha(source) and row["role"] == "production"
        receipt = snap[("go2rust-postprocess.json",)]
        expected_mode = "fix" if mode == "default" else mode
        step = json.loads(receipt)
        assert step["schema"] == "go2rust-postprocess/v1" and step["mode"] == expected_mode
        capture.keep(evidence / (label + ".postprocess.json"), receipt)
        results[mode] = {"actual_postprocess": expected_mode, "receipt_sha256": sha(receipt), "exit_status": 0}
        assert not any(p.name.startswith(".go2rust-stage-") for p in output.parent.iterdir())
        shutil.rmtree(output)
    assert {p.name for p in (home / "registry" / "cache").glob("*/*.crate")} == expected
    record(evidence / "target-only-cache.json", {
        "target": target, "downloaded_locked_archives": sorted(expected), "libc_absent": True,
        "default_compiler_network": "offline", "verified_mode_receipts": results,
    })


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "checkout", "evidence", "rust-bin"):
        p.add_argument("--" + name, type=Path, required=True)
    p.add_argument("--compiler-sha256", required=True)
    op = p.parse_args()
    compiler, upstream, sysbin = (x.resolve(strict=True) for x in (op.compiler, op.checkout, op.rust_bin))
    output = op.evidence.absolute()
    assert output.parent.resolve(strict=True) == output.parent and os.access(compiler, os.X_OK)
    output.mkdir(mode=0o700)
    compiler_sha = sha(compiler.read_bytes())
    assert compiler_sha == op.compiler_sha256
    original = pin_input(upstream / SOURCE, SOURCE_SHA)
    # Git object identity is checked independently below.
    with tempfile.TemporaryDirectory(prefix="rg-original-sha256-") as tmp:
        work = Path(tmp).resolve(strict=True)
        cap = Capture(work)
        home, bins, empty, vendor, cargohome = (work / n for n in ("home", "tools", "empty", "vendor", "cargo-home"))
        for d in (home, bins, empty):
            d.mkdir(mode=0o700)
        env = {"PATH": os.environ["PATH"], "HOME": str(home), "LANG": "C", "LC_ALL": "C", "GOENV": "off",
               "GOWORK": "off", "GOFLAGS": "", "GOTOOLCHAIN": "local", "GOEXPERIMENT": "",
               "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
               "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off", "GOTELEMETRY": "off", "GOMAXPROCS": "2",
               "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod-cache")}
        direct = {"PATH": str(empty), "HOME": str(home), "LC_ALL": "C"}
        assert cap.run(["go", "version"], work, env, output / "go-version") == (b"go version go1.26.3 linux/amd64\n", b"")
        for key, ref, expect in (("original-commit", "HEAD", PIN), ("original-blob", "HEAD:" + SOURCE, BLOB)):
            assert cap.run(["git", "--no-replace-objects", "-C", upstream, "rev-parse", "--verify", ref],
                           work, env, output / key) == ((expect + "\n").encode(), b"")
        repo = HERE.parents[1]
        rev, err = cap.run(["git", "--no-replace-objects", "-C", repo, "rev-parse", "HEAD", "HEAD^{tree}"],
                           work, env, output / "compiler-revision")
        head, tree = rev.decode().splitlines()
        assert not err and all(re.fullmatch(r"[0-9a-f]{40}", x) for x in (head, tree))
        assert os.environ.get("GITHUB_SHA", head) == head
        for n in ("cargo", "cargo-fmt", "rustc", "rustdoc", "rustfmt", "cc", "gcc", "as", "ar", "ld"):
            src = sysbin / n if n.startswith(("rust", "cargo")) else Path(shutil.which(n, path=env["PATH"]))
            (bins / n).symlink_to(src.resolve(strict=True))
        assert shutil.which("go", path=str(bins)) is None and shutil.which("go", path=str(empty)) is None
        for n in ("cargo", "rustc"):
            ver, err = cap.run([bins / n, "--version"], work, direct, output / (n + "-version"))
            assert not err and ver.split()[1] == b"1.93.1"
        build = {"PATH": str(bins), "HOME": str(home), "LC_ALL": "C", "CARGO_HOME": str(cargohome),
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
        module = f"module {MODULE}\n\ngo 1.26.3\n".encode()
        rows = {}
        for label, name, raw, expected in (("original", NAME, original, NATIVE_ORIGINAL),
                                            ("authored-streaming", "main.go", AUTHORED, NATIVE_WITNESS)):
            lab, src, emitted, native = (output / label, work / (label + "-source"),
                                        work / (label + "-emitted"), work / (label + "-go"))
            lab.mkdir(mode=0o700)
            src.mkdir(mode=0o700)
            for f, data in ((name, raw), ("go.mod", module)):
                (src / f).write_bytes(data)
                cap.keep(lab / (f + ".source"), data)
            cap.run(["go", "build", "-p=1", "-trimpath", "-buildvcs=false", "-o", native, "."],
                    src, env, lab / "go-build")
            assert cap.run([native], work, direct, lab / "go-run") == (expected, b"")
            if label == "original":
                cold_default_preflight(cap, compiler, src, work, lab, env, bins)
            cap.run([compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                     "--rust-layout", "legacy", "--postprocess", "none", "--out", emitted],
                    src, env, lab / "translate")
            frozen = read_project(emitted)
            entry, sources, aliases = chain(frozen, name, raw)
            if label == "original":
                target_only_postprocess(cap, compiler, src, emitted, work, lab, env, bins, raw)
            archive = lab / "generated"
            archive_project(archive, frozen)
            assert read_project(archive) == frozen and pin_input(src / name) == raw and pin_input(src / "go.mod") == module
            shutil.rmtree(src)
            shutil.rmtree(emitted)
            native.unlink()
            assert not any(path.exists() for path in (src, emitted, native))
            rows[label] = {"source_sha256": sha(raw), "go_stdout": sha(expected), "profiles": {}}
            for mode in ("debug", "release"):
                run = lab / mode
                run.mkdir(mode=0o700)
                crate, target = (work / f"{label}-{mode}-{key}" for key in ("crate", "target"))
                assert not os.path.lexists(target)
                archive_project(crate, frozen)
                assert read_project(crate) == read_project(archive) == frozen
                if label == "original" and mode == "debug":
                    registry_vendor(cap, output, vendor, crate, env, bins, cargohome)
                args = ["cargo", "build", "--offline", "--locked", "--message-format=json"]
                if mode == "release":
                    args.append("--release")
                log, _ = cap.run(args, crate, build | {"CARGO_TARGET_DIR": str(target)}, run / "cargo")
                exe, dep = linked(log, target, mode, crate, sources, entry, aliases)
                providers = [r for r in map(json.loads, log.splitlines()) if r["reason"] == "compiler-artifact"
                             and r["target"]["name"] == "sha2" and r["package_id"].endswith("#sha2@0.10.9")]
                assert len(providers) == 1 and providers[0]["fresh"] is False
                cap.keep(run / "rustc-dep-info.txt", dep)
                assert cap.run([exe], work, direct, run / "rust-run") == (expected, b"")
                assert read_project(crate) == read_project(archive) == frozen
                rows[label]["profiles"][mode] = {"status": 0, "stdout": sha(expected), "dep_info": sha(dep)}
        assert pin_input(upstream / SOURCE, SOURCE_SHA) == original and sha(compiler.read_bytes()) == compiler_sha
    record(output / "receipt.json", {"scope": "unchanged SHA256 tutorial plus separate authored streaming witness",
           "compiler": head, "tree": tree, "compiler_sha256": compiler_sha, "upstream": PIN,
           "source_path": SOURCE, "source_blob": BLOB, "rows": rows})


if __name__ == "__main__":
    main()
