#!/usr/bin/env python3
"""Untouched original lexical eligibility helper: source census and one
explicit report-only local-IR attempt, never an emitter or application run.
"""
import copy
import hashlib
from pathlib import Path
import runpy
import sys

HERE=Path(__file__).resolve(strict=True).parent
SUPPORT="retained-scalar-root-cut-source-census-support.py"
SUPPORT_BLOB="3196b44acc9fc5eeb6ac3d6a8c339a74100a1ac8"
ROOT="go.func/v1:treedb.dev/internal/valuelog#allowsCompactLeafLogPayload"
OWNER="treedb.dev/internal/valuelog"
CUT="go.func/v1:treedb.dev/internal/valuelog#isLeafLogFileID"
ROOT_FILE="internal/valuelog/leaf_page_payload.go"
ROOT_BLOB="ec7650216afbc1ba974e89ea97288b06260e6727"
ROOT_SHA="bf934c660aa0c47fed09ce92d5e268fa54d3f39752bcb8da0850032520fa847a"
DECL_SHA="ff737db3333c8ec6e93c1fdc3bd5c52b9bdeb7d8d5ebef8852694bff5ee7f44e"
BODY_SHA="a63bc2810de30717f29f27d78a9c68c35396692482af849ab73c242d28ff9f1d"
SIG="func(fileID uint32, path string) bool"
CUT_FILE="internal/valuelog/reader_mmap.go"
CUT_BLOB="aefe47dd7b8c6c30b65cf17daac6c515b2b707c8"
CUT_SHA="105ac2f866d6deed3e15110dbb00ce37fa71060147b40d9e4d143b00018e2453"
CUTS={CUT:{"go_file":CUT_FILE,"go_file_blob":CUT_BLOB,"go_sha256":CUT_SHA,"go_start":6750,"go_end":6865,
          "declaration_sha256":"9b29cb37562e9dd573edca1eeaa6144cd7f617b50643d9dde1a2018c4d5de4de",
          "body_sha256":"67b0d014791e3cfe8665b2e53113c60babd5e0f8531725520aabdf4da4cb2a4b",
          "go_signature":"func(fileID uint32) bool","role":"function"}}
SITES=[(6326,6349,b"isLeafLogFileID(fileID)"),
       (6808,6840,b"strings.LastIndexByte(path, '/')"),
       (6846,6880,b"len(compactLeafPagePayloadDirName)"),
       (6953,7015,b'strings.HasSuffix(path[:i], "/"+compactLeafPagePayloadDirName)'),
       (7353,7378,b"filepath.VolumeName(path)"),(7410,7421,b"len(volume)"),
       (7429,7454,b"filepath.VolumeName(tail)"),(7493,7526,b"filepath.Base(filepath.Dir(path))"),
       (7507,7525,b"filepath.Dir(path)")]
STOCK={
 "strings/strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
 "path/filepath/path.go":"eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a",
 "os/path_unix.go":"8a5d4913c2ffd085b54df516e983916ac56c660de9123c0877d57788267861c1",
}
SDK_DECLS={
 "strings/strings.go":("func LastIndexByte(s string, c byte) int {","func HasSuffix(s, suffix string) bool {"),
 "path/filepath/path.go":("func VolumeName(path string) string {","func Base(path string) string {","func Dir(path string) string {"),
 "os/path_unix.go":("PathSeparator     = '/' // OS-specific path separator",),
}
COMMAND="cmd/rg-leaf-compact-eligibility-local-ir/main.go"
COMMAND_BYTES=b'''package main
import "treedb.dev/internal/valuelog"
func main(){_ = valuelog.RGCompactLeafEligibilitySourceProbe(0,"")}
'''
WRAPPER="internal/valuelog/rg_compact_leaf_eligibility_source_probe.go"
WRAPPER_BYTES=b'''package valuelog
func RGCompactLeafEligibilitySourceProbe(fileID uint32,path string) bool{return allowsCompactLeafLogPayload(fileID,path)}
'''
def digest(b):return hashlib.sha256(b).hexdigest()
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()

def actual_stock(ns):
    need=ns["need"]
    need(sys.argv.count("--out")==1,"missing exact original source selection output")
    out=Path(sys.argv[sys.argv.index("--out")+1])
    stdout=ns["physical"](out/"go-list.stdout").read_bytes()
    need(0<len(stdout)<=8<<20,"different bounded actual selected source roster")
    rows=ns["stream_json"](stdout)
    sources={}
    for name,sha in STOCK.items():
        owner,filename=name.rsplit("/",1)
        matches=[x for x in rows if x.get("ImportPath")==owner]
        need(len(matches)==1 and matches[0].get("Standard") is True and matches[0].get("Goroot") is True and
             filename in matches[0].get("GoFiles",[]) and not matches[0].get("Error"),
             "different actual selected canonical lexical stock owner/file")
        directory=ns["physical"](Path(matches[0]["Dir"]),directory=True)
        need(directory.as_posix().endswith("/src/"+owner),"different selected lexical stock Go source directory")
        raw=ns["physical"](directory/filename).read_bytes()
        need(digest(raw)==sha and all(raw.count(x.encode())==1 for x in SDK_DECLS[name]),
             "different independently pinned selected lexical stock source/declaration")
        sources[name]={"sha256":sha,"bytes":len(raw),"selected_go_file":True,"source_declarations":list(SDK_DECLS[name])}
    return sources

def checked_focus(ns,checked,receipt,source,pins):
    need=ns["need"]
    owners=[x for x in checked["packages"] if x.get("package")==OWNER]
    need(len(owners)==1,"different independently checked lexical eligibility owner")
    if owners[0].get("status")!="source_typechecked":return {"complete":False,"status":"source_owner_unavailable","root":ROOT}
    root=ns["checked_original_declaration"](checked["packages"],receipt)
    need(root is not None and root.get("id")==ROOT and root.get("go_signature")==SIG and
         [x for x in owners[0].get("declarations",[]) if x.get("id")==ROOT]==[root],
         "different exact original lexical eligibility declaration")
    raw=ns["under"](source,ROOT_FILE).read_bytes()
    need(len(raw)==8752 and git_blob(raw)==ROOT_BLOB and digest(raw)==ROOT_SHA==pins.get(ROOT_FILE) and
         digest(raw[6253:7561])==DECL_SHA and digest(raw[6319:7561])==BODY_SHA,
         "different exact original lexical eligibility source")
    need(b'\t"os"\n\t"path/filepath"\n\t"slices"\n\t"strings"\n' in raw and
         raw[328:371]==b'compactLeafPagePayloadDirName = "leaf_vlog"' and
         raw[6253:7561].count(b"os.PathSeparator")==1 and raw[6253:7561].count(b"path[0]")==1,
         "different exact original imported constant and guarded lexical source")
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ROOT and focus.get("root_cuts_only") is True and focus.get("root_observation_requested") is True and
         not focus.get("root_observation_fragment_requested") and not focus.get("root_cut_local_ir_requested") and
         not focus.get("root_cut_fragment_requested") and not focus.get("local_body_requested") and
         not focus.get("local_body") and not focus.get("root_cut_local_ir") and not focus.get("root_fragment") and
         focus.get("complete_direct_static_census") is False and type(focus.get("complete_root_cut_census",False)) is bool,
         "different explicit original lexical source-only observation request")
    if not focus.get("complete_root_cut_census"):
        need(isinstance(focus.get("failure"),str) and focus.get("failure") and not focus.get("bodies") and not focus.get("sites") and
             not focus.get("cut_declarations") and not focus.get("root_observation"),"different actual incomplete lexical source census")
        return {"complete":False,"status":focus.get("status"),"root":ROOT,"failure":focus["failure"]}
    need(focus.get("status")=="complete_root_cut_census" and focus.get("bodies")==[root] and not focus.get("complete"),
         "different exact complete immediate lexical source root")
    sites=focus["sites"]
    need(isinstance(sites,list) and len(sites)==len(SITES) and
         [(x["site"]["go_start"],x["site"]["go_end"]) for x in sites]==[(a,b) for a,b,_ in SITES],
         "different exact original lexical call traversal order")
    direct=0;opaque=[];builtin=0
    for site,(lo,hi,b) in zip(sites,SITES):
        row=site["site"];boundary=site.get("boundary","")
        need(raw[lo:hi]==b and row.get("owner")==ROOT and row.get("go_file")==ROOT_FILE and
             row.get("go_sha256")==ROOT_SHA and row.get("call_sha256")==digest(b) and row.get("invocation")=="call" and
             not row.get("generic") and row.get("closure_depth",0)==0 and not row.get("selection") and
             not row.get("selection_indirect") and not row.get("receiver"),"different original lexical source call extent/identity")
        callable=b.split(b"(",1)[0].decode()
        if callable=="isLeafLogFileID":
            need(row.get("kind")=="direct_function" and row.get("target_name")==callable and row.get("target_package")==OWNER and
                 row.get("target")==CUT and boundary=="explicit_root_cut","different exact actual leaf ID direct checked cut")
            direct+=1
        elif callable=="len":
            need(row.get("kind")=="builtin" and row.get("target_name")=="len" and not row.get("target_package") and
                 not row.get("target") and not boundary,"different exact lexical source builtin")
            builtin+=1
        else:
            owner,name=callable.split(".");pkg="strings" if owner=="strings" else "path/filepath"
            need(owner in ("strings","filepath") and row.get("kind")=="opaque_callable" and row.get("target_name")==name and
                 row.get("target_package")==pkg and not row.get("target") and boundary=="opaque_package",
                 "different exact original canonical lexical opaque call identity")
            opaque.append([pkg,name,lo,hi])
    need(direct==1 and builtin==2 and len(opaque)==6,"different complete lexical source call categories")
    cuts=focus.get("cut_declarations")
    matches=[(p,x) for p in checked["packages"] for x in p.get("declarations",[]) if x.get("id")==CUT]
    need(isinstance(cuts,list) and len(cuts)==1 and len(matches)==1 and matches[0][0].get("package")==OWNER and
         matches[0][0].get("status")=="source_typechecked" and matches[0][1]==cuts[0],
         "different actual checked containing leaf ID cut owner")
    cut=cuts[0];want=CUTS[CUT]
    need(cut.get("id")==CUT and all(cut.get(k)==v for k,v in want.items() if k!="go_file_blob") and cut.get("status")=="source_checked_unprobed" and
         cut.get("generic") is False,"different independently pinned actual leaf ID cut declaration")
    cut_raw=ns["under"](source,CUT_FILE).read_bytes()
    need(len(cut_raw)==50028 and git_blob(cut_raw)==CUT_BLOB and digest(cut_raw)==CUT_SHA==pins.get(CUT_FILE) and
         digest(cut_raw[6750:6865])==want["declaration_sha256"] and digest(cut_raw[6791:6865])==want["body_sha256"],
         "different exact original leaf ID cut source")
    return {"complete":True,"status":"complete_root_cut_census","root":ROOT,"root_signature":SIG,"source_root":root,
            "source_call_roster":sites,"direct_cuts":[cut],"opaque_stock_sites":opaque,"builtin_count":builtin,
            "source_constant":{"file":ROOT_FILE,"span":[328,371],"value":"leaf_vlog","sha256":digest(raw[328:371])},
            "stock_source":actual_stock(ns),"provider_authority":False,"emission_authority":False,"execution_authority":False}

def observe(ns,focus,root):
    need=ns["need"];q=focus.get("root_observation")
    need(isinstance(q,dict) and q.get("schema")=="go2rust-archive-diagnostic-root-observation/v1" and q.get("root")==ROOT and q.get("declaration")==root and
         not any(q.get(k) for k in ("startup_expanded","emission_authority","provider_authority","cut_implementation_authority","execution_authority","fragment")),
         "different actual lexical root IR observation scope")
    # Do not grant a new string/path/cut mode in the historical root
    # observation checker. A measured first refusal is valid evidence;
    # any actual positive physical body is left for independent review.
    need(q.get("status")=="refused","unexpected actual checked lexical local IR; inspect raw report before any qualification")
    reason=q.get("failure")
    need(isinstance(reason,str) and bool(reason) and reason!="independent root observation typed IR diagnostic interrupted" and
         all(q.get(k)==0 for k in ("entry","type_rows","blocks","instructions","values","places")) and
         not any(q.get(k) for k in ("operations","calls","source_globals","formal_rows","value_rows","place_rows","instruction_rows","terminators","read_only_scalar","read_only_tuple","root_callback","root_callback_broad")),
         "different actual complete zero-row lexical local-IR refusal")
    return {"status":"refused","failure":reason,"verified_cfg":False,"actual_local_ir_rows":0}

def matcher(ns,checked,receipt,source,pins):
    actual=checked_focus(ns,checked,receipt,source,pins)
    if not actual["complete"]:return actual
    need,ProbeError=ns["need"],ns["ProbeError"];focus=checked["focused_source_calls"]
    root=actual["source_root"];actual["root_observation"]=observe(ns,focus,root)
    def refuse(mutate,why):
        c=copy.deepcopy(checked);mutate(c)
        try:checked_focus(ns,c,receipt,source,pins)
        except ProbeError as e:need(str(e)==why,"different copied lexical receipt refusal: "+str(e));return True
        raise ProbeError("accepted copied lexical receipt contradiction")
    def order(c):
        sites=c["focused_source_calls"]["sites"];sites[-1],sites[-2]=sites[-2],sites[-1]
    def stock(c):c["focused_source_calls"]["sites"][1]["site"]["target_name"]="IndexByte"
    def signature(c):
        f=c["focused_source_calls"];f["cut_declarations"][0]["go_signature"]="func(fileID uint64) bool"
        row=next(x for p in c["packages"] for x in p.get("declarations",[]) if x.get("id")==CUT);row["go_signature"]="func(fileID uint64) bool"
    def owner(c):
        old=next(p for p in c["packages"] if any(x.get("id")==CUT for x in p.get("declarations",[])))
        other=next(p for p in c["packages"] if p.get("package")!=OWNER and p.get("status")=="source_typechecked")
        x=next(x for x in old["declarations"] if x.get("id")==CUT);old["declarations"].remove(x);other["declarations"].append(x)
    controls={"source_order":refuse(order,"different exact original lexical call traversal order"),
              "stock_callable_identity":refuse(stock,"different exact original canonical lexical opaque call identity"),
              "independent_cut_signature":refuse(signature,"different independently pinned actual leaf ID cut declaration"),
              "checked_cut_owner":refuse(owner,"different actual checked containing leaf ID cut owner")}
    def refused_ir(change):
        f=copy.deepcopy(focus);change(f["root_observation"])
        try:observe(ns,f,root)
        except ProbeError as e:need(str(e)=="different actual complete zero-row lexical local-IR refusal","different copied lexical refusal boundary: "+str(e));return True
        raise ProbeError("accepted copied lexical local-IR contradiction")
    controls["nonempty_refusal_rows"]=refused_ir(lambda q:q.update(instructions=1))
    controls["interruption_not_source_gate"]=refused_ir(lambda q:q.update(failure="independent root observation typed IR diagnostic interrupted"))
    actual["receipt_controls"]=controls
    return actual

def main():
    helper=HERE/SUPPORT
    if helper.resolve(strict=True)!=helper or not helper.is_file() or git_blob(helper.read_bytes())!=SUPPORT_BLOB:
        raise RuntimeError("different exact existing source observation support")
    support=runpy.run_path(str(helper),run_name="retained_source_observation_definitions")
    return support["run_source_census"]({"root_id":ROOT,"root_role":"function","root_signature":SIG,
        "root_file":ROOT_FILE,"root_file_blob":ROOT_BLOB,"root_file_bytes":8752,
        "decl_start":6253,"decl_end":7561,"decl_sha256":DECL_SHA,"body_sha256":BODY_SHA,"decl_blob":"004f4d76b2b03cec63c5660fdfcca238c416661b",
        "command":COMMAND,"command_bytes":COMMAND_BYTES,"wrapper":WRAPPER,"wrapper_bytes":WRAPPER_BYTES,
        "sites":SITES,"cuts":CUTS,"stock_source_pins":STOCK,"outcome_prefix":"original_leaf_compact_eligibility",
        "compiler_parent":"887f8ecab192712829ecef169f8d71bf3f5a9a69","observe_root":True,"emit_root":False,
        "report_schema":"rg-original-leaf-compact-eligibility-local-ir/v1","observation_kind":"scalar"},matcher)
if __name__=="__main__":sys.exit(main())
