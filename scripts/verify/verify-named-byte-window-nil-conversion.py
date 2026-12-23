#!/usr/bin/env python3
"""Separate authored named byte-window conversion, native Go and frozen Rust."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
import tempfile

if not __debug__:
    raise SystemExit("qualification requires assertions")

HERE = Path(__file__).resolve().parent
GROUPCACHE = HERE / "verify-groupcache-original-consistency.py"
assert not GROUPCACHE.is_symlink() and hashlib.sha256(GROUPCACHE.read_bytes()).hexdigest() == "e7bfcbcd48617cd1acadbd96e77defeaa5d8e4b69c3748bbdfa651ed149783f1"
groupcache = runpy.run_path(str(GROUPCACHE))
sha, put, record, run, read_project, archive_project, regular_dep_info, link_words = (
    groupcache[key] for key in ("sha", "put", "record", "run", "read_project", "archive_project",
                                "regular_dep_info", "link_words")
)
shared, PROFILE, GCFLAGS = (groupcache[key] for key in ("shared", "PROFILE", "GCFLAGS"))


def compiler_hash(path):
    pre = path.lstat()
    assert stat.S_ISREG(pre.st_mode) and pre.st_nlink == 1 and 0 < pre.st_size <= 64 * 1024 * 1024
    with path.open("rb") as f:
        opened = os.fstat(f.fileno())
        assert os.path.samestat(pre, opened) and opened.st_size == pre.st_size
        digest = hashlib.file_digest(f, "sha256").hexdigest()
        after = os.fstat(f.fileno())
        assert (opened.st_size, opened.st_mtime_ns) == (after.st_size, after.st_mtime_ns)
    assert os.path.samestat(pre, path.lstat())
    return digest


NIL_CONVERSION_MODULE = "example.invalid/named-byte-window-conversion"
NIL_CONVERSION_GO = "package main\n\nimport \"fmt\"\n\ntype Hash func([]byte) uint32\ntype Alternate func([]byte) uint32\n\nfunc nbytes(b []byte) uint32 { return uint32(len(b)) }\n\nfunc main() {\n\tdirect := Hash(nil) == nil\n\treverse := nil != Alternate(nil)\n\titem := Hash(nbytes) != nil\n\tcopied := Hash(Alternate(nbytes))\n\twindow := []byte{1, 2, 3}\n\tsize := copied(window)\n\tfmt.Println(direct, reverse, item)\n\tfmt.Println(size)\n}\n".encode("ascii")
NIL_CONVERSION_STDOUT = b"true false true\n3\n"


def authored_nil_conversion(work, evidence, compiler, go, rust, direct):
    # A separate whole Go command; no Groupcache source is edited, copied
    # into this command, or replaced by a hand-written Rust counterpart.
    out = evidence / "nil-conversion"
    out.mkdir(mode=0o700)
    source, generated = work / "nil-conversion-go", work / "nil-conversion-generated"
    mod = f"module {NIL_CONVERSION_MODULE}\n\ngo 1.26.3\n".encode("ascii")
    put(source, "go.mod", mod)
    put(source, "main.go", NIL_CONVERSION_GO)
    put(out, "authored.go.source", NIL_CONVERSION_GO)

    native = work / "nil-conversion-native-go"
    run(["go", "build", "-p", "1", "-mod=readonly", "-buildvcs=false", "-trimpath",
         "-pgo=off", "-gcflags=all=" + GCFLAGS, "-o", native, "."],
        source, go, timeout=60, proof=out / "go-build")
    expected = (0, NIL_CONVERSION_STDOUT, b"")
    assert run([native], work, direct, proof=out / "go-runtime") == expected
    run([compiler, "translate", "--source", source, "--package", ".", "--tests", "omit",
         "--rust-layout", "legacy", "--postprocess", "none", "--append-profile", PROFILE, "--out", generated],
        work, go, timeout=45, proof=out / "translate")
    assert (source / "go.mod").read_bytes() == mod and (source / "main.go").read_bytes() == NIL_CONVERSION_GO
    assert {p.name for p in source.iterdir()} == {"go.mod", "main.go"}
    frozen = read_project(generated)
    assert len(frozen) <= 17 and sum(map(len, frozen.values())) <= 256 * 1024
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    [unit] = manifest["files"]
    leaf = Path("src/ported/main.rs")
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    assert (unit["go"], unit["rust"], unit["sha256"], unit["package"], unit["role"]) == (
        "main.go", leaf.as_posix(), sha(NIL_CONVERSION_GO), NIL_CONVERSION_MODULE, "production")
    entry = Path("src/main.rs")
    group_name = "p_" + sha(NIL_CONVERSION_MODULE.encode("ascii"))[:16]
    group = Path("src/groups", group_name, "mod.rs")
    assert f'#[path="groups/{group_name}/mod.rs"] pub mod {group_name};'.encode() in frozen[entry.parts].splitlines()
    assert f'fn main() {{ crate::{group_name}::g_main(); }}'.encode() in frozen[entry.parts].splitlines()
    file_id = "f_" + sha(b"main.go")[:16]
    assert f'#[path="../../ported/main.rs"] mod {file_id};'.encode() in frozen[group.parts].splitlines()
    leaf_body = frozen[leaf.parts]
    for pattern in (b" = None; _g_byte_window_handle }).is_none()",
                    b" = None; _g_byte_window_handle }).is_some()",
                    b" = Some(", b"_g_func_value.expect("):
        assert pattern in leaf_body
    required = {Path(*p) for p in frozen if p[0] == "src" and p[-1].endswith(".rs")}
    assert {entry, group, leaf, Path("src/go_slice.rs"), Path("src/go_string.rs")} <= required
    chain = (entry, *sorted(required - {entry}))
    allowed = {part.as_posix(): part for part in required}
    allowed[group.parent.as_posix() + "/../../ported/main.rs"] = leaf
    archive = out / "frozen"
    archive_project(archive, frozen)
    assert read_project(archive) == frozen
    record(out, "frozen.sha256.json", {"/".join(k): sha(raw) for k, raw in frozen.items()})
    shutil.rmtree(source)
    shutil.rmtree(generated)
    assert not source.exists() and not generated.exists()

    # The shared binary binder is pinned via the existing MDS helper. Precheck
    # its dep-info tokens against the exact frozen sources before resolving.
    exact_binary = shared["shared"]["exact_binary"]
    for mode in ("debug", "release"):
        project, target = work / f"nil-conversion-{mode}-rust", work / f"nil-conversion-{mode}-target"
        archive_project(project, frozen)
        assert read_project(project) == frozen == read_project(archive)
        flags = ["--release"] if mode == "release" else []
        _, log, _ = run(["cargo", "build", "--offline", "--locked", "--message-format=json", *flags],
                        project, rust | {"CARGO_TARGET_DIR": str(target)}, timeout=55,
                        proof=out / f"rust-{mode}-build")
        assert read_project(project) == frozen == read_project(archive)
        deps = target / mode / "deps"
        executable = target / mode / "go2rust-output"
        assert executable.is_file() and not executable.is_symlink()
        assert deps.resolve(strict=True) == deps
        entries = list(deps.iterdir())
        assert len(entries) <= 64
        [linked] = [p for p in entries if re.fullmatch(r"go2rust_output-[0-9a-f]+", p.name)
                    and p.is_file() and not p.is_symlink() and p.samefile(executable)]
        raw = regular_dep_info(linked.with_suffix(".d"))
        names = link_words(raw, linked)
        assert names and all(name in allowed for name in names)
        assert {allowed[name] for name in names} == required
        binary, seen = exact_binary(log, mode, target, project, frozen, chain, False, required_runtime=())
        assert binary == executable and seen == raw
        put(out, f"rust-{mode}.rustc-dep-info", raw)
        assert run([binary], work, direct, proof=out / f"rust-{mode}-runtime") == expected
        assert read_project(project) == frozen == read_project(archive)
    record(out, "qualified.json", {
        "scope": "separate unchanged authored Go command; no original Groupcache test credit",
        "source_sha256": sha(NIL_CONVERSION_GO), "stdout_sha256": sha(NIL_CONVERSION_STDOUT),
        "rust_modes": ["debug", "release"], "linked_source_count": len(required),
    })


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", required=True, type=Path)
    p.add_argument("--expected-compiler-sha", required=True)
    p.add_argument("--evidence", required=True, type=Path)
    args = p.parse_args()
    compiler = args.binary.resolve(strict=True)
    assert compiler_hash(compiler) == args.expected_compiler_sha
    evidence = args.evidence.absolute()
    evidence.mkdir(mode=0o700)
    cwd = HERE.parents[1]
    go = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux",
              GOARCH="amd64", GOAMD64="v1", GOTOOLCHAIN="local", GOTELEMETRY="off",
              CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off", GOMAXPROCS="1")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG", "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        go.pop(key, None)
    assert run(["go", "version"], cwd, go, proof=evidence / "go-version")[1] == b"go version go1.26.3 linux/amd64\n"
    commit = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], cwd, go,
                 proof=evidence / "compiler-commit")[1].decode().strip()
    tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], cwd, go,
               proof=evidence / "compiler-tree")[1].decode().strip()
    assert not os.environ.get("GITHUB_SHA") or os.environ["GITHUB_SHA"] == commit
    record(evidence, "scope.json", {
        "commit": commit, "tree": tree, "compiler_sha256": args.expected_compiler_sha,
        "go_profile": PROFILE, "original_groupcache_replay": "unchanged independent required Core check",
        "authored_source_sha256": sha(NIL_CONVERSION_GO),
    })
    sysbin = Path(run(["rustc", "--print", "sysroot"], cwd, go,
                      proof=evidence / "rustc-sysroot")[1].decode().strip()) / "bin"
    with tempfile.TemporaryDirectory(prefix="named-byte-window-nil-") as tmp:
        work = Path(tmp).resolve(strict=True)
        tools, empty, home, mods = [work / name for name in ("tools", "empty", "home", "gomodcache")]
        for d in (tools, empty, home, mods):
            d.mkdir()
        go["GOMODCACHE"] = str(mods)
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            path = shutil.which(name)
            assert path
            (tools / name).symlink_to(Path(path).resolve(strict=True))
        rust = {"PATH": str(tools), "HOME": str(home), "LANG": "C", "CARGO_HOME": str(home / "cargo"),
                "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
        direct = rust | {"PATH": str(empty)}
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        versions = run(["rustc", "-vV"], work, rust, proof=evidence / "rustc-version")[1]
        assert b"release: 1.93.1\n" in versions and b"host: x86_64-unknown-linux-gnu\n" in versions
        assert run(["cargo", "--version"], work, rust, proof=evidence / "cargo-version")[1].split()[1] == b"1.93.1"
        authored_nil_conversion(work, evidence, compiler, go, rust, direct)
        assert compiler_hash(compiler) == args.expected_compiler_sha
    print("PASS: separate authored Go byte-window conversions in native and Go-free Rust debug/release")


if __name__ == "__main__":
    main()
