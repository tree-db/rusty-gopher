#!/usr/bin/env python3
"""Artifact-only continuation of exact prior original summary AAD checked-source trace.
Reconstruct missing selected local file sizes from pinned physical Git sources.
No Go list, source compiler, native/Rust executable or application replay.
"""
import argparse
import copy
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import runpy
import stat
import sys
import types
import zipfile

ARTIFACT_ID=17990401284
RUN_ID=52145404931
ARTIFACT_BYTES=1433040
ARTIFACT_SHA="6699f5920cd936889d163a8ccbe49386bad0c1f8d24437ae4b6e8837b0ac04a8"
PRIOR_HEAD="b1c4592ceeb8effdc19fac95343cafcbf91f6730"
PRIOR_COMPILER="790be4dc75a3b52ad32e8bae6af44820101b920c"
PRIOR_SCRIPT="59d50efbfc370411245425f0eb2b587c7482897c"
RESULT_SHA="d70d0036d65e636fc24b3f0d87252b88aa3b72a9e623505b2bc23f1247f507fc"
DIAGNOSTICS_SHA="ffb2bfb0e253ed83c498eed197945add309d5b3671f1132092e56de2d3aba9c5"
DIAGNOSTICS_BYTES=9894398
TREE_RECEIPT={"roster_sha256":"55c5fb1b050f40536d66cc6a06e495a462001e967bdff9b189c45bc169df8875",
              "selected_local_files":317,"tracked_files":315,"tracked_source_bytes":4334205}
STREAMS={"profile":"profile_command","cache":"cache_setup","go-list":"go_list","translate":"compiler"}

class ProofError(RuntimeError):
    pass

def need(ok,reason):
    if not ok:raise ProofError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def git_blob(raw):
    return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()

def physical(path,directory=False):
    path=Path(path)
    need(path.is_absolute() and path.resolve(strict=True)==path and
         (path.is_dir() if directory else path.is_file() and stat.S_ISREG(path.lstat().st_mode)),
         "different exact physical retained proof input")
    return path

def bounded(path,limit):
    path=physical(path)
    with path.open("rb") as handle:
        before=os.fstat(handle.fileno())
        need(stat.S_ISREG(before.st_mode) and 0<=before.st_size<=limit,"different bounded proof file extent")
        raw=handle.read(limit+1)
        after=os.fstat(handle.fileno())
    current=path.lstat()
    def identity(q):return (q.st_dev,q.st_ino,q.st_mode,q.st_size,q.st_mtime_ns,q.st_ctime_ns)
    need(identity(before)==identity(after)==identity(current) and len(raw)==before.st_size,
         "different exact physical proof file custody")
    return raw

def read_artifact(path):
    raw=bounded(path,2<<20)
    need(len(raw)==ARTIFACT_BYTES and sha(raw)==ARTIFACT_SHA,"different exact finalized source artifact")
    wanted={"RESULT.json":8<<20,"diagnostics.json":16<<20}
    wanted.update({name+"."+ext:32<<20 for name in STREAMS for ext in ("stdout","stderr")})
    with zipfile.ZipFile(io.BytesIO(raw),"r") as archive:
        found={};total=0
        for item in archive.infolist():
            name=item.filename;p=PurePosixPath(name)
            mode=item.external_attr>>16
            need(name and name in wanted and name not in found and not p.is_absolute() and ".." not in p.parts and
                 "\\" not in name and not item.flag_bits&1 and not item.is_dir() and stat.S_IFMT(mode) in (0,stat.S_IFREG) and
                 0<=item.file_size<=wanted[name],"unexpected or nonregular exact retained source-proof member")
            total+=item.file_size
            need(total<=128<<20,"different bounded retained source archive")
            with archive.open(item) as handle:data=handle.read(wanted[name]+1)
            need(len(data)==item.file_size,"different exact retained source member extent")
            found[name]=data
    need(set(found)==set(wanted),"incomplete exact retained source-proof archive")
    need(sha(found["RESULT.json"])==RESULT_SHA and len(found["diagnostics.json"])==DIAGNOSTICS_BYTES and
         sha(found["diagnostics.json"])==DIAGNOSTICS_SHA,"different exact retained RESULT/diagnostic source evidence")
    return found

def load_verifier():
    path=Path(__file__).resolve(strict=True).with_name("qualify-treedb-valuelog-summary-aad-source.py")
    raw=bounded(path,128<<10)
    need(git_blob(raw)==PRIOR_SCRIPT,"different exact prior checked source verifier script")
    # Import exact reviewed functions only: the historical main is never run.
    return runpy.run_path(str(path),run_name="retained_aad_source_verifier")

def verify_streams(rows,prior,oracle):
    for name,key in STREAMS.items():
        receipt=prior.get(key);stdout,stderr=rows[name+".stdout"],rows[name+".stderr"]
        need(isinstance(receipt,dict) and receipt.get("status")== (2 if name=="translate" else 0) and
             receipt.get("stdout_bytes")==len(stdout) and receipt.get("stderr_bytes")==len(stderr) and
             receipt.get("stdout_sha256")==sha(stdout) and receipt.get("stderr_sha256")==sha(stderr),
             "different exact retained source command receipt "+name)
    reject=oracle["first_reject"](types.SimpleNamespace(stderr=rows["translate.stderr"]))
    need(reject is not None and reject==prior.get("first_reject") and reject.get("code")=="typed-ir-source",
         "different exact retained compiler source refusal")
    return reject

def recreate_selected_paths(source,oracle,prior):
    receipt=oracle["original_receipt"](source)
    need(receipt==prior["original"] and oracle["git"](source,"status","--porcelain=v1","--untracked-files=all")==b"",
         "different fresh pinned original physical sources")
    additions=oracle["ADDITIONS"]
    need(prior.get("reachability_additions")=={path:sha(raw) for path,raw in additions.items()},
         "different exact retained source-only wrapper receipt")
    for name,raw in additions.items():
        path=source/name
        need(not path.exists() and not path.is_symlink(),"different fresh exact source-only wrapper path")
        path.parent.mkdir(parents=True,exist_ok=True)
        with path.open("xb") as handle:handle.write(raw)
    oracle["full_custody"](source,receipt)
    return receipt

def replay_selection_receipt(source,raw,prior,oracle):
    # Revalidate the actual recorded go-list rows, not a new go-list
    # invocation. Only relocate their one previously recorded local
    # checkout root after proving each import-relative path.
    rows=oracle["stream_json"](raw)
    need(isinstance(rows,list) and 0<len(rows)<=512,"different bounded retained go-list roster")
    roots={row["Module"]["Dir"] for row in rows if (row.get("Module") or {}).get("Main") is True}
    need(len(roots)==1,"different exact retained local module root")
    old=PurePosixPath(next(iter(roots)))
    need(old.is_absolute() and old.name=="original-valuelog-summary-aad-source" and ".." not in old.parts,
         "different original retained checkout identity")
    adjusted=[]
    for row in rows:
        local=(row.get("Module") or {}).get("Main") is True
        if local:
            name=row.get("ImportPath")
            need(isinstance(name,str) and (name=="treedb.dev" or name.startswith("treedb.dev/")),
                 "different retained local import path")
            rel=PurePosixPath(name.removeprefix("treedb.dev").lstrip("/"))
            need(not rel.is_absolute() and ".." not in rel.parts and PurePosixPath(row["Dir"])==old/rel and
                 PurePosixPath(row["Module"]["Dir"])==old,"different retained local package physical relative path")
            row=copy.deepcopy(row);row["Dir"]=str(source/rel);row["Module"]["Dir"]=str(source)
        adjusted.append(row)
    result=oracle["selected_package"](adjusted,source)
    need(result==prior["selection"] and result.get("package_count")==209 and result.get("external_module_count")==11 and
         result.get("external_package_rows")==48 and result.get("max_external_owner_package_rows")==12,
         "different exact independently rejoined selected source receipt")
    return result

def complete_selected_sizes(source,selection,oracle):
    pins=selection["local_source_pins"]
    tree=oracle["verify_selected_local_tree"](source,pins)
    need(tree==TREE_RECEIPT,"different exact independently authenticated selected Git tree receipt")
    sizes={}
    need(0<len(pins)<=4096,"different bounded selected source pin roster")
    for name,digest in pins.items():
        path=PurePosixPath(name)
        need(not path.is_absolute() and ".." not in path.parts and "\\" not in name and isinstance(digest,str) and
             re.fullmatch(r"[0-9a-f]{64}",digest),"different exact selected local source pin")
        raw=bounded(source/path,8<<20)
        need(sha(raw)==digest,"different independently physical selected local source hash")
        sizes[name]=len(raw)
    need(set(sizes)==set(pins) and len(sizes)==317,"different exact reconstructed local file sizes")
    return dict(selection,local_source_sizes=sizes)

def precision_controls(source,selection,diagnostic,oracle):
    checked=diagnostic["archive_source_admission"]["diagnostic_checked_source"]
    rows=checked["packages"]
    local={row["import"] for row in selection["roster"] if row["main_module"]}
    sample=next((row for row in rows if row.get("package") in local and row.get("status")=="source_typechecked" and row.get("sources")),None)
    need(sample is not None,"missing actual checked local parser control row")
    verify=oracle["verify_prepared_local_parser_inventory"]
    need(verify(rows,selection) is True and verify([sample],selection) is True,
         "actual selected-package receipt with independent sizes did not pass parser inventory")
    def refused(operation):
        try:operation()
        except (ProofError,oracle["ProbeError"]):return True
        raise ProofError("false prepared or selected source accepted")
    wrong=copy.deepcopy(sample);wrong["sources"][0]["bytes"]+=1
    sizes=refused(lambda:verify([wrong],selection))
    wrong=copy.deepcopy(sample);wrong["sources"][0]["sha256"]="0"*64
    digest=refused(lambda:verify([wrong],selection))
    wrong=copy.deepcopy(sample);wrong["sources"].pop()
    missing=refused(lambda:verify([wrong],selection))
    wrong=copy.deepcopy(selection);wrong["local_source_pins"][oracle["CHILD"]]="0"*64
    false_source=refused(lambda:complete_selected_sizes(source,wrong,oracle))
    return {"actual_selected_sizes_positive":True,"wrong_parser_size":sizes,"wrong_parser_digest":digest,
            "missing_parser_file":missing,"false_pinned_child_source":false_source}

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("--artifact",required=True)
    parser.add_argument("--source",required=True)
    parser.add_argument("--out",required=True)
    args=parser.parse_args()
    artifact=physical(args.artifact);source=physical(args.source,directory=True)
    out=Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and
         not out.is_relative_to(source),"new retained evidence output not fresh and outside original source")
    out.mkdir(mode=0o700)
    report={"schema":"rg-retained-original-summary-aad-source-census-verification/v1","outcome":"incomplete",
            "artifact_id":ARTIFACT_ID,"artifact_run":RUN_ID,"artifact_sha256":ARTIFACT_SHA,
            "prior_head":PRIOR_HEAD,"prior_result_sha256":RESULT_SHA,
            "source_compiler_invoked":False,"go_list_invoked":False,"native_or_rust_executed":False,
            "original_package_startup_executed":False,"original_application_executed":False}
    try:
        oracle=load_verifier()
        rows=read_artifact(artifact)
        prior=json.loads(rows["RESULT.json"]);diagnostic=json.loads(rows["diagnostics.json"])
        need(prior.get("schema")=="rg-fresh-original-valuelog-summary-aad-focus/v1" and
             prior.get("compiler_parent")==PRIOR_COMPILER and prior.get("outcome")=="probe_integrity_or_operation_failure" and
             prior.get("first_reason")=="'local_source_sizes'" and prior.get("archive_admission") is None and
             prior.get("compiler_stage")=="source" and prior.get("diagnostics_sha256")==DIAGNOSTICS_SHA and
             prior.get("diagnostics_bytes")==DIAGNOSTICS_BYTES and prior.get("native_original_executed") is False and
             prior.get("rust_application_built_or_executed") is False and prior.get("selected_local_tree")==TREE_RECEIPT and
             isinstance(prior.get("receipt_controls"),dict) and len(prior["receipt_controls"])==7 and
             all(v is True for v in prior["receipt_controls"].values()),
             "different exact prior source-only measured verifier limitation")
        reject=verify_streams(rows,prior,oracle)
        receipt=recreate_selected_paths(source,oracle,prior)
        selection=replay_selection_receipt(source,rows["go-list.stdout"],prior,oracle)
        selection=complete_selected_sizes(source,selection,oracle)
        report["selection"]={"package_count":selection["package_count"],"external_module_count":selection["external_module_count"],
            "external_package_rows":selection["external_package_rows"],"local_source_sizes":len(selection["local_source_sizes"]),
            "local_source_sizes_sha256":sha(json.dumps(selection["local_source_sizes"],sort_keys=True,separators=(",",":")).encode())}
        report["selected_local_tree"]=TREE_RECEIPT
        report["original"]=receipt
        report["receipt_controls"]=precision_controls(source,selection,diagnostic,oracle)
        diag=out/"retained-diagnostics.json"
        with diag.open("xb") as handle:handle.write(rows["diagnostics.json"])
        outcome=oracle["verified_compiler_refusal"](diag,reject,selection,receipt,report)
        need(outcome=="original_summary_aad_two_function_source_census_only",
             "different actual retained complete source-only AAD focus")
        oracle["full_custody"](source,receipt)
        need(oracle["verify_selected_local_tree"](source,selection["local_source_pins"])==TREE_RECEIPT and
             complete_selected_sizes(source,{k:v for k,v in selection.items() if k!="local_source_sizes"},oracle)==selection,
             "different final exact selected source pin/size custody")
        need(bounded(diag,16<<20)==rows["diagnostics.json"] and sha(bounded(artifact,2<<20))==ARTIFACT_SHA,
             "different retained proof asset custody")
        report["outcome"]="retained_original_summary_aad_two_function_source_census_only"
        return 0
    except (ProofError, OSError, ValueError, KeyError, TypeError, RuntimeError, zipfile.BadZipFile) as error:
        report["outcome"]="retained_source_verification_failure"
        report["reason"]=str(error)
        return 1
    finally:
        (out/"RESULT.json").write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        admission=report.get("archive_admission") or {}
        print(json.dumps({"outcome":report["outcome"],"reason":report.get("reason"),"result_sha256":sha((out/"RESULT.json").read_bytes()),
             "selection":report.get("selection"),"selected_local_tree":report.get("selected_local_tree"),
             "receipt_controls":report.get("receipt_controls"),"diagnostics_sha256":report.get("diagnostics_sha256"),
             "compiler_stage":report.get("compiler_stage"),"focus":admission.get("focused_source_calls"),
             "checked_packages":admission.get("diagnostic_typechecked_packages"),"checked_declarations":admission.get("diagnostic_checked_declarations"),
             "typecheck_started":admission.get("typecheck_started"),"preflight_refused":admission.get("preflight_refused"),
             "source_compiler_invoked":False,"go_list_invoked":False,"native_or_rust_executed":False,
             "original_application_executed":False},sort_keys=True))

if __name__=="__main__":
    sys.exit(main())
