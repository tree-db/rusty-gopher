#!/usr/bin/env python3
"""Replay original issue23536 and independent ordinary owned text snapshots."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess

BASE = runpy.run_path(str(Path(__file__).resolve().parent / "scanner" / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart, cargo_program = (
    BASE["module"], BASE["translate"], BASE["counterpart"], BASE["cargo_program"]
)
STOCK_NAME = "issue23536.go"
STOCK_SHA = "7127e3922299fa721e2c0200efbe1200d6b9066e69c81a071f5a47b19ff31c61"
BYTE = r"""package main

type B byte

func main() {
	var blank []B
	empty := string(blank)
	xs := []B{0xc3, 0xa9}
	a := xs
	before := (string)(xs)
	a[0] = 'C'
	a[1] = 'D'
	after := string(xs)
	println(empty == "", before == "é", after == "CD")
}
""".encode()
RUNE = r"""package main

type R rune

func main() {
	var blank []R
	empty := string(blank)
	xs := []R{'A', '€', '☕'}
	a := xs
	before := string(xs)
	a[0] = 'B'
	after := string(xs)
	println(empty == "", before == "A€☕", after == "B€☕")
}
""".encode()
SHADOW = b"""package main

type B byte

func string(b []B) int { return len(b) + 7 }

func main() {
	var b []B
	println(string(b))
}
"""


def captured(args, cwd, env, dest, label):
    p = subprocess.run([str(a) for a in args], cwd=cwd, env=env, capture_output=True, timeout=110)
    (dest / f"{label}.stdout").write_bytes(p.stdout)
    (dest / f"{label}.stderr").write_bytes(p.stderr)
    (dest / f"{label}.exit-status").write_text(f"{p.returncode}\n")
    require(p.returncode == 0, f"{label}: expected status 0, got {p.returncode}")
    return p.stdout, p.stderr


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    out = args.fresh_output.absolute()
    out.mkdir()
    for name in ("tmp", "run", "rust-tools", "cargo-home", "empty-path"):
        (out / name).mkdir()
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(out / "tmp"),
    }
    versions = {"go": run(["go", "version"], out, host).stdout.decode().strip(),
                "rustc": run(["rustc", "--version"], out, host).stdout.decode().strip()}
    require(versions["go"] == "go version go1.26.3 linux/amd64", "unexpected native Go")
    require(versions["rustc"].startswith("rustc 1.93.1 "), "unexpected Rust compiler")
    sysroot = Path(run(["rustc", "--print", "sysroot"], out, host).stdout.decode().strip())
    tools = out / "rust-tools"
    for name in ("cargo", "rustc", "rustdoc"):
        (tools / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        path = shutil.which(name)
        require(path is not None, f"missing linker tool: {name}")
        (tools / name).symlink_to(Path(path).resolve(strict=True))
    rust = {"PATH": str(tools), "HOME": str(out / "run"), "LANG": "C",
            "TMPDIR": str(out / "tmp"), "CARGO_HOME": str(out / "cargo-home"),
            "CARGO_TARGET_DIR": str(out / "target"), "CARGO_NET_OFFLINE": "true",
            "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0"}
    runner = rust | {"PATH": str(out / "empty-path")}
    require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=runner["PATH"]),
            "Go is on a native Rust PATH")
    cargo = tools / "cargo"
    versions["cargo"] = run([cargo, "--version"], out, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unexpected Cargo")

    goroot = Path(run(["go", "env", "GOROOT"], out, host).stdout.decode().strip())
    stock = goroot / "test" / "fixedbugs" / STOCK_NAME
    original = stock.read_bytes()
    require(sha(original) == STOCK_SHA and original.startswith(b"// run\n\n") and
            not stock.with_suffix(".out").exists(), "stock source or native oracle changed")
    canonical = captured(["go", "run", "-p", "1", stock], out, host, out, "stock-go-canonical")
    require(canonical == (b"", b""), "canonical Go original emitted unexpected output")

    byte_marker = b".with_values(crate::go_string::Str::new)"
    rune_marker = b"crate::go_string::rune_slice_text("
    rows = {}
    for name, filename, content, expected, markers in (
        ("stock", STOCK_NAME, original, b"", (True, True)),
        ("byte-only", "main.go", BYTE, b"true true true\n", (True, False)),
        ("rune-only", "main.go", RUNE, b"true true true\n", (False, True)),
        ("shadow", "main.go", SHADOW, b"7\n", (False, False)),
    ):
        src = module(out / f"{name}-input", f"named-text-snapshot-{name}")
        gofile = src / filename
        gofile.write_bytes(content)
        goexe = out / f"{name}-go-exe"
        run(["go", "build", "-p", "1", "-o", goexe, "."], src, host)
        native = captured([goexe], out / "run", runner, out, name + "-go")
        require(native == (b"", expected), f"{name}: unexpected Go streams")
        generated = out / (name + "-rust")
        translate(compiler, src, generated, host, "omit")
        counterpart(generated, filename, sha(content))
        code = b"\n".join(p.read_bytes() for p in (generated / "src").rglob("*.rs")
                          if not p.name.startswith("go_"))
        require((byte_marker in code, rune_marker in code) == markers,
                f"{name}: named text snapshot paths differ from selection")
        require(gofile.read_bytes() == content, f"{name}: original input bytes changed")
        src.rename(out / (name + "-source-evidence"))
        require(not src.exists(), "Go sources remain at their original translation path")
        native_profiles = {}
        for profile in ("debug", "release"):
            flags = ["--release"] if profile == "release" else []
            exe = cargo_program(cargo, ["build", "--offline", "--locked", *flags],
                                generated, rust, False)
            result = captured([exe], out / "run", runner, out, name + "-rust-" + profile)
            require(result == native, f"{name}/{profile}: native Go/Rust output differs")
            native_profiles[profile] = {"exit": 0, "stdout_sha256": sha(result[0]),
                                        "stderr_sha256": sha(result[1])}
        rows[name] = {"original": name == "stock", "source_sha256": sha(content),
                      "go_exit": 0, "native_rust": native_profiles}
    note = {"compiler_sha256": sha(compiler.read_bytes()), "canonical_original_go_exit": 0,
            "toolchain": versions, "cases": rows}
    (out / "receipt.json").write_text(json.dumps(note, indent=2, sort_keys=True) + "\n")
    print(json.dumps(note, sort_keys=True))


if __name__ == "__main__":
    main()
