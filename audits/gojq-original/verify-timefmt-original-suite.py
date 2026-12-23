#!/usr/bin/env python3
"""Qualify all original Timefmt v0.1.6 roots in a pinned TZ=UTC profile."""

import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile

ROOT = Path(__file__).resolve().parents[2]
COMMIT = "4a9e7d87eb34077aae0d4c6bfff48bb591f37425"
TREE = "53553612926520bda8b05ae3d73b9cbc839d61ca"
PACKAGE = "github.com/itchyny/timefmt-go"
EXTERNAL = PACKAGE + "_test [" + PACKAGE + ".test]"
ROWS = {"TestFormat": 123, "TestParse": 230}
ROOTS = {
    "ExampleAppendFormat": ("format_test.go", "example"),
    "ExampleFormat": ("format_test.go", "example"),
    "ExampleParse": ("parse_test.go", "example"),
    "ExampleParseInLocation": ("parse_test.go", "example"),
    "TestAppendFormat": ("format_test.go", "unit"),
    "TestFormat": ("format_test.go", "unit"),
    "TestParse": ("parse_test.go", "unit"),
}
PRODUCTION = {"format.go", "parse.go", "timefmt.go"}
TESTS = {"diff_test.go", "format_test.go", "parse_test.go"}
HEAP = "go1.26.3-linux-amd64-v1-heap"
PROOF_INPUTS = PRODUCTION | TESTS | {"go.mod", "go.sum", "LICENSE"}
PINS = {
    ".github/workflows/ci.yaml": "d4ce751c68e4fa80b5342e4be693fdd747b44245",
    "CHANGELOG.md": "d863ac3bead2f596d3a7476e341b594cbb09e2aa",
    "LICENSE": "84d6cb03391546cddeff27c524d78741138981fe",
    "Makefile": "a87cb28644146472da357d90603c16e338cea552",
    "README.md": "9c028c746a5c94eaea9c7b0a1fc9bb21fe987b20",
    "diff_test.go": "b4206fce417ef065b95051454c24f0b75025767f",
    "format.go": "b38202dff0a9c2e7e1440866f44722b73ed0bbc0",
    "format_test.go": "452fe9d13562b6cd02962b3d24203aff6c4d8c05",
    "go.mod": "fb842af801fa34f30772a815b2b39865ff4dd679",
    "go.sum": "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391",
    "parse.go": "26ae0f0c25374e9b00d6bcf8df82990afb320bce",
    "parse_test.go": "4ecb5f8157a485e82d934cd39afca8ba460c5279",
    "timefmt.go": "45bf6ae9031fd3556bcfbc95d881bb6d4506f6c1",
}
HELPERS = {
    "audits/gojq-original/verify-baseline.py": "a7490032da7026be943240d8864f299eda133e985040b8c5476c2abd4e82b50a",
    "scripts/verify/verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "scripts/verify/verify-stock-closed-fixed-location.py": "be2907e835a370e030bb1b4fd7c1839332f36f2761b661d429e77feccb9eb8c1",
    "scripts/verify/verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "scripts/verify/verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
}
GO_LICENSES = {
    "LICENSE-Go": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def digest(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def put(root, name, raw):
    p = root / name
    p.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with p.open("xb") as f:
        f.write(raw)


def record(root, name, value):
    put(root, name, (json.dumps(value, indent=2, sort_keys=True) + "\n").encode("ascii"))


def native_children(raw):
    events = [json.loads(line) for line in raw.splitlines()]
    for row in events:
        assert row.get("Package", row.get("ImportPath")) == PACKAGE, row
        assert row["Action"] not in {"fail", "skip", "build-fail"}, row
    run = [e["Test"] for e in events if e["Action"] == "run" and "Test" in e]
    ok = [e["Test"] for e in events if e["Action"] == "pass" and "Test" in e]
    assert Counter(run) == Counter(ok) and len(run) == len(set(run))
    assert set(n for n in run if "/" not in n) == set(ROOTS)
    assert len(run) == len(ROOTS) + sum(ROWS.values())
    assert [e["Action"] for e in events if "Test" not in e and e["Action"] == "pass"] == ["pass"]
    found = {}
    for root, count in ROWS.items():
        rows = [n for n in run if n.startswith(root + "/")]
        assert len(rows) == count
        found[root] = rows
    return found


def canonical_children(root, raw_rows):
    # The exact unchanged testcase literals and numeric/name operations use
    # ASCII. Refuse a wider character domain, not a Python Unicode guess.
    # Testing's pure ASCII rewrite/dedup rules are pinned in match.go below.
    names = Counter()
    result = []
    for frame in raw_rows:
        name = frame.decode("ascii")
        pretty = ""
        for char in name:
            if char in " \t\n\v\f\r":
                pretty += "_"
            elif char in "\a\b":
                pretty += "\\" + {"\a": "a", "\b": "b"}[char]
            elif ord(char) < 32 or ord(char) == 127:
                pretty += f"\\x{ord(char):02x}"
            else:
                pretty += char
        base = root + "/" + pretty
        while True:
            prior = names[base]
            names[base] += 1
            if prior == 0 and pretty:
                prefix, marker, suffix = base.rpartition("#")
                padded = len(suffix) >= 2 and (len(suffix) == 2 or not suffix.startswith("0"))
                if (marker and padded and (suffix != "00" or prefix.endswith("/")) and
                        re.fullmatch(r"\+?\d+|-[0]+", suffix)):
                    n = int(suffix)
                    if 0 <= n <= 2147483647 and n < names[prefix]:
                        continue
                result.append(base)
                break
            candidate = f"{base}#{prior:02d}"
            if names[candidate] == 0:
                result.append(candidate)
                break
    return result


def compiled_sources(frozen, inputs):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    profile = json.loads(frozen[("go2rust-wall-calendar-profile.json",)])
    assert profile["Profile"] == "closed-wall-calendar-utc" and profile["Local"] == "TZ=UTC"
    fixtures = json.loads(frozen[("go2rust-wall-calendar-fixtures.json",)])
    assert sorted((x["Package"], x["Rows"]) for x in fixtures) == [(EXTERNAL, 123), (EXTERNAL, 230)]
    assert manifest["schema"] == "go2rust-manifest/v1" and selection["mode"] == "unit-examples"
    assert manifest["test_only_packages"] == [EXTERNAL]
    assert {r["name"]: (r["go"], r["kind"]) for r in selection["roots"] if r["selected"]} == ROOTS
    assert len(selection["roots"]) == len(ROOTS) and all(r["selected"] for r in selection["roots"])
    rows = {r["go"]: r for r in manifest["files"]}
    assert set(rows) == PRODUCTION | TESTS and len(manifest["files"]) == len(rows)
    required = {"src/lib.rs", "src/go_wall_calendar.rs", "src/go_subtest.rs", "src/go_string.rs",
                "src/go_example.rs", "src/go_io.rs", "src/go_error.rs"}
    aliases = {}
    rust_roots = {}
    entry = frozen[("src", "lib.rs")]
    assert b"GO2RUST_SUBTEST_PASS_V1" in frozen[("src", "go_subtest.rs")]
    assert b"fn add_date" in frozen[("src", "go_wall_calendar.rs")]
    for path, row in rows.items():
        pkg, role = (EXTERNAL, "test") if path in TESTS else (PACKAGE, "production")
        leaf = Path("src", "ported", path.removesuffix(".go") + ".rs")
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            pkg, role, sha(inputs[path]), leaf.as_posix())
        group = "p_" + sha(pkg.encode())[:16]
        member = "f_" + sha(path.encode())[:16]
        facade = Path("src", "groups", group, "mod.rs")
        gate = "#[cfg(test)] " if role == "test" else ""
        rel = leaf.relative_to("src").as_posix()
        assert f'{gate}#[path="groups/{group}/mod.rs"] pub mod {group};'.encode() in entry.splitlines()
        assert f'{gate}#[path="../../{rel}"] mod {member};'.encode() in frozen[facade.parts].splitlines()
        aliases[f"src/groups/{group}/../../{rel}"] = leaf.as_posix()
        rendered = frozen[leaf.parts]
        for name, (source, _) in ROOTS.items():
            if source == path:
                assert f"fn g_{name}()".encode() in rendered
                rust_roots[name] = f"{group}::{member}::g_{name}"
        required.update((facade.as_posix(), leaf.as_posix()))
    assert len(rust_roots) == len(ROOTS)
    for path, pin in GO_LICENSES.items():
        assert sha(frozen[(path,)]) == pin
    return rust_roots, required, aliases


def run_all(opt):
    out = opt.evidence.absolute()
    out.mkdir(mode=0o700)
    out = out.resolve(strict=True)
    state = {"phase": "provenance", "scope": "unchanged complete Timefmt v0.1.6, pinned UTC-local and heap profile",
             "commit": COMMIT, "tree": TREE, "roots": ROOTS, "measured_children": {}}
    try:
        for path, pin in HELPERS.items():
            assert digest(ROOT / path) == pin, path
        command = runpy.run_path(str(ROOT / "audits/gojq-original/verify-baseline.py"))["command"]
        common = runpy.run_path(str(ROOT / "scripts/verify/verify-gbe-original-builtins.py"))
        calendar = runpy.run_path(str(ROOT / "scripts/verify/verify-stock-closed-fixed-location.py"))
        dep = runpy.run_path(str(ROOT / "scripts/verify/verify-stock-slices-index.py"))["regular_dep_info"]
        read_project, archive_project = common["readable_project_files"], common["archive_readable_project"]
        tool = opt.compiler.resolve(strict=True)
        assert tool.is_file() and os.access(tool, os.X_OK) and digest(tool) == opt.compiler_sha256
        state["compiler_sha256"] = opt.compiler_sha256
        with tempfile.TemporaryDirectory(prefix="rg-timefmt-complete-") as tmp:
            work = Path(tmp).resolve()
            for path in ("source", "tools", "home", "tmp", "go-cache", "mod-cache", "direct"):
                (work / path).mkdir(mode=0o700)
            src, direct_cwd = work / "source", work / "direct"
            base = {"HOME": str(work / "home"), "TMPDIR": str(work / "tmp"), "LC_ALL": "C", "TZ": "UTC"}
            go = base | dict(PATH=os.environ["PATH"], GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                             GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", GOVCS="*:off",
                             GOTELEMETRY="off", CGO_ENABLED="0", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
                             GOCACHE=str(work / "go-cache"), GOMODCACHE=str(work / "mod-cache"), GOMAXPROCS="2")
            direct = base | {"PATH": ""}
            scratch, evidence = work / "process-output", out / "commands"
            scratch.mkdir(mode=0o700)
            evidence.mkdir(mode=0o700)

            def run(label, argv, cwd=src, env=go, *, timeout=90, cap=512 * 1024, quiet=True):
                status, stdout, stderr = command(label, argv, cwd, env, scratch, evidence, limit=cap, timeout=timeout)
                assert status == 0 and (not quiet or not stderr), (label, status)
                return stdout, stderr

            assert run("go-version", ["go", "version"])[0] == b"go version go1.26.3 linux/amd64\n"
            goroot = Path(run("goroot", ["go", "env", "GOROOT"])[0].decode().strip())
            assert digest(goroot / "src/testing/match.go") == "f28418759ed48c72821b5ecc3700041b74151108557618f50d355ea98a1bbebe"
            commit, tree = run("compiler-revision", ["git", "--no-replace-objects", "show", "-s",
                               "--format=%H%n%T", "HEAD"], cwd=ROOT)[0].decode().splitlines()
            if os.environ.get("GITHUB_ACTIONS") == "true":
                assert commit == os.environ["GITHUB_SHA"]
            state["compiler_commit"], state["compiler_tree"] = commit, tree
            donor = opt.donor.resolve(strict=True)

            def git(label, *args):
                return run("donor-" + label, ["git", "--no-replace-objects", *args],
                           cwd=donor, timeout=12, cap=96 * 1024)[0]

            assert git("revision", "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines() == [COMMIT, TREE]
            tree_rows = b"".join(f"100644 blob {sha}\t{path}\0".encode("ascii") for path, sha in sorted(PINS.items()))
            assert git("tree", "ls-tree", "-rz", "HEAD") == tree_rows
            inputs = {}
            for name, oid in sorted(PINS.items()):
                # Authenticate the actual checkout bytes, without turning each
                # input into its own archived stream.
                source = donor / name
                assert source.resolve(strict=True) == source and source.is_file() and source.stat().st_nlink == 1
                assert source.stat().st_size <= 64 * 1024
                raw = source.read_bytes()
                assert hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest() == oid
                inputs[name] = raw
                put(src, name, raw)
                if name in PROOF_INPUTS:
                    put(out, "original/" + name, raw)
            assert b"\ngo 1.20\n" in inputs["go.mod"] and inputs["go.sum"] == b""
            record(out, "source-pins.json", {path: {"git_blob": PINS[path], "sha256": sha(data), "bytes": len(data)}
                                           for path, data in inputs.items()})

            def unchanged():
                assert {name: (src / name).read_bytes() for name in inputs} == inputs
                assert digest(tool) == opt.compiler_sha256

            state["phase"] = "native-original-package"
            mod = json.loads(run("go-module", ["go", "list", "-m", "-mod=readonly", "-json"])[0])
            assert mod["Main"] and mod["Path"] == PACKAGE and mod["GoVersion"] == "1.20"
            pkg = json.loads(run("go-package", ["go", "list", "-mod=readonly", "-json", "."])[0])
            assert pkg["ImportPath"] == PACKAGE and set(pkg["GoFiles"]) == PRODUCTION
            assert set(pkg.get("XTestGoFiles", [])) == TESTS and not pkg.get("TestGoFiles")
            assert not any(pkg.get(k) for k in ("CgoFiles", "SFiles", "CFiles", "SysoFiles"))
            native, _ = run("go-original", ["go", "test", "-p=2", "-mod=readonly",
                             "-gcflags=all=-d=variablemakethreshold=0", "-json", "-count=1", "."],
                            timeout=150, cap=1024 * 1024)
            children = native_children(native)
            state["native_roots_ok"] = sorted(ROOTS)
            state["measured_children"]["go"] = {name: len(rows) for name, rows in children.items()}
            record(out, "native-child-names.json", children)
            unchanged()

            state["phase"] = "translate-intact-full-package"
            generated = work / "generated"
            run("translate", [tool, "translate", "--source", src, "--package", ".", "--tests", "unit-examples",
                "--test-subtest-completion-trace", "--append-profile", HEAP, "--rust-layout", "legacy",
                "--closed-wall-calendar-utc", "--postprocess", "none", "--out", generated], timeout=120)
            unchanged()
            frozen = read_project(generated)
            assert 0 < sum(len(x) for x in frozen.values()) <= 2 * 1024 * 1024
            archive = out / "generated"
            archive_project(archive, frozen)
            record(out, "generated-files.json", {"/".join(k): sha(raw) for k, raw in frozen.items()})
            test_roots, required, aliases = compiled_sources(frozen, inputs)
            for path in (src, generated, work / "go-cache", work / "mod-cache"):
                shutil.rmtree(path)
            state["frozen_files"] = len(frozen)

            tools = work / "tools"
            for program in ("cargo", "rustc", "rustdoc"):
                (tools / program).symlink_to((opt.rust_bin / program).resolve(strict=True))
            for program in ("cc", "gcc", "as", "ar", "ld"):
                location = shutil.which(program)
                assert location is not None
                (tools / program).symlink_to(Path(location).resolve(strict=True))
            assert shutil.which("go", path=str(tools)) is None
            rust = base | dict(PATH=str(tools), RUSTC=str(tools / "rustc"), RUSTDOC=str(tools / "rustdoc"),
                               CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1")
            for program in ("cargo", "rustc"):
                version = run(program + "-version", [tools / program, "--version"], direct_cwd, rust)[0]
                assert version.split()[1] == b"1.93.1"

            state["linked"] = {}
            for profile in ("debug", "release"):
                state["phase"] = "linked-original-" + profile
                crate, target, cache = [work / (profile + "-" + role) for role in ("crate", "target", "cargo")]
                archive_project(crate, frozen)
                cache.mkdir(mode=0o700)
                mode = rust | {"CARGO_TARGET_DIR": str(target), "CARGO_HOME": str(cache)}
                flags = [] if profile == "debug" else ["--release"]

                def stable():
                    assert read_project(crate) == read_project(archive) == frozen and not src.exists()

                stable()
                try:
                    build, _ = run("cargo-" + profile, ["cargo", "test", "--no-run", "--lib", "--offline",
                                   "--locked", "--message-format=json", *flags], crate, mode,
                                   timeout=120, quiet=False, cap=768 * 1024)
                    exe, info, linked = calendar["linked"](build, crate, target, profile, required, aliases, frozen, dep)
                    put(out, profile + ".d", info)
                    listing, _ = run("list-" + profile, [exe, "--list", "--format", "terse"], direct_cwd, direct)
                    assert sorted(listing.decode("ascii").splitlines()) == sorted(n + ": test" for n in test_roots.values())
                    state["linked"][profile] = {"source_sha256": linked, "exe_sha256": digest(exe), "roots_ok": []}
                    state["measured_children"][profile] = {}
                    for name, ident in sorted(test_roots.items()):
                        run_env = direct | {"GO2RUST_TEST_SUBTEST_TRACE": "completion-v1"}
                        result, err = run(profile + "-" + name, [exe, "--exact", ident, "--test-threads", "1", "--nocapture"],
                                          direct_cwd, run_env, timeout=20, quiet=False)
                        assert re.findall(rb"(?m)^test (\S+) \.\.\. ok$", result) == [ident.encode("ascii")]
                        assert b"1 passed; 0 failed; 0 ignored" in result
                        frames = err.splitlines()
                        assert all(re.fullmatch(rb"GO2RUST_SUBTEST_PASS_V1\t(?:[0-9a-f]{2})*", row) for row in frames)
                        requested = [bytes.fromhex(row.split(b"\t", 1)[1].decode("ascii")) for row in frames]
                        assert canonical_children(name, requested) == children.get(name, [])
                        state["linked"][profile]["roots_ok"].append(name)
                        state["measured_children"][profile][name] = len(requested)
                finally:
                    stable()
        assert digest(tool) == opt.compiler_sha256
        state["phase"] = "all-original-roots-pass-both-go-free-rust-profiles"
        print(json.dumps(state, sort_keys=True))
    finally:
        record(out, "status.json", state)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("Timefmt qualification requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("donor", "compiler", "evidence", "rust-bin"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--compiler-sha256", required=True)
    run_all(parser.parse_args())
