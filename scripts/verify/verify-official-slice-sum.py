"""Qualify the original Go 1.26.3 sum.go named command, not a fixture rewrite."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

DIGEST = "5a3aa6628de3b6e7c4908a61d2c1d56366da93bd5bf0d4a3ec63b99e07ecba5e"


def run(args, cwd, env, limit=120):
    return subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=limit)


def capture(report, name, result):
    (report / (name + ".stdout")).write_bytes(result.stdout)
    (report / (name + ".stderr")).write_bytes(result.stderr)
    (report / (name + ".status")).write_text(str(result.returncode) + "\n")
    if result.returncode:
        raise RuntimeError(f"{name} returned {result.returncode}: {result.stderr.decode(errors='replace')}")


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
    origin = goroot / "test/typeparam/sum.go"
    assert origin.is_file() and not origin.is_symlink()
    raw = origin.read_bytes()
    assert raw.startswith(b"// run\n\n") and hashlib.sha256(raw).hexdigest() == DIGEST
    (report / "sum.go").write_bytes(raw)
    shutil.copyfile(goroot / "LICENSE", report / "GO-LICENSE")
    identity = run(["git", "show", "-s", "--format=%H%n%T", "HEAD"], cwd, env)
    assert identity.returncode == 0
    commit, tree = identity.stdout.decode().splitlines()
    (report / "PROVENANCE.json").write_text(json.dumps(
        dict(commit=commit, tree=tree, sha256=hashlib.sha256(cli.read_bytes()).hexdigest(),
             go=gov.stdout.decode().strip(), original_sha256=DIGEST), indent=2) + "\n")
    with tempfile.TemporaryDirectory(prefix="rg-sum-") as tmp:
        w = Path(tmp)
        source, target, tools = (w / n for n in ("source", "generated", "tools"))
        source.mkdir()
        tools.mkdir()
        (source / "go.mod").write_text("module upstream.invalid/closed-slice-sum\n\ngo 1.26.3\n")
        nested = source / "lesson"
        nested.mkdir()
        (nested / "sum.go").write_bytes(raw)
        native = run(["go", "run", "./lesson/sum.go"], source, env)
        capture(report, "go", native)
        assert (native.stdout, native.stderr) == (b"", b"")
        translated = run([cli, "translate", "--source", source, "--entry-file",
                          "./lesson/sum.go", "--out", target], source, env)
        if translated.returncode and target.exists():
            raise RuntimeError("failed translation published a crate")
        capture(report, "translate", translated)
        manifest = json.loads((target / "go2rust-manifest.json").read_bytes())
        [row] = manifest["files"]
        assert (row["go"], row["sha256"]) == ("lesson/sum.go", DIGEST)
        counterpart = (target / row["rust"]).resolve(strict=True)
        assert counterpart.is_relative_to(target / "src") and counterpart.suffix == ".rs"
        post = json.loads((target / "go2rust-postprocess.json").read_bytes())
        assert post["mode"] == "fix"
        ledger = json.loads((target / "go2rust-specializations.json").read_bytes())
        assert len(ledger) == 2 and all(r["function"] == "Sum" and not r.get("test_only") for r in ledger)
        specs = {tuple(r["go_type_args"]): r["rust_symbol"] for r in ledger}
        assert set(specs) == {("int",), ("float64",)} and len(set(specs.values())) == 2
        code = counterpart.read_text()
        # The selected roots are short and the emitter has standalone Rust
        # functions; fail rather than silently accepting an unrecognized form.
        code = re.sub(r"(?m)^\s*//[^\n]*", "", code)
        [main] = re.findall(r"(?ms)^\s*(?:pub(?:\(crate\))?\s+)?fn g_main\s*\(\s*\)[^{]*\{(.*?)^\}", code)
        for typ, symbol in specs.items():
            assert re.fullmatch(r"_g_spec_[0-9a-f]{64}", symbol)
            [body] = re.findall(r"(?ms)^\s*(?:pub(?:\(crate\))?\s+)?fn " + symbol +
                                r"\s*\([^)]*\)[^{]*\{(.*?)^\}", code)
            assert len(re.findall(r"\b" + symbol + r"\s*\(", main)) == 2, symbol
            assert re.search(r"\bfor\s+_gri\s+in\s+0\s*\.\.\s*_grange\.len\(\)", body), body
            assert re.search(r"_grange\.get\s*\(\s*_gri\s+as\s+usize\s*\)", body), body
            assert ("wrapping_add" in body if typ == ("int",) else
                    "wrapping_add" not in body and bool(re.search(r"\s\+\s", body))), (typ, body)
        (report / "static-typed-calls.json").write_text(json.dumps(
            {typ[0]: symbol for typ, symbol in specs.items()}, indent=2) + "\n")
        shutil.copytree(target, report / "generated")
        shutil.rmtree(source)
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
        for profile in ("debug", "release"):
            result = run(["cargo", "run", "--offline", "--locked", "--quiet",
                          *(["--release"] if profile == "release" else [])], target, rust_env)
            capture(report, profile, result)
            assert (result.stdout, result.stderr) == (native.stdout, native.stderr)
    print("Original sum.go: Go and Go-free Rust debug/release match; two int and two float64 calls retained.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    verify(args.compiler.resolve(strict=True), args.evidence.resolve())
