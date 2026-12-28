#!/usr/bin/env python3
"""Original Writer method local-IR witness with complete positive receipt checks; no emission or runtime."""
import copy
import hashlib
from pathlib import Path
import runpy
import sys
from collections import Counter

PRIOR_SCRIPT="qualify-treedb-valuelog-writer-summary-trailer-scalar-method-local-ir.py"
PRIOR_BLOB="1851cbf97348134a1623f6f39ee01a9067e3045c"
METHOD_SUPPORT="retained-root-cut-method-local-ir-support.py"
PARENT="9ada303a5259016d1c937f6340400b9715d9efa7"
OWNER="treedb.dev/internal/valuelog"
ARITIES={
 "go.method/v1:"+OWNER+"#Writer.allowsCompactLeafLogPayload":(0,1),
 "go.func/v1:"+OWNER+"#encodeLeafValuePtrSummaryTo":(2,2),
 "go.method/v1:"+OWNER+"#Writer.sealSummaryAt":(2,2),
 "go.func/v1:"+OWNER+"#recordSizeExceedsMax":(1,1),
}

def pinned_definitions(path,blob):
    raw=path.read_bytes()
    if hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()!=blob:
        raise RuntimeError("different exact retained Writer witness source bytes")
    return runpy.run_path(str(path),run_name="retained_writer_scalar_witness_definitions")

def indexed_ops(ir):
    return {(r["block"],r["index"]):r for r in ir["instruction_rows"]}

def span(row,start,end):
    return row=={"known":True,"go_start":start,"go_end":end}

def complete_cuts(ns,ir):
    need=ns["need"]
    ops=indexed_ops(ir);cut_keys=set();targets=set()
    need(len(ops)==ir["instructions"],"different unique physical instruction census")
    for cut in ir["calls"]:
        target=cut["site"]["target"];key=(cut["block"],cut["instruction"])
        want=ARITIES.get(target)
        need(want is not None and target not in targets and
             (len(cut.get("inputs") or []),len(cut.get("results") or []))==want and
             (len(ops[key].get("inputs") or []),len(ops[key].get("results") or []))==want,
             "different physical cut operand arity from independently pinned source signature")
        cut_keys.add(key);targets.add(target)
    need(targets==set(ARITIES),"different complete independently pinned cut target roster")
    # The only original non-cut builtin is len(trailer), lowered in the
    # ordinary backend as a canonical len operation rather than a cut.
    builtins=[key for key,op in ops.items() if op["op"]=="len"]
    need(len(builtins)==1,"different sole original builtin len physical roster")
    length=ops[builtins[0]]
    need(span(length.get("span"),11117,11129) and length.get("name")=="len" and
         type(length.get("symbol")) is int and length["symbol"]>0 and not length.get("callee") and
         len(length.get("inputs") or [])==len(length.get("results") or [])==1 and not length.get("places"),
         "different canonical checked builtin len physical site")
    need({key for key,op in ops.items() if op["op"]=="call"}==cut_keys,
         "different reverse physical call census")
    need(dict(Counter(op["op"] for op in ops.values()))==ir["operations"],
         "different complete physical opcode census")
    # Independently observe the newly admitted exact original argument
    # shape, without granting fragment or runtime authority.
    need(ir.get("slice_argument_views")==1,"different exact checked slice-argument view roster")
    encoder=next(c for c in ir["calls"] if c["site"]["target"]=="go.func/v1:"+OWNER+"#encodeLeafValuePtrSummaryTo")
    view_id=encoder["inputs"][0]
    producers={value:(key,op) for key,op in ops.items() for value in op.get("results") or []}
    need(len(producers)==sum(len(op.get("results") or []) for op in ops.values()),
         "different unique actual slice and cut SSA producer roster")
    view_key,view=producers.get(view_id,((0,-1),{}))
    need(view_key[0]==encoder["block"] and view_key[1]<encoder["instruction"] and view.get("op")=="slice_view" and
         span(view.get("span"),10861,10881) and view.get("bound_mask")==2 and len(view.get("inputs") or [])==2 and
         view.get("results")==[view_id] and not view.get("places"),"different physical original omitted-low slice cut argument")
    bkey,base=producers.get(view["inputs"][0],((0,-1),{}))
    hkey,high=producers.get(view["inputs"][1],((0,-1),{}))
    need(bkey[0]==hkey[0]==view_key[0] and bkey[1]<hkey[1]<view_key[1] and base.get("op")=="load" and
         span(base.get("span"),10861,10877) and len(base.get("places") or [])==1 and
         high.get("op")=="const" and high.get("scalar_constant")=="0" and span(high.get("span"),10879,10880),
         "different ordered original descriptor field/high constant producers")
    field=[x for x in ir.get("fields") or [] if x["place"]==base["places"][0]]
    places={r["id"]:r for r in ir["place_rows"]}
    field_place=places.get(base["places"][0],{})
    need(len(field)==1 and field[0].get("name")=="summaryScratch" and field[0].get("ordinal")==88 and
         field[0].get("go_type") in ("[]byte","[]uint8") and field[0].get("direct_receiver") is True and
         span(field[0].get("source_span"),10861,10877) and field_place.get("kind")=="field" and
         field_place.get("field_path")==[88] and field_place.get("parent")==field[0].get("parent") and
         field_place.get("type")==field[0]["go_type"] and span(field_place.get("span"),10861,10877),
         "different exact original checked receiver descriptor field")
    parent=places.get(field_place["parent"],{})
    rkey,recv=producers.get(parent.get("base"),((0,-1),{}))
    root=[r for r in ir["formal_rows"] if r.get("index")==-1]
    need(len(root)==1 and parent.get("kind")=="deref" and rkey[0]==bkey[0] and rkey[1]<bkey[1] and
         recv.get("op")=="load" and len(recv.get("places") or [])==1 and not recv.get("inputs"),
         "different actual sampled receiver for slice descriptor field")
    rp=places.get(recv["places"][0],{})
    need(rp.get("symbol")==root[0]["symbol"] and rp.get("kind")=="symbol" and span(rp.get("span"),10861,10862),
         "different exact original receiver slot for slice descriptor field")
    return {"value":view_id,"block":view_key[0],"instruction":view_key[1],"bound_mask":2,
            "receiver_instruction":rkey[1],"base_instruction":bkey[1],"high_instruction":hkey[1],"high_constant":"0","field_place":base["places"][0],"field_ordinal":88}

def complete_scalar_storage(ns,ir):
    need=ns["need"]
    rows=ir["scalar_global_reads"];symbol=rows[0]["symbol"]
    sampled={r["place"] for r in rows}
    need({r["id"] for r in ir["place_rows"] if r.get("symbol")==symbol}==sampled and
         not any(r.get("parent") in sampled for r in ir["place_rows"]) and
         not any(r.get("symbol")==symbol for r in ir["instruction_rows"]),
         "different symbol-wide exact read-only scalar storage census")

def complete_terms(ns,ir):
    need=ns["need"]
    terms=ir.get("terminator_rows")
    need(isinstance(terms,list) and len(terms)==ir["blocks"],"different complete physical terminator operand receipt")
    ids={t["block"] for t in terms};values={r["id"] for r in ir["value_rows"]}
    need(ids==set(range(1,ir["blocks"]+1)) and ir.get("entry") in ids and
         all(r["block"] in ids for r in ir["instruction_rows"]),"different complete physical terminator block roster")
    samples={r["value"] for r in ir["scalar_global_reads"]}
    returns=[]
    for t in terms:
        args=t.get("inputs") or [];targets=t.get("targets") or []
        shape={"branch":(1,2),"jump":(0,1),"unreachable":(0,0)}.get(t["kind"])
        need(all(v in values for v in args) and all(b in ids for b in targets),"different physical terminator operand identity")
        need(not samples.intersection(args),"additional scalar sample terminator operand use")
        if t["kind"]=="return":
            need(not targets,"different physical return target roster")
            returns.append({k:v for k,v in t.items() if k in ("block","inputs","use_result_slots","span")})
        else:need(shape==(len(args),len(targets)),"different physical terminator shape")
    need(returns==ir["returns"],"different complete return terminator projection")

def negative_controls(ns,ir,old_cuts,old_scalar):
    need=ns["need"]
    def refuse(label,mutate,old,new,reason):
        forged=copy.deepcopy(ir);mutate(forged)
        old(ns,forged) # Old serialized predicate must accept this contradiction.
        try:new(ns,forged)
        except ns["ProbeError"] as exc:need(reason in str(exc),"different copied positive-receipt control "+label)
        else:need(False,"accepted copied positive-receipt contradiction "+label)
    def omit_both_operands(x):
        cut=next(c for c in x["calls"] if c["site"]["target"]=="go.func/v1:"+OWNER+"#encodeLeafValuePtrSummaryTo")
        op=indexed_ops(x)[(cut["block"],cut["instruction"])]
        cut["inputs"]=cut["inputs"][:1];op["inputs"]=op["inputs"][:1]
    def extra_global_place(x):
        row=x["scalar_global_reads"][0]
        p=copy.deepcopy(next(p for p in x["place_rows"] if p["id"]==row["place"]))
        p["id"]=max(p["id"] for p in x["place_rows"])+1
        x["place_rows"].append(p);x["places"]+=1
        samples={r["value"] for r in x["scalar_global_reads"]}
        other=next(r["id"] for r in x["value_rows"] if r.get("type")=="int64" and r["id"] not in samples)
        key=next((op["block"],op["index"]) for op in x["instruction_rows"] if op["op"]=="store" and
                 not samples.intersection(op.get("inputs") or []))
        op=indexed_ops(x)[key];op["places"]=[p["id"]];op["inputs"]=[other]
    def extra_term_use(x):
        term=next(t for t in x["terminator_rows"] if t["kind"]=="branch")
        term["inputs"]=[x["scalar_global_reads"][0]["value"]]
    def extra_call(x):
        op=next(r for r in x["instruction_rows"] if r["op"]=="declare")
        before=op["op"];op["op"]="call"
        x["operations"][before]-=1
        if not x["operations"][before]:del x["operations"][before]
        x["operations"]["call"]=x["operations"].get("call",0)+1
    refuse("both cut operand lists omitted",omit_both_operands,old_cuts,complete_cuts,"pinned source signature")
    refuse("third same-global place store",extra_global_place,old_scalar,complete_scalar_storage,"symbol-wide")
    refuse("scalar sample extra branch term input",extra_term_use,old_scalar,complete_terms,"additional scalar sample terminator")
    refuse("unlisted physical call",extra_call,old_cuts,complete_cuts,"reverse physical call census")
    def changed_slice_field(x):
        row=next(r for r in x["fields"] if span(r.get("source_span"),10861,10877))
        row["ordinal"]=87
        place=next(p for p in x["place_rows"] if p["id"]==row["place"])
        place["field_path"]=[87]
    refuse("both slice field ordinal copies",changed_slice_field,old_cuts,complete_cuts,"exact original checked receiver descriptor field")
    return {"both_cut_arities":True,"third_global_place_store":True,"scalar_terminator_use":True,"unlisted_call":True,"slice_field_ordinal":True}

def main():
    here=Path(__file__).resolve(strict=True).parent
    prior=pinned_definitions(here/PRIOR_SCRIPT,PRIOR_BLOB)
    run=prior["main"];globals_=run.__globals__;original=globals_["exact_definitions"]
    old_cuts=globals_["verify_cut_physical"];old_scalar=globals_["verify_scalar_physical"]
    def specialized(path,blob):
        exact=original(path,blob)
        if path.name!=METHOD_SUPPORT:return exact
        delegate=exact["run_source_census"]
        def scoped(config,matcher):
            config=dict(config,compiler_parent=PARENT,outcome_prefix="original_writer_summary_trailer_slice_argument_ir",
                        report_schema="rg-original-writer-summary-trailer-slice-argument-ir/v1")
            def observe(ns,checked,receipt,source,pins):
                actual=matcher(ns,checked,receipt,source,pins)
                il=actual.get("method_local_ir")
                if actual.get("method_local_ir_status")=="local_ir_checked":
                    view=complete_cuts(ns,il);complete_scalar_storage(ns,il);complete_terms(ns,il)
                    controls=negative_controls(ns,il,old_cuts,old_scalar)
                    return {**actual,"verified_original_slice_argument":view,"independent_positive_controls":controls,"execution_authority":False}
                if il is not None:ns["need"](not il.get("terminator_rows") and not il.get("entry") and not il.get("slice_argument_views"),
                    "refused method exposed unqualified physical terminator/slice rows")
                return {**actual,"verified_original_slice_argument":None,"independent_positive_controls":None,"execution_authority":False}
            return delegate(config,observe)
        return dict(exact,run_source_census=scoped)
    globals_["exact_definitions"]=specialized
    try:return run()
    finally:globals_["exact_definitions"]=original

if __name__=="__main__":sys.exit(main())
