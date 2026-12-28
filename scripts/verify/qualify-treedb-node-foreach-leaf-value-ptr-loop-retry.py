#!/usr/bin/env python3
"""Repeat actual selected original Node traversal source observation after neutral same-owner error, checked loop and callback proof.
Publish only checked source receipt and exact zero-row local refusal, not raw diagnostics or stderr.
"""
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys

HERE=Path(__file__).resolve(strict=True).parent
PREVIOUS="qualify-treedb-node-foreach-leaf-value-ptr-source.py"
PREVIOUS_BLOB="5ad657d8d49f1315dc6d7fcd786e529c72b5ca7a"
PARENT="afbd9e7910c9ad4da6db784a57adefab70a4ad84"
PRIOR_ACTUAL={"head":"f1063f6cffe3da6e8972845d191fdc76e9c7c27b","dedicated_job":161971148345,"public_result":{"bytes":26658,"sha256":"bd6ba5721636218f7ed375b8aa5865b6cac6a247703813cf619466f7ddef428e"},"first_boundary":"focused root-cut method source: unproved root nonlocal variable"}
ROOT="go.method/v1:treedb.dev/internal/node#Node.ForEachLeafValuePtr"
CORE_KEYS={"schema","root","status","failure","declaration","startup_expanded","emission_authority","provider_authority","type_rows","blocks","instructions","values","places","operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns"}
COUNTS=("type_rows","blocks","instructions","values","places")
PAYLOAD=("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns")
OPTIONAL=("slice_element_alias","read_indexes","error_reads","receiver_descriptor","readonly_metadata","scalar_global_reads","slice_argument_views","entry","terminator_rows","caller_callback_calls","checked_root_loops","same_owner_error_reads","fragment")
def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def canonical(value):return json.dumps(value,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()
def require(ok,why):
    if not ok:raise RuntimeError(why)
def strict_refusal(ir):
    require(isinstance(ir,dict) and set(ir)==CORE_KEYS and ir["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and ir["root"]==ROOT and ir["status"]=="refused" and
            isinstance(ir["failure"],str) and 0<len(ir["failure"])<=4096 and all(ir[k] is False for k in ("startup_expanded","emission_authority","provider_authority")) and
            all(type(ir[k]) is int and ir[k]==0 for k in COUNTS) and all(ir[k] is None for k in PAYLOAD),
            "different exact closed zero-row Node traversal refusal payload")
    return True

SAFE_REASONS={
    "focused root-cut method physical IR: different actual alias load",
    "focused root-cut method physical IR: different actual alias storage object",
    "focused root-cut method physical IR: different actual checked field place",
    "focused root-cut method physical IR: different actual checked local slice-element alias receiver",
    "focused root-cut method physical IR: different actual checked root result signature",
    "focused root-cut method physical IR: different actual concrete method cut invocation",
    "focused root-cut method physical IR: different actual cut call/signature",
    "focused root-cut method physical IR: different actual direct imported error load",
    "focused root-cut method physical IR: different actual directly sampled slice read place",
    "focused root-cut method physical IR: different actual explicit stack-element address",
    "focused root-cut method physical IR: different actual implicit cut receiver address",
    "focused root-cut method physical IR: different actual root pointer cut receiver",
    "focused root-cut method physical IR: different actual root slice element place",
    "focused root-cut method physical IR: different actual root terminator",
    "focused root-cut method physical IR: different actual sampled method cut callable",
    "focused root-cut method physical IR: different actual selected cut receiver ABI",
    "focused root-cut method physical IR: different checked parent field storage type",
    "focused root-cut method physical IR: different checked slice/index evaluation",
    "focused root-cut method physical IR: different complete caller callback call roster",
    "focused root-cut method physical IR: different cut argument ABI",
    "focused root-cut method physical IR: different cut result ABI",
    "focused root-cut method physical IR: different direct cut function symbol",
    "focused root-cut method physical IR: different exact canonical same-owner error place",
    "focused root-cut method physical IR: different exact nested metadata result argument",
    "focused root-cut method physical IR: different exact root alias index roster",
    "focused root-cut method physical IR: different exact same-owner direct error load or return",
    "focused root-cut method physical IR: different exact same-owner error place occurrence",
    "focused root-cut method physical IR: different exact source alias storage roster",
    "focused root-cut method physical IR: different explicit cut input arity",
    "focused root-cut method physical IR: different nested metadata caller argument chronology",
    "focused root-cut method physical IR: different physical checked cut roster",
    "focused root-cut method physical IR: different root builtin call",
    "focused root-cut method physical IR: different sampled method receiver/call order",
    "focused root-cut method physical IR: different source slice-element alias store",
    "focused root-cut method physical IR: different unexpanded actual cut symbol",
    "focused root-cut method physical IR: different verified nested field storage",
    "focused root-cut method physical IR: duplicate actual caller callback call",
    "focused root-cut method physical IR: duplicate actual cut call",
    "focused root-cut method physical IR: duplicate actual imported error source",
    "focused root-cut method physical IR: duplicate actual opaque metadata call",
    "focused root-cut method physical IR: duplicate actual read index source",
    "focused root-cut method physical IR: duplicate actual root call span",
    "focused root-cut method physical IR: duplicate actual same-owner error read",
    "focused root-cut method physical IR: duplicate actual same-owner error source",
    "focused root-cut method physical IR: duplicate actual slice read",
    "focused root-cut method physical IR: duplicate typed producer",
    "focused root-cut method physical IR: exact bounded verified private root",
    "focused root-cut method physical IR: missing actual checked field/read place coverage",
    "focused root-cut method physical IR: missing actual cut graph instance",
    "focused root-cut method physical IR: missing actual imported read-only symbol",
    "focused root-cut method physical IR: missing actual imported scalar read-only symbol",
    "focused root-cut method physical IR: missing actual same-owner read-only symbol",
    "focused root-cut method physical IR: missing cut receiver producer",
    "focused root-cut method physical IR: missing exact physical direct read-only source roster",
    "focused root-cut method physical IR: missing physical checked cut or caller callback call",
    "focused root-cut method physical IR: unique checked field source span",
    "focused root-cut method physical IR: unproved actual cut callable kind",
    "focused root-cut method physical IR: unproved checked field store",
    "focused root-cut method physical IR: unproved nested read-only place",
    "focused root-cut method physical IR: unproved physical field receiver",
    "focused root-cut method physical IR: unproved physical root address effect",
    "focused root-cut method physical IR: unproved physical root call",
    "focused root-cut method physical IR: unproved physical root callable effect",
    "focused root-cut method physical IR: unproved physical root method value",
    "focused root-cut method physical IR: unproved read-only place use",
    "focused root-cut method physical IR: unproved root nonlocal storage",
    "focused root-cut method physical IR: unproved root place kind",
    "focused root-cut method physical IR: unproved root pointer dereference place",
    "focused root-cut method physical IR: unproved root receiver reassignment",
    "focused root-cut method physical IR: unproved root storage",
    "focused root-cut method physical IR: unproved root store target",
    "focused root-cut method source: bounded unique imported scalar source occurrences",
    "focused root-cut method source: bounded unique same-owner error read source occurrences",
    "focused root-cut method source: different actual checked cut signature",
    "focused root-cut method source: different actual checked direct field source",
    "focused root-cut method source: different actual cut source receiver",
    "focused root-cut method source: different actual direct cut selection",
    "focused root-cut method source: different actual root builtin",
    "focused root-cut method source: different actual root callable source object",
    "focused root-cut method source: different actual root physical file",
    "focused root-cut method source: different canonical root nil",
    "focused root-cut method source: different checked caller callback formal",
    "focused root-cut method source: different checked direct cut target",
    "focused root-cut method source: different checked local source object",
    "focused root-cut method source: different checked root call shape",
    "focused root-cut method source: different direct function cut",
    "focused root-cut method source: different exact opaque metadata source method",
    "focused root-cut method source: different exact root slice element alias",
    "focused root-cut method source: different physical root call source",
    "focused root-cut method source: duplicate actual callback source span",
    "focused root-cut method source: exact bounded checked root and cut receipt",
    "focused root-cut method source: exact checked caller callback record owner",
    "focused root-cut method source: exact checked direct source cut",
    "focused root-cut method source: exact nongeneric cut signature",
    "focused root-cut method source: exact ordinary checked unexpanded source cut declaration",
    "focused root-cut method source: exact ordinary root source site",
    "focused root-cut method source: incomplete exact caller callback source site census",
    "focused root-cut method source: incomplete exact root source call census",
    "focused root-cut method source: ordinary builtin or conversion source",
    "focused root-cut method source: ordinary checked pointer receiver",
    "focused root-cut method source: root alias not rooted in checked direct receiver slice",
    "focused root-cut method source: unproved checked field receiver path",
    "focused root-cut method source: unproved checked field source operand",
    "focused root-cut method source: unproved checked nested field receiver path",
    "focused root-cut method source: unproved checked root-cut callable",
    "focused root-cut method source: unproved direct same-owner error read source",
    "focused root-cut method source: unproved nonzero or nonrecord root composite source",
    "focused root-cut method source: unproved root address source",
    "focused root-cut method source: unproved root address use",
    "focused root-cut method source: unproved root callable value",
    "focused root-cut method source: unproved root index use",
    "focused root-cut method source: unproved root lexical source object",
    "focused root-cut method source: unproved root local alias",
    "focused root-cut method source: unproved root local alias escape",
    "focused root-cut method source: unproved root package constant",
    "focused root-cut method source: unproved root package type",
    "focused root-cut method source: unproved root predeclared constant",
    "focused root-cut method source: unproved root predeclared type",
    "focused root-cut method source: unproved root receiver value escape",
    "focused root-cut method source: unproved root source import",
    "focused root-cut method physical IR: unproved physical caller callback: unproved callback loop-tail continuation",
    "focused root-cut method physical IR: unproved physical root loop: actual loop place",
    "focused root-cut method physical IR: unproved physical root loop: actual range body and exit blocks",
    "focused root-cut method physical IR: unproved physical root loop: bounded actual frame and source roster",
    "focused root-cut method physical IR: unproved physical root loop: checked fresh iteration cells",
    "focused root-cut method physical IR: unproved physical root loop: complete actual loop source order",
    "focused root-cut method physical IR: unproved physical root loop: complete checked loop induction/value load roster",
    "focused root-cut method physical IR: unproved physical root loop: complete checked physical iterator operation roster",
    "focused root-cut method physical IR: unproved physical root loop: consistent exact iterator type display",
    "focused root-cut method physical IR: unproved physical root loop: distinct canonical counted bound",
    "focused root-cut method physical IR: unproved physical root loop: distinct canonical slice range slots",
    "focused root-cut method physical IR: unproved physical root loop: exact canonical loop induction slot",
    "focused root-cut method physical IR: unproved physical root loop: exact canonical loop source load",
    "focused root-cut method physical IR: unproved physical root loop: exact checked counted zero initialization",
    "focused root-cut method physical IR: unproved physical root loop: exact checked loop source induction/value sample",
    "focused root-cut method physical IR: unproved physical root loop: exact continue guard checked scalar token/operand sample",
    "focused root-cut method physical IR: unproved physical root loop: exact count bound/induction sampled comparison",
    "focused root-cut method physical IR: unproved physical root loop: exact counted header instruction roster",
    "focused root-cut method physical IR: unproved physical root loop: exact counted header predecessor jump",
    "focused root-cut method physical IR: unproved physical root loop: exact counted preheader and increment predecessors",
    "focused root-cut method physical IR: unproved physical root loop: exact counted true/false edge",
    "focused root-cut method physical IR: unproved physical root loop: exact current range destination declarations and tuple bindings",
    "focused root-cut method physical IR: unproved physical root loop: exact distinct counted fresh iteration post",
    "focused root-cut method physical IR: unproved physical root loop: exact distinct loop arm and exit predecessors",
    "focused root-cut method physical IR: unproved physical root loop: exact fresh counted cell and increment/backedge",
    "focused root-cut method physical IR: unproved physical root loop: exact loop latch/backedge predecessor roster",
    "focused root-cut method physical IR: unproved physical root loop: exact loop source row",
    "focused root-cut method physical IR: unproved physical root loop: exact once sampled range descriptor and paired iterator state",
    "focused root-cut method physical IR: unproved physical root loop: exact physical loop source span",
    "focused root-cut method physical IR: unproved physical root loop: exact range initializer/header chronology",
    "focused root-cut method physical IR: unproved physical root loop: exact range next true/false edge",
    "focused root-cut method physical IR: unproved physical root loop: exact range state and next tuple component types",
    "focused root-cut method physical IR: unproved physical root loop: exact sampled count header chronology",
    "focused root-cut method physical IR: unproved physical root loop: exact source continue and natural loop tail/closed region",
    "focused root-cut method physical IR: unproved physical root loop: exact synthetic iterator state identity",
    "focused root-cut method physical IR: unproved physical root loop: no range function authority",
    "focused root-cut method physical IR: unproved physical root loop: unexpected loop induction or current range destination write",
    "focused root-cut method physical IR: unproved physical root loop: unexpected loop sampled descriptor or bound write",
    "focused root-cut method physical IR: unproved physical root loop: unique checked counted condition",
    "focused root-cut method physical IR: unproved physical root loop: unique checked range initializer",
    "focused root-cut method physical IR: unproved physical root loop: unique checked range next",
    "focused root-cut method physical IR: unproved physical root loop: unique counted initialization predecessor",
    "focused root-cut method physical IR: unproved physical root loop: unique source counted bound samples",
    "focused root-cut method physical IR: unproved physical root loop: unique source induction samples",
    "focused root-cut method physical IR: unproved physical root loop: unique source range value samples",
    "focused root-cut method physical IR: unproved physical root loop: unknown exact loop source class",
    "focused root-cut method physical IR: unproved physical root loop: unproved external loop body predecessor",
    "focused root-cut method physical IR: unproved physical root loop: valid loop CFG target",
    "focused root-cut method source: each checked source loop requires exact caller callback tail",
    "focused root-cut method source: exact caller callback loop-tail source",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: bounded checked loop source nodes",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: bounded checked loop source uses",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: bounded nonempty root loop roster",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: bounded two-value byte slice range",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: checked pure scalar/constant guarded continue condition",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: checked root loop function",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact checked unsigned zero and unit induction",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact guarded continue false lexical continuation",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact sampled slice and two checked range destinations",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact singly guarded continue lexical block",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact two destination slice range declaration",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact unnamed canonical error loop root result",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact unsigned counted loop source shape",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: loop induction and sampled descriptor/bound cannot be overwritten",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: loop induction cannot change in body",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: loop sample or induction cannot escape by address",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: missing actual source",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: no nested root loop grant",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: only checked unlabeled loop continue",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: same checked unsigned loop induction and bound objects",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: unproved loop-local source control or effect",
    "focused root-cut method source: unproved root source control or callback",
    "focused root-cut method source: unproved dynamic/opaque root call effect",
    "focused root-cut method source: unproved root nonlocal variable",
    "focused root-cut method source: exact selected caller callback record source owner",
    "focused root-cut method source: different exact caller callback source site",
    "focused root-cut method physical IR: unproved physical caller callback storage census",
    "focused root-cut method source: unproved root caller callback: bounded checked source node extent",
    "focused root-cut method source: unproved root caller callback: callback error result must be directly returned or exactly nil-guarded",
    "focused root-cut method source: unproved root caller callback: callback local error escapes exact guard/return",
    "focused root-cut method source: unproved root caller callback: caller callback channel receive is not admitted",
    "focused root-cut method source: unproved root caller callback: caller callback formal reassignment, alias or escape",
    "focused root-cut method source: unproved root caller callback: complete callback guarded error source uses",
    "focused root-cut method source: unproved root caller callback: complete used caller-owned callback formal roster",
    "focused root-cut method source: unproved root caller callback: different exact checked root formal declaration",
    "focused root-cut method source: unproved root caller callback: different source callback call signature/result",
    "focused root-cut method source: unproved root caller callback: exact callback error result return",
    "focused root-cut method source: unproved root caller callback: exact callback guarded canonical error result",
    "focused root-cut method source: unproved root caller callback: exact callback guarded error definition",
    "focused root-cut method source: unproved root caller callback: exact callback nil error guard",
    "focused root-cut method source: unproved root caller callback: exact callback nil guard and return source",
    "focused root-cut method source: unproved root caller callback: exact callback returned guarded error identity",
    "focused root-cut method source: unproved root caller callback: exact checked callback record operand slot",
    "focused root-cut method source: unproved root caller callback: exact checked indirect caller formal only",
    "focused root-cut method source: unproved root caller callback: exact unnamed canonical error root result",
    "focused root-cut method source: unproved root caller callback: missing exact caller-owned function formal",
    "focused root-cut method source: unproved root caller callback: one concrete record to canonical error callback signature",
    "focused root-cut method physical IR: unproved physical caller callback: exact actual checked indirect graph binding",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback false continuation and true return arm",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback false join",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback false lexical continuation/CFG predecessors",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback guard arms",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback guarded local error slot/setup",
    "focused root-cut method physical IR: unproved physical caller callback: exact canonical callback argument local/formal slot",
    "focused root-cut method physical IR: unproved physical caller callback: exact canonical caller callback formal slot",
    "focused root-cut method physical IR: unproved physical caller callback: exact checked callback record operand sample/order",
    "focused root-cut method physical IR: unproved physical caller callback: exact directly returned callback error",
    "focused root-cut method physical IR: unproved physical caller callback: exact immediate callback error declaration and sole initialized store",
    "focused root-cut method physical IR: unproved physical caller callback: exact nonnil callback guard predicate and branch",
    "focused root-cut method physical IR: unproved physical caller callback: exact ordinary indirect callback instruction/signature",
    "focused root-cut method physical IR: unproved physical caller callback: exact returned sampled guarded callback error",
    "focused root-cut method physical IR: unproved physical caller callback: exact sampled caller callback formal before arguments",
    "focused root-cut method physical IR: unproved physical caller callback: exact sampled initialized callback guard error",
    "focused root-cut method physical IR: unproved physical caller callback: exact sole caller callback sample, operand and error result uses",
    "focused root-cut method physical IR: unproved physical caller callback: unproved callback guard lexical continuation",
}
def public_reason(value):
    if not isinstance(value,str):return None
    # Only fixed checked source/physical diagnostic vocabulary, never raw
    # stderr, package paths, URLs, filesystem paths, command lines or source.
    if value in SAFE_REASONS:
        return value
    return {**pin(value.encode()),"omitted":True}

def public_summary(report,out):
    raw=(out/"RESULT.json").read_bytes()
    known={"original_node_foreach_leaf_value_ptr_actual_method_local_ir_attempt_no_emission","original_node_foreach_leaf_value_ptr_actual_method_local_ir_attempt_source_boundary"}
    outcome=report.get("outcome")
    summary={"schema":"rg-original-node-foreach-leaf-value-ptr-same-owner-error-retry-public/v1",
             "compiler_parent":PARENT,"prior_actual_observation":PRIOR_ACTUAL,"raw_private_result":pin(raw),"native_executed":False,"rust_executed":False,"emission_authority":False,
             "outcome":outcome if outcome in known else "unverified_source_observation"}
    a=report.get("archive_admission")
    f=a.get("focused_source_calls") if isinstance(a,dict) else None
    if outcome in known and isinstance(f,dict):
        summary.update({"selected_source":{"packages":a.get("diagnostic_typechecked_packages"),"declarations":a.get("diagnostic_checked_declarations"),"complete":a.get("diagnostic_roster_complete")},
                        "focused_source_complete":f["complete"],"method_local_ir_status":f["method_local_ir_status"],
                        "local_ir_independently_verified":False,"exact_first_boundary":public_reason(f.get("exact_first_boundary"))})
        if f["complete"]:
            require(len(f["source_calls"])==31 and len(f["direct_cuts"])==13,"different exact prior checked source census")
            summary["source_receipt"]={k:f[k] for k in ("root","source_root","direct_cuts","source_calls","call_counts","callback_source","receipt_controls","provider_authority","execution_authority","emission_authority","layout_authority")}
            ir=f["method_local_ir"]
            if f["method_local_ir_status"]=="refused":
                strict_refusal(ir)
                sanitized=dict(ir);sanitized["failure"]=public_reason(ir["failure"])
                summary["zero_row_local_ir"]=sanitized
            else:
                require(f["method_local_ir_status"]=="local_ir_checked" and not ir.get("fragment"),"different unverified actual private local IR observation")
                summary["unverified_local_ir_digest"]=pin(canonical(ir))
        else:
            require(f["method_local_ir_status"]=="source_boundary" and not f.get("method_local_ir"),"different incomplete source observation")
        data=canonical(summary)+b"\n"
        with (out/"PUBLIC_RESULT.json").open("xb") as handle:handle.write(data)
    # No raw stderr or unverified result/diagnostic payload reaches logs.
    print(json.dumps({k:summary[k] for k in ("schema","compiler_parent","raw_private_result","outcome","native_executed","rust_executed","emission_authority")}|{
          "focused_source_complete":summary.get("focused_source_complete"),"method_local_ir_status":summary.get("method_local_ir_status"),
          "exact_first_boundary":summary.get("exact_first_boundary"),"public_result":pin((out/"PUBLIC_RESULT.json").read_bytes()) if (out/"PUBLIC_RESULT.json").is_file() else None},sort_keys=True),flush=True)

def main():
    path=HERE/PREVIOUS
    require(path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different actual prior Node source verifier")
    raw=path.read_bytes()
    tracked=subprocess.run(["git","--no-replace-objects","-C",str(HERE.parents[1]),"rev-parse","HEAD:scripts/verify/"+PREVIOUS],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False)
    require(blob(raw)==PREVIOUS_BLOB and tracked.returncode==0 and not tracked.stderr and tracked.stdout.strip().decode()==PREVIOUS_BLOB,"different exact prior source witness bytes")
    text=raw.decode()
    # Replace only its exact authenticated base source-verifier finally
    # publication seam, before definitions-only execution. The prior
    # source census and compiler route are otherwise unchanged.
    old='    scope={"__file__":str(path),"__name__":"retained_source_diagnostic_definitions"}\n    exec(compile(text,str(path),"exec"),scope,scope)'
    new='''    start=text.index('        selection = report.get("selection") or {}')
    end=text.index('\\n\\n\\nif __name__ == "__main__":',start)
    require(text.count('        selection = report.get("selection") or {}')==1 and text.count('\\n\\n\\nif __name__ == "__main__":')==1,"different exact prior private result publication seam")
    text=text[:start]+"        public_summary(report,out)\\n"+text[end:]
    scope={"__file__":str(path),"__name__":"retained_source_diagnostic_definitions","public_summary":public_summary}
    exec(compile(text,str(path),"exec"),scope,scope)'''
    require(text.count(old)==1,"different exact prior source witness specialization seam")
    text=text.replace(old,new,1)
    d={"__file__":str(path),"__name__":"retained_node_source_retry_definitions","public_summary":public_summary}
    exec(compile(text,str(path),"exec"),d,d)
    d["PARENT"]=PARENT
    old_matcher=d["matcher"]
    def matcher(ns,checked,receipt,source,pins):
        actual=old_matcher(ns,checked,receipt,source,pins)
        if actual.get("complete") is True:
            def prior_source(q):
                raw=canonical({k:q[k] for k in ("source_root","direct_cuts","source_calls")})
                require(pin(raw)=={"bytes":23126,"sha256":"87417f926ecde2139b6e22be30d841e8b1e9b22cc2d75ddb58b34d0caa5cb034"},
                        "different exact prior actual checked Node source site/declaration roster")
            prior_source(actual)
            changed=copy.deepcopy(actual);changed["source_calls"][0]["site"]["selection"]=[100000]
            try:prior_source(changed)
            except RuntimeError as e:require(str(e)=="different exact prior actual checked Node source site/declaration roster","different copied source selection refusal")
            else:raise RuntimeError("accepted copied prior checked source selection")
            actual["receipt_controls"]["strict_prior_source_selection"]=True
        if actual.get("method_local_ir_status")!="refused":return actual
        ir=actual["method_local_ir"]
        strict_refusal(ir)
        for key in OPTIONAL:
            for suffix,value in (("empty",[]),("nonempty",[{"unproved":True}])):
                bad=copy.deepcopy(ir);bad[key]=value
                try:strict_refusal(bad)
                except RuntimeError as e:require(str(e)=="different exact closed zero-row Node traversal refusal payload","different copied refusal census")
                else:raise RuntimeError("accepted copied optional refusal payload")
                actual["receipt_controls"]["strict_optional_"+key+"_"+suffix]=True
        return actual
    d["matcher"]=matcher
    return d["main"]()
if __name__=="__main__":sys.exit(main())
