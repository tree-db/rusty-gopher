#!/usr/bin/env python3
"""Recheck seven independent retained original Split receipt gaps only.

The already-qualified source/runtime artifacts and emitted bytes are not
executed again. Mutants are copied serialized receipts, not claims of
ordinary Go IR verifier-validity.
"""
import argparse
import copy
import json
from pathlib import Path
import runpy
import sys

HERE=Path(__file__).resolve(strict=True).parent
RUNTIME=runpy.run_path(str(HERE/"qualify-treedb-valuelog-summary-split-root-fragment-runtime.py"))
OLD=runpy.run_path(str(HERE/"qualify-treedb-valuelog-summary-split-root-observation.py"))
need,sha,physical=(RUNTIME[k] for k in ("need","sha","physical"))
ProofError=RUNTIME["ProofError"]

def under(root,rel):
    file=physical(root/rel)
    need(root in file.parents,"different bounded original retained source path")
    return file

def index(raw):
    proof=raw["read_only_tuple"];rows=raw["instruction_rows"];places={p["id"]:p for p in raw["place_rows"]}
    defs={v:r for r in rows for v in r["results"]}
    return proof,rows,places,defs

def stores(rows,places,block,slot):
    return [r for r in rows if r["op"]=="store" and r["block"]==block and len(r["places"])==1 and places[r["places"][0]]["symbol"]==slot]

def check_precision(raw):
    proof,rows,places,defs=index(raw)
    formal=[x["symbol"] for x in raw["formal_rows"]]
    temp=proof["logical_slot"];slots=proof["result_slots"]
    need(temp not in formal,"logical temporary aliases an actual checked formal")
    entry,upper=proof["lower_branch"],proof["upper_block"]
    lo,hi=defs[proof["lower_value"]],defs[proof["upper_value"]]
    upper_store=stores(rows,places,upper,temp)[0]
    need(hi["block"]==upper and hi["index"]<upper_store["index"],"upper comparison does not precede logical store")
    init_store=stores(rows,places,entry,temp)[0];init_zero=defs[init_store["inputs"][0]]
    need(init_zero["op"]=="zero" and init_zero["block"]==entry and lo["block"]==entry and
         lo["index"]<init_zero["index"]<init_store["index"],"logical entry zero does not precede its store after lower comparison")
    errload=defs[proof["invalid_values"][2]];errsymbol=places[errload["places"][0]]["symbol"]
    need(errsymbol not in formal+slots+[temp],"caller-owned error load aliases a formal, result or temporary slot")
    first_guard=defs[lo["inputs"][0]]
    need(first_guard["block"]==entry and first_guard["op"]=="load","different actual first guard sample")
    initialization=[]
    for slot in slots:
        store=stores(rows,places,entry,slot)[0];zero=defs[store["inputs"][0]]
        need(zero["op"]=="zero" and zero["block"]==store["block"]==entry and
             zero["index"]<store["index"]<first_guard["index"],"named result zero and store do not precede guard sample")
        initialization.append({"slot":slot,"zero":zero["index"],"store":store["index"]})
    return {"logical_slot":temp,"formal_slots":formal,"result_slots":slots,"caller_error_symbol":errsymbol,
            "lower_comparison":lo["index"],"upper_comparison":hi["index"],"upper_store":upper_store["index"],
            "logical_entry_zero":init_zero["index"],"logical_entry_store":init_store["index"],
            "first_guard_load":first_guard["index"],"named_initialization":initialization}

def move_after(rows,moved,anchor):
    block=moved["block"]
    need(anchor["block"]==block and moved is not anchor,"different same-block copied order control")
    members=[r for r in rows if r["block"]==block]
    members.remove(moved);members.insert(members.index(anchor)+1,moved)
    indexes=[j for j,r in enumerate(rows) if r["block"]==block]
    for slot,row in zip(indexes,members):rows[slot]=row
    for j,row in enumerate(members):row["index"]=j

def controls(raw,verify_old):
    out={}
    def alias_temp(r):
        proof,rows,places,defs=index(r)
        old=proof["logical_slot"];replacement=r["formal_rows"][1]["symbol"]
        proof["logical_slot"]=replacement
        for p in places.values():
            if p["symbol"]==old:p["symbol"]=replacement
        for row in rows:
            if row["op"]=="declare" and row.get("symbol")==old:row["symbol"]=replacement
    def upper(r):
        p,rows,pl,defs=index(r);hi=defs[p["upper_value"]];store=stores(rows,pl,p["upper_block"],p["logical_slot"])[0]
        move_after(rows,hi,store)
    def entry(r):
        p,rows,pl,defs=index(r);store=stores(rows,pl,p["lower_branch"],p["logical_slot"])[0]
        move_after(rows,defs[store["inputs"][0]],store)
    def error(r):
        p,rows,pl,defs=index(r);op=defs[p["invalid_values"][2]]
        pl[op["places"][0]]["symbol"]=p["result_slots"][2]
    def result(r):
        p,rows,pl,defs=index(r);store=stores(rows,pl,p["lower_branch"],p["result_slots"][0])[0]
        move_after(rows,defs[store["inputs"][0]],store)
    for name,mutate,why in (
        ("logical_formal_alias",alias_temp,"logical temporary aliases an actual checked formal"),
        ("upper_use_before_definition",upper,"upper comparison does not precede logical store"),
        ("entry_zero_use_before_definition",entry,"logical entry zero does not precede its store after lower comparison"),
        ("caller_error_result_alias",error,"caller-owned error load aliases a formal, result or temporary slot"),
        ("named_result_init_reordered",result,"named result zero and store do not precede guard sample"),
    ):
        changed=copy.deepcopy(raw);mutate(changed)
        need(verify_old(changed).get("verified_cfg") is True,"copied receipt no longer discriminates historical verification gap: "+name)
        try:check_precision(changed)
        except ProofError as exc:
            need(str(exc)==why,"different exact copied receipt control boundary: "+str(exc));out[name]={"old_serialized_verifier_accepted":True,"new_precision_refused":True,"reason":why}
        else:raise ProofError("incorrect copied serialized receipt accepted: "+name)
    return out

LEXICAL_HEAD="f376b18926e1000e32cad43184ebb8872b0fa662"
LEXICAL_TREE="b8ad46fa700111e174fdf83d8e4782e66b99a997"
LEXICAL_PATH="scripts/verify/qualify-treedb-valuelog-summary-aad-retained-receipt-controls.py"
LEXICAL_BLOB="1b63b91cb29b0c02bc5be46892cece02a28e218d"

def lexical_helper(root):
    RUNTIME["tree"](root,LEXICAL_HEAD,LEXICAL_TREE)
    RUNTIME["tracked"](root,LEXICAL_PATH,LEXICAL_BLOB)
    # Only the earlier qualified bounded lexical token function, never
    # its old source/artifact/runtime main.
    return runpy.run_path(str(root/LEXICAL_PATH))["lexical_code"]

def emitted_expectations(raw):
    proof,rows,places,defs=index(raw)
    blocks={}
    names=None
    for role,block,values in (("invalid",proof["invalid_return"],proof["invalid_values"]),
                              ("valid",proof["valid_return"],proof["returned_values"])):
        writes=[r for r in rows if r["block"]==block and r["op"]=="store"]
        slots=[places[r["places"][0]] for r in writes]
        need([p["symbol"] for p in slots]==proof["result_slots"] and [r["inputs"][0] for r in writes]==values,
             "different independently verified emitted branch slot/value source")
        variables=["v_"+str(p["symbol"])+"_g_"+p["name"] for p in slots]
        need(all(name.replace("_","").isalnum() for name in variables) and (names is None or names==variables),
             "different exact emitted named result identifiers")
        names=variables
        stores="\n".join("("+name+").store((t_"+str(value)+").clone());" for name,value in zip(names,values))
        ret="return ("+", ".join(name+".load()" for name in names)+");"
        blocks[role]={"block":block,"stores":stores,"return":ret,"variables":names}
    receipt=raw["fragment"]["receipt"]
    cut=receipt["cuts"][0]["rust_name"]
    physical=raw["calls"][0]
    vals=physical["results"];inputs=physical["inputs"]
    assignment="{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2) = Cut::"+cut+"("+", ".join("t_"+str(v)+".clone()" for v in inputs)+");\n"
    assignment+="".join("t_"+str(v)+" = _g_call_result_"+str(i)+";\n" for i,v in enumerate(vals))+"}"
    err="t_"+str(proof["invalid_values"][2])+" = _g_observed_caller_error.clone();"
    return blocks,assignment,err

def emitted_precision(raw,lexical):
    blocks,assignment,err=emitted_expectations(raw)
    source=raw["fragment"]["receipt"]["rust_fragment"].encode()
    tokens=lexical(source)
    def offsets(hay,needle):return [i for i in range(len(hay)-len(needle)+1) if hay[i:i+len(needle)]==needle]
    def branch(block):
        label=[str(block),"=>","{"]
        starts=offsets(tokens,label)
        need(len(starts)==1,"different unique emitted Rust CFG branch")
        start=starts[0]+len(label);depth=1
        for end in range(start,len(tokens)):
            if tokens[end]=="{":depth+=1
            elif tokens[end]=="}":depth-=1
            if depth==0:return tokens[start:end]
        raise ProofError("unterminated emitted Rust CFG branch")
    for role,b in blocks.items():
        tok=branch(b["block"])
        tail=lexical((b["stores"]+"\n"+b["return"]).encode())
        need(tok[-len(tail):]==tail,"different actual emitted named-result stores and final return order")
        for name in b["variables"]:
            marker=lexical(("("+name+").store(").encode())
            need(len(offsets(tok,marker))==1,"unexpected emitted named-result store")
        marker=lexical((assignment if role=="valid" else err).encode())
        hits=offsets(tok,marker)
        need(len(hits)==1 and hits[0]+len(marker)<=len(tok)-len(tail),
             "different actual emitted cut/error statement code token")
    return {"invalid_block":blocks["invalid"]["block"],"valid_block":blocks["valid"]["block"],
            "ordered_result_slots":raw["read_only_tuple"]["result_slots"],"lexical_cut_and_error":True}

def emitted_controls(raw,focus,lexical,verify_old):
    blocks,assignment,err=emitted_expectations(raw)
    original=raw["fragment"]["receipt"]["rust_fragment"]
    out={}
    def refuse(name,mutated,why):
        changed=copy.deepcopy(raw);receipt=changed["fragment"]["receipt"]
        need(mutated!=original,"missing actual copied emitted statement control")
        receipt["rust_fragment"]=mutated;receipt["rust_sha256"]=sha(mutated.encode())
        need(verify_old(changed,focus)[1] is not None,"copied emitted mutant no longer discriminates historical receipt gap")
        try:emitted_precision(changed,lexical)
        except ProofError as exc:
            need(str(exc)==why,"different exact copied emitted control boundary: "+str(exc))
            out[name]={"old_serialized_verifier_accepted":True,"new_precision_refused":True,"reason":why}
        else:raise ProofError("incorrect copied emitted receipt accepted")
    valid=blocks["valid"];ret=valid["return"];names=valid["variables"]
    need(original.count(ret)==2 and original.count(assignment)==1 and original.splitlines().count(err)==1,"different actual emitted control source")
    at=original.rindex(ret)
    swapped="return ("+", ".join(name+".load()" for name in [names[1],names[0],names[2]])+");"
    refuse("valid_final_return_swapped",original[:at]+swapped+original[at+len(ret):],"different actual emitted named-result stores and final return order")
    for name,marker in (("commented_out_cut",assignment),("commented_out_caller_error",err)):
        # Preserve the exact prior raw marker line/sequence so only the
        # independent code-token check distinguishes the copied receipt.
        changed=original.replace(marker,"/*\n"+marker+"\n*/",1)
        need(marker in changed,"different retained raw counterfeit marker")
        refuse(name,changed,"different actual emitted cut/error statement code token")
    return out

def main():
    parser=argparse.ArgumentParser()
    for name in ("artifact","repository","original-source","lexical-repository","out"):parser.add_argument("--"+name,required=True)
    args=parser.parse_args();artifact=physical(args.artifact);repository=Path(args.repository);source=Path(args.original_source);lexical_repo=Path(args.lexical_repository);out=Path(args.out)
    need(repository.is_absolute() and repository.resolve(strict=True)==repository and out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists(),"different fresh physical proof output")
    out.mkdir(mode=0o700)
    report={"schema":"rg-retained-original-split-seven-physical-emitted-receipt-controls/v1","outcome":"incomplete","source_artifact":RUNTIME["SOURCE_ARTIFACT"],
            "source_head":RUNTIME["SOURCE_HEAD"],"source_compiler_invoked":False,"native_or_rust_executed":False,
            "original_application_or_startup_executed":False,"previous_runtime_replayed":False}
    try:
        RUNTIME["tree"](source,RUNTIME["ORIGINAL_HEAD"],RUNTIME["ORIGINAL_TREE"])
        rows=RUNTIME["read_artifact"](artifact);files,verified=RUNTIME["verify_split"](rows,repository)
        result=json.loads(rows["RESULT.json"]);diag=json.loads(rows["diagnostics.json"])
        checked=diag["archive_source_admission"]["diagnostic_checked_source"]
        focus=checked["focused_source_calls"];emitted=focus["root_observation"];raw=copy.deepcopy(emitted)
        raw.pop("fragment",None)
        ns={"need":need,"sha":sha,"under":under,"ProbeError":ProofError}
        pins=result["selection"]["local_source_pins"]
        def verify_old(r):return OLD["verify_ir"](ns,r,focus,None,source,pins)
        need(verify_old(raw).get("verified_cfg") is True,"different exact historical retained CFG receipt")
        report["actual"]=check_precision(raw);report["copied_receipt_controls"]=controls(raw,verify_old)
        lexical=lexical_helper(lexical_repo)
        helper=runpy.run_path(str(HERE/"qualify-treedb-valuelog-summary-split-root-fragment.py"))
        report["actual_emitted"]=emitted_precision(emitted,lexical)
        report["copied_emitted_controls"]=emitted_controls(emitted,focus,lexical,lambda r,f:helper["check_fragment"](ns,r,f))
        need(RUNTIME["read_artifact"](artifact)==rows and RUNTIME["verify_split"](rows,repository)[0]==files,"different final retained generated source custody")
        RUNTIME["tree"](source,RUNTIME["ORIGINAL_HEAD"],RUNTIME["ORIGINAL_TREE"])
        lexical_helper(lexical_repo)
        report["outcome"]="actual_retained_split_seven_physical_emitted_receipt_gaps_verified_without_execution"
        return 0
    except (RuntimeError,ValueError,KeyError,IndexError,TypeError,OSError) as exc:
        report["outcome"]="retained_receipt_precision_failure";report["reason"]=str(exc);return 1
    finally:
        with (out/"RESULT.json").open("x") as f:json.dump(report,f,sort_keys=True,indent=2);f.write("\n")
        print(json.dumps(report,sort_keys=True))

if __name__=="__main__":
    sys.exit(main())
