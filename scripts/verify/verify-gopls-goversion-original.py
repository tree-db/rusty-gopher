#!/usr/bin/env python3
"""Positive-only replay of the original gopls internal/goversion TestMessage."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile

HERE = Path(__file__).resolve().parent
shared = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))
run = shared["run"]
read_project, archive_project = shared["read_project"], shared["archive_project"]
regular_dep_info = shared["regular_dep_info"]

AUTHENTIC_COMMIT = "cae49bd6b795c7f7520d3f26e8a02d502d0e190c"
AUTHENTIC_TREE = "be4f75acc5375c0e11570a2cf40255bd253bf2bf"
GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
PACKAGE = "golang.org/x/tools/gopls/internal/goversion"
SOURCE = "internal/goversion/goversion.go"
TEST = "internal/goversion/goversion_test.go"
ROOT = "TestMessage"
PINS = {
    "LICENSE": ("6a66aea5eafe0ca6a688840c47219556c552488e", "2d36597f7117c38b006835ae7f537487207d8ec407aa9d9980794b2030cbc067"),
    "PATENTS": ("733099041f84fa1e58611ab2e11af51c1f26d1d2", "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"),
    "go.mod": ("737ecb09badd0ff15195e7fdde24082138f39c8e", "a6d31f8534bed39af5a90be3b6d94d38a34327e2ac67ed4d54d261901040d995"),
    "go.sum": ("e68d3c13cb98f4950268568f21bfbadf3373c8e5", "b820649984d4cf0c1f37fbd51bde3c298ca75eb7fb8ce5ff0f0ac36a7460049e"),
    "gopls/go.mod": ("093fc01be7cec1b839dc77f0669e9ec9c759515b", "1dd86a91777127ce7ce96490dc8ecd62d729e456608a9828213ab4af75504a4b"),
    "gopls/go.sum": ("cdae287f16f2c2f28e09a4ddd75c100bf111478a", "33953a4321c1548c412ae0754f44daec38f23a405abff9bebad26c2833418742"),
    "gopls/internal/goversion/goversion.go": ("0aa56f895bcf3b0a15ff3ec370158eb7a24c1274", "853adda7893ea68862b43a8df150366390cde7a8548bb8cf5e7c64adb4c5eded"),
    "gopls/internal/goversion/goversion_test.go": ("e3781496aee01f4d2566ab8daad2ca1e8d4d40d6", "4b5fdd824ed999b63f2484f8b2cafb5b4e26622b2c973686e7cc1c4539975c3e"),
}
GO_PINS = {
    "src/strings/builder.go": "02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
    "src/fmt/print.go": "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
    "src/fmt/format.go": "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def record(path, value):
    path.write_text(json.dumps(value, indent=2, sort_keys=True) + "\n", encoding="ascii")


def put(root, rel, data):
    path = root / rel
    path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with path.open("xb") as file:
        file.write(data)


def verify_input(donor, env):
    def git(*args):
        return run(["git", "--no-replace-objects", *args], donor, env)[1]

    assert git("rev-parse", "HEAD").decode().strip() == AUTHENTIC_COMMIT
    assert git("rev-parse", "HEAD^{tree}").decode().strip() == AUTHENTIC_TREE
    package = git("ls-tree", "-r", "-z", "HEAD", "--", "gopls/internal/goversion")
    assert {rec.split(b"\t", 1)[1].decode() for rec in package.split(b"\0") if rec} == {
        "gopls/" + SOURCE, "gopls/" + TEST}
    original = {}
    for path, (blob, digest) in PINS.items():
        assert git("ls-tree", "-z", "HEAD", "--", path) == f"100644 blob {blob}\t{path}\0".encode()
        body = git("cat-file", "blob", blob)
        assert sha(body) == digest
        original[path] = body
    return original


def original_imports(graph, package_metadata):
    # The shared recorder has a per-stream bound. Preserve every dependency
    # identity, without archiving the large transitive error/source metadata.
    rows = [line.split("\t", 1) for line in graph.decode().splitlines()]
    assert rows and all(len(row) == 2 and row[0] in {"true", "false"} and row[1] for row in rows)
    assert len({row[1] for row in rows}) == len(rows)
    test_external = PACKAGE + "_test [" + PACKAGE + ".test]"
    allowed = {PACKAGE, PACKAGE + ".test", PACKAGE + " [" + PACKAGE + ".test]", test_external}
    actual = {name for standard, name in rows if standard == "false"}
    assert {PACKAGE, test_external, PACKAGE + ".test"} <= actual <= allowed
    real = json.loads(package_metadata)
    assert real["ImportPath"] == PACKAGE
    assert real["GoFiles"] == ["goversion.go"] and real["XTestGoFiles"] == ["goversion_test.go"]
    assert sorted(real["Imports"]) == ["fmt", "strings"]
    assert sorted(real["XTestImports"]) == [PACKAGE, "strings", "testing"]
    assert not real.get("CgoFiles") and not real.get("IgnoredGoFiles")
    assert real["Module"]["Path"] == "golang.org/x/tools/gopls"


def mapped_chain(project, original):
    m = json.loads(project[("go2rust-manifest.json",)])
    sel = json.loads(project[("go2rust-test-selection.json",)])
    assert m["schema"] == "go2rust-manifest/v1" and sel["mode"] == "unit-examples"
    assert [(r["name"], r["kind"], r["go"], r["selected"]) for r in sel["roots"]] == [
        (ROOT, "unit", TEST, True)]
    external = PACKAGE + "_test [" + PACKAGE + ".test]"
    assert m["test_only_packages"] == [external]
    files = {row["go"]: row for row in m["files"]}
    assert len(m["files"]) == 2 and set(files) == {SOURCE, TEST}
    entry = Path("src/lib.rs")
    chain = [entry]
    for src, owner, role in ((SOURCE, PACKAGE, "production"), (TEST, external, "test")):
        row = files[src]
        physical = Path("src/ported", src.removesuffix(".go") + ".rs")
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            owner, role, sha(original["gopls/" + src]), physical.as_posix())
        group_id = "p_" + sha(owner.encode())[:16]
        leaf_id = "f_" + sha(src.encode())[:16]
        group = Path("src/groups", group_id, "mod.rs")
        gate = b"#[cfg(test)] " if role == "test" else b""
        assert gate + f'#[path="groups/{group_id}/mod.rs"] pub mod {group_id};'.encode() in project[entry.parts].splitlines()
        member = f'#[path="../../{physical.relative_to("src").as_posix()}"] mod {leaf_id};'.encode()
        assert gate + member in project[group.parts].splitlines()
        raw = project[physical.parts]
        if role == "test":
            assert raw.count(b"#[test]") == 1 and b"fn g_TestMessage()" in raw
            test_name = f"{group_id}::{leaf_id}::g_{ROOT}"
        else:
            assert b"pub fn g_Message(" in raw and b"pub fn g_OldestSupported(" in raw
            assert raw.count(b"let _g_builder_fmt = ") == 7
            assert raw.count(b".write_string(") == 7
            assert raw.count(b"crate::go_string::display(") == 3
        chain.extend((group, physical))
    assert ("Cargo.lock",) in project and ("Cargo.toml",) in project
    assert ("src", "go_io.rs") in project
    chain.extend((Path("src/go_io.rs"), Path("src/go_string.rs")))
    return chain, test_name


def linked_test(log, target, project, frozen, chain, mode):
    records = [json.loads(line) for line in log.splitlines() if line]
    assert [r["success"] for r in records if r["reason"] == "build-finished"] == [True]
    [item] = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")
              and r["profile"]["test"] and r["target"]["kind"] == ["lib"]]
    exe = Path(item["executable"])
    assert exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe
    assert exe.parent == target / mode / "deps" and re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name)
    assert item["fresh"] is False and Path(item["manifest_path"]) == project / "Cargo.toml"
    assert Path(item["target"]["src_path"]) == project / chain[0]
    raw = regular_dep_info(exe.with_suffix(".d"))
    rule = str(exe).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [words] = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
    deps = {(project / re.sub(r"\\(.)", r"\1", word)).resolve(strict=True)
            for word in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", words)}
    assert {project / p for p in chain} <= deps
    assert {p for p in deps if p.suffix == ".rs"} <= {
        project.joinpath(*p) for p in frozen if p[-1].endswith(".rs")}
    return exe, raw


def replay_rust(work, evidence, archive, frozen, chain, test_name, mode, tools, direct):
    crate, target = work / f"crate-{mode}", work / f"target-{mode}"
    assert not os.path.lexists(target)
    archive_project(crate, frozen)

    def stable():
        assert read_project(archive) == frozen and read_project(crate) == frozen

    stable()
    flags = ["--release"] if mode == "release" else []
    try:
        _, log, _ = run(["cargo", "test", "--no-run", "--lib", "--locked", "--offline",
                         "--message-format=json", *flags], crate, tools | {"CARGO_TARGET_DIR": str(target)},
                        proof=evidence / f"rust-{mode}-build")
    finally:
        stable()
    exe, dep = linked_test(log, target, crate, frozen, chain, mode)
    put(evidence, f"rust-{mode}.rustc-dep-info", dep)
    _, listing, stderr = run([exe, "--list", "--format", "terse"], work, direct,
                             proof=evidence / f"rust-{mode}-list")
    assert listing == f"{test_name}: test\n".encode() and not stderr
    rc, stdout, stderr = run([exe, "--exact", test_name, "--nocapture", "--test-threads", "1"],
                             work, direct, proof=evidence / f"rust-{mode}-runtime")
    assert rc == 0 and not stderr and b"1 passed; 0 failed; 0 ignored" in stdout
    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", stdout) == [test_name.encode()]
    stable()
    record(evidence / f"rust-{mode}-receipt.json", {
        "test": test_name, "exit_status": rc, "stderr_bytes": len(stderr),
        "saw_one_original_root": True, "source_chain": {p.as_posix(): sha(frozen[p.parts]) for p in chain},
        "dep_info_sha256": sha(dep), "frozen_archive_matches_fresh_compiled_clone": True,
    })


def main():
    assert __debug__, "qualification requires assertions"
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--binary", required=True, type=Path)
    args.add_argument("--donor", required=True, type=Path)
    args.add_argument("--evidence", required=True, type=Path)
    argv = args.parse_args()
    compiler = argv.binary.resolve(strict=True)
    assert compiler.is_file() and os.access(compiler, os.X_OK)
    donor, out = argv.donor.resolve(strict=True), argv.evidence.absolute()
    out.mkdir(mode=0o700)
    repo = HERE.parents[1]
    go = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "CGO_ENABLED": "0",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOMAXPROCS": "1",
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "GOCACHEPROG", "GIT_DIR", "GIT_WORK_TREE",
                "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"):
        go.pop(key, None)
    assert run(["go", "version"], repo, go, proof=out / "go-version")[1] == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(run(["go", "env", "GOROOT"], repo, go)[1].decode().strip()).resolve(strict=True)
    stock = {p: (goroot / p).read_bytes() for p in GO_PINS}
    assert {p: sha(raw) for p, raw in stock.items()} == GO_PINS
    for path, data in stock.items():
        put(out / "go-reference", path, data)
    original = verify_input(donor, go)
    for path, data in original.items():
        put(out / "original", path, data)
    head = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], repo, go)[1].decode().strip()
    tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], repo, go)[1].decode().strip()
    assert not os.environ.get("GITHUB_SHA") or os.environ["GITHUB_SHA"] == head
    record(out / "provenance.json", {
        "compiler_sha256": sha(compiler.read_bytes()), "compiler_commit": head, "compiler_tree": tree,
        "upstream_gopls_commit": AUTHENTIC_COMMIT, "upstream_gopls_tree": AUTHENTIC_TREE,
        "pins": PINS, "stock_go_revision": GO_REVISION, "stock_go_pins": GO_PINS,
        "scope": "one unchanged external unit root containing eight table cases; no broader gopls suite",
    })
    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "--version"], repo, go, proof=out / "rust-version")[1].split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rg-original-gopls-goversion-") as tmp:
        work = Path(tmp).resolve(strict=True)
        toolpath, empty, home, cache = (work / name for name in ("tools", "empty", "home", "gomodcache"))
        for path in (toolpath, empty, home, cache):
            path.mkdir()
        go["GOMODCACHE"] = str(cache)
        for name in ("cargo", "rustc", "rustdoc"):
            (toolpath / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            found = shutil.which(name)
            assert found is not None
            (toolpath / name).symlink_to(Path(found).resolve(strict=True))
        tools = {"PATH": str(toolpath), "HOME": str(home), "LANG": "C", "CARGO_HOME": str(home / "cargo"),
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
        direct = tools | {"PATH": str(empty)}
        assert not shutil.which("go", path=tools["PATH"]) and not shutil.which("go", path=direct["PATH"])
        assert run(["cargo", "--version"], work, tools, proof=out / "cargo-version")[1].split()[1] == b"1.93.1"
        source = work / "upstream"
        for path, data in original.items():
            put(source, path, data)
        pkg = "./internal/goversion"
        native_build = source / "gopls"
        _, deps, _ = run(["go", "list", "-deps", "-test", "-f", "{{.Standard}}\t{{.ImportPath}}",
                         "-mod=readonly", pkg], native_build, go, proof=out / "go-deps")
        _, package, _ = run(["go", "list", "-json", "-mod=readonly", pkg], native_build, go,
                            proof=out / "go-package")
        original_imports(deps, package)
        native = work / "goversion.test"
        run(["go", "test", "-p", "1", "-mod=readonly", "-buildvcs=false", "-c", "-o", native, pkg],
            native_build, go, proof=out / "go-build")
        _, listed, err = run([native, "-test.list", "."], work, direct, proof=out / "go-list")
        assert listed == b"TestMessage\n" and not err
        rc, stdout, stderr = run([native, "-test.run", r"^TestMessage$", "-test.v", "-test.count=1"],
                                 work, direct, proof=out / "go-runtime")
        assert rc == 0 and not stderr
        assert re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [ROOT.encode()]
        assert re.findall(rb"(?m)^--- PASS: (\S+) \(", stdout) == [ROOT.encode()]
        native.unlink()
        generated = work / "live-generated"
        run([compiler, "translate", "--source", native_build, "--package", pkg, "--tests", "unit-examples",
             "--rust-layout", "legacy", "--postprocess", "none", "--out", generated], work, go, proof=out / "translate")
        frozen = read_project(generated)
        archive = out / "generated"
        archive_project(archive, frozen)
        assert read_project(archive) == frozen
        record(out / "generated.sha256.json", {"/".join(path): sha(data) for path, data in frozen.items()})
        chain, test_name = mapped_chain(frozen, original)
        assert {p: (source / p).read_bytes() for p in original} == original
        shutil.rmtree(generated)
        shutil.rmtree(source)
        assert not (generated.exists() or source.exists() or native.exists())
        for mode in ("debug", "release"):
            replay_rust(work, out, archive, frozen, chain, test_name, mode, tools, direct)
    assert {p: sha((goroot / p).read_bytes()) for p in GO_PINS} == GO_PINS
    print("PASS: one unchanged gopls version-message unit, Go and Go-free Rust debug and release")


if __name__ == "__main__":
    main()
