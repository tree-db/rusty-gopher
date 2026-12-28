#!/usr/bin/env python3
"""Shared frozen pinned TreeDB root-cut source-census support.

Authenticate the earlier exact source-only verifier, load definitions only,
and specialize its checked interface to a distinct named root and explicit
reachability source. No earlier compiler command or original workload is run.
"""
import hashlib
from pathlib import Path
import re
import subprocess

BASE_SCRIPT="scripts/verify/qualify-treedb-valuelog-summary-decoder-root-cut-source.py"
BASE_BLOB="dcffcdf72ff1ffd09c18cbfa6bb14ff7d26cba01"
BASE_COMMAND_TOKEN="rg-valuelog-summary-decode-root-cut-probe"
BASE_DECL_BLOB="f03c5b9e9ee1783c7e8224ab7c95338d6e6532e5"

def require(ok,reason):
    if not ok:raise RuntimeError(reason)

def git_blob(raw):
    return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()

def run_source_census(config,matcher):
    expected={"root_id","root_role","root_signature","decl_start","decl_end","decl_sha256","body_sha256","decl_blob",
              "command","command_bytes","wrapper","wrapper_bytes","sites","cuts","stock_source_pins","outcome_prefix","compiler_parent"}
    require(isinstance(config,dict) and set(config) in (expected,expected|{"observe_root"},expected|{"observe_root","emit_root"},expected|{"observe_root","emit_root","report_schema"},expected|{"observe_root","emit_root","report_schema","cut_local_ir"},expected|{"observe_root","emit_root","report_schema","cut_local_ir","cut_map_fragment"}) and callable(matcher),"different exact shared source-census interface")
    observe=config.get("observe_root",False);emit=config.get("emit_root",False);cutIR=config.get("cut_local_ir",False);mapFragment=config.get("cut_map_fragment",False)
    require(type(observe) is bool and type(emit) is bool and type(cutIR) is bool and type(mapFragment) is bool and (not emit or observe) and not(cutIR and (observe or emit)) and (not mapFragment or cutIR),"different explicit root observation mode")
    report_schema=config.get("report_schema")
    require(report_schema is None or isinstance(report_schema,str) and re.fullmatch(r"rg-[a-z0-9-]+/v[1-9][0-9]*",report_schema) is not None,
            "different explicit witness report schema")
    role=config["root_role"];ident=config["root_id"];signature=config["root_signature"]
    require(role in ("function","method") and isinstance(ident,str) and
            re.fullmatch(r"go[.](?:func|method)/v1:treedb[.]dev/internal/valuelog#[A-Za-z0-9_.]+",ident) is not None and
            ident.startswith("go.method/" if role=="method" else "go.func/") and
            isinstance(signature,str) and signature.startswith("func(") and len(signature)<=2048,
            "different exact selected named root identity/signature")
    start,end=config["decl_start"],config["decl_end"]
    require(type(start) is int and type(end) is int and 0<=start<end<=17624 and
            all(isinstance(config[k],str) and re.fullmatch(r"[0-9a-f]{64}",config[k]) for k in ("decl_sha256","body_sha256")) and
            all(isinstance(config[k],str) and re.fullmatch(r"[0-9a-f]{40}",config[k]) for k in ("decl_blob","compiler_parent")),
            "different exact pinned root source extent/hash")
    command=config["command"];command_bytes=config["command_bytes"]
    m=re.fullmatch(r"cmd/([a-z0-9-]+)/main[.]go",command)
    require(m is not None and isinstance(command_bytes,bytes) and 0<len(command_bytes)<=8192,
            "different explicit reachability command")
    token=m.group(1);require(token!=BASE_COMMAND_TOKEN,"old root reachability command cannot be replayed")
    wrapper=config["wrapper"];wrapper_bytes=config["wrapper_bytes"]
    additions={command:command_bytes}
    if wrapper is None:
        require(wrapper_bytes is None,"unexpected optional reachability wrapper bytes")
    else:
        require(isinstance(wrapper,str) and re.fullmatch(r"internal/valuelog/rg_[a-z0-9_]+[.]go",wrapper) and
                isinstance(wrapper_bytes,bytes) and 0<len(wrapper_bytes)<=8192,"different explicit optional checked reachability wrapper")
        additions[wrapper]=wrapper_bytes
    sites=config["sites"];cuts=config["cuts"];stock=config["stock_source_pins"];prefix=config["outcome_prefix"]
    require(isinstance(sites,list) and 0<len(sites)<=128 and
            all(isinstance(row,tuple) and len(row)==3 and type(row[0]) is int and type(row[1]) is int and
                start<=row[0]<row[1]<=end and isinstance(row[2],bytes) and row[1]-row[0]==len(row[2]) for row in sites) and
            [row[0] for row in sites]==sorted({row[0] for row in sites}) and isinstance(cuts,dict) and len(cuts)<=128,
            "different bounded exact source call/direct cut pin roster")
    require(isinstance(stock,dict) and len(stock)<=32 and all(isinstance(k,str) and
            re.fullmatch(r"[a-zA-Z0-9_/]+[.]go",k) and isinstance(v,str) and re.fullmatch(r"[0-9a-f]{64}",v) for k,v in stock.items()) and
            isinstance(prefix,str) and re.fullmatch(r"original_[a-z0-9_]+",prefix) and prefix!="original_summary_decoder",
            "different exact selected stock pins/outcome namespace")
    repo=Path(__file__).resolve(strict=True).parents[2]
    original=repo/BASE_SCRIPT
    require(original.resolve(strict=True)==original and original.is_file() and not original.is_symlink(),
            "different physical frozen verifier path")
    raw=original.read_bytes()
    tracked=subprocess.run(["git","--no-replace-objects","-C",str(repo),"rev-parse","HEAD:"+BASE_SCRIPT],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False)
    require(tracked.returncode==0 and not tracked.stderr and tracked.stdout.strip().decode()==BASE_BLOB and git_blob(raw)==BASE_BLOB,
            "different exact authenticated frozen verifier bytes")
    text=raw.decode("utf-8")
    def replace(old,new,count):
        nonlocal text
        require(text.count(old)==count,"different exact frozen verifier specialization seam")
        text=text.replace(old,new)
    replace(BASE_COMMAND_TOKEN,token,5)
    replace(BASE_DECL_BLOB,config["decl_blob"],1)
    replace("original_summary_decoder",prefix,3)
    if report_schema is not None:
        replace("rg-fresh-original-valuelog-summary-decoder-root-cut/v1",report_schema,1)
    if cutIR:
        route='"--archive-admission-focus-cut-local-ir"'
        if mapFragment:route+=', "--archive-admission-focus-cut-fragment"'
        replace('"--archive-admission-focus-cuts-only"',route,1)
        flags='not admission.get("diagnostic_local_body") and not admission.get("diagnostic_focus_cuts_only") and not admission.get("diagnostic_focus_root_observation") and admission.get("diagnostic_focus_cut_local_ir") is True and '
        flags+=('admission.get("diagnostic_focus_cut_fragment") is True' if mapFragment else 'not admission.get("diagnostic_focus_cut_fragment")')
        flags+=' and admission.get("typecheck_started") is False'
        replace('not admission.get("diagnostic_local_body") and admission.get("diagnostic_focus_cuts_only") is True and admission.get("typecheck_started") is False',flags,1)
        success='if focus and focus["complete"] and focus.get("selected_map_ir_checked") is True'
        if mapFragment:success+=' and focus.get("selected_map_fragment_rendered") is True'
        replace('if focus and focus["complete"]:',success+':',1)
        replace("complete_immediate_checked_source_cuts_only","private_selected_map_fragment_rendered_no_execution" if mapFragment else "private_selected_map_ir_checked_no_emit",2)
        replace("source_boundary_observed_no_complete_root_cuts","private_selected_map_fragment_not_observed" if mapFragment else "private_selected_map_ir_not_observed",1)
    if observe:
        route='"--archive-admission-focus-root-observation"'
        if emit:route+=', "--archive-admission-focus-cut-fragment"'
        replace('"--archive-admission-focus-cuts-only"',route,1)
        checked_flags='not admission.get("diagnostic_local_body") and not admission.get("diagnostic_focus_cuts_only") and admission.get("diagnostic_focus_root_observation") is True and not admission.get("diagnostic_focus_cut_local_ir") and '
        checked_flags+=('admission.get("diagnostic_focus_cut_fragment") is True' if emit else 'not admission.get("diagnostic_focus_cut_fragment")')
        checked_flags+=' and admission.get("typecheck_started") is False'
        replace('not admission.get("diagnostic_local_body") and admission.get("diagnostic_focus_cuts_only") is True and admission.get("typecheck_started") is False',checked_flags,1)
        success='if focus and focus["complete"] and focus.get("root_observation",{}).get("verified_cfg") is True'
        if emit:success+=' and focus.get("root_fragment",{}).get("status")=="fragment_rendered"'
        replace('if focus and focus["complete"]:',success+':',1)
        replace("complete_immediate_checked_source_cuts_only","private_root_fragment_rendered_no_execution" if emit else "private_ordinary_tuple_observed",2)
        replace("source_boundary_observed_no_complete_root_cuts","private_root_fragment_not_observed" if emit else "private_ordinary_tuple_not_observed",1)
    replace("different exact pinned original decoder declaration/body","different exact pinned selected root declaration/body",1)
    if role=="method":replace('row.get("role")=="function"','row.get("role")=="method"',1)
    if wrapper is None:replace(" and Path(WRAPPER).name in valuelog_go_files","",1)
    require(text.count('if __name__ == "__main__":')==1,"different frozen definitions-only guard")
    namespace={"__name__":"retained_root_cut_source_census_definitions","__file__":str(original)}
    exec(compile(text,str(original),"exec"),namespace,namespace)
    namespace.update({"ORIGINAL_ID":ident,"ORIGINAL_SIGNATURE":signature,"DECL_START":start,"DECL_END":end,
                      "DECL_SHA":config["decl_sha256"],"BODY_SHA":config["body_sha256"],"COMPILER_PARENT":config["compiler_parent"],
                      "COMMAND":command,"COMMAND_BYTES":command_bytes,"WRAPPER":wrapper,"WRAPPER_BYTES":wrapper_bytes,
                      "ADDITIONS":additions,"STATUS":b"".join(b"?? "+p.encode()+b"\n" for p in sorted(additions)),
                      "SITES":sites,"CUTS":cuts,"STOCK_SOURCE_PINS":stock})
    # The only root-specific verifier is the supplied new checked matcher.
    # Do not call the old decoder matcher or its controls.
    namespace["verified_focus"]=lambda checked,receipt,source,pins:matcher(namespace,checked,receipt,source,pins)
    return namespace["main"]()
