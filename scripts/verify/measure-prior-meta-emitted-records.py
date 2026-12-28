#!/usr/bin/env python3
"""Measure the actual already-emitted metadata source records from the
immutable prior failed independent-verifier artifact. No translation,
compiler, application, native or Rust execution.
"""
import argparse
import copy
import hashlib
import io
import json
from pathlib import Path
import re
import stat
import zipfile

ARTIFACT={"id":18011524938,"bytes":297801,"sha256":"e04cbdcf22ef2a7d37ced31a4e783633d8d583c05d8b3c32753da4fd9a6153f5"}
HEAD="009e65efe19b1c80c694decfb0d67024828cbc0a"
STRUCTURAL_ARTIFACT={"id":18012090848,"bytes":290981,"sha256":"7535f3602d9cd8823efc3ea430cc801a4babe0e782b0e10c10b51d58ce079cc4"}
STRUCTURAL_HEAD="f2399c6082a87338fddd19a3874912be8935e30d"
STRUCTURAL_RESULT_SHA="25bb1ed3f6cf42fbe487f935c2fca55f8225af42bec8be2fccf235354d61325d"
STRUCTURAL_DIAGNOSTICS_SHA="b2ac7da712076e207f8319e1bb850279362774ec72b5144ed3b7b436c3c909f5"
LEAF_PIN=[82913,"a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"]
RESULT_SHA="e6c8d962ba999aa988a2a66e145a6256daec6414c4fd88eaafca6e0879846c37"
DIAGNOSTICS_SHA="0da89eb6a2d02281b1b8d27829c1a9f3cf829a8178a2ebffbd5b49bd2485ac0b"
ROOT="go.method/v1:treedb.dev/internal/node#Node.leafColumnarPrefixV2EnsureMeta"

def need(ok,reason):
    if not ok:raise ValueError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return [len(raw),sha(raw)]

def read_archive(path,spec):
    need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different exact physical archive")
    with path.open("rb") as handle:raw=handle.read(spec["bytes"]+1)
    need(pin(raw)==[spec["bytes"],spec["sha256"]],"different immutable prior selected source artifact")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        entries=z.infolist()
        expected={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr"}
        need(len(entries)==len(expected) and {r.filename for r in entries}==expected and
            sum(r.file_size for r in entries)<=16<<20,"different exact bounded source artifact roster")
        out={}
        for r in entries:
            need(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and 0<=r.file_size<=12<<20,
                "different actual regular source member")
            v=z.read(r.filename);need(len(v)==r.file_size,"different actual source member extent");out[r.filename]=v
    return out

def source_assignment_roster(path):
    need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different exact public original source file")
    raw=path.read_bytes();need(pin(raw)==LEAF_PIN,"different pinned original leaf source bytes")
    start,end=44851,46244
    root=raw[start:end]
    need(sha(root)=="320eae1b686402626ca04a3c1a8d294b983190109e2009ca95c0c7553bbb850e","different exact root declaration")
    fields=["leafColPrefixMetaValid","leafColPrefixMetaCount","leafColPrefixValDirStart","leafColPrefixFlagsStart",
        "leafColPrefixPrefixStart","leafColPrefixRevisionStart","leafColPrefixHeaderEnd","leafColPrefixKeysBlobBase"]
    roster={}
    for m in re.finditer(rb"(?m)^[\t ]*(n\.(leafColPrefix[A-Za-z]+)) = ([^\n]+)$",root):
        name=m.group(2).decode()
        need(name in fields,"unexpected actual original metadata assignment")
        a,b=start+m.start(1),start+m.end(3)
        lhs=(start+m.start(1),start+m.end(1));rhs=(start+m.start(3),start+m.end(3))
        need((a,b) not in roster,"duplicate actual source cache assignment")
        roster[(a,b)]=(name,11+fields.index(name),lhs,rhs,m.group(3).decode())
    need(len(roster)==16 and all(sum(x[0]==name for x in roster.values())==2 for name in fields),"different exact pinned original cache assignment roster")
    return roster

def verify_cache_store_receipt(ir,roster):
    aspan=lambda r:(r["go_start"],r["go_end"]) if r.get("known") else None
    ops={(r["block"],r["index"]):r for r in ir["instruction_rows"]}
    places={r["id"]:r for r in ir["place_rows"]}
    values={r["id"]:r for r in ir["value_rows"]}
    fields={r["place"]:r for r in ir["fields"]}
    producers={}
    for op in ops.values():
        for v in op["results"]:
            need(v not in producers,"duplicate actual physical SSA producer")
            producers[v]=op
    names={x[0] for x in roster.values()}
    seen=set();rows=[]
    for op in ops.values():
        hit=[fields[p] for p in op["places"] if p in fields and fields[p]["name"] in names]
        if op["op"]!="store" or not hit:continue
        key=aspan(op["span"])
        need(key in roster and key not in seen,"different one-to-one exact source cache assignment extent")
        seen.add(key)
        name,ordinal,lhs,rhs,word=roster[key];field=hit[0]
        need(len(hit)==1 and len(op["places"])==len(op["inputs"])==1 and field["direct_receiver"] and field["name"]==name and
            field["ordinal"]==ordinal and aspan(field["source_span"])==lhs and aspan(places[field["place"]]["span"])==lhs,
            "different exact original cache left-hand selector extent")
        value=op["inputs"][0];producer=producers[value]
        need(producer["results"]==[value] and values[value]["type"]==field["go_type"] and aspan(producer["span"])==rhs and
            producer["block"]==op["block"] and producer["index"]<op["index"],
            "different exact cache RHS sampled producer span or order")
        rows.append({"assignment":list(key),"lhs":list(lhs),"rhs":list(rhs),"rhs_source":word,"field":name,
            "ordinal":ordinal,"block":op["block"],"instruction":op["index"],"place":field["place"],"value":value,"producer":producer["index"]})
    need(seen==set(roster) and len(rows)==16,"missing exact actual original cache assignment store")
    return sorted(rows,key=lambda r:r["assignment"])

def verify_copied_cache_controls(ir,roster,rows):
    def refused(candidate,wanted):
        try:verify_cache_store_receipt(candidate,roster)
        except ValueError as error:
            need(str(error)==wanted,"copied cache control refused at an unexpected boundary")
        else:raise ValueError("copied cache source/producer substitution retained receipt authority")
    first,second=[r for r in rows if r["field"]=="leafColPrefixMetaValid"]
    changed=copy.deepcopy(ir)
    first_op=next(x for x in changed["instruction_rows"] if (x["block"],x["index"])==(first["block"],first["instruction"]))
    second_op=next(x for x in changed["instruction_rows"] if (x["block"],x["index"])==(second["block"],second["instruction"]))
    first_field=next(x for x in changed["fields"] if x["place"]==first["place"])
    second_field=next(x for x in changed["fields"] if x["place"]==second["place"])
    second_place=next(x for x in changed["place_rows"] if x["id"]==second["place"])
    second_op["span"]=copy.deepcopy(first_op["span"]);second_field["source_span"]=copy.deepcopy(first_field["source_span"])
    second_place["span"]=copy.deepcopy(first_field["source_span"])
    refused(changed,"different one-to-one exact source cache assignment extent")
    first=next(r for r in rows if r["field"]=="leafColPrefixValDirStart")
    second=next(r for r in rows if r["field"]=="leafColPrefixKeysBlobBase")
    changed=copy.deepcopy(ir)
    first_value=next(x for x in changed["value_rows"] if x["id"]==first["value"])
    second_value=next(x for x in changed["value_rows"] if x["id"]==second["value"])
    need(first_value["type"]==second_value["type"] and first["block"]==second["block"] and first["producer"]<second["instruction"] and
        first["value"]!=second["value"] and first["rhs"]!=second["rhs"],"missing independent available same-typed copied producer control")
    second_op=next(x for x in changed["instruction_rows"] if (x["block"],x["index"])==(second["block"],second["instruction"]))
    second_op["inputs"]=[first["value"]]
    refused(changed,"different exact cache RHS sampled producer span or order")
    need(verify_cache_store_receipt(ir,roster)==rows,"different restored exact cache store receipt")

def structural_receipt(archive,roster):
    data=read_archive(archive,STRUCTURAL_ARTIFACT)
    result=json.loads(data["RESULT.json"]);diag=json.loads(data["diagnostics.json"])
    need(sha(data["RESULT.json"])==STRUCTURAL_RESULT_SHA and sha(data["diagnostics.json"])==STRUCTURAL_DIAGNOSTICS_SHA and
        result["diagnostics_sha256"]==STRUCTURAL_DIAGNOSTICS_SHA and result["outcome"]=="original_node_prefix_meta_private_root_ir_checked" and
        result["local_status"]=="local_ir_checked" and result["native_original_executed"] is False and
        result["rust_application_built_or_executed"] is False,"different previously qualified structural metadata witness")
    command=result["compiler"]
    need(data["translate.stdout"]==b"" and json.loads(data["translate.stderr"])==result["first_reject"] and command["status"]==2 and
        command["stdout_sha256"]==sha(data["translate.stdout"]) and command["stderr_sha256"]==sha(data["translate.stderr"]) and
        command["stdout_bytes"]==len(data["translate.stdout"]) and command["stderr_bytes"]==len(data["translate.stderr"]),
        "different actual structural source command streams")
    ir=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    need(ir["root"]==ROOT and ir["status"]=="local_ir_checked" and not ir.get("fragment"),"different actual structural-only original root")
    rows=verify_cache_store_receipt(ir,roster);verify_copied_cache_controls(ir,roster,rows)
    return {"head":STRUCTURAL_HEAD,"artifact":STRUCTURAL_ARTIFACT,"member_pins":{k:pin(v) for k,v in sorted(data.items())},
        "exact_stores":len(rows),"copied_span_and_same_type_producer_refused":True},rows

def observe(archive,structural,source):
    roster=source_assignment_roster(source)
    structural,structural_rows=structural_receipt(structural,roster)
    data=read_archive(archive,ARTIFACT);result=json.loads(data["RESULT.json"])
    need(sha(data["RESULT.json"])==RESULT_SHA and sha(data["diagnostics.json"])==DIAGNOSTICS_SHA and
        result["diagnostics_sha256"]==DIAGNOSTICS_SHA and result["outcome"]=="probe_integrity_or_operation_failure" and
        result["first_reason"]=="different exact original Node projected record roster" and result["local_status"]=="local_ir_checked" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False,
        "different measured original verifier refusal")
    command=result["compiler"]
    need(data["translate.stdout"]==b"" and json.loads(data["translate.stderr"])==result["first_reject"] and result["first_reject"]["code"]=="typed-ir-source" and
        command["status"]==2 and command["stdout_sha256"]==sha(data["translate.stdout"]) and command["stderr_sha256"]==sha(data["translate.stderr"]) and
        command["stdout_bytes"]==len(data["translate.stdout"]) and command["stderr_bytes"]==len(data["translate.stderr"]),
        "different original compiler report-only command streams")
    diag=json.loads(data["diagnostics.json"]);focus=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]
    ir=focus["root_cut_local_ir"];frag=ir["fragment"]
    need(focus["root"]==ROOT and ir["root"]==ROOT and ir["status"]=="local_ir_checked" and
        (ir["blocks"],ir["instructions"],ir["values"],ir["places"],ir["type_rows"])==(22,144,105,104,23) and
        not ir["startup_expanded"] and not ir["emission_authority"] and not ir["provider_authority"] and
        frag["root"]==ROOT and frag["status"]=="fragment_rendered" and frag["full_root_control"] is True and
        frag["error_nilness_only"] is True and frag["full_go_layout"] is False and
        frag["cut_implementation_authority"] is False and frag["application_authority"] is False,
        "different actual retained private metadata source emission")
    for key,digest in (("rust_fragment","rust_sha256"),("rust_types","rust_types_sha256"),("cut_trait_rust","cut_trait_sha256")):
        need(0<len(frag[key].encode())<=128<<10 and sha(frag[key].encode())==frag[digest],"different exact actual emitted bytes")
    records=frag["records"];need(isinstance(records,list) and 0<len(records)<=64,"different bounded actual generated record row count")
    rebuilt=[];ids=set();names=set()
    for row in records:
        need(type(row["type_id"]) is int and row["type_id"]>0 and row["type_id"] not in ids and
            re.fullmatch(r"Record_[0-9]+",row["rust_name"]) and row["rust_name"] not in names and
            row["disposition"] in ("root_field_projection","complete_checked_data_record","opaque_cut_only") and
            isinstance(row["fields"],list) and len(row["fields"])<=128 and [x["ordinal"] for x in row["fields"]]==list(range(len(row["fields"]))),
            "different actual generated record row shape")
        ids.add(row["type_id"]);names.add(row["rust_name"])
        fields=[]
        for x in row["fields"]:
            need(x["disposition"] in ("root_projected","complete_checked_data","omitted_nonobserved"),"different actual field disposition")
            if x["disposition"]=="omitted_nonobserved":
                need(not x.get("rust_type") and not x.get("rust_name"),"unobserved actual field acquired representation")
            else:
                need(x.get("rust_name") and x.get("rust_type"),"missing actual retained field ABI")
                fields.append("    pub "+x["rust_name"]+": "+x["rust_type"]+",\n")
        one="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+row["rust_name"]+" {\n"+"".join(fields)+"}\n"
        need(sha(one.encode())==row["rust_sha256"],"different actual reconstructed generated record declaration")
        rebuilt.append(one+"\n")
    need("".join(rebuilt)==frag["rust_types"],"different actual complete reconstructed type module")
    need(len(frag["writes"])==16 and len(frag["cuts"])==3 and len(frag["error_read_cuts"])==1 and frag["error_read_cuts"][0]["calls"]==2 and
        len(frag["unnamed_error_result"]["returns"])==5,"different actual already checked metadata source shape")
    rows=verify_cache_store_receipt(ir,roster);verify_copied_cache_controls(ir,roster,rows)
    compact={"prior_head":HEAD,"structural_artifact_receipt":structural,"source_leaf_pin":LEAF_PIN,"exact_emitted_artifact_stores":len(rows),"copied_span_and_same_type_producer_refused":True,"artifact":ARTIFACT,"member_pins":{k:pin(v) for k,v in sorted(data.items())},
        "prior_verifier_first_reason":result["first_reason"],"actual_fragment_status":frag["status"],"actual_record_count":len(records),
        "receiver":frag["receiver"],"params":frag.get("params",[]),"results":frag["results"],"rust_symbol":frag["rust_symbol"],
        "rust_pin":pin(frag["rust_fragment"].encode()),"types_pin":pin(frag["rust_types"].encode()),"trait_pin":pin(frag["cut_trait_rust"].encode()),
        "actual_record_module_reconstructed":True,"actual_field_source_count":len(ir["fields"]),
        "native_rust_compiler_executed":False,"application_startup_error_identity_authority":False}
    print("RG_META_EMITTED_RECORD_MEASUREMENT "+json.dumps(compact,sort_keys=True,separators=(",",":")),flush=True)
    for label,store_rows in (("structural",structural_rows),("emitted",rows)):
        for index,row in enumerate(store_rows):
            print("RG_META_EXACT_CACHE_STORE "+json.dumps({"artifact_role":label,"index":index,"count":len(store_rows),"store":row},sort_keys=True,separators=(",",":")),flush=True)
    for index,row in enumerate(records):
        raw=json.dumps({"index":index,"count":len(records),"record":row},sort_keys=True,separators=(",",":"))
        need(len(raw.encode())<=24000,"different bounded actual record measurement line")
        print("RG_META_EMITTED_RECORD_ROW "+raw,flush=True)
    for index,row in enumerate(ir["fields"]):
        print("RG_META_EMITTED_FIELD_ROW "+json.dumps({"index":index,"count":len(ir["fields"]),"field":row},sort_keys=True,separators=(",",":")),flush=True)
if __name__=="__main__":
    p=argparse.ArgumentParser();p.add_argument("--archive",type=Path,required=True);p.add_argument("--structural",type=Path,required=True);p.add_argument("--source",type=Path,required=True);a=p.parse_args();observe(a.archive,a.structural,a.source)
