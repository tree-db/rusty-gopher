#!/usr/bin/env python3
"""Independent emitted named error return proof on retained actual advanceOne.
No Go translator, native program or Rust compilation/execution is run.
"""
import argparse
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import zipfile

parent=Path(__file__).resolve(strict=True).parent
prior_path=parent/"qualify-retained-treedb-iterator-advance-one-fragment.py"
raw=prior_path.read_bytes()
if prior_path.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!="08c5199e3bb75fbe1e000a4513c879d0cc82e2e1":
    raise ValueError("different exact prior authenticated retained source helper")
spec=importlib.util.spec_from_file_location("qualified_retained_advance_one_source",prior_path)
if spec is None or spec.loader is None:raise ValueError("missing exact prior source custody helper")
prior=importlib.util.module_from_spec(spec);spec.loader.exec_module(prior)
need,sha,physical,ProbeError=prior.need,prior.sha,prior.physical,prior.ProbeError

def verify_emitted_returns(local,fragment):
    raw=fragment["rust_fragment"]
    need(sha(raw.encode())==fragment["rust_sha256"],"different actual emitted source digest")
    proof=fragment["named_error_result"]
    need(proof["result_index"]==2 and len(proof["returns"])==8,"different actual original named result roster")
    places={p["id"]:p for p in local["place_rows"]}
    ops={(op["block"],op["index"]):op for op in local["instruction_rows"]}
    points={v:op for op in local["instruction_rows"] for v in op["results"]}
    terms={r["block"]:r for r in local["returns"]}
    symbols={}
    for p in places.values():
        if p["kind"]=="symbol" and p.get("name") in ("key","flags","err"):
            name=p["name"];symbol=p.get("symbol")
            need(symbol and (name not in symbols or symbols[name]==symbol),"different actual checked named result symbol")
            symbols[name]=symbol
    need(set(symbols)=={"key","flags","err"} and symbols["err"]==proof["symbol"],"different actual original named slot identity")
    slots=["v_%d_g_%s"%(symbols[n],n) for n in ("key","flags","err")]
    err=slots[-1]
    expected_ret="return ("+", ".join(x+".load()" for x in slots)+");"
    def store(v):return "(%s).store((t_%d).clone());"%(err,v)
    def nil(v):return "t_%d = crate::go_root_cut_abi::RootCutError::Nil;"%v
    def exact_store(row,b,i,v):
        op=ops[(b,i)]
        need(op["op"]=="store" and op["inputs"]==[v] and len(op["places"])==1 and places[op["places"][0]]["kind"]=="symbol" and
             places[op["places"][0]]["symbol"]==symbols["err"] and (row is None or op["places"]==[row["place"]]),"different actual physical named error store")
        return op
    init=ops[(proof["initial_block"],proof["initial_store"])]
    need(len(init["inputs"])==1,"different exact initial error result store")
    iv=init["inputs"][0]
    exact_store(None,proof["initial_block"],proof["initial_store"],iv)
    need(points[iv]["op"]=="zero" and points[iv]["block"]==proof["initial_block"] and points[iv]["index"]<proof["initial_store"],"different actual initial error zero")
    expected={proof["initial_block"]:[nil(iv),store(iv)]}
    rows={}
    for row in proof["returns"]:
        b,i,v=row["block"],row["instruction"],row["value"]
        need(b not in rows and b in terms and terms[b]["use_result_slots"] is True and not terms[b]["inputs"] and row["result_symbol"]==symbols["err"],"different exact original named return block")
        rows[b]=row
        exact_store(row,b,i,v)
        prod=points[v]
        need(prod["block"]==b and prod["index"]<i and prod["span"]==row["error_source"],"different actual sampled returned value")
        if row["kind"]=="canonical_nil":
            need(prod["op"]=="zero" and not row.get("error_read_symbol"),"different checked canonical nil source")
            producer=nil(v)
        else:
            need(row["kind"]=="independent_error_read" and prod["op"]=="load" and row.get("error_read_symbol"),"different checked imported sampled error source")
            read=[r for r in local["error_reads"] if r["block"]==b and r["value"]==v and r["symbol"]==row["error_read_symbol"]]
            need(len(read)==1 and prod["places"]==[read[0]["place"]] and prod["index"]==read[0]["instruction"],"different actual typed imported error-read operand")
            producer="t_%d = Cut::read_error_%d();"%(v,row["error_read_symbol"])
        expected.setdefault(b,[]).extend([producer,store(v),expected_ret])
    need(set(rows)==set(terms),"different complete original named return term roster")
    blocks={};block=None
    for original_line in raw.splitlines():
        line=original_line.strip()
        if not line:continue
        if line.endswith(" => {"):
            label=line.removesuffix(" => {")
            if label.isascii() and label.isdecimal():
                block=int(label)
                need(label==str(block) and 1<=block<=local["blocks"] and block not in blocks,"different actual canonical generated root block label")
                blocks[block]=[];continue
        if line=="_ => {":block=None;continue
        if block is None:
            need("("+err+").store(" not in line and err+".store(" not in line and not line.startswith("return "),"unproved generated return/slot store outside root frame")
        else:blocks[block].append(line)
    need(len(blocks)==local["blocks"] and set(expected)<=set(blocks),"different complete actual generated root block census")
    for b,lines in blocks.items():
        wants=expected.get(b,[])
        targets=[x.split(" = ",1)[0]+" = " for x in wants if x.startswith("t_")]
        observed=[line for line in lines if ("("+err+").store(" in line or err+".store(" in line) or line.startswith("return ") or any(line.startswith(t) for t in targets)]
        need(observed==wants,"different actual generated sampled error slot store and final tuple")
    return {"slots":slots,"initial_value":iv,"returns":[{"block":b,"kind":row["kind"],"value":row["value"]} for b,row in sorted(rows.items())],
            "actual_rust_sha256":fragment["rust_sha256"]}

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--archive",required=True);p.add_argument("--source",required=True);p.add_argument("--out",required=True)
    args=p.parse_args()
    archive=physical(Path(args.archive));source=physical(Path(args.source),directory=True);out=Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(source),"different fresh physical pure receipt output")
    out.mkdir(mode=0o700)
    report={"schema":"rg-retained-advance-one-emitted-error-returns/v1","source_translation_replayed":False,"native_executed":False,
            "rust_compiled_or_executed":False,"outcome":"incomplete"}
    try:
        fragment,receipt,selection,pins=prior.reauthenticate(archive,source,out,report)
        typed,digest=prior.bounded_json(out/"retained/diagnostics.json")
        need(digest==prior.DIAGNOSTICS_SHA,"different exact retained original diagnostics")
        local=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
        expected=verify_emitted_returns(local,fragment)
        controls=[]
        row=next(r for r in expected["returns"] if r["kind"]=="independent_error_read")
        slots=expected["slots"]
        ret="return ("+", ".join(s+".load()" for s in slots)+");"
        wrong="return ("+", ".join([slots[0]+".load()",slots[1]+".load()","crate::go_root_cut_abi::RootCutError::Nil"])+");"
        store=lambda v:"(%s).store((t_%d).clone());"%(slots[-1],v)
        for mode,old,new in (("nil_return_recomputed_digest",ret,wrong),("wrong_store_recomputed_digest",store(row["value"]),store(expected["initial_value"]))):
            changed=copy.deepcopy(fragment)
            lines=changed["rust_fragment"].split("\n");in_block=False;changed_count=0
            for i,line in enumerate(lines):
                trimmed=line.strip()
                if trimmed.endswith(" => {"):in_block=trimmed==f'{row["block"]} => {{'
                if in_block and trimmed==old:
                    lines[i]=line.replace(old,new,1);changed_count+=1
            need(changed_count==1,"missing unique actual emitted error-read return/store control")
            changed["rust_fragment"]="\n".join(lines)
            changed["rust_sha256"]=sha(changed["rust_fragment"].encode())
            try:verify_emitted_returns(local,changed)
            except ProbeError:controls.append(mode)
            else:raise ProbeError("accepted altered emitted named error return "+mode)
        need(verify_emitted_returns(local,fragment)==expected,"restored actual emitted receipt changed")
        prior.full_custody(source,receipt)
        need(prior.verify_selected_local_tree(source,selection["local_source_pins"])==pins and sha(archive.read_bytes())==prior.ARCHIVE_SHA,
             "changed actual retained source/index input")
        report["emitted_return_proof"]=expected;report["mutation_controls"]=controls;report["outcome"]="retained_original_advance_one_emitted_error_returns_verified";return 0
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as e:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(e);return 1
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps(report|{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
