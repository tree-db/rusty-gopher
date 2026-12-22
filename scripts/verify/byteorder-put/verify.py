#!/usr/bin/env python3
"""Replay one unchanged encoding/binary original and separately compare writes through aliased short views."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile

HERE = Path(__file__).resolve().parent
S = runpy.run_path(str(HERE.parent / "scanner/verify.py"))
R = runpy.run_path(str(HERE.parent / "verify-stock-slices-index.py"))
run, sha = S["run"], S["sha"]
ROOT = "ExampleByteOrder_put"
PIN = "14ca37dd27392a401ec509a2a3f83b55d3afdb0d5029870b4f9252aabbc204d3"


def check(cli, work, out):
    go = os.environ | dict(GOTOOLCHAIN="local", GOWORK="off", GOENV="off", GOFLAGS="", GOEXPERIMENT="",
                           GODEBUG="", GOSUMDB="off", GOPROXY="off", GOMAXPROCS="2", GOTELEMETRY="off",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0")
    assert run(["go", "version"], work, go).stdout == b"go version go1.26.3 linux/amd64\n"
    version = run(["rustc", "-vV"], work, go).stdout.splitlines()
    assert b"release: 1.93.1" in version and b"host: x86_64-unknown-linux-gnu" in version
    tools, empty = work / "tools", work / "empty"
    tools.mkdir()
    empty.mkdir()
    rb = Path(run(["rustc", "--print", "sysroot"], work, go).stdout.decode().strip()) / "bin"
    for name in ("rustc", "rustdoc", "cargo"):
        (tools / name).symlink_to((rb / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ld", "ar"):
        (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
    rust = dict(PATH=str(tools), HOME=str(work), LANG="C", CARGO_INCREMENTAL="0",
                CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1")
    direct = dict(PATH=str(empty), HOME=str(work), LANG="C")
    assert all(not shutil.which("go", path=e["PATH"]) for e in (rust, direct))
    stock = work / "stock"
    stock.mkdir()
    key = "example.invalid/binary"
    (stock / "go.mod").write_text(f"module {key}\n\ngo 1.26.3\n")
    (stock / "stock.go").write_text("package binary\n")
    goroot = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    original = (goroot / "src/encoding/binary/example_test.go").read_bytes()
    assert sha(original) == PIN
    (stock / "example_test.go").write_bytes(original)
    (out / "original_example_test.go").write_bytes(original)
    for label, package in (("canonical", "encoding/binary"), ("isolated", ".")):
        result = run(["go", "test", "-p", "1", "-count=1", "-v", "-run", f"^{ROOT}$", package], stock, go)
        assert not result.stderr and [s.split()[2] for s in result.stdout.splitlines()
                                      if s.startswith(b"--- PASS: ")] == [ROOT.encode()]
        (out / f"go-{label}.log").write_bytes(result.stdout)
    generated = work / "original-crate"
    S["translate"](cli, stock, generated, go, "examples", "--example-root", ROOT, "--rust-layout", "legacy")
    S["counterpart"](generated, "example_test.go", PIN)
    rows = json.loads((generated / "go2rust-test-selection.json").read_bytes())["roots"]
    assert [r["name"] for r in rows if r["selected"]] == [ROOT]
    archive = out / "original-generated"
    frozen = R["read_project"](generated)
    R["archive_project"](archive, frozen)
    assert R["read_project"](archive) == frozen
    ext = key + "_test [" + key + ".test]"
    group, leaf = "p_" + sha(ext.encode())[:16], "f_" + sha(b"example_test.go")[:16]
    mapped = Path("src/ported/example_test.rs")
    body = frozen[mapped.parts]
    assert body.count(b"crate::go_std::put_le16(") == 2 and b"crate::go_example::run(||" in body
    expected = b"e8 03 d0 07"
    assert original.count(b"// " + expected + b"\n") == 1
    assert (b"}, &[" + b"".join(str(c).encode() + b"," for c in expected) + b"]);") in body
    assert f'#[cfg(test)] #[path="../../ported/example_test.rs"] mod {leaf};'.encode() in frozen[("src", "groups", group, "mod.rs")]
    chain = [Path("src/lib.rs"), Path("src/groups", group, "mod.rs"), mapped, Path("src/go_std.rs")]
    shutil.rmtree(stock)
    shutil.rmtree(generated)
    for profile in ("debug", "release"):
        R["replay"](work, out, "stock", archive, frozen, chain, f"{group}::{leaf}::g_{ROOT}",
                    profile, rust, direct, (b"", b""))

    # Ordinary call path. Go and Rust independently recover the write and read all bytes via the parent alias.
    src = work / "wire"
    src.mkdir()
    (src / "go.mod").write_text("module example.invalid/wire\n\ngo 1.26.3\n")
    shutil.copyfile(HERE / "wire.go.txt", src / "wire.go")
    (src / "cmd").mkdir()
    shutil.copyfile(HERE / "oracle.go.txt", src / "cmd/main.go")
    oracle = run(["go", "run", "./cmd"], src, go)
    expected_rows = []
    for word in (0, 0x1234, 0xff80, 0xffff):
        for little in (False, True):
            for n in range(4):
                data = bytearray.fromhex("a51122335a")
                if n >= 2:
                    data[1:3] = word.to_bytes(2, "little" if little else "big")
                expected_rows.append(f"{word:04x} {str(little).lower()} {n} {str(n < 2).lower()} {data.hex()}")
    trace = ("\n".join(expected_rows) + "\n").encode()
    assert not oracle.stderr and oracle.stdout == trace
    (out / "go-alias.log").write_bytes(trace)
    shutil.rmtree(src / "cmd")
    lib = work / "wire-lib"
    S["translate"](cli, src, lib, go, "omit", "--rust-layout", "legacy")
    S["counterpart"](lib, "wire.go", sha((src / "wire.go").read_bytes()))
    wire_body = (lib / "src/ported/wire.rs").read_bytes()
    assert b"pub fn g_Put(" in wire_body and wire_body.count(b"::put_le16(") == wire_body.count(b"::put_be16(") == 1
    (out / "translated-witness.rs").write_bytes(wire_body)
    shutil.rmtree(src)
    crate = work / "probe"
    (crate / "src").mkdir(parents=True)
    (crate / "Cargo.toml").write_text('[package]\nname="probe"\nversion="0.0.0"\nedition="2021"\n'
                                      '[dependencies]\ngo2rust-output={path="../wire-lib"}\n')
    shutil.copyfile(HERE / "probe.rs", crate / "src/main.rs")
    cargo = tools / "cargo"
    run([cargo, "generate-lockfile", "--offline"], crate, rust)
    for profile, flags in (("debug", []), ("release", ["--release"])):
        exe = S["cargo_program"](cargo, ["build", "--locked", "--offline", *flags], crate, rust, False)
        got = run([exe], empty, direct)
        assert (got.stdout, got.stderr) == (trace, b"")
        (out / f"{profile}-alias.log").write_bytes(got.stdout)
    (out / "receipt.json").write_text(json.dumps(dict(stock_root=ROOT, source_sha256=PIN, compiler_sha256=sha(cli.read_bytes()),
        upstream="2dc996f71b0ebafb77e64433e58333e049488a3c", profiles=["debug", "release"],
        separate_alias_rows=32, trace_sha256=sha(trace)), indent=2) + "\n")


if __name__ == "__main__":
    assert __debug__
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("evidence", type=Path)
    args = p.parse_args()
    dest = args.evidence.absolute()
    dest.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-byteorder-put-") as d:
        check(args.compiler.resolve(strict=True), Path(d), dest)
    print("PASS: unchanged binary.ExampleByteOrder_put; separate 32-case write/alias/panic witness")
