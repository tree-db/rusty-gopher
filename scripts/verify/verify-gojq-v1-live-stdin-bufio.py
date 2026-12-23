#!/usr/bin/env python3
"""Prove ordinary live v1 stdin and an independent native Bufio Reader in one program."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess

FD = runpy.run_path(str(Path(__file__).resolve().with_name("verify-gojq-v1-use-number-stdin-fd.py")))
require, run, sha, capture, jwrite = (FD[n] for n in ("require", "run", "sha", "capture", "jwrite"))
read_project, archive_project, rust_env, linked_binary = (
    FD[n] for n in ("read_project", "archive_project", "rust_env", "linked_binary")
)
NAME = "example.invalid/live-v1-stdin-and-in-memory-bufio"
SOURCE = r"""package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func render(x any) {
	switch v := x.(type) {
	case json.Number:
		s := v.String()
		fmt.Println(s)
	case []any:
		n := len(v)
		fmt.Println(n)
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
	base := bufio.NewReaderSize(strings.NewReader("north\nhōkū"), 16)
	var underlying io.Reader = base
	alias := bufio.NewReaderSize(underlying, 16)
	same := alias == base
	front, bufErr := alias.ReadSlice('\n')
	ok := bufErr == nil
	equal := string(front) == "north\n"
	tail, tailErr := base.ReadSlice('\n')
	tailText := string(tail)
	eof := tailErr == io.EOF
	fmt.Println("buffer identity and first line")
	fmt.Println(same)
	fmt.Println(ok)
	fmt.Println(equal)
	fmt.Println(tailText)
	fmt.Println(eof)

	d := json.NewDecoder(os.Stdin)
	d.UseNumber()
	var out any
	err := d.Decode(&out)
	decoded := err == nil
	fmt.Println(decoded)
	render(out)
	err = d.Decode(&out)
	ended := err == io.EOF
	fmt.Println(ended)
	render(out)
}
""".encode()
PAYLOAD = b" " * 509 + b"9007199254740993\n"
OUTPUT = "buffer identity and first line\ntrue\ntrue\ntrue\nhōkū\ntrue\ntrue\n9007199254740993\ntrue\n9007199254740993\n".encode()
PINS = (
    "3bbea8b73404e9a12763da19587885a4df0fee2a99fce67b37082d472d506e6e",
    "6ebd735af48ef255d1627f03bfe1a269ca8900ae902ee41f4642ce2bc8576181",
    "ddd78cbdf9af34ce8e6fea58159bb9cdf145c66eb62d08fcdbdebdf1c195f2c4",
)
STD = FD["STD"] | {"bufio/bufio.go": "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b"}


def linked_chain(frozen):
    entry = Path("src/main.rs")
    leaf = Path("src/ported/main.rs")
    pkg = "p_" + sha(NAME.encode())[:16]
    file = "f_" + sha(b"main.go")[:16]
    group = Path("src/groups", pkg, "mod.rs")
    row_file = json.loads(frozen[("go2rust-manifest.json",)])
    rows = row_file["files"]
    require(row_file["schema"] == "go2rust-manifest/v1" and
            len(rows) == 1 and not row_file.get("test_only_packages"), "wrong source scope")
    row = rows[0]
    require((row["go"], row["package"], row["role"], row["rust"], row["sha256"]) ==
            ("main.go", NAME, "production", leaf.as_posix(), PINS[0]), "wrong physical source mapping")
    relative = "../../ported/main.rs"
    module_lines = frozen[group.parts].splitlines()
    require(len(module_lines) == 2 and
            module_lines[0] == f'#[path="{relative}"] mod {file};'.encode() and
            module_lines[1] in (f"pub use {file}::{{g_render,g_main}};".encode(),
                               f"pub use {file}::{{g_main,g_render}};".encode()),
            "wrong active implementation group")
    decls = frozen[entry.parts].splitlines()
    require(f'#[path="groups/{pkg}/mod.rs"] pub mod {pkg};'.encode() in decls and
            f"fn main() {{ crate::{pkg}::g_main(); }}".encode() in decls and
            b"mod go_json_v1_stream;" in decls and b"pub mod go_native_bufio;" in decls and
            b"mod go_live_input_file;" in decls, "both real runtimes and the physical entry must be linked")
    code = frozen[leaf.parts]
    require(code.count(b"::BufferedReader::new_size(") == 2 and
            code.count(b".read_slice(") == 2 and b".same_handle(" in code and
            code.count(b"::NumberedDecoder::new_stdio_numbered()") == 1 and
            code.count(b".decode_into(&mut ") == 2, "native generated Reader and Decoder are both required")
    io = frozen[("src", "go_io.rs")]
    buf = frozen[("src", "go_native_bufio.rs")]
    require(b"pub type GError = crate::go_error::GoError;" in io and
            io.count(b"pub struct Reader(") == 1 and
            b"Option<Rc<dyn std::any::Any>>);" in io and
            b"self.identity::<crate::go_live_input_file::LiveInputFile>().cloned()" in io and
            b"}).with_identity(file)" in io and b"r.identity::<Self>()" in buf and
            buf.count(b"Some(crate::go_error::Value::Text(x.clone()))") == 2,
            "joint ABI needs exact Go identities and tagged bufio singletons")
    chain = {entry.parts, group.parts, leaf.parts}
    chain |= {("src", n) for n in ("go_io.rs", "go_native_bufio.rs", "go_json_v1_stream.rs",
                                   "go_live_input_file.rs", "go_error.rs")}
    return chain, {group.parent.as_posix() + "/" + relative: leaf.parts}


def direct(executable, work, env, proof, label):
    result = subprocess.run([executable], input=PAYLOAD, cwd=work / "run", env=env,
                            capture_output=True, timeout=15, check=False)
    (proof / (label + ".stdout")).write_bytes(result.stdout)
    (proof / (label + ".stderr")).write_bytes(result.stderr)
    (proof / (label + ".exit-status")).write_text(str(result.returncode) + "\n", encoding="ascii")
    require(result.returncode == 0 and result.stdout == OUTPUT and result.stderr == b"",
            label + " did not preserve the exact combined observation")
    return {"status": result.returncode, "stdout_sha256": sha(result.stdout), "stderr_sha256": sha(result.stderr)}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("proof", type=Path)
    p.add_argument("work", type=Path)
    a = p.parse_args()
    cli, proof, work = a.compiler.absolute(), a.proof.absolute(), a.work.absolute()
    require(cli.resolve(strict=True) == cli and cli.is_file(), "expected pinned compiler")
    require(work.parent == proof.parent and work != proof, "private scratch separate from evidence")
    digest = sha(cli.read_bytes())
    require(tuple(sha(s) for s in (SOURCE, PAYLOAD, OUTPUT)) == PINS, "combined authored pins changed")
    work.mkdir(mode=0o700)
    proof.mkdir(mode=0o700)
    for part in ("tmp", "tools", "run", "empty-path", "cargo-home", "go-source"):
        (work / part).mkdir(mode=0o700)
    for name, data in (("authored-main.go.source", SOURCE), ("stdin.input", PAYLOAD),
                       ("expected.stdout", OUTPUT)):
        (proof / name).write_bytes(data)
    go = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOFLAGS": "", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(work / "tmp"),
    }
    provider = go | {"RUSTUP_TOOLCHAIN": "1.93.1"}
    require(run(["go", "version"], work, go).stdout == b"go version go1.26.3 linux/amd64\n" and
            run(["rustc", "--version"], work, provider).stdout.startswith(b"rustc 1.93.1 "), "wrong tools")
    goroot = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    require({name: sha((goroot / "src" / name).read_bytes()) for name in STD} == STD,
            "pinned Go stream/buffer sources disagree")
    rust, runner = rust_env(work, provider)
    cargo = work / "tools" / "cargo"
    require(run([cargo, "--version"], work, rust).stdout.startswith(b"cargo 1.93.1 "), "wrong Cargo")
    home = work / "go-source"
    (home / "go.mod").write_text(f"module {NAME}\n\ngo 1.26.3\n", encoding="ascii")
    source = home / "main.go"
    source.write_bytes(SOURCE)
    exe = work / "run" / "oracle"
    capture(["go", "build", "-p=1", FD["GO_HEAP"], "-o", exe, "."], home, go, proof, "go-build")
    native = direct(exe, work, go, proof, "go-direct")
    out = work / "emitted"
    capture([cli, "translate", "--source", home, "--package", ".", "--tests", "omit", "--rust-layout",
             "legacy", "--postprocess", "none", "--append-profile", FD["HEAP"], "--out", out],
            home, go, proof, "translate")
    require(source.read_bytes() == SOURCE, "translation rewrote the authored input")
    frozen = read_project(out)
    snap = proof / "generated"
    archive_project(snap, frozen)
    require(read_project(snap) == frozen, "frozen generated project differs")
    jwrite(proof / "generated.json", {"/".join(k): sha(v) for k, v in sorted(frozen.items())})
    chain, aliases = linked_chain(frozen)
    shutil.rmtree(home)
    shutil.rmtree(out)
    exe.unlink()

    compiled = {}
    for profile in ("debug", "release"):
        cp, target = work / f"{profile}-private", work / f"{profile}-fresh-target"
        archive_project(cp, frozen)
        require(read_project(cp) == frozen and read_project(snap) == frozen and not target.exists(),
                "fresh frozen compilation required")
        try:
            switch = ["--release"] if profile == "release" else []
            log = capture([cargo, "build", "--offline", "--locked", "--message-format=json", *switch],
                          cp, rust | {"CARGO_TARGET_DIR": str(target)}, proof, f"{profile}-build")
            native_rust, dep = linked_binary(log, target, profile, cp, frozen, chain, aliases)
            (proof / f"{profile}.rustc-dep-info").write_bytes(dep)
            compiled[profile] = direct(native_rust, work, runner, proof, f"{profile}-direct") | {"dep_info": sha(dep)}
        finally:
            require(read_project(cp) == frozen and read_project(snap) == frozen,
                    "compiled or retained generated source changed")
            shutil.rmtree(cp)

    require(sha(cli.read_bytes()) == digest, "compiler changed")
    receipt = {"scope": "authored same-program ordinary inherited live v1 JSON + independent in-memory Bufio Reader",
               "compiler_sha256": digest, "authored_sha256": PINS[0], "stdin_sha256": PINS[1],
               "expected_stdout_sha256": PINS[2], "go_heap_flags": FD["GO_HEAP"], "go_sources": STD,
               "native_go": native, "go_free_rust": compiled}
    jwrite(proof / "receipt.json", receipt)
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
