#!/usr/bin/env python3
"""Qualify the original two-file no-network Context-aware Reader teaching package."""

import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import runpy
import shutil
import stat
import tempfile

HERE = Path(__file__).resolve().parent
REPO = HERE.parent.parent
EXISTING = runpy.run_path(str(HERE / "verify-stock-io-limit-reader.py"))
capture, require, sha = EXISTING["capture"], EXISTING["require"], EXISTING["sha"]
read_project, archive_project = EXISTING["read_project"], EXISTING["archive_project"]

UPSTREAM = "https://github.com/quii/learn-go-with-tests"
COMMIT = "592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6"
TREE = "273fa68dd39c6718527f5ce9039163ae68066e10"
MODULE = "github.com/quii/learn-go-with-tests"
PACKAGE = "q-and-a/context-aware-reader"
IMPORT_PATH = MODULE + "/" + PACKAGE
SOURCE = PACKAGE + "/context_aware_reader.go"
TEST = PACKAGE + "/context_aware_reader_test.go"
FIXTURE = ("upstream", "learn-go-with-tests-context-aware-reader-592e9f7")
MANIFEST_NAME = "PROVENANCE.json"
MANIFEST_SHA256 = "522ef6cde5f8a781bb594cd1b0a4336472fffc24efeaababc5828144fc5c5b87"
MANIFEST_BYTES = 1682
UPSTREAM_PATH_TREES = {
    "q-and-a": "14d45938f23d19a8b6a0a195e6978d94906db926",
    PACKAGE: "a54a4c608f943a61b78952653d061c67f6760b25",
}
PARENT = "TestContextAwareReader"
CHILDREN = ("behaves like a normal reader", "stops reading when cancelled")
PINS = {
    "go.mod": ("e7b4d714e2cfa25ff35a799c06cc2cbfd8ed341f",
               "32716043b06e2a096044da0e12a51c009347cd10fcc2a5382a4246be8be4584c", 244),
    "go.sum": ("dc32d24eb9a580b222c70104979bc23ba45c449b",
               "0e9ff9e74b7cebc92f6ff014a0c8f8e5bc0202329d8d7fbadf48bc5d4c13e23f", 661),
    "LICENSE.md": ("94f47b228e8f1d668e3fe795b55bcb80a38862cf",
                   "db4086c304e08604aa6d981050ba312a9ed6a5e8d927eb3a8b4bd56ed1d8697b", 1078),
    SOURCE: ("9f9c02837822c2c15b4f4b9410052d80a9e302ed",
             "87f055e23d6e6b00375f53a2ecb2a44d1c60d08ee98577d5b9fbb12c456969cb", 469),
    TEST: ("874c8906d8ea850f2688c211458c0098ec5698f9",
           "166a9a4ca1d7ee3503f28f26784a332b3d9c7063095cf7699bfb482f36200aeb", 1183),
}
SUBTEST_RUNTIME = ("src", "go_subtest.rs")
OBSERVER_BASE = b"    !failed.get()\n}\n"
OBSERVER_REPLACEMENT = (
    b'    println!("RG_CONTEXT_CHILD\\t{}\\t{}", name, if failed.get() { "fail" } else { "pass" });\n'
    + OBSERVER_BASE
)


def git_blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()


def anchored_bytes(root, parts, limit):
    """Read one regular file under a descriptor-pinned directory path."""
    flags = os.O_RDONLY | os.O_NOFOLLOW
    opened = []
    try:
        opened.append(os.open(root, flags | os.O_DIRECTORY))
        for name in parts[:-1]:
            opened.append(os.open(name, flags | os.O_DIRECTORY, dir_fd=opened[-1]))
        fd = os.open(parts[-1], flags | os.O_NONBLOCK, dir_fd=opened[-1])
        with os.fdopen(fd, "rb") as stream:
            before = os.fstat(stream.fileno())
            require(stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 <= before.st_size <= limit,
                    f"not one bounded plain file: {parts!r}")
            data = stream.read(before.st_size + 1)
            after = os.fstat(stream.fileno())
            require(len(data) == before.st_size and
                    (before.st_ino, before.st_size, before.st_mtime_ns, before.st_ctime_ns) ==
                    (after.st_ino, after.st_size, after.st_mtime_ns, after.st_ctime_ns),
                    f"file changed during bounded read: {parts!r}")
            return data
    finally:
        for fd in reversed(opened):
            os.close(fd)


def prepare_tools(work, artifacts):
    for name in ("tmp", "run", "tools", "cargo-home", "empty-path", "gomodcache"):
        (work / name).mkdir()
    host = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOTELEMETRY": "off",
        "GOFLAGS": "-mod=readonly", "GOEXPERIMENT": "", "GOCOMPILEDEBUG": "",
        "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off", "GOPRIVATE": "", "GONOPROXY": "",
        "GOMODCACHE": str(work / "gomodcache"), "GOTMPDIR": str(work / "tmp"),
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
    }
    tool_versions = {
        "go": capture(["go", "version"], work, host, artifacts, "tool-go").decode().strip(),
        "rustc": capture(["rustc", "--version"], work, host, artifacts, "tool-rustc").decode().strip(),
    }
    require(tool_versions["go"] == "go version go1.26.3 linux/amd64" and
            tool_versions["rustc"].startswith("rustc 1.93.1 "), "unpinned Go/Rust toolchain")
    sysroot = Path(capture(["rustc", "--print", "sysroot"], work, host, artifacts,
                          "tool-rust-sysroot").decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (work / "tools" / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        path = shutil.which(name)
        require(path is not None, f"required linker tool not found: {name}")
        (work / "tools" / name).symlink_to(Path(path).resolve(strict=True))
    env = {"PATH": str(work / "tools"), "HOME": str(work / "run"), "LANG": "C",
           "TMPDIR": str(work / "tmp"), "CARGO_HOME": str(work / "cargo-home"),
           "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1",
           "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0"}
    direct = env | {"PATH": str(work / "empty-path")}
    require(not shutil.which("go", path=env["PATH"]) and not shutil.which("go", path=direct["PATH"]),
            "Rust build or runtime can find Go")
    cargo = work / "tools" / "cargo"
    tool_versions["cargo"] = capture([cargo, "--version"], work, env, artifacts,
                                     "tool-cargo").decode().strip()
    require(tool_versions["cargo"].startswith("cargo 1.93.1 "), "unpinned Cargo")
    return host, env, direct, cargo, tool_versions


def prepare_inputs(src, artifacts):
    # The scoped snapshot cannot supply its own pin. The manifest digest,
    # upstream revision/tree and all five file pins are independent constants.
    identity = anchored_bytes(REPO, (*FIXTURE, MANIFEST_NAME), MANIFEST_BYTES)
    require(len(identity) == MANIFEST_BYTES and sha(identity) == MANIFEST_SHA256,
            "unverified vendored course origin manifest")
    expected = {
        "schema": "rusty-gopher-upstream-snapshot/v1", "repository": UPSTREAM,
        "commit": COMMIT, "tree": TREE, "path_trees": UPSTREAM_PATH_TREES,
        "module": MODULE, "package": PACKAGE, "license": "MIT",
        "files": {path: {"git_blob": pin[0], "sha256": pin[1], "bytes": pin[2], "mode": "100644"}
                  for path, pin in PINS.items()},
    }
    require(json.loads(identity) == expected, "vendored course manifest does not match the known upstream pins")
    files = {}
    for path, pin in PINS.items():
        parts = PurePosixPath(path).parts
        contents = anchored_bytes(REPO, (*FIXTURE, *parts), pin[2])
        require((git_blob(contents), sha(contents), len(contents)) == pin, f"unverified original input: {path}")
        files[parts] = contents
    archive_project(artifacts / "upstream-inputs", files)
    archive_project(src, files)
    written_manifest = "upstream-fixture-provenance.json"
    (artifacts / written_manifest).write_bytes(identity)
    require(anchored_bytes(artifacts, (written_manifest,), len(identity)) == identity, "origin manifest custody mismatch")
    for parts, data in files.items():
        require(anchored_bytes(artifacts, ("upstream-inputs", *parts), len(data)) == data
                and anchored_bytes(src, parts, len(data)) == data, f"input custody mismatch: {parts}")
    return files

def distinct_json(data):
    inp = data.decode()
    decode = json.JSONDecoder()
    pos = 0
    while pos < len(inp):
        if inp[pos].isspace():
            pos += 1
            continue
        obj, pos = decode.raw_decode(inp, pos)
        yield obj


def go_replay(src, work, artifacts, go_env):
    data = capture(["go", "list", "-deps", "-test", "-json", "./" + PACKAGE],
                   src, go_env, artifacts, "go-selected-closure")
    rows = list(distinct_json(data))
    originals = [r for r in rows if r["ImportPath"] == IMPORT_PATH]
    require(len(originals) == 1, "original module package not selected uniquely")
    first = originals[0]
    mod = first["Module"]
    require(mod["Path"] == MODULE and mod.get("Main") is True and mod.get("GoVersion") == "1.25"
            and first.get("GoFiles") == ["context_aware_reader.go"]
            and first.get("TestGoFiles") == ["context_aware_reader_test.go"]
            and set(first.get("Imports", ())) == {"context", "io"}
            and set(first.get("TestImports", ())) == {"context", "strings", "testing"},
            "selected original files, direct imports or module graph differ")
    for row in rows:
        require(row.get("Standard") and row.get("Goroot") or row["ImportPath"] in
                {IMPORT_PATH, IMPORT_PATH + ".test", IMPORT_PATH + " [" + IMPORT_PATH + ".test]"},
                f"unexpected non-stock dependency: {row['ImportPath']}")
    exe = work / "context-aware-reader.go-test"
    capture(["go", "test", "-c", "-p", "1", "-o", exe, "./" + PACKAGE],
            src, go_env, artifacts, "go-compile")
    require(exe.is_file() and not exe.is_symlink(), "expected a fresh Go test executable")
    result = capture([exe, "-test.v", "-test.count=1", f"-test.run=^{PARENT}$"],
                     work / "run", go_env, artifacts, "go-original-selected", direct=True)
    exe.unlink()
    expected = [PARENT, *(PARENT + "/" + x.replace(" ", "_") for x in CHILDREN)]
    started = re.findall(rb"(?m)^=== RUN +(\S+)$", result)
    finished = re.findall(rb"(?m)^[ \t]*--- PASS: (\S+) ", result)
    require(started == [x.encode() for x in expected] and finished == [x.encode() for x in expected]
            and not re.search(rb"(?m)^ *--- (FAIL|SKIP):", result) and result.endswith(b"PASS\n"),
            "the canonical unchanged Go parent and its two children did not individually pass")
    return expected


def frozen_mapping(project, inputs):
    data = json.loads(project[("go2rust-manifest.json",)])
    expected = {SOURCE: "production", TEST: "test"}
    rows = data["files"]
    require(data["schema"] == "go2rust-manifest/v1" and len(rows) == 2 and
            {r["go"] for r in rows} == set(expected), "expected exactly both unchanged mapped Go files")
    mapped = {}
    for row in rows:
        path = row["go"]
        rust = PurePosixPath(row["rust"])
        require(row["role"] == expected[path] and row["package"] == IMPORT_PATH
                and row["sha256"] == sha(inputs[PurePosixPath(path).parts]),
                f"original source/module identity changed: {path}")
        require(not rust.is_absolute() and ".." not in rust.parts and rust.parts[:1] == ("src",)
                and rust.as_posix() == row["rust"] and rust.suffix == ".rs" and rust.parts in project,
                f"physical Rust source mapping missing: {path}")
        mapped[path] = {"row": row, "relative": rust.parts, "rust_sha256": sha(project[rust.parts])}
    require(mapped[SOURCE]["relative"] != mapped[TEST]["relative"], "Go files share one physical Rust counterpart")
    prod = project[mapped[SOURCE]["relative"]]
    test = project[mapped[TEST]["relative"]]
    require(b"crate::go_context::Context" in prod and b").err()" in prod and b"Reader::from_fn(" in prod
            and b").read(" in prod and b"crate::go_context::with_cancel(" in test
            and b").cancel()" in test and test.count(b"crate::go_subtest::run(") == 2,
            "missing typed Context/ordinary delegate or two original captured child bodies")
    return mapped


def make_observer(project, mapped, artifacts):
    # Primary full-crate parity does not use this copy. This additional
    # observation changes only the generic test-runner's success logging.
    base = project[SUBTEST_RUNTIME]
    require(base.count(OBSERVER_BASE) == 1, "could not identify exact preserved test-runtime return")
    new = base.replace(OBSERVER_BASE, OBSERVER_REPLACEMENT)
    observed = project | {SUBTEST_RUNTIME: new}
    require(new.replace(OBSERVER_REPLACEMENT, OBSERVER_BASE) == base and
            all(observed[mapped[k]["relative"]] == project[mapped[k]["relative"]] for k in (SOURCE, TEST)),
            "diagnostic observation changed a mapped program or test file")
    (artifacts / "observer-go_subtest.rs").write_bytes(new)
    (artifacts / "observer-delta.json").write_text(json.dumps(
        {"scope": "observation only; append a real child outcome line, return exactly the same Bool",
         "sole_changed_file": "/".join(SUBTEST_RUNTIME), "base_sha256": sha(base), "observed_sha256": sha(new),
         "primary_unmodified_crate_reported_separately": True},
        indent=2, sort_keys=True) + "\n")
    return observed


def rust_binary(cargo, target, frozen, contents, mapped, profile, env, artifacts, prefix):
    require(not target.exists(), "Rust target must be independently fresh")
    args = [cargo, "test", "--no-run", "--offline", "--locked", "--message-format=json"]
    if profile == "release":
        args.append("--release")
    report = capture(args, frozen, env | {"CARGO_TARGET_DIR": str(target)},
                     artifacts, f"{prefix}-compile")
    rows = [json.loads(x) for x in report.splitlines()]
    builds = [r for r in rows if r.get("reason") == "compiler-artifact" and r.get("executable")
              and r["profile"]["test"] and r.get("fresh") is False]
    require(len(builds) == 1, f"{prefix}: exact fresh named libtest binary not found")
    row = builds[0]
    exe = Path(row["executable"])
    deps_dir = target / profile / "deps"
    entry = frozen / "src" / "lib.rs"
    require(exe.parent == deps_dir and not deps_dir.is_symlink() and not exe.is_symlink() and exe.is_file()
            and re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name)
            and row["manifest_path"] == str(frozen / "Cargo.toml") and "lib" in row["target"]["kind"]
            and Path(row["target"]["src_path"]).resolve(strict=True) == entry.resolve(strict=True),
            f"{prefix}: executable does not belong to the fresh frozen generated project")
    dep = anchored_bytes(target, (profile, "deps", exe.with_suffix(".d").name), 1 << 20)
    (artifacts / f"{prefix}.dep-info").write_bytes(dep)
    rule = str(exe).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    exact = [line[len(rule):] for line in dep.decode().replace("\\\n", "").splitlines()
             if line.startswith(rule)]
    require(len(exact) == 1, f"{prefix}: exact linked libtest rule missing")
    deps = {(frozen / Path(re.sub(r"\\(.)", r"\1", token))).resolve()
            for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", exact[0])}
    linked = {path for path in deps if path.suffix == ".rs"}
    sealed = {frozen.joinpath(*p).resolve(strict=True)
              for p in contents if p[0] == "src" and p[-1].endswith(".rs")}
    mandatory = {entry.resolve(strict=True), frozen.joinpath(*SUBTEST_RUNTIME).resolve(strict=True)}
    mandatory.update(frozen.joinpath(*row["relative"]).resolve(strict=True) for row in mapped.values())
    require(mandatory <= linked <= sealed, f"{prefix}: compiled source leaves sealed crate or misses a mapped file")
    return exe, sha(dep)


def rust_replay(work, artifacts, original_snapshot, original, observed, mapped, cargo, env, runner):
    outcomes = {}
    for mode, project in (("primary", original), ("observe", observed)):
        for profile in ("debug", "release"):
            prefix = f"rust-{mode}-{profile}"
            clone = work / f"{mode}-{profile}-clone"
            target = work / f"{mode}-{profile}-target"
            require(read_project(original_snapshot) == original, f"{prefix}: original evidence snapshot changed")
            if mode == "observe":
                require((artifacts / "observer-go_subtest.rs").read_bytes() == project[SUBTEST_RUNTIME],
                        f"{prefix}: retained observer differs from approved clone")
            archive_project(clone, project)
            require(read_project(clone) == project, f"{prefix}: private clone differs at creation")
            exe, dep = rust_binary(cargo, target, clone, project, mapped, profile, env, artifacts, prefix)
            require(read_project(clone) == project and read_project(original_snapshot) == original,
                    f"{prefix}: build altered a frozen source")
            listing = capture([exe, "--list", "--format", "terse"], work / "run", runner, artifacts,
                              f"{prefix}-listing", direct=True).decode().splitlines()
            entries = [x for x in listing if x.strip() and not re.fullmatch(r"1 tests?, 0 benchmarks?", x)]
            require(len(entries) == 1 and entries[0].endswith(": test") and
                    entries[0][:-6].rsplit("::", 1)[-1].lower() == ("g_" + PARENT).lower(),
                    f"{prefix}: complete listing must contain only the one original test root")
            root = entries[0][:-6]
            result = capture([exe, "--exact", root, "--nocapture", "--test-threads", "1"],
                             work / "run", runner, artifacts, prefix, direct=True)
            require(b"running 1 test" in result and b"1 passed; 0 failed" in result,
                    f"{prefix}: original Rust counterpart did not pass")
            events = re.findall(rb"(?m)RG_CONTEXT_CHILD\t([^\t\r\n]+)\t(pass|fail)\r?$", result)
            wanted = [(n.encode(), b"pass") for n in CHILDREN] if mode == "observe" else []
            require(events == wanted and (mode == "observe" or f"test {root} ... ok".encode() in result),
                    f"{prefix}: independent original child observations did not match")
            require(read_project(clone) == project and read_project(original_snapshot) == original,
                    f"{prefix}: runtime altered a frozen source")
            outcomes[prefix] = {"root": root, "exit_status": 0, "runtime_stderr_bytes": 0,
                                "raw_stream_prefix": prefix, "linked_dep_info_sha256": dep,
                                "observational_only": mode == "observe",
                                "actual_child_events": [[n.decode(), status.decode()] for n, status in events]}
    return outcomes


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("fresh_evidence", type=Path)
    args = ap.parse_args()
    compiler = args.compiler.resolve(strict=True)
    artifacts = args.fresh_evidence.absolute()
    artifacts.mkdir(mode=0o700)
    provenance = {"repo": UPSTREAM, "commit": COMMIT, "tree": TREE, "module": MODULE, "package": PACKAGE,
                  "selected_parent": PARENT, "original_child_names": CHILDREN,
                  "input_origin": "repository-controlled unchanged upstream snapshot",
                  "upstream_manifest_sha256": MANIFEST_SHA256,
                  "unchanged_source_and_mit_license": PINS, "rusty_gopher_sha256": sha(compiler.read_bytes())}
    (artifacts / "provenance.json").write_text(json.dumps(provenance, indent=2) + "\n")
    # Use a separate sibling lease; never archive either Go or Rust build trees.
    with tempfile.TemporaryDirectory(prefix="rg-context-reader-", dir=artifacts.parent) as private:
        work = Path(private)
        go_env, rust_env, runner, cargo, tools = prepare_tools(work, artifacts)
        src = work / "original-module"
        authentic = prepare_inputs(src, artifacts)
        go_children = go_replay(src, work, artifacts, go_env)
        emitted = work / "live-generated"
        capture([compiler, "translate", "--source", src, "--package", "./" + PACKAGE, "--tests", "unit",
                 "--test-file", "context_aware_reader_test.go", "--postprocess", "none", "--out", emitted],
                src, go_env, artifacts, "translate-original")
        original = read_project(emitted)
        archive = artifacts / "generated"
        archive_project(archive, original)
        require(read_project(archive) == original, "frozen evidence archive was not read back")
        for parts, data in authentic.items():
            require(anchored_bytes(src, parts, len(data)) == data, f"original copy changed: {parts}")
        shutil.rmtree(src)
        shutil.rmtree(emitted)
        require(not src.exists() and not emitted.exists(), "working Go inputs or live emission not retired")
        mapped = frozen_mapping(original, authentic)
        observe = make_observer(original, mapped, artifacts)
        rust = rust_replay(work, artifacts, archive, original, observe, mapped, cargo, rust_env, runner)
        receipt = {"provenance": provenance, "tools": tools, "physical_original_map": mapped,
                   "source_snapshot": [{"path": "/".join(p), "sha256": sha(data), "bytes": len(data)}
                                       for p, data in sorted(original.items())],
                   "go_native": {"individually_passing_original_tests": go_children,
                                 "raw_stream_prefix": "go-original-selected", "exit_status": 0,
                                 "runtime_stderr_bytes": 0},
                   "rust": rust,
                   "boundary": "One separate teaching package. No Go by Example credit, no network, "
                               "no general context or scheduler claim. Observational Rust artifact "
                               "changes only registered child result logging; primary runs are unmodified."}
        (artifacts / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
        print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
