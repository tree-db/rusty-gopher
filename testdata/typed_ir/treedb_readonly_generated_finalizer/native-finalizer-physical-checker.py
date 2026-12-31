#!/usr/bin/env python3
"""Private independent original finalizer observation checker, fresh frozen DB read-only rejoin.
Original decompression is native-only input custody, not a generated codec claim.
The reviewed caller runs the one actual original writer, freezes its database,
runs original public/native direct observations and supplies their actual statuses.
"""
import base64,hashlib,importlib.util,json,re,stat,sys,zlib
from pathlib import Path
PRIOR_SHA="9d4e506b5fcc309a2dcf4c6f389d8e6f7ec7013af8c04331bbf827a7b5ecb4ec"
BUILDER_SHA="5567d9f056aedbd9e73f2d2515514b670524748c1a31e5d60ffe88b891aed506"
MAGIC=bytes((0x8a,0x4c,0x46,0x50,0x47,0x01,0x91,0x3c))
def req(x,msg):
    if not x:raise ValueError(msg)
def raw(p):
    p=Path(p);req(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"nonphysical private input")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def b64(x):
    if x is None:return None
    return base64.b64decode(x,validate=True)
def le(b,i,n):return int.from_bytes(b[i:i+n],"little")
def marker(b):return len(b)>=12 and b[:8]==MAGIC
def template(b):return len(b)>=4 and b[:3]==b"TM\x01" and b[3]&1!=0
def expected(allow,b):
    if allow and marker(b):
        pref,suff=le(b,8,2),le(b,10,2)
        if pref<16 or pref+suff>4096 or 12+pref+suff>4096 or 12+pref+suff!=len(b):return 1,None
        return 0,b[12:12+pref]+bytes(4096-pref-suff)+b[12+pref:]
    if template(b):return 2,None
    return 0,b
def record_fields(ptr):
    length=ptr["Length"];grouped=bool(length&0x40000000)
    mask=0x80000000|0x40000000|0x3c000000
    ix=0
    if grouped:
        mask|=0x03000000|0x00800000
        ix=((length&0x3c000000)>>26)|(((length&0x03000000)>>24)<<5)
        if length&0x80000000:ix|=0x10
        if length&0x00800000:ix|=0x80
    return length&~mask,ix
def record(r,db,census,files):
    hdr=b64(r["Header"]);body=b64(r["Body"]);decoded=b64(r["Raw"])
    req(hdr is not None and body is not None and len(hdr)==20 and hdr[4]==1 and hdr[5]&~1==0 and le(hdr,16,4)==len(body) and zlib.crc32(hdr[4:]+body)==le(hdr,0,4),"different actual raw original record identity/checksum")
    req(r["Grouped"]==bool(hdr[5]&1) and r["Offset"]>=4 and r["Offset"]-4+20+len(body)<=r["SegmentSize"],"different actual stored group flag/local bound")
    lane=(r["FileID"]&0x7fffffff)>>23
    req(r["SegmentParent"] in ("leaf_vlog","value_vlog") and r["AllowCompact"]==(lane==255 and r["SegmentParent"]=="leaf_vlog"),"different actual native original segment classification")
    name=re.fullmatch(r"value-l([0-9]+)-([0-9]+)\.log",r["SegmentName"])
    req(name is not None and int(name[1])==lane and int(name[2])==(r["FileID"]&0x007fffff),"different actual native physical file identity")
    rel=r["SegmentParent"]+"/"+r["SegmentName"]
    req(rel in census and census[rel]["kind"]=="file" and census[rel]["bytes"]==r["SegmentSize"]<=4*1024*1024,"different frozen bounded file census")
    if rel not in files:
        path=db/rel;data=raw(path);p=census[rel]
        req(len(data)==p["bytes"] and sha(data)==p["sha256"] and oct(stat.S_IMODE(path.lstat().st_mode))==p["mode"],"different actual frozen file bytes/mode")
        files[rel]=data
    start=r["Offset"]-4
    req(files[rel][start:start+20]==hdr and files[rel][start+20:start+20+len(body)]==body,"actual native capture differs from independent frozen physical record bytes")
    if not r["Grouped"]:
        req(le(hdr,8,8)!=0 and decoded==body and r["Offsets"] is None,"different actual non-grouped raw record")
        return body,[],len(body),False
    req(len(body)>=12 and body[0]==1 and body[1]&~5==0 and body[2]>0,"different authentic grouped record shape")
    k=body[2];end=12+8*k+4*(k+1)
    req(end<=len(body) and all(le(body,12+8*i,8)!=0 for i in range(k)),"different actual grouped row identity")
    offsets=[le(body,12+8*k+4*i,4) for i in range(k+1)]
    req(offsets==r["Offsets"] and offsets==sorted(offsets) and offsets[-1]==len(decoded or b""),"different actual original native decoded offsets")
    data=body[end:];flags=body[1]
    if flags&4:
        req(len(data)>=4,"different actual native trailer shape")
        n=le(data,len(data)-4,4);req(0<n<=len(data)-4,"different actual native trailer bound")
        data=data[:len(data)-4-n]
    req(data or offsets[-1]==0,"different actual grouped payload")
    if not flags&1:req(data==(decoded or b""),"different actual native uncompressed group body")
    # Compressed raw is actual original native decodeGroupedBody output;
    # source direct Read and original reference are independently compared.
    return decoded or b"",offsets,len(body),True
def base_check(path,reference,native):
    p=Path(path);req(sha(raw(p))==PRIOR_SHA,"different prior independent native checker")
    sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location("prior_native_reference",p)
    mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    o=mod.run(reference,native)
    req(sha(raw(p))==PRIOR_SHA and o["actual_native_two_modes_exact_reference"] is True,"different prior checked public native reference")
    return o
def controls(proof,builder,real_rows):
    ci=proof["Compact"];payload=b64(ci["Payload"])
    req(payload is not None and marker(payload) and 28<=len(payload)<4096,"different genuine compact control")
    k,expanded=expected(True,payload);req(k==0 and expanded is not None,"genuine compact shape")
    if ci["Source"]=="real-native":
        req(ci["BuilderPage"] is None and not ci["BuilderName"] and not ci["BuilderSHA256"] and any(row["CompactApplied"] and b64(row["Payload"])==payload for row in real_rows),"different actual compact source")
    else:
        req(ci["Source"]=="original-builder" and not any(row["CompactApplied"] for row in real_rows),"unnecessary or different native Builder control")
        source=next((f for f in builder if f["Name"]==ci["BuilderName"]),None)
        req(source is not None,"different genuine Builder roster")
        data=bytes.fromhex(source["DataHex"])
        req(len(data)==4096 and sha(data)==source["SHA256"]==ci["BuilderSHA256"] and b64(ci["BuilderPage"])==data,"different actual Builder leaf bytes")
        pref,suff=le(payload,8,2),le(payload,10,2)
        req(expanded[:8]==data[:8] and expanded[12:pref]==data[12:pref] and expanded[4096-suff:]==data[4096-suff:],"different genuine original compact Builder prefix/suffix")
        req(zlib.crc32(expanded[:8]+bytes(4)+expanded[12:])==le(expanded,8,4),"different actual original compact checksum")
    malformed=payload[:12]+b"TM\x01\x01"
    cases=[
      ("owned-nil",False,True,None,None,False),
      ("owned-empty",False,True,b"",None,False),
      ("owned-ordinary",False,True,bytes((1,0,255,7)),None,False),
      ("ordinary-no-copy",False,False,bytes((1,0,255,7)),None,False),
      ("ordinary-dst",False,True,bytes((1,0,255,7)),bytes((0xa5,))*12,False),
      ("empty-dst",False,True,b"",bytes((0xa5,))*12,False),
      ("short-template-ordinary",True,True,b"TM\x01",None,False),
      ("template-sentinel",True,True,b"TM\x01\x01\x07",None,False),
      ("real-compact-owned",True,True,payload,None,False),
      ("real-compact-no-copy-flag",True,False,payload,None,False),
      ("real-compact-dst",True,True,payload,bytes((0xa5,))*4096,False),
      ("compact-not-allowed",False,True,payload,None,False),
      ("compact-short-magic",True,True,payload[:8],None,False),
      ("compact-short-header",True,True,payload[:11],None,False),
      ("malformed-compact-before-template",True,True,malformed,None,False),
      ("malformed-compact-not-allowed",False,True,malformed,None,False),
      ("compact-overlap-observe-only",True,True,payload,payload+bytes((0xa5,))*(4096-len(payload)),True),
    ]
    got=proof["Controls"];req(len(got)==len(cases),"different actual control roster")
    for row,(name,allow,copy,inp,dst,overlap) in zip(got,cases):
        req((row["Name"],row["Allow"],row["CopyResult"],b64(row["InputBefore"]),b64(row["DstBefore"]),row["Overlap"])==(name,allow,copy,inp,dst,overlap) and row["DstLen"]==0 and row["DstCap"]==len(dst or b""),"different original control inputs")
        kind,want=expected(allow,inp or b"");actual=b64(row["Output"])
        req(row["Kind"]==kind,"different original typed sentinel identity")
        if overlap:
            # Readonly source does not promise alias-safe compact overlap.
            # Preserve the exact actual native bytes for the later source
            # admission; the view/backing identity is the only shape check.
            backing=b64(row["DstAfter"])
            req(kind==0 and row["UsedDst"] and row["AliasInput"] and row["AliasDst"] and len(backing)==4096 and actual==backing and b64(row["InputAfter"])==backing[:len(inp)],"different observed original overlap identity")
            continue
        req(actual==want and b64(row["InputAfter"])==inp,"different independent original control bytes/nil sentinel/input inverse")
        used=kind==0 and dst is not None and len(dst)>=len(want)
        # Compact dst requires capacity4096; normal nil destination never used.
        alias_dst=used and bool(want)
        alias_input=kind==0 and not used and not copy and not (allow and marker(inp or b"")) and bool(want)
        req(row["UsedDst"]==used and row["AliasInput"]==alias_input and row["AliasDst"]==alias_dst,"different original ownership/copy/dst identity")
        after=dst if not used else want+dst[len(want):]
        req(b64(row["DstAfter"])==after,"different original caller dst bytes")
        wanted_cap=0 if want is None else (len(dst) if used else len(want))
        req(row["OutputCap"]==wanted_cap,"different original return capacity")
        if kind==0 and not used and not alias_input and bool(inp) and bool(want):req(row["OwnedMutation"],"missing actual original owned-copy mutation control")
    return {"direct_controls":len(cases),"genuine_compact_input_source":ci["Source"],"actual_overlap_observed_not_safe_claim":True,"typed_corrupt_and_template_sentinel":True,"ordinary_nonnil_empty":True,"actual_owned_dst_alias_controls":True}
def frozen_census(db):
    req(db.is_absolute() and db.resolve(strict=True)==db and db.is_dir() and stat.S_IMODE(db.lstat().st_mode)==0o500,"different actual frozen database root")
    out={}
    for p in sorted(db.rglob("*")):
        st=p.lstat();rel=p.relative_to(db).as_posix()
        req(not stat.S_ISLNK(st.st_mode),"fresh database symlink")
        mode=stat.S_IMODE(st.st_mode)
        if stat.S_ISDIR(st.st_mode):
            req(mode==0o500,"different actual frozen directory mode")
            out[rel]={"kind":"dir","mode":oct(mode)}
        else:
            req(stat.S_ISREG(st.st_mode) and mode==0o400,"different actual frozen regular mode")
            b=raw(p);out[rel]={"kind":"file","mode":oct(mode),"bytes":len(b),"sha256":sha(b)}
    req(any(x["kind"]=="file" for x in out.values()),"empty actual fresh frozen DB")
    return out

def main(basep,refp,nativep,builderp,proofp,dbp,censusp,writerstatus,publicstatus,directstatus):
    req(all(raw(p)==b"0\n" for p in (writerstatus,publicstatus,directstatus)),"missing actual fresh native process success")
    ref=json.loads(raw(refp));native=json.loads(raw(nativep));baseline=base_check(basep,ref,native)
    b=raw(builderp);req(sha(b)==BUILDER_SHA,"different protected original Builder input bytes")
    builder=json.loads(b);req(len(builder)==6,"different original Builder input roster")
    p_raw=raw(proofp);p=json.loads(p_raw);obs=p["Native"];g=obs["Geometry"]
    req(p["Schema"]=="TREEDB_ORIGINAL_FINALIZER_PROOF_V1" and obs["Schema"]=="TREEDB_ORIGINAL_READONLY_FINALIZER_NATIVE_V1" and g==native["Modes"][0]["Geometry"] and len(g["Leaves"])==4,"different actual original geometry")
    records=obs["Records"];rows=obs["Rows"];record_keys=[(r["FileID"],r["Offset"]) for r in records]
    req(len(record_keys)==len(set(record_keys)),"duplicate actual physical record identity")
    db=Path(dbp);req(db.is_absolute() and db.resolve(strict=True)==db and db.is_dir(),"different actual frozen DB path")
    # Fresh actual writer-owned census formed by the exact prior freezer;
    # independently rejoin every directory/regular file's actual bytes/mode.
    frozen_raw=raw(censusp);census=json.loads(frozen_raw)
    req(frozen_census(db)==census,"different actual fresh frozen writer file census")
    files={}
    decoded=[record(r,db,census,files) for r in records];values={x["KeyHex"]:bytes.fromhex(x["ValueHex"]) for x in ref["Rows"]}
    expected_rows=[]
    for i,(root,leaf) in enumerate(zip(g["Root"]["Indexed"],g["Leaves"])):
        expected_rows.append(("leaf",i,-1,"",{"FileID":root["PtrFileID"],"Offset":root["PtrOffset"],"Length":root["PtrLength"]},None))
        actual_leaf=next((r for r in rows if r["Role"]=="leaf" and r["RootIndex"]==i),None)
        req(actual_leaf is not None,"missing actual native leaf finalizer output")
        data=b64(actual_leaf["Output"]);c=leaf["Count"]
        req(len(data)==4096 and sha(data)==leaf["SHA256"] and le(data,12,2)==0xf044 and le(data,14,2)==c,"different actual original decoded leaf")
        for ix,key in enumerate(leaf["Keys"]):
            req(key["Index"]==ix and key["Flags"]==data[16+4*c+ix],"different actual leaf flag row")
            if key["Flags"]&3==1:
                start=le(data,16+2*c+2*ix,2)
                end=le(data,16+2*c+2*(ix+1),2) if ix+1<c else le(data,16,2)
                req(end-start==12 and 0<=start<=end<=4096,"different actual packed pointer geometry")
                ptr={"Offset":le(data,start,4),"Length":le(data,start+4,4),"FileID":le(data,start+8,4)}
                expected_rows.append(("value",i,ix,key["KeyHex"],ptr,values[key["KeyHex"]]))
    req(len(rows)==len(expected_rows)==len(g["Leaves"])+baseline["actual_pointer_live"],"different actual logical finalizer observation census")
    counts={"leaf":0,"value":0,"compact":0,"ordinary":0,"grouped":0,"ungrouped":0,"empty":0}
    refs=set();used_records=set()
    for row,(role,root,ix,key,ptr,want) in zip(rows,expected_rows):
        req((row["Role"],row["RootIndex"],row["RowIndex"],row["KeyHex"],row["Pointer"])==(role,root,ix,key,ptr),"different actual indexed native root/value pointer roster")
        ri=row["RecordIndex"];req(type(ri) is int and 0<=ri<len(records),"different actual native record index")
        used_records.add(ri);r=records[ri];rec,offsets,bodylen,grouped=decoded[ri]
        req(record_keys[ri]==(ptr["FileID"],ptr["Offset"]) and r["SegmentParent"]==("leaf_vlog" if role=="leaf" else "value_vlog"),"different actual native selected physical record/profile")
        hint,sub=record_fields(ptr)
        req(hint in (0,16+bodylen) and row["SubIndex"]==(sub if grouped else 0),"different actual original pointer hint/sub-index")
        if grouped:req(sub+1<len(offsets),"different actual native selected group range")
        selected=rec[offsets[sub]:offsets[sub+1]] if grouped else rec
        input_=b64(row["Payload"]);actual=b64(row["Output"]);typed,independent=expected(r["AllowCompact"],selected)
        req((input_ or b"")==selected and row["CompactMarker"]==marker(selected) and row["CompactApplied"]==(r["AllowCompact"] and marker(selected)) and typed==0 and actual==independent and not row["UsedDst"] and not row["NilOutput"] and row["OwnedCopy"] and row["PublicReadEqual"],"different independently checked direct original finalizer/native Read")
        if role=="leaf":req(sha(actual)==g["Leaves"][root]["SHA256"],"different actual native leaf output")
        else:req(actual==want,"different actual native stored public reference value")
        refs.add((ptr["FileID"],ptr["Offset"],ptr["Length"]))
        counts[role]+=1;counts["compact" if row["CompactApplied"] else "ordinary"]+=1;counts["grouped" if grouped else "ungrouped"]+=1;counts["empty"]+=int(not actual)
    req(used_records==set(range(len(records))) and counts["compact"]>0 and counts["ordinary"]>0,"missing actual original real compact/ordinary record coverage")
    result={"schema":"TREEDB_ORIGINAL_FINALIZER_NATIVE_CHECK_V1","actual_real_logical_rows":len(rows),"actual_distinct_logical_pointers":len(refs),"actual_distinct_physical_records":len(records),"actual_occurrence_counts":counts,"direct_native_observation_not_public_internal_call_count":True,"actual_native_public_reference_equal":True,"actual_original_typed_owned_finalizer_equal":True,"native_grouped_decode_only":True,"independent_frozen_physical_record_bytes":True,"actual_distinct_segment_files":len(files),"proof_sha256":sha(p_raw)}
    result.update(controls(p,builder,rows))
    req(result["genuine_compact_input_source"]=="real-native" and frozen_census(db)==census and raw(censusp)==frozen_raw and all(raw(path)==b"0\n" for path in (writerstatus,publicstatus,directstatus)),"different actual fresh native original compact/census/process inverse")
    result["independent_frozen_database_full_inverse"]=True
    result["fresh_actual_native_writer_public_direct_statuses_zero"]=True
    print(json.dumps(result,sort_keys=True,separators=(",",":")))
if __name__=="__main__":
    req(len(sys.argv)==11,"expected ten exact private input paths")
    main(*sys.argv[1:])
