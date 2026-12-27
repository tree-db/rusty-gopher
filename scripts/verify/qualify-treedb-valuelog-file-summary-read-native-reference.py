#!/usr/bin/env python3
"""One new exact-original bounded File summary API native reference.

The authenticated historical leaf-log bytes are immutable here. Authored
same-package caller creates only a sealed read-only File with real owned
file handle, mmap or positional read lane. Synthetic malformed files are
separate copies; no source compiler, writer, original full app, encryption,
or Rust execution.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import stat
import struct
import subprocess
import tempfile
import zipfile
import zlib

PIN="2981ed978647a4c197912596e2581eec663cd9fd"
TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
PARENT="88669134af64ca6e4fc0580e05b175888c812217"
PARENT_TREE="660b398cb6d5f8a743acf1829bf4a7626fca4f95"
WRITER=(17790590179,23347868,"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
FREEZE="FROZEN-ORIGINAL-597.json"
FREEZE_PIN={"bytes":3291,"sha256":"c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005"}
LEAF_REL="leaf_vlog/value-l255-000001.log"
LEAF_PIN={"bytes":12049,"sha256":"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4"}
PROBE_PATH="internal/valuelog/rg_file_summary_native_probe.go"
COMMAND_PATH="cmd/rg-file-summary-native-probe/main.go"
PROBE="package valuelog\n\n// Evidence-only same-package caller. This file is appended to a clean,\n// pinned original checkout; it is not a replacement for the original method.\nimport (\n    \"encoding/json\"\n    \"fmt\"\n    \"io\"\n    \"os\"\n    \"syscall\"\n\n    \"treedb.dev/engine/page\"\n)\n\ntype RGSummaryReadProbeCase struct {\n    Label string `json:\"label\"`\n    Path string `json:\"path\"`\n    Offset uint64 `json:\"offset\"`\n    Hint uint32 `json:\"hint\"`\n    Grouped bool `json:\"grouped\"`\n    Mmap bool `json:\"mmap\"`\n    Verify bool `json:\"verify\"`\n    Destination string `json:\"destination\"`\n    ExpectClass string `json:\"expect_class\"`\n    ExpectFound bool `json:\"expect_found\"`\n    ExpectMmapHit bool `json:\"expect_mmap_hit\"`\n}\ntype rgSummaryPtrRow struct{Offset uint64;Length,FileID uint32}\ntype rgSummarySlice[T any] struct{Nil bool;Len,Cap int;Rows []T}\ntype rgSummaryEntryRow struct{SubIndex uint8;Ptrs rgSummarySlice[rgSummaryPtrRow]}\ntype rgSummaryState struct{Nil bool;K uint8;IDs rgSummarySlice[uint32];Entries rgSummarySlice[rgSummaryEntryRow];Arena rgSummarySlice[rgSummaryPtrRow]}\ntype rgSummaryProbeResult struct {\n    Label string\n    Found bool\n    ErrorClass,ErrorText string\n    MmapHits uint64\n    Before,After rgSummaryState\n}\nfunc rgSummaryDesc[T,U any](in []T,fn func(T)U)rgSummarySlice[U]{\n    out:=rgSummarySlice[U]{Nil:in==nil,Len:len(in),Cap:cap(in),Rows:make([]U,len(in))}\n    for i,v:=range in{out.Rows[i]=fn(v)}\n    return out\n}\nfunc rgSummaryPtr(v page.ValuePtr)rgSummaryPtrRow{return rgSummaryPtrRow{v.Offset,v.Length,v.FileID}}\nfunc rgSummaryStateOf(s *LeafFrameValuePtrSummary)rgSummaryState{\n    if s==nil{return rgSummaryState{Nil:true}}\n    return rgSummaryState{K:s.K,IDs:rgSummaryDesc(s.DistinctFileIDs,func(v uint32)uint32{return v}),\n        Entries:rgSummaryDesc(s.Entries,func(v LeafFrameValuePtrEntry)rgSummaryEntryRow{return rgSummaryEntryRow{v.SubIndex,rgSummaryDesc(v.Ptrs,rgSummaryPtr)}}),\n        Arena:rgSummaryDesc(s.ptrArena,rgSummaryPtr)}\n}\nfunc rgSummaryError(err error)(string,string){\n    if err==nil{return \"nil\",\"\"}\n    switch err{\n    case ErrCorrupt:return \"corrupt\",err.Error()\n    case ErrRecordTooLarge:return \"too-large\",err.Error()\n    case io.EOF:return \"eof\",err.Error()\n    }\n    switch err.Error(){\n    case \"valuelog: nil file\":return \"nil-file-fresh\",err.Error()\n    case \"valuelog: nil summary dst\":return \"nil-dst-fresh\",err.Error()\n    }\n    panic(fmt.Sprintf(\"unqualified File summary error class %T\",err))\n}\nfunc rgSummaryHits(f *File)uint64{\n    if f==nil{return 0}\n    var n uint64\n    for i:=range f.mmapReadHitShards{n+=f.mmapReadHitShards[i].count.Load()}\n    return n\n}\nfunc RGSummaryReadProbe(cases []RGSummaryReadProbeCase,output io.Writer)error{\n    if len(cases)==0||len(cases)>128{return fmt.Errorf(\"different bounded File probe case census\")}\n    fileID,err:=EncodeFileID(ReservedLeafLogLaneID,1);if err!=nil||fileID!=0xff800001{return fmt.Errorf(\"different exact selected leaf FileID\")}\n    persistent:=&LeafFrameValuePtrSummary{}\n    previousFresh:=map[string]error{}\n    enc:=json.NewEncoder(output);enc.SetEscapeHTML(false)\n    for _,c:=range cases{\n        var f *File\n        var fd *os.File\n        var mapped []byte\n        if c.Path!=\"\"{\n            var err error\n            fd,err=os.Open(c.Path);if err!=nil{return err}\n            info,err:=fd.Stat();if err!=nil{fd.Close();return err}\n            if !info.Mode().IsRegular()||info.Size()<0||info.Size()>65536{fd.Close();return fmt.Errorf(\"different bounded physical input\")}\n            f=&File{ID:fileID,Path:c.Path,File:fd}\n            f.fileSize.Store(info.Size());f.verifiedFileSize.Store(info.Size())\n            if c.Mmap{\n                if info.Size()==0{fd.Close();return fmt.Errorf(\"empty physical mmap input\")}\n                mapped,err=syscall.Mmap(int(fd.Fd()),0,int(info.Size()),syscall.PROT_READ,syscall.MAP_PRIVATE)\n                if err!=nil{fd.Close();return err}\n                f.mmapData.Store(mapped)\n            }\n            if f.readerAt()!=fd||f.currentWritable.Load()||f.manager!=nil||f.remote!=nil||f.cipher!=nil{panic(\"different exact sealed same-owned-file caller role\")}\n        }\n        ptr:=page.ValuePtr{Offset:c.Offset,Length:c.Hint,FileID:fileID}\n        if c.Grouped{ptr.Length=page.ValuePtrMarkGrouped(c.Hint,0)}\n        var dst *LeafFrameValuePtrSummary\n        switch c.Destination{\n        case \"nil\":\n        case \"fresh\":dst=&LeafFrameValuePtrSummary{}\n        case \"reuse\":dst=persistent\n        case \"seed\":dst=&LeafFrameValuePtrSummary{K:19,DistinctFileIDs:[]uint32{9,11},Entries:[]LeafFrameValuePtrEntry{{SubIndex:7,Ptrs:[]page.ValuePtr{{Offset:5,Length:6,FileID:7}}}},ptrArena:[]page.ValuePtr{{Offset:8,Length:9,FileID:10}}}\n        default:panic(\"different explicit destination role\")\n        }\n        before:=rgSummaryStateOf(dst);h0:=rgSummaryHits(f)\n        found,readErr:=f.ReadLeafFrameValuePtrSummary(ptr,c.Verify,dst)\n        hits:=rgSummaryHits(f)-h0;class,text:=rgSummaryError(readErr)\n        if class==\"nil-file-fresh\"||class==\"nil-dst-fresh\"{if previousFresh[class]==readErr{panic(\"fresh error identity reused\")};previousFresh[class]=readErr}\n        if mapped!=nil{if err:=syscall.Munmap(mapped);err!=nil{fd.Close();return err}}\n        if fd!=nil{if err:=fd.Close();err!=nil{return err}}\n        wantHits:=uint64(0);if c.ExpectMmapHit{wantHits=1}\n        if found!=c.ExpectFound||class!=c.ExpectClass||hits!=wantHits{return fmt.Errorf(\"different exact actual File source branch/class for %s\",c.Label)}\n        if err:=enc.Encode(rgSummaryProbeResult{c.Label,found,class,text,hits,before,rgSummaryStateOf(dst)});err!=nil{return err}\n    }\n    return nil\n}\n".encode()
COMMAND="package main\n\nimport (\n    \"encoding/json\"\n    \"io\"\n    \"os\"\n    \"treedb.dev/internal/valuelog\"\n)\nfunc main(){\n    if len(os.Args)!=2{panic(\"different bounded File native probe argv\")}\n    f,err:=os.Open(os.Args[1]);if err!=nil{panic(err)}\n    d:=json.NewDecoder(io.LimitReader(f,65537));d.DisallowUnknownFields()\n    var rows []valuelog.RGSummaryReadProbeCase\n    if err=d.Decode(&rows);err!=nil{panic(err)}\n    var extra any;if err=d.Decode(&extra);err!=io.EOF{panic(\"different complete native probe plan\")}\n    if err=f.Close();err!=nil{panic(err)}\n    if err=valuelog.RGSummaryReadProbe(rows,os.Stdout);err!=nil{panic(err)}\n}\n".encode()
ADDITIONS={PROBE_PATH:PROBE,COMMAND_PATH:COMMAND}
SUPPORT="scripts/verify/qualify-treedb-valuelog-file-summary-read-root-cut-retained.py"
SUPPORT_BLOB="505c7c4297760ce58c13306c56ca7473eb2b0964"

def need(ok,why):
    if not ok:raise ValueError(why)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def git_blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical file")
    return p
def put(p,raw):
    with p.open("xb") as f:f.write(raw)
def run(args,cwd,env,timeout):
    return subprocess.run([str(x) for x in args],cwd=cwd,env=env,check=False,capture_output=True,timeout=timeout)
def save(stage,name,result):
    put(stage/(name+".stdout"),result.stdout);put(stage/(name+".stderr"),result.stderr)
    return {"status":result.returncode,"stdout":pin(result.stdout),"stderr":pin(result.stderr)}

def writer_records(path):
    raw=physical(path).read_bytes();need(len(raw)==WRITER[1] and sha(raw)==WRITER[2],"different exact original writer archive")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        infos=z.infolist();need(0<len(infos)<=64,"different bounded original writer members")
        by={};total=0
        for f in infos:
            n=f.filename;r=PurePosixPath(n);mode=f.external_attr>>16
            need(n and not r.is_absolute() and ".." not in r.parts and "\\" not in n and n not in by and not f.flag_bits&1 and f.file_size>=0,"different bounded writer path/extent")
            need(stat.S_IFMT(mode) in ((0,stat.S_IFDIR) if f.is_dir() else (0,stat.S_IFREG)),"different regular writer archive entry")
            by[n]=f;total+=f.file_size;need(total<=50749815,"different bounded writer total")
        wanted={FREEZE:FREEZE_PIN,"database/"+LEAF_REL:LEAF_PIN};data={}
        for n,p in wanted.items():
            f=by[n];need(not f.is_dir() and f.file_size==p["bytes"],"different exact retained writer members")
            data[n]=z.read(f);need(pin(data[n])==p,"different original retained freeze/leaf bytes")
    freeze=json.loads(data[FREEZE]);leaf=data["database/"+LEAF_REL]
    need(freeze.get("schema")=="treedb-original-597-frozen-writer/v1" and freeze.get("original_commit")==PIN and freeze.get("original_tree")==TREE and freeze.get("one_targeted_native_writer") is True and freeze.get("native_reader_execution") is False and freeze["actual_database"].get(LEAF_REL)==LEAF_PIN,"different original historical physical freeze")
    rows=[];pos=0
    for off,w in zip((0,3590,6668,9727),(1121,1135,1121,855)):
        need(pos==off and off+20<=len(leaf),"different exact stored physical record offset")
        header=leaf[off:off+20];n=struct.unpack_from("<I",header,16)[0];end=off+20+n
        body=leaf[off+20:end]
        need(0<n<=len(leaf) and end<=len(leaf) and header[4:6]==b"\x01\x01" and zlib.crc32(header[4:]+body)==struct.unpack_from("<I",header)[0],"different exact authentic record header/outer CRC")
        need(len(body)>=32 and body[:4]==b"\x01\x05\x01\x05" and body[4:12]==b"\0"*8,"different exact original unencrypted summary frame")
        t=struct.unpack_from("<I",body,len(body)-4)[0];env=body[-4-t:-4]
        need(t==w and len(env)==w and len(body)-t-4>28 and zlib.crc32(env[:-4])==struct.unpack_from("<I",env,len(env)-4)[0],"different authentic trailer envelope/delimiter/CRC")
        rows.append({"offset":off,"record_bytes":end-off,"caller_constructed_pointer_offset":off+4,"caller_constructed_grouped_length_hint":end-off-4,"caller_constructed_file_id":0xff800001,"k":1,"trailer":pin(env)})
        pos=end
    need(pos==len(leaf),"different complete selected authentic leaf-log extent")
    return leaf,rows

def plan_inputs(stage,private,leaf,records):
    d=private/"input";d.mkdir(mode=0o700)
    raw=leaf[:records[0]["record_bytes"]]
    files={"authentic.log":leaf}
    def changed(label,offset,value):
        r=bytearray(raw);r[offset]=value;files[label+".log"]=bytes(r)
    changed("bad-version",4,2);changed("not-grouped-header",5,0);changed("bad-frame-version",20,2)
    changed("no-summary",21,1);changed("zero-k",22,0)
    r=bytearray(raw);r[-4:]=b"\0"*4;files["zero-trailer.log"]=bytes(r)
    changed("wide-trailer",len(raw)-2,0x80)
    changed("bad-inner-crc",len(raw)-5,raw[-5]^1)
    files["short-header.log"]=raw[:20]
    for name,b in files.items():
        p=d/name;put(p,b);p.chmod(0o400)
    rows=[]
    def case(label,name,off,hint,grouped,mmap,verify,dst,cls,found=False,hit=False):
        rows.append({"label":label,"path":"input/"+name+".log" if name else "","offset":off,"hint":hint,"grouped":grouped,"mmap":mmap,"verify":verify,"destination":dst,"expect_class":cls,"expect_found":found,"expect_mmap_hit":hit})
    for mmap in (False,True):
        for verify in (False,True):
            mode=("mmap" if mmap else "readat")+("-verify" if verify else "-noverify")
            for n,r in enumerate(records):
                for dst in ("fresh","reuse"):
                    case(f"{mode}/actual-{n}/{dst}","authentic",r["caller_constructed_pointer_offset"],r["caller_constructed_grouped_length_hint"],True,mmap,verify,dst,"nil",True,mmap)
            # Actual original bytes but intentionally constructed alternate pointer/destination.
            hint=records[0]["caller_constructed_grouped_length_hint"]
            case(mode+"/actual-omitted-hint","authentic",4,0,True,mmap,verify,"fresh","nil",True,mmap)
            case(mode+"/actual-nil-dst","authentic",4,hint,True,mmap,verify,"nil","nil-dst-fresh",False,mmap)
            case(mode+"/nil-file","",4,hint,True,False,verify,"seed","nil-file-fresh")
            case(mode+"/not-grouped-pointer","authentic",4,hint,False,mmap,verify,"seed","nil")
            case(mode+"/offset-before-crc","authentic",3,hint,True,mmap,verify,"seed","nil")
            case(mode+"/wrong-hint","authentic",4,hint-1,True,mmap,verify,"seed","corrupt")
            for name,cls in (("bad-version","corrupt"),("not-grouped-header","nil"),("bad-frame-version","corrupt"),("no-summary","nil"),("zero-k","corrupt"),("zero-trailer","corrupt"),("wide-trailer","corrupt"),("bad-inner-crc","corrupt")):
                case(mode+"/synthetic-"+name,name,4,hint,True,mmap,verify,"seed",cls,False,mmap and name=="bad-inner-crc")
            if not mmap:
                case(mode+"/synthetic-short-header","short-header",4,0,True,False,verify,"seed","eof")
    need(len(rows)==90 and len({r["label"] for r in rows})==len(rows),"different complete native case roster")
    plan=(json.dumps(rows,sort_keys=True,separators=(",",":"))+"\n").encode();put(stage/"PLAN.json",plan)
    inventory={name:pin(data) for name,data in files.items()}
    return rows,inventory

def source_definitions(repo):
    p=physical(repo/SUPPORT);raw=p.read_bytes();need(git_blob(raw)==SUPPORT_BLOB,"different exact qualified retained File source custody support")
    ns={"__name__":"native_file_read_source_custody_only","__file__":str(p)}
    exec(compile(raw,str(p),"exec"),ns,ns)
    _,old,_=ns["definitions"](repo)
    # Historical original_receipt remains the same; only two fresh
    # authored native caller additions replace its prior reachability command.
    old["STATUS"]=b"?? "+COMMAND_PATH.encode()+b"\n?? "+PROBE_PATH.encode()+b"\n"
    old["ADDITIONS"]=ADDITIONS
    return old

def native_profile(stage,private,source,go,old,receipt):
    work=private/"work";work.mkdir()
    for name in ("home","gopath","gocache","gomodcache","tmp"):(work/name).mkdir()
    env={"PATH":os.environ["PATH"],"HOME":str(work/"home"),"GOPATH":str(work/"gopath"),"GOCACHE":str(work/"gocache"),"GOMODCACHE":str(work/"gomodcache"),"TMPDIR":str(work/"tmp"),"GOTMPDIR":str(work/"tmp"),
         "GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOTELEMETRY":"off",
         "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","LC_ALL":"C","TZ":"UTC"}
    keys=["GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOTOOLCHAIN","GOPROXY","GOSUMDB","GOWORK","GOENV"]
    version=run([go,"env","-json",*keys],source,env,120);profile=save(stage,"profile",version)
    expected={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOENV":""}
    need(version.returncode==0 and not version.stderr and json.loads(version.stdout)==expected,"different exact native Go profile")
    # Setup alone acquires pinned module bytes with public sum service;
    # the actual native build has network acquisition disabled.
    setup=dict(env,GOPROXY="https://proxy.golang.org",GOSUMDB="sum.golang.org")
    download=run([go,"mod","download","-json"],source,setup,900);cache=save(stage,"cache",download)
    need(download.returncode==0,"different pinned cache setup")
    pins={tuple(line.split()) for line in (source/"go.sum").read_text().splitlines()}
    cache_rows=[]
    for row in old["stream_json"](download.stdout):
        path,v=row.get("Path"),row.get("Version")
        need(isinstance(path,str) and isinstance(v,str) and not row.get("Error"),"different actual pinned module receipt")
        for f,k,version in (("Zip","Sum",v),("GoMod","GoModSum",v+"/go.mod")):
            digest=row.get(k)
            if row.get(f) or digest:need(isinstance(digest,str) and (path,version,digest) in pins,"actual module receipt absent pinned go.sum")
        cache_rows.append({"path":path,"version":v,"sum":row.get("Sum",""),"go_mod_sum":row.get("GoModSum","")})
    old["full_custody"](source,receipt)
    exe=work/"native-original-file-summary-read"
    build=run([go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",exe,"./cmd/rg-file-summary-native-probe"],source,env,1200)
    build_receipt=save(stage,"native-build",build);need(build.returncode==0 and exe.is_file(),"actual original native File build refused")
    old["full_custody"](source,receipt)
    return exe,env,{"profile":profile,"actual_profile":expected,"cache":cache,"cache_modules":cache_rows,"build":build_receipt,"executable":pin(exe.read_bytes())}

def verify_native(rows,raw):
    actual=[json.loads(line) for line in raw.splitlines()]
    need(len(actual)==len(rows),"different native case transcript census")
    for want,row in zip(rows,actual):
        need(row["Label"]==want["label"] and row["Found"] is want["expect_found"] and row["ErrorClass"]==want["expect_class"] and row["MmapHits"]==int(want["expect_mmap_hit"]),"different actual native File state/branch/error row")
        if want["expect_class"]=="nil" and want["expect_found"]:
            a=row["After"];need(a["K"]==1 and not a["Nil"] and a["Entries"]["Len"]>=0 and a["Arena"]["Len"]>=0,"different actual original decoded summary")
        elif want["destination"]=="seed":
            # These cases fail before any Reset or actual decoded mutation.
            need(row["Before"]==row["After"],"different early refused native destination state")
    by={r["Label"]:r for r in actual}
    for i in range(4):
        using=[by[f"{m}-{v}/actual-{i}/fresh"]["After"] for m in ("readat","mmap") for v in ("noverify","verify")]
        need(all(x==using[0] for x in using),"different actual authentic File summary between explicit lanes/checksum settings")
    need(sum(r["Found"] for r in actual)==36 and sum(r["MmapHits"] for r in actual)==22,"different exact expected native success/mmap hit census")
    return {"rows":len(actual),"actual_successes":sum(r["Found"] for r in actual),"actual_mmap_hits":sum(r["MmapHits"] for r in actual),"transcript":pin(raw),"cross_lane_checksum_fresh_equal":True}

def main():
    p=argparse.ArgumentParser();p.add_argument("--writer",required=True);p.add_argument("--source",required=True);p.add_argument("--go",required=True);p.add_argument("--out",required=True);a=p.parse_args()
    repo=Path(__file__).resolve(strict=True).parents[2];source=Path(a.source);go=physical(Path(a.go));out=Path(a.out)
    need(source.is_absolute() and source.resolve(strict=True)==source and source.is_dir() and out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(source),"different fresh native run scope")
    # Private native work, module cache and physical inputs are never inside
    # the publication staging directory. Their read-only permissions remain
    # intact; the isolated hosted runner owns their eventual cleanup.
    stage=Path(tempfile.mkdtemp(prefix=".native-file-summary-read-",dir=out.parent));private=Path(tempfile.mkdtemp(prefix=".native-file-summary-private-",dir=out.parent));scope={"source_compiler_reexecuted":False,"original_writer_reexecuted":False,"rust_built_or_executed":False,"full_original_application_executed":False,"encrypted_branch_executed":False,"persisted_database_modified":False}
    native_started=False
    try:
        leaf,physical_rows=writer_records(Path(a.writer));rows,inventory=plan_inputs(stage,private,leaf,physical_rows)
        old=source_definitions(repo);receipt=old["original_receipt"](source);need(old["git"](source,"status","--porcelain=v1","--untracked-files=all")==b"","original not initially clean")
        need(not (source/COMMAND_PATH).parent.exists() and not (source/PROBE_PATH).exists(),"different fresh authored native source additions")
        (source/COMMAND_PATH).parent.mkdir()
        for name,raw in ADDITIONS.items():put(source/name,raw)
        old["full_custody"](source,receipt)
        exe,env,toolchain=native_profile(stage,private,source,go,old,receipt)
        # One bounded native actual original File API invocation only.
        native_started=True
        r=run([exe,stage/"PLAN.json"],private,env,120);execution=save(stage,"native",r)
        need(r.returncode==0 and not r.stderr and len(r.stdout)<=2<<20,"actual original native File run refused")
        observations=verify_native(rows,r.stdout)
        old["full_custody"](source,receipt)
        need({p.name:pin(physical(p).read_bytes()) for p in (private/"input").iterdir()}==inventory,"different immutable physical input bytes after native run")
        result={"schema":"rg-original-file-summary-native-readonly-api/v1","outcome":"actual_original_file_summary_native_reference_only","parent":PARENT,"parent_tree":PARENT_TREE,"original":receipt,"authored_caller":{k:pin(v) for k,v in ADDITIONS.items()},"writer":{"id":WRITER[0],"bytes":WRITER[1],"sha256":WRITER[2]},"freeze":FREEZE_PIN,"leaf":LEAF_PIN,"physical_original_records":physical_rows,"caller_constructed_pointer_not_persisted_pointer_extraction":True,"synthetic_input_pins":inventory,"plan":pin((stage/"PLAN.json").read_bytes()),"toolchain":toolchain,"execution":execution,"observations":observations,"one_native_probe_process":True,"actual_original_file_method_calls":len(rows),**scope}
        expected={"PLAN.json",*{tag+"."+ext for tag in ("profile","cache","native-build","native") for ext in ("stdout","stderr")}}
        need({p.name for p in stage.iterdir()}==expected and all(physical(p)==p for p in stage.iterdir()),"different exact bounded publication-only file roster")
        with (stage/"RESULT.json").open("x") as f:json.dump(result,f,indent=2,sort_keys=True);f.write("\n")
        result_sha=sha((stage/"RESULT.json").read_bytes());stage.rename(out);print(json.dumps({"result_sha256":result_sha,**result},sort_keys=True))
    except Exception as e:
        refused={"outcome":"actual_native_file_summary_refused","first_reason":str(e),"one_native_probe_process_started":native_started,**scope}
        # The staging directory never contains physical inputs, private
        # binaries or read-only module caches, even on failure.
        if not (stage/"RESULT.json").exists():put(stage/"RESULT.json",(json.dumps(refused,sort_keys=True)+"\n").encode())
        if not out.exists() and not out.is_symlink():stage.rename(out)
        print(json.dumps(refused,sort_keys=True));raise
    finally:
        if stage.exists():shutil.rmtree(stage)
if __name__=="__main__":main()
