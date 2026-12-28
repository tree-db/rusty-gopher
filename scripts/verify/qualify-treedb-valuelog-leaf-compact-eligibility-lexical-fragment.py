#!/usr/bin/env python3
"""Unchanged original lexical fragment source only, no runtime."""
import base64
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import sys

HERE=Path(__file__).resolve(strict=True).parent
PARENT="eda47989baa1b3071d581bb6d2328010bef8b2c5"
SCHEMA="rg-original-leaf-compact-eligibility-lexical-fragment/v1"
SUCCESS="original_leaf_compact_eligibility_fragment_private_root_fragment_rendered_no_execution"
MANIFEST="leaf-compact-fragment.json"
RUNTIME_PINS={
    "go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
    "typed_ir_runtime.rs":(279,"0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"),
}
def digest(data):return hashlib.sha256(data).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def pinned(name,sha):
    path=HERE/name
    if path.resolve(strict=True)!=path or not path.is_file():raise RuntimeError("different physical retained lexical verifier")
    raw=path.read_bytes()
    if blob(raw)!=sha:raise RuntimeError("different exact prior lexical verifier")
    ns={"__file__":str(path),"__name__":"retained_lexical_definitions"}
    exec(compile(raw,str(path),"exec"),ns,ns)
    return ns
PRIOR=pinned("qualify-treedb-valuelog-leaf-compact-eligibility-lexical-ir-recheck.py","bdfaa7f1e4ea5bb66a9907fffd9ebd6d47a75451")
SOURCE=PRIOR["old"];ROOT=PRIOR["ROOT"]
SUPPORT=SOURCE["SUPPORT"];SUPPORT_BLOB=SOURCE["SUPPORT_BLOB"]
CONTRACTS={
 "go.func/v1:strings#LastIndexByte":{
    "strings/strings.go:6452:6538":"fd48fd62af8597065188bdfb756720c091bc932a51ca91b95e3476767679d555",
    "internal/bytealg/lastindexbyte_generic.go:306:439":"f265422860643eb64334ef50d305c22175e81e27f1ee9ebbfe942b9d04fd5a4a"},
 "go.func/v1:path/filepath#VolumeName":{
    "path/filepath/path.go:15788:15865":"2f5dd3860ebb9464ec3e84f6343d4a715292727cc669e8071407c970b8263e7c",
    "internal/filepathlite/path.go:5663:5748":"7614c64aa6728fe343cef72faa2912e84696ab482836b8cf4a3ebd8c3de80871",
    "internal/filepathlite/path.go:4097:4223":"e7d633d38b1c685ee476d058b5d4e8978b77cd3cb8d78480effea217ed634c44",
    "internal/filepathlite/path_unix.go:885:934":"e6a42b2b17177c08e71a974c420696156db425f8d3989dbf0998d5ff6b2895fb",
    "internal/filepathlite/path_unix.go:289:339":"f92fe461710f498c3651d5e10e011968b13d622fd42904c82053adafb175edd7"},
}
def lexical_code(raw):
    # Bounded ordinary lexical output has no chars, lifetimes, or raw
    # strings. Mask ordinary strings/comments without trusting marker text.
    s=[];i=0;deep=0
    while i<len(raw):
        if raw.startswith("/*",i):
            deep+=1;i+=2;s.append(" ");continue
        if deep:
            if raw.startswith("*/",i):deep-=1;i+=2
            else:
                s.append("\n" if raw[i]=="\n" else " ");i+=1
            continue
        if raw.startswith("//",i):
            end=raw.find("\n",i)
            if end<0:end=len(raw)
            s.append(" ");i=end;continue
        if raw[i]=="'" or raw.startswith('r"',i) or re.match(r'r#+["]',raw[i:i+260]):
            raise ValueError("unexpected nonprimitive lexical Rust lexical form")
        if raw[i]=='"':
            j=i+1
            while j<len(raw) and raw[j]!='"':
                j+=2 if raw[j]=="\\" else 1
            if j>=len(raw):raise ValueError("unterminated lexical Rust string")
            s.append(" ");i=j+1;continue
        s.append(raw[i]);i+=1
    if deep:raise ValueError("unterminated lexical Rust comment")
    return "".join(s)

def files_from_receipt(r):
    root=r["rust_fragment"].encode("utf-8");trait=r["cut_trait_rust"].encode("utf-8")
    if digest(root)!=r["rust_sha256"] or digest(trait)!=r["cut_trait_sha256"] or r["rust_types"]!="" or r["rust_types_sha256"]!=digest(b""):
        raise ValueError("different exact generated lexical source/type digest")
    code=lexical_code(r["rust_fragment"])
    modules=set(re.findall(r"crate::([A-Za-z_][A-Za-z_0-9]*)::",code))
    if "go_root_observation_abi" not in modules or modules-{"go_root_observation_abi","go_memory","typed_ir_runtime"}:
        raise ValueError("different exact ordinary lexical runtime module roster")
    files={"leaf-compact.rs":root,"go_root_observation_abi.rs":trait}
    expected={m+".rs" for m in modules-{"go_root_observation_abi"}}
    for row in r["runtime_sources"]:
        name=row["path"];data=row["source"].encode("utf-8")
        if name in files or name not in expected or RUNTIME_PINS.get(name)!=(len(data),digest(data)) or row["sha256"]!=digest(data):
            raise ValueError("different exact pinned ordinary lexical runtime source asset")
        files[name]=data
    if set(files)!={"leaf-compact.rs","go_root_observation_abi.rs",*expected}:
        raise ValueError("different complete generated lexical runtime asset roster")
    return files,code


def authenticate_contract_sources(ns):
    need=ns["need"];need(sys.argv.count("--out")==1,"different exact contract source output")
    out=Path(sys.argv[sys.argv.index("--out")+1])
    transport=ns["physical"](out/"go-list.stdout").read_bytes()
    need(0<len(transport)<=8<<20,"different bounded selected contract source roster")
    rows=ns["stream_json"](transport)
    full={
      "strings/strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
      "internal/bytealg/lastindexbyte_generic.go":"632273eb2537352d9c14c6f37bf531bf95ff98431e212a24ce3777f436331c2d",
      "path/filepath/path.go":"eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a",
      "internal/filepathlite/path.go":"dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223",
      "internal/filepathlite/path_unix.go":"91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af"}
    cache={}
    for name,sha in full.items():
        owner,file=name.rsplit("/",1);matched=[x for x in rows if x.get("ImportPath")==owner]
        need(len(matched)==1 and matched[0].get("Standard") is True and matched[0].get("Goroot") is True and
             matched[0].get("GoFiles",[]).count(file)==1 and not matched[0].get("Error"),"different actual selected lexical contract owner/file")
        directory=ns["physical"](Path(matched[0]["Dir"]),directory=True)
        need(directory.as_posix().endswith("/src/"+owner),"different selected lexical contract owner")
        raw=ns["physical"](directory/file).read_bytes()
        need(0<len(raw)<=128<<10 and digest(raw)==sha,"different exact independently pinned lexical contract source")
        cache[name]=raw
    for contract in CONTRACTS.values():
        for coordinate,sha in contract.items():
            name,lo,hi=coordinate.rsplit(":",2);lo,hi=int(lo),int(hi)
            raw=cache[name]
            need(0<=lo<hi<=len(raw) and digest(raw[lo:hi])==sha,"different independently authenticated lexical contract body")
    return full

def check_fragment(ns,ir,focus):
    need=ns["need"];span=PRIOR["actual_span"]
    fragment=ir.get("fragment")
    need(isinstance(fragment,dict),"missing actual explicit lexical fragment observation")
    if fragment.get("status")!="fragment_rendered":
        need(fragment.get("status")=="refused" and isinstance(fragment.get("failure"),str) and 0<len(fragment["failure"])<=4096 and
             not fragment.get("receipt") and not fragment.get("callback") and not fragment.get("broad_callback"),
             "different actual partial lexical fragment refusal")
        return {"status":"refused","reason":fragment["failure"]},None
    r=fragment.get("receipt");proof=ir["read_only_lexical"]
    need(isinstance(r,dict) and not fragment.get("failure") and not fragment.get("callback") and not fragment.get("broad_callback") and
         r.get("schema")=="go2rust-focused-root-observation-fragment/v1" and r.get("declaration")==focus["bodies"][0] and
         r.get("read_only_lexical")==proof and not r.get("read_only_scalar") and not r.get("read_only_tuple") and r.get("mutable_formal_index")==-1 and
         all(r.get(k) is False for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")),
         "different actual lexical fragment proof/authority")
    params=[{"go_type":"uint32","rust_type":"u32"},{"go_type":"string","rust_type":"Vec<u8>"}];results=[{"go_type":"bool","rust_type":"bool"}]
    need(r.get("params")==params and r.get("results")==results,"different exact lexical root ABI")
    need(r.get("caller_error_abi")=={"go_type":"","rust_type":""} and r.get("caller_error_parameter")==r.get("caller_error_source")=="" and
         r.get("caller_error_loads")==0 and not r.get("caller_error_sdk_source_sha256") and not r.get("scalar_methods") and
         r.get("endian_sites")==r.get("records")==r.get("metadata_only_types")==[] and
         r.get("stock_source_sha256")=={} and r.get("stock_selected_go_files")==r.get("stock_compiled_go_files")==[],
         "unexpected lexical caller error/record/stock provider demand")
    contracts=r.get("lexical_contracts")
    need(isinstance(contracts,list) and len(contracts)==2 and all(
         c.get("needs_independent_implementation") is True and isinstance(c.get("guarantee"),str) and c["guarantee"] and
         c.get("source_sha256")==CONTRACTS.get(c.get("cut_key")) for c in contracts) and
         {c["cut_key"] for c in contracts}==set(CONTRACTS),"different selected lexical caller contracts")
    sites={span(x,"source_span"):x for x in proof["string_indexes"]+proof["string_views"]}
    bounds=r.get("lexical_bounds");need(isinstance(bounds,list) and len(bounds)==6,"different complete original lexical access bound roster")
    by_bound={span(x["site"],"source_span"):x for x in bounds}
    need(set(by_bound)==set(sites) and all(by_bound[k]["site"]==v for k,v in sites.items()),"different actual lexical access coordinate")
    path_slot=ir["formal_rows"][1]["symbol"]
    coords={(a["block"],a["index"]):a for a in ir["instruction_rows"]}
    prod={v:a for a in ir["instruction_rows"] for v in a["results"]}
    places={p["id"]:p for p in ir["place_rows"]}
    terms={t["block"]:t for t in ir["terminators"]}
    def reaches(begin,end,avoid=0):
        stack=[begin];seen=set()
        while stack:
            b=stack.pop()
            if b==avoid or b in seen:continue
            if b==end:return True
            seen.add(b);stack.extend(terms[b]["targets"])
        return False
    def selected_edge(x,samples):
        br=x["Branch"];selected=x["Selected"]
        need(terms[br]["targets"].count(selected)==1 and
             [t["block"] for t in terms.values() for target in t["targets"] if target==selected]==[br] and
             all(reaches(ir["entry"],b) and reaches(selected,b) and not reaches(ir["entry"],b,selected) for b in samples),
             "different exact dominating lexical access guard edge")
    def sampled_slot(value):
        a=prod[value];need(a["op"]=="load" and len(a["places"])==1,"different actual lexical bounded load producer")
        return places[a["places"][0]]["symbol"],a["block"]

    conditions={(x["Block"],x["True"]):x["Source"] for x in proof["guards"]+proof["short_circuit"]}
    conditions.update({(x["Block"],x["False"]):x["Source"] for x in proof["guards"]+proof["short_circuit"]})
    for sp,x in by_bound.items():
        need(x["BaseSymbol"]==path_slot,"different original lexical bounded base storage")
        op=coords[(x["site"]["block"],x["site"]["instruction"])]
        if sp==(6781,6788):
            need(x["Basis"]=="nonempty_string_index_zero" and x["BoundSymbol"]==0 and x["Contract"]=="" and
                 conditions.get((x["Branch"],x["Selected"]))==x["Condition"],"different original lexical index guard")
            slot,sample=sampled_slot(places[op["places"][0]]["base"]);need(slot==path_slot,"different original lexical bounded load slot")
            selected_edge(x,[op["block"],sample])
        elif sp==(7405,7423):
            need(x["Basis"]=="volume_prefix_length" and x["Contract"]=="go.func/v1:path/filepath#VolumeName" and
                 x["BoundSymbol"] in proof["local_symbols"] and x["Branch"]==x["Selected"]==0,"different original lexical volume bound")
            bound=prod[op["inputs"][1]];need(bound["op"]=="len" and len(bound["inputs"])==1,"different actual lexical volume length producer")
            slot,_=sampled_slot(bound["inputs"][0]);need(slot==x["BoundSymbol"],"different original lexical bounded load slot")
        else:
            need(x["Basis"]=="nonnegative_last_byte_position_or_successor" and x["Contract"]=="go.func/v1:strings#LastIndexByte" and
                 x["BoundSymbol"] in proof["local_symbols"] and conditions.get((x["Branch"],x["Selected"]))==x["Condition"],
                 "different original lexical last-byte range guard")
            bound=prod[op["inputs"][1]]
            if sp!=(6971,6979):
                need(bound["op"]=="binary" and bound.get("token")=="+" and len(bound["inputs"])==2 and prod[bound["inputs"][1]]["op"]=="const" and prod[bound["inputs"][1]].get("scalar_constant")=="1","different actual lexical successor bound producer")
                value=bound["inputs"][0]
            else:value=op["inputs"][1]
            slot,sample=sampled_slot(value);need(slot==x["BoundSymbol"],"different original lexical bounded load slot")
            selected_edge(x,[op["block"],sample])
    need(len({x["BoundSymbol"] for sp,x in by_bound.items() if sp not in ((6781,6788),(7405,7423))})==1,
         "different shared exact original last-byte index slot")
    physical=ir["calls"]
    def key(c):
        if c.get("cut") is not None:return c["cut"]["id"]
        return "go.func/v1:"+c["source"]["target_package"]+"#"+c["source"]["target_name"]
    # Exact observed source identities and typed ABI. No installed SDK provider.
    cut_rows={}
    for c in physical:cut_rows.setdefault(key(c),[]).append(c)
    cuts=r.get("cuts")
    need(isinstance(cuts,list) and len(cuts)==6 and {c["stable_cut_key"] for c in cuts}==set(cut_rows),"different complete lexical cut roster")
    typed={v["id"]:v["type"] for v in ir["value_rows"]}
    rust={"uint32":"u32","byte":"u8","uint8":"u8","string":"Vec<u8>","int":"i64","bool":"bool"}
    methods={}
    for c in cuts:
        k=c["stable_cut_key"];calls=cut_rows[k];first=calls[0]
        need(c.get("needs_independent_implementation") is True and c.get("calls")==len(calls) and c.get("source")==first["source"] and
             c.get("declaration")==first.get("cut") and not c.get("receiver") and
             all((x["instance"],x["symbol"])==(c["instance"],c["symbol"]) for x in calls),
             "different exact lexical caller cut custody")
        for csite in calls:
            for direction in ("params","results"):
                values=csite["inputs" if direction=="params" else "results"];abi=c[direction]
                need(len(values)==len(abi) and all(a.get("rust_type")==rust.get(typed[v]) and
                     (a["go_type"]==typed[v] or {a["go_type"],typed[v]}=={"byte","uint8"}) for a,v in zip(abi,values)),
                     "different exact lexical caller cut ABI")
        name=c["rust_name"]
        need(re.fullmatch(r"cut_[A-Za-z_][A-Za-z_0-9]*_[0-9a-f]{16}",name) is not None and name.endswith(digest(k.encode())[:16]) and name not in methods,
             "different exact lexical caller cut symbol")
        methods[name]=c
    trait="pub trait RootCuts: 'static {\n"+"".join("    fn "+c["rust_name"]+"("+", ".join("arg"+str(j)+": "+a["rust_type"] for j,a in enumerate(c["params"]))+") -> "+c["results"][0]["rust_type"]+";\n" for c in sorted(cuts,key=lambda x:x["stable_cut_key"]))+"}\n"
    need(r.get("cut_trait_rust")==trait,"different exact generated lexical cut trait")
    raw=r.get("rust_fragment");symbol=r.get("rust_symbol")
    need(isinstance(raw,str) and 0<len(raw.encode())<=128<<10 and isinstance(symbol,str) and
         re.fullmatch(r"s_[1-9][0-9]*_g_allowsCompactLeafLogPayload",symbol) is not None,
         "different exact original lexical generated root")
    need(re.fullmatch(r"pub fn "+re.escape(symbol)+r"<Cut: crate::go_root_observation_abi::RootCuts>\(mut [A-Za-z_][A-Za-z_0-9]*: u32, mut [A-Za-z_][A-Za-z_0-9]*: Vec<u8>\) -> bool \{",raw.splitlines()[0]) is not None,
         "different actual lexical generated root ABI")
    try:files,code=files_from_receipt(r)
    except ValueError as exc:raise ns["ProbeError"](str(exc)) from exc
    # The actual ordinary dispatcher must preserve every verified branch,
    # jump and explicit result as well as each reached call's arguments.
    arms=list(re.finditer(r"(?m)^([1-9][0-9]*) => \{$",code))
    need([int(a.group(1)) for a in arms]==list(range(1,ir["blocks"]+1)) and
         "let mut pc: u32 = "+str(ir["entry"])+";\nloop {\nmatch pc {" in code,
         "different exact lexical emitted dispatcher roster")
    body={int(a.group(1)):code[a.end():arms[i+1].start() if i+1<len(arms) else len(code)] for i,a in enumerate(arms)}
    for t in ir["terminators"]:
        kind=t["kind"];inputs=t["inputs"];targets=t["targets"];arm=body[t["block"]]
        if kind==1:line="pc = "+str(targets[0])+";"
        elif kind==2:line="pc = if t_"+str(inputs[0])+" { "+str(targets[0])+" } else { "+str(targets[1])+" };"
        elif kind==3:line="return t_"+str(inputs[0])+".clone();"
        else:line="unreachable!("
        need(arm.count(line)==1,"different exact lexical emitted dispatcher terminator")
    for c in cuts:
        for call in cut_rows[c["stable_cut_key"]]:
            line="t_"+str(call["results"][0])+" = Cut::"+c["rust_name"]+"("+", ".join("t_"+str(v)+".clone()" for v in call["inputs"])+");"
            need(body[call["block"]].count(line)==1,"different exact lexical emitted call coordinates/arguments")
    need(code.count("Cut::")==len(physical),"different complete lexical emitted cut census")
    raw_arms=list(re.finditer(r"(?m)^([1-9][0-9]*) => \{$",raw))
    raw_body={int(a.group(1)):raw[a.end():raw_arms[i+1].start() if i+1<len(raw_arms) else len(raw)] for i,a in enumerate(raw_arms)}
    need(set(raw_body)==set(body),"different raw lexical emitted dispatcher roster")
    def ix(v):return "i64::try_from(t_"+str(v)+".clone()).unwrap_or(-1)"
    for x in bounds:
        site=x["site"];op=coords[(site["block"],site["instruction"])]
        if op["op"]=="load":
            place=places[op["places"][0]]
            expr="*(t_"+str(place["base"])+').get(usize::try_from('+ix(place["index"])+').expect("string index out of range")).expect("string index out of range")'
        else:
            base,bound=op["inputs"]
            low=ix(bound) if op["bound_mask"]==1 else "0i64"
            high=ix(bound) if op["bound_mask"]==2 else 'i64::try_from(__rg_bytes.len()).expect("Go string length overflow")'
            expr="{ let __rg_bytes = &(t_"+str(base)+'); let lo = usize::try_from('+low+').expect("string bounds out of range"); let hi = usize::try_from('+high+').expect("string bounds out of range"); __rg_bytes.get(lo..hi).expect("string bounds out of range").to_vec() }'
        line="t_"+str(site["value"])+" = "+expr+";"
        need(raw_body[site["block"]].count(line)==1,"different exact emitted lexical access operand/mask")

    manifest=json.dumps(r,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()+b"\n"
    need(0<len(manifest)<=1024*1024 and all(0<len(x)<=512*1024 for x in files.values()),"different bounded public lexical assets")
    files[MANIFEST]=manifest
    return {"status":"fragment_rendered","rust_symbol":symbol,"rust_sha256":r["rust_sha256"],"cut_trait_sha256":r["cut_trait_sha256"],
        "manifest_sha256":digest(manifest),"cuts":cuts,"lexical_bounds":bounds,"lexical_contracts":contracts,"params":params,"results":results,
        "generated_files":{n:{"bytes":len(x),"sha256":digest(x)} for n,x in files.items()},
        "emission_authority":False,"application_authority":False,"provider_authority":False,"startup_authority":False,
        "cut_implementation_authority":False,"execution_authority":False},files
def matcher(ns,x,receipt,source,pins):
    need,ProbeError=ns["need"],ns["ProbeError"]
    focus=x.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("root_observation_requested") is True and focus.get("root_observation_fragment_requested") is True and
         not focus.get("root_cut_local_ir_requested") and not focus.get("root_cut_fragment_requested") and not focus.get("root_cut_local_ir") and
         not focus.get("local_body") and not focus.get("root_fragment"),
         "different explicit lexical fragment report-only mode")
    projected=copy.deepcopy(focus)
    projected["root_observation_fragment_requested"]=False
    if isinstance(projected.get("root_observation"),dict):projected["root_observation"].pop("fragment",None)
    actual=PRIOR["matcher"](ns,dict(x,focused_source_calls=projected),receipt,source,pins)
    if not actual["complete"] or not actual.get("root_observation",{}).get("verified_cfg"):return actual
    old_ir=projected["root_observation"]
    raw=focus["root_observation"]
    actual["independent_contract_source_sha256"]=authenticate_contract_sources(ns)
    summary,files=check_fragment(ns,raw,focus)
    actual["root_fragment"]=summary
    if files is None:return actual
    def refused(mutate,why):
        changed=copy.deepcopy(raw);mutate(changed["fragment"]["receipt"])
        try:check_fragment(ns,changed,focus)
        except ProbeError as exc:
            need(str(exc)==why,"different copied lexical fragment control boundary: "+str(exc));return True
        raise ProbeError("incorrect copied lexical emitted receipt accepted")
    def wrong_bound(r):r["lexical_bounds"][0]["BaseSymbol"]=raw["formal_rows"][0]["symbol"]
    def wrong_bound_sample(r):
        x=next(x for x in r["lexical_bounds"] if x["Basis"]=="volume_prefix_length")
        x["BoundSymbol"]=next(v for v in raw["read_only_lexical"]["local_symbols"] if v!=x["BoundSymbol"])
    def wrong_contract(r):r["lexical_contracts"][0]["source_sha256"]={}
    def wrong_cut(r):r["cuts"][0]["calls"]+=1
    def swapped_guard(r):
        t=next(t for t in raw["terminators"] if t["kind"]==2)
        cond="pc = if t_"+str(t["inputs"][0])+" { "
        old=cond+str(t["targets"][0])+" } else { "+str(t["targets"][1])+" };"
        new=cond+str(t["targets"][1])+" } else { "+str(t["targets"][0])+" };"
        need(r["rust_fragment"].count(old)==1,"different exact copied lexical branch control")
        r["rust_fragment"]=r["rust_fragment"].replace(old,new,1);r["rust_sha256"]=digest(r["rust_fragment"].encode())
    def wrong_view_operand(r):
        view=next(x for x in raw["instruction_rows"] if x["op"]=="slice_view");base=view["inputs"][0]
        old="let __rg_bytes = &(t_"+str(base)+");";other=next(v["id"] for v in raw["value_rows"] if v["id"]!=base and v["type"]=="string")
        need(r["rust_fragment"].count(old)==1,"different copied lexical access operand control")
        r["rust_fragment"]=r["rust_fragment"].replace(old,"let __rg_bytes = &(t_"+str(other)+");",1);r["rust_sha256"]=digest(r["rust_fragment"].encode())
    summary["receipt_controls"]={
        "wrong_access_storage":refused(wrong_bound,"different original lexical bounded base storage"),
        "wrong_bound_sample":refused(wrong_bound_sample,"different original lexical bounded load slot"),
        "wrong_contract_source":refused(wrong_contract,"different selected lexical caller contracts"),
        "wrong_cut_count":refused(wrong_cut,"different exact lexical caller cut custody"),
        "rehashed_wrong_dispatch":refused(swapped_guard,"different exact lexical emitted dispatcher terminator"),
        "rehashed_wrong_view_operand":refused(wrong_view_operand,"different exact emitted lexical access operand/mask"),
    }
    need(sys.argv.count("--out")==1,"different exact source output argument")
    out=Path(sys.argv[sys.argv.index("--out")+1])
    need(out.is_absolute() and out.resolve(strict=True)==out and out.is_dir(),"nonphysical source output")
    stage=out/"fragment-assets.staging";dest=out/"fragment-assets"
    need(not stage.exists() and not stage.is_symlink() and not dest.exists() and not dest.is_symlink(),"different fresh lexical source asset output")
    stage.mkdir(mode=0o700)
    try:
        for name,data in files.items():
            need(Path(name).name==name,"invalid generated lexical source filename")
            with (stage/name).open("xb") as f:f.write(data)
        need({x.name for x in stage.iterdir()}==set(files) and all((stage/name).read_bytes()==data for name,data in files.items()),
             "different complete staged lexical source bytes")
        os.rename(stage,dest)
    finally:
        if stage.exists():shutil.rmtree(stage)
    return actual

def export(out):
    def require(ok,msg):
        if not ok:raise ValueError(msg)
    require(out.is_absolute() and out.resolve(strict=True)==out and out.is_dir(),"different physical successful lexical source proof")
    result=json.loads((out/"RESULT.json").read_bytes())
    require(result.get("schema")==SCHEMA and result.get("outcome")==SUCCESS and result.get("native_original_executed") is False and
            result.get("rust_application_built_or_executed") is False,"only successful lexical source-only proof may be exported")
    summary=result["archive_admission"]["focused_source_calls"]["root_fragment"]
    require(summary.get("status")=="fragment_rendered" and all(summary.get(k) is False for k in
            ("emission_authority","application_authority","provider_authority","startup_authority","cut_implementation_authority","execution_authority")) and
            all(summary["receipt_controls"].values()),"different successful generated lexical source proof summary")
    directory=out/"fragment-assets"
    require(directory.resolve(strict=True)==directory and directory.is_dir(),"different physical generated lexical source directory")
    manifest=(directory/MANIFEST).read_bytes()
    require(0<len(manifest)<=1024*1024 and digest(manifest)==summary["manifest_sha256"],"different successful lexical source manifest")
    r=json.loads(manifest);files,_=files_from_receipt(r);files[MANIFEST]=manifest
    require({x.name for x in directory.iterdir()}==set(files) and set(summary["generated_files"])==set(files),"different complete public lexical source asset roster")
    for name,data in files.items():
        path=directory/name
        require(path.resolve(strict=True)==path and path.is_file() and path.read_bytes()==data and
                len(data)<=512*1024 and summary["generated_files"].get(name)=={"bytes":len(data),"sha256":digest(data)},
                "different exact retained public lexical asset")
    chunk_bytes=3072;chunks=[manifest[i:i+chunk_bytes] for i in range(0,len(manifest),chunk_bytes)]
    print(json.dumps({"retained_public_source_bundle":{"schema":"rg-retained-public-fragment-bundle/v1","encoding":"base64",
        "manifest_bytes":len(manifest),"manifest_sha256":digest(manifest),"chunk_bytes":chunk_bytes,"chunks":len(chunks),
        "files":summary["generated_files"]}},sort_keys=True))
    for index,chunk in enumerate(chunks):
        print(json.dumps({"retained_public_source_chunk":{"offset":index*chunk_bytes,"bytes":len(chunk),
            "sha256":digest(chunk),"base64":base64.b64encode(chunk).decode("ascii")}},sort_keys=True))

def main():
    if len(sys.argv)==4 and sys.argv[1:3]==["--export-retained-public-source-bundle","--out"]:
        export(Path(sys.argv[3]));return 0
    support=pinned(SUPPORT,SUPPORT_BLOB)
    code=support["run_source_census"]({"root_id":ROOT,"root_role":"function","root_signature":SOURCE["SIG"],
        "root_file":SOURCE["ROOT_FILE"],"root_file_blob":SOURCE["ROOT_BLOB"],"root_file_bytes":8752,
        "decl_start":6253,"decl_end":7561,"decl_sha256":SOURCE["DECL_SHA"],"body_sha256":SOURCE["BODY_SHA"],"decl_blob":"004f4d76b2b03cec63c5660fdfcca238c416661b",
        "command":SOURCE["COMMAND"],"command_bytes":SOURCE["COMMAND_BYTES"],"wrapper":SOURCE["WRAPPER"],"wrapper_bytes":SOURCE["WRAPPER_BYTES"],
        "sites":SOURCE["SITES"],"cuts":SOURCE["CUTS"],"stock_source_pins":SOURCE["STOCK"],"outcome_prefix":"original_leaf_compact_eligibility_fragment",
        "compiler_parent":PARENT,"observe_root":True,"emit_root":True,
        "report_schema":SCHEMA,"observation_kind":"scalar"},matcher)
    # A complete independently authenticated source/IR receipt with a
    # recognized private fragment refusal is a measured boundary, not
    # generated code. Integrity failure and source interruption stay red.
    if code==1 and sys.argv.count("--out")==1:
        out=Path(sys.argv[sys.argv.index("--out")+1]);path=out/"RESULT.json"
        if path.is_file() and not path.is_symlink() and path.resolve(strict=True)==path:
            result=json.loads(path.read_bytes());focus=result.get("archive_admission",{}).get("focused_source_calls") or {}
            root=focus.get("root_observation") or {};fragment=focus.get("root_fragment") or {}
            if (result.get("schema")==SCHEMA and result.get("outcome")=="original_leaf_compact_eligibility_fragment_private_root_fragment_not_observed" and
                result.get("compiler_parent")==PARENT and result.get("compiler_stage")=="source" and
                result.get("native_original_executed") is False and result.get("rust_application_built_or_executed") is False and
                focus.get("complete") is True and root.get("verified_cfg") is True and root.get("actual_local_ir_rows")==108 and
                fragment.get("status")=="refused" and isinstance(fragment.get("reason"),str) and fragment["reason"].startswith(
                    ("unproved private lexical string access bound at ","unproved private read-only lexical fragment: ","different selected lexical caller contract ")) and
                not (out/"fragment-assets").exists() and not (out/"fragment-assets").is_symlink() and
                len(focus.get("receipt_controls") or {})==8 and all(x is True for x in focus["receipt_controls"].values())):
                print(json.dumps({"source_measurement":"verified_controlled_fragment_refusal","fragment_rendered":False,"reason":fragment["reason"]},sort_keys=True))
                return 0
    return code
if __name__=="__main__":sys.exit(main())
