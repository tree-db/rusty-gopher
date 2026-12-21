#!/usr/bin/env python3
"""Replay the unchanged upstream utf.go and separate byte-window controls."""
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
H = runpy.run_path(str(HERE.parent / "scanner" / "verify.py"))
A = runpy.run_path(str(ROOT / "audits/go-testdir-run/run.py"))
run, require, sha = H["run"], H["require"], H["sha"]
TRACE = b"""65533 0
65533 0
0 1
65533 3
128578 4
65533 1
65533 1
65533 1
65533 1
65533 1
26085 3
9 230 151 165 7
65 1
9 65 151 165 7
"""
NAMED = b'''package main
import wire "unicode/utf8"
type Buffer []byte
func first(b Buffer) (rune, int) { return wire.DecodeRune(b) }
func main() { r, n := first(Buffer{65}); println(r, n) }
'''


def original(cli, revision, out):
    manifest = HERE / "manifest.json"
    dest = out / "original"
    subprocess.run([sys.executable, "-IB", str(ROOT / "audits/go-testdir-run/run.py"),
                    "--manifest", str(manifest), "--compiler", str(cli), "--compiler-revision", revision,
                    "--out", str(dest), "--jobs", "1"], cwd=ROOT, check=True)
    report = json.loads((dest / "summary.json").read_bytes())
    source_sha = "9195b0299fbe5c193c2c03c536dff233d33e4e6b675b9f3d2bde4f2e3a35627c"
    require(report["selected"] == 1 and report["unexecuted_holdout"] == [] and report["counts"] == {"pass": 1}
            and report["compiler_source_revision"] == revision and report["compiler_sha256"] == sha(cli.read_bytes())
            and report["manifest_sha256"] == sha(manifest.read_bytes()), "unexpected original or compiler")
    row, = report["results"]
    require(row["name"] == "utf.go" and row["source_sha256"] == source_sha
            and row["official_output_sha256"] == sha(b"") and row["official"] == row["status"] == "pass"
            and row["source_mapping"] == "pass" and set(row["profiles"]) == {"debug", "release"}
            and all(p["status"] == "pass" and p["compiled_as_rust"] == "proved"
                    and p["streams_also_equal"] is True and p["combined_output_equal"] is True
                    for p in row["profiles"].values()), "missing source-bound native utf.go pass")


def controls(cli, out, w):
    host = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GODEBUG="",
                             GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                             GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", GOMAXPROCS="1")
    for kind, source, trace in (("named", NAMED, b"65 1\n"),
                                ("windows", (HERE / "windows.go.txt").read_bytes(), TRACE)):
        module = H["module"](w / kind, "first-"+kind)
        (module / "decoder.go").write_bytes(source)
        oracle = w / (kind+"-go")
        run(["go", "build", "-trimpath", "-buildvcs=false", "-o", oracle, "."], module, host)
        native = run([oracle], module, host)
        require(not native.stdout and native.stderr == trace, kind + " native Go control mismatch")
        (out / (kind+"-go.stderr")).write_bytes(native.stderr)
        oracle.unlink()
        gen = w / (kind+"-rust")
        p = H["translate"](cli, module, gen, host, "omit", status=2 if kind == "named" else 0)
        shutil.rmtree(module)
        if kind == "named":
            diag = A["clean_refusal"](p, gen, "decoder.go")
            require(diag and diag["detail"] == "UTF-8 rune codec requires an unnamed []byte argument or nil",
                    "Go-defined named slice must be refused before Rust output")
            (out / "named-refusal.json").write_bytes(p.stderr)
            continue
        H["counterpart"](gen, "decoder.go", sha(source))
        adapters = json.loads((gen / "go2rust-stdlib-adapters.json").read_bytes())["provided"]
        require("unicode/utf8.DecodeRune" in adapters, "missing stock adapter receipt")
        tools, empty = w / "tools", w / "empty"
        tools.mkdir()
        empty.mkdir()
        sysroot = Path(run(["rustc", "--print", "sysroot"], w, host).stdout.decode().strip()) / "bin"
        for tool in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            target = sysroot / tool if tool in ("cargo", "rustc", "rustdoc") else Path(shutil.which(tool))
            (tools / tool).symlink_to(target.resolve(strict=True))
        rust = dict(PATH=str(tools), HOME=str(w), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1",
                    CARGO_INCREMENTAL="0", RUSTFLAGS="-Awarnings")
        runtime = dict(PATH=str(empty), HOME=str(empty), LANG="C")
        for profile, flags in (("debug", []), ("release", ["--release"])):
            exe = H["cargo_program"](tools / "cargo", ["build", "--offline", "--locked", *flags],
                                     gen, rust | {"CARGO_TARGET_DIR": str(w / ("target-"+profile))}, False)
            result = run([exe], empty, runtime)
            require(not result.stdout and result.stderr == trace, profile + " byte-window parity mismatch")
            (out / ("windows-"+profile+".stderr")).write_bytes(result.stderr)


if __name__ == "__main__":
    cli, revision, out = Path(sys.argv[1]).resolve(strict=True), sys.argv[2], Path(sys.argv[3]).resolve()
    out.mkdir()
    original(cli, revision, out)
    with tempfile.TemporaryDirectory(prefix="rg-utf-first-") as temp:
        controls(cli, out, Path(temp))
