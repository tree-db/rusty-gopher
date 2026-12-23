#!/usr/bin/env python3
"""Direct Go/Rust witnesses for raw Base64 and syntax errors, not a Rust GoJQ test."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shlex
import shutil
import stat
import tempfile

HELPERS = runpy.run_path(str(Path(__file__).with_name("verify-baseline.py")))
command = HELPERS["command"]
record = HELPERS["record"]
put = HELPERS["put"]
digest = HELPERS["digest"]
sha = HELPERS["sha"]

INPUT_SHA = "5823d02d95b19af86524c56c70998e9915af332562cfd35b8aea4e126ceae4a0"
VALID_OUTPUT_SHA = "ea9a0aac72dc3618b397d6c9faece7fe0d97b66379c1ce3562bf3b58c0fd5f64"
VALID_ROWS = 19
ORIGINAL_FORMAT_ERROR = "TestCliRun/format_strings_@base64d_error"
ORIGINAL_YAML_BLOB = "e05fdc6159eb8ff28cb203e0ec2a72228fc2b6cc"
FORMAT_ERROR_STDOUT = (
    b"gojq-format-syntax 0 0 false true\n"
    b"illegal base64 data at input byte 0\n"
    b"complete-prefix 3 3 false true\n"
    b"illegal base64 data at input byte 4\n"
    b"102\n"
    b"111\n"
    b"111\n"
    b"no-padding 0 2 false true\n"
    b"illegal base64 data at input byte 2\n"
    b"0\n"
    b"0\n"
    b"one-sextet-with-newlines 0 2 false true\n"
    b"illegal base64 data at input byte 2\n"
    b"0\n"
    b"0\n"
)
GO_SOURCE_SHA = "e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc"
NOTICE_SHA = {"LICENSE-Go": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
              "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"}
DIR_FLAGS = os.O_RDONLY | os.O_NOFOLLOW | os.O_DIRECTORY
FILE_FLAGS = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
LEAF_LIMIT = 512 * 1024

if not __debug__:
    raise SystemExit("base64 witness requires assertions")


def regular(fd, name, first):
    assert stat.S_ISREG(first.st_mode) and first.st_nlink == 1 and first.st_size <= LEAF_LIMIT, name
    with os.fdopen(os.open(name, FILE_FLAGS, dir_fd=fd), "rb") as stream:
        live = os.fstat(stream.fileno())
        tag = lambda s: (s.st_dev, s.st_ino, s.st_mode, s.st_nlink, s.st_size, s.st_mtime_ns)
        assert tag(live) == tag(first), name
        raw = stream.read(LEAF_LIMIT + 1)
        assert len(raw) == first.st_size and tag(os.fstat(stream.fileno())) == tag(first), name
    return raw


def snapshot(root, *, path_policy=None):
    # An internal replay can supply a closed alternate layout. None from
    # its policy preserves the ordinary no-special-components rule below.
    values = {}

    def walk(fd, parts):
        names = sorted(os.listdir(fd))
        assert names and len(names) <= 120 and len(parts) <= 6
        for name in names:
            assert name not in (".", "..")
            entry = (*parts, name)
            rel = "/".join(entry)
            first = os.stat(name, dir_fd=fd, follow_symlinks=False)
            directory = stat.S_ISDIR(first.st_mode)
            admitted = path_policy(entry, directory) if path_policy is not None else None
            if admitted is not None:
                assert admitted is True, rel
            else:
                assert re.fullmatch(r"[A-Za-z0-9_.-]+", name), rel
                if directory:
                    assert parts or name == "src"
                elif parts:
                    assert parts[0] == "src" and name.endswith(".rs")
                else:
                    assert name in {"Cargo.toml", "Cargo.lock", "LICENSE-Go", "PATENTS-Go"} or \
                        name.startswith("go2rust-") and name.endswith(".json")
            if directory:
                child = os.open(name, DIR_FLAGS, dir_fd=fd)
                try:
                    live = os.fstat(child)
                    assert (live.st_dev, live.st_ino) == (first.st_dev, first.st_ino)
                    walk(child, entry)
                finally:
                    os.close(child)
                continue
            assert len(values) < 100
            values[rel] = regular(fd, name, first)

    fd = os.open(root, DIR_FLAGS)
    try:
        walk(fd, ())
    finally:
        os.close(fd)
    assert 0 < sum(len(v) for v in values.values()) <= 2 * 1024 * 1024
    return values


def restore(root, values, *, path_policy=None):
    root.mkdir(mode=0o700)
    for name, raw in sorted(values.items()):
        leaf = root / name
        leaf.parent.mkdir(parents=True, exist_ok=True)
        put(root, name, raw)
    assert snapshot(root, path_policy=path_policy) == values


def link_map(dep, exe, clone, mapped, frozen):
    fd = os.open(dep.parent, DIR_FLAGS)
    try:
        first = os.stat(dep.name, dir_fd=fd, follow_symlinks=False)
        raw = regular(fd, dep.name, first)
    finally:
        os.close(fd)
    lines = raw.decode().replace("\\\n", " ").splitlines()
    rules = [line.removeprefix(str(exe) + ": ") for line in lines if line.startswith(str(exe) + ": ")]
    assert len(rules) == 1 and rules[0]
    linked = {}
    for token in shlex.split(rules[0]):
        path = Path(token)
        leaf = Path(os.path.normpath(path if path.is_absolute() else clone / path))
        key = leaf.relative_to(clone).as_posix()
        assert key.startswith("src/") and key.endswith(".rs") and key in frozen
        assert leaf.resolve(strict=True) == leaf and digest(leaf) == sha(frozen[key])
        linked[key] = sha(frozen[key])
    assert mapped in linked and "src/main.rs" in linked and "src/go_base64.rs" in linked
    return raw, linked


def qualify(args):
    compiler = args.compiler.resolve(strict=True)
    base = json.loads(args.baseline.read_bytes())
    out = args.evidence.absolute()
    out.mkdir(mode=0o700)
    out = out.resolve(strict=True)
    state = {"scope": "authored valid and bounded format-error raw Base64; no Rust GoJQ or full stock package claim",
             "compiler_commit": base["compiler_commit"], "compiler_tree": base["compiler_tree"],
             "compiler_sha256": digest(compiler), "phase": "provenance"}
    try:
        phase = base["phase"]
        assert phase in {"baseline-complete-not-Rust-qualified", "exact-heap-command-typed-owner-frontier"}
        assert base["compiler_sha256"] == state["compiler_sha256"] == args.compiler_sha256
        if os.environ.get("GITHUB_ACTIONS") == "true":
            assert os.environ["GITHUB_SHA"] == base["compiler_commit"]
        tracked = json.loads((args.baseline.parent / "upstream-tracked.json").read_bytes())
        assert base["donor_commit"] == HELPERS["DONOR"] and base["donor_tree"] == HELPERS["TREE"]
        assert tracked["cli/test.yaml"]["git_blob"] == ORIGINAL_YAML_BLOB
        if phase == "exact-heap-command-typed-owner-frontier":
            assert base["milestone_runtime_qualified"] is False
            suite = base["native_original_cli"]
            assert suite["complete_cli_suite"] is True and suite["children"] == 816
            assert set(suite["roots"]) == HELPERS["ROOTS"] and len(suite["roots"]) == 3
            native_roots = HELPERS["read_bounded_receipt"](
                args.baseline.parent / "native-cli-suite" / "native-original-cli.json",
                suite["receipt_sha256"], 256 * 1024)
            assert all(native_roots[key] == base[key] for key in (
                "compiler_commit", "compiler_tree", "compiler_sha256", "donor_commit", "donor_tree"))
            assert native_roots["complete_cli_suite"] is True and sorted(native_roots["roots"]) == suite["roots"]
            assert len(set(native_roots["authentic_children_run_and_pass"])) == len(
                native_roots["authentic_children_run_and_pass"]) == 816
        else:
            native_roots = json.loads((args.baseline.parent / "native-original-cli.json").read_bytes())
        assert native_roots["authentic_children_run_and_pass"].count(ORIGINAL_FORMAT_ERROR) == 1
        state["upstream_format_error_root"] = {
            "name": ORIGINAL_FORMAT_ERROR, "yaml_blob": ORIGINAL_YAML_BLOB,
            "scoped_native_go_only": True,
        }
        source = Path(__file__).with_name("raw-base64-positive.go.txt").read_bytes()
        assert sha(source) == INPUT_SHA
        put(out, "authored-main.go.txt", source)
        mod = b"module example.invalid/rawbase64witness\n\ngo 1.23\n"
        put(out, "authored-go.mod.txt", mod)
        with tempfile.TemporaryDirectory(prefix="rg-raw-base64-") as tmp:
            work = Path(tmp).resolve()
            for name in ("source", "direct", "home", "tmp", "go-cache", "go-modcache", "tools"):
                (work / name).mkdir(mode=0o700)
            native_src = work / "source"
            put(native_src, "go.mod", mod)
            put(native_src, "main.go", source)
            native = work / "go-native"
            generated = work / "generated"
            std = dict(HOME=str(work / "home"), TMPDIR=str(work / "tmp"),
                       LC_ALL="C", TZ="UTC")
            go = std | dict(PATH=os.environ["PATH"], GOENV="off", GOTOOLCHAIN="local", GOWORK="off",
                            GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                            GOFLAGS="", GOEXPERIMENT="", GOPROXY="off", GOSUMDB="off",
                            GOVCS="*:off", GOTELEMETRY="off", GOMAXPROCS="2",
                            GOCACHE=str(work / "go-cache"), GOMODCACHE=str(work / "go-modcache"))

            def run(label, argv, cwd, env, timeout=90, want_clean=False):
                status, stdout, stderr = command(label, argv, cwd, env, work, out,
                                                 limit=LEAF_LIMIT, timeout=timeout)
                assert status == 0, (label, status)
                if want_clean:
                    assert stderr == b"", label
                return stdout

            state["phase"] = "native-authored-oracle"
            run("go-build", ["go", "build", "-p=2", "-mod=readonly", "-trimpath", "-buildvcs=false",
                             "-o", native, "."], native_src, go)
            actual = run("go", [native], work / "direct", std | {"PATH": ""}, timeout=15, want_clean=True)
            rows = actual.splitlines(keepends=True)
            assert sha(b"".join(rows[:VALID_ROWS])) == VALID_OUTPUT_SHA
            assert b"".join(rows[VALID_ROWS:]) == FORMAT_ERROR_STDOUT
            state["witness_rows"] = {"unchanged_valid": VALID_ROWS,
                                     "bounded_format_error": len(rows) - VALID_ROWS}
            state["native_binary_sha256"] = digest(native)
            native.unlink()

            state["phase"] = "translate-authored-witness"
            run("translate", [compiler, "translate", "--source", native_src, "--package", ".", "--tests", "omit",
                              "--rust-layout", "legacy", "--postprocess", "none", "--out", generated],
                native_src, go)
            assert (native_src / "main.go").read_bytes() == source
            assert (native_src / "go.mod").read_bytes() == mod
            frozen = snapshot(generated)
            archive = out / "generated"
            restore(archive, frozen)
            record(out, "generated-files.json", {k: sha(v) for k, v in frozen.items()})
            mapping = json.loads(frozen["go2rust-manifest.json"])
            assert mapping["schema"] == "go2rust-manifest/v1"
            rows = mapping["files"]
            assert len(rows) == 1 and rows[0]["go"] == "main.go" and rows[0]["sha256"] == INPUT_SHA
            assert rows[0]["role"] == "production"
            mapped = rows[0]["rust"]
            assert mapped == "src/ported/main.rs" and mapped in frozen
            stamp = json.loads(frozen["go2rust-base64-profile.json"])
            assert stamp["go_source"] == "encoding/base64/base64.go" and stamp["go_source_sha256"] == GO_SOURCE_SHA
            assert set(stamp["calls"]) == {"EncodeToString", "RawStdEncoding.DecodeString"}
            assert stamp["constants"] == ["StdPadding"]
            assert all(sha(frozen[k]) == v for k, v in NOTICE_SHA.items())
            assert b"decode_raw_standard(" in frozen[mapped]
            assert b"pub(crate) fn decode_raw_standard(" in frozen["src/go_base64.rs"]
            shutil.rmtree(native_src)
            shutil.rmtree(generated)

            tools = work / "tools"
            for name in ("cargo", "rustc", "rustdoc"):
                tool = (args.rust_bin / name).resolve(strict=True)
                assert tool.is_file() and os.access(tool, os.X_OK)
                (tools / name).symlink_to(tool)
            for name in ("cc", "gcc", "ld", "as", "ar"):
                tool = shutil.which(name)
                assert tool and Path(tool).is_file()
                (tools / name).symlink_to(Path(tool).resolve(strict=True))
            assert shutil.which("go", path=str(tools)) is None
            rust = std | dict(PATH=str(tools), RUSTC=str(tools / "rustc"), RUSTDOC=str(tools / "rustdoc"),
                              CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0")
            assert run("rustc-version", [tools / "rustc", "--version"], work, rust,
                       want_clean=True).startswith(b"rustc 1.93.1 ")
            assert run("cargo-version", [tools / "cargo", "--version"], work, rust,
                       want_clean=True).startswith(b"cargo 1.93.1 ")
            per_mode = {}
            for mode in ("debug", "release"):
                state["phase"] = mode
                clone, target, cargo_home = (work / (mode + suffix) for suffix in ("-crate", "-target", "-cargo"))
                restore(clone, frozen)
                cargo_home.mkdir(mode=0o700)
                assert snapshot(archive) == frozen and not native_src.exists() and not native.exists()
                mode_env = rust | dict(CARGO_HOME=str(cargo_home), CARGO_TARGET_DIR=str(target))
                flags = [] if mode == "debug" else ["--release"]
                run(mode + "-build", [tools / "cargo", "build", "--offline", "--locked", *flags],
                    clone, mode_env, timeout=100)
                assert snapshot(clone) == snapshot(archive) == frozen
                binary = target / mode / "go2rust-output"
                assert binary.resolve(strict=True) == binary and binary.is_file()
                dep, linked = link_map(binary.with_suffix(".d"), binary, clone, mapped, frozen)
                put(out, mode + ".d", dep)
                per_mode[mode] = {"linked_sources": linked, "binary_sha256": digest(binary)}
                result = run(mode, [binary], work / "direct", std | {"PATH": ""}, timeout=15, want_clean=True)
                assert result == actual
                assert snapshot(clone) == snapshot(archive) == frozen
            state["proof"] = per_mode
            state["stdout_sha256"] = sha(actual)
        assert digest(compiler) == state["compiler_sha256"]
        state["phase"] = "authored-raw-base64-native-and-go-free-rust-complete"
        print(json.dumps(state, sort_keys=True))
    finally:
        record(out, "status.json", state)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--compiler", type=Path, required=True)
    p.add_argument("--compiler-sha256", required=True)
    p.add_argument("--baseline", type=Path, required=True)
    p.add_argument("--rust-bin", type=Path, required=True)
    p.add_argument("--evidence", type=Path, required=True)
    qualify(p.parse_args())


if __name__ == "__main__":
    main()
