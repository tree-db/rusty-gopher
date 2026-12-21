#!/usr/bin/env python3
"""Replay the unchanged stock slices.ExampleClip and a separate positive alias witness."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile

HERE = Path(__file__).resolve().parent
run = runpy.run_path(str(HERE / "verify-zero-channel.py"))["run"]
helpers = runpy.run_path(str(HERE / "verify-gbe-original-builtins.py"))
read_project, archive_project = helpers["readable_project_files"], helpers["archive_readable_project"]

EXAMPLE = "ExampleClip"
EXAMPLE_SHA256 = "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2"
SLICES_SHA256 = "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf"
LICENSE_SHA256 = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
PROVENANCE = "go2rust-slices-clip-profile.json"
ADAPTER = "slices.Clip (Go 1.26.3, exact []int shared capped header)"
STOCK_OUTPUT = b"10\n[0 1 2 3]\n4\n4\n"
WITNESS = b"""package main

import (
    "fmt"
    seq "slices"
)

func window(values, calls []int) []int {
    calls[0]++
    return values[1:3:6]
}

func main() {
    values := []int{100, 1, 2, 303, 404, 505}
    calls := []int{0}
    parent := values[1:3:6]
    clipped := seq.Clip(window(values, calls))
    fmt.Println(len(parent), cap(parent), len(clipped), cap(clipped), calls[0])
    clipped[0] = 12
    values[2] = 13
    fmt.Println(values[0], values[1], clipped[1], parent[0], values[3])

    var absent []int
    present := []int{}
    left := seq.Clip(absent)
    right := seq.Clip[[]int, int](present)
    fmt.Println(left == nil, len(left), cap(left), right == nil, len(right), cap(right))
}
"""
WITNESS_OUTPUT = b"2 5 2 2 1\n100 12 13 12 303\ntrue 0 0 false 0 0\n"


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def frozen_project(generated, destination, replica, source_name, source_bytes, selected):
    snapshot = read_project(generated)
    archive_project(destination, snapshot)
    # All later checks and Rust builds operate on these same frozen bytes.
    rows = [{"path": "/".join(parts), "sha256": sha(raw), "bytes": len(raw)}
            for parts, raw in sorted(snapshot.items())]
    destination.with_suffix(".json").write_text(json.dumps(rows, indent=2) + "\n")
    profile = json.loads(snapshot[(PROVENANCE,)])
    assert profile == dict(source="src/slices/slices.go", sha256=SLICES_SHA256, go_profile="go1.26.3-linux-amd64-v1")
    assert sha(snapshot[("LICENSE-Go",)]) == LICENSE_SHA256 and ("PATENTS-Go",) in snapshot
    config = json.loads(snapshot[("go2rust-stdlib-adapters.json",)])
    assert ADAPTER in config["provided"]
    manifest = json.loads(snapshot[("go2rust-manifest.json",)])
    [row] = [row for row in manifest["files"] if row["go"] == source_name]
    assert row["role"] == ("test" if selected else "production") and row["sha256"] == sha(source_bytes)
    mapped = Path(row["rust"])
    assert (not mapped.is_absolute() and mapped.as_posix() == row["rust"] and
            mapped.parts[:1] == ("src",) and ".." not in mapped.parts and mapped.suffix == ".rs")
    leaf = snapshot[mapped.parts]
    assert b"_g_clip_header.view(None, None, Some(_g_clip_header.len() as usize))" in leaf
    if selected:
        roots = json.loads(snapshot[("go2rust-test-selection.json",)])["roots"]
        assert [(r["kind"], r["name"]) for r in roots if r["selected"]] == [("example", EXAMPLE)]
        # Libtest must compare against the pinned Go bytes, not a different
        # expectation embedded by an incorrect example lowering.
        assert leaf.count(b"crate::go_example::run(|| {") == 1
        assert re.search(rb"\bfn g_ExampleClip\(\)\s*\{\s*crate::go_example::run\(\|\|\s*\{", leaf)
        [wants] = re.findall(
            rb"(?m)^[ \t]*\},[ \t]*&\[((?:[ \t]*[0-9]{1,3}[ \t]*,)+)[ \t]*\]\);[ \t]*$",
            leaf,
        )
        assert bytes(int(item) for item in wants.split(b",")[:-1]) == STOCK_OUTPUT.strip()
    archive_project(replica, snapshot)
    return mapped


def cargo_executable(project, evidence, base, env, flags, stock, mapped):
    args = ["test", "--no-run", "--lib"] if stock else ["build"]
    out = run(["cargo", *args, "--offline", "--locked", "--message-format=json", *flags],
              project, env, proof=evidence / f"cargo-{base}")[1]
    events = [json.loads(line) for line in out.splitlines() if line.startswith(b"{")]
    [event] = [item for item in events if item.get("reason") == "compiler-artifact" and item.get("executable")
               and (item["profile"]["test"] if stock else "bin" in item["target"]["kind"])]
    exe = Path(event["executable"])
    profile_dir = Path(env["CARGO_TARGET_DIR"]) / ("release" if flags else "debug")
    deps_dir = profile_dir / "deps"
    assert event["fresh"] is False and event["manifest_path"] == str(project / "Cargo.toml")
    assert not exe.is_symlink() and exe.is_file() and deps_dir.resolve(strict=True) == deps_dir
    crate = event["target"]["name"].replace("-", "_")
    if stock:
        assert exe.parent == deps_dir and re.fullmatch(re.escape(crate) + r"-[0-9a-f]+", exe.name)
        linked = exe
    else:
        assert exe.parent == profile_dir and exe.name == event["target"]["name"]
        [linked] = [p for p in deps_dir.iterdir() if re.fullmatch(re.escape(crate) + r"-[0-9a-f]+", p.name)
                    and not p.is_symlink() and p.is_file() and p.samefile(exe)]
    dep_info = linked.with_suffix(".d")
    assert not dep_info.is_symlink() and dep_info.is_file()
    with dep_info.open("rb") as handle:
        raw = handle.read(256 * 1024 + 1)
    assert 0 < len(raw) <= 256 * 1024
    (evidence / f"rust-{base}.rustc-dep-info").write_bytes(raw)
    # Tie the exact fresh executable to the mapped Rust source, including
    # path attributes that use relative ../.. segments.
    rule = str(linked).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [inputs] = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
    dependencies = {(project / re.sub(r"\\(.)", r"\1", token)).resolve()
                    for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)}
    assert (project / mapped).resolve(strict=True) in dependencies
    return exe


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    binary, evidence = args.binary.resolve(strict=True), args.evidence.resolve()
    evidence.mkdir()
    repo = Path.cwd()
    go = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        go.pop(key, None)
    assert run(["go", "version"], repo, go, proof=evidence / "go-version")[1] == b"go version go1.26.3 linux/amd64\n"
    rev = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], repo, go)[1].decode().strip()
    tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], repo, go)[1].decode().strip()
    assert not os.environ.get("GITHUB_SHA") or rev == os.environ["GITHUB_SHA"]
    goroot = Path(run(["go", "env", "GOROOT"], repo, go)[1].decode().strip())
    original = (goroot / "src/slices/example_test.go").read_bytes()
    license = (goroot / "LICENSE").read_bytes()
    assert sha(original) == EXAMPLE_SHA256 and sha(license) == LICENSE_SHA256
    assert sha((goroot / "src/slices/slices.go").read_bytes()) == SLICES_SHA256
    exact = original.split(b"func ExampleClip() {", 1)[1].split(b"\n}\n", 1)[0]
    comments = exact.split(b"\t// Output:\n", 1)[1].splitlines()
    assert all(line.startswith(b"\t// ") for line in comments)
    assert b"\n".join(line[4:] for line in comments) + b"\n" == STOCK_OUTPUT
    (evidence / "stock-example_test.go.source").write_bytes(original)
    (evidence / "stock-LICENSE").write_bytes(license)
    (evidence / "stock-expected.stdout").write_bytes(STOCK_OUTPUT)
    (evidence / "witness.go.source").write_bytes(WITNESS)
    (evidence / "witness-expected.stdout").write_bytes(WITNESS_OUTPUT)
    (evidence / "provenance.json").write_text(json.dumps({
        "commit": rev, "tree": tree, "compiler_sha256": sha(binary.read_bytes()),
        "stock_example_sha256": sha(original), "witness_sha256": sha(WITNESS),
        "go_revision": "2dc996f71b0ebafb77e64433e58333e049488a3c",
        "run_id": os.environ.get("GITHUB_RUN_ID"), "run_attempt": os.environ.get("GITHUB_RUN_ATTEMPT"),
    }, indent=2) + "\n")

    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "--version"], repo, go, proof=evidence / "rust-version")[1].split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-stock-clip-") as tmp:
        work = Path(tmp)
        bin_dir, home, empty = (work / name for name in ("bin", "home", "empty"))
        for path in (bin_dir, home, empty):
            path.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (bin_dir / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            exe = shutil.which(name)
            assert exe is not None
            (bin_dir / name).symlink_to(Path(exe).resolve(strict=True))
        assert not shutil.which("go", path=str(bin_dir))
        rust = dict(PATH=str(bin_dir), HOME=str(home), LANG="C", CARGO_HOME=str(home / "cargo"),
                    CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true")
        assert run(["cargo", "--version"], work, rust, proof=evidence / "cargo-version")[1].split()[1] == b"1.93.1"
        direct = rust | {"PATH": str(empty)}
        stock_binary = work / "stock-test"
        run(["go", "test", "-p", "1", "-c", "-o", stock_binary, "slices"], work, go, proof=evidence / "go-stock-build")
        n = run([stock_binary, "-test.run", "^ExampleClip$", "-test.v"], work, direct, proof=evidence / "go-stock")
        assert b"--- PASS: ExampleClip " in n[1] and n[2] == b""

        for case, source_name, raw in (("stock", "example_test.go", original), ("witness", "main.go", WITNESS)):
            source, generated, replica = (work / f"{case}-{role}" for role in ("source", "generated", "snapshot"))
            source.mkdir()
            (source / "go.mod").write_text(f"module example.invalid/stock-clip-{case}\n\ngo 1.26.3\n")
            (source / source_name).write_bytes(raw)
            if case == "stock":
                (source / "stub.go").write_text("package slices\n")
                testmode = ["examples", "--example-root", EXAMPLE]
            else:
                witness_bin = work / "go-witness"
                run(["go", "build", "-p", "1", "-buildvcs=false", "-o", witness_bin, "."],
                    source, go, proof=evidence / "go-witness-build")
                n = run([witness_bin], work, direct, proof=evidence / "go-witness")
                assert n == (0, WITNESS_OUTPUT, b"")
                testmode = ["omit"]
            run([binary, "translate", "--source", source, "--package", ".", "--rust-layout", "legacy",
                 "--tests", *testmode, "--postprocess", "none", "--out", generated],
                work, go, proof=evidence / f"translate-{case}")
            mapped = frozen_project(generated, evidence / f"generated-{case}", replica, source_name, raw, case == "stock")
            assert (source / source_name).read_bytes() == raw
            shutil.rmtree(source)
            shutil.rmtree(generated)
            assert not source.exists() and not generated.exists()
            for mode, flags in (("debug", []), ("release", ["--release"])):
                base = f"{case}-{mode}"
                env = rust | {"CARGO_TARGET_DIR": str(work / f"target-{base}")}
                program = cargo_executable(replica, evidence, base, env, flags, case == "stock", mapped)
                if case == "stock":
                    listing = run([program, "--list", "--format", "terse"], work, direct,
                                  proof=evidence / f"list-{base}")[1]
                    [name] = [l[:-6] for l in listing.decode().splitlines() if l.endswith(": test")
                              and l[:-6].rsplit("::", 1)[-1] == "g_" + EXAMPLE]
                    result = run([program, "--exact", name, "--nocapture", "--test-threads", "1"],
                                 work, direct, proof=evidence / f"rust-{base}")
                    assert b"1 passed; 0 failed" in result[1] and result[2] == b""
                else:
                    result = run([program], work, direct, proof=evidence / f"rust-{base}")
                    assert result == (0, WITNESS_OUTPUT, b"")
    print("PASS: unchanged stock ExampleClip with selected runtime result, and separate live-header witness")


if __name__ == "__main__":
    main()
