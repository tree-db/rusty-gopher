#!/usr/bin/env python3
"""Replay unchanged MIT matrix-test modules and isolated case witnesses."""

import argparse
import base64
from collections import Counter
from dataclasses import dataclass
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import urllib.request


COMMON = runpy.run_path(str(Path(__file__).with_name("verify-local-int-matrix-equal.py")))
require, sha, run, rust_only = (COMMON[n] for n in ("require", "sha", "run", "rust_only"))


@dataclass(frozen=True)
class Suite:
    name: str
    repo: str
    revision: str
    prefix: str
    target: str
    unit: str
    producers: tuple[str, ...]
    cases: tuple[tuple[str, int], ...]
    sources: dict[str, str]
    license_sha: str


SUITES = (
    Suite(
        "ric-v", "ric-v/scaler-academy-interviewbit", "9bde67b57c72944462db98a90751c88a46b36589",
        "000-assignments/01-intermediate-dsa/011-2d-matrices/transpose-matrix/", ".", "TestTransposeMatrix",
        ("TransposeMatrix",), (("test1", 3), ("test2", 2)),
        {
            "go.mod": "8fcce40846b6b092bfea6ff54145f3c77ccdf6918718e3244e3038e327635370",
            "transpose_matrix.go": "ffc38bbc0350ab02a02d7409f3714ef10edadb5573df01c497fbec80be8dd62e",
            "transpose_matrix_test.go": "060d63e15f9ed3ea3efacacd4080e41aae4f780ff5a2b44c17af7dd9763c9253",
        },
        "59c3fc09b87fff15a1d0886108dc4104be468d9a6167cdd76f1b56f243c689a2",
    ),
    Suite(
        "xingxingso", "xingxingso/leetcode", "a70e5fa41bdb74e72dfefe2fec90a2fe9b22ff9f",
        "", "./transpose-matrix", "Test_transpose",
        ("transpose", "transposeO1"), (("equal1", 1), ("equal2", 3), ("equal3", 3)),
        {
            "go.mod": "b8a36de8e982d8e070e4ff5bc719a139214d53f81c38fb0c5349d06cbfdea7e9",
            "transpose-matrix/main.go": "f6a94a413478e06286c4b08ba853df17fb31dc54bf092023577ecfcaad508181",
            "transpose-matrix/main_test.go": "f3b0b7d27713aa230aac8ca0e8432702e7b138675966d4d62114c847efa3aa50",
        },
        "c3d21d84d915950116c3089cb84e25b17e8fec0b9c54425ee82693aa738dde25",
    ),
)


def pinned(suite, path, digest, inputs):
    if inputs is None:
        url = f"https://raw.githubusercontent.com/{suite.repo}/{suite.revision}/{path}"
        with urllib.request.urlopen(url, timeout=15) as response:
            require(response.geturl() == url, "pinned original redirected: " + path)
            raw = response.read(16385)
    else:
        raw = (inputs / path).read_bytes()
    require(len(raw) <= 16384 and sha(raw) == digest, "pinned original differs: " + path)
    return raw


def write_json(path, data):
    path.write_text(json.dumps(data, sort_keys=True, indent=2) + "\n")


def prepare(suite, source, out, inputs):
    write_json(out / "source-lock.json", dict(
        repo=suite.repo, revision=suite.revision, target=suite.target,
        sources={suite.prefix + rel: digest for rel, digest in suite.sources.items()},
        license=suite.license_sha,
    ))
    for rel, digest in suite.sources.items():
        dest = source / rel
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(pinned(suite, suite.prefix + rel, digest, inputs))
    (out / "upstream-LICENSE").write_bytes(pinned(suite, "LICENSE", suite.license_sha, inputs))


def snapshot_generated(crate, out):
    # These records are useful even if a subsequent mapping or root
    # assertion rejects the generated crate. Keep the existing JSON
    # artifact scope and preserve exact bytes without relying on the map.
    candidates = [crate / name for name in (
        "Cargo.toml", "Cargo.lock", "go2rust-manifest.json", "go2rust-test-selection.json",
        "go2rust-stdlib-adapters.json", "go2rust-append-profile.json",
    )]
    src = crate / "src"
    if src.is_dir() and not src.is_symlink():
        candidates.extend(src.rglob("*.rs"))
    files = {}
    for path in sorted(candidates):
        if path.is_symlink() or not path.resolve().is_relative_to(crate) or not path.is_file():
            continue
        raw = path.read_bytes()
        files[path.relative_to(crate).as_posix()] = dict(
            sha256=sha(raw), base64=base64.b64encode(raw).decode("ascii"))
    write_json(out / "post-translate-generated.json", dict(files=files))


def collect_generated(suite, crate, out):
    manifest = (crate / "go2rust-manifest.json").read_bytes()
    (out / "go2rust-manifest.json").write_bytes(manifest)
    entries = json.loads(manifest)["files"]
    require(len(entries) == 2 and {v["go"] for v in entries} == suite.sources.keys() - {"go.mod"},
            "wrong original mapped files")
    test = None
    for row in entries:
        path = (crate / row["rust"]).resolve()
        role = "test" if row["go"].endswith("_test.go") else "production"
        require(path.is_relative_to(crate) and path.is_file() and row["role"] == role
                and row["sha256"] == suite.sources[row["go"]], "wrong original counterpart")
        original = path.read_bytes()
        (out / ("translated-" + role + ".rs")).write_bytes(original)
        if role == "test":
            test = original
    selection = (crate / "go2rust-test-selection.json").read_bytes()
    (out / "go2rust-test-selection.json").write_bytes(selection)
    roots = json.loads(selection)["roots"]
    require([(r["name"], r["kind"]) for r in roots if r["selected"]] == [(suite.unit, "unit")],
            "wrong selected original root; benchmark or other code entered")
    count = len(suite.producers)
    require(test is not None and test.count(b"#[test]") == 1 and test.count(b"crate::go_subtest::run(") == 1
            and test.count(b"crate::go_slice::deep_equal_int_matrices(") == count
            and test.count(b"crate::go_slice::append_print_ragged_ints(") == count * 2,
            "wrong original generated comparison or diagnostic sites")
    require(all(len(re.findall(rb"\bg_" + name.encode() + rb"\(", test)) == 1 for name in suite.producers),
            "missing an original producer call")
    require(not (crate / "go2rust-append-profile.json").exists() and not any(crate.rglob("*.go")),
            "explicit append profile or leaked Go code")
    return sha(test)


def witness_copy(crate, witness, out):
    shutil.copytree(crate, witness)
    edits = (
        ("go_subtest.rs", b"    let failed = Cell::new(false);\n",
         b'    eprintln!("RG_TRANSPOSE_ENTER\t{}", name);\n', False),
        ("go_subtest.rs", b"    !failed.get()\n",
         b'    if !failed.get() { eprintln!("RG_TRANSPOSE_DONE\t{}", name); }\n', True),
        ("go_slice.rs", b"pub(crate) fn deep_equal_int_matrices(a: &Slice<Slice<i64>>, b: &Slice<Slice<i64>>) -> bool {\n",
         b'    eprintln!("RG_TRANSPOSE_COMPARE\t{}\t{}", a.len(), b.len());\n', False),
    )
    touched = {}
    for name, marker, extra, before in edits:
        p = witness / "src" / name
        raw = p.read_bytes()
        require(raw.count(marker) == 1, "wrong positive witness anchor: " + name)
        at = raw.index(marker) + (0 if before else len(marker))
        changed = raw[:at] + extra + raw[at:]
        require(changed[:at] + changed[at + len(extra):] == raw, "witness must be insertion-only")
        p.write_bytes(changed)
        touched[name] = sha(changed)
    for name in touched:
        (out / ("witness-" + name)).write_bytes((witness / "src" / name).read_bytes())
        (out / ("original-" + name)).write_bytes((crate / "src" / name).read_bytes())
    return touched


def verify_suite(suite, compiler, out, go, rust, inputs):
    out.mkdir()
    source, crate, witness = (out / d for d in ("source", "original-rust", "witness-rust"))
    prepare(suite, source, out, inputs)
    raw = run("go-unit", ["go", "test", "-p=1", "-mod=readonly", "-json", "-count=1", "-run",
                          "^" + suite.unit + "$", suite.target], source, go, out)
    passes = [r["Test"] for line in raw.splitlines() if (r := json.loads(line)).get("Action") == "pass" and r.get("Test")]
    expected = [suite.unit] + [suite.unit + "/" + case for case, _ in suite.cases]
    require(Counter(passes) == Counter(expected), "wrong original Go parent or child verdicts")
    run("translate", [compiler, "translate", "--source", source, "--package", suite.target, "--tests",
                      "unit-examples", "--postprocess", "none", "--out", crate], source, go, out)
    snapshot_generated(crate, out)
    source_sha = collect_generated(suite, crate, out)
    require({p.relative_to(source).as_posix(): sha(p.read_bytes()) for p in source.rglob("*") if p.is_file()}
            == suite.sources, "copied Go original changed")
    shutil.rmtree(source)
    require(not source.exists(), "Go source still accessible during Rust replay")
    witness_sha = witness_copy(crate, witness, out)
    expected_trace = []
    for case, size in suite.cases:
        expected_trace += [f"RG_TRANSPOSE_ENTER\t{case}"]
        expected_trace += [f"RG_TRANSPOSE_COMPARE\t{size}\t{size}"] * len(suite.producers)
        expected_trace += [f"RG_TRANSPOSE_DONE\t{case}"]
    traces = {}
    for profile, opt in (("debug", []), ("release", ["--release"])):
        for label, location in (("original", crate), ("positive-witness", witness)):
            tag = label + "-" + profile
            env = rust | {"CARGO_TARGET_DIR": str(out / (label + "-target"))}
            argv = ["cargo", "test", "--offline", "--locked", "--lib", *opt, "--", "--test-threads=1"]
            if label == "positive-witness":
                argv.append("--nocapture")
            raw = run(tag, argv, location, env, out)
            roots = re.findall(rb"(?m)^test (?:[^\s]+::)?g_(Test[A-Za-z0-9_]+) \.\.\. ok$", raw)
            require(roots == [suite.unit.encode()] and b"1 passed; 0 failed; 0 ignored" in raw,
                    "wrong generated test result: " + tag)
            trace = [line.decode() for line in (out / (tag + ".stderr")).read_bytes().splitlines()
                     if line.startswith(b"RG_TRANSPOSE_")]
            require(trace == (expected_trace if label == "positive-witness" else []),
                    "wrong case or comparison execution: " + tag)
            if label == "positive-witness":
                traces[profile] = trace
    receipt = dict(repo=suite.repo, revision=suite.revision, unit=suite.unit, go_passes=passes,
                   mapped_original_test_sha256=source_sha, rust_original={"debug": True, "release": True},
                   witness_runtime_sha256=witness_sha, witness_traces=traces,
                   diagnostic="original unexpected-result branch lowered, not invoked", benchmark_executed=False)
    write_json(out / "receipt.json", receipt)
    return receipt


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("--compiler-sha256", required=True)
    p.add_argument("--inputs", type=Path, help="optional directory with one pinned upstream tree per suite slug")
    p.add_argument("--ci-checkout", action="store_true")
    a = p.parse_args()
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
    rust = rust_only(out, go)
    results = []
    for suite in SUITES:
        inputs = (a.inputs.resolve(strict=True) / suite.name) if a.inputs else None
        results.append(verify_suite(suite, c, out / suite.name, go, rust, inputs))
    require(sha(c.read_bytes()) == a.compiler_sha256, "compiler changed during replay")
    summary = dict(commit=prov[0], tree=prov[1], compiler_sha256=a.compiler_sha256, originals=results)
    write_json(out / "receipt.json", summary)
    print(json.dumps(summary, sort_keys=True))


if __name__ == "__main__":
    main()
