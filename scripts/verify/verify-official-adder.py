"""Qualify the original Go 1.26.3 adder.go named command, not a fixture rewrite."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

DIGEST = "ec0473eea4504e4cba99d2642e0718f0a1c3693288e5cd8f916db1c2467af03b"


def run(args, cwd, env, limit=120):
    return subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=limit)


def capture(report, name, result):
    (report / (name + ".stdout")).write_bytes(result.stdout)
    (report / (name + ".stderr")).write_bytes(result.stderr)
    (report / (name + ".status")).write_text(str(result.returncode) + "\n")
    if result.returncode:
        raise RuntimeError(f"{name} returned {result.returncode}: {result.stderr.decode(errors='replace')}")


def verify_refusals(cli, report, work, raw, env):
    original_body = b"\treturn a + b\n"
    assert raw.count(original_body) == 1
    cases = (
        ("reversed-operands", raw.replace(original_body, b"\treturn b + a\n", 1),
         "lesson/adder.go", ["--entry-file", "./lesson/adder.go"]),
        ("embedded-constraint", raw + b"\ntype ExtraConstraint interface { AddType }\n",
         "lesson/adder.go", ["--entry-file", "./lesson/adder.go"]),
        ("default-selection", raw, "adder.go", []),
    )
    receipts = []
    for name, payload, rel, select in cases:
        control = work / ("control-" + name)
        control.mkdir()
        (control / "go.mod").write_text("module upstream.invalid/adder\n\ngo 1.26.3\n")
        path = control / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(payload)

        # Compile valid Go controls without running them: their outcome guards
        # are intentionally irrelevant to this static admission boundary.
        go = run(["go", "build", "-buildvcs=false", "-o", work / (name + ".go-bin"),
                  "./" + rel], control, env)
        capture(report, name + ".go-build", go)
        target = work / (name + ".crate")
        assert not os.path.lexists(target)
        result = run([cli, "translate", "--source", control, *select, "--out", target],
                     control, env)
        (report / (name + ".translate.stdout")).write_bytes(result.stdout)
        (report / (name + ".translate.stderr")).write_bytes(result.stderr)
        (report / (name + ".translate.status")).write_text(str(result.returncode) + "\n")
        assert result.returncode == 2 and result.stdout == b"", (name, result)
        assert not os.path.lexists(target), f"{name}: refusal published output"
        diagnostic = json.loads(result.stderr)
        line = next(i for i, row in enumerate(payload.splitlines(), 1) if row.startswith(b"func Add["))
        assert diagnostic == {
            "code": "unsupported", "path": rel, "line": line, "column": 1,
            "detail": "generic function must be a private local function with a body "
                      "unless it has a certified Go ABI Sizeof body",
        }, (name, diagnostic)
        assert path.read_bytes() == payload
        receipts.append(dict(case=name, sha256=hashlib.sha256(payload).hexdigest(),
                             go_build_exit=go.returncode, rust_translate_exit=result.returncode,
                             output_published=False, diagnostic=diagnostic))
    (report / "static-refusals.json").write_text(json.dumps(receipts, indent=2) + "\n")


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
    origin = goroot / "test/typeparam/adder.go"
    assert origin.is_file() and not origin.is_symlink()
    raw = origin.read_bytes()
    assert raw.startswith(b"// run\n\n") and hashlib.sha256(raw).hexdigest() == DIGEST
    (report / "adder.go").write_bytes(raw)
    shutil.copyfile(goroot / "LICENSE", report / "GO-LICENSE")
    identity = run(["git", "show", "-s", "--format=%H%n%T", "HEAD"], cwd, env)
    assert identity.returncode == 0
    commit, tree = identity.stdout.decode().splitlines()
    (report / "PROVENANCE.json").write_text(json.dumps(
        dict(commit=commit, tree=tree, sha256=hashlib.sha256(cli.read_bytes()).hexdigest(),
             go=gov.stdout.decode().strip(), original_sha256=DIGEST), indent=2) + "\n")
    with tempfile.TemporaryDirectory(prefix="rg-adder-") as tmp:
        w = Path(tmp)
        source, target, tools = (w / n for n in ("source", "generated", "tools"))
        source.mkdir()
        tools.mkdir()
        (source / "go.mod").write_text("module upstream.invalid/adder\n\ngo 1.26.3\n")
        nested = source / "lesson"
        nested.mkdir()
        (nested / "adder.go").write_bytes(raw)
        native = run(["go", "run", "./lesson/adder.go"], source, env)
        capture(report, "go", native)
        assert (native.stdout, native.stderr) == (b"", b"")
        translated = run([cli, "translate", "--source", source, "--entry-file",
                          "./lesson/adder.go", "--out", target], source, env)
        if translated.returncode and target.exists():
            raise RuntimeError("failed translation published a crate")
        capture(report, "translate", translated)
        manifest = json.loads((target / "go2rust-manifest.json").read_bytes())
        [row] = manifest["files"]
        assert (row["go"], row["sha256"]) == ("lesson/adder.go", DIGEST)
        counterpart = (target / row["rust"]).resolve(strict=True)
        assert counterpart.is_relative_to(target / "src") and counterpart.suffix == ".rs"
        post = json.loads((target / "go2rust-postprocess.json").read_bytes())
        assert post["mode"] == "fix"
        ledger = json.loads((target / "go2rust-specializations.json").read_bytes())
        assert len(ledger) == 2 and all(r["function"] == "Add" and not r.get("test_only") for r in ledger)
        specs = {tuple(r["go_type_args"]): r["rust_symbol"] for r in ledger}
        assert set(specs) == {("int",), ("string",)} and len(set(specs.values())) == 2
        code = counterpart.read_text()
        # The selected roots are short and the emitter has standalone Rust
        # functions; fail rather than silently accepting an unrecognized form.
        code = re.sub(r"(?m)^\s*//[^\n]*", "", code)
        [main] = re.findall(r"(?ms)^\s*(?:pub(?:\(crate\))?\s+)?fn g_main\s*\(\s*\)[^{]*\{(.*?)^\}", code)
        for typ, symbol in specs.items():
            assert re.fullmatch(r"_g_spec_[0-9a-f]{64}", symbol)
            [body] = re.findall(r"(?ms)^\s*(?:pub(?:\(crate\))?\s+)?fn " + symbol +
                                r"\s*\([^)]*\)[^{]*\{(.*?)^\}", code)
            assert re.search(r"\b" + symbol + r"\s*\(", main), symbol
            assert (".wrapping_add(" in body if typ == ("int",) else
                    bool(re.search(r"\+\s*&", body))), (typ, body)
        (report / "static-typed-calls.json").write_text(json.dumps(
            {typ[0]: symbol for typ, symbol in specs.items()}, indent=2) + "\n")
        verify_refusals(cli, report, w, raw, env)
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
    print("Original adder.go: Go and Go-free Rust debug/release match; int and string calls retained; three static refusals confirmed.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    verify(args.compiler.resolve(strict=True), args.evidence.resolve())
