#!/usr/bin/env python3
"""Replay aliasimp with both real testdir and Go-free Rust, then force each of its four guards."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent


def run(args, **kw):
    return subprocess.run(args, check=True, timeout=300, **kw)


def replay(cli, report, w):
    go = Path(shutil.which("go")).resolve()
    goroot = Path(subprocess.check_output([go, "env", "GOROOT"], text=True).strip())
    native = report / "original"
    run([sys.executable, "-IB", HERE / "verify_rundir.py", "--catalog", HERE / "package-graphs.json",
         "--goroot", goroot, "--out", native, "--case", "aliasimp", "--native"])
    shutil.copy(goroot / "LICENSE", report / "GO-LICENSE")
    generated = report / "generated"
    for dest in [generated, w / "repeat"]:
        run([cli, "translate", "--source", goroot / "test/typeparam", "--official-rundir", "aliasimp",
             "--postprocess", "none", "--out", dest])
    run(["diff", "-rq", generated, w / "repeat"])
    orig = native / "aliasimp.dir"
    rows = json.loads((generated / "go2rust-manifest.json").read_bytes())["files"]
    expected = {"main.go": "main", "a.go": "test/a"}
    assert len(rows) == len(expected)
    for row in rows:
        leaf = Path(row["go"]).name
        assert row["package"] == expected.pop(leaf)
        assert row["sha256"] == hashlib.sha256((orig / leaf).read_bytes()).hexdigest()
    specs = json.loads((generated / "go2rust-generic-records.json").read_bytes())
    assert sorted((s["package"], s["type"], s["go_type_args"]) for s in specs) == [
        ("main", "R", ["int"]), ("test/a", "Rimp", ["string"])]

    tool = w / "tools"
    home = w / "home"
    home.mkdir()
    tool.mkdir()
    rust = Path(subprocess.check_output(["rustc", "--print", "sysroot"], text=True).strip()) / "bin"
    assert subprocess.check_output([rust / "rustc", "--version"], text=True).startswith("rustc 1.93.1 ")
    for t in ["rustc", "rustdoc", "cargo"]:
        (tool / t).symlink_to(rust / t)
    for t in ["cc", "gcc", "as", "ld", "ar"]:
        (tool / t).symlink_to(shutil.which(t))
    env = dict(PATH=str(tool), HOME=str(home), CARGO_HOME=str(home / "cargo"), CARGO_NET_OFFLINE="true",
               CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings", GOTRACEBACK="none")
    assert shutil.which("go", path=str(tool)) is None
    results = []

    def observe(cmd, cwd, en):
        r = subprocess.run(cmd, cwd=cwd, env=en, capture_output=True, timeout=90, check=False)
        return r.returncode, r.stdout, r.stderr

    def compare(variant, path, want):
        for profile in ["debug", "release"]:
            # Separate target dirs avoid reusing old executables for crates
            # sharing both a package name and source modification times.
            target = w / ("target-" + variant)
            args = ["cargo", "build", "--locked", "--offline", "--quiet", "--target-dir", target]
            if profile == "release":
                args += ["--release"]
            run(args, cwd=path, env=env)
            actual = observe([target / profile / "go2rust-output"], path, env)
            if actual != want:
                raise ValueError((variant, profile, actual, want))
            results.append(dict(variant=variant, profile=profile, exit=actual[0],
                                stdout_hex=actual[1].hex(), stderr_hex=actual[2].hex()))

    compare("unchanged", generated, (0, (native / "aliasimp.stdout").read_bytes(),
                                     (native / "aliasimp.stderr").read_bytes()))
    # All originals remain untouched. Inject the same nonzero field just after
    # its initialization in independent scratch copies, preserving each real
    # guard and panic, to disprove vacuous empty output and fabricated defaults.
    for var, gv, rv, expected_bytes in [
            ("s", "-17", "-17", b"-17"), ("s2", "29", "29", b"29"),
            ("s3", '"left"', 'crate::go_string::Str::new(b"left")', b"left"),
            ("s4", '"right\\nside"', 'crate::go_string::Str::new(b"right\\nside")', b"right\n\tside")]:
        base = w / ("control-" + var)
        g = base / "go"
        (g / "a").mkdir(parents=True)
        shutil.copy(orig / "a.go", g / "a")
        text, n = re.subn(rf"(?m)^(\s*var {var} [^\n]+)$", lambda m: m[0] + f"\n\t{var}.F = {gv}",
                          (orig / "main.go").read_text())
        assert n == 1
        (g / "main.go").write_text(text)
        ge = dict(os.environ, GO111MODULE="off", GOTOOLCHAIN="local", GOAMD64="v1", GOFLAGS="",
                  GOENV="off", GOWORK="off", CGO_ENABLED="0", GOTRACEBACK="none")
        run([go, "build", "-p", "1", "-o", base / "native", "."], env=ge, cwd=g)
        want = observe([base / "native"], g, ge)
        assert want == (2, b"", b"panic: " + expected_bytes + b"\n"), (var, want)
        rust_copy = base / "rust"
        shutil.copytree(generated, rust_copy)
        leaf = rust_copy / "src/ported/aliasimp.dir/main.rs"
        text, n = re.subn(rf"(?m)^let mut g_{var}: [^\n]+ = Default::default\(\);$",
                          lambda m: m[0] + f"\ng_{var}.g_F = {rv};", leaf.read_text())
        assert n == 1, var
        leaf.write_text(text)
        compare(var, rust_copy, want)
    (report / "parity.json").write_text(json.dumps(results, indent=2) + "\n")


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("cli", type=Path)
    p.add_argument("new_report_dir", type=Path)
    args = p.parse_args()
    args.new_report_dir.mkdir()
    with tempfile.TemporaryDirectory(prefix="aliasimp-") as w:
        replay(args.cli.resolve(), args.new_report_dir.resolve(), Path(w))
