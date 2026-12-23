#!/usr/bin/env python3
"""Prove the unchanged GoJQ command's exact Runewidth binding, not its Rust runtime."""

import argparse
import hashlib
import heapq
import importlib.util
import json
import os
from pathlib import Path
import re


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
BASELINE = "2399cfbf8e39bdf81ecbcccafe43657140028bd672f4c4304deac51e498fc83c"
ROOT = "github.com/itchyny/gojq/cmd/gojq"
WIDTH = "github.com/mattn/go-runewidth"
GRAPHEME = "github.com/rivo/uniseg"
SELECTOR = "TestOriginalGoJQRunewidthBinding"
ORIGINAL_ROOT = "TestGetLineByOffset"
SHAPE = {
    "internal/compiler/native_runewidth_source.go",
    "internal/compiler/prepared_native_runewidth.go",
    "internal/compiler/prepared_native_runewidth_test.go",
    "internal/compiler/prepared_native_runewidth_original_qualification_test.go",
    "internal/compiler/runtime/native_runewidth_source.json",
    "internal/compiler/runtime/go_runewidth.rs",
    "internal/compiler/runtime/go_runewidth_data.rs",
    "internal/compiler/string_runtime.go",
    "licenses/runewidth.go",
    "licenses/gojq-runewidth/go-runewidth-MIT",
    "licenses/gojq-runewidth/uniseg-MIT",
    "licenses/gojq-runewidth/Unicode-13-notice",
    "licenses/gojq-runewidth/Unicode-15-notice",
    "licenses/go-1.26.3/LICENSE",
    "licenses/go-1.26.3/PATENTS",
    "audits/gojq-original/acquire-runewidth-inputs.py",
    "audits/gojq-original/verify-baseline.py",
    "audits/gojq-original/verify-runewidth-binding.py",
    ".github/workflows/gojq-runewidth-binding.yml",
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def load_runner():
    helper = HERE / "verify-baseline.py"
    assert sha(helper.read_bytes()) == BASELINE
    spec = importlib.util.spec_from_file_location("verified_gojq_baseline_helpers", helper)
    runner = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(runner)
    return runner


def exact_live_leaf(root, name, bound):
    relative = Path(name)
    assert relative.parts and not relative.is_absolute() and ".." not in relative.parts
    path = root / relative
    assert path.resolve(strict=True) == path and path.is_file()
    stat = path.stat()
    assert stat.st_nlink == 1 and stat.st_size <= bound
    raw = path.read_bytes()
    assert len(raw) == stat.st_size
    return raw


def checkout(runner, env):
    commit, tree = runner.git(REPO, env, "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines()
    if os.environ.get("GITHUB_ACTIONS") == "true":
        assert commit == os.environ["GITHUB_SHA"]
    assert all(re.fullmatch(r"[a-f0-9]{40}", v) for v in (commit, tree))
    hashes = {}
    for name in sorted(SHAPE):
        raw = exact_live_leaf(REPO, name, 384 * 1024)
        blob = runner.blob(raw)
        assert runner.git(REPO, env, "ls-tree", "HEAD", "--", name) == f"100644 blob {blob}\t{name}\n".encode()
        hashes[name] = {"git_blob": blob, "sha256": sha(raw), "bytes": len(raw)}
    return {"compiler_commit": commit, "compiler_tree": tree, "paths": hashes}


def freeze_compiler(runner, env, commit, frozen):
    # Use only Git-tracked bytes from the compiler package, its embedded
    # runtime/licenses and the owning module. The tagged probe compiles the
    # whole package, not just the SHAPE files used to describe this feature.
    paths = ("go.mod", "internal/compiler", "licenses")
    listing = runner.git(REPO, env, "ls-tree", "-r", "-z", commit, "--", *paths)
    assert listing.endswith(b"\x00") and len(listing) <= 256 * 1024
    assert runner.git(REPO, env, "ls-tree", commit, "--", "go.sum", "go.work", "go.work.sum") == b""
    frozen.mkdir(mode=0o700)
    assert frozen.resolve(strict=True) == frozen
    seen = {}
    copied = 0
    for row in listing[:-1].split(b"\x00"):
        meta, name = row.split(b"\t", 1)
        mode, kind, blob = meta.decode().split()
        name = name.decode()
        parts = name.split("/")
        assert all(p and p not in (".", "..") and "\\" not in p and "\n" not in p for p in parts)
        assert name == "go.mod" or name.startswith(("internal/compiler/", "licenses/"))
        assert kind == "blob" and mode in ("100644", "100755") and re.fullmatch(r"[0-9a-f]{40}", blob)
        assert name not in seen and len(seen) < 1200
        payload = exact_live_leaf(REPO, name, 1024 * 1024)
        assert runner.blob(payload) == blob
        copied += len(payload)
        assert copied <= 32 * 1024 * 1024
        target = frozen.joinpath(*parts)
        target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with target.open("xb") as out:
            out.write(payload)
        seen[name] = {"git_blob": blob, "sha256": sha(payload), "bytes": len(payload)}
    assert all(name in seen for name in ("go.mod", "internal/compiler/main.go",
                                        "internal/compiler/prepared_native_runewidth_original_qualification_test.go",
                                        "licenses/go1263.go"))
    return seen


def check_frozen_compiler(frozen, expected):
    files = set()
    dirs = {p.as_posix() for n in expected for p in Path(n).parents if p != Path(".")}
    for path in frozen.rglob("*"):
        name = path.relative_to(frozen).as_posix()
        assert not path.is_symlink()
        if path.is_dir():
            assert name in dirs
        else:
            assert name in expected and name not in files
            row = expected[name]
            raw = exact_live_leaf(frozen, name, row["bytes"])
            assert len(raw) == row["bytes"] and sha(raw) == row["sha256"]
            files.add(name)
    assert files == set(expected)


def ordered_graph(rows, provider_pin):
    # Independent min-heap topological pass: Go picks the first lexically
    # ordered package with no unsatisfied dependencies.
    importers = {name: [] for name in rows}
    requirements = {name: len(edges) for name, edges in rows.items()}
    ready = [name for name, edges in rows.items() if not edges]
    heapq.heapify(ready)
    for name, edges in rows.items():
        for dep in edges:
            assert dep in rows and name != dep
            importers[dep].append(name)
    order = []
    while ready:
        n = heapq.heappop(ready)
        order.append(n)
        for user in importers[n]:
            requirements[user] -= 1
            if requirements[user] == 0:
                heapq.heappush(ready, user)
    assert len(order) == provider_pin["command_production_packages"] and order[-1] == ROOT
    assert all(order[rank - 1] == name for rank, name in provider_pin["spec_order_projection"])
    return order


BRIDGE_RUST = {"bridge_main.rs", "go_string.rs", "go_native_runewidth.rs",
               "go_runewidth_core.rs", "go_runewidth_data.rs"}
BRIDGE_OTHER = {"go2rust-native-runewidth.json", "LICENSE-Go", "PATENTS-Go",
                *("licenses/native-runewidth/" + n for n in (
                    "go-runewidth-MIT", "uniseg-MIT", "Unicode-13-notice", "Unicode-15-notice"))}
BRIDGE_GO = """package main

import (
    "fmt"
    "os"
    "github.com/mattn/go-runewidth"
)

func main() {
    if err := os.Setenv("LC_ALL", os.Args[1]); err != nil {
        panic(err)
    }
    input := "■㈱の世界①界"
    for _, offset := range []int{0, 18, 19, 20, 21} {
        fmt.Printf("%d %d\\n", offset, runewidth.StringWidth(input[:offset]))
    }
}
"""


def verify_prepared_bridge(runner, go, rustc, donor, env, work, ev, prepared):
    # Disjoint from original GoJQ native test results. The compiler produced
    # this bridge, including the original cli/error.go:165 expression; only
    # the bounded direct launcher and the comparison cases are authored.
    names = {"src/" + n for n in BRIDGE_RUST} | BRIDGE_OTHER
    assert prepared.resolve(strict=True) == prepared
    tree = tuple(prepared.rglob("*"))
    assert all(not p.is_symlink() for p in tree)
    assert {p.relative_to(prepared).as_posix() for p in tree if not p.is_dir()} == names
    files = {p: exact_live_leaf(prepared, p, 32 * 1024) for p in names}
    source = json.loads(files["go2rust-native-runewidth.json"])
    assert source["direct_checked_calls"] == 1 and source["full_go_package_ordinal"] == 79
    archived = ev / "prepared-bridge"
    archived.mkdir(mode=0o700)
    for name, body in sorted(files.items()):
        (archived / name).parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        runner.put(archived, name, body)

    (work / "neutral").mkdir(mode=0o700)
    native_src = work / "bridge-native.go"
    native_src.write_text(BRIDGE_GO, encoding="utf-8")
    runner.put(ev, "bridge-native.go.source", native_src.read_bytes())
    native = work / "go-bridge"
    compiler_env = {"PATH": "/usr/bin:/bin", "HOME": env["HOME"], "TMPDIR": env["TMPDIR"],
                    "LC_ALL": "C", "TZ": "UTC"}

    def run(label, argv, cwd, child_env):
        return runner.success(runner.command(label, argv, cwd, child_env, work, ev,
                                             timeout=55, limit=32 * 1024), label)

    assert run("bridge-go-build", [go, "build", "-buildvcs=false", "-o", native, native_src],
               donor, env) == (b"", b"")
    version, err = run("bridge-rustc-version", [rustc, "-vV"], work / "neutral", compiler_env)
    assert not err and b"\nrelease: 1.93.1\n" in version and b"\nhost: x86_64-unknown-linux-gnu\n" in version
    sysroot, err = run("bridge-rustc-sysroot", [rustc, "--print", "sysroot"], work / "neutral", compiler_env)
    assert not err and Path(sysroot.decode().strip()).resolve(strict=True) / "bin" / "rustc" == rustc
    rustc_sha = runner.digest(rustc)
    modes = {"go": native}
    rust_src = {n: files["src/" + n] for n in BRIDGE_RUST}
    for profile, opts in [
        ("debug", ["-Copt-level=0", "-Cdebug-assertions=yes", "-Coverflow-checks=yes"]),
        ("release", ["-Copt-level=3", "-Cdebug-assertions=no", "-Coverflow-checks=no"]),
    ]:
        root = work / ("bridge-" + profile)
        root.mkdir(mode=0o700)
        for name, body in rust_src.items():
            runner.put(root, name, body)
        assert all(exact_live_leaf(root, n, 32 * 1024) == b for n, b in rust_src.items())
        # Keep any compiler warnings in the build receipt. The direct
        # executions below, not rustc diagnostics, require empty stderr.
        run("bridge-" + profile + "-compile", [rustc, "--edition=2021", "--crate-name", "prepared_width",
                                             "--emit=link=width,dep-info=width.d", *opts, "bridge_main.rs"],
            root, compiler_env)
        deps = exact_live_leaf(root, "width.d", 8192)
        linked, = [line.removeprefix(b"width: ").split() for line in deps.splitlines() if line.startswith(b"width: ")]
        assert len(linked) == len(rust_src) and set(linked) == {x.encode() for x in rust_src}
        assert all(exact_live_leaf(root, n, 32 * 1024) == b for n, b in rust_src.items())
        modes[profile] = root / "width"
        runner.put(ev, "bridge-" + profile + ".d", deps)

    results = {}
    for start, next_locale, baseline in [("C", "ja_JP.UTF-8", 10), ("ja_JP.UTF-8", "C", 12)]:
        label = "narrow" if start == "C" else "wide"
        # Direct execution has no Go/toolchain on PATH and no source/module
        # tree in cwd. The Rust driver changes its locale in its single main thread.
        direct = {"PATH": "", "HOME": env["HOME"], "TZ": "UTC", "LC_ALL": start}
        stdout, stderr = run("bridge-" + label + "-go", [native, next_locale], work / "neutral", direct)
        assert not stderr
        measured = [tuple(map(int, row.split())) for row in stdout.splitlines()]
        assert [n for n, _ in measured] == [0, 18, 19, 20, 21]
        assert measured[0][1] == 0 and measured[1][1] == baseline and measured[2][1] > baseline
        for profile in ("debug", "release"):
            assert run("bridge-" + label + "-" + profile, [modes[profile], next_locale],
                       work / "neutral", direct) == (stdout, b"")
        results[label] = {"startup_lc_all": start, "lc_all_changed_before_first_use": next_locale,
                          "rows": measured, "matched_stdout_sha256": sha(stdout)}
    for profile in ("debug", "release"):
        assert all(exact_live_leaf(modes[profile].parent, n, 32 * 1024) == b for n, b in rust_src.items())
    assert all(exact_live_leaf(prepared, n, 32 * 1024) == b and
               exact_live_leaf(archived, n, 32 * 1024) == b for n, b in files.items())
    assert runner.digest(rustc) == rustc_sha
    assert native_src.read_text(encoding="utf-8") == BRIDGE_GO
    runner.record(ev, "prepared-bridge-result.json", {
        "scope": "authored direct driver of exact generated Runewidth bridge and typed original cli/error.go:165 expression",
        "files": {n: {"bytes": len(b), "sha256": sha(b)} for n, b in sorted(files.items())},
        "physical_rustc_sha256": rustc_sha, "native_driver_sha256": sha(BRIDGE_GO.encode()),
        "profiles": ["debug", "release"], "results": results,
        "original_rust_test_or_complete_gojq_executed": False,
    })


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("gojq", "mod-cache", "go", "rustc", "work", "evidence"):
        parser.add_argument("--" + name, type=Path, required=True)
    a = parser.parse_args()
    assert __debug__
    donor, cache, go = (x.resolve(strict=True) for x in (a.gojq, a.mod_cache, a.go))
    rustc = a.rustc.absolute()
    assert rustc.resolve(strict=True) == rustc and rustc.is_file() and rustc.name == "rustc"
    work, ev = (x.absolute() for x in (a.work, a.evidence))
    owned = (REPO, donor, cache, work, ev)
    assert len(set(owned)) == len(owned)
    assert all(not x.is_relative_to(y) for x in owned for y in owned if x != y)
    assert go.is_file() and go.name == "go"
    for d in (work, ev):
        d.mkdir(mode=0o700)
        assert d.resolve(strict=True) == d
    for name in ("home", "tmp", "gocache", "gopath"):
        (work / name).mkdir(mode=0o700)
    env = {"PATH": str(go.parent) + ":/usr/bin:/bin", "HOME": str(work / "home"),
           "TMPDIR": str(work / "tmp"), "GOTMPDIR": str(work / "tmp"),
           "GOCACHE": str(work / "gocache"), "GOMODCACHE": str(cache), "GOPATH": str(work / "gopath"),
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "-mod=readonly",
           "GOEXPERIMENT": "", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
           "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "GOVCS": "*:off",
           "LC_ALL": "C", "TZ": "UTC", "GOMAXPROCS": "2",
           "GO2RUST_PINNED_GOJQ_SOURCE": str(donor),
           "GO2RUST_PINNED_GOJQ_RUNES": str(work / "graph.json"),
           "GO2RUST_PINNED_GOJQ_RUNES_ORDER": str(work / "retained.json"),
           "GO2RUST_PINNED_GOJQ_RUNES_BRIDGE": str(work / "prepared")}

    runner = load_runner()
    inputs = checkout(runner, env)
    original = runner.authentic_inputs(donor, env)
    pin = json.loads(exact_live_leaf(REPO, "internal/compiler/runtime/native_runewidth_source.json", 32 * 1024))
    provider_pin = pin["verified_native_graph"]
    assert provider_pin["original_commit"] == runner.DONOR and provider_pin["original_tree"] == runner.TREE
    assert [p["path"] for p in pin["roles"]] == [WIDTH, GRAPHEME]
    tool_sha = runner.digest(go)
    runner.record(ev, "binding-inputs.json", {"compiler": inputs, "original_commit": runner.DONOR,
        "original_tree": runner.TREE, "original_files": original, "physical_go_sha256": tool_sha})

    def run(label, argv, *, cwd=donor, timeout=45, limit=12 * 1024, keep=ev):
        return runner.success(runner.command(label, argv, cwd, env, work, keep,
                                             timeout=timeout, limit=limit), label)

    assert run("go-version", [go, "version"]) == (b"go version go1.26.3 linux/amd64\n", b"")
    assert run("offline-verified-modules", [go, "mod", "verify"]) == (b"all modules verified\n", b"")
    scratch = work / "raw-list"
    scratch.mkdir(mode=0o700)
    raw, err = run("go-production-graph", [go, "list", "-buildvcs=false", "-deps", "-json", "./cmd/gojq"],
                   timeout=60, limit=384 * 1024, keep=scratch)
    assert not err
    records = list(runner.json_records(raw))
    assert len(records) == 89 and records[-1]["ImportPath"] == ROOT
    rows = {}
    roles = {}
    for record in records:
        name = record["ImportPath"]
        assert name not in rows and len(name) <= 128 and not record.get("ForTest") and not record.get("ImportMap")
        dependencies = record.get("Imports", [])
        assert len(set(dependencies)) == len(dependencies)
        rows[name] = sorted(dependencies)
        if name not in (WIDTH, GRAPHEME):
            continue
        role, = (r for r in pin["roles"] if r["path"] == name)
        m = record["Module"]
        directory = cache / (name + "@" + role["version"])
        assert record["Dir"] == m["Dir"] == str(directory) and not m.get("Replace") and record["DepOnly"]
        assert [m[key] for key in ("Path", "Version", "GoVersion", "Sum", "GoModSum")] == [
            name, role["version"], role["go_language"], role["module_sum"], role["go_mod_sum"]]
        assert record["GoFiles"] == [f["path"] for f in role["files"] if f["role"] == "production"]
        roles[name] = {"module": {k: m[k] for k in ("Path", "Version", "GoVersion", "Sum", "GoModSum")},
                       "role_sha": {f["path"]: f["sha256"] for f in role["files"]}}
    assert set(roles) == {WIDTH, GRAPHEME}
    normalized = json.dumps(rows, sort_keys=True, separators=(",", ":")).encode()
    assert sha(normalized) == provider_pin["production_graph_sha256"]
    order = ordered_graph(rows, provider_pin)
    retained = [n for n in order if n not in roles]
    assert len(retained) == 87
    at = order.index(WIDTH)
    assert at == 78 and order[at - 1] == "github.com/itchyny/timefmt-go" and order[at + 1] == "gopkg.in/yaml.v3"
    (work / "graph.json").write_bytes(raw)
    (work / "retained.json").write_text(json.dumps(retained))
    runner.record(ev, "graph.json", {"canonical_production_graph": rows, "normalized_sha256": sha(normalized),
                                    "go_spec_init_order": order, "retained_hypothetical_order": retained,
                                    "external_roles_awaiting_other_gates": roles})

    def checked_roles():
        return {p["path"]: {
            f["path"]: sha(exact_live_leaf(cache / (p["path"] + "@" + p["version"]), f["path"], f["bytes"]))
            for f in p["files"]} for p in pin["roles"]}

    observed = checked_roles()
    assert observed == {name: r["role_sha"] for name, r in roles.items()}
    # The pinned original caller remains a native comparator, separate from
    # the compiler's prospective binding and from any future Rust test run.
    native, err = run("native-original-cli-offset", [go, "test", "-json", "-count=1", "-timeout=2m",
                      "-run", "^" + ORIGINAL_ROOT + "$", "./cli"], timeout=135, limit=96 * 1024)
    assert not err
    native_events = list(runner.json_records(native))
    started = [r["Test"] for r in native_events if r["Action"] == "run" and "Test" in r]
    passed = [r["Test"] for r in native_events if r["Action"] == "pass" and "Test" in r]
    assert len(started) == 33 and len(set(started)) == 33 and sorted(started) == sorted(passed)
    assert started[0] == ORIGINAL_ROOT and all(n.startswith(ORIGINAL_ROOT + "/") for n in started[1:])
    assert not any(r["Action"] in ("fail", "skip") for r in native_events)

    frozen = work / "frozen-compiler"
    files = freeze_compiler(runner, env, inputs["compiler_commit"], frozen)
    check_frozen_compiler(frozen, files)
    compiler_manifest = {"compiler_commit": inputs["compiler_commit"], "compiler_tree": inputs["compiler_tree"],
                         "compiled_from_private_snapshot": True, "files": files}
    runner.record(ev, "frozen-compiler-inputs.json", compiler_manifest)
    stdout, err = run("original-typed-binding", [go, "test", "-json", "-count=1", "-timeout=5m",
                "-tags=gojq_runewidth_binding_probe", "-run", "^" + SELECTOR + "$", "./internal/compiler"],
                cwd=frozen, timeout=330, limit=64 * 1024)
    assert not err
    check_frozen_compiler(frozen, files)
    events = list(runner.json_records(stdout))
    for action in ("run", "pass"):
        assert [event["Test"] for event in events if event["Action"] == action and "Test" in event] == [SELECTOR]
    assert not any(r["Action"] in ("fail", "skip") for r in events)
    assert b"verified original cli/error.go:165, Go graph=89, Runewidth=79" in stdout
    verify_prepared_bridge(runner, go, rustc, donor, env, work, ev, work / "prepared")
    assert runner.authentic_inputs(donor, env) == original and checkout(runner, env) == inputs
    assert checked_roles() == observed and (work / "graph.json").read_bytes() == raw
    assert runner.digest(go) == tool_sha
    runner.record(ev, "recognized-binding.json", {
        "original_caller": "cli/error.go:165 direct exact runewidth.StringWidth",
        "compiler": inputs, "real_original_provider_file_hashes": observed, "physical_go_sha256": tool_sha,
        "frozen_compiler_inputs_sha256": runner.digest(ev / "frozen-compiler-inputs.json"),
        "frozen_compiler_files_verified_before_and_after": len(files),
        "original_go_package_initialization_rank": 79,
        "native_original_cli_root": ORIGINAL_ROOT, "native_original_cli_children": started[1:],
        "native_original_cli_test_input": original["cli/error_test.go"],
        "generated_rust_original_test_or_command_executed": False,
        "separate_prepared_bridge_result_sha256": runner.digest(ev / "prepared-bridge-result.json"),
        "emission_status": "prepared provider and checked exact expression, not compiler phase installation",
    })


if __name__ == "__main__":
    main()
