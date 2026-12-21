#!/usr/bin/env python3
"""Replay unchanged Go 1.26.3 binary.ExampleWrite and concrete scalar-wire controls."""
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
TRACE = "3ab9ea8a548c93fb62785345c02a9334c262d002eb254f0193641aec5ffd8025"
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
    require(original.count(b"// Output: 18 2d") == 1, "wrong stdout mutation target")
    for label, data, expected in (("stock", original, 0),
                                  ("mutant", original.replace(b"// Output: 18 2d", b"// Output: 19 2d"), 1)):
        src = H["module"](w / (label + "-input"), "binary-write-" + label, "binary")
        (src / "example_test.go").write_bytes(data)
        for package in (("encoding/binary", ".") if label == "stock" else (".",)):
            result = run(["go", "test", "-p", "1", "-count=1", "-run", "^ExampleWrite$", "-v", package],
                         src, host, status=expected)
            needle = b"--- PASS: ExampleWrite " if expected == 0 else b"--- FAIL: ExampleWrite "
            require(needle in result.stdout, "Go did not execute expected root")
            (out / (label + ("-canonical" if package != "." else "-isolated") + ".log")).write_bytes(result.stdout)
        dst = w / label
        H["translate"](cli, src, dst, host, "examples", "--example-root", "ExampleWrite", *PROFILE)
        H["counterpart"](dst, "example_test.go", sha(data))
        rows = json.loads((dst / "go2rust-test-selection.json").read_bytes())["roots"]
        require(len(rows) == 10 and [r["name"] for r in rows if r["selected"]] == ["ExampleWrite"], "bad selection")
        if label == "stock":
            for name in ("go2rust-manifest.json", "go2rust-test-selection.json"):
                shutil.copyfile(dst / name, out / name)
        shutil.rmtree(src)
    ordinary = H["module"](w / "ordinary", "binary-write-ordinary")
    fixture = (HERE / "scalar.go.txt").read_bytes()
    (ordinary / "scalar.go").write_bytes(fixture)
    oracle = ordinary / "cmd"
    oracle.mkdir()
    (oracle / "main.go").write_bytes((HERE / "oracle.go.txt").read_bytes())
    trace = run(["go", "run", "./cmd"], ordinary, host).stdout
    require(sha(trace) == TRACE and len(trace.splitlines()) == 14, "actual Go boundary oracle changed")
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
    group = "p_" + sha(b"example.invalid/binary-write-ordinary")[:16]
    (probe / "src/main.rs").write_text((HERE / "probe.rs").read_text().replace("GROUP", group))
    run([cargo, "generate-lockfile", "--offline"], probe, rust)
    for label, setup, arg, expected in [
        ("dynamic-sink", "var target io.Writer = dst", "target, b.LittleEndian, int64(7)", "unrebound local"),
        ("dynamic-order", "var order b.ByteOrder = b.BigEndian", "dst, order, int32(7)", "encoding/binary.ByteOrder"),
        ("dynamic-number", "var number any = int32(8)", "dst, b.BigEndian, number", "non-scalar or named type: any"),
        ("rebound", "dst = new(bytes.Buffer)", "dst, b.BigEndian, int32(7)", "unrebound local"),
        ("native-order", "", "dst, b.NativeEndian, uint32(7)", "direct stock"),
        ("native-int", "", "dst, b.BigEndian, int(7)", "builtin fixed-width"),
    ]:
        src = H["module"](w / (label + "-input"), label)
        io = '; "io"' if label == "dynamic-sink" else ""
        (src / "main.go").write_text('package main\nimport ("bytes"; b "encoding/binary"' + io
               + ')\nfunc main(){dst:=new(bytes.Buffer);' + setup + ';_ = b.Write(' + arg + ')}\n')
        # The Go program must typecheck independently; native narrowing cannot hide bad inputs.
        run(["go", "build", "-o", str(w / "negative-go"), "."], src, host)
        dst = w / (label + "-refused")
        negative = H["translate"](cli, src, dst, host, "omit", *PROFILE, status=2)
        require(not dst.exists() and expected.encode() in negative.stderr, f"wrong {label} refusal: {negative.stderr!r}")
        (out / (label + ".json")).write_bytes(negative.stderr)
        shutil.rmtree(src)
    fmt_src = H["module"](w / "format-input", "format-refusal", "format")
    (fmt_src / "example_test.go").write_text('package format_test\nimport "fmt"\nfunc Example() {\n'
        'fmt.Printf("% x", "ab")\n// Output: 61 62\n}\n')
    go_string = run(["go", "test", "-count=1", "-run", "^Example$", "-v", "."], fmt_src, host)
    require(b"--- PASS: Example " in go_string.stdout, "format control invalid in Go")
    fmt_dst = w / "format-refused"
    negative = H["translate"](cli, fmt_src, fmt_dst, host, "examples", "--example-root", "Example", *PROFILE, status=2)
    require(not fmt_dst.exists() and b"Example fmt.Printf supports" in negative.stderr, "format widened beyond []byte")
    (out / "format-string-refusal.json").write_bytes(negative.stderr)
    shutil.rmtree(fmt_src)
    for profile, flags in (("debug", []), ("release", ["--release"])):
        for label, expected in (("stock", 0), ("mutant", 101)):
            if label == "mutant" and profile == "release":
                continue
            exe = H["cargo_program"](cargo, ["test", "--no-run", "--locked", "--offline", *flags], w / label, rust, True)
            rows = run([exe, "--list", "--format", "terse"], w / "empty", runtime).stdout.decode().splitlines()
            exact = [s[:-6] for s in rows if s.endswith("::g_ExampleWrite: test")]
            require(len(exact) == 1, "missing exact ExampleWrite")
            result = run([exe, "--exact", exact[0], "--test-threads=1"], w / "empty", runtime, status=expected)
            needle = b"1 passed; 0 failed" if expected == 0 else b"Go Example stdout differs"
            require(needle in result.stdout, "wrong original/mutant result")
            (out / f"{profile}-{label}.log").write_bytes(result.stdout)
        exe = H["cargo_program"](cargo, ["build", "--locked", "--offline", *flags], probe, rust, False)
        result = run([exe], w / "empty", runtime)
        require(not result.stderr and result.stdout == trace, "boundary mismatch: " + profile)
        (out / f"{profile}-boundary.log").write_bytes(result.stdout)
    (out / "receipt.json").write_text(json.dumps({"scope": "one adapter-backed original Example, not production/suite",
        "root": "encoding/binary.ExampleWrite", "upstream": "2dc996f71b0ebafb77e64433e58333e049488a3c",
        "source_sha256": EXAMPLE_SHA, "compiler_sha256": sha(cli.read_bytes()), "go": go_version,
        "rust": rust_version, "profiles": ["debug", "release"], "boundary_sha256": TRACE}, indent=2) + "\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    out = args.fresh_output.absolute()
    out.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-binary-write-") as scratch:
        verify(args.compiler.resolve(strict=True), Path(scratch), out)
