#!/usr/bin/env python3
"""Exact original split/strip immediate checked source cut, without IR or emission."""
import copy
import runpy
import sys
from pathlib import Path

# Exact root-specific matcher for the split source census.
ORIGINAL_ID = "go.func/v1:treedb.dev/internal/valuelog#splitFrameSummaryTrailer"
ORIGINAL_SIGNATURE = "func(body []byte, prefixLen int, flags byte) (framePayload []byte, summaryEnvelope []byte, err error)"
OWNER = "treedb.dev/internal/valuelog"
ORIGINAL = "internal/valuelog/vptr_summary.go"
DECL_START, DECL_END = 4528, 4792
DECL_BLOB = "32bc019dc8829ad492ceb903cf6b8bddcef83869"
DECL_SHA = "e09c45265207de2ec7be85eeaf2a954e2f3e5c2b6bb75093dadd7f1d504a5b6b"
BODY_SHA = "25092442a5eb7fe233d99fdaadaaad1ba9a92ad6fa4b3a9875dd4baec42bcc2a"
COMMAND = "cmd/rg-valuelog-summary-split-root-cut-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/valuelog"

func main() {
    _, _, _ = valuelog.RGValuePtrSummarySplitRootCutProbe(nil, 0, 0)
}
"""
WRAPPER = "internal/valuelog/rg_value_ptr_summary_split_root_cut_probe.go"
WRAPPER_BYTES = b"""package valuelog

func RGValuePtrSummarySplitRootCutProbe(body []byte, prefixLen int, flags byte) ([]byte, []byte, error) {
    return splitFrameSummaryTrailer(body, prefixLen, flags)
}
"""
ADDITIONS = {COMMAND: COMMAND_BYTES, WRAPPER: WRAPPER_BYTES}
STATUS = b"?? "+COMMAND.encode()+b"\n?? "+WRAPPER.encode()+b"\n"
SITES = [(4683,4692,b"len(body)"),(4736,4790,b"stripFrameSummaryTrailerBytes(body[prefixLen:], flags)")]
STRIP_ID = "go.func/v1:treedb.dev/internal/valuelog#stripFrameSummaryTrailerBytes"
CUTS = {STRIP_ID: {
    "go_file": ORIGINAL,
    "go_file_blob": "0b2720966b72bc39300b9f573d246348a455c1a4",
    "go_sha256": "912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04",
    "go_start": 3683, "go_end": 4403,
    "declaration_sha256": "196b2dbbe60804d53a284a1fb1522e66beb05dbb99f9a41bf7e29ac054619804",
    "body_sha256": "fc10c9b1634124e526c1e0baa19d453bf8efddedf410a51f4a47e09ed45641ab",
    "go_signature": "func(afterPrefix []byte, flags byte) (framePayload []byte, summaryEnvelope []byte, err error)",
    "role": "function",
}}
STOCK_SOURCE_PINS = {}

def checked_focus(ns,checked, receipt, source, local_pins):
    need=ns["need"];sha=ns["sha"];git_blob=ns["git_blob"];under=ns["under"]
    root=ns["checked_original_declaration"](checked["packages"],receipt)
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ORIGINAL_ID and not focus.get("local_body_requested") and not focus.get("local_body") and
         focus.get("root_cuts_only") is True and focus.get("complete_direct_static_census") is False and
         isinstance(focus.get("complete_root_cut_census",False),bool),"different exact source-only immediate split focus")
    bodies,sites,cuts=focus.get("bodies"),focus.get("sites"),focus.get("cut_declarations",[])
    need(isinstance(bodies,list) and isinstance(sites,list) and isinstance(cuts,list) and len(bodies)<=1 and len(sites)<=2048 and len(cuts)<=len(sites),
         "invalid bounded actual focus rows")
    for key,limit in (("indexed_owners",32),("indexed_declarations",4096),("visited_nodes",100000)):
        need(type(focus.get(key)) is int and 0<=focus[key]<=limit,"invalid actual focus budget: "+key)
    if not focus.get("complete_root_cut_census",False):
        need(focus.get("status") in ("incomplete","root_unavailable") and isinstance(focus.get("failure"),str) and
             focus["failure"] and not bodies and not sites and not cuts,"incomplete focus presented as graph")
        return {"complete":False,"status":focus["status"],"reason":focus["failure"],
                "root_independently_source_checked":root is not None,"indexed_owners":focus["indexed_owners"],
                "indexed_declarations":focus["indexed_declarations"],"visited_nodes":focus["visited_nodes"]}
    need(root is not None and focus.get("status")=="complete_root_cut_census" and not focus.get("failure") and
         bodies==[root] and len(sites)==2 and len(cuts)==1,"different exact complete split root focus")
    rows=[row for pkg in checked["packages"] for row in pkg.get("declarations",[]) if row.get("id")==STRIP_ID]
    cut=cuts[0]; expected=CUTS[STRIP_ID]
    need(rows==[cut] and cut.get("id")==STRIP_ID and
         all(cut.get(key)==value for key,value in expected.items() if key!="go_file_blob") and
         cut.get("status")=="source_checked_unprobed" and cut.get("generic") is False,
         "different exact independently pinned checked split direct cut declaration/signature")
    need(local_pins.get(ORIGINAL)==receipt["go_sha256"]==expected["go_sha256"],"different selected local split/strip pin")
    raw=under(source,ORIGINAL).read_bytes()
    need(len(raw)==17624 and git_blob(raw)==expected["go_file_blob"] and sha(raw)==receipt["go_sha256"],
         "different selected local split/strip bytes")
    for body in (root,cut):
        start,end=body["go_start"],body["go_end"];decl=raw[start:end]
        need(body["go_file"]==ORIGINAL and body["go_sha256"]==sha(raw) and sha(decl)==body["declaration_sha256"] and
             sha(decl[decl.index(b"{"):])==body["body_sha256"],"different actual selected split/strip declaration/body")
    for index,(start,end,data) in enumerate(SITES):
        item=sites[index];site=item.get("site",{})
        need(site.get("owner")==ORIGINAL_ID and site.get("go_file")==ORIGINAL and site.get("go_sha256")==sha(raw) and
             site.get("go_start")==start and site.get("go_end")==end and raw[start:end]==data and
             site.get("call_sha256")==sha(data),"different exact ordered original split checked call")
        need(site.get("invocation")=="call" and not site.get("closure_depth") and not site.get("generic") and
             not site.get("selection") and not site.get("receiver") and not site.get("selection_indirect"),
             "different ordinary receiverless split call geometry")
        if index==0:
            need(site.get("kind")=="builtin" and site.get("target_name")=="len" and not site.get("target_package") and
                 not site.get("target") and not item.get("boundary"),"different exact split len builtin")
        else:
            need(site.get("kind")=="direct_function" and site.get("target_name")=="stripFrameSummaryTrailerBytes" and
                 site.get("target_package")==OWNER and site.get("target")==STRIP_ID and item.get("boundary")=="explicit_root_cut",
                 "different exact split same-owner direct source cut")
    return {"complete":True,"status":focus["status"],"root":ORIGINAL_ID,"bodies":1,"sites":2,
            "boundaries":{"explicit_root_cut":1},"direct_counts":{"stripFrameSummaryTrailerBytes":1},
            "opaque_counts":{},"builtin_counts":{"len":1},"conversion_count":0,"root_signature":root["go_signature"],
            "root_calls":sites,"cut_declarations":cuts,"root_independently_source_checked":True,
            "transitive_graph_complete":False,"local_ir_authority":False,"emission_authority":False,"startup_authority":False}

def verified_focus(ns,checked,receipt,source,local_pins):
    need=ns["need"];ProbeError=ns["ProbeError"]
    actual=checked_focus(ns,checked,receipt,source,local_pins)
    if not actual["complete"]:return actual
    base=checked["focused_source_calls"]
    def refused(mutate,why):
        focus=copy.deepcopy(base);mutate(focus)
        try:checked_focus(ns,dict(checked,focused_source_calls=focus),receipt,source,local_pins)
        except ProbeError as exc:
            need(str(exc)==why,"different actual split receipt control boundary: "+str(exc));return True
        raise ProbeError("incorrect split source receipt accepted")
    def swap(f):f["sites"][0],f["sites"][1]=f["sites"][1],f["sites"][0]
    def rename(f):f["sites"][1]["site"]["target"]="go.func/v1:treedb.dev/internal/valuelog#other"
    def cut_sig(f):f["cut_declarations"][0]["go_signature"]="func(afterPrefix []byte, flags uint16) ([]byte,[]byte,error)"
    def role(f):f["sites"][0]["site"]["kind"]="conversion"
    def local(f):f["local_body_requested"]=True
    actual["receipt_controls"]={
        "ordered_sites":refused(swap,"different exact ordered original split checked call"),
        "direct_target":refused(rename,"different exact split same-owner direct source cut"),
        "direct_cut_signature":refused(cut_sig,"different exact independently pinned checked split direct cut declaration/signature"),
        "len_builtin":refused(role,"different exact split len builtin"),
        "no_local_ir":refused(local,"different exact source-only immediate split focus"),
    }
    return actual

if __name__=="__main__":
    support=Path(__file__).resolve(strict=True).with_name("retained-root-cut-source-census-support.py")
    ns=runpy.run_path(str(support))
    sys.exit(ns["run_source_census"]({
        "root_id":ORIGINAL_ID,"root_role":"function","root_signature":ORIGINAL_SIGNATURE,
        "decl_start":DECL_START,"decl_end":DECL_END,"decl_sha256":DECL_SHA,"body_sha256":BODY_SHA,"decl_blob":DECL_BLOB,
        "command":COMMAND,"command_bytes":COMMAND_BYTES,"wrapper":WRAPPER,"wrapper_bytes":WRAPPER_BYTES,
        "sites":SITES,"cuts":CUTS,"stock_source_pins":STOCK_SOURCE_PINS,
        "outcome_prefix":"original_summary_split","compiler_parent":"9cca7e2ed1d54b735a1263b77f2d6e4a07e38326",
    },verified_focus))
