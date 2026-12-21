#!/usr/bin/env python3
"""Qualify all four original Trackarr textutil units, with unchanged donor files."""
import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
import subprocess
import tempfile

DONOR = "20fcbb3d7a01ba6a191204850b19e93081eefe6f"
DONOR_TREE = "6627bbc227a5a2ed6bbbb2cae56ee5b36127952d"
PACKAGE = "github.com/Soviann/trackarr/internal/pkg/textutil"
EXTERNAL_PACKAGE = f"{PACKAGE}_test [{PACKAGE}.test]"
TEST_MODE = "unit-examples"
TEST_FILE = "internal/pkg/textutil/cjk_test.go"
FILES = {
    "LICENSE": ("5b2ede7a4d79e392c938edf7de56806745225472", "50132abcc7fff02435372952e0e3563c54daa90813c450139fde67932e8495e7"),
    "go.mod": ("893f0b90f955b40422dde92dd73845364ab4ff0a", "63ea97764f8d4c8937b8f6482475a1e3b6b1f40c7c6971439616252b80bf7217"),
    "go.sum": ("6f0132f4a290487d8ecf161f4cb75f18d529d618", "87ffd47f8e2962087e89a23c5a163933a626299136c4db984209eff5cf7fe4b6"),
    "internal/pkg/textutil/cjk.go": ("7068aec136fce2ef15c525a353ee06a82f47163c", "8c796dc07b5b97d7414c0108e48afc725808bbd645d0a68a97047ae883f4e3fb"),
    "internal/pkg/textutil/cjk_test.go": ("5465d4ae921b36793ec3ee0a3a4613c1634f1d07", "cc1edf557b18a2a153cc83199023c4e4d0689b6a936ae17f9a6bdf7aec292387"),
}
GO_UNICODE_SOURCE = "2dc996f71b0ebafb77e64433e58333e049488a3c"
GO_NOTICE_SHA256 = {
    "LICENSE-Go": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
TABLES = {
    "unicode.IsDigit": ("07a1543c8033be20634b4ba2a044e0eb28f4596b2f425d81f2c65949e405b423", None),
    "unicode.IsPunct": ("466b743b58447bd3205094f6bceebe8e5079d8b255096b7f735189240dbd4e99", 167),
    "unicode.IsSymbol": ("ae932f5ff707fa4fbf987e442afded2508bb8653e453a904843db551a29e6711", 201),
    "unicode.Is(unicode.Han)": ("0f3ea24e23d1f35f71f0813218bd6a991f8c5242c7548771c866ba7c1dc24c61", 20),
    "unicode.Is(unicode.Hiragana)": ("2a16177e145b9f027d16fa03ce472425f3fd3708516dba690b2029e3cf6f6dbc", 6),
    "unicode.Is(unicode.Katakana)": ("f1ac1cc494e5a6417a66646b5cf6ead843719336c711674f20342f9b8e6a3f80", 14),
}
EXPECTED = {"TestIsCJK": 9, "TestContainsCJK": 33, "TestSanitizeEpisodeName": 51, "TestSelectBestTitle": 73}
GO_FILES = {"internal/pkg/textutil/cjk.go": "production", TEST_FILE: "test"}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def read_regular(path, limit):
    """Read one bounded exact leaf of a verifier-owned, checked directory."""
    parent = os.open(path.parent, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        fd = os.open(path.name, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=parent)
        with os.fdopen(fd, "rb") as handle:
            before = os.fstat(handle.fileno())
            assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1
            assert 0 < before.st_size <= limit
            data = handle.read(before.st_size + 1)
            after = os.fstat(handle.fileno())
            assert len(data) == before.st_size and (before.st_dev, before.st_ino, before.st_size,
                before.st_nlink, before.st_mtime_ns, before.st_ctime_ns) == (after.st_dev, after.st_ino,
                after.st_size, after.st_nlink, after.st_mtime_ns, after.st_ctime_ns)
            return data
    finally:
        os.close(parent)


def licensed_snapshot(root, snapshot):
    files = snapshot(root)
    return files | {("LICENSE-Trackarr",): read_regular(root / "LICENSE-Trackarr", 64 * 1024)}


def snapshot_sha256(files):
    rows = {"/".join(key): sha(value) for key, value in sorted(files.items())}
    return sha(json.dumps(rows, sort_keys=True, separators=(",", ":")).encode("ascii"))


def fresh_test_executable(events, target, mode, clone, mapped):
    [event] = [row for row in events if row["reason"] == "compiler-artifact" and row.get("executable")
               and row["profile"]["test"] and row["target"]["kind"] == ["lib"]]
    binary = Path(event["executable"])
    deps = target / mode / "deps"
    crate_name = event["target"]["name"].replace("-", "_")
    assert event["fresh"] is False and event["manifest_path"] == str(clone / "Cargo.toml")
    assert deps.resolve(strict=True) == deps and binary.parent == deps and binary.is_file()
    assert not binary.is_symlink() and re.fullmatch(re.escape(crate_name) + r"-[0-9a-f]+", binary.name)
    dep_info = read_regular(binary.with_suffix(".d"), 256 * 1024)
    rule = str(binary).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [inputs] = [line[len(rule):] for line in dep_info.decode().splitlines() if line.startswith(rule)]
    dependencies = {(clone / re.sub(r"\\(.)", r"\1", token)).resolve()
                    for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)}
    assert {clone.joinpath(*leaf).resolve(strict=True) for leaf in mapped.values()} <= dependencies
    return binary, dep_info


def main():
    if not __debug__:
        raise RuntimeError("requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    out = args.evidence.absolute()
    out.mkdir(mode=0o700)
    repo = Path(__file__).resolve().parents[2]
    donor = repo / "upstream" / ("trackarr-textutil-" + DONOR[:7])
    common = runpy.run_path(str(Path(__file__).with_name("verify-gbe-original-builtins.py")))
    archive, snapshot = common["archive_readable_project"], common["readable_project_files"]
    statuses = {}

    def run(label, command, env=None, cwd=None):
        args = list(map(os.fspath, command))
        try:
            p = subprocess.run(args, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                               stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=90)
            status, stdout, stderr = p.returncode, p.stdout, p.stderr
        except subprocess.TimeoutExpired as err:
            status, stdout, stderr = 124, err.stdout or b"", err.stderr or b""
        (out / (label + ".stdout")).write_bytes(stdout)
        (out / (label + ".stderr")).write_bytes(stderr)
        (out / (label + ".exit-status")).write_text(f"{status}\n", encoding="ascii")
        statuses[label] = status
        if status != 0:
            raise RuntimeError(f"{label} exited {status}")
        return stdout, stderr

    originals = {}
    for name, (git_blob, digest) in FILES.items():
        path = donor / name
        assert path.resolve(strict=True) == donor.resolve(strict=True) / name
        assert not path.is_symlink() and path.is_file() and path.stat().st_size <= 64 * 1024
        data = path.read_bytes()
        assert hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest() == git_blob
        assert hashlib.sha256(data).hexdigest() == digest
        originals[tuple(Path(name).parts)] = data
    assert {str(p.relative_to(donor)) for p in (donor / "internal/pkg/textutil").glob("*.go")} == set(GO_FILES)
    archive(out / "original", originals)
    revision, tree = run("git-identity", ["git", "show", "-s", "--format=%H%n%T", "HEAD"], cwd=repo)[0].decode().splitlines()
    provenance = {"checkout_commit": revision, "checkout_tree": tree,
                  "compiler_sha256": hashlib.sha256(compiler.read_bytes()).hexdigest(),
                  "donor_commit": DONOR, "donor_tree": DONOR_TREE, "license": "MIT", "source_pins": FILES,
                  "package": PACKAGE, "test_selection_mode": TEST_MODE,
                  "test_scope": "all unchanged original unit roots", "fixed_cohort_credit": False}
    (out / "provenance.json").write_text(json.dumps(provenance, indent=2) + "\n")
    go = Path(shutil.which("go")).resolve(strict=True)
    go_env = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                              GOCOMPILEDEBUG="", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
                              CGO_ENABLED="0", GOTOOLCHAIN="local", GOTELEMETRY="off",
                              GOPROXY="off", GOSUMDB="off", GOMAXPROCS="2")
    for name in ("GODEBUG", "GOROOT", "GOCACHEPROG"):
        go_env.pop(name, None)
    assert run("go-version", [go, "version"], go_env)[0].strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run("rust-sysroot", ["rustc", "--print", "sysroot"])[0].strip())) / "bin"
    tools = {n: Path(shutil.which(n)).resolve(strict=True) for n in ("cc", "ld", "as")}
    for name in ("cargo", "rustc"):
        tools[name] = (rust / name).resolve(strict=True)
        assert run(name + "-version", [tools[name], "--version"])[0].split()[1] == b"1.93.1"

    def selected(name):
        return name.split("::")[-1].removeprefix("g_")

    with tempfile.TemporaryDirectory(prefix="rg-trackarr-textutil-") as temporary:
        work = Path(temporary).resolve(strict=True)
        source, project = work / "source", work / "generated"
        archive(source, originals)
        for folder in ("tools", "home", "tmp", "cargo", "run"):
            (work / folder).mkdir()
        for name, binary in tools.items():
            (work / "tools" / name).symlink_to(binary)
        clean = dict(PATH=str(work / "tools"), HOME=str(work / "home"),
                     TMPDIR=str(work / "tmp"), CARGO_HOME=str(work / "cargo"),
                     CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1", LC_ALL="C")
        assert shutil.which("go", path=clean["PATH"]) is None
        go_pkg = "./internal/pkg/textutil"
        info = json.loads(run("go-list", [go, "list", "-mod=readonly", "-buildvcs=false", "-json", go_pkg],
                              go_env, source)[0])
        assert info["ImportPath"] == PACKAGE and info["GoFiles"] == ["cjk.go"]
        assert info.get("TestGoFiles", []) == [] and info["XTestGoFiles"] == ["cjk_test.go"]
        reference = run("go-tests", [go, "test", "-mod=readonly", "-buildvcs=false", "-p", "1",
                                    "-count=1", "-json", go_pkg], go_env, source)[0]
        events = [json.loads(line) for line in reference.splitlines()]
        assert not any(row["Action"] in ("fail", "skip") for row in events)
        seen = [row["Test"] for row in events if row["Action"] == "pass" and "Test" in row]
        assert Counter(x for x in seen if "/" not in x) == Counter({x: 1 for x in EXPECTED})
        children = [x for x in seen if "/" in x]
        assert len(children) == len(set(children)) == 6 and all(x.startswith("TestIsCJK/") for x in children)
        run("translate", [compiler, "translate", "--source", source, "--package", go_pkg, "--tests", TEST_MODE,
                          "--stdlib-calls", "--postprocess", "none", "--out", project], go_env)
        emitted = snapshot(project)
        # Preserve the separately verified Trackarr MIT notice with its generated Rust.
        assert ("LICENSE-Trackarr",) not in emitted
        licensed = emitted | {("LICENSE-Trackarr",): originals[("LICENSE",)]}
        expected_notices = GO_NOTICE_SHA256 | {"LICENSE-Trackarr": FILES["LICENSE"][1]}
        notices = {name: hashlib.sha256(licensed[(name,)]).hexdigest() for name in expected_notices}
        assert notices == expected_notices, "wrong Trackarr MIT or Go 1.26.3 Unicode attribution"
        frozen = out / "generated"
        archive(frozen, licensed)
        checked_frozen = licensed_snapshot(frozen, snapshot)
        assert checked_frozen == licensed
        frozen_sha = snapshot_sha256(checked_frozen)
        manifest = json.loads(emitted[("go2rust-manifest.json",)])["files"]
        assert len(manifest) == len(GO_FILES) and {x["go"]: x["role"] for x in manifest} == GO_FILES
        mapped = {}
        for row in manifest:
            original, rust = row["go"], Path(row["rust"])
            package = EXTERNAL_PACKAGE if original == TEST_FILE else PACKAGE
            assert row["sha256"] == FILES[original][1] and row["package"] == package
            assert rust.as_posix() == row["rust"] and rust.parts[:1] == ("src",) and ".." not in rust.parts
            assert rust.suffix == ".rs" and rust.parts in emitted
            mapped[original] = rust.parts
        assert len(set(mapped.values())) == len(GO_FILES)
        selection = json.loads(emitted[("go2rust-test-selection.json",)])
        assert (selection["schema"], selection["mode"], selection["package"]) == (
            "go2rust-test-selection/v1", TEST_MODE, PACKAGE)
        assert Counter((row["name"], row["kind"], row["line"], row["go"], row["package"])
                       for row in selection["roots"]) == Counter(
            (name, "unit", line, TEST_FILE, EXTERNAL_PACKAGE) for name, line in EXPECTED.items())
        assert all(row["selected"] is True and not row.get("reason") for row in selection["roots"])
        audit = json.loads(emitted[("go2rust-stdlib-call-sites.json",)])
        assert all(row["go"] == "internal/pkg/textutil/cjk.go" for row in audit["sites"])
        assert Counter(row["symbol"] for row in audit["sites"]) == Counter({
            "unicode.IsDigit": 1, "unicode.IsPunct": 1, "unicode.IsSymbol": 1, "unicode.Is": 6})
        unicode = json.loads(emitted[("go2rust-unicode-rune.json",)])
        assert (unicode["go_toolchain"], unicode["go_unicode_version"]) == ("go1.26.3", "15.0.0")
        tables = {row["operation"]: (row["sha256"], row["ranges"]) for row in unicode["generated_tables"]}
        assert set(tables) == set(TABLES)
        for name, (digest, ranges) in TABLES.items():
            assert tables[name][0] == digest and (ranges is None or tables[name][1] == ranges)
        assert all((source / name).read_bytes() == originals[tuple(Path(name).parts)] for name in FILES)
        shutil.rmtree(source)
        shutil.rmtree(project)
        assert not source.exists() and not project.exists()
        rust_names, build_receipts = {}, {}
        for mode in ("debug", "release"):
            flags = ["--release"] if mode == "release" else []
            target, clone = work / ("target-" + mode), work / ("clone-" + mode)
            assert not target.exists()
            archive(clone, checked_frozen)
            before = licensed_snapshot(clone, snapshot)
            assert before == checked_frozen and licensed_snapshot(frozen, snapshot) == checked_frozen
            cargo_log = run(mode + "-build", [tools["cargo"], "test", "--offline", "--locked", "--lib", "--no-run",
                                             "--message-format=json", "--target-dir", target, *flags], clean, clone)[0]
            results = [json.loads(line) for line in cargo_log.splitlines()]
            assert [row["success"] for row in results if row["reason"] == "build-finished"] == [True]
            test_exe, dep_info = fresh_test_executable(results, target, mode, clone, mapped)
            after = licensed_snapshot(clone, snapshot)
            assert after == before and licensed_snapshot(frozen, snapshot) == checked_frozen
            (out / (mode + ".rustc-dep-info")).write_bytes(dep_info)
            build_receipt = {"frozen_snapshot_sha256": frozen_sha, "before_sha256": snapshot_sha256(before),
                             "after_sha256": snapshot_sha256(after), "rustc_dep_info_sha256": sha(dep_info),
                             "fresh_cargo_test_artifact": True, "fresh_target": True,
                             "mapped_rust_dependencies": {go: {"rust": "/".join(leaf), "sha256": sha(after[leaf])}
                                                          for go, leaf in mapped.items()}}
            (out / (mode + ".build-provenance.json")).write_text(json.dumps(build_receipt, indent=2) + "\n")
            build_receipts[mode] = build_receipt
            names, list_err = run(mode + "-list", [test_exe, "--list", "--format", "terse"], clean, work / "run")
            roots = re.findall(rb"^(.+): test$", names, re.M)
            assert not list_err and Counter(selected(x.decode()) for x in roots) == Counter({x: 1 for x in EXPECTED})
            stdout, stderr = run(mode + "-run", [test_exe, "--test-threads=1", "--nocapture"], clean, work / "run")
            assert not stderr and Counter(re.findall(rb"^test (.+) \.\.\. ok$", stdout, re.M)) == Counter(roots)
            assert licensed_snapshot(clone, snapshot) == before and licensed_snapshot(frozen, snapshot) == checked_frozen
            rust_names[mode] = [x.decode() for x in roots]
    (out / "receipt.json").write_text(json.dumps(provenance | {
        "go_original_roots": sorted(EXPECTED), "go_named_children": sorted(children),
        "original_input_rows_in_source": 19, "rust_original_roots": rust_names, "process_statuses": statuses,
        "go_unicode_source_commit": GO_UNICODE_SOURCE, "archived_notice_sha256": notices,
        "generated_rust_builds": build_receipts,
        "generated_file_sha256": {"/".join(key): hashlib.sha256(value).hexdigest() for key, value in emitted.items()},
    }, indent=2) + "\n")
    print("PASS: all four unchanged Trackarr textutil roots in Go and both Go-free Rust profiles")


if __name__ == "__main__":
    main()
