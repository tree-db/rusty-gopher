#!/usr/bin/env python3
"""Whole stock mapimp in Go only; original mapper library with two separately authored native controls."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import tempfile

DRIVER_SHA = "a9479d7c22dbe82085d58f275f1d94aa1b9caab62b8d5507762a10a3696a4e4b"
LIB_SHA = "d9dfe22b24f37f9c13deba535fbf9d8678d90c19a8f3badb6ffdf599eedfa38c"
MAIN_SHA = "5374640d71e85320865712051c73795a107d26b07d580f74b9d2541b8088c95a"
CALLERS = {
    "historical": ("package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"example.org/mapped/a\"\n)\n\nfunc triple(x int) int { return x*3 }\nfunc negative(x float64) bool { return x < 0 }\nfunc observed(x int) int { fmt.Println(x); return x+1 }\n\nfunc main() {\n\ttext:=a.Mapper([]int{1,2,3},strconv.Itoa)\n\tfmt.Println(text[0])\n\tfmt.Println(text[1])\n\tfmt.Println(text[2])\n\txs:=[]int{-2,11,4}\n\tgot:=a.Mapper(xs,triple)\n\tfmt.Println(got[0])\n\tfmt.Println(got[1])\n\tfmt.Println(got[2])\n\tfmt.Println(len(got))\n\tfmt.Println(cap(got))\n\tflags:=a.Mapper([]float64{2.5,-3.25},negative)\n\tfmt.Println(flags[0])\n\tfmt.Println(flags[1])\n\tvar empty []int\n\tout:=a.Mapper(empty,observed)\n\tfmt.Println(len(out))\n\tfmt.Println(cap(out))\n\tfmt.Println(out==nil)\n\tgot[1]=99\n\tfmt.Println(xs[1])\n\tfmt.Println(got[1])\n\tchanged:=a.Mapper(xs,func(n int) int { return n+1 })\n\tfmt.Println(changed[2])\n\ttraced:=a.Mapper(xs,observed)\n\tfmt.Println(traced[0])\n}\n", "3530495f33861497e8f2782fc032e2c99d7ff90ebdacf1c5e030b9561a896501", b"1\n2\n3\n-6\n33\n12\n3\n3\nfalse\ntrue\n0\n0\nfalse\n11\n99\n5\n-2\n11\n4\n-1\n"),
    "capacity": ("package main\n\nimport (\n\t\"fmt\"\n\t\"example.org/mapped/a\"\n)\n\nfunc twice(v int) int { return v * 2 }\n\nfunc main() {\n\tvalues := make([]int, 2, 5)\n\tvalues[0] = 4\n\tvalues[1] = -3\n\tresult := a.Mapper(values, twice)\n\tfmt.Println(len(values), cap(values), len(result), cap(result))\n\tfmt.Println(result[0], result[1])\n}\n", "7ca61d9848d64e1fbfa6381806cd44c8b1f478f9e823fba4c64bd4a3c50daa44", b"2 5 2 2\n8 -6\n"),
}


def digest(content):
    return hashlib.sha256(content).hexdigest()


def run(argv, cwd, env, receipt):
    try:
        p = subprocess.run(argv, cwd=cwd, env=env, capture_output=True, timeout=90)
    except subprocess.TimeoutExpired as exc:
        receipt.with_suffix(".stdout").write_bytes(exc.stdout or b"")
        receipt.with_suffix(".stderr").write_bytes(exc.stderr or b"")
        receipt.with_suffix(".exit-status").write_text("timeout\n")
        raise
    receipt.with_suffix(".stdout").write_bytes(p.stdout)
    receipt.with_suffix(".stderr").write_bytes(p.stderr)
    receipt.with_suffix(".exit-status").write_text(f"{p.returncode}\n")
    if p.returncode:
        raise SystemExit(f"{argv[0]} failed ({p.returncode})\n{p.stderr.decode(errors='replace')}")
    return p.stdout, p.stderr


def pinned(path, sha):
    content = path.read_bytes()
    assert digest(content) == sha, path
    return content


def snapshot_generated(out, dest):
    # Save only known crate files, without trusting the emitted source map.
    # A later mapping assertion can then fail without losing the raw Rust.
    root = out.parent.resolve(strict=True) / out.name
    assert stat.S_ISDIR(out.lstat().st_mode) and out.resolve(strict=True) == root, out
    candidates = [out / name for name in (
        "Cargo.toml", "Cargo.lock", "go2rust-manifest.json", "go2rust-specializations.json",
        "go2rust-generic-records.json", "go2rust-stdlib-adapters.json", "go2rust-append-profile.json",
    )]
    src = out / "src"
    assert not src.is_symlink() and (not src.exists() or src.is_dir()), src
    if src.is_dir():
        candidates.extend(sorted(src.rglob("*.rs")))
    files = []
    for path in candidates:
        try:
            info = path.lstat()
        except FileNotFoundError:
            continue
        assert stat.S_ISREG(info.st_mode) and info.st_nlink == 1, path
        assert path.resolve(strict=True).is_relative_to(root), path
        files.append(path)
    dest.mkdir()
    for path in files:
        copy = dest / path.relative_to(out)
        copy.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(path, copy)


def assert_mapping(out, caller_sha):
    files = json.loads((out / "go2rust-manifest.json").read_bytes())["files"]
    want = {"a/a.go": LIB_SHA, "main.go": caller_sha}
    assert len(files) == len(want) and {row["go"]: row["sha256"] for row in files} == want
    for row in files:
        assert row["role"] == "production"
        p = (out / row["rust"]).resolve(strict=True)
        assert p.is_relative_to(out / "src") and p.suffix == ".rs"
    assert not any(p.is_symlink() or p.suffix == ".go" for p in out.rglob("*"))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    evidence = args.evidence.resolve()
    evidence.mkdir()
    binary = args.binary.resolve(strict=True)
    (evidence / "compiler.sha256").write_text(digest(binary.read_bytes()) + "\n")
    env = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local",
        "CGO_ENABLED": "0", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
        "GOPROXY": "off", "GOSUMDB": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOTELEMETRY": "off",
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "CARGO_TARGET_DIR", "RUSTFLAGS", "CARGO_ENCODED_RUSTFLAGS"):
        env.pop(key, None)
    assert run(["go", "version"], ".", env, evidence / "go-version")[0] == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(run(["go", "env", "GOROOT"], ".", env, evidence / "go-root")[0].decode().strip())
    src = goroot / "test" / "typeparam"
    stock = evidence / "official-go-only"
    stock.mkdir()
    driver = pinned(src / "mapimp.go", DRIVER_SHA)
    lib = pinned(src / "mapimp.dir" / "a.go", LIB_SHA)
    original = pinned(src / "mapimp.dir" / "main.go", MAIN_SHA)
    for name, data in (("mapimp.go", driver), ("a.go", lib), ("main.go", original)):
        (stock / name).write_bytes(data)
    (stock / "LICENSE-Go").write_bytes((goroot / "LICENSE").read_bytes())
    (stock / "INPUTS.sha256").write_text(f"{DRIVER_SHA}  mapimp.go\n{LIB_SHA}  a.go\n{MAIN_SHA}  main.go\n")
    logs, _ = run(["go", "test", "-p", "1", "-count=1", "-json", "-run",
                   r"^Test$/^typeparam$/^mapimp\.go$", "cmd/internal/testdir"],
                  goroot / "src", env, stock / "canonical")
    events = [json.loads(line) for line in logs.splitlines()]
    assert len([e for e in events if e.get("Action") == "pass" and e.get("Test") == "Test/typeparam/mapimp.go"
                and e.get("Package") == "cmd/internal/testdir"]) == 1
    sysroot = Path(run(["rustc", "--print", "sysroot"], ".", env, evidence / "rust-sysroot")[0].decode().strip())
    assert run([sysroot / "bin/rustc", "--version"], ".", env, evidence / "rust-version")[0].startswith(b"rustc 1.93.1 ")
    with tempfile.TemporaryDirectory(prefix="go2rust-typed-map-") as directory:
        d = Path(directory)
        # Retain the old whole-original native reference in addition to the canonical test.
        native = d / "official"
        (native / "a").mkdir(parents=True)
        (native / "a/a.go").write_bytes(lib)
        (native / "main.go").write_bytes(original)
        assert run(["go", "run", "-p=1", "."], native, env | {"GO111MODULE": "off"}, stock / "native") == (b"", b"")
        shutil.rmtree(native)
        tools = d / "rust-tools"
        tools.mkdir()
        home = d / "home"
        home.mkdir()
        for name in ("rustc", "rustdoc", "cargo", "cc", "gcc", "ld", "as", "ar"):
            path = sysroot / "bin" / name if name in ("rustc", "rustdoc", "cargo") else Path(shutil.which(name) or "/not-installed")
            assert path.is_file(), name
            (tools / name).symlink_to(path)
        assert not shutil.which("go", path=str(tools))
        rustenv = {
            "HOME": str(home), "PATH": str(tools), "CARGO_HOME": str(home / "cargo"),
            "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true",
        }
        for name, (source, sha, expected) in CALLERS.items():
            raw = source.encode()
            assert digest(raw) == sha, name
            receipt = evidence / name
            receipt.mkdir()
            (receipt / "a.go").write_bytes(lib)
            (receipt / "caller.go.example").write_bytes(raw)
            (receipt / "expected.stdout").write_bytes(expected)
            (receipt / "INPUTS.sha256").write_text(f"{LIB_SHA}  a.go\n{sha}  caller.go.example\n")
            fixture = d / f"source-{name}"
            (fixture / "a").mkdir(parents=True)
            (fixture / "a/a.go").write_bytes(lib)
            (fixture / "go.mod").write_text("module example.org/mapped\n\ngo 1.26\n")
            (fixture / "main.go").write_bytes(raw)
            native_result = run(["go", "run", "-p=1", "."], fixture, env, receipt / "go")
            assert native_result == (expected, b"")
            out = d / f"generated-{name}"
            run([binary, "translate", "--source", fixture, "--package", ".", "--rust-layout", "legacy",
                 "--postprocess", "none", "--out", out], d, env, receipt / "translate")
            snapshot_generated(out, receipt / "generated")
            assert_mapping(out, sha)
            shutil.rmtree(fixture)
            for profile in ("debug", "release"):
                target = d / f"target-{name}-{profile}"
                env_r = rustenv | {"CARGO_TARGET_DIR": str(target)}
                extra = [] if profile == "debug" else ["--release"]
                run(["cargo", "build", "--offline", "--locked", "--quiet", *extra], out, env_r, receipt / f"build-{profile}")
                data, _ = run(["cargo", "metadata", "--no-deps", "--offline", "--format-version", "1"],
                              out, env_r, receipt / f"targets-{profile}")
                meta = json.loads(data)
                names = [t["name"] for pkg in meta["packages"] for t in pkg["targets"] if "bin" in t["kind"]]
                assert len(names) == 1
                result = run([target / profile / names[0]], out, env_r, receipt / f"rust-{profile}")
                assert result == native_result, (name, profile)
    print("Whole mapimp: native Go only. Original a.go plus historical and spare-capacity callers: Go and both Go-free Rust profiles matched.")


if __name__ == "__main__":
    main()
