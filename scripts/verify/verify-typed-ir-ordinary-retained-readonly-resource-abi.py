#!/usr/bin/env python3
"""Pure rejoin of the completed #897 actual private Rust ABI/formatter proof.

All archive bytes and actual process records are historical evidence only.
Never run any archived binary, compiler, Go, Rust, Cargo, test or app here.
The previous completed B ordinary source/transcript proof is restored and
independently checked first by the corresponding pure B normal step.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import posixpath
import re
import stat
import types
import zipfile

ARCHIVE = {"id": 17821072138, "bytes": 3764450,
           "sha256": "462a5ca0c08f8433e19a72aa35a610a50a4fbff498c44abc94eabe1fefc552e4"}
LEDGER = "testdata/typed_ir/dual_local_resource_neutral/verify/historical-pr897-private-abi-member-ledger.json"
LEDGER_PIN = {"bytes": 16515, "sha256": "c3e2a93c501e57d89c22334e71e71aa073b3f49799bbfa8df3a867cda7f8869b"}
PRIOR_PIN = {"bytes": 338485, "sha256": "b10748eeef3a08aa3b42bb92e352076baf75d1aa735c994ba505eb248660ab02"}
RESULT_PIN = {"bytes": 73363, "sha256": "d96618658661548dd3e0f8c12404ce5bcb426e5b8a8489bc55f554c99cde41e6"}
PRIVATE_PIN = {"bytes": 31459, "sha256": "95b783f1db2e6e058aca98dd12de5a49485946b2ae732b15060d3958ae3c9287"}
ACTUAL_PROOF = "9994a14835aec20228e539c7ed840ee65fd04503a2364074299f33db8040a01f"
OLD_PRIOR = Path("/home/runner/work/_temp/ordinary-local-resources-proof")
OLD_ABI = PurePosixPath("/home/runner/work/_temp/ordinary-local-resources-abi-proof")
OLD_STAGE = OLD_ABI / "private-abi-crate"
OLD_TOOL = PurePosixPath("/home/runner/.rustup/toolchains/1.93.1-x86_64-unknown-linux-gnu/bin")
PINS = {
    "neutral-dual-local-resource-custody.py": "778468a4603aee37ee323f07225fa4731a9b744f1177a623769cb89969e4b16a",
    "neutral-dual-local-resource-process.py": "3e0b2b7f5acadbfc4fc6352583183d6eb7eed65c8642087fdf6aa5e892ceee80",
    "neutral-dual-local-resource-typed-use.py": "946f342cca7bd8754904d7cea7381c2f92687323bea5fe546ab767a81edd30f0",
    "neutral-dual-local-resource-physical.py": "a8ca84c431831cf34666a6a350240fd1cd465a9d6c59e2688c10137a4b3852d5",
    "neutral-dual-local-resource-readonly-abi-binding.py": "7e41748c6f10e0cc8c948a2a7de776ccf1c22f414695f1d1e00e92fecdff0cd3",
    "neutral-dual-local-resource-readonly-abi-process.py": "736c64c3a617865634cb3853774d34e7ec4258c07d16db9dfbb5beb03c4eafe2",
    "qualify-typed-ir-ordinary-dual-local-resources.py": "6740c34e0850ed4f9256b782775a9f575e9284b1105106a6b06fe895dbd7143a",
    "qualify-typed-ir-ordinary-readonly-resource-abi.py": "67a26f12607d1f4e4afdf47287b9d71f73e9532e2a4925b284bd2c65be22d366",
}
CHECKS = ("cargo-path", "rustc-path", "cargo-version", "rustc-version", "cargo-metadata",
          "debug-build", "debug-test", "debug-formatter-test",
          "release-build", "release-test", "release-formatter-test")


def need(ok, why):
    if not ok:
        raise ValueError(why)


def pin(data):
    return {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}


def file(path, limit=64 * 1024 * 1024):
    need(path.is_absolute() and path.resolve(strict=True) == path
         and stat.S_ISREG(path.lstat().st_mode)
         and path.stat().st_size <= limit, "different exact canonical physical file: " + str(path))
    raw = path.read_bytes()
    need(len(raw) <= limit, "different bounded retained input")
    return raw


def directory(path):
    need(path.is_absolute() and path.resolve(strict=True) == path
         and stat.S_ISDIR(path.lstat().st_mode), "different canonical physical proof directory")
    return path


def unique_json(raw):
    def pairs(items):
        out = {}
        for k, v in items:
            need(k not in out, "duplicate retained JSON key")
            out[k] = v
        return out
    return json.loads(raw, object_pairs_hook=pairs,
                      parse_constant=lambda _: (_ for _ in ()).throw(ValueError("unexpected retained JSON constant")))


def pinned(repository, name, load=True):
    path = repository / "scripts/verify" / name
    raw = file(path, 2 * 1024 * 1024)
    need(pin(raw)["sha256"] == PINS[name], "different exact previously successful verifier " + name)
    if not load:
        return
    module = types.ModuleType("retained_" + name.removesuffix(".py").replace("-", "_"))
    module.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), module.__dict__)
    return module


def restore_archive(repository, archive, out, custody):
    raw_ledger = file(repository / LEDGER)
    need(pin(raw_ledger) == LEDGER_PIN, "different independent exact actual ABI member ledger")
    rows = unique_json(raw_ledger)
    need(type(rows) is list and len(rows) == 99, "different exact actual ABI member count")
    wanted = {}
    for r in rows:
        need(type(r) is dict and set(r) == {"path", "bytes", "sha256", "mode", "dir"}
             and r["dir"] is False and type(r["bytes"]) is int and 0 <= r["bytes"] <= 32 * 1024 * 1024
             and r["mode"] in ("0o100444", "0o100644", "0o100755")
             and re.fullmatch(r"[0-9a-f]{64}", r["sha256"]) and r["path"] not in wanted,
             "different exact retained regular member row")
        custody.relative(r["path"])
        wanted[r["path"]] = r
    need(pin(file(archive, ARCHIVE["bytes"])) == {k: ARCHIVE[k] for k in ("bytes", "sha256")},
         "different exact actual private ABI artifact bytes")
    need(not os.path.lexists(out), "retained private evidence destination already exists")
    out.mkdir()
    with zipfile.ZipFile(archive) as z:
        infos = z.infolist()
        need(len(infos) == len(wanted) and len({i.filename for i in infos}) == len(infos)
             and set(i.filename for i in infos) == set(wanted),
             "different physical complete ABI ZIP roster")
        for i in infos:
            r = wanted[i.filename]
            mode = i.external_attr >> 16
            need(not i.is_dir() and stat.S_ISREG(mode) and oct(mode) == r["mode"]
                 and i.file_size == r["bytes"] and not (i.flag_bits & 1),
                 "different actual regular ABI ZIP member mode/extent")
            data = z.read(i)
            need(pin(data) == {"bytes": r["bytes"], "sha256": r["sha256"]},
                 "different exact actual retained ABI member bytes")
            dest = out / custody.relative(i.filename)
            dest.parent.mkdir(parents=True, exist_ok=True)
            with dest.open("xb") as stream:
                stream.write(data)
            # Preserve raw artifact mode in the independent ledger, but
            # the two historical test executables are never executable now.
            dest.chmod(0o444 if i.filename in ("abi-debug", "abi-release") else stat.S_IMODE(mode))
    for name in ("debug-input", "release-input"):
        root = out / name
        # Archive has regular members only. Restore exact authored input
        # directory immutability for current pure recheck, not an inferred
        # archived directory mode. No generated target directory exists.
        for d in custody.CASE_DIRS:
            (root / custody.relative(d)).chmod(0o555)
        root.chmod(0o555)
        custody.verify_process_input(repository, root)
    observed = custody.inventory(out)
    need(observed["files"] == {name: {"bytes": r["bytes"], "sha256": r["sha256"]} for name, r in wanted.items()},
         "different restored exact full member bytes")
    need(not os.path.lexists(out / "debug-target") and not os.path.lexists(out / "release-target")
         and all(stat.S_IMODE((out / n).stat().st_mode) == 0o444 and not os.access(out / n, os.X_OK)
                 for n in ("abi-debug", "abi-release")),
         "unexpected materialized historical executable target")
    return observed, wanted


def historical_path(word, relative_to=None):
    need(type(word) is str and word and not any(c in word for c in (" ", "\t", "\r", "\n", "\0", "\\", ":", "$", "#")),
         "different exact simple historical path token")
    p = PurePosixPath(word)
    need(p.as_posix() == word and all(x not in (".", "..") for x in p.parts)
         and posixpath.normpath(word) == word, "different canonical historical path spelling")
    if not p.is_absolute():
        need(relative_to is not None, "unexpected relative historical target")
        p = relative_to / p
    return p


def saved_status(out, label, custody):
    data = custody.raw(out / (label + ".stdout"))
    err = custody.raw(out / (label + ".stderr"))
    status = custody.checked_json(custody.raw(out / (label + ".status.json")))
    need(set(status) == {"argv", "cwd", "environment", "exit", "state",
                         "stdout_bytes", "stdout_sha256", "stderr_bytes", "stderr_sha256"}
         and type(status["argv"]) is list and status["argv"] and all(type(a) is str for a in status["argv"])
         and type(status["environment"]) is dict
         and type(status["exit"]) is int and status["exit"] == 0 and status["state"] == "exited"
         and pin(data) == {k: status["stdout_" + k] for k in ("bytes", "sha256")}
         and pin(err) == {k: status["stderr_" + k] for k in ("bytes", "sha256")},
         "different actual historical zero-exit raw process: " + label)
    return data, err, status


def command(status, argv, cwd, environment):
    need(status["argv"] == [str(a) for a in argv] and status["cwd"] == str(cwd)
         and status["environment"] == environment, "different actual original historical command/env")


def historical_tools(prior, out, custody, core, captured):
    raw = custody.checked_json(custody.raw(out / "ABI-TOOL-CUSTODY.json"))
    need(set(raw) == {"tools", "rust_environment", "test_environment", "same_retained_binary_hashes"}
         and raw["same_retained_binary_hashes"] is True
         and set(raw["tools"]) == core.RUST_TOOLS, "different actual retained Rust tool profile")
    prior_tools = custody.checked_json(custody.raw(prior / "TOOL-CUSTODY.json"))["rust_tools"]
    need(set(prior_tools) == core.RUST_TOOLS, "different earlier actual B Rust tool profile")
    paths = {}
    for name, row in raw["tools"].items():
        need(set(row) == {"path", "sha256"} and row["sha256"] == prior_tools[name]["sha256"]
             and re.fullmatch(r"[0-9a-f]{64}", row["sha256"]), "different historical same Rust tool hash")
        paths[name] = historical_path(row["path"])
    need(all(paths[n] == OLD_TOOL / n for n in ("cargo", "rustc", "rustdoc")),
         "different originally pinned Rust 1.93.1 tool identities")
    common = {"HOME": str(OLD_ABI / "rust-home"), "TMPDIR": str(OLD_ABI / "rust-tmp"),
              "LC_ALL": "C", "TZ": "UTC"}
    rust_env = common | {"PATH": str(OLD_ABI / "rust-tools"),
               "CARGO_HOME": str(OLD_ABI / "rust-cargo-home"), "RUSTC": str(paths["rustc"]),
               "RUSTDOC": str(paths["rustdoc"]), "CARGO_NET_OFFLINE": "true"}
    test_env = common | {"PATH": str(OLD_ABI / "empty-path")}
    need(raw["rust_environment"] == rust_env and raw["test_environment"] == test_env,
         "different actual historical Go-free compile/test environment custody")
    for name in ("cargo", "rustc"):
        log, err, status = captured[name + "-path"]
        need(err == b"" and log == (str(paths[name]) + "\n").encode("ascii")
             and len(status["argv"]) == 3 and status["argv"][1:] == ["which", name]
             and historical_path(status["argv"][0]).name == "rustup"
             and status["cwd"] == str(OLD_ABI)
             and status["environment"].get("RUSTUP_TOOLCHAIN") == "1.93.1"
             and status["environment"].get("LC_ALL") == "C" and status["environment"].get("TZ") == "UTC",
             "different original actual local Rust tool lookup record")
        log, err, status = captured[name + "-version"]
        command(status, [paths[name], "--version"], OLD_ABI, rust_env)
        need(err == b"" and log.startswith((name + " 1.93.1 ").encode("ascii")),
             "different original actual local Rust version")
    return paths, rust_env, test_env, raw


def historical_metadata(custody, captured, paths, rust_env):
    data, err, status = captured["cargo-metadata"]
    command(status, [paths["cargo"], "metadata", "--locked", "--offline", "--no-deps",
                     "--format-version=1", "--manifest-path", OLD_STAGE / "Cargo.toml"],
            OLD_STAGE, rust_env | {"CARGO_TARGET_DIR": str(OLD_ABI / "metadata-target")})
    need(err == b"", "different historical dependency-free metadata stderr")
    meta = custody.checked_json(data)
    need(type(meta["packages"]) is list and len(meta["packages"]) == 1
         and meta["workspace_root"] == str(OLD_STAGE)
         and meta["target_directory"] == str(OLD_ABI / "metadata-target"),
         "different actual original private Cargo workspace")
    pkg = meta["packages"][0]
    need(pkg["name"] == "go2rust-output" and pkg["version"] == "0.0.0"
         and pkg["id"] == "path+file://" + str(OLD_STAGE) + "#go2rust-output@0.0.0"
         and pkg["manifest_path"] == str(OLD_STAGE / "Cargo.toml") and pkg["dependencies"] == []
         and meta["workspace_members"] == [pkg["id"]] and meta["resolve"] is None
         and len(pkg["targets"]) == 1, "different actual original dependency-free metadata package")
    target = pkg["targets"][0]
    need(target["name"] == "go2rust-output" and target["kind"] == ["bin"]
         and target["crate_types"] == ["bin"] and target["src_path"] == str(OLD_STAGE / "src/main.rs")
         and target["edition"] == "2021" and target["test"] is True,
         "different actual original testable Cargo binary target")
    return pkg["id"], target, status


def historical_build(out, custody, captured, paths, rust_env, package_id, target, mode):
    data, _, status = captured[mode + "-build"]
    target_dir = OLD_ABI / (mode + "-target")
    argv = [paths["cargo"], "test", "--no-run", "--locked", "--offline", "--message-format=json",
            "--bin", "go2rust-output", "--manifest-path", OLD_STAGE / "Cargo.toml", "--target-dir", target_dir]
    if mode == "release":
        argv.append("--release")
    command(status, argv, OLD_STAGE, rust_env | {"CARGO_TARGET_DIR": str(target_dir)})
    artifacts, finished, messages = [], [], 0
    for line in data.splitlines():
        need(not finished and line and line.strip() == line, "different historical Cargo JSON framing")
        row = custody.checked_json(line)
        if row["reason"] == "compiler-artifact":
            artifacts.append(row)
        elif row["reason"] == "build-finished":
            finished.append(row)
        elif row["reason"] == "compiler-message":
            need(row["message"]["level"] != "error", "historical Rust compiler-error record")
            messages += 1
        else:
            raise ValueError("different actual dependency-free historical Cargo message")
    need(len(artifacts) == len(finished) == 1 and messages == 92 and finished[0]["success"] is True,
         "different exact actual successful historical Cargo build message census")
    item = artifacts[0]
    need(item["package_id"] == package_id and item["target"] == target
         and item["manifest_path"] == str(OLD_STAGE / "Cargo.toml") and item["fresh"] is False
         and item["profile"] == {"opt_level": "3" if mode == "release" else "0",
             "debuginfo": 0 if mode == "release" else 2, "debug_assertions": mode == "debug",
             "overflow_checks": mode == "debug", "test": True}
         and item["features"] == [] and type(item["executable"]) is str,
         "different actual historical test artifact package/profile/target")
    exe = historical_path(item["executable"])
    need(exe.parent == target_dir / mode / "deps" and item["filenames"] == [str(exe)]
         and re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name),
         "different original test-only artifact path")
    # Never materialize the old executable target. Only the actual
    # archived retained binary hash is physically present, non-executable.
    copy = out / ("abi-" + mode)
    need(stat.S_IMODE(copy.stat().st_mode) == 0o444 and not os.access(copy, os.X_OK),
         "unexpected executable restored historical test binary")
    return exe, item, status, pin(custody.raw(copy))


def historical_dependencies(out, custody, core, mode, exe, expected, required):
    raw = custody.raw(out / (mode + "-sources.d"))
    text = raw.decode("utf-8", "strict")
    need(text.endswith("\n") and not any(c in text for c in ("\r", "\t", "\0", "\\", "$", "#")),
         "unsupported original historical Rust dep-info spelling")
    rules = {}
    for line in text.splitlines():
        if not line:
            continue
        lhs, sep, rhs = line.partition(":")
        need(sep and lhs and not lhs.endswith(" ") and (not rhs or (rhs.startswith(" ") and not rhs.endswith(" "))),
             "different original historical Rust dep-info rule")
        words = rhs[1:].split(" ") if rhs else []
        need(not words or (all(words) and len(words) == len(set(words))), "different historical dep-info tokens")
        key = historical_path(lhs, OLD_STAGE)
        need(key not in rules, "duplicate actual historical dep-info rule")
        rules[key] = {historical_path(x, OLD_STAGE) for x in words}
    dep = exe.with_suffix(".d")
    need(exe in rules and dep in rules and rules[exe] and rules[exe] == rules[dep],
         "missing exact historical executable/dependency rule")
    linked = rules[exe]
    rest = {k: v for k, v in rules.items() if k not in {exe, dep}}
    need(set(rest) == linked and all(not v for v in rest.values()) and len(linked) == 42,
         "different exact original Rust test source/phony rule census")
    names = []
    for p in linked:
        need(p.is_relative_to(OLD_STAGE), "historical Rust test dep-info escaped private crate")
        rel = p.relative_to(OLD_STAGE).as_posix()
        need(rel in expected["files"] and pin(custody.raw(out / "private-abi-crate" / custody.relative(rel)))
             == expected["files"][rel], "different actual retained linked private Rust source bytes")
        names.append(rel)
    need(set([core.ROOT, core.ABI_STAGE, core.GLUE_STAGE, *required]) <= set(names)
         and all(n.endswith(".rs") for n in names), "missing actual required ABI Rust source linkage")
    return sorted(names), pin(raw)["sha256"]


def historical_test(captured, core, test_env, mode, exe, label, test_name):
    stdout, stderr, status = captured[mode + "-" + label]
    command(status, [exe, "--exact", test_name, "--nocapture", "--test-threads=1"],
            OLD_ABI / (mode + "-input"), test_env)
    core.check_test_transcript(stdout, stderr, test_name)
    return status


def verify(repository, prior, archive, evidence):
    repository = directory(repository)
    prior = directory(prior)
    need(prior == OLD_PRIOR and pin(file(prior / "PROCESS-PROOF.json")) == PRIOR_PIN,
         "different exact prior complete independently restored B ordinary proof")
    need(evidence.is_absolute() and evidence.parent.resolve(strict=True) == evidence.parent
         and not os.path.lexists(evidence)
         and all(not a.is_relative_to(b) and not b.is_relative_to(a)
                 for a,b in ((evidence, repository), (evidence, prior), (prior, repository))),
         "different fresh disjoint retained ABI pure evidence root")
    custody = pinned(repository, "neutral-dual-local-resource-custody.py")
    process_core = pinned(repository, "neutral-dual-local-resource-process.py")
    typed = pinned(repository, "neutral-dual-local-resource-typed-use.py")
    physical = pinned(repository, "neutral-dual-local-resource-physical.py")
    binder = pinned(repository, "neutral-dual-local-resource-readonly-abi-binding.py")
    core = pinned(repository, "neutral-dual-local-resource-readonly-abi-process.py")
    pinned(repository, "qualify-typed-ir-ordinary-dual-local-resources.py", False)
    pinned(repository, "qualify-typed-ir-ordinary-readonly-resource-abi.py", False)
    # This verifier admits only the immutable retained prior/private ABI
    # proof, never a new live-source emission. Check its original runtime
    # source epoch, not the different current compiler template.
    std = physical.raw(repository, "internal/compiler/runtime/go_interface_std.rs")
    def verify_generated(source, generated, variant, manifest, original):
        result = physical.verify_generated(source, generated, variant, manifest, original, typed)
        emitted = physical.raw(generated, "src/go_interface_std.rs")
        need(b"fn new_text_error(" in emitted and b"NATIVE_ERROR_STRING" in emitted and b"Rc::ptr_eq" in emitted,
             "different immutable historical canonical error identity runtime")
        runtime_pin = core.source_epoch_runtime("go_interface_std.rs", emitted, std, True)
        need(result["std_error_runtime_sha256"] == runtime_pin["sha256"],
             "different prior actual generated canonical error runtime")
        return result

    evidence.mkdir()
    out = evidence / "retained-abi"
    before, wanted = restore_archive(repository, archive, out, custody)
    need(pin(custody.raw(out / "ABI-RESULT.json")) == RESULT_PIN
         and pin(custody.raw(out / "PRIVATE-SOURCE.json")) == PRIVATE_PIN
         and custody.raw(out / "PHASE.txt") == b"complete_actual_rust_only_abi\n",
         "different actual completed private ABI proof/raw status")
    original_abi = custody.checked_json(custody.raw(out / "ABI-RESULT.json"))
    prior_before = custody.inventory(prior)
    actual = core.actual_prior(repository, prior, custody, process_core, verify_generated)
    need(actual["prior_proof_sha256"] == PRIOR_PIN["sha256"]
         and actual["historical_native_reference"] is not None
         and actual["historical_translation_reference"] is not None,
         "different actual historical baseline and current revised complete positive source proof")
    binding = core.checked_binding(actual, custody, binder.bind_actual)
    reconstructed = evidence / "reconstructed"
    reconstructed.mkdir()
    stage, expected = core.stage_verified(repository, reconstructed, custody, actual, binding)
    need(custody.raw(reconstructed / "PRIVATE-SOURCE.json") == custody.raw(out / "PRIVATE-SOURCE.json")
         and custody.inventory(stage) == expected == custody.inventory(out / "private-abi-crate")
         and len(actual["original"]["inventory"]["files"]) == 48 and len(expected["files"]) == 50,
         "different complete actual private Rust test source and exact independent reconstruction")
    older = actual["original"]["inventory"]["files"]
    newer = expected["files"]
    need(set(older) <= set(newer) and set(newer) - set(older) == {core.ABI_STAGE, core.GLUE_STAGE}
         and {n for n in older if older[n] != newer[n]} == {core.ROOT, core.FORMATTER_ASSET}
         and actual["formatter_test_only_correction"]["correction_applied"] is True,
         "different exact original generated vs historical private test-only source scope")
    for rel in newer:
        need(custody.raw(stage / custody.relative(rel)) ==
             custody.raw(out / "private-abi-crate" / custody.relative(rel)),
             "different exact reconstructed historical private test source byte")
    captured = {label: saved_status(out, label, custody) for label in CHECKS}
    paths, rust_env, test_env, tool_receipt = historical_tools(prior, out, custody, core, captured)
    package_id, target, metadata = historical_metadata(custody, captured, paths, rust_env)
    cases = {}
    for mode in ("debug", "release"):
        exe, artifact, built, binary = historical_build(out, custody, captured, paths, rust_env,
                                                         package_id, target, mode)
        linked, depsha = historical_dependencies(out, custody, core, mode, exe, expected, actual["required"])
        tested = historical_test(captured, core, test_env, mode, exe, "test", core.TEST_NAME)
        formatter_tested = historical_test(captured, core, test_env, mode, exe, "formatter-test", core.FORMATTER_TEST)
        custody.verify_process_input(repository, out / (mode + "-input"))
        cases[mode] = {"artifact": artifact, "actual_test": core.TEST_NAME, "binary": binary,
                       "dependency_sha256": depsha, "linked_sources": linked,
                       "build": built, "test": tested, "formatter_test": formatter_tested,
                       "actual_formatter_test": core.FORMATTER_TEST}
    recomputed = {"schema": "go2rust-neutral-ordinary-readonly-actual-rust-abi-proof/v1",
        "actual_prior_process_sha256": actual["prior_proof_sha256"], "actual_prior_generated": actual["original"]["inventory"],
        "actual_private_test_source": expected, "binding": binding,
        "actual_protected_memory_and_error_runtime": actual["memory_runtime"],
        "formatter_test_only_correction": actual["formatter_test_only_correction"],
        "metadata": metadata, "profiles": cases, "internal_same_backing_identity": True,
        "canonical_original_error_roots": True, "actual_independent_owner_retirement": True,
        "no_source_address_or_after_close_admission": True, "original_Go_native_or_app_execution": False,
        "provider_grant": False, "host_close_errno_or_fault_parity": False,
        "actual_prior_historical_native_reference": actual["historical_native_reference"],
        "actual_prior_native_status_evidence": "historical_guarded_native_success",
        "actual_prior_native_raw_status_available": False,
        "actual_prior_historical_translation_reference": actual["historical_translation_reference"],
        "actual_prior_baseline_translation": actual["translation_result"],
        "actual_prior_revised_translation": actual["revised_translation_result"]}
    need(recomputed == original_abi and all(cases[m]["binary"] ==
         {"bytes": wanted["abi-"+m]["bytes"], "sha256": wanted["abi-"+m]["sha256"]}
         for m in ("debug", "release")), "different complete actual saved ABI proof vs raw historical source/process evidence")
    need(custody.inventory(out) == before and custody.inventory(prior) == prior_before
         and custody.inventory(stage) == expected
         and all(not os.access(out / ("abi-" + m), os.X_OK) for m in ("debug", "release")),
         "different final immutable historical ABI/ordinary source or binary custody")
    result = {"schema": "go2rust-ordinary-readonly-retained-private-abi-pure-rejoin/v1",
        "historical_actual_proof": ACTUAL_PROOF, "historical_archive": ARCHIVE, "historical_member_ledger": LEDGER_PIN | {"members": 99},
        "historical_actual_abi_result": RESULT_PIN, "historical_actual_private_source": PRIVATE_PIN,
        "historical_actual_prior_process": PRIOR_PIN, "exact_reconstructed_private_source": expected,
        "exact_historical_tool_custody": tool_receipt, "exact_historical_metadata_status": metadata,
        "exact_historical_profiles": cases, "formatter_test_only_correction": actual["formatter_test_only_correction"],
        "all_original_raw_and_saved_abi_receipts_rejoined": True, "old_test_binaries_hash_only": True,
        "historical_target_paths_recreated": False, "compiler_executed": False,
        "native_executed": False, "rust_app_executed": False, "old_abi_test_executed": False,
        "new_abi_test_executed": False, "app_retranslated": False, "provider_grant": False}
    with (evidence / "RETAINED-ABI-REFERENCE.json").open("x", encoding="utf-8") as stream:
        json.dump(result, stream, ensure_ascii=False, sort_keys=True, indent=2)
        stream.write("\n")
    return result


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repository", required=True, type=Path)
    parser.add_argument("--prior-proof", required=True, type=Path)
    parser.add_argument("--artifact", required=True, type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args=parser.parse_args()
    need(args.repository == Path(__file__).resolve(strict=True).parents[2],
         "different actual retained ABI verifier checkout")
    verify(args.repository, args.prior_proof, args.artifact, args.evidence)


if __name__ == "__main__":
    main()
