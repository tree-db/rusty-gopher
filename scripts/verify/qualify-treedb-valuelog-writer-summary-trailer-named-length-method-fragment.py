#!/usr/bin/env python3
"""Actual unchanged original Writer private method emitted-source witness only."""
import base64
import copy
import hashlib
import json
from pathlib import Path
import runpy
import sys

OLD="qualify-treedb-valuelog-writer-summary-trailer-slice-argument-ir.py"
OLD_BLOB="1f34a916d78e9495034c15cace46770e59768306"
SCALAR="qualify-treedb-valuelog-writer-summary-trailer-scalar-method-local-ir.py"
METHOD_SUPPORT="retained-root-cut-method-local-ir-support.py"
NEW_SUPPORT="retained-root-cut-method-fragment-support.py"
NEW_SUPPORT_BLOB="fd08669e398fdc55186001f033d826b291dc7410"
PURE="verify-treedb-valuelog-writer-retained-five-physical-controls.py"
PURE_BLOB="a11219e15badad151fd719a4ca5d9e421962aae1"
PARENT="c245b53d47939a347e35eb06a16626d64e0e7cff"
OWNER="treedb.dev/internal/valuelog"
ROOT="go.method/v1:"+OWNER+"#Writer.prepareLeafSummaryTrailer"
def sha(raw):return hashlib.sha256(raw).hexdigest()
def defs(path,blob):
    raw=path.read_bytes()
    if hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()!=blob:
        raise RuntimeError("different exact retained verifier bytes")
    return runpy.run_path(str(path),run_name="retained_writer_fragment_definitions")
def rust_slice(inner):return "crate::go_memory::Slice<"+inner+">"
def rust_ptr(inner):return "crate::go_memory::Ptr<"+inner+">"
def result_type(rows):return "()" if not rows else rows[0] if len(rows)==1 else "("+", ".join(rows)+")"

def verified_fragment(ns,ir,r,source):
    need=ns["need"];pure=defs(Path(__file__).resolve().parent/PURE,PURE_BLOB)
    original=source/"internal/valuelog/writer.go"
    physical=pure["independent"](ns,ir,original.read_bytes())
    need(r["schema"]=="go2rust-focused-root-cut-rust-fragment/v1" and r.get("status")=="fragment_rendered" and r.get("root")==ROOT and
         r.get("full_root_control") is True and r.get("full_go_layout") is False and r.get("cut_implementation_authority") is False and
         r.get("application_authority") is False and r.get("error_nilness_only") is False,"different actual explicit private method fragment authority")
    assets={}
    for field,name,digest in (("rust_fragment","writer.rs","rust_sha256"),("rust_types","go_memory_types.rs","rust_types_sha256"),("cut_trait_rust","go_root_cut_abi.rs","cut_trait_sha256")):
        raw=r[field].encode()
        need(0<len(raw)<=128*1024 and sha(raw)==r[digest],"different exact rendered Writer source bytes")
        assets[name]=raw
    records=r.get("records")
    need(isinstance(records,list) and len(records)==3,"different bounded actual Writer projected record roster")
    by_type={row["go_type"]:row for row in records}
    names=(OWNER+".Writer",OWNER+".Record","treedb.dev/internal/crypto.FrameCipher")
    need(set(by_type)==set(names),"different actual Writer/Record/opaque pointee source identities")
    nominal=lambda name:"crate::go_memory_types::"+by_type[name]["rust_name"]
    wt,rt,ct=(nominal(n) for n in names)
    writer,record,cipher=(by_type[n] for n in names)
    need(writer["disposition"]=="root_field_projection" and record["disposition"]=="complete_checked_data_record" and cipher["disposition"]=="opaque_cut_only",
         "different exact projected/complete/opaque type authorities")
    rendered_types=[]
    for row in records:
        name=row["rust_name"]
        need(name=="Record_"+str(row["type_id"]) and 0<row["type_id"]<=ir["type_rows"],"different actual generated nominal type identity")
        p=source/row["go_file"];raw=p.resolve(strict=True).read_bytes()
        need(p.resolve(strict=True)==p and p.is_file() and p.is_relative_to(source) and sha(raw)==row["go_sha256"] and
             0<=row["go_start"]<row["go_end"]<=len(raw) and sha(raw[row["go_start"]:row["go_end"]])==row["declaration_sha256"],
             "different exact generated record declaration source")
        fields=row["fields"];need([f["ordinal"] for f in fields]==list(range(len(fields))),"different complete checked field ordinal roster")
        active=[f for f in fields if f["disposition"]!="omitted_nonobserved"]
        expected={names[0]:[(86,"cipher",rust_ptr(ct)),(88,"summaryScratch",rust_slice("u8"))],
                  names[1]:[(0,"RID","u64"),(1,"Value",rust_slice("u8"))],names[2]:[]}[row["go_type"]]
        need([(f["ordinal"],f["go_name"],f.get("rust_type")) for f in active]==expected and
             all(not f.get("rust_name") and not f.get("rust_type") for f in fields if f["disposition"]=="omitted_nonobserved"),
             "different exact observed record field projection")
        lines=["#[allow(non_camel_case_types)]","#[derive(Clone, Default)]","pub struct "+name+" {"]
        for f in active:
            need(f.get("rust_name")=="f_"+str(f["ordinal"])+"_g_"+f["go_name"],"different actual Rust field name")
            lines.append("    pub "+f["rust_name"]+": "+f["rust_type"]+",")
        one=("\n".join(lines+["}"])+"\n").encode()
        need(sha(one)==row["rust_sha256"],"different exact independently reconstructed record bytes")
        rendered_types.append(one+b"\n")
    need(b"".join(rendered_types)==assets["go_memory_types.rs"],"different complete generated record module")
    interface="crate::go_interface::InterfaceValue";byte_slice=rust_slice("u8");records_slice=rust_slice(rt)
    tp=lambda rows:[x["rust_type"] for x in rows]
    need(r["receiver"]["rust_type"]==rust_ptr(wt) and tp(r["params"])==[records_slice,"i64","i64"] and tp(r["results"])==[byte_slice,"bool",interface],
         "different exact whole generated Writer method ABI")
    formals=ir["formal_rows"]
    args=[rust_ptr(wt),records_slice,"i64","i64"]
    need([x["index"] for x in formals]==[-1,0,1,2] and [x["name"] for x in formals]==["w","records","start","baseBodyLen"] and r["rust_symbol"]=="s_1_g_prepareLeafSummaryTrailer",
         "different actual original root formal and symbol ABI")
    first_line="pub fn "+r["rust_symbol"]+"<Cut: crate::go_root_cut_abi::RootCuts>("+", ".join("mut v_"+str(x["symbol"])+"_g_"+x["name"]+": "+typ for x,typ in zip(formals,args))+") -> "+result_type([byte_slice,"bool",interface])+" {"
    need(assets["writer.rs"].decode().splitlines()[0]==first_line,"different exact independent generated Writer first-line ABI")
    expected={
        "go.method/v1:"+OWNER+"#Writer.allowsCompactLeafLogPayload":(rust_ptr(wt),[],["bool"]),
        "go.func/v1:"+OWNER+"#encodeLeafValuePtrSummaryTo":(None,[byte_slice,records_slice],[byte_slice,"bool"]),
        "go.method/v1:"+OWNER+"#Writer.sealSummaryAt":(rust_ptr(wt),[byte_slice,"u64"],[byte_slice,interface]),
        "go.func/v1:"+OWNER+"#recordSizeExceedsMax":(None,["u32"],["bool"]),
    }
    trait=["pub trait RootCuts: 'static {"]
    cuts=r["cuts"];physical_calls={x["symbol"]:x for x in ir["calls"]}
    need(len(cuts)==len(expected) and {x["declaration"]["id"] for x in cuts}==set(expected),"different complete actual typed caller-cut roster")
    need([x["symbol"] for x in cuts]==sorted(physical_calls),"different ordered actual cut symbols")
    for c in cuts:
        p=physical_calls[c["symbol"]]
        recv,params,results=expected[c["declaration"]["id"]]
        need(c["declaration"]==p["declaration"] and c["instance"]==p["instance"] and c["rust_name"]=="cut_"+str(c["symbol"]) and c["calls"]==1 and
             c["needs_independent_implementation"] is True and ((c.get("receiver") or {}).get("rust_type"))==recv and tp(c["params"])==params and tp(c["results"])==results,
             "different exact checked physical typed caller-cut ABI")
        arguments=(["receiver: "+recv] if recv else [])+["arg_"+str(j)+": "+t for j,t in enumerate(params)]
        trait.append("    fn "+c["rust_name"]+"("+", ".join(arguments)+") -> "+result_type(results)+";")
    state=r["caller_state"];scalar=state["scalar_read_cuts"]
    length=state.get("named_length_reads")
    need(isinstance(length,list) and len(length)==1,"different complete named result length receipt")
    l=length[0]
    need(l["source_span"]=={"known":True,"go_start":11117,"go_end":11129} and l["operand_span"]=={"known":True,"go_start":11121,"go_end":11128} and
         (l["symbol"],l["place"],l["block"],l["load"],l["value"],l["length_instruction"],l["result_value"])==(6,38,10,0,43,1,44),
         "different exact named trailer length source/physical read")
    need(state["scalar_read_sites"]==ir["scalar_global_reads"] and len(scalar)==1 and scalar[0]["declaration_and_first_read"]==state["scalar_read_sites"][0] and
         scalar[0]["symbol"]==19 and scalar[0]["rust_name"]=="read_scalar_19" and scalar[0]["result"]["rust_type"]=="i64" and scalar[0]["calls"]==2 and
         scalar[0]["needs_independent_implementation"] is True,
         "different exact live per-site caller scalar ABI")
    trait.append("    fn read_scalar_19() -> i64;")
    need(("\n".join(trait+["}"])+"\n").encode()==assets["go_root_cut_abi.rs"],"different independently reconstructed typed caller trait")
    e=state["caller_cut_error"]
    need((e["cut_symbol"],e["cut_block"],e["cut_instruction"],e["cut_error_value"],e["cut_error_store"],e["cut_error_store_place"],e["guard_load"],e["guard_error_value"],e["guard_predicate"],e["return_block"],e["return_load"],e["return_error_value"])==
         (13,8,5,37,7,28,8,38,9,11,2,42),"different exact original cut error source/slot/guard/return rejoin")
    named=r["named_error_result"]
    need(named["caller_cut_binding"]==e and named["symbol"]==8 and named["result_index"]==2 and named["initial_block"]==1 and named["initial_store"]==8 and len(named["returns"])==7 and
         sum(x["kind"]=="caller_cut_error" for x in named["returns"])==1,
         "different exact named error-return convention")
    by_place={x["id"]:x for x in ir["place_rows"]}
    terms={x["block"]:x for x in ir["terminator_rows"] if x["kind"]=="return"}
    producers={v:op for op in ir["instruction_rows"] for v in op.get("results") or []}
    seen=set()
    for row in named["returns"]:
        block=row["block"];term=terms.get(block);v=row["value"]
        actual=[op for op in ir["instruction_rows"] if op["block"]==block and op["op"]=="store" and len(op.get("places") or [])==1 and by_place[op["places"][0]].get("symbol")==8]
        need(term is not None and block not in seen and len(actual)==1 and actual[0]["index"]==row["instruction"] and actual[0]["places"]==[row["place"]] and
             actual[0]["inputs"]==[v] and row["result_symbol"]==8 and row["source"]==term["span"]==actual[0]["span"] and
             producers[v]["span"]==row["error_source"] and
             (row["kind"]=="caller_cut_error" and block==11 and v==42 and producers[v]["op"]=="load" or row["kind"]=="canonical_nil" and producers[v]["op"]=="zero"),
             "different independent actual named return slot store/source producer")
        seen.add(block)
    need(seen==set(terms),"different complete generated named return store roster")
    pointers=state["opaque_nil_pointers"]
    need(len(pointers)==1 and pointers[0]["field"]["ordinal"]==86 and pointers[0]["field"]["place"]==26 and
         (pointers[0]["block"],pointers[0]["load"],pointers[0]["value"],pointers[0]["predicate"])==(7,8,29,9) and
         state["checked_slice_descriptor_writes"]==1 and len(r["writes"])==1 and r["writes"][0]["field"]["ordinal"]==88 and
         (r["writes"][0]["block"],r["writes"][0]["instruction"],r["writes"][0]["value"])==(7,4,26),
         "different exact opaque nil-only pointer and checked descriptor assignment")
    runtime=r["caller_runtime_sources"];hashes={x["path"]:x["sha256"] for x in r["runtime_assets"]}
    # Independently measured exact common runtime source bytes from
    # prior durable generated encoder #1978 and tracked optional core.
    pinned_runtime={
      "go_memory.rs":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
      "go_callable.rs":"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
      "go_interface.rs":"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
      "go_interface_std.rs":"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
      "go_fmt_scalar.rs":"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c",
      "typed_ir_runtime.rs":"0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1",
    }
    need(all(pinned_runtime.get(k)==v for k,v in hashes.items()),"different independently retained common runtime source bytes")
    required={"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}
    need(required<=set(hashes)<=required|{"typed_ir_runtime.rs"} and len(hashes)==len(runtime)==len(r["runtime_assets"]),"different exact caller runtime asset roster")
    for asset in runtime:
        path=asset["path"];raw=asset["source"].encode()
        need(path in hashes and path not in assets and 0<len(raw)<=512*1024 and sha(raw)==asset["sha256"]==hashes[path],"different actual generated caller runtime source")
        assets[path]=raw
    receipt={k:v for k,v in r.items() if k not in ("rust_fragment","rust_types","cut_trait_rust","caller_runtime_sources")}
    assets["writer-fragment.json"]=(json.dumps(receipt,sort_keys=True,indent=2)+"\n").encode()
    return assets,{"status":"fragment_rendered","physical":physical,"scope":"source_only","root":ROOT,"rust_symbol":r["rust_symbol"],"assets":{k:{"size":len(v),"sha256":sha(v)} for k,v in assets.items()}}

def main():
    here=Path(__file__).resolve().parent
    previous=defs(here/OLD,OLD_BLOB)
    run=previous["main"];g=run.__globals__;old_pin=g["pinned_definitions"]
    public={}
    def load_prior(path,blob):
        data=old_pin(path,blob)
        if path.name!=SCALAR:return data
        old_scalar=data["main"];sg=old_scalar.__globals__;old_exact=sg["exact_definitions"]
        def load_support(p,b):
            exact=old_exact(p,b)
            if p.name!=METHOD_SUPPORT:return exact
            new=defs(here/NEW_SUPPORT,NEW_SUPPORT_BLOB)
            delegate=new["run_source_census"]
            def scoped(config,matcher):
                config=dict(config,compiler_parent=PARENT,method_fragment=True,
                            outcome_prefix="original_writer_summary_trailer_named_length_method_fragment",
                            report_schema="rg-original-writer-summary-trailer-named-length-method-fragment/v1")
                def observe(ns,checked,receipt,source,pins):
                    focus=checked["focused_source_calls"]
                    ns["need"](focus.get("root_cut_local_ir_requested") is True and focus.get("root_cut_fragment_requested") is True and not focus.get("root_fragment"),
                               "different actual explicit private method fragment route")
                    ir=focus.get("root_cut_local_ir")
                    frag=ir.get("fragment") if isinstance(ir,dict) else None
                    projected=copy.deepcopy(checked);pf=projected["focused_source_calls"]
                    pf["root_cut_fragment_requested"]=False
                    if isinstance(pf.get("root_cut_local_ir"),dict):pf["root_cut_local_ir"].pop("fragment",None)
                    actual=matcher(ns,projected,receipt,source,pins)
                    if actual.get("method_local_ir_status")!="local_ir_checked":
                        ns["need"](frag is None,"refused actual Writer acquired fragment authority")
                        return {**actual,"checked_method_fragment":None}
                    ns["need"](isinstance(frag,dict),"requested actual private method lacks fragment receipt")
                    if frag.get("status")!="fragment_rendered":
                        ns["need"](frag.get("status")=="refused" and bool(frag.get("failure")) and not any(frag.get(k) for k in ("rust_fragment","rust_types","cut_trait_rust","caller_runtime_sources")),
                                   "actual refused Writer exposed unproved generated source")
                        return {**actual,"checked_method_fragment":{"status":"refused","failure":frag["failure"]}}
                    assets,scope=verified_fragment(ns,ir,frag,source)
                    public.update(assets)
                    return {**actual,"checked_method_fragment":scope}
                return delegate(config,observe)
            return dict(exact,run_source_census=scoped)
        sg["exact_definitions"]=load_support
        return data
    g["pinned_definitions"]=load_prior
    try:status=run()
    finally:g["pinned_definitions"]=old_pin
    if status:
        return status
    if not public:raise RuntimeError("successful method witness missing exact actual source")
    out=Path(sys.argv[sys.argv.index("--out")+1]);dest=out/"fragment-assets";dest.mkdir(mode=0o700)
    for name,raw in public.items():(dest/name).write_bytes(raw)
    bundle=(json.dumps({"files":{k:base64.b64encode(v).decode("ascii") for k,v in sorted(public.items())}},sort_keys=True,separators=(",",":"))+"\n").encode()
    if len(bundle)>1024*1024:raise RuntimeError("actual source bundle extent exceeded")
    print(json.dumps({"writer_public_source_bundle":{"size":len(bundle),"sha256":sha(bundle),"files":{k:{"size":len(v),"sha256":sha(v)} for k,v in sorted(public.items())},"chunks":(len(bundle)+3071)//3072}},sort_keys=True))
    for off in range(0,len(bundle),3072):
        raw=bundle[off:off+3072];print(json.dumps({"writer_public_source_chunk":{"offset":off,"size":len(raw),"sha256":sha(raw),"base64":base64.b64encode(raw).decode("ascii")}},sort_keys=True))
    return 0
if __name__=="__main__":raise SystemExit(main())
