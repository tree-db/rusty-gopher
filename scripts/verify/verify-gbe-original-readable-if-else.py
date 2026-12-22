#!/usr/bin/env python3
"""Replay unchanged Go by Example If/Else in opt-in readable Rust."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
UPSTREAM_PATH = "examples/if-else/if-else.go"
UPSTREAM_BLOB = "a2a2f14e6fcc63c1de7a25bbd36adf63b08a8cc7"
UPSTREAM_SHA256 = "6e98f481b15b40c64986eb884145bc400995d40d9ed156bce02b9cf8a6063408"
NOTICE_BLOB = "7cf06157f80daea4a524ea3ddb0c2f90b566aaab"
HOLDOUT = b"""package main
import "fmt"
func describe(n int) int {
    if outer := n + 1; outer < 0 {
        return -1
    } else if inner := outer + 3; inner == 4 {
        return inner
    } else if n == 4 {
        return inner + n
    } else {
        return outer
    }
}
func main() {
    fmt.Println(describe(-2))
    fmt.Println(describe(0))
    fmt.Println(describe(4))
    fmt.Println(describe(2))
}
"""
HELPERS = runpy.run_path(str(Path(__file__).with_name("verify-gbe-original-builtins.py")))
archive, digest, read_project, run = (
    HELPERS[n] for n in ("archive_readable_project", "digest", "readable_project_files", "run")
)
COMPILED_SOURCE = runpy.run_path(str(Path(__file__).resolve().parents[2] / "audits/go-testdir-run/run.py"))
fresh_binary, probe_compiled_source = (
    COMPILED_SOURCE[n] for n in ("freshly_compiled_rust_binary", "probe_compiled_rust_source")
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
    (root / "go.mod").write_bytes(b"module example.invalid/gbeif-else\n\ngo 1.26\n")
    (root / filename).write_bytes(source)


def replay(label, filename, source, go, rust, compiler, case, proof, env, clean,
           runtime, expected):
    case.mkdir()
    proof.mkdir()
    (proof / "source.go.source").write_bytes(source)
    inp, repeated = (case / name for name in ("input", "different-input"))
    stage_input(inp, filename, source)
    stage_input(repeated, filename, source)
    native, crate, again = (case / name for name in ("go-command", "rust-project", "different-rust-project"))
    run([go, "build", "-p", "1", "-buildvcs=false", "-trimpath", "-o", native, "."],
        env, inp, proof / "go-build")
    def sample(executable, name):
        p = run([executable], runtime, case, proof / name)
        assert p.returncode == 0 and p.stdout == expected and not p.stderr, (name, p.stdout, p.stderr)
        return {"status": p.returncode, "stdout_sha256": digest(p.stdout), "stderr_sha256": digest(p.stderr)}

    rows = {"go": sample(native, "go")}
    native.unlink()  # An empty PATH does not prevent execution by path.
    for home, dest, name in ((inp, crate, "translate"), (repeated, again, "translate-repeat")):
        run([compiler, "translate", "--package", ".", "--rust-layout", "readable",
             "--postprocess", "check", "--source", home, "--out", dest], env, evidence=proof / name)
        if home == inp:
            project = read_project(crate)
            archive(proof / "generated", project)
        else:
            assert project == read_project(again), "nondeterministic readable project"

    manifest = json.loads(project[("go2rust-manifest.json",)])
    manifest_rows = [row for row in manifest["files"] if row["go"] == filename]
    assert len(manifest_rows) == len(manifest["files"]) == 1
    row = manifest_rows[0]
    assert row["role"] == "production" and row["sha256"] == digest(source), row
    sidecar = json.loads(project[("go2rust-rust-layout.json",)])
    assert sidecar["schema"] == "go2rust-rust-layout/v1" and sidecar["layout"] == "readable", sidecar
    assert [(r["go"], r["rust"]) for r in sidecar["files"]] == [(filename, row["rust"])], sidecar
    bindings = {(r["go_name"], r["rust_name"], r["kind"]) for r in sidecar["symbols"]}
    mapped = crate / row["rust"]
    leaf = project[Path(row["rust"]).parts]
    assert ("main", "main", "function") in bindings, bindings
    if label == "original":
        assert ("num", "num", "binding") in bindings, bindings
        assert re.search(rb"\belse\s+if\s+num\s*<\s*10(?:i64)?\s*\{", leaf), leaf
        assert not re.search(rb"\belse\s*\{\s*\{", leaf), leaf
        assert len(re.findall(rb"\belse\s*\{", leaf)) == 2, leaf
    else:
        assert {("describe", "describe", "function"), ("outer", "outer", "binding"),
                ("inner", "inner", "binding")} <= bindings, bindings
        # The initialized child remains scoped; its own initializer-free
        # else-if is rendered directly within that scope.
        assert re.search(rb"\belse\s*\{\s*\{", leaf), leaf
        assert re.search(rb"\belse\s+if\s+n\s*==\s*4(?:i64)?\s*\{", leaf), leaf
    assert not any(crate.rglob("*.go")) and not any(again.rglob("*.go"))
    for home in (inp, repeated):
        assert (home / filename).read_bytes() == source
        shutil.rmtree(home)

    for profile in ("debug", "release"):
        opt = ["--release"] if profile == "release" else []
        target = Path(tempfile.mkdtemp(prefix=f"target-{profile}-", dir=case))
        build = run([rust["cargo"], "build", "--offline", "--locked", "--message-format=json",
                     "--target-dir", target, *opt], clean, crate, proof / (profile + "-build"))
        executable, dependency = fresh_binary(build.stdout.decode().splitlines(), target, profile, crate, mapped)
        (proof / f"{profile}.rustc-dep-info").write_bytes(dependency)
        # A dep-info entry can also be a data read. The mapped leaf must
        # raise the exact compile_error in a disposable, separate build.
        compiled, probe_hash = probe_compiled_source(proof, profile, crate, mapped, executable, case, clean, opt)
        assert compiled == "proved", (profile, compiled)
        rows["rust_" + profile] = sample(executable, "rust-" + profile) | {
            "compiled_as_rust": compiled, "rustc_dep_info_sha256": digest(dependency),
            "rustc_code_probe_sha256": probe_hash,
        }
    assert read_project(crate) == project, "original generated crate changed during proof"
    return {"sha256": digest(source), "generated_path": row["rust"],
            "generated_sha256": {"/".join(parts): digest(payload) for parts, payload in project.items()},
            "profiles": rows}


def main():
    if not __debug__:
        raise RuntimeError("qualification assertions must remain enabled")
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
    with tempfile.TemporaryDirectory(prefix="rg-gbe-readable-if-else-") as tmp:
        work = Path(tmp)
        for name in ("tools", "home", "tmp", "cargo", "empty-path"):
            (work / name).mkdir()
        for name, binary in rust.items():
            (work / "tools" / name).symlink_to(binary)
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None
        runtime = clean | {"PATH": str(work / "empty-path")}

        def run_case(label, filename, source, expected):
            return replay(label, filename, source, go, rust, compiler, work / label,
                          evidence / label, env, clean, runtime, expected)

        rows = {
            "original": run_case("original", "if-else.go", original,
                                 b"7 is odd\n8 is divisible by 4\neither 8 or 7 are even\n9 has 1 digit\n"),
            "authored_holdout": run_case("authored_holdout", "scope-holdout.go", HOLDOUT, b"-1\n4\n12\n3\n"),
        }
    assert (checkout / UPSTREAM_PATH).read_bytes() == original
    receipt = {"upstream_revision": PIN, "source_path": UPSTREAM_PATH, "source_blob": UPSTREAM_BLOB,
               "compiler_sha256": a.compiler_sha256, "layout": "readable",
               "default_layout_credit": False, "results": rows}
    (evidence / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print("PASS: unchanged If/Else in readable Go-free Rust debug/release and separate initialized-branch holdout")


if __name__ == "__main__":
    main()
