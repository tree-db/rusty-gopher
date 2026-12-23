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
import tempfile

BRANCH = "coverage/gojq-integrated-closed-init"
QUERY = ".foo"
INPUT = b'{"foo":128}\n'
WANT = b"128\n"
HEAP_PROFILE = "go1.26.3-linux-amd64-v1-heap"
HEAP_GO_FLAG = "-gcflags=all=-d=variablemakethreshold=0"
CASES = (("command", "./cmd/gojq", "omit"), ("cli-suite", "./cli", "unit-examples"))
TIMEFMT_PIN_SHA256 = "07684d1b29c80bac2299479acdc5b1118329044004ddd6ed1310e30178423028"
TIMEFMT_PIN = Path(__file__).with_name("timefmt-v0.1.6.whole-module.json")
TIMEFMT_PACKAGE = "github.com/itchyny/timefmt-go"
TIMEFMT_VERSION = "v0.1.6"
TIMEFMT_PRODUCTION = ("format.go", "parse.go", "timefmt.go")
TIMEFMT_NOTICE = "licenses/external/LICENSE"
TIMEFMT_NOTICE_SHA256 = "ed76be872cfa9127de7290be8aaf7d2400790e69d684bc655b020481eba0c95a"
WHOLE_MODULE_SOURCE_ROOT = ("src", "ported", "@modules")
TIMEFMT_LOGICAL_ROOT = f"@modules/{TIMEFMT_PACKAGE}@{TIMEFMT_VERSION}"
WHOLE_EXTRA_FILES = frozenset(tuple(x.split("/")) for x in (
    TIMEFMT_NOTICE,
    *(f"src/ported/{TIMEFMT_LOGICAL_ROOT}/{x.removesuffix('.go')}.rs" for x in TIMEFMT_PRODUCTION),
))
WHOLE_EXTRA_DIRS = frozenset(
    leaf[:depth] for leaf in WHOLE_EXTRA_FILES for depth in range(1, len(leaf))
)


def whole_project_path(path, directory):
    # The app's physical module namespace is a closed subtree: no extra
    # regular file, alternate dependency, or similarly named directory.
    if path[:3] == WHOLE_MODULE_SOURCE_ROOT or path[:1] == ("licenses",):
        return path in (WHOLE_EXTRA_DIRS if directory else WHOLE_EXTRA_FILES)
    return None


# Authored filters on the same native binary as the untouched CLI replay.
# The original TestCliRun rows and matched Rust application are separate.
NATIVE_SIGNED_COPYSIGN = (
    ("decimal-and-integer-custody", "map(copysign(1; .))", b"[-0,-0.0,0,0.0,2,-2,9223372036854775808,-9223372036854775809,1e500,-1e500]\n", b"[1,-1,1,1,1,-1,1,-1,1,-1]\n"),
    ("constructed-opposite-quiet-nan", "nan as $p | (-(nan)) as $n |\n[copysign(1; $p), copysign(1; $n),\n copysign(copysign(1; $p); $n),\n copysign(1; copysign($p; $n)), copysign(1; copysign($n; $p))]", None, b"[1,-1,-1,-1,1]\n"),
    ("fromjson-retains-original-number-routes", "map(fromjson | copysign(1; .))", b"[\"-0\",\"-0.0\",\"1e500\",\"-1e500\"]\n", b"[1,-1,1,-1]\n"),
)


def native_signed_copysign(run, binary, work, evidence, direct, api):
    before = api["digest"](binary)
    signed = []
    for name, query, input_bytes, want in NATIVE_SIGNED_COPYSIGN:
        label = "go-authored-copysign-" + name
        argv = [binary, "-c", "-L", work / "empty-modules"]
        if input_bytes is None:
            argv.append("-n")
        argv.append(query)
        out, err = api["success"](run(label, argv, cwd=work / "job", runner=direct,
                                            input_bytes=input_bytes, limit=16 * 1024, timeout=10), label)
        assert out == want and not err, label
        signed.append(dict(case=name, filter=query, input_sha256=api["sha"](input_bytes)
                           if input_bytes is not None else None,
                           null_input=input_bytes is None, raw_capture=label,
                           stdout_sha256=api["sha"](out), stderr_sha256=api["sha"](err), exit_status=0))
    assert api["digest"](binary) == before
    receipt = "native-go-authored-copysign-signs.json"
    api["record"](evidence, receipt, dict(
        scope="three authored GoJQ filters on the same unchanged native CLI binary",
        selector="./cmd/gojq", donor_commit=api["DONOR"], donor_tree=api["TREE"],
        original_suite_credit=0, runtime_qualified_rust=False, native_binary_sha256=before, cases=signed,
    ))
    return api["digest"](evidence / receipt)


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


def replay_operational_alpha(run, binary, work, mode, direct, api):
    # Authentic inputs are supplied via the original CLI, never from
    # the translated source tree. This file did not exist at translation.
    inputs, expected = api["ALPHA_INPUT"], api["ALPHA_OUTPUT"]
    assert set(inputs) == set(expected) == {"file", "stdin"}
    cwd = work / ("closed-init-" + mode + "-isolated-alpha")
    cwd.mkdir(mode=0o700)
    f = cwd / "fresh-input-after-translation.json"
    with f.open("xb") as stream:
        assert stream.write(inputs["file"]) == len(inputs["file"])
    executions = {}

    def observe(use, args, stdin):
        label = "closed-init-" + mode + "-alpha-" + use
        out, err = api["success"](run(label, [binary, "-c", "-L", work / "empty-modules",
                                              api["QUERY"], *args],
                                     cwd=cwd, runner=direct, input_bytes=stdin, timeout=15,
                                     limit=16 * 1024, measure_rss=True), label)
        assert out == expected[use] and not err, label
        executions[use] = {"input_sha256": api["sha"](inputs[use]),
                           "stdout_sha256": api["sha"](out), "stderr_sha256": api["sha"](err),
                           "exit_status": 0, "raw_capture": label}

    observe("file", [f], None)
    assert not f.is_symlink() and f.read_bytes() == inputs["file"]
    assert sorted(p.name for p in cwd.iterdir()) == [f.name]
    # The stdin run finds no source fixture at all, not merely no file
    # argument to a binary that could have retained the first path.
    f.unlink()
    observe("stdin", [], inputs["stdin"])
    assert not list(cwd.iterdir())
    cwd.rmdir()
    return executions


def physical_whole_timefmt(frozen, manifest, sha):
    raw = TIMEFMT_PIN.read_bytes()
    assert sha(raw) == TIMEFMT_PIN_SHA256
    pin = json.loads(raw)["dependency"]
    package = TIMEFMT_PACKAGE
    assert (pin["module"], pin["version"]) == (package, TIMEFMT_VERSION)
    [notice] = [x["sha256"] for x in pin["files"] if x["path"] == "LICENSE" and x["role"] == "inert"]
    assert notice == TIMEFMT_NOTICE_SHA256 == sha(frozen[TIMEFMT_NOTICE])
    dep = json.loads(frozen["go2rust-external-source.json"])
    assert dep["schema"] == "go2rust-external-source/v2" and dep["dependency"] == pin
    assert dep["scope"] == "whole ordinary module-root production source; no runtime claim"
    production = {x["path"]: x["sha256"] for x in pin["files"] if x["role"] == "production"}
    assert set(production) == set(TIMEFMT_PRODUCTION)
    inactive = {x["path"] for x in pin["files"] if x["role"] == "inactive-test"}
    assert sorted(dep["selected_production_files"]) == sorted(production)
    assert sorted(dep["inactive_original_dependency_tests"]) == sorted(inactive)
    calls = dep["direct_resolved_calls"]
    assert all(type(n) is int for n in calls.values())
    assert calls == {"github.com/itchyny/gojq::Format": 2, "github.com/itchyny/gojq::Parse": 1}
    identities = {f"{TIMEFMT_LOGICAL_ROOT}/{path}": h for path, h in production.items()}
    rows = [row for row in manifest["files"] if row["package"] == package]
    assert len(rows) == len(identities) and {row["go"] for row in rows} == set(identities)
    tag = "p_" + sha(package.encode())[:16]
    group = "src/groups/" + tag + "/mod.rs"
    [mod] = [line for line in frozen["src/main.rs"].decode().splitlines()
             if line == f'#[path="groups/{tag}/mod.rs"] pub mod {tag};']
    assert mod and group in frozen
    out = {group}
    for row in rows:
        go = row["go"]
        leaf = "src/ported/" + go.removesuffix(".go") + ".rs"
        name = "f_" + sha(go.encode())[:16]
        assert row["role"] == "production" and row["sha256"] == identities[go] and row["rust"] == leaf
        assert leaf in frozen
        [declaration] = [line for line in frozen[group].decode().splitlines()
                         if line == f'#[path="../../{leaf.removeprefix("src/")}"] mod {name};']
        assert declaration
        out.add(leaf)
    return out, dep


def compile_operational(run, output, work, job, evidence, direct, rust_bin, original, expected, api, provider_seed,
                        *, exact_heap_command=False):
    helper = runpy.run_path(str(Path(__file__).with_name("verify-raw-base64.py")))
    def snap(root):
        return helper["snapshot"](root, path_policy=whole_project_path if exact_heap_command else None)

    def restore(root, values):
        helper["restore"](root, values, path_policy=whole_project_path if exact_heap_command else None)

    record, put, sha, digest, success = (api[k] for k in ("record", "put", "sha", "digest", "success"))
    frozen = snap(output)
    archive = evidence / "closed-init-command-generated"
    restore(archive, frozen)
    record(evidence, "closed-init-command-generated.json",
           {name: sha(content) for name, content in sorted(frozen.items())})
    plain_manifest = (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                      b'edition = "2021"\npublish = false\n')
    provider = None
    if frozen["Cargo.toml"] != plain_manifest:
        provider = runpy.run_path(str(Path(__file__).with_name("verify-closed-init-rust-provider.py")))
        provider["check_project"](frozen)
    if exact_heap_command:
        assert provider is not None and provider_seed is not None
        append = json.loads(frozen["go2rust-append-profile.json"])
        assert append["profile"] == HEAP_PROFILE and append["oracle_go_flag"] == HEAP_GO_FLAG
        assert not append.get("selection_goflags") and not append.get("selection_cgo_enabled")
        record(evidence, "closed-init-matched-heap-profile.json", append)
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
    if exact_heap_command:
        whole_linked, whole = physical_whole_timefmt(frozen, m, sha)
        required |= whole_linked
        record(evidence, "closed-init-timefmt-source.json", whole)
    vendor_destination = work / "closed-init-sealed-rust-vendor"
    vendor = None
    config = b""
    if provider is not None:
        required.add("src/go_big_int.rs")
        vendor, inventory, config = provider["freeze_vendor"](provider_seed, vendor_destination)
        record(evidence, "closed-init-rust-provider.json", {
            "mode": "sealed BigInt production vendor",
            "cargo_manifest_sha256": sha(frozen["Cargo.toml"]),
            "lock_sha256": sha(frozen["Cargo.lock"]),
            "cargo_source_config_sha256": sha(config),
            "inventory": inventory,
        })
    for mode in ("debug", "release"):
        crate, target, home = (work / ("closed-init-" + mode + suffix)
                               for suffix in ("-crate", "-target", "-cargo"))
        restore(crate, frozen)
        home.mkdir(mode=0o700)
        assert not os.path.lexists(target) and snap(archive) == frozen
        target_flags = []
        if vendor is not None:
            cfg = home / "config.toml"
            with cfg.open("xb") as stream:
                wrote = stream.write(config)
            assert wrote == len(config)
            target_flags = ["--bin", "go2rust-output", "--message-format=json"]
        try:
            flags = ["--release"] if mode == "release" else []
            build_log, _ = success(run("closed-init-" + mode + "-build",
                        [tools / "cargo", "build", "--offline", "--locked", *target_flags, *flags],
                        cwd=crate, runner=rust | dict(CARGO_HOME=str(home), CARGO_TARGET_DIR=str(target)),
                        timeout=120, limit=512 * 1024, measure_rss=True), "Rust build " + mode)
            if vendor is None:
                binary = target / mode / "go2rust-output"
                assert binary.resolve(strict=True) == binary and stat.S_ISREG(binary.lstat().st_mode)
                dep, linked = exact_link(binary.with_suffix(".d"), binary, crate, frozen, required, helper, sha)
            else:
                binary, linked_dep, linked_binary = provider["fresh_executable"](
                    build_log, target, mode, crate, vendor_destination, digest)
                dep, linked = exact_link(linked_dep, linked_binary, crate, frozen, required, helper, sha)
            put(evidence, "closed-init-" + mode + ".rustc-dep-info", dep)
            out, err = success(run("closed-init-" + mode + "-foo",
                                   [binary, "-c", "-L", work / "empty-modules", QUERY],
                                   cwd=job, runner=direct, input_bytes=INPUT, timeout=15,
                                   limit=16 * 1024, measure_rss=True), "Rust GoJQ .foo " + mode)
            assert out == WANT and not err
            primary = replay_operational_alpha(run, binary, work, mode, direct, api)
            result[mode] = {"binary_sha256": digest(binary), "dependency_file_sha256": sha(dep),
                            "linked_sources": linked, "stdout_sha256": sha(out), "exit_status": 0,
                            "alpha_original_cli": primary}
            record(evidence, "closed-init-" + mode + "-foo-proof.json", result[mode])
        finally:
            assert snap(crate) == snap(archive) == frozen
            if vendor is not None:
                assert (home / "config.toml").read_bytes() == config
                assert provider["exact_inventory"](vendor_destination) == vendor
    return result


def whole_command_flags(api):
    assert api["digest"](TIMEFMT_PIN) == TIMEFMT_PIN_SHA256
    return ["--append-profile", HEAP_PROFILE, "--closed-wall-calendar-utc",
            "--whole-external-source-pin", TIMEFMT_PIN.resolve(strict=True)]


def archive_closed_init_only_translation(output, evidence, api):
    # Custody only. This profile admits no external source/module policy,
    # Cargo vendor or build outputs. Publish only a fully checked snapshot.
    helper = runpy.run_path(str(Path(__file__).with_name("verify-raw-base64.py")))
    frozen = helper["snapshot"](output)
    assert "Cargo.toml" in frozen and "go2rust-manifest.json" in frozen
    assert all(not part.startswith(".") for path in frozen for part in path.split("/"))
    name = "closed-init-only-command-generated"
    final = evidence / name
    with tempfile.TemporaryDirectory(prefix=".closed-init-only-", dir=evidence) as temp:
        staged = Path(temp) / "crate"
        helper["restore"](staged, frozen)
        assert not os.path.lexists(final)
        staged.rename(final)
    inventory = {path: {"sha256": api["sha"](raw), "bytes": len(raw)}
                 for path, raw in sorted(frozen.items())}
    receipt = name + ".json"
    api["record"](evidence, receipt, inventory)
    return {"generated_file_count": len(inventory), "generated_evidence_dir": name,
            "generated_inventory_receipt_sha256": api["digest"](evidence / receipt)}


def compare_closed_init_only_command(run, compiler, donor, work, evidence, api):
    # Same unchanged command as the matched-profile attempt, with only the
    # closed-init feature flag. This is a separate translator observation,
    # never a runtime result or an authorization to install native owners.
    label = "translate-closed-init-only-command"
    output = work / "closed-init-only-command-rust"
    assert not os.path.lexists(output)
    flags = ["--closed-package-init"]
    binary = api["digest"](compiler)
    result = run(label, [
        compiler, "translate", "--source", donor, "--package", "./cmd/gojq", "--tests", "omit",
        "--rust-layout", "legacy", "--postprocess", "none", *flags, "--out", output,
    ], timeout=120, limit=512 * 1024, measure_rss=True)
    row = api["translation_result"](label, result, output)
    assert api["digest"](compiler) == binary
    if row["exit_status"] == 0:
        row.update(archive_closed_init_only_translation(output, evidence, api))
    name = "closed-init-only-command.json"
    api["record"](evidence, name, dict(
        row, profile="explicit-closed-init-only-command", selector="./cmd/gojq", test_mode="omit",
        verified_feature_flags=flags, compiler_sha256=binary, donor_commit=api["DONOR"],
        donor_tree=api["TREE"], runtime_qualified=False,
    ))
    return api["digest"](evidence / name)


def probe_whole_native_command(run, compiler, donor, work, evidence, api):
    output = work / "whole-native-owner-frontier-rust"
    assert not os.path.lexists(output)
    flags = whole_command_flags(api)
    label = "translate-whole-native-owner-frontier"
    raw = run(label, [compiler, "translate", "--source", donor, "--package", "./cmd/gojq",
                      "--tests", "omit", "--rust-layout", "legacy", "--postprocess", "none",
                      "--closed-package-init", *flags, "--out", output],
              timeout=120, limit=512 * 1024, measure_rss=True)
    row = api["translation_result"](label, raw, output)
    if row["exit_status"] == 0:
        # Record real output without mislabelling a translation as an
        # executed app. The existing qualified launch path still owns it.
        helper = runpy.run_path(str(Path(__file__).with_name("verify-raw-base64.py")))
        frozen = helper["snapshot"](output, path_policy=whole_project_path)
        mapped, _ = physical_whole_timefmt(frozen, json.loads(frozen["go2rust-manifest.json"]), api["sha"])
        helper["restore"](evidence / "closed-init-command-generated", frozen, path_policy=whole_project_path)
        inventory = {k: api["sha"](v) for k, v in sorted(frozen.items())}
        api["record"](evidence, "whole-native-owner-generated.json", inventory)
        row["generated_files"] = len(inventory)
        row["mapped_timefmt_provider_files"] = sorted(mapped)
        row["timefmt_notice_sha256"] = inventory[TIMEFMT_NOTICE]
    row["runtime_qualified"] = False
    row["whole_auxiliary_source"] = "authenticated original Timefmt v0.1.6"
    row["closed_init_only_comparison_receipt_sha256"] = compare_closed_init_only_command(
        run, compiler, donor, work, evidence, api)
    api["record"](evidence, "whole-native-owner-frontier.json", row)
    return row


def frontier(run, compiler, donor, work, evidence, direct, rust_bin, original, expected, api, provider_seed=None,
             *, exact_heap_command=False):
    attempts, state, results = {}, {"complete_original_rust_cli_suite": False,
                                   "scope": "actual unchanged GoJQ explicit closed init plus optional .foo runtime"}, {}
    state["attempts"] = attempts
    flags = []
    cases = CASES
    if exact_heap_command:
        assert provider_seed is not None
        flags = whole_command_flags(api)
        cases = CASES[:1]
        state["scope"] = "one actual unchanged GoJQ command with matched heap Go/Rust alpha and .foo"
        state["expected_append_profile"] = HEAP_PROFILE
    try:
        if exact_heap_command:
            state["closed_init_only_comparison_receipt_sha256"] = compare_closed_init_only_command(
                run, compiler, donor, work, evidence, api)
        for label, selector, selection in cases:
            output = work / ("closed-init-" + label + "-rust")
            assert not os.path.lexists(output)
            step = "translate-closed-init-" + label
            result = run(step, [
                compiler, "translate", "--source", donor, "--package", selector, "--tests", selection,
                "--rust-layout", "legacy", "--postprocess", "none", "--closed-package-init", *flags, "--out", output,
            ], timeout=120, limit=512 * 1024, measure_rss=True)
            decision = api["translation_result"](step, result, output,
                                                 closed_init_library=(label == "cli-suite"))
            if decision["exit_status"] == 0:
                results[label] = output
                decision["state"] = "emitted"
            attempts[label] = {"selector": selector, "test_mode": selection,
                               "verified_flag": "--closed-package-init", **decision}
        if "command" in results:
            state["command_foo_debug_and_release"] = compile_operational(
                run, results["command"], work, work / "job", evidence, direct,
                rust_bin, original, expected, api, provider_seed, exact_heap_command=exact_heap_command)
    finally:
        api["record"](evidence, "closed-init-frontier.json", state)
    return state
