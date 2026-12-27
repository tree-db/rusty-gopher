#!/usr/bin/env python3
"""Inspect two authenticated original durable candidates and actual empty API result.
No executable, compiler, source replay, writer, DB open, or identity spoofing.
"""
import argparse, hashlib, io, json, stat, struct, zipfile, zlib
from pathlib import Path, PurePosixPath
BASE=(18005863512,11047,"16e9a2e9fd0802d138ae9a493631924e41aab1cb60efa07540922dcc92918edd")
PRIOR_FILE="scripts/verify/qualify-treedb-original-readonly-retained-live-fileids.py"
PRIOR_BLOB="0c6738483a656a07c848805e3750eb200f628b82"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
SOURCE_PINS={
 "engine/db/durable_root_runtime.go":"4d1f05a455bfc594818cbe7cb0e18617822420c7",
 "engine/db/durable_root_recovery.go":"b607868757f2d9bb055b9f54a34ef47f42dfe406",
 "internal/rootpublication/resource_token.go":"91ec4a51a42d1e5ac00984625afb9cfd7dd82789",
 "internal/rootpublication/pin_registry.go":"d9e9c71271f7ca873ca3ee0fa0fa082fb5e1c83c",
 "readonly/readonly.go":"8d2b6110f98e4edb55a2738f88da854d61927257",
 "engine/page/durable_meta_v1.go":"fe9f182c629a283a81e75a254c4943c6be93ae37",
 "engine/page/page.go":"fa4c8cffe1867a3d27013114be62233a4c87cce7",
}
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def git(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+bytes(1)+b).hexdigest()
def raw(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different retained regular file")
    return p.read_bytes()
def unique(pairs):
    out={}
    for k,v in pairs:
        need(k not in out,"different unique JSON fields")
        out[k]=v
    return out
def doc(b):return json.loads(b,object_pairs_hook=unique)
def prior(repo):
    p=repo/PRIOR_FILE;b=raw(p);need(git(b)==PRIOR_BLOB,"different historical custody definitions")
    ns={"__name__":"retained_immutable_input_definitions_only","__file__":str(p)}
    exec(compile(b,str(p),"exec"),ns,ns)
    return ns
def archive(path,pinned,roster):
    b=raw(path);need((len(b),sha(b))==pinned[1:],"different exact retained ZIP")
    out={};z=zipfile.ZipFile(io.BytesIO(b));rows={}
    for i in z.infolist():
        n=i.filename;need(n==i.orig_filename and n not in rows and not PurePosixPath(n).is_absolute() and ".." not in PurePosixPath(n).parts and "\\" not in n and not i.flag_bits&1 and not i.is_dir() and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG),"different exact regular ZIP member")
        rows[n]=i
    need(set(rows)==set(roster),"different exact retained ZIP roster")
    return z,rows
def writer_index(repo,path,ns):
    db,dirs,members=ns["exact_writer_roster"](repo)
    z,rows=archive(path,ns["WRITER"],members)
    try:
        need(sum(i.file_size for i in rows.values())==sum(v[0] for v in members.values()),"different exact writer expansion")
        def take(n,expected):
            i=rows[n];need(i.file_size==expected[0],"different writer member extent")
            b=z.read(i);need((len(b),sha(b))==tuple(expected[:2]),"different writer member bytes")
            return b
        f=doc(take("FROZEN-ORIGINAL-597.json",ns["FREEZE"]))
        need(f["original_commit"]==ns["ORIGINAL"] and f["original_tree"]==ns["ORIGINAL_TREE"] and f["actual_database_directories"]==dirs and f["actual_database"]=={n:{"bytes":p[0],"sha256":p[1]} for n,p in db.items()} and f["one_targeted_native_writer"] is True,"different original frozen writer receipt")
        need(doc(take("run-native-writer.status.json",members["run-native-writer.status.json"]))["exit"]==0,"different historical writer status")
        images={}
        for n,p in db.items():
            i=rows["database/"+n];need(stat.S_IFMT(i.external_attr>>16)==stat.S_IFREG and stat.S_IMODE(i.external_attr>>16)==p[2],"different archived mode")
            images[n]=take("database/"+n,p)
        return images,db
    finally:z.close()
def canonical_result(path,db):
    phases=("profile","cache","native-build","native")
    members={"RESULT.json","INPUT-RECEIPT.json",*[x+"."+y for x in phases for y in ("request.json","stdout","stderr","status.json")]}
    z,rows=archive(path,BASE,members)
    try:
        vals={}
        for n,i in rows.items():
            need(i.file_size<=1<<20,"different bounded actual canonical member")
            vals[n]=z.read(i);need(len(vals[n])==i.file_size,"different actual canonical extent")
        r=doc(vals["RESULT.json"]);receipt=doc(vals["INPUT-RECEIPT.json"])
        need(r["outcome"]=="actual_canonical_original_readonly_reachability_refused" and r["first_reason"]=="different actual canonical read-only reachability result" and r["one_native_process_started"] is True and r["immutable_input_unchanged"] is True,"different actual canonical first discrepancy")
        for tag in phases:
            status=doc(vals[tag+".status.json"])
            need(status["status"]==0 and status["stdout"]==pin(vals[tag+".stdout"]) and status["stderr"]==pin(vals[tag+".stderr"]),"different actual successful process and streams")
        need(vals["native.stderr"]==b"" and pin(vals["native.stdout"])=={"bytes":218,"sha256":"5af7772fd988a1085fb86c6fae9f68a0b6a3dce54f4da3a07dd6361d267121e2"},"different actual canonical retained native output")
        rows=vals["native.stdout"].splitlines();need(len(rows)==1,"different one actual native row")
        a=doc(rows[0]);need(a["Opened"] is True and a["Closed"] is True and a["IDs"]==[] and a["Error"]=="" and a["Mode"]=="canonical-no-wal-fast-verify" and a["Stats"]=={"FromTracker":False,"NestedValuePointers":0,"OuterLeafBytes":0,"OuterLeafRecords":0,"Records":0,"ValuePointerRecords":0},"different actual empty result")
        before=receipt["before"];need(before["files"]=={n:{"bytes":p[0],"sha256":p[1],"mode":p[2]} for n,p in db.items()},"different same actual immutable database bytes/modes")
        return {"actual":a,"result":pin(vals["RESULT.json"]),"input_receipt":pin(vals["INPUT-RECEIPT.json"]),"actual_native_stream":pin(vals["native.stdout"]),"actual_native_status":doc(vals["native.status.json"])}
    finally:z.close()
def u16(b,o):return struct.unpack_from("<H",b,o)[0]
def u32(b,o):return struct.unpack_from("<I",b,o)[0]
def u64(b,o):return struct.unpack_from("<Q",b,o)[0]
def crc(b):return zlib.crc32(b[:8]+bytes(4)+b[12:])&0xffffffff
def page(img,pid,flags=None):
    need(0<=pid<len(img)//4096,"candidate page out of physical range")
    b=img[pid*4096:(pid+1)*4096];need(len(b)==4096 and u64(b,0)==pid and crc(b)==u32(b,8),"different actual candidate page identity/checksum")
    if flags is not None:need(u16(b,12)==flags and u16(b,14)==0,"different exact candidate page kind")
    return b
def root_leaf(img,pid,limit):
    need(2<=pid<limit,"root page outside retained candidate limit")
    b=page(img,pid);t=u16(b,12)&15;need(t in (3,4),"different root page kind")
    return {"page_id":pid,"kind":t,"flags":u16(b,12),"count":u16(b,14),"sha256":sha(b)}
def entry(b):
    off=0
    def take(n):
        nonlocal off
        need(0<=n<=len(b)-off,"truncated manifest identity prefix");v=b[off:off+n];off+=n;return v
    def s():
        n=u32(take(4),0);need(n<=8192,"manifest string outside bound");return take(n).decode("utf-8","strict")
    kind,lane,rid,path,platform=[s() for _ in range(5)]
    volume=u64(take(8),0);obj=take(16);identity_gen=u64(take(8),0);generation=u64(take(8),0);digest=take(32);frontier=u64(take(8),0)
    # The manifest entry can contain further namespace/obligation data.
    # Only the authenticated identity prefix is decoded; the entire entry remains hashed.
    return {"kind":kind,"lane":lane,"resource_id_sha256":sha(rid.encode()),"path_basename":PurePosixPath(path).name,"path_sha256":sha(path.encode()),"platform":platform,"volume_id":volume,"object_id_hex":obj.hex(),"identity_generation":identity_gen,"logical_generation":generation,"digest":digest.hex(),"frontier":frontier,"entry":pin(b),"remaining_bytes":len(b)-off,"physical_identity_present":bool(platform) and obj!=bytes(16)}
def manifest(img,root,limit):
    first,length,count,pages=u64(root,176),u64(root,184),u32(root,192),u32(root,196);digest=root[200:232]
    if first==0:
        need(length==count==pages==0 and digest==bytes(32),"different absent manifest metadata");return {"entries":[],"first_page":0,"bytes":0,"count":0,"pages":0}
    need(2<=first<limit and 16<=length<=1<<20 and 0<=count<=1024 and pages==(length+3999)//4000 and first+pages<=limit and digest!=bytes(32),"different bounded manifest reference")
    payload=b""
    for j in range(pages):
        p=page(img,first+j,9)
        chunk=u32(p,88);want=min(4000,length-len(payload))
        need(p[16:24]==b"DPMPGV1"+bytes(1) and u16(p,24)==1 and u16(p,26)==96 and u32(p,28)==j and u32(p,32)==pages and u32(p,36)==count and u64(p,40)==length and u64(p,48)==(first+j+1 if j+1<pages else 0) and p[56:88]==digest and chunk==want and p[92:96]==bytes(4) and not any(p[96+chunk:]),"different exact manifest page chain")
        payload+=p[96:96+chunk]
    need(len(payload)==length and sha(payload)==digest.hex() and payload[:8]==b"DPMANV1"+bytes(1) and u16(payload,8)==1 and u16(payload,10)==16 and u32(payload,12)==count,"different manifest payload header/digest")
    off=16;entries=[]
    for _ in range(count):
        need(off+4<=len(payload),"truncated manifest entry length");n=u32(payload,off);off+=4
        need(0<n<=len(payload)-off,"different manifest entry length");entries.append(entry(payload[off:off+n]));off+=n
    need(off==len(payload),"different complete manifest entries")
    return {"first_page":first,"bytes":length,"count":count,"pages":pages,"sha256":digest.hex(),"entries":entries}
def candidate(img,slot):
    m=page(img,slot,1)[16:];need(m[:8]==b"TDMETV1"+bytes(1) and (u16(m,8),u16(m,10),u16(m,12),u16(m,14))==(1,1,104,0),"different exact durable Meta format")
    seq,durable,rid=u64(m,16),u64(m,24),u64(m,32)
    need(seq>0 and durable<=seq and rid>=2 and sha(m[:40])==m[40:72].hex() and m[72:104]!=bytes(32),"different exact Meta projection")
    r=page(img,rid,10);need(r[16:24]==b"DROOTV1"+bytes(1) and u16(r,24)==1 and u16(r,26)==384 and r[28:32]==bytes(4) and not any(r[352:]),"different actual V1 root record")
    canonical=r[:8]+bytes(4)+r[12:312]+bytes(32)+r[344:]
    need(sha(canonical)==m[72:104].hex()==r[312:344].hex() and (u64(r,32),u64(r,40))==(seq,durable) and r[280:312]==m[40:72],"different exact durable root digest/projection")
    user,system,limit=u64(r,48),u64(r,56),u64(r,64)
    need(2<=limit<=len(img)//4096,"different actual candidate page limit")
    return {"slot":slot,"seq":seq,"durable_seq":durable,"root_record":rid,"root_record_sha256":sha(r),"total_pages":limit,"store_id":u64(r,344),"user":root_leaf(img,user,limit),"system":root_leaf(img,system,limit) if system else None,"manifest":manifest(img,r,limit)}
def main():
    ap=argparse.ArgumentParser();ap.add_argument("--repo",required=True,type=Path);ap.add_argument("--original",required=True,type=Path);ap.add_argument("--writer",required=True,type=Path);ap.add_argument("--selected-root",required=True,type=Path);ap.add_argument("--canonical",required=True,type=Path);ap.add_argument("--out",required=True,type=Path);a=ap.parse_args()
    source={}
    for p,w in SOURCE_PINS.items():
        b=raw(a.original/p);need(git(b)==w,"different exact original physical-identity source");source[p]={"git_blob":w,**pin(b)}
    ns=prior(a.repo);images,db=writer_index(a.repo,a.writer,ns);selected=ns["retained_selected_root"](a.selected_root);actual=canonical_result(a.canonical,db)
    img=images["index.db"];need(len(img)==262144 and sha(img)=="d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931","different exact physical index")
    cand=[candidate(img,i) for i in (0,1)]
    need(cand[0]["seq"]<cand[1]["seq"] and [c["root_record"] for c in cand]==[5,11] and selected["root"][:5]==[1,cand[1]["seq"],cand[1]["root_record"],cand[1]["user"]["page_id"],cand[1]["system"]["page_id"]],"different actual earlier portable selected-root join")
    corrupt=bytearray(img);corrupt[4096+32]^=1
    try:candidate(bytes(corrupt),1)
    except ValueError:crc_control=True
    else:raise ValueError("copied corrupted Meta accepted")
    latest=[e for e in cand[1]["manifest"]["entries"] if e["kind"] in ("value-log","outer-leaf-log")]
    old=cand[0];oldempty=old["user"]["kind"]==4 and old["user"]["count"]==0 and (old["system"] is None or old["system"]["kind"]==4 and old["system"]["count"]==0)
    out={"schema":"rg-original-durable-root-physical-identity-artifact-inspection/v1","outcome":"authenticated_both_persisted_candidates_and_actual_empty_api_result","original_source":source,"candidates":cand,"prior_portable_selected_root":selected["root"],"actual_canonical_native":actual,"latest_value_resource_identity_rows":len(latest),"latest_value_resources_all_persisted_physical_identity":bool(latest) and all(e["physical_identity_present"] for e in latest),"older_roots_empty":oldempty,"older_manifest_entries":old["manifest"]["count"],"copied_meta_crc_refused":crc_control,"prior_engine_selected_root_observed":False,"prior_restored_filesystem_device_inode_observed":False,"source_inference_only":"Engine validates persisted physical resource identity, portable reader checks segment frontier without that identity. Archive byte/mode restoration did not preserve original filesystem identity. A newest-root rejection and older-empty fallback is consistent if both older-root emptiness and latest persisted physical identity are authenticated here; exact historical engine candidate selection is not observed.","native_reexecuted":False,"source_compiler_reexecuted":False,"writer_reexecuted":False,"rust_executed":False,"identity_spoofed":False,"production_database_accessed":False}
    need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists(),"different fresh proof output")
    a.out.mkdir(mode=0o700)
    with (a.out/"RESULT.json").open("x") as f:json.dump(out,f,sort_keys=True,indent=2);f.write("\n")
    print(json.dumps(out,sort_keys=True))
if __name__=="__main__":main()
