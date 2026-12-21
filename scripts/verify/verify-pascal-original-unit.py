#!/usr/bin/env python3
"""Replay the exact original Pascal unit and a separate positive Rust witness."""

import argparse
from collections import Counter
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import urllib.request


REPO = "TheAlgorithms/Go"
REV = "5ba447ec5ff3d1213de65b92e726ee74c5d5cc19"
INPUTS = {
    "go.mod": "7e371862c2309929d7917464badc04283e53e8b9c426ca07883207d8c52f9515",
    "math/pascal/pascaltriangle.go": "9bb2e62523b4c01b0ae06f1e0d5e4723aee06af9c61c9a375dad5242f7185f50",
    "math/pascal/pascaltriangle_test.go": "b9f0844e77f082bfc6076192935dd418e7216b4ac6564e8c72e4e29f1fd3d538",
}
UNIT = "TestGenerateTriangle"
CASES = (
    ("Pascal's three-line triangle", 3),
    ("Pascal's 0-line triangle", 0),
    ("Pascal's one-line triangle", 1),
    ("Pascal's 7-line triangle", 7),
)

# Reuse the admitted A1's per-command raw evidence writer and offline Rust
# environment. Loading definitions does not invoke the A1 fixture replay.
COMMON = runpy.run_path(str(Path(__file__).with_name("verify-local-int-matrix-equal.py")))
require, sha, run, rust_only = (COMMON[n] for n in ("require", "sha", "run", "rust_only"))


def pinned_file(rel, digest, inputs):
    if inputs:
        raw = (inputs / rel).read_bytes()
    else:
        url = f"https://raw.githubusercontent.com/{REPO}/{REV}/{rel}"
        with urllib.request.urlopen(url, timeout=15) as f:
            require(f.geturl() == url, "pinned source request redirected: " + rel)
            raw = f.read(16385)
    require(len(raw) <= 16384 and sha(raw) == digest, "pinned source differs: " + rel)
    return raw


def pinned_inputs(src, inputs, out):
    for rel, digest in INPUTS.items():
        dest = src / rel
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(pinned_file(rel, digest, inputs))
    license_sha = "77d6707839a16c78953ce11b9ce9be3ca8ffe4bb43fbef2cc47cbe713fee3bfe"
    (out / "pascal-upstream-LICENSE").write_bytes(pinned_file("LICENSE", license_sha, inputs))
    lock = dict(repo=REPO, revision=REV, sha256=INPUTS, license_sha256=license_sha)
    (out / "source-lock.json").write_text(json.dumps(lock, sort_keys=True, indent=2) + "\n")


def original_artifacts(crate, out):
    manifest = (crate / "go2rust-manifest.json").read_bytes()
    (out / "go2rust-manifest.json").write_bytes(manifest)
    entries = json.loads(manifest)["files"]
    require(len(entries) == 2 and {r["go"] for r in entries} == set(INPUTS) - {"go.mod"},
            "wrong original translated files")
    for row in entries:
        path = (crate / row["rust"]).resolve()
        role = "test" if row["go"].endswith("_test.go") else "production"
        require(path.is_relative_to(crate) and path.is_file() and row["role"] == role and
                row["sha256"] == INPUTS[row["go"]], "wrong original counterpart")
        if role == "test":
            body = path.read_bytes()
            (out / "pascaltriangle_test.rs").write_bytes(body)
    selection = (crate / "go2rust-test-selection.json").read_bytes()
    (out / "go2rust-test-selection.json").write_bytes(selection)
    require([(r["name"], r["kind"]) for r in json.loads(selection)["roots"] if r["selected"]] == [(UNIT, "unit")],
            "wrong original selected unit set")
    require(body.count(b"#[test]") == 1 and body.count(b"crate::go_subtest::run(") == 1
            and body.count(b"crate::go_slice::deep_equal_int_matrices(") == 1
            and body.count(b"crate::go_slice::append_print_ragged_ints(") == 2, "missing original assertion or diagnostic")
    require(not (crate / "go2rust-append-profile.json").exists() and not any(crate.rglob("*.go")),
            "fixture has explicit append profile or leaked Go inputs")
    return sha(body)


def witness_copy(crate, witness, out):
    shutil.copytree(crate, witness)
    edits = (
        ("go_subtest.rs", b"    let failed = Cell::new(false);\n",
         b'    eprintln!("RG_PASCAL_ENTER\\t{}", name);\n', False),
        ("go_subtest.rs", b"    !failed.get()\n",
         b'    if !failed.get() { eprintln!("RG_PASCAL_DONE\\t{}", name); }\n', True),
        ("go_slice.rs", b"pub(crate) fn deep_equal_int_matrices(a: &Slice<Slice<i64>>, b: &Slice<Slice<i64>>) -> bool {\n",
         b'    eprintln!("RG_PASCAL_COMPARE\\t{}\\t{}", a.len(), b.len());\n', False),
    )
    changes = {}
    for name, marker, add, before in edits:
        p = witness / "src" / name
        raw = p.read_bytes()
        require(raw.count(marker) == 1, "wrong positive witness anchor: " + name)
        i = raw.index(marker) + (0 if before else len(marker))
        changed = raw[:i] + add + raw[i:]
        require(changed[:i] + changed[i + len(add):] == raw, "witness must be insertion-only")
        p.write_bytes(changed)
        changes[name] = sha(changed)
    for name in changes:
        (out / ("witness-" + name)).write_bytes((witness / "src" / name).read_bytes())
        (out / ("original-" + name)).write_bytes((crate / "src" / name).read_bytes())
    return changes


def passed_unit(raw):
    names = re.findall(rb"(?m)^test (?:[^\s]+::)?g_(Test[A-Za-z0-9_]+) \.\.\. ok$", raw)
    return names == [UNIT.encode()] and b"1 passed; 0 failed; 0 ignored" in raw


def expected_witness():
    rows = []
    for name, n in CASES:
        rows.extend([f"RG_PASCAL_ENTER\t{name}", f"RG_PASCAL_COMPARE\t{n}\t{n}", f"RG_PASCAL_DONE\t{name}"])
    return rows


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("output", type=Path)
    ap.add_argument("--compiler-sha256", required=True)
    ap.add_argument("--inputs", type=Path, help="optional source tree with the exact three original files and the upstream MIT license")
    ap.add_argument("--ci-checkout", action="store_true")
    a = ap.parse_args()
    c, out = a.compiler.resolve(strict=True), a.output.resolve()
    repo = Path(__file__).resolve().parents[2]
    out.mkdir()
    for d in ("tools", "home", "tmp", "cargo-home"):
        (out / d).mkdir()
    require(sha(c.read_bytes()) == a.compiler_sha256, "compiler digest differs before replay")
    go = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOTOOLCHAIN="local", GOEXPERIMENT="",
                           GOCOMPILEDEBUG="", GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2",
                           TMPDIR=str(out/"tmp"), GOTMPDIR=str(out/"tmp"), LC_ALL="C")
    require(run("go-version", ["go", "version"], out, go, out) == b"go version go1.26.3 linux/amd64\n",
            "wrong Go toolchain")
    meta = run("compiler-info", ["go", "version", "-m", c], out, go, out)
    require(meta.splitlines()[0].endswith(b": go1.26.3") and all(b"build\t" + x in meta for x in
            (b"GOOS=linux", b"GOARCH=amd64", b"GOAMD64=v1", b"CGO_ENABLED=0")), "wrong compiler profile")
    prov = run("compiler-source", ["git", "show", "-s", "--format=%H%n%T", "HEAD"], repo, go, out).decode().splitlines()
    require(len(prov) == 2 and all(re.fullmatch("[0-9a-f]{40}", h) for h in prov), "wrong source provenance")
    if a.ci_checkout:
        require(prov[0] == os.environ.get("GITHUB_SHA") and b"build\tvcs." not in meta, "wrong CI checkout or build")
    src, crate = out / "source", out / "original-rust"
    pinned_inputs(src, a.inputs.resolve(strict=True) if a.inputs else None, out)
    target = "./math/pascal"
    got = run("go-unit", ["go", "test", "-p=1", "-mod=readonly", "-json", "-count=1", "-run",
                         "^" + UNIT + "$", target], src, go, out)
    passes = [r["Test"] for line in got.splitlines() if (r := json.loads(line)).get("Action") == "pass" and r.get("Test")]
    want = [UNIT] + [UNIT + "/" + name.replace(" ", "_") for name, _ in CASES]
    require(Counter(passes) == Counter(want), "wrong original Go parent or child verdicts")
    run("translate", [c, "translate", "--source", src, "--package", target, "--tests", "unit-examples",
                      "--postprocess", "none", "--out", crate], src, go, out)
    generated_sha = original_artifacts(crate, out)
    require({p.relative_to(src).as_posix(): sha(p.read_bytes()) for p in src.rglob("*") if p.is_file()} == INPUTS,
            "original source changed")
    shutil.rmtree(src)
    require(not src.exists(), "copied Go source still available for Rust")
    rust = rust_only(out, go)
    witness = out / "witness-rust"
    witness_sha = witness_copy(crate, witness, out)
    witnesses = {}
    for mode, opt in (("debug", []), ("release", ["--release"])):
        for label, path in (("original", crate), ("positive-witness", witness)):
            tag = label + "-" + mode
            env = rust | {"CARGO_TARGET_DIR": str(out / (label + "-target"))}
            opts = ["cargo", "test", "--offline", "--locked", "--lib", *opt, "--", "--test-threads=1"]
            if label == "positive-witness":
                opts.append("--nocapture")
            stdout = run(tag, opts, path, env, out)
            require(passed_unit(stdout), "wrong generated root verdict: " + tag)
            stderr = (out / (tag + ".stderr")).read_bytes()
            lines = [line.decode() for line in stderr.splitlines() if line.startswith(b"RG_PASCAL_")]
            require(lines == (expected_witness() if label == "positive-witness" else []), "wrong case events: " + tag)
            if label == "positive-witness":
                witnesses[mode] = lines
    require(sha(c.read_bytes()) == a.compiler_sha256, "compiler changed during replay")
    receipt = dict(repo=REPO, revision=REV, sha256=INPUTS, commit=prov[0], tree=prov[1],
                   compiler_sha256=a.compiler_sha256, original_test=UNIT, go_passes=passes,
                   generated_original_test_sha256=generated_sha, go_free_rust_original={"debug": True, "release": True},
                   positive_witness_runtime_files_sha256=witness_sha, witness_events=witnesses,
                   diagnostic="original failure arm lowered, not invoked", benchmark_executed=False)
    (out / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
