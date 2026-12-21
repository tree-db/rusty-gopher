#!/usr/bin/env python3
"""Qualify the exact unchanged Go by Example Arrays lesson in readable mode."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil


UPSTREAM_REVISION = "0383d41ee84bd75e07cd5603944af1613477f421"
UPSTREAM_BLOB = "90cfad652e883a3f6f6ac7057ab5dec5da849eaa"
UPSTREAM_SHA = "9b23202e95c943d209c6a60c61f2581c3b77137164f776fcfab2d5fe28f411cc"
LICENSE_BLOB = "7cf06157f80daea4a524ea3ddb0c2f90b566aaab"
EXPECTED_BINDINGS = {("a", "a"), ("b", "b"), ("twoD", "two_d")}
COMMON = runpy.run_path(str(Path(__file__).with_name("verify-local-int-matrix-equal.py")))
require, sha, run, rust_only = (COMMON[n] for n in ("require", "sha", "run", "rust_only"))


def hashes(source):
    return {p.relative_to(source).as_posix(): sha(p.read_bytes()) for p in source.rglob("*") if p.is_file()}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("upstream", type=Path, help="pinned Go by Example checkout root")
    ap.add_argument("out", type=Path)
    ap.add_argument("--compiler-sha256", required=True)
    ap.add_argument("--ci-checkout", action="store_true")
    args = ap.parse_args()
    c, u, out = args.compiler.resolve(strict=True), args.upstream.resolve(strict=True), args.out.absolute()
    out.mkdir()
    for part in ("tools", "home", "tmp", "cargo-home", "original-source"):
        (out / part).mkdir()
    go = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOTOOLCHAIN="local", GOEXPERIMENT="",
                           GOCOMPILEDEBUG="", GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2",
                           TMPDIR=str(out/"tmp"), GOTMPDIR=str(out/"tmp"), LC_ALL="C")
    require(sha(c.read_bytes()) == args.compiler_sha256, "compiler digest differs")
    require(run("go-version", ["go", "version"], out, go, out) == b"go version go1.26.3 linux/amd64\n",
            "wrong Go toolchain")
    metadata = run("compiler-go-metadata", ["go", "version", "-m", c], out, go, out)
    require(metadata.splitlines()[0].endswith(b": go1.26.3") and all(b"build\t"+ x in metadata for x in
            (b"GOOS=linux", b"GOARCH=amd64", b"GOAMD64=v1", b"CGO_ENABLED=0")), "wrong compiler build profile")
    repo = Path(__file__).resolve().parents[2]
    commit, tree = run("compiler-git-provenance", ["git", "show", "-s", "--format=%H%n%T", "HEAD"],
                       repo, go, out).decode().splitlines()
    if args.ci_checkout:
        require(commit == os.environ.get("GITHUB_SHA") and b"build\tvcs." not in metadata, "wrong CI checkout or build")
    revision = run("upstream-revision", ["git", "rev-parse", "HEAD"], u, go, out).decode().strip()
    require(revision == UPSTREAM_REVISION, "wrong original Go by Example checkout")
    source, first, repeat = out/"original-source", out/"first", out/"repeat"
    lesson = u/"examples/arrays/arrays.go"
    notice = u/"README.md"
    require(sha(lesson.read_bytes()) == UPSTREAM_SHA, "original source digest differs")
    for label, path, want in (("lesson", lesson, UPSTREAM_BLOB), ("license", notice, LICENSE_BLOB)):
        got = run("upstream-" + label + "-blob", ["git", "hash-object", path], u, go, out).decode().strip()
        require(got == want, "wrong original "+label+" blob")
    shutil.copyfile(notice, out/"upstream-README.md")
    shutil.copyfile(lesson, out/"arrays.go.source")
    shutil.copyfile(lesson, source/"arrays.go")
    (source/"go.mod").write_bytes(b"module example.invalid/gobyexample/arrays\n\ngo 1.26.3\n")
    source_hashes = hashes(source)
    binary = out/"go-arrays"
    run("go-build", ["go", "build", "-p=1", "-buildvcs=false", "-o", binary, "."], source, go, out)
    expected = run("go", [binary], out, go, out)
    require(not (out/"go.stderr").read_bytes(), "unexpected stderr from original Go")
    for tag, crate in (("first", first), ("repeat", repeat)):
        run("translate-"+tag, [c, "translate", "--source", source, "--package", ".", "--tests", "omit",
             "--postprocess", "check", "--rust-layout", "readable", "--out", crate], source, go, out)
        if tag == "first":
            # Archive the relevant generated tree before checking the map.
            generated = out/"generated"
            generated.mkdir()
            if (first/"src").is_dir():
                shutil.copytree(first/"src", generated/"src")
            for name in ("Cargo.toml", "Cargo.lock", "go2rust-manifest.json", "go2rust-rust-layout.json",
                         "go2rust-test-selection.json", "go2rust-postprocess.json"):
                if (first/name).is_file():
                    shutil.copyfile(first/name, generated/name)
    first_hash = hashes(first)
    require(first_hash == hashes(repeat), "readable output differs between identical translations")
    rows = json.loads((first/"go2rust-manifest.json").read_bytes())["files"]
    require(len(rows) == 1 and rows[0]["go"] == "arrays.go" and rows[0]["sha256"] == UPSTREAM_SHA,
            "wrong translated source map")
    generated_rust = (first/rows[0]["rust"]).resolve()
    require(generated_rust.is_relative_to(first) and generated_rust.is_file(), "wrong generated counterpart")
    layout = json.loads((first/"go2rust-rust-layout.json").read_bytes())
    require(layout["layout"] == "readable"
            and any(x["go"] == "arrays.go" and x["rust"] == rows[0]["rust"] for x in layout["files"])
            and EXPECTED_BINDINGS <= {(x["go_name"], x["rust_name"]) for x in layout["symbols"]},
            "missing readable identity or local symbol names")
    require(not any(first.rglob("*.go")) and hashes(source) == source_hashes, "Go code leaked or input was edited")
    shutil.rmtree(source)
    require(not source.exists(), "translated Go input still present")
    rust = rust_only(out, go)
    rust["RUSTFLAGS"] = "-Awarnings"
    for profile, opt in (("debug", []), ("release", ["--release"])):
        run(profile+"-build", ["cargo", "build", "--offline", "--locked", *opt], first, rust, out)
        emitted = Path(rust["CARGO_TARGET_DIR"])/profile/"go2rust-output"
        observed = run(profile, [emitted], out, rust, out)
        require(observed == expected and (out/(profile+".stderr")).read_bytes() == (out/"go.stderr").read_bytes(),
                "Go and Rust streams differ: "+profile)
    require(sha(c.read_bytes()) == args.compiler_sha256, "compiler changed during replay")
    receipt = dict(upstream="mmcgrana/gobyexample", revision=revision, source_blob=UPSTREAM_BLOB,
                   source_sha256=UPSTREAM_SHA, commit=commit, tree=tree, compiler_sha256=args.compiler_sha256,
                   rust_layout="readable", default_layout_credit=False, deterministic_generated_sha256=first_hash,
                   bindings=sorted(EXPECTED_BINDINGS), go_stdout_sha256=sha(expected), rust_profiles=["debug", "release"])
    (out/"receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2)+"\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
