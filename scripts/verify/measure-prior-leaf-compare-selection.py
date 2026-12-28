#!/usr/bin/env python3
"""Measure exact retained actual original compareLeafKey source receipt.
The earlier independent witness rejected its assumed stock selection; this
pure report observes the actual immutable checked source without rerunning
the compiler or granting private emitted/runtime authority.
"""
import argparse,copy,hashlib,io,json,stat,zipfile
from collections import Counter
from pathlib import Path
ARCHIVE=(281318,"1c743da42e5579af387d1d2820f8b63d9f9314265c7479063a7d02599001f5fb")
RESULT_SHA="0ec21d147bc38047898ee768abc24846c4b4b3005fb064b3b20cc211627594cf"
DIAG_SHA="d4a7e8bd148af1280a7091aaafab122cb3ea8e4f98a82c11589c6c7d5be2efc5"
SOURCE=(82913,"a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0")
ROOT="go.func/v1:treedb.dev/internal/node#compareLeafKey"
FILE="internal/node/leaf.go"
DECL=(939,3132,"33c1c5cb3935771fa9059318b70a7554847783f14fc832f1f40c9d9159b34c7f")
BODY_SHA="1d105f4d848e55486e48b4aff703e3f9eaec428d845acc19aba94887f2128b69"
SITES=[
    (989,995,b"len(a)","builtin","","len"),
    (997,1003,b"len(b)","builtin","","len"),
    (1080,1110,b"binary.BigEndian.Uint64(a[:8])","opaque_callable","encoding/binary","Uint64"),
    (1120,1150,b"binary.BigEndian.Uint64(b[:8])","opaque_callable","encoding/binary","Uint64"),
    (1272,1317,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1329,1374,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1557,1589,b"binary.BigEndian.Uint64(a[8:16])","opaque_callable","encoding/binary","Uint64"),
    (1599,1631,b"binary.BigEndian.Uint64(b[8:16])","opaque_callable","encoding/binary","Uint64"),
    (1733,1778,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1789,1834,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2027,2060,b"binary.BigEndian.Uint64(a[16:24])","opaque_callable","encoding/binary","Uint64"),
    (2071,2104,b"binary.BigEndian.Uint64(b[16:24])","opaque_callable","encoding/binary","Uint64"),
    (2192,2237,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2248,2293,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2465,2494,b"bytes.Compare(a[16:], b[16:])","opaque_callable","bytes","Compare"),
    (2525,2555,b"binary.BigEndian.Uint32(a[:4])","opaque_callable","encoding/binary","Uint32"),
    (2565,2595,b"binary.BigEndian.Uint32(b[:4])","opaque_callable","encoding/binary","Uint32"),
    (2695,2740,b"binary.BigEndian.Uint32(a[minLen-4 : minLen])","opaque_callable","encoding/binary","Uint32"),
    (2751,2796,b"binary.BigEndian.Uint32(b[minLen-4 : minLen])","opaque_callable","encoding/binary","Uint32"),
]
def sha(b):return hashlib.sha256(b).hexdigest()
def need(ok,why):
    if not ok:raise ValueError(why)
def authenticated(path,pin,desc):
    need(not path.is_symlink() and path.is_file() and path.stat().st_size==pin[0],"different exact "+desc+" extent")
    with path.open("rb") as f:raw=f.read(pin[0]+1)
    need((len(raw),sha(raw))==pin,"different exact "+desc+" bytes")
    return raw
def archive(path):
    raw=authenticated(path,ARCHIVE,"retained source archive")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist();names={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr"}
        need(len(rows)==len(names) and {r.filename for r in rows}==names and all(not r.is_dir() and
            stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and 0<=r.file_size<=8<<20 for r in rows) and
            sum(r.file_size for r in rows)<=16<<20,"different exact bounded retained source member roster")
        out={r.filename:z.read(r) for r in rows}
        need(all(len(out[r.filename])==r.file_size for r in rows),"different exact retained source member extents")
    return out
def measure_sites(focus,source):
    need(focus["root"]==ROOT and focus["status"]=="complete_static_census" and len(focus["bodies"])==1 and
         len(focus["sites"])==len(SITES)==19 and not focus.get("cut_declarations") and 0<focus["visited_nodes"]<=4096,
         "different actual complete checked compare root source census")
    found=[]
    for row,(a,b,part,kind,pkg,name) in zip(focus["sites"],SITES):
        site=row["site"]
        need(source[a:b]==part and site["owner"]==ROOT and site["kind"]==kind and site["invocation"]=="call" and
             site["go_file"]==FILE and site["go_start"]==a and site["go_end"]==b and site["go_sha256"]==SOURCE[1] and
             site["call_sha256"]==sha(part) and site["target_name"]==name and site.get("target_package","")==pkg and
             not site.get("target") and not site.get("generic") and not site.get("closure_depth"),
             "different exact original checked source call extent/identity")
        if kind=="builtin":
            need(not row.get("boundary") and not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),
                 "different exact ordinary len source identity")
        else:
            need(row["boundary"]=="opaque_package","different exact old opaque stock boundary")
            if pkg=="encoding/binary":
                selection=site.get("selection",[])
                need(isinstance(site.get("receiver",""),str) and isinstance(selection,list) and len(selection)<=8 and
                     all(type(index) is int and index>=0 for index in selection) and type(site.get("selection_indirect",False)) is bool,
                     "different actual retained checked endian selection shape")
                found.append({"source":[a,b],"method":name,"receiver":site.get("receiver",""),"selection":selection,
                    "indirect":site.get("selection_indirect",False),"prior_assumed_selection":[6 if name=="Uint64" else 5],
                    "prior_assumption_met":site.get("receiver","")=="encoding/binary.bigEndian" and selection==[6 if name=="Uint64" else 5] and not site.get("selection_indirect")})
            else:need(not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),
                      "different actual direct bytes.Compare source identity")
    need(Counter(x["method"] for x in found)=={"Uint64":12,"Uint32":4},"different exact actual endian source method census")
    # A same method must carry one checked selection across the root.
    for name in ("Uint64","Uint32"):
        need(len({(x["receiver"],tuple(x["selection"]),x["indirect"]) for x in found if x["method"]==name})==1,
             "different actual same-method selection identity across source sites")
    return found
def measure_local(focus,root):
    local=focus.get("local_body")
    need(isinstance(local,dict) and local["schema"]=="go2rust-archive-diagnostic-focused-local-ir/v1" and
         local["root"]==ROOT and local["declaration"]==root and local["startup_expanded"] is False and local["emission_authority"] is False and
         isinstance(local.get("fragment"),dict),"different actual retained receiverless local boundary")
    fragment=local["fragment"]
    observed={"status":local["status"],"failure":local.get("failure"),"fragment_status":fragment["status"],"fragment_failure":fragment.get("failure")}
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and all(local.get(k,0)==0 for k in ("blocks","instructions","values","places")) and
             all(not local.get(k) for k in ("operations","calls","formal_rows","value_rows","place_rows","instruction_rows","returns")) and
             fragment["status"]=="blocked_by_local_ir","different actual graph-free local refusal with no invented physical rows")
        return observed
    need(local["status"]=="local_ir_checked" and not local.get("failure") and all(type(local[k]) is int and 0<local[k] for k in ("blocks","instructions","values","places")) and
         len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
         Counter(r["op"] for r in local["instruction_rows"])==local["operations"],"different actual retained local IR census")
    observed["local_ir"]={k:local[k] for k in ("blocks","instructions","values","places","operations")}
    if fragment["status"]=="fragment_rendered":
        receipts=[(k,r) for k,r in fragment.items() if k.endswith("receipt") and isinstance(r,dict)]
        need(len(receipts)==1,"different actual single private source receipt")
        k,r=receipts[0];rust=r.get("rust_fragment")
        need(isinstance(rust,str) and 0<len(rust.encode())<=128<<10 and sha(rust.encode())==r.get("rust_sha256"),
             "different actual retained private source bytes")
        observed.update({"receipt_kind":k,"rust_sha256":r["rust_sha256"],"rust_symbol":r.get("rust_symbol")})
    else:need(fragment["status"]=="refused" and isinstance(fragment.get("failure"),str) and fragment["failure"],
              "different actual private source refusal")
    return observed
def main():
    p=argparse.ArgumentParser();p.add_argument("--archive",type=Path,required=True);p.add_argument("--source",type=Path,required=True);a=p.parse_args()
    source=authenticated(a.source,SOURCE,"public original leaf source");data=archive(a.archive)
    need(sha(data["RESULT.json"])==RESULT_SHA and sha(data["diagnostics.json"])==DIAG_SHA,"different actual retained report member digests")
    result=json.loads(data["RESULT.json"]);typed=json.loads(data["diagnostics.json"]);command=result["compiler"]
    need(result["outcome"]=="probe_integrity_or_operation_failure" and result["first_reason"]=="different checked canonical endian selection source" and
         result["compiler_stage"]=="source" and result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and command["status"]==2 and
         all(command[k+"_sha256"]==sha(data["translate."+k]) and command[k+"_bytes"]==len(data["translate."+k]) for k in ("stdout","stderr")) and
         json.loads(data["translate.stderr"])==result["first_reject"]==typed["normal_failure"] and typed["stage"]=="source" and
         typed["graph_state"]=="not_built" and typed["functions"]==[] and typed["override_candidates"]==[],
         "different actual retained historical witness stop")
    need(result["selection"]["local_source_pins"][FILE]==SOURCE[1],"different original selected local source pin")
    admission=typed["archive_source_admission"];checked=admission["diagnostic_checked_source"];focus=checked["focused_source_calls"]
    need(checked["diagnostic_roster_complete"] and checked["typechecked_packages"]==19 and checked["checked_declarations"]==1932 and
         admission["diagnostic_census_only"] and admission["diagnostic_focus"]==ROOT and admission["diagnostic_local_body"] and admission["diagnostic_local_fragment"],
         "different actual complete source-only checked root route")
    root=result["checked_source"]["root"];decl=source[DECL[0]:DECL[1]]
    need(root==focus["bodies"][0] and root["id"]==ROOT and root["go_file"]==FILE and root["go_start"]==DECL[0] and root["go_end"]==DECL[1] and
         root["go_sha256"]==SOURCE[1] and root["declaration_sha256"]==DECL[2]==sha(decl) and root["body_sha256"]==BODY_SHA==sha(decl[decl.index(b"{"):]) and
         root["go_signature"]=="func(a []byte, b []byte) int","different exact checked original receiverless declaration")
    sites=measure_sites(focus,source)
    need(any(not row["prior_assumption_met"] for row in sites),"retained old selection assumption did not explain actual witness stop")
    local=measure_local(focus,root)
    for label,mutate,wanted in (
      ("source_extent",lambda x:x["sites"][2]["site"].__setitem__("go_start",1081),"different exact original checked source call extent/identity"),
      ("copied_same_method_selection",lambda x:x["sites"][2]["site"].__setitem__("selection",[sites[0]["selection"][0]+1] if sites[0]["selection"] else [1]),"different actual same-method selection identity across source sites")):
        copied=copy.deepcopy(focus);mutate(copied)
        try:measure_sites(copied,source)
        except ValueError as e:need(str(e)==wanted,"copied "+label+" declined at unrelated boundary")
        else:raise ValueError("copied "+label+" retained authority")
    need(measure_sites(focus,source)==sites,"different restored exact retained source sites")
    print("RG_RETAINED_ORIGINAL_LEAF_COMPARE "+json.dumps({"historical_first_reason":result["first_reason"],"actual_checked_source_focus":focus["status"],
        "exact_source_sites":len(SITES),"actual_endian_selection":sites,"actual_local_boundary":local,"copied_source_and_selection_controls":2,
        "archive":ARCHIVE,"source":SOURCE,"compiler_native_rust_executed":False,"startup_or_runtime_authority":False},sort_keys=True))
if __name__=="__main__":main()
