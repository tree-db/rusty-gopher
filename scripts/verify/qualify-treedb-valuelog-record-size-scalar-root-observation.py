#!/usr/bin/env python3
"""Observe unchanged original receiverless scalar root with zero direct cuts.
Existing explicit nonemitting diagnostic route only; a refusal is recorded,
not bypassed. The independently checked source roster grants no execution.
"""
import copy
import hashlib
from pathlib import Path
import runpy
import sys

ROOT="go.func/v1:treedb.dev/internal/valuelog#recordSizeExceedsMax"
OWNER="treedb.dev/internal/valuelog"
ROOT_FILE="internal/valuelog/writer.go"
ROOT_GO_SHA="685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109"
ROOT_GO_BLOB="5eca591bef595c7b51cc036c4098090637f4f90e"
DECL_SHA="d8682f1a09c4ff04eda3e4ec5f8f0ca382185320e19f31701e5804f5f2b9fbab"
SIG="func(valueLen uint32) bool"
SITES=[(3262,3279,b"int64(HeaderSize)"),(3282,3297,b"int64(valueLen)")]
COMMAND="cmd/rg-record-size-scalar-root-observation/main.go"
COMMAND_BYTES=b"""package main
import "treedb.dev/internal/valuelog"
func main(){_ = valuelog.RGRecordSizeScalarSourceProbe(0)}
"""
WRAPPER="internal/valuelog/rg_record_size_scalar_source_probe.go"
WRAPPER_BYTES=b"""package valuelog
func RGRecordSizeScalarSourceProbe(valueLen uint32) bool{return recordSizeExceedsMax(valueLen)}
"""
def checked_focus(ns,checked,receipt,source,pins):
    need,sha,under=ns["need"],ns["sha"],ns["under"]
    owners=[row for row in checked["packages"] if row.get("package")==OWNER]
    need(len(owners)==1 and owners[0].get("status")=="source_typechecked","different checked scalar root owner")
    root=ns["checked_original_declaration"](checked["packages"],receipt)
    need(root is not None and root.get("go_signature")==SIG and root.get("id")==ROOT and
         [x for x in owners[0].get("declarations",[]) if x.get("id")==ROOT]==[root],
         "different independently checked original scalar root")
    raw=under(source,ROOT_FILE).read_bytes()
    need(len(raw)==111030 and pins.get(ROOT_FILE)==ROOT_GO_SHA and sha(raw)==ROOT_GO_SHA and
         ns["git_blob"](raw)==ROOT_GO_BLOB and sha(raw[3148:3340])==DECL_SHA,
         "different exact original scalar root source")
    need(raw[3202:3222]==raw[3318:3338]==b"limits.MaxRecordSize" and raw[3148:3340].count(b"limits.MaxRecordSize")==2,
         "different actual mutable imported scalar source occurrences")
    limit_path="internal/limits/record.go";limit_blob="51f965e9503150fe31b04cb8e8e4d06fe6529fd1";limit_sha="6e6a3b0c1e4b2885a148ec532bd1337bfe635e5e95a325ec274b36fc65103dcd"
    limit=under(source,limit_path).read_bytes()
    limit_owners=[x for x in checked["packages"] if x.get("package")=="treedb.dev/internal/limits"]
    need(len(limit_owners)==1 and limit_owners[0].get("status")=="source_typechecked" and len(limit)==155 and
         pins.get(limit_path)==limit_sha and sha(limit)==limit_sha and ns["git_blob"](limit)==limit_blob and
         limit[116:154]==b"MaxRecordSize int64 = 64 * 1024 * 1024" and b"var MaxRecordSize int64" in limit,
         "different selected mutable scalar source owner/declaration")
    header="internal/valuelog/valuelog.go";header_sha="0091f02f4c45db6577f93d2efe62a249450dabe919f48d3cfcb7d17ce8e44552"
    header_raw=under(source,header).read_bytes()
    need(len(header_raw)==10308 and pins.get(header)==header_sha and sha(header_raw)==header_sha and
         ns["git_blob"](header_raw)=="ade8e1a9a0cb91d79bf4bc5b3ed6f0fdba2f59fd" and
         header_raw[149:183]==b"HeaderSize = 4 + 1 + 1 + 2 + 8 + 4",
         "different exact ordinary constant source")
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ROOT and focus.get("root_cuts_only") is True and focus.get("root_observation_requested") is True and
         not focus.get("root_observation_fragment_requested") and not focus.get("root_cut_local_ir_requested") and
         not focus.get("local_body_requested") and not focus.get("root_cut_fragment_requested") and
         not focus.get("local_body") and not focus.get("root_cut_local_ir") and not focus.get("root_fragment") and
         focus.get("complete_direct_static_census") is False and type(focus.get("complete_root_cut_census",False)) is bool,
         "different exact original scalar root observation request")
    bodies,sites,cuts=focus.get("bodies"),focus.get("sites"),focus.get("cut_declarations",[])
    need(isinstance(bodies,list) and isinstance(sites,list) and isinstance(cuts,list) and len(bodies)<=1 and len(sites)<=128 and len(cuts)<=len(sites),"different bounded scalar source roster")
    for key,limit_n in (("indexed_owners",32),("indexed_declarations",4096),("visited_nodes",100000)):
        need(type(focus.get(key)) is int and 0<=focus[key]<=limit_n,"different bounded source work")
    result={"complete":False,"status":focus["status"],"root":ROOT,"root_signature":SIG,
            "root_independently_source_checked":True,"imported_scalar_source":{"file":limit_path,"git_blob":limit_blob,"sha256":limit_sha,"type":"int64","reads":[[3202,3222],[3318,3338]]},
            "source_constant":{"file":header,"sha256":header_sha,"value":20},"source_call_roster":[],"direct_cuts":0,
            "local_ir_authority":False,"provider_authority":False,"emission_authority":False,"startup_authority":False,"execution_authority":False}
    if not focus.get("complete_root_cut_census",False):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus.get("failure"),str) and focus["failure"] and not bodies and not sites and not cuts and not focus.get("root_observation"),"incomplete scalar source focus presented as physical authority")
        result["reason"]=focus["failure"];return result
    need(focus["status"]=="complete_root_cut_census" and not focus.get("failure") and bodies==[root] and not cuts,"different exact complete zero-direct-cut source roster")
    need(len(sites)==2 and [x["site"]["go_start"] for x in sites]==[x[0] for x in SITES],"different complete ordered scalar conversion sites")
    for item,(a,b,text) in zip(sites,SITES):
        site=item["site"]
        need(site.get("owner")==ROOT and site.get("go_file")==ROOT_FILE and site.get("go_sha256")==ROOT_GO_SHA and
             site.get("go_start")==a and site.get("go_end")==b and raw[a:b]==text and site.get("call_sha256")==sha(text) and
             site.get("kind")=="conversion" and site.get("invocation")=="call" and not site.get("generic") and not site.get("closure_depth") and
             not item.get("boundary") and not item.get("target") and not site.get("target_package") and not site.get("target_name") and
             not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),
             "different exact checked scalar conversion source")
    result.update({"complete":True,"source_call_roster":sites})
    ir=focus.get("root_observation")
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-observation/v1" and
         ir.get("root")==ROOT and ir.get("declaration")==root and not any(ir.get(k) for k in
         ("startup_expanded","emission_authority","provider_authority","cut_implementation_authority","execution_authority","fragment")),
         "different actual scalar local observation authority")
    # The existing mode is not a new scalar admission. Record actual refusal
    # without asserting any positive IR row or widening the gate.
    need(ir.get("status")=="refused" and isinstance(ir.get("failure"),str) and ir["failure"] and
         all(ir.get(k)==0 for k in ("entry","mutable_formal","type_rows","blocks","instructions","values","places")) and
         not any(ir.get(k) for k in ("operations","calls","source_globals","formal_rows","value_rows","place_rows","instruction_rows","terminators","root_callback","root_callback_broad","read_only_tuple")),
         "unexpected scalar local-IR status or nonempty refused physical rows")
    result["root_observation"]={"status":ir["status"],"failure":ir["failure"],"verified_cfg":False,
                                "blocks":ir["blocks"],"instructions":ir["instructions"],"values":ir["values"],"places":ir["places"]}
    return result
def verified_focus(ns,checked,receipt,source,pins):
    result=checked_focus(ns,checked,receipt,source,pins)
    if not result["complete"]:return result
    need,ProbeError=ns["need"],ns["ProbeError"]
    def refuse(mutate,reason):
        forged=copy.deepcopy(checked);mutate(forged)
        try:checked_focus(ns,forged,receipt,source,pins)
        except ProbeError as err:need(str(err)==reason,"different copied scalar receipt refusal "+str(err));return True
        raise ProbeError("copied scalar receipt counterfeit accepted")
    def reorder(x):rows=x["focused_source_calls"]["sites"];rows[0],rows[1]=rows[1],rows[0]
    def wrong_kind(x):x["focused_source_calls"]["sites"][0]["site"]["kind"]="builtin"
    def forged_rows(x):x["focused_source_calls"]["root_observation"]["blocks"]=1
    result["receipt_controls"]={"reordered_conversions":refuse(reorder,"different complete ordered scalar conversion sites"),
                               "wrong_conversion_class":refuse(wrong_kind,"different exact checked scalar conversion source"),
                               "refused_physical_rows":refuse(forged_rows,"unexpected scalar local-IR status or nonempty refused physical rows")}
    return result
def main():
    helper=Path(__file__).resolve(strict=True).with_name("retained-root-cut-source-census-support.py")
    raw=helper.read_bytes()
    if hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()!="3196b44acc9fc5eeb6ac3d6a8c339a74100a1ac8":raise RuntimeError("different exact shared checked source support")
    support=runpy.run_path(str(helper),run_name="retained_root_cut_support")
    return support["run_source_census"]({"root_id":ROOT,"root_role":"function","root_signature":SIG,
        "root_file":ROOT_FILE,"root_file_blob":ROOT_GO_BLOB,"root_file_bytes":111030,
        "decl_start":3148,"decl_end":3340,"decl_sha256":DECL_SHA,"body_sha256":"8726e53122ed1570ce9f172db7b3ef33cedb4c2b4b011832840d449cf32c29f6",
        "decl_blob":"ff94fa9e557a1c0e84f8dfeec4c77306fc89afda","command":COMMAND,"command_bytes":COMMAND_BYTES,
        "wrapper":WRAPPER,"wrapper_bytes":WRAPPER_BYTES,"sites":SITES,"cuts":{},"stock_source_pins":{},
        "outcome_prefix":"original_record_size_scalar","compiler_parent":"cb4c519c111ff3ce149b7867b7fbae9f92e718bf","observe_root":True,"emit_root":False,
        "report_schema":"rg-original-record-size-scalar-observation/v1","observation_kind":"scalar"},verified_focus)
if __name__=="__main__":sys.exit(main())
