#!/usr/bin/env python3
"""Compare one authored live UseNumber/native Rust command, not an upstream root."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil

BASE = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-io-string-reader-seek.py")))
require, run, sha, capture = (BASE[k] for k in ("require", "run", "sha", "capture"))
read_project, archive_project, rust_env = (BASE[k] for k in ("read_project", "archive_project", "rust_env"))
linked_binary = BASE["STD_PROOF"]["rune_boundary_binary"]
NAME = "example.invalid/live-v1-use-number"
HEAP = "go1.26.3-linux-amd64-v1-heap"
GO_HEAP = "-gcflags=all=-d=variablemakethreshold=0"
FEATURE = "encoding/json.Decoder.UseNumber (live closed v1 recursive values)"
STD = {
    "encoding/json/stream.go": "bb26b2442db6a686fc7f823ea9cc89babe26ac988ec7d8caf4a157aeb60d92f2",
    "encoding/json/scanner.go": "2b16dd215274dfa8e0806b53cca144684d5b9c8a02319cf5ce10120c50e6eef2",
    "encoding/json/decode.go": "a91535f18f9a2c8380448b1c84c4c2017dbe3d530a10faf8babf03494042da48",
    "strings/reader.go": "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
}
SOURCE = r"""package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const input = "                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             9007199254740993\n{\"v\":[0],\"v\":[-0,1e+2,1.00]}\nnull\n-9007199254740984"

func render(x any) {
	switch v := x.(type) {
	case json.Number:
		s := v.String()
		fmt.Println(s)
	case []any:
		n := len(v)
		room := cap(v)
		fmt.Println(n)
		fmt.Println(room)
		for _, entry := range v {
			render(entry)
		}
	case map[string]any:
		child := v["v"]
		render(child)
	case nil:
		fmt.Println("null")
	default:
		fmt.Println("unexpected tag")
	}
}

func main() {
	d := json.NewDecoder(strings.NewReader(input))
	d.UseNumber()
	var out any
	err := d.Decode(&out)
	fmt.Println(err == nil)
	render(out)

	err = d.Decode(&out)
	fmt.Println(err == nil)
	render(out)

	err = d.Decode(&out)
	fmt.Println(err == nil)
	render(out)

	err = d.Decode(&out)
	fmt.Println(err == nil)
	render(out)

	err = d.Decode(&out)
	fmt.Println(err == io.EOF)
	render(out)
}
""".encode()
EXPECTED = b"""true
9007199254740993
true
3
4
-0
1e+2
1.00
true
null
true
-9007199254740984
true
-9007199254740984
"""
SRC_SHA = "a0d8c977bcb446f42892f4a76bbf7cd9b0f36de5f0a36c8cea32a19b2709464f"
OUT_SHA = "1030f17d63f506dd1b2c37f945f1da0d313e7d0270c4fa6d112a9c0158e232cd"


def jwrite(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + "\n", encoding="ascii")


def checked_chain(frozen):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    rows = manifest["files"]
    require(manifest["schema"] == "go2rust-manifest/v1" and
            len(rows) == 1 and not manifest.get("test_only_packages"), "unexpected witness scope")
    entry, leaf = Path("src/main.rs"), Path("src/ported/main.rs")
    group_name = "p_" + sha(NAME.encode())[:16]
    file_name = "f_" + sha(b"main.go")[:16]
    group = Path("src/groups", group_name, "mod.rs")
    row = rows[0]
    require((row["go"], row["package"], row["role"], row["rust"], row["sha256"]) ==
            ("main.go", NAME, "production", leaf.as_posix(), SRC_SHA), "lost the exact authored source")
    relative = "../../ported/main.rs"
    gd = frozen[group.parts].splitlines()
    require(len(gd) == 2 and gd[0] == f'#[path="{relative}"] mod {file_name};'.encode() and
            gd[1] in (f"pub use {file_name}::{{g_render,g_main}};".encode(),
                      f"pub use {file_name}::{{g_main,g_render}};".encode()),
            "wrong physical witness module")
    active = f'#[path="groups/{group_name}/mod.rs"] pub mod {group_name};'.encode()
    dispatch = f"fn main() {{ crate::{group_name}::g_main(); }}".encode()
    rs = [r for r in frozen[entry.parts].splitlines() if r]
    require(len(set(rs)) == len(rs) and active in rs and dispatch in rs and
            b"mod go_json_v1_stream;" in rs and b"pub mod go_closed_any;" in rs,
            "missing active native witness entry/JSON/Any linkage")
    require(("src", "lib.rs") not in frozen and frozen[("Cargo.toml",)] ==
            b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n',
            "unexpected alternate native target")
    chain = {entry.parts, group.parts, leaf.parts}
    for declaration in rs[1:]:
        if declaration in {active, dispatch}:
            continue
        m = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", declaration)
        require(m is not None, "non-runtime top-level code in narrow witness")
        path = "src", m[1].decode() + ".rs"
        require(path in frozen, "runtime module not in frozen snapshot")
        chain.add(path)
    require(chain == {p for p in frozen if p[-1].endswith(".rs")},
            "witness must either link every emitted Rust input or be explicitly re-audited")
    generated = frozen[leaf.parts]
    require(generated.count(b"NumberedDecoder::new_numbered(") == 1 and
            generated.count(b".set_use_number()") == 1 and
            generated.count(b".decode_into(&mut ") == 5, "native typed calls not physically emitted")
    runtime = frozen[("src", "go_json_v1_stream.rs")]
    require(b"self.input.read(window.clone())" in runtime and b"next_frame()" in runtime and
            b"ScalarAny::JsonNumber(JsonNumber(Str::new(&data[start..i])))" in runtime and
            b".append_values(vec![value], 16, true)" in runtime, "shared refilling/number/capacity runtime missing")
    require(json.loads(frozen[("go2rust-json-v1-records-profile.json",)]) ==
            {"feature": FEATURE, "go_source_sha256": STD}, "wrong pinned decoder profile")
    require(json.loads(frozen[("go2rust-append-profile.json",)])["profile"] == HEAP,
            "wrong native Go capacity oracle")
    return chain, {group.parent.as_posix() + "/" + relative: leaf.parts}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("proof", type=Path)
    p.add_argument("work", type=Path)
    a = p.parse_args()
    cli = a.compiler.absolute()
    require(cli.resolve(strict=True) == cli and cli.is_file(), "expected verified actual compiler")
    digest = sha(cli.read_bytes())
    proof, work = a.proof.absolute(), a.work.absolute()
    require(proof.parent == work.parent and proof != work, "evidence and private scratch must be siblings")
    proof.mkdir(mode=0o700)
    work.mkdir(mode=0o700)
    for name in ("tmp", "tools", "run", "empty-path", "cargo-home", "go-source"):
        (work / name).mkdir()
    require(len(SOURCE) == 1435 and sha(SOURCE) == SRC_SHA and len(EXPECTED) == 100 and sha(EXPECTED) == OUT_SHA,
            "authored source/expected capture changed")
    (proof / "authored-main.go.source").write_bytes(SOURCE)
    (proof / "expected.stdout").write_bytes(EXPECTED)
    go = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOFLAGS": "", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTMPDIR": str(work / "tmp"),
    }
    provider = go | {"RUSTUP_TOOLCHAIN": "1.93.1"}
    require(run(["go", "version"], work, go).stdout == b"go version go1.26.3 linux/amd64\n" and
            run(["rustc", "--version"], work, provider).stdout.startswith(b"rustc 1.93.1 "), "wrong native tools")
    goroot = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    require({name: sha((goroot / "src" / name).read_bytes()) for name in STD} == STD,
            "wrong exact Go stream source")
    rust, runner = rust_env(work, provider)
    cargo = work / "tools" / "cargo"
    require(run([cargo, "--version"], work, rust).stdout.startswith(b"cargo 1.93.1 "), "wrong Cargo")
    gohome = work / "go-source"
    (gohome / "go.mod").write_text(f"module {NAME}\n\ngo 1.26.3\n", encoding="ascii")
    native_source = gohome / "main.go"
    native_source.write_bytes(SOURCE)
    exe = work / "run" / "oracle"
    capture(["go", "build", "-p=1", GO_HEAP, "-o", exe, "."], gohome, go, proof, "go-build")
    require(capture([exe], work / "run", go, proof, "go-direct", direct=True) == EXPECTED,
            "native Go witness result changed")
    exe.unlink()
    out = work / "emitted"
    capture([cli, "translate", "--source", gohome, "--package", ".", "--tests", "omit", "--rust-layout",
             "legacy", "--postprocess", "none", "--append-profile", HEAP, "--out", out], gohome, go, proof, "translate")
    require(native_source.read_bytes() == SOURCE, "translation rewrote the authored input")
    frozen = read_project(out)
    snapshot = proof / "generated"
    archive_project(snapshot, frozen)
    require(read_project(snapshot) == frozen, "emitted snapshot bytes differ")
    jwrite(proof / "generated.json", {"/".join(p): sha(v) for p, v in sorted(frozen.items())})
    chain, aliases = checked_chain(frozen)
    shutil.rmtree(gohome)
    shutil.rmtree(out)
    rows = {}
    for profile in ("debug", "release"):
        clone, target = work / f"{profile}-private", work / f"{profile}-fresh-target"
        archive_project(clone, frozen)
        require(read_project(clone) == frozen and not target.exists(), "nonfresh Rust build inputs")
        try:
            options = ["--release"] if profile == "release" else []
            log = capture([cargo, "build", "--offline", "--locked", "--message-format=json", *options],
                          clone, rust | {"CARGO_TARGET_DIR": str(target)}, proof, f"{profile}-build")
            out_exe, dep = linked_binary(log, target, profile, clone, frozen, chain, aliases)
            (proof / f"{profile}.rustc-dep-info").write_bytes(dep)
            result = capture([out_exe], work / "run", runner, proof, f"{profile}-direct", direct=True)
            require(result == EXPECTED, "generated Rust did not preserve framed values and exact lexemes")
            rows[profile] = {"status": 0, "stdout_sha256": sha(result), "stderr_bytes": 0,
                             "dep_info_sha256": sha(dep)}
        finally:
            require(read_project(clone) == frozen and read_project(snapshot) == frozen,
                    "linked Rust source changed")
            shutil.rmtree(clone)
    require(sha(cli.read_bytes()) == digest, "translator changed during qualification")
    receipt = {"scope": "authored native live UseNumber; no unchanged GoJQ or whole stdlib claim",
               "compiler_sha256": digest, "source_sha256": SRC_SHA, "go_flags": GO_HEAP,
               "go_stdout_sha256": OUT_SHA, "rust": rows}
    jwrite(proof / "receipt.json", receipt)
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
