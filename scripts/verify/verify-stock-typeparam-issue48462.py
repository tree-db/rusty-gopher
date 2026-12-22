#!/usr/bin/env python3
"""Replay unchanged stock issue48462 and a separate ordinary []int %d witness."""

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
from types import FunctionType

if sys.flags.optimize:
    raise SystemExit("qualification assertions must be enabled")

HERE = Path(__file__).resolve().parent
LINK = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
OFFICIAL = runpy.run_path(str(HERE.parents[1] / "audits/go-testdir-run/run.py"))
Capture, pin_input, read_project, archive_project = (LINK[k] for k in
    ("Capture", "pin_input", "read_project", "archive_project"))
sha, linked_binary, write_json = (LINK[k] for k in ("sha", "linked_binary", "write_json"))

GO_REV = "2dc996f71b0ebafb77e64433e58333e049488a3c"
ROOT = "test/typeparam"
CASE = "issue48462"
DRIVER = CASE + ".go"
OWNER, MAIN = (f"{CASE}.dir/{file}" for file in ("a.go", "main.go"))
STOCK_PINS = {
    DRIVER: "a9479d7c22dbe82085d58f275f1d94aa1b9caab62b8d5507762a10a3696a4e4b",
    OWNER: "5795d5bab59c51db78af4d1fbffdbf8a1dc844a3bfe71e7bef5a749d7d80c255",
    MAIN: "ce31ad9e2e0b622a58d59af9ba084ec005bf71a64338db278edf08e4627eae74",
}
NOTICE_PINS = {
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
REFERENCE_PINS = {
    "src/cmd/internal/testdir/testdir_test.go": "a51e70082b44e158392dc4d99dfbd73b2abf2eb75caf17c8c99cd5f2035c781b",
    "src/fmt/print.go": "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
    "src/fmt/format.go": "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
}
MODULE = "example.invalid/int-slice-decimal-witness"
WITNESS = b"""package main

import "fmt"

func render(left, right []int) string {
	return fmt.Sprintf("left=<%d> %% right=<%d>", left, right)
}

func main() {
	var absent []int
	present := []int{}
	fmt.Println(render(absent, present))

	backing := []int{88, -4, 0, 9223372036854775807, 99}
	view := backing[1:4:4]
	other := []int{-9223372036854775808}
	fmt.Println(render(view, other))
	alias := backing
	alias[2] = -7
	fmt.Println(render(view, absent))
}
"""
EXPECTED = (b"left=<[]> % right=<[]>\n"
            b"left=<[-4 0 9223372036854775807]> % right=<[-9223372036854775808]>\n"
            b"left=<[-4 -7 9223372036854775807]> % right=<[]>\n")


def mapped_chain(frozen, originals, main_go):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    files = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == len(originals) and set(files) == set(originals)
    assert frozen.get(("Cargo.toml",)) and frozen.get(("Cargo.lock",))
    entry = Path("src/main.rs")
    root = frozen[entry.parts].decode().splitlines()
    chain, aliases, leaves, modules = [entry], {}, {}, {}
    for source, (owner, digest) in originals.items():
        mapped = Path("src/ported", source).with_suffix(".rs")
        row = files[source]
        assert (row["rust"], row["package"], row["role"], row["sha256"]) == (
            mapped.as_posix(), owner, "production", digest)
        group = "p_" + sha(owner.encode())[:16]
        path = Path("src/groups", group, "mod.rs")
        rel = "../../" + mapped.relative_to("src").as_posix()
        assert root.count(f'#[path="groups/{group}/mod.rs"] pub mod {group};') == 1
        lines = frozen[path.parts].decode().splitlines()
        declaration = re.escape(f'#[path="{rel}"] mod ') + r"(f_[0-9a-f]{16});"
        [unit] = [match[1] for line in lines if (match := re.fullmatch(declaration, line))]
        if source == main_go:
            assert root.count(f"fn main() {{ crate::{group}::g_main(); }}") == 1
            exports = [line.split("::{", 1)[1].removesuffix("};").split(",")
                       for line in lines if line.startswith(f"pub use {unit}::{{")]
            assert sum(names.count("g_main") for names in exports) == 1
        chain += [path, mapped]
        aliases[(path.parent / rel).as_posix()] = mapped
        leaves[source] = frozen[mapped.parts]
        modules[source] = group, unit, lines
    for name in ("go_string", "go_slice"):
        path = Path("src", name + ".rs")
        assert root.count(f"pub mod {name};") == 1 and frozen.get(path.parts)
        chain.append(path)

    rendered = leaves[main_go]
    assert rendered.count(b"pub fn g_main()") == 1
    assert rendered.count(b'write!(&mut _g_error_line, "{}", item)') == 2
    if main_go == MAIN:
        assert b"for &value in values" in leaves[OWNER] and b"Some(8)" in leaves[OWNER]
        [spec] = json.loads(frozen[("go2rust-specializations.json",)])
        assert (spec["package"], spec["function"], spec["go_type_args"]) == ("test/a", "Unique", ["int"])
        assert not spec.get("test_only")
        symbol = spec["rust_symbol"]
        assert re.fullmatch(r"_g_spec_[0-9a-f]{64}", symbol)
        owner_group, owner_unit, owner_lines = modules[OWNER]
        assert owner_lines.count(f"pub(crate) use {owner_unit}::{{{symbol}}};") == 1
        assert f"pub(crate) fn {symbol}(".encode() in leaves[OWNER]
        assert rendered.count(f"crate::{owner_group}::{symbol}(".encode()) == 1
        assert rendered.count(b"let _g_deq_a = ") == 1
    return chain, aliases


def linked_scoped(log, target, mode, crate, frozen, chain, aliases):
    # Whitelist every token before resolving anything from rustc's dep-info.
    # Only the exact already-checked #[path] edges may contain parent hops.
    allowed = {"/".join(parts): Path(*parts) for parts in frozen
               if parts[0] == "src" and parts[-1].endswith(".rs")}
    assert not (allowed.keys() & aliases.keys()) and set(aliases.values()) <= set(allowed.values())
    allowed.update(aliases)
    checked = []

    def read_scoped(path):
        assert not checked
        raw = LINK["read_deps"](path)
        escape = lambda s: str(s).replace("\\", "\\\\").replace(" ", "\\ ")
        rule = escape(path.with_suffix("")) + ": "
        [words] = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
        tokens = re.findall(r"(?:\\[ \\]|[^\\\s])+", words)
        assert tokens and " ".join(tokens) == words
        paths = set()
        for token in tokens:
            rel = re.sub(r"\\([ \\])", r"\1", token).removeprefix(crate.as_posix() + "/")
            assert rel in allowed, "unrecognized rustc dependency token"
            paths.add(allowed[rel])
        assert set(chain) <= paths
        checked.append(raw)
        return raw

    scoped = FunctionType(linked_binary.__code__, linked_binary.__globals__ | {"read_deps": read_scoped},
                          linked_binary.__name__, linked_binary.__defaults__, linked_binary.__closure__)
    binary, raw = scoped(log, target, mode, crate, frozen, chain)
    assert checked == [raw]
    return binary, raw


def replay_pair(capture, work, evidence, live, originals, main_go, reference, rust, direct):
    archive = evidence / "generated"
    frozen = read_project(live)
    archive_project(archive, frozen)
    assert read_project(archive) == frozen
    write_json(evidence / "snapshot.json", {"/".join(p): sha(v) for p, v in frozen.items()})
    chain, aliases = mapped_chain(frozen, originals, main_go)
    shutil.rmtree(live)
    assert not live.exists()
    for mode in ("debug", "release"):
        crate = work / f"{evidence.name}-crate-{mode}"
        target = work / f"{evidence.name}-target-{mode}"
        assert not os.path.lexists(target)
        archive_project(crate, frozen)

        def stable():
            assert read_project(archive) == read_project(crate) == frozen

        stable()
        flags = ["--release"] if mode == "release" else []
        try:
            log, _ = capture.run(["cargo", "build", "--locked", "--offline", "--message-format=json", *flags],
                                 crate, rust | {"CARGO_TARGET_DIR": str(target)}, evidence / f"{mode}-build")
        finally:
            stable()
        binary, dep = linked_scoped(log, target, mode, crate, frozen, chain, aliases)
        capture.keep(evidence / f"{mode}.rustc-dep-info", dep)
        actual = capture.run([binary], work, direct, evidence / f"{mode}-runtime")
        assert actual == reference
        stable()
        write_json(evidence / f"{mode}.receipt.json", {
            "status": 0, "stdout_sha256": sha(actual[0]), "stderr_sha256": sha(actual[1]),
            "dep_sha256": sha(dep), "linked_sources": {p.as_posix(): sha(frozen[p.parts]) for p in chain},
            "all_dependencies_scoped": True, "fresh_frozen_copy": True,
        })


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", required=True, type=Path)
    p.add_argument("--evidence", required=True, type=Path)
    args = p.parse_args()
    compiler = args.binary.absolute()
    assert compiler.is_file() and not compiler.is_symlink() and os.access(compiler, os.X_OK)
    out = args.evidence.absolute()
    out.mkdir(mode=0o700)
    stock_out, witness_out = (out / name for name in ("stock-original", "decimal-witness"))
    for path in (stock_out, witness_out):
        path.mkdir(mode=0o700)
    repo = HERE.parents[1]
    go = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOTELEMETRY": "off", "GOPROXY": "off", "GOSUMDB": "off", "CGO_ENABLED": "0",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOMAXPROCS": "1",
    }
    for key in ("GO111MODULE", "GODEBUG", "GOCOMPILEDEBUG", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE",
                "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"):
        go.pop(key, None)
    with tempfile.TemporaryDirectory(prefix="rg-issue48462-") as td:
        work = Path(td).resolve(strict=True)
        capture = Capture(work)

        def cmd(argv, label):
            value, _ = capture.run(argv, repo, go, out / label)
            return value

        version = cmd(["go", "version"], "go-version")
        assert version == b"go version go1.26.3 linux/amd64\n"
        goroot = Path(cmd(["go", "env", "GOROOT"], "go-root").decode().strip()).resolve(strict=True)
        src = goroot / ROOT
        assert not os.path.lexists(src / (CASE + ".out"))
        assert sorted(p.name for p in (src / (CASE + ".dir")).iterdir()) == ["a.go", "main.go"]
        inputs = {name: pin_input(src / name, digest) for name, digest in STOCK_PINS.items()}
        assert inputs[DRIVER].startswith(b"// rundir\n")
        for name, data in inputs.items():
            path = stock_out / "original" / name
            path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
            capture.keep(path, data)
        for name, digest in NOTICE_PINS.items():
            capture.keep(out / (name + "-Go"), pin_input(goroot / name, digest))
        for name, digest in REFERENCE_PINS.items():
            pin_input(goroot / name, digest)

        revision = cmd(["git", "--no-replace-objects", "rev-parse", "HEAD"], "compiler-revision").decode().strip()
        tree = cmd(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], "compiler-tree").decode().strip()
        assert not os.environ.get("GITHUB_SHA") or os.environ["GITHUB_SHA"] == revision
        with compiler.open("rb") as binary:
            fingerprint = hashlib.file_digest(binary, "sha256").hexdigest()
        write_json(out / "provenance.json", {
            "commit": revision, "tree": tree, "compiler_sha256": fingerprint, "go_source_revision": GO_REV,
            "original_pins": STOCK_PINS, "notice_pins": NOTICE_PINS, "stock_reference_pins": REFERENCE_PINS,
            "fixed_cohort": False, "scope": "unchanged official issue48462 run and separate formatting witness",
        })
        logs, err = capture.run(["go", "test", "-p", "1", "-parallel", "1", "-count=1", "-json",
                                  "-run", r"^Test$/^typeparam$/^issue48462\.go$", "cmd/internal/testdir"],
                                 goroot / "src", go, stock_out / "canonical-testdir")
        assert err == b""
        OFFICIAL["assert_official_admission"](logs, [f"typeparam/{DRIVER}"])

        tools, home, empty = (work / name for name in ("tools", "home", "runtime-path"))
        for path in (tools, home, empty):
            path.mkdir()
        sysbin = Path(cmd(["rustc", "--print", "sysroot"], "rust-sysroot").decode().strip()).resolve(strict=True) / "bin"
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            tool = sysbin / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            assert tool is not None
            (tools / name).symlink_to(Path(tool).resolve(strict=True))
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"), "LANG": "C",
                "CARGO_INCREMENTAL": "0", "CARGO_BUILD_JOBS": "1", "CARGO_NET_OFFLINE": "true"}
        direct = {"PATH": str(empty), "HOME": str(home), "LANG": "C"}
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        for tool in ("cargo", "rustc"):
            version, _ = capture.run([tool, "--version"], work, rust, out / f"{tool}-version")
            assert version.split()[1] == b"1.93.1"

        source = work / "native-stock"
        (source / "a").mkdir(parents=True)
        (source / "a/a.go").write_bytes(inputs[OWNER])
        (source / "main.go").write_bytes(inputs[MAIN])
        native = work / "stock-go"
        capture.run(["go", "build", "-p", "1", "-buildvcs=false", "-trimpath", "-o", native, "."],
                    source, go | {"GO111MODULE": "off"}, stock_out / "native-build")
        reference = capture.run([native], work, direct, stock_out / "native-runtime")
        assert reference == (b"", b"")
        native.unlink()
        shutil.rmtree(source)
        live = work / "stock-emitted"
        capture.run([compiler, "translate", "--source", src, "--official-rundir", CASE,
                     "--postprocess", "none", "--out", live], work, go, stock_out / "translate")
        replay_pair(capture, work, stock_out, live, {
            OWNER: ("test/a", STOCK_PINS[OWNER]), MAIN: ("main", STOCK_PINS[MAIN]),
        }, MAIN, reference, rust, direct)

        witness = work / "native-witness"
        witness.mkdir()
        mod = f"module {MODULE}\n\ngo 1.26.3\n".encode()
        (witness / "main.go").write_bytes(WITNESS)
        (witness / "go.mod").write_bytes(mod)
        capture.keep(witness_out / "input.go.source", WITNESS)
        capture.keep(witness_out / "input.go.mod", mod)
        native = work / "witness-go"
        capture.run(["go", "build", "-p", "1", "-buildvcs=false", "-trimpath", "-o", native, "."],
                    witness, go, witness_out / "native-build")
        reference = capture.run([native], work, direct, witness_out / "native-runtime")
        assert reference == (EXPECTED, b"")
        native.unlink()
        live = work / "witness-emitted"
        capture.run([compiler, "translate", "--source", witness, "--package", ".", "--tests", "omit",
                     "--rust-layout", "legacy", "--postprocess", "none", "--out", live],
                    work, go, witness_out / "translate")
        shutil.rmtree(witness)
        replay_pair(capture, work, witness_out, live, {"main.go": (MODULE, sha(WITNESS))}, "main.go",
                    reference, rust, direct)
    print("PASS: unchanged official issue48462 graph and separate []int decimal bytes, Go and Go-free Rust")


if __name__ == "__main__":
    main()
