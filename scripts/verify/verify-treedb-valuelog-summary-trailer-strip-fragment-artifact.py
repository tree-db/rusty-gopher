#!/usr/bin/env python3
"""Retained actual original trailer-strip diagnostic verification, no compiler/app replay."""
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

ARTIFACT_ID=17988864814
ARTIFACT_SIZE=1495447
ARTIFACT_SHA="8b4183087e372b6720774dff994760cfb731239379343e3e28d9b8a04c988305"
RESULT_SHA="36f58d27b3b0fd68d8f45fa99e752b853804b4d727baac73eee4fe2704230820"
DIAGNOSTICS_BYTES=10175087
DIAGNOSTICS_SHA="e79924a94ed6da3931ad38728e95fe4a407884658ebbce8d322ef0dbe3c41ef5"
WITNESS_HEAD="1af27b2c68678ff18c79113fa772d33de1284e19"
WITNESS_TREE="8b1b108503a2e17ef67ca9b340054a5152e876c3"
SCRIPT_BLOB="d7a3f5909598cc0d6eed9933b41c688bcefbe22f"
FAILURE="different actual archive admission stage or profile counts"
ROSTER_SHA="442c56ade947ec5ae49790a6359dbeff7b06de6aafd9e6632eac684795272155"
REJECT_SHA="c4ebf4c35f3b475054397e3fb76f798ccb54be0f4c83c6e46c5daa93993f62d6"
def sha(data):return hashlib.sha256(data).hexdigest()
def require(ok,why):
    if not ok:raise RuntimeError(why)

# The exact prior authenticated source verifier, not artifact content, is
# executable Python. Only the single inherited predicate is corrected.
legacy_path=Path(__file__).resolve(strict=True).with_name("qualify-treedb-valuelog-summary-trailer-strip-fragment-source.py")
require(legacy_path.is_file() and not legacy_path.is_symlink(),"missing physical prior verifier")
raw=legacy_path.read_bytes()
require(hashlib.sha1(b"blob "+str(len(raw)).encode("ascii")+b"\0"+raw).hexdigest()==SCRIPT_BLOB,"different exact prior verifier")
fixed=raw.decode("ascii")
before='not admission.get("diagnostic_local_fragment") and not admission.get("diagnostic_fragment_only_stop")'
after='admission.get("diagnostic_local_fragment") is True and not admission.get("diagnostic_fragment_only_stop")'
require(fixed.count(before)==1 and after not in fixed,"different exact inherited predicate")
legacy=types.ModuleType("prior_strip_source_verifier")
legacy.__file__=str(legacy_path)
exec(compile(fixed.replace(before,after),str(legacy_path),"exec"),legacy.__dict__)

PAIRS={"profile":"profile_command","cache":"cache_setup","go-list":"go_list","translate":"compiler"}
MEMBERS={"RESULT.json","diagnostics.json"}|{f"{label}.{stream}" for label in PAIRS for stream in ("stdout","stderr")}
def read_prior(archive):
    require(archive.stat().st_size==ARTIFACT_SIZE,"different retained artifact size")
    raw=archive.read_bytes()
    require(sha(raw)==ARTIFACT_SHA,"different retained artifact digest")
    with zipfile.ZipFile(archive) as z:
        rows=z.infolist()
        require(len(rows)==len(MEMBERS) and {r.filename for r in rows}==MEMBERS and
                sum(r.file_size for r in rows)<=96<<20,"different bounded retained artifact inventory")
        for row in rows:
            require(not row.is_dir() and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
                    and 0<=row.file_size<=64<<20 and not row.flag_bits&1,"unsafe retained member")
        data={name:z.read(name) for name in MEMBERS}
    require(sha(data["RESULT.json"])==RESULT_SHA and len(data["diagnostics.json"])==DIAGNOSTICS_BYTES and
            sha(data["diagnostics.json"])==DIAGNOSTICS_SHA,"different retained exact result/diagnostics")
    prior=json.loads(data["RESULT.json"])
    require(prior.get("schema")=="rg-fresh-original-valuelog-summary-trailer-strip-focus/v1" and
            prior.get("compiler_parent")==legacy.COMPILER_PARENT and
            prior.get("qualified_local_source_parent")==legacy.QUALIFIED_LOCAL_SOURCE_PARENT and
            prior.get("outcome")=="probe_integrity_or_operation_failure" and prior.get("first_reason")==FAILURE and
            prior.get("compiler_stage")=="source" and prior.get("diagnostics_bytes")==DIAGNOSTICS_BYTES and
            prior.get("diagnostics_sha256")==DIAGNOSTICS_SHA and prior.get("native_original_executed") is False and
            prior.get("rust_application_built_or_executed") is False and prior.get("receipt_controls")==legacy.verify_receipt_controls(),
            "different retained actual first measurement")
    for label,key in PAIRS.items():
        rec=prior[key]
        require(rec["status"]==(2 if label=="translate" else 0),"different retained stage status")
        for stream in ("stdout","stderr"):
            got=data[f"{label}.{stream}"]
            require(len(got)==rec[f"{stream}_bytes"] and sha(got)==rec[f"{stream}_sha256"],"different retained exact stage stream")
    original,selected,reject=prior["original"],prior["selection"],prior["first_reject"]
    globals_rec=original["physical_cross_file_globals"]
    const_rec=original["physical_package_const_source"]
    require(original["commit"]==legacy.PIN and original["tree"]==legacy.TREE and original["go_file"]==legacy.ORIGINAL and
            original["go_blob"]==legacy.ORIGINAL_BLOB and original["go_start"]==legacy.DECL_START and original["go_end"]==legacy.DECL_END and
            globals_rec["go_file"]==legacy.GLOBAL_FILE and globals_rec["go_blob"]==legacy.GLOBAL_FILE_BLOB and
            globals_rec["flag"]["git_blob"]==legacy.FLAG_BLOB and globals_rec["flag"]["sha256"]==sha(legacy.FLAG_BYTES) and
            globals_rec["error"]["git_blob"]==legacy.ERROR_BLOB and globals_rec["error"]["sha256"]==sha(legacy.ERROR_BYTES) and
            const_rec["git_blob"]==legacy.CONST_BLOB and const_rec["sha256"]==sha(legacy.CONST_BYTES) and
            prior["reachability_additions"]=={name:sha(body) for name,body in legacy.ADDITIONS.items()},"different retained original immutable declaration custody")
    require(selected["package_count"]==209 and selected["external_module_count"]==11 and selected["external_package_rows"]==48 and
            selected["max_external_owner_package_rows"]==12 and prior["selected_local_tree"]==
            {"roster_sha256":ROSTER_SHA,"selected_local_files":317,"tracked_files":315,"tracked_source_bytes":4334205},
            "different retained selected profile")
    listed=legacy.stream_json(data["go-list.stdout"])
    paths=[r["ImportPath"] for r in listed]
    roster=[{"import":r["ImportPath"],"standard":bool(r.get("Standard")),"module":(r.get("Module") or {}).get("Path",""),
             "version":(r.get("Module") or {}).get("Version",""),"main_module":bool((r.get("Module") or {}).get("Main")),
             "go_files":r.get("GoFiles") or []} for r in sorted(listed,key=lambda r:r["ImportPath"])]
    require(len(paths)==len(set(paths))==209 and legacy.OWNER in paths and
            "treedb.dev/cmd/rg-valuelog-summary-trailer-strip-fragment-source-probe" in paths and roster==selected["roster"],
            "different retained raw selected package roster")
    require(reject["code"]=="typed-ir-source" and sha(reject["detail"].encode())==REJECT_SHA,"different retained ordinary preflight boundary")
    return prior,data

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("--artifact",required=True)
    parser.add_argument("--go-root",required=True)
    parser.add_argument("--out",required=True)
    args=parser.parse_args()
    archive=legacy.physical(Path(args.artifact))
    go_root=legacy.physical(Path(args.go_root),directory=True)
    out=Path(args.out)
    require(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_symlink(),"different fresh output")
    staged=Path(tempfile.mkdtemp(prefix=".strip-retained-stage-",dir=out.parent))
    report={"schema":"rg-retained-original-valuelog-strip-fragment-verification/v1",
            "prior_artifact":{"id":ARTIFACT_ID,"bytes":ARTIFACT_SIZE,"sha256":ARTIFACT_SHA},
            "prior_witness_head":WITNESS_HEAD,"prior_witness_tree":WITNESS_TREE,"prior_result_sha256":RESULT_SHA,
            "prior_failure":FAILURE,"source_compiler_reexecuted":False,"native_original_executed":False,
            "rust_application_built_or_executed":False,"ordinary_project_emitted":False,"outcome":"incomplete"}
    actual_status={}
    try:
        prior,data=read_prior(archive)
        report.update({key:prior[key] for key in ("original","selection","selected_local_tree","reachability_additions","first_reject","compiler_sha256")})
        diagnostics=staged/"diagnostics.json"
        with diagnostics.open("xb") as f:f.write(data["diagnostics.json"])
        typed=json.loads(data["diagnostics.json"])
        admission=typed["archive_source_admission"]
        focus=admission.get("diagnostic_checked_source",{}).get("focused_source_calls",{})
        local=focus.get("local_body") or {}
        fragment=local.get("fragment") or {}
        actual_status={"diagnostic_local_fragment":admission.get("diagnostic_local_fragment"),
                       "diagnostic_fragment_only_stop":admission.get("diagnostic_fragment_only_stop"),
                       "local_status":local.get("status"),"local_failure":legacy.bounded_summary_text(local.get("failure")),
                       "fragment_status":fragment.get("status"),"fragment_failure":legacy.bounded_summary_text(fragment.get("failure"))}
        require(actual_status["diagnostic_local_fragment"] is True and not actual_status["diagnostic_fragment_only_stop"],"different actual explicit focused fragment admission flags")
        report["receipt_controls"]=legacy.verify_receipt_controls()
        # Run the actual admission receipt with the adverse bit only changed;
        # it must fail the exact initial source gate, not any later checker.
        adverse=dict(admission,diagnostic_local_fragment=False)
        try:
            legacy.verified_admission_counts(adverse,prior["selection"],prior["original"],prior["first_reject"])
            raise RuntimeError("false focused fragment admission accepted")
        except legacy.ProbeError as exc:
            require(str(exc)==FAILURE,"false admission refused at different gate")
        report["receipt_controls"]["explicit_fragment_flag_false"]=True
        result=legacy.verified_compiler_refusal(diagnostics,prior["first_reject"],prior["selection"],prior["original"],report,go_root)
        require(result=="original_summary_trailer_strip_fragment_rendered_no_execution","retained actual emitted fragment not verified")
        report["outcome"]=result
        with (staged/"RESULT.json").open("x") as f:
            json.dump(report,f,sort_keys=True,indent=2);f.write("\n")
        fragment_summary=report["archive_admission"]["focused_endian_read_fragment"]
        proof=staged/"fragment-proof"
        require({p.name for p in staged.iterdir()}=={"RESULT.json","diagnostics.json","fragment-proof"} and
                {p.name for p in proof.iterdir()}==set(fragment_summary["file_hashes"]) and
                all(sha((proof/n).read_bytes())==h for n,h in fragment_summary["file_hashes"].items()),"different complete staged positive receipt assets")
        result_sha=sha((staged/"RESULT.json").read_bytes())
        require(not out.exists() and not out.is_symlink(),"output acquired another owner")
        staged.rename(out)
        print(json.dumps({"outcome":result,"result_sha256":result_sha,"prior_artifact":report["prior_artifact"],
                          "actual_status":actual_status,"receipt_controls":report["receipt_controls"],
                          "actual_receipt_controls":report["archive_admission"]["actual_receipt_controls"],
                          "focused_local_ir":report["archive_admission"]["focused_local_ir"],
                          "focused_endian_read_fragment":fragment_summary,
                          "source_compiler_reexecuted":False,"native_original_executed":False,
                          "rust_application_built_or_executed":False,"ordinary_project_emitted":False},sort_keys=True))
        return 0
    except (RuntimeError,OSError,ValueError,KeyError,TypeError,IndexError,zipfile.BadZipFile) as exc:
        print(json.dumps({"outcome":"artifact_verification_failure","first_reason":str(exc),"actual_status":actual_status,
                          "prior_artifact":report["prior_artifact"],"source_compiler_reexecuted":False,
                          "native_original_executed":False,"rust_application_built_or_executed":False},sort_keys=True))
        return 1
    finally:
        if staged.exists():shutil.rmtree(staged)

if __name__=="__main__":
    sys.exit(main())
