#!/usr/bin/env python3
"""Check typed unicode.IsPunct on legal Unicode scalars; no package credit."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile

GO_UNICODE_SOURCE = "2dc996f71b0ebafb77e64433e58333e049488a3c"
GO_NOTICE_SHA256 = {
    "LICENSE-Go": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
PIN = "01e48ea12137f141ffa2aba77e2ebd9b2a611a85af36c68310c1df2b00748bf0"
TABLE = {"operation": "unicode.IsPunct",
         "sha256": "466b743b58447bd3205094f6bceebe8e5079d8b255096b7f735189240dbd4e99",
         "ranges": 167}
SOURCE = b"""package main

import (
    "fmt"
    checked "unicode"
)

func IsPunct(r rune) bool { return r == 'A' }

func main() {
    if IsPunct('A') && !IsPunct('!') {
        fmt.Println("shadow ok")
    } else {
        fmt.Println("shadow mismatch")
    }
    for r := rune(0); r <= 0x10ffff; r++ {
        if r >= 0xd800 && r <= 0xdfff {
            continue
        }
        if checked.IsPunct(r) {
            fmt.Println(int(r))
        }
    }
}
"""


def main():
    if not __debug__:
        raise RuntimeError("requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    report = args.evidence.absolute()
    report.mkdir(mode=0o700)
    common = runpy.run_path(str(Path(__file__).with_name("verify-gbe-original-builtins.py")))
    archive, digest, snapshot, run = (common[k] for k in
        ("archive_readable_project", "digest", "readable_project_files", "run"))
    go = Path(shutil.which("go")).resolve(strict=True)
    go_env = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                              GOCOMPILEDEBUG="", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
                              CGO_ENABLED="0", GOTOOLCHAIN="local", GOTELEMETRY="off",
                              GOPROXY="off", GOSUMDB="off", GOMAXPROCS="2")
    for name in ("GODEBUG", "GOROOT", "GOCACHEPROG"):
        go_env.pop(name, None)
    assert run([go, "version"], go_env, evidence=report / "go-version").stdout.strip() == \
        b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(["rustc", "--print", "sysroot"],
                                evidence=report / "rust-sysroot").stdout.strip())) / "bin"
    tools = {name: Path(shutil.which(name)).resolve(strict=True) for name in ("cc", "ld", "as")}
    for name in ("cargo", "rustc"):
        tools[name] = (rust / name).resolve(strict=True)
        assert run([tools[name], "--version"], evidence=report / (name + "-version")).stdout.split()[1] == b"1.93.1"
    (report / "main.go.source").write_bytes(SOURCE)
    with tempfile.TemporaryDirectory(prefix="rg-unicode-punct-") as d:
        work = Path(d)
        source, project = work / "source", work / "rust"
        for directory in (source, work / "home", work / "tmp", work / "tools", work / "cargo"):
            directory.mkdir()
        for name, binary in tools.items():
            (work / "tools" / name).symlink_to(binary)
        clean = dict(PATH=str(work / "tools"), HOME=str(work / "home"),
                     TMPDIR=str(work / "tmp"), CARGO_HOME=str(work / "cargo"),
                     CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1", LC_ALL="C")
        assert shutil.which("go", path=clean["PATH"]) is None
        (source / "go.mod").write_text("module example.invalid/unicode-punctuation\n\ngo 1.26.3\n")
        (source / "main.go").write_bytes(SOURCE)
        native = work / "native"
        run([go, "build", "-mod=readonly", "-buildvcs=false", "-p", "1", "-o", native, "."],
            go_env, source, report / "go-build")
        baseline = run([native], clean, work, report / "go-run")
        assert baseline.stderr == b"" and baseline.stdout.startswith(b"shadow ok\n")
        tail = baseline.stdout.split(b"\n", 1)[1]
        assert len(tail.splitlines()) == 842 and digest(tail) == PIN
        run([compiler, "translate", "--source", source, "--package", ".", "--tests", "omit",
             "--stdlib-calls", "--postprocess", "none", "--out", project], go_env, evidence=report / "translate")
        files = snapshot(project)
        go_notices = {name: digest(files[(name,)]) for name in GO_NOTICE_SHA256}
        assert go_notices == GO_NOTICE_SHA256, "wrong Go 1.26.3 Unicode attribution"
        archive(report / "generated", files)
        manifest = json.loads(files[("go2rust-manifest.json",)])
        [entry] = manifest["files"]
        assert (entry["go"], entry["rust"], entry["role"], entry["sha256"]) == (
            "main.go", "src/ported/main.rs", "production", digest(SOURCE))
        audit = json.loads(files[("go2rust-stdlib-call-sites.json",)])
        [site] = audit["sites"]
        [line] = [i for i, text in enumerate(SOURCE.splitlines(), 1) if b"checked.IsPunct(" in text]
        assert (site["go"], site["line"], site["symbol"], site["kind"]) == (
            "main.go", line, "unicode.IsPunct", "compatibility-shim")
        meta = json.loads(files[("go2rust-unicode-rune.json",)])
        assert (meta["go_toolchain"], meta["go_unicode_version"], meta["generated_tables"]) == (
            "go1.26.3", "15.0.0", [TABLE])
        leaf = files[("src", "ported", "main.rs")]
        assert leaf.count(b"crate::go_unicode_rune::is_punct(") == 1 and b"fn g_IsPunct(" in leaf
        shutil.rmtree(source)
        target = work / "target"
        profiles = {"go": baseline.returncode}
        for mode in ("debug", "release"):
            flag = ["--release"] if mode == "release" else []
            run([tools["cargo"], "build", "--offline", "--locked", "--target-dir", target, *flag],
                clean, project, report / (mode + "-build"))
            result = run([target / mode / "go2rust-output"], clean, work, report / (mode + "-run"))
            assert (result.stdout, result.stderr) == (baseline.stdout, baseline.stderr)
            profiles["rust_" + mode] = result.returncode
    (report / "receipt.json").write_text(json.dumps({
        "compiler_sha256": digest(compiler.read_bytes()), "matched_stdout_sha256": digest(baseline.stdout),
        "punctuation_members": 842, "ordinary_unicode_scalars_checked": 1112064,
        "test_kind": "authored positive membership comparison", "native_status": profiles,
        "original_package_credit": False, "emitted_sites": audit["sites"], "table": TABLE,
        "go_unicode_source_commit": GO_UNICODE_SOURCE, "archived_notice_sha256": go_notices,
    }, indent=2) + "\n")
    print("PASS: all legal Unicode scalars, 842 punctuation members, and an unaffected local name")


if __name__ == "__main__":
    main()
