#!/usr/bin/env python3
"""Actual original Writer.prepareLeafSummaryTrailer immediate checked source cuts only.
No writer invocation, crypto or resource provider, local IR or generated code.
The retained prior encoder runtime is independent evidence, not replayed.
"""
import copy
import hashlib
from pathlib import Path
import runpy
import sys

ROOT_PIN={
  "id": "go.method/v1:treedb.dev/internal/valuelog#Writer.prepareLeafSummaryTrailer",
  "go_file": "internal/valuelog/writer.go",
  "go_file_blob": "5eca591bef595c7b51cc036c4098090637f4f90e",
  "go_file_bytes": 111030,
  "go_sha256": "685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109",
  "go_start": 10616,
  "go_end": 11500,
  "decl_blob": "580d945b06c0ba617d269b11c04a51f06dd52644",
  "declaration_sha256": "62beecf573aec20155683a77b93681f4f24bc86976f067cbf5b87b76fb1db79e",
  "body_sha256": "33053515bc648359a8a7d292930090c2d2f77948a9e2b4124884b00d8eaaec47",
  "go_signature": "func(records []treedb.dev/internal/valuelog.Record, start int64, baseBodyLen int) (trailer []byte, ok bool, err error)"
}
ROOT=ROOT_PIN["id"]
OWNER="treedb.dev/internal/valuelog"
CUTS={
  "go.method/v1:treedb.dev/internal/valuelog#Writer.allowsCompactLeafLogPayload": {
    "go_file": "internal/valuelog/writer.go",
    "go_file_blob": "5eca591bef595c7b51cc036c4098090637f4f90e",
    "go_sha256": "685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109",
    "go_start": 9770,
    "go_end": 9930,
    "declaration_sha256": "19b52f5670a77eec38df3ff361d71701dd8686a031eecdc4d95f70d0baafc3fe",
    "body_sha256": "75c4ae3d855040dbc327d4609ddaefe36525678bfec090df49d5d730787aeb6f",
    "go_signature": "func() bool",
    "role": "method"
  },
  "go.func/v1:treedb.dev/internal/valuelog#encodeLeafValuePtrSummaryTo": {
    "go_file": "internal/valuelog/vptr_summary.go",
    "go_file_blob": "0b2720966b72bc39300b9f573d246348a455c1a4",
    "go_sha256": "912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04",
    "go_start": 5501,
    "go_end": 8316,
    "declaration_sha256": "862f44a403f29e7d925bccf46056e1cba68bbf575f7f412d3cefa25a32e2b9c2",
    "body_sha256": "1db68922cf0fe2c7db0dbc51da1ef29fbd9e9f57567da6d15457b85207317c1a",
    "go_signature": "func(dst []byte, records []treedb.dev/internal/valuelog.Record) ([]byte, bool)",
    "role": "function"
  },
  "go.method/v1:treedb.dev/internal/valuelog#Writer.sealSummaryAt": {
    "go_file": "internal/valuelog/writer.go",
    "go_file_blob": "5eca591bef595c7b51cc036c4098090637f4f90e",
    "go_sha256": "685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109",
    "go_start": 10267,
    "go_end": 10614,
    "declaration_sha256": "d41591c420844f255bafd776457c5ca0dcc88633a40e9c5d61b182daf6c26783",
    "body_sha256": "3b41971f3b62ed7f2b64054e6056ba19818b7308357ba53d89f3e70f332aa320",
    "go_signature": "func(summary []byte, frameOffset uint64) ([]byte, error)",
    "role": "method"
  },
  "go.func/v1:treedb.dev/internal/valuelog#recordSizeExceedsMax": {
    "go_file": "internal/valuelog/writer.go",
    "go_file_blob": "5eca591bef595c7b51cc036c4098090637f4f90e",
    "go_sha256": "685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109",
    "go_start": 3148,
    "go_end": 3340,
    "declaration_sha256": "d8682f1a09c4ff04eda3e4ec5f8f0ca382185320e19f31701e5804f5f2b9fbab",
    "body_sha256": "8726e53122ed1570ce9f172db7b3ef33cedb4c2b4b011832840d449cf32c29f6",
    "go_signature": "func(valueLen uint32) bool",
    "role": "function"
  }
}
EXPECTED=[
    (10751, 10782, b"w.allowsCompactLeafLogPayload()", "Writer.allowsCompactLeafLogPayload"),
    (10833, 10891, b"encodeLeafValuePtrSummaryTo(w.summaryScratch[:0], records)", "encodeLeafValuePtrSummaryTo"),
    (11020, 11055, b"w.sealSummaryAt(raw, uint64(start))", "Writer.sealSummaryAt"),
    (11041, 11054, b"uint64(start)", "uint64"),
    (11117, 11129, b"len(trailer)", "len"),
    (11205, 11220, b"int(^uint32(0))", "int"),
    (11210, 11219, b"uint32(0)", "uint32"),
    (11321, 11346, b"int64(HeaderSize+bodyLen)", "int64"),
    (11404, 11441, b"recordSizeExceedsMax(uint32(bodyLen))", "recordSizeExceedsMax"),
    (11425, 11440, b"uint32(bodyLen)", "uint32"),
]
COMMAND="cmd/rg-writer-summary-trailer-root-cut-probe/main.go"
COMMAND_BYTES=b"""package main
import "treedb.dev/internal/valuelog"
func main() {
    var w *valuelog.Writer
    _, _, _ = valuelog.RGWriterSummaryTrailerSourceProbe(w, nil, 0, 0)
}
"""
WRAPPER="internal/valuelog/rg_writer_summary_trailer_source_probe.go"
WRAPPER_BYTES=b"""package valuelog
func RGWriterSummaryTrailerSourceProbe(w *Writer, records []Record, start int64, bodyLen int)([]byte,bool,error) {
    return w.prepareLeafSummaryTrailer(records,start,bodyLen)
}
"""
def checked_focus(ns,checked,receipt,source,pins):
    need,sha,under=ns["need"],ns["sha"],ns["under"]
    rows=checked["packages"]
    root=ns["checked_original_declaration"](rows,receipt)
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ROOT and not focus.get("local_body_requested") and not focus.get("local_body") and
         focus.get("root_cuts_only") is True and not focus.get("root_cut_local_ir_requested") and not focus.get("root_cut_fragment_requested") and
         not focus.get("root_cut_local_ir") and not focus.get("root_fragment") and not focus.get("root_observation") and
         focus.get("complete_direct_static_census") is False and type(focus.get("complete_root_cut_census",False)) is bool,
         "different exact Writer immediate checked source-only scope")
    bodies,sites,cuts=focus.get("bodies"),focus.get("sites"),focus.get("cut_declarations",[])
    need(isinstance(bodies,list) and isinstance(sites,list) and isinstance(cuts,list) and len(bodies)<=1 and len(sites)<=128 and len(cuts)<=len(sites),"different bounded Writer source roster")
    for key,limit in (("indexed_owners",32),("indexed_declarations",4096),("visited_nodes",100000)):
        need(type(focus.get(key)) is int and 0<=focus[key]<=limit,"different bounded actual source work")
    if not focus.get("complete_root_cut_census",False):
        need(focus.get("status") in ("incomplete","root_unavailable") and isinstance(focus.get("failure"),str) and focus["failure"] and not bodies and not sites and not cuts,"incomplete Writer source presented as graph")
        return {"complete":False,"status":focus["status"],"reason":focus["failure"],"root_independently_source_checked":root is not None}
    need(root is not None and focus.get("status")=="complete_root_cut_census" and not focus.get("failure") and bodies==[root],"different exact independently checked Writer method")
    owners=[row for row in rows if row.get("package")==OWNER]
    need(len(owners)==1 and owners[0].get("status")=="source_typechecked","different actual checked Writer source owner")
    declarations=owners[0].get("declarations",[])
    local={}
    def physical_row(row):
        path=row.get("go_file")
        need(path in pins and pins[path]==row.get("go_sha256"),"different exact selected original declaration source pin")
        if path not in local:
            raw=under(source,path).read_bytes()
            need(len(raw)<=2*1024*1024 and sha(raw)==pins[path],"different exact checked original source bytes")
            local[path]=raw
        return local[path]
    root_raw=physical_row(root)
    need(len(root_raw)==ROOT_PIN["go_file_bytes"] and ns["git_blob"](root_raw)==ROOT_PIN["go_file_blob"] and
         sha(root_raw[ROOT_PIN["go_start"]:ROOT_PIN["go_end"]])==ROOT_PIN["declaration_sha256"],"different actual pinned original Writer declaration")
    cutmap={}
    for cut in cuts:
        key=cut.get("id");wanted=CUTS.get(key)
        need(wanted is not None and all(cut.get(k)==v for k,v in wanted.items() if k!="go_file_blob") and cut.get("generic") is False,
             "different independently pinned original Writer cut declaration/signature")
        matched=[row for row in declarations if row.get("id")==key]
        need(key not in cutmap and matched==[cut] and cut.get("status")=="source_checked_unprobed",
             "different containing source-typechecked Writer direct cut owner")
        raw=physical_row(cut);a,b=cut["go_start"],cut["go_end"]
        need(0<=a<b<=len(raw) and ns["git_blob"](raw)==wanted["go_file_blob"] and sha(raw[a:b])==cut["declaration_sha256"],"different physical checked Writer cut bytes")
        cutmap[key]=cut
    need(list(cutmap)==sorted(CUTS) and len(cutmap)==4,"different complete Writer direct cut declarations")
    need(len(sites)==len(EXPECTED)==10 and [x["site"]["go_start"] for x in sites]==[x[0] for x in EXPECTED],"different exact ordered Writer source call roster")
    counts={};used=set()
    def bump(k):counts[k]=counts.get(k,0)+1
    def empty_selection(site):
        return not site.get("receiver") and not site.get("selection") and site.get("selection_indirect",False) is False
    for item,(a,b,raw,callee) in zip(sites,EXPECTED):
        site=item["site"];boundary=item.get("boundary","");target=site.get("target","")
        need(site.get("owner")==ROOT and site.get("go_file")==root["go_file"] and site.get("go_sha256")==root["go_sha256"] and
             site.get("go_start")==a and site.get("go_end")==b and root_raw[a:b]==raw and site.get("call_sha256")==sha(raw) and
             not site.get("generic") and not site.get("closure_depth") and site.get("invocation")=="call","different exact checked Writer call source span")
        key=("go.method/v1:" if callee.startswith("Writer.") else "go.func/v1:")+OWNER+"#"+callee
        if key in CUTS:
            method=callee.startswith("Writer.")
            need(site.get("kind")==("direct_method" if method else "direct_function") and boundary=="explicit_root_cut" and
                 target==key and key in cutmap and key not in used and site.get("target_package")==OWNER and
                 site.get("target_name")==callee.rsplit(".",1)[-1],"different exact checked Writer direct cut site")
            used.add(key);bump("direct_method" if method else "direct_function")
            if method:
                sel=site.get("selection")
                need(site.get("receiver")=="*"+OWNER+".Writer" and isinstance(sel,list) and len(sel)==1 and
                     type(sel[0]) is int and 0<=sel[0]<=256 and site.get("selection_indirect",False) is True,
                     "different exact checked Writer receiver selection")
            else:need(empty_selection(site),"unexpected Writer direct function receiver")
        elif callee=="len":
            need(site.get("kind")=="builtin" and not target and not boundary and not site.get("target_package") and
                 site.get("target_name")==callee and empty_selection(site),"different exact original Writer builtin")
            bump("builtin")
        else:
            need(callee in ("uint64","int","uint32","int64") and site.get("kind")=="conversion" and not target and not boundary and
                 not site.get("target_package") and not site.get("target_name") and empty_selection(site),
                 "different exact original Writer checked conversion")
            bump("conversion")
    need(used==set(CUTS) and counts=={"direct_method":2,"direct_function":2,"builtin":1,"conversion":5},"different complete checked Writer source census")
    decl=root_raw[ROOT_PIN["go_start"]:ROOT_PIN["go_end"]]
    need(decl.count(b"limits.MaxRecordSize")==2,"different original imported mutable global source sites")
    global_path="internal/limits/record.go";global_blob="51f965e9503150fe31b04cb8e8e4d06fe6529fd1"
    global_sha="6e6a3b0c1e4b2885a148ec532bd1337bfe635e5e95a325ec274b36fc65103dcd"
    global_raw=under(source,global_path).read_bytes()
    need(len(global_raw)==155 and pins.get(global_path)==global_sha and sha(global_raw)==global_sha and
         ns["git_blob"](global_raw)==global_blob and b"var MaxRecordSize int64 = 64 * 1024 * 1024" in global_raw,
         "different exact imported mutable scalar declaration source")
    return {"complete":True,"status":focus["status"],"root":ROOT,"root_signature":root["go_signature"],
            "root_independently_source_checked":True,"sites":len(sites),"source_call_kinds":counts,"direct_cut_declarations":cuts,
            "root_calls":sites,"imported_mutable_global_source_reads":2,"imported_mutable_global_source":{"file":global_path,"git_blob":global_blob,"sha256":global_sha,"go_type":"int64"},"global_read_ir_proved":False,
            "encryption_provider_authority":False,"writer_resource_authority":False,"transitive_graph_complete":False,
            "local_ir_authority":False,"provider_authority":False,"emission_authority":False,"startup_authority":False,"execution_authority":False}
def verified_focus(ns,checked,receipt,source,pins):
    actual=checked_focus(ns,checked,receipt,source,pins)
    if not actual["complete"]:return actual
    need,ProbeError=ns["need"],ns["ProbeError"]
    def refused(label,mutate,reason):
        forged=copy.deepcopy(checked);mutate(forged)
        try:checked_focus(ns,forged,receipt,source,pins)
        except ProbeError as e:need(str(e)==reason,"different Writer source control refusal: "+label+" "+str(e));return True
        raise ProbeError("counterfeit Writer source receipt accepted: "+label)
    def reorder(x):
        rows=x["focused_source_calls"]["sites"];rows[0],rows[1]=rows[1],rows[0]
    def receiver(x):
        x["focused_source_calls"]["sites"][0]["site"]["receiver"]="*"+OWNER+".File"
    def both_signature(x):
        c=x["focused_source_calls"]["cut_declarations"][0];c["go_signature"]="func()"
        owner=next(r for r in x["packages"] if r.get("package")==OWNER)
        next(r for r in owner["declarations"] if r["id"]==c["id"])["go_signature"]="func()"
    def owner(x):
        c=x["focused_source_calls"]["cut_declarations"][0];old=next(r for r in x["packages"] if r.get("package")==OWNER)
        new=next(r for r in x["packages"] if r.get("package")!=OWNER and r.get("status")=="source_typechecked")
        row=next(r for r in old["declarations"] if r["id"]==c["id"]);old["declarations"].remove(row);new["declarations"].append(row)
    actual["receipt_controls"]={
        "ordered_sites":refused("ordered direct sites",reorder,"different exact ordered Writer source call roster"),
        "wrong_method_receiver":refused("wrong original checked method receiver",receiver,"different exact checked Writer receiver selection"),
        "both_forged_signatures":refused("both forged signature copies",both_signature,"different independently pinned original Writer cut declaration/signature"),
        "different_containing_owner":refused("different actual containing source owner",owner,"different containing source-typechecked Writer direct cut owner")}
    return actual
def main():
    helper=Path(__file__).resolve(strict=True).with_name("retained-root-cut-source-census-support.py")
    raw=helper.read_bytes()
    if hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()!="6b6f8daf82638cc91c63db15a8b07b2957ff3c44":raise RuntimeError("different exact shared checked source support")
    support=runpy.run_path(str(helper),run_name="retained_root_cut_support")
    return support["run_source_census"]({"root_id":ROOT,"root_role":"method","root_signature":ROOT_PIN["go_signature"],
        "root_file":ROOT_PIN["go_file"],"root_file_blob":ROOT_PIN["go_file_blob"],"root_file_bytes":ROOT_PIN["go_file_bytes"],
        "decl_start":ROOT_PIN["go_start"],"decl_end":ROOT_PIN["go_end"],"decl_sha256":ROOT_PIN["declaration_sha256"],
        "body_sha256":ROOT_PIN["body_sha256"],"decl_blob":ROOT_PIN["decl_blob"],"command":COMMAND,"command_bytes":COMMAND_BYTES,
        "wrapper":WRAPPER,"wrapper_bytes":WRAPPER_BYTES,"sites":[row[:3] for row in EXPECTED],"cuts":CUTS,"stock_source_pins":{},
        "outcome_prefix":"original_writer_summary_trailer","compiler_parent":"43c676429994a953bab7f89a263c536d1a90023f","observe_root":False,"emit_root":False,
        "report_schema":"rg-original-writer-summary-trailer-root-cut/v1"},verified_focus)
if __name__=="__main__":sys.exit(main())
