#!/usr/bin/env python3
"""Replay three untouched Go 1.26.3 direct slice iterator Examples, not all of slices."""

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
ROOTS = ("ExampleAll", "ExampleBackward", "ExampleValues")
SOURCE = "example_test.go"
ITER_SOURCES = {
    "src/slices/iter.go": "986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
    "src/iter/iter.go": "ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019",
}
PINS = {
    "src/slices/example_test.go": "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2",
    **ITER_SOURCES,
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def write_json(dst, obj):
    dst.write_text(json.dumps(obj, indent=2, sort_keys=True) + "\n")


def read_dep_info(path):
    before = path.lstat()
    assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 < before.st_size <= 256 * 1024

    def identity(info):
        return (info.st_dev, info.st_ino, info.st_mode, info.st_nlink, info.st_size,
                info.st_mtime_ns, info.st_ctime_ns)

    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as stream:
        opened = os.fstat(stream.fileno())
        assert identity(opened) == identity(before)
        raw = stream.read(opened.st_size + 1)
        assert len(raw) == opened.st_size
        assert identity(os.fstat(stream.fileno())) == identity(path.lstat()) == identity(opened)
    return raw


def expected_outputs(original):
    expected = {}
    for root in ROOTS:
        body = original.split(f"func {root}() {{\n".encode(), 1)[1].split(b"\n}\n", 1)[0]
        comments = body.split(b"\t// Output:\n", 1)[1].splitlines()
        assert len(comments) == 3 and all(line.startswith(b"\t// ") for line in comments)
        expected[root] = b"\n".join(line[4:] for line in comments)
    return expected


def selected_source(frozen, original, expected):
    rows = json.loads(frozen[("go2rust-test-selection.json",)])["roots"]
    selected = sorted((r["kind"], r["name"], r["go"]) for r in rows if r["selected"])
    assert selected == [("example", root, SOURCE) for root in ROOTS]
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    [row] = [r for r in manifest["files"] if r["go"] == SOURCE]
    assert row["role"] == "test" and row["sha256"] == sha(original)
    mapped = Path(row["rust"])
    assert not mapped.is_absolute() and mapped.as_posix() == row["rust"]
    assert mapped.parts[:1] == ("src",) and ".." not in mapped.parts and mapped.suffix == ".rs"
    for direction in ("forward", "backward"):
        profile = json.loads(frozen[(f"go2rust-slices-{direction}-profile.json",)])
        assert profile == {"go_version": "go1.26.3", "go_source_sha256": ITER_SOURCES}

    raw = frozen[mapped.parts]
    functions = list(re.finditer(rb"(?m)^[ \t]*(?:pub(?:\([^()\n]+\))?[ \t]+)?fn g_(Example\w+)\(\)\s*\{", raw))
    assert sorted(match[1].decode() for match in functions) == list(ROOTS)
    assert raw.count(b"crate::go_example::run(|| {") == len(ROOTS)
    for number, match in enumerate(functions):
        end = functions[number + 1].start() if number + 1 < len(functions) else len(raw)
        region = raw[match.start():end]
        root = match[1].decode()
        assert region.count(b"crate::go_example::run(|| {") == 1
        assert region.count(b"let _grange =") == 1
        assert region.count(b"let _grvalue = _grange.get(_gri as usize);") == 1
        assert region.count(b"0i64.._grange.len()") == 1
        assert region.count(b"(0i64.._grange.len()).rev()") == (1 if root == "ExampleBackward" else 0)
        index_slots = 0 if root == "ExampleValues" else 1
        assert region.count(b"let mut g_i = _gri;") == index_slots
        assert len(re.findall(rb"\blet(?:[ \t]+mut)?[ \t]+g_i[ \t]*[:=]", region)) == index_slots
        assert region.count(b"let mut g_v = _grvalue;") == 1
        assert len(re.findall(rb"\blet(?:[ \t]+mut)?[ \t]+g_v[ \t]*[:=]", region)) == 1
        [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", region)
        assert bytes(int(i) for i in digits.split(b",") if i.strip()) == expected[root]
    return mapped

def replay(work, evidence, archive, frozen, mapped, mode, build_env, direct):
    crate = work / f"verified-rust-{mode}"
    target = work / f"target-{mode}"
    assert not target.exists() and not target.is_symlink()
    archive_project(crate, frozen)

    def check_bytes():
        assert read_project(archive) == frozen and read_project(crate) == frozen

    check_bytes()
    flags = ["--release"] if mode == "release" else []
    _, output, _ = run(["cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                        "--message-format=json", *flags], crate,
                       build_env | {"CARGO_TARGET_DIR": str(target)}, proof=evidence / f"rust-{mode}-build")
    check_bytes()
    events = [json.loads(line) for line in output.splitlines() if line]
    assert [r["success"] for r in events if r["reason"] == "build-finished"] == [True]
    [row] = [r for r in events if r["reason"] == "compiler-artifact" and r.get("executable")
             and r["profile"]["test"] is True and r["target"]["kind"] == ["lib"]]
    exe = Path(row["executable"])
    crate_name = row["target"]["name"].replace("-", "_")
    assert row["fresh"] is False and row["manifest_path"] == str(crate / "Cargo.toml")
    assert exe.parent == target / mode / "deps" and exe.parent.resolve(strict=True) == exe.parent
    assert re.fullmatch(re.escape(crate_name) + r"-[0-9a-f]+", exe.name)
    assert exe.is_file() and not exe.is_symlink()
    entry = Path(row["target"]["src_path"])
    assert entry.is_relative_to(crate / "src") and entry.is_file() and not entry.is_symlink()
    dep = read_dep_info(exe.with_suffix(".d"))
    archived_dep = evidence / f"rust-{mode}.rustc-dep-info"
    with archived_dep.open("xb") as output:
        assert output.write(dep) == len(dep)
    rule = str(exe).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [inputs] = [line[len(rule):] for line in dep.decode().splitlines() if line.startswith(rule)]
    dependencies = {(crate / re.sub(r"\\(.)", r"\1", token)).resolve()
                    for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)}
    source_files = {crate.joinpath(*p).resolve(strict=True) for p in frozen if p[-1].endswith(".rs")}
    assert {entry.resolve(strict=True), (crate / mapped).resolve(strict=True)} <= dependencies
    assert {p for p in dependencies if p.suffix == ".rs"} <= source_files

    _, listing, stderr = run([exe, "--list", "--format", "terse"], work, direct,
                             proof=evidence / f"rust-{mode}-list")
    lines = listing.decode().splitlines()
    actual = [line[:-6] for line in lines if line.endswith(": test")]
    keys = [name.rsplit("::", 1)[-1] for name in actual]
    assert sorted(keys) == ["g_" + root for root in ROOTS]
    assert not stderr and not any(line.endswith(": benchmark") for line in lines)
    names = dict(zip(keys, actual))
    seen = {}
    for root in ROOTS:
        name = names["g_" + root]
        status, stdout, stderr = run([exe, "--exact", name, "--nocapture", "--test-threads", "1"],
                                     work, direct, proof=evidence / f"rust-{mode}-{root}")
        assert status == 0 and not stderr
        assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", stdout) == [name.encode()]
        assert b"1 passed; 0 failed" in stdout
        check_bytes()
        seen[root] = {"root": name, "exit_status": status, "runtime_stderr_bytes": len(stderr)}
    assert read_dep_info(archived_dep) == dep
    write_json(evidence / f"rust-{mode}-receipt.json", {
        "selected_roots": seen, "verified_archive_and_private_clone": True,
        "physical_test_sha256": sha(frozen[mapped.parts]),
        "dep_info": archived_dep.name, "dep_info_sha256": sha(dep),
    })

def main():
    assert __debug__, "run without disabling verifier assertions"
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", required=True, type=Path)
    p.add_argument("--evidence", required=True, type=Path)
    args = p.parse_args()
    binary, evidence = args.binary.resolve(strict=True), args.evidence.resolve()
    evidence.mkdir()
    repo = Path.cwd()
    go = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "CGO_ENABLED": "0",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOMAXPROCS": "2",
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "GOCACHEPROG", "RUSTFLAGS",
                "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        go.pop(key, None)
    assert run(["go", "version"], repo, go, proof=evidence / "go-version")[1] == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(run(["go", "env", "GOROOT"], repo, go)[1].decode().strip())
    stock = {p: (goroot / p).read_bytes() for p in PINS}
    assert {p: sha(b) for p, b in stock.items()} == PINS
    original = stock["src/slices/example_test.go"]
    expected = expected_outputs(original)
    for path, raw in stock.items():
        out = evidence / "original" / path
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_bytes(raw)
    for root, output in expected.items():
        (evidence / f"{root}-expected.stdout").write_bytes(output + b"\n")
    commit = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], repo, go)[1].decode().strip()
    tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], repo, go)[1].decode().strip()
    assert not os.environ.get("GITHUB_SHA") or commit == os.environ["GITHUB_SHA"]
    write_json(evidence / "provenance.json", {
        "compiler_commit": commit, "compiler_tree": tree, "compiler_sha256": sha(binary.read_bytes()),
        "go_commit": GO_REVISION, "pins": PINS, "stock_roots": ROOTS,
        "scope": "three original stock Examples; direct slice range only, no iterator values or fixture caller",
    })

    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "--version"], repo, go, proof=evidence / "rust-version")[1].split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-stock-slice-iterators-") as temp:
        work = Path(temp).resolve(strict=True)
        tools, empty, home = (work / name for name in ("tools", "empty-path", "home"))
        for path in (tools, empty, home):
            path.mkdir()
        for name in ("rustc", "rustdoc", "cargo"):
            (tools / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            path = shutil.which(name)
            assert path is not None
            (tools / name).symlink_to(Path(path).resolve(strict=True))
        rust = dict(PATH=str(tools), HOME=str(home), LANG="C", CARGO_HOME=str(home / "cargo"),
                    CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true")
        direct = rust | {"PATH": str(empty)}
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        assert run(["cargo", "--version"], work, rust, proof=evidence / "cargo-version")[1].split()[1] == b"1.93.1"
        native = work / "stock-go-test"
        run(["go", "test", "-p", "1", "-c", "-o", native, "slices"], work, go, proof=evidence / "go-build")
        for root in ROOTS:
            status, stdout, stderr = run([native, "-test.run", f"^{root}$", "-test.v", "-test.count=1"],
                                         work, direct, proof=evidence / f"go-{root}")
            assert status == 0 and not stderr
            assert re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [root.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\S+) \(", stdout) == [root.encode()]
        native.unlink()

        source, generated = work / "source", work / "translated"
        source.mkdir()
        (source / "go.mod").write_text("module example.invalid/direct-stock-slice-iterators\n\ngo 1.26.3\n")
        (source / "stock.go").write_text("package slices\n")
        (source / SOURCE).write_bytes(original)
        roots = [arg for root in ROOTS for arg in ("--example-root", root)]
        run([binary, "translate", "--source", source, "--package", ".", "--rust-layout", "legacy",
             "--tests", "examples", *roots, "--postprocess", "none", "--out", generated],
            work, go, proof=evidence / "translate")
        archive = evidence / "generated"
        emitted = read_project(generated)
        archive_project(archive, emitted)
        frozen = read_project(archive)
        assert frozen == emitted and {"Cargo.toml", "Cargo.lock"} <= {p[0] for p in frozen if len(p) == 1}
        write_json(evidence / "snapshot.json", [
            {"path": "/".join(p), "size": len(b), "sha256": sha(b)} for p, b in sorted(frozen.items())
        ])
        mapped = selected_source(frozen, original, expected)
        assert (source / SOURCE).read_bytes() == original
        shutil.rmtree(source)
        shutil.rmtree(generated)
        assert not (source.exists() or generated.exists() or native.exists())
        for mode in ("debug", "release"):
            replay(work, evidence, archive, frozen, mapped, mode, rust, direct)
    print("PASS: unchanged All, Backward and Values stock Examples, Go and Go-free Rust")


if __name__ == "__main__":
    main()
