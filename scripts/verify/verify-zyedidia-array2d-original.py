#!/usr/bin/env python3
"""Qualify the original Zyedidia Array2D package and all seven original Rust roots."""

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

ROOT = Path(__file__).resolve().parents[2]
DONOR = "fa8e3265198be8ef21f42badd2a087cb042f82f9"
TREE = "ed26913c3cedf3869c0bc92ba3e4ac9ee5fe1590"
SUBTREE = "c9d58ce1b613f01a44350d3cb5ba9aa46fda5f3d"
MODULE = "github.com/zyedidia/generic"
PACKAGE, SELECTOR = MODULE + "/array2d", "./array2d"
EXTERNAL = PACKAGE + "_test [" + PACKAGE + ".test]"
PROD, UNITS, RECT, EXAMPLE = ("array2d/" + x for x in (
    "array2d.go", "array2d_test.go", "rectangular_test.go", "array2d_example_test.go"))
PINS = {
    "array2d/array2d.go": ("e8fa9ab40eedada9e1990f854225816aa7efdefe", 5078, "4687cac7b04f213d34543027e0f0f7594aece1618569611bab9979f75236a1af"),
    "array2d/array2d_test.go": ("6f767a1ddab3d3ff0279ff282e67a4f5d2d8c4c1", 1909, "415dc92ec99052420e64a180686c38ce5fa2543de88f31aa2e9a2cae6bb5f17a"),
    "array2d/rectangular_test.go": ("2e9023f1e65b4974a74257e2c046a428b1d550f2", 1531, "b128afe70ee4a1527fa584c0a771b1be9ea88c35da83e4376a74cbed11cf38fc"),
    "array2d/array2d_example_test.go": ("aadb92bed8efd428ccec90426956fe34ebab4602", 1443, "fca172512a406f7f935e9f4a7e1953b1722c7e8afa6eeda66eea013c81a13c22"),
    "go.mod": ("90e6b35f9ca9435c0028c092d4d3df836807107e", 148, "08a5a6cbb1299c07ddce8ce9cb1ae50891f72417b8f92de8c1a5ed1c65cdb84b"),
    "go.sum": ("7a864c0b31e3418bcae414901c9933594aa27e82", 384, "dc74f2a574491d878697be8589178fa73ca62132797c0bff632b607259966560"),
    "LICENSE": ("356e2699305191964d1989bacd5dce66c0680398", 1074, "86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70"),
    "array2d/README.md": ("a86d909d34e028b2b07c7a1c0abb90832e1e741d", 5967, "52c9311f8c2ca67274095e6ed78ee35070213616ac8710a059833c23e305a87c"),
}
BASE_RUST_ROOTS = frozenset("TestArray2D_" + x for x in ("stringEmpty", "stringValues", "fill", "rowSpan", "row"))
RECT_ROOT = "TestRectangularArray"
EXAMPLE_ROOT = "ExampleArray2D"
RUST_ROOTS = BASE_RUST_ROOTS | {RECT_ROOT, EXAMPLE_ROOT}
NATIVE_ROOTS = RUST_ROOTS
RECT_CHILDREN = ("[4 2]", "[2 4]", "[1 3]", "[3 1]")
NATIVE_CHILDREN = {RECT_ROOT + "/" + s.replace(" ", "_") for s in RECT_CHILDREN}
BODY_PROBE = "TestPinnedZyedidiaArray2DOriginalSharedValueBodies"
RECT_PROBE = "TestPinnedOriginalRectangularUsesCorrelatedLiveRows"
BYTE_PROBE = "TestPinnedExternalArray2DByteExampleKeepsItsValueWrapper"
OBSERVER_ROOT = "TestRustyGopherObserveOriginalExternalExample"
OBSERVER = b"""package array2d_test

import (
    "os"
    "testing"
)

func TestRustyGopherObserveOriginalExternalExample(t *testing.T) {
    path := os.Getenv("GO2RUST_NATIVE_ARRAY2D_PRETRIM")
    if path == "" {
        t.Fatal("expected an exclusive native observation path")
    }
    capture, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
    if err != nil {
        t.Fatal(err)
    }
    old := os.Stdout
    os.Stdout = capture
    defer func() {
        os.Stdout = old
        if err := capture.Close(); err != nil {
            t.Error(err)
        }
    }()
    ExampleArray2D()
}
"""
PROCESS = "scripts/verify/private-replay-sessions.py"
PROJECT = "scripts/verify/verify-mds-original-value.py"
NOTICE_READER = "scripts/verify/read-carried-source-notices.py"
NOTICE_PATH = ("licenses", "external", "github.com", "zyedidia", "generic@fa8e3265198be8ef21f42badd2a087cb042f82f9", "LICENSE")
NOTICE_SHA256 = "86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70"
HELPERS = {
    NOTICE_READER: "0cf781e365f150e21041df4d26b0a03fe5e69e60ebdc88434f0c99e6b911110c",
    PROCESS: "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6",
    PROJECT: "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "scripts/verify/verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "scripts/verify/verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "scripts/verify/verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def put(root, name, raw):
    path = root / name
    path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with path.open("xb") as file:
        assert file.write(raw) == len(raw)


def record(root, name, item):
    put(root, name, (json.dumps(item, indent=2, sort_keys=True) + "\n").encode())


def json_sequence(raw):
    dec = json.JSONDecoder()
    text = raw.decode().lstrip()
    while text:
        row, end = dec.raw_decode(text)
        yield row
        text = text[end:].lstrip()


def authenticated_inputs(run, donor, source, evidence):
    def git(label, *args):
        return run(label, ["git", "--no-replace-objects", *args], donor, timeout=15)

    assert git("donor-revision", "rev-parse", "HEAD", "HEAD^{tree}", "HEAD:array2d").decode().splitlines() == [
        DONOR, TREE, SUBTREE]
    whole = [k for k in PINS if k.startswith("array2d/")]
    assert git("donor-package-tree", "ls-tree", "-r", "-z", "HEAD", "--", "array2d") == b"".join(
        f"100644 blob {PINS[k][0]}\t{k}\0".encode() for k in sorted(whole))
    sealed = {}
    for i, (name, (blob, size, expected)) in enumerate(PINS.items()):
        assert git("donor-mode-" + str(i), "ls-tree", "-z", "HEAD", "--", name) == f"100644 blob {blob}\t{name}\0".encode()
        raw = git("donor-source-" + str(i), "cat-file", "blob", "HEAD:" + name)
        assert len(raw) == size and sha(raw) == expected
        assert hashlib.sha1(f"blob {size}\0".encode() + raw).hexdigest() == blob
        leaf = donor / name
        assert leaf.is_file() and leaf.resolve(strict=True) == leaf and leaf.read_bytes() == raw
        sealed[name] = raw
        put(source, name, raw)
        put(evidence, "upstream/" + name, raw)
    return sealed


def bind_native_graph(raw, source):
    graph = list(json_sequence(raw))
    assert graph and not any(r.get("Incomplete") or r.get("Error") for r in graph)
    users = {r["ImportPath"]: r for r in graph if not r.get("Standard") and not r.get("Goroot")}
    internal = PACKAGE + " [" + PACKAGE + ".test]"
    assert set(users) == {PACKAGE, internal, EXTERNAL, PACKAGE + ".test"}
    ordinary, retained, external = (users[k] for k in (PACKAGE, internal, EXTERNAL))
    assert ordinary["Module"]["Dir"] == str(source) and ordinary["Module"]["Path"] == MODULE
    assert ordinary["Module"]["GoVersion"] == "1.18" and ordinary["Module"]["Main"]
    assert ordinary["GoFiles"] == [Path(PROD).name]
    assert set(ordinary["TestGoFiles"]) == {Path(UNITS).name, Path(RECT).name}
    assert ordinary["XTestGoFiles"] == [Path(EXAMPLE).name]
    assert retained["ForTest"] == external["ForTest"] == PACKAGE
    assert set(retained["GoFiles"]) == {Path(PROD).name, Path(UNITS).name, Path(RECT).name}
    assert external["GoFiles"] == [Path(EXAMPLE).name]
    assert not any(ordinary.get(k) for k in ("CgoFiles", "IgnoredGoFiles", "SFiles", "EmbedFiles"))
    stock = {r["ImportPath"]: r for r in graph if r.get("Standard") and r.get("Goroot") and not r.get("ForTest")}
    stack, initialized = list(ordinary["Imports"]) + ["testing"], set()
    while stack:
        path = stack.pop()
        if path not in initialized:
            initialized.add(path)
            stack.extend(stock[path].get("Imports", ()))
    assert "reflect" in initialized  # already present even without the omitted same-package file's direct import
    return sorted(users)


def passed_go(raw, package, tests):
    ev = list(json_sequence(raw))
    assert ev and all(r["Package"] == package and r["Action"] not in {"skip", "fail"} for r in ev)
    assert sum(r["Action"] == "pass" and "Test" not in r for r in ev) == 1
    for action in ("run", "pass"):
        assert sorted(r["Test"] for r in ev if r["Action"] == action and r.get("Test")) == sorted(tests)


def observed_stdout(path):
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as fd:
        before = os.fstat(fd.fileno())
        assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 < before.st_size <= 4096
        raw = fd.read(before.st_size+1)
        after = os.fstat(fd.fileno())
    assert len(raw) == before.st_size and (before.st_ino, before.st_size, before.st_mtime_ns) == (
        after.st_ino, after.st_size, after.st_mtime_ns)
    return raw


def bind_rust(frozen):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    files = json.loads(frozen[("go2rust-test-files.json",)])
    proof = json.loads(frozen[("go2rust-closed-shared-value-unit-files.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    assert not manifest.get("not_selected") and manifest["test_only_packages"] == [EXTERNAL]
    assert (files["schema"], files["package"]) == ("go2rust-test-files/v1", PACKAGE)
    internal = {r["go"]: r for r in files["files"]}
    assert len(files["files"]) == len(internal) == 2 and set(internal) == {UNITS, RECT}
    assert all(r["sha256"] == PINS[k][2] for k, r in internal.items())
    assert internal[UNITS]["selected"] and all(r["kind"] == "unit" for r in internal[UNITS]["roots"])
    assert sorted(r["name"] for r in internal[UNITS]["roots"]) == sorted(BASE_RUST_ROOTS)
    assert internal[RECT]["selected"] and [(r["kind"],r["name"]) for r in internal[RECT]["roots"]] == [("unit",RECT_ROOT)]
    assert (proof["schema"], proof["package"]) == ("go2rust-closed-shared-value-unit-files/v1", PACKAGE)
    assert not proof.get("omitted")
    [external_example] = proof["external_examples"]
    assert external_example["selected"] and external_example["go"] == EXAMPLE and external_example["sha256"] == PINS[EXAMPLE][2]
    assert [(r["kind"], r["name"]) for r in external_example["roots"]] == [("example", EXAMPLE_ROOT)]

    assert len(manifest["files"]) == 4
    mapped = {r["go"]: r for r in manifest["files"]}
    assert set(mapped) == {PROD, UNITS, RECT, EXAMPLE}
    chain = [Path("src/lib.rs")] + [
        Path("src", n + ".rs") for n in ("go_slice", "go_string", "go_io", "go_typed_panic", "go_subtest", "go_example")]
    aliases, names, linked = {}, [], {}
    for name in (PROD, UNITS, RECT, EXAMPLE):
        is_test = name != PROD
        owner = EXTERNAL if name == EXAMPLE else PACKAGE
        pkg = "p_" + sha(owner.encode())[:16]
        leaf = "f_" + sha(name.encode())[:16]
        rust = Path("src/ported", name.removesuffix(".go") + ".rs")
        group = Path("src/groups", pkg, "mod.rs")
        row = mapped[name]
        assert (row["package"], row["role"], row["rust"], row["sha256"]) == (
            owner, ("test" if is_test else "production"), rust.as_posix(), PINS[name][2])
        gate = "#[cfg(test)] " if name == EXAMPLE else ""
        assert frozen[("src", "lib.rs")].splitlines().count(
            f'{gate}#[path="groups/{pkg}/mod.rs"] pub mod {pkg};'.encode()) == 1
        relative = "../../" + rust.relative_to("src").as_posix()
        gate = "#[cfg(test)] " if is_test else ""
        assert frozen[group.parts].splitlines().count(f'{gate}#[path="{relative}"] mod {leaf};'.encode()) == 1
        if group not in chain:
            chain.append(group)
        chain.append(rust)
        aliases[(group.parent / relative).as_posix()] = rust
        linked[name] = {"go_sha256": PINS[name][2], "rust_path": rust.as_posix(),
                        "rust_sha256": sha(frozen[rust.parts]), "qualified_roots": []}
        original = frozen[rust.parts]
        tests = re.findall(rb"(?m)^#\[test\]\nfn (\w+)\(\)", original)
        if name == UNITS:
            assert sorted(tests) == sorted(("g_" + test).encode() for test in BASE_RUST_ROOTS)
            assert b"::__rg_shared_constructor_g_New_" in original
            assert all(("::g_" + method + "(").encode() in original for method in ("Get", "Fill", "RowSpan", "Row", "String"))
            names.extend(pkg + "::" + leaf + "::" + symbol.decode() for symbol in tests)
            linked[name]["qualified_roots"] = sorted(BASE_RUST_ROOTS)
        elif name == RECT:
            assert tests == [("g_" + RECT_ROOT).encode()]
            assert b"crate::go_subtest::run(_g_case_name" in original
            assert b"crate::go_slice::Slice::<crate::go_slice::Slice<i64>>::make(" in original
            assert original.count(b"g_check(_g_checked_owner)") == 3
            assert original.count(b"_g_deq_a.is_nil() == _g_deq_b.is_nil()") == 2
            assert all(("::g_" + method + "(").encode() in original for method in
                       ("Copy", "Get", "Set", "Fill", "RowSpan", "Row", "String"))
            assert all(re.search(rb"::__rg_shared_\w*_g_" + constructor + rb"_", original) for constructor in
                       (b"New", b"NewFilled", b"OfJagged"))
            assert b"append_print_ragged_ints(" in original and b"append_print_ints(" in original
            names.extend(pkg + "::" + leaf + "::" + symbol.decode() for symbol in tests)
            linked[name]["qualified_roots"] = [RECT_ROOT]
        elif name == EXAMPLE:
            assert tests == [("g_" + EXAMPLE_ROOT).encode()]
            assert b"crate::go_example::run(" in original and b"crate::go_example::append(_g_board.bytes())" in original
            assert b"g_arr: crate::" in original and b"__rg_shared_slice_g_Array2D_uint8" in original
            assert original.count(b"crate::go_slice::Slice::<u8>::literal") == 9
            assert all(("::g_" + method + "(").encode() in original for method in
                       ("Height", "Width", "Set", "Get", "PrintBoard"))
            assert b"::g_Set(g_s.g_arr.clone(), 2i64, 5i64, 3u8)" in original
            assert original.index(b"::g_Set(g_s.g_arr.clone()") < original.index(b"::g_PrintBoard(g_s.clone())")
            assert b".write_string(crate::go_string::display(_g_item))" in original
            names.extend(pkg + "::" + leaf + "::" + symbol.decode() for symbol in tests)
            external_symbol = names[-1]
            linked[name]["qualified_roots"] = [EXAMPLE_ROOT]
        else:
            assert not tests
            assert b".copy_from(" in original and b".view(" in original
            assert b"::go_slice::Slice<i64>" in original and b"::go_slice::Slice<u8>" in original
            assert b"::go_io::StringBuilder::new()" in original
            assert b"struct __rg_shared_slice_g_Array2D {" in original
            assert b"struct __rg_shared_slice_g_Array2D_uint8 {" in original
            assert all(original.count((" fn g_" + method + "(").encode()) == 2 for method in
                       ("Copy", "Width", "Height", "Get", "Set", "Fill", "RowSpan", "Row", "String"))
    return chain, aliases, sorted(names), linked, external_symbol


def qualify(opt, sessions):
    out = opt.evidence.absolute()
    out.mkdir(mode=0o700)
    state = {"schema": "original-zyedidia-array2d-v1", "phase": "provenance", "upstream": DONOR,
             "upstream_tree": TREE, "whole_package_native": sorted(NATIVE_ROOTS),
             "selected_rust_only": sorted(RUST_ROOTS),
             "selected_original_rectangular_cases": list(RECT_CHILDREN),
             "not_selected_for_rust": []}
    try:
        for path, expected in HELPERS.items():
            assert sha((ROOT / path).read_bytes()) == expected, path
        helper = runpy.run_path(str(ROOT / PROJECT))
        read_project, archive_project, linked_test = (helper[k] for k in ("read_project", "archive_project", "linked_test"))
        notice_reader = ROOT / NOTICE_READER
        assert notice_reader.resolve(strict=True) == notice_reader and notice_reader.is_file()
        read_carried_notices = runpy.run_path(str(notice_reader))["read_carried_notices"]

        def frozen_project(crate):
            files = read_project(crate)
            notices = read_carried_notices(crate, {NOTICE_PATH: NOTICE_SHA256})
            assert not files.keys() & notices.keys()
            return files | notices
        comp, donor = (p.resolve(strict=True) for p in (opt.compiler, opt.donor))
        assert comp == opt.compiler.absolute() and sha(comp.read_bytes()) == opt.compiler_sha256
        rustup_home = Path(os.environ.get("RUSTUP_HOME") or (Path(os.environ["HOME"]) / ".rustup")).resolve(strict=True)
        toolchain = rustup_home / "toolchains/1.93.1-x86_64-unknown-linux-gnu"
        rust_bin = (toolchain / "bin").resolve(strict=True)
        assert rust_bin == toolchain / "bin"
        for tool in ("rustc", "rustdoc", "cargo"):
            physical = rust_bin / tool
            assert physical.is_file() and physical.resolve(strict=True) == physical
        with tempfile.TemporaryDirectory(prefix="rg-array2d-original-") as work_dir:
            work = Path(work_dir).resolve()
            source, clean, tools, go_cache, modcache = (work / d for d in ("source", "clean", "tools", "go-cache", "module-cache"))
            stream = out / "commands"
            for d in (source, clean, tools, go_cache, modcache, stream, work/"home", work/"tmp"):
                d.mkdir(mode=0o700)
            host = {"HOME": str(work/"home"), "TMPDIR": str(work/"tmp"), "TZ": "UTC", "LC_ALL": "C"}
            native = host | dict(PATH=os.environ["PATH"], GOTOOLCHAIN="local", GOENV="off", GOWORK="off",
                                 GOPROXY="off", GOSUMDB="off", GOVCS="*:off", GOTELEMETRY="off", GOFLAGS="",
                                 GOEXPERIMENT="", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                                 GOMAXPROCS="2", GOCACHE=str(go_cache), GOMODCACHE=str(modcache))
            direct = host | {"PATH": ""}
            def run(label, argv, cwd=source, env=native, timeout=90, quiet=True):
                status, raw, stderr = sessions.command(label, argv, cwd, env, stream, timeout=timeout, limit=768*1024)
                assert status == 0 and (not quiet or not stderr), (label, status)
                return raw

            # The stock installed binary, not a rustup proxy under the
            # hermetic HOME, proves the sysroot through the bounded runner.
            sysroot = run("rust-sysroot", [rust_bin/"rustc", "--print", "sysroot"], clean, direct, timeout=8)
            assert sysroot == (str(toolchain) + "\n").encode()
            assert run("go-version", ["go", "version"]) == b"go version go1.26.3 linux/amd64\n"
            commit, tree = run("actual-source", ["git", "--no-replace-objects", "rev-parse", "HEAD", "HEAD^{tree}"], ROOT).decode().splitlines()
            if os.environ.get("GITHUB_ACTIONS") == "true":
                assert commit == os.environ["GITHUB_SHA"]
            state.update(compiler_commit=commit, compiler_tree=tree, compiler_sha256=opt.compiler_sha256)
            sealed = authenticated_inputs(run, donor, source, out)

            def unchanged():
                assert {str(p.relative_to(source)): p.read_bytes() for p in source.rglob("*") if p.is_file()} == sealed
                assert sha(comp.read_bytes()) == opt.compiler_sha256

            state["phase"] = "whole-original-native"
            graph = run("go-dependency-graph", ["go", "list", "-buildvcs=false", "-mod=readonly", "-deps", "-test", "-json", SELECTOR])
            state["original_graph"] = bind_native_graph(graph, source)
            events = run("go-whole-original", ["go", "test", "-mod=readonly", "-buildvcs=false", "-json", "-count=1", SELECTOR], timeout=140)
            passed_go(events, PACKAGE, NATIVE_ROOTS | NATIVE_CHILDREN)
            expected_native_order = [RECT_ROOT + "/" + s.replace(" ", "_") for s in RECT_CHILDREN]
            assert [r["Test"] for r in json_sequence(events) if r["Action"] == "pass" and
                    r.get("Test") in NATIVE_CHILDREN] == expected_native_order
            state["native"] = {"roots_passed": sorted(NATIVE_ROOTS), "children_passed": sorted(NATIVE_CHILDREN),
                               "example_stdout": "ordinary Go test assertion uses original normalized Example output"}
            unchanged()

            # Separate authored observation, not another upstream root.
            # The observer calls the actual original external Example in
            # a private complete source clone. Its stdout is untrimmed.
            state["phase"] = "separate-native-example-pretrim-observation"
            observer_source, observer_bin = work/"observer-source", work/"observer-go"
            observer_source.mkdir(mode=0o700)
            wrapper = "array2d/zz_rustygopher_native_pretrim_test.go"
            assert wrapper not in sealed
            observer = sealed | {wrapper: OBSERVER}
            for filename, raw in observer.items():
                put(observer_source, filename, raw)
            put(out, "author/native-pretrim-wrapper.go.source", OBSERVER)
            run("go-native-observer-build", ["go", "test", "-c", "-mod=readonly", "-buildvcs=false",
                "-o", observer_bin, SELECTOR], observer_source, timeout=140)
            listed = run("go-native-observer-list", [observer_bin, "-test.list", "."], clean, direct)
            assert sorted(listed.decode().splitlines()) == sorted(NATIVE_ROOTS | {OBSERVER_ROOT})
            binding = sha(observer_bin.read_bytes())
            output = work/"native-pretrim"
            result = run("go-native-observe", [observer_bin, "-test.v", "-test.count=1", "-test.parallel=1",
                         "-test.run=^" + OBSERVER_ROOT + "$"], clean,
                         direct | {"GO2RUST_NATIVE_ARRAY2D_PRETRIM":str(output)})
            assert re.findall(rb"(?m)^=== RUN   (\S+)$",result) == [OBSERVER_ROOT.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\S+) \(",result) == [OBSERVER_ROOT.encode()]
            assert result.splitlines()[-1] == b"PASS" and b"SKIP:" not in result
            native_observed = observed_stdout(output)
            assert sha(observer_bin.read_bytes()) == binding
            put(out, "golden/native/"+EXAMPLE_ROOT+".actual-pretrim.stdout", native_observed)
            assert {str(p.relative_to(observer_source)):p.read_bytes() for p in observer_source.rglob("*") if p.is_file()} == observer
            state["separate_native_pretrim"] = {"wrapper_sha256":sha(OBSERVER),"binary_sha256":binding,
                                                 "observed_sha256":sha(native_observed)}
            output.unlink()
            observer_bin.unlink()
            shutil.rmtree(observer_source)
            unchanged()

            state["phase"] = "separate-typed-producer-probe"
            body = run("typed-original-source-probe", ["go", "test", "-count=1", "-mod=readonly", "-buildvcs=false", "-json",
                       "-tags", "rg_original_shared_scalar_slice,rg_original_shared_scalar_rectangular,rg_original_shared_scalar_external_byte",
                       "-run", "^(" + BODY_PROBE + "|" + RECT_PROBE + "|" + BYTE_PROBE + ")$", "./internal/compiler"], ROOT,
                       native | {"GO2RUST_PINNED_ZYEDIDIA_ARRAY2D_GO": str(source / PROD),
                                 "GO2RUST_PINNED_ZYEDIDIA_ARRAY2D_RECTANGULAR_GO": str(source / RECT),
                                 "GO2RUST_PINNED_ZYEDIDIA_ARRAY2D_EXTERNAL_GO": str(source / EXAMPLE)}, timeout=165)
            passed_go(body, "example.invalid/go2rust/internal/compiler", {BODY_PROBE, RECT_PROBE, BYTE_PROBE})
            state["separate_typed_probes"] = sorted((BODY_PROBE, RECT_PROBE, BYTE_PROBE))

            state["phase"] = "translate-original-selected-test-file"
            generated = work / "generated"
            run("translate", [comp, "translate", "--source", source, "--package", SELECTOR, "--tests", "unit",
                              "--test-file", Path(UNITS).name, "--test-file", Path(RECT).name,
                              "--closed-shared-scalar-slice-tests", "--closed-shared-scalar-slice-external-example",
                              "--test-subtest-completion-trace",
                              "--rust-layout", "legacy", "--postprocess", "none", "--out", generated], timeout=120)
            unchanged()
            frozen = frozen_project(generated)
            assert 0 < sum(map(len, frozen.values())) < 1024*1024
            assert frozen[NOTICE_PATH] == sealed["LICENSE"]
            put(out, "donor-notices/LICENSE", frozen[NOTICE_PATH])
            state["frozen_crate_notices"] = {"/".join(NOTICE_PATH): NOTICE_SHA256}
            archive = out / "generated"
            archive_project(archive, frozen)
            assert frozen_project(archive) == frozen
            chain, aliases, tests, mapped, external_symbol = bind_rust(frozen)
            state["mapped"] = mapped
            for path in (source, generated, go_cache, modcache):
                shutil.rmtree(path)
            for name in ("rustc", "rustdoc", "cargo"):
                (tools / name).symlink_to((rust_bin / name).resolve(strict=True))
                assert (tools / name).resolve(strict=True).parent == rust_bin
            for name in ("cc", "gcc", "as", "ar", "ld"):
                path = shutil.which(name, path=native["PATH"])
                assert path is not None
                (tools / name).symlink_to(Path(path).resolve(strict=True))
            assert shutil.which("go", path=str(tools)) is None
            rust = host | dict(PATH=str(tools), CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1",
                               RUSTC=str(tools/"rustc"), RUSTDOC=str(tools/"rustdoc"))
            for name in ("rustc", "cargo"):
                assert run(name + "-version", [tools/name, "--version"], clean, rust).split()[1] == b"1.93.1"
            state["rust"] = {}
            for profile in ("debug", "release"):
                state["phase"] = "selected-original-" + profile
                crate, target, home = (work / (profile + "-" + d) for d in ("crate", "target", "cargo-home"))
                home.mkdir(mode=0o700)
                archive_project(crate, frozen)
                mode = rust | {"CARGO_TARGET_DIR": str(target), "CARGO_HOME": str(home)}
                flags = ["--release"] if profile == "release" else []
                assert not os.path.lexists(target) and frozen_project(crate) == frozen
                build = run("compile-" + profile, [tools/"cargo", "test", "--lib", "--no-run", "--offline", "--locked",
                            "--message-format=json", *flags], crate, mode, timeout=135, quiet=False)
                exe, dep = linked_test(build, target, crate, profile, chain, aliases, frozen)
                put(out, profile + ".rustc-dep-info", dep)
                listing = run("list-" + profile, [exe, "--list", "--format", "terse"], clean, direct)
                assert sorted(listing.decode().splitlines()) == [t + ": test" for t in tests]
                status, raw, child_trace = sessions.command("run-" + profile,
                    [exe, "--test-threads", "1", "--nocapture"], clean,
                    direct | {"GO2RUST_TEST_SUBTEST_TRACE":"completion-v1"}, stream, timeout=90, limit=768*1024)
                assert status == 0
                assert sorted(s.decode() for s in re.findall(rb"(?m)^test (\S+) \.\.\. ok$", raw)) == tests
                assert b"7 passed; 0 failed; 0 ignored" in raw
                # Only the four successful original child completions may
                # write this opt-in sidecar protocol; no other stderr.
                expected_trace = b"".join(b"GO2RUST_SUBTEST_PASS_V1\t" +
                    s.encode().hex().encode() + b"\n" for s in RECT_CHILDREN)
                assert child_trace == expected_trace
                state["rust_child_trace_" + profile] = {"names": list(RECT_CHILDREN), "sha256": sha(child_trace)}
                binary=sha(exe.read_bytes())
                # The very same frozen linked test binary executes
                # its real Example again with the test-only pretrim hook.
                output=work/(profile+"-pretrim")
                observed=run("observe-"+profile,[exe,"--exact",external_symbol,"--test-threads","1","--nocapture"],
                             clean,direct|{"GO2RUST_EXAMPLE_PRETRIM_PATH":str(output)})
                assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$",observed)==[external_symbol.encode()]
                assert b"1 passed; 0 failed; 0 ignored" in observed
                actual=observed_stdout(output)
                assert actual==native_observed and sha(exe.read_bytes())==binary
                put(out, "golden/"+profile+"/"+EXAMPLE_ROOT+".actual-pretrim.stdout",actual)
                output.unlink()
                assert frozen_project(crate) == frozen_project(archive) == frozen
                assert all(not os.path.lexists(p) for p in (source, generated, go_cache, modcache,observer_source,observer_bin))
                state["rust"][profile] = {"passed": tests, "binary_sha256": binary,
                    "dependency_sha256": sha(dep), "required_linked_files": [p.as_posix() for p in chain],
                    "observed_pretrim_stdout_sha256":sha(actual)}
        state["phase"] = "selected-original-array2d-complete"
        print(json.dumps(state, sort_keys=True))
    finally:
        record(out, "status.json", state)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("original Array2D qualification requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    for field in ("donor", "compiler", "evidence", "cleanup-marker"):
        parser.add_argument("--" + field, required=True, type=Path)
    parser.add_argument("--compiler-sha256", required=True)
    args = parser.parse_args()
    process = ROOT / PROCESS
    assert sha(process.read_bytes()) == HELPERS[PROCESS]
    runpy.run_path(str(process))["replay_with_custody"](args, qualify)
