"""Qualify unchanged Go 1.26.3 issue64565.go and independent string extrema controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

DIGEST = "a6d8ddf7e84b1559ddd1c46e8b508196e542b49a5b2401935539a04057134178"
OUT_DIGEST = "d504f2ffbf6746dbd45d7f6c846aba95a78f1fe57ae344fcbd94006ea04e095f"


def run(args, cwd, env, limit=120):
    return subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=limit)


def capture(report, name, result):
    (report / (name + ".stdout")).write_bytes(result.stdout)
    (report / (name + ".stderr")).write_bytes(result.stderr)
    (report / (name + ".status")).write_text(str(result.returncode) + "\n")
    if result.returncode:
        raise RuntimeError(f"{name} returned {result.returncode}: {result.stderr.decode(errors='replace')}")


CONTROL = b"""package main
func main() {
    a := "za"
    b := "z"
    c := "\\x80"
    println((min)(a, b, c) == "z", max(a, b, c) == "\\x80", min(c) == c)
}
"""
STATIC = b"""package main
func get() string { return "safe" }
func main() { x := "x"; println(max(x, get())) }
"""


def verify(cli, report):
    assert __debug__
    report.mkdir()
    cwd = Path.cwd()
    env = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                            GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                            GOTOOLCHAIN="local", GOTELEMETRY="off", GOPROXY="off",
                            GOSUMDB="off", CARGO_NET_OFFLINE="true")
    gov = run(["go", "version"], cwd, env)
    assert gov.returncode == 0 and gov.stdout.strip() == b"go version go1.26.3 linux/amd64"
    goroot = run(["go", "env", "GOROOT"], cwd, env)
    assert goroot.returncode == 0
    goroot = Path(os.fsdecode(goroot.stdout.strip())).resolve(strict=True)
    original = goroot / "test/fixedbugs/issue64565.go"
    original_out = original.with_suffix(".out")
    raw, reference = original.read_bytes(), original_out.read_bytes()
    assert raw.startswith(b"// run\n\n") and hashlib.sha256(raw).hexdigest() == DIGEST
    assert hashlib.sha256(reference).hexdigest() == OUT_DIGEST
    (report / original.name).write_bytes(raw)
    (report / original_out.name).write_bytes(reference)
    shutil.copyfile(goroot / "LICENSE", report / "GO-LICENSE")
    identity = run(["git", "show", "-s", "--format=%H%n%T", "HEAD"], cwd, env)
    assert identity.returncode == 0
    commit, tree = identity.stdout.decode().splitlines()
    (report / "PROVENANCE.json").write_text(json.dumps(
        dict(commit=commit, tree=tree, sha256=hashlib.sha256(cli.read_bytes()).hexdigest(),
             go=gov.stdout.decode().strip(), original_sha256=DIGEST), indent=2) + "\n")
    with tempfile.TemporaryDirectory(prefix="rg-string-extrema-") as tmp:
        w = Path(tmp)
        tools = w / "tools"
        tools.mkdir()
        rust_root = run(["rustc", "--print", "sysroot"], cwd, env)
        assert rust_root.returncode == 0
        rust = Path(os.fsdecode(rust_root.stdout.strip())) / "bin"
        rustv = run([rust / "rustc", "--version"], cwd, env)
        assert rustv.returncode == 0 and rustv.stdout.startswith(b"rustc 1.93.1 ")
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to(rust / name)
        for name in ("cc", "gcc", "as", "ar", "ld"):
            (tools / name).symlink_to(shutil.which(name))
        assert shutil.which("go", path=str(tools)) is None
        home = w / "home"
        home.mkdir()
        rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                        CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")
        for name, data, expected in (("issue64565", raw, reference),
                                     ("builtins", CONTROL, b"true true true\n"),
                                     ("static-refusal", STATIC, None)):
            source, target = w / name, w / (name + "-rust")
            source.mkdir()
            (source / "go.mod").write_text("module upstream.invalid/stringextrema\n\ngo 1.26.3\n")
            path = source / (name.replace("-", "_") + ".go")
            path.write_bytes(data)
            if expected is None:
                capture(report, name + ".go-build", run(
                    ["go", "build", "-buildvcs=false", "-o", w / "compile-only", "."], source, env))
            else:
                native = run(["go", "run", "."], source, env)
                capture(report, name + ".go", native)
                assert (native.stdout, native.stderr) == (b"", expected), name

            result = run([cli, "translate", "--source", source, "--out", target], source, env)
            if expected is None:
                assert result.returncode == 2 and result.stdout == b"" and not os.path.lexists(target), result
                diagnostic = json.loads(result.stderr)
                assert diagnostic["path"] == path.name and diagnostic["detail"] == (
                    "string min/max requires inert operands; split calls and other expressions into separate statements"
                ), diagnostic
                (report / (name + ".diagnostic.json")).write_bytes(result.stderr)
                continue
            capture(report, name + ".translate", result)
            manifest = json.loads((target / "go2rust-manifest.json").read_bytes())
            [row] = manifest["files"]
            assert (row["go"], row["sha256"]) == (path.name, hashlib.sha256(data).hexdigest())
            shutil.copytree(target, report / (name + "-generated"))
            shutil.rmtree(source)
            for profile in ("debug", "release"):
                result = run(["cargo", "run", "--offline", "--locked", "--quiet",
                              *(["--release"] if profile == "release" else [])], target, rust_env)
                capture(report, name + "." + profile, result)
                assert (result.stdout, result.stderr) == (native.stdout, native.stderr), (name, profile)
    print("Unchanged issue64565.go and string extrema controls match Go and Go-free Rust debug/release.")

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    verify(args.compiler.resolve(strict=True), args.evidence.resolve())
