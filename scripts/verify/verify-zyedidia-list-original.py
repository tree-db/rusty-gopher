#!/usr/bin/env python3
"""Replay all original Zyedidia List sources and its sole original Example."""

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
MODULE = "github.com/zyedidia/generic"
PACKAGE, TARGET = MODULE + "/list", "./list"
EXTERNAL = PACKAGE + "_test [" + PACKAGE + ".test]"
ORIGINAL = ("list/list.go", "list/list_test.go")
PACKAGE_LEAVES = ORIGINAL + ("list/README.md",)
PINS = {
    ORIGINAL[0]: ("586ed2dbff9406e935c0fe073073630c247787f2", 2777, "8ac7acb0840c86d6d85158b170c3c3df5473a1a491d37270ca297b5715ae7aa4"),
    ORIGINAL[1]: ("0cdd55b6d2ae2397aea8876363ddfa8dbb30310b", 262, "0b6819459c13012eae19fa681e114598834a75c841ed425dcff2e49a16b0d515"),
    PACKAGE_LEAVES[2]: ("fd3b54f562d0d7619e5597d59b9c516e53aaa1ab", 3352, "6362778332cd3d2a4f299210836de71c30c497ae9d4d92aba7979dca58ce1570"),
    "go.mod": ("90e6b35f9ca9435c0028c092d4d3df836807107e", 148, "08a5a6cbb1299c07ddce8ce9cb1ae50891f72417b8f92de8c1a5ed1c65cdb84b"),
    "go.sum": ("7a864c0b31e3418bcae414901c9933594aa27e82", 384, "dc74f2a574491d878697be8589178fa73ca62132797c0bff632b607259966560"),
    "LICENSE": ("356e2699305191964d1989bacd5dce66c0680398", 1074, "86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70"),
}
PROCESS = "scripts/verify/private-replay-sessions.py"
NOTICE_READER = "scripts/verify/read-carried-source-notices.py"
NOTICE_PATH = ("licenses","external","github.com","zyedidia","generic@fa8e3265198be8ef21f42badd2a087cb042f82f9","LICENSE")
NOTICE_SHA256 = "86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70"
HELPERS = {
    NOTICE_READER: "0cf781e365f150e21041df4d26b0a03fe5e69e60ebdc88434f0c99e6b911110c",
    PROCESS: "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6",
    "scripts/verify/verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "scripts/verify/verify-mds-original-value.py": "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "scripts/verify/verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "scripts/verify/verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
}


NATIVE_CAPTURE_TEST = "TestRustyGopherObserveOriginalListExample"
NATIVE_CAPTURE_PATH = "GO2RUST_NATIVE_LIST_PRETRIM_PATH"
NATIVE_CAPTURE_GO = b"""package list_test

import (
	"os"
	"testing"
)

// This authored test-only observer calls the original Example from
// list_test.go directly, without the Example harness trimming its output.
func TestRustyGopherObserveOriginalListExample(t *testing.T) {
	path := os.Getenv("GO2RUST_NATIVE_LIST_PRETRIM_PATH")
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
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	Example()
}
"""


AUTHOR_GO = b"package main\n\nimport (\n    \"fmt\"\n    \"github.com/zyedidia/generic/list\"\n)\n\nfunc main() {\n    l := list.New[int]()\n    l.PushBack(10)\n    l.PushBack(20)\n    l.PushBack(30)\n    a, b, c := l.Front, l.Front.Next, l.Back\n    var seen []int\n    a.EachNode(func(node *list.Node[int]) {\n        seen = append(seen, node.Value)\n        if node == a { node.Next = c }\n    })\n    fmt.Println(seen[0], seen[1], len(seen))\n    a.Next = b\n    l.Remove(b)\n    fmt.Println(b.Prev == a, b.Next == c, a.Next == c, c.Prev == a)\n    l.InsertAfter(a, b)\n    fmt.Println(a.Next == b, c.Prev == b, b.Next.Value)\n    l.PushFront(5)\n    var reverse []int\n    c.EachReverse(func(x int) { reverse = append(reverse, x) })\n    fmt.Println(reverse[0], reverse[len(reverse)-1], len(reverse))\n}\n"
AUTHOR_RUST = b"#![allow(dead_code, unused_mut, non_snake_case, non_camel_case_types)]\n#[path = \"../PROFILE-crate/src/go_ptr.rs\"] mod go_ptr;\n#[path = \"../PROFILE-crate/src/go_recursive_record.rs\"] mod go_recursive_record;\n#[path = \"../PROFILE-crate/src/ported/list/list.rs\"] mod actual;\nuse actual::{g_List_int as List, g_Node_int as Node};\nuse go_recursive_record::RecursivePtr as Ptr;\n\nfn main() {\n    let l = actual::g_New_int();\n    List::g_PushBack(l.clone(), 10);\n    List::g_PushBack(l.clone(), 20);\n    List::g_PushBack(l.clone(), 30);\n    let a = l.with(|v| v.g_Front.clone());\n    let b = a.load_edge(|v| &v.g_Next);\n    let c = l.with(|v| v.g_Back.clone());\n    let mut seen = Vec::new();\n    Node::g_EachNode(a.clone(), Some(&mut |n: Ptr<Node>| {\n        seen.push(n.with(|v| v.g_Value));\n        if n == a { n.update_edge(|v| &mut v.g_Next, c.clone()); }\n    }));\n    println!(\"{} {} {}\", seen[0], seen[1], seen.len());\n    a.update_edge(|v| &mut v.g_Next, b.clone());\n    List::g_Remove(l.clone(), b.clone());\n    println!(\"{} {} {} {}\", b.load_edge(|v| &v.g_Prev) == a,\n        b.load_edge(|v| &v.g_Next) == c, a.load_edge(|v| &v.g_Next) == c,\n        c.load_edge(|v| &v.g_Prev) == a);\n    List::g_InsertAfter(l.clone(), a.clone(), b.clone());\n    println!(\"{} {} {}\", a.load_edge(|v| &v.g_Next) == b, c.load_edge(|v| &v.g_Prev) == b,\n        b.load_edge(|v| &v.g_Next).with(|v| v.g_Value));\n    List::g_PushFront(l.clone(), 5);\n    let mut reverse = Vec::new();\n    Node::g_EachReverse(c, Some(&mut |v: i64| reverse.push(v)));\n    println!(\"{} {} {}\", reverse[0], reverse[reverse.len()-1], reverse.len());\n}\n"
AUTHOR_EXPECTED = b"10 30 2\ntrue true true true\ntrue true 30\n30 5 4\n"


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def put(root, rel, raw):
    path = root / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("xb") as fd:
        assert fd.write(raw) == len(raw)


def record(root, filename, value):
    put(root, filename, (json.dumps(value, sort_keys=True, indent=2) + "\n").encode())


def authentic(run, donor, source, evidence):
    def git(label, *args):
        return run(label, ["git", "--no-replace-objects", *args], donor, timeout=15)

    assert git("donor-revision", "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines() == [DONOR, TREE]
    package_tree = git("donor-package-tree", "ls-tree", "-z", "-r", "HEAD", "list")
    expected = {f"100644 blob {PINS[name][0]}\t{name}".encode() for name in PACKAGE_LEAVES}
    observed = package_tree.split(b"\0")
    assert observed[-1] == b"" and len(observed) == len(PACKAGE_LEAVES) + 1 and set(observed[:-1]) == expected
    sealed = {}
    for n, (path, (blob, size, expected_sha)) in enumerate(PINS.items()):
        raw = git(f"donor-file-{n}", "cat-file", "blob", f"HEAD:{path}")
        assert len(raw) == size and sha(raw) == expected_sha
        assert hashlib.sha1(f"blob {size}\0".encode() + raw).hexdigest() == blob
        original = donor / path
        assert original.is_file() and original.resolve(strict=True) == original and original.read_bytes() == raw
        put(source, path, raw)
        put(evidence, "upstream/" + path, raw)
        sealed[path] = raw
    lines = sealed[ORIGINAL[1]].split(b"\n")
    [start] = [i for i, l in enumerate(lines) if l == b"\t// Output:"]
    assert lines[8] == b"func Example() {" and lines[start+5:] == [b"}", b""]
    expected = b"".join(l.removeprefix(b"\t// ") + b"\n" for l in lines[start+1:start+5])
    assert expected == b"0\n1\n2\n3\n"
    put(evidence, "golden/Example.stdout", expected)
    return sealed, expected


def json_sequence(raw):
    dec = json.JSONDecoder()
    text = raw.decode("utf-8").lstrip()
    while text:
        row, end = dec.raw_decode(text)
        yield row
        text = text[end:].lstrip()


def bind_test_project(frozen, golden):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [EXTERNAL]
    assert (selection["schema"], selection["mode"], selection["package"]) == (
        "go2rust-test-selection/v1", "examples", PACKAGE)
    [unit] = selection["roots"]
    assert (unit["name"], unit["line"], unit["kind"], unit["go"], unit["package"], unit["selected"]) == (
        "Example", 9, "example", ORIGINAL[1], EXTERNAL, True)
    assert not selection.get("root_only") and not selection.get("omitted_example_helpers") and not selection.get("omitted_unit_helpers")
    assert len(manifest["files"]) == 2
    rows = {r["go"]: r for r in manifest["files"]}
    assert set(rows) == set(ORIGINAL)
    required = {Path("src", n + ".rs") for n in ("lib", "go_string", "go_example", "go_ptr", "go_recursive_record")}
    aliases, mapped = {}, {}
    for i, source in enumerate(ORIGINAL):
        row = rows[source]
        module = (PACKAGE, EXTERNAL)[i]
        group = "p_" + sha(module.encode())[:16]
        leaf = "f_" + sha(source.encode())[:16]
        physical = Path("src/ported", source.removesuffix(".go") + ".rs")
        facade = Path("src/groups", group, "mod.rs")
        assert (row["package"], row["role"], row["rust"], row["sha256"]) == (
            module, ("production", "test")[i], physical.as_posix(), PINS[source][2])
        root_gate = "#[cfg(test)] " if i else ""
        assert frozen[("src", "lib.rs")].splitlines().count(
            f'{root_gate}#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1
        relative = "../../" + physical.relative_to("src").as_posix()
        assert frozen[facade.parts].splitlines().count(
            f'{root_gate}#[path="{relative}"] mod {leaf};'.encode()) == 1
        required.update((physical, facade))
        aliases[(facade.parent / relative).as_posix()] = physical
        mapped[source] = physical
        code = frozen[physical.parts]
        if i:
            assert re.findall(rb"(?m)^#\[test\]\nfn (\w+)\(\)", code) == [b"g_Example"]
            want = ("&[" + "".join(f"{v}," for v in golden.removesuffix(b"\n")) + "]").encode()
            assert want in code and b"crate::go_example::run(" in code
            assert f"crate::p_{sha(PACKAGE.encode())[:16]}::g_List_int::g_PushBack(".encode() in code
            assert f"crate::p_{sha(PACKAGE.encode())[:16]}::g_Node_int::g_Each(".encode() in code
            symbol = f"{group}::{leaf}::g_Example"
        else:
            assert code.count(b"::Edge<g_Node_int>") == 2 and code.count(b"pub struct g_List_int") == 1
            assert len(re.findall(rb"(?m)^pub fn g_", code)) == 12
    return [Path("src/lib.rs")] + sorted(required - {Path("src/lib.rs")}), aliases, symbol, mapped


def exact_pretrim_bytes(path, expected):
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as fd:
        st = os.fstat(fd.fileno())
        assert stat.S_ISREG(st.st_mode) and st.st_nlink == 1 and st.st_size == len(expected)
        actual = fd.read(len(expected) + 1)
        after = os.fstat(fd.fileno())
    assert actual == expected and (st.st_ino, st.st_size, st.st_mtime_ns) == (after.st_ino, after.st_size, after.st_mtime_ns)
    return actual


def qualify(opt, sessions):
    out = opt.evidence.absolute()
    out.mkdir(mode=0o700)
    state = {"phase": "provenance", "upstream": DONOR, "upstream_tree": TREE,
             "scope": "entire original List package and sole original external Example"}
    try:
        for path, expected in HELPERS.items():
            assert sha((ROOT / path).read_bytes()) == expected, path
        helper = runpy.run_path(str(ROOT / "scripts/verify/verify-mds-original-value.py"))
        read_project, archive_project, linked_test = (helper[n] for n in ("read_project", "archive_project", "linked_test"))
        notice_reader = ROOT / NOTICE_READER
        assert notice_reader.resolve(strict=True) == notice_reader and notice_reader.is_file()
        read_carried_notices = runpy.run_path(str(notice_reader))["read_carried_notices"]

        def frozen_project(crate):
            files = read_project(crate)
            notices = read_carried_notices(crate, {NOTICE_PATH: NOTICE_SHA256})
            assert not files.keys() & notices.keys()
            return files | notices
        comp, donor, rust_bin = (p.resolve(strict=True) for p in (opt.compiler, opt.donor, opt.rust_bin))
        assert comp == opt.compiler.absolute() and sha(comp.read_bytes()) == opt.compiler_sha256
        with tempfile.TemporaryDirectory(prefix="rg-list-original-") as tmp:
            work = Path(tmp).resolve()
            source, clean, tools, go_cache, modcache = (work / x for x in (
                "source", "clean", "tools", "go-cache", "module-cache"))
            stream = out / "commands"
            for p in (source, clean, tools, go_cache, modcache, stream, work / "home", work / "tmp"):
                p.mkdir(mode=0o700)
            host = dict(HOME=str(work/"home"), TMPDIR=str(work/"tmp"), TZ="UTC", LC_ALL="C")
            go = host | dict(PATH=os.environ["PATH"], GOENV="off", GOFLAGS="", GOEXPERIMENT="", GOWORK="off",
                             GOTOOLCHAIN="local", GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off", GOVCS="*:off",
                             CGO_ENABLED="0", GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOMAXPROCS="2",
                             GOCACHE=str(go_cache), GOMODCACHE=str(modcache))
            direct = host | {"PATH": ""}
            def run(name, argv, cwd=source, env=go, timeout=90, quiet=True):
                status, raw, err = sessions.command(name, argv, cwd, env, stream,
                                                     timeout=timeout, limit=512*1024)
                assert status == 0 and (not quiet or not err), (name, status)
                return raw

            assert run("go-version", ["go", "version"]) == b"go version go1.26.3 linux/amd64\n"
            commit, tree = run("actual-source", ["git", "--no-replace-objects", "rev-parse", "HEAD", "HEAD^{tree}"], ROOT).decode().splitlines()
            if os.environ.get("GITHUB_ACTIONS") == "true":
                assert commit == os.environ["GITHUB_SHA"]
            state.update(compiler_commit=commit, compiler_tree=tree, compiler_sha256=opt.compiler_sha256)
            sealed, golden = authentic(run, donor, source, out)

            def unchanged():
                assert {str(x.relative_to(source)): x.read_bytes() for x in source.rglob("*") if x.is_file()} == sealed
                assert sha(comp.read_bytes()) == opt.compiler_sha256
            state["phase"] = "native-whole-package"
            effective = json.loads(run("go-package", ["go", "list", "-mod=readonly", "-json", TARGET]))
            assert effective["Module"]["Dir"] == str(source) and effective["Module"]["GoVersion"] == "1.18"
            assert effective["Module"]["Path"] == MODULE and effective["ImportPath"] == PACKAGE
            assert effective["GoFiles"] == ["list.go"] and effective["XTestGoFiles"] == ["list_test.go"]
            assert not any(effective.get(k) for k in ("TestGoFiles", "CgoFiles", "IgnoredGoFiles", "SFiles", "EmbedFiles", "Imports"))
            assert set(effective["XTestImports"]) == {"fmt", PACKAGE}
            deps = list(json_sequence(run("go-deps", ["go", "list", "-mod=readonly", "-test", "-deps",
                "-json=ImportPath,Dir,Standard,Goroot,ForTest,GoFiles,Imports,Module,Incomplete", TARGET])))
            assert deps and not any(d.get("Incomplete") for d in deps)
            user = {d["ImportPath"]: d for d in deps if not d.get("Standard") and not d.get("Goroot")}
            assert set(user) == {PACKAGE, EXTERNAL, PACKAGE + ".test"}
            assert user[EXTERNAL]["GoFiles"] == ["list_test.go"] and user[EXTERNAL]["ForTest"] == PACKAGE
            state["active_graph"] = sorted(user)
            native = work / "go-list-native"
            run("go-original-build", ["go", "test", "-c", "-mod=readonly", "-buildvcs=false", "-o", native, TARGET], timeout=150)
            assert run("go-original-list", [native, "-test.list", "."], clean, direct) == b"Example\n"
            raw = run("go-original-root", [native, "-test.v", "-test.count=1"], clean, direct)
            assert re.findall(rb"(?m)^=== RUN   (\S+)$", raw) == [b"Example"]
            assert re.findall(rb"(?m)^--- PASS: (\S+) \(", raw) == [b"Example"]
            assert raw.splitlines()[-1] == b"PASS" and b"SKIP:" not in raw
            state["native"] = {"passed": ["Example"], "binary_sha256": sha(native.read_bytes()),
                               "assertion": "normal stock Go Example trimmed-output assertion; raw golden is pinned source, not stdout from the test driver"}
            native.unlink()
            unchanged()

            state["phase"] = "separate-native-pretrim-observation"
            native_observer = work / "native-observer-source"
            native_observer.mkdir(mode=0o700)
            witness_path = "list/zz_rustygopher_native_pretrim_test.go"
            assert witness_path not in sealed
            observer_files = sealed | {witness_path: NATIVE_CAPTURE_GO}
            for path, contents in observer_files.items():
                put(native_observer, path, contents)
            put(out, "author/native-pretrim-wrapper.go.source", NATIVE_CAPTURE_GO)

            def observer_unchanged():
                assert {str(x.relative_to(native_observer)): x.read_bytes() for x in native_observer.rglob("*")
                        if x.is_file()} == observer_files

            observer_unchanged()
            rawbin, rawpath = work / "go-list-native-observer", work / "native-example-pretrim"
            run("go-native-pretrim-build", ["go", "test", "-c", "-mod=readonly", "-buildvcs=false",
                                          "-o", rawbin, TARGET], native_observer, timeout=150)
            assert sorted(run("go-native-pretrim-list", [rawbin, "-test.list", "."], clean, direct).splitlines()) == sorted(
                [b"Example", NATIVE_CAPTURE_TEST.encode()])
            binary_digest = sha(rawbin.read_bytes())
            probe = run("go-native-pretrim-observe", [rawbin, "-test.v", "-test.count=1", "-test.parallel=1",
                        "-test.run=^" + NATIVE_CAPTURE_TEST + "$"], clean, direct | {NATIVE_CAPTURE_PATH: str(rawpath)})
            assert re.findall(rb"(?m)^=== RUN   (\S+)$", probe) == [NATIVE_CAPTURE_TEST.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\S+) \(", probe) == [NATIVE_CAPTURE_TEST.encode()]
            assert probe.splitlines()[-1] == b"PASS" and b"SKIP:" not in probe
            native_pretrim = exact_pretrim_bytes(rawpath, golden)
            assert sha(rawbin.read_bytes()) == binary_digest
            observer_unchanged()
            put(out, "golden/native.actual-pretrim.stdout", native_pretrim)
            state["native_pretrim_observation"] = {
                "scope": "separate authored wrapper calls the unchanged native Example without trimming; not a new upstream result",
                "observer": NATIVE_CAPTURE_TEST, "source_sha256": sha(NATIVE_CAPTURE_GO), "binary_sha256": binary_digest,
                "bytes": len(native_pretrim), "sha256": sha(native_pretrim),
            }
            rawbin.unlink()
            rawpath.unlink()
            shutil.rmtree(native_observer)
            unchanged()

            state["phase"] = "typed-complete-producer-and-separate-alias-control"
            typed = run("typed-body-checks", ["go", "test", "-count=1", "-tags", "rg_original_recursive_scalar_list",
                         "-run", "^(TestConcreteRecursiveScalarBodyAliasesAndCallbackOrder|TestPinnedZyedidiaListCompleteRecursiveProductionBodies)$",
                         "-json", "./internal/compiler"], ROOT,
                        go | {"GO2RUST_PINNED_ZYEDIDIA_LIST_SOURCE": str(source / ORIGINAL[0])}, timeout=140)
            tested = [json.loads(row) for row in typed.splitlines()]
            assert {row.get("Test") for row in tested if row.get("Test") and row["Action"] == "pass"} >= {
                "TestConcreteRecursiveScalarBodyAliasesAndCallbackOrder",
                "TestPinnedZyedidiaListCompleteRecursiveProductionBodies"}
            assert not any(row["Action"] in {"fail", "skip"} and row.get("Test") for row in tested)
            native_witness = work / "author-go"
            native_witness.mkdir(mode=0o700)
            for path, raw in sealed.items():
                put(native_witness, path, raw)
            put(native_witness, "cmd/shared-control/main.go", AUTHOR_GO)
            put(out, "author/aliased-node-observer.go.source", AUTHOR_GO)
            put(out, "author/aliased-node-observer.rs.source", AUTHOR_RUST)
            wbin = work / "go-shared-control"
            run("author-go-build", ["go", "build", "-mod=readonly", "-buildvcs=false", "-o", wbin,
                                   "./cmd/shared-control"], native_witness, timeout=90)
            expected_witness = run("author-go-run", [wbin], clean, direct)
            assert expected_witness == AUTHOR_EXPECTED
            state["author"] = {"scope": "separate authored alias/order witness, not an original upstream test",
                               "native_stdout_sha256": sha(expected_witness), "native_binary_sha256": sha(wbin.read_bytes())}
            wbin.unlink()
            shutil.rmtree(native_witness)
            unchanged()

            state["phase"] = "translate-unchanged-list"
            generated = work / "generated"
            run("translate", [comp, "translate", "--source", source, "--package", TARGET,
                              "--tests", "examples", "--rust-layout", "legacy", "--postprocess", "none", "--out", generated],
                timeout=120)
            unchanged()
            frozen = frozen_project(generated)
            assert 0 < sum(map(len, frozen.values())) < 1024*1024
            assert frozen[NOTICE_PATH] == sealed["LICENSE"]
            put(out,"donor-notices/LICENSE",frozen[NOTICE_PATH])
            state["frozen_crate_notices"] = {"/".join(NOTICE_PATH): NOTICE_SHA256}
            archive = out / "generated"
            archive_project(archive, frozen)
            assert frozen_project(archive) == frozen
            required, aliases, root, mapped = bind_test_project(frozen, golden)
            state["mapped"] = {k: {"leaf": v.as_posix(), "sha256": sha(frozen[v.parts])} for k, v in mapped.items()}
            for p in (source, generated, go_cache, modcache):
                shutil.rmtree(p)
            for name in ("rustc", "rustdoc", "cargo"):
                (tools / name).symlink_to((rust_bin / name).resolve(strict=True))
            for name in ("cc", "gcc", "as", "ar", "ld"):
                location = shutil.which(name, path=go["PATH"])
                assert location is not None
                (tools / name).symlink_to(Path(location).resolve(strict=True))
            assert shutil.which("go", path=str(tools)) is None
            rust = host | dict(PATH=str(tools), CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1",
                               RUSTC=str(tools/"rustc"), RUSTDOC=str(tools/"rustdoc"))
            for tool in ("rustc", "cargo"):
                assert run(tool + "-version", [tools/tool, "--version"], clean, rust).split()[1] == b"1.93.1"
            state["rust"] = {}
            for profile in ("debug", "release"):
                state["phase"] = "original-" + profile
                crate, target, home = (work / (profile + "-"+ x) for x in ("crate", "target", "cargo-home"))
                home.mkdir(mode=0o700)
                mode = rust | {"CARGO_TARGET_DIR": str(target), "CARGO_HOME": str(home)}
                archive_project(crate, frozen)
                flags = ["--release"] if profile == "release" else []
                assert frozen_project(crate) == frozen
                build = run("compile-"+profile, [tools/"cargo", "test", "--lib", "--no-run", "--offline", "--locked",
                            "--message-format=json", *flags], crate, mode, timeout=135, quiet=False)
                binary, dep = linked_test(build, target, crate, profile, required, aliases, frozen)
                put(out, profile + ".rustc-dep-info", dep)
                assert run("list-"+profile, [binary, "--list", "--format", "terse"], clean, direct) == (root + ": test\n").encode()
                raw = run("run-"+profile, [binary, "--exact", root, "--test-threads", "1", "--nocapture"], clean, direct)
                assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$", raw) == [root.encode()] and b"1 passed; 0 failed; 0 ignored" in raw
                assert frozen_project(crate) == frozen_project(archive) == frozen and not source.exists()
                binary_sha = sha(binary.read_bytes())
                capture_path = work / (profile + "-original-example-pretrim")
                assert not capture_path.exists() and not capture_path.is_symlink()
                observed = run("observe-pretrim-"+profile, [binary, "--exact", root, "--test-threads", "1", "--nocapture"],
                    clean, direct | {"GO2RUST_EXAMPLE_PRETRIM_PATH": str(capture_path)})
                assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$", observed) == [root.encode()]
                assert b"1 passed; 0 failed; 0 ignored" in observed
                actual = exact_pretrim_bytes(capture_path, golden)
                assert actual == native_pretrim and sha(binary.read_bytes()) == binary_sha
                put(out, "golden/" + profile + ".actual-pretrim.stdout", actual)
                capture_path.unlink()
                assert frozen_project(crate) == frozen_project(archive) == frozen and not source.exists()
                state["rust"][profile] = {"passed": [root], "linked_source_sha256": {p.as_posix(): sha(frozen[p.parts]) for p in required},
                    "dependency_sha256": sha(dep), "binary_sha256": binary_sha,
                    "assertion": "normal trimmed Example from same original binary",
                    "separate_pretrim_capture": {"bytes": len(actual), "sha256": sha(actual)}}
                state["phase"] = "separate-authored-alias-" + profile
                author_dir = work / (profile + "-witness")
                author_dir.mkdir(mode=0o700)
                witness_source = AUTHOR_RUST.replace(b"PROFILE", profile.encode())
                put(author_dir, "control.rs", witness_source)
                put(out, "author/linked-" + profile + ".rs.source", witness_source)
                awbin, awdep = author_dir / "control", author_dir / "control.d"
                aflags = ["-C", "opt-level=3"] if profile == "release" else []
                run("author-compile-"+profile, [tools/"rustc", "--edition=2021", "--cfg", "test",
                    f"--emit=link={awbin},dep-info={awdep}", "control.rs", *aflags], author_dir, rust, timeout=90)
                rule = str(awbin) + ": "
                depinfo = awdep.read_bytes()
                [words] = [line.removeprefix(rule) for line in depinfo.decode().splitlines() if line.startswith(rule)]
                exact = {"control.rs", "../" + profile + "-crate/src/go_ptr.rs",
                         "../" + profile + "-crate/src/go_recursive_record.rs",
                         "../" + profile + "-crate/src/ported/list/list.rs"}
                assert len(words.split()) == 4 and set(words.split()) == exact
                assert frozen_project(crate) == frozen_project(archive) == frozen and not source.exists()
                put(out, "author/" + profile + ".rustc-dep-info", depinfo)
                author_out = run("author-run-"+profile, [awbin], clean, direct)
                assert author_out == expected_witness
                assert frozen_project(crate) == frozen_project(archive) == frozen and not source.exists()
                state["author"][profile] = {"stdout_sha256": sha(author_out), "binary_sha256": sha(awbin.read_bytes()),
                                            "dependency_sha256": sha(depinfo), "physical_rust_leaves": 4}
        state["phase"] = "whole-original-list-pass"
        print(json.dumps(state, sort_keys=True))
    finally:
        record(out, "status.json", state)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("original List qualification requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    for item in ("donor", "compiler", "evidence", "rust-bin", "cleanup-marker"):
        parser.add_argument("--" + item, type=Path, required=True)
    parser.add_argument("--compiler-sha256", required=True)
    opt = parser.parse_args()
    process = ROOT / PROCESS
    assert sha(process.read_bytes()) == HELPERS[PROCESS]
    runpy.run_path(str(process))["replay_with_custody"](opt, qualify)
