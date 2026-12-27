#!/usr/bin/env python3
"""Rejoin retained actual original decoder call-site SSA to emitted Rust.

This is an artifact-only evidence check of the exact canonical generated
statements for the already observed source/physical call sites, not a
general Rust parser, source compiler replay, or all-SSA semantic proof.
"""
import argparse
import copy
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import tempfile
import zipfile

PRIOR_HEAD="e8eb08cdcfb069fc3950a9c293215e86ce0a980d"
PRIOR_TREE="4339b0421c6d5a569aee9c8a2a7d360fdc9f2d88"
SOURCE=(17998101742,163265,"f3f3b47cb4a8c1e33be10e8c14bef2c5c2c0aaa964fbf85bde52103a850ae5d0")
DIAG=(17998265361,1529338,"af4ea4fac74c24c1ce32a44b362d41d8755c92f8cca34ef36e74d765f523987d")
RESULT_SHA="cc451c0dcd494eb3738bc7ed12d2bdeb3572d48ff542c607bd525b9c588e1647"
DIAG_PIN={"bytes":10647675,"sha256":"72477a09c1cefb03732c43d52ba2480a63cf2352cf9c2b826f059884ed78c2ce"}
ROOT="go.func/v1:treedb.dev/internal/valuelog#decodeLeafValuePtrSummary"
SOURCE_FILES={
 "decoder-fragment.json":"4c258d52a6488cd622bfdaec6eaab3618d0bacc7f9751b8add366f26385e9a03",
 "decoder.rs":"39ad113f0dbd44e46706d92e9034c6e6863398adf773f4769a9c5eea0862488a",
 "go_callable.rs":"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
 "go_fmt_scalar.rs":"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c",
 "go_interface.rs":"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
 "go_interface_std.rs":"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
 "go_memory.rs":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
 "go_memory_types.rs":"da1287e232fe9c314a6415939b6ce4411d10ad3493209d5c1933fc524c4e3925",
 "go_root_observation_abi.rs":"cab64351b602bb6fbf4b5c615a91f193193460cc900d1c7bb6b70046ec6be9ae",
}
CUT_KEYS={"New":"go.func/v1:errors#New","Checksum":"go.func/v1:treedb.dev/internal/crc#Checksum",
          "IsValueLogFileID":"go.func/v1:treedb.dev/engine/page#IsValueLogFileID",
          "Reset":"go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.Reset"}
EXPECTED_COUNTS={"New":1,"Checksum":1,"IsValueLogFileID":1,"Reset":7,"Uint16":4,"Uint32":3,"Uint64":1}

def need(ok,reason):
    if not ok:raise ValueError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def physical(path):
    p=Path(path)
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical retained ZIP")
    return p

def members(path,expected,wanted,allowed,dirs=(),total_limit=32<<20):
    _,size,digest=expected
    p=physical(path);need(p.stat().st_size==size,"different retained source/diagnostic ZIP extent")
    raw=p.read_bytes();need(len(raw)==size and sha(raw)==digest,"different exact retained source/diagnostic ZIP bytes")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        infos=z.infolist();need(0<len(infos)<=32 and len({x.filename for x in infos})==len(infos),"different retained ZIP unique bounded roster")
        names={};total=0
        for x in infos:
            n=x.filename;q=PurePosixPath(n);mode=x.external_attr>>16
            need(n and not q.is_absolute() and ".." not in q.parts and "\\" not in n and not x.flag_bits&1 and 0<=x.file_size<=total_limit,
                 "different regular bounded retained ZIP member")
            total+=x.file_size;need(total<=total_limit,"different bounded retained ZIP size")
            if x.is_dir():need(n in dirs and stat.S_IFMT(mode) in (0,stat.S_IFDIR),"unexpected retained ZIP directory")
            else:need(n in allowed and stat.S_IFMT(mode) in (0,stat.S_IFREG),"unexpected retained ZIP file");names[n]=x
        need(set(names)==set(allowed),"different exact retained complete ZIP file roster")
        out={}
        for n,limit in wanted.items():
            x=names[n];need(0<x.file_size<=limit,"different positive retained source/diagnostic member extent")
            with z.open(x) as f:out[n]=f.read(limit+1)
            need(len(out[n])==x.file_size,"different actual retained source/diagnostic member bytes")
        return out

def retained(source_zip,diag_zip):
    wanted={"RESULT.json":8<<20,**{"fragment-assets/"+n:2<<20 for n in SOURCE_FILES}}
    a=members(source_zip,SOURCE,wanted,set(wanted),("fragment-assets/",))
    logs={tag+"."+ext for tag in ("profile","cache","go-list","translate") for ext in ("stdout","stderr")}
    b=members(diag_zip,DIAG,{"RESULT.json":8<<20,"diagnostics.json":16<<20},{"RESULT.json","diagnostics.json",*logs},total_limit=128<<20)
    need(a["RESULT.json"]==b["RESULT.json"] and sha(a["RESULT.json"])==RESULT_SHA and pin(b["diagnostics.json"])==DIAG_PIN,
         "different exact retained original decoder result/diagnostics")
    files={n:a["fragment-assets/"+n] for n in SOURCE_FILES}
    need(all(sha(data)==SOURCE_FILES[n] for n,data in files.items()),"different exact retained actual generated source hashes")
    prior=json.loads(a["RESULT.json"]);diag=json.loads(b["diagnostics.json"]);r=json.loads(files["decoder-fragment.json"])
    need(prior.get("outcome")=="original_summary_decoder_private_root_fragment_rendered_no_execution" and
         prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False and
         prior.get("root_fragment",{}).get("file_hashes")==SOURCE_FILES and
         prior.get("root_fragment_controls")==dict.fromkeys(("root_width","caller_error_count","cut_symbol","endian_order"),True) and
         diag.get("stage")=="source" and diag.get("graph_state")=="not_built" and diag.get("functions")==[] and diag.get("override_candidates")==[] and
         not diag.get("emission") and diag["archive_source_admission"].get("typecheck_started") is False,
         "different exact prior checked source-only authority")
    focus=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"];ir=focus["root_observation"]
    need(ir.get("status")=="local_ir_observed" and ir.get("root")==ROOT and ir.get("declaration")==focus["bodies"][0] and
         ir["fragment"].get("status")=="fragment_rendered" and ir["fragment"].get("receipt")==r and
         r.get("schema")=="go2rust-focused-root-observation-fragment/v1" and r.get("declaration")==ir["declaration"] and
         all(r.get(k) is False for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")) and
         r.get("rust_fragment")==files["decoder.rs"].decode() and r.get("rust_sha256")==sha(files["decoder.rs"]) and
         r.get("rust_types")==files["go_memory_types.rs"].decode() and r.get("cut_trait_rust")==files["go_root_observation_abi.rs"].decode(),
         "different exact retained actual original root fragment receipt/source")
    return prior,ir,r

def marker_counts(rust,cuts):
    return {**{"u"+str(width*8):rust.count("u"+str(width*8)+"::from_le_bytes(") for width in (2,4,8)},
            **{c["rust_name"]:rust.count("Cut::"+c["rust_name"]+"(") for c in cuts}}

def emitted_sites(ir,r):
    rust=r["rust_fragment"]
    need(isinstance(rust,str) and 0<len(rust.encode())<=128<<10 and sha(rust.encode())==r.get("rust_sha256"),
         "different exact generated root fragment digest")
    need((ir["blocks"],ir["instructions"],ir["values"],ir["places"],ir["mutable_formal"])==(80,441,335,237,4),
         "different exact prior actual physical root extent")
    lines={};current=None
    for raw in rust.splitlines():
        line=raw.strip()
        m=re.fullmatch(r"([1-9][0-9]*) => [{]",line)
        if m:
            current=int(m.group(1));need(current not in lines,"duplicate emitted physical block arm");lines[current]=[]
        elif current is not None:lines[current].append(line)
    need(list(lines)==list(range(1,81)),"different complete emitted physical block arms")
    ops={};producer={}
    for op in ir["instruction_rows"]:
        at=(op["block"],op["index"]);need(at not in ops and at[0] in lines,"different physical instruction identity");ops[at]=op
        for v in op["results"]:
            need(v not in producer,"duplicate observed physical value producer");producer[v]=op
    need(len(ops)==441 and set(producer)==set(range(1,336)),"different complete actual physical instruction/value census")
    places={p["id"]:p for p in ir["place_rows"]}
    need(len(places)==237 and ir["formal_rows"][2]["symbol"]==ir["mutable_formal"] and ir["formal_rows"][2]["name"]=="dst",
         "different exact mutable source formal")
    cuts={c["source"]["target_name"]:c for c in r["cuts"]}
    need(set(cuts)==set(CUT_KEYS) and len(r["cuts"])==4 and all(cuts[n]["stable_cut_key"]==CUT_KEYS[n] and cuts[n]["calls"]==EXPECTED_COUNTS[n] for n in cuts),
         "different exact typed caller cut roster")
    endian={(e["call"]["block"],e["call"]["instruction"]):e for e in r["endian_sites"]}
    need(len(endian)==len(r["endian_sites"])==8,"different exact observed endian call roster")
    stock=[x for x in r["records"] if x.get("go_type")=="encoding/binary.littleEndian" and x.get("go_owner")=="encoding/binary"]
    need(len(stock)==1 and stock[0]["fields"]==[] and re.fullmatch(r"Record_[1-9][0-9]*",stock[0]["rust_name"]),"different actual little-endian stateless receiver type")
    stock_type="crate::go_memory_types::"+stock[0]["rust_name"]
    counts={};seen=set();seen_methods=set();evidence=[];control_lines={}
    def line_position(block,line,reason):
        matches=[i for i,x in enumerate(lines[block]) if x==line]
        need(len(matches)==1,reason)
        return matches[0]
    for call in ir["calls"]:
        at=(call["block"],call["instruction"]);name=call["source"]["target_name"]
        need(name in EXPECTED_COUNTS and at not in seen,"different actual observed call site identity")
        seen.add(at);counts[name]=counts.get(name,0)+1
        op=ops.get(at)
        need(op is not None and op["op"]=="call" and op["inputs"]==call["inputs"] and op["results"]==call["results"],
             "different exact physical call/operand rejoin")
        p={"block":at[0],"instruction":at[1],"name":name,"inputs":call["inputs"],"results":call["results"]}
        if name in ("Uint16","Uint32","Uint64","Reset"):
            m=call["method_value"];recv=call["receiver_value"]
            need(m not in seen_methods and op.get("callee")==m and not op.get("symbol") and not op.get("instance"),"different exact physical bound call value")
            seen_methods.add(m);mo=producer[m];ro=producer[recv]
            need(mo["op"]=="method_ref" and mo["inputs"]==[recv] and mo["results"]==[m] and mo.get("symbol")==call["symbol"] and mo.get("instance")==call["instance"] and
                 ro["op"]=="load" and ro["results"]==[recv] and len(ro["places"])==1 and
                 ro["block"]==mo["block"]==at[0] and ro["index"]<mo["index"]<at[1],
                 "different exact actual sampled receiver/method/call producer chain")
            place=places[ro["places"][0]];need(place["kind"]=="symbol","different actual sampled receiver storage")
            if name=="Reset":
                c=cuts[name];need(call["inputs"]==[] and call["results"]==[] and call["instance"]==c["instance"] and call["symbol"]==c["symbol"] and
                                   place.get("symbol")==ir["mutable_formal"] and place.get("name")=="dst" and mo["receiver"]==2,
                                   "different actual sampled pointer receiver cut")
                receiver_line=f"t_{recv} = (v_{ir['mutable_formal']}_g_dst).load();"
                method_line=f"t_{m} = {{ let _g_receiver = t_{recv}.clone(); crate::go_callable::Func::new(move |(): ()| Cut::{c['rust_name']}(_g_receiver.clone())) }};"
                call_line=f"let _ = t_{m}.call_or((), crate::go_callable::nil_call);"
                reason="different emitted sampled Reset receiver/cut statement"
                control_lines.setdefault("receiver",(method_line,recv))
            else:
                e=endian.get(at);width={"Uint16":2,"Uint32":4,"Uint64":8}[name];word="u"+str(width*8)
                need(e is not None and e["call"]==call and e.get("little_endian") is True and e.get("width")==width and
                     len(call["inputs"])==len(call["results"])==1 and place.get("name")=="LittleEndian" and mo["receiver"]==1,
                     "different actual canonical stock endian physical site")
                a,=call["inputs"];out,=call["results"]
                receiver_line=f"t_{recv} = <{stock_type}>::default();"
                indexes=", ".join(f"args.0.get({i})" for i in range(width))
                method_line=f"t_{m} = {{ let receiver = (t_{recv}).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),{word}>::new(move |args: (crate::go_memory::Slice<u8>,)| -> {word} {{ let _ = &receiver; let _ = args.0.get({width-1}); {word}::from_le_bytes([{indexes}]) }}) }};"
                call_line=f"t_{out} = t_{m}.call_or((t_{a}.clone(),), crate::go_callable::nil_call);"
                reason="different emitted canonical endian receiver/index/load statement"
                control_lines.setdefault("endian",(method_line,width))
                control_lines.setdefault("slice",(call_line,a))
            rline=line_position(at[0],receiver_line,reason)
            mline=line_position(at[0],method_line,reason)
            cline=line_position(at[0],call_line,"different emitted bound call slice/void operand statement")
            need(rline<mline<cline,"different emitted sampled receiver/method/call statement order")
            p.update({"method_value":m,"receiver_value":recv,"receiver_instruction":ro["index"],"method_instruction":mo["index"],
                      "receiver_line":rline,"method_line":mline,"call_line":cline,
                      "receiver_statement_sha256":sha(receiver_line.encode()),"method_statement_sha256":sha(method_line.encode()),
                      "call_statement_sha256":sha(call_line.encode())})
        else:
            c=cuts[name];need(call["instance"]==c["instance"] and call["symbol"]==c["symbol"] and len(call["inputs"])==len(call["results"])==1 and
                               op.get("instance")==call["instance"] and op.get("symbol")==call["symbol"] and not op.get("callee") and
                               not call.get("method_value") and not call.get("receiver_value"),"different exact physical direct cut call")
            a,=call["inputs"];out,=call["results"]
            call_line=f"t_{out} = Cut::{c['rust_name']}(t_{a}.clone());"
            cline=line_position(at[0],call_line,"different emitted direct caller cut argument statement")
            p.update({"call_line":cline,"call_statement_sha256":sha(call_line.encode())})
            if name=="IsValueLogFileID":control_lines["cut"]=(call_line,a)
        evidence.append(p)
    need(counts==EXPECTED_COUNTS and len(seen)==18 and len(seen_methods)==15 and len(evidence)==18,
         "different exact complete emitted physical call/receiver census")
    expected={**{"u16":4,"u32":3,"u64":1},**{c["rust_name"]:c["calls"] for c in cuts.values()}}
    need(marker_counts(rust,list(cuts.values()))==expected,"different exact complete emitted marker census")
    return evidence,control_lines

def copied_controls(ir,r,lines):
    base=r["rust_fragment"];counts=marker_counts(base,r["cuts"])
    def refused(label,old,new,reason):
        need(base.count(old)==1 and old!=new,"different actual copied marker-preserving control geometry")
        q=copy.deepcopy(r);q["rust_fragment"]=base.replace(old,new,1);q["rust_sha256"]=sha(q["rust_fragment"].encode())
        need(marker_counts(q["rust_fragment"],q["cuts"])==counts and q["rust_sha256"]!=r["rust_sha256"],
             "different self-consistent marker-preserving copied source control")
        try:emitted_sites(ir,q)
        except ValueError as e:need(str(e)==reason,"different exact "+label+" refusal: "+str(e));return True
        raise ValueError("counterfeit emitted "+label+" accepted")
    endian,w=lines["endian"]
    bad_endian=endian.replace("from_le_bytes([args.0.get(0)","from_le_bytes([args.0.get(1)",1)
    slice_line,a=lines["slice"]
    # Pick a different actual same-typed sampled slice operand, not a
    # fabricated ID. This is a copied source control, never executable.
    second=next(e["call"]["inputs"][0] for e in r["endian_sites"] if e["call"]["inputs"][0]!=a)
    bad_slice=slice_line.replace(f"t_{a}.clone()",f"t_{second}.clone()",1)
    cutline,arg=lines["cut"];bad_cut=cutline.replace(f"t_{arg}.clone()","0u32",1)
    receiver,recv=lines["receiver"]
    other=next(c["receiver_value"] for c in ir["calls"] if c["source"]["target_name"]=="Reset" and c["receiver_value"]!=recv)
    bad_receiver=receiver.replace(f"t_{recv}.clone()",f"t_{other}.clone()",1)
    return {"endian_byte_index":refused("endian byte index",endian,bad_endian,"different emitted canonical endian receiver/index/load statement"),
            "sampled_slice_operand":refused("sampled slice operand",slice_line,bad_slice,"different emitted bound call slice/void operand statement"),
            "direct_cut_same_type_argument":refused("direct caller cut argument",cutline,bad_cut,"different emitted direct caller cut argument statement"),
            "sampled_reset_receiver":refused("sampled Reset receiver",receiver,bad_receiver,"different emitted sampled Reset receiver/cut statement")}

def main():
    p=argparse.ArgumentParser();p.add_argument("--source-artifact",required=True);p.add_argument("--diagnostic-artifact",required=True);p.add_argument("--out",required=True);a=p.parse_args()
    out=Path(a.out);need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_symlink(),"different fresh physical proof output path")
    stage=Path(tempfile.mkdtemp(prefix=".decoder-emitted-site-proof-",dir=out.parent))
    scope={"source_compiler_reexecuted":False,"native_reexecution":False,"rust_build_or_execution_replayed":False,"original_application_executed":False}
    try:
        prior,ir,r=retained(a.source_artifact,a.diagnostic_artifact)
        evidence,lines=emitted_sites(ir,r);controls=copied_controls(ir,r,lines)
        report={"schema":"rg-retained-original-decoder-emitted-call-site-operands/v1","outcome":"original_decoder_retained_emitted_call_sites_verified_no_execution",
                "prior_head":PRIOR_HEAD,"prior_tree":PRIOR_TREE,"prior_result_sha256":RESULT_SHA,
                "source_artifact":{"id":SOURCE[0],"bytes":SOURCE[1],"sha256":SOURCE[2]},
                "diagnostic_artifact":{"id":DIAG[0],"bytes":DIAG[1],"sha256":DIAG[2]},
                "root":ROOT,"rust_fragment_sha256":r["rust_sha256"],"physical_calls":18,"bound_methods":15,
                "call_sites":evidence,"controls":controls,"all_upstream_ssa_producers_semantically_reverified":False,**scope}
        with (stage/"RESULT.json").open("x") as f:json.dump(report,f,indent=2,sort_keys=True);f.write("\n")
        result_sha=sha((stage/"RESULT.json").read_bytes());need(not out.exists() and not out.is_symlink(),"different success-only proof destination")
        stage.rename(out);print(json.dumps({"result_sha256":result_sha,**report},sort_keys=True))
    except Exception as e:
        print(json.dumps({"outcome":"retained_emitted_call_site_proof_refused","first_reason":str(e),**scope},sort_keys=True));raise
    finally:
        if stage.exists():shutil.rmtree(stage)
if __name__=="__main__":main()
