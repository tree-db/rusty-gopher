#!/usr/bin/env python3
"""Unchanged stock Go maps.Keys/Values through materialized sorted slices, plus distinct local controls."""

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

HERE = Path(__file__).resolve().parent
IMPORTS = {
    "verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "private-replay-sessions.py": "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6",
}
for file, wanted in IMPORTS.items():
    assert hashlib.sha256((HERE / file).read_bytes()).hexdigest() == wanted
shared = runpy.run_path(str(HERE / "verify-gbe-original-builtins.py"))
read_project, archive_project = shared["readable_project_files"], shared["archive_readable_project"]
custody = runpy.run_path(str(HERE / "private-replay-sessions.py"))
_sessions, _evidence, _ordinal = None, None, 0


def run(argv, cwd, env, *, proof=None, check=True):
    global _ordinal
    _ordinal += 1
    assert _sessions is not None and _evidence is not None
    if proof is not None:
        assert proof.parent == _evidence
    label = proof.name if proof is not None else f"command-{_ordinal:03d}"
    # No child may run outside the single bounded, owned private session.
    status, out, err = _sessions.command(label, argv, cwd, env, _evidence,
                                          limit=2 * 1024 * 1024, timeout=180)
    if check:
        assert status == 0, (label, status)
    return status, out, err


def sha(payload):
    return hashlib.sha256(payload).hexdigest()


def captured_expected(raw, root):
    body = raw.split(f"func {root}() {{".encode(), 1)[1].split(b"\n}\n", 1)[0]
    comments = body.split(b"\t// Output:\n", 1)[1].splitlines()
    assert all(line.startswith(b"\t// ") for line in comments)
    return b"\n".join(line[4:] for line in comments) + b"\n"


def read_dep_info(path):
    limit = 256 * 1024
    before = path.lstat()
    assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 < before.st_size <= limit

    def identity(info):
        return (info.st_dev, info.st_ino, info.st_mode, info.st_nlink, info.st_size,
                info.st_mtime_ns, info.st_ctime_ns)

    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as stream:
        opened = os.fstat(stream.fileno())
        assert identity(opened) == identity(before)
        raw = stream.read(opened.st_size + 1)
        assert len(raw) == opened.st_size
        assert identity(os.fstat(stream.fileno())) == identity(opened) == identity(path.lstat())
    return raw


def rust_test(crate, archive, frozen, evidence, label, mode, env, direct, mapped, root):
    def check_bytes():
        assert read_project(archive) == frozen, f"{label}/{mode}: retained project changed"
        assert read_project(crate) == frozen, f"{label}/{mode}: private Rust input changed"

    # The input is rehydrated from the already re-read archive, not the live
    # translation. Each Cargo invocation has a distinct private crate and target.
    archive_project(crate, frozen)
    check_bytes()
    opts = ["--release"] if mode == "release" else []
    target = Path(env["CARGO_TARGET_DIR"])
    assert not target.exists() and not target.is_symlink()
    out = run(["cargo", "test", "--no-run", "--lib", "--offline", "--locked", "--message-format=json", *opts],
              crate, env, proof=evidence / f"{label}-{mode}-build")[1]
    check_bytes()
    rows = [json.loads(l) for l in out.splitlines() if l.startswith(b"{")]
    [row] = [r for r in rows if r.get("reason") == "compiler-artifact" and r.get("executable") and r["profile"]["test"]]
    exe = Path(row["executable"])
    assert row["fresh"] is False and row["manifest_path"] == str(crate / "Cargo.toml")
    assert exe.is_file() and not exe.is_symlink() and exe.parent == target / mode / "deps"
    assert exe.parent.resolve(strict=True) == exe.parent
    crate_name = row["target"]["name"].replace("-", "_")
    assert re.fullmatch(re.escape(crate_name) + r"-[0-9a-f]+", exe.name)
    raw = read_dep_info(exe.with_suffix(".d"))
    saved_dep = evidence / f"{label}-{mode}.rustc-dep-info"
    with saved_dep.open("xb") as output:
        assert output.write(raw) == len(raw)
    assert read_dep_info(saved_dep) == raw
    entry = Path(row["target"]["src_path"])
    assert entry.is_relative_to(crate / "src") and not entry.is_symlink() and entry.is_file()
    rule = str(exe).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [inputs] = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
    allowed = {(crate / re.sub(r"\\(.)", r"\1", token)).resolve()
               for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)}
    required = {entry.resolve(strict=True), (crate / mapped).resolve(strict=True)}
    required |= {(crate / "src" / name).resolve(strict=True) for name in ("go_map.rs", "go_slice.rs", "go_string.rs", "go_example.rs")}
    assert required <= allowed
    frozen_rust = {crate.joinpath(*p).resolve(strict=True) for p in frozen if p[-1].endswith(".rs")}
    assert {p for p in allowed if p.suffix == ".rs"} <= frozen_rust
    _, listing, listing_err = run([exe, "--list", "--format", "terse"], crate.parent, direct,
                                  proof=evidence / f"{label}-{mode}-list")
    lines = listing.decode().splitlines()
    [name] = [line[:-6] for line in lines if line.endswith(": test")]
    assert name.rsplit("::", 1)[-1] == "g_" + root
    assert not listing_err and not any(line.endswith(": benchmark") for line in lines)
    status, stdout, stderr = run([exe, "--exact", name, "--nocapture", "--test-threads", "1"],
                                 crate.parent, direct, proof=evidence / f"{label}-{mode}-run")
    check_bytes()
    assert status == 0 and b"1 passed; 0 failed" in stdout and not stderr
    assert read_dep_info(saved_dep) == raw
    return {
        "root": name, "exit_status": status, "mapped_rust_sha256": sha(frozen[mapped.parts]),
        "dep_info": saved_dep.name, "dep_info_sha256": sha(raw),
        "archive_and_private_clone_verified_unchanged": True,
    }


GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
STOCK = {
    "src/maps/example_test.go": "dc3a050e84a7a323580494541230a9c8b1418ced67cfb8a707370510ac36ba5a",
    "src/maps/iter.go": "a803b5b1b09aa2dcedf90db32270f9cec310bc7cf8f141f87c2e6567db0c4208",
    "src/slices/iter.go": "986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
    "src/slices/sort.go": "e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
    "src/slices/zsortordered.go": "f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9",
    "src/cmp/cmp.go": "9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b"
}
LICENSE_SHA = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
WITNESS = r"""package control_test

import (
    "fmt"
    m "maps"
    s "slices"
)

func Example_nil() {
    var m1 map[int]string
    xs := s.Sorted(m.Values(m1))
    fmt.Println(xs)
    // Output:
    // []
}

func Example_duplicates() {
    m1 := map[int]string{4: "雪", 7:"z", -2:"A", 0:"A"}
    xs := s.Sorted(m.Values(m1))
    fmt.Println(xs)
    // Output:
    // [A A z 雪]
}

func Example_negative() {
    m1 := map[int]string{-17:"a", 0:"b", 9:"c"}
    xs := s.Sorted(m.Keys(m1))
    fmt.Println(xs)
    // Output:
    // [-17 0 9]
}
""".replace("    ", "\t").encode()

ROOTS = (
    ("stock-keys", "maps", "ExampleKeys", b"[1 10 1000]\n", False),
    ("stock-values", "maps", "ExampleValues", b"[THOUSAND Ten one]\n", True),
    ("witness-nil", "control", "Example_nil", b"[]\n", True),
    ("witness-duplicates", "control", "Example_duplicates", "[A A z 雪]\n".encode(), True),
    ("witness-negative", "control", "Example_negative", b"[-17 0 9]\n", False),
)


def freeze(generated, archived, raw, root, expected, values):
    snapshot = read_project(generated)
    archive_project(archived, snapshot)
    frozen = read_project(archived)
    assert frozen == snapshot
    archived.with_suffix(".json").write_text(json.dumps([
        {"path": "/".join(p), "bytes": len(b), "sha256": sha(b)}
        for p, b in sorted(frozen.items())
    ], indent=2) + "\n")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    [row] = [r for r in manifest["files"] if r["go"] == "example_test.go"]
    assert row["role"] == "test" and row["sha256"] == sha(raw)
    mapped = Path(row["rust"])
    assert not mapped.is_absolute() and mapped.as_posix() == row["rust"]
    assert mapped.parts[:1] == ("src",) and ".." not in mapped.parts and mapped.suffix == ".rs"
    roots = json.loads(frozen[("go2rust-test-selection.json",)])["roots"]
    assert [(r["kind"], r["name"]) for r in roots if r["selected"]] == [("example", root)]
    leaf = frozen[mapped.parts]
    assert leaf.count(b"crate::go_example::run(|| {") == 1
    assert leaf.count(b".keys_at_range_start()") == 1 and b"_g_sorted_slice.append_values" in leaf
    assert b"::default()" in leaf and b"sort_unstable" in leaf
    assert (b"_g_sorted_map.get_ok(&k)" in leaf) == values
    assert (b"append_print_strings" in leaf) == values
    assert (b"render_ints" in leaf) != values
    assert re.search(rb"\bfn " + re.escape(("g_" + root).encode()) + rb"\(\)\s*\{\s*crate::go_example::run\(\|\|\s*\{", leaf)
    [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[((?:[ \t]*[0-9]{1,3}[ \t]*,)+)[ \t]*\]\);[ \t]*$", leaf)
    assert bytes(int(item) for item in digits.split(b",")[:-1]) == expected.strip()
    for module in ("go_map.rs", "go_slice.rs", "go_string.rs", "go_example.rs"):
        assert ("src", module) in frozen
    return mapped, frozen


def translate_example(compiler, source, generated, root, work, go, *, proof, check=True):
    return run([compiler, "translate", "--source", source, "--package", ".", "--rust-layout", "legacy",
                "--tests", "examples", "--example-root", root, "--postprocess", "none",
                "--append-profile", "go1.26.3-linux-amd64-v1-heap", "--out", generated],
               work, go, proof=proof, check=check)


def reject_escaped_pipeline(compiler, work, evidence, go, direct):
    raw = b"""package control_test

import (
\t"fmt"
\t"maps"
\t"slices"
)

func Example_bad() {
\tm := map[int]string{1:"x"}
\tfmt.Println(slices.Sorted(maps.Keys(m))[0])
\t// Output:
\t// 1
}
"""
    root = "Example_bad"
    source, generated = work / "rejected-source", work / "rejected-output"
    source.mkdir()
    (source / "go.mod").write_text("module example.invalid/maps-sorted-rejected\n\ngo 1.26.3\n")
    (source / "stub.go").write_text("package control\n")
    (source / "example_test.go").write_bytes(raw)
    (evidence / "rejected-example_test.go.source").write_bytes(raw)
    native = work / "rejected-go-test"
    run(["go","test","-p","1","-gcflags=all=-d=variablemakethreshold=0","-c","-o",native,"."],
        source,go,proof=evidence / "rejected-go-build")
    _, out, err = run([native,"-test.run","^Example_bad$","-test.v"],work,direct,
                      proof=evidence / "rejected-go-run")
    assert b"--- PASS: Example_bad " in out and not err
    status, out, err = translate_example(compiler,source,generated,root,work,go,
        proof=evidence / "rejected-translate",check=False)
    assert status == 2 and not out and not generated.exists() and not generated.is_symlink()
    [diagnostic] = [json.loads(line) for line in err.splitlines()]
    assert diagnostic["code"] == "unsupported" and diagnostic["path"] == "example_test.go"
    assert (source / "example_test.go").read_bytes() == raw
    (evidence / "rejected-result.json").write_text(json.dumps(diagnostic,indent=2)+"\n")


def qualify_body(args):
    compiler, evidence = args.binary, args.evidence
    repo = Path.cwd()
    go = os.environ | dict(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOTELEMETRY="off",
                           GOFLAGS="", GOEXPERIMENT="", GOPROXY="off", GOSUMDB="off", CGO_ENABLED="0",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        go.pop(key, None)
    assert run(["go", "version"], repo, go, proof=evidence / "go-version")[1] == b"go version go1.26.3 linux/amd64\n"
    rev = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], repo, go)[1].decode().strip()
    tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], repo, go)[1].decode().strip()
    assert not os.environ.get("GITHUB_SHA") or rev == os.environ["GITHUB_SHA"]
    goroot = Path(run(["go", "env", "GOROOT"], repo, go)[1].decode().strip())
    original = (goroot / "src/maps/example_test.go").read_bytes()
    license = (goroot / "LICENSE").read_bytes()
    assert sha(license) == LICENSE_SHA
    for path, digest in STOCK.items():
        assert sha((goroot / path).read_bytes()) == digest
    for label, _, root, expected, _ in ROOTS:
        raw = original if label.startswith("stock-") else WITNESS
        assert captured_expected(raw, root) == expected
        (evidence / f"{label}-expected.stdout").write_bytes(expected)
    (evidence / "stock-example_test.go.source").write_bytes(original)
    (evidence / "stock-LICENSE").write_bytes(license)
    (evidence / "witness-example_test.go.source").write_bytes(WITNESS)
    (evidence / "provenance.json").write_text(json.dumps({
        "commit": rev, "tree": tree, "compiler_sha256": sha(compiler.read_bytes()),
        "go_revision": GO_REVISION, "stock_sources": STOCK, "helper_sources": IMPORTS,
        "license_sha256": LICENSE_SHA, "witness_sha256": sha(WITNESS),
        "run_id": os.environ.get("GITHUB_RUN_ID"), "run_attempt": os.environ.get("GITHUB_RUN_ATTEMPT"),
    }, indent=2) + "\n")
    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "--version"], repo, go, proof=evidence / "rust-version")[1].split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-stock-maps-sequences-") as scratch:
        work = Path(scratch).resolve(strict=True)
        tools, empty, home = (work / name for name in ("tools", "empty", "home"))
        for path in (tools, empty, home):
            path.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            binary = shutil.which(name)
            assert binary is not None
            (tools / name).symlink_to(Path(binary).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        base = dict(PATH=str(tools), HOME=str(home), LANG="C", CARGO_HOME=str(home / "cargo"),
                    CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true")
        direct = base | {"PATH": str(empty)}
        assert run(["cargo", "--version"], work, base, proof=evidence / "cargo-version")[1].split()[1] == b"1.93.1"
        for label, pkg, root, expected, values in ROOTS:
            raw = original if label.startswith("stock-") else WITNESS
            source, generated = (work / f"{label}-{kind}" for kind in ("source", "generated"))
            archive = evidence / f"{label}-snapshot"
            source.mkdir()
            (source / "go.mod").write_text(f"module example.invalid/maps-sorted-{label}\n\ngo 1.26.3\n")
            (source / "stub.go").write_text(f"package {pkg}\n")
            (source / "example_test.go").write_bytes(raw)
            native = work / f"{label}-go-test"
            run(["go", "test", "-p", "1", "-gcflags=all=-d=variablemakethreshold=0", "-c", "-o", native, "maps" if label.startswith("stock-") else "."],
                source, go, proof=evidence / f"{label}-go-build")
            _, stdout, stderr = run([native, "-test.run", f"^{root}$", "-test.v"], work, direct,
                                    proof=evidence / f"{label}-go-run")
            assert re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [root.encode()]
            assert f"--- PASS: {root} ".encode() in stdout and not stderr
            native.unlink()
            translate_example(compiler, source, generated, root, work, go, proof=evidence / f"{label}-translate")
            mapped, frozen = freeze(generated, archive, raw, root, expected, values)
            assert (source / "example_test.go").read_bytes() == raw
            shutil.rmtree(source)
            shutil.rmtree(generated)
            assert not (source.exists() or generated.exists() or native.exists())
            profiles = {}
            for mode in ("debug", "release"):
                replica = work / f"{label}-{mode}-verified-rust"
                env = base | {"CARGO_TARGET_DIR": str(work / f"{label}-{mode}-target")}
                profiles[mode] = rust_test(replica, archive, frozen, evidence, label, mode, env, direct, mapped, root)
            (evidence / f"{label}-verified-builds.json").write_text(json.dumps(profiles, indent=2) + "\n")
        reject_escaped_pipeline(compiler, work, evidence, go, direct)
    print("PASS: unchanged stock maps.ExampleKeys/ExampleValues; three distinct authored sorted-slice witnesses and one refusal")


def qualify(args, sessions):
    global _sessions, _evidence
    _sessions, _evidence = sessions, args.evidence
    status = {"passed": False}
    try:
        qualify_body(args)
        status["passed"] = True
    except BaseException as error:
        status["failure"] = type(error).__name__
        raise
    finally:
        custody["record"](args.evidence, "status.json", status)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    parser.add_argument("--cleanup-marker", required=True, type=Path)
    args = parser.parse_args()
    args.binary = args.binary.resolve(strict=True)
    args.evidence = args.evidence.resolve()
    args.cleanup_marker = args.cleanup_marker.resolve()
    args.evidence.mkdir()
    custody["replay_with_custody"](args, qualify)


if __name__ == "__main__":
    main()
