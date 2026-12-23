#!/usr/bin/env python3
"""Direct authored Go/Rust witnesses for bounded errors and stock Wall timestamps."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile

ROOT = Path(__file__).resolve().parents[2]
MODULE = "example.invalid/bounded-suffix-error-box"
TIMESTAMP_MODULE = "example.invalid/wall-timestamp-layouts"
TIMESTAMP_SOURCE = "scripts/verify/wall-timestamp-layouts-witness.go.txt"
TIMESTAMP_SHA256 = "42c6c78e5a60f5db0a0ec8e6cdc3298383331feb55f18258fe7b4a6c42de09bb"
TIMESTAMP_EXPECTED = (
    b"true 2021-01-02T00:00:00Z 2021-01-02T00:00:00Z 0 0 true\n"
    b"true 2021-01-02T10:11:12Z 2021-01-02T10:11:12Z 0 0 true\n"
    b"true 2024-02-29T01:02:03+05:30 2024-02-29T01:02:03.123456789+05:30 19800 123456789 false\n"
    b"true 2020-01-02T03:04:05Z 2020-01-02T03:04:05.03Z 0 30000000 false\n"
    b"true 2000-02-29T03:04:05Z 2000-02-29T03:04:05.000000001Z 0 1 true\n"
    b"true 2000-01-02T03:04:05+25:00 2000-01-02T03:04:05+25:00 90000 0 false\n"
    b"false 2021-02-29\n"
)
HEAP = "go1.26.3-linux-amd64-v1-heap"
GO_GC = "-gcflags=all=-d=variablemakethreshold=0"
EXPECTED = b"0 label:bc label:abc\n"
SOURCE = b"""package main

import (
    "fmt"
    "time"
)

type suffixLabel int

func (e suffixLabel) Error() string { return "label:" + "abc"[2-e:] }
func explicit() error { return error((suffixLabel(1))) }
func implicit() error { return suffixLabel(2) }

func main() {
    stamp := time.Unix(0, 0).UTC()
    epoch := stamp.Unix()
    explicitValue := explicit()
    implicitValue := implicit()
    a := explicitValue.Error()
    b := implicitValue.Error()
    fmt.Println(epoch, a, b)
}
"""
HELPERS = {
    "scripts/verify/verify-stock-immediate-fresh-receiver.py": "9507669c772c0201b00a08506b61579b58c9701664a4c416ebbed833394a5889",
    "scripts/verify/verify-gojq-numbered-int64.py": "bdd17f761e25d12c3bc9305d9b29dd8c783c88fd0a259525da318998d1a9a125",
    "scripts/verify/verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "scripts/verify/verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "scripts/verify/verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
}
GO_LICENSES = {
    "LICENSE-Go": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def digest(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def correspondence(frozen, source, module, timestamp_layout_witness):
    group = "p_" + sha(module.encode())[:16]
    basename = "f_" + sha(b"main.go")[:16]
    leaf, facade, entry = Path("src/ported/main.rs"), Path(f"src/groups/{group}/mod.rs"), Path("src/main.rs")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    [mapped] = manifest["files"]
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    assert (mapped["go"], mapped["rust"], mapped["package"], mapped["role"], mapped["sha256"]) == (
        "main.go", leaf.as_posix(), module, "production", sha(source))
    assert f'#[path="groups/{group}/mod.rs"] pub mod {group};'.encode() in frozen[entry.parts].splitlines()
    assert f'#[path="../../ported/main.rs"] mod {basename};'.encode() in frozen[facade.parts].splitlines()
    assert f"fn main() {{ crate::{group}::g_main(); }}".encode() in frozen[entry.parts].splitlines()
    body = frozen[leaf.parts]
    if timestamp_layout_witness:
        assert b"fn g_parse(" in body and b"fn g_show(" in body
        assert body.count(b"crate::go_wall_calendar::parse_short_timestamp(") == 1
        assert body.count(b".format_rfc3339(false)") == body.count(b".format_rfc3339(true)") == 1
    else:
        assert b"fn g_explicit(" in body and b"fn g_implicit(" in body
        assert body.count(b"crate::go_error::new_int(") == 2
    wall = json.loads(frozen[("go2rust-wall-calendar-profile.json",)])
    assert wall["Profile"] == "closed-wall-calendar-utc" and wall["Local"] == "TZ=UTC"
    assert all(sha(frozen[(name,)]) == pin for name, pin in GO_LICENSES.items())
    sources = {Path(*p) for p in frozen if p[-1].endswith(".rs")}
    required = {entry, facade, leaf, Path("src/go_wall_calendar.rs")}
    if not timestamp_layout_witness:
        required.add(Path("src/go_error.rs"))
    assert required <= sources
    return entry, sources, {Path(f"src/groups/{group}/../../ported/main.rs"): leaf}


def replay(opt):
    for name, pin in HELPERS.items():
        assert digest(ROOT / name) == pin, name
    shared = runpy.run_path(str(ROOT / "scripts/verify/verify-stock-immediate-fresh-receiver.py"))
    linked = runpy.run_path(str(ROOT / "scripts/verify/verify-gojq-numbered-int64.py"))["linked"]
    Capture, read_project, archive_project = (shared[k] for k in ("Capture", "read_project", "archive_project"))
    if opt.timestamp_layout_witness:
        source = shared["pin_input"](ROOT / TIMESTAMP_SOURCE, TIMESTAMP_SHA256)
        module, expected = TIMESTAMP_MODULE, TIMESTAMP_EXPECTED
        scope = "authored exact four stock short timestamp layouts and RFC3339/Nano; no original YAML or GoJQ"
    else:
        source, module, expected = SOURCE, MODULE, EXPECTED
        scope = "authored explicit/implicit error box only; no original Timefmt root count"
    go_mod = f"module {module}\n\ngo 1.26.3\n".encode()
    compiler = opt.compiler.resolve(strict=True)
    assert opt.compiler == compiler and compiler.is_file() and os.access(compiler, os.X_OK)
    assert digest(compiler) == opt.compiler_sha256
    out = opt.evidence.absolute()
    assert out.parent.resolve(strict=True) == out.parent
    out.mkdir(mode=0o700)
    commands = out / "commands"
    commands.mkdir(mode=0o700)
    state = {"scope": scope, "compiler_sha256": opt.compiler_sha256, "source_sha256": sha(source), "phase": "provenance",
             "linked": {}}
    try:
        with tempfile.TemporaryDirectory(prefix="rg-timefmt-suffix-box-") as temp:
            work = Path(temp).resolve()
            for name in ("source", "home", "tmp", "empty", "tools", "go-cache", "mod-cache"):
                (work / name).mkdir(mode=0o700)
            src, tools = work / "source", work / "tools"
            base = dict(HOME=str(work / "home"), TMPDIR=str(work / "tmp"), LC_ALL="C", TZ="UTC")
            host = base | dict(PATH=os.environ["PATH"], GOENV="off", GOWORK="off", GOFLAGS="",
                               GOEXPERIMENT="", GOTOOLCHAIN="local", GOOS="linux", GOARCH="amd64",
                               GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off",
                               GOVCS="*:off", GOTELEMETRY="off", GOMAXPROCS="2",
                               GOCACHE=str(work / "go-cache"), GOMODCACHE=str(work / "mod-cache"))
            direct = base | {"PATH": str(work / "empty")}
            cap = Capture(work)

            def run(label, cmd, cwd=work, env=host):
                return cap.run(cmd, cwd, env, commands / label)

            rev, err = run("compiler-tree", ["git", "--no-replace-objects", "rev-parse", "HEAD", "HEAD^{tree}"], ROOT)
            assert not err
            state["compiler_commit"], state["compiler_tree"] = rev.decode().splitlines()
            if os.environ.get("GITHUB_ACTIONS") == "true":
                assert state["compiler_commit"] == os.environ["GITHUB_SHA"]
            assert run("go-version", ["go", "version"]) == (b"go version go1.26.3 linux/amd64\n", b"")

            inputs = {"main.go": source, "go.mod": go_mod}
            for name, data in inputs.items():
                cap.keep(src / name, data)
                cap.keep(out / (name + ".source"), data)
            state["phase"] = "native"
            native = work / "native"
            _, err = run("native-build", ["go", "build", "-p=2", "-mod=readonly", "-trimpath",
                                          "-buildvcs=false", GO_GC, "-o", native, "."], src)
            assert not err and run("native", [native], work / "empty", direct) == (expected, b"")
            native.unlink()

            state["phase"] = "translation"
            generated = work / "generated"
            _, err = run("translate", [compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                                       "--append-profile", HEAP, "--closed-wall-calendar-utc",
                                       "--postprocess", "none", "--out", generated])
            assert not err and all(shared["pin_input"](src / name) == data for name, data in inputs.items())
            frozen = read_project(generated)
            assert len(frozen) <= 48 and sum(map(len, frozen.values())) <= 512 * 1024
            archive = out / "generated"
            archive_project(archive, frozen)
            assert read_project(archive) == frozen
            entry, sources, aliases = correspondence(frozen, source, module, opt.timestamp_layout_witness)
            for path in (src, generated, work / "go-cache", work / "mod-cache"):
                shutil.rmtree(path)

            for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
                path = opt.rust_bin / name if name in {"cargo", "rustc", "rustdoc"} else shutil.which(name)
                assert path is not None
                (tools / name).symlink_to(Path(path).resolve(strict=True))
            rust = base | dict(PATH=str(tools), RUSTC=str(tools / "rustc"), RUSTDOC=str(tools / "rustdoc"),
                               CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0")
            assert all(shutil.which("go", path=env["PATH"]) is None for env in (rust, direct))
            for name in ("cargo", "rustc"):
                value, err = run(name + "-version", [name, "--version"], env=rust)
                assert not err and value.split()[1] == b"1.93.1"
            for profile in ("debug", "release"):
                state["phase"] = "direct-" + profile
                crate, target, cache = [work / (profile + "-" + part) for part in ("crate", "target", "cargo-home")]
                archive_project(crate, frozen)
                cache.mkdir(mode=0o700)
                assert read_project(crate) == read_project(archive) == frozen and not src.exists() and not native.exists()
                flags = ["--release"] if profile == "release" else []
                env = rust | {"CARGO_TARGET_DIR": str(target), "CARGO_HOME": str(cache)}
                try:
                    build, _ = run(profile + "-build", ["cargo", "build", "--offline", "--locked",
                                                       "--message-format=json", *flags], crate, env)
                    binary, dep = linked(build, target, profile, crate, sources, entry, aliases)
                    cap.keep(out / (profile + ".d"), dep)
                    assert run(profile, [binary], work / "empty", direct) == (expected, b"")
                    state["linked"][profile] = {"dep_sha256": sha(dep), "source_count": len(sources),
                                                "binary_sha256": digest(binary), "stdout_sha256": sha(expected)}
                finally:
                    assert read_project(crate) == read_project(archive) == frozen
            assert digest(compiler) == opt.compiler_sha256
            state["phase"] = "direct-native-and-both-go-free-rust-profiles-match"
    finally:
        (out / "status.json").write_text(json.dumps(state, indent=2, sort_keys=True) + "\n")


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("qualification assertions must remain enabled")
    parser = argparse.ArgumentParser(description=__doc__)
    for option in ("compiler", "rust-bin", "evidence"):
        parser.add_argument("--" + option, required=True, type=Path)
    parser.add_argument("--compiler-sha256", required=True)
    parser.add_argument("--timestamp-layout-witness", action="store_true")
    replay(parser.parse_args())
