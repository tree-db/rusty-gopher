#!/usr/bin/env python3
"""Replay the pinned, synthetic local integer-matrix equality fixture."""

import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess


INPUTS = {
    "go.mod": "66349c2d6bfd72249d4527ef3c9268a19e56b836d44122a36b406afdb7725c2e",
    "matrix.go": "e75ead60cb4b7ab205786e8e61a83cae26d9bdd18905a3b1a25240ce023c618f",
    "matrix_test.go": "25ca341d794709092643fecc5a307967f8994183370ab39042eb4a2b7f7e62ff",
}
CASES = {"TestNilAndEmptyMatrices": 5, "TestJaggedMatrixContents": 5, "TestAliasedMatrixWindows": 3}
ROOTS = Counter(CASES.keys())
RUST_CALL = b"crate::go_slice::deep_equal_int_matrices("


def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def run(tag, argv, cwd, env, out):
    stdout, stderr = out / (tag + ".stdout"), out / (tag + ".stderr")
    try:
        p = subprocess.run(list(map(str, argv)), cwd=cwd, env=env, capture_output=True, timeout=60)
    except subprocess.TimeoutExpired as timeout:
        stdout.write_bytes(timeout.stdout or b"")
        stderr.write_bytes(timeout.stderr or b"")
        raise
    stdout.write_bytes(p.stdout)
    stderr.write_bytes(p.stderr)
    require(p.returncode == 0, f"{tag} exited {p.returncode}")
    return p.stdout


def fixture(repo, source):
    original = repo / "fixtures" / "local-int-matrix-equal"
    paths = {p.name: p for p in original.iterdir()}
    require(not original.is_symlink() and paths.keys() == INPUTS.keys(), "unexpected fixture input set")
    source.mkdir()
    for name, digest in INPUTS.items():
        path = paths[name]
        require(not path.is_symlink() and path.is_file() and path.stat().st_size <= 16384, "wrong fixture type: " + name)
        raw = path.read_bytes()
        require(sha(raw) == digest, "immutable fixture changed: " + name)
        (source / name).write_bytes(raw)


def test_layout(crate, out):
    manifest = (crate / "go2rust-manifest.json").read_bytes()
    (out / "go2rust-manifest.json").write_bytes(manifest)
    mapping = json.loads(manifest)["files"]
    require(len(mapping) == 2 and {r["go"] for r in mapping} == {"matrix.go", "matrix_test.go"}, "wrong Go source map")
    for row in mapping:
        dst = (crate / row["rust"]).resolve()
        role = "test" if row["go"] == "matrix_test.go" else "production"
        require(dst.is_relative_to(crate) and dst.is_file() and row["role"] == role
                and row["sha256"] == INPUTS[row["go"]], "unverified mapping: " + row["go"])
        if role == "test":
            body = dst.read_bytes()
    selection = (crate / "go2rust-test-selection.json").read_bytes()
    (out / "go2rust-test-selection.json").write_bytes(selection)
    require(Counter((r["name"], r["kind"]) for r in json.loads(selection)["roots"] if r["selected"])
            == Counter((name, "unit") for name in CASES), "wrong selected Go test roots")
    (out / "matrix_test.rs").write_bytes(body)
    helper = (crate / "src" / "go_slice.rs").read_bytes()
    (out / "go_slice.rs").write_bytes(helper)
    require(helper.count(b"fn deep_equal_int_matrices(") == 1, "expected one native equality helper")
    heads = list(re.finditer(rb"(?m)^#\[test\][ \t]*\r?\nfn g_(Test[A-Za-z0-9_]+)\(", body))
    require(Counter(m[1].decode() for m in heads) == ROOTS, "wrong generated Rust harnesses")
    counts = {
        m[1].decode(): body[m.end():heads[i + 1].start() if i + 1 < len(heads) else len(body)].count(RUST_CALL)
        for i, m in enumerate(heads)
    }
    require(counts == CASES, "incorrect generated per-root equality site counts")
    require(not (crate / "go2rust-append-profile.json").exists() and not any(crate.rglob("*.go")),
            "wrong explicit heap profile or Go source in generated crate")
    return sha(body), counts


def rust_only(out, go):
    sysroot = run("rust-sysroot", ["rustc", "--print", "sysroot"], out, go, out)
    rustbin = Path(sysroot.decode().strip()) / "bin"
    for name in ("cargo", "rustc", "rustdoc"):
        (out / "tools" / name).symlink_to((rustbin / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ld", "ar"):
        (out / "tools" / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
    env = dict(PATH=str(out/"tools"), HOME=str(out/"home"), TMPDIR=str(out/"tmp"), LC_ALL="C",
               CARGO_HOME=str(out/"cargo-home"), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0",
               CARGO_TARGET_DIR=str(out/"target"))
    require(shutil.which("go", path=env["PATH"]) is None, "Go found on generated Rust PATH")
    for name in ("cargo", "rustc"):
        require(run(name + "-version", [name, "--version"], out, env, out).split()[:2] == [name.encode(), b"1.93.1"],
                "unexpected " + name + " version")
    return env


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("--compiler-sha256", required=True)
    p.add_argument("--ci-checkout", action="store_true")
    a = p.parse_args()
    repo = Path(__file__).resolve().parents[2]
    compiler, out = a.compiler.resolve(strict=True), a.output.absolute()
    out.mkdir()
    for name in ("tools", "home", "tmp", "cargo-home"):
        (out / name).mkdir()
    require(sha(compiler.read_bytes()) == a.compiler_sha256, "compiler digest differs before replay")
    go = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOCOMPILEDEBUG="",
                           GOTOOLCHAIN="local", GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2",
                           TMPDIR=str(out/"tmp"), GOTMPDIR=str(out/"tmp"), LC_ALL="C")
    require(run("go-version", ["go", "version"], out, go, out) == b"go version go1.26.3 linux/amd64\n",
            "wrong Go toolchain")
    meta = run("compiler-info", ["go", "version", "-m", compiler], out, go, out)
    require(meta.splitlines()[0].endswith(b": go1.26.3") and all(b"build\t" + x in meta for x in
            (b"GOOS=linux", b"GOARCH=amd64", b"GOAMD64=v1", b"CGO_ENABLED=0")), "wrong compiler profile")
    prov = run("compiler-source", ["git", "show", "-s", "--format=%H%n%T", "HEAD"], repo, go, out).decode().splitlines()
    require(len(prov) == 2 and all(re.fullmatch("[0-9a-f]{40}", h) for h in prov), "wrong source provenance")
    if a.ci_checkout:
        require(prov[0] == os.environ.get("GITHUB_SHA") and b"build\tvcs." not in meta, "wrong CI checkout or build")
    source, crate = out / "fixture-source", out / "generated"
    fixture(repo, source)
    native = run("go-test", ["go", "test", "-p=1", "-mod=readonly", "-json", "-count=1", "."], source, go, out)
    passed = [r["Test"] for line in native.splitlines() if (r := json.loads(line)).get("Action") == "pass" and r.get("Test")]
    require(Counter(passed) == ROOTS, "wrong native Go test verdicts")
    run("translate", [compiler, "translate", "--source", source, "--package", ".", "--tests", "unit-examples",
                      "--postprocess", "none", "--out", crate], source, go, out)
    test_sha, counts = test_layout(crate, out)
    require({p.name: sha(p.read_bytes()) for p in source.iterdir()} == INPUTS, "proof inputs changed during translation")
    shutil.rmtree(source)
    require(not source.exists(), "copied Go source still present for generated Rust")
    env = rust_only(out, go)
    profiles = {}
    for profile, flags in (("debug", []), ("release", ["--release"])):
        stdout = run(profile, ["cargo", "test", "--offline", "--locked", "--lib", *flags,
                               "--", "--test-threads=1"], crate, env, out)
        rs = [m.decode() for m in re.findall(rb"(?m)^test (?:[^\s]+::)?g_(Test[A-Za-z0-9_]+) \.\.\. ok$", stdout)]
        require(Counter(rs) == ROOTS and b"3 passed; 0 failed; 0 ignored" in stdout, "wrong Rust " + profile + " verdicts")
        profiles[profile] = rs
    require(sha(compiler.read_bytes()) == a.compiler_sha256, "compiler changed during replay")
    receipt = dict(scope="synthetic local integer matrix equality fixture only", fixture_sha256=INPUTS,
                   commit=prov[0], tree=prov[1], compiler_sha256=a.compiler_sha256,
                   generated_test_sha256=test_sha, generated_sites_per_root=counts, go_test_roots=passed,
                   rust_test_roots=profiles, go_free_rust=True, append_profile="stock default")
    (out / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
