#!/usr/bin/env python3
"""Required CopyN smoke: two unchanged selected roots plus short EOF on both routes."""

import argparse
import os
from pathlib import Path
import re
import runpy
import tempfile

VERIFY = Path(__file__).resolve().parent
COPY = runpy.run_path(str(VERIFY / "verify-stock-io-copy-original-units.py"))
require, run, sha, capture, rust_env = (COPY[k] for k in ("require", "run", "sha", "capture", "rust_env"))
directory, exact_read = (COPY[k] for k in ("directory", "exact_read"))
CASES = {"TestCopyN": "ordinary", "TestCopyNReadFrom": "delegated"}
MODULES = ("go_io.rs", "go_ptr.rs", "go_slice.rs", "go_string.rs")
SOURCE = ("src", "ported", "io", "io_test.rs")
SHORT_EOF = r'''
#[test]
fn authored_short_copy_n_preserves_eof_identity() {
    for via_read_from in [false, true] {
        let src = go_io::BytesBuffer::new();
        let alias = src.clone();
        src.write_copy_text(go_string::Str::new(b"abc"));
        let dst = go_io::BytesBuffer::new();
        let (n, status) = if via_read_from {
            dst.copy_n_from_private_limited_reader(src.as_reader(), 5)
        } else {
            go_io::copy_n_from_private_limited_reader(dst.as_writer(), src.as_reader(), 5)
        };
        assert_eq!(n, 3);
        assert_eq!(dst.string().bytes(), b"abc");
        assert!(alias.string().bytes().is_empty());
        assert!(std::rc::Rc::ptr_eq(&status.expect("short copy is EOF"), &go_io::eof().unwrap()));
    }
}
'''
ROOT_TESTS = [
    "authored_short_copy_n_preserves_eof_identity",
    "delegated::g_TestCopyNReadFrom",
    "ordinary::g_TestCopyN",
]


def smoke(compiler, digest, work):
    require(compiler.resolve(strict=True) == compiler and compiler.is_file() and
            re.fullmatch(r"[a-f0-9]{64}", digest) and sha(compiler.read_bytes()) == digest,
            "use the same already-built Core compiler")
    for name in ("run", "tmp", "tools", "empty-path", "cargo-home", "go-mod", "logs"):
        (work / name).mkdir()
    host = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LANG": "C",
            "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "2",
            "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
            "GOTMPDIR": str(work / "tmp"), "GOMODCACHE": str(work / "go-mod")}
    require(run(["go", "version"], work, host).stdout.strip() == b"go version go1.26.3 linux/amd64",
            "unexpected stock Go provider")
    cache = Path(run(["go", "env", "GOCACHE"], work, host).stdout.decode().strip()).resolve(strict=True)
    go = host | {"HOME": str(work / "run"), "GOCACHE": str(cache)}
    repo = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    source, stock, notice = COPY["pinned_source_files"](repo)
    provider = host | {"RUSTUP_TOOLCHAIN": "1.93.1"}
    if rustup := os.environ.get("RUSTUP_HOME"):
        provider["RUSTUP_HOME"] = rustup
    require(run(["rustc", "--version"], work, provider).stdout.startswith(b"rustc 1.93.1 "),
            "unexpected native Rust provider")
    rust, runner = rust_env(work, provider)

    literal = {}
    for root in CASES:
        out = work / root
        capture([compiler, "translate", "--source", source, "--package", "./io", "--stock-stdlib",
                 "--tests", "stock-external-unit", "--stock-external-root", root, "--rust-layout", "legacy",
                 "--postprocess", "none", "--out", out], work, go, work / "logs", root)
        frozen = COPY["read_project"](out)
        COPY["active_chain"](frozen, root, COPY["LIMITED_CASES"])
        literal[root] = frozen
    normal, with_dispatch = (literal[root] for root in CASES)
    require(all(normal["src", n] == with_dispatch["src", n] for n in MODULES),
            "two live dispatch modes no longer share byte-identical native runtime modules")

    entry = work / "smoke.rs"
    modules = "".join(f'#[path="TestCopyN/src/{n}"] mod {n.removesuffix(".rs")};\n' for n in MODULES)
    sources = "".join(f'#[path="{which}/{"/".join(SOURCE)}"] mod {label};\n'
                      for which, label in CASES.items())
    entry.write_text(modules + sources + SHORT_EOF, encoding="ascii")
    obj = work / "build"
    obj.mkdir()
    capture([work / "tools/rustc", "--test", "--edition=2021", "--crate-name", "copy_n_smoke",
             "--emit=dep-info,link", "-C", "debuginfo=0", "--out-dir", obj, entry.name],
            work, rust, work / "logs", "rustc")
    with directory(obj) as fd:
        dep = exact_read(fd, "copy_n_smoke.d")
    paths = dep.decode().splitlines()[0].split(": ", 1)[1].split()
    needs = {entry} | {work / "TestCopyN" / "src" / n for n in MODULES} | {
        work.joinpath(which, *SOURCE) for which in CASES
    }
    require(len(paths) == len(needs) and all(".." not in Path(n).parts for n in paths) and
            {work / n for n in paths} == needs, "native libtest lost exact linked generated source bytes")
    binary = obj / "copy_n_smoke"
    require(binary.is_file() and binary.resolve(strict=True) == binary, "missing actual Go-free libtest executable")
    listed = capture([binary, "--list", "--format", "terse"], work / "run", runner,
                     work / "logs", "listing", direct=True)
    require(listed.splitlines() == [f"{n}: test".encode() for n in ROOT_TESTS], "wrong two originals plus authored root")
    observed = capture([binary, "--test-threads", "1"], work / "run", runner,
                       work / "logs", "direct", direct=True)
    require(b"3 passed; 0 failed" in observed and all(f"test {n} ... ok\n".encode() in observed for n in ROOT_TESTS)
            and (work / "logs" / "direct.stderr").read_bytes() == b"", "CopyN required smoke failed")
    require(sha(compiler.read_bytes()) == digest and COPY["pinned_source_files"](repo)[1:] == (stock, notice) and
            all(COPY["read_project"](work / k) == v for k, v in literal.items()),
            "stock input, Shard C compiler or original generated project changed")
    print("Required CopyN smoke: 2 unchanged original Rust tests and 1 separate authored short-EOF test passed.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("compiler_sha256")
    a = parser.parse_args()
    parent = Path(os.environ["RUNNER_TEMP"]).resolve(strict=True)
    with tempfile.TemporaryDirectory(prefix="core-copy-n.", dir=parent) as work:
        smoke(a.compiler.absolute(), a.compiler_sha256, Path(work))


if __name__ == "__main__":
    main()
