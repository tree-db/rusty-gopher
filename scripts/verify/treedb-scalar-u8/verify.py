#!/usr/bin/env python3
"""Replay one exact three-file TreeDB purego scalar_u8 slice and its Go unit cutoff."""
import argparse
import hashlib
import json
import os
import re
import runpy
import shutil
import subprocess
from pathlib import Path

HERE = Path(__file__).resolve().parent
PKG = "internal/vectorops"
PKGPATH = "treedb.dev/" + PKG
PIN = "22da88099fea4148bbf2580222b52508132bce8b"
FILES = {
    "go.mod": "b9dc9bdbbae8a23f4120e0cd8cb89d3fbbd1f9c1",
    "LICENSE": "07cffb13c363a57d469614df63f9550342380416",
    f"{PKG}/scalar_u8.go": "fd80b1f6b507435bb8ba41b57df95763232de555",
    f"{PKG}/scalar_u8_dot_batch.go": "12d7f002a0f0918611d4031d4c4480626d858833",
    f"{PKG}/scalar_u8_dot_batch_fallback.go": "e9029cdf240768cadfabcced3fc23d4b2a34d227",
    f"{PKG}/scalar_u8_test.go": "ce4bd85a49627ee13aacf450c46b255d1ccbc3a9",
}
ROOTS = {"TestScalarU8CenteredQueryParity2258", "TestScalarU8CenteredQueryFromCentered2258",
         "TestScalarU8CenteredQueryFromCenteredWithHalf", "TestScalarU8CenteredQueryRejectsInvalidShapes2258",
         "TestScalarU8CenteredQueryZeroAllocs2258"}


def require(value, message):
    if not value:
        raise SystemExit(message)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--binary", required=True, type=Path)
    ap.add_argument("--treedb", required=True, type=Path, help=f"TreeDB source matching {PIN}")
    ap.add_argument("--out", required=True, type=Path, help="new, nonexistent evidence directory")
    a = ap.parse_args()
    binary, work = a.binary.resolve(strict=True), a.out.resolve()
    work.mkdir(mode=0o700, exist_ok=False)
    env = {**os.environ, "GOWORK": "off", "GOTOOLCHAIN": "local", "GOPROXY": "off", "GOENV": "off",
           "CGO_ENABLED": "0", "GOFLAGS": "-tags=purego", "GOAMD64": "v1", "GOEXPERIMENT": "",
           "GOMAXPROCS": "2", "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0"}
    for key in ("GOOS", "GOARCH", "GODEBUG", "GOCOMPILEDEBUG", "RUSTFLAGS", "RUSTC_WRAPPER", "CARGO_TARGET_DIR"):
        env.pop(key, None)

    def run(tag, cmd, cwd=work, *, code=0, environ=env, data=None):
        p = subprocess.run(list(map(str, cmd)), cwd=cwd, env=environ, input=data, capture_output=True, timeout=300)
        for ext, value in (("out", p.stdout), ("err", p.stderr)):
            (work / f"{tag}.{ext}").write_bytes(value)
        require(p.returncode == code, f"{tag}: exit {p.returncode} expected {code}; see {work}")
        return p

    gov = run("go-version", ["go", "version"]).stdout.decode().strip()
    rust = run("rust-version", ["rustc", "--version"]).stdout.decode().strip()
    require(gov == "go version go1.26.3 linux/amd64" and rust.split()[1] == "1.93.1", "wrong toolchain")
    runpy.run_path(str(HERE / "guards.py"))["verify"](binary, work, run, env)
    src = work / "source"
    for rel, blob in FILES.items():
        data = (a.treedb / rel).read_bytes()
        require(hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest() == blob, f"{rel}: wrong Git blob")
        (src / rel).parent.mkdir(parents=True, exist_ok=True)
        (src / rel).write_bytes(data)
    gcflags = "-gcflags=all=-d=variablemakethreshold=0"
    results = run("upstream-tests", ["go", "test", "-p", "1", gcflags, "-count=1", "-v", "./"+PKG], src)
    actual = re.findall(r"^--- PASS: (\w+) ", results.stdout.decode(), re.M)
    require(set(actual) == ROOTS and len(actual) == len(ROOTS), "wrong original Go roots")
    crate, refused = work / "generated", work / "unit-crate"
    args = [binary, "translate", "--source", src, "--package", "./"+PKG, "--rust-layout", "legacy",
            "--append-profile", "go1.26.3-linux-amd64-v1-heap-purego", "--postprocess", "none"]
    cutoff = run("units-refusal", [*args, "--tests", "unit-examples", "--out", refused], code=2)
    diagnosis = json.loads(cutoff.stderr)
    require(not refused.exists() and not refused.is_symlink() and diagnosis == {
        "code": "unsupported", "path": f"{PKG}/scalar_u8_test.go", "line": 6, "column": 2,
        "detail": "non-scalar or named type: treedb.dev/internal/vectorops.ScalarU8CenteredQuery"},
        "different test cutoff: do not silently count or skip newly changing unit coverage")
    run("production", [*args, "--tests", "omit", "--out", crate])
    manifest = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
    prods = {s for s in FILES if s.endswith(".go") and not s.endswith("_test.go")}
    require(len(manifest) == 3 and {r["go"] for r in manifest} == prods and
            all(r["package"] == PKGPATH and r["role"] == "production" and r["sha256"] ==
                sha((src / r["go"]).read_bytes()) for r in manifest), "wrong production counterpart(s)")
    require(not list(crate.rglob("*.go")), "unexpected Go files in Rust output")

    tape, expected = runpy.run_path(str(HERE / "corpus.py"))["corpus"]()
    require(tape.count(b"\n") == 742 and sha(tape) ==
            "5ea5dfe97a08a8c228cb336dd975b017636e7547cdc1d132591072023642041f", "corpus changed")
    (work / "inputs.txt").write_bytes(tape)
    (work / "reference.txt").write_bytes(expected)
    observer = work / "go-observer"
    shutil.copytree(src, observer)
    (observer / "cmd/probe").mkdir(parents=True)
    shutil.copyfile(HERE / "probe.go.in", observer / "cmd/probe/main.go")
    run("go-probe-build", ["go", "build", "-p", "1", gcflags, "-o", work / "stock-go", "./cmd/probe"], observer)
    require(run("stock", [work / "stock-go"], data=tape).stdout == expected, "stock Go differs")
    (crate / "examples").mkdir()
    shutil.copyfile(HERE / "probe.rs.in", crate / "examples/probe.rs")
    empty = work / "empty-path"
    empty.mkdir()

    # Build as well as execute without Go. Do not pass the stock-Go caller's
    # PATH, environment wrappers, Cargo configuration or shared target cache.
    tool_dir = work / "rust-tools"
    tool_dir.mkdir()
    home = work / "native-home"
    home.mkdir()
    sysroot = Path(run("rust-sysroot", ["rustc", "--print", "sysroot"]).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (tool_dir / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "ld", "as", "ar"):
        host_tool = shutil.which(name, path=env["PATH"])
        require(host_tool, f"missing linker tool {name}")
        (tool_dir / name).symlink_to(Path(host_tool).resolve(strict=True))
    build_env = {"PATH": str(tool_dir), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0"}
    require(shutil.which("go", path=build_env["PATH"]) is None, "Go on native build PATH")
    require(run("isolated-rust-version", ["rustc", "--version"], environ=build_env).stdout.decode().strip()
            == rust, "isolated compiler differs from pinned Rust")
    run("isolated-cargo-version", ["cargo", "--version"], environ=build_env)

    def probe(tag, directory, release):
        run(tag+"-build", ["cargo", "build", "--example", "probe", "--locked", "--offline",
                           *(["--release"] if release else [])], directory, environ=build_env)
        path = directory / "target" / ("release" if release else "debug") / "examples/probe"
        return run(tag, [path], data=tape, environ={"PATH": str(empty)}).stdout

    mutant = work / "mutant"
    shutil.copytree(crate, mutant)  # independent outputs before either crate is built
    for release in (False, True):
        tag = "release" if release else "debug"
        require(probe(tag, crate, release) == expected, f"{tag}: native Rust differs")
    # Keep production mutation specific: the wrong center still preserves row
    # and borrow shapes, but expected integer scores and sums must change.
    body = mutant / f"src/ported/{PKG}/scalar_u8.rs"
    text = body.read_text()
    old = "wrapping_sub((255i64)) as i16)"
    require(text.count(old) == 1, "centering mutation site changed")
    body.write_text(text.replace(old, old.replace("255i64", "254i64")))
    different = probe("mutated-center", mutant, True)
    changed = sum(x != y for x, y in zip(different.splitlines(), expected.splitlines()))
    require(len(different.splitlines()) == 742 and changed == 742, "center mutation escaped")
    report = {"upstream": PIN, "go": gov, "rust": rust, "stock_tests_passed": sorted(ROOTS),
              "original_rust_unit_status": diagnosis, "profile": "purego heap", "native_profiles": ["debug", "release"],
              "build_tools": sorted(p.name for p in tool_dir.iterdir()), "runtime_path_empty": True,
              "corpus": 742, "result_sha256": sha(expected), "mutant_mismatches": changed}
    (work / "result.json").write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps(report))


if __name__ == "__main__":
    main()
