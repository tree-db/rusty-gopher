#!/usr/bin/env python3
"""Replay all three unchanged mds/value tests at the pinned historical revision."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import sys
import tempfile

if sys.flags.optimize:
    raise SystemExit("mds/value qualification requires assertions")

HERE = Path(__file__).resolve().parent
HELPERS = ("verify-stock-slices-index.py", "verify-zero-channel.py", "verify-gbe-original-builtins.py")
shared = runpy.run_path(str(HERE / HELPERS[0]))
run, read_project, archive_project = (shared[key] for key in ("run", "read_project", "archive_project"))
regular_dep_info = shared["regular_dep_info"]

COMMIT = "1d83d909339c1df5f0f9ca04b276fa7b64c9327b"
TREE = "f4a1a130ba33e4d14ce08f005c96d539771e3797"
VALUE_TREE = "78df89addd50ae14932a76ae5e3b1858338c8735"
MODULE = "github.com/creachadair/mds"
PACKAGE = MODULE + "/value"
EXTERNAL = PACKAGE + "_test [" + PACKAGE + ".test]"
SOURCE, TEST = "value/value.go", "value/value_test.go"
ROOTS = {"TestPtr": 9, "TestAt": 20, "TestAtDefault": 35}
PINS = {
    "LICENSE": ("b587dcbb3ee199abb22e823f2486de1d33174c22", 1426, "abc983f5576417839176b608f89aec9ba6ca4868f129c204d50fb081fde0588e"),
    "go.mod": ("a76f74508a71a7ae586d6938794e1e89e9c4f232", 84, "453e2a43d63f5455b9bd167e7357e5826cf7e13a54057940456126ac562bc807"),
    "go.sum": ("5a8d551d88dd6f499c93031853a13282e840cd36", 167, "6ba1f1ec5cac9d186a7701f560308f919d1d8ddccb49cbf2aaf6281a48268c74"),
    "value/value.go": ("b16e4334761561280f88213a5b7d99e60322b82c", 465, "96b36497dd8d4c44e4b4482f5b0422601f519aa7bbc9506deba65a17923b1428"),
    "value/value_test.go": ("609f14ec94a9fcf8d3fd272567d2dd79ebf22f06", 993, "f24a39dcf7e55241ad093f7f44fe429bfe4daef3c4c029c232f07a1d518c9be7"),
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def put(root, rel, data):
    dest = root / rel
    dest.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with dest.open("xb") as file:
        file.write(data)


def record(root, rel, obj):
    put(root, rel, (json.dumps(obj, indent=2, sort_keys=True) + "\n").encode("ascii"))


def git(root, env, *argv):
    return run(["git", "--no-replace-objects", *argv], root, env, timeout=12)[1]


def original_inputs(donor, env, evidence):
    assert git(donor, env, "rev-parse", "HEAD").strip() == COMMIT.encode()
    assert git(donor, env, "rev-parse", "HEAD^{tree}").strip() == TREE.encode()
    assert git(donor, env, "rev-parse", "HEAD:value").strip() == VALUE_TREE.encode()
    assert git(donor, env, "ls-tree", "-r", "-z", "HEAD", "--", "value") == b"".join(
        f"100644 blob {PINS[p][0]}\t{p}\0".encode() for p in (SOURCE, TEST))
    objects = {}
    for p, (blob, size, digest) in PINS.items():
        assert git(donor, env, "ls-tree", "-z", "HEAD", "--", p) == f"100644 blob {blob}\t{p}\0".encode()
        assert git(donor, env, "cat-file", "-s", blob).strip() == str(size).encode()
        data = git(donor, env, "cat-file", "blob", blob)
        assert len(data) == size and sha(data) == digest
        put(evidence / "original", p, data)
        objects[p] = data
    return objects


def native_suite(source, exe, work, evidence, env, direct):
    def proof(cmd, name, cwd=source, settings=env):
        return run(cmd, cwd, settings, proof=evidence / name)

    _, metadata, err = proof(["go", "list", "-json", "-mod=readonly", "./value"], "go-package")
    assert not err
    package = json.loads(metadata)
    assert package["ImportPath"] == PACKAGE and package["Module"]["Path"] == MODULE
    assert package["GoFiles"] == ["value.go"] and package["XTestGoFiles"] == ["value_test.go"]
    assert not package.get("Imports") and sorted(package["XTestImports"]) == [PACKAGE, "testing"]
    assert not any(package.get(k) for k in ("CgoFiles", "IgnoredGoFiles", "TestGoFiles"))
    common = ["go", "test", "-p", "1", "-mod=readonly", "-buildvcs=false"]
    _, stdout, stderr = proof([*common, "-count=1", "-json", "./value"], "go-json")
    assert not stderr
    events = [json.loads(line) for line in stdout.splitlines() if line]
    assert events and all(e["Package"] == PACKAGE and e["Action"] not in {"fail", "skip"} for e in events)
    assert [e["Action"] for e in events if "Test" not in e and e["Action"] == "pass"] == ["pass"]
    for action in ("run", "pass"):
        assert sorted(e["Test"] for e in events if "Test" in e and e["Action"] == action) == sorted(ROOTS)
    proof([*common, "-c", "-o", exe, "./value"], "go-build")
    assert exe.is_file() and not exe.is_symlink()
    _, listing, err = proof([exe, "-test.list", "."], "go-list", work, direct)
    assert not err and sorted(listing.decode("ascii").splitlines()) == sorted(ROOTS)
    code, stdout, err = proof([exe, "-test.v", "-test.count=1", "-test.parallel=1"],
                              "go-runtime", work, direct)
    assert code == 0 and not err
    for pattern in (rb"(?m)^=== RUN   (\S+)$", rb"(?m)^--- PASS: (\S+) \("):
        assert sorted(name.decode() for name in re.findall(pattern, stdout)) == sorted(ROOTS)
    assert stdout.splitlines()[-1:] == [b"PASS"]
    assert {p: sha((source / p).read_bytes()) for p in PINS} == {p: pin[2] for p, pin in PINS.items()}
    exe.unlink()
    return err


def compiled_chain(frozen):
    manifest, selection = (json.loads(frozen[(name,)]) for name in
                           ("go2rust-manifest.json", "go2rust-test-selection.json"))
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [EXTERNAL]
    assert (selection["schema"], selection["mode"], selection["package"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE)
    assert [(r["name"], r["line"], r["kind"], r["go"], r["package"], r["selected"])
            for r in selection["roots"]] == [(n, line, "unit", TEST, EXTERNAL, True) for n, line in ROOTS.items()]
    files = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(files) == {SOURCE, TEST}
    entry = Path("src/lib.rs")
    root = frozen[entry.parts].splitlines()
    chain, names, aliases = [entry], [], {}
    for path, owner, role in ((SOURCE, PACKAGE, "production"), (TEST, EXTERNAL, "test")):
        row = files[path]
        leaf = Path("src/ported", path.removesuffix(".go") + ".rs")
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            owner, role, PINS[path][2], leaf.as_posix())
        mod = "p_" + sha(owner.encode())[:16]
        file = "f_" + sha(path.encode())[:16]
        group = Path("src/groups", mod, "mod.rs")
        gate = '#[cfg(test)] ' if role == "test" else ""
        assert root.count(f'{gate}#[path="groups/{mod}/mod.rs"] pub mod {mod};'.encode()) == 1
        via_group = "../../" + leaf.relative_to("src").as_posix()
        edge = f'{gate}#[path="{via_group}"] mod {file};'.encode()
        assert frozen[group.parts].splitlines().count(edge) == 1
        aliases[(group.parent / via_group).as_posix()] = leaf
        code = frozen[leaf.parts]
        if role == "test":
            fnames = re.findall(rb"(?m)^#\[test\]\nfn (g_Test[A-Za-z0-9_]+)\(\) \{", code)
            assert code.count(b"#[test]") == len(fnames) == 3
            assert code.count(b"Go test reported one or more errors") == 3
            assert {n.decode() for n in fnames} == {"g_" + n for n in ROOTS}
            names = sorted(f"{mod}::{file}::{n.decode()}" for n in fnames)
        else:
            assert b"go_ptr::Ptr" in code
        chain.extend((group, leaf))
    for runtime in ("go_ptr", "go_string"):
        assert root.count(f"pub mod {runtime};".encode()) == 1
        path = Path(f"src/{runtime}.rs")
        assert frozen.get(path.parts)
        chain.append(path)
    assert frozen.get(("Cargo.lock",)) and frozen.get(("Cargo.toml",))
    assert len(aliases) == 2
    return chain, names, aliases


def linked_test(log, target, crate, profile, chain, aliases, frozen):
    records = [json.loads(line) for line in log.splitlines() if line]
    assert [r["success"] for r in records if r["reason"] == "build-finished"] == [True]
    [artifact] = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")
                  and r["profile"]["test"] and r["target"]["kind"] == ["lib"]]
    assert artifact["fresh"] is False
    assert Path(artifact["manifest_path"]) == crate / "Cargo.toml"
    assert Path(artifact["target"]["src_path"]) == crate / chain[0]
    exe = Path(artifact["executable"])
    assert exe.parent == target / profile / "deps" and re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name)
    assert exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe
    dep = regular_dep_info(exe.with_suffix(".d"))
    rule = str(exe).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [words] = [line[len(rule):] for line in dep.decode().splitlines() if line.startswith(rule)]
    # Match every input lexically against the frozen crate before filesystem
    # resolution. The only parent components allowed are the two exact
    # #[path] spellings checked on their own active package modules above.
    spellings = {"/".join(parts): Path(*parts) for parts in frozen
                 if parts[0] == "src" and parts[-1].endswith(".rs")}
    assert not (spellings.keys() & aliases.keys()) and set(aliases.values()) <= set(spellings.values())
    spellings.update(aliases)
    deps, end = set(), 0
    for match in re.finditer(r"(?:\\[ \\]|[^\\\s])+", words):
        gap = words[end:match.start()]
        assert not gap.strip(" \t") and (end == 0 or gap)
        end = match.end()
        word = re.sub(r"\\([ \\])", r"\1", match.group())
        rel = word.removeprefix(crate.as_posix() + "/")
        assert rel in spellings, "unrecognized rustc dependency token"
        deps.add(spellings[rel])
    assert deps and not words[end:].strip(" \t") and set(chain) <= deps
    return exe, dep


def replay_rust(work, evidence, archive, frozen, chain, names, aliases, profile, rust, direct, native_stderr):
    crate, target = work / f"crate-{profile}", work / f"target-{profile}"
    assert not os.path.lexists(target)
    archive_project(crate, frozen)

    def stable():
        assert read_project(archive) == frozen and read_project(crate) == frozen

    stable()
    flags = ["--release"] if profile == "release" else []
    try:
        _, log, _ = run(["cargo", "test", "--no-run", "--lib", "--locked", "--offline",
                         "--message-format=json", *flags], crate, rust | {"CARGO_TARGET_DIR": str(target)},
                        timeout=100, proof=evidence / f"rust-{profile}-build")
    finally:
        stable()
    exe, dep = linked_test(log, target, crate, profile, chain, aliases, frozen)
    put(evidence, f"rust-{profile}.rustc-dep-info", dep)
    _, listing, err = run([exe, "--list", "--format", "terse"], work, direct,
                          proof=evidence / f"rust-{profile}-list")
    assert not err and listing == "".join(f"{name}: test\n" for name in names).encode()
    code, stdout, err = run([exe, "--nocapture", "--test-threads", "1"], work, direct,
                             proof=evidence / f"rust-{profile}-runtime")
    assert code == 0 and err == native_stderr == b""
    assert b"3 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in stdout
    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", stdout) == [name.encode() for name in names]
    stable()
    record(evidence, f"rust-{profile}-receipt.json", {
        "names": names, "exit_status": code, "stderr_bytes": len(err),
        "source_chain": {path.as_posix(): sha(frozen[path.parts]) for path in chain},
        "dep_info_sha256": sha(dep), "frozen_archive_matches_fresh_compiled_clone": True,
    })


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("donor", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    compiler, donor, evidence = args.compiler.absolute(), args.donor.resolve(strict=True), args.evidence.absolute()
    assert compiler.is_file() and not compiler.is_symlink() and os.access(compiler, os.X_OK)
    evidence.mkdir(mode=0o700)
    repo = HERE.parents[1]
    go = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "CGO_ENABLED": "0",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOMAXPROCS": "1", "GIT_NO_LAZY_FETCH": "1",
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "GOCACHEPROG", "GIT_DIR", "GIT_WORK_TREE",
                "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"):
        go.pop(key, None)
    _, goversion, _ = run(["go", "version"], repo, go, proof=evidence / "go-version")
    assert goversion == b"go version go1.26.3 linux/amd64\n"
    head = git(repo, go, "rev-parse", "HEAD").decode().strip()
    tree = git(repo, go, "rev-parse", "HEAD^{tree}").decode().strip()
    assert not os.environ.get("GITHUB_SHA") or head == os.environ["GITHUB_SHA"]
    with compiler.open("rb") as file:
        compiler_hash = hashlib.file_digest(file, "sha256").hexdigest()
    record(evidence, "provenance.json", {
        "compiler_commit": head, "compiler_tree": tree, "compiler_sha256": compiler_hash,
        "provider": "creachadair/mds", "upstream_commit": COMMIT, "upstream_tree": TREE,
        "upstream_value_tree": VALUE_TREE, "pins": PINS, "original_test_roots": ROOTS,
        "run_id": os.environ.get("GITHUB_RUN_ID"), "run_attempt": os.environ.get("GITHUB_RUN_ATTEMPT"),
        "proof_helper_sha256": {name: sha((HERE / name).read_bytes()) for name in HELPERS},
        "scope": "all original tests from this historical value package only; no authored fallback or later APIs",
    })
    original = original_inputs(donor, go, evidence)
    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    _, rustversion, _ = run([sysbin / "rustc", "--version"], repo, go, proof=evidence / "rust-version")
    assert rustversion.split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rg-original-mds-value-") as tmp:
        work = Path(tmp).resolve(strict=True)
        tools, empty, home, mods = [work / name for name in ("tools", "empty", "home", "gomodcache")]
        for path in (tools, empty, home, mods):
            path.mkdir()
        go["GOMODCACHE"] = str(mods)
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            path = shutil.which(name)
            assert path is not None
            (tools / name).symlink_to(Path(path).resolve(strict=True))
        rust = {"PATH": str(tools), "HOME": str(home), "LANG": "C", "CARGO_HOME": str(home / "cargo"),
                "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
        direct = rust | {"PATH": str(empty)}
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        _, cargoversion, _ = run(["cargo", "--version"], work, rust, proof=evidence / "cargo-version")
        assert cargoversion.split()[1] == b"1.93.1"
        source, native, generated = (work / name for name in ("upstream", "value.test", "live-generated"))
        for path, data in original.items():
            put(source, path, data)
        reference_stderr = native_suite(source, native, work, evidence, go, direct)
        run([compiler, "translate", "--source", source, "--package", "./value", "--tests", "unit-examples",
             "--rust-layout", "legacy", "--postprocess", "none", "--out", generated],
            work, go, timeout=40, proof=evidence / "translate")
        frozen = read_project(generated)
        archive = evidence / "generated"
        archive_project(archive, frozen)
        assert read_project(archive) == frozen
        record(evidence, "generated.sha256.json", {"/".join(path): sha(data) for path, data in frozen.items()})
        chain, names, aliases = compiled_chain(frozen)
        assert {p: (source / p).read_bytes() for p in original} == original
        shutil.rmtree(source)
        shutil.rmtree(generated)
        assert not (source.exists() or generated.exists() or native.exists())
        for profile in ("debug", "release"):
            replay_rust(work, evidence, archive, frozen, chain, names, aliases, profile, rust, direct, reference_stderr)
    print("PASS: all three original historical mds/value tests, native Go and Go-free Rust debug/release")


if __name__ == "__main__":
    main()
