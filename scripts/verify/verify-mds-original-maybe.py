#!/usr/bin/env python3
"""Replay only the unchanged TestMaybe from the first MDS/value Maybe revision."""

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


HERE = Path(__file__).resolve().parent
COMMIT = "23409e4690f6b76a4cc1f121cc7003b2e41b2389"
TREE = "49adddb2595e03e22f5c78e830fdfdf1f8a13e6f"
VALUE_TREE = "5c6b736068eaa31195c44ef2f950c3d6bf066fdd"
MODULE = "github.com/creachadair/mds"
PACKAGE = MODULE + "/value"
EXTERNAL = PACKAGE + "_test [" + PACKAGE + ".test]"
TEST = "value/maybe_test.go"
ROOT = "TestMaybe"
CHILDREN = ("Zero", "Present", "Or", "String")
ROOTS = (
    ("value/example_test.go", 11, "example", "ExampleMaybe"),
    (TEST, 10, "unit", ROOT),
    (TEST, 66, "unit", "TestCheck"),
    ("value/value_test.go", 9, "unit", "TestPtr"),
    ("value/value_test.go", 20, "unit", "TestAt"),
    ("value/value_test.go", 35, "unit", "TestAtDefault"),
    ("value/value_test.go", 52, "unit", "TestCond"),
)
OMIT_UNITS = tuple(name for _, _, kind, name in ROOTS if kind == "unit" and name != ROOT)
PINS = {
    "go.mod": ("7ce254149b02d8d808cdd9f061a94c3b1bbbc08b", 84, "5fffdbcf840241c339fce3f0d766903f2ec6d7dc1849d4980de6d2d77cd43658"),
    "go.sum": ("5a8d551d88dd6f499c93031853a13282e840cd36", 167, "6ba1f1ec5cac9d186a7701f560308f919d1d8ddccb49cbf2aaf6281a48268c74"),
    "LICENSE": ("0426076d4a2e8c5b7429001f7b6e382af0493350", 1450, "be0fe41d9dbda2ac37d177b4f44e7c64177a670f29c75c27302cbf181cdc8185"),
    "value/example_test.go": ("a560265bc985d5f6a26f7734921d6c01ea9646d6", 536, "0427e4a897b2d568e7b1a57f51a4ec873284bd76425da02d0069dcc955406df9"),
    "value/maybe_test.go": ("7350e333940948f657e60093b2e54757cb3afa72", 1797, "da68371d013d1bfc44ad4b8ac826c477a1d06002d4ced7b00a6ef66cf29c5b41"),
    "value/maybe.go": ("4a6633de655719b005a4b99be4eb587e3b0f1f39", 1758, "be17a284a2f760981a8aa761844d8df01b92ae694cefb3710dd02f7c97534cf7"),
    "value/value_test.go": ("d176ba03c489e71ffa7a7ff612bcf0f821285d27", 1422, "6c3d13e26aa042746c3f7a21016ff40b88e1a8129e291d1f6a7856d5f179a5e8"),
    "value/value.go": ("f8f922ab451e30131b68c5f4e76ac3d4d7f0d58f", 593, "8e520e106b3b6cdddae44d2a1f1a472b3dff68f215e701dc561403e10cbeba37"),
}
HELPERS = {
    "verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "verify-mds-original-value.py": "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
}


# Deliberately expected failure in a separate authored graph. Only the two
# byte-identical production files and their module/legal files are copied
# here. The historical test input and its successful replay are untouched.
DIAGNOSTIC_ROOT = "TestFiniteRecordDiagnosticWitness"
DIAGNOSTIC_TEST = "value/rg_finite_record_diagnostic_test.go"
DIAGNOSTIC_BASIS = ("LICENSE", "go.mod", "go.sum", "value/maybe.go", "value/value.go")
DIAGNOSTIC_GO = b'''package value_test

import (
	"testing"

	"github.com/creachadair/mds/value"
)

func TestFiniteRecordDiagnosticWitness(t *testing.T) {
	t.Fatalf("RG_MDS_FINITE present=[%v] missing=[%v] end", value.Just("papaya"), value.Absent[string]())
}
'''
DIAGNOSTIC_BYTES = b"RG_MDS_FINITE present=[papaya] missing=[Absent[string]] end"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def source_inputs(donor, env, evidence, shared, *, authored=False):
    git, put = shared["git"], shared["put"]
    for arg, want in (("HEAD", COMMIT), ("HEAD^{tree}", TREE), ("HEAD:value", VALUE_TREE)):
        assert git(donor, env, "rev-parse", arg).strip() == want.encode("ascii")
    files = sorted(path for path in PINS if path.startswith("value/"))
    assert git(donor, env, "ls-tree", "-r", "-z", "HEAD", "--", "value") == b"".join(
        f"100644 blob {PINS[path][0]}\t{path}\0".encode("ascii") for path in files)
    exact = {}
    for path, (blob, size, digest) in PINS.items():
        assert git(donor, env, "ls-tree", "-z", "HEAD", "--", path) == f"100644 blob {blob}\t{path}\0".encode()
        assert git(donor, env, "cat-file", "-s", blob).strip() == str(size).encode()
        raw = git(donor, env, "cat-file", "blob", blob)
        assert len(raw) == size and sha(raw) == digest
        if not authored:
            put(evidence / "original", path, raw)
        elif path in DIAGNOSTIC_BASIS:
            put(evidence / "basis", path, raw)
        exact[path] = raw
    return exact


def native_test(source, work, evidence, go, direct, run):
    def checked(args, receipt, cwd=source, env=go):
        return run(args, cwd, env, proof=evidence / receipt)

    _, metadata, err = checked(["go", "list", "-json", "-mod=readonly", "./value"], "go-package")
    assert not err
    p = json.loads(metadata)
    assert p["ImportPath"] == PACKAGE and p["Module"]["Path"] == MODULE
    assert sorted(p["GoFiles"]) == ["maybe.go", "value.go"]
    assert sorted(p["XTestGoFiles"]) == ["example_test.go", "maybe_test.go", "value_test.go"]
    assert p["Imports"] == ["fmt"]
    assert sorted(p["XTestImports"]) == ["fmt", PACKAGE, "strconv", "testing"]
    assert not any(p.get(key) for key in ("CgoFiles", "SFiles", "IgnoredGoFiles", "TestGoFiles"))
    _, graph, err = checked(["go", "list", "-deps", "-test", "-f", "{{.Standard}}\t{{.ImportPath}}",
                             "-mod=readonly", "./value"], "go-deps")
    assert not err
    deps = [line.split("\t", 1) for line in graph.decode().splitlines()]
    assert deps and all(len(row) == 2 and row[0] in {"true", "false"} and row[1] for row in deps)
    assert len({row[1] for row in deps}) == len(deps)
    actual = {name for standard, name in deps if standard == "false"}
    required = {PACKAGE, PACKAGE + ".test", EXTERNAL}
    assert required <= actual <= required | {PACKAGE + " [" + PACKAGE + ".test]"}

    native = work / "value.test"
    checked(["go", "test", "-p", "1", "-mod=readonly", "-buildvcs=false", "-c", "-o", native, "./value"], "go-build")
    assert native.is_file() and not native.is_symlink()
    _, listed, err = checked([native, "-test.list", "."], "go-list", work, direct)
    assert not err and sorted(listed.decode("ascii").splitlines()) == sorted(name for _, _, _, name in ROOTS)
    rc, stdout, stderr = checked([native, "-test.run", f"^{ROOT}$", "-test.v", "-test.count=1", "-test.parallel=1"],
                                 "go-runtime", work, direct)
    assert rc == 0 and not stderr
    names = [ROOT, *(f"{ROOT}/{child}" for child in CHILDREN)]
    assert re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [name.encode() for name in names]
    assert sorted(re.findall(rb"(?m)^[ \t]*--- PASS: (\S+) \(", stdout)) == sorted(name.encode() for name in names)
    assert stdout.splitlines()[-1:] == [b"PASS"]
    native.unlink()
    return stderr


def compiled_chain(frozen):
    manifest, selection = (json.loads(frozen[(name,)]) for name in
                           ("go2rust-manifest.json", "go2rust-test-selection.json"))
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [EXTERNAL]
    assert (selection["schema"], selection["mode"], selection["package"], selection["root_only"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE, True)
    assert set(selection) == {"schema", "mode", "root_only", "package", "roots"}
    expected = [(path, line, kind, name, EXTERNAL, name == ROOT,
                 "" if name == ROOT else
                 "original stdout Example explicitly omitted by --omit-example-root" if kind == "example" else
                 "original unit explicitly omitted by --omit-unit-root")
                for path, line, kind, name in ROOTS]
    assert [(r["go"], r["line"], r["kind"], r["name"], r["package"], r["selected"], r.get("reason", ""))
            for r in selection["roots"]] == expected

    files = {row["go"]: row for row in manifest["files"]}
    assert len(manifest["files"]) == 5 and set(files) == {path for path in PINS if path.startswith("value/")}
    entry = Path("src/lib.rs")
    root = frozen[entry.parts].splitlines()
    groups, leaves, aliases = set(), [], {}
    rust_name = None
    for path, row in files.items():
        is_test = path.endswith("_test.go")
        role, owner = ("test", EXTERNAL) if is_test else ("production", PACKAGE)
        physical = Path("src/ported", path.removesuffix(".go") + ".rs")
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            owner, role, PINS[path][2], physical.as_posix())
        pmod = "p_" + sha(owner.encode())[:16]
        fmod = "f_" + sha(path.encode())[:16]
        group = Path("src/groups", pmod, "mod.rs")
        groups.add(group)
        gate = '#[cfg(test)] ' if is_test else ""
        assert root.count(f'{gate}#[path="groups/{pmod}/mod.rs"] pub mod {pmod};'.encode()) == 1
        via_group = "../../" + physical.relative_to("src").as_posix()
        assert frozen[group.parts].splitlines().count(f'{gate}#[path="{via_group}"] mod {fmod};'.encode()) == 1
        aliases[(group.parent / via_group).as_posix()] = physical
        leaves.append(physical)
        body = frozen[physical.parts]
        assert body.count(b"#[test]") == int(path == TEST)
        if path == TEST:
            assert b"fn g_TestMaybe()" in body
            assert body.count(b"crate::go_subtest::run(") == len(CHILDREN)
            rust_name = f"{pmod}::{fmod}::g_{ROOT}"
        if path == "value/example_test.go":
            assert b"g_randomValues" in body and b"fn g_ExampleMaybe(" not in body
    assert rust_name and len(aliases) == 5 and len(groups) == 2
    chain = [entry, *sorted(groups), *sorted(leaves), Path("src/go_subtest.rs")]
    assert all(frozen.get(p.parts) for p in chain)
    assert b"GO2RUST_SUBTEST_PASS_V1" in frozen[("src", "go_subtest.rs")]
    assert frozen.get(("Cargo.lock",)) and frozen.get(("Cargo.toml",))
    return chain, rust_name, aliases


def rust_test(work, evidence, archive, frozen, chain, name, aliases, profile, rust, direct, native_err, shared):
    run, snapshot, copy = (shared[k] for k in ("run", "read_project", "archive_project"))
    crate, target = work / f"crate-{profile}", work / f"target-{profile}"
    assert not os.path.lexists(target)
    copy(crate, frozen)

    def stable():
        assert snapshot(archive) == frozen and snapshot(crate) == frozen

    flags = ["--release"] if profile == "release" else []
    stable()
    try:
        _, build, _ = run(["cargo", "test", "--no-run", "--lib", "--locked", "--offline",
                           "--message-format=json", *flags], crate, rust | {"CARGO_TARGET_DIR": str(target)},
                          timeout=100, proof=evidence / f"rust-{profile}-build")
    finally:
        stable()
    exe, dep = shared["linked_test"](build, target, crate, profile, chain, aliases, frozen)
    shared["put"](evidence, f"rust-{profile}.rustc-dep-info", dep)
    _, listing, err = run([exe, "--list", "--format", "terse"], work, direct, proof=evidence / f"rust-{profile}-list")
    assert not err and listing == f"{name}: test\n".encode()
    command = [exe, "--exact", name, "--nocapture", "--test-threads", "1"]
    try:
        rc, stdout, err = run(command, work, direct, proof=evidence / f"rust-{profile}-runtime")
    finally:
        stable()
    assert rc == 0 and err == native_err == b""
    passed = b"1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out"
    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", stdout) == [name.encode()]
    assert passed in stdout

    # Observe completion on the same linked binary, separately from the
    # untraced direct runtime and without changing the original Go inputs.
    trace_env = direct | {"GO2RUST_TEST_SUBTEST_TRACE": "completion-v1"}
    try:
        trace_rc, trace_stdout, trace_stderr = run(
            command, work, trace_env, proof=evidence / f"rust-{profile}-subtest-trace")
    finally:
        stable()
    assert trace_rc == 0
    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", trace_stdout) == [name.encode()]
    assert passed in trace_stdout
    expected_trace = b"".join(
        b"GO2RUST_SUBTEST_PASS_V1\t" + child.encode("ascii").hex().encode("ascii") + b"\n"
        for child in CHILDREN
    )
    assert trace_stderr == expected_trace, "incomplete or unexpected Rust subtest completion trace"
    shared["record"](evidence, f"rust-{profile}-receipt.json", {
        "original_root": ROOT, "binary_root": name, "exit_status": rc, "stderr_bytes": len(err),
        "source_chain": {path.as_posix(): sha(frozen[path.parts]) for path in chain},
        "dep_info_sha256": sha(dep), "frozen_archive_matches_fresh_compiled_clone": True,
        "subtest_completion_trace": {
            "exit_status": trace_rc, "raw_stderr_sha256": sha(trace_stderr),
            "children_in_completion_order": list(CHILDREN),
        },
    })



def checked_rust_bin(repo, evidence, env, run):
    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, env)[1].decode().strip()) / "bin"
    _, rustc, err = run([sysbin / "rustc", "--version"], repo, env, proof=evidence / "rust-version")
    assert not err and rustc.split()[1] == b"1.93.1"
    return sysbin


def replay_environments(work, evidence, env, sysbin, run):
    tools, empty, home, mods = (work / name for name in ("tools", "empty", "home", "gomodcache"))
    for path in (tools, empty, home, mods):
        path.mkdir()
    env["GOMODCACHE"] = str(mods)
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
    _, cargo, err = run(["cargo", "--version"], work, rust, proof=evidence / "cargo-version")
    assert not err and cargo.split()[1] == b"1.93.1"
    return rust, direct


def authored_chain(frozen, selected):
    def member(path):
        return frozen[Path(path).parts]

    manifest = json.loads(member("go2rust-manifest.json"))
    selection = json.loads(member("go2rust-test-selection.json"))
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [EXTERNAL]
    assert (selection["schema"], selection["mode"], selection["package"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE)
    # The canonical sidecar omits root_only when no Example is omitted.
    assert "root_only" not in selection
    line = next(i for i, raw in enumerate(DIAGNOSTIC_GO.splitlines(), 1)
                if raw.startswith(b"func " + DIAGNOSTIC_ROOT.encode("ascii") + b"("))
    assert selection["roots"] == [{"name": DIAGNOSTIC_ROOT, "kind": "unit", "line": line,
                                   "go": DIAGNOSTIC_TEST, "package": EXTERNAL, "selected": True}]
    rows = {row["go"]: row for row in manifest["files"]}
    assert len(manifest["files"]) == 3 and set(rows) == {p for p in selected if p.endswith(".go")}
    entry = Path("src/lib.rs")
    groups, leaves, aliases = set(), [], {}
    for path, row in rows.items():
        is_test = path == DIAGNOSTIC_TEST
        owner = EXTERNAL if is_test else PACKAGE
        physical = Path("src/ported", path.removesuffix(".go") + ".rs")
        role = "test" if is_test else "production"
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            owner, role, sha(selected[path]), physical.as_posix())
        pmod = "p_" + sha(owner.encode())[:16]
        fmod = "f_" + sha(path.encode())[:16]
        group = Path("src/groups", pmod, "mod.rs")
        groups.add(group)
        gate = '#[cfg(test)] ' if is_test else ""
        edge = "../../" + physical.relative_to("src").as_posix()
        assert member(entry).splitlines().count(f'{gate}#[path="groups/{pmod}/mod.rs"] pub mod {pmod};'.encode()) == 1
        assert member(group).splitlines().count(f'{gate}#[path="{edge}"] mod {fmod};'.encode()) == 1
        aliases[(group.parent / edge).as_posix()] = physical
        leaves.append(physical)
        body = member(physical)
        assert body.count(b"#[test]") == int(is_test)
        if is_test:
            name = f"{pmod}::{fmod}::g_{DIAGNOSTIC_ROOT}"
            assert body.count(f"fn g_{DIAGNOSTIC_ROOT}()".encode()) == 1
            # Full-format staging, not merely a String method appearing
            # somewhere in the crate. Both argument slots precede the buffer
            # allocation; the two saved values reach String in that order.
            first = body.index(b"let _g_format_arg_2 = ")
            second = body.index(b"let _g_format_arg_3 = ")
            render = body.index(b"let mut _g_error_line = Vec::<u8>::new();")
            calls = list(re.finditer(rb"::g_String\((_g_format_arg_[0-9]+)\)", body))
            assert [m[1] for m in calls] == [b"_g_format_arg_2", b"_g_format_arg_3"]
            assert first < second < render < calls[0].start() < calls[1].start()
            assert all(body.count(slot) == 1 for slot in (
                b"let _g_format_arg_2 = ", b"let _g_format_arg_3 = "))
            assert body.index(b"stderr().lock().write_all(&_g_error_line)") > calls[1].start()
    chain = [entry, *sorted(groups), *sorted(leaves), Path("src/go_string.rs")]
    assert all(member(path) for path in chain) and member("Cargo.toml") and member("Cargo.lock")
    return chain, name, aliases


def authored_native(source, work, evidence, go, direct, run):
    native = work / "authored.test"
    run(["go", "test", "-p", "1", "-mod=readonly", "-buildvcs=false", "-c", "-o", native, "./value"],
        source, go, proof=evidence / "go-build")
    assert native.is_file() and not native.is_symlink()
    _, listed, err = run([native, "-test.list", "."], work, direct, proof=evidence / "go-list")
    assert not err and listed == DIAGNOSTIC_ROOT.encode() + b"\n"
    rc, out, err = run([native, "-test.run", f"^{DIAGNOSTIC_ROOT}$",
                        "-test.v", "-test.count=1", "-test.parallel=1"],
                       work, direct, check=False, timeout=20, proof=evidence / "go-runtime")
    root = DIAGNOSTIC_ROOT.encode()
    assert rc == 1 and not err
    assert re.findall(rb"(?m)^=== RUN   (\S+)$", out) == [root]
    assert re.findall(rb"(?m)^--- FAIL: (\S+) \(", out) == [root]
    assert out.splitlines()[-1:] == [b"FAIL"]
    # Go's native test harness decorates the line with file/line and sends it
    # to stdout; Rust's diagnostic sink writes the undecorated bytes to stderr.
    line = next(i for i, raw in enumerate(DIAGNOSTIC_GO.splitlines(), 1) if b"t.Fatalf(" in raw)
    expected = f"{Path(DIAGNOSTIC_TEST).name}:{line}: ".encode()
    diagnostics = [row.lstrip(b" \t")[len(expected):] for row in out.split(b"\n")
                   if row.lstrip(b" \t").startswith(expected)]
    assert diagnostics == [DIAGNOSTIC_BYTES] and out.count(b"RG_MDS_FINITE") == 1
    native.unlink()
    return diagnostics[0]


def authored_rust(work, evidence, archive, frozen, chain, name, aliases, profile, rust, direct, native, shared):
    run, snapshot, copy = (shared[k] for k in ("run", "read_project", "archive_project"))
    crate, target = work / f"authored-crate-{profile}", work / f"target-{profile}"
    assert not os.path.lexists(target)
    copy(crate, frozen)

    def stable():
        assert snapshot(archive) == frozen and snapshot(crate) == frozen

    flags = ["--release"] if profile == "release" else []
    stable()
    try:
        _, build, _ = run(["cargo", "test", "--no-run", "--lib", "--locked", "--offline",
                           "--message-format=json", *flags], crate, rust | {"CARGO_TARGET_DIR": str(target)},
                          timeout=100, proof=evidence / f"rust-{profile}-build")
    finally:
        stable()
    exe, dep = shared["linked_test"](build, target, crate, profile, chain, aliases, frozen)
    shared["put"](evidence, f"rust-{profile}.rustc-dep-info", dep)
    _, listing, err = run([exe, "--list", "--format", "terse"], work, direct, proof=evidence / f"rust-{profile}-list")
    assert not err and listing == f"{name}: test\n".encode()
    try:
        rc, out, err = run([exe, "--exact", name, "--nocapture", "--test-threads", "1"],
                           work, direct, check=False, timeout=20, proof=evidence / f"rust-{profile}-runtime")
    finally:
        stable()
    assert rc == 101 and err == native + b"\n" and b"RG_MDS_FINITE" not in out
    assert re.findall(rb"(?m)^test (.+) \.\.\. FAILED$", out) == [name.encode()]
    assert b"test result: FAILED. 0 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out" in out
    shared["record"](evidence, f"rust-{profile}-receipt.json", {
        "authored_root": DIAGNOSTIC_ROOT, "binary_root": name, "expected_exit_status": rc,
        "diagnostic_sha256_without_lf": sha(native), "dep_info_sha256": sha(dep),
        "source_chain": {path.as_posix(): sha(frozen[path.parts]) for path in chain},
        "frozen_archive_matches_fresh_compiled_clone": True,
    })


def qualify_authored(compiler, repo, donor, evidence, env, shared, head, tree, compiler_digest):
    run, put, record, snapshot, copy = (
        shared[k] for k in ("run", "put", "record", "read_project", "archive_project"))
    record(evidence, "provenance.json", {
        "scope": "authored diagnostic control; not an original MDS test",
        "compiler_commit": head, "compiler_tree": tree, "compiler_sha256": compiler_digest,
        "upstream_commit": COMMIT, "upstream_tree": TREE, "upstream_value_tree": VALUE_TREE,
        "basis_pins": {path: PINS[path] for path in DIAGNOSTIC_BASIS},
        "helper_sha256": HELPERS,
        "authored_go": DIAGNOSTIC_TEST, "authored_go_sha256": sha(DIAGNOSTIC_GO),
        "authored_root": DIAGNOSTIC_ROOT, "expected_diagnostic_sha256_without_lf": sha(DIAGNOSTIC_BYTES),
    })
    inputs = source_inputs(donor, env, evidence, shared, authored=True)
    put(evidence, "authored.go.source", DIAGNOSTIC_GO)
    selected = {path: inputs[path] for path in DIAGNOSTIC_BASIS} | {DIAGNOSTIC_TEST: DIAGNOSTIC_GO}
    sysbin = checked_rust_bin(repo, evidence, env, run)
    with tempfile.TemporaryDirectory(prefix="rg-mds-authored-diagnostic-") as temp:
        work = Path(temp).resolve(strict=True)
        rust, direct = replay_environments(work, evidence, env, sysbin, run)
        source, generated = work / "authored-source", work / "live-generated"
        for path, data in selected.items():
            put(source, path, data)
        native = authored_native(source, work, evidence, env, direct, run)
        run([compiler, "translate", "--source", source, "--package", "./value", "--tests", "unit-examples",
             "--rust-layout", "legacy", "--postprocess", "none", "--out", generated],
            work, env, timeout=60, proof=evidence / "translate")
        archive = evidence / "generated"
        frozen = snapshot(generated)
        copy(archive, frozen)
        assert snapshot(archive) == frozen
        record(evidence, "generated.sha256.json", {"/".join(path): sha(data) for path, data in frozen.items()})
        chain, name, aliases = authored_chain(frozen, selected)
        assert {p: (source / p).read_bytes() for p in selected} == selected
        shutil.rmtree(source)
        shutil.rmtree(generated)
        assert not (source.exists() or generated.exists() or (work / "authored.test").exists())
        for profile in ("debug", "release"):
            authored_rust(work, evidence, archive, frozen, chain, name, aliases, profile, rust, direct, native, shared)
        with compiler.open("rb") as file:
            assert hashlib.file_digest(file, "sha256").hexdigest() == compiler_digest
    print("PASS: separate authored finite-record expected diagnostic, exact Go/Rust bytes")


def main():
    if sys.flags.optimize:
        raise SystemExit("TestMaybe qualification requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path, help="compiler built from the clean current checkout with -buildvcs=true")
    parser.add_argument("donor", type=Path, help="checkout at the pinned first Maybe revision")
    parser.add_argument("evidence", type=Path, help="new evidence directory outside both Git checkouts")
    parser.add_argument("--authored-diagnostic-control", action="store_true",
                        help="run only the separate authored expected-failure diagnostic")
    args = parser.parse_args()
    compiler = args.compiler.absolute()
    donor, evidence = args.donor.resolve(strict=True), args.evidence.resolve()
    repo = HERE.parents[1]
    assert not (evidence.is_relative_to(repo) or evidence.is_relative_to(donor))
    assert compiler.is_file() and not compiler.is_symlink() and os.access(compiler, os.X_OK)
    assert {name: sha((HERE / name).read_bytes()) for name in HELPERS} == HELPERS
    shared = runpy.run_path(str(HERE / "verify-mds-original-value.py"))
    run, git, put, record = (shared[k] for k in ("run", "git", "put", "record"))
    env = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "CGO_ENABLED": "0",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOMAXPROCS": "1",
        "GIT_OPTIONAL_LOCKS": "0", "GIT_NO_LAZY_FETCH": "1",
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "GOCACHEPROG", "GIT_DIR", "GIT_WORK_TREE",
                "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"):
        env.pop(key, None)
    head = git(repo, env, "rev-parse", "HEAD").decode().strip()
    tree = git(repo, env, "rev-parse", "HEAD^{tree}").decode().strip()
    assert not git(repo, env, "status", "--porcelain", "--untracked-files=normal")
    assert not os.environ.get("GITHUB_SHA") or head == os.environ["GITHUB_SHA"]
    evidence.mkdir(mode=0o700)
    _, version, err = run(["go", "version"], repo, env, proof=evidence / "go-version")
    assert version == b"go version go1.26.3 linux/amd64\n" and not err
    _, build, err = run(["go", "version", "-m", compiler], repo, env, proof=evidence / "compiler-build-info")
    assert not err and build.splitlines()[0].endswith(b": go1.26.3")
    for row in (b"\tpath\texample.invalid/go2rust", b"\tbuild\tvcs=git",
                f"\tbuild\tvcs.revision={head}".encode(), b"\tbuild\tvcs.modified=false"):
        assert build.splitlines().count(row) == 1
    with compiler.open("rb") as file:
        compiler_digest = hashlib.file_digest(file, "sha256").hexdigest()
    if args.authored_diagnostic_control:
        qualify_authored(compiler, repo, donor, evidence, env, shared, head, tree, compiler_digest)
        return
    record(evidence, "provenance.json", {
        "compiler_commit": head, "compiler_tree": tree, "compiler_sha256": compiler_digest,
        "upstream": "creachadair/mds", "upstream_commit": COMMIT, "upstream_tree": TREE,
        "upstream_value_tree": VALUE_TREE, "source_license": "original/LICENSE", "original_pins": PINS,
        "source_original_registered_roots": ROOTS, "selected_original_root": ROOT,
        "excluded_units": OMIT_UNITS, "excluded_examples": ["ExampleMaybe"], "helper_sha256": HELPERS,
        "scope": "one unchanged original root at the first Maybe revision, not whole MDS/value or modern MDS",
    })
    originals = source_inputs(donor, env, evidence, shared)
    sysbin = checked_rust_bin(repo, evidence, env, run)
    with tempfile.TemporaryDirectory(prefix="rg-mds-original-maybe-") as temp:
        work = Path(temp).resolve(strict=True)
        rust, direct = replay_environments(work, evidence, env, sysbin, run)

        source, generated = work / "upstream", work / "live-generated"
        for path, data in originals.items():
            put(source, path, data)
        native_err = native_test(source, work, evidence, env, direct, run)
        options = [arg for name in OMIT_UNITS for arg in ("--omit-unit-root", name)]
        run([compiler, "translate", "--source", source, "--package", "./value", "--tests", "unit-examples",
             "--omit-example-root", "ExampleMaybe", *options, "--rust-layout", "legacy",
             "--test-subtest-completion-trace", "--postprocess", "none", "--out", generated],
            work, env, timeout=60, proof=evidence / "translate")
        archive = evidence / "generated"
        snapshot, copy = shared["read_project"], shared["archive_project"]
        frozen = snapshot(generated)
        copy(archive, frozen)
        assert snapshot(archive) == frozen
        record(evidence, "generated.sha256.json", {"/".join(path): sha(data) for path, data in frozen.items()})
        chain, test_name, aliases = compiled_chain(frozen)
        assert {p: (source / p).read_bytes() for p in originals} == originals
        shutil.rmtree(source)
        shutil.rmtree(generated)
        assert not (source.exists() or generated.exists() or (work / "value.test").exists())
        for profile in ("debug", "release"):
            rust_test(work, evidence, archive, frozen, chain, test_name, aliases, profile, rust, direct, native_err, shared)
        with compiler.open("rb") as file:
            assert hashlib.file_digest(file, "sha256").hexdigest() == compiler_digest
    print("PASS: unchanged TestMaybe, native Go and Go-free Rust debug/release, four named child completions")


if __name__ == "__main__":
    main()
