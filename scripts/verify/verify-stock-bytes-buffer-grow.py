#!/usr/bin/env python3
"""Qualify only the pinned, unchanged stock bytes.ExampleBuffer_Grow."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat

# Reuse the previously reviewed same-file Example custody helpers, not that
# verifier's Reader.Len replay, fixture, or workflow.
BASE = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-bytes-reader-len.py")))
require, run, sha, module = [BASE[k] for k in ("require", "run", "sha", "module")]
capture, rust_env = BASE["capture"], BASE["rust_env"]
read_project, archive_project, legacy_chain = [BASE[k] for k in
    ("read_project", "archive_project", "prove_legacy_chain")]
ROOT = "ExampleBuffer_Grow"
WANT = b'"64 bytes or fewer"'
PIN = "5423424678a6c51d355f97cb9089e6c571f034cd8e6021f408818f0b4277a60f"
BUFFER_PIN = "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119"
NOTICE = BASE["SHARED"]["LICENSE_SHA256"]

def bounded_read(path, maximum):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as f:
        status = os.fstat(f.fileno())
        require(stat.S_ISREG(status.st_mode) and status.st_nlink == 1 and status.st_size <= maximum,
                f"not a bounded regular proof input: {path.name}")
        raw = f.read(maximum + 1)
    require(len(raw) == status.st_size, "proof input size changed")
    return raw

def go_replay(src, host, work, evidence, package, label):
    out = work / "run" / (label + ".go-test")
    capture(["go", "test", "-c", "-p", "1", "-gcflags=all=-d=variablemakethreshold=0",
             "-o", out, package], src, host, evidence, label + "-compile")
    require(out.is_file() and not out.is_symlink(), "missing fresh selected Go binary")
    try:
        report = capture([out, "-test.count=1", "-test.run=^" + ROOT + "$", "-test.v"],
                         work / "run", host, evidence, label, direct=True)
    finally:
        out.unlink()
    require(re.findall(rb"(?m)^=== RUN   (\S+)$", report) == [ROOT.encode()]
            and re.findall(rb"(?m)^--- PASS: (\S+) \(", report) == [ROOT.encode()],
            "sole exact original Go Example did not pass")

def rust_binary(log, target, profile, crate, frozen, chain, manifest):
    rows = [json.loads(line) for line in log.splitlines() if line]
    require([r["success"] for r in rows if r["reason"] == "build-finished"] == [True],
            "compiled cargo receipt must finish exactly once")
    artifacts = [r for r in rows if r["reason"] == "compiler-artifact" and r.get("executable")
                 and r["target"]["kind"] == ["lib"] and r["profile"]["test"]]
    require(len(artifacts) == 1, "must compile only the selected library test")
    item = artifacts[0]
    linked = Path(item["executable"])
    expect = target / profile / "deps"
    require(item["fresh"] is False and item["manifest_path"] == str(crate / "Cargo.toml")
            and Path(item["target"]["src_path"]) == crate / chain[0]
            and linked.parent == expect and expect.resolve(strict=True) == expect
            and linked.is_file() and not linked.is_symlink()
            and linked.resolve(strict=True) == linked
            and re.fullmatch(r"go2rust_output-[0-9a-f]+", linked.name),
            "not exact fresh linked test from checked private clone")
    raw = bounded_read(linked.with_suffix(".d"), 65536)
    rule = str(linked) + ": "
    lines = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
    require(len(lines) == 1 and lines[0].strip(), "one exact active executable .d rule")
    # Consume every lexical input before asking the filesystem for anything.
    # Physical aliases arise solely from the authenticated group declarations.
    allowed = {"/".join(parts): "/".join(parts) for parts in frozen if parts[-1].endswith(".rs")}
    for row in manifest["files"]:
        path = row["rust"]
        group = "p_" + sha(row["package"].encode())[:16]
        alias = f"src/groups/{group}/../../{path.removeprefix('src/')}"
        require(path in allowed, "physical source missing from immutable snapshot")
        allowed[alias] = path
    prefixed = {f"{crate}/{k}": v for k, v in allowed.items()}
    allow = allowed | prefixed
    words = lines[0].split(" ")
    require(all(word and re.fullmatch(r"[A-Za-z0-9_./-]+", word) and word in allow
                for word in words), "unattributed Rust dependency or noncanonical spelling")
    observed = {allow[word] for word in words}
    known_runtime = {"src/go_io.rs", "src/go_slice.rs", "src/go_string.rs", "src/go_example.rs"}
    require(({p.as_posix() for p in chain} | known_runtime) <= observed,
            "compiled test does not link the mapped original and runtime")
    return linked, raw, sorted(observed)

def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("compiler", type=Path)
    arg.add_argument("fresh_evidence", type=Path)
    arg.add_argument("private_work", type=Path)
    a = arg.parse_args()
    compiler = a.compiler.resolve(strict=True)
    evidence, work = a.fresh_evidence.absolute(), a.private_work.absolute()
    require(evidence != work and evidence.parent == work.parent, "evidence and scratch must be siblings")
    evidence.mkdir(mode=0o700)
    work.mkdir(mode=0o700)
    evidence, work = evidence.resolve(), work.resolve()
    require(evidence.parent == work.parent and evidence != work, "real proof roots are not siblings")
    for name in ("run", "tmp", "tools", "cargo-home", "empty-path"):
        (work / name).mkdir(mode=0o700)
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(work / "tmp"),
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "GOCACHEPROG",
                "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        host.pop(key, None)
    versions = {tool: run([tool, "version" if tool == "go" else "--version"],
                          work, host).stdout.decode().strip() for tool in ("go", "rustc")}
    require(versions["go"] == "go version go1.26.3 linux/amd64"
            and versions["rustc"].startswith("rustc 1.93.1 "), "unexpected toolchain")
    rust, direct = rust_env(work, host)
    cargo = work / "tools" / "cargo"
    versions["cargo"] = run([cargo, "--version"], work, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unexpected Cargo")
    goroot = Path(run(["go", "env", "GOROOT"], work, host).stdout.decode().strip())
    orig = bounded_read(goroot / "src/bytes/example_test.go", 16932)
    implementation = bounded_read(goroot / "src/bytes/buffer.go", 16922)
    testing = bounded_read(goroot / "src/testing/run_example.go", 4096)
    notice = bounded_read(goroot / "LICENSE", 1453)
    blob = hashlib.sha1(f"blob {len(orig)}\0".encode() + orig).hexdigest()
    require(len(orig) == 16932 and sha(orig) == PIN and blob == BASE["STOCK_BLOB"]
            and sha(implementation) == BUFFER_PIN
            and sha(testing) == BASE["PINS"]["testing/run_example.go"]
            and sha(notice) == NOTICE, "actual original, implementation or native capture source differs")
    (evidence / "Go-BSD-LICENSE").write_bytes(notice)
    (evidence / "stock-example_test.go.source").write_bytes(orig)
    go_replay(work, host, work, evidence, "bytes", "go-canonical")

    # Name only the inert temporary library as expected by the shared legacy
    # chain helper. The root and whole original file below are the Grow test.
    source = module(work / "stock-input", "bytes-reader-len-grow", "bytes")
    original = source / "example_test.go"
    original.write_bytes(orig)
    go_replay(source, host, work, evidence, ".", "go-selected")
    out = work / "emitted"
    capture([compiler, "translate", "--source", source, "--package", ".", "--out", out,
             "--tests", "examples", "--example-root", ROOT, "--rust-layout", "legacy",
             "--postprocess", "none", "--append-profile", "go1.26.3-linux-amd64-v1-heap"],
            source, host, evidence, "translate")
    frozen = read_project(out)
    archive = evidence / "generated"
    archive_project(archive, frozen)
    require(read_project(archive) == frozen, "first frozen archive differs")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    rows = [row for row in manifest["files"] if row["go"] == "example_test.go"]
    require(len(rows) == 1 and rows[0]["sha256"] == PIN, "original identity lost")
    mapped = Path(rows[0]["rust"])
    chain, qualified = legacy_chain(frozen, manifest, mapped, "grow", "bytes", ROOT)
    body = frozen[mapped.parts]
    captured = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", body)
    require(len(captured) == 1 and bytes(int(n) for n in captured[0].split(b",") if n.strip()) == WANT,
            "expected exactly the original stock-normalized capture")
    selected = json.loads(frozen[("go2rust-test-selection.json",)])
    require([(r["kind"], r["name"], r["go"]) for r in selected["roots"] if r["selected"]]
            == [("example", ROOT, "example_test.go")], "not the one unchanged selected original")
    dormant = selected.get("dormant_example_imports", [])
    require(len(dormant) == 1 and dormant[0]["import_path"] == "encoding/base64"
            and dormant[0]["omitted_bodies"] == ["ExampleBuffer_reader"]
            and dormant[0]["go"] == "example_test.go" and dormant[0]["package"] == rows[0]["package"]
            and dormant[0]["native_test_chain"] == [selected["package"] + ".test",
              "testing/internal/testdeps", "internal/fuzz", "encoding/json", "encoding/base64"]
            and dormant[0]["go_version"] == "go1.26.3"
            and dormant[0]["stock_source_sha256"] ==
                "e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc"
            and ("src", "go_base64.rs") not in frozen, "lost dormant-only stock import proof")
    profile_raw = frozen[("go2rust-append-profile.json",)]
    require(b"go1.26.3-linux-amd64-v1-heap" in profile_raw, "not the exact explicit heap profile")
    provided = json.loads(frozen[("go2rust-stdlib-adapters.json",)])["provided"]
    require("bytes.Buffer.Grow (proved first use, pinned heap)" in provided
            and body.count(b".grow_initial(") == 1 and b".bytes(" in body
            and b"reserve_write(want)" in frozen[("src", "go_io.rs")],
            "not the real initial reserve and retained alias")
    require(original.read_bytes() == orig, "translation changed the original file")
    shutil.rmtree(source)
    shutil.rmtree(out)

    linked_modes = {}
    for profile in ("debug", "release"):
        crate, target = work / (profile + "-source"), work / (profile + "-target")
        archive_project(crate, frozen)
        require(read_project(crate) == frozen and read_project(archive) == frozen and not target.exists(),
                "Rust profile has no fresh immutable clone/target")
        try:
            log = capture([cargo, "test", "--no-run", "--lib", "--offline", "--locked",
                           "--message-format=json", *(["--release"] if profile == "release" else [])],
                          crate, rust | {"CARGO_TARGET_DIR": str(target)}, evidence, profile + "-compile")
        finally:
            require(read_project(crate) == frozen and read_project(archive) == frozen,
                    "Rust build changed compiled or archived source")
        exe, dep, chain_rows = rust_binary(log, target, profile, crate, frozen, chain, manifest)
        (evidence / (profile + ".rustc-dep-info")).write_bytes(dep)
        listing = capture([exe, "--list", "--format", "terse"], work / "run", direct,
                          evidence, profile + "-listing", direct=True)
        require([v for v in listing.decode().splitlines() if v] in
                ([qualified + ": test"], [qualified + ": test", "1 test, 0 benchmarks"]),
                "native profile listed additional tests or benchmarks")
        result = capture([exe, "--exact", qualified, "--nocapture", "--test-threads", "1"],
                         work / "run", direct, evidence, profile, direct=True)
        require(b"1 passed; 0 failed" in result and
                re.findall(rb"(?m)^test (.+) \.\.\. ok$", result) == [qualified.encode()]
                and read_project(crate) == frozen and read_project(archive) == frozen,
                "native qualified capture did not pass unchanged")
        linked_modes[profile] = {"root": qualified, "linked": chain_rows,
                                 "dep_info_sha256": sha(dep), "stderr_bytes": 0, "exit_status": 0}
    receipt = {"root": ROOT, "original": True, "source_sha256": PIN, "source_git_blob": blob,
               "source_role": rows[0], "capture": WANT.decode(), "tools": versions,
               "grow_source_sha256": BUFFER_PIN, "license_sha256": NOTICE,
               "profile": "explicit pinned Go heap, single selected stock Example",
               "append_profile_receipt_sha256": sha(profile_raw),
               "compiler_sha256": sha(compiler.read_bytes()), "rust": linked_modes}
    (evidence / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))

if __name__ == "__main__":
    main()
