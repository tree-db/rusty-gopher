#!/usr/bin/env python3
"""Replay the unchanged complete Charmbracelet exp/maps module and a separate consumer."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import sys
import tempfile

if sys.flags.optimize:
    raise SystemExit("Charmbracelet map verification requires Python assertions")

HERE = Path(__file__).resolve().parent
run = runpy.run_path(str(HERE / "verify-zero-channel.py"))["run"]
freeze = runpy.run_path(str(HERE / "verify-gbe-original-builtins.py"))
read_project, archive_project = freeze["readable_project_files"], freeze["archive_readable_project"]
binary_for = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))["exact_binary"]

REPO_COMMIT = "33beb0ebb156ea96a16ed48066198205fb5100a1"
REPO_TREE = "6bd3850b603c47873f92c1566f64a30a25243ddf"
MODULE_TREE = "a696d3657b17d862e55c2ab5b1fcfe2542451d06"
MODULE = "github.com/charmbracelet/x/exp/maps"
PINS = {
    "LICENSE": ("65a5654e206f98b840ff9e1878b47495dc91dbb0", 1076),
    "exp/maps/go.mod": ("ef7f99b241394507471dd3269b9438f598a54fdc", 54),
    "exp/maps/go.sum": ("e69de29bb2d1d6434b8b29ae775ad8c2e48c5391", 0),
    "exp/maps/maps.go": ("35b638835b1e7d28608ea20e4a624ac4f466d88d", 461),
    "exp/maps/maps_test.go": ("d1007cefa960ed99e79bec8e45f43d96eb556553", 546),
}
GO_UNIT_LINES = {"TestSortedKeys": 8, "TestKeys": 21}
WITNESS_PATH = "cmd/rg-witness/main.go"
WITNESS = br'''package main

import (
	"fmt"
	"slices"

	keys "github.com/charmbracelet/x/exp/maps"
)

func main() {
	var absent map[string]int
	empty := map[string]int{}
	n := keys.Keys(absent)
	e := keys.SortedKeys(empty)
	fmt.Println(n == nil, len(n), cap(n), e == nil, len(e), cap(e))

	m := map[string]int{"a": 1, "\x80": 2, "\xff": 3}
	first := keys.Keys(m)
	second := keys.Keys(m)
	sorted := keys.SortedKeys(m)
	want := []string{"a", "\x80", "\xff"}
	fmt.Println(len(first), cap(first), slices.Contains(first, "a"),
		slices.Contains(first, "\x80"), slices.Contains(first, "\xff"), slices.Compare(sorted, want))
	first[0] = "private"
	alias := m
	alias["new"] = 4
	fresh := keys.Keys(m)
	fmt.Println(slices.Contains(first, "private"), slices.Contains(second, "private"),
		slices.Contains(sorted, "new"), slices.Contains(fresh, "new"), len(fresh), cap(fresh))
}
'''
WITNESS_STDOUT = b"false 0 0 false 0 0\n3 3 true true true 0\ntrue false false true 4 4\n"


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def git_blob(raw):
    return hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()


def write_json(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + "\n", encoding="ascii")


def sources(checkout, go, evidence):
    def git(*args):
        return run(["git", "--no-replace-objects", "-C", checkout, *args], checkout, go)[1]
    assert git("rev-parse", "HEAD").strip().decode() == REPO_COMMIT
    assert git("rev-parse", "HEAD^{tree}").strip().decode() == REPO_TREE
    assert git("rev-parse", "HEAD:exp/maps").strip().decode() == MODULE_TREE
    files = git("ls-tree", "--name-only", "-r", "HEAD:exp/maps").splitlines()
    assert sorted(f.decode() for f in files) == sorted(Path(p).name for p in PINS if p != "LICENSE")
    raw = {}
    for path, (blob, count) in PINS.items():
        data = git("show", f"{REPO_COMMIT}:{path}")
        assert len(data) == count and git_blob(data) == blob
        saved = evidence / "upstream" / path
        saved.parent.mkdir(parents=True, exist_ok=True)
        saved.write_bytes(data)
        raw[path] = data
    return raw


def check_stock_go(log):
    rows = [json.loads(line) for line in log.splitlines()]
    assert all(r.get("Package") == MODULE for r in rows)
    assert not any(r["Action"] in {"fail", "skip"} for r in rows)
    for action in ("run", "pass"):
        assert sorted(r["Test"] for r in rows if r["Action"] == action and "Test" in r) == sorted(GO_UNIT_LINES)
    assert len([r for r in rows if r["Action"] == "pass" and "Test" not in r]) == 1


def direct_stock_go(src, work, go, direct, evidence):
    executable = work / "stock-go-test"
    run(["go", "test", "-p", "1", "-c", "-o", executable, "."], src, go,
        proof=evidence / "go-direct-build")
    list_status, listed, list_err = run([executable, "-test.list", "."], work, direct,
                                        proof=evidence / "go-direct-list")
    roots = sorted(GO_UNIT_LINES)
    assert list_status == 0 and not list_err
    assert sorted(listed.decode().splitlines()) == roots
    selected = "^(" + "|".join(map(re.escape, roots)) + ")$"
    status, out, err = run([executable, "-test.run", selected, "-test.v", "-test.count=1", "-test.parallel=1"],
                           work, direct, proof=evidence / "go-direct-runtime")
    assert status == 0 and not err
    for pattern in (rb"(?m)^=== RUN   (\S+)$", rb"(?m)^--- PASS: (\S+) \("):
        assert sorted(item.decode() for item in re.findall(pattern, out)) == roots
    assert out.splitlines()[-1:] == [b"PASS"]
    executable.unlink()
    assert not os.path.lexists(executable)
    return err


def validate_project(frozen, inputs, is_stock):
    entry = Path("src/lib.rs" if is_stock else "src/main.rs")
    assert frozen[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    map_order = json.loads(frozen[("go2rust-map-range.json",)])
    assert map_order["compatibility"] == "one permitted Go order, not the stock runtime random ordering"
    expected_go = {"maps.go", "maps_test.go"} if is_stock else {"maps.go", WITNESS_PATH}
    rows = {r["go"]: r for r in manifest["files"]}
    assert set(rows) == expected_go and len(rows) == len(manifest["files"])
    specs = json.loads(frozen[("go2rust-specializations.json",)])
    spec = {r["function"]: r for r in specs}
    assert len(specs) == 2 and set(spec) == {"Keys", "SortedKeys"}
    symbols = {}
    for fn, row in spec.items():
        types = ["map[string]int", "string", "int"]
        oid = sha(json.dumps([MODULE, fn, types], separators=(",", ":")).encode("ascii"))
        assert row["package"] == MODULE and row["go_type_args"] == types
        assert row.get("test_only", False) is is_stock and row["rust_symbol"] == "_g_spec_" + oid
        symbols[fn] = row["rust_symbol"]

    groups, required, role_leaves = {}, [entry], {}
    for go, row in rows.items():
        role = "test" if go == "maps_test.go" else "production"
        pkg = MODULE + "/cmd/rg-witness" if go == WITNESS_PATH else MODULE
        leaf_path = Path("src/ported", go.removesuffix(".go") + ".rs")
        assert row["package"] == pkg and row["role"] == role and row["rust"] == leaf_path.as_posix()
        assert row["sha256"] == sha(inputs[go])
        ph, fh = "p_" + sha(pkg.encode())[:16], "f_" + sha(go.encode())[:16]
        group = Path("src/groups", ph, "mod.rs")
        groupdecl = f'#[path="groups/{ph}/mod.rs"] pub mod {ph};'.encode()
        gate = "#[cfg(test)] " if role == "test" else ""
        leafdecl = f'{gate}#[path="../../{leaf_path.relative_to("src").as_posix()}"] mod {fh};'.encode()
        groups.setdefault(group, (groupdecl, set()))[1].add(leafdecl)
        body = frozen[leaf_path.parts]
        assert body.startswith(b"// Generated by go2rust. Do not edit.\n")
        role_leaves[go] = (ph, fh, body)
        required.append(leaf_path)
        if go == "maps.go":
            use_gate = "#[cfg(test)] " if is_stock else ""
            # The original production declaration order is SortedKeys then Keys.
            reexports = ",".join(symbols[k] for k in ("SortedKeys", "Keys"))
            groups[group][1].add(f"{use_gate}pub(crate) use {fh}::{{{reexports}}};".encode())
        if go == WITNESS_PATH:
            groups[group][1].add(f"pub use {fh}::{{g_main}};".encode())

    root = [l for l in frozen[entry.parts].splitlines() if l]
    header = (b"#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
              b"non_upper_case_globals, unreachable_code)]")
    assert root[0] == header and len(root) == len(set(root))
    allowed = {v[0] for v in groups.values()}
    assert allowed <= set(root[1:])
    for group, (_, declarations) in groups.items():
        lines = frozen[group.parts].splitlines()
        assert len(lines) == len(declarations) and set(lines) == declarations
        required.append(group)
    runtimes = ("go_string", "go_slice", "go_map", "go_slices")
    assert {f"pub mod {n};".encode() for n in runtimes} <= set(root)
    extras = set(root[1:]) - allowed
    if not is_stock:
        cp, _, witness_body = role_leaves[WITNESS_PATH]
        assert re.findall(rb"(?m)^pub fn (\w+)\(\)", witness_body) == [b"g_main"]
        main = f"fn main() {{ crate::{cp}::g_main(); }}".encode()
        assert main in extras
        extras.remove(main)
    for line in extras:
        runtime = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        assert runtime and ("src", runtime[1].decode() + ".rs") in frozen

    ph, fh, body = role_leaves["maps.go"]
    assert set(re.findall(rb"(?m)^pub\(crate\) fn (_g_spec_[a-f0-9]+)\(", body)) == {
        s.encode() for s in symbols.values()
    }
    assert body.count(f"crate::{ph}::{symbols['Keys']}(".encode()) == 1
    assert body.count(b".keys_at_range_start()") == 1
    assert body.count(b".sort_ordered()") == 1
    assert body.count(b"_g_map_key_next.set(_g_map_key_pos, _g_map_key)") == 1

    names = []
    if is_stock:
        ph, fh, body = role_leaves["maps_test.go"]
        selection = json.loads(frozen[("go2rust-test-selection.json",)])
        exact = [(r["kind"], r["name"], r["go"], r["line"], r["package"]) for r in selection["roots"] if r["selected"]]
        assert sorted(exact) == sorted(("unit", t, "maps_test.go", line, MODULE) for t, line in GO_UNIT_LINES.items())
        tests = re.findall(rb"(?m)^#\[test\]\nfn g_(Test\w+)\(\)", body)
        assert sorted(n.decode() for n in tests) == sorted(GO_UNIT_LINES)
        names = sorted(f"{ph}::{fh}::g_{name}" for name in GO_UNIT_LINES)
    runtime_paths = tuple(Path(f"src/{name}.rs") for name in runtimes)
    return required, runtime_paths, names


def profile_run(work, evidence, archive, frozen, chain, runtime_paths, names, tier, rust, direct, stock, native_stderr):
    target, private = work / f"{tier}-target", work / f"{tier}-frozen"
    assert not target.exists() and not target.is_symlink()
    archive_project(private, frozen)

    def same():
        assert read_project(private) == frozen == read_project(archive)

    same()
    cmd = ["test", "--no-run", "--lib"] if stock else ["build"]
    try:
        _, build, _ = run(["cargo", *cmd, "--offline", "--locked", "--message-format=json",
                           *(["--release"] if tier == "release" else [])],
                          private, rust | {"CARGO_TARGET_DIR": str(target)}, proof=evidence / f"{tier}-build")
    finally:
        same()
    executable, dep = binary_for(build, tier, target, private, frozen, chain, stock, runtime_paths)
    (evidence / f"{tier}.rustc-dep-info").write_bytes(dep)
    if stock:
        _, listing, err = run([executable, "--list", "--format", "terse"], work, direct, proof=evidence / f"{tier}-list")
        assert not err and sorted(l for l in listing.decode().splitlines() if l) == [f"{name}: test" for name in names]
        code, out, err = run([executable, "--nocapture", "--test-threads", "1"], work, direct,
                             proof=evidence / f"{tier}-runtime")
        assert code == 0 and err == native_stderr == b""
        passed = re.findall(rb"(?m)^test (.+) \.\.\. ok$", out)
        assert sorted(p.decode() for p in passed) == names
        assert b"2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out;" in out
    else:
        code, out, err = run([executable], work, direct, proof=evidence / f"{tier}-runtime")
        assert code == 0 and (out, err) == (WITNESS_STDOUT, b"")
    same()
    write_json(evidence / f"{tier}-receipt.json", {
        "entry": chain[0].as_posix(), "execution_status": code, "root_names": names,
        "compiled_sources": {p.as_posix(): sha(frozen[p.parts]) for p in (*chain, *runtime_paths)},
        "dep_info_sha256": sha(dep), "verified_frozen_archive_and_private_clone": True,
    })


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("binary", type=Path)
    p.add_argument("checkout", type=Path)
    p.add_argument("evidence", type=Path)
    args = p.parse_args()
    cli, checkout = args.binary.resolve(strict=True), args.checkout.resolve(strict=True)
    evidence = args.evidence.resolve()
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
    _, go_version, _ = run(["go", "version"], repo, go, proof=evidence / "go-version")
    assert go_version == b"go version go1.26.3 linux/amd64\n"
    raw = sources(checkout, go, evidence)
    commit = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], repo, go)[1].decode().strip()
    tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], repo, go)[1].decode().strip()
    assert not os.environ.get("GITHUB_SHA") or commit == os.environ["GITHUB_SHA"]
    write_json(evidence / "provenance.json", {
        "commit": commit, "tree": tree, "compiler_sha256": sha(cli.read_bytes()), "candidate_go_commit": REPO_COMMIT,
        "upstream_tree": REPO_TREE, "upstream_module_tree": MODULE_TREE, "pins": PINS,
        "witness_sha256": sha(WITNESS), "stock_units": GO_UNIT_LINES,
        "stock_scope": "complete unchanged original exp/maps module and all its unit tests",
        "native_test_evidence": "canonical JSON plus separate original test executable list and direct runtime",
        "witness_scope": "separate authored consumer of the same pinned unchanged production module",
    })
    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    _, rust_version, _ = run([sysbin / "rustc", "--version"], repo, go, proof=evidence / "rust-version")
    assert rust_version.split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-charm-maps-") as td:
        work = Path(td).resolve(strict=True)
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
        _, cargo_version, _ = run(["cargo", "--version"], work, rust, proof=evidence / "cargo-version")
        assert cargo_version.split()[1] == b"1.93.1"
        for label in ("stock", "witness"):
            stock = label == "stock"
            receipts = evidence / label
            receipts.mkdir()
            src, generated = work / f"{label}-source", work / f"{label}-generated"
            src.mkdir()
            inputs = {path.removeprefix("exp/maps/"): data for path, data in raw.items() if path != "LICENSE"
                      and (stock or not path.endswith("_test.go"))}
            if not stock:
                inputs[WITNESS_PATH] = WITNESS
                (receipts / "main.go.source").write_bytes(WITNESS)
                (receipts / "expected.stdout").write_bytes(WITNESS_STDOUT)
            for path, data in inputs.items():
                dst = src / path
                dst.parent.mkdir(parents=True, exist_ok=True)
                dst.write_bytes(data)
            target, mode = (".", "unit-examples") if stock else ("./cmd/rg-witness", "omit")
            if stock:
                _, native, err = run(["go", "test", "-p", "1", "-json", "-count=1", "."], src, go,
                                     proof=receipts / "go-native")
                assert not err
                check_stock_go(native)
                assert all((src / path).read_bytes() == data for path, data in inputs.items())
                native_stderr = direct_stock_go(src, work, go, direct, receipts)
            else:
                native_stderr = b""
                exe = work / "witness-go"
                run(["go", "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", exe, target], src, go,
                    proof=receipts / "go-build")
                _, out, err = run([exe], work, direct, proof=receipts / "go-runtime")
                assert (out, err) == (WITNESS_STDOUT, b"")
                exe.unlink()
            run([cli, "translate", "--source", src, "--package", target, "--tests", mode,
                 "--rust-layout", "legacy", "--postprocess", "none", "--out", generated], work, go,
                proof=receipts / "translate")
            archive = receipts / "generated"
            emitted = read_project(generated)
            archive_project(archive, emitted)
            frozen = read_project(archive)
            assert frozen == emitted
            write_json(receipts / "frozen.json", {
                "/".join(k): {"size": len(v), "sha256": sha(v)} for k, v in sorted(frozen.items())
            })
            chain, runtime_paths, names = validate_project(frozen, inputs, stock)
            assert all((src / path).read_bytes() == data for path, data in inputs.items())
            shutil.rmtree(src)
            shutil.rmtree(generated)
            for tier in ("debug", "release"):
                scoped = work / label
                scoped.mkdir(exist_ok=True)
                profile_run(scoped, receipts, archive, frozen, chain, runtime_paths, names, tier, rust, direct, stock,
                            native_stderr)
    print("PASS: all unchanged Charmbracelet exp/maps tests and separate cross-package raw-byte/capacity/alias witness")


if __name__ == "__main__":
    main()
