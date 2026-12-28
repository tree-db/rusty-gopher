#!/usr/bin/env python3
"""Fresh actual original Set emitted source only, not a native/Rust application."""
import base64, copy, hashlib, importlib.util, json, os, re, stat, sys, tempfile
from pathlib import Path
PRIOR="qualify-treedb-valuelog-set-summary-map-root-cut-source.py"
PRIOR_BLOB="87c9a73404c5cb36c8892b01c7d297243f3b7365"
PARENT="62ddad9a036728da91448655a19aa74700deee43"
OUTCOME="original_set_summary_selected_map_emitted_private_selected_map_fragment_rendered_no_execution"
OWNER="treedb.dev/internal/valuelog"
ERROR_RT="crate::go_interface::InterfaceValue"
RECORD_PINS={"File":{"file":"internal/valuelog/manager.go","a":4373,"b":10631,"h":"b3596fe26c089f6d98f085e2ab2f3ddeb49d91156cce4c6cf9a9114cce1a8b88","fields":["ID","Path","File","sharedFile","remote","manager","RefCount","IsZombie","retryDeletePending","stableIdentity","stableNamespace","stableObserved","pendingRetiredReconcile","registeredParentIdentity","retirementIdentity","deletionAdmissions","deletionDone","retirementParentMu","retirementParent","retirementParentIdentity","retirementParentReleased","currentWritable","dictLookup","templateLookup","templateDecodeOpts","templateDefCache","cipher","compactLeafPayloadAllowed","compactLeafPayloadAllowedSet","cacheMu","groupedMu","scratchMu","cacheStart","cacheK","cacheFlags","cacheLen","cacheOffs","cacheRaw","decodeScratch","decodeScratchSpare","cacheRawPooled","groupedFrameCacheEntries","groupedFrameCacheMaxRaw","groupedFrameCacheMaxBytes","groupedFrameCacheBudget","groupedFrameCache","closed","closeMu","closeErr","closeReceipt","terminalParent","constructionParents","constructionParentAttempted","terminalParentAttempted","constructionParentErrors","terminalParentErr","producerMetadata","producerCharge","terminalNext","terminalMu","terminalAttempted","terminalErr","failureNext","failureRegistered","closeAttempted","terminalWalk","producerDetached","sealedPromotionState","producerDeleteGuards","deleteMu","deleteCompleted","mmapData","fileSize","verifiedFileSize","remapMu","remapRequested","remapWorkers","currentMappingV6","legacyMappingV6","deadMappings","deadMappedBytes","remapCount","deadMappingsCount","sealedMapDeniedByCount","sealedMapDeniedByBytes","sealedLazyMmapDenied","sealedCodecFlags","sealedLazyMmapDeniedCountCap","sealedLazyMmapDeniedBytesCap","mmapReadHits","mmapReadHitShards","mmapReadMissNoMapping","mmapReadMissOutOfRange","mmapReadMissDeadMappingCap","mmapReadFallbackReadAt","readRecordCRCChecks"]},"Set":{"file":"internal/valuelog/manager.go","a":62389,"b":62598,"h":"574e880aa6a76c5a8d1bdcae688438c3bb7e3a41c1b2f770e7cc41516625a46c","fields":["releaseMu","retentionShape","retentionKnown","Files","RefCount","disableReadChecksum"]},"fileNotFoundError":{"file":"internal/valuelog/errors.go","a":523,"b":587,"h":"35cd16ee2bd7ea19d35a98b92890fab57068faaf105ed646644e1f982781b2eb","fields":["id","inSnapshot"]},"ValuePtr":{"file":"engine/page/page.go","a":2142,"b":2206,"h":"ff13da6edfe7c10cf4b0f9693f137ba89ddfe3972b51274ed51994186c6a7d20","fields":["Offset","Length","FileID"]},"LeafFrameValuePtrSummary":{"file":"internal/valuelog/vptr_summary.go","a":1238,"b":1397,"h":"d8f3e02794bc11c9b2931fe25341d74f210daa65a909cd78b5064a61696f4b63","fields":["K","DistinctFileIDs","Entries","ptrArena"]},"LeafFrameValuePtrEntry":{"file":"internal/valuelog/vptr_summary.go","a":751,"b":826,"h":"0a9b4818a4dc6a0c465c278c7b12ccf761ab296e7db5c0c7d0e4e51c64a2473c","fields":["SubIndex","Ptrs"]}}
RUNTIME_PINS={
 "go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
 "go_callable.rs":(4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"),
 "go_interface.rs":(21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"),
 "go_interface_std.rs":(27581,"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"),
 "go_fmt_scalar.rs":(77657,"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"),
 "go_map.rs":(6971,"1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"),
 "typed_ir_runtime.rs":(279,"0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"),
}
REQUIRED=set(RUNTIME_PINS)-{"typed_ir_runtime.rs"}
EXPECTED_MAP={"nil_guard":1,"nil_return":2,"lookup":4,"absent_guard":4,"absent_return":5,"cut_return":7,"map_field_ordinal":3,"map_field":7,"map_index":10,"map_value":6,"key_value":7,"element":8,"ok":9,"element_local":9,"ok_local":10,"caller_error_symbol":8,"caller_error_load":4,"fresh_error_record":15,"fresh_error_box":16,"fresh_error_inputs":[13,14],"fresh_error_keys":[[0],[1]],"nil_targets":[2,3],"absent_targets":[5,6]}
def need(ok,reason):
    if not ok:raise ValueError(reason)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def git(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+bytes(1)+b).hexdigest()
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different actual physical source/receipt file")
    return p.read_bytes()
def module(path,want=None):
    b=physical(path)
    if want is not None:need(git(b)==want,"different authenticated prior source matcher")
    spec=importlib.util.spec_from_file_location("new_set_source_only_support_"+path.stem.replace("-","_"),path)
    m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);return m
def abi(go,rust):return {"go_type":go,"rust_type":rust}
def verify_fragment(f,local,source,prior):
    need(f["schema"]=="go2rust-focused-root-cut-rust-fragment/v1" and f["root"]==prior.ROOT and f["status"]=="fragment_rendered" and not f.get("failure") and f["full_root_control"] is True and all(f[k] is False for k in ("error_nilness_only","full_go_layout","cut_implementation_authority","application_authority")) and f["explicit_unsupported_panic_edges"]==0 and not f.get("writes"),"different exact selected map emitted fragment scope")
    m=local["selected_map_lookup"]
    need(all(m.get(k)==v for k,v in EXPECTED_MAP.items()) and [local[k] for k in ("type_rows","blocks","instructions","values","places")]==[557,7,25,23,17],"different actual prior original source/physical map proof")
    cut=local["calls"][0];need((cut["instance"],cut["symbol"],cut["receiver_value"],cut["method_value"],cut["inputs"],cut["results"],cut["site"]["selection"])==(2,11,17,18,[19,20,21],[22,23],[151]),"different prior actual original opaque checked cut proof")
    records=f["records"];need(len(records)==6,"different exact selected map nominal data/projection roster")
    names={}
    for r in records:
        full=r["go_type"];name=full.rsplit(".",1)[-1]
        expected_owner="treedb.dev/engine/page" if name=="ValuePtr" else OWNER
        need(name in RECORD_PINS and full==expected_owner+"."+name and name not in names and r["type_id"]>0 and r["rust_name"]=="Record_"+str(r["type_id"]),"different actual checked map nominal record identity")
        names[name]=r["rust_name"]
    need(set(names)==set(RECORD_PINS),"missing exact Go nominal record projection")
    def rec(n):return "crate::go_memory_types::"+names[n]
    def ptr(n):return "crate::go_memory::Ptr<"+rec(n)+">"
    def sl(rt):return "crate::go_memory::Slice<"+rt+">"
    actual_fields={
      "Set":{3:("Files","map[uint32]*"+OWNER+".File","crate::go_map::Map<u32, "+ptr("File")+">","root_projected")},
      "File":{},
      "ValuePtr":{0:("Offset","uint64","u64","complete_checked_data"),1:("Length","uint32","u32","complete_checked_data"),2:("FileID","uint32","u32","complete_checked_data")},
      "fileNotFoundError":{0:("id","uint32","u32","complete_checked_data"),1:("inSnapshot","bool","bool","complete_checked_data")},
      "LeafFrameValuePtrSummary":{0:("K","uint8","u8","complete_checked_data"),1:("DistinctFileIDs","[]uint32",sl("u32"),"complete_checked_data"),2:("Entries","[]"+OWNER+".LeafFrameValuePtrEntry",sl(rec("LeafFrameValuePtrEntry")),"complete_checked_data"),3:("ptrArena","[]treedb.dev/engine/page.ValuePtr",sl(rec("ValuePtr")),"complete_checked_data")},
      "LeafFrameValuePtrEntry":{0:("SubIndex","uint8","u8","complete_checked_data"),1:("Ptrs","[]treedb.dev/engine/page.ValuePtr",sl(rec("ValuePtr")),"complete_checked_data")},
    }
    reconstructed=""
    for r in records:
        name=r["go_type"].rsplit(".",1)[-1];rp=RECORD_PINS[name]
        b=physical(source/rp["file"])
        file_blob=prior.FILE_BLOB if rp["file"]==prior.FILE else prior.SOURCE_PINS[rp["file"]]
        need(git(b)==file_blob and r["go_file"]==rp["file"] and r["go_sha256"]==sha(b) and (r["go_start"],r["go_end"])==(rp["a"],rp["b"]) and r["declaration_sha256"]==rp["h"]==sha(b[rp["a"]:rp["b"]]),"different exact checked original record TypeSpec")
        expect_disposition="opaque_cut_only" if name=="File" else "root_field_projection" if name=="Set" else "complete_checked_data_record"
        need(r["disposition"]==expect_disposition and [x["go_name"] for x in r["fields"]]==rp["fields"],"different actual complete original field roster and projection")
        one="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+r["rust_name"]+" {\n"
        for j,x in enumerate(r["fields"]):
            need(x["ordinal"]==j,"different actual original field ordinal")
            w=actual_fields[name].get(j)
            if w is None:
                need(x["disposition"]=="omitted_nonobserved" and not x.get("rust_name") and not x.get("rust_type"),"unobserved original field acquired Rust memory layout")
            else:
                g,gt,rt,d=w;rn=f"f_{j}_g_{g}"
                need((x["go_name"],x["go_type"],x["rust_type"],x["rust_name"],x["disposition"])==(g,gt,rt,rn,d),"different exact selected original Rust field ABI")
                one+=f"    pub {rn}: {rt},\n"
        one+="}\n";need(sha(one.encode())==r["rust_sha256"],"different exact projected record source bytes");reconstructed+=one+"\n"
    need(reconstructed==f["rust_types"] and sha(reconstructed.encode())==f["rust_types_sha256"],"different exact complete original projected types")
    args=[abi("treedb.dev/engine/page.ValuePtr",rec("ValuePtr")),abi("bool","bool"),abi("*"+OWNER+".LeafFrameValuePtrSummary",ptr("LeafFrameValuePtrSummary"))]
    results=[abi("bool","bool"),abi("error",ERROR_RT)]
    actual_cut=f["cuts"];need(len(actual_cut)==1,"different actual unexpanded pointer cut roster")
    ac=actual_cut[0];cut_name="cut_selected_"+sha(prior.CUT.encode())[:16]
    need(f["receiver"]==abi("*"+OWNER+".Set",ptr("Set")) and f["params"]==args and f["results"]==results and ac["receiver"]==abi("*"+OWNER+".File",ptr("File")) and ac["params"]==args and ac["results"]==results and ac["rust_name"]==cut_name and ac["declaration"]==cut["declaration"] and ac["symbol"]==11 and ac["instance"]==2 and ac["calls"]==1 and ac["needs_independent_implementation"] is True,"different exact original emitted map/cut ABI")
    ea=f["selected_map_error_abi"];need(ea["selected_map_source"]==m and ea["caller_read_trait_method"]=="read_caller_error" and ea["box_record_trait_method"]=="box_checked_error_record" and ea["caller_error"]==results[1] and ea["concrete_error_record"]==abi("*"+OWNER+".fileNotFoundError",ptr("fileNotFoundError")) and all(ea[k] is True for k in ("caller_owned","per_site_error_read","needs_independent_box_implementation")),"different actual explicit caller-owned canonical error boundary")
    argtypes=[x["rust_type"] for x in args];ret="(bool, "+ERROR_RT+")"
    trait="pub trait RootCuts: 'static {\n    fn read_caller_error() -> "+ERROR_RT+";\n    fn box_checked_error_record(record: "+ptr("fileNotFoundError")+") -> "+ERROR_RT+";\n    fn "+cut_name+"("+", ".join(["receiver: "+ptr("File")]+[f"arg_{i}: "+v for i,v in enumerate(argtypes)])+") -> "+ret+";\n}\n"
    need(f["cut_trait_rust"]==trait and f["cut_trait_sha256"]==sha(trait.encode()),"different exact independent caller cut trait")
    rust=f["rust_fragment"];need(0<len(rust.encode())<=128<<10 and f["rust_sha256"]==sha(rust.encode()) and f["rust_symbol"]=="s_1_g_ReadLeafFrameValuePtrSummary","different actual emitted original root bytes/symbol")
    signature="pub fn s_1_g_ReadLeafFrameValuePtrSummary<Cut: crate::go_root_cut_abi::RootCuts>("+", ".join("mut v_"+str(x["symbol"])+"_g_"+x["name"]+": "+rt for x,rt in zip(local["formal_rows"],[ptr("Set"),*argtypes]))+") -> "+ret+" {"
    need(rust.splitlines()[0]==signature,"different exact original emitted first-line ABI")
    # The original root has no string-literal source payloads. Inspect
    # exact renderer statement lines and physical block joins, not
    # arbitrary substring/name counts or all-SSA semantic equivalence.
    parts=re.split(r"(?m)^([1-9][0-9]*) => \{$",rust)
    need(len(parts)==1+2*local["blocks"],"different actual emitted complete block roster")
    blocks={int(parts[j]):[x.strip() for x in parts[j+1].splitlines() if x.strip()] for j in range(1,len(parts),2)}
    need(set(blocks)==set(range(1,local["blocks"]+1)),"different actual emitted physical block IDs")
    def ordered(block,lines,reason):
        actual=blocks[block];positions=[]
        for line in lines:
            need(actual.count(line)==1,reason);positions.append(actual.index(line))
        need(positions==sorted(set(positions)),reason)
    def temp(i):return "t_"+str(i)
    keyops="crate::go_map::KeyOps::new(|_: &u32| {}, |a: &u32, b: &u32| (a == b))"
    lookup="{ let (__rg_value, __rg_ok) = (t_6).lookup(&(t_7), &("+keyops+")); t_8 = __rg_value; t_9 = __rg_ok; }"
    ordered(4,[lookup,"(v_9_g_f).store((t_8).clone());","(v_10_g_ok).store((t_9).clone());","t_10 = (v_10_g_ok).load();","pc = if t_11 { 5 } else { 6 };"],"different actual emitted ordinary map lookup/store/status chronology")
    ordered(1,["pc = if t_2 { 2 } else { 3 };"],"different actual emitted nil receiver branch")
    ordered(2,["t_4 = Cut::read_caller_error();","return (t_3.clone(), t_4.clone());"],"different actual emitted per-site caller error and nil return")
    composite="t_15 = { let mut __rg_composite: "+rec("fileNotFoundError")+" = Default::default(); __rg_composite.f_0_g_id = (t_13).clone(); __rg_composite.f_1_g_inSnapshot = (t_14).clone(); crate::go_memory::Ptr::new(__rg_composite) };"
    ordered(5,[composite,"t_16 = Cut::box_checked_error_record(t_15.clone());","return (t_12.clone(), t_16.clone());"],"different actual emitted fresh error record, ordered fields and box adapter")
    method="t_18 = { let _g_receiver = t_17.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2): ("+", ".join(argtypes)+")| Cut::"+cut_name+"(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2)) };"
    indirect="{ let (_g_call_result_0, _g_call_result_1) = t_18.call_or((t_19.clone(), t_20.clone(), t_21.clone()), crate::go_callable::nil_call);"
    ordered(7,["t_17 = (v_9_g_f).load();",method,"t_19 = (v_3_g_ptr).load();","t_20 = (v_4_g_verifyCRC).load();","t_21 = (v_5_g_dst).load();",indirect,"t_22 = _g_call_result_0;","t_23 = _g_call_result_1;","return (t_22.clone(), t_23.clone());"],"different actual emitted sampled receiver/forwarded tuple call chronology")
    for token in (".lookup(","Cut::read_caller_error(","Cut::box_checked_error_record(","Cut::"+cut_name+"("):
        need(rust.count(token)==1,"different exact selected map emitted operation census")
    sources=f["selected_map_runtime_sources"];assets=f["runtime_assets"]
    hashes={x["path"]:x["sha256"] for x in assets};need(len(hashes)==len(assets)==len(sources) and REQUIRED<=set(hashes)<=set(RUNTIME_PINS),"different exact selected map runtime source roster")
    data={}
    for x in sources:
        n=x["path"];b=x["source"].encode();need(n in hashes and n not in data and (len(b),sha(b))==RUNTIME_PINS[n] and x["sha256"]==hashes[n]==sha(b),"different exact authentic runtime source bytes")
        data[n]=b
    need(("typed_ir_runtime.rs" in data)==("crate::typed_ir_runtime::" in rust),"different exact primitive runtime demand")
    data.update({"set.rs":rust.encode(),"go_memory_types.rs":reconstructed.encode(),"go_root_cut_abi.rs":trait.encode()})
    return {"selected_map_fragment_rendered":True,"rust_symbol":f["rust_symbol"],"body":pin(rust.encode()),"types":pin(reconstructed.encode()),"trait":pin(trait.encode()),"records":[{"go_type":r["go_type"],"rust_name":r["rust_name"],"disposition":r["disposition"],"fields":len(r["fields"])} for r in records],"cut":ac,"caller_error":ea,"generated_files":{n:pin(b) for n,b in data.items()}},data
def matcher(prior,ns,checked,receipt,source,pins):
    f=checked["focused_source_calls"]
    need(f.get("root_cut_local_ir_requested") is True and f.get("root_cut_fragment_requested") is True and not f.get("local_body_requested"),"different actual explicit selected map fragment request")
    local=f.get("root_cut_local_ir");emitted=local.get("fragment") if isinstance(local,dict) else None
    # Use the exact authenticated prior local-only matcher as a derived
    # source/IR view; never relabel the actual new fragment request.
    old=copy.deepcopy(checked);q=old["focused_source_calls"];q["root_cut_fragment_requested"]=False
    if isinstance(q.get("root_cut_local_ir"),dict):q["root_cut_local_ir"].pop("fragment",None)
    actual=prior.matcher(ns,old,receipt,source,pins)
    if not actual.get("selected_map_ir_checked"):return dict(actual,selected_map_fragment_rendered=False)
    need(isinstance(emitted,dict) and emitted.get("root")==prior.ROOT,"different actual selected map fragment receipt")
    if emitted.get("status")=="refused":
        need(emitted.get("failure") and not emitted.get("rust_fragment"),"different actual selected map emitter refusal")
        actual.update({"selected_map_fragment_rendered":False,"fragment_failure":emitted["failure"]});return actual
    result,_=verify_fragment(emitted,local,source,prior)
    def control(label,oldline,newline,reason):
        mutant=copy.deepcopy(emitted);raw=mutant["rust_fragment"]
        need(raw.count(oldline)==1,"different actual source control seam "+label)
        mutant["rust_fragment"]=raw.replace(oldline,newline);mutant["rust_sha256"]=sha(mutant["rust_fragment"].encode())
        try:verify_fragment(mutant,local,source,prior)
        except ValueError as e:need(str(e)==reason,"different copied emitted map control boundary "+label);return True
        raise ValueError("incorrect copied emitted map source accepted: "+label)
    result["emitted_controls"]={
      "wrong_map_key":control("map key","(t_6).lookup(&(t_7)","(t_6).lookup(&(t_13)","different actual emitted ordinary map lookup/store/status chronology"),
      "wrong_caller_error":control("caller error","t_4 = Cut::read_caller_error();","t_4 = crate::go_interface::InterfaceValue::nil();","different actual emitted per-site caller error and nil return"),
      "wrong_fresh_record_key":control("error key","__rg_composite.f_0_g_id = (t_13).clone();","__rg_composite.f_0_g_id = (t_7).clone();","different actual emitted fresh error record, ordered fields and box adapter"),
      "wrong_forwarded_bool":control("cut bool","t_20 = (v_4_g_verifyCRC).load();","t_20 = false;","different actual emitted sampled receiver/forwarded tuple call chronology")
    }
    actual.update(result);return actual
def publish(out,source,prior):
    d=physical(out/"diagnostics.json");result=json.loads(physical(out/"RESULT.json"))
    need(result.get("outcome")==OUTCOME and result.get("diagnostics_sha256")==sha(d) and result.get("diagnostics_bytes")==len(d),"different actual success-only selected map diagnostics")
    f=json.loads(d)["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"];local=f["root_cut_local_ir"];r=local["fragment"]
    observed,data=verify_fragment(r,local,source,prior)
    done=result["archive_admission"]["focused_source_calls"]
    need(done["selected_map_fragment_rendered"] is True and done["generated_files"]==observed["generated_files"] and all(done["emitted_controls"].values()),"different exact verified emitted map assets")
    data["set-fragment.json"]=(json.dumps(r,sort_keys=True,indent=2)+"\n").encode()
    stage=Path(tempfile.mkdtemp(prefix=".set-fragment-assets-",dir=out.parent))
    for name,b in sorted(data.items()):
        need(re.fullmatch(r"[a-z0-9_-]+\.(rs|json)",name) and 0<len(b)<=512<<10,"different bounded generated public source asset")
        with (stage/name).open("xb") as file:file.write(b)
        need(physical(stage/name)==b,"different durable generated public source bytes")
    need(not (out/"fragment-assets").exists(),"different fresh selected map assets")
    stage.rename(out/"fragment-assets")
    bundle=(json.dumps({"schema":"rg-retained-public-fragment-bundle/v1","files":[{"path":n,"bytes":len(b),"sha256":sha(b),"base64":base64.b64encode(b).decode()} for n,b in sorted(data.items())]},sort_keys=True,separators=(",",":"))+"\n").encode()
    need(len(bundle)<=2<<20,"different bounded public generated source manifest")
    blocks=[bundle[i:i+3072] for i in range(0,len(bundle),3072)]
    print(json.dumps({"public_source_bundle": {"schema":"rg-retained-public-fragment-bundle/v1","bytes":len(bundle),"sha256":sha(bundle),"chunks":len(blocks)}} ,sort_keys=True))
    for i,b in enumerate(blocks):print(json.dumps({"public_source_chunk":{"index":i,"offset":i*3072,"bytes":len(b),"sha256":sha(b),"base64":base64.b64encode(b).decode()}},sort_keys=True))
def main():
    directory=Path(__file__).resolve(strict=True).parent
    prior=module(directory/PRIOR,PRIOR_BLOB)
    support=module(directory/"retained-root-cut-source-census-support.py")
    command="cmd/rg-valuelog-set-summary-map-fragment-probe/main.go"
    config={"root_id":prior.ROOT,"root_role":"method","root_signature":prior.SIG,"decl_start":prior.START,"decl_end":prior.END,
      "decl_sha256":prior.DECL_SHA,"body_sha256":prior.BODY_SHA,"decl_blob":prior.DECL_BLOB,"command":command,"command_bytes":prior.COMMAND_BYTES,
      "wrapper":None,"wrapper_bytes":None,"sites":prior.SITES,"cuts":prior.CUTS,"stock_source_pins":{},"outcome_prefix":"original_set_summary_selected_map_emitted",
      "compiler_parent":PARENT,"observe_root":False,"emit_root":False,"cut_local_ir":True,"cut_map_fragment":True,"report_schema":"rg-fresh-original-valuelog-set-summary-map-fragment/v1"}
    rc=support.run_source_census(config,lambda *args:matcher(prior,*args))
    if rc==0:publish(Path(sys.argv[sys.argv.index("--out")+1]),Path(sys.argv[sys.argv.index("--source")+1]),prior)
    return rc
if __name__=="__main__":sys.exit(main())
