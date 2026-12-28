#!/usr/bin/env python3
"""Actual original Node.ForEachLeafValuePtr immediate source census and first local-IR boundary.
No generated source, callbacks executed, provider/whole-node layout or native application.
"""
import copy
import hashlib
import json
from pathlib import Path
import sys
import subprocess

HERE=Path(__file__).resolve(strict=True).parent
BASE="qualify-treedb-valuelog-summary-decoder-root-cut-source.py"
BASE_BLOB="dcffcdf72ff1ffd09c18cbfa6bb14ff7d26cba01"
PARENT="978ef1a5315fe7f974b9a6b8abbd4e65890c84fc"
ROOT="go.method/v1:treedb.dev/internal/node#Node.ForEachLeafValuePtr"
OWNER="treedb.dev/internal/node"
RECEIVER="*"+OWNER+".Node"
ROOT_FILE="internal/node/leaf.go"
ROOT_BLOB="913593ff4c8dfe486f62f51879f3d9b9e090bce6"
ROOT_SHA="a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"
DECL_SHA="76cfdaf92936a25c6d34be1ef8efed7406fcc5ec69f33ed96eb5e684937745c2"
BODY_SHA="bab7b5ef1632a461af398952ddf2ec4acfedc2cf5664876e3793d685c310bdff"
SIG="func(fn func(treedb.dev/engine/page.ValuePtr) error) error"
COMMAND="cmd/rg-node-foreach-leaf-value-ptr-source-probe/main.go"
COMMAND_BYTES=b"""package main
import "treedb.dev/internal/node"
func main(){var n *node.Node;_ = n.ForEachLeafValuePtr(nil)}
"""
SITES=[
    (27373,27381,b"n.Type()","n.Type"),
    (27442,27451,b"n.Count()","n.Count"),
    (27489,27505,b"n.leafColumnar()","n.leafColumnar"),
    (27648,27672,b"n.leafPrefixCompressed()","n.leafPrefixCompressed"),
    (27676,27692,b"n.leafPrefixV2()","n.leafPrefixV2"),
    (27708,27742,b"n.leafColumnarPrefixV2EnsureMeta()","n.leafColumnarPrefixV2EnsureMeta"),
    (27850,27860,b"int(count)","int"),
    (28022,28040,b"n.leafColumnarV2()","n.leafColumnarV2"),
    (28045,28069,b"n.leafPrefixCompressed()","n.leafPrefixCompressed"),
    (28124,28158,b"n.leafColumnarV2MetaOffsets(count)","n.leafColumnarV2MetaOffsets"),
    (28174,28183,b"len(data)","len"),
    (28203,28212,b"len(data)","len"),
    (28261,28296,b"int(getUint16At(data, keyDirStart))","int"),
    (28265,28295,b"getUint16At(data, keyDirStart)","getUint16At"),
    (28331,28340,b"len(data)","len"),
    (28419,28429,b"int(count)","int"),
    (28558,28580,b"n.leafPackedValuePtr()","n.leafPackedValuePtr"),
    (28691,28701,b"int(count)","int"),
    (28870,28879,b"len(data)","len"),
    (28933,28963,b"int(getUint16At(data, valOff))","int"),
    (28937,28962,b"getUint16At(data, valOff)","getUint16At"),
    (29028,29037,b"len(data)","len"),
    (29091,29123,b"int(getUint16At(data, valOff+2))","int"),
    (29095,29122,b"getUint16At(data, valOff+2)","getUint16At"),
    (29259,29268,b"len(data)","len"),
    (29359,29422,b"page.DecodePackedValuePtr(data[valStart : valStart+valPtrSize])","page.DecodePackedValuePtr"),
    (29447,29504,b"page.DecodeValuePtr(data[valStart : valStart+valPtrSize])","page.DecodeValuePtr"),
    (29525,29532,b"fn(ptr)","fn"),
    (29605,29614,b"uint16(0)","uint16"),
    (29657,29678,b"n.GetLeafValueView(i)","n.GetLeafValueView"),
    (29799,29806,b"fn(ptr)","fn"),
]
CUTS={
  "go.method/v1:treedb.dev/internal/node#Node.leafColumnarPrefixV2EnsureMeta": {
    "go_file": "internal/node/leaf.go",
    "go_file_blob": "913593ff4c8dfe486f62f51879f3d9b9e090bce6",
    "go_sha256": "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
    "go_start": 44851,
    "go_end": 46244,
    "declaration_sha256": "320eae1b686402626ca04a3c1a8d294b983190109e2009ca95c0c7553bbb850e",
    "body_sha256": "56ee541464cae886c5e6a1ef10745eec8066b0d9aa57eba526eb721635fdc5a3",
    "go_signature": "func() error",
    "role": "method"
  },
  "go.method/v1:treedb.dev/internal/node#Node.leafColumnarV2MetaOffsets": {
    "go_file": "internal/node/leaf.go",
    "go_file_blob": "913593ff4c8dfe486f62f51879f3d9b9e090bce6",
    "go_sha256": "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
    "go_start": 37871,
    "go_end": 38352,
    "declaration_sha256": "da384127042c9650fba882bcd93660eb966894800281b9cd1b158f5c0ebfa58e",
    "body_sha256": "1d34bd1bf8359c7e07ae77683b4fd967b8e2bf4920dacc58235cf4ae8617981a",
    "go_signature": "func(count uint16) (keyDirStart int, valDirStart int, flagsStart int, revisionsStart int, headerEnd int)",
    "role": "method"
  },
  "go.method/v1:treedb.dev/internal/node#Node.GetLeafValueView": {
    "go_file": "internal/node/leaf.go",
    "go_file_blob": "913593ff4c8dfe486f62f51879f3d9b9e090bce6",
    "go_sha256": "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
    "go_start": 20874,
    "go_end": 24574,
    "declaration_sha256": "55ce380bf70aa8e87acf0dc111482b8a84c62669a889265ea92ad8062f228314",
    "body_sha256": "be795649499c457ef2cf90b858b249d57cf2f65efe40532e04b2e158a9e5bd09",
    "go_signature": "func(index uint16) (val []byte, valPtr treedb.dev/engine/page.ValuePtr, flags byte, err error)",
    "role": "method"
  },
  "go.method/v1:treedb.dev/internal/node#Node.Type": {
    "go_file": "internal/node/node.go",
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "go_start": 6934,
    "go_end": 6989,
    "declaration_sha256": "77f7e506adb48e0bb2893da311dcb43ab81480cafe75e0284d64950fe1861cd6",
    "body_sha256": "b50f8d1bf4ac7dfed3ec670d94c2c33b54c916d40e358a9e52fc31f66ffd0420",
    "go_signature": "func() treedb.dev/engine/page.PageType",
    "role": "method"
  },
  "go.method/v1:treedb.dev/internal/node#Node.Count": {
    "go_file": "internal/node/node.go",
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "go_start": 12255,
    "go_end": 12304,
    "declaration_sha256": "e60712e46b58c7c33270c032b2b76a89bbba1d473c86271b614fcbd7f3a0bca7",
    "body_sha256": "230cd1a7e53e9177c41fc91c99dbdf167e2bdca0db0b711d949c235c643ed46e",
    "go_signature": "func() uint16",
    "role": "method"
  },
  "go.method/v1:treedb.dev/internal/node#Node.leafColumnar": {
    "go_file": "internal/node/node.go",
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "go_start": 7792,
    "go_end": 7926,
    "declaration_sha256": "47e7ac0edab803b4385682544cedd9b7c42113db1fc7c74c17ce71a2f52d3ace",
    "body_sha256": "dc22a1da8448ffbb45c2848ec11080cf50e393509f9ced2ef085d3498193662d",
    "go_signature": "func() bool",
    "role": "method"
  },
  "go.method/v1:treedb.dev/internal/node#Node.leafPrefixCompressed": {
    "go_file": "internal/node/node.go",
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "go_start": 7504,
    "go_end": 7654,
    "declaration_sha256": "9164f9598143acd3da1aa45d77453e57efd7bd794b7cd42c220fba6393bd0c2e",
    "body_sha256": "c643e58b32dfd2b396dd94fac92e3a257e52cda20aa73a45d2bc781527cc7ce0",
    "go_signature": "func() bool",
    "role": "method"
  },
  "go.method/v1:treedb.dev/internal/node#Node.leafPrefixV2": {
    "go_file": "internal/node/node.go",
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "go_start": 7656,
    "go_end": 7790,
    "declaration_sha256": "19413a88feb86e7ec23eab50debe282128f98f96665e413317ae7a69e8ff53f3",
    "body_sha256": "ff87ecb43a3f272f4e3a2675d29013472d18cd067408fb7121c09eb2b0ddaaea",
    "go_signature": "func() bool",
    "role": "method"
  },
  "go.method/v1:treedb.dev/internal/node#Node.leafColumnarV2": {
    "go_file": "internal/node/node.go",
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "go_start": 7928,
    "go_end": 8066,
    "declaration_sha256": "11c24197f2dd3231b9e4ec3beb73f061a0e0140fab392a825be98d135743c1b2",
    "body_sha256": "718bf0eb7b543f7e316afb8ad839602071966fb11a9397b2da631726100e7ecc",
    "go_signature": "func() bool",
    "role": "method"
  },
  "go.func/v1:treedb.dev/internal/node#getUint16At": {
    "go_file": "internal/node/node.go",
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "go_start": 2157,
    "go_end": 2262,
    "declaration_sha256": "6eb8c3c5513cf35a2503efc646cf7b443ebfed768aba11c5b7ce63562da382aa",
    "body_sha256": "42712af63c4f2e23d5c5b58bd03b6c1ede8efd80496d95598274f08e09078d64",
    "go_signature": "func(b []byte, off int) uint16",
    "role": "function"
  },
  "go.method/v1:treedb.dev/internal/node#Node.leafPackedValuePtr": {
    "go_file": "internal/node/node.go",
    "go_file_blob": "19d2e66ed14bf807759a152419c17c4abf7fd0e1",
    "go_sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "go_start": 8068,
    "go_end": 8214,
    "declaration_sha256": "2b164742abdeb64be648c0b647be1387995a11f785c4e52412ad1eacc0ba984b",
    "body_sha256": "ce3b383fc565cd8a536c36e38b33ce3dfb175cc096d96013d9cea6294c86b190",
    "go_signature": "func() bool",
    "role": "method"
  },
  "go.func/v1:treedb.dev/engine/page#DecodePackedValuePtr": {
    "go_file": "engine/page/page.go",
    "go_file_blob": "fa4c8cffe1867a3d27013114be62233a4c87cce7",
    "go_sha256": "912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40",
    "go_start": 9189,
    "go_end": 9472,
    "declaration_sha256": "60aa1af28936f5c1214dcec58f3f7b84bc1914a42e52dd4a71280672f98a507e",
    "body_sha256": "4459142d19cbc49e0e48544d77244f403ad05fb944266138706b939871d0a3fa",
    "go_signature": "func(src []byte) treedb.dev/engine/page.ValuePtr",
    "role": "function"
  },
  "go.func/v1:treedb.dev/engine/page#DecodeValuePtr": {
    "go_file": "engine/page/page.go",
    "go_file_blob": "fa4c8cffe1867a3d27013114be62233a4c87cce7",
    "go_sha256": "912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40",
    "go_start": 8064,
    "go_end": 8480,
    "declaration_sha256": "56e021a926641359ff0cc48def5d4fe983cef6da9f9cf8536095b2e0c118dec6",
    "body_sha256": "86c4d261da21d3e54b839bea2b630bc579c2b8b3c0b6a936e06123b1051daf8b",
    "go_signature": "func(buf []byte) treedb.dev/engine/page.ValuePtr",
    "role": "function"
  }
}

def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def require(ok,reason):
    if not ok:raise RuntimeError(reason)

def census(ns,checked,receipt,source,pins):
    need=ns["need"]
    root=ns["checked_original_declaration"](checked["packages"],receipt)
    f=checked.get("focused_source_calls")
    need(isinstance(f,dict) and f.get("root")==ROOT and f.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         f.get("root_cuts_only") is True and f.get("root_cut_local_ir_requested") is True and not any(f.get(k) for k in ("root_cut_fragment_requested","root_observation_requested","root_observation","root_fragment","local_body_requested","local_body","local_fragment_requested","local_fragment")),
         "different exact explicit Node traversal method-local IR mode")
    if not f.get("complete_root_cut_census",False):
        need(f.get("status") in ("incomplete","root_unavailable") and isinstance(f.get("failure"),str) and 0<len(f["failure"])<=4096 and
             not any(f.get(k) for k in ("bodies","sites","cut_declarations","root_cut_local_ir")),"different closed incomplete Node traversal source boundary")
        return {"complete":False,"status":f["status"],"exact_first_boundary":f["failure"],"execution_authority":False,"emission_authority":False}
    need(root is not None and root.get("go_signature")==SIG and f.get("bodies")==[root] and f.get("status")=="complete_root_cut_census" and not f.get("failure"),
         "different exact checked original Node callback root")
    raw=ns["under"](source,ROOT_FILE).read_bytes()
    need(len(raw)==82913 and blob(raw)==ROOT_BLOB and sha(raw)==ROOT_SHA and pins.get(ROOT_FILE)==ROOT_SHA and sha(raw[27296:29855])==DECL_SHA,
         "different actual original Node traversal source")
    need(raw[27296:27367].startswith(b"func (n *Node) ForEachLeafValuePtr(fn func(page.ValuePtr) error) error {") and
         raw[29525:29532]==raw[29799:29806]==b"fn(ptr)","different exact callback source identity")
    cuts=f.get("cut_declarations")
    need(isinstance(cuts,list) and [c.get("id") for c in cuts]==sorted(CUTS) and len(cuts)==13,"different exact sorted immediate Node traversal cut roster")
    owners={}
    for c in cuts:
        p=CUTS[c["id"]]
        need(all(c.get(k)==v for k,v in p.items() if k!="go_file_blob") and c.get("generic") is False and c.get("status")=="source_checked_unprobed",
             "different exact checked traversal cut identity/source/signature: "+c["id"]+" "+str(c.get("go_signature",""))[:512])
        owner=c["id"].split(":",1)[1].split("#",1)[0]
        if owner not in owners:
            matched=[q for q in checked["packages"] if q.get("package")==owner]
            need(len(matched)==1 and matched[0].get("status")=="source_typechecked","different actual selected direct cut source owner")
            owners[owner]=matched[0]
        need([d for d in owners[owner]["declarations"] if d.get("id")==c["id"]]==[c],"different checked direct cut declaration owner inverse")
        b=ns["under"](source,p["go_file"]).read_bytes()
        need(blob(b)==p["go_file_blob"] and sha(b)==pins.get(p["go_file"])==p["go_sha256"] and
             sha(b[p["go_start"]:p["go_end"]])==p["declaration_sha256"],"different exact selected direct cut source bytes")
    sites=f.get("sites")
    need(isinstance(sites,list) and len(sites)==31 and [x["site"]["go_start"] for x in sites]==[a for a,_,_,_ in SITES],
         "different exact ordered original Node traversal source calls")
    selections={};kinds={};used=set()
    for item,(a,b,text,name) in zip(sites,SITES):
        row=item["site"]
        need(row.get("owner")==ROOT and row.get("go_file")==ROOT_FILE and row.get("go_sha256")==ROOT_SHA and
             row.get("go_start")==a and row.get("go_end")==b and raw[a:b]==text and row.get("call_sha256")==sha(text) and
             row.get("invocation")=="call" and not row.get("generic") and not row.get("closure_depth"),
             "different actual Node traversal exact source site span")
        k=row.get("kind");kinds[k]=kinds.get(k,0)+1
        if name.startswith("n."):
            method=name[2:];target="go.method/v1:"+OWNER+"#Node."+method
            sel=row.get("selection")
            need(k=="direct_method" and item.get("boundary")=="explicit_root_cut" and row.get("target")==target and target in CUTS and
                 row.get("target_package")==OWNER and row.get("target_name")==method and row.get("receiver")==RECEIVER and
                 isinstance(sel,list) and len(sel)==1 and type(sel[0]) is int and sel[0]>=0 and row.get("selection_indirect") is True,
                 "different exact checked traversal method receiver/selection")
            need(target not in selections or selections[target]==sel,"different repeated checked traversal method selection")
            selections[target]=sel;used.add(target)
        elif name in ("getUint16At","page.DecodePackedValuePtr","page.DecodeValuePtr"):
            owner=OWNER if name=="getUint16At" else "treedb.dev/engine/page";method=name.rsplit(".",1)[-1]
            target="go.func/v1:"+owner+"#"+method
            need(k=="direct_function" and item.get("boundary")=="explicit_root_cut" and row.get("target")==target and target in CUTS and
                 row.get("target_package")==owner and row.get("target_name")==method and not row.get("receiver") and not row.get("selection"),
                 "different exact checked traversal direct function")
            used.add(target)
        elif name=="fn":
            need(k=="indirect" and item.get("boundary")=="indirect" and row.get("target_name")=="fn" and row.get("target_package")==OWNER and not row.get("target") and
                 not row.get("receiver") and not row.get("selection"),"different exact caller-owned callback source effect")
        else:
            need((name=="len" and k=="builtin" and row.get("target_name")=="len" or name in ("int","uint16") and k=="conversion" and not row.get("target_name")) and
                 not item.get("boundary") and not row.get("target") and not row.get("target_package") and not row.get("receiver") and not row.get("selection"),
                 "different exact traversal builtin/conversion source")
    need(used==set(CUTS) and kinds=={"direct_method":11,"direct_function":5,"conversion":7,"builtin":6,"indirect":2},
         "different complete actual traversal call kind/source inverse")
    return {"complete":True,"status":f["status"],"source_root":root,"root":ROOT,"direct_cuts":cuts,"source_calls":sites,"call_counts":kinds,
            "callback_source":{"go_type":"func(treedb.dev/engine/page.ValuePtr) error","sites":[29525,29799],"indirect_caller_effect_only":True},
            "startup_authority":False,"provider_authority":False,"execution_authority":False,"emission_authority":False,"layout_authority":False}

def matcher(ns,checked,receipt,source,pins):
    need,ProbeError=ns["need"],ns["ProbeError"]
    actual=census(ns,checked,receipt,source,pins)
    if not actual["complete"]:return {**actual,"method_local_ir_requested":True,"method_local_ir_status":"source_boundary","local_ir_independently_verified":False}
    ir=checked["focused_source_calls"].get("root_cut_local_ir")
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and ir.get("root")==ROOT and ir.get("declaration")==actual["source_root"] and
         ir.get("startup_expanded") is False and ir.get("emission_authority") is False and ir.get("provider_authority") is False and not ir.get("fragment"),
         "different actual explicit original Node traversal method local IR receipt")
    def reject(mutate,reason):
        bad=copy.deepcopy(checked);mutate(bad)
        try:census(ns,bad,receipt,source,pins)
        except ProbeError as e:need(str(e)==reason or reason.startswith("different exact checked traversal cut identity") and str(e).startswith(reason),"different copied source refusal");return True
        raise ProbeError("accepted copied Node traversal source contradiction")
    def order(q):q["focused_source_calls"]["sites"].reverse()
    def receiver(q):q["focused_source_calls"]["sites"][0]["site"]["receiver"]="*treedb.dev/internal/node.Unrelated"
    def callback(q):next(x["site"] for x in q["focused_source_calls"]["sites"] if x["site"]["go_start"]==29525)["kind"]="direct_function"
    def signature(q):q["focused_source_calls"]["cut_declarations"][0]["go_signature"]="func() bool"
    controls={"order":reject(order,"different exact ordered original Node traversal source calls"),
              "receiver":reject(receiver,"different exact checked traversal method receiver/selection"),
              "callback":reject(callback,"different exact caller-owned callback source effect"),
              "cut_signature":reject(signature,"different exact checked traversal cut identity/source/signature:")}
    def refusal(q):
        need(q.get("status")=="refused" and isinstance(q.get("failure"),str) and 0<len(q["failure"])<=4096 and
             all(type(q.get(k)) is int and q[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
             not any(q.get(k) for k in ("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","terminator_rows","returns","fragment")),
             "different exact zero-row local Node traversal refusal")
    if ir.get("status")=="refused":
        refusal(ir);bad=copy.deepcopy(ir);bad["instructions"]=1
        try:refusal(bad)
        except ProbeError as e:need(str(e)=="different exact zero-row local Node traversal refusal","different copied zero-row refusal");controls["nonempty_refusal"]=True
        else:raise ProbeError("accepted copied nonzero local refusal")
    else:
        need(ir.get("status")=="local_ir_checked","different actual local Node traversal status")
    return {**actual,"receipt_controls":controls,"method_local_ir_requested":True,"method_local_ir_status":ir["status"],
            "exact_first_boundary":ir.get("failure"),"method_local_ir":ir,"local_ir_independently_verified":False}

def main():
    path=HERE/BASE;require(path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different physical prior source verifier")
    raw=path.read_bytes()
    repo=HERE.parents[1]
    tracked=subprocess.run(["git","--no-replace-objects","-C",str(repo),"rev-parse","HEAD:scripts/verify/"+BASE],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False)
    require(blob(raw)==BASE_BLOB and tracked.returncode==0 and not tracked.stderr and tracked.stdout.strip().decode()==BASE_BLOB,"different exact prior source verifier bytes")
    text=raw.decode()
    def replace(old,new,count):
        nonlocal text
        require(text.count(old)==count,"different exact frozen source verification specialization seam")
        text=text.replace(old,new)
    replace("rg-valuelog-summary-decode-root-cut-probe","rg-node-foreach-leaf-value-ptr-source-probe",5)
    replace('ORIGINAL = "internal/valuelog/vptr_summary.go"','ORIGINAL = '+repr(ROOT_FILE),1)
    replace('ORIGINAL_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"','ORIGINAL_BLOB = '+repr(ROOT_BLOB),1)
    replace("len(data)==17624","len(data)==82913",1)
    replace("f03c5b9e9ee1783c7e8224ab7c95338d6e6532e5","630c36f78f28868bd5e39577ccd730702dfc908b",1)
    replace('"treedb.dev/internal/valuelog"','"treedb.dev/internal/node"',5)
    replace('"internal/valuelog"','"internal/node"',1)
    replace('"vptr_summary.go" in valuelog_go_files and Path(WRAPPER).name in valuelog_go_files','"leaf.go" in valuelog_go_files and "node.go" in valuelog_go_files',1)
    replace("valuelog_go_files","node_go_files",7)
    replace('for owner,file in (("treedb.dev/engine/page","value_log.go"),("treedb.dev/internal/crc","crc.go")):',
            'for owner,file in (("treedb.dev/engine/page","page.go"),):',1)
    replace('for stock,file in (("errors","errors.go"),("encoding/binary","binary.go")):',
            'for stock,file in ():',1)
    replace('row.get("role")=="function"','row.get("role")=="method"',1)
    replace('"--archive-admission-focus-cuts-only"','"--archive-admission-focus-cut-local-ir"',1)
    replace('not admission.get("diagnostic_local_body") and admission.get("diagnostic_focus_cuts_only") is True and admission.get("typecheck_started") is False',
            'not admission.get("diagnostic_local_body") and not admission.get("diagnostic_focus_cuts_only") and admission.get("diagnostic_focus_cut_local_ir") is True and not admission.get("diagnostic_focus_cut_fragment") and not admission.get("diagnostic_focus_root_observation") and admission.get("typecheck_started") is False',1)
    replace("original_summary_decoder","original_node_foreach_leaf_value_ptr",3)
    replace("rg-fresh-original-valuelog-summary-decoder-root-cut/v1","rg-original-node-foreach-leaf-value-ptr-source/v1",1)
    replace("complete_immediate_checked_source_cuts_only","actual_method_local_ir_attempt_no_emission",2)
    replace("source_boundary_observed_no_complete_root_cuts","actual_method_local_ir_attempt_source_boundary",1)
    replace('exit_code = 0 if report["outcome"]=="original_node_foreach_leaf_value_ptr_actual_method_local_ir_attempt_no_emission" else 1',
            'exit_code = 0 if report["outcome"] in ("original_node_foreach_leaf_value_ptr_actual_method_local_ir_attempt_no_emission","original_node_foreach_leaf_value_ptr_actual_method_local_ir_attempt_source_boundary") and report.get("archive_admission",{}).get("focused_source_calls") is not None else 1',1)
    scope={"__file__":str(path),"__name__":"retained_source_diagnostic_definitions"}
    exec(compile(text,str(path),"exec"),scope,scope)
    scope.update({"ORIGINAL_ID":ROOT,"ORIGINAL_SIGNATURE":SIG,"OWNER":OWNER,"DECL_START":27296,"DECL_END":29855,"DECL_SHA":DECL_SHA,"BODY_SHA":BODY_SHA,
                  "COMPILER_PARENT":PARENT,"COMMAND":COMMAND,"COMMAND_BYTES":COMMAND_BYTES,"WRAPPER":None,"WRAPPER_BYTES":None,
                  "ADDITIONS":{COMMAND:COMMAND_BYTES},"STATUS":b"?? "+COMMAND.encode()+b"\n","SITES":[(a,b,raw) for a,b,raw,_ in SITES],"CUTS":CUTS,"STOCK_SOURCE_PINS":{}})
    scope["verified_focus"]=lambda checked,receipt,source,pins:matcher(scope,checked,receipt,source,pins)
    return scope["main"]()
if __name__=="__main__":sys.exit(main())
