#!/usr/bin/env python3
"""Replay pinned Go issue64565 and a separate positive string min/max witness."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile


SOURCE_SHA = "a6d8ddf7e84b1559ddd1c46e8b508196e542b49a5b2401935539a04057134178"
OUTPUT_SHA = "d504f2ffbf6746dbd45d7f6c846aba95a78f1fe57ae344fcbd94006ea04e095f"
LICENSE_BLOB = "2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4"
WITNESS = b"""package main
func choose(s string) string { return max("q", s) }
func main() {
    a, b, c := "za", "z", "\\x80"
    high := choose(c)
    println((min)(a, b, c) == "z", max(a, b, c) == "\\x80", min(c) == c, high == c)
}
"""
COMMON = runpy.run_path(str(Path(__file__).with_name("verify-gbe-original-builtins.py")))
archive, digest, read_project, run = (
    COMMON[name] for name in ("archive_readable_project", "digest", "readable_project_files", "run")
)


def single_replay(compiler, go, cargo, work, report, basename, raw, expected, env, clean):
    report.mkdir()
    (report / (basename + ".source")).write_bytes(raw)
    source = work / "source"
    source.mkdir(parents=True)
    target, native = work / "rust", work / "reference"
    (source / basename).write_bytes(raw)
    (source / "go.mod").write_bytes(b"module upstream.invalid/stringextrema\n\ngo 1.26.3\n")
    run([go, "build", "-p", "1", "-buildvcs=false", "-trimpath", "-o", native, "."],
        env, source, report / "go-build")
    run([compiler, "translate", "--package", ".", "--source", source,
         "--postprocess", "check", "--out", target], env, evidence=report / "translate")
    project = read_project(target)
    archive(report / "generated", project)
    [row] = json.loads(project[("go2rust-manifest.json",)])["files"]
    assert (row["go"], row["role"], row["sha256"]) == (basename, "production", digest(raw)), row
    leaf = project[Path(row["rust"]).parts]
    assert b"_g_extreme" in leaf and b".bytes()" in leaf, leaf
    assert not any(target.rglob("*.go"))
    assert (source / basename).read_bytes() == raw
    shutil.rmtree(source)

    def sample(executable, mode):
        p = run([executable], clean, work, report / mode)
        assert p.returncode == 0 and p.stdout == b"" and p.stderr == expected, p
        return {"status": p.returncode, "stdout_sha256": digest(p.stdout), "stderr_sha256": digest(p.stderr)}

    profiles = {"go": sample(native, "go")}
    build = work / "build-target"
    for mode in ("debug", "release"):
        args = ["--release"] if mode == "release" else []
        run([cargo, "build", "--offline", "--locked", "--target-dir", build, *args],
            clean, target, report / (mode + "-build"))
        profiles["rust_" + mode] = sample(build / mode / "go2rust-output", "rust-" + mode)
    return {"source_sha256": digest(raw), "expected_stderr_sha256": digest(expected), "profiles": profiles,
            "generated_path": row["rust"],
            "generated_sha256": {"/".join(path): digest(data) for path, data in project.items()}}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("evidence", type=Path)
    a = ap.parse_args()
    compiler = a.compiler.resolve(strict=True)
    report = a.evidence.absolute()
    report.mkdir()
    commit, tree = run(["git", "show", "-s", "--format=%H%n%T", "HEAD"],
                       evidence=report / "git-identity").stdout.decode().splitlines()
    proof = {"commit": commit, "tree": tree, "compiler_sha256": digest(compiler.read_bytes()),
             "official_source": "go1.26.3:test/fixedbugs/issue64565.go", "official_source_sha256": SOURCE_SHA,
             "official_output_sha256": OUTPUT_SHA, "fixed_cohort_credit": False}
    (report / "provenance.json").write_text(json.dumps(proof, indent=2) + "\n")
    env = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOCOMPILEDEBUG="",
                            GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                            GOTOOLCHAIN="local", GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off", GOMAXPROCS="2")
    go = Path(shutil.which("go")).resolve(strict=True)
    p = run([go, "version"], env, evidence=report / "go-version")
    assert p.stdout.strip() == b"go version go1.26.3 linux/amd64"
    goroot = Path(os.fsdecode(run([go, "env", "GOROOT"], env, evidence=report / "go-root").stdout.strip()))
    original = goroot / "test" / "fixedbugs" / "issue64565.go"
    raw, expected = original.read_bytes(), original.with_suffix(".out").read_bytes()
    assert raw.startswith(b"// run\n\n") and digest(raw) == SOURCE_SHA and digest(expected) == OUTPUT_SHA
    notice = goroot / "LICENSE"
    assert run(["git", "hash-object", notice], evidence=report / "license-blob").stdout.strip() == LICENSE_BLOB.encode()
    (report / "GO-LICENSE").write_bytes(notice.read_bytes())
    (report / "issue64565.out").write_bytes(expected)
    rust = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], evidence=report / "rust-root").stdout.strip())) / "bin"
    tools = {n: Path(shutil.which(n)).resolve(strict=True) for n in ("cc", "ld", "as")}
    for name in ("cargo", "rustc"):
        tools[name] = (rust / name).resolve(strict=True)
        p = run([tools[name], "--version"], evidence=report / (name + "-version"))
        assert p.stdout.split()[1] == b"1.93.1", p.stdout
    with tempfile.TemporaryDirectory(prefix="rg-string-extrema-") as path:
        work = Path(path)
        for name in ("home", "cargo", "tools", "tmp"):
            (work / name).mkdir()
        for name, binary in tools.items():
            (work / "tools" / name).symlink_to(binary)
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None
        rows = {}
        for name, basename, source, oracle in (
            ("original", original.name, raw, expected),
            ("authored_positive", "witness.go", WITNESS, b"true true true true\n"),
        ):
            rows[name] = single_replay(compiler, go, tools["cargo"], work / name, report / name,
                                       basename, source, oracle, env, clean)
    assert original.read_bytes() == raw and original.with_suffix(".out").read_bytes() == expected
    proof["results"] = rows
    (report / "receipt.json").write_text(json.dumps(proof, indent=2) + "\n")
    print("PASS: unchanged issue64565 and separate positive string extrema witness in Go and Go-free Rust debug/release")


if __name__ == "__main__":
    main()
