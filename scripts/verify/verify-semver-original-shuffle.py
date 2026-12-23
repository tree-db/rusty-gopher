#!/usr/bin/env python3
"""Qualify the pinned SemVer units and two separate shuffle observations."""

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
    raise SystemExit("SemVer qualification requires assertions")

HERE = Path(__file__).resolve().parent
HELPER_PINS = {
    "verify-mds-original-value.py": "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
    "verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c"
}
for helper, expected in HELPER_PINS.items():
    assert hashlib.sha256((HERE / helper).read_bytes()).hexdigest() == expected, helper
shared = runpy.run_path(str(HERE / "verify-mds-original-value.py"))
run, read_project, archive_project, linked_test, put, record = (
    shared[n] for n in ("run", "read_project", "archive_project", "linked_test", "put", "record")
)
DONOR = "upstream/go-mod-semver-dc121ce"
GO_COMMIT = "dc121ce20ffab6bb810a0f231cfa9c24d3e51b29"
GO_TREE = "137a30ebcc1ceecfb62dd4ee4cf282e92af09569"
MODULE = "golang.org/x/mod"
PACKAGE = MODULE + "/semver"
PROD, TEST = "semver/semver.go", "semver/semver_test.go"
PINS = {
    "semver/semver.go": [
        "9a2dfd33a7704556d22c565b2ebc03445c262410",
        "773c3065d16827d7633298bba180dee5cf91016167228046cfbbec2c93b80e28"
    ],
    "semver/semver_test.go": [
        "937e18e00cc45f92223d97b812cd167498d979a8",
        "4e1394d678a9f68c0a7513a8577ca27748fa6d417781fca41367cfe841c86b9b"
    ],
    "LICENSE": [
        "2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4",
        "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
    ],
    "PATENTS": [
        "733099041f84fa1e58611ab2e11af51c1f26d1d2",
        "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"
    ],
    "go.mod": [
        "c71ba17d605115515ab6c4515ecb346733508d7b",
        "1fb8ad2f7201cd79bf178578b35aaead1720cab2b8cfea35b99b25b60839f1ef"
    ],
    "go.sum": [
        "44704450d22c807d8e74815b7d5e78f8dfa40c3f",
        "fd0299c202fc29500c285b99f4320e70c07a31bdf01c501d51d812a54742a31b"
    ]
}
ROOTS = {
    "TestIsValid": 52, "TestCanonical": 61, "TestMajor": 70, "TestMajorMinor": 83,
    "TestPrerelease": 110, "TestBuild": 125, "TestCompare": 140, "TestSort": 159, "TestMax": 171,
}
BENCH, BENCH_LINE = "BenchmarkCompare", 191
PROFILE = "go1.26.3-linux-amd64-v1-heap"
RAND_SHA = "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39"
WIT = "oracle/stock-test-shuffle/window.rs.in"
WIT_SHA = "982f4502655da9482e0a27741f35171a3bee2c43d81076d139514fa6eb87f85d"
WIT_LEAF = Path("src/rg_shuffle_exchange_control.rs")
WIT_NAME = "rg_shuffle_exchange_control::scripted_exchange_updates_original_backing"
WIT_EDGE = b'\n#[cfg(test)]\n#[path = "rg_shuffle_exchange_control.rs"]\nmod rg_shuffle_exchange_control;\n'
WIT_MARKER = b"stock Shuffle exchange: descending draws, endpoints, live aliases, sentinels"
SORT_MARKER = b"instrumented TestSort: original argument updated before Sort"
SORT_LEAF = tuple(Path("src/ported", TEST.removesuffix(".go") + ".rs").parts)
SHUFFLE_LEAF = ("src", "go_test_shuffle.rs")
FRESH_DRAW = b"    shuffle_with(s, global_intn);\n"
SCRIPTED_DRAW = b"""    let mut next_bound = s.len();
    assert!(next_bound > 1);
    shuffle_with(s, |bound| {
        assert_eq!(bound, next_bound);
        next_bound -= 1;
        0
    });
    assert_eq!(next_bound, 1);
"""


def sha(data):
    return hashlib.sha256(data).hexdigest()


def git(repo, env, *args):
    return run(["git", "--no-replace-objects", *args], repo, env, timeout=12)[1]


def checkout(repo, env):
    commit, tree = git(repo, env, "show", "-s", "--format=%H%n%T", "HEAD").decode("ascii").splitlines()
    raw = git(repo, env, "cat-file", "commit", commit).split(b"\n\n", 1)[0]
    parents = re.findall(rb"(?m)^parent ([0-9a-f]{40})$", raw)
    if os.environ.get("GITHUB_ACTIONS") == "true":
        assert commit == os.environ["GITHUB_SHA"]
        if os.environ["GITHUB_EVENT_NAME"] == "pull_request":
            event = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_bytes())
            pr = event["pull_request"]
            assert pr["head"]["repo"]["full_name"] == os.environ["GITHUB_REPOSITORY"]
            assert parents == [pr[k]["sha"].encode() for k in ("base", "head")]
    return commit, tree, [p.decode() for p in parents]


def committed(repo, env, pathname, *, blob=None, digest):
    row = git(repo, env, "ls-tree", "-z", "HEAD", "--", pathname)
    match = re.fullmatch(rb"100644 blob ([0-9a-f]{40})\t" + re.escape(pathname.encode()) + rb"\0", row)
    assert match and (blob is None or match[1].decode() == blob), pathname
    data = git(repo, env, "cat-file", "blob", match[1].decode())
    assert sha(data) == digest and len(data) < 64 * 1024, pathname
    return data


def source_files(repo, env, evidence):
    assert git(repo, env, "rev-parse", f"HEAD:{DONOR}/semver").strip() == GO_TREE.encode()
    assert git(repo, env, "ls-tree", "-r", "-z", "HEAD", "--", f"{DONOR}/semver") == b"".join(
        f"100644 blob {PINS[p][0]}\t{DONOR}/{p}\0".encode() for p in (PROD, TEST))
    objects = {tuple(k.split("/")): committed(repo, env, DONOR + "/" + k, blob=blob, digest=digest)
               for k, (blob, digest) in PINS.items()}
    archive_project(evidence / "original", objects)
    return objects


def native_go(work, source, evidence, env, direct, objects):
    def proof(name, cmd, at=source, settings=env):
        return run(cmd, at, settings, timeout=160, proof=evidence / name)[1:]

    raw, err = proof("go-metadata", ["go", "list", "-mod=readonly", "-json", "./semver"])
    meta = json.loads(raw)
    assert not err and (meta["ImportPath"], meta["Module"]["Path"]) == (PACKAGE, MODULE)
    assert meta["GoFiles"] == ["semver.go"] and meta["TestGoFiles"] == ["semver_test.go"]
    assert not any(meta.get(k) for k in ("CgoFiles", "IgnoredGoFiles", "XTestGoFiles"))

    exe = work / "semver-native"
    proof("go-build", ["go", "test", "-c", "-p=1", "-mod=readonly", "-buildvcs=false",
                       "-gcflags=all=-d=variablemakethreshold=0", "-o", exe, "./semver"])
    assert exe.is_file() and not exe.is_symlink()
    listed, err = proof("go-list", [exe, "-test.list", "."], work, direct)
    assert not err and sorted(listed.decode("ascii").splitlines()) == sorted([*ROOTS, BENCH])
    out, err = proof("go-runtime", [exe, "-test.v", "-test.count=1", "-test.parallel=1"], work, direct)
    assert not err and out.splitlines()[-1:] == [b"PASS"]
    for pattern in (rb"(?m)^=== RUN   (\S+)$", rb"(?m)^--- PASS: (\S+) \("):
        assert sorted(n.decode() for n in re.findall(pattern, out)) == sorted(ROOTS)
    assert all(source.joinpath(*p).read_bytes() == b for p, b in objects.items())
    record(evidence, "go-runtime-receipt.json", {"executed_original_roots": sorted(ROOTS),
           "benchmark_not_run": BENCH, "executable_sha256": sha(exe.read_bytes()), "stderr_bytes": len(err)})
    exe.unlink()


def chain_for(frozen):
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    assert (selection["schema"], selection["mode"], selection["package"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE)
    rows = selection["roots"]
    assert len(rows) == len(ROOTS) + 1
    assert {(r["name"], r["line"], r["kind"], r["go"], r["package"], r["selected"]) for r in rows} == (
        {(n, line, "unit", TEST, PACKAGE, True) for n, line in ROOTS.items()} |
        {(BENCH, BENCH_LINE, "benchmark", TEST, PACKAGE, False)}
    )
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    files = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(files) == {PROD, TEST}

    mod = "p_" + sha(PACKAGE.encode())[:16]
    entry = Path("src/lib.rs")
    group = Path("src/groups", mod, "mod.rs")
    top = frozen[entry.parts].splitlines()
    assert top.count(f'#[path="groups/{mod}/mod.rs"] pub mod {mod};'.encode()) == 1
    assert top.count(b"#[cfg(test)] mod go_test_shuffle;") == 1
    chain, aliases, identities = [entry, group], {}, []
    for path, role in ((PROD, "production"), (TEST, "test")):
        leaf = Path("src/ported", path.removesuffix(".go") + ".rs")
        r = files[path]
        assert (r["package"], r["role"], r["sha256"], r["rust"]) == (PACKAGE, role, PINS[path][1], leaf.as_posix())
        file = "f_" + sha(path.encode())[:16]
        via = "../../" + leaf.relative_to("src").as_posix()
        gate = "#[cfg(test)] " if role == "test" else ""
        line = f'{gate}#[path="{via}"] mod {file};'.encode()
        assert frozen[group.parts].splitlines().count(line) == 1
        aliases[(group.parent / via).as_posix()] = leaf
        code = frozen[leaf.parts]
        chain.append(leaf)
        if role == "test":
            names = re.findall(rb"(?m)^#\[test\]\nfn (g_Test[A-Za-z0-9_]+)\(\) \{", code)
            assert len(names) == code.count(b"#[test]") == len(ROOTS)
            assert {n.decode() for n in names} == {"g_" + n for n in ROOTS}
            identities = sorted(f"{mod}::{file}::{n.decode()}" for n in names)
            body = code.split(b"fn g_TestSort() {", 1)[1].split(b"\n#[test]", 1)[0]
            assert body.count(b"crate::go_test_shuffle::shuffle(") == 1 and b"go_test_shuffle::shuffle_with" not in body
            assert body.index(b"go_test_shuffle::shuffle(") < body.index(b"::g_Sort(") < body.index(b"go_sort_interface::is_sorted(")
    for name in ("go_test_shuffle", "go_slice", "go_string", "go_sort_interface"):
        leaf = Path(f"src/{name}.rs")
        assert frozen[leaf.parts]
        chain.append(leaf)
    assert b"    shuffle_with(s, global_intn);\n" in frozen[("src", "go_test_shuffle.rs")]
    receipt = json.loads(frozen[("go2rust-stock-test-shuffle.json",)])
    assert receipt["append_profile"] == PROFILE and receipt["go_math_rand_sha256"] == RAND_SHA
    assert receipt["randomness"] == "auto-seeded only; Linux OS entropy; legal permutations, not seeded or sequence parity"
    for notice in ("LICENSE", "PATENTS"):
        assert sha(frozen[(notice + "-Go",)]) == PINS[notice][1]
    assert frozen[("Cargo.toml",)] and frozen[("Cargo.lock",)]
    return chain, aliases, identities


def instrument_test_sort(frozen, evidence):
    # Patch only a separate witness crate. The actual generated call/argument
    # is not replaced; observe the original local around it, before Sort.
    src = frozen[SORT_LEAF]
    header = b"fn g_TestSort() {\n"
    assert src.count(header) == 1
    start = src.index(header) + len(header)
    body = src[start:].split(b"\n#[test]", 1)[0]
    [call] = list(re.finditer(rb"(?m)^([ \t]*)crate::go_test_shuffle::shuffle\([^\r\n]*\);\n", body))
    assert re.search(rb"(?m)^[ \t]*let (?:mut )?g_versions[: ]", body[:call.start()])
    assert call.end() <= body.index(b"::g_Sort(")

    def lines(*rows):
        return b"".join(call[1] + row + b"\n" for row in rows)

    before = lines(
        b"let _rg_before = g_versions.to_vec();",
        b"let mut _rg_expected = _rg_before.clone();",
        b"_rg_expected.rotate_left(1);",
        b'assert!(_rg_expected != _rg_before, "the pinned input must change under zero draws");',
    )
    after = lines(
        b'assert!(g_versions.to_vec() == _rg_expected, "Shuffle failed to update versions before Sort");',
        b'println!("' + SORT_MARKER + b'");',
    )
    runtime = frozen[SHUFFLE_LEAF]
    assert runtime.count(FRESH_DRAW) == 1
    exchange = {
        SORT_LEAF: src[:start + call.start()] + before + call[0] + after + src[start + call.end():],
        SHUFFLE_LEAF: runtime.replace(FRESH_DRAW, SCRIPTED_DRAW, 1),
    }
    for path, data in exchange.items():
        put(evidence / "witness-source" / "instrumented", Path(*path), data)
    record(evidence, "testsort-instrumentation.json", {
        "scope": "separate exact TestSort execution with scripted zero draws; not an unchanged Rust result",
        "original_call_sha256": sha(call[0]), "original_call_retained": True,
        "expected_permutation": "rotate actual versions left by one before original Sort",
        "unchanged_source_sha256": {"/".join(k): sha(frozen[k]) for k in exchange},
        "instrumented_source_sha256": {"/".join(k): sha(v) for k, v in exchange.items()},
    })
    return exchange


def rust_replay(work, evidence, archived, frozen, chain, aliases, names, profile, rust, direct, *,
                witness=None, instrumented=None):
    label = ("witness-" if witness is not None else "original-") + profile
    crate, target = work / f"crate-{label}", work / f"target-{label}"
    copy = frozen
    assert (instrumented is None) == (witness is None)
    if witness is not None:
        assert set(instrumented) == {SORT_LEAF, SHUFFLE_LEAF}
        copy = {**frozen, **instrumented,
                chain[0].parts: frozen[chain[0].parts] + WIT_EDGE, WIT_LEAF.parts: witness}
        chain = [*chain, WIT_LEAF]
        names = sorted([*names, WIT_NAME])
    archive_project(crate, copy)

    def stable():
        assert read_project(archived) == frozen and read_project(crate) == copy

    stable()
    flags = ["--release"] if profile == "release" else []
    try:
        _, log, _ = run(["cargo", "test", "--no-run", "--lib", "--locked", "--offline",
                         "--message-format=json", *flags], crate, rust | {"CARGO_TARGET_DIR": str(target)},
                        timeout=120, proof=evidence / f"{label}-build")
        exe, dep = linked_test(log, target, crate, profile, chain, aliases, copy)
        put(evidence, f"{label}.rustc-dep-info", dep)
        _, listed, err = run([exe, "--list", "--format", "terse"], work, direct, proof=evidence / f"{label}-list")
        assert not err and listed == "".join(f"{n}: test\n" for n in names).encode()
        mode_args = [] if witness is None else ["--exact", WIT_NAME]
        _, out, err = run([exe, "--nocapture", "--test-threads", "1", *mode_args], work, direct,
                          proof=evidence / f"{label}-runtime")
        assert not err
        if witness is None:
            assert b"9 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in out
            assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [n.encode() for n in names]
            assert WIT_MARKER not in out and SORT_MARKER not in out
        else:
            assert b"1 passed; 0 failed; 0 ignored; 0 measured; 9 filtered out" in out
            assert out.count(WIT_MARKER) == 1 and SORT_MARKER not in out
            [sort_name] = [n for n in names if n.endswith("::g_TestSort")]
            _, observed, sort_err = run(
                [exe, "--nocapture", "--test-threads", "1", "--exact", sort_name],
                work, direct, proof=evidence / f"{label}-testsort-runtime")
            assert not sort_err and observed.count(SORT_MARKER) == 1 and WIT_MARKER not in observed
            assert b"1 passed; 0 failed; 0 ignored; 0 measured; 9 filtered out" in observed
            record(evidence, f"{label}-testsort-receipt.json", {
                "scope": "scripted observation of original local before Sort, not original result",
                "executed": [sort_name], "stderr_bytes": len(sort_err),
                "executable_sha256": sha(exe.read_bytes()), "dependency_sha256": sha(dep),
                "instrumented_source_sha256": {"/".join(k): sha(copy[k]) for k in instrumented},
            })
        record(evidence, f"{label}-receipt.json", {
            "executed": names if witness is None else [WIT_NAME], "stderr_bytes": len(err),
            "executable_sha256": sha(exe.read_bytes()), "dependency_sha256": sha(dep),
            "compiled_source_sha256": {p.as_posix(): sha(copy[p.parts]) for p in chain},
            "scope": "all original units" if witness is None else "authored backing-exchange control only",
        })
    finally:
        stable()


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("compiler", type=Path)
    cli.add_argument("evidence", type=Path)
    ns = cli.parse_args()
    compiler = ns.compiler.resolve(strict=True)
    evidence = ns.evidence.absolute()
    evidence.mkdir(mode=0o700)
    repo = HERE.parents[1]
    env = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux",
                            GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOTOOLCHAIN="local",
                            GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2", LC_ALL="C")
    for k in ("GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG", "GOROOT"):
        env.pop(k, None)
    commit, tree, parents = checkout(repo, env)
    build = run(["go", "version", "-m", compiler], repo, env, proof=evidence / "compiler-build-info")[1]
    assert build.splitlines()[0].endswith(b": go1.26.3")
    assert b"\tbuild\tvcs.revision=" + commit.encode() + b"\n" in build and b"\tbuild\tvcs.modified=false\n" in build
    record(evidence, "provenance.json", {"checkout": commit, "tree": tree, "parents": parents,
           "compiler_sha256": sha(compiler.read_bytes()), "profile": PROFILE, "donor_commit": GO_COMMIT,
           "run_id": os.environ.get("GITHUB_RUN_ID"), "run_attempt": os.environ.get("GITHUB_RUN_ATTEMPT"),
           "donor_tree": GO_TREE, "authored_witness_sha256": WIT_SHA, "original_files": PINS,
           "original_unit_roots": sorted(ROOTS), "excluded_benchmark": BENCH, "fixed_cohort_credit": False})
    assert run(["go", "version"], repo, env, proof=evidence / "go-version")[1].strip() == b"go version go1.26.3 linux/amd64"
    sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], repo, env)[1].strip())) / "bin"
    rustc = sysroot / "rustc"
    version = run([rustc, "-vV"], repo, env, proof=evidence / "rust-version")[1]
    assert b"release: 1.93.1\n" in version and b"host: x86_64-unknown-linux-gnu\n" in version
    assert run([sysroot / "cargo", "--version"], repo, env, proof=evidence / "cargo-version")[1].split()[1] == b"1.93.1"

    objects = source_files(repo, env, evidence)
    witness = committed(repo, env, WIT, digest=WIT_SHA)
    put(evidence / "witness-source", WIT_LEAF.name, witness)
    put(evidence / "witness-source", "mount.lib.rs.txt", WIT_EDGE)

    with tempfile.TemporaryDirectory(prefix="rg-semver-") as directory:
        work = Path(directory).resolve(strict=True)
        tools, home, tmp = (work / n for n in ("tools", "home", "tmp"))
        for d in (tools, home, tmp):
            d.mkdir()
        for n in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            dest = sysroot / n if n in ("cargo", "rustc", "rustdoc") else Path(shutil.which(n)).resolve(strict=True)
            (tools / n).symlink_to(dest)
        assert shutil.which("go", path=str(tools)) is None
        direct = dict(PATH="", HOME=str(home), TMPDIR=str(tmp), LC_ALL="C")
        rust = direct | dict(PATH=str(tools), CARGO_HOME=str(home), CARGO_BUILD_JOBS="2",
                             CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true", RUSTFLAGS="-Awarnings")
        src, generated = work / "source", work / "generated"
        archive_project(src, objects)
        native_go(work, src, evidence, env, direct, objects)
        translate = [compiler, "translate", "--source", src, "--package", "./semver", "--tests", "unit-examples",
                     "--append-profile", PROFILE, "--rust-layout", "legacy", "--postprocess", "none"]
        run([*translate, "--out", generated], src, env, timeout=160, proof=evidence / "translate")
        frozen = read_project(generated)

        # The same original stock test graph really emits without auditing.
        # Audit mode cannot use the deliberately un-audited Shuffle adapter.
        assert SHUFFLE_LEAF in frozen
        refused = work / "audited-shuffle-refusal"
        status, stdout, stderr = run([*translate, "--stdlib-calls", "--out", refused],
                                     src, env, check=False, timeout=160, proof=evidence / "translate-audited")
        assert status == 2 and not stdout and not os.path.lexists(refused)
        [line] = stderr.splitlines()
        diagnostic = json.loads(line)
        assert diagnostic == {"code": "unsupported", "path": TEST, "line": 8, "column": 2,
                              "detail": "unsupported import math/rand"}
        record(evidence, "stdlib-call-audit-shuffle.json", {
            "request": "--stdlib-calls", "same_original_root": "TestSort",
            "original_source_sha256": sha(objects[tuple(Path(TEST).parts)]),
            "ordinary_shuffle_sha256": sha(frozen[SHUFFLE_LEAF]), "audit_exit": status,
            "output_created": False, "diagnostic": diagnostic,
        })
        archived = evidence / "generated-original"
        archive_project(archived, frozen)
        assert read_project(archived) == frozen
        record(evidence, "generated.sha256.json", {"/".join(k): sha(v) for k, v in frozen.items()})
        chain, aliases, names = chain_for(frozen)
        assert all(src.joinpath(*p).read_bytes() == b for p, b in objects.items())
        shutil.rmtree(src)
        shutil.rmtree(generated)
        for mode in ("debug", "release"):
            rust_replay(work, evidence, archived, frozen, chain, aliases, names, mode, rust, direct)
        instrumented = instrument_test_sort(frozen, evidence)
        for mode in ("debug", "release"):
            rust_replay(work, evidence, archived, frozen, chain, aliases, names, mode, rust, direct,
                        witness=witness, instrumented=instrumented)
        assert read_project(archived) == frozen
    record(evidence, "completed.json", {"original_roots": 9, "profiles": ["debug", "release"],
           "authored_exchange_witnesses_per_profile": 1, "instrumented_testsort_replays_per_profile": 1,
           "seeded_or_random_sequence_claim": False})


if __name__ == "__main__":
    main()
