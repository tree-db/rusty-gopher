#!/usr/bin/env python3
"""Replay the entire pinned, unchanged Go by Example JSON command.

ARGS: GO2RUST PINNED_GOBYEXAMPLE FRESH_OUTPUT
No input download, source projection, old refusal override, or CI invocation.
"""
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

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
ORIGINAL = "examples/json/json.go"
ORIGINAL_BLOB = "157de3b8c4f29d964c8b0ac2a11458af187d7e93"
ORIGINAL_SHA256 = "2fc7c85f636a5f22d5480a7bc36262db6891d56890ea257470a8789afdb460a7"
NOTICE_SHA256 = "951d2f5d25baa1589afe03d91a989fc8662ca17508a2cec833483c36d7e01236"
GO_LICENSES = {
    "LICENSE-Go": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
MODULE = "example.invalid/gbe-whole-json-v2"
MOD = ("module " + MODULE + "\n\ngo 1.26.3\n").encode("ascii")
DYNAMIC_MODULE = "example.invalid/json-v2-dynamic-only"
DYNAMIC_MOD = ("module " + DYNAMIC_MODULE + "\n\ngo 1.26.3\n").encode("ascii")
# Independently authored positive, never counted as an upstream tutorial.
DYNAMIC_SOURCE = """package main

import (
	json "encoding/json/v2"
	"fmt"
)

func main() {
	input := []byte(`{"z":[true,"café",null],"text":"6.1300","a":6.1300,"nil":null}`)
	var obj map[string]any
	if err := json.Unmarshal(input, &obj); err != nil {
		panic(err)
	}
	fmt.Println(obj)
	value := obj["a"].(float64)
	fmt.Println(value)
	items := obj["z"].([]any)
	fmt.Println(items[1].(string))
	fmt.Println(obj["text"].(string))
}
""".encode("utf-8")
DYNAMIC_SHA256 = "f23a3437f01c2456a025bc36aaf1fa2d5fa0edd4e4ef05e8c4263800be1c90c1"
DYNAMIC_STDOUT = ("map[a:6.13 nil:<nil> text:6.1300 z:[true café <nil>]]\n6.13\ncafé\n6.1300\n").encode("utf-8")
DYNAMIC_SCOPE = "authored dynamic-map-only"
MAP_A = b'{"apple":5,"lettuce":7}'
MAP_B = b'{"lettuce":7,"apple":5}'
UNORDERED = (5, 13)
EXPECTED = (
    b"true", b"1", b"2.34", b'"gopher"', b'["apple","peach","pear"]', MAP_A,
    b'{"Page":1,"Fruits":["apple","peach","pear"]}',
    b'{"page":1,"fruits":["apple","peach","pear"]}',
    b"map[num:6.13 strs:[a b]]", b"6.13", b"a", b"{1 [apple peach]}", b"apple",
    MAP_A, b"{1 [apple peach]}",
)
JSON_PROFILE = "go2rust-json-v2-buffer-profile.json"
FLOAT_PROFILE = "go2rust-go-shortest-float-profile.json"
REQUIRED_RUNTIME = {
    "go_io", "go_json_v2_buffer", "go_json_v2_decode", "go_map",
    "go_ptr", "go_slice", "go_string",
}
ALLOWED_RUNTIME = REQUIRED_RUNTIME | {"go_error", "go_std"}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def check(condition, explanation):
    if not condition:
        raise SystemExit(explanation)


def write_json(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + "\n", encoding="ascii")


def normalized(raw, mode, dynamic_only=False):
    if dynamic_only:
        check(raw == DYNAMIC_STDOUT, mode + ": exact dynamic-only stdout differs")
        return raw
    # Compare byte records, not parsed JSON or independently sorted stdout.
    # The encoded Go maps are the only two permitted order choices.
    check(len(raw) <= 512 and raw.endswith(b"\n"), mode + ": invalid stdout size or terminator")
    rows = raw[:-1].split(b"\n")
    check(len(rows) == len(EXPECTED), mode + ": expected 15 records")
    for i, got in enumerate(rows):
        if i in UNORDERED:
            check(got in (MAP_A, MAP_B), mode + ": unexpected encoded map at line " + str(i + 1))
            rows[i] = MAP_A
        else:
            check(got == EXPECTED[i], mode + ": stdout differs at line " + str(i + 1))
    return b"\n".join(rows) + b"\n"


def git_object(directory, revision, *args):
    return subprocess.check_output(
        ["git", "--no-replace-objects", "-C", str(directory), revision, *args], timeout=10,
    )


def exact_original(upstream):
    check(git_object(upstream, "rev-parse", "HEAD").decode().strip() == PIN, "upstream checkout differs")
    check(git_object(upstream, "rev-parse", PIN + ":" + ORIGINAL).decode().strip() == ORIGINAL_BLOB,
          "original Go Git blob differs")
    raw = git_object(upstream, "show", PIN + ":" + ORIGINAL)
    notice = git_object(upstream, "show", PIN + ":README.md")
    check(len(raw) == 3910 and sha(raw) == ORIGINAL_SHA256 and sha(notice) == NOTICE_SHA256,
          "original source or notice hash differs")
    return raw, notice


def bounded_snapshot(snapshot):
    # Capture only verifier-owned generated metadata and Rust source. This
    # does not accept an entry, an ABI, a dependency, or any runtime output.
    check(0 < len(snapshot) <= 32 and sum(len(raw) for raw in snapshot.values()) <= 2 * 1024 * 1024,
          "unbounded generated project")
    ordinary = {"Cargo.toml", "Cargo.lock", "rustfmt.toml", *GO_LICENSES}
    for parts, raw in snapshot.items():
        check(parts and len(raw) <= 1024 * 1024 and all(
            re.fullmatch(r"[a-zA-Z0-9_-]+(?:\.[a-zA-Z0-9_-]+)*", p) for p in parts),
            "generated path or file exceeds capture boundary")
        allowed = (parts[0] in ordinary or re.fullmatch(r"go2rust-[a-z0-9-]+\.json", parts[0])
                   if len(parts) == 1 else parts[0] == "src" and parts[-1].endswith(".rs"))
        check(allowed, "unexpected type in generated project capture")


def entry_chain(snapshot, dynamic_only=False):
    filename, module, source_sha = ("dynamic.go", DYNAMIC_MODULE, DYNAMIC_SHA256) if dynamic_only else (
        "json.go", MODULE, ORIGINAL_SHA256,
    )
    rust_name = filename.removesuffix(".go") + ".rs"
    mapped_path = "src/ported/" + rust_name
    check(snapshot[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                       b'edition = "2021"\npublish = false\n') and
          snapshot[("Cargo.lock",)] == (b'# Generated by go2rust.\nversion = 4\n\n[[package]]\n'
                                        b'name = "go2rust-output"\nversion = "0.0.0"\n'),
          "not the exact dependency-free generated command")
    mapping = json.loads(snapshot[("go2rust-manifest.json",)])
    check(mapping["schema"] == "go2rust-manifest/v1" and not mapping.get("not_selected") and
          not mapping.get("test_only_packages") and mapping["files"] == [
              {"go": filename, "rust": mapped_path, "package": module,
               "role": "production", "sha256": source_sha},
          ], "manifest does not map exactly the selected source")
    leaf = "f_" + sha(filename.encode("ascii"))[:16]
    package = "p_" + sha(module.encode("ascii"))[:16]
    root, mapped = Path("src/main.rs"), Path(mapped_path)
    group = Path("src/groups", package, "mod.rs")
    group_lines = snapshot[group.parts].decode("ascii").splitlines()
    check(group_lines and group_lines[0] == '#[path="../../ported/' + rust_name + '"] mod ' + leaf + ";",
          "legacy group does not load the physical original counterpart")
    exports = set()
    for line in group_lines[1:]:
        match = re.fullmatch(r"pub(?:\(crate\))? use " + leaf + r"::\{([A-Za-z0-9_,]+)\};", line)
        check(match is not None, "unexpected group declaration")
        exports.update(match[1].split(","))
    allowed_exports = {"g_main"} if dynamic_only else {"g_main", "g_response1", "g_response2"}
    check("g_main" in exports and exports <= allowed_exports,
          "unexpected package exports")

    lines = snapshot[root.parts].decode("ascii").splitlines()
    header = ("#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
              "non_upper_case_globals, unreachable_code)]")
    check(lines and lines[0] == header, "unexpected generated Rust crate entry")
    declarations = [line for line in lines[1:] if line]
    scaffold = {'#[path="groups/' + package + '/mod.rs"] pub mod ' + package + ";",
                "fn main() { crate::" + package + "::g_main(); }"}
    check(len(declarations) == len(set(declarations)) and scaffold <= set(declarations),
          "entry does not select exact legacy package")
    runtime = set()
    for line in set(declarations) - scaffold:
        match = re.fullmatch(r"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        check(match is not None, "unexpected root declaration")
        runtime.add(match[1])
    omitted_runtime = {"go_io", "go_json_v2_buffer"} if dynamic_only else set()
    check(REQUIRED_RUNTIME - omitted_runtime <= runtime <= ALLOWED_RUNTIME - omitted_runtime,
          "unexpected runtime set or missing shared pointer dependency")
    chain = (root, group, mapped, *(Path("src", name + ".rs") for name in sorted(runtime)))

    required = {("Cargo.toml",), ("Cargo.lock",), ("go2rust-manifest.json",), (JSON_PROFILE,),
                (FLOAT_PROFILE,)}
    required |= {(name,) for name in GO_LICENSES} | {path.parts for path in chain}
    optional = {("rustfmt.toml",), ("go2rust-rust-layout.json",)}
    (optional if dynamic_only else required).add(("go2rust-stdlib-adapters.json",))
    check(required <= snapshot.keys() <= required | optional and len(snapshot) <= 22 and
          sum(len(raw) for raw in snapshot.values()) <= 2 * 1024 * 1024,
          "unapproved file, missing pinned receipt, or unexpected ordinary float profile")
    for name, expected in GO_LICENSES.items():
        check(sha(snapshot[(name,)]) == expected, "stock Go notice differs: " + name)
    stamp = json.loads(snapshot[(JSON_PROFILE,)])
    adapters = ["encoding/json/v2.Unmarshal checked finite dynamic object"]
    if not dynamic_only:
        adapters = ["encoding/json/v2.MarshalWrite", "encoding/json/v2.Marshal",
                    "encoding/json/v2.Unmarshal/UnmarshalRead", *adapters]
    check(stamp["go_version"] == "go1.26.3" and stamp["go_experiment"] == "jsonv2" and
          stamp["go_target"] == "linux/amd64/v1" and stamp["adapter"].split(" + ") == adapters,
          "expected the selected real JSON v2 adapters")
    shortest = json.loads(snapshot[(FLOAT_PROFILE,)])
    check(len(shortest["compiler_source_sha256"]) == 6 and "Dragonbox" in shortest["scope"],
          "missing the pinned Go shortest float formatter")

    lowered = snapshot[mapped.parts]
    counts = {
        b"go_json_v2_decode::decode_record(": 0 if dynamic_only else 2,
        b"_g_json_input.with_values(crate::go_json_v2_decode::decode_dynamic_object)": 1,
        b"go_json_v2_decode::print_dynamic_object(": 1,
        b"go_json_v2_decode::print_dynamic_f64(": 1,
        b".into_f64()": 1, b".into_array()": 1, b".into_text()": 2 if dynamic_only else 1,
        b"go_json_v2_buffer::marshal_": 0 if dynamic_only else 8,
        b"go_json_v2_buffer::write_int_map(": 0 if dynamic_only else 1,
    }
    check(lowered.startswith(b"// Generated by go2rust. Do not edit.\n") and
          all(lowered.count(marker) == count for marker, count in counts.items()),
          "original counterpart does not use actual encoders, parser and typed lookups")
    decoder = snapshot[("src", "go_json_v2_decode.rs")]
    check(b"fn decode_record" in decoder and b"fn decode_dynamic_object" in decoder and
          b"go_string::append_go_shortest_f64" in decoder, "actual shared runtime is missing")
    if dynamic_only:
        check(b"go_ptr::Ptr" in decoder, "control no longer exercises the shared pointer import")
    return chain


def profile(sandbox, base, out, archive, frozen, chain, tools, tag, shared, proof, dynamic_only=False):
    clone, target, cache = (base / (tag + suffix) for suffix in ("-crate", "-target", "-cargo"))
    pristine = shared["read_project"]
    shared["archive_project"](clone, frozen)
    check(not any(os.path.lexists(path) for path in (target, cache)), "Rust profile is not fresh")
    cargo, rust, empty_path = tools
    env = dict(sandbox, RUSTC=str(rust), CARGO_HOME=str(cache), CARGO_TARGET_DIR=str(target),
               CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true")
    direct = dict(sandbox, PATH=str(empty_path))

    def recheck():
        check(pristine(clone) == frozen and pristine(archive) == frozen, "sealed project changed")

    recheck()
    try:
        build = proof["run"](tag + "-build", [cargo, "build", "--locked", "--offline",
                             "--message-format=json", "--bin", "go2rust-output",
                             *(["--release"] if tag == "release" else [])], clone, env, out, 150)
    finally:
        recheck()
    expected = proof["preflight_link_inputs"](
        build.stdout, tag, target, clone, frozen, chain, shared["regular_dep_info"],
    )
    exe, dep = shared["exact_binary"](build.stdout, tag, target, clone, frozen, chain, False)
    check((exe, dep) == expected, "actual executable or linked dependency evidence changed")
    (out / (tag + ".rustc-dep-info")).write_bytes(dep)
    runtime = base / (tag + "-runtime")
    runtime.mkdir(mode=0o700)
    try:
        actual = proof["run"](tag, [exe], runtime, direct, out, 10)
        check(not actual.stderr, tag + ": emitted unexpected actual runtime stderr")
        return normalized(actual.stdout, tag, dynamic_only)
    finally:
        recheck()


def main():
    dynamic_only = len(sys.argv) == 5 and sys.argv[4] == "--authored-dynamic-only"
    check(len(sys.argv) == 4 or dynamic_only,
          "usage: verify-json-v2-whole-original.py GO2RUST PINNED_GOBYEXAMPLE FRESH_OUTPUT [--authored-dynamic-only]")
    cli, upstream, out = [Path(p).resolve() for p in sys.argv[1:4]]
    out.mkdir(mode=0o700)
    here = Path(__file__).resolve().parent
    shared = runpy.run_path(str(here / "verify-stock-slices-index.py"))
    proof = runpy.run_path(str(here / "verify-json-v2-record-decode.py"))
    repo = here.parent.parent
    compiler_commit, compiler_tree = [git_object(repo, "rev-parse", rev).decode().strip()
                                      for rev in ("HEAD", "HEAD^{tree}")]
    check(not os.environ.get("GITHUB_SHA") or os.environ["GITHUB_SHA"] == compiler_commit,
          "tested checkout differs from required synthetic commit")
    cli_bytes = sha(cli.read_bytes())
    if dynamic_only:
        source, name, mod = DYNAMIC_SOURCE, "dynamic.go", DYNAMIC_MOD
        check(sha(source) == DYNAMIC_SHA256, "authored dynamic-only source pin differs")
        (out / (name + ".source")).write_bytes(source)
        write_json(out / "provenance.json", {
            "scope": DYNAMIC_SCOPE, "authored_source_path": name, "authored_source_sha256": DYNAMIC_SHA256,
            "compiler_commit": compiler_commit, "compiler_tree": compiler_tree, "compiler_sha256": cli_bytes,
            "runtime_profiles": ["go1.26.3/linux/amd64/v1+jsonv2", "rust1.93.1 debug", "rust1.93.1 release"],
        })
    else:
        name, mod = "json.go", MOD
        source, notice = exact_original(upstream)
        (out / "json.go.source").write_bytes(source)
        (out / "gobyexample-upstream-README.md").write_bytes(notice)
        (out / "ATTRIBUTION.txt").write_text(
            "Unchanged complete Go by Example JSON by Mark McGranaghan.\n"
            "https://github.com/mmcgrana/gobyexample/blob/" + PIN + "/" + ORIGINAL + "\n"
            "Creative Commons Attribution 3.0 Unported: https://creativecommons.org/licenses/by/3.0/\n"
            "The exact upstream README and any embedded Go runtime notices are retained.\n",
            encoding="ascii",
        )
        write_json(out / "provenance.json", {
            "scope": "entire unchanged JSON lesson, explicit Go JSON v2 profile",
            "original_git_blob": ORIGINAL_BLOB, "original_sha256": ORIGINAL_SHA256,
            "original_path": ORIGINAL, "original_commit": PIN, "notice_sha256": NOTICE_SHA256,
            "compiler_commit": compiler_commit, "compiler_tree": compiler_tree, "compiler_sha256": cli_bytes,
            "only_order_varies_at_lines": [i + 1 for i in UNORDERED],
            "runtime_profiles": ["go1.26.3/linux/amd64/v1+jsonv2", "rust1.93.1 debug", "rust1.93.1 release"],
        })
    go, rustup = [Path(shutil.which(name) or "").absolute() for name in ("go", "rustc")]
    check(go.is_file() and rustup.is_file(), "missing pinned tools")
    go_env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="jsonv2",
                  GOTOOLCHAIN="local", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                  GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2")
    for key in ("GOCACHEPROG", "GOCOMPILEDEBUG"):
        go_env.pop(key, None)
    check(subprocess.check_output([go, "version"], env=go_env, timeout=10).strip() ==
          b"go version go1.26.3 linux/amd64", "unpinned Go")
    sysroot = Path(subprocess.check_output([rustup, "--print", "sysroot"], text=True, timeout=10).strip())
    rust, cargo = (sysroot / "bin" / name for name in ("rustc", "cargo"))
    check(subprocess.check_output([rust, "--version"], timeout=10).startswith(b"rustc 1.93.1 ") and
          subprocess.check_output([cargo, "--version"], timeout=10).startswith(b"cargo 1.93.1 "),
          "unpinned Rust or Cargo")

    with tempfile.TemporaryDirectory(prefix="go2rust-whole-original-json-") as tmp:
        base = Path(tmp).resolve(strict=True)
        linker, empty, before, native_cwd = (base / n for n in ("tools", "empty", "original", "go-runtime"))
        for d in (linker, empty, before, native_cwd):
            d.mkdir(mode=0o700)
        for tool_name in ("cc", "gcc", "as", "ld"):
            tool = shutil.which(tool_name)
            check(tool is not None, "missing pinned job linker tool " + tool_name)
            (linker / tool_name).symlink_to(tool)
        sandbox = {"PATH": str(linker), "HOME": str(base), "TMPDIR": str(base), "LC_ALL": "C.UTF-8"}
        check(shutil.which("go", path=str(linker)) is None and shutil.which("go", path=str(empty)) is None,
              "Go would be visible to the Rust build or direct runtime")
        (before / "go.mod").write_bytes(mod)
        path = before / name
        path.write_bytes(source)
        native, live = base / "go-native", base / "emitter"
        run = proof["run"]
        run("go-build", [go, "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", native, "."],
            before, go_env, out, 150)
        actual = run("go", [native], native_cwd, dict(sandbox, PATH=str(empty)), out, 10)
        check(not actual.stderr, "Go emitted actual runtime stderr")
        go_normal = normalized(actual.stdout, "Go", dynamic_only)
        check(path.read_bytes() == source and (before / "go.mod").read_bytes() == mod,
              "original source changed before translation")
        run("translate", [cli, "translate", "--source", before, "--package", ".", "--tests", "omit",
                          "--rust-layout", "legacy", "--postprocess", "none", "--out", live],
            base, go_env, out, 120)
        check(path.read_bytes() == source and (before / "go.mod").read_bytes() == mod and
              sha(cli.read_bytes()) == cli_bytes, "source or compiler changed during translation")
        emitted = shared["read_project"](live)
        bounded_snapshot(emitted)
        archive = out / "snapshot"
        shared["archive_project"](archive, emitted)
        frozen = shared["read_project"](archive)
        check(frozen == emitted, "stored generated project is not byte identical")
        write_json(out / "snapshot.json", {"files": shared["snapshot_manifest"](frozen)})
        # Keep the actual bounded emission even if compiler-layout or
        # executable eligibility assertions fail before either Rust build.
        chain = entry_chain(frozen, dynamic_only)
        write_json(out / "entry-chain.json", {"chain": [p.as_posix() for p in chain]})
        shutil.rmtree(live)
        shutil.rmtree(before)
        native.unlink()
        check(not any(os.path.lexists(p) for p in (live, before, native)),
              "live source/emission or native executable remains in scratch")

        accepted = {"go": sha(go_normal)}
        for tag in ("debug", "release"):
            got = profile(sandbox, base, out, archive, frozen, chain, (cargo, rust, empty), tag, shared, proof, dynamic_only)
            check(got == go_normal, "Rust stdout differs from the native Go oracle for the selected scope")
            accepted[tag] = sha(got)
        write_json(out / "acceptance.json", {
            "scope": DYNAMIC_SCOPE if dynamic_only else "whole unchanged original",
            "exit_status": 0, "runtime_stderr_bytes": 0, "raw_stdout_compared": True,
            "legal_compact_map_permutation_lines": [] if dynamic_only else [6, 14],
            "normalized_stdout_sha256": accepted,
        })
    if dynamic_only:
        print("Authored dynamic-only JSON: native Go and Go-free Rust debug/release match byte-exactly; no record calls.")
    else:
        print("Whole unchanged Go by Example JSON: 15 lines in native Go, Go-free Rust debug and release; only encoded maps on lines 6/14 may reorder.")


if __name__ == "__main__":
    main()
