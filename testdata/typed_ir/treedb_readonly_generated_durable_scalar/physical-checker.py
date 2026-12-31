#!/usr/bin/env python3
"""Private independent physical scalar observer check; no DB writes or authority."""
import argparse,copy,hashlib,json,os,stat,struct,zlib
from pathlib import Path
SIZE=4096
MAX_INDEX=64*1024*1024
def req(x,m):
    if not x:raise ValueError(m)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical input")
    return p.read_bytes()
def unique(pairs):
    d={}
    for k,v in pairs:
        req(k not in d,"duplicate JSON key");d[k]=v
    return d
def doc(p):return json.loads(raw(p),object_pairs_hook=unique)
def db_census(db):
    req(db.is_absolute() and db.resolve(strict=True)==db and db.is_dir() and stat.S_IMODE(db.lstat().st_mode)==0o500,"nonphysical frozen DB")
    out={}
    for p in sorted(db.rglob("*")):
        s=p.lstat();k=p.relative_to(db).as_posix()
        if stat.S_ISDIR(s.st_mode):
            req(stat.S_IMODE(s.st_mode)==0o500,"nonfrozen DB dir");out[k]={"kind":"dir","mode":oct(stat.S_IMODE(s.st_mode))}
        else:
            req(stat.S_ISREG(s.st_mode) and stat.S_IMODE(s.st_mode)==0o400,"nonfrozen DB file")
            out[k]={"kind":"file","mode":oct(stat.S_IMODE(s.st_mode)),**pin(raw(p))}
    return out
def stamp(s):return (s.st_dev,s.st_ino,s.st_mode,s.st_size,s.st_mtime_ns,s.st_ctime_ns)
def u16(b,i):return struct.unpack_from("<H",b,i)[0]
def u32(b,i):return struct.unpack_from("<I",b,i)[0]
def u64(b,i):return struct.unpack_from("<Q",b,i)[0]
def exact_page(data,id,typ,count=None):
    req(type(id)is int and 0<=id<len(data)//SIZE,"physical page extent")
    p=data[id*SIZE:(id+1)*SIZE]
    req(len(p)==SIZE and u64(p,0)==id and u16(p,12)&0x003f==typ and (count is None or u16(p,14)==count),"physical page header")
    req(zlib.crc32(p[:8]+b"\0"*4+p[12:])==u32(p,8),"physical IEEE checksum")
    return p
def meta_values(m):
    req(m[16:24]==b"TDMETV1\0" and tuple(u16(m,i) for i in (24,26,28,30))==(1,1,104,0),"actual V1 meta wire header")
    req(hashlib.sha256(m[16:56]).digest()==m[56:88],"independent meta projection digest")
    vals={"CommitSeq":u64(m,32),"DurableSeq":u64(m,40),"RootRecordPageID":u64(m,48),
          "MetaProjectionDigest":list(m[56:88]),"RootRecordDigest":list(m[88:120])}
    req(vals["CommitSeq"]!=0 and vals["DurableSeq"]<=vals["CommitSeq"] and vals["RootRecordPageID"]>=2 and any(vals["RootRecordDigest"]),"positive independent actual scalar meta")
    return vals
def root_values(r,id,meta):
    req(u16(r,12)==10 and r[16:24]==b"DROOTV1\0" and u16(r,24)==1 and u16(r,26)==384
        and not any(r[28:32]) and not any(r[352:]),"actual V1 root wire header")
    canonical=bytearray(r);canonical[8:12]=b"\0"*4;canonical[312:344]=b"\0"*32
    digest=hashlib.sha256(canonical).digest()
    req(r[312:344]==digest and list(digest)==meta["RootRecordDigest"],"independent actual root digest")
    v={k:u64(r,i) for k,i in (
        ("CommitSeq",32),("DurableSeq",40),("UserRootPageID",48),("SystemRootPageID",56),
        ("TotalPages",64),("MaxEntryRevision",72),("AppliedCommandLSN",80),("LastCommitHeight",88),
        ("FreelistFreeCount",160),("FreelistRetiredCount",168),("ParentRecordPageID",232),
        ("ParentCommitSeq",240),("StoreID",344))}
    v["Freelist"]={k:u64(r,i) for k,i in (("HeaderPageID",96),("GenerationID",104),("CommitSeq",112),("HighWater",120))}
    v["Freelist"]["Digest"]=list(r[128:160])
    v["Manifest"]={"FirstPageID":u64(r,176),"ByteLength":u64(r,184),"EntryCount":u32(r,192),
                   "PageCount":u32(r,196),"Digest":list(r[200:232])}
    v["Directory"]={"RootPageID":0,"PhysicalCount":0,"LogicalCount":0}
    v["ParentRecordDigest"]=list(r[248:280]);v["MetaProjectionDigest"]=list(r[280:312])
    a,f,m=v,v["Freelist"],v["Manifest"]
    req(a["CommitSeq"]==meta["CommitSeq"]!=0 and a["DurableSeq"]==meta["DurableSeq"]<=a["CommitSeq"]
        and a["MetaProjectionDigest"]==meta["MetaProjectionDigest"] and any(a["MetaProjectionDigest"])
        and 2<=id<a["TotalPages"] and 2<=a["UserRootPageID"]<a["TotalPages"] and 2<=a["SystemRootPageID"]<a["TotalPages"]
        and f["HeaderPageID"]>=2 and f["GenerationID"]!=0 and f["CommitSeq"]==a["CommitSeq"]
        and f["HeaderPageID"]<f["HighWater"]<=a["TotalPages"] and any(f["Digest"])
        and 2<=m["FirstPageID"]<a["TotalPages"] and m["PageCount"]!=0 and m["ByteLength"]>=16
        and any(m["Digest"]) and m["PageCount"]<=a["TotalPages"]-m["FirstPageID"],"positive independent actual V1 root scalar")
    if a["ParentRecordPageID"]==0:req(a["ParentCommitSeq"]==0 and not any(a["ParentRecordDigest"]),"actual absent parent")
    else:req(2<=a["ParentRecordPageID"]<a["TotalPages"] and 0<a["ParentCommitSeq"]<a["CommitSeq"]
             and any(a["ParentRecordDigest"]),"actual parent scalar")
    return v
def verify(db,before_file,proof_file,public_file,public_checker,status_files):
    before=doc(before_file);req(db_census(db)==before,"frozen DB before inverse")
    req(all(raw(p)==b"0\n" for p in status_files),"actual fresh writer/public/direct status")
    pub=doc(public_checker)
    req(pub["actual_native_two_modes_exact_reference"] is True and pub["actual_live"]==381
        and pub["actual_long_root_separators"]>0,"actual fresh independent public native checker")
    actual=doc(proof_file);public=doc(public_file)
    req(set(actual)=={"IndexBytes","Slots","MetaControls","RootControls","SameOwnedFile","ValuesUnchanged"}
        and actual["SameOwnedFile"] is True and actual["ValuesUnchanged"] is True,"actual same-owned native proof envelope")
    path=db/"index.db";req(path.resolve(strict=True)==path and "index.db" in before,"actual physical index path")
    st=path.lstat();req(stat.S_ISREG(st.st_mode) and stat.S_IMODE(st.st_mode)==0o400
                       and 2*SIZE<=st.st_size<=MAX_INDEX and st.st_size%SIZE==0,"bounded frozen index")
    fd=os.open(path,os.O_RDONLY|os.O_NOFOLLOW)
    try:
        req(stamp(os.fstat(fd))==stamp(st),"actual same-owned physical descriptor")
        with os.fdopen(os.dup(fd),"rb") as f:data=f.read(MAX_INDEX+1)
        req(len(data)==st.st_size==actual["IndexBytes"] and pin(data)=={k:before["index.db"][k] for k in ("bytes","sha256")},"physical index exact before bytes")
        rows=[];mc=[];rc=[]
        for i in (0,1):
            m=exact_page(data,i,1,0);meta=meta_values(m)
            id=meta["RootRecordPageID"];req(id>=2,"actual root id")
            r=exact_page(data,id,10,0);root=root_values(r,id,meta)
            req(root["TotalPages"]<=len(data)//SIZE,"physical root extent")
            rows.append({"Slot":i,"MetaImageSHA":sha(m),"RecordImageSHA":sha(r),"RecordPageID":id,
                         "MetaDecode":"nil","RecordDecode":"nil","MetaValidate":"nil","RootValidate":"nil",
                         "Meta":meta,"Root":root})
            dm=copy.deepcopy(meta);dm["CommitSeq"]=0
            dr=copy.deepcopy(root);dr["CommitSeq"]=0
            mc.append({"Slot":i,"Label":"commit-zero","Value":dm,"Result":"meta-format"})
            rc.append({"Slot":i,"Label":"commit-zero","PageID":id,"Value":dr,"Result":"root-format"})
        req(actual["Slots"]==rows and actual["MetaControls"]==mc and actual["RootControls"]==rc,
            "actual native direct original typed results/complete physical fields and detached copies differ")
        req(len({x["RecordPageID"] for x in rows})==len({x["Meta"]["CommitSeq"] for x in rows})==2,
            "distinct two actual physical V1 candidates")
        selected=max(rows,key=lambda x:x["Meta"]["CommitSeq"])
        native_root=selected["Root"];img=exact_page(data,native_root["UserRootPageID"],3)
        req(public["Schema"]=="TREEDB_AUTHORED_LONG381_NATIVE_V1" and [m["Verify"] for m in public["Modes"]]==[True,False],"actual public native modes")
        for mode in public["Modes"]:
            q=mode["Geometry"]["Root"]
            req(q["UserRootPageID"]==native_root["UserRootPageID"] and q["TotalPages"]==native_root["TotalPages"]
                and q["PageSHA256"]==sha(img) and q["Flags"]==u16(img,12) and q["Count"]==u16(img,14),
                "actual native public selected root/physical newest candidate differs")
        req(sum((x["Root"]["UserRootPageID"],x["Root"]["TotalPages"])==(native_root["UserRootPageID"],native_root["TotalPages"]) for x in rows)==1,
            "actual selected root must distinguish two physical candidates")
        os.lseek(fd,0,os.SEEK_SET)
        with os.fdopen(os.dup(fd),"rb") as f:again=f.read(MAX_INDEX+1)
        req(again==data and stamp(os.fstat(fd))==stamp(st)==stamp(path.lstat()),"same-owned physical index inverse")
    finally:os.close(fd)
    req(db_census(db)==before,"complete frozen DB after inverse")
    return {"schema":"M_FRESH_ORIGINAL_DURABLE_SCALAR_NATIVE_8_CHECK_V1","proof":pin(raw(proof_file)),
            "index":pin(data),"actual_two_physical_v1_slots":2,"actual_native_direct_cases":8,
            "actual_meta_controls":2,"actual_root_controls":2,"actual_known_meta_format":2,"actual_known_root_format":2,
            "actual_independent_complete_physical_fields_digests":True,"actual_public_root_matches_highest_physical_v1":True,
            "same_owned_physical_inverse":True,"full_frozen_database_inverse":True}
def main():
    a=argparse.ArgumentParser()
    for k in ("database","before","proof","public","public-checker","writer-status","public-status","scalar-status"):
        a.add_argument("--"+k,type=Path,required=True)
    p=a.parse_args()
    print(json.dumps(verify(p.database,p.before,p.proof,p.public,p.public_checker,[p.writer_status,p.public_status,p.scalar_status]),sort_keys=True))
if __name__=="__main__":main()
