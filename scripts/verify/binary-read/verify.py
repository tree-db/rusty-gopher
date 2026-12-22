#!/usr/bin/env python3
"""Replay unchanged Go 1.26.3 binary.ExampleRead and real partial-consumption controls."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile

HERE = Path(__file__).resolve().parent
H = runpy.run_path(str(HERE.parent / "scanner" / "verify.py"))
run, require, sha = H["run"], H["require"], H["sha"]
EXAMPLE_SHA = "14ca37dd27392a401ec509a2a3f83b55d3afdb0d5029870b4f9252aabbc204d3"
TRACE = "388b24f395b9afbf34e03bf7d8de597514d999590806f313a32076057a3be9fb"
PROFILE = ["--append-profile", "go1.26.3-linux-amd64-v1-heap"]


def verify(cli, w, out):
    for name in ("tmp", "empty", "tools"):
        (w / name).mkdir()
    host = os.environ | dict(GOENV="off", GOTOOLCHAIN="local", GOWORK="off", GOFLAGS="",
            GOEXPERIMENT="", GODEBUG="", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
            GOPROXY="off", GOSUMDB="off", GOMAXPROCS="1", GOTELEMETRY="off", GOTMPDIR=str(w / "tmp"))
    go_version = run(["go", "version"], w, host).stdout.decode().strip()
    rust_version = run(["rustc", "-vV"], w, host).stdout.decode().splitlines()
    require(go_version == "go version go1.26.3 linux/amd64" and "release: 1.93.1" in rust_version
            and "host: x86_64-unknown-linux-gnu" in rust_version, "incorrect reference tools")
    rb = Path(run(["rustc", "--print", "sysroot"], w, host).stdout.decode().strip()) / "bin"
    for n in ("rustc", "cargo", "rustdoc"):
        (w / "tools" / n).symlink_to((rb / n).resolve(strict=True))
    for n in ("cc", "as", "ld", "ar"):
        (w / "tools" / n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
    rust = dict(PATH=str(w / "tools"), HOME=str(w), LANG="C", TMPDIR=str(w / "tmp"), CARGO_NET_OFFLINE="true",
                CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1", CARGO_TARGET_DIR=str(w / "target"))
    runtime = dict(PATH=str(w / "empty"), HOME=str(w), LANG="C")
    require(all(shutil.which("go", path=e["PATH"]) is None for e in (rust, runtime)), "Go on Rust PATH")
    cargo = w / "tools/cargo"
    original = (Path(run(["go", "env", "GOROOT"], w, host).stdout.decode().strip())
                / "src/encoding/binary/example_test.go").read_bytes()
    require(sha(original) == EXAMPLE_SHA, "upstream source hash mismatch")
    require(original.count(b"// Output: 3.141592653589793") == 1, "wrong stdout mutation target")
    for label, data, expected in (("stock", original, 0),
                                  ("mutant", original.replace(b"// Output: 3.141592653589793", b"// Output: 3.141592653589792"), 1)):
        src = H["module"](w / (label + "-input"), "binary-read-" + label, "binary")
        (src / "example_test.go").write_bytes(data)
        for package in (("encoding/binary", ".") if label == "stock" else (".",)):
            result = run(["go", "test", "-p", "1", "-count=1", "-run", "^ExampleRead$", "-v", package],
                         src, host, status=expected)
            needle = b"--- PASS: ExampleRead " if expected == 0 else b"--- FAIL: ExampleRead "
            require(needle in result.stdout, "Go did not execute expected root")
            if expected:
                require(b"got:\n3.141592653589793" in result.stdout and b"want:\n3.141592653589792" in result.stdout,
                        "Go killed the mutant for the wrong reason")
            (out / (label + ("-canonical" if package != "." else "-isolated") + ".log")).write_bytes(result.stdout)
        dst = w / label
        H["translate"](cli, src, dst, host, "examples", "--example-root", "ExampleRead", *PROFILE)
        H["counterpart"](dst, "example_test.go", sha(data))
        rows = json.loads((dst / "go2rust-test-selection.json").read_bytes())["roots"]
        require(len(rows) == 10 and [r["name"] for r in rows if r["selected"]] == ["ExampleRead"], "bad selection")
        if label == "stock":
            for name in ("go2rust-manifest.json", "go2rust-test-selection.json"):
                shutil.copyfile(dst / name, out / name)
        shutil.rmtree(src)
    extra = H["module"](w / "print-input", "binary-read-print", "scalar")
    (extra / "example_test.go").write_bytes((HERE / "prints.go.txt").read_bytes())
    builtins = run(["go","test","-count=1","-run","^Example$","-v","."], extra, host)
    require(b"--- PASS: Example " in builtins.stdout, "Go Print boundary control missing")
    (out / "go-float-print.log").write_bytes(builtins.stdout)
    H["translate"](cli, extra, w / "prints", host, "examples", "--example-root", "Example", *PROFILE)
    shutil.rmtree(extra)
    ordinary = H["module"](w / "ordinary", "binary-read-ordinary")
    fixture = (HERE / "scalars.go.txt").read_bytes()
    (ordinary / "scalar.go").write_bytes(fixture)
    oracle = ordinary / "cmd"
    oracle.mkdir()
    (oracle / "main.go").write_bytes((HERE / "oracle.go.txt").read_bytes())
    trace = run(["go", "run", "./cmd"], ordinary, host).stdout
    require(sha(trace) == TRACE and len(trace.splitlines()) == 230, "actual Go boundary oracle changed")
    (out / "go-boundary.log").write_bytes(trace)
    shutil.rmtree(oracle)
    lib = w / "scalar-lib"
    H["translate"](cli, ordinary, lib, host, "omit", *PROFILE)
    H["counterpart"](lib, "scalar.go", sha(fixture))
    shutil.rmtree(ordinary)
    # Link to the translated library; the Rust driver only supplies raw input and formats the returned bytes.
    probe = w / "probe"
    (probe / "src").mkdir(parents=True)
    (probe / "Cargo.toml").write_text('[package]\nname="probe"\nversion="0.0.0"\nedition="2021"\n'
                                     '[dependencies]\ngo2rust-output={path="../scalar-lib"}\n')
    group = "p_" + sha(b"example.invalid/binary-read-ordinary")[:16]
    (probe / "src/main.rs").write_text((HERE / "probe.rs").read_text().replace("GROUP", group))
    run([cargo, "generate-lockfile", "--offline"], probe, rust)
    # Go-valid surfaces that have not been lowered must refuse atomically.
    for label, setup, call, reason in (
        ("interface-reader", "var rd io.Reader = r;", "rd,b.LittleEndian,&dst", "stable stock bytes.NewReader"),
        ("native-order", "", "r,b.NativeEndian,&dst", "direct stock"),
        ("rebound", "r = bytes.NewReader([]byte{1});", "r,b.BigEndian,&dst", "stable stock bytes.NewReader"),
        ("machine-int", "var z int;", "r,b.BigEndian,&z", "fixed-width numeric slot"),
        ("unsupported-f32", "var z float32;", "r,b.BigEndian,&z", "local numeric slot"),
    ):
        inp = H["module"](w / (label+"-in"), label)
        imp = ';"io"' if label == "interface-reader" else ""
        (inp / "main.go").write_text('package main\nimport("bytes"; b "encoding/binary"' + imp + ')\n'
            'func main(){r:=bytes.NewReader([]byte{1}); var dst float64; _=dst; ' + setup + '_=b.Read(' + call + ')}\n')
        run(["go", "build", "-o", w / "negative-go", "."], inp, host)
        bad = w / (label+"-out")
        fail = H["translate"](cli, inp, bad, host, "omit", *PROFILE, status=2)
        require(not bad.exists() and reason.encode() in fail.stderr, f"wrong {label} refusal: {fail.stderr!r}")
        (out / (label+".json")).write_bytes(fail.stderr)
        shutil.rmtree(inp)
    for profile, flags in (("debug", []), ("release", ["--release"])):
        for label, expected in (("stock", 0), ("prints", 0), ("mutant", 101)):
            if label == "mutant" and profile == "release":
                continue
            exe = H["cargo_program"](cargo, ["test", "--no-run", "--locked", "--offline", *flags], w / label, rust, True)
            rows = run([exe, "--list", "--format", "terse"], w / "empty", runtime).stdout.decode().splitlines()
            name = "Example" if label == "prints" else "ExampleRead"
            exact = [s[:-6] for s in rows if s.endswith("::g_"+name+": test")]
            require(len(exact) == 1, "missing exact named Example")
            result = run([exe, "--exact", exact[0], "--test-threads=1"], w / "empty", runtime, status=expected)
            needle = b"1 passed; 0 failed" if expected == 0 else b"Go Example stdout differs"
            require(needle in result.stdout, "wrong original/mutant result")
            (out / f"{profile}-{label}.log").write_bytes(result.stdout)
        exe = H["cargo_program"](cargo, ["build", "--locked", "--offline", *flags], probe, rust, False)
        result = run([exe], w / "empty", runtime)
        require(not result.stderr and result.stdout == trace, "boundary mismatch: " + profile)
        (out / f"{profile}-boundary.log").write_bytes(result.stdout)
    (out / "receipt.json").write_text(json.dumps({"scope": "one adapter-backed original Example, not production/suite",
        "root": "encoding/binary.ExampleRead", "upstream": "2dc996f71b0ebafb77e64433e58333e049488a3c",
        "source_sha256": EXAMPLE_SHA, "compiler_sha256": sha(cli.read_bytes()), "go": go_version,
        "rust": rust_version, "profiles": ["debug", "release"], "boundary_sha256": TRACE}, indent=2) + "\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    out = args.fresh_output.absolute()
    out.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-binary-read-") as scratch:
        verify(args.compiler.resolve(strict=True), Path(scratch), out)
