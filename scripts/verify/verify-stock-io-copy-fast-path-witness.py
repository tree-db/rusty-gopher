#!/usr/bin/env python3
"""Qualify the separately authored Copy fast-path endpoint observations."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil

HERE = Path(__file__).resolve().parent
REPO = HERE.parent.parent
COPY = runpy.run_path(str(HERE / "verify-stock-io-copy-original-units.py"))
require, run, sha, capture, rust_env = (COPY[n] for n in ("require", "run", "sha", "capture", "rust_env"))
directory, names, exact_read, need = (COPY[n] for n in ("directory", "names", "exact_read", "need"))
read_project, archive_project, exact_linked_test, write_json = (
    COPY[n] for n in ("read_project", "archive_project", "exact_linked_test", "write_json")
)
PINS, FILES, SOURCES, BSD = (COPY[n] for n in ("PINS", "FILES", "SOURCES", "BSD"))
ANCHOR = "TestCopyReadFrom"
AUTHORED = "go_io::stock_copy_fast_path_witness::authored_fast_path_observations"
FEATURE = "stock-copy-fast-path-witness"
NOTICE = "LICENSE-Go-Website"
FIXTURE = "stock-io-copy-fast-path-witness.go.txt"
BACKEND = "stock_external_copy.go"
EXPECTED = [
    b"copy-observation/read-from 10 nil 2 small:10:nil small:0:eof drained,reused",
    b"copy-observation/write-to 32785 nil 1 large:32785:nil drained,reused",
]
DRIVER = COPY["DRIVER"]
STAGES = {"go-build", "native-direct", "translate"} | {
    f"{profile}-{phase}" for profile in ("debug", "release") for phase in ("compile", "listing", "direct")
}
STREAMS = {f"{stage}.{suffix}" for stage in STAGES for suffix in ("stdout", "stderr", "exit-status")}
FIXED = set(SOURCES) | {NOTICE, FIXTURE, BACKEND, "receipt.json", "generated.json",
                        "debug.rustc-dep-info", "release.rustc-dep-info"}


def capture_contract(raw, stderr, is_rust):
    require(stderr == b"" and re.findall(rb"copy-observation/[^\r\n]+", raw) == EXPECTED,
            "native Copy fast-path observations differ")
    requests = re.findall(rb"copy-requests/([a-z-]+) ([0-9 ]+)(?=\r?$)", raw, re.M)
    require(len(requests) == 2 and requests[0][0] == b"read-from" and
            requests[1] == (b"write-to", b"32785"), "lost actual private endpoint requests")
    windows = [int(n) for n in requests[0][1].split()]
    require(len(windows) == 2 and all(512 <= n < 32768 for n in windows),
            "the ReadFrom trace is indistinguishable from ordinary Copy")
    if is_rust:
        require(f"test {AUTHORED} ... ".encode() in raw and b"1 passed; 0 failed" in raw,
                "the selected authored Rust root did not run")
    else:
        require(len(raw.splitlines()) == 4, "unexpected native observation output")
    return windows


def stock_adapter_custody(frozen, backend):
    chain, original, aliases = COPY["active_chain"](frozen, ANCHOR)
    start = b"const stockExternalCopyRuntime = \x60"
    require(backend.count(start) == 1, "lost the exact selected Copy adapter literal")
    literal, ended, _ = backend.split(start, 1)[1].partition(b"\x60\n")
    runtime = frozen["src", "go_io.rs"]
    require(bool(ended) and runtime.count(literal) == 1 and
            runtime.count(b"fn authored_fast_path_observations()") == 1 and
            runtime.count(b"stock_copy_fast_path_witness::observe(") == 2,
            "generated witness replaced a production adapter or has no real endpoint observers")
    return chain, original, aliases, sha(literal)


def replay(cli, work, proof):
    require(cli.resolve(strict=True) == cli and cli.is_file() and not cli.is_symlink() and
            work.parent == proof.parent and work != proof, "expected physical compiler and fresh sibling roots")
    work.mkdir(mode=0o700)
    proof.mkdir(mode=0o700)
    for n in ("tools", "empty-path", "tmp", "run", "cargo-home", "go-cache", "go-mod"):
        (work / n).mkdir()
    go = {"PATH": os.environ["PATH"], "HOME": str(work / "run"), "LANG": "C",
          "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "2",
          "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
          "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
          "GOTMPDIR": str(work / "tmp"), "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod")}
    provider = go | {"HOME": os.environ.get("HOME", str(work / "run")), "RUSTUP_TOOLCHAIN": "1.93.1"}
    if rustup := os.environ.get("RUSTUP_HOME"):
        provider["RUSTUP_HOME"] = rustup
    versions = {"go": run(["go", "version"], work, go).stdout.decode().strip(),
                "rustc": run(["rustc", "--version"], work, provider).stdout.decode().strip()}
    require(versions["go"] == "go version go1.26.3 linux/amd64" and versions["rustc"].startswith("rustc 1.93.1 "),
            "wrong pinned Go/Rust provider")
    rust, runner = rust_env(work, provider)
    versions["cargo"] = run([work / "tools/cargo", "--version"], work, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "wrong pinned Cargo provider")
    goroot = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    source, originals, notice = COPY["pinned_source_files"](goroot)
    for filename in sorted(FILES):
        (proof / (Path(filename).name + ".source")).write_bytes(originals[filename])
    (proof / NOTICE).write_bytes(notice)
    with directory(HERE) as fd:
        go_fixture = exact_read(fd, FIXTURE)
    with directory(REPO / "internal/compiler") as fd:
        backend = exact_read(fd, BACKEND)
    (proof / FIXTURE).write_bytes(go_fixture)
    (proof / BACKEND).write_bytes(backend)
    compiler = sha(cli.read_bytes())
    authored_go, oracle = work / "observer.go", work / "run" / "copy-observer-go"
    authored_go.write_bytes(go_fixture)
    capture(["go", "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", oracle, authored_go],
            work, go, proof, "go-build")
    require(oracle.is_file() and oracle.resolve(strict=True) == oracle, "missing physical native witness")
    try:
        go_out = capture([oracle], work / "run", go, proof, "native-direct", direct=True)
        windows = {"go": capture_contract(go_out, (proof / "native-direct.stderr").read_bytes(), False)}
    finally:
        oracle.unlink()
    emitted = work / "emitted"
    capture([cli, "translate", "--source", source, "--package", "./io", "--stock-stdlib",
             "--tests", "stock-external-unit", "--stock-external-root", ANCHOR, "--rust-layout", "legacy",
             "--postprocess", "none", "--out", emitted], work, go, proof, "translate")
    frozen = read_project(emitted)
    archive_project(proof / "generated", frozen)
    require(read_project(proof / "generated") == frozen, "frozen literal generated source differs")
    write_json(proof / "generated.json", COPY["snapshot_rows"](frozen))
    chain, original, aliases, runtime = stock_adapter_custody(frozen, backend)
    shutil.rmtree(emitted)
    linked = {}
    for profile in ("debug", "release"):
        crate, target = work / f"{profile}-crate", work / f"{profile}-target"
        archive_project(crate, frozen)
        require(read_project(crate) == frozen and not os.path.lexists(target), "expected unedited source and a fresh target")
        env = rust | {"CARGO_TARGET_DIR": str(target)}
        flags = ["--release"] if profile == "release" else []
        result = capture([work / "tools/cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                          "--features", FEATURE, "--message-format=json", *flags],
                         crate, env, proof, f"{profile}-compile")
        binary, dep = exact_linked_test(result, target, profile, crate, frozen, chain, aliases)
        (proof / f"{profile}.rustc-dep-info").write_bytes(dep)
        listing = capture([binary, "--list", "--format", "terse"], work / "run", runner,
                          proof, f"{profile}-listing", direct=True)
        require(sorted(listing.splitlines()) == sorted(f"{n}: test".encode() for n in (original, AUTHORED)),
                "authored scope accidentally replaced the untouched original root")
        raw = capture([binary, "--exact", AUTHORED, "--test-threads", "1", "--nocapture"],
                      work / "run", runner, proof, f"{profile}-direct", direct=True)
        windows[profile] = capture_contract(raw, (proof / f"{profile}-direct.stderr").read_bytes(), True)
        linked[profile] = sha(dep)
        require(read_project(crate) == frozen and read_project(proof / "generated") == frozen,
                "generated source was edited before or during the authored witness")
    require(COPY["pinned_source_files"](goroot)[1:] == (originals, notice) and compiler == sha(cli.read_bytes()),
            "actual compiler or stock source changed")
    write_json(proof / "receipt.json", {"scope": "authored witness only; zero original tests counted",
               "go_original_translation_anchor": ANCHOR, "authored_rust_root": AUTHORED, "rust_feature": FEATURE,
               "source_pins": PINS, "compiler_sha256": compiler, "versions": versions,
               "private_read_window_lengths_not_capacity_parity": windows,
               "go_authored_source_sha256": sha(go_fixture), "actual_backend_source_sha256": sha(backend),
               "literal_adapter_sha256": runtime, "rust_by_profile_dep_info_sha256": linked,
               "rust_chain": {p.as_posix(): sha(frozen[p.parts]) for p in chain}})


def freeze(proof, driver, dest, compiler):
    need(re.fullmatch(r"[a-f0-9]{64}", compiler), "wrong compiler digest")
    kept = {}
    total = 0

    def take(parts, data):
        nonlocal total
        total += len(data)
        need(parts not in kept and len(kept) < 160 and len(data) <= 1024 * 1024 and total <= 6 * 1024 * 1024,
             "authored Copy capture exceeds named regular bounds")
        kept[parts] = data

    with directory(driver) as fd:
        need(names(fd) == DRIVER, "missing verifier state")
        for name in sorted(DRIVER):
            take(("driver", name), exact_read(fd, name))
    status = kept["driver", "verifier.exit-status"]
    need(re.fullmatch(rb"[0-9]{1,3}\n", status), "invalid verifier status")
    complete = status == b"0\n"
    found = set()
    frozen = {}
    if os.path.lexists(proof):
        with directory(proof) as fd:
            found = names(fd)
            need(found <= STREAMS | FIXED | {"generated"}, "unexpected authored witness member")
            for name in sorted(found - {"generated"}):
                take(("replay", name), exact_read(fd, name))
        if {"generated", "generated.json"} <= found:
            frozen = read_project(proof / "generated")
            need(json.loads(kept["replay", "generated.json"]) == COPY["snapshot_rows"](frozen),
                 "generated snapshot differs")
            for parts, raw in sorted(frozen.items()):
                take(("replay", "generated", *parts), raw)

    r = lambda name: kept["replay", name]
    for name, digest in (SOURCES | {NOTICE: BSD}).items():
        if name in found:
            need(sha(r(name)) == digest, "authentic pinned stock source or notice differs")
    if complete:
        need(found == STREAMS | FIXED | {"generated"} and bool(frozen), "successful proof lacks complete custody")
        need(all(r(f"{stage}.exit-status") == b"0\n" for stage in STAGES), "nonzero stage in accepted proof")
        chain, original, _, runtime = stock_adapter_custody(frozen, r(BACKEND))
        q = json.loads(r("receipt.json"))
        need(q["scope"] == "authored witness only; zero original tests counted" and
             q["go_original_translation_anchor"] == ANCHOR and q["compiler_sha256"] == compiler and
             q["literal_adapter_sha256"] == runtime and q["go_authored_source_sha256"] == sha(r(FIXTURE)) and
             q["actual_backend_source_sha256"] == sha(r(BACKEND)) and q["source_pins"] == PINS and
             q["rust_chain"] == {p.as_posix(): sha(frozen[p.parts]) for p in chain}, "wrong scoped witness receipt")
        actual = {"go": capture_contract(r("native-direct.stdout"), r("native-direct.stderr"), False)}
        for profile in ("debug", "release"):
            actual[profile] = capture_contract(r(f"{profile}-direct.stdout"), r(f"{profile}-direct.stderr"), True)
            need(sorted(r(f"{profile}-listing.stdout").splitlines()) ==
                 sorted(f"{n}: test".encode() for n in (original, AUTHORED)) and
                 sha(r(f"{profile}.rustc-dep-info")) == q["rust_by_profile_dep_info_sha256"][profile],
                 "wrong authored Rust listing or physical linkage")
        need(actual == q["private_read_window_lengths_not_capacity_parity"], "reported ReadFrom requests differ")
    archive = dest / "proof"
    archive.mkdir(mode=0o700)
    for parts, raw in sorted(kept.items()):
        path = archive.joinpath(*parts)
        path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with path.open("xb") as fp:
            need(fp.write(raw) == len(raw), "incomplete authored Copy evidence write")
    print(json.dumps({"complete": complete, "bytes": total,
                      "files": [{"path": "proof/" + "/".join(parts), "bytes": len(data), "sha256": sha(data)}
                                for parts, data in sorted(kept.items())]}, sort_keys=True, indent=2))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    stages = parser.add_subparsers(dest="action", required=True)
    run_stage = stages.add_parser("replay")
    for n in ("compiler", "work", "proof"):
        run_stage.add_argument(n, type=Path)
    keep = stages.add_parser("freeze")
    for n in ("proof", "driver", "archive"):
        keep.add_argument(n, type=Path)
    keep.add_argument("compiler")
    a = parser.parse_args()
    if a.action == "replay":
        replay(a.compiler.absolute(), a.work.absolute(), a.proof.absolute())
    else:
        freeze(a.proof.absolute(), a.driver.absolute(), a.archive.absolute(), a.compiler)


if __name__ == "__main__":
    main()
