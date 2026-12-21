#!/usr/bin/env python3
"""Pin and replay Go by Example Multiple Return Values in readable mode."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
FILE = "multiple-return-values.go"
SOURCE = "examples/multiple-return-values/" + FILE
BLOB = "cb541c4fb769f8c929ff6cd6081ab435828d7941"
SOURCE_SHA = "c4b98dce32c4f49ca07b9044154639b6096902af4623c06838b7f1049d0bc85c"
NOTICE = "7cf06157f80daea4a524ea3ddb0c2f90b566aaab"
EXPECTED = b"3\n7\n7\n"
HELPERS = runpy.run_path(str(Path(__file__).with_name("verify-gbe-original-builtins.py")))
archive, digest, read_project, run = (
    HELPERS[name] for name in ("archive_readable_project", "digest", "readable_project_files", "run")
)


def check_project(project, source):
    manifest = json.loads(project[("go2rust-manifest.json",)])
    rows = manifest["files"]
    assert len(rows) == 1, rows
    row = rows[0]
    assert (row["go"], row["role"], row["sha256"]) == (FILE, "production", digest(source)), row
    layout = json.loads(project[("go2rust-rust-layout.json",)])
    assert (layout["schema"], layout["layout"]) == ("go2rust-rust-layout/v1", "readable"), layout
    assert [(r["go"], r["rust"]) for r in layout["files"]] == [(FILE, row["rust"])], layout
    symbols = {(r["go_name"], r["rust_name"], r["kind"]) for r in layout["symbols"]}
    assert {("vals", "vals", "function"), ("main", "main", "function"),
            ("a", "a", "binding"), ("b", "b", "binding"), ("c", "c", "binding")} <= symbols, symbols
    assert not any(name == "_" for name, _, _ in symbols), symbols
    leaf = project[Path(row["rust"]).parts]
    assert re.search(rb"\bfn\s+vals\s*\(\s*\)\s*->\s*\(\s*i64\s*,\s*i64\s*\)", leaf), leaf
    assert len(re.findall(rb"\bvals\s*\(\s*\)", leaf)) == 3, leaf
    return row["rust"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("upstream", type=Path)
    parser.add_argument("evidence", type=Path)
    parser.add_argument("--compiler-sha256", required=True)
    args = parser.parse_args()
    compiler, upstream = [p.resolve(strict=True) for p in (args.compiler, args.upstream)]
    evidence = args.evidence.absolute()
    evidence.mkdir()
    assert digest(compiler.read_bytes()) == args.compiler_sha256
    git = ["git", "-C", upstream]
    assert run([*git, "rev-parse", "HEAD"], evidence=evidence / "upstream-head").stdout.strip() == PIN.encode()
    for path, blob in ((SOURCE, BLOB), ("README.md", NOTICE)):
        p = run([*git, "hash-object", "--", path], evidence=evidence / (Path(path).name + "-blob"))
        assert p.stdout.strip() == blob.encode(), path
    original = (upstream / SOURCE).read_bytes()
    assert digest(original) == SOURCE_SHA
    (evidence / "original.go.source").write_bytes(original)
    (evidence / "upstream-README.md").write_bytes((upstream / "README.md").read_bytes())

    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOCOMPILEDEBUG="", GOFLAGS="",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
               GOEXPERIMENT="", GOMAXPROCS="1", LC_ALL="C")
    go = Path(shutil.which("go")).resolve(strict=True)
    assert run([go, "version"], env, evidence=evidence / "go-version").stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust_bin = Path(run(["rustc", "--print", "sysroot"], evidence=evidence / "rust-sysroot").stdout.decode().strip()) / "bin"
    tools = {name: Path(shutil.which(name)).resolve(strict=True) for name in ("cc", "ld", "as")}
    for name in ("cargo", "rustc"):
        tools[name] = (rust_bin / name).resolve(strict=True)
        version = run([tools[name], "--version"], evidence=evidence / (name + "-version")).stdout
        assert version.split()[1] == b"1.93.1", version

    with tempfile.TemporaryDirectory(prefix="rg-gbe-readable-multiple-returns-") as temp:
        work = Path(temp)
        for name in ("tools", "home", "tmp", "cargo"):
            (work / name).mkdir()
        for name, binary in tools.items():
            (work / "tools" / name).symlink_to(binary)
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None
        roots = [work / "source", work / "other-source"]
        for source in roots:
            source.mkdir()
            (source / "go.mod").write_bytes(b"module example.invalid/gbemulti\n\ngo 1.26\n")
            (source / FILE).write_bytes(original)
        native = work / "reference"
        crate = work / "rust"
        repeat = work / "rust-repeat"
        run([go, "build", "-p", "1", "-buildvcs=false", "-trimpath", "-o", native, "."],
            env, roots[0], evidence / "go-build")
        command = [compiler, "translate", "--package", ".", "--rust-layout", "readable", "--postprocess", "check"]
        run([*command, "--source", roots[0], "--out", crate], env, evidence=evidence / "translate")
        project = read_project(crate)
        archive(evidence / "generated", project)
        run([*command, "--source", roots[1], "--out", repeat], env, evidence=evidence / "translate-repeat")
        assert project == read_project(repeat), "nondeterministic readable project"
        counterpart = check_project(project, original)
        assert not any(crate.rglob("*.go")) and not any(repeat.rglob("*.go"))
        for source in roots:
            assert (source / FILE).read_bytes() == original
            shutil.rmtree(source)

        def sample(executable, label):
            result = run([executable], clean, work, evidence / label)
            assert result.returncode == 0 and result.stdout == EXPECTED and not result.stderr, result
            return {"status": result.returncode, "stdout_sha256": digest(result.stdout),
                    "stderr_sha256": digest(result.stderr)}

        profiles = {"go": sample(native, "go")}
        target = work / "target"
        for profile in ("debug", "release"):
            release = ["--release"] if profile == "release" else []
            run([tools["cargo"], "build", "--offline", "--locked", "--target-dir", target, *release],
                clean, crate, evidence / (profile + "-build"))
            profiles["rust_" + profile] = sample(target / profile / "go2rust-output", "rust-" + profile)

    assert (upstream / SOURCE).read_bytes() == original
    receipt = {"upstream_revision": PIN, "source_path": SOURCE, "source_blob": BLOB, "source_sha256": SOURCE_SHA,
               "compiler_sha256": args.compiler_sha256, "layout": "readable", "default_layout_credit": False,
               "generated_counterpart": counterpart, "profiles": profiles,
               "generated_sha256": {"/".join(parts): digest(data) for parts, data in project.items()}}
    (evidence / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print("PASS: unchanged Multiple Return Values in readable Go-free Rust debug/release")


if __name__ == "__main__":
    main()
