#!/usr/bin/env python3
"""Unchanged stock Go maps.ExampleEqual, selected parity, and refusal controls."""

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
run = runpy.run_path(str(HERE / "verify-zero-channel.py"))["run"]
shared = runpy.run_path(str(HERE / "verify-gbe-original-builtins.py"))
read_project, archive_project = shared["readable_project_files"], shared["archive_readable_project"]

GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
EXAMPLE_SHA = "dc3a050e84a7a323580494541230a9c8b1418ced67cfb8a707370510ac36ba5a"
MAPS_SHA = "0f69acac135baa8b644e2479e514835b4d991bcc894916c2e34b8739a171fce2"
LICENSE_SHA = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
EXPECTED = b"true\nfalse\n"
WITNESS_EXPECTED = b"true\nfalse\ntrue\nfalse\ntrue\nfalse\n"
WITNESS = r"""package control_test

import (
	"fmt"
	m "maps"
)

func Example_mapEquality() {
	var absent map[int]string
	empty := map[int]string{}
	fmt.Println(m.Equal(absent, empty))

	zeroHere := map[int]string{1: ""}
	zeroThere := map[int]string{2: ""}
	fmt.Println(m.Equal(zeroHere, zeroThere))

	raw := map[int]string{-2: "雪\x00\xff"}
	same := map[int]string{-2: "雪\x00\xff"}
	different := map[int]string{-2: "雪\x00\xfe"}
	fmt.Println(m.Equal[map[int]string, map[int]string, int, string](raw, same))
	fmt.Println(m.Equal(raw, different))

	alias := raw
	alias[-2] = "changed"
	fmt.Println(m.Equal(raw, alias))
	fmt.Println(m.Equal(raw, same))
	// Output:
	// true
	// false
	// true
	// false
	// true
	// false
}
""".encode()


def sha(payload):
    return hashlib.sha256(payload).hexdigest()


def captured_expected(raw, root):
    body = raw.split(f"func {root}() {{".encode(), 1)[1].split(b"\n}\n", 1)[0]
    comments = body.split(b"\t// Output:\n", 1)[1].splitlines()
    assert all(line.startswith(b"\t// ") for line in comments)
    return b"\n".join(line[4:] for line in comments) + b"\n"


def freeze(generated, archived, raw, root, expected, comparisons):
    snapshot = read_project(generated)
    archive_project(archived, snapshot)
    frozen = read_project(archived)
    assert frozen == snapshot, "retained archive bytes differ from the emitted project"
    snapshot = frozen
    records = [{"path": "/".join(p), "bytes": len(b), "sha256": sha(b)} for p, b in sorted(snapshot.items())]
    archived.with_suffix(".json").write_text(json.dumps(records, indent=2) + "\n")
    manifest = json.loads(snapshot[("go2rust-manifest.json",)])
    [row] = [r for r in manifest["files"] if r["go"] == "example_test.go"]
    assert row["role"] == "test" and row["sha256"] == sha(raw)
    mapped = Path(row["rust"])
    assert not mapped.is_absolute() and mapped.as_posix() == row["rust"]
    assert mapped.parts[:1] == ("src",) and ".." not in mapped.parts and mapped.suffix == ".rs"
    roots = json.loads(snapshot[("go2rust-test-selection.json",)])["roots"]
    assert [(r["kind"], r["name"]) for r in roots if r["selected"]] == [("example", root)]
    leaf = snapshot[mapped.parts]
    assert leaf.count(b"_g_map_left.equal_contents(&_g_map_right)") == comparisons
    assert b"pub(crate) fn equal_contents(&self, other: &Self) -> bool" in snapshot[("src", "go_map.rs")]
    assert leaf.count(b"crate::go_example::run(|| {") == 1
    assert re.search(rb"\bfn " + re.escape(("g_" + root).encode()) + rb"\(\)\s*\{\s*crate::go_example::run\(\|\|\s*\{", leaf)
    [digits] = re.findall(
        rb"(?m)^[ \t]*\},[ \t]*&\[((?:[ \t]*[0-9]{1,3}[ \t]*,)+)[ \t]*\]\);[ \t]*$",
        leaf,
    )
    assert bytes(int(item) for item in digits.split(b",")[:-1]) == expected.strip()
    return mapped, snapshot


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
    assert {entry.resolve(strict=True), (crate / mapped).resolve(strict=True)} <= allowed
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


def translate_example(compiler, source, generated, root, work, go, *, proof, check=True):
    return run([compiler, "translate", "--source", source, "--package", ".", "--rust-layout", "legacy",
                "--tests", "examples", "--example-root", root, "--postprocess", "none", "--out", generated],
               work, go, proof=proof, check=check)


def rejected_example_calls(compiler, work, evidence, go, direct):
    root = "Example_mapEquality"
    local_b = '\tb := map[int]string{1: "x"}\n'
    cases = (
        ("assigned-result", "", local_b, "\tequal := m.Equal(a, b)\n\tfmt.Println(equal)\n", "true"),
        ("additional-print-operand", "", local_b, "\tfmt.Println(m.Equal(a, b), 7)\n", "true 7"),
        ("package-map-operand", "var shared map[int]string\n\n", "", "\tfmt.Println(m.Equal(a, shared))\n", "false"),
    )
    results = {}
    for label, global_decl, setup, call, expected in cases:
        raw = ('package control_test\n\nimport (\n\t"fmt"\n\tm "maps"\n)\n\n'
               f'{global_decl}func {root}() {{\n\ta := map[int]string{{1: "x"}}\n'
               f'{setup}{call}\t// Output:\n\t// {expected}\n}}\n').encode()
        assert captured_expected(raw, root) == (expected + "\n").encode()
        source, generated = (work / f"{label}-{kind}" for kind in ("source", "generated"))
        source.mkdir()
        (source / "go.mod").write_text("module example.invalid/maps-equal-control\n\ngo 1.26.3\n")
        (source / "stub.go").write_text("package control\n")
        fixture = source / "example_test.go"
        fixture.write_bytes(raw)
        (evidence / f"{label}-example_test.go.source").write_bytes(raw)
        native = work / f"{label}-go-test"
        run(["go", "test", "-p", "1", "-c", "-o", native, "."], source, go, proof=evidence / f"{label}-go-build")
        _, stdout, stderr = run([native, "-test.run", f"^{root}$", "-test.v"], work, direct,
                                proof=evidence / f"{label}-go-run")
        assert re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [root.encode()]
        assert f"--- PASS: {root} ".encode() in stdout and not stderr

        status, stdout, stderr = translate_example(
            compiler, source, generated, root, work, go, proof=evidence / f"{label}-translate", check=False)
        assert status == 2 and not stdout and not generated.exists() and not generated.is_symlink(), label
        assert fixture.read_bytes() == raw
        [(line, text)] = [(i, text) for i, text in enumerate(raw.splitlines(), 1) if b"m.Equal(" in text]
        [diagnostic_line] = stderr.splitlines()
        diagnostic = json.loads(diagnostic_line)
        assert (diagnostic["code"], diagnostic["path"], diagnostic["line"], diagnostic["column"],
                diagnostic["detail"]) == ("unsupported", "example_test.go", line, text.index(b"Equal(") + 1,
                                           "generic function values are not lowered"), (label, diagnostic)
        results[label] = {"source_sha256": sha(raw), "translation_status": status, "diagnostic": diagnostic}
    (evidence / "rejected-example-calls.json").write_text(json.dumps(results, indent=2) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    compiler, evidence = args.binary.resolve(strict=True), args.evidence.resolve()
    evidence.mkdir()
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
    assert sha(original) == EXAMPLE_SHA and sha(license) == LICENSE_SHA
    assert sha((goroot / "src/maps/maps.go").read_bytes()) == MAPS_SHA
    assert captured_expected(original, "ExampleEqual") == EXPECTED
    assert captured_expected(WITNESS, "Example_mapEquality") == WITNESS_EXPECTED
    (evidence / "stock-example_test.go.source").write_bytes(original)
    (evidence / "stock-LICENSE").write_bytes(license)
    (evidence / "witness-example_test.go.source").write_bytes(WITNESS)
    (evidence / "stock-expected.stdout").write_bytes(EXPECTED)
    (evidence / "witness-expected.stdout").write_bytes(WITNESS_EXPECTED)
    (evidence / "provenance.json").write_text(json.dumps({
        "commit": rev, "tree": tree, "compiler_sha256": sha(compiler.read_bytes()),
        "go_revision": GO_REVISION, "stock_example_sha256": EXAMPLE_SHA, "stock_maps_sha256": MAPS_SHA,
        "license_sha256": LICENSE_SHA, "witness_sha256": sha(WITNESS),
        "run_id": os.environ.get("GITHUB_RUN_ID"), "run_attempt": os.environ.get("GITHUB_RUN_ATTEMPT"),
    }, indent=2) + "\n")
    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "--version"], repo, go, proof=evidence / "rust-version")[1].split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-stock-maps-equal-") as scratch:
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
        for label, pkg, raw, root, expected, count in (
            ("stock", "maps", original, "ExampleEqual", EXPECTED, 2),
            ("witness", "control", WITNESS, "Example_mapEquality", WITNESS_EXPECTED, 6),
        ):
            source, generated = (work / f"{label}-{kind}" for kind in ("source", "generated"))
            archive = evidence / f"{label}-snapshot"
            source.mkdir()
            (source / "go.mod").write_text(f"module example.invalid/maps-equal-{label}\n\ngo 1.26.3\n")
            (source / "stub.go").write_text(f"package {pkg}\n")
            (source / "example_test.go").write_bytes(raw)
            native = work / f"{label}-go-test"
            run(["go", "test", "-p", "1", "-c", "-o", native, "maps" if label == "stock" else "."],
                source, go, proof=evidence / f"{label}-go-build")
            _, stdout, stderr = run([native, "-test.run", f"^{root}$", "-test.v"], work, direct,
                                    proof=evidence / f"{label}-go-run")
            assert re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [root.encode()]
            assert f"--- PASS: {root} ".encode() in stdout and not stderr
            native.unlink()
            translate_example(compiler, source, generated, root, work, go, proof=evidence / f"{label}-translate")
            mapped, frozen = freeze(generated, archive, raw, root, expected, count)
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
        rejected_example_calls(compiler, work, evidence, go, direct)
    print("PASS: unchanged stock maps.ExampleEqual, distinct parity witness, and 3 selected Example refusals")


if __name__ == "__main__":
    main()
