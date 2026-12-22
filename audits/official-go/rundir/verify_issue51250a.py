#!/usr/bin/env python3
"""Verify the unchanged official graph and independent, fully translated nominal switch controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
CASES = {"base": None, "global-alias": None, "parameter-alias": None,
         "global-defined": "global", "parameter-defined": "callee",
         "same-package-name-alias": None, "same-package-name-defined": "callee"}
REFUSALS = {"unregistered", "mutable", "escape", "bound-case", "nonliteral"}


def run(args, **kw):
    return subprocess.run(args, check=True, timeout=300, **kw)


def observe(cmd, cwd, env):
    r = subprocess.run(cmd, capture_output=True, timeout=60, cwd=cwd, env=env)
    return r.returncode, r.stdout, r.stderr


def verify(cli, report, w):
    go = Path(shutil.which("go")).resolve()
    ge = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
              GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off",
              GOMAXPROCS="1", GODEBUG="", GOTRACEBACK="none")
    goroot = Path(run([go, "env", "GOROOT"], env=ge, capture_output=True, text=True).stdout.strip())
    prefix = goroot / "test/typeparam"
    checked = report / "official"
    run([sys.executable, "-IB", HERE / "verify_rundir.py", "--catalog", HERE / "package-graphs.json",
         "--goroot", goroot, "--out", checked, "--case", "issue51250a", "--native"], env=ge)
    shutil.copy(goroot / "LICENSE", report / "GO-LICENSE")
    generated = report / "original-generated"
    for target in (generated, w / "repeat"):
        run([cli, "translate", "--source", prefix, "--official-rundir", "issue51250a",
             "--postprocess", "none", "--out", target], env=ge)
    run(["diff", "-rq", generated, w / "repeat"])
    goenv = w / "control-graphs"
    run([go, "test", "-p=1", "-count=1", "./internal/compiler", "-run", "^TestSealedNominalSwitchControls$",
         "-args", "-sealed-nominal-test-output="+str(goenv)], cwd=HERE.parents[2], env=ge)
    assert {f.name for f in goenv.iterdir()} == set(CASES) | REFUSALS
    assert all(not (goenv / n / "generated").exists() for n in REFUSALS)
    std = run([go, "list", "-export", "-f", "{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}", "std"],
              cwd=w, env=ge, capture_output=True).stdout
    tools, home = w / "tools", w / "home"
    tools.mkdir()
    home.mkdir()
    rust = Path(run(["rustc", "--print", "sysroot"], capture_output=True, text=True).stdout.strip()) / "bin"
    assert run([rust / "rustc", "--version"], capture_output=True, text=True).stdout.startswith("rustc 1.93.1 ")
    for t in ("cargo", "rustc", "rustdoc"):
        (tools / t).symlink_to(rust / t)
    for t in ("cc", "gcc", "as", "ar", "ld"):
        (tools / t).symlink_to(shutil.which(t))
    rustenv = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                   CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")
    assert shutil.which("go", path=rustenv["PATH"]) is None
    results = []

    def compare(name, tree, inputs, expected, nclasses):
        hashes = {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in inputs.glob("*.go")}
        rows = json.loads((tree / "go2rust-manifest.json").read_bytes())["files"]
        assert len(rows) == len(hashes) and all(
            hashes.pop(Path(r["go"]).name) == r["sha256"] and
            r["package"] == ("main" if Path(r["go"]).stem == "main" else "test/"+Path(r["go"]).stem)
            for r in rows)
        assert not hashes
        assert len(json.loads((tree / "go2rust-generic-records.json").read_bytes())) == nclasses
        target = w / ("target-" + name)
        for profile in ("debug", "release"):
            args = ["cargo", "build", "--offline", "--locked", "--quiet", "--target-dir", target]
            if profile == "release":
                args.append("--release")
            run(args, env=rustenv, cwd=tree)
            got = observe([target / profile / "go2rust-output"], w, {"PATH":str(w / "empty-path")})
            if got != expected:
                raise ValueError((name, profile, got, expected))
            results.append(dict(case=name, profile=profile, exit=got[0], stdout_hex=got[1].hex(),
                                stderr_hex=got[2].hex(), specializations=nclasses))

    compare("official", generated, checked / "issue51250a.dir",
            (0, (checked/"issue51250a.stdout").read_bytes(), (checked/"issue51250a.stderr").read_bytes()), 1)
    for case, arm in CASES.items():
        path = goenv / case
        inputs = path / "inputs"
        order = [n for n in ("box", "store", "other", "main") if (inputs / (n+".go")).exists()]
        cfg = path / "importcfg"
        cfg.write_bytes(std + b"".join(f"\npackagefile test/{n}={path}/{n}.a".encode() for n in order[:-1]))
        for n in order:
            run([go, "tool", "compile", "-D", "test", "-p", "main" if n=="main" else "test/"+n,
                 "-importcfg", cfg, "-o", path / (n+".a"), inputs / (n+".go")], cwd=path, env=ge)
        run([go, "tool", "link", "-buildid=test", "-importcfg", cfg, "-o", path / "native", path / "main.a"],
            cwd=path, env=ge)
        native = observe([path / "native"], path, ge)
        expected = (2, b"", f"panic: default:{arm}\n".encode()) if arm else (0, b"", b"")
        if native != expected:
            raise ValueError((case, native, expected))
        compare(case, path/"generated", inputs, native, 2 if arm else 1)
    (report / "parity.json").write_text(json.dumps(results, indent=2) + "\n")


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("cli", type=Path)
    p.add_argument("new_report_dir", type=Path)
    a = p.parse_args()
    a.new_report_dir.mkdir()
    with tempfile.TemporaryDirectory(prefix="sealed-nominal-") as tmp:
        verify(a.cli.resolve(), a.new_report_dir.resolve(), Path(tmp))
