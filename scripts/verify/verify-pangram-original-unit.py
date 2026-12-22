#!/usr/bin/env python3
"""Replay the complete pinned TheAlgorithms/Go strings/pangram unit package."""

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
    raise SystemExit("Pangram qualification requires assertions")

HERE = Path(__file__).resolve().parent
HELPERS = {
    "verify-mds-original-value.py": "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
    "verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
}
for helper, digest in HELPERS.items():
    assert hashlib.sha256((HERE / helper).read_bytes()).hexdigest() == digest, helper
shared = runpy.run_path(str(HERE / "verify-mds-original-value.py"))
run, read_project, archive_project, linked_test, put, record = (
    shared[k] for k in ("run", "read_project", "archive_project", "linked_test", "put", "record")
)

COMMIT = "5ba447ec5ff3d1213de65b92e726ee74c5d5cc19"
TREE = "1a7ced1fa12ae31e2771a8f870395d818b70e815"
PACKAGE_TREE = "b2e945dc2108710059e20847b75b95df54cffd3d"
MODULE, REL = "github.com/TheAlgorithms/Go", "strings/pangram"
PACKAGE, ROOT, ROOT_LINE = MODULE + "/" + REL, "TestIsPangram", 44
PRODUCTION, TEST = REL + "/ispangram.go", REL + "/ispangram_test.go"
CHILDREN = (
    "empty string",
    "non pangram string without spaces",
    "non pangram string with spaces",
    "Pangram string 1",
    "pangram string 2",
    "pangram string 3",
)
PINS = {
    "LICENSE": ("71b9656b7a203eb1a87bc0fb403488e26b60b4a5", 1088, "77d6707839a16c78953ce11b9ce9be3ca8ffe4bb43fbef2cc47cbe713fee3bfe"),
    "go.mod": ("5a3e15ba44530e0d23a3ecebf5d4df177da3c7b0", 44, "7e371862c2309929d7917464badc04283e53e8b9c426ca07883207d8c52f9515"),
    "go.sum": ("e69de29bb2d1d6434b8b29ae775ad8c2e48c5391", 0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    PRODUCTION: ("18d9f90b41f83a9ef4d8b565218a5e214a3fd239", 878, "66cd1a81eaa26d08211f76d447f3c1aa4ec09f94f6ee2b6af36dada6cbd3b01e"),
    TEST: ("29e48de21f81565b53474d2e6a6790a4f6527d0f", 896, "85a2d506a769a3f6afb5b158b1510398026c9974d7e15aad8c0ee70de10ac2ed"),
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def git(repo, env, *args):
    return run(["git", "--no-replace-objects", *args], repo, env, timeout=12)[1]


def donor_inputs(donor, evidence, env):
    assert git(donor, env, "rev-parse", "HEAD", "HEAD^{tree}", f"HEAD:{REL}").decode().splitlines() == [
        COMMIT, TREE, PACKAGE_TREE]
    assert git(donor, env, "ls-tree", "-r", "-z", "HEAD", "--", REL) == b"".join(
        f"100644 blob {PINS[name][0]}\t{name}\0".encode() for name in (PRODUCTION, TEST))
    out = {}
    for name, (blob, size, digest) in PINS.items():
        assert git(donor, env, "ls-tree", "-z", "HEAD", "--", name) == f"100644 blob {blob}\t{name}\0".encode()
        assert git(donor, env, "cat-file", "-s", blob).strip() == str(size).encode()
        data = git(donor, env, "cat-file", "blob", blob)
        assert len(data) == size and sha(data) == digest
        out[tuple(name.split("/"))] = data
        put(evidence / "original", name, data)
    return out


def native_go(work, source, original, evidence, env, direct):
    target = "./" + REL
    _, raw, err = run(["go", "list", "-mod=readonly", "-json", target],
                      source, env, timeout=120, proof=evidence / "go-package")
    meta = json.loads(raw)
    assert not err and (meta["ImportPath"], meta["Module"]["Path"]) == (PACKAGE, MODULE)
    assert meta["GoFiles"] == ["ispangram.go"] and meta["TestGoFiles"] == ["ispangram_test.go"]
    assert meta["Imports"] == ["regexp", "strings"] and meta["TestImports"] == ["testing"]
    assert not any(meta.get(k) for k in ("IgnoredGoFiles", "CgoFiles", "XTestGoFiles"))

    exe = work / "pangram-native"
    run(["go", "test", "-c", "-p=1", "-mod=readonly", "-buildvcs=false", "-o", exe, target],
        source, env, timeout=120, proof=evidence / "go-build")
    assert exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe
    _, raw, err = run([exe, "-test.list", "."], work, direct, proof=evidence / "go-list")
    assert not err and raw == ROOT.encode() + b"\n"
    _, raw, err = run([exe, "-test.v", "-test.count=1", "-test.parallel=1"],
                      work, direct, proof=evidence / "go-runtime")
    assert not err and raw.splitlines()[-1:] == [b"PASS"]
    names = [ROOT, *(ROOT + "/" + child.replace(" ", "_") for child in CHILDREN)]
    assert [n.decode() for n in re.findall(rb"(?m)^=== RUN   (\S+)$", raw)] == names
    assert [n.decode() for n in re.findall(rb"(?m)^[ \t]*--- PASS: (\S+) \(", raw)] == names
    assert not re.search(rb"(?m)^[ \t]*--- (?:FAIL|SKIP):", raw)
    assert all(source.joinpath(*path).read_bytes() == data for path, data in original.items())
    record(evidence, "native.json", {"original_root": ROOT, "observed_child_runs_and_passes": names[1:],
           "sha256": sha(exe.read_bytes()), "stderr_bytes": len(err)})
    exe.unlink()


def verify_compiled_rune_class(frozen, source, evidence):
    """Check the full emitted class, not only the original suite's ASCII data."""
    source_bytes = frozen[source.parts]
    [call] = re.findall(
        rb"crate::go_regexp_rune_delete::delete_in\([^\r\n]*?, &\["
        rb"((?:\([0-9]+,[0-9]+\),)+)\]\)", source_bytes
    )
    intervals = [(int(lo), int(hi)) for lo, hi in re.findall(rb"\(([0-9]+),([0-9]+)\),", call)]
    assert len(intervals) == 749
    assert all(0 <= lo <= hi <= 0x10ffff for lo, hi in intervals)
    assert all(prev_hi + 1 < lo for (_, prev_hi), (lo, _) in zip(intervals, intervals[1:]))
    # Independent digest: take the complement of the authenticated stock Go
    # 1.26.3 Unicode L and N tables joined with ASCII space, as inclusive pairs.
    canonical = b"".join(f"{lo}:{hi}\n".encode("ascii") for lo, hi in intervals)
    assert sha(canonical) == "3b48986bfcb02c0ee2b0d223921a042fb65da6a852256b2feefca678f0e27da4"
    module = Path("src/go_regexp_rune_delete.rs")
    assert b"pub(crate) fn delete_in(" in frozen[module.parts]
    assert b"src.char_indices().peekable()" in frozen[module.parts]
    assert b"mod go_regexp_rune_delete;" in frozen[("src", "lib.rs")]
    assert sha(frozen[("LICENSE-Go",)]) == "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
    assert sha(frozen[("PATENTS-Go",)]) == "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"
    record(evidence, "stock-unicode-class.json", {
        "source": source.as_posix(), "range_count": len(intervals),
        "intervals_sha256": sha(canonical), "class_runtime_sha256": sha(frozen[module.parts]),
        "stock_go1_26_3_unicode_tables_blob": "f66d553c5da652f2a1e2b8efe1458328de698d0c",
        "scope": "all emitted class intervals checked against Go production tables, not extra runtime tests",
    })
    return module


def compiled_chain(frozen, evidence):
    m, s = (json.loads(frozen[(name,)]) for name in
            ("go2rust-manifest.json", "go2rust-test-selection.json"))
    assert m["schema"] == "go2rust-manifest/v1" and not m.get("test_only_packages")
    assert (s["schema"], s["mode"], s["package"]) == ("go2rust-test-selection/v1", "unit-examples", PACKAGE)
    assert [(n["name"], n["line"], n["kind"], n["go"], n["package"], n["selected"])
            for n in s["roots"]] == [(ROOT, ROOT_LINE, "unit", TEST, PACKAGE, True)]
    mappings = {v["go"]: v for v in m["files"]}
    assert len(m["files"]) == 2 and set(mappings) == {PRODUCTION, TEST}

    mod = "p_" + sha(PACKAGE.encode())[:16]
    entry, group = Path("src/lib.rs"), Path("src/groups", mod, "mod.rs")
    assert frozen[entry.parts].splitlines().count(f'#[path="groups/{mod}/mod.rs"] pub mod {mod};'.encode()) == 1
    paths, aliases = [entry, group, Path("src/go_subtest.rs")], {}
    assert b"pub(crate) fn run(" in frozen[paths[-1].parts]
    for path, role in ((PRODUCTION, "production"), (TEST, "test")):
        leaf = Path("src/ported", path.removesuffix(".go") + ".rs")
        row = mappings[path]
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            PACKAGE, role, PINS[path][2], leaf.as_posix())
        name = "f_" + sha(path.encode())[:16]
        relative = "../../" + leaf.relative_to("src").as_posix()
        cfg = "#[cfg(test)] " if role == "test" else ""
        assert frozen[group.parts].splitlines().count(f'{cfg}#[path="{relative}"] mod {name};'.encode()) == 1
        aliases[(group.parent / relative).as_posix()] = leaf
        paths.append(leaf)
    paths.append(verify_compiled_rune_class(frozen, paths[-2], evidence))
    leaf = frozen[paths[-2].parts]
    assert re.findall(rb"(?m)^#\[test\]\nfn (g_Test\w+)\(\) \{", leaf) == [b"g_TestIsPangram"]
    assert leaf.count(b"#[test]") == 1 and leaf.count(b"crate::go_subtest::run(") == 1
    return paths, aliases, f"{mod}::{name}::g_{ROOT}"


def rust_test(profile, frozen, archive, chain, aliases, test, work, evidence, env, direct, *, trace_completion):
    project, target = work / f"crate-{profile}", work / f"target-{profile}"
    archive_project(project, frozen)

    def stable():
        assert read_project(archive) == frozen and read_project(project) == frozen

    stable()
    flags = ["--release"] if profile == "release" else []
    try:
        _, log, _ = run(["cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                         "--message-format=json", *flags],
                        project, env | {"CARGO_TARGET_DIR": str(target)}, timeout=120,
                        proof=evidence / f"rust-{profile}-build")
        exe, dep = linked_test(log, target, project, profile, chain, aliases, frozen)
        put(evidence, f"rust-{profile}.rustc-dep-info", dep)
        _, out, err = run([exe, "--list", "--format", "terse"], work, direct,
                          proof=evidence / f"rust-{profile}-list")
        assert not err and out == test.encode() + b": test\n"
        trace_env, expected_stderr = {}, b""
        if trace_completion:
            # Use the existing opt-in runtime, not a rewritten source or a
            # second execution. Go shows normalized names; this trace uses
            # original Go string bytes in callback completion order.
            runtime = frozen[("src", "go_subtest.rs")]
            assert b"GO2RUST_TEST_SUBTEST_TRACE" in runtime and b"GO2RUST_SUBTEST_PASS_V1" in runtime
            trace_env = {"GO2RUST_TEST_SUBTEST_TRACE": "completion-v1"}
            expected_stderr = b"".join(
                b"GO2RUST_SUBTEST_PASS_V1\t" + child.encode("ascii").hex().encode("ascii") + b"\n"
                for child in CHILDREN
            )
        _, out, err = run([exe, "--exact", test, "--test-threads", "1", "--nocapture"],
                          work, direct | trace_env, proof=evidence / f"rust-{profile}-runtime")
        assert err == expected_stderr and (f"test {test} ... ok\n").encode() in out
        assert b"1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in out
        record(evidence, f"rust-{profile}.json", {"original_root": test, "stderr_bytes": len(err),
               "executable_sha256": sha(exe.read_bytes()), "dependency_sha256": sha(dep),
               "compiled_source_sha256": {p.as_posix(): sha(frozen[p.parts]) for p in chain},
               "completion_trace": trace_completion,
               "completed_children": list(CHILDREN) if trace_completion else None})
    finally:
        stable()


def bind_compiler(compiler, build, revision, core_digest):
    """The shared Core build disables VCS; only accept it with same-job custody."""
    digest = sha(compiler.read_bytes())
    assert build.splitlines()[0].endswith(b": go1.26.3")
    assert b"\tpath\texample.invalid/go2rust\n" in build
    if core_digest is not None:
        assert re.fullmatch(r"[0-9a-f]{64}", core_digest) and digest == core_digest
        assert os.environ.get("GITHUB_ACTIONS") == "true" and os.environ["GITHUB_SHA"] == revision
        workflow = os.environ["GITHUB_REPOSITORY"] + "/.github/workflows/ci.yml@"
        assert os.environ["GITHUB_WORKFLOW_REF"].startswith(workflow)
        assert compiler == Path(os.environ["RUNNER_TEMP"]).resolve(strict=True) / "go2rust"
        assert b"\tbuild\t-trimpath=true\n" in build and b"\tbuild\tvcs." not in build
        return digest, "same-job Core compiler SHA, buildvcs=false"
    assert b"\tbuild\tvcs.revision=" + revision.encode() + b"\n" in build
    assert b"\tbuild\tvcs.modified=false\n" in build
    return digest, "clean VCS-stamped compiler"


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("evidence", type=Path)
    p.add_argument("--donor", type=Path, required=True, help="local checkout of pinned upstream Git commit")
    p.add_argument("--core-compiler-sha256", help="bound digest from the same Core job's prepare step")
    p.add_argument("--subtest-completion-trace", action="store_true",
                   help="verify completion frames with a compiler already supporting completion-v1")
    ns = p.parse_args()
    compiler = ns.compiler.resolve(strict=True)
    donor = ns.donor.resolve(strict=True)
    ev = ns.evidence.absolute()
    ev.mkdir(mode=0o700)
    repo = HERE.parents[1]
    env = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux",
                            GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOTOOLCHAIN="local",
                            GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2", LC_ALL="C")
    for k in ("GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG", "GOROOT"):
        env.pop(k, None)
    git_env = {k: v for k, v in env.items() if not k.startswith("GIT_")}
    rev, tree = git(repo, git_env, "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines()
    header = git(repo, git_env, "cat-file", "commit", rev).split(b"\n\n", 1)[0]
    parents = [n.decode() for n in re.findall(rb"(?m)^parent ([0-9a-f]{40})$", header)]
    if os.environ.get("GITHUB_ACTIONS") == "true":
        assert rev == os.environ["GITHUB_SHA"]
        if os.environ["GITHUB_EVENT_NAME"] == "pull_request":
            event = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_bytes())["pull_request"]
            assert event["head"]["repo"]["full_name"] == os.environ["GITHUB_REPOSITORY"]
            assert parents == [event[k]["sha"] for k in ("base", "head")]
    build = run(["go", "version", "-m", compiler], repo, env, proof=ev / "go-compiler")[1]
    compiler_sha, compiler_binding = bind_compiler(compiler, build, rev, ns.core_compiler_sha256)
    record(ev, "provenance.json", {"compiler_commit": rev, "compiler_tree": tree, "compiler_parents": parents,
           "compiler_sha256": compiler_sha, "compiler_binding": compiler_binding,
           "donor_commit": COMMIT, "donor_tree": TREE,
           "donor_package_tree": PACKAGE_TREE, "toolchain_profile": "Go1.26.3/Linux amd64, default append",
           "run": os.environ.get("GITHUB_RUN_ID"), "attempt": os.environ.get("GITHUB_RUN_ATTEMPT"), "pins": PINS})
    assert run(["go", "version"], repo, env, proof=ev / "go-version")[1].strip() == b"go version go1.26.3 linux/amd64"
    sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], repo, env)[1].strip())) / "bin"
    ver = run([sysroot / "rustc", "-vV"], repo, env, proof=ev / "rust-version")[1]
    assert b"release: 1.93.1\n" in ver and b"host: x86_64-unknown-linux-gnu\n" in ver
    assert run([sysroot / "cargo", "--version"], repo, env, proof=ev / "cargo-version")[1].split()[1] == b"1.93.1"
    originals = donor_inputs(donor, ev, git_env)

    with tempfile.TemporaryDirectory(prefix="rg-pangram-") as raw:
        work = Path(raw).resolve(strict=True)
        tools, home, temp = (work / n for n in ("tools", "home", "tmp"))
        for d in (tools, home, temp):
            d.mkdir()
        for n in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            dest = sysroot / n if n in ("cargo", "rustc", "rustdoc") else Path(shutil.which(n)).resolve(strict=True)
            (tools / n).symlink_to(dest)
        assert shutil.which("go", path=str(tools)) is None
        direct = dict(PATH="", HOME=str(home), TMPDIR=str(temp), LC_ALL="C")
        rust = direct | dict(PATH=str(tools), CARGO_HOME=str(home), CARGO_BUILD_JOBS="2",
                             CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true", RUSTFLAGS="-Awarnings")
        src, generated = work / "source", work / "generated"
        archive_project(src, originals)
        native_go(work, src, originals, ev, env, direct)
        trace_args = ["--test-subtest-completion-trace"] if ns.subtest_completion_trace else []
        run([compiler, "translate", "--source", src, "--package", "./" + REL,
             "--tests", "unit-examples", *trace_args, "--rust-layout", "legacy", "--postprocess", "none", "--out", generated],
            src, env, timeout=120, proof=ev / "translate")
        assert all(src.joinpath(*k).read_bytes() == v for k, v in originals.items())
        frozen = read_project(generated)
        archive = ev / "generated"
        archive_project(archive, frozen)
        assert read_project(archive) == frozen
        record(ev, "generated.sha256.json", {"/".join(k): sha(v) for k, v in frozen.items()})
        chain, aliases, name = compiled_chain(frozen, ev)
        shutil.rmtree(src)
        shutil.rmtree(generated)
        for mode in ("debug", "release"):
            rust_test(mode, frozen, archive, chain, aliases, name, work, ev, rust, direct,
                      trace_completion=ns.subtest_completion_trace)
        assert read_project(archive) == frozen

    assert sha(compiler.read_bytes()) == compiler_sha
    record(ev, "complete.json", {"original_root": ROOT, "complete_test_roots": 1,
           "go_original_subtests_observed": len(CHILDREN),
           "rust_subtest_completions_observed_per_profile": len(CHILDREN) if ns.subtest_completion_trace else None,
           "no_skipped_package_tests": True, "modes": ["debug", "release"], "new_fixed_cohort_credit": False})


if __name__ == "__main__":
    main()
