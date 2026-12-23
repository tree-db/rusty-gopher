#!/usr/bin/env python3
"""Replay all unchanged Kubernetes utils/integer units under the pinned Go/Rust profile."""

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
COMMIT = "18e509b52bc851d6169db17631e99453021dea21"
TREE = "2add02aad81b860020fddd65676a661f2318adf9"
PACKAGE_TREE = "db6c415fc15e895c5af6e360df13e49f160f9a08"
# Kubernetes v1.31.0 vendors this identical integer.go at this exact module version.
MODULE, REL = "k8s.io/utils", "integer"
PACKAGE, TARGET = MODULE + "/" + REL, "./" + REL
PRODUCTION, TEST = REL + "/integer.go", REL + "/integer_test.go"
PINS = {
    "go.mod": ("c43366fcebf769795547f8b9d177c9b731cb85b0", 153,
                  "f071dd79b5746ef7202f3fa2733172a06797daf1dc11ca38326c213a22e98fb1"),
    "go.sum": ("6b8e4dbd38dc9839642ddc40338396d86540b17d", 485,
                  "a3b1f00d54864b2e68f176d459cc3a4c9a82a5dc173dd141845310b212605169"),
    "LICENSE": ("d645695673349e3947e8e5ae42332d0ac3164cd7", 11358,
                  "cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30"),
    "integer/integer.go": ("e0811e8344c521c6dc28974c31c08d78eaae951f", 1474,
                  "aae4e6014bab1f2c9ad11873b608cfe79ba528ea4d1f152d64c393368a37bc06"),
    "integer/integer_test.go": ("f2988ead4a5b25312294b059341c88285c8b118e", 4449,
                  "6b57d0972e6f1b99a4c37569fb048e7d4462d8532df2ef60c3b1b2f273d9980d"),
}
CASES = {
    "TestIntMax": (21, 4),
    "TestIntMin": (52, 4),
    "TestInt32Max": (83, 4),
    "TestInt32Min": (114, 4),
    "TestInt64Max": (145, 4),
    "TestInt64Min": (176, 4),
    "TestRoundToInt32": (207, 7),
}
HELPERS = {
    "audits/gojq-original/verify-baseline.py": "3aa796313d3f1d427a34706dba8b02bcf7817bf35a276be9ef69c3b459691f93",
    "scripts/verify/verify-mds-original-value.py": "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "scripts/verify/verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "scripts/verify/verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
    "scripts/verify/verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
}
HEAP = "go1.26.3-linux-amd64-v1-heap"
ROUND = "3b9ceca8256536db3826eb5fde8b074ad0c75a969524ed1d0fe7dabbb92ce36f"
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
    assert git("donor-revision", "rev-parse", "HEAD", "HEAD^{tree}", "HEAD:" + REL).splitlines() == [
        x.encode("ascii") for x in (COMMIT, TREE, PACKAGE_TREE)]
    assert git("donor-package-tree", "ls-tree", "-rz", "HEAD", "--", REL) == b"".join(
        f"100644 blob {PINS[name][0]}\t{name}\0".encode("ascii") for name in (PRODUCTION, TEST))
    rows = git("donor-file-pins", "ls-tree", "-z", "HEAD", "--", "LICENSE", "go.mod", "go.sum")
    assert rows == b"".join(f"100644 blob {PINS[name][0]}\t{name}\0".encode("ascii")
                           for name in ("LICENSE", "go.mod", "go.sum"))
    inputs = {}
    for number, (name, (blob, size, check)) in enumerate(PINS.items()):
        data = git(f"donor-blob-{number}", "cat-file", "blob", blob)
        assert len(data) == size and sha(data) == check, name
        inputs[name] = data
        put(source, name, data)
        put(out, "original/" + name, data)
    assert b"\ngo 1.18\n" in inputs["go.mod"]
    assert re.findall(rb"(?m)^func (Test\w+)\(t \*testing\.T\)", inputs[TEST]) == [
        name.encode("ascii") for name in CASES]
    assert not re.search(rb"(?m)^func (?:Example|Benchmark|Fuzz|TestMain)", inputs[TEST])
    record(out, "source-pins.json", {
        name: {"git_blob": blob, "sha256": check, "bytes": size}
        for name, (blob, size, check) in PINS.items()})
    return inputs


def sequence(name):
    return [f"executing scenario {i}".encode("ascii") for i in range(CASES[name][1])]


def native_suite(run, work, clean, source, direct, out):
    pkg = json.loads(run("go-package", ["go", "list", "-mod=readonly", "-json", TARGET]))
    assert pkg["ImportPath"] == PACKAGE and pkg["Module"]["Path"] == MODULE
    assert pkg["Module"]["Dir"] == str(source) and pkg["Module"]["GoVersion"] == "1.18"
    assert pkg["GoFiles"] == ["integer.go"] and pkg["TestGoFiles"] == ["integer_test.go"]
    assert pkg["Imports"] == ["math"] and pkg["TestImports"] == ["testing"]
    assert not any(pkg.get(k) for k in (
        "XTestGoFiles", "CgoFiles", "IgnoredGoFiles", "SFiles", "CFiles", "SysoFiles", "EmbedFiles"))
    exe = work / "integer-native"
    run("go-build", ["go", "test", "-c", "-p=2", "-mod=readonly", "-buildvcs=false",
                     "-gcflags=all=-d=variablemakethreshold=0", "-o", exe, TARGET], timeout=150)
    assert exe.is_file() and exe.resolve(strict=True) == exe and not exe.is_symlink()
    listing = run("go-list", [exe, "-test.list", "."], clean, direct)
    assert sorted(listing.splitlines()) == sorted(name.encode("ascii") for name in CASES)
    observed = run("go-original", [exe, "-test.v", "-test.count=1", "-test.parallel=1"], clean, direct)
    names = {name.encode("ascii") for name in CASES}
    assert set(re.findall(rb"(?m)^=== RUN   (\S+)$", observed)) == names
    assert set(re.findall(rb"(?m)^--- PASS: (\S+) \(", observed)) == names
    assert observed.splitlines()[-1:] == [b"PASS"] and b"--- SKIP:" not in observed
    blocks = re.split(rb"(?m)^=== RUN   (\S+)\n", observed)[1:]
    assert len(blocks) == 2 * len(CASES)
    for case, report in zip(blocks[::2], blocks[1::2]):
        assert re.findall(rb"(?m)^\s+integer_test\.go:\d+: (executing scenario \d+)$", report) == sequence(
            case.decode("ascii"))
    record(out, "native.json", {"executable_sha256": digest(exe), "roots": CASES,
                                "rows": sum(n for _, n in CASES.values())})
    exe.unlink()


def linked_inputs(frozen):
    manifest, selection, profile = (json.loads(frozen[(name,)]) for name in (
        "go2rust-manifest.json", "go2rust-test-selection.json", "go2rust-float-profile.json"))
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    assert (selection["schema"], selection["mode"], selection["package"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE)
    assert sorted((r["name"], r["line"], r["kind"], r["go"], r["package"], r["selected"])
                  for r in selection["roots"]) == sorted(
        (name, line, "unit", TEST, PACKAGE, True) for name, (line, _) in CASES.items())
    assert profile["go_profile"] == "go1.26.3-linux-amd64-v1" and not profile.get("test_only")
    assert "math.Round" in profile["adapters"] and "float64 to int32" in profile["numeric_casts"]
    assert not profile.get("host_trig_not_go_bit_identical")
    # This independently implemented rounding kernel is not copied Go code.
    # An external-module crate need not emit stock source notices, but never
    # label a partial or mismatched generated notice pair as authentic.
    emitted_notices = {(name,) for name in GO_LICENSES} & frozen.keys()
    assert not emitted_notices or emitted_notices == {(name,) for name in GO_LICENSES}
    for (name,) in emitted_notices:
        assert sha(frozen[(name,)]) == GO_LICENSES[name], name
    assert sha(frozen[("src", "go_native_rounding.rs")]) == ROUND
    mapping = {r["go"]: r for r in manifest["files"]}
    assert set(mapping) == {PRODUCTION, TEST} and len(manifest["files"]) == 2
    group = "p_" + sha(PACKAGE.encode("ascii"))[:16]
    entry, facade = Path("src/lib.rs"), Path("src/groups", group, "mod.rs")
    assert frozen[entry.parts].splitlines().count(f'#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1
    assert frozen[entry.parts].splitlines().count(b"mod go_native_rounding;") == 1
    required = [entry, facade, Path("src/go_native_rounding.rs")]
    aliases, run_names = {}, {}
    for name, role in ((PRODUCTION, "production"), (TEST, "test")):
        leaf = Path("src", "ported", name.removesuffix(".go") + ".rs")
        member = "f_" + sha(name.encode("ascii"))[:16]
        row = mapping[name]
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            PACKAGE, role, PINS[name][2], leaf.as_posix())
        prefix = "" if role == "production" else "#[cfg(test)] "
        relative = "../../" + leaf.relative_to("src").as_posix()
        assert frozen[facade.parts].splitlines().count(f'{prefix}#[path="{relative}"] mod {member};'.encode()) == 1
        aliases[(facade.parent / relative).as_posix()] = leaf
        required.append(leaf)
        raw = frozen[leaf.parts]
        if role == "production":
            assert raw.count(b"crate::go_native_rounding::round(") == 1 and b"i32::MIN" in raw
        else:
            assert sorted(re.findall(rb"(?m)^#\[test\]\nfn g_(Test\w+)\(\) \{", raw)) == sorted(
                name.encode("ascii") for name in CASES)
            run_names = {name: f"{group}::{member}::g_{name}" for name in CASES}
    return required, aliases, run_names


def qualify(opt):
    out = opt.evidence.absolute()
    out.mkdir(mode=0o700)
    out = out.resolve(strict=True)
    state = {"phase": "provenance", "scope": "all unchanged k8s.io/utils/integer units",
             "donor": COMMIT, "donor_tree": TREE, "package_tree": PACKAGE_TREE,
             "profile": HEAP, "roots": CASES}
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

        with tempfile.TemporaryDirectory(prefix="rg-original-k8s-integer-") as tmp:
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
            state["native_roots"] = list(CASES)

            state["phase"] = "translate-intact-package"
            generated = work / "generated"
            run("translate", [compiler, "translate", "--source", source, "--package", TARGET, "--tests",
                              "unit-examples", "--append-profile", HEAP, "--rust-layout", "legacy",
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
                        assert log.splitlines() == sequence(name)
                        rows[name] = len(log.splitlines())
                    state["rust"][profile] = {"roots_and_logged_rows": rows,
                                              "executable_sha256": digest(exe), "dependency_sha256": sha(dep),
                                              "required_sha256": {p.as_posix(): sha(frozen[p.parts]) for p in required}}
                finally:
                    assert read_project(crate) == read_project(archive) == frozen and not source.exists()
        assert digest(compiler) == opt.compiler_sha256
        state["phase"] = "all-original-units-pass"
        print(json.dumps(state, sort_keys=True))
    finally:
        record(out, "status.json", state)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("Kubernetes integer qualification requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ("donor", "compiler", "evidence", "rust-bin"):
        parser.add_argument("--" + key, type=Path, required=True)
    parser.add_argument("--compiler-sha256", required=True)
    qualify(parser.parse_args())
