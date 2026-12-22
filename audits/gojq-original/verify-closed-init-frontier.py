#!/usr/bin/env python3
"""Keep an independent closed-init frontier for the unchanged GoJQ command."""

import json
import os
from pathlib import Path
import re
import runpy
import shlex
import shutil
import stat

BRANCH = "coverage/gojq-integrated-closed-init"
QUERY = ".foo"
INPUT = b'{"foo":128}\n'
WANT = b"128\n"
CASES = (("command", "./cmd/gojq", "omit"), ("cli-suite", "./cli", "unit-examples"))


def native_oracle(run, binary, work, direct, success):
    out, err = success(run("go-closed-init-command-foo", [binary, "-c", "-L", work / "empty-modules", QUERY],
                           cwd=work / "job", runner=direct, input_bytes=INPUT, timeout=15,
                           limit=16 * 1024, measure_rss=True), "native GoJQ .foo")
    assert out == WANT and not err


def exact_link(dep, binary, crate, frozen, required, helper, sha):
    assert dep.resolve(strict=True) == dep
    fd = os.open(dep.parent, helper["DIR_FLAGS"])
    try:
        raw = helper["regular"](fd, dep.name, os.stat(dep.name, dir_fd=fd, follow_symlinks=False))
    finally:
        os.close(fd)
    prefix = str(binary) + ": "
    [rule] = [line[len(prefix):] for line in raw.decode().replace("\\\n", " ").splitlines()
              if line.startswith(prefix)]
    linked = {}
    for token in shlex.split(rule):
        item = Path(token)
        assert item.suffix == ".rs"
        leaf = Path(os.path.normpath(item if item.is_absolute() else crate / item))
        key = leaf.relative_to(crate).as_posix()
        assert key in frozen and leaf.resolve(strict=True) == leaf and leaf.read_bytes() == frozen[key]
        linked[key] = sha(frozen[key])
    assert required <= set(linked)
    return raw, linked


def compile_operational(run, output, work, job, evidence, direct, rust_bin, original, expected, api):
    helper = runpy.run_path(str(Path(__file__).with_name("verify-raw-base64.py")))
    snap, restore = helper["snapshot"], helper["restore"]
    record, put, sha, digest, success = (api[k] for k in ("record", "put", "sha", "digest", "success"))
    frozen = snap(output)
    assert frozen["Cargo.toml"] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    m = json.loads(frozen["go2rust-manifest.json"])
    assert m["schema"] == "go2rust-manifest/v1" and not m.get("test_only_packages")
    rows = [r for r in m["files"] if r["role"] == "production" and r["package"] in
            {"github.com/itchyny/gojq", "github.com/itchyny/gojq/cli", "github.com/itchyny/gojq/cmd/gojq"}]
    assert {r["go"] for r in rows} == expected and len({r["rust"] for r in rows}) == len(rows) == len(expected)
    assert {r["package"] for r in rows} == {"github.com/itchyny/gojq", "github.com/itchyny/gojq/cli",
                                             "github.com/itchyny/gojq/cmd/gojq"}
    for r in rows:
        assert r["rust"].startswith("src/ported/") and r["rust"] in frozen
        assert original[r["go"]]["sha256"] == r["sha256"]
    [leaf] = [r["rust"] for r in rows if r["go"] == "cmd/gojq/main.go"]
    entry = frozen["src/main.rs"].decode()
    tag = "p_" + sha(b"github.com/itchyny/gojq/cmd/gojq")[:16]
    group = "src/groups/" + tag + "/mod.rs"
    assert entry.count(f'#[path="groups/{tag}/mod.rs"] pub mod {tag};') == 1
    assert entry.count("__rg_init_closed_package();") == 1 and f"crate::{tag}::g_main();" in entry
    assert leaf.removeprefix("src/").encode() in frozen[group] and b"g_main" in frozen[group]
    assert b"pub fn g_main(" in frozen[leaf]
    archive = evidence / "closed-init-command-generated"
    restore(archive, frozen)
    record(evidence, "closed-init-command-generated.json",
           {name: sha(content) for name, content in sorted(frozen.items())})
    shutil.rmtree(output)

    tools = work / "closed-init-tools"
    tools.mkdir(mode=0o700)
    for name in ("cargo", "rustc", "rustdoc"):
        tool = (rust_bin / name)
        assert tool.resolve(strict=True) == tool and tool.is_file() and not tool.is_symlink()
        assert os.access(tool, os.X_OK)
        (tools / name).symlink_to(tool)
    for name in ("cc", "gcc", "ld", "as", "ar"):
        tool = Path(shutil.which(name)).resolve(strict=True)
        (tools / name).symlink_to(tool)
    assert shutil.which("go", path=str(tools)) is None
    rust = direct | dict(PATH=str(tools), RUSTC=str(tools / "rustc"), RUSTDOC=str(tools / "rustdoc"),
                         CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="2", CARGO_INCREMENTAL="0")
    for name in ("rustc", "cargo"):
        version, err = success(run("closed-init-" + name + "-version", [tools / name, "--version"],
                                   cwd=work, runner=rust), name)
        assert version.startswith((name + " 1.93.1 ").encode()) and not err

    result = {}
    required = {"src/main.rs", group, *(r["rust"] for r in rows)}
    for mode in ("debug", "release"):
        crate, target, home = (work / ("closed-init-" + mode + suffix)
                               for suffix in ("-crate", "-target", "-cargo"))
        restore(crate, frozen)
        home.mkdir(mode=0o700)
        assert not os.path.lexists(target) and snap(archive) == frozen
        try:
            flags = ["--release"] if mode == "release" else []
            success(run("closed-init-" + mode + "-build",
                        [tools / "cargo", "build", "--offline", "--locked", *flags],
                        cwd=crate, runner=rust | dict(CARGO_HOME=str(home), CARGO_TARGET_DIR=str(target)),
                        timeout=120, limit=512 * 1024, measure_rss=True), "Rust build " + mode)
            binary = target / mode / "go2rust-output"
            assert binary.resolve(strict=True) == binary and stat.S_ISREG(binary.lstat().st_mode)
            dep, linked = exact_link(binary.with_suffix(".d"), binary, crate, frozen, required, helper, sha)
            put(evidence, "closed-init-" + mode + ".rustc-dep-info", dep)
            out, err = success(run("closed-init-" + mode + "-foo",
                                   [binary, "-c", "-L", work / "empty-modules", QUERY],
                                   cwd=job, runner=direct, input_bytes=INPUT, timeout=15,
                                   limit=16 * 1024, measure_rss=True), "Rust GoJQ .foo " + mode)
            assert out == WANT and not err
            result[mode] = {"binary_sha256": digest(binary), "dependency_file_sha256": sha(dep),
                            "linked_sources": linked, "stdout_sha256": sha(out), "exit_status": 0}
            record(evidence, "closed-init-" + mode + "-foo-proof.json", result[mode])
        finally:
            assert snap(crate) == snap(archive) == frozen
    return result


def frontier(run, compiler, donor, work, evidence, direct, rust_bin, original, expected, api):
    attempts, state, results = {}, {"complete_original_rust_cli_suite": False,
                                   "scope": "actual unchanged GoJQ explicit closed init plus optional .foo runtime"}, {}
    state["attempts"] = attempts
    try:
        for label, selector, selection in CASES:
            output = work / ("closed-init-" + label + "-rust")
            assert not os.path.lexists(output)
            rc, out, err = run("translate-closed-init-" + label, [
                compiler, "translate", "--source", donor, "--package", selector, "--tests", selection,
                "--rust-layout", "legacy", "--postprocess", "none", "--closed-package-init", "--out", output,
            ], timeout=120, limit=512 * 1024, measure_rss=True)
            assert rc in (0, 2), (label, rc)
            if rc:
                assert not out and err and not os.path.lexists(output)
            else:
                assert output.is_dir() and not output.is_symlink()
                results[label] = output
            attempts[label] = {"selector": selector, "test_mode": selection,
                               "verified_flag": "--closed-package-init", "exit_status": rc,
                               "state": "actual-compiler-refusal" if rc else "emitted",
                               "first_diagnostic": err.decode(errors="replace").splitlines()[:1]}
        if "command" in results:
            state["command_foo_debug_and_release"] = compile_operational(
                run, results["command"], work, work / "job", evidence, direct, rust_bin, original, expected, api)
    finally:
        api["record"](evidence, "closed-init-frontier.json", state)
    return state
