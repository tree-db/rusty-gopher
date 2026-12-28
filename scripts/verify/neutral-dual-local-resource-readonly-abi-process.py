#!/usr/bin/env python3
"""Standalone Rust-only ABI check of the previously qualified ordinary dual resource.

The exact current B receipt checker and actual compiler-owned binding verifier are
mandatory callables from the final pinned normal driver. No user-supplied Rust glue
or guessed generated names are accepted. No translation, Go, old native executable,
or generated application is run. Only one new generated test executable per Rust
profile is compiled and its exact ABI unit invoked.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import types

PROCESS_CORE_SHA = "3e0b2b7f5acadbfc4fc6352583183d6eb7eed65c8642087fdf6aa5e892ceee80"
CUSTODY_SHA = "778468a4603aee37ee323f07225fa4731a9b744f1177a623769cb89969e4b16a"
VERIFY_HELPER_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
ABI_SOURCE = "testdata/typed_ir/dual_local_resource_neutral/verify/readonly_snapshot_abi.rs"
ABI_SHA = "ac187f5e6d04ec35f7f981ae4edcb6cccfff5a6456f7625000c6511c680182fc"
ABI_BYTES = 6136
ABI_STAGE = "src/go2rust_test_readonly_snapshot_abi.rs"
GLUE_STAGE = "src/go2rust_test_readonly_snapshot_binding.rs"
ROOT = "src/main.rs"
BINDING_SCHEMA = "go2rust-neutral-readonly-snapshot-abi-binding/v1"
TEST_NAME = "go2rust_test_readonly_snapshot_binding::actual_wrapper_contract"
FORMATTER_TEST = "go_fmt_scalar::tests::exact_decimal_rounding_and_raw_scalar_text"
FORMATTER_ASSET = "src/go_fmt_scalar.rs"
FORMATTER_SOURCE = "internal/compiler/runtime/go_fmt_scalar.rs"
FORMATTER_RENDERER = "internal/compiler/typed_ir_fmt_assets.go"
FORMATTER_RENDERER_SHA = "0cb1c58134490e43a9867bc3412d4861bcbc9c4396cb6fae03f572a20210a21d"
OLD_FORMATTER_PREFIX = {"bytes": 22044, "sha256": "257d77ddc9e6fc90b495c7427bdc29d3b737e29ccd94d00e971d02d1b330ecbd"}
NEW_FORMATTER_PREFIX = {"bytes": 22045, "sha256": "ed18ca3fab5704d9b64739c98069c5cd07b6a6c60fa9f1c01e7378f45bd98b69"}
OLD_MEASURED_FORMATTER = {"bytes": 77656, "sha256": "bc42770d4fa2e8acb1e9b25c8a263168f65af5f70987eb892710fea7fc065f8d"}
OLD_FMT_TEST = "unicode_value('Σ'as u64,spec(b'U',0,None,None))".encode("utf-8")
NEW_FMT_TEST = "unicode_value('Σ' as u64,spec(b'U',0,None,None))".encode("utf-8")
RECEIPT = "go2rust-manual-local-resources.json"
OPERATIONS = ["reader_open", "reader_verify", "reader_count", "reader_get", "reader_close"]
ERROR_ROOTS = ["extent", "bounds"]
RUST_TOOLS = {"rustc", "cargo", "rustdoc", "cc", "gcc", "ar", "as", "ld"}
RUST_IDENTIFIER = r"[A-Za-z_][A-Za-z0-9_]*"
SYMBOL = re.compile(r"crate::(" + RUST_IDENTIFIER + r")::(" + RUST_IDENTIFIER + r")\Z")


def require(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def physical_file(path):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "different canonical physical file: " + str(path))
    return path


def physical_directory(path):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISDIR(path.lstat().st_mode), "different canonical physical directory: " + str(path))
    return path


def simple_absolute(path):
    require(path.is_absolute() and not any(c in str(path) for c in (" ", "\t", "\r", "\n", "\0", "\\", ":", "$", "#")),
            "unsupported physical ABI working path")
    return path


def load_pinned(path, digest, name):
    data = physical_file(path).read_bytes()
    require(len(data) <= 2 * 1024 * 1024 and sha(data) == digest, "different pinned helper: " + name)
    module = types.ModuleType(name)
    module.__file__ = str(path)
    exec(compile(data, str(path), "exec"), module.__dict__)
    return module


def write_new(path, data):
    require(not os.path.lexists(path), "evidence or private path already exists: " + str(path))
    path.write_bytes(data)


def write_json(path, value):
    write_new(path, (json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True) + "\n").encode("utf-8"))


def file_pin(path):
    data = physical_file(path).read_bytes()
    return {"bytes": len(data), "sha256": sha(data)}


def phase(work, name):
    (work / "PHASE.txt").write_text(name + "\n", encoding="utf-8")


def process(work, label, args, cwd, env, timeout=600):
    require(not any(os.path.lexists(work / (label + suffix)) for suffix in (".stdout", ".stderr", ".status.json")),
            "different fresh ABI process label")
    command = [str(a) for a in args]
    status = {"argv": command, "cwd": str(cwd), "environment": env}
    try:
        p = subprocess.run(command, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout, check=False)
        stdout, stderr = p.stdout, p.stderr
        status.update(state="exited", exit=p.returncode)
    except subprocess.TimeoutExpired as exc:
        stdout, stderr = exc.stdout or b"", exc.stderr or b""
        status.update(state="timeout", exit=None)
    except OSError as exc:
        stdout, stderr = b"", b""
        status.update(state="start_failed", exit=None, detail=str(exc))
    write_new(work / (label + ".stdout"), stdout)
    write_new(work / (label + ".stderr"), stderr)
    status.update(stdout_bytes=len(stdout), stdout_sha256=sha(stdout),
                  stderr_bytes=len(stderr), stderr_sha256=sha(stderr))
    write_json(work / (label + ".status.json"), status)
    require(status["state"] == "exited" and status["exit"] == 0,
            label + ": actual ABI process did not succeed")
    return stdout, stderr, status


# Exact source epoch from the independently pinned completed PR897 member
# ledger, not the current embedded runtime template. The baseline/ revised
# members were identical at that actual measured source epoch.
HISTORICAL_POSITIVE_PROOF = {"bytes": 338485, "sha256": "b10748eeef3a08aa3b42bb92e352076baf75d1aa735c994ba505eb248660ab02"}
HISTORICAL_RUNTIME = {
    "go_memory.rs": {"bytes": 23778, "sha256": "f81b4238f694e9bb87b2844d40f72dc9638374885789c6b4b6822c12eb07f847"},
    "go_interface.rs": {"bytes": 21738, "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"},
    "go_interface_std.rs": {"bytes": 12871, "sha256": "eae27509cff21c9b9df41e8045daa65f48517d9f6fe97e48701519b829b4e254"},
}

def runtime_pin(data):
    return {"bytes": len(data), "sha256": sha(data)}

def source_epoch_runtime(name, emitted, live, historical):
    require(name in HISTORICAL_RUNTIME and type(historical) is bool,
            "different explicit runtime source epoch")
    # Neither current source nor its hash can replace the immutable old
    # generated bytes; conversely old evidence cannot qualify fresh output.
    if historical:
        require(runtime_pin(emitted) == HISTORICAL_RUNTIME[name],
                "different immutable historical runtime source: " + name)
    else:
        require(emitted == live, "different actual current emitted runtime source: " + name)
    return runtime_pin(emitted)

def formatter_test_correction(repository, custody, emitted, historical_translation):
    # Actual historical generated formatter and the exact measured one-byte
    # cfg(test) correction have their own immutable pins. No live source
    # replacement may alter the retained production prefix or table tail.
    renderer = custody.raw(repository / FORMATTER_RENDERER)
    require(sha(renderer) == FORMATTER_RENDERER_SHA and
            renderer.count(b'out.WriteString(typedIRFmtScalarRust)') == 1,
            "different exact formatter asset renderer")
    before = runtime_pin(emitted)
    applied = historical_translation is not None
    if applied:
        require(before == OLD_MEASURED_FORMATTER,
                "different actual historic measured formatter source")
        old_prefix = emitted[:OLD_FORMATTER_PREFIX["bytes"]]
        require(runtime_pin(old_prefix) == OLD_FORMATTER_PREFIX and
                emitted.startswith(old_prefix + b"\n") and
                old_prefix.count(OLD_FMT_TEST) == 1 and old_prefix.count(NEW_FMT_TEST) == 0 and
                emitted.count(OLD_FMT_TEST) == 1 and emitted.count(NEW_FMT_TEST) == 0,
                "different exact historical emitted formatter source")
        current = old_prefix.replace(OLD_FMT_TEST, NEW_FMT_TEST, 1)
        require(runtime_pin(current) == NEW_FORMATTER_PREFIX and
                current.replace(NEW_FMT_TEST, OLD_FMT_TEST, 1) == old_prefix,
                "different immutable one-byte historical formatter correction")
        tail = emitted[len(old_prefix):]
        corrected = current + tail
        require(len(corrected) == len(emitted) + 1 and corrected.count(NEW_FMT_TEST) == 1 and
                corrected.replace(NEW_FMT_TEST, OLD_FMT_TEST, 1) == emitted,
                "different exact one measured cfg(test) whitespace correction")
        prior_prefix_pin, current_prefix_pin = OLD_FORMATTER_PREFIX, NEW_FORMATTER_PREFIX
    else:
        # A genuinely fresh emission must bind the actual live asset.
        # An earlier already-correct prefix or measured old output cannot
        # be substituted merely because its hash is known.
        current = custody.raw(repository / FORMATTER_SOURCE)
        require(emitted.startswith(current + b"\n") and
                current.count(OLD_FMT_TEST) == 0 and emitted.count(OLD_FMT_TEST) == 0 and
                emitted.count(NEW_FMT_TEST) == 1,
                "different actual already-correct emitted formatter source")
        tail = emitted[len(current):]
        corrected = emitted
        prior_prefix_pin = runtime_pin(current)
        current_prefix_pin = prior_prefix_pin
    require(current.count(NEW_FMT_TEST) == 1 and current.count(OLD_FMT_TEST) == 0
            and current.count(b"#[cfg(test)]\nmod tests{") == 1
            and current.count(b"fn exact_decimal_rounding_and_raw_scalar_text(){") == 1
            and current.index(b"#[cfg(test)]\nmod tests{") <
                current.index(b"fn exact_decimal_rounding_and_raw_scalar_text(){") < current.index(NEW_FMT_TEST),
            "different exact formatter test-only region")
    return {"schema": "go2rust-measured-formatter-cfg-test-private-correction/v1",
            "path": FORMATTER_ASSET, "protected_source": FORMATTER_SOURCE,
            "protected_renderer_sha256": FORMATTER_RENDERER_SHA,
            "prior_protected_prefix": prior_prefix_pin, "current_protected_prefix": current_prefix_pin,
            "original_emitted": before, "private_emitted": runtime_pin(corrected),
            "unchanged_production_prefix": runtime_pin(current[:current.index(b"#[cfg(test)]\nmod tests{")]),
            "unchanged_generated_tail": runtime_pin(tail), "correction_applied": applied,
            "source_test": FORMATTER_TEST, "original_generated_mutated": False}, corrected


def actual_prior(repository, prior, custody, process_core, verify_generated):
    # Rejoin the complete previous actual successful evidence; no old binary
    # is invoked. The original B source/hand/physical receipt is revalidated
    # by its exact ordinary checker with no invented source/provider grant.
    prior_bytes = custody.raw(prior / "PROCESS-PROOF.json")
    result = custody.checked_json(prior_bytes)
    require(result["schema"] == "go2rust-neutral-ordinary-dual-resource-process-proof/v1"
            and set(result["variants"]) == {"baseline", "revised"}
            and result["ordinary_explicit_local_resources"] is True
            and all(result[k] is False for k in ("source_only_capsule", "original_TreeDB_workload",
                                                "owner_registry_inferred", "provider_grant_inferred",
                                                "previous_generated_output_adopted", "automatic_promotion")),
            "different prior actual ordinary dual resource proof")
    baseline = physical_directory(prior / "baseline")
    saved = custody.checked_json(custody.raw(baseline / "VARIANT-RESULT.json"))
    require(saved == result["variants"]["baseline"] and saved["variant"] == "baseline"
            and saved["staged_go_source_and_cache_detached_during_rust"] is True
            and saved["go_on_rust_path"] is False,
            "different prior actual baseline process and source custody")
    source, generated = (physical_directory(baseline / n) for n in ("source", "generated"))
    require(custody.inventory(source) == saved["source_snapshot"], "different prior original source/hand bytes")
    custody.recheck_original(repository)
    require(custody.DATA["blocks.bin"] == {"bytes": 16, "hex": "05000000000000050501000000000006",
              "sha256": "e530e3221f08533d763c34e46296ea9e2328ca72ec6136d1213a0ef482ebd57a"},
            "different exact authored ABI input bytes")
    historical = saved.get("historical_native_reference")
    revised = result["variants"]["revised"]
    if "historical_native_reference" in saved:
        require(type(historical) is dict and result.get("historical_baseline_native_reused") is True
                and result.get("native_variant_counts") == {"historical_guarded": 1, "actual_current": 1}
                and "historical_native_reference" not in revised,
                "different actual explicit historical guarded native baseline proof")
    else:
        require(historical is None and "historical_baseline_native_reused" not in result
                and "native_variant_counts" not in result and "historical_native_reference" not in revised,
                "unexpected historical native proof in ordinary fresh baseline")
    # Rejoin the actual fresh/retained original translation receipts
    # before any new private ABI stage. The authorized retained route is
    # the historical baseline emission only; revised remains current.
    # Keep the existing original native proof independent.
    compiler_sha = result["compiler_sha256"]
    require(type(compiler_sha) is str and re.fullmatch(r"[0-9a-f]{64}", compiler_sha) is not None,
            "different actual qualified compiler identity")
    historical_translation = saved.get("historical_translation_reference")
    if "historical_translation_reference" in saved:
        require(type(historical_translation) is dict
                and result.get("historical_baseline_translation_reused") is True
                and result.get("translation_variant_counts") == {"historical_actual": 1, "actual_current": 1}
                and "historical_translation_reference" not in revised,
                "different explicit retained historical baseline translation provenance")
    else:
        require(historical_translation is None and "historical_baseline_translation_reused" not in result
                and "translation_variant_counts" not in result and "historical_translation_reference" not in revised,
                "unexpected historical translation proof in fresh ordinary baseline")
    revised_dir = physical_directory(prior / "revised")
    require(custody.checked_json(custody.raw(revised_dir / "VARIANT-RESULT.json")) == revised,
            "different complete original actual revised variant receipt")
    previous_translation = process_core.verify_variant_translation(
        repository, baseline, "baseline", custody, compiler_sha, historical_translation)
    revised_translation = process_core.verify_variant_translation(
        repository, revised_dir, "revised", custody, compiler_sha, None)
    require(previous_translation == saved["translation_result"]
            and revised_translation == revised["translation_result"],
            "different actual retained baseline or current revised translation proof")
    for measured, expected in (
            (previous_translation, "historical_actual_raw_translation_status" if historical_translation is not None
             else "actual_current_raw_translation_status"),
            (revised_translation, "actual_current_raw_translation_status")):
        require(measured["exit"] == 0 and measured["raw_status_available"] is True
                and measured["status_evidence"] == expected
                and re.fullmatch(r"[0-9a-f]{64}", measured["raw_status_sha256"]) is not None,
                "different actual measured translation status provenance")
    # Reuse the exact current B independent transcript verifier. A
    # historical guarded native record has no raw .status; its actual
    # source/controller/phase/executable/input and raw stream evidence
    # must be revalidated instead. Actual current Rust D/R .status
    # remain mandatory for both profiles. Never fabricate a status.
    previous_transcript = process_core.verify_variant_transcript(
        repository, baseline, "baseline", custody, historical)
    require(previous_transcript == saved["process_results"], "different retained actual baseline transcript evidence")
    if historical is not None:
        native_result = previous_transcript["native-run"]
        require(native_result.get("status_evidence") == "historical_guarded_native_success"
                and native_result.get("raw_status_available") is False,
                "different actual historical guarded native status evidence")
    for mode in ("debug", "release"):
        exe = saved["linked"][mode]["binary"]
        require(exe["path"] == "rust-" + mode and file_pin(baseline / exe["path"]) ==
                {"bytes": exe["bytes"], "sha256": exe["sha256"]},
                "different retained old Rust executable custody")
        require(sha(custody.raw(baseline / (mode + "-sources.d"))) ==
                saved["linked"][mode]["dependency_sha256"], "different retained old .d evidence")
    native = saved["native_binary"]
    require(native["path"] == "native" and file_pin(baseline / "native") ==
            {"bytes": native["bytes"], "sha256": native["sha256"]},
            "different retained old native binary custody")
    if historical is not None:
        require(not os.access(baseline / "native", os.X_OK)
                and not os.path.lexists(baseline / "native-run.status")
                and not os.path.lexists(baseline / "native-build.status"),
                "different actual hash-only historical native or fabricated status")
    manifest_raw = custody.raw(source / process_core.MANIFEST_NAME)
    require(sha(manifest_raw) == custody.MANIFESTS["baseline"]["sha256"],
            "different actual original selected manifest bytes")
    manifest = custody.checked_json(manifest_raw)
    original = process_core.ordinary_physical_project(source, generated, custody,
                    {"source_snapshot": saved["source_snapshot"]})
    require(original["inventory"] == saved["generated"] and original["counterparts"] == saved["counterparts"],
            "different prior complete generated physical source")
    verified = verify_generated(source, generated, "baseline", manifest, original)
    require(type(verified) is dict and verified == saved["verified_physical_resource"]
            and verified == custody.checked_json(custody.raw(baseline / "VERIFIED-PHYSICAL-RESOURCE.json")),
            "different actual revalidated typed resource receipt")
    required = verified["required_linked_sources"]
    require(type(required) is list and required and len(required) == len(set(required))
            and set(required) <= set(original["inventory"]["files"]),
            "different actual necessary prior physical Rust sources")
    # The prior completed proof source epoch is determined by its exact
    # authenticated raw proof, not by the current checkout or output hash.
    # The separately authenticated historical baseline route retains its
    # own old runtime even when the revised variant was freshly emitted.
    old_completed = runtime_pin(prior_bytes) == HISTORICAL_POSITIVE_PROOF
    old_baseline = old_completed or historical_translation is not None
    require(not old_completed or historical_translation is not None,
            "different immutable historical baseline translation provenance")
    memory_runtime = {}
    for name in HISTORICAL_RUNTIME:
        path = "src/" + name
        live = custody.raw(repository / "internal/compiler/runtime" / name)
        for variant, row, root, old_source in (
                ("baseline", saved, generated, old_baseline),
                ("revised", revised, revised_dir / "generated", old_completed)):
            emitted = custody.raw(root / custody.relative(path))
            pin = source_epoch_runtime(name, emitted, live, old_source)
            require(row["generated"]["files"][path] == pin and
                    all(path in row["linked"][mode]["linked_sources"] for mode in ("debug", "release")),
                    "different actual linked runtime source: " + variant + "/" + name)
            if variant == "baseline":
                require(original["inventory"]["files"][path] == pin,
                        "different actual baseline inventory runtime source")
                memory_runtime[path] = pin
    require(verified["std_error_runtime_sha256"] == memory_runtime["src/go_interface_std.rs"]["sha256"],
            "different actual verified canonical error identity runtime")
    # Check both independently authenticated formatter source epochs. A
    # retained historical output is never silently replaced by current
    # source, even in a newly staged private test-only copy.
    formatter_data = custody.raw(generated / custody.relative(FORMATTER_ASSET))
    revised_formatter = custody.raw(revised_dir / "generated" / custody.relative(FORMATTER_ASSET))
    formatter_pin = runtime_pin(formatter_data)
    require(original["inventory"]["files"][FORMATTER_ASSET] == formatter_pin and
            revised["generated"]["files"][FORMATTER_ASSET] == runtime_pin(revised_formatter) and
            all(FORMATTER_ASSET in row["linked"][mode]["linked_sources"]
                for row in (saved, revised) for mode in ("debug", "release")),
            "different actual formatter runtime source/linked ordinary variant custody")
    formatter_correction, _ = formatter_test_correction(repository, custody, formatter_data, historical_translation)
    if old_completed:
        require(revised_formatter == formatter_data,
                "different immutable historic revised formatter")
    else:
        formatter_test_correction(repository, custody, revised_formatter, None)
    return {"source": source, "generated": generated, "original": original, "verified": verified,
            "required": sorted(set(required) | set(memory_runtime) | {FORMATTER_ASSET}), "saved": saved,
            "manifest": manifest, "prior": result, "prior_proof_sha256": sha(prior_bytes),
            "historical_native_reference": historical, "historical_translation_reference": historical_translation,
            "translation_result": previous_translation, "revised_translation_result": revised_translation,
            "memory_runtime": memory_runtime, "formatter_test_only_correction": formatter_correction}


def rust_symbol(binding):
    require(type(binding) is str, "different actual Rust symbol type")
    found = SYMBOL.fullmatch(binding)
    require(found is not None, "different actual generated crate symbol spelling")
    return found.groups()


def symbol_region(generated, custody, inventory, row, root_source, *, is_root=False):
    expected = {"symbol", "rust_path", "start", "end", "sha256"}
    if is_root:
        expected |= {"role", "storage"}
    require(type(row) is dict and set(row) in (expected, expected | {"role"}),
            "different verified physical ABI symbol row")
    module, leaf = rust_symbol(row["symbol"])
    path = row["rust_path"]
    require(type(path) is str and path in inventory["files"] and path.endswith(".rs"),
            "different exact ABI symbol physical source path")
    data = custody.raw(generated / custody.relative(path))
    require(type(row["start"]) is int and type(row["end"]) is int
            and 0 <= row["start"] < row["end"] <= len(data), "different exact ABI symbol region")
    region = data[row["start"]:row["end"]]
    require(sha(region) == row["sha256"], "different actual ABI Rust source region")
    try:
        text = region.decode("utf-8", "strict")
    except UnicodeDecodeError as exc:
        raise RuntimeError("different actual ABI UTF-8 symbol source") from exc
    if is_root:
        require(row["storage"] == "thread_local_place",
                "different selected original error-root Rust storage")
        definition = r"(?m)^thread_local! \{ pub static " + re.escape(leaf) +                      r": crate::go_memory::Place<crate::go_interface::InterfaceValue> = "
    else:
        definition = r"(?m)^pub(?:\(crate\)|\(super\))? fn " + re.escape(leaf) + r"\("
    require(len(re.findall(definition, text)) == 1
            and len(re.findall(definition, data.decode("utf-8", "strict"))) == 1,
            "different physical generated Rust symbol definition")
    # The old ordinary emitter uses an explicit source module/path and
    # actual public re-export. Rebind the physical generated package instead
    # of guessing paths from original Go or from the Rust symbol's name.
    require(root_source.count(("pub mod " + module + ";\n").encode("ascii")) == 1,
            "different actual generated package module")
    # The actual ordinary emitter places package modules directly in
    # src/<package>.rs, and original one-to-one Go counterparts below
    # src/go/<original path>. The #[path] attribute is relative to src/.
    mod_path = "src/" + module + ".rs"
    require(mod_path in inventory["files"] and path.startswith("src/go/"),
            "missing actual generated package module or original counterpart")
    mod_data = custody.raw(generated / custody.relative(mod_path)).decode("utf-8", "strict")
    matches = []
    for m in re.finditer(r'(?m)^#\[path = "([^"\\\r\n]+)"\]\nmod (' + RUST_IDENTIFIER + r');$', mod_data):
        relative = custody.relative(m.group(1)).as_posix()
        if "src/" + relative == path:
            matches.append(m.group(2))
    require(len(matches) == 1 and
            mod_data.count("pub use self::" + matches[0] + "::" + leaf + ";\n") == 1,
            "different exact physical module source and Rust symbol re-export")
    return row["symbol"]


def checked_binding(actual, custody, bind_actual):
    # These rows come only from the final pinned actual compiler/independent
    # source/typed receipt verifier. No command-line JSON/Rust is accepted.
    b = bind_actual(actual["source"], actual["generated"], actual["manifest"],
                    actual["original"], actual["verified"])
    require(type(b) is dict and set(b) == {"schema", "receipt_sha256", "main", "entry", "initializers", "operations", "roots", "stock_startup"}
            and b["schema"] == BINDING_SCHEMA
            and b["receipt_sha256"] == sha(custody.raw(actual["generated"] / RECEIPT)),
            "different final actual verified ABI binding schema")
    root_source = custody.raw(actual["generated"] / ROOT)
    main = b["main"]
    require(type(main) is dict and set(main) == {"rust_path", "start", "end", "sha256"}
            and main["rust_path"] == ROOT and type(main["start"]) is int and type(main["end"]) is int
            and 0 <= main["start"] < main["end"] <= len(root_source)
            and sha(root_source[main["start"]:main["end"]]) == main["sha256"],
            "different actual physical root main body receipt")
    inventory = actual["original"]["inventory"]
    require(ROOT in inventory["files"] and root_source.endswith(b"\n")
            and type(b["initializers"]) is list and b["initializers"]
            and type(b["operations"]) is list and type(b["roots"]) is list,
            "different actual generated entry/init/binding roster")
    def symbol(row, is_root=False):
        return symbol_region(actual["generated"], custody, inventory, row, root_source, is_root=is_root)
    entry = symbol(b["entry"])
    initializers = [symbol(row) for row in b["initializers"]]
    require(len(initializers) == len(set(initializers)) and entry not in initializers,
            "different actual ordered original package initializer identities")
    require([r.get("role") for r in b["operations"]] == OPERATIONS
            and [r.get("role") for r in b["roots"]] == ERROR_ROOTS,
            "different exact original Reader operation or source root roles")
    operations = {r["role"]: symbol(r) for r in b["operations"]}
    roots = {r["role"]: symbol(r, True) for r in b["roots"]}
    all_symbols = [entry, *initializers, *operations.values(), *roots.values()]
    require(len(all_symbols) == len(set(all_symbols)),
            "duplicate actual original initializer, operation or error-root symbol")
    # At crate root a complete verified package path can be written with
    # or without its explicit crate:: prefix. Preserve the raw range hash
    # and allow only those two syntactically equivalent full known paths.
    root_lines = root_source[main["start"]:main["end"]].splitlines(keepends=True)
    # Exactly the previously supported real iter private allocation
    # is selected in this measured original ordinary scope. Keep it
    # distinct from local source initializers and rejoin actual emitted
    # module, source receipt and physical main statement independently.
    stock = b["stock_startup"]
    require(stock == actual["verified"]["stock_startup"]
            and type(stock) is dict and set(stock) == {"semantic", "physical", "source_receipt"},
            "different actual verified stock startup ABI evidence")
    semantic, physical = stock["semantic"], stock["physical"]
    symbol_name = "crate::go_iter_startup::initialize"
    require(semantic["owner"] == "iter" and semantic["action"] == "private_init"
            and semantic["action_symbol"] == symbol_name
            and physical["owner"] == "iter" and physical["action"] == "private_init"
            and type(semantic["before_initializer_count"]) is int
            and 0 <= semantic["before_initializer_count"] <= len(initializers)
            and symbol_name not in all_symbols,
            "different actual selected stock startup action/order")
    for pin, expected_path in ((physical["module"], "src/go_iter_startup.rs"),
                               (physical["source_receipt"], "go2rust-stock-iter-init.json")):
        require(type(pin) is dict and set(pin) == {"path", "sha256", "bytes"}
                and pin["path"] == expected_path and expected_path in inventory["files"],
                "different actual fixed iter startup source asset")
        data = custody.raw(actual["generated"] / custody.relative(expected_path))
        require(inventory["files"][expected_path] == {"bytes": len(data), "sha256": sha(data)}
                and pin["bytes"] == len(data) and pin["sha256"] == sha(data),
                "different actual fixed iter startup asset bytes")
    require("src/go_iter_startup.rs" in actual["required"]
            and stock["source_receipt"] == custody.checked_json(custody.raw(
                actual["generated"] / "go2rust-stock-iter-init.json")),
            "different actual linked iter module or stock source receipt")
    site = physical["main"]
    require(site["rust_file"] == ROOT and type(site["rust_start"]) is int
            and type(site["rust_end"]) is int
            and main["start"] <= site["rust_start"] < site["rust_end"] <= main["end"]
            and root_source[site["rust_start"]:site["rust_end"]] ==
                b"    crate::go_iter_startup::initialize();\n"
            and sha(root_source[site["rust_start"]:site["rust_end"]]) == site["rust_sha256"],
            "different actual physical iter action main call")
    before_count = semantic["before_initializer_count"]
    sequence = [*initializers[:before_count], symbol_name, *initializers[before_count:]]
    expected_symbols = [*sequence, entry]
    require(root_source.count(b"fn main() {\n") == 1 and len(root_lines) == len(expected_symbols) + 2
            and root_lines[0] == b"fn main() {\n" and root_lines[-1] == b"}\n"
            and all(line in {("    " + name + "();\n").encode("ascii"),
                             ("    " + name.removeprefix("crate::") + "();\n").encode("ascii")}
                    for line, name in zip(root_lines[1:-1], expected_symbols)),
            "different actual root's complete package-init/command sequence")
    # Bind only the actual initializer sequence, never execute command main.
    return {"receipt": b, "initializers": initializers, "stock_startup": stock,
            "startup_sequence": sequence, "operations": operations, "roots": roots,
            "root_original_sha256": sha(root_source)}


def test_glue(binding):
    # All substituted tokens have passed actual physical source/receipt checks
    # and the constrained crate symbol grammar; no arbitrary Rust expression.
    operations, roots = binding["operations"], binding["roots"]
    lines = ["#[test]", "fn actual_wrapper_contract() {"]
    lines += ["    " + x + "();" for x in binding["startup_sequence"]]
    lines += [
        "    let extent = " + roots["extent"] + ".with(|slot| slot.load());",
        "    let bounds = " + roots["bounds"] + ".with(|slot| slot.load());",
        "    use crate::go2rust_test_readonly_snapshot_abi::{assert_readonly_snapshot_abi, ReadonlySnapshotAbiInput};",
        "    assert_readonly_snapshot_abi(",
        "        ReadonlySnapshotAbiInput {",
        '            path: b"blocks.bin",',
        "            invalid_geometry: 7, valid_geometry: 16, expected_count: 2,",
        "            expected_first_view: &[5, 0, 0, 0, 0, 0, 0, 5],",
        "        }, &extent, &bounds,",
        "        |path, chunk| " + operations["reader_open"] + "(path, chunk),",
        "        |receiver, verify| " + operations["reader_verify"] + "(receiver.clone(), verify),",
        "        |receiver| " + operations["reader_count"] + "(receiver.clone()),",
        "        |receiver, id| " + operations["reader_get"] + "(receiver.clone(), id),",
        "        |receiver| " + operations["reader_close"] + "(receiver.clone()),",
        "    );",
        "}",
    ]
    return ("\n".join(lines) + "\n").encode("ascii")


def stage_verified(repository, work, custody, actual, binding):
    generated = actual["generated"]
    old = actual["original"]["inventory"]
    stage = work / "private-abi-crate"
    stage.mkdir()
    for rel in old["directories"]:
        (stage / custody.relative(rel)).mkdir()
    for rel, pin in old["files"].items():
        src = generated / custody.relative(rel)
        data = custody.raw(src)
        require({"bytes": len(data), "sha256": sha(data)} == pin,
                "different original generated byte before private staging")
        dest = stage / custody.relative(rel)
        write_new(dest, data)
        dest.chmod(stat.S_IMODE(src.lstat().st_mode))
    require(custody.inventory(stage) == old and custody.inventory(generated) == old,
            "different exact private generated byte-for-byte source copy")
    stage_formatter = stage / custody.relative(FORMATTER_ASSET)
    correction, corrected = formatter_test_correction(repository, custody, custody.raw(stage_formatter),
                                                      actual["historical_translation_reference"])
    require(correction == actual["formatter_test_only_correction"],
            "different actual measured private formatter correction provenance")
    if correction["correction_applied"]:
        stage_formatter.chmod(stat.S_IMODE(stage_formatter.lstat().st_mode) | 0o200)
        stage_formatter.write_bytes(corrected)
    require(custody.raw(stage_formatter) == corrected and custody.inventory(generated) == old,
            "different corrected private formatter or original generated source")
    require(ABI_STAGE not in old["files"] and GLUE_STAGE not in old["files"],
            "reserved ABI test-only module path already exists")
    abi = custody.raw(repository / custody.relative(ABI_SOURCE))
    require(len(abi) == ABI_BYTES and sha(abi) == ABI_SHA, "different exact ABI assertion source")
    glue = test_glue(binding)
    write_new(stage / ABI_STAGE, abi)
    write_new(stage / GLUE_STAGE, glue)
    original_root = custody.raw(stage / ROOT)
    require(sha(original_root) == binding["root_original_sha256"],
            "different private actual original root before test-only append")
    appended = (original_root + b"\n#[cfg(test)]\n"
                b'#[path = "go2rust_test_readonly_snapshot_abi.rs"]\nmod go2rust_test_readonly_snapshot_abi;\n'
                b"#[cfg(test)]\n"
                b'#[path = "go2rust_test_readonly_snapshot_binding.rs"]\nmod go2rust_test_readonly_snapshot_binding;\n')
    private_root = stage / ROOT
    private_root.chmod(stat.S_IMODE(private_root.lstat().st_mode) | 0o200)
    private_root.write_bytes(appended)
    expected = {"directories": old["directories"], "files": dict(old["files"])}
    expected["files"][ROOT] = {"bytes": len(appended), "sha256": sha(appended)}
    expected["files"][FORMATTER_ASSET] = correction["private_emitted"]
    expected["files"][ABI_STAGE] = {"bytes": len(abi), "sha256": sha(abi)}
    expected["files"][GLUE_STAGE] = {"bytes": len(glue), "sha256": sha(glue)}
    require(custody.inventory(stage) == expected and custody.inventory(generated) == old,
            "different isolated private test-only source additions")
    write_json(work / "PRIVATE-SOURCE.json", {"original": old, "private": expected,
               "actual_binding": binding, "test_name": TEST_NAME,
               "formatter_test_only_correction": correction, "formatter_test_name": FORMATTER_TEST,
               "appended_only_to_private_root": True})
    return stage, expected


def setup_rust(work, prior, custody):
    prior_tools = custody.checked_json(custody.raw(prior / "TOOL-CUSTODY.json"))["rust_tools"]
    require(type(prior_tools) is dict and set(prior_tools) == RUST_TOOLS,
            "different actual prior Rust tool custody")
    # Reuse the pinned installed local toolchain; rustup only resolves the
    # local installed binaries. No install or source/package acquisition.
    rustup_path = shutil.which("rustup")
    require(rustup_path is not None, "missing locally installed rustup")
    rustup = physical_file(Path(rustup_path).resolve(strict=True))
    lookup = {k: os.environ[k] for k in ("HOME", "PATH", "RUSTUP_HOME", "CARGO_HOME") if k in os.environ}
    lookup.update(RUSTUP_TOOLCHAIN="1.93.1", LC_ALL="C", TZ="UTC")
    paths = {}
    for name in ("rustc", "cargo"):
        out, _, _ = process(work, name + "-path", [rustup, "which", name], work, lookup, 30)
        value = out.decode("utf-8", "strict").strip()
        require(value and "\n" not in value, "different local Rust tool resolution")
        paths[name] = physical_file(Path(value).resolve(strict=True))
    paths["rustdoc"] = physical_file((paths["rustc"].parent / "rustdoc").resolve(strict=True))
    for name in ("cc", "gcc", "ar", "as", "ld"):
        value = shutil.which(name)
        require(value is not None, "missing actual local Rust link tool " + name)
        paths[name] = physical_file(Path(value).resolve(strict=True))
    rust_tools, empty_path, home, tmp, cargo_home = (work / n for n in
         ("rust-tools", "empty-path", "rust-home", "rust-tmp", "rust-cargo-home"))
    for path in (rust_tools, empty_path, home, tmp, cargo_home):
        path.mkdir()
    tool_receipt = {}
    for name, path in paths.items():
        require(os.access(path, os.X_OK), "different actual executable Rust tool")
        digest = file_pin(path)["sha256"]
        require(digest == prior_tools[name]["sha256"], "different actual retained Rust tool bytes: " + name)
        (rust_tools / name).symlink_to(path)
        tool_receipt[name] = {"path": str(path), "sha256": digest}
    rust_env = {"PATH": str(rust_tools), "HOME": str(home), "TMPDIR": str(tmp),
                "LC_ALL": "C", "TZ": "UTC", "CARGO_HOME": str(cargo_home), "RUSTC": str(paths["rustc"]),
                "RUSTDOC": str(paths["rustdoc"]), "CARGO_NET_OFFLINE": "true"}
    run_env = {"PATH": str(empty_path), "HOME": str(home), "TMPDIR": str(tmp), "LC_ALL": "C", "TZ": "UTC"}
    require(not shutil.which("go", path=rust_env["PATH"]) and not shutil.which("go", path=run_env["PATH"]),
            "Go unexpectedly reachable on isolated ABI Rust PATH")
    for name in ("rustc", "cargo"):
        out, _, _ = process(work, name + "-version", [paths[name], "--version"], work, rust_env, 30)
        require(out.startswith((name + " 1.93.1 ").encode("ascii")), "different pinned actual Rust version")
    write_json(work / "ABI-TOOL-CUSTODY.json", {"tools": tool_receipt, "rust_environment": rust_env,
                                                "test_environment": run_env, "same_retained_binary_hashes": True})
    return paths, rust_env, run_env, tool_receipt


def check_cargo_ancestors(stage, work):
    # Cargo searches ancestors of cwd; no ambient project configuration,
    # alternate build target or toolchain override may govern the private copy.
    for base in {stage, work, *stage.parents, *work.parents}:
        for rel in (".cargo/config", ".cargo/config.toml", "rust-toolchain", "rust-toolchain.toml"):
            require(not os.path.lexists(base / rel), "unexpected ambient ABI Cargo configuration")


def rust_metadata(work, stage, cargo, rust_env, custody):
    env = rust_env | {"CARGO_TARGET_DIR": str(work / "metadata-target")}
    raw, _, status = process(work, "cargo-metadata", [cargo, "metadata", "--locked", "--offline",
            "--no-deps", "--format-version=1", "--manifest-path", stage / "Cargo.toml"], stage, env, 60)
    meta = custody.checked_json(raw)
    require(type(meta["packages"]) is list and len(meta["packages"]) == 1
            and meta["workspace_root"] == str(stage)
            and meta["target_directory"] == str(work / "metadata-target"),
            "different actual dependency-free private Cargo workspace")
    pkg = meta["packages"][0]
    require(pkg["name"] == "go2rust-output" and pkg["version"] == "0.0.0"
            and pkg["manifest_path"] == str(stage / "Cargo.toml") and pkg["dependencies"] == []
            and meta["workspace_members"] == [pkg["id"]] and meta["resolve"] is None
            and len(pkg["targets"]) == 1, "different actual single private Cargo package")
    target = pkg["targets"][0]
    require(target["name"] == "go2rust-output" and target["kind"] == ["bin"]
            and target["crate_types"] == ["bin"] and target["src_path"] == str(stage / ROOT)
            and target["edition"] == "2021" and target["test"] is True,
            "different actual generated testable binary target")
    return pkg["id"], target, status


def actual_test_executable(raw, stage, target_dir, package_id, target, mode, custody):
    artifacts, finished = [], []
    for line in raw.splitlines():
        require(not finished, "unexpected Cargo JSON after affirmative build-finished")
        require(line.strip() == line and line, "different actual Cargo JSON message framing")
        message = custody.checked_json(line)
        reason = message.get("reason")
        if reason == "compiler-artifact":
            artifacts.append(message)
        elif reason == "build-finished":
            finished.append(message)
        elif reason == "compiler-message":
            require(message["message"]["level"] != "error", "actual Rust ABI compiler error")
        else:
            raise RuntimeError("unexpected actual dependency-free Cargo test message: " + str(reason))
    require(len(artifacts) == 1 and len(finished) == 1 and finished[0]["success"] is True,
            "different actual single test-compiled Cargo artifact")
    item = artifacts[0]
    require(item["package_id"] == package_id and item["target"] == target
            and item["manifest_path"] == str(stage / "Cargo.toml")
            and item["profile"]["test"] is True and item["fresh"] is False
            and item["profile"]["opt_level"] == ("3" if mode == "release" else "0")
            and item["profile"]["debug_assertions"] is (mode == "debug")
            and item["profile"]["overflow_checks"] is (mode == "debug")
            and item["features"] == [] and type(item["executable"]) is str,
            "different actual test artifact package/profile/target")
    exe = physical_file(simple_absolute(Path(item["executable"])))
    require(exe.parent == target_dir / mode / "deps" and item["filenames"] == [str(exe)]
            and re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name) is not None
            and os.access(exe, os.X_OK), "different physical actual Linux Rust test executable")
    dep = physical_file(exe.with_suffix(".d"))
    return exe, dep, item


def test_dependency_sources(raw, dep, exe, stage, custody):
    # rustc test artifact dep-info is not Cargo's one-rule root executable .d
    # used by the prior ordinary app. Parse actual simple Linux dep-info rules
    # under an explicit no-escaping path profile; reject any other shape.
    text = raw.decode("utf-8", "strict")
    require(text.endswith("\n") and not any(c in text for c in ("\r", "\t", "\0", "\\", "$", "#")),
            "unsupported actual Rust test dep-info spelling")
    def path(word):
        require(word and not any(c in word for c in (" ", ":", "\0")), "different dep-info path token")
        p = Path(word)
        q = simple_absolute(Path(os.path.normpath(p if p.is_absolute() else stage / p)))
        require(q.resolve(strict=True) == q, "different physical dep-info path")
        return q
    rules = {}
    for line in text.splitlines():
        if not line:
            continue
        lhs, sep, rhs = line.partition(":")
        require(sep and lhs and not lhs.endswith(" ")
                and (not rhs or (rhs.startswith(" ") and not rhs.endswith(" "))),
                "different actual Rust test dep-info rule")
        values = rhs[1:].split(" ") if rhs else []
        require(all(values) and len(values) == len(set(values)) if values else True,
                "different Rust test dep-info prerequisites")
        key = path(lhs)
        require(key not in rules, "duplicate physical Rust test dep-info target")
        rules[key] = {path(x) for x in values}
    require(exe in rules and dep in rules and rules[exe] and rules[exe] == rules[dep],
            "missing exact physical Rust test artifact executable dependency rule")
    linked = rules[exe]
    require(all(p.is_relative_to(stage) and physical_file(p) for p in linked),
            "unexpected non-generated Rust test dependency")
    rest = {k: v for k, v in rules.items() if k not in {exe, dep}}
    require(set(rest) == linked and all(not v for v in rest.values()),
            "different actual rustc test source phony rule census")
    return sorted(p.relative_to(stage).as_posix() for p in linked)


def check_test_transcript(stdout, stderr, test_name):
    require(test_name in (TEST_NAME, FORMATTER_TEST), "different exact selected private Rust test")
    text = stdout.decode("utf-8", "strict")
    require(text.endswith("\n") and "\r" not in text and "\0" not in text,
            "different actual complete Rust ABI test stdout framing")
    lines = [line for line in text.splitlines() if line]
    require(stderr == b"" and len(lines) == 3 and lines[:2] ==
            ["running 1 test", "test " + test_name + " ... ok"]
            and re.fullmatch(r"test result: ok\. 1 passed; 0 failed; 0 ignored; 0 measured; [0-9]+ filtered out; finished in [0-9]+\.[0-9]+s", lines[2]) is not None,
            "different complete actual one ABI Rust unit transcript")


def qualify(repository, prior, work, verify_generated, bind_actual, expected_prior_sha256):
    """Root-selected subsequent Rust-only check.

    verify_generated is the exact B ordinary pure source/typed/physical checker.
    bind_actual is the final exact F/B actual source/receipt symbol binding
    function, not a supplied text mapping. Neither may launch a process.
    expected_prior_sha256 is the normal authenticated raw prior proof digest.
    """
    repository = physical_directory(Path(repository))
    prior = simple_absolute(physical_directory(Path(prior)))
    work = simple_absolute(Path(work))
    require(work.parent.resolve(strict=True) == work.parent and not os.path.lexists(work)
            and all(not a.is_relative_to(b) and not b.is_relative_to(a)
                    for a, b in ((work, repository), (work, prior), (prior, repository)))
            and callable(verify_generated) and callable(bind_actual)
            and type(expected_prior_sha256) is str and re.fullmatch(r"[0-9a-f]{64}", expected_prior_sha256),
            "different fresh disjoint standalone ABI qualification roots")
    custody = load_pinned(repository / "scripts/verify/neutral-dual-local-resource-custody.py",
                           CUSTODY_SHA, "abi_fixture_custody")
    process_core = load_pinned(repository / "scripts/verify/neutral-dual-local-resource-process.py",
                           PROCESS_CORE_SHA, "abi_prior_process_core")
    # Rejoin the exact common protected helper pin the previous B process used;
    # this ABI driver does not call its Go/native/build/app launch functions.
    require(file_pin(repository / "scripts/verify/verify-typed-ir.py")["sha256"] == VERIFY_HELPER_SHA,
            "different prior qualified common helper")
    work.mkdir()
    phase(work, "actual_retained_ordinary_source_and_receipt")
    try:
        actual = actual_prior(repository, prior, custody, process_core, verify_generated)
        require(actual["prior_proof_sha256"] == expected_prior_sha256,
                "different authenticated actual prior proof raw bytes before any ABI process")
        binding = checked_binding(actual, custody, bind_actual)
        phase(work, "stage_actual_verified_private_rust_only_abi")
        stage, expected = stage_verified(repository, work, custody, actual, binding)
        paths, rust_env, run_env, tool_receipt = setup_rust(work, prior, custody)
        check_cargo_ancestors(stage, work)
        package_id, target, metadata_status = rust_metadata(work, stage, paths["cargo"], rust_env, custody)
        cases = {}
        for mode in ("debug", "release"):
            phase(work, "actual_rust_only_abi_" + mode)
            require(custody.inventory(stage) == expected, "different private source before ABI compile")
            target_dir = work / (mode + "-target")
            env = rust_env | {"CARGO_TARGET_DIR": str(target_dir)}
            args = [paths["cargo"], "test", "--no-run", "--locked", "--offline", "--message-format=json",
                    "--bin", "go2rust-output", "--manifest-path", stage / "Cargo.toml", "--target-dir", target_dir]
            if mode == "release":
                args.append("--release")
            cargo_raw, _, built = process(work, mode + "-build", args, stage, env)
            exe, dep, artifact = actual_test_executable(cargo_raw, stage, target_dir, package_id, target, mode, custody)
            raw_dep = custody.raw(dep)
            write_new(work / (mode + "-sources.d"), raw_dep)
            linked = test_dependency_sources(raw_dep, dep, exe, stage, custody)
            require(set([ROOT, ABI_STAGE, GLUE_STAGE, *actual["required"]]) <= set(linked)
                    and set(linked) <= set(expected["files"]),
                    "missing actual prior ordinary wrapper/hand/runtime or new test-only source linkage")
            require(custody.inventory(stage) == expected, "different private source after ABI compile")
            pin = file_pin(exe)
            retained = work / ("abi-" + mode)
            write_new(retained, physical_file(exe).read_bytes())
            retained.chmod(0o755)
            require(file_pin(retained) == pin, "different retained measured Rust ABI test executable")
            data_dir = work / (mode + "-input")
            custody.stage_process_input(repository, data_dir)
            stdout, stderr, tested = process(work, mode + "-test",
                        [exe, "--exact", TEST_NAME, "--nocapture", "--test-threads=1"],
                        data_dir, run_env, 120)
            check_test_transcript(stdout, stderr, TEST_NAME)
            custody.verify_process_input(repository, data_dir)
            # Same exact newly built private binary, one independent run
            # of its pre-existing corrected formatter runtime test.
            stdout, stderr, formatter_tested = process(work, mode + "-formatter-test",
                        [exe, "--exact", FORMATTER_TEST, "--nocapture", "--test-threads=1"],
                        data_dir, run_env, 120)
            check_test_transcript(stdout, stderr, FORMATTER_TEST)
            custody.verify_process_input(repository, data_dir)
            require(file_pin(exe) == pin and file_pin(retained) == pin
                    and custody.inventory(stage) == expected
                    and custody.inventory(actual["generated"]) == actual["original"]["inventory"],
                    "different measured actual executable/private/original source after ABI unit")
            cases[mode] = {"artifact": artifact, "actual_test": TEST_NAME, "binary": pin,
                           "dependency_sha256": sha(raw_dep), "linked_sources": linked,
                           "build": built, "test": tested, "formatter_test": formatter_tested,
                           "actual_formatter_test": FORMATTER_TEST}
        phase(work, "final_actual_source_root_and_abi_revalidation")
        rechecked = actual_prior(repository, prior, custody, process_core, verify_generated)
        require(rechecked == actual and checked_binding(rechecked, custody, bind_actual) == binding
                and custody.inventory(stage) == expected
                and all(file_pin(Path(row["path"]))["sha256"] == row["sha256"] for row in tool_receipt.values()),
                "different actual final baseline/source/ABI binding/tool rejoin")
        result = {"schema": "go2rust-neutral-ordinary-readonly-actual-rust-abi-proof/v1",
                  "actual_prior_process_sha256": actual["prior_proof_sha256"],
                  "actual_prior_generated": actual["original"]["inventory"],
                  "actual_private_test_source": expected, "binding": binding,
                  "actual_protected_memory_and_error_runtime": actual["memory_runtime"],
                  "formatter_test_only_correction": actual["formatter_test_only_correction"],
                  "metadata": metadata_status, "profiles": cases,
                  "internal_same_backing_identity": True, "canonical_original_error_roots": True,
                  "actual_independent_owner_retirement": True, "no_source_address_or_after_close_admission": True,
                  "original_Go_native_or_app_execution": False, "provider_grant": False,
                  "host_close_errno_or_fault_parity": False}
        if actual["historical_native_reference"] is not None:
            result["actual_prior_historical_native_reference"] = actual["historical_native_reference"]
            result["actual_prior_native_status_evidence"] = "historical_guarded_native_success"
            result["actual_prior_native_raw_status_available"] = False
        if actual["historical_translation_reference"] is not None:
            result["actual_prior_historical_translation_reference"] = actual["historical_translation_reference"]
        result["actual_prior_baseline_translation"] = actual["translation_result"]
        result["actual_prior_revised_translation"] = actual["revised_translation_result"]
        write_json(work / "ABI-RESULT.json", result)
        phase(work, "complete_actual_rust_only_abi")
        return result
    except Exception as exc:
        write_json(work / "ABI-STOP.json", {"phase": (work / "PHASE.txt").read_text().strip(),
                                           "reason": str(exc), "actual_abi_pass": False})
        raise
