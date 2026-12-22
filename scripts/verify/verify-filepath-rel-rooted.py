#!/usr/bin/env python3
"""Positive-only qualification for guarded Rel: original File Paths and live rooted paths."""
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import sys
import tempfile
import time

HERE = Path(__file__).resolve().parent
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
ORIGINAL = "examples/file-paths/file-paths.go"
BLOB = "c001dfd54b3a2eb82fe85f0767d53c1c0e94a818"
ORIGINAL_SHA = "c36d61ae8a805c0c36f3c41f0d68e4f03128a026b0f74de5751d9d162f13bd7b"
NOTICE_SHA = "951d2f5d25baa1589afe03d91a989fc8662ca17508a2cec833483c36d7e01236"
WITNESS_SHA = "2bd7183b67f85dced141b8b0475d6446ec626b93405a11b7739ed2017c3dc831"
WITNESS = """package main

import (
	"fmt"
	fp "path/filepath"
)

func relative(base, target string) string {
	out, err := fp.Rel(fp.Join("", "/", base), fp.Dir(fp.Join("/", target, "original.txt")))
	if err != nil {
		panic(err)
	}
	return out
}

func main() {
	fmt.Println(relative("project/a", "project/b"))
	fmt.Println(relative("", "a/file"))
	fmt.Println(relative("space dir", "nested/../space dir/next"))
	fmt.Println(relative("garden/雪", "garden/雪"))
}
""".encode("utf-8")
WITNESS_STDOUT = b"../b\na/file\nnext\n.\n"
# The hosted 270s timeout is a backstop, not the build-group owner.
REPLAY_BUDGET_SECONDS = 240
SMOKE_BUDGET_SECONDS = 60


def check(ok, message):
    if not ok:
        raise SystemExit(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def write_json(path, data):
    path.write_text(json.dumps(data, sort_keys=True, indent=2) + "\n", encoding="ascii")


def entry(frozen, filename, source, module, is_original):
    leaf = Path("src", "ported", filename.removesuffix(".go")+".rs")
    root = Path("src/main.rs")
    package = "p_" + sha(module.encode("ascii"))[:16]
    group = Path("src", "groups", package, "mod.rs")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    check(manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("not_selected") and
          not manifest.get("test_only_packages") and manifest["files"] == [
              {"go": filename, "rust": leaf.as_posix(), "package": module,
               "role": "production", "sha256": sha(source)},
          ], "not the one physical counterpart for the unchanged input of this run")
    lowered = frozen[leaf.parts]
    receipt = json.loads(frozen[("go2rust-lexical-filepath.json",)])
    check(receipt["profile"] == "go1.26.3-linux-amd64-v1" and
          receipt["constant_rel_nil_error_guards"] == (2 if is_original else 0) and
          receipt.get("rooted_rel_nil_error_guards", 0) == (0 if is_original else 1) and
          ("rooted_rel_nil_error_guards" not in receipt if is_original else True),
          "wrong constant or rooted Rel admission proof")
    check(lowered.count(b"crate::go_lexical_paths::rel(") == (2 if is_original else 1) and
          lowered.count(b"proved nil error after constant Linux filepath.Rel") == (2 if is_original else 0) and
          lowered.count(b"proved nil error after Linux filepath.Rel of two rooted paths") ==
          (0 if is_original else 1), "not the actual emitted guarded call")
    if not is_original:
        check(lowered.count(b"crate::go_lexical_paths::join(") == 2 and
              lowered.count(b"crate::go_lexical_paths::dir(") == 1 and
              b"g_base" in lowered and b"g_target" in lowered,
              "expected the computed paths from ordinary runtime parameters")
    leaf_module = "f_" + sha(filename.encode("ascii"))[:16]
    exports = "g_main" if is_original else "g_relative,g_main"
    expected_group = (
        f'#[path="../../ported/{leaf.name}"] mod {leaf_module};\n'
        f"pub use {leaf_module}::{{{exports}}};\n"
    )
    check(frozen[group.parts] == expected_group.encode("ascii") and
          lowered.count(b"\npub fn g_main()") == 1,
          "active group must import the mapped leaf and re-export its g_main unconditionally")

    header = ("#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
              "non_upper_case_globals, unreachable_code)]")
    root_lines = frozen[root.parts].decode("ascii").splitlines()
    module = f'#[path="groups/{package}/mod.rs"] pub mod {package};'
    dispatch = f"fn main() {{ crate::{package}::g_main(); }}"
    check(root_lines and root_lines[0] == header and
          root_lines.count(module) == root_lines.count(dispatch) == 1 and
          root_lines.index(module) < root_lines.index(dispatch),
          "Cargo root must execute the exact unconditionally linked package entry")
    runtime_paths = {
        "pub mod go_string;": Path("src/go_string.rs"),
        "mod go_lexical_paths;": Path("src/go_lexical_paths.rs"),
        "pub mod go_error;": Path("src/go_error.rs"),
    }
    required = {"pub mod go_string;", "mod go_lexical_paths;"}
    if is_original:
        # The original also exercises the separate stock filepath.Base adapter.
        runtime_paths["mod go_fixtures;"] = Path("src/go_fixtures.rs")
        required.add("mod go_fixtures;")
    runtime_lines = [line for line in root_lines[1:] if line not in (module, dispatch)]
    check(len(runtime_lines) == len(set(runtime_lines)) and
          required <= set(runtime_lines) <= runtime_paths.keys(),
          "unexpected runtime or conditional/alternate declaration in Cargo root")
    return root, group, leaf, *(runtime_paths[line] for line in runtime_lines)


def replay(base, out, filename, source, expected, is_original, cli, cli_sha, tools, go_env, helpers, *, smoke=False):
    check(not smoke or not is_original, "required smoke uses only the authored control")
    bounded, shared, link = helpers
    label, go, rust, cargo, linker, empty = tools
    base.mkdir(mode=0o700)
    out.mkdir(mode=0o700)
    module = "example.invalid/lexical-path-proof/"+label
    go_dir, runtime = base / "go-input", base / "run"
    go_dir.mkdir(mode=0o700)
    runtime.mkdir(mode=0o700)
    mod = f"module {module}\n\ngo 1.26.3\n".encode("ascii")
    (go_dir / "go.mod").write_bytes(mod)
    (go_dir / filename).write_bytes(source)
    (out / (filename+".source")).write_bytes(source)
    sample = {"HOME": str(base), "TMPDIR": str(base), "PATH": str(empty), "LC_ALL": "C.UTF-8"}
    before, live, archive = base / "go-command", base / "emitted", out / "generated"

    def actual(tag, binary):
        run = bounded(tag, [binary], runtime, sample, out, 10, stdout_limit=1024)
        check(run.stdout == expected and not run.stderr, tag+": raw behavior differs")
        return {"status": run.returncode, "stdout_sha256": sha(run.stdout), "stderr_sha256": sha(run.stderr)}

    result = {}
    if not smoke:
        bounded("go-build", [go, "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", before, "."],
                go_dir, go_env, out, 120)
        result["go"] = actual("go", before)
    bounded("translate", [cli, "translate", "--source", go_dir, "--package", ".", "--tests", "omit",
                          "--rust-layout", "legacy", "--postprocess", "none", "--out", live],
            base, go_env, out, 120)
    check((go_dir / filename).read_bytes() == source and (go_dir / "go.mod").read_bytes() == mod and
          sha(cli.read_bytes()) == cli_sha, "source or compiler changed during proof")
    read, freeze = shared["read_project"], shared["archive_project"]
    frozen = read(live)
    check(0 < len(frozen) <= 24 and sum(map(len, frozen.values())) <= 2 * 1024 * 1024 and
          all(all(re.fullmatch(r"[a-zA-Z0-9_-]+(?:\.[a-zA-Z0-9_-]+)*", name) for name in parts)
              for parts in frozen), "unbounded generated project")
    freeze(archive, frozen)
    check(read(archive) == frozen, "archived bytes differ")
    write_json(out / "snapshot.json", shared["snapshot_manifest"](frozen))
    chain = entry(frozen, filename, source, module, is_original)
    shutil.rmtree(go_dir)
    shutil.rmtree(live)
    if not smoke:
        before.unlink()
    for profile in (("debug",) if smoke else ("debug", "release")):
        crate, target, cache = (base / (profile + suffix) for suffix in ("-crate", "-target", "-cargo"))
        freeze(crate, frozen)
        check(read(crate) == read(archive) == frozen, "fresh frozen Rust inputs differ")
        build_env = dict(sample, PATH=str(linker), RUSTC=str(rust), CARGO_HOME=str(cache),
                         CARGO_TARGET_DIR=str(target), CARGO_NET_OFFLINE="true",
                         CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0")
        opt = ["--release"] if profile == "release" else []
        try:
            build = bounded(profile+"-build", [cargo, "build", "--offline", "--locked", "--message-format=json",
                                              "--bin", "go2rust-output", *opt],
                            crate, build_env, out, 120, stdout_limit=2*1024*1024)
            prior = link(build.stdout, profile, target, crate, frozen, chain, shared["regular_dep_info"])
            exe, dep = shared["exact_binary"](build.stdout, profile, target, crate, frozen,
                                             chain, False, required_runtime=())
            check(prior == (exe, dep), "linked physical mapped output changed")
            (out / (profile+".rustc-dep-info")).write_bytes(dep)
            result[profile] = actual(profile, exe)
        finally:
            check(read(crate) == read(archive) == frozen, "frozen Rust inputs changed")
    if not smoke:
        check(result["go"] == result["debug"] == result["release"], "Go and Rust differ")
    write_json(out / "receipt.json", {"profiles": result, "linked_sources": [p.as_posix() for p in chain]})


def replay_budget(run, deadline, *, clock=time.monotonic):
    """Leave cleanup and raw-receipt time before the outer hosted watchdog."""
    def bounded(name, args, directory, env, receipt, timeout, **limits):
        left = deadline - clock()
        if left <= 0:
            for stream in ("stdout", "stderr"):
                (receipt / (name + "." + stream)).write_bytes(b"")
            (receipt / (name + ".status")).write_text("124\n", encoding="ascii")
            raise SystemExit(f"{name}: shared replay deadline exhausted before launch")
        return run(name, args, directory, env, receipt, min(timeout, left), **limits)
    return bounded


def main():
    check(__debug__ and len(sys.argv) == 5,
          "usage: verify-filepath-rel-rooted.py COMPILER COMPILER_SHA256 (PINNED_GOBYEXAMPLE | --smoke) FRESH_OUTPUT")
    cli, cli_sha = Path(sys.argv[1]).resolve(strict=True), sys.argv[2]
    smoke = sys.argv[3] == "--smoke"
    budget = SMOKE_BUDGET_SECONDS if smoke else REPLAY_BUDGET_SECONDS
    deadline = time.monotonic() + budget
    out = Path(sys.argv[4]).absolute()
    out.mkdir(mode=0o700)
    proof = runpy.run_path(str(HERE / "verify-gbe-tcp-line-original.py"))
    bounded = replay_budget(proof["run"], deadline)

    def git(directory, *args):
        left = deadline - time.monotonic()
        check(left > 0, "shared replay deadline exhausted before Git provenance check")
        return subprocess.check_output(
            ["git", "--no-replace-objects", "-C", str(directory), *args],
            timeout=min(10, left), env=dict(os.environ, GIT_NO_LAZY_FETCH="1"))

    shared = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))
    link = runpy.run_path(str(HERE / "verify-json-v2-record-decode.py"))["preflight_link_inputs"]
    commit, tree = (git(HERE, "rev-parse", "--verify", r).strip().decode("ascii") for r in ("HEAD", "HEAD^{tree}"))
    check(not os.environ.get("GITHUB_SHA") or os.environ["GITHUB_SHA"] == commit, "wrong hosted synthetic commit")
    check(sha(cli.read_bytes()) == cli_sha and sha(WITNESS) == WITNESS_SHA, "compiler or separate witness differs")
    provenance = {"compiler_commit": commit, "compiler_tree": tree, "compiler_sha256": cli_sha,
                  "witness_sha256": WITNESS_SHA, "new_tutorial_credit": False, "replay_budget_seconds": budget}
    cases = [("authored", "rooted-rel.go", WITNESS, WITNESS_STDOUT)]
    if smoke:
        provenance["scope"] = "required authored runtime-rooted Rel smoke (Rust debug only)"
    else:
        upstream = Path(sys.argv[3]).resolve(strict=True)
        check(git(upstream, "rev-parse", "--verify", "HEAD").strip() == PIN.encode("ascii") and
              git(upstream, "rev-parse", "--verify", PIN+":"+ORIGINAL).strip() == BLOB.encode("ascii"),
              "wrong upstream source identity")
        original, notice = (git(upstream, "show", PIN+":"+p) for p in (ORIGINAL, "README.md"))
        check(len(original) == 1859 and sha(original) == ORIGINAL_SHA and sha(notice) == NOTICE_SHA,
              "original source or license notice differs")
        (out / "upstream-README.md").write_bytes(notice)
        (out / "ATTRIBUTION.txt").write_text(
            f"Unchanged Go by Example File Paths, Mark McGranaghan, CC BY 3.0 Unported.\n"
            f"https://github.com/mmcgrana/gobyexample/blob/{PIN}/{ORIGINAL}\n"
            "https://creativecommons.org/licenses/by/3.0/\n", encoding="ascii")
        provenance.update(scope="unchanged File Paths regression and separate authored runtime-rooted Rel",
                          original_path=ORIGINAL, original_commit=PIN, original_blob=BLOB,
                          original_sha256=ORIGINAL_SHA, notice_sha256=NOTICE_SHA)
        old = runpy.run_path(str(HERE / "verify-lexical-filepaths.py"))
        cases.insert(0, ("original", "file-paths.go", original, old["EXPECTED"]))
    write_json(out / "provenance.json", provenance)
    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOPROXY="off", GOSUMDB="off",
               CGO_ENABLED="0", GOTELEMETRY="off", GOMAXPROCS="2")
    for key in ("GOCACHEPROG", "GOCOMPILEDEBUG"):
        env.pop(key, None)
    go, rustup = (Path(shutil.which(n) or "").absolute() for n in ("go", "rustc"))
    check(go.is_file() and rustup.is_file(), "pinned toolchains must already be available")
    with tempfile.TemporaryDirectory(prefix="rg-rooted-filepath-") as tmp:
        work = Path(tmp).resolve(strict=True)
        empty, linker = work / "empty-path", work / "linker"
        empty.mkdir(mode=0o700)
        linker.mkdir(mode=0o700)
        check(bounded("go-version", [go, "version"], work, env, out, 15).stdout.strip() ==
              b"go version go1.26.3 linux/amd64", "wrong Go toolchain")
        root = Path(bounded("rust-sysroot", [rustup, "--print", "sysroot"], work,
                            dict(env, RUSTUP_AUTO_INSTALL="0"), out, 15).stdout.decode().strip())
        rust, cargo = root / "bin/rustc", root / "bin/cargo"
        for tool in (rust, cargo):
            check(bounded(tool.name+"-version", [tool, "--version"], work, env, out, 15).stdout.split()[1] ==
                  b"1.93.1", "wrong Rust toolchain")
        for name in ("cc", "gcc", "as", "ld"):
            found = shutil.which(name)
            check(found is not None, "missing trusted linker: "+name)
            (linker / name).symlink_to(Path(found).resolve(strict=True))
        for label, filename, raw, stdout in cases:
            replay(work / label, out / label, filename, raw, stdout, label == "original",
                   cli, cli_sha, (label, go, rust, cargo, linker, empty), env, (bounded, shared, link), smoke=smoke)
    if smoke:
        print("PASS: authored runtime-rooted Rel in freshly built Go-free Rust debug mode")
    else:
        print("PASS: original File Paths regression and separate live rooted Rel in Go-free Rust debug/release")


if __name__ == "__main__":
    main()
