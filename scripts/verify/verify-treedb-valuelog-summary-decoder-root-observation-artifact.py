#!/usr/bin/env python3
"""Reverify exact retained original decoder private ordinary CFG; no compiler/native/Rust execution."""
import argparse
import copy
import hashlib
import io
import json
from pathlib import Path
import re
import shutil
import stat
import tempfile
import types
import zipfile

PREVIOUS_ARTIFACT_ID = 17996105461
PREVIOUS_ARTIFACT_SIZE = 1460104
PREVIOUS_ARTIFACT_SHA = "83dc2ad36493145d4de4a3e441745f374fdc10843433f83644ca8eb3e8e1f55f"
PREVIOUS_RESULT_SHA = "c81529586f647d4569d76224060214cfbbf1fa8dc3f62d9f9b1e6da9a38c7205"
PREVIOUS_DIAGNOSTICS_SHA = "f72542a3d2c181a1ea1f7cef6bbe1ddcff0008c8f27abcb38c785af8c32b23c9"
PREVIOUS_DIAGNOSTICS_BYTES = 10385370
PREVIOUS_COMPILER_PARENT = "be3c45689b9ac8e7fd84bd03d0d5cca6507e5c6b"
PREVIOUS_WITNESS_HEAD = "36784fca7938d86d392d0f89aaac09d2e524c62e"
PREVIOUS_WITNESS_TREE = "6abcc83bbbc6e06e7aab29e439f7dbc8f767e5ed"
PREVIOUS_SCRIPT_BLOB = "b8a729174d76a38a0ee345c52336633a524c2477"
PREVIOUS_FAILURE = "different actual observed source span"
PREVIOUS_ROSTER_SHA = "88cd78f7db3addaef719480d36b824ce970946a5455f4d99160d9e33f3106491"
PREVIOUS_REJECT_DETAIL_SHA = "c4ebf4c35f3b475054397e3fb76f798ccb54be0f4c83c6e46c5daa93993f62d6"
PREVIOUS_STOCK = {"encoding/binary/binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
                  "errors/errors.go":"865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"}

def digest(data):
    return hashlib.sha256(data).hexdigest()

def require(ok, why):
    if not ok:
        raise RuntimeError(why)

# Only the exact prior verifier definitions are loaded. Actual compiler
# span rows use the checked Go JSON tags go_start/go_end; the previous
# independent parser used the wrong two field names. Artifact bytes are
# never executed, and the old source witness is not modified or rerun.
legacy_path=Path(__file__).resolve(strict=True).with_name("qualify-treedb-valuelog-summary-decoder-root-observation.py")
require(legacy_path.is_file() and not legacy_path.is_symlink(),"missing exact physical prior verifier")
legacy_raw=legacy_path.read_bytes()
require(hashlib.sha1(b"blob "+str(len(legacy_raw)).encode("ascii")+b"\0"+legacy_raw).hexdigest()==PREVIOUS_SCRIPT_BLOB,
        "different exact checked prior verifier")
fixed=legacy_raw.decode("utf-8")
before='a,b=span.get("start"),span.get("end")'
after='a,b=span.get("go_start"),span.get("go_end")'
require(fixed.count(before)==1 and after not in fixed,"different exact prior span field site")
fixed=fixed.replace(before,after)
legacy=types.ModuleType("authenticated_prior_decoder_observation_verifier")
legacy.__file__=str(legacy_path)
exec(compile(fixed,str(legacy_path),"exec"),legacy.__dict__)

PAIR_KEYS={"profile":"profile_command","cache":"cache_setup","go-list":"go_list","translate":"compiler"}
MEMBERS={"RESULT.json","diagnostics.json"}|{f"{label}.{stream}" for label in PAIR_KEYS for stream in ("stdout","stderr")}

def read_prior(archive):
    require(archive.stat().st_size==PREVIOUS_ARTIFACT_SIZE,"different retained artifact extent")
    raw=archive.read_bytes()
    require(digest(raw)==PREVIOUS_ARTIFACT_SHA,"different retained artifact bytes")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        require(len(rows)==len(MEMBERS) and {row.filename for row in rows}==MEMBERS and sum(row.file_size for row in rows)<=96*1024*1024,
                "different retained exact bounded member inventory")
        for row in rows:
            require(not row.is_dir() and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG) and
                    0<=row.file_size<=64*1024*1024 and not row.flag_bits&1,"unsafe or oversized retained member")
        data={name:z.read(name) for name in MEMBERS}
    require(digest(data["RESULT.json"])==PREVIOUS_RESULT_SHA,"different retained first RESULT")
    require(len(data["diagnostics.json"])==PREVIOUS_DIAGNOSTICS_BYTES and digest(data["diagnostics.json"])==PREVIOUS_DIAGNOSTICS_SHA,
            "different retained exact compiler diagnostics")
    prior=json.loads(data["RESULT.json"])
    require(prior.get("schema")=="rg-fresh-original-valuelog-summary-decoder-root-observation/v1" and
            prior.get("compiler_parent")==PREVIOUS_COMPILER_PARENT and prior.get("outcome")=="probe_integrity_or_operation_failure" and
            prior.get("first_reason")==PREVIOUS_FAILURE and prior.get("compiler_stage")=="source" and
            prior.get("diagnostics_bytes")==PREVIOUS_DIAGNOSTICS_BYTES and prior.get("diagnostics_sha256")==PREVIOUS_DIAGNOSTICS_SHA and
            prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False and
            "archive_admission" not in prior and "generated_original" not in prior,
            "different actual retained source-only first verifier stop")
    for label,key in PAIR_KEYS.items():
        rec=prior[key]
        require(rec["status"]==(2 if label=="translate" else 0),"different retained actual stage status")
        for stream in ("stdout","stderr"):
            body=data[f"{label}.{stream}"]
            require(len(body)==rec[f"{stream}_bytes"] and digest(body)==rec[f"{stream}_sha256"],"different exact retained stage transcript")
    original,selected,reject=prior["original"],prior["selection"],prior["first_reject"]
    require(original.get("commit")==legacy.PIN and original.get("tree")==legacy.TREE and original.get("go_blob")==legacy.ORIGINAL_BLOB and
            original.get("go_file")==legacy.ORIGINAL and original.get("go_start")==legacy.DECL_START and original.get("go_end")==legacy.DECL_END and
            original.get("declaration_sha256")==legacy.DECL_SHA and original.get("body_sha256")==legacy.BODY_SHA and
            original.get("physical_direct_cut_sources")==legacy.CUTS and prior.get("reachability_additions")=={path:digest(body) for path,body in legacy.ADDITIONS.items()},
            "different exact retained original source/call cut custody")
    require(selected["package_count"]==209 and selected["external_module_count"]==11 and selected["external_package_rows"]==48 and
            prior["selected_local_tree"]=={"roster_sha256":PREVIOUS_ROSTER_SHA,"selected_local_files":317,"tracked_files":315,"tracked_source_bytes":4334205} and
            prior.get("stock_source_pins")==PREVIOUS_STOCK,"different retained selected source/stock custody")
    listed=legacy.stream_json(data["go-list.stdout"])
    actual=[row.get("ImportPath") for row in listed]
    require(len(actual)==len(set(actual))==209 and legacy.OWNER in actual and
            "treedb.dev/cmd/rg-valuelog-summary-decode-root-cut-probe" in actual and
            sorted(actual)==sorted(row["import"] for row in selected["roster"]),"different retained selected package roster")
    require(reject.get("code")=="typed-ir-source" and digest(reject["detail"].encode())==PREVIOUS_REJECT_DETAIL_SHA and
            json.loads(data["translate.stderr"])==reject,"different retained ordinary non-emitting boundary")
    return prior,data["diagnostics.json"]

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("--artifact",required=True)
    parser.add_argument("--source",required=True)
    parser.add_argument("--out",required=True)
    args=parser.parse_args()
    archive=legacy.physical(Path(args.artifact))
    source=legacy.physical(Path(args.source),directory=True)
    out=Path(args.out)
    require(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_symlink() and
            not out.is_relative_to(source),"output must be fresh and physical")
    staged=Path(tempfile.mkdtemp(prefix=".summary-decoder-observation-stage-",dir=out.parent))
    report={"schema":"rg-retained-original-valuelog-summary-decoder-root-observation/v1",
            "prior_artifact":{"id":PREVIOUS_ARTIFACT_ID,"bytes":PREVIOUS_ARTIFACT_SIZE,"sha256":PREVIOUS_ARTIFACT_SHA},
            "prior_witness_head":PREVIOUS_WITNESS_HEAD,"prior_witness_tree":PREVIOUS_WITNESS_TREE,
            "prior_compiler_parent":PREVIOUS_COMPILER_PARENT,"prior_result_sha256":PREVIOUS_RESULT_SHA,
            "prior_failure":PREVIOUS_FAILURE,"source_compiler_reexecuted":False,"native_original_executed":False,
            "rust_application_built_or_executed":False,"ordinary_project_emitted":False,"cut_implementation_authority":False,
            "emission_authority":False,"startup_authority":False,"outcome":"incomplete"}
    try:
        prior,raw=read_prior(archive)
        receipt=legacy.original_receipt(source)
        require(receipt==prior["original"] and legacy.git(source,"status","--porcelain=v1","--untracked-files=all")==b"",
                "different fresh exact original source checkout")
        for path,body in legacy.ADDITIONS.items():
            target=source/path
            require(not target.exists() and not target.is_symlink(),"different fresh source selector path")
            target.parent.mkdir(parents=True,exist_ok=True)
            with target.open("xb") as handle:handle.write(body)
        legacy.full_custody(source,receipt)
        require(legacy.verify_selected_local_tree(source,prior["selection"]["local_source_pins"])==prior["selected_local_tree"],
                "different reauthenticated selected local Git source")
        report.update({key:prior[key] for key in ("original","selection","selected_local_tree","reachability_additions","first_reject","compiler_sha256","stock_source_pins")})
        diagnostics=staged/"diagnostics.json"
        with diagnostics.open("xb") as handle:handle.write(raw)
        checked=json.loads(raw)["archive_source_admission"]["diagnostic_checked_source"]
        focus=checked["focused_source_calls"]
        ir=focus["root_observation"]
        require(ir.get("status")=="local_ir_observed" and
                all(row["span"].get("known") is True and "go_start" in row["span"] and "go_end" in row["span"] and
                    "start" not in row["span"] and "end" not in row["span"] for row in ir["formal_rows"]),
                "different actual retained compiler span field tags")
        result=legacy.verified_compiler_refusal(diagnostics,prior["first_reject"],prior["selection"],receipt,report,source)
        require(result=="original_summary_decoder_private_ordinary_cfg_observed_no_emission","retained exact original private CFG not verified")
        wrong=copy.deepcopy(focus)
        span=wrong["root_observation"]["formal_rows"][0]["span"]
        span["start"]=span.pop("go_start");span["end"]=span.pop("go_end")
        try:legacy.checked_root_observation(checked,wrong,wrong["bodies"][0],source,prior["selection"]["local_source_pins"])
        except legacy.ProbeError as exc:require(str(exc)==PREVIOUS_FAILURE,"different wrong-key adverse boundary")
        else:raise RuntimeError("old incorrect span tags accepted")
        report["archive_admission"]["focused_source_calls"]["observation_controls"]["old_span_keys_refused"]=True
        report["actual_span_keys"]=["go_start","go_end"]
        legacy.full_custody(source,receipt)
        require(legacy.verify_selected_local_tree(source,prior["selection"]["local_source_pins"])==prior["selected_local_tree"],
                "different retained selected source after receipt verification")
        report["outcome"]="retained_original_summary_decoder_private_ordinary_cfg_verified_no_execution"
        with (staged/"RESULT.json").open("x") as handle:json.dump(report,handle,indent=2,sort_keys=True);handle.write("\n")
        result_sha=digest((staged/"RESULT.json").read_bytes())
        require({p.name for p in staged.iterdir()}=={"RESULT.json","diagnostics.json"} and not out.exists() and not out.is_symlink(),
                "different exact success-only output roster")
        staged.rename(out)
        focus_report=report["archive_admission"]["focused_source_calls"]
        print(json.dumps({"outcome":report["outcome"],"result_sha256":result_sha,"diagnostics_sha256":PREVIOUS_DIAGNOSTICS_SHA,
                          "actual_span_keys":report["actual_span_keys"],"prior_artifact":report["prior_artifact"],"root_observation":focus_report["root_observation"],
                          "receipt_controls":focus_report["receipt_controls"],"observation_controls":focus_report["observation_controls"],
                          "source_compiler_reexecuted":False,"native_original_executed":False,"rust_application_built_or_executed":False,
                          "ordinary_project_emitted":False,"emission_authority":False,"startup_authority":False},sort_keys=True))
    except Exception as exc:
        print(json.dumps({"outcome":"retained_verification_refused","prior_artifact":report["prior_artifact"],"prior_failure":PREVIOUS_FAILURE,
                          "first_reason":str(exc),"source_compiler_reexecuted":False,"native_original_executed":False,"rust_application_built_or_executed":False},sort_keys=True))
        raise
    finally:
        if staged.exists():shutil.rmtree(staged)

if __name__=="__main__":
    main()
