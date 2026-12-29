#!/usr/bin/env python3
"""Consume two separate translations without modifying either generated crate."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
JSON_INPUTS = (b"null", b'{"s":"a"}', br'"\uD834\uDD1E"', br'"\uD834"',
               br'"\uDD1E"', b"[1,]", b'"\xff"', b"")
NUMBERS = (0, 1, 127, 128, 16383, 16384, 2**63 - 1, 2**64 - 1)
LIBRARIES = {
    "strictjson": ("strictjson", "treedb.dev/internal/strictjson", 1),
    "varint": ("go-varint", "github.com/multiformats/go-varint", 7),
}


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def run(args, cwd, env):
    p = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=240)
    if p.returncode:
        raise RuntimeError(f"{args} failed in {cwd} ({p.returncode})\n"
                           + (p.stdout + p.stderr).decode(errors="replace"))
    return p.stdout


def rust_environment(work, env):
    tools = work / "tools"
    tools.mkdir()
    sysroot = Path(run(["rustc", "--print", "sysroot"], work, env).decode().strip())
    for tool in ("cargo", "rustc", "rustdoc"):
        (tools / tool).symlink_to(sysroot / "bin" / tool)
    for tool in ("cc", "gcc", "as", "ld", "ar"):
        if binary := shutil.which(tool):
            (tools / tool).symlink_to(binary)
    require(not shutil.which("go", path=str(tools)), "Go on Rust PATH")
    return dict(env, PATH=str(tools), RUSTC=str(tools / "rustc"),
                CARGO_TARGET_DIR=str(work / "target"), CARGO_NET_OFFLINE="true",
                CARGO_TERM_COLOR="never")


def verify(cli, work):
    env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", GOENV="off",
               CGO_ENABLED="0", GOFLAGS="", GOPROXY="off", GOSUMDB="off")
    rust = rust_environment(work, env)
    native = work / "native"
    native.mkdir()
    consumer = work / "consumer"
    (consumer / "src").mkdir(parents=True)
    gomod = "module treedb.dev/consumer\n\ngo 1.26.0\n"
    toml = '[package]\nname = "consumer"\nversion = "0.1.0"\nedition = "2021"\n\n[dependencies]\n'
    modules = {}
    profiles = (("debug", []), ("release", ["--release"]))
    for alias, (folder, module, expected) in LIBRARIES.items():
        src = work / ("source-" + alias)
        shutil.copytree(ROOT / "upstream" / folder, src)
        gomod += f"require {module} v0.0.0\nreplace {module} => ../{src.name}\n"
        events = run(["go", "test", "-json", "-count=1", "."], src, env)
        roots = sorted(e["Test"] for e in map(json.loads, events.splitlines())
                       if e["Action"] == "pass" and "Test" in e and "/" not in e["Test"])
        require(len(roots) == expected == len(set(roots)), f"{alias} native roots: {roots}")
        crate = work / alias
        run([cli, "translate", "--source", src, "--package", ".", "--postprocess",
             "none", "--crate-name", "auto", "--out", crate], work, env)
        (name,) = re.findall(r'^name = "([^"]+)"$', (crate / "Cargo.toml").read_text(), re.M)
        (modules[alias],) = re.findall(r"pub mod (p_[a-f0-9]+);", (crate / "src/lib.rs").read_text())
        toml += f'{alias} = {{ package = "{name}", path = "../{alias}" }}\n'
        for profile, flags in profiles:
            tests = run(["cargo", "test", "--locked", "--offline", *flags,
                         "--", "--test-threads=1"], crate, rust)
            got = sorted(re.findall(r"^test \S+::g_(Test\w+) \.\.\. ok$", tests.decode(), re.M))
            require(got == roots, f"{alias}/{profile}: {got} != {roots}")

    vectors = [", ".join(map(str, v)) for v in JSON_INPUTS]
    numbers = ", ".join(map(str, NUMBERS))
    data = ", ".join("{" + v + "}" for v in vectors)
    (native / "go.mod").write_text(gomod)
    (native / "main.go").write_text(f'''package main
import (
    "fmt"
    "treedb.dev/internal/strictjson"
    "github.com/multiformats/go-varint"
)
func main() {{
    for _, v := range [][]byte{{{data}}} {{ fmt.Println(strictjson.Valid(v)) }}
    for _, v := range []uint64{{{numbers}}} {{ fmt.Println(varint.UvarintSize(v)) }}
}}
''')
    want = run(["go", "run", "-trimpath", "-buildvcs=false", "."], native, env)
    require(len(want.splitlines()) == 16, "incomplete native client")
    (consumer / "Cargo.toml").write_text(toml)
    data = ", ".join("vec![" + v + "]" for v in vectors)
    (consumer / "src/main.rs").write_text(f'''use strictjson::{{go_slice::Slice, {modules["strictjson"]}::g_Valid}};
use varint::{modules["varint"]}::g_UvarintSize;
fn main() {{
    for v in [{data}] {{ println!("{{}}", g_Valid(Slice::literal(v))); }}
    for v in [{numbers}] {{ println!("{{}}", g_UvarintSize(v)); }}
}}
''')
    run(["cargo", "generate-lockfile", "--offline"], consumer, rust)
    lock = (consumer / "Cargo.lock").read_bytes()
    for profile, flags in profiles:
        got = run(["cargo", "run", "--offline", "--locked", *flags], consumer, rust)
        require(got == want, f"{profile} consumer mismatch: {got!r} != {want!r}")
        require(lock == (consumer / "Cargo.lock").read_bytes(), "consumer lock changed")
        print(f"{profile}: 8 original tests, 16 matching results from two dependencies")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="library-cargo-") as temp:
        verify(args.compiler.resolve(strict=True), Path(temp))
