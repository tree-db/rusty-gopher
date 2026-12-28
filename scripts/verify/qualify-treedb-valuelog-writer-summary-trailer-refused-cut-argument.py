#!/usr/bin/env python3
"""Observe the actual first unproved Writer cut-argument producer, without granting IR or emission."""
import copy
import hashlib
from pathlib import Path
import re
import runpy
import sys

PRIOR_SCRIPT="qualify-treedb-valuelog-writer-summary-trailer-scalar-method-local-ir.py"
PRIOR_BLOB="1851cbf97348134a1623f6f39ee01a9067e3045c"
METHOD_SUPPORT="retained-root-cut-method-local-ir-support.py"
PARENT="bbbcf73591a337521d5c1c19d9dfb0787a356271"
OWNER="treedb.dev/internal/valuelog"
EXPECTED_ARGS={
 ("go.func/v1:"+OWNER+"#encodeLeafValuePtrSummaryTo",0):(10861,10881,"*ast.SliceExpr"),
 ("go.func/v1:"+OWNER+"#encodeLeafValuePtrSummaryTo",1):(10883,10890,"*ast.Ident"),
 ("go.method/v1:"+OWNER+"#Writer.sealSummaryAt",0):(11036,11039,"*ast.Ident"),
 ("go.method/v1:"+OWNER+"#Writer.sealSummaryAt",1):(11041,11054,"*ast.CallExpr"),
 ("go.func/v1:"+OWNER+"#recordSizeExceedsMax",0):(11425,11440,"*ast.CallExpr"),
}
PREFIX="focused root-cut method physical IR: different checked source root-cut argument producer or order; refused_argument "
CONTEXT=re.compile(r"target=(\S+) ordinal=(\d+) source_kind=(\*ast\.[A-Za-z]+) source=(\d+):(\d+):(\d+) "
                   r"candidate=(\d+) producer_found=(true|false) producer=([a-z0-9_]+) producer_coord=(\d+):(-?\d+) "
                   r"producer_source=(\d+):(\d+):(\d+) bound_mask=(\d+) input_count=(\d+) place_count=(\d+) "
                   r"prior=(-?\d+) consumer=(\d+):(\d+)")

def pinned_definitions(path,blob):
    raw=path.read_bytes()
    if hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()!=blob:
        raise RuntimeError("different exact retained Writer witness source bytes")
    return runpy.run_path(str(path),run_name="retained_writer_scalar_witness_definitions")

def verify_context(ns,actual,source):
    need=ns["need"];failure=actual.get("exact_first_boundary")
    # An unexpected earlier stop remains a measured boundary. Never
    # invent a candidate or convert one to a successful physical receipt.
    if not isinstance(failure,str) or not failure.startswith(PREFIX):
        return None
    need(len(failure)<2048,"different bounded argument refusal context")
    m=CONTEXT.fullmatch(failure[len(PREFIX):])
    need(m is not None,"different exact refused argument context shape")
    target,ordinal,kind,sfile,ss,se,candidate,found,producer,pblock,pindex,pfile,ps,pe,mask,ninputs,nplaces,prior,cblock,cindex=m.groups()
    ordinal,sfile,ss,se,candidate,pblock,pindex,pfile,ps,pe,mask,ninputs,nplaces,prior,cblock,cindex=map(int,(ordinal,sfile,ss,se,candidate,pblock,pindex,pfile,ps,pe,mask,ninputs,nplaces,prior,cblock,cindex))
    need(EXPECTED_ARGS.get((target,ordinal))==(ss,se,kind) and 0<sfile<=4096 and 0<candidate<=4096 and
         0<cblock<=4096 and 0<=cindex<4096 and -1<=prior<cindex and
         0<=mask<=255 and 0<=ninputs<=4096 and 0<=nplaces<=4096,"different exact independently pinned source argument and bounded candidate coordinates")
    sites=[row["site"] for row in actual["root_calls"] if row["site"].get("target")==target]
    need(len(sites)==1 and sites[0]["go_start"]<=ss<se<=sites[0]["go_end"],"different containing actual checked cut source site")
    raw=ns["under"](source,"internal/valuelog/writer.go").read_bytes()
    need(ns["sha"](raw)==sites[0]["go_sha256"] and se<=len(raw),"different exact argument source file bytes")
    if found=="true":
        need(producer!="missing" and 0<pblock<=4096 and 0<=pindex<4096 and 0<=pfile<=4096 and 0<=ps<=pe,
             "different bounded actual unproved candidate producer coordinates")
    else:
        need(producer=="missing" and (pblock,pindex,pfile,ps,pe,mask,ninputs,nplaces)==(0,0,0,0,0,0,0,0),
             "missing candidate producer exposed physical data")
    need(actual["method_local_ir_status"]=="refused" and actual["global_read_ir_proved"] is False and
         actual["method_local_ir"]["instructions"]==0 and not actual["method_local_ir"]["instruction_rows"],
         "unproved argument diagnostic gained verified physical authority")
    return {"target":target,"ordinal":ordinal,"go_start":ss,"go_end":se,"checked_source_kind":kind,
            "checked_source_bytes":raw[ss:se].decode("ascii"),"source_file_id":sfile,
            "candidate_value":candidate,"candidate_producer_found":found=="true","candidate_producer":producer,
            "candidate_producer_coordinate":[pblock,pindex],"candidate_producer_span":[pfile,ps,pe],
            "candidate_bound_mask":mask,"candidate_input_count":ninputs,"candidate_place_count":nplaces,
            "previous_argument_instruction":prior,"consumer_coordinate":[cblock,cindex],
            "verified_physical_authority":False}

def main():
    here=Path(__file__).resolve(strict=True).parent
    prior=pinned_definitions(here/PRIOR_SCRIPT,PRIOR_BLOB)
    run=prior["main"];globals_=run.__globals__;original=globals_["exact_definitions"]
    def specialized(path,blob):
        exact=original(path,blob)
        if path.name!=METHOD_SUPPORT:return exact
        delegate=exact["run_source_census"]
        def scoped(config,matcher):
            config=dict(config,compiler_parent=PARENT,
                        outcome_prefix="original_writer_summary_trailer_refused_argument",
                        report_schema="rg-original-writer-summary-trailer-refused-argument/v1")
            def observe(ns,checked,receipt,source,pins):
                actual=matcher(ns,checked,receipt,source,pins)
                context=verify_context(ns,actual,source)
                if context:
                    forged=copy.deepcopy(actual)
                    forged["exact_first_boundary"]=forged["exact_first_boundary"].replace(" ordinal="+str(context["ordinal"])+" "," ordinal=999 ",1)
                    try:verify_context(ns,forged,source)
                    except ns["ProbeError"] as e:ns["need"]("independently pinned source argument" in str(e),"different copied source ordinal adverse")
                    else:ns["need"](False,"accepted copied changed refused argument ordinal")
                return {**actual,"argument_refusal_context":context,"argument_refusal_context_only":True,
                        "argument_refusal_authority":False,"execution_authority":False}
            return delegate(config,observe)
        return dict(exact,run_source_census=scoped)
    # Use the prior definitions and its complete source/zero-row checks
    # with ONLY the new actual compiler pin/diagnostic schema and wrapped
    # matcher. There is one new source-only compiler invocation.
    globals_["exact_definitions"]=specialized
    try:return run()
    finally:globals_["exact_definitions"]=original

if __name__=="__main__":sys.exit(main())
