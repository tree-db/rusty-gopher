#!/usr/bin/env python3
"""Independent serialized source index proof on retained actual advanceOne.
No Go translator, native program or Rust compilation/execution is run.
"""
import argparse
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import zipfile

parent=Path(__file__).resolve(strict=True).parent
prior_path=parent/"qualify-retained-treedb-iterator-advance-one-fragment.py"
raw=prior_path.read_bytes()
if prior_path.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!="08c5199e3bb75fbe1e000a4513c879d0cc82e2e1":
    raise ValueError("different exact prior authenticated retained source helper")
spec=importlib.util.spec_from_file_location("qualified_retained_advance_one_source",prior_path)
if spec is None or spec.loader is None:raise ValueError("missing exact prior source custody helper")
prior=importlib.util.module_from_spec(spec);spec.loader.exec_module(prior)
need,sha,physical,ProbeError=prior.need,prior.sha,prior.physical,prior.ProbeError

def verify_index(local,original):
    span=lambda a,b:{"known":True,"go_start":a,"go_end":b}
    actual=physical(original/"internal/tree/iterator.go").read_bytes()
    need(actual[8353:8382]==b"data[s.flagsStart+int(index)]" and actual[8358:8381]==b"s.flagsStart+int(index)" and
         actual[8358:8370]==b"s.flagsStart" and actual[8371:8381]==b"int(index)" and actual[8375:8380]==b"index",
         "different exact original selected index expression bytes")
    need(len(local["read_indexes"])==1 and len(local["formal_rows"])==2,"different actual direct read/formal roster")
    read=local["read_indexes"][0]
    receiver,param=local["formal_rows"]
    need(receiver["index"]==-1 and receiver["name"]=="s" and receiver["type"]=="*treedb.dev/internal/tree.combinedLeafKeyState" and
         param["index"]==0 and param["name"]=="index" and param["type"]=="uint16","different exact original checked receiver/index formal")
    values={r["id"]:r for r in local["value_rows"]};places={r["id"]:r for r in local["place_rows"]}
    ops={(r["block"],r["index"]):r for r in local["instruction_rows"]}
    points={}
    for op in local["instruction_rows"]:
        for v in op["results"]:
            need(v not in points,"duplicate actual serialized value producer")
            points[v]=op
    block=read["block"]
    same=lambda a,b:a==b or (a,b) in (("byte","uint8"),("uint8","byte"),("[]byte","[]uint8"),("[]uint8","[]byte"))
    def point(id,kind,a,b,t):
        op=points.get(id);v=values.get(id)
        need(op is not None and v is not None and op["op"]==kind and op["block"]==block and op["span"]==span(a,b) and
             op["results"]==[id] and v["span"]==span(a,b) and same(v["type"],t),"different actual checked serialized index producer")
        return op
    def load_slot(id,name,symbol,typ,a,b):
        op=point(id,"load",a,b,typ)
        need(len(op["places"])==1 and not op["inputs"],"different actual direct sampled slot load")
        pl=places[op["places"][0]]
        need(pl["kind"]=="symbol" and pl.get("name")==name and (symbol is None or pl["symbol"]==symbol) and
             same(pl["type"],typ) and pl["span"]==span(a,b),"different actual checked sampled slot identity")
        return op
    load=point(read["value"],"load",8353,8382,"byte")
    pl=places[read["place"]]
    need((load["block"],load["index"])==(read["block"],read["instruction"]) and
         load["places"]==[read["place"]] and not load["inputs"] and pl["kind"]=="index" and
         pl["span"]==read["span"]==span(8353,8382) and same(pl["type"],"byte") and
         pl["base"]==read["base"] and pl["index"]==read["index"],"different actual physical direct slice read")
    base=load_slot(read["base"],"data",None,"[]byte",8353,8357)
    add=point(read["index"],"binary",8358,8381,"int")
    need(add.get("token")=="+" and len(add["inputs"])==2 and not add["places"],"different actual source index addition operator")
    left,right=add["inputs"]
    field=point(left,"load",8358,8370,"int")
    need(len(field["places"])==1 and not field["inputs"],"different actual checked root field load")
    field_place=places[field["places"][0]]
    field_rows=[r for r in local["fields"] if r["place"]==field_place["id"]]
    need(len(field_rows)==1 and field_rows[0]["direct_receiver"] is True and field_rows[0]["name"]=="flagsStart" and
         field_rows[0]["ordinal"]==5 and field_rows[0]["go_type"]=="int" and field_rows[0]["source_span"]==span(8358,8370) and
         field_place["kind"]=="field" and field_place["span"]==span(8358,8370) and field_place["field_path"]==[5] and field_place["type"]=="int" and
         field_rows[0]["parent"]==field_place["parent"],"different actual checked flagsStart field identity/ordinal")
    deref=places[field_place["parent"]]
    need(deref["kind"]=="deref" and deref["type"]=="treedb.dev/internal/tree.combinedLeafKeyState" and
         deref["span"]==span(8358,8370),"different actual direct receiver dereference")
    recv=load_slot(deref["base"],"s",receiver["symbol"],receiver["type"],8358,8359)
    conv=point(right,"convert",8371,8381,"int")
    need(len(conv["inputs"])==1 and not conv["places"],"different actual checked int conversion producer")
    index=load_slot(conv["inputs"][0],"index",param["symbol"],param["type"],8375,8380)
    sequence=[base,recv,field,index,conv,add,load]
    indices=[op["index"] for op in sequence]
    need(indices==sorted(set(indices)) and all(ops[(block,op["index"])]==op for op in sequence),"different complete actual original index operand sample order")
    return {"source_span":span(8353,8382),"source_sha256":sha(actual[8353:8382]),"place":read["place"],"value":read["value"],
            "index_value":read["index"],"addition_inputs":[left,right],"sample_order":indices,"field_ordinal":5,"formal_symbol":param["symbol"]}

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--archive",required=True);p.add_argument("--source",required=True);p.add_argument("--out",required=True)
    args=p.parse_args()
    archive=physical(Path(args.archive));source=physical(Path(args.source),directory=True);out=Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(source),"different fresh physical pure receipt output")
    out.mkdir(mode=0o700)
    report={"schema":"rg-retained-advance-one-index-serialization/v1","source_translation_replayed":False,"native_executed":False,
            "rust_compiled_or_executed":False,"outcome":"incomplete"}
    try:
        fragment,receipt,selection,pins=prior.reauthenticate(archive,source,out,report)
        typed,digest=prior.bounded_json(out/"retained/diagnostics.json")
        need(digest==prior.DIAGNOSTICS_SHA,"different exact retained original diagnostics")
        local=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
        expected=verify_index(local,source)
        controls=[]
        read=local["read_indexes"][0];producer=next(r for r in local["instruction_rows"] if read["index"] in r["results"])
        for mode in ("same_id_subtraction","same_type_swapped_operands"):
            forged=copy.deepcopy(local)
            op=next(r for r in forged["instruction_rows"] if r["block"]==producer["block"] and r["index"]==producer["index"])
            if mode=="same_id_subtraction":op["token"]="-"
            else:op["inputs"]=list(reversed(op["inputs"]))
            need(forged["read_indexes"]==local["read_indexes"] and forged["place_rows"]==local["place_rows"] and forged["value_rows"]==local["value_rows"],
                 "different adjacent serialized mutation controls")
            try:verify_index(forged,source)
            except ProbeError:controls.append(mode)
            else:raise ProbeError("accepted altered serialized original index producer "+mode)
        need(verify_index(local,source)==expected,"restored actual serialized receipt changed")
        prior.full_custody(source,receipt)
        need(prior.verify_selected_local_tree(source,selection["local_source_pins"])==pins and sha(archive.read_bytes())==prior.ARCHIVE_SHA,
             "changed actual retained source/index input")
        report["index_proof"]=expected;report["mutation_controls"]=controls;report["outcome"]="retained_original_advance_one_index_receipt_verified";return 0
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as e:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(e);return 1
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps(report|{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
