#!/usr/bin/env python3
"""Independently rejoin five physical custody checks against exact retained Writer IR.

No compiler, native workload, Rust application, or original writer is executed.
Copied receipt controls are not claimed to be ordinary-verifier-valid IR.
"""
import argparse
import copy
from collections import Counter
import hashlib
import json
from pathlib import Path
import runpy
import stat
import subprocess
import zipfile

ARTIFACT=18017957223
ARTIFACT_BYTES=1455325
ARTIFACT_SHA="5b69342b6565c74a0e3cb60d9acfa721200bfbaeb735eb8af20e86f8b3a1aed8"
RESULT_SHA="605c52dca5bf0c4a5748edda964e5294b85775bff58d14b031ae6b792ecc2ae3"
DIAG_SHA="df23fbb895d1a1c86e50397d93882d87df392783c20b261bea0d9bc9059b6f0a"
DIAG_BYTES=10033221
PARENT="b4d4c0a3bb1964a72dee052d2730e570de1a1b16"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
WRITER_FILE="internal/valuelog/writer.go"
WRITER_BLOB="5eca591bef595c7b51cc036c4098090637f4f90e"
WRITER_SHA="685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109"
OLD="scripts/verify/qualify-treedb-valuelog-writer-summary-trailer-slice-argument-ir.py"
OLD_BLOB="1f34a916d78e9495034c15cace46770e59768306"
SCALAR="scripts/verify/qualify-treedb-valuelog-writer-summary-trailer-scalar-method-local-ir.py"
SCALAR_BLOB="1851cbf97348134a1623f6f39ee01a9067e3045c"
SOURCE_ROSTER={"binary","call","const","convert","declare","is_nil","len","load","method_ref","slice_view","store","unary","zero"}
ZIP_ROSTER={"RESULT.json","profile.stdout","profile.stderr","cache.stdout","cache.stderr","go-list.stdout","go-list.stderr","translate.stdout","translate.stderr","diagnostics.json"}

class ProbeError(RuntimeError):pass
def need(ok,reason):
    if not ok:raise ProbeError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def span(row,start,end):return row=={"known":True,"go_start":start,"go_end":end}
def pinned_file(root,relative,want):
    p=root/relative
    need(p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"different physical pinned receipt source")
    raw=p.read_bytes();need(blob(raw)==want,"different pinned receipt definition bytes")
    return p
def auth_archive(path):
    need(path.resolve(strict=True)==path and path.is_file() and not path.is_symlink() and path.stat().st_size==ARTIFACT_BYTES,
         "different exact retained Writer artifact extent")
    raw=path.read_bytes();need(sha(raw)==ARTIFACT_SHA,"different exact retained Writer artifact SHA")
    payload={}
    with zipfile.ZipFile(path) as z:
        rows=z.infolist()
        need(len(rows)==len(ZIP_ROSTER) and {r.filename for r in rows}==ZIP_ROSTER and len({r.filename for r in rows})==len(rows),
             "different exact retained Writer ZIP roster")
        need(sum(r.file_size for r in rows)<=32*1024*1024,"different bounded Writer ZIP expansion")
        for r in rows:
            mode=r.external_attr>>16
            need(not r.is_dir() and stat.S_IFMT(mode) in (0,stat.S_IFREG) and r.file_size>=0,"nonregular retained member")
            if r.filename in ("RESULT.json","diagnostics.json"):
                payload[r.filename]=z.read(r)
    need(sha(payload["RESULT.json"])==RESULT_SHA and len(payload["diagnostics.json"])==DIAG_BYTES and sha(payload["diagnostics.json"])==DIAG_SHA,
         "different retained actual RESULT or diagnostic bytes")
    return json.loads(payload["RESULT.json"]),json.loads(payload["diagnostics.json"])

def independent(ns,ir,source):
    ops={(r["block"],r["index"]):r for r in ir["instruction_rows"]}
    values={r["id"]:r for r in ir["value_rows"]};places={r["id"]:r for r in ir["place_rows"]}
    producers={v:(coord,op) for coord,op in ops.items() for v in op.get("results") or []}
    counts=Counter(op["op"] for op in ops.values())
    need(len(ops)==ir["instructions"] and len(values)==ir["values"] and len(places)==ir["places"] and
         len(producers)==sum(len(op.get("results") or []) for op in ops.values()) and set(producers)==set(values) and dict(counts)==ir["operations"],
         "different complete actual writer rows")
    # Only the exact represented source opcode family; all other lowered
    # builtin forms (including cap/make/append/copy) and arbitrary additional
    # operations are refused rather than accepting self-consistent counts.
    need(set(counts)==SOURCE_ROSTER and counts["len"]==1,"different complete physical builtin opcode roster")
    length=ops.get((10,1),{});load=ops.get((10,0),{})
    place=places.get(38,{});sample=values.get(43,{});result=values.get(44,{})
    declaration=ops.get((ir["entry"],0),{})
    need(source[10616:10744].startswith(b"func (w *Writer) prepareLeafSummaryTrailer(records []Record, start int64, baseBodyLen int) (trailer []byte, ok bool, err error)") and
         declaration.get("op")=="declare" and declaration.get("symbol")==6 and declaration.get("name")=="trailer" and
         declaration.get("type")=="[]byte" and span(declaration.get("span"),10616,11500),
         "different original named trailer slot declaration")
    need(source[11117:11129]==b"len(trailer)" and source[11121:11128]==b"trailer" and
         length.get("op")=="len" and length.get("type")=="int" and length.get("inputs")==[43] and length.get("results")==[44] and
         length.get("name")=="len" and length.get("symbol")==15 and span(length.get("span"),11117,11129) and not length.get("places") and
         producers.get(43)==((10,0),load) and load.get("op")=="load" and load.get("type")=="[]byte" and load.get("places")==[38] and
         load.get("results")==[43] and not load.get("inputs") and span(load.get("span"),11121,11128) and
         place.get("kind")=="symbol" and place.get("symbol")==6 and place.get("type")=="[]byte" and place.get("name")=="trailer" and
         span(place.get("span"),11121,11128) and not any(place.get(k) for k in ("parent","base","index","field_path")) and
         sample.get("type")=="[]byte" and span(sample.get("span"),11121,11128) and result.get("type")=="int" and span(result.get("span"),11117,11129),
         "different exact physical len trailer slot sample")
    need({k for k,op in ops.items() if op["op"]=="slice_view"}=={(4,3),(7,3)} and ir["slice_argument_views"]==1,
         "different reverse physical slice view roster")
    # There are two original physical views, not one: the cut argument and
    # the independently checked descriptor assignment. Counter above is
    # only the source cut-argument view count.
    view1,view2=ops[(4,3)],ops[(7,3)]
    base,high,store=ops[(7,1)],ops[(7,2)],ops[(7,4)]
    raw_slot=places[21];dst=places[20]
    field=next(r for r in ir["fields"] if r["place"]==20)
    need(source[10861:10881]==b"w.summaryScratch[:0]" and source[10958:10965]==b"raw[:0]" and
         source[10939:10965]==b"w.summaryScratch = raw[:0]" and
         view1.get("op")=="slice_view" and view1.get("type")=="[]byte" and view1.get("inputs")==[12,13] and view1.get("results")==[14] and view1.get("bound_mask")==2 and
         span(view1.get("span"),10861,10881) and
         view2.get("type")=="[]byte" and view2.get("bound_mask")==2 and view2.get("inputs")==[24,25] and view2.get("results")==[26] and not view2.get("places") and span(view2.get("span"),10958,10965) and
         base.get("op")=="load" and base.get("results")==[24] and base.get("places")==[21] and base.get("type")=="[]byte" and span(base.get("span"),10958,10961) and
         raw_slot.get("symbol")==10 and raw_slot.get("name")=="raw" and raw_slot.get("kind")=="symbol" and raw_slot.get("type")=="[]byte" and span(raw_slot.get("span"),10958,10961) and
         high.get("op")=="const" and high.get("results")==[25] and high.get("scalar_constant")=="0" and high.get("type")=="int" and span(high.get("span"),10963,10964) and
         store.get("op")=="store" and store.get("places")==[20] and store.get("inputs")==[26] and span(store.get("span"),10939,10965) and
         field.get("ordinal")==88 and field.get("name")=="summaryScratch" and field.get("direct_receiver") is True and dst.get("field_path")==[88] and dst.get("parent")==19 and
         span(dst.get("span"),10939,10955),
         "different exact source and physical two-view descriptor custody")
    terms=ir["terminator_rows"];returns=[t for t in terms if t["kind"]=="return"]
    need(len(returns)==7 and all(t.get("use_result_slots") is True and t.get("inputs")==[] and t.get("targets")==[] for t in returns),
         "different exact named-result return convention")
    need(all(t.get("inputs") and len(t["inputs"])==1 and values.get(t["inputs"][0],{}).get("type") in ("bool","untyped bool") for t in terms if t["kind"]=="branch"),
         "different actual boolean branch condition types")
    return {"physical_builtin":"len","len_slot":6,"len_place":38,"len_value":43,"len_result":44,
            "slice_views":[[4,3,14],[7,3,26]],"named_returns":len(returns),"boolean_branches":sum(t["kind"]=="branch" for t in terms)}

def controls(ns,ir,source,old,scalar):
    def historical(x):
        scalar["verify_cut_physical"](ns,x);scalar["verify_scalar_physical"](ns,x)
        old["complete_cuts"](ns,x);old["complete_scalar_storage"](ns,x);old["complete_terms"](ns,x)
    def add(x,source_coord,new_op):
        row=copy.deepcopy(old["indexed_ops"](x)[source_coord])
        value=copy.deepcopy(next(v for v in x["value_rows"] if v["id"]==row["results"][0]))
        new_id=max(v["id"] for v in x["value_rows"])+1;value["id"]=new_id
        row["index"]=max(r["index"] for r in x["instruction_rows"] if r["block"]==row["block"])+1
        row["op"]=new_op;row["results"]=[new_id]
        if new_op=="cap":row["name"]="cap"
        x["value_rows"].append(value);x["values"]+=1
        x["instruction_rows"].append(row);x["instructions"]+=1
        x["operations"][new_op]=x["operations"].get(new_op,0)+1
    def changed_len(x):old["indexed_ops"](x)[(10,1)]["inputs"]=[26]
    def changed_return(x,mode):
        t=next(t for t in x["terminator_rows"] if t["kind"]=="return" and t["block"]==11)
        r=next(r for r in x["returns"] if r["block"]==11)
        if mode=="slots":t["use_result_slots"]=False;r["use_result_slots"]=False
        else:t["inputs"]=[40];r["inputs"]=[40]
    def branch(x):next(t for t in x["terminator_rows"] if t["kind"]=="branch" and t["block"]==4)["inputs"]=[14]
    cases=[
        ("extra_cap",lambda x:add(x,(10,1),"cap"),"physical builtin opcode roster"),
        ("third_view",lambda x:add(x,(7,3),"slice_view"),"reverse physical slice view roster"),
        ("other_slice_len_input",changed_len,"physical len trailer slot sample"),
        ("return_without_named_slots",lambda x:changed_return(x,"slots"),"named-result return convention"),
        ("return_explicit_input",lambda x:changed_return(x,"inputs"),"named-result return convention"),
        ("nonboolean_branch",branch,"boolean branch condition types"),
    ]
    historical(ir);out={}
    for label,mutate,reason in cases:
        forged=copy.deepcopy(ir);mutate(forged);historical(forged)
        try:independent(ns,forged,source)
        except ProbeError as e:need(reason in str(e),"different copied writer receipt control: "+label)
        else:need(False,"accepted copied writer receipt contradiction: "+label)
        out[label]={"old_serialized_predicates_accepted":True,"new_independent_predicate_refused":True}
    return out

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--artifact",type=Path,required=True)
    ap.add_argument("--repository",type=Path,required=True)
    ap.add_argument("--original-source",type=Path,required=True)
    ap.add_argument("--out",type=Path,required=True)
    a=ap.parse_args()
    need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists(),"different fresh output")
    a.out.mkdir(mode=0o700)
    result={"schema":"rg-retained-original-writer-five-physical-controls/v1","retained_parent":PARENT,"artifact":ARTIFACT,
            "artifact_sha256":ARTIFACT_SHA,"result_sha256":RESULT_SHA,"diagnostics_sha256":DIAG_SHA,
            "compiler_executed":False,"native_executed":False,"rust_executed":False,"original_writer_executed":False,"outcome":"failed"}
    try:
        report,diag=auth_archive(a.artifact)
        need(report.get("outcome")=="original_writer_summary_trailer_slice_argument_ir_actual_method_local_ir_attempt_no_emission" and report.get("compiler_stage")=="source" and
             report.get("native_original_executed") is False and report.get("rust_application_built_or_executed") is False,"different exact retained prior outcome")
        focus=report["archive_admission"]["focused_source_calls"];ir=focus["method_local_ir"]
        actual=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
        need(ir==actual and focus.get("method_local_ir_status")=="local_ir_checked" and ir.get("status")=="local_ir_checked" and not ir.get("fragment") and
             ir.get("emission_authority") is False and ir.get("provider_authority") is False and ir.get("startup_expanded") is False,
             "different actual retained local IR across exact receipts")
        need((ir["blocks"],ir["instructions"],ir["values"],ir["places"],ir["type_rows"])==(31,139,90,68,700),"different actual historical local IR census")
        head=subprocess.run(["git","-C",str(a.original_source),"rev-parse","HEAD"],check=True,capture_output=True).stdout.decode().strip()
        need(head==ORIGINAL,"different original source checkout")
        source=pinned_file(a.original_source,WRITER_FILE,WRITER_BLOB).read_bytes()
        need(len(source)==111030 and sha(source)==WRITER_SHA,"different actual original Writer file")
        old=runpy.run_path(str(pinned_file(a.repository,OLD,OLD_BLOB)),run_name="old_writer_positive_definitions")
        scalar=runpy.run_path(str(pinned_file(a.repository,SCALAR,SCALAR_BLOB)),run_name="old_writer_scalar_definitions")
        ns={"need":need,"ProbeError":ProbeError}
        result["physical"]=independent(ns,ir,source)
        result["copied_controls"]=controls(ns,ir,source,old,scalar)
        result["outcome"]="retained_original_writer_five_physical_controls_passed"
    finally:
        (a.out/"RESULT.json").write_text(json.dumps(result,sort_keys=True,indent=2)+"\n")
        print(json.dumps(result,sort_keys=True))
    return 0

if __name__=="__main__":raise SystemExit(main())
