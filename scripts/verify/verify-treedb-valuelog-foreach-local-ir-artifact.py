#!/usr/bin/env python3
"""Verify retained original ForEach private local IR receipt; no compiler/source/native/Rust execution."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import shutil
import stat
import sys
import tempfile
import types
import zipfile

PREVIOUS_ARTIFACT_ID = 17982357955
PREVIOUS_ARTIFACT_SIZE = 1437135
PREVIOUS_ARTIFACT_SHA = "2fbc346fe8b1e891585fe24303d6f591fe5702117a88d72b9707c358c56adb9e"
PREVIOUS_RESULT_SHA = "b1cff3345514dc690c5eeddbf958e2a67fb549eff4f4c4bc01f7a7a532dc8a1c"
PREVIOUS_DIAGNOSTICS_SHA = "e5b8bc9a2c26df77fc99ab65c66c809eb39b49bb584b9e28aeea65b6e5df0f68"
PREVIOUS_DIAGNOSTICS_BYTES = 9977427
PREVIOUS_COMPILER_PARENT = "48b95e0e24ecefd02d90afc9675cfcaafb9cc674"
PREVIOUS_WITNESS_HEAD = "3dc767ef5133004210a7abda8cdc620e73162148"
PREVIOUS_WITNESS_TREE = "b4cbe7d57565a6f5667bfe0d5c15202127f7082f"
PREVIOUS_SCRIPT_BLOB = "528c3f714e64b864c7acd7ce50be2a73090a72cd"
PREVIOUS_FAILURE = "different actual callback result/error forwarding/nil exhaustion receipt"
PREVIOUS_ROSTER_SHA = "66d80bbe055193813ed2deb766de61169a7782151afa65bd6d37d492f58d0e0f"
PREVIOUS_REJECT_DETAIL_SHA = "c4ebf4c35f3b475054397e3fb76f798ccb54be0f4c83c6e46c5daa93993f62d6"

def digest(data):
    return hashlib.sha256(data).hexdigest()

def require(ok, why):
    if not ok:
        raise RuntimeError(why)

# Load only the exact authenticated prior checked verifier's definitions.
# Correct precisely the two field tags from the actual Go declaration
# (callback_result and nil_predicate) and its corresponding mutant.
# No artifact bytes are interpreted as Python or executable input.
legacy_path = Path(__file__).resolve(strict=True).with_name("qualify-treedb-valuelog-foreach-local-ir.py")
require(legacy_path.is_file() and not legacy_path.is_symlink(), "missing physical prior verifier")
legacy_raw = legacy_path.read_bytes()
require(hashlib.sha1(b"blob " + str(len(legacy_raw)).encode("ascii") + b"\0" + legacy_raw).hexdigest() == PREVIOUS_SCRIPT_BLOB,
        "different checked prior verifier bytes")
fixed = legacy_raw.decode("ascii")
for before, after in (
    ('error.get("result")==dynamic["result"]', 'error.get("callback_result")==dynamic["result"]'),
    ('("symbol","predicate","error_target"', '("symbol","nil_predicate","error_target"'),
    ('c["error"]["result"]=c["static_call"]["result"]', 'c["error"]["callback_result"]=c["static_call"]["result"]'),
):
    require(fixed.count(before) == 1 and after not in fixed, "different exact prior receipt key site")
    fixed = fixed.replace(before, after)
legacy = types.ModuleType("prior_foreach_source_verifier")
legacy.__file__ = str(legacy_path)
exec(compile(fixed, str(legacy_path), "exec"), legacy.__dict__)

PAIR_KEYS = {"profile":"profile_command", "cache":"cache_setup", "go-list":"go_list", "translate":"compiler"}
MEMBERS = {"RESULT.json", "diagnostics.json"} | {f"{label}.{stream}" for label in PAIR_KEYS for stream in ("stdout","stderr")}

def read_prior(archive):
    require(archive.stat().st_size == PREVIOUS_ARTIFACT_SIZE, "different retained artifact size")
    raw = archive.read_bytes()
    require(digest(raw) == PREVIOUS_ARTIFACT_SHA, "different retained artifact bytes")
    with zipfile.ZipFile(archive) as z:
        rows = z.infolist()
        require(len(rows) == len(MEMBERS) and {row.filename for row in rows} == MEMBERS and
                sum(row.file_size for row in rows) <= 96*1024*1024, "different retained exact bounded member inventory")
        for row in rows:
            require(not row.is_dir() and stat.S_IFMT(row.external_attr >> 16) in (0,stat.S_IFREG) and
                    0 <= row.file_size <= 64*1024*1024 and not row.flag_bits & 1, "unsafe or oversized retained member")
        data = {name:z.read(name) for name in MEMBERS}
    require(digest(data["RESULT.json"]) == PREVIOUS_RESULT_SHA, "different retained prior RESULT")
    require(len(data["diagnostics.json"]) == PREVIOUS_DIAGNOSTICS_BYTES and
            digest(data["diagnostics.json"]) == PREVIOUS_DIAGNOSTICS_SHA, "different retained compiler diagnostics")
    previous = json.loads(data["RESULT.json"])
    require(previous.get("schema") == "rg-fresh-original-valuelog-foreach-two-method-local-ir/v1" and
            previous.get("compiler_parent") == PREVIOUS_COMPILER_PARENT and
            previous.get("outcome") == "probe_integrity_or_operation_failure" and previous.get("first_reason") == PREVIOUS_FAILURE and
            previous.get("compiler_stage") == "source" and previous.get("diagnostics_bytes") == PREVIOUS_DIAGNOSTICS_BYTES and
            previous.get("diagnostics_sha256") == PREVIOUS_DIAGNOSTICS_SHA and previous.get("translation_attempted") is True and
            previous.get("ordinary_project_emitted") is False and previous.get("native_original_executed") is False and
            previous.get("rust_application_built_or_executed") is False and previous.get("receipt_controls") == {"local_pin_identity":True},
            "different retained first actual measurement/qualification failure")
    for label, key in PAIR_KEYS.items():
        receipt = previous[key]
        require(receipt["status"] == (2 if label == "translate" else 0), "different previously measured stage status")
        for stream in ("stdout","stderr"):
            body = data[f"{label}.{stream}"]
            require(len(body) == receipt[f"{stream}_bytes"] and digest(body) == receipt[f"{stream}_sha256"],
                    "different retained exact stage transcript")
    original, selected, reject = previous["original"], previous["selection"], previous["first_reject"]
    sub = original["subindex"]
    require(original.get("commit") == legacy.PIN and original.get("tree") == legacy.TREE and
            original.get("go_blob") == legacy.ORIGINAL_BLOB and original.get("go_file") == legacy.ORIGINAL and
            original.get("go_start") == legacy.DECL_START and original.get("go_end") == legacy.DECL_END and
            sub.get("id") == legacy.SUBINDEX_ID and sub.get("go_start") == legacy.SUBINDEX_START and
            sub.get("go_end") == legacy.SUBINDEX_END and sub.get("declaration_git_blob") == legacy.SUBINDEX_BLOB and
            [(row["go_type"],row["go_file"],row["go_start"],row["go_end"],row["declaration_git_blob"]) for row in original["nominal_type_sources"]] == legacy.NOMINAL_TYPES and
            previous.get("reachability_additions") == {legacy.COMMAND:digest(legacy.COMMAND_BYTES)},
            "different retained original immutable declaration custody")
    require(selected["package_count"] == 209 and selected["external_module_count"] == 11 and
            selected["external_package_rows"] == 48 and previous["selected_local_tree"] ==
            {"roster_sha256":PREVIOUS_ROSTER_SHA,"selected_local_files":316,"tracked_files":315,"tracked_source_bytes":4334205},
            "different retained actual source selection custody")
    listed = legacy.stream_json(data["go-list.stdout"])
    actual_paths = [row.get("ImportPath") for row in listed]
    require(len(listed) == 209 and len(set(actual_paths)) == 209 and legacy.OWNER in actual_paths and
            "treedb.dev/cmd/rg-valuelog-foreach-local-ir-probe" in actual_paths,
            "different retained raw selected package roster")
    require(reject.get("code") == "typed-ir-source" and digest(reject["detail"].encode()) == PREVIOUS_REJECT_DETAIL_SHA,
            "different retained ordinary source preflight boundary")
    return previous, data["diagnostics.json"]

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--artifact", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    archive = legacy.physical(Path(args.artifact))
    out = Path(args.out)
    require(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
            not out.exists() and not out.is_symlink(), "output must be fresh and physical")
    # Stage outside the upload path; expose no incomplete positive
    # receipt, even if an actual shape or control fails late.
    staged = Path(tempfile.mkdtemp(prefix=".foreach-artifact-stage-", dir=out.parent))
    report = {"schema":"rg-retained-original-valuelog-foreach-local-ir-verification/v1",
              "prior_artifact":{"id":PREVIOUS_ARTIFACT_ID,"bytes":PREVIOUS_ARTIFACT_SIZE,"sha256":PREVIOUS_ARTIFACT_SHA},
              "prior_witness_head":PREVIOUS_WITNESS_HEAD,"prior_witness_tree":PREVIOUS_WITNESS_TREE,
              "prior_compiler_parent":PREVIOUS_COMPILER_PARENT,"prior_result_sha256":PREVIOUS_RESULT_SHA,
              "prior_failure":PREVIOUS_FAILURE,"source_compiler_reexecuted":False,"native_original_executed":False,
              "rust_application_built_or_executed":False,"ordinary_project_emitted":False,
              "dynamic_callback_execution_authority":False,"outcome":"incomplete"}
    try:
        previous, raw = read_prior(archive)
        report.update({key:previous[key] for key in ("original","selection","selected_local_tree","reachability_additions","first_reject","compiler_sha256")})
        diagnostics = staged / "diagnostics.json"
        with diagnostics.open("xb") as handle:
            handle.write(raw)
        checked = json.loads(raw)["archive_source_admission"]["diagnostic_checked_source"]
        actual = checked["focused_source_calls"]["local_body"]["method_closure"]["error"]
        require("callback_result" in actual and "nil_predicate" in actual and "result" not in actual and "predicate" not in actual,
                "different actual serialized error field tags")
        report["actual_error_field_tags"] = ["callback_result","nil_predicate"]
        report["receipt_controls"] = legacy.verify_receipt_controls(staged)
        result = legacy.verified_compiler_refusal(diagnostics,previous["first_reject"],previous["selection"],previous["original"],report)
        wrong = copy.deepcopy(checked)
        wrong["focused_source_calls"]["local_body"]["method_closure"]["error"]["nil_predicate"]=0
        report["archive_admission"]["actual_receipt_controls"]["missing_actual_nil_predicate"] = legacy.must_refuse(
            lambda:legacy.checked_local_closure(wrong,previous["original"]),"missing actual nil predicate")
        require(result == "original_foreach_two_method_local_ir_checked_no_execution", "retained exact local closure not verified")
        report["outcome"] = "retained_original_foreach_two_method_local_ir_verified_no_execution"
        with (staged/"RESULT.json").open("x") as handle:
            json.dump(report,handle,sort_keys=True,indent=2)
            handle.write("\n")
        result_sha = digest((staged/"RESULT.json").read_bytes())
        require(set(p.name for p in staged.iterdir()) == {"RESULT.json","diagnostics.json"}, "different exact staged output inventory")
        require(not out.exists() and not out.is_symlink(), "output acquired another owner")
        staged.rename(out)
        admission = report["archive_admission"]
        print(json.dumps({"outcome":report["outcome"],"result_sha256":result_sha,"prior_artifact":report["prior_artifact"],
             "actual_error_field_tags":report["actual_error_field_tags"],"focused_local_ir":admission.get("focused_local_ir"),
             "actual_receipt_controls":admission.get("actual_receipt_controls"),"source_compiler_reexecuted":False,
             "native_original_executed":False,"rust_application_built_or_executed":False,"ordinary_project_emitted":False,
             "dynamic_callback_execution_authority":False},sort_keys=True))
        return 0
    except (RuntimeError,OSError,ValueError,KeyError,TypeError,IndexError,zipfile.BadZipFile) as error:
        print(json.dumps({"outcome":"artifact_verification_failure","first_reason":str(error),"prior_artifact":report["prior_artifact"],
                          "source_compiler_reexecuted":False,"native_original_executed":False,
                          "rust_application_built_or_executed":False,"ordinary_project_emitted":False},sort_keys=True))
        return 1
    finally:
        if staged.exists():
            shutil.rmtree(staged)

if __name__ == "__main__":
    sys.exit(main())
