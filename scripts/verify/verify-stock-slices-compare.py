#!/usr/bin/env python3
"""Replay untouched Go 1.26.3 ExampleCompare and a separate ordinary typed witness."""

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
EXAMPLE = "ExampleCompare"
MODULE = "example.invalid/stock-slices-compare-"
STUB = b"package slices\n"
ADAPTER = "slices.Compare (borrowed builtin []int or raw-byte []string)"
PINS = {
    "src/slices/slices.go": "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
    "src/cmp/cmp.go": "9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
    "src/slices/example_test.go": "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2",
}
WITNESS = br'''package main

import (
	"fmt"
	order "slices"
)

func left(data, trace []int) []int {
	trace[0] = trace[0]*10 + 1
	return data[1:3]
}

func right(data, trace []int) []int {
	trace[0] = trace[0]*10 + 2
	data[1] = 7
	return data[1:3]
}

func main() {
	data := []int{100, 1, 9, 777}
	trace := []int{0}
	result := order.Compare(left(data, trace), right(data, trace))
	fmt.Println(result, trace[0], data[1], data[0], data[3])

	windows := []int{111, 1, 2, 2, 999}
	short := windows[1:3]
	long := windows[1:4]
	offset := windows[2:4]
	fmt.Println(order.Compare[[]int, int](short, long), order.Compare(long, short),
		order.Compare(short, short), order.Compare(offset, short))

	var absent []int
	present := []int{}
	fmt.Println(order.Compare(absent, present), order.Compare[[]int, int](nil, nil),
		order.Compare(absent, []int{1}))

	fmt.Println(order.Compare([]string{"\xff"}, []string{"\xfe"}),
		order.Compare([]string{"\x00A"}, []string{"\x00a"}),
		order.Compare([]string{"\u00e9"}, []string{"z"}),
		order.Compare([]string{"same"}, []string{"same", ""}))

	lo := []int{-9223372036854775808}
	hi := []int{9223372036854775807}
	fmt.Println(order.Compare(lo, hi), order.Compare(hi, lo))
}
'''
WITNESS_STDOUT = b"0 12 7 100 777\n-1 1 0 1\n0 0 -1\n1 -1 1 -1\n-1 1\n"


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2, sort_keys=True) + "\n", encoding="ascii")


def snapshot_manifest(snapshot):
    return [{"path": "/".join(parts), "bytes": len(raw), "sha256": sha(raw)}
            for parts, raw in sorted(snapshot.items())]


def stock_expected(original):
    [body] = re.findall(rb"(?m)^func ExampleCompare\(\) \{\n(.*?)^\}$", original, flags=re.DOTALL)
    comments = body.split(b"\t// Output:\n", 1)[1].splitlines()
    assert len(comments) == 4 and all(line.startswith(b"\t// ") for line in comments)
    return b"\n".join(line[4:] for line in comments)


def entry_sources(frozen, manifest, mapped, is_example):
    """Authenticate the complete legacy entry scaffold under its actual Cargo profile."""
    assert frozen[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    root = Path("src/lib.rs" if is_example else "src/main.rs")
    package = MODULE + ("stock" if is_example else "witness")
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
            group_code += f"pub use {leaf}::{{g_left,g_right,g_main}};\n"
        block = frozen[group.parts].decode()
        assert block == group_code, f"unexpected generated group: {group}"
        body = frozen[leaf_path.parts]
        if fname == "stock.go":
            assert row["sha256"] == sha(STUB) and body == b"// Generated by go2rust. Do not edit.\n"
        else:
            assert leaf_path == mapped
            if is_test:
                assert body.startswith(b"// Generated by go2rust. Do not edit.\n#[test]\nfn g_ExampleCompare() {\n")
            elif fname == "main.go":
                assert len(re.findall(rb"(?m)^\}\n(pub fn g_main\(\) \{)\n", body)) == 1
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
    needed = {b"pub mod go_string;", b"pub mod go_slice;", b"pub mod go_slices;"}
    dispatch = (b"#[cfg(test)] mod go_example;" if is_example else
                f"fn main() {{ crate::{pkg}::g_main(); }}".encode())
    assert needed | {dispatch} <= set(declarations)
    # Accept only ordinary generated runtime modules around the exact
    # scaffold, never a preceding standalone attribute or arbitrary code.
    for line in set(declarations) - set(blocks) - {dispatch}:
        runtime = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        assert runtime and ("src", runtime[1].decode() + ".rs") in frozen
    test_name = f"{pkg}::{leaf}::g_{EXAMPLE}" if is_example else None
    return (root, group, leaf_path), test_name


def validate_source(frozen, input_bytes, expected):
    original = expected is not None
    source = "example_test.go" if original else "main.go"
    assert {("Cargo.toml",), ("Cargo.lock",), ("src", "go_slices.rs")} <= frozen.keys()
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    [row] = [r for r in manifest["files"] if r["go"] == source]
    assert row["role"] == ("test" if original else "production") and row["sha256"] == sha(input_bytes)
    mapped = Path(row["rust"])
    assert not mapped.is_absolute() and mapped.as_posix() == row["rust"]
    assert mapped.parts[:1] == ("src",) and ".." not in mapped.parts and mapped.suffix == ".rs"
    physical = frozen[mapped.parts]
    assert physical.count(b"crate::go_slices::compare_ordered(") == (4 if original else 14)
    if original:
        roots = json.loads(frozen[("go2rust-test-selection.json",)])["roots"]
        assert [(r["kind"], r["name"], r["go"]) for r in roots if r["selected"]] == [
            ("example", EXAMPLE, source)]
        assert re.findall(rb"(?m)^\s*(?:pub(?:\([^()\n]+\))?[ \t]+)?fn g_(Example\w+)\(\)", physical) == [
            EXAMPLE.encode()]
        assert physical.count(b"crate::go_example::run(|| {") == 1
        [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", physical)
        assert bytes(int(d) for d in digits.split(b",") if d.strip()) == expected
    else:
        assert len(re.findall(rb"\bg_left\(", physical)) == len(re.findall(rb"\bg_right\(", physical)) == 2
    [helper] = re.findall(rb"(?m)^pub fn compare_ordered[^\n]*\n(.*?)^\}", frozen[("src", "go_slices.rs")], flags=re.DOTALL)
    assert helper.count(b".with_values(") == 2 and b"l.cmp(r)" in helper
    assert not any(term in helper for term in (b".clone(", b".to_vec(", b"Vec::", b"String::"))
    assert ADAPTER in json.loads(frozen[("go2rust-stdlib-adapters.json",)])["provided"]
    return entry_sources(frozen, manifest, mapped, original)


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


def exact_binary(log, profile, target, crate, frozen, chain, is_example):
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
    runtime = (Path("src/go_slices.rs"), Path("src/go_slice.rs"))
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
    _, stdout, _ = run(["cargo", *action, "--offline", "--locked", "--message-format=json", *profile_flag],
                       crate, rust | {"CARGO_TARGET_DIR": str(target)}, proof=evidence / f"{tag}-build")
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
    stock = {path: (goroot / path).read_bytes() for path in PINS}
    assert {path: sha(raw) for path, raw in stock.items()} == PINS
    original = stock["src/slices/example_test.go"]
    expected = stock_expected(original)
    for path, raw in stock.items():
        dst = evidence / "original" / path
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_bytes(raw)
    (evidence / "stock-expected.stdout").write_bytes(expected + b"\n")
    (evidence / "witness.go.source").write_bytes(WITNESS)
    (evidence / "witness-expected.stdout").write_bytes(WITNESS_STDOUT)
    commit = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], repo, go)[1].decode().strip()
    tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], repo, go)[1].decode().strip()
    assert not os.environ.get("GITHUB_SHA") or commit == os.environ["GITHUB_SHA"]
    write_json(evidence / "provenance.json", {
        "compiler_commit": commit, "compiler_tree": tree, "compiler_sha256": sha(binary.read_bytes()),
        "go_commit": GO_REVISION, "pins": PINS, "stock_root": EXAMPLE, "witness_sha256": sha(WITNESS),
        "scope": "exact original selected Example and separate ordinary typed witness, not full slices",
    })

    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "--version"], repo, go, proof=evidence / "rust-version")[1].split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-stock-slices-compare-") as temp:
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
        _, out, err = run([stock_exe, "-test.run", f"^{EXAMPLE}$", "-test.v", "-test.count=1"], work, direct,
                          proof=evidence / "go-stock-runtime")
        assert re.findall(rb"(?m)^=== RUN   (\S+)$", out) == [EXAMPLE.encode()]
        assert re.findall(rb"(?m)^--- PASS: (\S+) \(", out) == [EXAMPLE.encode()] and not err
        native = {"stock": (out, err)}
        stock_exe.unlink()

        pending = {}
        for label, source_name, source_bytes in (("stock", "example_test.go", original), ("witness", "main.go", WITNESS)):
            source, generated = work / f"{label}-source", work / f"{label}-translated"
            source.mkdir()
            (source / "go.mod").write_text(f"module {MODULE}{label}\n\ngo 1.26.3\n")
            (source / source_name).write_bytes(source_bytes)
            if label == "stock":
                (source / "stock.go").write_bytes(STUB)
                selection = ["--tests", "examples", "--example-root", EXAMPLE]
            else:
                selection = ["--tests", "omit"]
                exe = work / "witness-go"
                run(["go", "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", exe, "."], source, go,
                    proof=evidence / "go-witness-build")
                _, out, err = run([exe], work, direct, proof=evidence / "go-witness-runtime")
                assert (out, err) == (WITNESS_STDOUT, b"")
                native[label] = out, err
                exe.unlink()
            run([binary, "translate", "--source", source, "--package", ".", "--rust-layout", "legacy",
                 *selection, "--postprocess", "none", "--out", generated], work, go,
                proof=evidence / f"translate-{label}")
            archive = evidence / f"generated-{label}"
            emitted = read_project(generated)
            archive_project(archive, emitted)
            frozen = read_project(archive)
            assert frozen == emitted
            write_json(evidence / f"snapshot-{label}.json", snapshot_manifest(frozen))
            chain, test_name = validate_source(frozen, source_bytes, expected if label == "stock" else None)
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
    print("PASS: unchanged ExampleCompare and separate ordered shared-backing, prefix, raw-byte, nil and int-extrema witness")


if __name__ == "__main__":
    main()
