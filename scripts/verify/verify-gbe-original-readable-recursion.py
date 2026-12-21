#!/usr/bin/env python3
"""Replay unchanged Go by Example Recursion in opt-in readable Rust."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
UPSTREAM_PATH = "examples/recursion/recursion.go"
UPSTREAM_BLOB = "17d9c1dce8b63f29b547ddf67b9efc615690a5ae"
UPSTREAM_SHA256 = "3e64a878e9dd7226620ed33e36c74318b0d75bf9d0119ce02094c95b78353ec2"
NOTICE_BLOB = "7cf06157f80daea4a524ea3ddb0c2f90b566aaab"
HOLDOUT = b"""package main
import "fmt"
func main() {
    var weightedSum func(placeholder int) int
    weightedSum = func(frameValue int) int {
        if frameValue < 3 { return frameValue }
        return weightedSum(frameValue-1) + weightedSum(frameValue-3)
    }
    fmt.Println(weightedSum(-2))
    fmt.Println(weightedSum(2))
    fmt.Println(weightedSum(7))
}
"""
HELPERS = runpy.run_path(str(Path(__file__).with_name("verify-gbe-original-builtins.py")))
archive, digest, read_project, run = (
    HELPERS[n] for n in ("archive_readable_project", "digest", "readable_project_files", "run")
)


def rust_tools():
    result = run(["rustc", "--print", "sysroot"])
    root = Path(result.stdout.decode().strip()) / "bin"
    return {
        **{name: Path(shutil.which(name)).resolve(strict=True) for name in ("cc", "ld", "as")},
        **{name: (root / name).resolve(strict=True) for name in ("cargo", "rustc")},
    }


def stage_input(root, filename, source):
    root.mkdir()
    # The legacy sample's surrounding website module is not the lesson.
    (root / "go.mod").write_bytes(b"module example.invalid/gberecursion\n\ngo 1.26\n")
    (root / filename).write_bytes(source)


def replay(label, filename, source, go, rust, compiler, case, proof, env, clean,
           expected, functions, local):
    case.mkdir()
    proof.mkdir()
    (proof / "source.go.source").write_bytes(source)
    inp, repeated = (case / name for name in ("input", "different-input"))
    stage_input(inp, filename, source)
    stage_input(repeated, filename, source)
    native, crate, again = (case / name for name in ("go-command", "rust-project", "different-rust-project"))
    run([go, "build", "-p", "1", "-buildvcs=false", "-trimpath", "-o", native, "."],
        env, inp, proof / "go-build")
    for home, dest, name in ((inp, crate, "translate"), (repeated, again, "translate-repeat")):
        run([compiler, "translate", "--package", ".", "--rust-layout", "readable",
             "--postprocess", "check", "--source", home, "--out", dest], env, evidence=proof / name)
        if home == inp:
            project = read_project(crate)
            archive(proof / "generated", project)
        else:
            assert project == read_project(again), "nondeterministic readable project"

    manifest = json.loads(project[("go2rust-manifest.json",)])
    rows = [row for row in manifest["files"] if row["go"] == filename]
    assert len(rows) == len(manifest["files"]) == 1
    row = rows[0]
    assert row["role"] == "production" and row["sha256"] == digest(source), row
    sidecar = json.loads(project[("go2rust-rust-layout.json",)])
    assert sidecar["schema"] == "go2rust-rust-layout/v1" and sidecar["layout"] == "readable", sidecar
    assert [(r["go"], r["rust"]) for r in sidecar["files"]] == [(filename, row["rust"])], sidecar
    bindings = {(r["go_name"], r["rust_name"], r["kind"]) for r in sidecar["symbols"]}
    assert {(name, name, "function") for name in functions} <= bindings, bindings
    original_binding, rust_name = local
    assert (original_binding, rust_name, "binding") in bindings, bindings
    assert not {"placeholder", "frameValue"} & {name for name, _, _ in bindings}, bindings
    if label == "original":
        # The factorial parameter survives, but neither of the two source
        # spellings of the discarded function signature appears as a binding.
        assert sum(r["go_name"] == "n" for r in sidecar["symbols"]) == 1, sidecar
    leaf = project[Path(row["rust"]).parts]
    id_text = re.escape(rust_name.encode())
    assert re.search(rb"\bfn " + id_text + rb"\(", leaf) and len(re.findall(rb"\b" + id_text + rb"\(", leaf)) >= 2
    assert b"Frame::Enter(" in leaf and b"_g_recursive_local_" not in leaf
    assert not any(crate.rglob("*.go")) and not any(again.rglob("*.go"))
    for home in (inp, repeated):
        assert (home / filename).read_bytes() == source
        shutil.rmtree(home)

    def sample(executable, name):
        p = run([executable], clean, case, proof / name)
        assert p.returncode == 0 and p.stdout == expected and not p.stderr, (name, p.stdout, p.stderr)
        return {"status": p.returncode, "stdout_sha256": digest(p.stdout), "stderr_sha256": digest(p.stderr)}

    rows = {"go": sample(native, "go")}
    target = case / "target"
    for profile in ("debug", "release"):
        args = ["--release"] if profile == "release" else []
        run([rust["cargo"], "build", "--offline", "--locked", "--target-dir", target, *args],
            clean, crate, proof / (profile + "-build"))
        rows["rust_" + profile] = sample(target / profile / "go2rust-output", "rust-" + profile)
    return {"sha256": digest(source), "generated_path": row["rust"],
            "readable_binding": [original_binding, rust_name],
            "generated_sha256": {"/".join(parts): digest(payload) for parts, payload in project.items()},
            "profiles": rows}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("upstream", type=Path)
    ap.add_argument("evidence", type=Path)
    ap.add_argument("--compiler-sha256", required=True)
    a = ap.parse_args()
    compiler, checkout = a.compiler.resolve(strict=True), a.upstream.resolve(strict=True)
    evidence = a.evidence.absolute()
    evidence.mkdir()
    assert digest(compiler.read_bytes()) == a.compiler_sha256
    git = ["git", "-C", checkout]
    assert run([*git, "rev-parse", "HEAD"], evidence=evidence / "upstream-head").stdout.strip() == PIN.encode()
    for path, blob in [(UPSTREAM_PATH, UPSTREAM_BLOB), ("README.md", NOTICE_BLOB)]:
        assert run([*git, "hash-object", "--", path], evidence=evidence / (Path(path).name + "-git-blob")).stdout.strip() == blob.encode()
    original = (checkout / UPSTREAM_PATH).read_bytes()
    assert digest(original) == UPSTREAM_SHA256
    (evidence / "upstream-README.md").write_bytes((checkout / "README.md").read_bytes())
    go = Path(shutil.which("go")).resolve(strict=True)
    rust = rust_tools()
    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOCOMPILEDEBUG="", GOFLAGS="",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
               GOEXPERIMENT="", GOMAXPROCS="1", LC_ALL="C")
    assert run([go, "version"], env, evidence=evidence / "go-version").stdout.strip() == b"go version go1.26.3 linux/amd64"
    for tool in ("rustc", "cargo"):
        assert run([rust[tool], "--version"], evidence=evidence / (tool + "-version")).stdout.split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rg-gbe-readable-recursion-") as tmp:
        work = Path(tmp)
        for name in ("tools", "home", "tmp", "cargo"):
            (work / name).mkdir()
        for name, binary in rust.items():
            (work / "tools" / name).symlink_to(binary)
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None

        def run_case(label, filename, source, expected, functions, local):
            return replay(label, filename, source, go, rust, compiler, work / label,
                          evidence / label, env, clean, expected, functions, local)

        rows = {
            "original": run_case("original", "recursion.go", original, b"5040\n13\n", ("fact", "main"), ("fib", "fib")),
            "authored_holdout": run_case("authored_holdout", "holdout.go", HOLDOUT, b"-2\n2\n10\n",
                                         ("main",), ("weightedSum", "weighted_sum")),
        }
    assert (checkout / UPSTREAM_PATH).read_bytes() == original
    receipt = {"upstream_revision": PIN, "source_path": UPSTREAM_PATH, "source_blob": UPSTREAM_BLOB,
               "compiler_sha256": a.compiler_sha256, "layout": "readable",
               "default_layout_credit": False, "results": rows}
    (evidence / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print("PASS: unchanged Recursion in readable Go-free Rust debug/release and separate authored recurrence")


if __name__ == "__main__":
    main()
