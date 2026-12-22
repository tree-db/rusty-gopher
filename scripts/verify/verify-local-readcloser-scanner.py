#!/usr/bin/env python3
"""Positive local ReadCloser → Scanner replay; no HTTP, sockets, or credentials."""

import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import sys
import tempfile
import tomllib

if not __debug__:
    raise SystemExit("verification requires assertions")

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
INPUT = REPO / "internal/compiler/testdata/readcloser-scanner/local.go.in"
INPUT_SHA = "5863825a93e2a4a87569d9ceb30bd6359ed0b5a12a99f004da72344d45b770da"
INPUT_SIZE = 1341
MODULE = "example.invalid/readcloser-scanner"
EXPECTED = ("nil true true\nprefetch 1 33 true\n"
            "line first\nline māui\x00\nline last\n"
            "scan 3 true\neof 0 true\nclose 1 true\n"
            "scan 0 true\neof 0 true\nclose 1 true\n").encode("utf-8")


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def write_json(path, obj):
    path.write_text(json.dumps(obj, sort_keys=True, indent=2) + "\n", encoding="ascii")


def check(condition, description):
    if not condition:
        raise SystemExit(description)


def inspect_chain(frozen, source):
    check(0 < len(frozen) <= 24 and sum(map(len, frozen.values())) <= 512 * 1024,
          "unexpected positive project size")
    name = "go2rust-output"
    package = {"name": name, "version": "0.0.0"}
    check(tomllib.loads(frozen[("Cargo.toml",)].decode("ascii")) ==
          {"package": dict(package, edition="2021", publish=False)} and
          tomllib.loads(frozen[("Cargo.lock",)].decode("ascii")) ==
          {"version": 4, "package": [package]}, "not one dependency-free command")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    mapped = Path("src/ported/local.rs")
    check(manifest["schema"] == "go2rust-manifest/v1" and
          not manifest.get("not_selected") and not manifest.get("test_only_packages") and
          manifest["files"] == [{"go": "local.go", "rust": mapped.as_posix(), "package": MODULE,
                                 "role": "production", "sha256": sha(source)}],
          "authored input did not map to the exact emitted leaf")
    group_name = "p_" + sha(MODULE.encode())[:16]
    leaf_name = "f_" + sha(b"local.go")[:16]
    entry = Path("src/main.rs")
    group = Path("src/groups", group_name, "mod.rs")
    check(f'#[path="groups/{group_name}/mod.rs"] pub mod {group_name};'.encode()
          in frozen[entry.parts].splitlines() and
          f"fn main() {{ crate::{group_name}::g_main(); }}".encode()
          in frozen[entry.parts].splitlines(), "generated entry does not call the authored command")
    group_lines = frozen[group.parts].decode("ascii").splitlines()
    check(1 < len(group_lines) <= 4 and group_lines[0] == f'#[path="../../ported/local.rs"] mod {leaf_name};',
          "physical authored leaf is not active")
    exports = []
    for line in group_lines[1:]:
        match = re.fullmatch(r"pub(?:\(crate\))? use " + re.escape(leaf_name) + r"::\{([A-Za-z0-9_,]+)\};", line)
        check(match is not None, "unexpected group declaration")
        exports.extend(match[1].split(","))
    check(exports.count("g_main") == 1 and len(set(exports)) == len(exports),
          "group does not re-export its one exact entry")
    leaf = frozen[mapped.parts]
    check(all(s in leaf for s in (b"ReadCloser::from_fns(", b"Scanner::new(", b".as_reader()",
                                  b".read(", b".scan(", b".close(")),
          "missing actual typed read/close/scanner dispatch")
    rt = Path("src/go_io.rs")
    check(b"pub struct ReadCloser" in frozen[rt.parts] and b"struct Scanner" in frozen[rt.parts],
          "missing generated Reader/Scanner runtime")
    return (entry, group, mapped, rt)


def main():
    check(len(sys.argv) == 3, "usage: verify-local-readcloser-scanner.py GO2RUST FRESH_EVIDENCE")
    compiler, out = (Path(p).resolve() for p in sys.argv[1:])
    source = INPUT.read_bytes()
    check(len(source) == INPUT_SIZE and sha(source) == INPUT_SHA, "authored input bytes differ")
    compiler_sha = sha(compiler.read_bytes())
    actual = {}
    for name, rev in (("compiler_commit", "HEAD"), ("compiler_tree", "HEAD^{tree}")):
        actual[name] = subprocess.check_output(["git", "-C", REPO, "rev-parse", rev], timeout=8).decode().strip()
    check(not os.environ.get("GITHUB_SHA") or actual["compiler_commit"] == os.environ["GITHUB_SHA"],
          "compiler checkout differs")
    out.mkdir(mode=0o700)
    (out / "authored-local.go.source").write_bytes(source)
    write_json(out / "provenance.json", dict(actual, compiler_sha256=compiler_sha, source_sha256=INPUT_SHA,
                                           source="authored, local-only, not Go by Example HTTP Client"))

    shared = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))
    link = runpy.run_path(str(HERE / "verify-json-v2-record-decode.py"))
    # Import the existing bounded process recorder only. None of that
    # verifier's network or container driver functions are called.
    run = runpy.run_path(str(HERE / "verify-gbe-tcp-line-original.py"))["run"]
    read_project, archive = shared["read_project"], shared["archive_project"]
    tools = {n: shutil.which(n) for n in ("go", "rustc", "cc", "gcc", "as", "ld")}
    check(all(tools.values()), "missing Go, Rust or linker tools")
    go_env = dict(os.environ, GOENV="off", GOFLAGS="", GOWORK="off", GOEXPERIMENT="", GOTOOLCHAIN="local",
                  GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
                  GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2")
    for k in ("GOCACHEPROG", "GOCOMPILEDEBUG"):
        go_env.pop(k, None)
    check(subprocess.check_output([tools["go"], "version"], env=go_env, timeout=10).strip() ==
          b"go version go1.26.3 linux/amd64", "unpinned Go")
    sysroot = Path(subprocess.check_output([tools["rustc"], "--print", "sysroot"], text=True, timeout=10).strip())
    rust, cargo = (sysroot / "bin" / name for name in ("rustc", "cargo"))
    check(subprocess.check_output([rust, "--version"], timeout=10).startswith(b"rustc 1.93.1 ") and
          subprocess.check_output([cargo, "--version"], timeout=10).startswith(b"cargo 1.93.1 "), "unpinned Rust")

    with tempfile.TemporaryDirectory(prefix="rg-local-readcloser-scanner-") as tmp:
        work = Path(tmp).resolve(strict=True)
        home, incoming, linker = (work / dirname for dirname in ("cwd", "source", "linker-only"))
        for directory in (home, incoming, linker):
            directory.mkdir(mode=0o700)
        for n in ("cc", "gcc", "as", "ld"):
            (linker / n).symlink_to(tools[n])
        check(shutil.which("go", path=str(linker)) is None, "Go visible from Rust")
        process_env = dict(PATH=str(linker), HOME=str(home), LANG="C.UTF-8", LC_ALL="C.UTF-8")
        filename = incoming / "local.go"
        filename.write_bytes(source)
        (incoming / "go.mod").write_text(f"module {MODULE}\n\ngo 1.26.3\n", encoding="ascii")
        native, live = work / "native-go", work / "live"
        run("go-build", [tools["go"], "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", native, "."],
            incoming, go_env, out, 100)
        go = run("go-direct", [native], home, process_env, out, 8)
        check(go.stdout == EXPECTED and go.stderr == b"", "Go authored trace changed")
        run("translate", [compiler, "translate", "--source", incoming, "--package", ".", "--tests", "omit",
                          "--rust-layout", "legacy", "--postprocess", "none", "--out", live],
            home, go_env, out, 60)
        check(filename.read_bytes() == source and sha(compiler.read_bytes()) == compiler_sha,
              "input or compiler changed")
        snapshot = out / "generated"
        observed = read_project(live)
        archive(snapshot, observed)
        frozen = read_project(snapshot)
        check(frozen == observed, "archive differs from exact emitted bytes")
        write_json(out / "generated.json", {"files": shared["snapshot_manifest"](frozen)})
        chain = inspect_chain(frozen, source)
        write_json(out / "entry-chain.json", {"chain": [p.as_posix() for p in chain]})
        shutil.rmtree(live)
        shutil.rmtree(incoming)
        native.unlink()
        check(not any(os.path.lexists(p) for p in (live, incoming, native)), "retained Go source or executable")
        result = {"go": {"status": 0, "stdout_sha256": sha(go.stdout), "stderr_bytes": 0}}

        for mode in ("debug", "release"):
            clone, target, cache = (work / (mode + s) for s in ("-clone", "-target", "-cargo"))
            archive(clone, frozen)
            build_env = dict(process_env, CARGO_HOME=str(cache), CARGO_TARGET_DIR=str(target),
                             CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0",
                             RUSTC=str(rust), TMPDIR=str(work))
            check(read_project(clone) == read_project(snapshot) == frozen, "sealed source changed before build")
            try:
                build = run(mode + "-build", [cargo, "build", "--locked", "--offline", "--message-format=json",
                                              "--bin", "go2rust-output", *(["--release"] if mode == "release" else [])],
                            clone, build_env, out, 100, stdout_limit=2 * 1024 * 1024)
                checked = link["preflight_link_inputs"](
                    build.stdout, mode, target, clone, frozen, chain, shared["regular_dep_info"],
                )
                binary, dep = shared["exact_binary"](build.stdout, mode, target, clone, frozen, chain, False)
                check((binary, dep) == checked, "fresh executable and actual link rule changed")
                (out / (mode + ".rustc-dep-info")).write_bytes(dep)
                direct = run(mode + "-direct", [binary], home, process_env, out, 8)
                check(direct.stdout == go.stdout and direct.stderr == b"", "Rust authored trace differs from Go")
                result[mode] = {"status": 0, "stdout_sha256": sha(direct.stdout), "stderr_bytes": 0}
            finally:
                check(read_project(clone) == read_project(snapshot) == frozen, "sealed source changed after build/run")
        write_json(out / "result.json", {"authored_scope": "local ReadCloser to Scanner with aliases, body/empty EOF and Close",
                                        "http_client_run": False, "profiles": result})


if __name__ == "__main__":
    main()
