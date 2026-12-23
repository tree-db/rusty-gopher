#!/usr/bin/env python3
"""Qualify four unchanged external stock bufio roots using one pinned toolchain."""

import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-io-original-read-at-least-unit.py"))
KEEP = runpy.run_path(str(HERE / "retain-stock-io-string-reader-seek.py"))
require, sha, rust_env = (BASE[k] for k in ("require", "sha", "rust_env"))
read_project, archive_project, exact_linked_test, write_json = (
    BASE[k] for k in ("read_project", "archive_project", "exact_linked_test", "write_json")
)
directory, names, exact_read, need = (KEEP[k] for k in ("directory", "names", "exact_read", "need"))
HEADER = BASE["HEADER"]
EXTERNAL = "bufio_test [bufio.test]"
INPUT = "bufio/bufio_test.go"
PARTITION = {
    "GoFiles": ["bufio.go", "scan.go"],
    "TestGoFiles": ["export_test.go"],
    "XTestGoFiles": ["bufio_test.go", "example_test.go", "net_test.go", "scan_test.go"],
}
FILES = {"bufio/" + name for name in PARTITION["XTestGoFiles"]}
GOROOT_VENDOR_EDGES = {"net:golang.org/x/net/dns/dnsmessage": "vendor/golang.org/x/net/dns/dnsmessage"}
NOTICES = {
    "LICENSE-Go-Website": ("LICENSE", 1453, "2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4",
        "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
    "LICENSE-Go-x-net": ("src/vendor/golang.org/x/net/LICENSE", 1453, "2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4",
        "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
    "PATENTS-Go-x-net": ("src/vendor/golang.org/x/net/PATENTS", 1303, "733099041f84fa1e58611ab2e11af51c1f26d1d2",
        "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"),
}
PINS = {
    "bufio/bufio_test.go": (52799, "742e195425690332dcf32487df3834e04a4a38ea",
        "f34c817d711870da85d379e0bb2cee8a214eb506731485f51aa9670a1630fd52"),
    "bufio/bufio.go": (22499, "141a9a1a2a2305f070ec7ecf38ca16152ee2aeb9",
        "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b"),
    "bufio/example_test.go": (5623, "7d4f0c1c28dce2d27f7d74b974e5f4746818d716",
        "6be5652e8a8b3e5de234a078f82aec40a6d992249b143331f071396995dfa163"),
    "bufio/export_test.go": (597, "1667f01a841e07cba04c62e8cf7da7ab3593ca2b",
        "a04b314337223f5319724347ebb2c499dbe099a79f2eba56b12f7df180173a05"),
    "bufio/net_test.go": (1917, "d3b47e4cb99a39264b3f26ecd5ac1cdd3bc7b188",
        "7afb1901253befb32d42de77f107799ed57658a53e15c2f4bee8a026368bffaf"),
    "bufio/scan_test.go": (14597, "6b64f7ba9c5d896356a4a3a7e2646de30e6837e0",
        "1999905bcc900211a79ecdcfc401eecc4135a37a015b8d73a87c68834307b639"),
    "bufio/scan.go": (14585, "1a0a3907c9eb8584ebbafa5bbd9dc34511080691",
        "67ad04ac41a859798cb26e112d52ac15ec2fb11b4948293e20c0f7983d029c0b"),
    "bytes/buffer.go": (16922, "6cb4d6a8f66ebf556eb4543f495ec8d537889fd9",
        "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119"),
    "errors/errors.go": (3091, "8b926cfe148c448696750baa12b4ce175d4dc033",
        "865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"),
    "net/dnsclient_unix.go": (25265, "40f76062944f465fc05e7c2d690477565a261e5c",
        "97e1643224272588e5161f0572d3a36d80c4a636c1f6226ce7bc5b610144b630"),
    "strings/reader.go": (3940, "f12c9b18b36d43bbae252e260d9893ffd9fe01aa",
        "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"),
    "vendor/golang.org/x/net/dns/dnsmessage/message.go": (71689, "7a978b47f666cf6105932d99361eb8d26cb54058",
        "e1cc3e8ed316b1b3e0153f5f3b6ee5ed2e0045d9ab3abf7eba7e00daadb773e6"),
    "vendor/golang.org/x/net/dns/dnsmessage/svcb.go": (9369, "4840516a7f88e5c6a344715e4bafd1d254f19a19",
        "b413325ec6bc9a8c95333e6da55be7f0f27473e3e6b1f5d317b8d0f0bd21a7b3"),
}
CASES = {
    "TestNewReaderSizeIdempotent": ("BufferedReader", 0, 3, 0, 2),
    "TestNewWriterSizeIdempotent": ("BufferedWriter", 0, 3, 0, 2),
    "TestReaderSize": ("BufferedReader", 1, 1, 2, 0),
    "TestWriterSize": ("BufferedWriter", 1, 1, 2, 0),
}
SCOPE = "four unchanged stock bufio construction or Size tests; no other original runtime or full package claim"
INITIALIZERS = sorted("""
readMakers bufreaders bufsizes segmentList errorWriterTests testOutput testInput
testInputrn readLineNewlinesTests errorWriterToTests errorReaderFromTests errFake
scanTests wordScanTests testError
""".split())
PROFILES = ("debug", "release")
SUFFIX = ("stdout", "stderr", "exit-status")
DRIVER = {f"verifier.{s}" for s in SUFFIX}
SOURCES = {name.replace("/", "_") + ".source": name for name in PINS}
TOP_STAGES = ("go-compile", "go-census")
CASE_STAGES = ("go-direct", "translate", *(f"{pr}-{op}" for pr in PROFILES for op in ("compile", "listing", "direct")))
CASE_FILES = {f"{label}.{s}" for label in CASE_STAGES for s in SUFFIX} | {
    "generated.json", "physical.json", "result.json",
    "debug.rustc-dep-info", "release.rustc-dep-info",
}


def git_blob(value):
    return hashlib.sha1(f"blob {len(value)}\0".encode("ascii") + value).hexdigest()


def frozen_originals(goroot):
    source = goroot / "src"
    require(source.resolve(strict=True) == source, "compiler source root is not physical")
    values = {}
    for file, (size, blob, digest) in PINS.items():
        path = source / file
        require(path.parent.resolve(strict=True) == path.parent, f"nonphysical source parent: {file}")
        with directory(path.parent) as fd:
            raw = exact_read(fd, path.name)
        require((len(raw), git_blob(raw), sha(raw)) == (size, blob, digest),
                f"wrong canonical Go 1.26.3 bytes: {file}")
        values[file] = raw
    notices = {}
    for name, (file, size, blob, digest) in NOTICES.items():
        path = goroot / file
        require(path.parent.resolve(strict=True) == path.parent, f"nonphysical notice parent: {file}")
        with directory(path.parent) as fd:
            body = exact_read(fd, path.name)
        require((len(body), git_blob(body), sha(body)) == (size, blob, digest), "wrong exact Go provider notice")
        notices[name] = body
    return source, values, notices


def census(originals):
    """Independent physical function names/lines in these exact pinned files."""
    found = set()
    for file in sorted(FILES):
        for item in re.finditer(rb"(?m)^func ((?:Test|Benchmark|Example)[A-Za-z0-9_]+)\(([^)]*)\) \{",
                                originals[file]):
            name, param = (item.group(j).decode("ascii") for j in (1, 2))
            if name.startswith("Example"):
                body = originals[file][item.end():].split(b"\n}", 1)[0]
                if not re.search(rb"(?mi)^\t// (?:unordered )?output:", body):
                    require(name == "ExampleScanner_lines", "unexpected documentation-only Go example")
                    continue
                require(not param, "example takes a parameter")
                kind = "example"
            elif name.startswith("Benchmark"):
                require(param.endswith(" *testing.B"), "unknown original benchmark authority")
                kind = "benchmark"
            else:
                require(param.endswith(" *testing.T"), "unknown original test authority")
                kind = "unit"
            found.add((kind, name, file, originals[file].count(b"\n", 0, item.start()) + 1))
    require(Counter(row[0] for row in found) == {"unit": 80, "example": 8, "benchmark": 11}
            and len({row[1] for row in found}) == len(found)
            and {(row[1], row[2]) for row in found if row[1] in CASES} == {(r, INPUT) for r in CASES},
            "external Bufio source census does not match the active pinned partition")
    return found


def assert_go_list(listing, roots):
    actual = listing.decode("ascii").splitlines()
    require(len(actual) == len(roots) and set(actual) == {r[1] for r in roots},
            "native test launcher names differ from physical source census")


def assert_go_unit(out, err, root):
    target = root.encode("ascii")
    require(not err and re.findall(rb"(?m)^=== RUN   (\S+)$", out) == [target]
            and re.findall(rb"(?m)^--- PASS: (\S+) \(", out) == [target],
            "only the exact unchanged native Go unit must run and pass")


def assert_rust(out, err, listing, name):
    n = name.encode("ascii")
    require(not err and listing.splitlines() == [n + b": test"]
            and re.findall(rb"(?m)^test (\S+) \.\.\. ok$", out) == [n]
            and b"1 passed; 0 failed" in out, "the sole physical Go-free Rust root did not pass")


def active_chain(frozen, root, roots):
    plan = json.loads(frozen[("go2rust-stock-external-bufio.json",)])
    selected = plan["roots"]
    native, default_count, sized_count, sizes, identities = CASES[root]
    require(plan["schema"] == "go2rust-stock-external-bufio/v1"
            and [(r["kind"], r["name"], r["go"]) for r in selected if r["selected"]] == [("unit", root, INPUT)]
            and len(selected) == len(roots) and
            {(r["kind"], r["name"], r["go"], r["line"]) for r in selected} == roots
            and all(r["package"] == EXTERNAL and (r["selected"] or r["reason"]) for r in selected)
            and plan["stock_goroot_vendor_edges"] == GOROOT_VENDOR_EDGES
            and plan["native_buffer_constructors"] == default_count + sized_count
            and plan["native_live_sizes"] == sizes and plan["native_identity_comparisons"] == identities
            and sorted(plan["omitted_private_inert_initializers"]) == INITIALIZERS
            and re.fullmatch(r"[a-f0-9]{64}", plan["ordinary_stock_dependency_sources_sha256"]),
            "original typed archive census or native adapter sites differ")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    mapped = {r["go"]: r for r in manifest["files"]}
    require(manifest["schema"] == "go2rust-manifest/v1" and set(mapped) == FILES and len(manifest["files"]) == len(FILES)
            and manifest.get("test_only_packages") == [EXTERNAL], "unexpected original source mapping")
    package = "p_" + sha(EXTERNAL.encode("ascii"))[:16]
    entry, group = Path("src/lib.rs"), Path("src/groups", package, "mod.rs")
    lines = frozen[entry.parts].splitlines()
    require(("src", "main.rs") not in frozen and frozen[("Cargo.toml",)] ==
            b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n'
            and lines.count(f'#[cfg(test)] #[path="groups/{package}/mod.rs"] pub mod {package};'.encode("ascii")) == 1
            and sum(b'#[path="groups/' in l for l in lines) == 1
            and lines.count(b"pub mod go_io;") == lines.count(b"pub mod go_native_bufio;") == 1,
            "wrong physical library test entry")
    aliases, chain, mods = {}, [entry, group], []
    for file in sorted(FILES):
        leaf = Path("src/ported", file.removesuffix(".go") + ".rs")
        leaf_id = "f_" + sha(file.encode("ascii"))[:16]
        row = mapped[file]
        require(row["package"] == EXTERNAL and row["role"] == "test"
                and row["rust"] == leaf.as_posix() and row["sha256"] == PINS[file][2],
                f"wrong physical counterpart: {file}")
        rel = leaf.relative_to("src").as_posix()
        mods.append(f'#[cfg(test)] #[path="../../{rel}"] mod {leaf_id};'.encode("ascii"))
        aliases[f"{group.parent.as_posix()}/../../{rel}"] = leaf.parts
        chain.append(leaf)
        data = frozen[leaf.parts]
        if file != INPUT:
            require(data == HEADER, "unselected external Bufio counterpart is not inert")
            continue
        qualified = f"{package}::{leaf_id}::g_{root}"
        token = f"crate::go_io::{native}::".encode("ascii")
        require(data.startswith(HEADER + f"#[test]\nfn g_{root}() {{\n".encode("ascii"))
                and data.count(b"#[test]") == 1 and data.count(token + b"new(") == default_count
                and data.count(token + b"new_size(") == sized_count
                and data.count(b".size()") == sizes and data.count(b".same_handle(") == identities
                and data.count(b"_g_failed = true;") == 2,
                "real selected method construction or original live predicates lost")
        if identities:
            require(data.count(b".as_reader(" if native == "BufferedReader" else b".as_writer(") >= 2,
                    "idempotence root no longer rewraps the existing native handle")
    require(frozen[group.parts].splitlines() == mods, "alternative executable declarations in Bufio group")
    chain.extend(Path("src", mod + ".rs") for mod in ("go_io", "go_native_bufio", "go_ptr", "go_slice", "go_string"))
    runtime = frozen[("src", "go_native_bufio.rs")]
    require(runtime.count(b".identity::<Self>()") == 2 and runtime.count(b"Rc::ptr_eq(a,b)") == 2,
            "physical native Bufio rewrap/identity adapter absent")
    return tuple(chain), qualified, aliases


def stamp(frozen):
    return [{"path": "/".join(k), "bytes": len(v), "sha256": sha(v)} for k, v in sorted(frozen.items())]


def physical(frozen, chain, qualified):
    return {"root": qualified, "source": INPUT, "chain": {p.as_posix(): sha(frozen[p.parts]) for p in chain}}


def execute(args, cwd, env, evidence, stage, timeout):
    """Retain status and streams, including a bounded failed command."""
    def save(out, err, status):
        for key, data in (("stdout", out or b""), ("stderr", err or b""), ("exit-status", f"{status}\n".encode("ascii"))):
            (evidence / f"{stage}.{key}").write_bytes(data)

    try:
        child = subprocess.run([str(a) for a in args], cwd=cwd, env=env, capture_output=True, timeout=timeout)
    except subprocess.TimeoutExpired as error:
        save(error.stdout, error.stderr, "timeout")
        raise
    save(child.stdout, child.stderr, child.returncode)
    require(child.returncode == 0, f"{stage}: nonzero status {child.returncode}")
    return child.stdout, child.stderr


def replay(compiler, work, proof):
    require(compiler.resolve(strict=True) == compiler and compiler.is_file() and not compiler.is_symlink()
            and work.parent == proof.parent and work != proof, "expected physical compiler and fresh sibling roots")
    work.mkdir()
    proof.mkdir()
    for name in ("tools", "empty-path", "tmp", "run", "cargo-home", "go-cache", "go-mod"):
        (work / name).mkdir()
    go = {
        "PATH": os.environ["PATH"], "HOME": str(work / "run"), "LANG": "C",
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOFLAGS": "",
        "GOTELEMETRY": "off", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOVCS": "*:off", "GOMAXPROCS": "2", "GOTMPDIR": str(work / "tmp"),
        "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod"),
    }
    host = go | {"HOME": os.environ["HOME"], "RUSTUP_TOOLCHAIN": "1.93.1"}
    if actual := os.environ.get("RUSTUP_HOME"):
        host["RUSTUP_HOME"] = actual
    rust, runner = rust_env(work, host)

    def report(args, env):
        return subprocess.run([str(a) for a in args], check=True, cwd=work, env=env, capture_output=True,
                              timeout=8).stdout.decode("ascii").strip()

    versions = {
        "go": report(["go", "version"], go), "rustc": report([work / "tools/rustc", "--version"], rust),
        "cargo": report([work / "tools/cargo", "--version"], rust),
    }
    require(versions["go"] == "go version go1.26.3 linux/amd64" and versions["rustc"].startswith("rustc 1.93.1 ")
            and versions["cargo"].startswith("cargo 1.93.1 "), "wrong original comparison toolchain")
    goroot = Path(report(["go", "env", "GOROOT"], go))
    source, inputs, notices = frozen_originals(goroot)
    roots = census(inputs)
    for alias, orig in SOURCES.items():
        (proof / alias).write_bytes(inputs[orig])
    for name, original in notices.items():
        (proof / name).write_bytes(original)
    sha_compiler = sha(compiler.read_bytes())
    binary = work / "run" / "direct-bufio.test"
    execute(["go", "test", "-c", "-p", "2", "-o", binary, "bufio"], work, go, proof, "go-compile", 150)
    require(binary.resolve(strict=True) == binary and binary.is_file() and not binary.is_symlink(),
            "missing physical original Go test binary")
    listed, err = execute([binary, "-test.list=."], work / "run", go, proof, "go-census", 10)
    require(not err, "unexpected native test launcher stderr")
    assert_go_list(listed, roots)
    checked = {}
    for root in CASES:
        scratch, case = work / root, proof / root
        scratch.mkdir()
        case.mkdir()
        phase = "go-direct"
        per_profile = {}
        try:
            go_out, err = execute([binary, "-test.count=1", f"-test.run=^{root}$", "-test.v"],
                                  work / "run", go, case, phase, 10)
            assert_go_unit(go_out, err, root)
            phase = "translate"
            emitted = scratch / "emitted"
            execute([compiler, "translate", "--source", source, "--package", "./bufio", "--stock-stdlib",
                     "--tests", "stock-external-unit", "--stock-external-root", root, "--rust-layout", "legacy",
                     "--postprocess", "none", "--out", emitted], work, go, case, phase, 48)
            frozen = read_project(emitted)
            snapshot = case / "generated"
            archive_project(snapshot, frozen)
            require(read_project(snapshot) == frozen, "frozen source changed")
            write_json(case / "generated.json", stamp(frozen))
            chain, qualified, aliases = active_chain(frozen, root, roots)
            write_json(case / "physical.json", physical(frozen, chain, qualified))
            shutil.rmtree(emitted)
            for profile in PROFILES:
                crate, target = scratch / (profile + "-crate"), scratch / (profile + "-target")
                archive_project(crate, frozen)
                require(read_project(crate) == frozen and not target.exists() and not target.is_symlink(),
                        "Rust build is not backed by a fresh frozen project")
                env = rust | {"CARGO_TARGET_DIR": str(target)}
                phase = f"{profile}-compile"
                args = [work / "tools/cargo", "test", "--no-run", "--lib", "--offline", "--locked", "--message-format=json"]
                if profile == "release":
                    args.append("--release")
                log, _ = execute(args, crate, env, case, phase, 43)
                exe, deps = exact_linked_test(log, target, profile, crate, frozen, chain, aliases)
                (case / f"{profile}.rustc-dep-info").write_bytes(deps)
                phase = f"{profile}-listing"
                listing, err = execute([exe, "--list", "--format", "terse"], work / "run", runner, case, phase, 7)
                require(not err, "unexpected Rust listing stderr")
                phase = f"{profile}-direct"
                out, err = execute([exe, "--exact", qualified, "--test-threads", "1", "--nocapture"],
                                   work / "run", runner, case, phase, 7)
                assert_rust(out, err, listing, qualified)
                require(read_project(crate) == frozen and read_project(snapshot) == frozen, "linked source changed")
                per_profile[profile] = {"root": qualified, "dep_info_sha256": sha(deps)}
            result = {"root": root, "ok": True, "rust": per_profile}
        except (AssertionError, ValueError, OSError, KeyError, subprocess.TimeoutExpired) as err:
            # A failing sibling does not erase this or any other original.
            result = {"root": root, "ok": False, "failure_stage": phase, "message": str(err)[:400],
                      "rust": per_profile}
        checked[root] = result
        write_json(case / "result.json", result | {"compiler_sha256": sha_compiler})
    binary.unlink()
    require(frozen_originals(goroot)[1:] == (inputs, notices) and sha(compiler.read_bytes()) == sha_compiler,
            "original source or compiler changed during replay")
    write_json(proof / "receipt.json", {
        "scope": SCOPE, "compiler_sha256": sha_compiler, "source_partition": PARTITION,
        "versions": versions, "selected": checked, "source_pins": PINS,
        "excluded": {"other_units": 76, "runnable_examples": 8, "documentation_only_examples": 1, "benchmarks": 11},
    })
    require(all(result["ok"] for result in checked.values()), "one or more selected original Bufio roots failed")


def freeze(proof, driver, destination, compiler_sha):
    need(re.fullmatch(r"[a-f0-9]{64}", compiler_sha), "missing exact compiler digest")
    members, total = {}, 0

    def retain(parts, body):
        nonlocal total
        total += len(body)
        need(parts not in members and len(members) < 330 and len(body) <= 1024 * 1024 and total <= 12 * 1024 * 1024,
             "stock Bufio archive exceeds the bounded regular-file scope")
        members[parts] = body

    with directory(driver) as fd:
        need(names(fd) == DRIVER, "unexpected verifier driver directory")
        for n in sorted(DRIVER):
            retain(("driver", n), exact_read(fd, n))
    rc = members["driver", "verifier.exit-status"]
    need(re.fullmatch(rb"[0-9]{1,3}\n", rc), "invalid verifier status")
    top = set(SOURCES) | set(NOTICES) | {"receipt.json"} | {f"{n}.{s}" for n in TOP_STAGES for s in SUFFIX}
    seen, completed = set(), {}
    if os.path.lexists(proof):
        with directory(proof) as fd:
            seen = names(fd)
            need(seen <= top | set(CASES), "unexpected stock Bufio proof member")
            for n in sorted(seen & top):
                retain(("replay", n), exact_read(fd, n))
        frozen_inputs = {}
        for n, path in SOURCES.items():
            if ("replay", n) in members:
                data = members["replay", n]
                need((len(data), git_blob(data), sha(data)) == PINS[path], "original provider bytes changed")
                frozen_inputs[path] = data
        for name, (_, size, blob, digest) in NOTICES.items():
            if ("replay", name) in members:
                original = members["replay", name]
                need((len(original), git_blob(original), sha(original)) == (size, blob, digest), "original notice changed")
        for root in sorted(seen & set(CASES)):
            group = proof / root
            with directory(group) as fd:
                leaf = names(fd)
                need(leaf <= CASE_FILES | {"generated"}, "unexpected stock Bufio case member")
                for n in sorted(leaf & CASE_FILES):
                    retain(("replay", root, n), exact_read(fd, n))
            raw = lambda n: members["replay", root, n]
            snapshot = None
            if "generated" in leaf and "generated.json" in leaf:
                snapshot = read_project(group / "generated")
                need(json.loads(raw("generated.json")) == stamp(snapshot), "frozen stock Bufio snapshot differs")
                for parts, data in sorted(snapshot.items()):
                    retain(("replay", root, "generated", *parts), data)
            if "result.json" not in leaf:
                continue
            row = json.loads(raw("result.json"))
            need(row.pop("compiler_sha256") == compiler_sha and row["root"] == root, "wrong root/compiler receipt")
            completed[root] = row
            if not row["ok"]:
                continue
            need(len(frozen_inputs) == len(PINS) and snapshot is not None and leaf == CASE_FILES | {"generated"},
                 "claimed original success without complete raw scope")
            chain, qualified, _ = active_chain(snapshot, root, census(frozen_inputs))
            need(json.loads(raw("physical.json")) == physical(snapshot, chain, qualified)
                 and all(raw(n + ".exit-status") == b"0\n" for n in CASE_STAGES),
                 "stale physical source or failed stage of selected Bufio root")
            assert_go_unit(raw("go-direct.stdout"), raw("go-direct.stderr"), root)
            for p in PROFILES:
                need(row["rust"][p] == {"root": qualified, "dep_info_sha256": sha(raw(f"{p}.rustc-dep-info"))},
                     "the claimed Rust root lacks physical linkage custody")
                assert_rust(raw(f"{p}-direct.stdout"), raw(f"{p}-direct.stderr"), raw(f"{p}-listing.stdout"), qualified)
        if rc == b"0\n":
            need(seen == top | set(CASES) and all(members["replay", n + ".exit-status"] == b"0\n" for n in TOP_STAGES)
                 and set(completed) == set(CASES) and all(r["ok"] for r in completed.values()),
                 "whole selected scope did not pass")
            receipt = json.loads(members["replay", "receipt.json"])
            need(receipt["compiler_sha256"] == compiler_sha and receipt["source_partition"] == PARTITION
                 and receipt["scope"] == SCOPE and receipt["selected"] == completed
                 and receipt["source_pins"] == {k: list(v) for k, v in PINS.items()},
                 "claimed successful Bufio receipt mismatch")
            assert_go_list(members["replay", "go-census.stdout"], census(frozen_inputs))
    else:
        need(rc != b"0\n", "verifier claimed a successful run with no raw evidence")
    archive = destination / "proof"
    archive.mkdir(mode=0o700)
    for parts, raw in sorted(members.items()):
        path = archive.joinpath(*parts)
        path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with path.open("xb") as stream:
            need(stream.write(raw) == len(raw), "incomplete bounded proof write")
    print(json.dumps({"complete": rc == b"0\n", "bytes": total, "roots": completed,
                      "files": [{"path": "proof/" + "/".join(k), "bytes": len(v), "sha256": sha(v)}
                                for k, v in sorted(members.items())]}, sort_keys=True, indent=2))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    stages = parser.add_subparsers(dest="action", required=True)
    replay_cmd = stages.add_parser("replay")
    for name in ("compiler", "work", "proof"):
        replay_cmd.add_argument(name, type=Path)
    freeze_cmd = stages.add_parser("freeze")
    for name in ("proof", "driver", "destination"):
        freeze_cmd.add_argument(name, type=Path)
    freeze_cmd.add_argument("compiler_sha")
    cfg = parser.parse_args()
    if cfg.action == "replay":
        replay(cfg.compiler.absolute(), cfg.work.absolute(), cfg.proof.absolute())
    else:
        freeze(cfg.proof.absolute(), cfg.driver.absolute(), cfg.destination.absolute(), cfg.compiler_sha)


if __name__ == "__main__":
    main()
