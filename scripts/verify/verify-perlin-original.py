#!/usr/bin/env python3
"""Replay every unchanged unit and stdout Example in go-perlin v1.1.0."""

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
COMMIT = "c09db8e20d13dbf5e7b911e414baaf6beaca1e99"
TREE = "31c2ec1ccd0f9091643326a1e8925eeac06bfae0"
PACKAGE, TARGET = "github.com/aquilax/go-perlin", "."
EXTERNAL = PACKAGE + "_test [" + PACKAGE + ".test]"
PRODUCTION = "perlin.go"
UNIT, EXAMPLES = "perlin_test.go", "example_test.go"
PINS = {
    "perlin.go": ("03bdd5c7224008bed32d0838baecb7cd7eb76d18", 5655,
                        "a95ec0d330fac188e4ccc84380e4ce633f0db9c98e593c20f1ad92350ea9d997"),
    "perlin_test.go": ("a6930622866e9062603a1d6534dca2722b27f8e8", 1137,
                        "9fc1d9c996d2fb8a766f9b3c1270ee8f07eb710ee2570666745ba14d58628c54"),
    "example_test.go": ("9e6acf67ae7d8de552821c3127872c4bd7760128", 1313,
                        "b0f69ab0eab131f3db23344ecff989ed424e3397279f6bda68e28bb3efdd5e09"),
    "go.mod": ("0bbf05e331f8f67c32e4025fc6d7a5cb94e299b0", 45,
                        "f4153ef300e811a3d7c130026ff539e1cc3c1e42b0ef3eb5c28d1d4661888c6f"),
    "LICENSE": ("ec0c17e073e7a6aff0a70c439ba277b5e538d302", 1072,
                        "70ecfb853c66db42dd69e15f78745c2f09cc3cf2d4adfd7479c9f14f9fdeee7b"),
}
UNITS = {"Test_PerlinNoise1D": 11, "Test_PerlinNoise2D": 21, "Test_PerlinNoise3D": 31}
OUTPUTS = {"ExampleNewPerlinRandSource": (17, 3), "ExamplePerlin_Noise1D": (28, 3),
           "ExamplePerlin_Noise2D": (39, 4), "ExamplePerlin_Noise3D": (53, 8)}
BENCHMARKS = {"Benchmark_PerlinNoise1D": 41, "Benchmark_PerlinNoise2D": 48, "Benchmark_PerlinNoise3D": 54}
INVENTORY_ONLY = list(BENCHMARKS)
BENCHMARK_EXCLUSION = "benchmark workload excluded by --tests unit-examples"

HELPERS = {
    "audits/gojq-original/verify-baseline.py": "2399cfbf8e39bdf81ecbcccafe43657140028bd672f4c4304deac51e498fc83c",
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
    assert git("donor-revision", "rev-parse", "HEAD", "HEAD^{tree}").splitlines() == [
        COMMIT.encode("ascii"), TREE.encode("ascii")]
    git_rows = git("donor-source-tree", "ls-tree", "-rz", "HEAD").split(b"\0")
    assert git_rows[-1] == b""
    go_rows = []
    exact = {}
    for row in git_rows[:-1]:
        entry, name = row.split(b"\t", 1)
        name = name.decode("ascii")
        assert name not in exact
        exact[name] = entry
        if name.endswith(".go"):
            go_rows.append(name)
    assert sorted(go_rows) == sorted((PRODUCTION, UNIT, EXAMPLES))
    assert "go.sum" not in exact
    inputs = {}
    for number, (name, (blob, size, check)) in enumerate(PINS.items()):
        assert exact[name] == f"100644 blob {blob}".encode("ascii")
        data = git(f"donor-blob-{number}", "cat-file", "blob", blob)
        assert len(data) == size and sha(data) == check, name
        inputs[name] = data
        put(source, name, data)
        put(out, "original/" + name, data)
    assert inputs["go.mod"] == b"module github.com/aquilax/go-perlin\n\ngo 1.13\n"
    assert re.findall(rb"(?m)^func (Test_\w+)\(t \*testing\.T\)", inputs[UNIT]) == [
        k.encode("ascii") for k in UNITS]
    assert re.findall(rb"(?m)^func (Benchmark_\w+)\(b \*testing\.B\)", inputs[UNIT]) == [
        k.encode("ascii") for k in INVENTORY_ONLY]
    assert re.findall(rb"(?m)^func (Example\w+)\(\)", inputs[EXAMPLES]) == [
        k.encode("ascii") for k in OUTPUTS]
    assert not any(re.search(rb"(?m)^func (?:Fuzz|TestMain)", inputs[name]) for name in (UNIT, EXAMPLES))
    lines = inputs[EXAMPLES].splitlines()
    wanted = {}
    for name, (line, count) in OUTPUTS.items():
        assert lines[line-1].startswith(f"func {name}()".encode("ascii"))
        start = lines.index(b"\t// Output:", line) + 1
        rows = lines[start:start + count]
        assert len(rows) == count and all(re.fullmatch(rb"\t// [0-9;.-]+", row) for row in rows)
        assert lines[start+count] == b"}"
        wanted[name] = b"".join(row[4:] + b"\n" for row in rows)
        put(out, "stock-golden/" + name + ".stdout", wanted[name])
    assert sum(len(s.splitlines()) for s in wanted.values()) == 18
    assert sum(not s.endswith(b";0.0000") for v in wanted.values() for s in v.splitlines()) == 14
    record(out, "source-pins.json", {
        name: {"git_blob": blob, "sha256": check, "bytes": size}
        for name, (blob, size, check) in PINS.items()})
    return inputs, wanted


def native_suite(run, work, clean, source, direct, out):
    pkg = json.loads(run("go-package", ["go", "list", "-mod=readonly", "-json", TARGET]))
    assert pkg["ImportPath"] == PACKAGE and pkg["Module"]["Path"] == PACKAGE
    assert (pkg["Module"]["Dir"], pkg["Module"]["GoVersion"]) == (str(source), "1.13")
    assert pkg["GoFiles"] == [PRODUCTION] and pkg["TestGoFiles"] == [UNIT] and pkg["XTestGoFiles"] == [EXAMPLES]
    assert pkg["Imports"] == ["math", "math/rand"] and pkg["TestImports"] == ["testing"]
    assert sorted(pkg["XTestImports"]) == sorted(("fmt", PACKAGE, "math/rand"))
    assert not any(pkg.get(k) for k in ("CgoFiles", "IgnoredGoFiles", "SFiles", "CFiles", "SysoFiles", "EmbedFiles"))
    exe = work / "perlin-native"
    run("go-build", ["go", "test", "-c", "-p=2", "-mod=readonly", "-buildvcs=false", "-o", exe, TARGET],
        timeout=150)
    assert exe.is_file() and exe.resolve(strict=True) == exe and not exe.is_symlink()
    names = {name.encode("ascii") for name in list(UNITS) + list(OUTPUTS)}
    listing = run("go-list", [exe, "-test.list", "."], clean, direct).splitlines()
    assert len(listing) == len(set(listing)) == 10
    assert set(listing) == names | {b.encode("ascii") for b in INVENTORY_ONLY}
    actual = run("go-original", [exe, "-test.v", "-test.count=1", "-test.parallel=1"], clean, direct)
    ran = re.findall(rb"(?m)^=== RUN   (\S+)$", actual)
    passed = re.findall(rb"(?m)^--- PASS: (\S+) \(", actual)
    assert set(ran) == set(passed) == names and len(ran) == len(passed) == 7
    assert actual.splitlines()[-1:] == [b"PASS"] and b"--- SKIP:" not in actual
    record(out, "go-complete.json", {"passed": [n.decode("ascii") for n in passed],
           "inventory_only_benchmarks": INVENTORY_ONLY, "binary_sha256": digest(exe),
           "example_output_rows": 18, "native_stdout_checked_by_authentic_testing_harness": True})
    exe.unlink()


def linked_inputs(frozen, wanted):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    rng = json.loads(frozen[("go2rust-legacy-rand-profile.json",)])
    floating = json.loads(frozen[("go2rust-float-profile.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    assert manifest["test_only_packages"] == [EXTERNAL]
    assert (selection["schema"], selection["mode"], selection["package"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE)
    expected = {(n, line, "unit", UNIT, PACKAGE, True) for n, line in UNITS.items()} | {
        (n, line, "example", EXAMPLES, EXTERNAL, True) for n, (line, _) in OUTPUTS.items()}
    expected |= {(n, line, "benchmark", UNIT, PACKAGE, False) for n, line in BENCHMARKS.items()}
    assert all(type(r["selected"]) is bool for r in selection["roots"])
    assert {(r["name"], r["line"], r["kind"], r["go"], r["package"], r["selected"])
            for r in selection["roots"]} == expected and len(selection["roots"]) == len(expected)
    assert all(r.get("reason") == (BENCHMARK_EXCLUSION if r["kind"] == "benchmark" else None)
               for r in selection["roots"])
    assert rng["source"] == "Go 1.26.3 math/rand NewSource"
    assert "direct fresh stock Source" in rng["scope"] and "Int31 uses one seeded draw" in rng["scope"]
    assert rng["source_sha256"] == {
        "rng.go": "e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab",
        "rand.go": "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39",
    }
    assert floating["go_profile"] == "go1.26.3-linux-amd64-v1"
    assert {"float64 to int32", "builtin int32 to float64"} <= set(floating["numeric_casts"])
    for name, check in GO_LICENSES.items():
        assert sha(frozen[(name,)]) == check, name
    maps = {r["go"]: r for r in manifest["files"]}
    assert set(maps) == {PRODUCTION, UNIT, EXAMPLES} and len(manifest["files"]) == 3
    required = [Path(p) for p in ("src/lib.rs", "src/go_legacy_rand.rs", "src/go_example.rs",
                                  "src/go_ptr.rs", "src/go_slice.rs", "src/go_string.rs")]
    entry = frozen[required[0].parts].splitlines()
    run_names, aliases = {}, {}
    for path, pkg, role, names in (
        (PRODUCTION, PACKAGE, "production", ()),
        (UNIT, PACKAGE, "test", tuple(UNITS)),
        (EXAMPLES, EXTERNAL, "test", tuple(OUTPUTS)),
    ):
        group = "p_" + sha(pkg.encode("ascii"))[:16]
        member = "f_" + sha(path.encode("ascii"))[:16]
        facade = Path("src/groups", group, "mod.rs")
        leaf = Path("src/ported", path.removesuffix(".go") + ".rs")
        row = maps[path]
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            pkg, role, PINS[path][2], leaf.as_posix())
        test_gate = "#[cfg(test)] " if role == "test" else ""
        group_gate = "#[cfg(test)] " if pkg == EXTERNAL else ""
        assert entry.count(f'{group_gate}#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1
        relative = "../../" + leaf.relative_to("src").as_posix()
        assert frozen[facade.parts].splitlines().count(f'{test_gate}#[path="{relative}"] mod {member};'.encode()) == 1
        aliases[(facade.parent / relative).as_posix()] = leaf
        required.extend(p for p in (facade, leaf) if p not in required)
        raw = frozen[leaf.parts]
        if names:
            assert sorted(re.findall(rb"(?m)^#\[test\]\nfn g_(\w+)\(\) \{", raw)) == sorted(
                name.encode("ascii") for name in names)
            run_names.update({name: f"{group}::{member}::g_{name}" for name in names})
        if path == PRODUCTION:
            assert raw.count(b".uint32() >> 1u32") == 4 and raw.count(b".float_row_address(") == 2
            assert b".shared_view()" in raw and b"FloatArrayRow<2>" in raw and b"FloatArrayRow<3>" in raw
            assert b"pub(crate) fn g_NewPerlinRandSource(" in raw
        if path == EXAMPLES:
            assert raw.count(b"crate::go_example::run(") == 4 and b"crate::go_legacy_rand::Seeded::new(" in raw
            # The authentic stdout file retains its ending LF. Go's Example
            # model trims boundary whitespace before embedding the expectation.
            # This pinned ASCII numeric grammar has only that one boundary LF;
            # preserve all other bytes (including internal line endings).
            for golden in wanted.values():
                assert golden.isascii() and golden.endswith(b"\n") and golden.strip() == golden[:-1]
                embedded = golden.removesuffix(b"\n")
                assert (b"&[" + b"".join(str(n).encode("ascii") + b"," for n in embedded) + b"]") in raw
    assert b"pub(crate) struct FloatArrayRow" in frozen[("src", "go_slice.rs")]
    assert b"pub(crate) struct Seeded" in frozen[("src", "go_legacy_rand.rs")]
    assert len(run_names) == 7
    return required, aliases, run_names


def qualify(opt):
    out = opt.evidence.absolute()
    out.mkdir(mode=0o700)
    out = out.resolve(strict=True)
    state = {"phase": "provenance", "scope": "all unchanged go-perlin v1.1.0 units and stdout examples",
             "donor": COMMIT, "donor_tree": TREE, "profile": "stock Go1.26.3/Linux amd64 v1",
             "unit_roots": list(UNITS), "example_roots_and_golden_rows": {k: n for k, (_, n) in OUTPUTS.items()},
             "inventory_only_benchmarks": INVENTORY_ONLY}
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

        with tempfile.TemporaryDirectory(prefix="rg-original-perlin-") as tmp:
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

            inputs, wanted = original_sources(source, out, git)

            def unchanged():
                assert {name: (source / name).read_bytes() for name in inputs} == inputs
                assert digest(compiler) == opt.compiler_sha256

            state["phase"] = "native-original-package"
            native_suite(run, work, clean, source, direct, out)
            unchanged()
            state["native_roots"] = list(UNITS) + list(OUTPUTS)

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
            required, aliases, run_names = linked_inputs(frozen, wanted)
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
                    rule = dep.decode("utf-8").splitlines()[0].split(": ", 1)
                    assert len(rule) == 2
                    physical = []
                    for raw in rule[1].split():
                        p = aliases.get(raw, Path(raw))
                        assert not p.is_absolute() and ".." not in p.parts and p.suffix == ".rs"
                        assert (raw in aliases or p.as_posix() == raw) and p.parts in frozen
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
                        rows[name] = len(wanted[name].splitlines()) if name in wanted else None
                    state["rust"][profile] = {"units_and_example_golden_rows": rows,
                                              "executable_sha256": digest(exe), "dependency_sha256": sha(dep),
                                              "required_sha256": {p.as_posix(): sha(frozen[p.parts]) for p in required},
                                              "all_linked_rust_sources": len(physical)}
                finally:
                    assert read_project(crate) == read_project(archive) == frozen and not source.exists()
        assert digest(compiler) == opt.compiler_sha256
        state["phase"] = "all-seven-original-roots-pass"
        print(json.dumps(state, sort_keys=True))
    finally:
        record(out, "status.json", state)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("Perlin qualification requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ("donor", "compiler", "evidence", "rust-bin"):
        parser.add_argument("--" + key, type=Path, required=True)
    parser.add_argument("--compiler-sha256", required=True)
    qualify(parser.parse_args())
