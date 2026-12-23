#!/usr/bin/env python3
"""Replay the complete unchanged golang/geo/r2 package with real r1 production."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile

ROOT = Path(__file__).resolve().parents[2]
COMMIT = "0366387b52673236c5f01d98bbab99f81bebb2be"
TREE = "bb8dd0156a3bbf278ef0d0446b4f0ee62ea294b7"
R1_TREE = "5ae6cedd1a97bee5bbe83442a5d86481ed4a0a1d"
R2_TREE = "1c6f869423fdc2c7d4cfe545b8ad5d3b69fde630"
MODULE = "github.com/golang/geo"
DEPENDENCY, PACKAGE, TARGET = MODULE + "/r1", MODULE + "/r2", "./r2"
R1 = ("r1/doc.go", "r1/interval.go")
R2 = ("r2/doc.go", "r2/rect.go")
TEST = "r2/rect_test.go"
R1_TEST = "r1/interval_test.go"
ROOTS = {
    "TestOrtho": 47,
    "TestDot": 65,
    "TestCross": 83,
    "TestNorm": 103,
    "TestNormalize": 127,
    "TestEmptyRect": 153,
    "TestFromVariousTypes": 162,
    "TestCenter": 196,
    "TestVertices": 211,
    "TestContainsPoint": 219,
    "TestInteriorContainsPoint": 239,
    "TestIntervalOps": 263,
    "TestAddPoint": 380,
    "TestClampPoint": 394,
    "TestExpandedEmpty": 418,
    "TestExpandedEqual": 447,
}
PINS = {
    "r1/doc.go": ("c6b65c0e03e9ceff178f2d55e1ab11b4fffa81d8", 746,
                         "34fc272532782b9bc55f7891ea2e71c83437f1f5a322aa51cffa70cfe98a2a5d"),
    "r1/interval.go": ("6dde1036da59509f2cbdf047f2bcd6fa2340ef19", 5743,
                         "23eb8c88afd91c5a70482b501ae1b9ff2dc59f279c4e6fd8ea4f56a8c0fd0d22"),
    "r1/interval_test.go": ("224a4044868058cb4605d289e934d25bffe5f317", 9526,
                         "178bac0f56022282b6811779361259d7e8efaa2f3cbe8814385ea98c92394fee"),
    "r2/doc.go": ("05b155543a74978d2293449acc0614bb7f7b68b1", 751,
                         "bd14aa4da6b362e2cc0d9457a4f6790bd778298c1a8237b1fce4309c46822368"),
    "r2/rect.go": ("495545bba6385d480df5fea9dbe3eb2f3e693243", 8252,
                         "9ff5480f403dce3977d8ac3dc07c15eb89d0ab3fb177d17d13845ac90f39ec0e"),
    "r2/rect_test.go": ("7a728f3048672bd61066b7d20a482d982be71430", 12166,
                         "c6e74f832bfb545783bf1f6c34a09f8fcffed16f74b2941200d3ab06695e2c48"),
    "go.mod": ("11d4df8499e78a0611f204d368b66ee2e7002260", 327,
                         "fcee63f74d5d1777bab443ed00b027980b602f51f0a4fe26f64e535c4218046a"),
    "go.sum": ("138514096d4cdd6f4e51632dca8b5b36dc0117a0", 394,
                         "a9e94096c2aa30a961cb449b248083a7fbd2acd3aec9e3604f1e62a9f3111393"),
    "LICENSE": ("d645695673349e3947e8e5ae42332d0ac3164cd7", 11358,
                         "cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30"),
}

HELPERS = {
    "audits/gojq-original/verify-baseline.py": "3aa796313d3f1d427a34706dba8b02bcf7817bf35a276be9ef69c3b459691f93",
    "scripts/verify/verify-mds-original-value.py": "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "scripts/verify/verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "scripts/verify/verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
    "scripts/verify/verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
}
GO_LICENSES = {
    "LICENSE-Go": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def digest(path):
    with path.open("rb") as handle:
        return hashlib.file_digest(handle, "sha256").hexdigest()


def put(root, name, data):
    path = root / name
    path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with path.open("xb") as handle:
        handle.write(data)


def record(root, name, data):
    put(root, name, (json.dumps(data, sort_keys=True, indent=2) + "\n").encode("ascii"))


def original_sources(source, out, git):
    assert git("donor-revision", "rev-parse", "HEAD", "HEAD^{tree}", "HEAD:r1", "HEAD:r2").splitlines() == [
        x.encode("ascii") for x in (COMMIT, TREE, R1_TREE, R2_TREE)]
    for index, files in enumerate((R1 + (R1_TEST,), R2 + (TEST,), ("LICENSE", "go.mod", "go.sum"))):
        dirs = (("r1",), ("r2",), files)[index]
        expected = b"".join(f"100644 blob {PINS[name][0]}\t{name}\0".encode("ascii") for name in sorted(files))
        assert git(f"donor-tree-{index}", "ls-tree", "-rz", "HEAD", "--", *dirs) == expected
    inputs = {}
    for number, (name, (blob, size, check)) in enumerate(PINS.items()):
        raw = git(f"donor-blob-{number}", "cat-file", "blob", blob)
        assert len(raw) == size and sha(raw) == check, name
        inputs[name] = raw
        put(source, name, raw)
        put(out, "original/" + name, raw)
    assert b"\ngo 1.25.0\n" in inputs["go.mod"]
    assert re.findall(rb"(?m)^func (Test\w+)\(t \*testing\.T\)", inputs[TEST]) == [
        n.encode("ascii") for n in ROOTS]
    assert not re.search(rb"(?m)^func (?:Example|Benchmark|Fuzz|TestMain)", inputs[TEST])
    record(out, "source-pins.json", {
        name: {"git_blob": blob, "sha256": check, "bytes": size}
        for name, (blob, size, check) in PINS.items()})
    return inputs


def json_messages(raw):
    decoder = json.JSONDecoder()
    data = raw.decode("utf-8")
    pos = 0
    while data[pos:].strip():
        while data[pos].isspace():
            pos += 1
        obj, pos = decoder.raw_decode(data, pos)
        yield obj


def native_suite(run, work, clean, source, direct, out):
    pkg = json.loads(run("go-package", ["go", "list", "-mod=readonly", "-json", TARGET]))
    assert (pkg["ImportPath"], pkg["Module"]["Path"], pkg["Module"]["GoVersion"], pkg["Module"]["Dir"]) == (
        PACKAGE, MODULE, "1.25.0", str(source))
    assert pkg["GoFiles"] == ["doc.go", "rect.go"] and pkg["TestGoFiles"] == ["rect_test.go"]
    assert sorted(pkg["Imports"]) == sorted(("fmt", "math", DEPENDENCY))
    assert sorted(pkg["TestImports"]) == sorted((DEPENDENCY, "math", "reflect", "testing"))
    assert not any(pkg.get(k) for k in (
        "XTestGoFiles", "CgoFiles", "IgnoredGoFiles", "SFiles", "CFiles", "SysoFiles", "EmbedFiles"))
    dep_meta = run("go-active-deps", ["go", "list", "-mod=readonly", "-test", "-deps",
        "-json=ImportPath,Dir,Standard,Goroot,ForTest,GoFiles,TestGoFiles,Imports,Module,Incomplete", TARGET])
    listed = list(json_messages(dep_meta))
    assert listed and all(not row.get("Incomplete") for row in listed)
    assert len({p["ImportPath"] for p in listed}) == len(listed)
    ordinary = {p["ImportPath"]: p for p in listed if not p.get("Standard") and not p.get("Goroot")}
    assert set(ordinary) == {DEPENDENCY, PACKAGE, PACKAGE + " [" + PACKAGE + ".test]", PACKAGE + ".test"}
    dep = ordinary[DEPENDENCY]
    assert dep["Module"]["Path"] == MODULE and dep["Module"]["Dir"] == str(source)
    assert Path(dep["Dir"]) == source / "r1" and dep["GoFiles"] == ["doc.go", "interval.go"]
    # Go may omit an inactive dependency's test metadata in the compact
    # listing. Never treat it as compiled or prune it from the source.
    assert dep.get("TestGoFiles", ["interval_test.go"]) == ["interval_test.go"]
    assert set(dep["Imports"]) == {"fmt", "math"}
    row = ordinary[PACKAGE + " [" + PACKAGE + ".test]"]
    assert row["ForTest"] == PACKAGE and row["GoFiles"] == ["doc.go", "rect.go", "rect_test.go"]

    exe = work / "geo-r2-native"
    run("go-build", ["go", "test", "-c", "-p=2", "-mod=readonly", "-buildvcs=false", "-o", exe, TARGET],
        timeout=150)
    assert exe.is_file() and exe.resolve(strict=True) == exe and not exe.is_symlink()
    listed = run("go-list", [exe, "-test.list", "."], clean, direct).splitlines()
    names = {n.encode("ascii") for n in ROOTS}
    assert set(listed) == names and len(listed) == len(names)
    raw = run("go-original", [exe, "-test.v", "-test.count=1", "-test.parallel=1"], clean, direct)
    ran = re.findall(rb"(?m)^=== RUN   (\S+)$", raw)
    passed = re.findall(rb"(?m)^--- PASS: (\S+) \(", raw)
    assert set(ran) == set(passed) == names and len(ran) == len(passed) == len(names)
    assert raw.splitlines()[-1:] == [b"PASS"] and b"--- SKIP:" not in raw
    record(out, "go-complete.json", {"passed": [n.decode("ascii") for n in passed],
           "linked_local_dependency": DEPENDENCY, "dependency_tests_not_selected": [R1_TEST],
           "binary_sha256": digest(exe)})
    exe.unlink()


def linked_inputs(frozen):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    assert (selection["schema"], selection["mode"], selection["package"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE)
    expected = {(name, line, "unit", TEST, PACKAGE, True) for name, line in ROOTS.items()}
    assert {(r["name"], r["line"], r["kind"], r["go"], r["package"], r["selected"])
            for r in selection["roots"]} == expected and len(selection["roots"]) == len(expected)
    # Independently implemented wrappers can omit stock notices. If the
    # compiler does emit them, accept only the canonical complete pair.
    notices = {key for key in GO_LICENSES if (key,) in frozen}
    assert not notices or notices == set(GO_LICENSES)
    assert all(sha(frozen[(key,)]) == GO_LICENSES[key] for key in notices)
    rows = {r["go"]: r for r in manifest["files"]}
    assert set(rows) == set(R1 + R2 + (TEST,)) and len(manifest["files"]) == 5
    entry = Path("src/lib.rs")
    required, aliases, selected = [entry], {}, {}
    wrappers = frozen[entry.parts].splitlines()
    for path in R1 + R2 + (TEST,):
        pkg = DEPENDENCY if path in R1 else PACKAGE
        role = "test" if path == TEST else "production"
        group = "p_" + sha(pkg.encode("ascii"))[:16]
        member = "f_" + sha(path.encode("ascii"))[:16]
        leaf, facade = Path("src/ported", path.removesuffix(".go") + ".rs"), Path("src/groups", group, "mod.rs")
        row = rows[path]
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            pkg, role, PINS[path][2], leaf.as_posix())
        assert wrappers.count(f'#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1
        test_gate = "#[cfg(test)] " if path == TEST else ""
        relative = "../../" + leaf.relative_to("src").as_posix()
        assert frozen[facade.parts].splitlines().count(f'{test_gate}#[path="{relative}"] mod {member};'.encode()) == 1
        aliases[(facade.parent / relative).as_posix()] = leaf
        required.extend(p for p in (facade, leaf) if p not in required)
        raw = frozen[leaf.parts]
        if path == TEST:
            assert set(re.findall(rb"(?m)^#\[test\]\nfn g_(\w+)\(\) \{", raw)) == {
                n.encode("ascii") for n in ROOTS}
            selected = {n: f"{group}::{member}::g_{n}" for n in ROOTS}
        if path == "r2/rect.go":
            r1 = "p_" + sha(DEPENDENCY.encode("ascii"))[:16]
            assert (f"crate::{r1}::g_Interval".encode("ascii") in raw and
                    f"crate::{r1}::g_EmptyInterval".encode("ascii") in raw)
        if path == "r1/interval.go":
            assert b"struct g_Interval" in raw and b"fn g_EmptyInterval(" in raw
    assert len(selected) == len(ROOTS)
    return required, aliases, selected


def qualify(opt):
    out = opt.evidence.absolute()
    out.mkdir(mode=0o700)
    out = out.resolve(strict=True)
    state = {"phase": "provenance", "scope": "all unchanged golang/geo/r2 units and real r1 production dependency",
             "donor": COMMIT, "donor_tree": TREE, "r2_tree": R2_TREE, "r1_tree": R1_TREE,
             "profile": "stock Go1.26.3/Linux amd64 v1", "unit_roots": list(ROOTS),
             "not_claimed": ["tests of r1", "s2", "the whole golang/geo module"]}
    try:
        for path, check in HELPERS.items():
            assert digest(ROOT / path) == check, path
        command = runpy.run_path(str(ROOT / "audits/gojq-original/verify-baseline.py"))["command"]
        helper = runpy.run_path(str(ROOT / "scripts/verify/verify-mds-original-value.py"))
        read_project, archive_project, linked_test = (
            helper[k] for k in ("read_project", "archive_project", "linked_test"))
        compiler = opt.compiler.resolve(strict=True)
        assert compiler == opt.compiler.absolute() and os.access(compiler, os.X_OK)
        assert digest(compiler) == opt.compiler_sha256
        state["compiler_sha256"] = opt.compiler_sha256

        with tempfile.TemporaryDirectory(prefix="rg-original-geo-r2-") as tmp:
            work = Path(tmp).resolve()
            source, clean, tools = (work / n for n in ("source", "clean", "tools"))
            streams, capture = out / "commands", work / "process-output"
            go_cache, mod_cache = work / "go-cache", work / "mod-cache"
            for path in (source, clean, tools, streams, capture, go_cache, mod_cache, work / "home", work / "tmp"):
                path.mkdir(mode=0o700)
            host = {"HOME": str(work / "home"), "TMPDIR": str(work / "tmp"), "TZ": "UTC", "LC_ALL": "C"}
            go = host | dict(PATH=os.environ["PATH"], GOENV="off", GOWORK="off", GOTOOLCHAIN="local",
                             GOFLAGS="", GOEXPERIMENT="", GOCOMPILEDEBUG="", GOTELEMETRY="off",
                             GOPROXY="off", GOSUMDB="off", GOVCS="*:off", CGO_ENABLED="0",
                             GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOMAXPROCS="2",
                             GOCACHE=str(go_cache), GOMODCACHE=str(mod_cache))
            direct = host | {"PATH": ""}

            def run(label, argv, cwd=source, env=go, *, timeout=70, quiet=True):
                status, raw, err = command(label, argv, cwd, env, capture, streams,
                                           limit=512 * 1024, timeout=timeout)
                assert status == 0 and (not quiet or not err), (label, status)
                return raw if quiet else (raw, err)

            assert run("go-version", ["go", "version"]) == b"go version go1.26.3 linux/amd64\n"
            goroot = Path(run("go-root", ["go", "env", "GOROOT"]).decode().strip()).resolve(strict=True)
            for name, check in GO_LICENSES.items():
                notice = goroot / name.removesuffix("-Go")
                assert notice.is_file() and notice.resolve(strict=True) == notice
                assert 0 < notice.stat().st_size < 16 * 1024
                raw = notice.read_bytes()
                assert sha(raw) == check, notice.name
                put(out, "stock-reference-notices/" + name, raw)
            state["go_reference_notices"] = GO_LICENSES
            revision, tree = run("compiler-revision", ["git", "--no-replace-objects", "rev-parse",
                                 "HEAD", "HEAD^{tree}"], ROOT).decode("ascii").splitlines()
            if os.environ.get("GITHUB_ACTIONS") == "true":
                assert revision == os.environ["GITHUB_SHA"]
            state.update(compiler_commit=revision, compiler_tree=tree)
            donor = opt.donor.resolve(strict=True)

            def git(label, *args):
                return run(label, ["git", "--no-replace-objects", *args], donor, timeout=12)

            inputs = original_sources(source, out, git)

            def unchanged():
                assert {name: (source / name).read_bytes() for name in inputs} == inputs
                assert digest(compiler) == opt.compiler_sha256

            state["phase"] = "native-original-package"
            native_suite(run, work, clean, source, direct, out)
            unchanged()
            state["native_roots"] = list(ROOTS)

            state["phase"] = "translate-intact-package"
            generated = work / "generated"
            run("translate", [compiler, "translate", "--source", source, "--package", TARGET, "--tests",
                              "unit-examples", "--rust-layout", "legacy",
                              "--postprocess", "none", "--out", generated], timeout=120)
            unchanged()
            frozen = read_project(generated)
            assert 0 < sum(map(len, frozen.values())) <= 2 * 1024 * 1024
            archive = out / "generated"
            archive_project(archive, frozen)
            assert read_project(archive) == frozen
            record(out, "generated-files.json", {"/".join(k): sha(v) for k, v in frozen.items()})
            required, aliases, run_names = linked_inputs(frozen)
            state["emitted_go_notice_files"] = sorted(name for name in GO_LICENSES if (name,) in frozen)
            for path in (source, generated, go_cache, mod_cache):
                shutil.rmtree(path)

            for exe in ("cargo", "rustc", "rustdoc"):
                (tools / exe).symlink_to((opt.rust_bin / exe).resolve(strict=True))
            for exe in ("cc", "gcc", "as", "ar", "ld"):
                location = shutil.which(exe, path=go["PATH"])
                assert location is not None
                (tools / exe).symlink_to(Path(location).resolve(strict=True))
            assert shutil.which("go", path=str(tools)) is None
            rust = host | dict(PATH=str(tools), RUSTC=str(tools / "rustc"), RUSTDOC=str(tools / "rustdoc"),
                               CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1")
            for exe in ("rustc", "cargo"):
                assert run(exe + "-version", [tools / exe, "--version"], clean, rust).split()[1] == b"1.93.1"
            state["rust"] = {}

            for profile in ("debug", "release"):
                state["phase"] = "linked-original-" + profile
                crate, target, home = (work / f"{profile}-{n}" for n in ("crate", "target", "cargo"))
                home.mkdir(mode=0o700)
                mode = rust | {"CARGO_TARGET_DIR": str(target), "CARGO_HOME": str(home)}
                archive_project(crate, frozen)
                try:
                    assert read_project(crate) == read_project(archive) == frozen and not source.exists()
                    flags = ["--release"] if profile == "release" else []
                    build, _ = run("cargo-" + profile, ["cargo", "test", "--no-run", "--lib", "--offline",
                                   "--locked", "--message-format=json", *flags], crate, mode, timeout=120, quiet=False)
                    exe, dep = linked_test(build, target, crate, profile, required, aliases, frozen)
                    # Bind every physical rustc token before interpreting outcomes;
                    # only the precise active group aliases may normalize.
                    exe_rule = str(exe).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
                    [words] = [line[len(exe_rule):] for line in dep.decode("utf-8").splitlines()
                               if line.startswith(exe_rule)]
                    # linked_test above authenticated every lexical token.
                    # Count those same executable-rule inputs, not the .d
                    # target rule. Absolute crate-local paths are normalized
                    # only after the exact inherited lexical check.
                    physical = []
                    crate_prefix = crate.as_posix() + "/"
                    for match in re.finditer(r"(?:\\[ \\]|[^\\\s])+", words):
                        word = re.sub(r"\\([ \\])", r"\1", match.group()).removeprefix(crate_prefix)
                        p = aliases.get(word, Path(word))
                        assert not p.is_absolute() and ".." not in p.parts and p.suffix == ".rs"
                        assert (word in aliases or p.as_posix() == word) and p.parts in frozen
                        physical.append(p)
                    assert len(physical) == len(set(physical)) and set(required) <= set(physical)
                    put(out, profile + ".rustc-dep-info", dep)
                    listing = run("list-" + profile, [exe, "--list", "--format", "terse"], clean, direct)
                    assert sorted(listing.splitlines()) == sorted(
                        (n + ": test").encode("ascii") for n in run_names.values())
                    rows = {}
                    for name, ident in run_names.items():
                        result, log = run(profile + "-" + name, [exe, "--exact", ident, "--test-threads", "1",
                                          "--nocapture"], clean, direct, timeout=20, quiet=False)
                        assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$", result) == [ident.encode("ascii")]
                        assert b"1 passed; 0 failed; 0 ignored" in result
                        assert not log
                        rows[name] = "pass"
                    state["rust"][profile] = {"unit_outcomes": rows,
                                              "executable_sha256": digest(exe), "dependency_sha256": sha(dep),
                                              "required_sha256": {p.as_posix(): sha(frozen[p.parts]) for p in required},
                                              "all_linked_rust_sources": len(physical)}
                finally:
                    assert read_project(crate) == read_project(archive) == frozen and not source.exists()
        assert digest(compiler) == opt.compiler_sha256
        state["phase"] = "all-sixteen-original-roots-pass"
        print(json.dumps(state, sort_keys=True))
    finally:
        record(out, "status.json", state)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("Go geo r2 qualification requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ("donor", "compiler", "evidence", "rust-bin"):
        parser.add_argument("--" + key, type=Path, required=True)
    parser.add_argument("--compiler-sha256", required=True)
    qualify(parser.parse_args())
