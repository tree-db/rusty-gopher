#!/usr/bin/env python3
"""Qualify the whole native Zyedidia Queue suite and thirteen linked Rust original roots."""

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
LIST_TREE = "083775a1ed80dc5113234d60201d19e7383a9f3d"
QUEUE_TREE = "7c71656c7d5d1a75addef8b81022160ce91d323f"
MODULE = "github.com/zyedidia/generic"
PACKAGE, DEPENDENCY, SELECTOR = MODULE + "/queue", MODULE + "/list", "./queue"
PROD, TEST, LIST = "queue/queue.go", "queue/queue_test.go", "list/list.go"
PINS = {
    "queue/queue.go": ("a61d3d77fc334afc616f43e8ab072525eb9b09ed", 3126, "efd96c302e131f27e4261635ccb08551816ba93de6f6d56b46e452bab187dfd4"),
    "queue/queue_test.go": ("3f910abe4b7030a53928a5a3f3e9b4d04160bab9", 7397, "a4000d207fe9688c7e4ed72b8ad716542e18f9ddccd9e7bf29b9b77be4582d98"),
    "queue/README.md": ("6d53dd25e0cffbf7a6e7d10660afb11350f9110b", 5643, "1ae09cb20761091c7bfa9c782afa9c6a7233a8f25d3ea4f5c045097d5b771720"),
    "list/list.go": ("586ed2dbff9406e935c0fe073073630c247787f2", 2777, "8ac7acb0840c86d6d85158b170c3c3df5473a1a491d37270ca297b5715ae7aa4"),
    "list/list_test.go": ("0cdd55b6d2ae2397aea8876363ddfa8dbb30310b", 262, "0b6819459c13012eae19fa681e114598834a75c841ed425dcff2e49a16b0d515"),
    "list/README.md": ("fd3b54f562d0d7619e5597d59b9c516e53aaa1ab", 3352, "6362778332cd3d2a4f299210836de71c30c497ae9d4d92aba7979dca58ce1570"),
    "go.mod": ("90e6b35f9ca9435c0028c092d4d3df836807107e", 148, "08a5a6cbb1299c07ddce8ce9cb1ae50891f72417b8f92de8c1a5ed1c65cdb84b"),
    "go.sum": ("7a864c0b31e3418bcae414901c9933594aa27e82", 384, "dc74f2a574491d878697be8589178fa73ca62132797c0bff632b607259966560"),
    "LICENSE": ("356e2699305191964d1989bacd5dce66c0680398", 1074, "86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70"),
}
ORIGINAL_UNITS = frozenset("TestQueue" + x for x in (
    "Empty", "Peek", "TryPeek", "Enqueue", "Dequeue", "TryDequeue", "Each", "Clear", "DequeueAll", "PeekAll"))
EXAMPLES = frozenset(("Example", "ExampleQueue_Peek", "ExampleQueue_Dequeue",
                      "ExampleQueue_Empty_empty", "ExampleQueue_Empty_nonempty"))
NATIVE_CHILDREN = {
    "TestQueue" + parent + "/" + child
    for parent, first in (("Empty", "empty_queue"), ("Peek", "panics_on_empty_queue"),
                          ("TryPeek", "panics_on_empty_queue"), ("Enqueue", "empty_queue"),
                          ("Dequeue", "panics_on_empty_queue"), ("TryDequeue", "false_on_empty_queue"),
                          ("Clear", "empty_queue"), ("DequeueAll", "empty_queue"), ("PeekAll", "empty_queue"))
    for child in (first, "non-empty_queue")
}
UNIT = "TestQueueTryPeek"
EACH_UNIT = "TestQueueEach"
TABLE_UNITS = ("TestQueueEmpty", "TestQueueClear", "TestQueueDequeueAll", "TestQueuePeekAll")
LIVE_CHILDREN = {
    "TestQueueEnqueue": ("empty queue", "non-empty queue"),
    "TestQueueTryDequeue": ("false on empty queue", "non-empty queue"),
}
RUST_UNITS = {UNIT, EACH_UNIT, *TABLE_UNITS, *LIVE_CHILDREN}
RAW_TABLE_CHILDREN = ("empty queue", "non-empty queue")
RAW_UNIT_CHILDREN = ("panics on empty queue", "non-empty queue")
UNIT_TRACE = b"".join(b"GO2RUST_SUBTEST_PASS_V1\t" + case.encode("ascii").hex().encode("ascii") + b"\n"
                      for case in RAW_UNIT_CHILDREN)
TABLE_TRACE = b"".join(b"GO2RUST_SUBTEST_PASS_V1\t" + case.encode("ascii").hex().encode("ascii") + b"\n"
                       for case in RAW_TABLE_CHILDREN)
BODY_PROBE = "TestPinnedZyedidiaQueueRetainsListOwnerAndCountOrder"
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
OBSERVER_ROOT = "TestRustyGopherObserveOriginalQueueExample"
OBSERVER = b"""package queue

import (
	"os"
	"testing"
)

func TestRustyGopherObserveOriginalQueueExample(t *testing.T) {
	path := os.Getenv("GO2RUST_NATIVE_QUEUE_PRETRIM_PATH")
	if path == "" {
		t.Fatal("a fresh private capture path is required")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = f
	defer func() {
		os.Stdout = old
		if err := f.Close(); err != nil { t.Error(err) }
	}()
	switch os.Getenv("GO2RUST_NATIVE_QUEUE_EXAMPLE") {
	case "Example": Example()
	case "ExampleQueue_Peek": ExampleQueue_Peek()
	case "ExampleQueue_Dequeue": ExampleQueue_Dequeue()
	case "ExampleQueue_Empty_empty": ExampleQueue_Empty_empty()
	case "ExampleQueue_Empty_nonempty": ExampleQueue_Empty_nonempty()
	default: t.Fatal("expected one original runnable Queue Example")
	}
}
"""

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


def original_goldens(raw):
    by_name = {}
    starts = list(re.finditer(rb"(?m)^func (\w+)\(", raw))
    for i, match in enumerate(starts):
        name = match.group(1).decode()
        if not name.startswith("Example"):
            continue
        end = starts[i+1].start() if i+1 < len(starts) else len(raw)
        lines = raw[match.start():end].splitlines()
        markers = [i for i, line in enumerate(lines) if line.startswith(b"\t// Output:")]
        if name == "ExampleQueue_Enqueue":
            assert not markers
            continue
        [mark] = markers
        head = lines[mark].removeprefix(b"\t// Output:").lstrip(b" ")
        body = []
        for line in lines[mark+1:]:
            if not line.startswith(b"\t// "):
                break
            body.append(line.removeprefix(b"\t// "))
        records = ([head] if head else []) + body
        assert records and all(line for line in records)
        by_name[name] = b"\n".join(records) + b"\n"
    assert set(by_name) == EXAMPLES
    return by_name


def authenticated_inputs(run, donor, source, evidence):
    def git(label, *args):
        return run(label, ["git", "--no-replace-objects", *args], donor, timeout=15)

    assert git("donor-revision", "rev-parse", "HEAD", "HEAD^{tree}", "HEAD:list", "HEAD:queue").decode().splitlines() == [
        DONOR, TREE, LIST_TREE, QUEUE_TREE]
    for role in ("list", "queue"):
        files = [k for k in PINS if k.startswith(role+"/")]
        assert git("donor-tree-"+role, "ls-tree", "-r", "-z", "HEAD", "--", role) == b"".join(
            f"100644 blob {PINS[k][0]}\t{k}\0".encode() for k in sorted(files))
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
    assert set(users) == {PACKAGE, internal, DEPENDENCY, PACKAGE + ".test"}
    ordinary, retained, other = (users[k] for k in (PACKAGE, internal, DEPENDENCY))
    assert ordinary["Module"]["Dir"] == other["Module"]["Dir"] == str(source)
    assert ordinary["Module"]["Path"] == MODULE and ordinary["Module"]["GoVersion"] == "1.18" and ordinary["Module"]["Main"]
    assert ordinary["GoFiles"] == [Path(PROD).name] and ordinary["TestGoFiles"] == [Path(TEST).name]
    assert ordinary["Imports"] == [DEPENDENCY] and not ordinary.get("XTestGoFiles")
    assert retained["ForTest"] == PACKAGE and set(retained["GoFiles"]) == {Path(PROD).name, Path(TEST).name}
    assert other["GoFiles"] == [Path(LIST).name] and other["XTestGoFiles"] == ["list_test.go"] and not other.get("Imports")
    assert not any(ordinary.get(k) or other.get(k) for k in ("CgoFiles", "IgnoredGoFiles", "SFiles", "EmbedFiles"))
    return sorted(users)

def passed_go(raw, package, tests):
    ev = list(json_sequence(raw))
    assert ev and all(r["Package"] == package and r["Action"] not in {"skip", "fail"} for r in ev)
    assert sum(r["Action"] == "pass" and "Test" not in r for r in ev) == 1
    for action in ("run", "pass"):
        assert sorted(r["Test"] for r in ev if r["Action"] == action and r.get("Test")) == sorted(tests)


def exact_observed(path, expected):
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as fd:
        before = os.fstat(fd.fileno())
        assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and before.st_size == len(expected)
        raw = fd.read(len(expected)+1)
        after = os.fstat(fd.fileno())
    assert raw == expected and (before.st_ino, before.st_size, before.st_mtime_ns) == (
        after.st_ino, after.st_size, after.st_mtime_ns)
    return raw


def bind_rust(frozen, golden):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    assert manifest["not_selected"] == ["list/list_test.go"]
    assert (selection["schema"], selection["mode"], selection["package"]) == ("go2rust-test-selection/v1", "unit-examples", PACKAGE)
    assert len(selection["roots"]) == 15 and all(r["go"] == TEST and r["package"] == PACKAGE for r in selection["roots"])
    assert sorted(r["name"] for r in selection["roots"] if r["kind"] == "example" and r["selected"]) == sorted(EXAMPLES)
    assert sorted(r["name"] for r in selection["roots"] if r["kind"] == "unit" and r["selected"]) == sorted(RUST_UNITS)
    assert sorted(r["name"] for r in selection["roots"] if r["kind"] == "unit" and not r["selected"]) == sorted(ORIGINAL_UNITS - RUST_UNITS)
    assert not any(selection.get(field) for field in ("omitted_example_helpers", "omitted_unit_helpers"))

    assert len(manifest["files"]) == 3
    mapped = {r["go"]: r for r in manifest["files"]}
    assert set(mapped) == {PROD, TEST, LIST}
    chain = [Path("src/lib.rs")] + [Path("src", n + ".rs") for n in (
        "go_slice", "go_string", "go_ptr", "go_recursive_record", "go_typed_panic", "go_example", "go_subtest")]
    aliases, names, linked = {}, {}, {}
    for name in (LIST, PROD, TEST):
        is_test = name == TEST
        owner = DEPENDENCY if name == LIST else PACKAGE
        pkg = "p_" + sha(owner.encode())[:16]
        leaf = "f_" + sha(name.encode())[:16]
        rust = Path("src/ported", name.removesuffix(".go") + ".rs")
        group = Path("src/groups", pkg, "mod.rs")
        row = mapped[name]
        assert (row["package"], row["role"], row["rust"], row["sha256"]) == (
            owner, ("test" if is_test else "production"), rust.as_posix(), PINS[name][2])
        assert frozen[("src", "lib.rs")].splitlines().count(
            f'#[path="groups/{pkg}/mod.rs"] pub mod {pkg};'.encode()) == 1
        relative = "../../" + rust.relative_to("src").as_posix()
        gate = "#[cfg(test)] " if is_test else ""
        assert frozen[group.parts].splitlines().count(f'{gate}#[path="{relative}"] mod {leaf};'.encode()) == 1
        if group not in chain:
            chain.append(group)
        chain.append(rust)
        aliases[(group.parent / relative).as_posix()] = rust
        original = frozen[rust.parts]
        linked[name] = {"go_sha256": PINS[name][2], "rust_path": rust.as_posix(), "rust_sha256": sha(original)}
        tests = re.findall(rb"(?m)^#\[test\]\nfn (\w+)\(\)", original)
        if is_test:
            assert sorted(tests) == sorted(("g_" + t).encode() for t in EXAMPLES | RUST_UNITS)
            assert b"crate::go_example::run(" in original
            assert original.count(b"crate::go_subtest::run(") == 6 + 2 * len(LIVE_CHILDREN)
            assert original.count(b"::g_TryPeek(") == 2
            assert original.count(b".to_edge()") == 1 and original.count(b".update_edge(") == 1
            assert original.count(b".load_edge(") == 1
            assert b"fn g_ExampleQueue_Enqueue()" in original
            # Both typed helpers belong to the physical original test
            # leaf. Their local calls must never borrow a facade symbol
            # that could collide with a specialized production name.
            # Exact declaration plus all fifteen source-proven use sites.
            for factory, uses in ((b"g_emptyQueue", 7), (b"g_nonEmptyQueue", 8)):
                assert original.count(b"\nfn " + factory + b"()") == 1
                assert original.count(factory + b"()") == uses + 1
                assert b"pub(crate) fn " + factory + b"()" not in original
                assert factory not in frozen[group.parts]
            for unit in RUST_UNITS:
                names[unit] = pkg + "::" + leaf + "::g_" + unit
            # Existing example and new actual unit each call the same
            # original typed traversal. Its mutable capture remains live.
            assert original.count(b"::g_Each(") == 2
            assert b"let mut g_i" in original and b"|g_item: i64|" in original
            assert b"g_i.wrapping_add(" in original and b"Some(&mut _g_each_cb)" in original
            # All four real table roots construct their actual factory
            # results before entering the range. Both slice-valued tables
            # retain their actual non-nil empty and two-element literals,
            # original provider result, and the same private typed helper.
            for table in TABLE_UNITS:
                marker = ("#[test]\nfn g_" + table + "()").encode()
                assert original.count(marker) == 1
                body = original.split(marker, 1)[1].split(b"#[test]", 1)[0]
                markers = [b"let _g_cases = [", b"g_emptyQueue()", b"g_nonEmptyQueue()",
                           b" in _g_cases", b"crate::go_subtest::run("]
                if table == "TestQueueEmpty":
                    markers += [b"::g_Empty(_g_row_owner.clone())", b"g_got != _g_row_want"]
                elif table == "TestQueueClear":
                    markers += [b"::g_Clear(_g_row_owner.clone())", b"::g_Len(_g_row_owner.clone())",
                                b"::g_Empty(_g_row_owner.clone())", b"g_length != 0i64", b"g_empty != true"]
                elif table == "TestQueueDequeueAll":
                    markers += [b"::g_DequeueAll(_g_row_owner.clone())", b"::g_Len(_g_row_owner.clone())",
                                b"self::__rg_recursive_outer_slice_assert_g_assertSlices_int(_g_child, g_got.clone(), _g_row_want.clone())", b"g_lenAfter != 0i64"]
                else:
                    assert table == "TestQueuePeekAll"
                    markers += [b"::g_Len(_g_row_owner.clone())", b"::g_PeekAll(_g_row_owner.clone())",
                                b"::g_Len(_g_row_owner.clone())", b"self::__rg_recursive_outer_slice_assert_g_assertSlices_int(_g_child, g_got.clone(), _g_row_want.clone())",
                                b"g_lenBefore != g_lenAfter"]
                if table.endswith("All"):
                    assert body.index(b"g_emptyQueue()") < body.index(b"Slice::<i64>::literal(vec![])") < body.index(b"g_nonEmptyQueue()") < body.index(b"Slice::<i64>::literal(vec![1i64,2i64])") < body.index(b" in _g_cases")
                cursor = 0
                for token in markers + [b"_g_child.set(true)", b"_g_failed.set(true)"]:
                    cursor = body.index(token, cursor) + len(token)
                assert b"}); if !_g_ok { _g_failed.set(true); }\n}" in body
            # Both real direct-owner roots retain the exact two child
            # calls, same live node identities and tuple result ordering.
            for unit in LIVE_CHILDREN:
                marker = ("#[test]\nfn g_" + unit + "()").encode()
                assert original.count(marker) == 1
                body = original.split(marker, 1)[1].split(b"#[test]", 1)[0]
                assert body.count(b"crate::go_subtest::run(") == 2
                assert body.count(b"}); if !_g_ok { _g_failed.set(true); }") == 2
                assert body.count(b"g_emptyQueue()") == body.count(b"g_nonEmptyQueue()") == 1
                if unit == "TestQueueEnqueue":
                    markers = [b"g_emptyQueue()", b"::g_Enqueue(", b"::g_Len(",
                               b"g_Front.clone()", b".is_nil()", b"g_Value",
                               b"g_Back.clone()", b".is_nil()", b"g_Front.clone()", b" != ", b"g_Back.clone()",
                               b"g_nonEmptyQueue()", b"::g_Enqueue(", b"::g_Len(", b"g_Value", b"g_Back.clone()",
                               b".is_nil()", b"g_Value"]
                else:
                    markers = [b"g_emptyQueue()", b"::g_TryDequeue(", b"let mut g_value =", b"let mut g_got =",
                               b"let mut g_want =", b"g_got != g_want", b"g_nonEmptyQueue()", b"::g_TryDequeue(",
                               b"let mut g_gotValue =", b"let mut g_gotOk =", b"g_Front.clone()", b"g_Value",
                               b"::g_Len(", b"::g_Empty(", b"::g_TryDequeue(", b"g_gotValue =", b"g_gotOk =",
                               b"::g_Empty(", b"::g_Len("]
                cursor = 0
                for token in markers:
                    cursor = body.index(token, cursor) + len(token)
            assert original.count(b"\nfn __rg_recursive_outer_slice_assert_g_assertSlices_int(") == 1
            assert original.count(b"self::__rg_recursive_outer_slice_assert_g_assertSlices_int(_g_child, ") == 2
            assert b"__rg_recursive_outer_slice_assert_g_assertSlices_int" not in frozen[group.parts]
            ledger = json.loads(frozen[("go2rust-specializations.json",)])
            helper_specs = [r for r in ledger if r["package"] == PACKAGE and r["function"] == "assertSlices"]
            assert len(helper_specs) == 1
            assert helper_specs[0]["go_type_args"] == ["int"] and helper_specs[0]["test_only"] is True
            assert helper_specs[0]["rust_symbol"] == "__rg_recursive_outer_slice_assert_g_assertSlices_int"
            helper_body = original.split(b"\nfn __rg_recursive_outer_slice_assert_g_assertSlices_int(", 1)[1]
            markers = [b"_g_got.len() != _g_want.len()", b"append_print_ints(&mut _g_text, &_g_got)",
                       b"append_print_ints(&mut _g_text, &_g_want)", b"return;", b"_g_got.get(_g_index)",
                       b"_g_value != _g_want.get(_g_index)", b"append_print_ints(&mut _g_text, &_g_got)",
                       b"append_print_ints(&mut _g_text, &_g_want)", b"return;"]
            cursor = 0
            for token in markers:
                cursor = helper_body.index(token, cursor) + len(token)
            assert all(("::g_" + op + "(").encode() in original for op in ("Peek", "Dequeue", "Empty", "Each", "Enqueue"))
            for t in EXAMPLES:
                encoded = ("&[" + "".join(f"{v}," for v in golden[t].removesuffix(b"\n")) + "]").encode()
                assert encoded in original
                names[t] = pkg + "::" + leaf + "::g_" + t
        else:
            assert not tests
            if name == PROD:
                assert original.count(b"pub fn g_") == 14
                assert b"g_length: i64" in original and b"::go_ptr::Ptr<crate::p_" in original
                assert b"new" in original and b".wrapping_add(1)" in original and b".wrapping_sub(1)" in original
                assert b"crate::go_typed_panic::panic_builtin_str(" in original
            else:
                assert original.count(b"::Edge<g_Node_int>") == 2 and b"g_List_int" in original
    return chain, aliases, names, linked

def qualify(opt, sessions):
    out = opt.evidence.absolute()
    out.mkdir(mode=0o700)
    state = {"schema": "original-zyedidia-queue-v2", "phase": "provenance", "upstream": DONOR,
             "upstream_tree": TREE, "whole_package_native": sorted(ORIGINAL_UNITS | EXAMPLES),
             "selected_rust_original_examples": sorted(EXAMPLES), "selected_rust_original_units": sorted(RUST_UNITS),
             "rust_units_not_selected": sorted(ORIGINAL_UNITS - RUST_UNITS), "doc_only_no_output": ["ExampleQueue_Enqueue"]}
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
        with tempfile.TemporaryDirectory(prefix="rg-queue-original-") as work_dir:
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


            golden = original_goldens(sealed[TEST])
            for t, raw in golden.items():
                put(out, "golden/source/"+t+".stdout", raw)

            state["phase"] = "whole-original-native"
            graph = run("go-dependency-graph", ["go", "list", "-buildvcs=false", "-mod=readonly", "-deps", "-test", "-json", SELECTOR])
            state["original_graph"] = bind_native_graph(graph, source)
            events = run("go-whole-original", ["go", "test", "-mod=readonly", "-buildvcs=false",
                         "-json", "-count=1", SELECTOR], timeout=140)
            passed_go(events, PACKAGE, ORIGINAL_UNITS | EXAMPLES | NATIVE_CHILDREN)
            native_unit_children = [row["Test"] for line in events.splitlines()
                                    if (row := json.loads(line))["Action"] == "pass" and
                                    row.get("Test", "").startswith(UNIT + "/")]
            assert native_unit_children == [UNIT + "/" + name.replace(" ", "_") for name in RAW_UNIT_CHILDREN]
            native_table_children = {}
            for unit in TABLE_UNITS:
                children = [row["Test"] for line in events.splitlines()
                            if (row := json.loads(line))["Action"] == "pass" and
                            row.get("Test", "").startswith(unit + "/")]
                assert children == [unit + "/" + name.replace(" ", "_") for name in RAW_TABLE_CHILDREN]
                native_table_children[unit] = children
            native_live_children = {}
            for unit, labels in LIVE_CHILDREN.items():
                children = [row["Test"] for line in events.splitlines()
                            if (row := json.loads(line))["Action"] == "pass" and
                            row.get("Test", "").startswith(unit + "/")]
                assert children == [unit + "/" + name.replace(" ", "_") for name in labels]
                native_live_children[unit] = children
            state["native"] = {"roots_passed": sorted(ORIGINAL_UNITS | EXAMPLES), "children_passed": sorted(NATIVE_CHILDREN),
                               "stdout_examples": "ordinary Go test assertions use the original harness normalization"}
            unchanged()

            state["phase"] = "separate-native-pretrim-observation"
            observer_source, observer_bin = work/"observer-source", work/"observer-go"
            observer_source.mkdir(mode=0o700)
            wrapper = "queue/zz_rustygopher_native_pretrim_test.go"
            assert wrapper not in sealed
            observer = sealed | {wrapper: OBSERVER}
            for filename, raw in observer.items():
                put(observer_source, filename, raw)
            put(out, "author/native-pretrim-wrapper.go.source", OBSERVER)
            run("go-native-observer-build", ["go", "test", "-c", "-mod=readonly", "-buildvcs=false", "-o", observer_bin, SELECTOR],
                observer_source, timeout=140)
            listed = run("go-native-observer-list", [observer_bin, "-test.list", "."], clean, direct)
            assert sorted(listed.decode().splitlines()) == sorted(ORIGINAL_UNITS | EXAMPLES | {OBSERVER_ROOT})
            native_observed = {}
            binding = sha(observer_bin.read_bytes())
            for t in sorted(EXAMPLES):
                path = work/("native-pretrim-"+t)
                raw = run("go-native-observe-"+t, [observer_bin, "-test.v", "-test.count=1", "-test.parallel=1",
                          "-test.run=^" + OBSERVER_ROOT + "$"], clean,
                          direct | {"GO2RUST_NATIVE_QUEUE_PRETRIM_PATH": str(path), "GO2RUST_NATIVE_QUEUE_EXAMPLE": t})
                assert re.findall(rb"(?m)^=== RUN   (\S+)$", raw) == [OBSERVER_ROOT.encode()]
                assert re.findall(rb"(?m)^--- PASS: (\S+) \(", raw) == [OBSERVER_ROOT.encode()]
                assert raw.splitlines()[-1] == b"PASS" and b"SKIP:" not in raw
                actual = exact_observed(path, golden[t])
                assert sha(observer_bin.read_bytes()) == binding
                native_observed[t] = actual
                put(out, "golden/native/"+t+".actual-pretrim.stdout", actual)
                path.unlink()
            assert {str(p.relative_to(observer_source)): p.read_bytes() for p in observer_source.rglob("*") if p.is_file()} == observer
            state["separate_native_pretrim"] = {"wrapper_sha256": sha(OBSERVER), "binary_sha256": binding,
                                                "observed": {t: sha(raw) for t, raw in native_observed.items()}}
            observer_bin.unlink()
            shutil.rmtree(observer_source)
            unchanged()

            state["phase"] = "separate-complete-producer-probe"
            body = run("typed-original-producer-graph", ["go", "test", "-count=1", "-mod=readonly", "-buildvcs=false", "-json",
                       "-tags", "rg_original_recursive_scalar_queue", "-run", "^"+BODY_PROBE+"$", "./internal/compiler"], ROOT,
                       native | {"GO2RUST_PINNED_ZYEDIDIA_LIST_SOURCE": str(source/LIST),
                                 "GO2RUST_PINNED_ZYEDIDIA_QUEUE_SOURCE": str(source/PROD),
                                 "GO2RUST_PINNED_ZYEDIDIA_QUEUE_TEST_SOURCE": str(source/TEST)}, timeout=165)
            passed_go(body, "example.invalid/go2rust/internal/compiler", {BODY_PROBE})
            state["separate_typed_probe"] = BODY_PROBE

            state["phase"] = "translate-original-queue-and-list"
            generated = work / "generated"
            omit = [item for t in sorted(ORIGINAL_UNITS - RUST_UNITS) for item in ("--omit-unit-root", t)]
            run("translate", [comp, "translate", "--source", source, "--package", SELECTOR, "--tests", "unit-examples",
                              *omit, "--test-subtest-completion-trace", "--rust-layout", "legacy", "--postprocess", "none",
                              "--out", generated], timeout=120)
            unchanged()
            frozen = frozen_project(generated)
            assert 0 < sum(map(len, frozen.values())) < 1024*1024
            assert frozen[NOTICE_PATH] == sealed["LICENSE"]
            put(out, "donor-notices/LICENSE", frozen[NOTICE_PATH])
            state["frozen_crate_notices"] = {"/".join(NOTICE_PATH): NOTICE_SHA256}
            archive = out / "generated"
            archive_project(archive, frozen)
            assert frozen_project(archive) == frozen
            chain, aliases, named, mapped = bind_rust(frozen, golden)
            tests = sorted(named.values())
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
                state["phase"] = "five-original-examples-and-eight-original-units-" + profile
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
                binary = sha(exe.read_bytes())
                listing = run("list-" + profile, [exe, "--list", "--format", "terse"], clean, direct)
                assert sorted(listing.decode().splitlines()) == [t + ": test" for t in tests]
                raw = run("run-" + profile, [exe, "--test-threads", "1", "--nocapture"], clean, direct)
                assert sorted(s.decode() for s in re.findall(rb"(?m)^test (\S+) \.\.\. ok$", raw)) == tests
                assert b"13 passed; 0 failed; 0 ignored" in raw
                status, unit_stdout, unit_stderr = sessions.command(
                    "unit-completion-" + profile, [exe, "--exact", named[UNIT], "--test-threads", "1", "--nocapture"],
                    clean, direct | {"GO2RUST_TEST_SUBTEST_TRACE": "completion-v1"}, stream, timeout=20, limit=32768)
                assert status == 0 and unit_stderr == UNIT_TRACE
                assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$", unit_stdout) == [named[UNIT].encode()]
                assert b"1 passed; 0 failed; 0 ignored" in unit_stdout
                table_completion = {}
                for unit in TABLE_UNITS:
                    status, table_stdout, table_stderr = sessions.command(
                        "unit-completion-" + unit + "-" + profile,
                        [exe, "--exact", named[unit], "--test-threads", "1", "--nocapture"],
                        clean, direct | {"GO2RUST_TEST_SUBTEST_TRACE": "completion-v1"}, stream,
                        timeout=20, limit=32768)
                    assert status == 0 and table_stderr == TABLE_TRACE
                    assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$", table_stdout) == [named[unit].encode()]
                    assert b"1 passed; 0 failed; 0 ignored" in table_stdout
                    assert sha(exe.read_bytes()) == binary
                    table_completion[unit] = {"native_children": native_table_children[unit],
                        "raw_child_labels": list(RAW_TABLE_CHILDREN),
                        "completion_stderr_sha256": sha(table_stderr)}
                live_completion = {}
                for unit, labels in LIVE_CHILDREN.items():
                    trace = b"".join(b"GO2RUST_SUBTEST_PASS_V1\t" + label.encode("ascii").hex().encode("ascii") + b"\n"
                                     for label in labels)
                    status, child_stdout, child_stderr = sessions.command(
                        "unit-completion-" + unit + "-" + profile,
                        [exe, "--exact", named[unit], "--test-threads", "1", "--nocapture"],
                        clean, direct | {"GO2RUST_TEST_SUBTEST_TRACE": "completion-v1"}, stream,
                        timeout=20, limit=32768)
                    assert status == 0 and child_stderr == trace
                    assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$", child_stdout) == [named[unit].encode()]
                    assert b"1 passed; 0 failed; 0 ignored" in child_stdout
                    assert sha(exe.read_bytes()) == binary
                    live_completion[unit] = {"native_children": native_live_children[unit],
                        "raw_child_labels": list(labels), "completion_stderr_sha256": sha(child_stderr)}
                hashes = {}
                for t in sorted(EXAMPLES):
                    full = named[t]
                    path = work/(profile+"-pretrim-"+t)
                    observed = run("observe-"+profile+"-"+t, [exe, "--exact", full, "--test-threads", "1", "--nocapture"],
                                   clean, direct | {"GO2RUST_EXAMPLE_PRETRIM_PATH": str(path)})
                    assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$", observed) == [full.encode()]
                    assert b"1 passed; 0 failed; 0 ignored" in observed
                    actual = exact_observed(path, native_observed[t])
                    assert sha(exe.read_bytes()) == binary
                    put(out, "golden/"+profile+"/"+t+".actual-pretrim.stdout", actual)
                    hashes[t] = sha(actual)
                    path.unlink()
                assert frozen_project(crate) == frozen_project(archive) == frozen
                assert all(not os.path.lexists(p) for p in (source, generated, go_cache, modcache, observer_source, observer_bin))
                state["rust"][profile] = {"passed": tests, "binary_sha256": binary,
                    "dependency_sha256": sha(dep), "required_linked_files": [p.as_posix() for p in chain],
                    "observed_pretrim_stdout_sha256": hashes,
                    "unit_children_go_harness_names": native_unit_children,
                    "unit_children_rust_raw_names": list(RAW_UNIT_CHILDREN),
                    "unit_completion_stderr_sha256": sha(unit_stderr),
                    "pointer_table_completions": table_completion,
                    "direct_live_owner_completions": live_completion}
        state["phase"] = "five-original-queue-examples-and-eight-original-units-complete"
        print(json.dumps(state, sort_keys=True))
    finally:
        record(out, "status.json", state)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("original Queue qualification requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    for field in ("donor", "compiler", "evidence", "cleanup-marker"):
        parser.add_argument("--" + field, required=True, type=Path)
    parser.add_argument("--compiler-sha256", required=True)
    args = parser.parse_args()
    process = ROOT / PROCESS
    assert sha(process.read_bytes()) == HELPERS[PROCESS]
    runpy.run_path(str(process))["replay_with_custody"](args, qualify)
