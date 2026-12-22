#!/usr/bin/env python3
"""Replay one untouched Go 1.26.3 slice search Example and its separate witness."""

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
from typing import NamedTuple

HERE = Path(__file__).resolve().parent
run = runpy.run_path(str(HERE / "verify-zero-channel.py"))["run"]
shared = runpy.run_path(str(HERE / "verify-gbe-original-builtins.py"))
read_project, archive_project = shared["readable_project_files"], shared["archive_readable_project"]

GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
STUB = b"package slices\n"
PINS = {
    "src/slices/slices.go": "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
    "src/slices/example_test.go": "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2",
}
INDEX_WITNESS = br'''package main

import (
	"fmt"
	"slices"
)

func main() {
	base := []int{90, 5, 1, 5, 91}
	window := base[1:4]
	tail := window[1:]
	first := slices.Index(window, 5)
	offset := slices.Index(tail, 5)
	alias := base
	alias[1] = 7
	after := slices.Index(window, 5)
	missing := slices.Index(window, -8)
	fmt.Println(first, offset, after, missing)

	var absent []int
	present := []int{}
	nilIndex := slices.Index(absent, 0)
	emptyIndex := slices.Index[[]int, int](present, 0)
	fmt.Println(nilIndex, emptyIndex)
}
'''
CONTAINS_WITNESS = br'''package main

import (
	"fmt"
	"slices"
)

func main() {
	backing := []string{"outside", "\xff\x00", "snow", "tail"}
	window := backing[1:3]
	alias := backing
	needle := "\xff\x00"
	first := slices.Contains(window, needle)
	same := slices.Contains(window, "\xff\x00")
	replacement := slices.Contains(window, "\xef\xbf\xbd\x00")
	outside := slices.Contains(window, "outside")
	alias[1] = "changed"
	fmt.Println(first, same, replacement, outside)
	fmt.Println(slices.Contains(window, needle), slices.Contains(window, "changed"))

	var absent []string
	empty := []string{}
	fmt.Println(slices.Contains(absent, ""), slices.Contains[[]string, string](empty, ""),
		slices.Contains[[]string, string](nil, ""))
}
'''


class SearchExample(NamedTuple):
    name: str
    module_prefix: str
    stock_comments: tuple[bytes, ...]
    witness: bytes
    witness_stdout: bytes
    scan: bytes
    witness_sites: int


CASES = {
    "index": SearchExample(
        "ExampleIndex", "example.invalid/stock-slices-index-",
        (b"\t// 2", b"\t// -1"), INDEX_WITNESS, b"0 1 2 -1\n-1 -1\n",
        b"_g_slice_index_window.with_values(|items| items.iter().position(", 6,
    ),
    "contains": SearchExample(
        "ExampleContains", "example.invalid/stock-slices-contains-",
        (b"\t// true", b"\t// false"), CONTAINS_WITNESS,
        b"true true false false\nfalse true\nfalse false false\n",
        b"_g_slice_contains_window.with_values(|items| items.contains(", 9,
    ),
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2, sort_keys=True) + "\n", encoding="ascii")


def snapshot_manifest(snapshot):
    return [{"path": "/".join(parts), "bytes": len(raw), "sha256": sha(raw)}
            for parts, raw in sorted(snapshot.items())]


def stock_expected(original, case):
    name = re.escape(case.name.encode("ascii"))
    [body] = re.findall(rb"(?m)^func " + name + rb"\(\) \{\n(.*?)^\}$", original, flags=re.DOTALL)
    comments = body.split(b"\t// Output:\n", 1)[1].splitlines()
    assert tuple(comments) == case.stock_comments
    return b"\n".join(line[4:] for line in comments)


def entry_sources(frozen, manifest, mapped, is_example, case):
    """Authenticate the complete legacy entry scaffold under its actual Cargo profile."""
    assert frozen[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    root = Path("src/lib.rs" if is_example else "src/main.rs")
    package = case.module_prefix + ("stock" if is_example else "witness")
    external = package + "_test [" + package + ".test]"
    filenames = {"example_test.go", "stock.go"} if is_example else {"main.go"}
    rows = {r["go"]: r for r in manifest["files"]}
    assert set(rows) == filenames and len(manifest["files"]) == len(filenames)
    assert manifest.get("test_only_packages", []) == ([external] if is_example else [])

    blocks = {}
    selected = None
    for fname, row in rows.items():
        is_test = fname == "example_test.go"
        key = external if is_test else package
        leaf_path = Path("src/ported", fname.removesuffix(".go") + ".rs")
        assert row["package"] == key and row["rust"] == leaf_path.as_posix()
        assert row["role"] == ("test" if is_test else "production")
        pkg, leaf = "p_" + sha(key.encode())[:16], "f_" + sha(fname.encode())[:16]
        group = Path("src/groups", pkg, "mod.rs")
        gate = "#[cfg(test)] " if is_test else ""
        declaration = f'{gate}#[path="groups/{pkg}/mod.rs"] pub mod {pkg};'.encode()
        group_code = f'{gate}#[path="../../{leaf_path.relative_to("src").as_posix()}"] mod {leaf};\n'
        if fname == "main.go":
            group_code += f"pub use {leaf}::{{g_main}};\n"
        block = frozen[group.parts].decode()
        assert block == group_code, f"unexpected generated group: {group}"
        body = frozen[leaf_path.parts]
        if fname == "stock.go":
            assert row["sha256"] == sha(STUB) and body == b"// Generated by go2rust. Do not edit.\n"
        else:
            assert leaf_path == mapped
            if is_test:
                root_body = f"// Generated by go2rust. Do not edit.\n#[test]\nfn g_{case.name}() {{\n"
                assert body.startswith(root_body.encode("ascii"))
            elif fname == "main.go":
                assert body.startswith(b"// Generated by go2rust. Do not edit.\npub fn g_main() {\n")
            selected = group, leaf_path, pkg, leaf
        blocks[declaration] = group

    assert selected is not None
    group, leaf_path, pkg, leaf = selected
    lines = frozen[root.parts].splitlines()
    [header, *declarations] = [line for line in lines if line]
    assert header == (b"#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                      b"non_upper_case_globals, unreachable_code)]")
    assert len(declarations) == len(set(declarations))
    assert set(blocks) <= set(declarations)
    needed = {b"pub mod go_string;", b"pub mod go_slice;"}
    dispatch = (b"#[cfg(test)] mod go_example;" if is_example else
                f"fn main() {{ crate::{pkg}::g_main(); }}".encode())
    assert needed | {dispatch} <= set(declarations)
    # Accept only ordinary generated runtime modules around the exact
    # scaffold, never a preceding standalone attribute or arbitrary code.
    for line in set(declarations) - set(blocks) - {dispatch}:
        runtime = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        assert runtime and ("src", runtime[1].decode() + ".rs") in frozen
    test_name = f"{pkg}::{leaf}::g_{case.name}" if is_example else None
    return (root, group, leaf_path), test_name


def validate_source(frozen, input_bytes, expected, case):
    original = expected is not None
    source = "example_test.go" if original else "main.go"
    assert {("Cargo.toml",), ("Cargo.lock",), ("src", "go_slice.rs")} <= frozen.keys()
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    [row] = [r for r in manifest["files"] if r["go"] == source]
    assert row["role"] == ("test" if original else "production") and row["sha256"] == sha(input_bytes)
    mapped = Path(row["rust"])
    assert not mapped.is_absolute() and mapped.as_posix() == row["rust"]
    assert mapped.parts[:1] == ("src",) and ".." not in mapped.parts and mapped.suffix == ".rs"
    physical = frozen[mapped.parts]
    assert physical.count(case.scan) == (2 if original else case.witness_sites)
    if original:
        roots = json.loads(frozen[("go2rust-test-selection.json",)])["roots"]
        assert [(r["kind"], r["name"], r["go"]) for r in roots if r["selected"]] == [
            ("example", case.name, source)]
        assert re.findall(rb"(?m)^\s*(?:pub(?:\([^()\n]+\))?[ \t]+)?fn g_(Example\w+)\(\)", physical) == [
            case.name.encode("ascii")]
        assert physical.count(b"crate::go_example::run(|| {") == 1
        [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", physical)
        assert bytes(int(d) for d in digits.split(b",") if d.strip()) == expected
    return entry_sources(frozen, manifest, mapped, original, case)


def regular_dep_info(path):
    def identity(info):
        return (info.st_dev, info.st_ino, info.st_mode, info.st_nlink,
                info.st_size, info.st_mtime_ns, info.st_ctime_ns)

    before = path.lstat()
    assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 < before.st_size <= 256 * 1024
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as stream:
        opened = os.fstat(stream.fileno())
        assert identity(opened) == identity(before)
        raw = stream.read(opened.st_size + 1)
        assert len(raw) == opened.st_size
        assert identity(os.fstat(stream.fileno())) == identity(path.lstat()) == identity(opened)
    return raw


def exact_binary(log, profile, target, crate, frozen, chain, is_example, required_runtime=None):
    records = [json.loads(line) for line in log.splitlines() if line]
    assert [r["success"] for r in records if r["reason"] == "build-finished"] == [True]
    [row] = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")
             and r["profile"]["test"] is is_example and r["target"]["kind"] == (["lib"] if is_example else ["bin"])]
    binary = Path(row["executable"])
    name = row["target"]["name"]
    deps = target / profile / "deps"
    assert row["fresh"] is False and row["manifest_path"] == str(crate / "Cargo.toml")
    assert binary.is_file() and not binary.is_symlink() and binary.resolve(strict=True) == binary
    assert deps.resolve(strict=True) == deps
    rx = re.escape(name.replace("-", "_")) + r"-[0-9a-f]+"
    if is_example:
        assert binary.parent == deps and re.fullmatch(rx, binary.name)
        linked = binary
    else:
        assert binary.parent == deps.parent and binary.name == name
        entries = list(deps.iterdir())
        assert len(entries) <= 64
        [linked] = [p for p in entries if re.fullmatch(rx, p.name)
                    and not p.is_symlink() and p.is_file() and p.samefile(binary)]
    raw = regular_dep_info(linked.with_suffix(".d"))
    rule = str(linked).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [inputs] = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
    sources = {(crate / re.sub(r"\\(.)", r"\1", token)).resolve(strict=True)
               for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)}
    entry = crate / chain[0]
    assert Path(row["target"]["src_path"]) == entry and entry.resolve(strict=True) == entry
    all_verified = {crate.joinpath(*parts) for parts in frozen if parts[-1].endswith(".rs")}
    runtime = required_runtime
    if runtime is None:
        runtime = (Path("src/go_string.rs"), Path("src/go_slice.rs"))
        if is_example:
            runtime += (Path("src/go_example.rs"),)
    assert {crate / path for path in (*chain, *runtime)} <= sources
    assert {p for p in sources if p.suffix == ".rs"} <= all_verified
    return binary, raw


def replay(work, evidence, label, archive, frozen, chain, test_name, profile, rust, direct, native):
    example = label == "stock"
    tag = f"rust-{label}-{profile}"
    crate = work / f"{tag}-crate"
    target = work / f"{tag}-target"
    assert not target.exists() and not target.is_symlink()
    archive_project(crate, frozen)

    def verify_copies():
        assert read_project(archive) == frozen and read_project(crate) == frozen

    verify_copies()
    action = ["test", "--no-run", "--lib"] if example else ["build"]
    profile_flag = ["--release"] if profile == "release" else []
    try:
        _, stdout, _ = run(["cargo", *action, "--offline", "--locked", "--message-format=json", *profile_flag],
                           crate, rust | {"CARGO_TARGET_DIR": str(target)}, proof=evidence / f"{tag}-build")
    finally:
        verify_copies()
    exe, dep = exact_binary(stdout, profile, target, crate, frozen, chain, example)
    dep_receipt = evidence / f"{tag}.rustc-dep-info"
    with dep_receipt.open("xb") as stream:
        assert stream.write(dep) == len(dep)
    if example:
        _, listing, stderr = run([exe, "--list", "--format", "terse"], work, direct,
                                 proof=evidence / f"{tag}-list")
        [root] = [row[:-6] for row in listing.decode().splitlines() if row.endswith(": test")]
        assert root == test_name
        assert not stderr and b": benchmark" not in listing
        status, actual_out, actual_err = run(
            [exe, "--exact", root, "--nocapture", "--test-threads", "1"], work, direct,
            proof=evidence / f"{tag}-runtime")
        assert status == 0 and actual_err == native[1] == b""
        assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", actual_out) == [root.encode()]
        assert b"1 passed; 0 failed" in actual_out
    else:
        root = None
        status, actual_out, actual_err = run([exe], work, direct, proof=evidence / f"{tag}-runtime")
        assert status == 0 and (actual_out, actual_err) == native
    verify_copies()
    assert regular_dep_info(dep_receipt) == dep
    write_json(evidence / f"{tag}-receipt.json", {
        "root": root, "profile": profile, "exit_status": status,
        "comparison": "original captured assertion; harness status and exact stderr" if example else "exact stdout and stderr",
        "required_chain": {path.as_posix(): sha(frozen[path.parts]) for path in chain},
        "cargo_rust_entry": chain[0].as_posix(),
        "dep_info": dep_receipt.name, "dep_info_sha256": sha(dep),
        "verified_archive_and_private_clone": True,
    })


def main():
    assert __debug__, "do not disable verifier assertions"
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", required=True, type=Path)
    p.add_argument("--evidence", required=True, type=Path)
    p.add_argument("--case", choices=tuple(CASES), default="index")
    args = p.parse_args()
    case = CASES[args.case]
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
    stock = {path: (goroot / path).read_bytes() for path in PINS}
    assert {path: sha(raw) for path, raw in stock.items()} == PINS
    original = stock["src/slices/example_test.go"]
    expected = stock_expected(original, case)
    for path, raw in stock.items():
        dst = evidence / "original" / path
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_bytes(raw)
    (evidence / "stock-expected.stdout").write_bytes(expected + b"\n")
    (evidence / "witness.go.source").write_bytes(case.witness)
    (evidence / "witness-expected.stdout").write_bytes(case.witness_stdout)
    commit = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], repo, go)[1].decode().strip()
    tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], repo, go)[1].decode().strip()
    assert not os.environ.get("GITHUB_SHA") or commit == os.environ["GITHUB_SHA"]
    write_json(evidence / "provenance.json", {
        "compiler_commit": commit, "compiler_tree": tree, "compiler_sha256": sha(binary.read_bytes()),
        "go_commit": GO_REVISION, "pins": PINS, "stock_root": case.name, "witness_sha256": sha(case.witness),
        "scope": "exact original selected Example and separate ordinary typed witness, not full slices",
    })

    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "--version"], repo, go, proof=evidence / "rust-version")[1].split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix=f"rusty-gopher-stock-slices-{args.case}-") as temp:
        work = Path(temp).resolve(strict=True)
        tools, empty, home = (work / n for n in ("tools", "empty-path", "home"))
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

        stock_exe = work / "stock-go-test"
        run(["go", "test", "-p", "1", "-c", "-o", stock_exe, "slices"], work, go, proof=evidence / "go-stock-build")
        _, out, err = run([stock_exe, "-test.run", f"^{case.name}$", "-test.v", "-test.count=1"], work, direct,
                          proof=evidence / "go-stock-runtime")
        assert re.findall(rb"(?m)^=== RUN   (\S+)$", out) == [case.name.encode("ascii")]
        assert re.findall(rb"(?m)^--- PASS: (\S+) \(", out) == [case.name.encode("ascii")] and not err
        native = {"stock": (out, err)}
        stock_exe.unlink()
        assert not os.path.lexists(stock_exe)

        pending = {}
        for label, source_name, source_bytes in (("stock", "example_test.go", original), ("witness", "main.go", case.witness)):
            source, generated = work / f"{label}-source", work / f"{label}-translated"
            source.mkdir()
            (source / "go.mod").write_text(f"module {case.module_prefix}{label}\n\ngo 1.26.3\n")
            (source / source_name).write_bytes(source_bytes)
            if label == "stock":
                (source / "stock.go").write_bytes(STUB)
                selection = ["--tests", "examples", "--example-root", case.name]
            else:
                selection = ["--tests", "omit"]
                exe = work / "witness-go"
                run(["go", "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", exe, "."], source, go,
                    proof=evidence / "go-witness-build")
                _, out, err = run([exe], work, direct, proof=evidence / "go-witness-runtime")
                assert (out, err) == (case.witness_stdout, b"")
                native[label] = out, err
                exe.unlink()
                assert not os.path.lexists(exe)
            run([binary, "translate", "--source", source, "--package", ".", "--rust-layout", "legacy",
                 *selection, "--postprocess", "none", "--out", generated], work, go,
                proof=evidence / f"translate-{label}")
            archive = evidence / f"generated-{label}"
            emitted = read_project(generated)
            archive_project(archive, emitted)
            frozen = read_project(archive)
            assert frozen == emitted
            write_json(evidence / f"snapshot-{label}.json", snapshot_manifest(frozen))
            chain, test_name = validate_source(frozen, source_bytes, expected if label == "stock" else None, case)
            write_json(evidence / f"compiled-source-chain-{label}.json", {
                "source_sha256": {path.as_posix(): sha(frozen[path.parts]) for path in chain},
                "test_name": test_name,
            })
            assert (source / source_name).read_bytes() == source_bytes
            shutil.rmtree(source)
            shutil.rmtree(generated)
            assert not (source.exists() or generated.exists())
            pending[label] = archive, frozen, chain, test_name
        for profile in ("debug", "release"):
            for label, (archive, frozen, chain, test_name) in pending.items():
                replay(work, evidence, label, archive, frozen, chain, test_name, profile, rust, direct, native[label])
    print(f"PASS: unchanged {case.name} and separate typed window, alias, nil and empty witness")


if __name__ == "__main__":
    main()
