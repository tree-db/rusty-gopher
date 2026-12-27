#!/usr/bin/env python3
"""Rejoin retained File root-cut diagnostics without compiler/source execution.

The historical failure remains immutable. Correct only the independently
authenticated checked nominal method ordinal bound, if the actual retained
rows prove that is the precise old witness mismatch.
"""
import argparse
import copy
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import tempfile
import zipfile

PRIOR_HEAD="338abbd96a85eb41c42af9efca3a3260fa769920"
PRIOR_TREE="133e7b5d98a4897d2bd7ec6e37316f0a49aa2f62"
ARTIFACT=(18000486160,1442137,"e24e05439ca7fd263f4ed2ba690ed7c7c51e76c76f8bdc9a14c724bfa518e197")
RESULT_SHA="52fbd46da71b2b354b0269de3d6f6ba04b0708b855d5fe86053d054aeb17419b"
DIAG_PIN={"bytes":9934636,"sha256":"cc5f933334494c10a82ba1abf29c5b896333caf9934c46ded2ddcad8a77ba740"}
WITNESS="scripts/verify/qualify-treedb-valuelog-file-summary-read-root-cut-source.py"
WITNESS_BLOB="8fafa9b11653f9327c96be1efccca6ec2706812a"
SUPPORT="scripts/verify/retained-root-cut-source-census-support.py"
SUPPORT_BLOB="544b7954a31bb38f027b6ed8c311f12a53eea46d"
BASE_SUPPORT="scripts/verify/qualify-treedb-valuelog-summary-decoder-root-cut-source.py"
BASE_SUPPORT_BLOB="dcffcdf72ff1ffd09c18cbfa6bb14ff7d26cba01"

def need(ok,why):
    if not ok:raise ValueError(why)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def git_blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(path):
    p=Path(path);need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact physical retained input")
    return p
def read_retained(path):
    p=physical(path);need(p.stat().st_size==ARTIFACT[1],"different exact failed File diagnostic ZIP extent")
    raw=p.read_bytes();need(sha(raw)==ARTIFACT[2],"different exact retained failed File diagnostic ZIP bytes")
    expected={"RESULT.json","diagnostics.json",*{tag+"."+ext for tag in ("profile","cache","go-list","translate") for ext in ("stdout","stderr")}}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        infos=z.infolist();need(len(infos)==len(expected) and {x.filename for x in infos}==expected,"different exact retained File diagnostic ZIP member roster")
        total=0;out={}
        for x in infos:
            n=x.filename;q=PurePosixPath(n);mode=x.external_attr>>16
            need(not q.is_absolute() and ".." not in q.parts and "\\" not in n and not x.flag_bits&1 and not x.is_dir() and
                 stat.S_IFMT(mode) in (0,stat.S_IFREG) and 0<=x.file_size<=32<<20,"different regular bounded retained File ZIP member")
            total+=x.file_size;need(total<=128<<20,"different bounded retained diagnostic archive extent")
            if n in {"RESULT.json","diagnostics.json"}:
                out[n]=z.read(x);need(len(out[n])==x.file_size,"different actual retained diagnostic member bytes")
    need(sha(out["RESULT.json"])==RESULT_SHA and pin(out["diagnostics.json"])==DIAG_PIN,"different exact prior failed File result/diagnostics")
    return json.loads(out["RESULT.json"]),json.loads(out["diagnostics.json"])

def module(path,expected,replace=None):
    p=physical(path);raw=p.read_bytes();need(git_blob(raw)==expected,"different exact prior frozen source verifier")
    text=raw.decode()
    if replace:text=replace(text)
    ns={"__name__":"retained_file_source_census_definitions","__file__":str(p)}
    exec(compile(text,str(p),"exec"),ns,ns)
    return ns

def exact_replace(text,old,new):
    need(text.count(old)==1,"different exact retained verifier specialization seam")
    return text.replace(old,new)

def corrected_witness(text):
    old="""                selection=site.get("selection");indirect=site.get("selection_indirect",False)
                need(site.get("receiver")==recv and isinstance(selection,list) and len(selection)==1 and type(selection[0]) is int and 0<=selection[0]<=128 and indirect is True,"""
    new="""                selection=site.get("selection");indirect=site.get("selection_indirect",False)
                ordinal_bound=129 # unchanged nonqualifying unavailable-owner boundary
                if target:
                    owner=owner_rows[row["package"]];method_prefix=expected_target.rsplit(".",1)[0]+"."
                    methods=[d["id"] for d in owner["declarations"] if d["id"].startswith(method_prefix)]
                    need(owner["status"]=="source_typechecked" and len(methods)==len(set(methods)) and 0<len(methods)<=4096 and expected_target in methods,
                         "different exact complete checked nominal method roster")
                    ordinal_bound=len(methods)
                need(site.get("receiver")==recv and isinstance(selection,list) and len(selection)==1 and type(selection[0]) is int and 0<=selection[0]<ordinal_bound and indirect is True,"""
    return exact_replace(text,old,new)

def definitions(repo):
    # These substitutions do not run the frozen verifier main or compiler.
    # Only the caller-specific ordinal condition changes.
    w=module(repo/WITNESS,WITNESS_BLOB,corrected_witness)
    support=module(repo/SUPPORT,SUPPORT_BLOB,lambda text:exact_replace(text,'    return namespace["main"]()','    return namespace'))
    config={"root_id":w["ROOT"],"root_role":"method","root_signature":w["ROOT_SIGNATURE"],
            "decl_start":w["DECL_START"],"decl_end":w["DECL_END"],"decl_sha256":w["DECL_SHA"],"body_sha256":w["BODY_SHA"],"decl_blob":w["DECL_BLOB"],
            "command":w["COMMAND"],"command_bytes":w["COMMAND_BYTES"],"wrapper":None,"wrapper_bytes":None,
            "sites":[row[:3] for row in w["EXPECTED"]],"cuts":w["CUTS"],"stock_source_pins":w["STOCK_SOURCE_PINS"],
            "outcome_prefix":"original_file_summary_read","compiler_parent":"9cca7e2ed1d54b735a1263b77f2d6e4a07e38326"}
    ns=support["run_source_census"](config,w["verified_focus"])
    # Preserve the exact tracked-file custody logic, but verify the one
    # previous reachability-only addition from authenticated static bytes
    # without recreating the old command or any file in the clean tree.
    base=physical(repo/BASE_SUPPORT).read_bytes()
    need(git_blob(base)==BASE_SUPPORT_BLOB,"different exact frozen selected-local-tree support")
    text=base.decode();a=text.index("def verify_selected_local_tree(");b=text.index("\ndef first_reject(",a);text=text[a:b]
    old="""        file = under(source, name)
        if name in additions:
            raw = additions[name]
            need(file.stat().st_size == len(raw) and file.read_bytes() == raw and pins[name] == sha(raw),
                 "different exact selected reachability addition")
            records.append({"path": name, "addition": True, "sha256": pins[name]})
            continue
        blob, size = found[name]"""
    new="""        if name in additions:
            raw = additions[name]
            need(not (source/name).exists() and not (source/name).is_symlink() and pins[name] == sha(raw),
                 "different exact retained reachability addition bytes in clean original tree")
            records.append({"path": name, "addition": True, "sha256": pins[name]})
            continue
        file = under(source, name)
        blob, size = found[name]"""
    text=exact_replace(text,old,new)
    exec(compile(text,"retained-selected-local-tree-custody","exec"),ns,ns)
    return w,ns,config

def inspect_actual_ordinals(w,checked):
    focus=checked["focused_source_calls"];owners={r["package"]:r for r in checked["packages"]}
    expected={a:(callee,raw) for a,_,raw,callee in w["EXPECTED"]}
    rows=[];out_of_legacy=[]
    for item in focus["sites"]:
        site=item["site"];callee,raw=expected[site["go_start"]]
        cut=w["DIRECT"].get(callee)
        if cut is None or not cut["receiver"]:continue
        target=cut["target"];owner=owners[cut["package"]];prefix=target.rsplit(".",1)[0]+"."
        methods=sorted(d["id"] for d in owner["declarations"] if d["id"].startswith(prefix))
        selection=site.get("selection");indirect=site.get("selection_indirect",False)
        detail={"source_start":site["go_start"],"source_name":callee,"target":site.get("target"),"receiver":site.get("receiver"),
                "selection":selection,"selection_indirect":indirect,"checked_nominal_method_count":len(methods),
                "checked_method_ids_sha256":sha(json.dumps(methods,separators=(",",":")).encode())}
        rows.append(detail)
        geometry=(owner["status"]=="source_typechecked" and len(methods)==len(set(methods)) and 0<len(methods)<=4096 and target in methods and
                  site.get("target")==target and site.get("receiver")==cut["receiver"] and indirect is True and
                  isinstance(selection,list) and len(selection)==1 and type(selection[0]) is int and 0<=selection[0]<len(methods))
        # Report actual bounded row before any different mismatch refusal.
        need(geometry,"different actual retained File/FrameCipher method identity/selection, not merely old cap: "+json.dumps(detail,sort_keys=True))
        if selection[0]>128:out_of_legacy.append(detail)
    need(rows and out_of_legacy,"actual retained selection mismatch not proven to be old arbitrary ordinal cap")
    return rows,out_of_legacy

def main():
    p=argparse.ArgumentParser();p.add_argument("--artifact",required=True);p.add_argument("--source",required=True);p.add_argument("--out",required=True);a=p.parse_args()
    repo=Path(__file__).resolve(strict=True).parents[2];source=Path(a.source);out=Path(a.out)
    need(source.is_absolute() and source.resolve(strict=True)==source and source.is_dir() and out.is_absolute() and
         out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_symlink(),"different clean pinned source or fresh proof output")
    stage=Path(tempfile.mkdtemp(prefix=".file-root-cut-retained-",dir=out.parent))
    scope={"source_compiler_reexecuted":False,"native_reexecution":False,"rust_build_or_execution_replayed":False,"original_application_executed":False}
    try:
        prior,typed=read_retained(a.artifact);w,ns,config=definitions(repo)
        need(prior.get("outcome")=="probe_integrity_or_operation_failure" and prior.get("first_reason")=="different actual checked File/FrameCipher method selection" and
             prior.get("compiler_stage")=="source" and prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False and
             typed.get("schema")=="go2rust-typed-ir-diagnostics/v1" and typed.get("status")=="failed" and typed.get("stage")=="source" and
             typed.get("normal_failure")==prior["first_reject"] and typed.get("graph_state")=="not_built" and typed.get("functions")==[] and typed.get("override_candidates")==[] and
             typed.get("archived_source_input") is None and not typed.get("emission"),
             "different exact measured old source/selection failure")
        receipt=ns["original_receipt"](source)
        need(receipt==prior["original"] and ns["git"](source,"status","--porcelain=v1","--untracked-files=all")==b"" and
             prior["reachability_additions"]=={config["command"]:sha(config["command_bytes"])},
             "different exact retained original source/declared reachability receipt")
        selection=prior["selection"]
        custody=ns["verify_selected_local_tree"](source,selection["local_source_pins"])
        need(custody==prior["selected_local_tree"],"different independently retained selected source tree custody")
        admission=typed["archive_source_admission"];checked=admission["diagnostic_checked_source"]
        rows,old_rejected=inspect_actual_ordinals(w,checked)
        observed=ns["verified_admission_counts"](admission,selection,receipt,prior["first_reject"],source)
        focus=observed.get("focused_source_calls")
        need(focus and focus.get("complete") is True and focus.get("sites")==49 and len(focus.get("cut_declarations",[]))==14,
             "different actual complete retained File summary source census")
        focus_raw=checked["focused_source_calls"]
        copied=copy.deepcopy(focus_raw);bad=old_rejected[0]
        site=next(x["site"] for x in copied["sites"] if x["site"]["go_start"]==bad["source_start"])
        site["selection"]=[bad["checked_nominal_method_count"]]
        try:w["checked_focus"](ns,dict(checked,focused_source_calls=copied),receipt,source,selection["local_source_pins"])
        except ns["ProbeError"] as exc:need(str(exc)=="different actual checked File/FrameCipher method selection","different exact out-of-checked-method-roster refusal")
        else:raise ValueError("out-of-checked-method-roster ordinal accepted")
        need(ns["git"](source,"status","--porcelain=v1","--untracked-files=all")==b"","retained-only source inspection changed original checkout")
        result={"schema":"rg-retained-original-file-summary-source-cut-census/v1","outcome":"original_file_summary_read_complete_retained_checked_source_cuts_only",
                "prior_head":PRIOR_HEAD,"prior_tree":PRIOR_TREE,"prior_result_sha256":RESULT_SHA,
                "prior_artifact":{"id":ARTIFACT[0],"bytes":ARTIFACT[1],"sha256":ARTIFACT[2]},"diagnostics":DIAG_PIN,
                "actual_method_selection_rows":rows,"actual_old_ordinal_cap_rejections":old_rejected,"complete_checked_owner_method_bound":True,
                "out_of_checked_method_roster_refused":True,"selected_local_tree":custody,"actual_source_census":focus,
                "local_ir_authority":False,"provider_authority":False,"emission_authority":False,"startup_authority":False,"execution_authority":False,**scope}
        with (stage/"RESULT.json").open("x") as f:json.dump(result,f,indent=2,sort_keys=True);f.write("\n")
        result_sha=sha((stage/"RESULT.json").read_bytes());need(not out.exists() and not out.is_symlink(),"different success-only proof destination")
        stage.rename(out);print(json.dumps({"result_sha256":result_sha,**result},sort_keys=True))
    except Exception as e:
        print(json.dumps({"outcome":"retained_file_source_census_refused","first_reason":str(e),**scope},sort_keys=True));raise
    finally:
        if stage.exists():shutil.rmtree(stage)
if __name__=="__main__":main()
