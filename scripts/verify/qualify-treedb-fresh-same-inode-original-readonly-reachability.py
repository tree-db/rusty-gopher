#!/usr/bin/env python3
"""One fresh synthetic writer and one same-file native read-only reachability call.
No old writer/artifact replay, no production database, no compaction, no Rust.
"""
import argparse, hashlib, json, os, stat, struct, tempfile, zlib
from pathlib import Path
PRIOR="scripts/verify/qualify-treedb-original-readonly-retained-live-fileids.py"
PRIOR_BLOB="0c6738483a656a07c848805e3750eb200f628b82"
IDENTITY="scripts/verify/qualify-treedb-durable-root-physical-identity-inspection.py"
IDENTITY_BLOB="1a86c6da607c13dcef2af2ac67afaf515ce558fa"
COMMAND="cmd/rg-fresh-sealed-reachability/main.go"
ROWS=48
GO_SOURCE=b"""package main

import (
    "context"
    "crypto/sha256"
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "sort"
    "time"

    treedb "treedb.dev"
    engine "treedb.dev/engine/db"
)

type writerRow struct { Mode string; Writes int; Checkpointed, Closed bool }
type readerRow struct {
    Mode string
    Opened, Closed bool
    TokenBefore, TokenAfter engine.StateToken
    IDs []uint32
    Stats engine.RetainedValueLogLiveIDScanStats
    Error string
}
func emit(v any) { if err:=json.NewEncoder(os.Stdout).Encode(v);err!=nil {panic(err)} }
func writer(dir string) {
    entries,err:=os.ReadDir(dir);if err!=nil||len(entries)!=0 {panic("fresh synthetic directory required")}
    opts:=treedb.OptionsFor(treedb.ProfileNoWALFast,dir)
    opts.ValueLog.PointerThreshold=64
    opts.IndexOuterLeavesInValueLog=true
    w,err:=treedb.Open(opts);if err!=nil{panic(err)}
    out:=writerRow{Mode:"fresh-synthetic-writer"}
    for j:=0;j<48;j++ {
        a:=sha256.Sum256([]byte(fmt.Sprintf("fresh-seal-key-a/%d",j)))
        b:=sha256.Sum256([]byte(fmt.Sprintf("fresh-seal-key-b/%d",j)))
        key:=[]byte(fmt.Sprintf("fresh-seal/%03d/%x%x",j,a,b))
        value:=make([]byte,192)
        for k:=0;k<6;k++ {v:=sha256.Sum256([]byte(fmt.Sprintf("fresh-seal-value/%d/%d",j,k)));copy(value[k*32:],v[:])}
        if err:=w.Set(key,value);err!=nil{panic(err)}
        out.Writes++
    }
    if err:=w.Checkpoint();err!=nil{panic(err)};out.Checkpointed=true
    if err:=w.Close();err!=nil{panic(err)};out.Closed=true
    emit(out)
}
func reader(dir string) {
    out:=readerRow{Mode:"same-inode-canonical-readonly",IDs:[]uint32{}}
    db,err:=engine.Open(engine.Options{Dir:dir,ReadOnly:true,VerifyOnRead:true,
        ResolvedProfile:engine.ProfileNoWALFast,Durability:engine.DurabilityWALOffRelaxed,CommandWAL:false,
        ValueLog:engine.ValueLogOptions{ReadIntegrity:engine.IntegrityVerify}})
    if err!=nil{out.Error=err.Error();emit(out);panic(err)};out.Opened=true
    var ok bool
    out.TokenBefore,ok=db.StateToken();if !ok {panic("missing coherent read-only state token")}
    ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second)
    ids,stats,scanErr:=db.CollectRetainedValueLogLiveIDs(ctx,nil);cancel()
    out.TokenAfter,ok=db.StateToken();if !ok {panic("missing coherent post-Collect state token")}
    closeErr:=db.Close();out.Closed=closeErr==nil;out.Stats=stats
    if scanErr!=nil||closeErr!=nil {out.Error=errors.Join(scanErr,closeErr).Error();emit(out);panic(out.Error)}
    for id:=range ids {out.IDs=append(out.IDs,id)}
    sort.Slice(out.IDs,func(i,j int)bool{return out.IDs[i]<out.IDs[j]})
    emit(out)
}
func main() {
    if len(os.Args)!=3 {panic("require exact mode and fresh local directory")}
    if os.Args[1]=="writer" {writer(os.Args[2]);return}
    if os.Args[1]=="reader" {reader(os.Args[2]);return}
    panic("unknown synthetic mode")
}
"""
SOURCE_PINS={
 "engine/db/db.go":"37772b97289aee6030cc6ccb61895fc3e8a92eb5",
 "engine/kv/profiles.go":"7a6566ffc84e545cc064a9e50a3e01f62c335de5",
 "engine/kv/public.go":"373213f6c9c6e7bc0d7aa64a21b715f24f74d85b",
 "internal/node/node.go":"19d2e66ed14bf807759a152419c17c4abf7fd0e1",
 "internal/valuelog/vptr_summary.go":"0b2720966b72bc39300b9f573d246348a455c1a4",
 "engine/page/page.go":"fa4c8cffe1867a3d27013114be62233a4c87cce7",
 "engine/db/durability_profile.go":"12d8f4b4ddab961fa7825846edf379a96131ed6c",
 "engine/db/format_config.go":"bbae2853d19c93d537264f220213de1168d6f6ef",
 "engine/db/maintenance_reachability.go":"bc282aef646e51a73cbfed5f787d8fa6ae37e5e3",
 "engine/db/durable_root_runtime.go":"4d1f05a455bfc594818cbe7cb0e18617822420c7",
 "internal/rootpublication/resource_identity_unix_id.go":"3755c15606de5d07863235e555f403d0c555909f",
}
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+bytes(1)+b).hexdigest()
def regular(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical regular file")
    return p.read_bytes()
def put(p,b):
    with p.open("xb") as f:f.write(b)
def defs(repo,path,want,new=False):
    p=repo/path;b=regular(p);need(git_blob(b)==want,"different exact earlier definitions-only source")
    if new:
        for old,fresh in ((b"./cmd/rg-original-readonly-reachability-probe",b"./cmd/rg-fresh-sealed-reachability"),(b'native-original-readonly-reachability"',b'native-fresh-sealed-reachability"')):
            need(b.count(old)==1,"different exact new build-only source seam");b=b.replace(old,fresh)
    ns={"__name__":"fresh_synthetic_definitions_only","__file__":str(p)}
    exec(compile(b,str(p),"exec"),ns,ns);return ns
def census(root,sealed):
    need(root.resolve(strict=True)==root and root.is_dir() and not root.is_symlink(),"different actual fresh fixture root")
    records={};total=0
    for p in [root,*sorted(root.rglob("*"))]:
        rel=p.relative_to(root).as_posix();st=p.lstat();mode=stat.S_IMODE(st.st_mode)
        need(st.st_uid==os.getuid() and p.resolve(strict=True)==p and len(records)<64,"different bounded local fixture path")
        row={"device":st.st_dev,"inode":st.st_ino,"mode":mode}
        if stat.S_ISDIR(st.st_mode):
            need(not sealed or mode==0o500,"different sealed directory mode");row["kind"]="directory"
        else:
            need(stat.S_ISREG(st.st_mode) and st.st_nlink==1 and st.st_size<=8<<20 and (not sealed or mode==0o400),"different bounded sealed regular file")
            b=regular(p);total+=len(b);need(total<=16<<20,"different bounded fresh DB extent");row.update({"kind":"file",**pin(b)})
        records[rel]=row
    return records
def seal(root):
    original=census(root,False)
    for p in sorted(root.rglob("*"),key=lambda p:len(p.parts),reverse=True):
        p.chmod(0o500 if p.is_dir() else 0o400)
    root.chmod(0o500);sealed=census(root,True)
    need({k:{n:v for n,v in x.items() if n!="mode"} for k,x in original.items()}=={k:{n:v for n,v in x.items() if n!="mode"} for k,x in sealed.items()},"sealing changed actual contents or physical identity")
    return sealed
def u16(b,i):return struct.unpack_from("<H",b,i)[0]
def u32(b,i):return struct.unpack_from("<I",b,i)[0]
def u64(b,i):return struct.unpack_from("<Q",b,i)[0]
def selected_children(index,c,identity):
    p=identity["page"](index,c["user"]["page_id"]);need(c["user"]["kind"]==3 and u16(p,12)==0x9083,"fresh fixture did not exercise exact compact outer-leaf root")
    count=u16(p,14);tail=4092;end=u16(p,tail);msize=u16(p,tail+2);meta=tail-msize;pos=16+((count+15)//16)*2
    need(2<=count<=32 and pos<=end<=meta and msize>=2,"different selected internal compact cursor")
    files=u16(p,meta);need(msize==2+files*4 and files>0,"different compact file table")
    def nextb():
        nonlocal pos
        need(pos<end,"truncated compact child stream");x=p[pos];pos+=1;return x
    def var():
        v=0
        for j in range(10):
            x=nextb();need(j!=9 or x<=1,"invalid compact varint");v|=(x&127)<<(7*j)
            if x<128:return v
        raise ValueError("truncated compact varint")
    prev=b"";offset,flags,width=0,0,0;rows=[]
    for i in range(count):
        restart=i%16==0
        if restart:
            need(u16(p,16+(i//16)*2)==pos,"different compact restart");offset,flags,width=0,0,0;prefix=0
        else:prefix=var()
        suffix=var();need(prefix<=len(prev) and prefix+suffix<=256 and pos+suffix<=end,"different compact key extent")
        key=prev[:prefix]+p[pos:pos+suffix];pos+=suffix
        need(i==0 or key>prev,"different selected child key order");prev=key
        tag=nextb();f=tag&15;sub=0
        if tag>=15:
            if f==15:f=var()
            if tag&16:sub=var()
            if tag&32:flags=nextb()
            if tag&64:width=var();need(width<=0xffffff,"different compact child width")
        need(f<files and sub==0,"different scoped grouped subindex")
        delta=var();offset=delta if restart else offset+((delta>>1)^-(delta&1));need(4<=offset<1<<32,"different selected leaf offset")
        fid=u32(p,meta+2+f*4)|0x80000000;hint=(flags<<24)|width
        need(fid==0xff800001 and hint&0x40000000 and hint&0x007fffff,"different actual primary outer leaf pointer")
        rows.append({"file_id":fid,"offset":offset,"hint":hint&0x007fffff,"subindex":sub,"key_sha256":sha(key)})
    need(pos==end and len({x["offset"] for x in rows})==len(rows),"different complete distinct selected child cursor")
    return rows
def summary(leaf,child):
    start=child["offset"]-4;need(start+20<=len(leaf),"different actual selected leaf header")
    h=leaf[start:start+20];n=u32(h,16);end=start+20+n;body=leaf[start+20:end]
    need(n>0 and end<=len(leaf) and h[4:6]==bytes((1,1)) and zlib.crc32(h[4:]+body)==u32(h,0) and child["hint"]==end-start-4,"different actual selected leaf pointer/header/CRC")
    need(len(body)>32 and body[0]==1 and body[1]==5 and body[2]==1 and body[4:12]==bytes(8),"fresh fixture did not exercise unencrypted grouped k1 summary")
    extent=u32(body,len(body)-4);need(8<=extent<len(body)-4,"different actual summary delimiter")
    b=body[-4-extent:-4];need(b[0]==1 and b[1]==1 and u16(b,2)==1 and zlib.crc32(b[:-4])==u32(b,len(b)-4),"different actual summary envelope CRC/count")
    fid=u32(b,4);sub=b[8];count=u16(b,9);need(fid==0x80000001 and sub==0 and count>0 and len(b)==11+14*count+4,"different scoped actual ordinary pointer summary")
    pointers=[]
    for j in range(count):
        f,o,l=struct.unpack_from("<HQI",b,11+j*14)
        need(f==0 and o>=4 and l>0,"different actual nested ordinary pointer")
        pointers.append({"file_id":fid,"offset":o,"length":l})
    return {"child":child,"trailer":pin(b),"pointers":pointers}
def predict(root,before,identity):
    index=regular(root/"index.db");need(len(index)%4096==0,"different fresh physical index extent")
    cand=[identity["candidate"](index,i) for i in (0,1)]
    newest=max(cand,key=lambda x:x["seq"]);need(cand[0]["seq"]!=cand[1]["seq"] and newest["seq"]>=2 and newest["system"] is not None and newest["system"]["kind"]==4 and newest["system"]["count"]==0,"different newest sealed candidate/empty system root")
    expected_files={"value-log":"value_vlog/value-l0-000001.log","outer-leaf-log":"leaf_vlog/value-l255-000001.log"}
    rows={}
    need(len(newest["manifest"]["entries"])==2,"different exact synthetic physical resource census")
    for e in newest["manifest"]["entries"]:
        k=e["kind"];need(k in expected_files and k not in rows,"different exact ordinary/outer resource roles")
        p=expected_files[k];actual=before[p];dev,ino=actual["device"],actual["inode"]
        expected=struct.pack("<QQ",dev,ino).hex()
        need(e["physical_identity_present"] and e["platform"]=="linux" and e["volume_id"]==dev and e["object_id_hex"]==expected and e["path_basename"]==Path(p).name and 0<e["frontier"]<=actual["bytes"],"new synthetic manifest not on same actual physical inode")
        need(e["logical_generation"]==e["identity_generation"]==(0x80000001 if k=="value-log" else 0xff800001),"different exact resource generation")
        rows[k]={"file":p,"entry":e,"actual_device":dev,"actual_inode":ino,"exact_physical_identity":True}
    need(set(rows)==set(expected_files),"different complete synthetic resource identity set")
    children=selected_children(index,newest,identity);leaf=regular(root/expected_files["outer-leaf-log"])[:rows["outer-leaf-log"]["entry"]["frontier"]];ordinary=regular(root/expected_files["value-log"])
    summaries=[summary(leaf,c) for c in children];ptrs=[p for s in summaries for p in s["pointers"]]
    need(len(ptrs)==ROWS and len({(p["file_id"],p["offset"],p["length"]) for p in ptrs})==ROWS and all(p["offset"]-4<len(ordinary) for p in ptrs),"different independent fresh 48 external pointer rows")
    # Independently rejoin every nested pointer to its actual ordinary
    # record/header/CRC and declared frontier; no payload decoding claim.
    ordinary_records={}
    frontier=rows["value-log"]["entry"]["frontier"]
    for x in ptrs:
        start=x["offset"]-4;need(start+20<=frontier<=len(ordinary),"different ordinary nested header/frontier")
        h=ordinary[start:start+20];n=u32(h,16);end=start+20+n
        need(end<=frontier and h[4]==1 and h[5]&~1==0 and zlib.crc32(h[4:]+ordinary[start+20:end])==u32(h,0),"different actual ordinary nested physical record/CRC")
        L=x["length"];grouped=bool(L&0x40000000)
        mask=0xfc000000|(0x03800000 if grouped else 0);hint=L&~mask
        need(grouped==bool(h[5]&1) and (hint==0 or hint==end-start-4),"different actual nested pointer group/hint")
        if grouped:
            sub=((L&0x3c000000)>>26)|((L&0x03000000)>>19)|(16 if L&0x80000000 else 0)|(128 if L&0x00800000 else 0)
            need(n>=4 and ordinary[start+20]==1 and sub<ordinary[start+22],"different actual nested grouped subindex")
        ordinary_records[start]=pin(ordinary[start:end])
    need(len(ordinary_records)>0,"different nonempty ordinary physical record census")
    expected={"FromTracker":False,"NestedValuePointers":ROWS,"OuterLeafBytes":4096*len(children),"OuterLeafRecords":len(children),"Records":ROWS,"ValuePointerRecords":ROWS}
    return {"candidates":cand,"selected_expected":newest,"manifest_physical_rejoin":rows,"children":children,"summary_counts":[len(x["pointers"]) for x in summaries],"summary_trailers":[x["trailer"] for x in summaries],"pointer_roster_sha256":sha(json.dumps(ptrs,sort_keys=True).encode()),"ordinary_record_count":len(ordinary_records),"ordinary_record_census_sha256":sha(json.dumps(ordinary_records,sort_keys=True).encode()),"expected_ids":[0x80000001],"expected_stats":expected}
def row(raw):
    lines=raw.splitlines();need(len(lines)==1,"different one actual process row");return json.loads(lines[0])
def main():
    ap=argparse.ArgumentParser()
    for k in ("source","go","out"):ap.add_argument("--"+k,type=Path,required=True)
    a=ap.parse_args();repo=Path(__file__).resolve(strict=True).parents[2];src=a.source;out=a.out
    need(src.is_absolute() and src.resolve(strict=True)==src and a.go.is_absolute() and a.go.resolve(strict=True)==a.go and out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(src),"different isolated fresh native scope")
    n=defs(repo,PRIOR,PRIOR_BLOB,True);identity=defs(repo,IDENTITY,IDENTITY_BLOB)
    permission=n["checked_permissions"]()
    private=Path(tempfile.mkdtemp(prefix=".new-sealed-fixture-",dir=out.parent));stage=Path(tempfile.mkdtemp(prefix=".new-sealed-proof-",dir=out.parent))
    root=private/"database";root.mkdir(mode=0o700);writer_started=reader_started=False;before=None
    try:
        separate=n["scratch_write_refusal"](private)
        old=n["definitions"](repo,n["NATIVE_SCRIPT"],n["NATIVE_BLOB"])["source_definitions"](repo)
        old["STATUS"]=b"?? "+COMMAND.encode()+b"\n";old["ADDITIONS"]={COMMAND:GO_SOURCE}
        orig=old["original_receipt"](src);need(old["git"](src,"status","--porcelain=v1","--untracked-files=all")==b"","original source not clean")
        source={}
        for p,w in SOURCE_PINS.items():
            b=regular(src/p);need(git_blob(b)==w,"different original source identity");source[p]={"git_blob":w,**pin(b)}
        cmd=src/COMMAND;need(not cmd.parent.exists(),"different new synthetic command path");cmd.parent.mkdir();put(cmd,GO_SOURCE);old["full_custody"](src,orig)
        exe,env,tool=n["build_native"](stage,private,src,a.go,old,orig)
        writer_started=True;w=n["execute"](stage,"writer",[exe,"writer",root],private,env,120)
        need(w.returncode==0 and not w.stderr and row(w.stdout)=={"Mode":"fresh-synthetic-writer","Writes":ROWS,"Checkpointed":True,"Closed":True},"different actual one fresh writer status")
        before=seal(root)
        put(stage/"SEALED-CENSUS.json",(json.dumps(before,sort_keys=True,indent=2)+"\n").encode())
        img=regular(root/"index.db");physical_candidates=[identity["candidate"](img,i) for i in (0,1)]
        put(stage/"PHYSICAL-CANDIDATES.json",(json.dumps(physical_candidates,sort_keys=True,indent=2)+"\n").encode())
        p=predict(root,before,identity);need(p["candidates"]==physical_candidates,"different repeated nonmutating candidate parse")
        put(stage/"INPUT-RECEIPT.json",(json.dumps({"permission":permission,"isolated_write_rejection":separate,"before":before,"physical_prediction":p,"original_source":source,"authored_command":pin(GO_SOURCE),"toolchain":tool},sort_keys=True,indent=2)+"\n").encode())
        reader_started=True;r=n["execute"](stage,"reader",[exe,"reader",root],private,env,120)
        after=census(root,True);need(after==before,"actual read-only native fixture bytes/modes/identities changed")
        need(r.returncode==0 and not r.stderr,"actual original same-inode canonical read-only process refused")
        actual=row(r.stdout);c=p["selected_expected"]
        need(actual["Opened"] is True and actual["Closed"] is True and actual["Error"]=="" and actual["Mode"]=="same-inode-canonical-readonly" and actual["TokenBefore"]==actual["TokenAfter"],"different actual original read-only coherent token/close")
        t=actual["TokenBefore"]
        need((t["CommitSeq"],t["RootPageID"],t["SystemRootPageID"])==(c["seq"],c["user"]["page_id"],c["system"]["page_id"]),"actual native did not select independently newest same-inode sealed root")
        need(actual["IDs"]==p["expected_ids"] and actual["Stats"]==p["expected_stats"],"different actual native selected outer summary reachability")
        old["full_custody"](src,orig)
        report={"schema":"rg-fresh-same-inode-original-readonly-reachability/v1","outcome":"actual_fresh_synthetic_sealed_native_reachability","actual_writer":row(w.stdout),"actual_reader":actual,"physical_prediction":p,"same_physical_identity_before_after":True,"input_receipt":pin(regular(stage/"INPUT-RECEIPT.json")),"after":after,"one_distinct_writer":True,"one_readonly_collect":True,"old_writer_reexecuted":False,"old_native_reexecuted":False,"production_database_accessed":False,"compaction_called":False,"native_reader_writes_allowed":False,"rust_executed":False}
        put(stage/"RESULT.json",(json.dumps(report,sort_keys=True,indent=2)+"\n").encode());stage.rename(out);print(json.dumps(report,sort_keys=True))
    except Exception as e:
        try:unchanged=before is not None and census(root,True)==before
        except Exception:unchanged=False
        failure={"outcome":"fresh_same_inode_native_reachability_refused","first_reason":str(e),"fresh_writer_started":writer_started,"reader_started":reader_started,"sealed_fixture_unchanged":unchanged,"old_writer_reexecuted":False,"production_database_accessed":False,"compaction_called":False,"rust_executed":False}
        if not (stage/"RESULT.json").exists():put(stage/"RESULT.json",(json.dumps(failure,sort_keys=True)+"\n").encode())
        stage.rename(out);print(json.dumps(failure,sort_keys=True));raise
if __name__=="__main__":main()
