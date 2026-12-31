#!/usr/bin/env python3
"""Independent, private expected ordered generated finalizer observations.
Invoked only after the fresh physical finalizer and public native oracle gates;
does not derive any accepted Rust value or supply its expected ledger to Rust.
"""
import base64,bisect,hashlib,json,stat
from pathlib import Path
MAGIC=b"\x8aLFPG\x01\x91\x3c"
def require(x,why):
    if not x:raise ValueError(why)
def raw(p):
    require(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical private evidence")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def b64(x):return b"" if x is None else base64.b64decode(x,validate=True)
def boolean(v):
    require(type(v) is bool,"different native bool")
    return str(v).lower()
def check(native,public_gate,proofp,physical_gatep,actual_ledger,prior_reader_checked,grouped_observe):
    # This checker requires the actual independent fresh physical proof gate
    # and existing public/point/range gates, not merely caller self-hashes.
    nraw=raw(native);n=json.loads(nraw);public=json.loads(raw(public_gate))
    proofraw=raw(proofp);pf=json.loads(proofraw);gate=json.loads(raw(physical_gatep))
    require(public["native"]=={"bytes":len(nraw),"sha256":sha(nraw)} and public["actual_native_two_modes_exact_reference"] and gate["proof_sha256"]==sha(proofraw) and gate["independent_frozen_physical_record_bytes"] and gate["independent_frozen_database_full_inverse"] and gate["fresh_actual_native_writer_public_direct_statuses_zero"] and gate["actual_original_typed_owned_finalizer_equal"] and gate["actual_native_public_reference_equal"] and gate["actual_overlap_observed_not_safe_claim"],"unjoined exact fresh native gates")
    require(pf["Schema"]=="TREEDB_ORIGINAL_FINALIZER_PROOF_V1" and n["Schema"]=="TREEDB_AUTHORED_LONG381_NATIVE_V1" and [m["Verify"] for m in n["Modes"]]==[True,False],"different original native proof scope")
    orig=pf["Native"];g=orig["Geometry"];records=orig["Records"];rows=orig["Rows"]
    require(orig["Schema"]=="TREEDB_ORIGINAL_READONLY_FINALIZER_NATIVE_V1" and all(m["Geometry"]==g for m in n["Modes"]) and len(rows)==gate["actual_real_logical_rows"] and len(records)==gate["actual_distinct_physical_records"],"different exact fresh common physical geometry")
    roots=[bytes.fromhex(r["KeyHex"]) for r in g["Root"]["Indexed"]]
    leaves=g["Leaves"];require(roots==sorted(set(roots)) and roots[0]==b"" and len(roots)==len(leaves)==4,"different actual native indexed roots")
    leaf_rows={};values={};all_refs=set()
    for row in rows:
        ptr=row["Pointer"];r=records[row["RecordIndex"]];ref=(ptr["FileID"],ptr["Offset"],ptr["Length"])
        require((ptr["FileID"],ptr["Offset"])==(r["FileID"],r["Offset"]) and row["PublicReadEqual"] and row["OwnedCopy"] and not row["UsedDst"] and not row["NilOutput"] and row["Output"] is not None,"different actual checked native direct finalized payload")
        inp=b64(row["Payload"]);out=b64(row["Output"]);compact=r["AllowCompact"] and len(inp)>=12 and inp[:8]==MAGIC
        require(compact==row["CompactApplied"],"different actual independent class")
        role=row["Role"];i=row["RootIndex"];require(0<=i<len(leaves),"different native indexed page")
        if role=="leaf":
            require(i not in leaf_rows and row["RowIndex"]==-1 and row["KeyHex"]=="" and sha(out)==leaves[i]["SHA256"] and len(out)==4096,"different actual original leaf output")
            native_ptr=g["Root"]["Indexed"][i]
            require(ref==(native_ptr["PtrFileID"],native_ptr["PtrOffset"],native_ptr["PtrLength"]) and r["SegmentParent"]=="leaf_vlog","different native leaf ptr/role")
        else:
            require(role=="value" and row["KeyHex"] not in values and r["SegmentParent"]=="value_vlog","different actual original value output")
            ix=row["RowIndex"];require(0<=ix<len(leaves[i]["Keys"]) and leaves[i]["Keys"][ix]["KeyHex"]==row["KeyHex"] and leaves[i]["Keys"][ix]["Flags"]&3==1,"different actual selected packed value row")
        suffix=[str(v) for v in ref]+[boolean(r["Grouped"]),boolean(r["AllowCompact"]),"compact" if compact else "ordinary",str(len(inp)),sha(inp),str(len(out)),sha(out),"0"]
        entry=(suffix,role,compact,r["Grouped"],ref,out)
        if role=="leaf":leaf_rows[i]=entry
        else:values[row["KeyHex"]]=entry
        require(ref not in all_refs,"different exact native pointer roster")
        all_refs.add(ref)
    require(set(leaf_rows)==set(range(len(leaves))) and len(values)==public["actual_pointer_live"] and len(all_refs)==gate["actual_distinct_logical_pointers"],"different expected pointer closure")
    key_flags={}
    for i,leaf in enumerate(leaves):
        for k in leaf["Keys"]:
            key=k["KeyHex"];require(key not in key_flags,"duplicate actual physical key")
            key_flags[key]=(i,k["Flags"])
    expected=[];counts={"leaf":0,"value":0,"compact":0,"ordinary":0,"grouped":0,"ungrouped":0}
    contexts={"point_get":0,"point_has":0,"scan":0};refs=set()
    def add(context,entry):
        suffix,role,compact,grouped,ref,_=entry
        expected.append("\t".join(["finalize",context]+suffix))
        grouped_observe(context,ref,role,grouped)
        counts[role]+=1;counts["compact" if compact else "ordinary"]+=1
        counts["grouped" if grouped else "ungrouped"]+=1;refs.add(ref)
        contexts["scan" if context.startswith("scan:") else "point_get" if ":get:" in context else "point_has"]+=1
    def check_value(row):
        key=row["KeyHex"];live=key_flags.get(key)
        if live is None or live[1]&2:
            require(row.get("Nil",False) and not row.get("Has",False),"different native public misses")
            return None
        if "Has" in row:require(row["Has"] and not row["Nil"],"different native public live point")
        if live[1]&1:
            require(key in values and values[key][-1]==bytes.fromhex(row["ValueHex"]),"different independently native public selected value")
            return values[key]
        require(key not in values,"unexpected actual native inline pointer")
        return None
    for mode in n["Modes"]:
        v=boolean(mode["Verify"])
        require([p["KeyHex"] for p in mode["Points"]]==public["query_keys_hex"] and len(mode["Tagged"])==public["actual_tagged_query_keys"],"different actual native point roster")
        for point,boundary,kind in [(p,0,"base") for p in mode["Points"]]+[(p,p["Boundary"],p["Kind"]) for p in mode["Tagged"]]:
            key=bytes.fromhex(point["KeyHex"]);i=bisect.bisect_right(roots,key)-1
            require(i in leaf_rows,"different actual native predecessor interval")
            val=check_value(point)
            for method in ("get","has"):
                context=f"point:{v}:{method}:{boundary}:{kind}:{sha(key)}"
                add(context,leaf_rows[i])
                if method=="get" and val is not None:add(context,val)
        start=bisect.bisect_right(roots,b"long/B/")-1;stop=bisect.bisect_left(roots,b"long/C/")
        require(0<=start<stop<=len(leaves),"different native bounded scan interval")
        scans=[("forward",list(range(len(leaves))),False,None,None),("reverse",list(reversed(range(len(leaves)))),True,None,None),
               ("long-B-forward",list(range(start,stop)),False,b"long/B/",b"long/C/"),("long-B-reverse",list(reversed(range(start,stop))),True,b"long/B/",b"long/C/")]
        require([s["Tag"] for s in mode["Scans"]]==[x[0] for x in scans],"different native public scan schedule")
        for observed,(tag,indices,reverse,lo,hi) in zip(mode["Scans"],scans):
            context=f"scan:{v}:{tag}";actual=iter(observed["Rows"]);nrows=0
            for i in indices:
                add(context,leaf_rows[i])
                keys=leaves[i]["Keys"];ordered=reversed(keys) if reverse else iter(keys)
                for k in ordered:
                    key=bytes.fromhex(k["KeyHex"])
                    if k["Flags"]&2 or (lo is not None and key<lo) or (hi is not None and key>=hi):continue
                    row=next(actual,None)
                    require(row is not None and row["KeyHex"]==k["KeyHex"],"different native public scan physical order")
                    nrows+=1;val=check_value(row)
                    if val is not None:add(context,val)
            require(next(actual,None) is None and nrows==len(observed["Rows"]) and observed["ErrorNil"] and observed["CloseNil"],"different actual native complete public scan")
    actual=raw(actual_ledger)
    require(actual==("RG_GENERATED_FINALIZER_V1\t"+str(len(expected))+"\n"+"\n".join(expected)+"\n").encode(),"actual generated post-decompression finalizer ledger differs from independent native route, pointer, class or payload")
    require(counts["leaf"]==prior_reader_checked["leaf"]["page_decodes"] and counts["leaf"]+counts["value"]==len(expected) and counts["compact"]+counts["ordinary"]==len(expected) and counts["grouped"]+counts["ungrouped"]==len(expected) and counts["compact"]>0 and counts["ordinary"]>0 and len(refs)==len(all_refs),"missing actual generated finalizer read coverage")
    return {"actual_original_finalizer_calls":len(expected),"actual_distinct_native_logical_pointers":len(refs),"actual_role_class_counts":counts,"actual_context_counts":contexts,"ordered_actual_native_physical_payload_and_return_equality":True,"raw_private_ledger_not_published":True,"native_direct_observation_not_public_internal_call_count":True}
