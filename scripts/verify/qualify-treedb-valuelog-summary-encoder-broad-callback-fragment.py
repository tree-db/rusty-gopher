#!/usr/bin/env python3
"""Fresh pinned original encoder source fragment, with explicit typed cuts.

The earlier exact complete source/ordinary IR matcher is authenticated and
used as definitions only. This is a distinct compiler emission observation.
No original Go encoder, native DB, Rust application, or writer is executed.
"""
import base64
import copy
import hashlib
import json
from pathlib import Path
import re
import runpy
import sys

HERE=Path(__file__).resolve(strict=True).parent
PRIOR_PATH=HERE/"qualify-treedb-valuelog-summary-encoder-broad-callback-ir.py"
PRIOR_BLOB="79d1c65a3d8621433fb47d68c6cb25fae378824a"
COMPILER_PARENT="bf7b6633aedb6d97fe9e5393a102370066ca4ee3"
HEAP_PROFILE="go1.26.3-linux-amd64-v1-heap"
HEAP_FLAG="-gcflags=all=-d=variablemakethreshold=0"
HEAP_PINS={
 "runtime/slice.go":"90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
 "runtime/msize.go":"0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd",
 "runtime/malloc.go":"67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
 "internal/runtime/gc/sizeclasses.go":"7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c",
 "internal/runtime/gc/malloc.go":"889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c",
 "cmd/compile/internal/ssagen/ssa.go":"d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe",
 "cmd/compile/internal/base/flag.go":"796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73",
}
STOCK_PINS={
 "encoding/binary/binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
 "encoding/binary/native_endian_big.go":"cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8",
 "encoding/binary/native_endian_little.go":"b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f",
 "encoding/binary/varint.go":"8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726",
 "slices/slices.go":"8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
 "slices/iter.go":"986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
 "slices/sort.go":"e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
 "slices/zsortanyfunc.go":"50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
 "slices/zsortordered.go":"f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9",
 "cmp/cmp.go":"9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b",
}
STOCK_SELECTED={"encoding/binary":{"binary.go","native_endian_little.go","varint.go"},
                "slices":{"slices.go","iter.go","sort.go","zsortanyfunc.go","zsortordered.go"},"cmp":{"cmp.go"}}
RUNTIME={"go_memory.rs":"go_memory.rs","go_callable.rs":"typed_ir_callable.rs",
         "go_interface.rs":"go_interface.rs","go_interface_std.rs":"go_interface_std.rs","go_fmt_scalar.rs":"go_fmt_scalar.rs"}
RETAINED=None

def sha(raw):return hashlib.sha256(raw).hexdigest()
def git_blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()

def prior_definitions():
    raw=PRIOR_PATH.read_bytes()
    if git_blob(raw)!=PRIOR_BLOB:raise RuntimeError("different exact earlier broad checked encoder source/IR witness")
    text=raw.decode()
    pairs=[('and not f.get("root_observation_fragment_requested")','and f.get("root_observation_fragment_requested") is True'),
           ('not ir.get("fragment") and not ir.get("root_callback")','not ir.get("root_callback")')]
    for old,new in pairs:
        if text.count(old)!=1:raise RuntimeError("different exact prior source/IR observation definition seam")
        text=text.replace(old,new,1)
    ns={"__file__":str(PRIOR_PATH),"__name__":"authenticated_prior_broad_encoder_ir_definitions"}
    exec(compile(text,str(PRIOR_PATH),"exec"),ns,ns)
    return ns
BROAD=prior_definitions()
PRIOR=BROAD["PRIOR"]

def verify_fragment(ns,focus,r):
    need=ns["need"]
    ir=focus["root_observation"]
    need(isinstance(r,dict) and r.get("schema")=="go2rust-focused-broad-callback-fragment/v1" and
         r.get("root")==focus["bodies"][0] and r.get("callback")==ir["root_callback_broad"] and
         all(r.get(k) is False for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")),
         "different exact checked source/private fragment receipt")
    ident=lambda v:isinstance(v,str) and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",v) is not None
    need(all(ident(r.get(k)) for k in ("root_symbol","closure_symbol","package_module")) and r["root_symbol"]!=r["closure_symbol"],
         "different exact generated frame symbols")
    files={}
    for name,field,hashfield in (("root.rs","root_rust","root_sha256"),("closure.rs","closure_rust","closure_sha256"),
          ("go_memory_types.rs","types_rust","types_sha256"),("go_root_observation_abi.rs","trait_rust","trait_sha256")):
        raw=r[field].encode("utf-8")
        need(0<len(raw)<=512<<10 and sha(raw)==r.get(hashfield),"different actual generated source bytes")
        files[name]=raw
    for key in ("root","closure"):
        need(r[key+"_rust"].startswith("pub fn "+r[key+"_symbol"]+"<Cut: crate::go_root_observation_abi::RootCuts>("),
             "different actual generated root and closure signatures")
    records=r.get("records")
    need(isinstance(records,list) and 1<=len(records)<=256,"different complete concrete record roster")
    names=set();types={}
    rebuilt=[]
    for row in records:
        ident_id=row["type_id"];name=row["rust_name"]
        need(type(ident_id) is int and 0<ident_id<=4096 and name=="Record_"+str(ident_id) and name not in names and
             isinstance(row.get("fields"),list) and len(row["fields"])<=128,"different exact generated nominal record identity")
        names.add(name)
        if row.get("go_owner"):
            need(row["go_type"] not in types,"duplicate actual named source record")
            types[row["go_type"]]=name
        lines=["#[allow(non_camel_case_types)]","#[derive(Clone, Default)]","pub struct "+name+" {"]
        for j,field in enumerate(row["fields"]):
            n=field["rust_name"]
            need(field["ordinal"]==j and ident(n) and n.startswith("f_"+str(j)+"_g_") and isinstance(field["rust_type"],str) and
                 "\n" not in field["rust_type"] and "\r" not in field["rust_type"] and len(field["rust_type"])<=8192,
                 "different exact generated record field ABI")
            lines.append("    pub "+n+": "+field["rust_type"]+",")
        raw=("\n".join(lines+["}"])+"\n").encode()
        need(sha(raw)==row["rust_sha256"],"different individual generated record source")
        rebuilt.append(raw+b"\n")
    need(b"".join(rebuilt)==files["go_memory_types.rs"],"different complete generated record source module")
    nominal=lambda name:"crate::go_memory_types::"+types[name]
    slice_t=lambda inner:"crate::go_memory::Slice<"+inner+">"
    ptr_t=lambda inner:"crate::go_memory::Ptr<"+inner+">"
    error="crate::go_interface::InterfaceValue"
    record="treedb.dev/internal/valuelog.Record"
    valueptr="treedb.dev/engine/page.ValuePtr"
    node="treedb.dev/internal/node.Node"
    need(all(n in types for n in (record,valueptr,node)),"missing actual complete original nominal records")
    byte=slice_t("u8")
    callback="crate::go_callable::Func<("+nominal(valueptr)+",), "+error+">"
    norm=lambda v:v.replace("[]uint8","[]byte")
    def abi(row,go,rust):return isinstance(row,dict) and set(row)=={"go_type","rust_type"} and norm(row["go_type"])==go and row["rust_type"]==rust
    def args(rows,wants):return isinstance(rows,list) and len(rows)==len(wants) and all(abi(x,*y) for x,y in zip(rows,wants))
    need(args(r["params"],[("[]byte",byte),("[]"+record,slice_t(nominal(record)))]) and
         args(r["results"],[("[]byte",byte),("bool","bool")]),"different exact original encoder result and descriptor ABI")
    byid={d["id"]:d for d in focus["cut_declarations"]}
    need(len(byid)==8,"different original checked caller-cut declaration roster")
    wants={
      "IsEncodedPayload":(None,[("[]byte",byte)],[("bool","bool")]),
      "HasCompactLeafLogPayload":(None,[("[]byte",byte)],[("bool","bool")]),
      "decodeCompactLeafLogPayloadTo":(None,[("[]byte",byte),("[]byte",byte)],[("[]byte",byte),("bool","bool"),("bool","bool"),("error",error)]),
      "NewNodeView":(None,[("[]byte",byte)],[(node,nominal(node))]),
      "Type":(("*"+node,ptr_t(nominal(node))),[],[("treedb.dev/engine/page.PageType","u16")]),
      "ForEachLeafValuePtr":(("*"+node,ptr_t(nominal(node))),[("func("+valueptr+") error",callback)],[("error",error)]),
      "IsValueLogFileID":(None,[("uint32","u32")],[("bool","bool")]),
      "Checksum":(None,[("[]byte",byte)],[("uint32","u32")]),
    }
    trait=["pub trait RootCuts: 'static {"]
    seen=set();cuts=r.get("cuts")
    need(isinstance(cuts,list) and len(cuts)==len(byid),"different exact typed caller-cut roster")
    for cut in cuts:
        decl=cut["declaration"];id=decl["id"];name=decl["function"]
        need(id in byid and byid[id]==decl and id not in seen and name in wants and cut.get("needs_independent_implementation") is True,
             "different exact checked caller-cut declaration")
        seen.add(id)
        rows=[s for s in ir["root_callback_broad"]["sites"] if s["source"].get("target")==id]
        need(rows and cut["calls"]==len(rows) and all(s["target_instance"]==cut["instance"] and s["target_symbol"]==cut["symbol"] for s in rows),
             "different actual physical caller-cut identity")
        expected_name="cut_g_"+name+"_"+sha(id.encode())[:16]
        need(cut["rust_name"]==expected_name,"different exact stable typed cut Rust name")
        receiver,params,results=wants[name]
        need((receiver is None and not cut.get("receiver") or receiver is not None and abi(cut.get("receiver"),*receiver)) and
             args(cut["params"],params) and args(cut["results"],results),"different exact original typed caller-cut ABI")
        declarations=(["receiver: "+receiver[1]] if receiver else [])+["arg"+str(j)+": "+x[1] for j,x in enumerate(params)]
        returns=[x[1] for x in results]
        ret=returns[0] if len(returns)==1 else "("+", ".join(returns)+")"
        trait.append("    fn "+expected_name+"("+", ".join(declarations)+") -> "+ret+";")
    need(seen==set(byid) and [x["declaration"]["id"] for x in cuts]==sorted(seen) and
         ("\n".join(trait+["}"])+"\n").encode()==files["go_root_observation_abi.rs"],"different complete typed caller-cut trait source")
    need(r.get("stock_source_sha256")==STOCK_PINS,"different exact selected stock source hashes")
    for key in ("stock_selected_go_files","stock_compiled_go_files"):
        actual=r.get(key)
        need(isinstance(actual,dict) and set(actual)==set(STOCK_SELECTED) and all(
            len(actual[p])==len(wants) and {Path(x).name for x in actual[p]}==wants for p,wants in STOCK_SELECTED.items()),
            "different exact selected/compiled stock source roster")
    heap=r["heap_receipt"].encode("utf-8")
    need(r["heap_profile"]==HEAP_PROFILE and sha(heap)==r["heap_sha256"] and
         json.loads(heap)=={"profile":HEAP_PROFILE,"oracle_go_flag":HEAP_FLAG,"go_source_sha256":HEAP_PINS},
         "different exact authenticated heap profile")
    repo=HERE.parents[1]
    assets=r.get("runtime_sources")
    need(isinstance(assets,list) and len(assets) in (len(RUNTIME),len(RUNTIME)+1),"different actual runtime source roster")
    for asset in assets:
        name=asset["path"];raw=asset["source"].encode("utf-8")
        need(name not in files and 0<len(raw)<=512<<10 and sha(raw)==asset["sha256"] and (name in RUNTIME or name=="typed_ir_runtime.rs"),
             "different exact actual runtime source")
        if name in RUNTIME:
            expected=(repo/"internal/compiler/runtime"/RUNTIME[name]).read_bytes()
        else:
            raw_go=(repo/"internal/compiler/typed_ir_rust.go").read_bytes()
            seam=b"const typedIRRustRuntime = `"
            need(raw_go.count(seam)==1,"different exact primitive runtime source seam")
            expected=raw_go.split(seam,1)[1].split(b"`",1)[0]
        need(raw==expected,"different tracked actual runtime source bytes")
        files[name]=raw
    need(set(RUNTIME).issubset(files),"missing complete actual runtime source assets")
    files["encoder-fragment.json"]=(json.dumps(r,indent=2,sort_keys=True)+"\n").encode()
    return files

def matcher(ns,checked,receipt,source,pins):
    global RETAINED
    need=ns["need"]
    out=BROAD["matcher"](ns,checked,receipt,source,pins)
    if not out.get("complete") or not out.get("root_observation",{}).get("verified_cfg"):return out
    focus=checked["focused_source_calls"]
    fragment=focus["root_observation"].get("fragment")
    need(isinstance(fragment,dict),"missing explicit original broad callback fragment observation")
    if fragment.get("status")!="fragment_rendered":
        need(fragment.get("status")=="refused" and isinstance(fragment.get("failure"),str) and fragment["failure"] and
             not fragment.get("broad_callback") and not fragment.get("receipt") and not fragment.get("callback"),
             "different honest original broad callback rendering refusal")
        out["root_fragment"]={"status":"refused","reason":fragment["failure"],"execution":False}
        return out
    need(not fragment.get("failure") and not fragment.get("receipt") and not fragment.get("callback"),
         "different actual explicit broad fragment ownership")
    r=fragment.get("broad_callback")
    files=verify_fragment(ns,focus,r)
    def refuses(mutate,reason):
        changed=copy.deepcopy(r);mutate(changed)
        try:verify_fragment(ns,focus,changed)
        except ns["ProbeError"] as exc:
            need(str(exc)==reason,"different exact copied emitted-source receipt refusal");return True
        raise ns["ProbeError"]("incorrect copied original encoder emitted-source receipt accepted")
    controls={
      "different_root_source_hash":refuses(lambda x:x.__setitem__("root_sha256","0"*64),"different actual generated source bytes"),
      "different_cut_physical_symbol":refuses(lambda x:x["cuts"][0].__setitem__("symbol",x["cuts"][0]["symbol"]+1000),"different actual physical caller-cut identity"),
      "missing_stock_pin":refuses(lambda x:x["stock_source_sha256"].pop("cmp/cmp.go"),"different exact selected stock source hashes"),
    }
    RETAINED=files
    out["root_fragment"]={"status":"fragment_rendered","root_symbol":r["root_symbol"],"closure_symbol":r["closure_symbol"],
       "root_bytes":len(files["root.rs"]),"root_sha256":r["root_sha256"],"closure_bytes":len(files["closure.rs"]),"closure_sha256":r["closure_sha256"],
       "types_sha256":r["types_sha256"],"trait_sha256":r["trait_sha256"],"heap_sha256":r["heap_sha256"],
       "cuts":len(r["cuts"]),"records":len(r["records"]),"stock_source_pins":len(r["stock_source_sha256"]),
       "source_files":{k:{"bytes":len(v),"sha256":sha(v)} for k,v in sorted(files.items())},"receipt_controls":controls,
       "generated_source_only":True,"execution":False}
    return out

def publish_exact_public_generated_source(out):
    if RETAINED is None:raise RuntimeError("missing successful exact generated source bytes")
    result=json.loads((out/"RESULT.json").read_text())
    if result["outcome"]!="original_summary_encoder_fragment_private_root_fragment_rendered_no_execution":
        raise RuntimeError("different exact successful source-only result")
    files=RETAINED
    if not 10<=len(files)<=11 or any(not re.fullmatch(r"[-a-z_]+[.](?:rs|json)",name) or not 0<len(raw)<=512<<10 for name,raw in files.items()) or sum(map(len,files.values()))>2<<20:
        raise RuntimeError("different bounded complete public generated source roster")
    manifest=(json.dumps({"schema":"rg-retained-public-fragment-bundle/v1","files":{name:{"bytes":len(raw),"sha256":sha(raw),"base64":base64.b64encode(raw).decode()} for name,raw in sorted(files.items())}},
                         sort_keys=True,separators=(",",":"))+"\n").encode()
    if len(manifest)>3<<20:raise RuntimeError("different bounded public source bundle")
    stage=out/"fragment-assets-stage";final=out/"fragment-assets"
    if stage.exists() or final.exists():raise RuntimeError("source fragment asset path not fresh")
    stage.mkdir(mode=0o700)
    for name,raw in sorted(files.items()):
        with (stage/name).open("xb") as handle:handle.write(raw)
    stage.rename(final)
    width=3072
    print(json.dumps({"retained_public_source_bundle":{"encoding":"base64","manifest_bytes":len(manifest),"manifest_sha256":sha(manifest),
      "chunk_bytes":width,"chunks":(len(manifest)+width-1)//width,
      "files":{name:{"bytes":len(raw),"sha256":sha(raw)} for name,raw in sorted(files.items())}}},sort_keys=True))
    for offset in range(0,len(manifest),width):
        chunk=manifest[offset:offset+width]
        print(json.dumps({"retained_public_source_chunk":{"offset":offset,"bytes":len(chunk),"sha256":sha(chunk),"base64":base64.b64encode(chunk).decode()}},sort_keys=True))

if __name__=="__main__":
    helper=runpy.run_path(str(HERE/"retained-root-cut-source-census-support.py"))
    token="rg-valuelog-summary-encoder-broad-fragment-probe"
    old_token="rg-valuelog-summary-encoder-root-cut-probe"
    command=PRIOR["COMMAND"].replace(old_token,token)
    wrapper="internal/valuelog/rg_value_ptr_summary_encoder_broad_fragment_probe.go"
    old_name=b"RGValuePtrSummaryEncoderRootCutProbe";new_name=b"RGValuePtrSummaryEncoderBroadFragmentProbe"
    status=helper["run_source_census"]({
        "root_id":PRIOR["ROOT"],"root_role":"function","root_signature":PRIOR["ROOT_SIGNATURE"],
        "decl_start":PRIOR["DECL_START"],"decl_end":PRIOR["DECL_END"],"decl_sha256":PRIOR["DECL_SHA"],"body_sha256":PRIOR["BODY_SHA"],"decl_blob":PRIOR["DECL_BLOB"],
        "command":command,"command_bytes":PRIOR["COMMAND_BYTES"].replace(old_name,new_name),
        "wrapper":wrapper,"wrapper_bytes":PRIOR["WRAPPER_BYTES"].replace(old_name,new_name),
        "sites":[row[:3] for row in PRIOR["EXPECTED"]],"cuts":PRIOR["CUTS"],"stock_source_pins":dict(STOCK_PINS,**HEAP_PINS),
        "outcome_prefix":"original_summary_encoder_fragment","compiler_parent":COMPILER_PARENT,
        "observe_root":True,"emit_root":True,"report_schema":"rg-fresh-original-valuelog-summary-encoder-broad-callback-fragment/v1",
        "observation_kind":"callback","append_profile":HEAP_PROFILE,
    },matcher)
    if status==0:
        i=sys.argv.index("--out")
        publish_exact_public_generated_source(Path(sys.argv[i+1]))
    sys.exit(status)
