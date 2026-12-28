#!/usr/bin/env python3
"""Pure immutable historical/current source-epoch discrimination.
Reads two exact retained archives and actual current templates in memory.
Does not extract files, execute old binaries, compile Go/Rust, or replay a workload.
"""
import argparse
import hashlib
import io
import json
from pathlib import Path
import types
import zipfile

CORE_SHA = "736c64c3a617865634cb3853774d34e7ec4258c07d16db9dfbb5beb03c4eafe2"
ORDINARY = (30637759, "c1d56ac65a4c1a0c57dfd218e135611c11877c2041ef88b081c4dcb706d0884c")
ABI = (3764450, "462a5ca0c08f8433e19a72aa35a610a50a4fbff498c44abc94eabe1fefc552e4")
ABI_RESULT = (73363, "d96618658661548dd3e0f8c12404ce5bcb426e5b8a8489bc55f554c99cde41e6")
PREFIX = "ordinary-local-resources-proof/"

def require(ok, why):
    if not ok:
        raise RuntimeError(why)

def pin(raw):
    return (len(raw), hashlib.sha256(raw).hexdigest())

def archive(path, expected, count):
    require(path.is_absolute() and path.resolve(strict=True) == path and path.is_file() and
            path.stat().st_size == expected[0], "different immutable source-epoch archive extent")
    raw = path.read_bytes()
    require(pin(raw) == expected, "different immutable source-epoch archive")
    z = zipfile.ZipFile(io.BytesIO(raw))
    require(len(z.infolist()) == count == len(set(z.namelist())) and z.testzip() is None,
            "different exact immutable source-epoch archive roster/CRC")
    return z

class ReadOnly:
    @staticmethod
    def raw(path):
        require(path.is_absolute() and path.resolve(strict=True) == path and path.is_file(),
                "different actual compiler source path")
        return path.read_bytes()

def refuses(fn, reason):
    try:
        fn()
    except RuntimeError as err:
        require(reason in str(err), "different source-epoch refusal: " + str(err))
    else:
        raise RuntimeError("copied source-epoch substitution was admitted")

def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--ordinary", type=Path, required=True)
    ap.add_argument("--abi", type=Path, required=True)
    ap.add_argument("--fresh-generated", type=Path, required=True)
    args = ap.parse_args()
    repo = Path(__file__).resolve(strict=True).parents[2]
    core_path = repo / "scripts/verify/neutral-dual-local-resource-readonly-abi-process.py"
    raw = ReadOnly.raw(core_path)
    require(hashlib.sha256(raw).hexdigest() == CORE_SHA, "different exact source-epoch verifier")
    core = types.ModuleType("checked_runtime_source_epoch")
    core.__file__ = str(core_path)
    exec(compile(raw, str(core_path), "exec"), core.__dict__)
    with archive(args.ordinary, ORDINARY, 250) as old, archive(args.abi, ABI, 99) as abi:
        proof_raw = old.read(PREFIX + "PROCESS-PROOF.json")
        require(core.runtime_pin(proof_raw) == core.HISTORICAL_POSITIVE_PROOF, "different immutable prior proof")
        proof = json.loads(proof_raw)
        old_result_raw = abi.read("ABI-RESULT.json")
        require(pin(old_result_raw) == ABI_RESULT, "different immutable ABI result")
        old_result = json.loads(old_result_raw)
        copied_controls = 0
        for name in core.HISTORICAL_RUNTIME:
            live = ReadOnly.raw(repo / "internal/compiler/runtime" / name)
            prior_pins = old_result["actual_protected_memory_and_error_runtime"]
            for variant in ("baseline", "revised"):
                emitted = old.read(PREFIX + variant + "/generated/src/" + name)
                row = core.source_epoch_runtime(name, emitted, live, True)
                require(row == prior_pins["src/" + name] ==
                        proof["variants"][variant]["generated"]["files"]["src/" + name],
                        "different exact historic runtime identity/result")
                require(core.source_epoch_runtime(name, live, live, False) == core.runtime_pin(live),
                        "different current live-source identity")
                refuses(lambda: core.source_epoch_runtime(name, emitted + b"\n", live, True),
                        "different immutable historical runtime source")
                copied_controls += 1
                if emitted != live:
                    refuses(lambda: core.source_epoch_runtime(name, live, live, True),
                            "different immutable historical runtime source")
                    refuses(lambda: core.source_epoch_runtime(name, emitted, live, False),
                            "different actual current emitted runtime source")
                    copied_controls += 2
        historic = old.read(PREFIX + "baseline/generated/" + core.FORMATTER_ASSET)
        require(historic == old.read(PREFIX + "revised/generated/" + core.FORMATTER_ASSET),
                "different exact old formatter source")
        historical_translation = proof["variants"]["baseline"]["historical_translation_reference"]
        actual, corrected = core.formatter_test_correction(repo, ReadOnly, historic, historical_translation)
        require(actual == old_result["formatter_test_only_correction"] and
                corrected.replace(core.NEW_FMT_TEST, core.OLD_FMT_TEST, 1) == historic,
                "different exact previous measured private test-only correction")
        # Independently authenticate actual current emitted source files.
        fresh = args.fresh_generated
        require(fresh.is_absolute() and fresh.resolve(strict=True) == fresh and fresh.is_dir(),
                "different actual fresh generated source root")
        for path in ("Cargo.toml", "go2rust-manifest.json", "src/main.rs"):
            require(bool(ReadOnly.raw(fresh / path)), "missing actual fresh generated source manifest")
        for name in ("go_interface.rs", "go_interface_std.rs"):
            live = ReadOnly.raw(repo / "internal/compiler/runtime" / name)
            emitted = ReadOnly.raw(fresh / "src" / name)
            require(core.source_epoch_runtime(name, emitted, live, False) == core.runtime_pin(live),
                    "different actual fresh current runtime source")
        fresh_formatter = ReadOnly.raw(fresh / core.FORMATTER_ASSET)
        fresh_receipt, fresh_corrected = core.formatter_test_correction(repo, ReadOnly, fresh_formatter, None)
        require(not fresh_receipt["correction_applied"] and fresh_corrected == fresh_formatter,
                "different actual fresh current formatter source")
        # Synthetic current-prefix control only: the known old generated
        # tail is reused as inert bytes to exercise the source distinction;
        # this is not an actual generated current crate or runtime result.
        live = ReadOnly.raw(repo / core.FORMATTER_SOURCE)
        tail = historic[core.OLD_FORMATTER_PREFIX["bytes"]:]
        synthetic = live + tail
        receipt, current = core.formatter_test_correction(repo, ReadOnly, synthetic, None)
        require(not receipt["correction_applied"] and current == synthetic and
                receipt["current_protected_prefix"] == core.runtime_pin(live),
                "different exact current source-prefix dispatch")
        refuses(lambda: core.formatter_test_correction(repo, ReadOnly, historic, None),
                "different actual already-correct emitted formatter source")
        refuses(lambda: core.formatter_test_correction(repo, ReadOnly, synthetic, historical_translation),
                "different actual historic measured formatter source")
        refuses(lambda: core.formatter_test_correction(repo, ReadOnly, historic + b"\n", historical_translation),
                "different actual historic measured formatter source")
        copied_controls += 3
        require(copied_controls >= 17, "different source-epoch copied-control census")
        print("RG_FORMATTER_RUNTIME_EPOCHS " + json.dumps({
            "historical_ordinary": ORDINARY, "historical_abi": ABI,
            "historical_result": ABI_RESULT, "historic_correction_exact": True,
            "current_generated_formatter": core.runtime_pin(fresh_formatter),
            "current_actual_generated_source_verified": True,
            "current_synthetic_prefix_control_only": True, "copied_refusals": copied_controls,
            "old_compiler_native_rust_executed": False}, sort_keys=True), flush=True)

if __name__ == "__main__":
    main()
