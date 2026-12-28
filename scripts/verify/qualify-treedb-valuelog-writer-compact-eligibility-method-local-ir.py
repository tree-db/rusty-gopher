#!/usr/bin/env python3
"""Actual selected original Writer eligibility method source/IR only."""
import copy
import hashlib
import json
from pathlib import Path
import sys

HERE=Path(__file__).resolve(strict=True).parent
SUPPORT="retained-root-cut-method-local-ir-support.py"
SUPPORT_BLOB="bec8d24554cc3e50a7d31fa5654188fbd76794e3"
ROOT="go.method/v1:treedb.dev/internal/valuelog#Writer.allowsCompactLeafLogPayload"
OWNER="treedb.dev/internal/valuelog"
SIG="func() bool"
ROOT_FILE="internal/valuelog/writer.go"
ROOT_BLOB="5eca591bef595c7b51cc036c4098090637f4f90e"
ROOT_SHA="685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109"
DECL_SHA="19b52f5670a77eec38df3ff361d71701dd8686a031eecdc4d95f70d0baafc3fe"
BODY_SHA="75c4ae3d855040dbc327d4609ddaefe36525678bfec090df49d5d730787aeb6f"
CUT="go.func/v1:treedb.dev/internal/valuelog#allowsCompactLeafLogPayload"
CUTS={CUT:{"go_file":"internal/valuelog/leaf_page_payload.go","go_file_blob":"ec7650216afbc1ba974e89ea97288b06260e6727",
          "go_sha256":"bf934c660aa0c47fed09ce92d5e268fa54d3f39752bcb8da0850032520fa847a","go_start":6253,"go_end":7561,
          "declaration_sha256":"ff737db3333c8ec6e93c1fdc3bd5c52b9bdeb7d8d5ebef8852694bff5ee7f44e",
          "body_sha256":"a63bc2810de30717f29f27d78a9c68c35396692482af849ab73c242d28ff9f1d",
          "go_signature":"func(fileID uint32, path string) bool","role":"function"}}
STOCK={"os/file.go":"85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"}
SITES=[(9879,9928,b"allowsCompactLeafLogPayload(w.fileID, w.f.Name())"),(9917,9927,b"w.f.Name()")]
COMMAND="cmd/rg-writer-compact-eligibility-method-probe/main.go"
COMMAND_BYTES=b"""package main
import "treedb.dev/internal/valuelog"
func main(){var w *valuelog.Writer;_ = valuelog.RGWriterCompactEligibilityMethodProbe(w)}
"""
WRAPPER="internal/valuelog/rg_writer_compact_eligibility_method_probe.go"
WRAPPER_BYTES=b"""package valuelog
func RGWriterCompactEligibilityMethodProbe(w *Writer) bool{return w.allowsCompactLeafLogPayload()}
"""
PARENT="c47dc422df777b1e85d56a36bfdfb8ec0b0e991b"
def digest(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def stock(ns):
    need=ns["need"];need(sys.argv.count("--out")==1,"different exact selected method source output")
    out=Path(sys.argv[sys.argv.index("--out")+1])
    raw=ns["physical"](out/"go-list.stdout").read_bytes()
    need(0<len(raw)<=8<<20,"different bounded selected SDK roster")
    selected=[r for r in ns["stream_json"](raw) if r.get("ImportPath")=="os"]
    need(len(selected)==1 and selected[0].get("Standard") is True and selected[0].get("Goroot") is True and selected[0].get("GoFiles",[]).count("file.go")==1 and not selected[0].get("Error"),"different selected canonical os.File source")
    directory=ns["physical"](Path(selected[0]["Dir"]),directory=True)
    need(directory.as_posix().endswith("/src/os"),"different exact Go SDK os directory")
    data=ns["physical"](directory/"file.go").read_bytes()
    name=data[2015:2061]
    need(len(data)==30167 and digest(data)==STOCK["os/file.go"] and digest(name)=="864ada6f103e2f3a0e490ea8b4490dde145a1f493e6032a738ebf993182efdc1" and
         name==b"func (f *File) Name() string { return f.name }","different actual canonical os.File.Name source")
    return {"source":"os/file.go","sha256":STOCK["os/file.go"],"declaration":[2015,2061],"declaration_sha256":digest(name),
            "opaque_file_layout":True,"provider_grant":False}
def census(ns,checked,receipt,source,pins):
    need=ns["need"]
    root=ns["checked_original_declaration"](checked["packages"],receipt)
    f=checked.get("focused_source_calls")
    need(isinstance(f,dict) and f.get("root")==ROOT and f.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         f.get("root_cuts_only") is True and f.get("root_cut_local_ir_requested") is True and not f.get("root_cut_fragment_requested") and
         not f.get("root_observation") and not f.get("root_fragment") and not f.get("local_body_requested") and not f.get("local_body"),
         "different exact explicit Writer eligibility local-IR mode")
    if not f.get("complete_root_cut_census",False):
        need(f.get("status") in ("incomplete","root_unavailable") and f.get("failure") and not f.get("bodies") and not f.get("sites") and not f.get("cut_declarations") and not f.get("root_cut_local_ir"),"different actual incomplete source-only method census")
        return {"complete":False,"status":f["status"],"reason":f["failure"]}
    need(root is not None and f.get("bodies")==[root] and f.get("status")=="complete_root_cut_census" and not f.get("failure"),"different actual checked Writer eligibility method")
    raw=ns["under"](source,ROOT_FILE).read_bytes()
    need(len(raw)==111030 and blob(raw)==ROOT_BLOB and digest(raw)==ROOT_SHA and pins.get(ROOT_FILE)==ROOT_SHA and digest(raw[9770:9930])==DECL_SHA,"different exact actual original Writer method file")
    need(raw[9828:9850]==b"w == nil || w.f == nil" and raw[9907:9915]==b"w.fileID" and raw[9917:9927]==b"w.f.Name()","different original nil-only/file ID/Name source")
    # Independently bind the two accessed field declarations to the
    # actual selected original nominal type, not its entire layout.
    start=raw.index(b"type Writer struct {");end=raw.index(b"\n}",start)
    fields=[line.strip().split(None,1) for line in raw[start:end].splitlines()[1:] if line.strip() and not line.strip().startswith(b"//")]
    need(fields[13]==[b"f",b"*os.File"] and fields[33]==[b"fileID",b"uint32"],"different actual checked Writer field source/ordinal")
    cuts=f.get("cut_declarations")
    need(isinstance(cuts,list) and len(cuts)==1 and cuts[0].get("id")==CUT and all(cuts[0].get(k)==v for k,v in CUTS[CUT].items() if k!="go_file_blob") and cuts[0].get("generic") is False,"different exact checked lexical helper cut")
    owners=[r for r in checked["packages"] if r.get("package")==OWNER]
    need(len(owners)==1 and owners[0].get("status")=="source_typechecked" and [r for r in owners[0]["declarations"] if r.get("id")==CUT]==cuts,"different containing checked lexical helper owner")
    cut_raw=ns["under"](source,CUTS[CUT]["go_file"]).read_bytes()
    need(len(cut_raw)==8752 and blob(cut_raw)==CUTS[CUT]["go_file_blob"] and digest(cut_raw)==CUTS[CUT]["go_sha256"] and
         digest(cut_raw[6253:7561])==CUTS[CUT]["declaration_sha256"],"different exact original lexical helper cut bytes")
    sites=f.get("sites")
    need(isinstance(sites,list) and len(sites)==2 and [x["site"]["go_start"] for x in sites]==[a for a,_,_ in SITES],"different exact ordered Writer eligibility source calls")
    for item,(a,b,text) in zip(sites,SITES):
        row=item["site"]
        need(row.get("owner")==ROOT and row.get("go_file")==ROOT_FILE and row.get("go_sha256")==ROOT_SHA and
             row.get("go_start")==a and row.get("go_end")==b and raw[a:b]==text and row.get("call_sha256")==digest(text) and
             row.get("invocation")=="call" and not row.get("generic") and not row.get("closure_depth"),"different exact checked eligibility call span")
    outer,inner=sites
    row=outer["site"]
    need(row.get("kind")=="direct_function" and outer.get("boundary")=="explicit_root_cut" and row.get("target")==CUT and
         row.get("target_package")==OWNER and row.get("target_name")=="allowsCompactLeafLogPayload" and not row.get("receiver") and not row.get("selection"),
         "different exact checked caller lexical helper")
    row=inner["site"]
    need(row.get("kind")=="opaque_callable" and inner.get("boundary")=="opaque_package" and not row.get("target") and row.get("target_package")=="os" and
         row.get("target_name")=="Name" and row.get("receiver")=="*os.File" and isinstance(row.get("selection"),list) and len(row["selection"])==1 and
         type(row["selection"][0]) is int and row["selection_indirect"] is True,
         "different exact checked opaque file Name method")
    return {"complete":True,"status":f["status"],"root":ROOT,"source_root":root,"direct_cuts":cuts,"source_calls":sites,
            "fields":[{"ordinal":13,"name":"f","type":"*os.File"},{"ordinal":33,"name":"fileID","type":"uint32"}],
            "canonical_Name_source":stock(ns),"startup_authority":False,"provider_authority":False,"execution_authority":False,"emission_authority":False}

def matcher(ns,checked,receipt,source,pins):
    need,ProbeError=ns["need"],ns["ProbeError"];actual=census(ns,checked,receipt,source,pins)
    if not actual["complete"]:return {**actual,"method_local_ir_requested":True,"method_local_ir_status":"source_boundary"}
    focus=checked["focused_source_calls"];ir=focus.get("root_cut_local_ir")
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and ir.get("root")==ROOT and
         ir.get("declaration")==actual["source_root"] and ir.get("startup_expanded") is False and ir.get("emission_authority") is False and
         ir.get("provider_authority") is False and not ir.get("fragment"),"different actual explicit eligibility method local IR boundary")
    def refusal(q):
        need(q.get("status")=="refused" and isinstance(q.get("failure"),str) and 0<len(q["failure"])<=4096 and
             all(type(q.get(k)) is int and q[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
             not any(q.get(k) for k in ("operations","calls","fields","slice_element_alias","scalar_global_reads","formal_rows","value_rows","place_rows","instruction_rows","returns")),
             "different exact eligibility method zero-row refusal")
    controls={}
    def reject(mutate,reason):
        bad=copy.deepcopy(checked);mutate(bad)
        try:census(ns,bad,receipt,source,pins)
        except ProbeError as exc:need(str(exc)==reason,"different copied Writer eligibility source refusal");return True
        raise ProbeError("accepted copied source contradiction")
    def swapped(c):rows=c["focused_source_calls"]["sites"];rows.reverse()
    def wrong_receiver(c):c["focused_source_calls"]["sites"][1]["site"]["receiver"]="*"+OWNER+".Writer"
    def wrong_cut(c):
        cut=c["focused_source_calls"]["cut_declarations"][0];cut["go_signature"]="func() bool"
        owner=next(r for r in c["packages"] if r.get("package")==OWNER)
        next(r for r in owner["declarations"] if r["id"]==CUT)["go_signature"]="func() bool"
    controls["order"]=reject(swapped,"different exact ordered Writer eligibility source calls")
    controls["direct_cut_signature"]=reject(wrong_cut,"different exact checked lexical helper cut")
    controls["opaque_receiver"]=reject(wrong_receiver,"different exact checked opaque file Name method")
    if ir.get("status")=="refused":
        refusal(ir)
        forged=copy.deepcopy(ir);forged["instructions"]=1
        try:refusal(forged)
        except ProbeError as exc:need(str(exc)=="different exact eligibility method zero-row refusal","different copied IR refusal boundary");controls["refusal_with_rows"]=True
        else:raise ProbeError("accepted copied nonzero refusal")
    else:
        # Do not label an unexpected first successful local IR as
        # externally independently verified without the complete actual
        # received body. Preserve raw diagnostics for separately scoped
        # artifact-only validation, not a guessed positive receipt.
        need(ir.get("status")=="local_ir_checked","unexpected actual eligibility method local IR status")
    return {**actual,"receipt_controls":controls,"method_local_ir_requested":True,"method_local_ir_status":ir["status"],
            "exact_first_boundary":ir.get("failure"),"method_local_ir":ir,"local_ir_independently_verified":False}
def main():
    helper=HERE/SUPPORT
    if helper.resolve(strict=True)!=helper or not helper.is_file():raise RuntimeError("different physical method local IR support")
    raw=helper.read_bytes()
    if blob(raw)!=SUPPORT_BLOB:raise RuntimeError("different exact method local IR support")
    scope={"__file__":str(helper),"__name__":"retained_method_local_ir_definitions"}
    exec(compile(raw,str(helper),"exec"),scope,scope)
    return scope["run_source_census"]({"root_id":ROOT,"root_role":"method","root_signature":SIG,
       "root_file":ROOT_FILE,"root_file_blob":ROOT_BLOB,"root_file_bytes":111030,"decl_start":9770,"decl_end":9930,"decl_sha256":DECL_SHA,
       "body_sha256":BODY_SHA,"decl_blob":"441943ef18caf6067ef963c8f221728a2e582e8f","command":COMMAND,"command_bytes":COMMAND_BYTES,
       "wrapper":WRAPPER,"wrapper_bytes":WRAPPER_BYTES,"sites":SITES,"cuts":CUTS,"stock_source_pins":STOCK,
       "outcome_prefix":"original_writer_compact_eligibility_method","compiler_parent":PARENT,"observe_root":False,"emit_root":False,
       "report_schema":"rg-original-writer-compact-eligibility-method-local-ir/v1","method_local_ir":True},matcher)
if __name__=="__main__":sys.exit(main())
