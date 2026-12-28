#!/usr/bin/env python3
"""Actual original in-memory Writer trailer method and retained generated Writer + encoder; explicit pure cuts only."""
import argparse,os,sys,json,hashlib,subprocess,shutil,runpy
from pathlib import Path
OLD="scripts/verify/qualify-treedb-valuelog-summary-encoder-original-runtime.py"
WREL="docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28"
WPINS={"go_callable.rs":[4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"],"go_fmt_scalar.rs":[77657,"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"],"go_interface.rs":[21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"],"go_interface_std.rs":[27581,"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"],"go_memory.rs":[29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"],"go_memory_types.rs":[465,"168118ec67b1f354885f60a3e4b32bb14f59772a46e49f958ab340c67a65e705"],"go_root_cut_abi.rs":[546,"7118eee254808f20c3e87b10d8609099de4abeacb311d822ecaa3803973d3022"],"writer-fragment.json":[34463,"84731e6f9192fd38c4d8755c43fb5c4a70197f7d728d28817400697afc92a78e"],"writer.rs":[13789,"a1cd366f2f2d1485bd1ab77bbe2da3844ab596dba4ae825f8a9110694bf8b659"]}
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
GO_NODE=r'''package node
import ("encoding/binary";"hash/crc32";"treedb.dev/engine/page")
var Calls,Visits int
type Node struct{ data []byte }
func NewNodeView(x []byte)Node{if len(x)!=4096{panic("expanded page extent")};return Node{x}}
func (n *Node)Type()uint16{return binary.LittleEndian.Uint16(n.data[12:14])&63}
func(n *Node)ForEachLeafValuePtr(cb func(page.ValuePtr)error)error{
 Calls++; p:=n.data; u16:=func(o int)int{return int(binary.LittleEndian.Uint16(p[o:o+2]))}
 count:=u16(14); h:=crc32.NewIEEE();h.Write(p[:8]);h.Write([]byte{0,0,0,0});h.Write(p[12:])
 if u16(12)!=0xf044||h.Sum32()!=binary.LittleEndian.Uint32(p[8:12]){panic("expanded source scope")}
 if count==0{return nil};vd:=16+2*count;fd:=vd+2*count;pd:=fd+count;rd:=pd+2*count;end:=rd+8*count
 if end>4096{panic("directory")};kb:=u16(16);if kb<end||kb>4096{panic("key start")}
 previous:=[]byte(nil)
 for i:=0;i<count;i++{k0:=u16(16+2*i);k1:=4096;if i+1<count{k1=u16(16+2*(i+1))};prefix:=u16(pd+2*i)
 if k0<kb||k0>k1||k1>4096||prefix>len(previous)||(i%16==0&&prefix!=0){panic("key bounds")}
 key:=append(append([]byte(nil),previous[:prefix]...),p[k0:k1]...);if i>0&&string(previous)>=string(key){panic("key order")};previous=key
 v0:=u16(vd+2*i);v1:=kb;if i+1<count{v1=u16(vd+2*(i+1))};if v0<end||v0>v1||v1>kb{panic("value bounds")}
 if p[fd+i]&2!=0||p[fd+i]&1==0{continue};if v1-v0!=12{panic("packed pointer")}
 Visits++;ptr:=page.ValuePtr{Offset:uint64(binary.LittleEndian.Uint32(p[v0:v0+4])),Length:binary.LittleEndian.Uint32(p[v0+4:v0+8]),FileID:binary.LittleEndian.Uint32(p[v0+8:v0+12])}
 if e:=cb(ptr);e!=nil{return e}
 };return nil
}
'''
GO_WRITER=r'''package valuelog
import("encoding/binary";"math";"slices";"treedb.dev/engine/page";"treedb.dev/internal/crc";"treedb.dev/internal/node";"treedb.dev/internal/limits";templ "treedb.dev/internal/template")
type opaqueCipher struct{}
type Writer struct{cipher *opaqueCipher;summaryScratch []byte;allow bool}
var AllowCalls int
func(w *Writer)allowsCompactLeafLogPayload()bool{AllowCalls++;return w.allow}
func(w *Writer)sealSummaryAt([]byte,uint64)([]byte,error){panic("cipher cut not authorized")}
func HasCompactLeafLogPayload(p []byte)bool{return len(p)>=12&&string(p[:8])==string([]byte{0x8a,'L','F','P','G',1,0x91,0x3c})}
func decodeCompactLeafLogPayloadTo([]byte,[]byte)([]byte,bool,bool,error){panic("compact cut not authorized")}
func Run(s []byte,a bool,r []Record,start int64,body int)([]byte,bool,error,[]byte){w:=Writer{summaryScratch:s,allow:a};o,ok,e:=w.prepareLeafSummaryTrailer(r,start,body);return o,ok,e,w.summaryScratch}
'''
GO_DRIVER=r'''package main
import("bufio";"encoding/hex";"fmt";"os";"strconv";"strings";"treedb.dev/internal/valuelog";"treedb.dev/internal/limits";"treedb.dev/internal/node")
func must(e error){if e!=nil{panic(e)}}
func num(s string)int{x,e:=strconv.Atoi(s);must(e);return x}
func snap(x []byte)string{n:=0;if x==nil{n=1};return fmt.Sprintf("%d:%d:%d:%x",n,len(x),cap(x),x)}
func tail(x []byte)string{return snap(x[:cap(x)])}
func main(){var pages [][]byte;s:=bufio.NewScanner(os.Stdin);for s.Scan(){p:=strings.Split(s.Text(),"\t");if p[0]=="page"{if len(p)!=2{panic("page")};x,e:=hex.DecodeString(p[1]);must(e);pages=append(pages,x);continue};if p[0]!="case"||len(p)!=14{panic("case")}
size,off,n:=num(p[3]),num(p[4]),num(p[5]);var arena,scratch []byte
if size>=0{arena=make([]byte,size);for i:=range arena{arena[i]=byte((i*37+11)%251)};scratch=arena[off:off+n]}
var recs []valuelog.Record;if p[2]!="nil"{recs=make([]valuelog.Record,0);if p[2]!="empty"{for i,id:=range strings.Split(p[2],","){recs=append(recs,valuelog.Record{RID:uint64(i),Value:pages[num(id)]})}}}
limits.MaxRecordSize=int64(num(p[8]));node.Calls=0;node.Visits=0;valuelog.AllowCalls=0
out,ok,err,scratch:=valuelog.Run(scratch,p[6]=="1",recs,int64(num(p[7])),num(p[9]));if err!=nil||ok!=(p[10]=="1")||node.Calls!=num(p[11])||node.Visits!=num(p[12])||valuelog.AllowCalls!=1{panic("native exact case")}
initial,initialScratch,initialTail,afterCall:=snap(out),snap(scratch),tail(scratch),snap(arena)
if arena!=nil&&off<len(arena){arena[off]=201};afterOld:=snap(out);if cap(scratch)>1{scratch[:cap(scratch)][1]=202};afterScratch:=snap(out);if len(out)>2{out[2]=203};yes:=0;if ok{yes=1}
fmt.Printf("%s|%d|%s|%s|%s|%s|%s|%s|%s|%s\n",p[1],yes,initial,initialScratch,initialTail,afterCall,afterOld,afterScratch,tail(scratch),snap(arena))
};must(s.Err())}
'''
RUST_TAIL=r'''
use go_memory::Place;
use go_memory_types::Record_14;
thread_local!{static ALLOW:Cell<bool>=const{Cell::new(false)};static LIMIT:Cell<i64>=const{Cell::new(0)};static ALLOWS:Cell<u64>=const{Cell::new(0)};static READS:Cell<u64>=const{Cell::new(0)};static ENCODE:Cell<u64>=const{Cell::new(0)};static SIZE:Cell<u64>=const{Cell::new(0)};}
impl go_root_cut_abi::RootCuts for Cut{
 fn cut_9(_:Ptr<Record_14>)->bool{ALLOWS.with(|x|x.set(x.get()+1));ALLOW.with(Cell::get)}
 fn cut_12(dst:Slice<u8>,recs:Slice<go_memory_types::Record_3>)->(Slice<u8>,bool){ENCODE.with(|x|x.set(x.get()+1));ir_pkg_1_g_valuelog::s_1_g_encodeLeafValuePtrSummaryTo::<Cut>(dst,recs)}
 fn cut_13(_:Ptr<Record_14>,_:Slice<u8>,_:u64)->(Slice<u8>,InterfaceValue){panic!("cipher cut not authorized")}
 fn cut_21(n:u32)->bool{SIZE.with(|x|x.set(x.get()+1));let m=LIMIT.with(Cell::get);m>0&&20+i64::from(n)>m}
 fn read_scalar_19()->i64{READS.with(|x|x.set(x.get()+1));LIMIT.with(Cell::get)}
}
fn tail(x:&Slice<u8>)->String{snap(&x.view(Some(0),Some(x.cap()),None))}
fn main(){
 use std::io::Read;let mut text=String::new();std::io::stdin().read_to_string(&mut text).unwrap();
 let mut pages:Vec<Slice<u8>>=Vec::new();
 for line in text.lines(){let p:Vec<_>=line.split('\t').collect();if p[0]=="page"{assert_eq!(p.len(),2);pages.push(Slice::literal(decode(p[1])));continue}
 assert_eq!(p[0],"case");assert_eq!(p.len(),14);let num=|i:usize|p[i].parse::<i64>().unwrap();
 let (size,off,n)=(num(3),num(4),num(5));let arena=if size<0{Slice::default()}else{Slice::literal((0..size).map(|i|((i*37+11)%251)as u8).collect())};
 let scratch=if arena.is_nil(){Slice::default()}else{arena.view(Some(off),Some(off+n),None)};
 let recs:Slice<Record_5>=if p[2]=="nil"{Slice::default()}else{let ids:Vec<Record_5>=if p[2]=="empty"{vec![]}else{p[2].split(',').enumerate().map(|(i,id)|Record_5{f_0_g_RID:i as u64,f_1_g_Value:pages[id.parse::<usize>().unwrap()].clone()}).collect()};Slice::literal(ids)};
 ALLOW.with(|x|x.set(p[6]=="1"));LIMIT.with(|x|x.set(num(8)));
 for x in [&CALLS,&VISITS,&ALLOWS,&READS,&ENCODE,&SIZE]{x.with(|v|v.set(0));}
 let owner=Place::new(Record_14{f_86_g_cipher:Ptr::default(),f_88_g_summaryScratch:scratch});
 let (out,ok,err)=writer::s_1_g_prepareLeafSummaryTrailer::<Cut>(owner.address(),recs,num(7),num(9));let scratch=owner.load().f_88_g_summaryScratch;
 assert!(err.is_nil());assert_eq!(ok,p[10]=="1");assert_eq!(CALLS.with(Cell::get),num(11) as u64);assert_eq!(VISITS.with(Cell::get),num(12) as u64);assert_eq!(ALLOWS.with(Cell::get),1);
 let expected=p[13].split(',').map(|x|x.parse::<u64>().unwrap()).collect::<Vec<_>>();assert_eq!(vec![ENCODE.with(Cell::get),READS.with(Cell::get),SIZE.with(Cell::get)],expected);
 let initial=snap(&out);let initial_scratch=snap(&scratch);let initial_tail=tail(&scratch);let after_call=snap(&arena);
 if !arena.is_nil()&&off<arena.len(){arena.set(off,201)}let after_old=snap(&out);if scratch.cap()>1{scratch.view(Some(0),Some(scratch.cap()),None).set(1,202)}let after_scratch=snap(&out);if out.len()>2{out.set(2,203)}
 println!("{}|{}|{}|{}|{}|{}|{}|{}|{}|{}",p[1],u8::from(ok),initial,initial_scratch,initial_tail,after_call,after_old,after_scratch,tail(&scratch),snap(&arena));
 }}
'''
def model(ns,pages,trailers):
    actual=[ns["pointers"](x) for x in pages]
    need=ns["need"];need([len(x) for x in actual]==[79,80,79,60] and [ns["envelope"]([(0,x)]) for x in actual]==trailers,"different authentic summary pages")
    inline=bytearray(pages[0])
    for *_,flag in actual[0]:inline[flag]&=~1
    template=bytearray(pages[0]);template[:4]=b"TM\x01\x01"
    pages=pages+[ns["fixcrc"](inline),bytes(17),bytes(template)]
    offsets=[0,3590,6668,9727];widths=[len(x) for x in trailers];base=[hi-lo-20-width-4 for lo,hi,width in zip(offsets,offsets[1:]+[12049],widths)]
    need(base==[2445,1919,1914,1443] and widths==[1121,1135,1121,855],"different actual retained body lengths")
    cases=[]
    for i,(start,b,w) in enumerate(zip(offsets,base,widths)):
        cases.extend([(f"authentic_{i}_fresh",str(i),-1,0,0,1,start,0,b),(f"authentic_{i}_reuse",str(i),w+19,3,5,1,start,20+b+w+4,b)])
    cases.extend([
        ("exact_capacity","0",1123,2,0,1,0,0,base[0]),("growth","0",1122,2,4,1,0,0,base[0]),
        ("nil_records","nil",14,1,5,1,0,0,0),("empty_records","empty",14,1,5,1,0,0,0),
        ("inline_only","4",14,1,5,1,0,0,0),("late_short","0,5",14,1,5,1,0,0,0),
        ("full_template_marker","6",14,1,5,1,0,0,0),("over_max_k_pointer_bearing",",".join(["0"]*256),14,1,5,1,0,0,0),
        ("disabled","0",14,1,5,0,0,0,0),("grouped_two","0,3",2500,7,13,1,0,-1,100),
        ("negative_base","0",1140,3,5,1,0,0,-1),("max_body_exact","0",0,0,0,1,0,0,4294967295-widths[0]-4),
        ("body_overflow","0",1140,3,5,1,0,0,4294967296-widths[0]-4),("huge_base","0",1140,3,5,1,0,0,9223372036854775807),
        ("record_limit_below","0",1140,3,5,1,0,20+base[0]+widths[0]+4-1,base[0]),
        ("record_limit_above","0",0,0,0,1,0,20+base[0]+widths[0]+4+1,base[0]),
    ])
    plan=["page\t"+p.hex() for p in pages];rows=[];facts=[]
    for label,ids,size,off,n,allow,start,limit,b in cases:
        recs=[] if ids in ("nil","empty") else [pages[int(i)] for i in ids.split(",")]
        raw,calls,visits=ns["case_result"](recs) if allow else (None,0,0)
        old=None if size<0 else bytearray((i*37+11)%251 for i in range(size));sc=0 if old is None else size-off
        scratch=old;so=off;sn=n;reused=False;ok=False;reads=0;size_calls=0
        if raw is not None:
            reused=old is not None and sc>=len(raw)
            if reused:old[off:off+len(raw)]=raw
            else:scratch=bytearray(raw);so=0;sc=len(raw)
            sn=0;extra=len(raw)+4
            if 0<=b<=4294967295-extra:
                reads=1 if limit<=0 else 2;ok=limit<=0 or 20+b+extra<=limit
                size_calls=int(ok)
        def snap(v,o,n,c):
            return f"{int(v is None)}:{n}:{c}:"+("" if v is None else bytes(v[o:o+n]).hex())
        def out():return snap(scratch,so,len(raw),sc) if ok else snap(None,0,0,0)
        def head():return snap(scratch,so,sn,sc)
        def tail():return snap(scratch,so,sc,sc)
        def area():return snap(old,0,max(size,0),max(size,0))
        initial,initial_head,initial_tail,after_call=out(),head(),tail(),area()
        if old is not None and off<size:old[off]=201
        after_old=out()
        if sc>1:scratch[so+1]=202
        after_scratch=out()
        if ok and len(raw)>2:scratch[so+2]=203
        rows.append("|".join((label,str(int(ok)),initial,initial_head,initial_tail,after_call,after_old,after_scratch,tail(),area())))
        plan.append("\t".join(map(str,("case",label,ids,size,off,n,allow,start,limit,b,int(ok),calls,visits,f"{allow},{reads},{size_calls}"))))
        facts.append({"case":label,"ok":ok,"encoder_cut_calls":allow,"leaf_cut_calls":calls,"pointer_visits":visits,"scalar_reads":reads,"size_cut_calls":size_calls,"scratch_len":sn,"scratch_cap":sc,"scratch_reuses_original":reused,"returned":ns["pin"](raw) if ok else None})
    return ("\n".join(plan)+"\n").encode(),("\n".join(rows)+"\n").encode(),facts
def native(ns,stage,private,original,go,plan,expected,w,e):
    need=ns["need"];git=ns["git"];sha=ns["sha"];put=ns["put"];pin=ns["pin"];record=ns["record"]
    src=private/"go";src.mkdir()
    def source(row):
        raw=git(original,"show","HEAD:"+row["go_file"]);need(sha(raw)==row["go_sha256"] and (original/row["go_file"]).read_bytes()==raw,"different exact source input")
        d=raw[row["go_start"]:row["go_end"]];need(sha(d)==row["declaration_sha256"],"different exact original declaration");return d
    # Original source root bodies and exact selected limits variable, with no package startup or database resources.
    wr=w["cuts"][0]["declaration"];root=dict(wr,go_start=10616,go_end=11500,declaration_sha256="62beecf573aec20155683a77b93681f4f24bc86976f067cbf5b87b76fb1db79e")
    encoder=source(e["root"]);writer=source(root);record_size=source(w["cuts"][3]["declaration"])
    rec=source(w["records"][0]);raw=git(original,"show","HEAD:internal/valuelog/vptr_summary.go")
    vlog=git(original,"show","HEAD:internal/valuelog/valuelog.go")
    record_start=w["records"][0]["go_start"];prefix=vlog[record_start-5:record_start];need(prefix==b"type ","different original Record declaration prefix")
    lines=[v.strip() for v in vlog.splitlines() if v.strip().startswith((b"HeaderSize =",b"MaxFrameK "))]
    need(lines==[b"HeaderSize = 4 + 1 + 1 + 2 + 8 + 4",b"MaxFrameK       = 255"],"different exact outer frame constants")
    outer_constants=b"\n".join(b"const "+line for line in lines)+b"\n"
    constants=raw[raw.index(b"const ("):raw.index(b"// LeafFrameValuePtrEntry")];need(b"valuePtrSummaryLenSize    = 4" in constants,"different exact summary constants")
    limit=git(original,"show","HEAD:internal/limits/record.go")
    need(git(original,"hash-object","internal/limits/record.go").decode().strip()=="51f965e9503150fe31b04cb8e8e4d06fe6529fd1" and (original/"internal/limits/record.go").read_bytes()==limit,"different exact limits declaration")
    files={
    "go.mod":b"module treedb.dev\ngo 1.26.0\n",
    "main.go":GO_DRIVER.encode(),
    "engine/page/page.go":b"package page\nconst PageSize=4096\nconst PageTypeLeaf uint16=4\ntype ValuePtr struct{Offset uint64;Length uint32;FileID uint32}\nfunc IsValueLogFileID(id uint32)bool{return id&0x80000000!=0}\n",
    "internal/node/node.go":GO_NODE.encode(),
    "internal/crc/crc.go":b"package crc\nimport \"hash/crc32\"\nfunc Checksum(p []byte)uint32{return crc32.ChecksumIEEE(p)}\n",
    "internal/template/template.go":b"package template\nfunc IsEncodedPayload(p []byte)bool{return len(p)>=4&&p[0]=='T'&&p[1]=='M'&&p[2]==1&&p[3]&1!=0}\n",
    "internal/limits/record.go":limit,
    "internal/valuelog/roots.go":GO_WRITER.encode()+outer_constants+constants+prefix+rec+b"\n"+encoder+b"\n"+writer+b"\n"+record_size+b"\n",
    }
    for n,b in files.items():p=src/n;p.parent.mkdir(parents=True,exist_ok=True);put(p,b)
    for n in ("home","gopath","gocache","gomodcache","tmp"):(private/n).mkdir()
    env={"PATH":os.environ["PATH"],"HOME":str(private/"home"),"GOPATH":str(private/"gopath"),"GOCACHE":str(private/"gocache"),"GOMODCACHE":str(private/"gomodcache"),"TMPDIR":str(private/"tmp"),"GOTMPDIR":str(private/"tmp"),"GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOTELEMETRY":"off","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","LC_ALL":"C","TZ":"UTC"}
    keys=["GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOTOOLCHAIN","GOPROXY","GOSUMDB","GOWORK","GOENV"]
    want={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOENV":""}
    p,profile=record(stage,"go-profile",[go,"env","-json",*keys],src,env,120);need(p.returncode==0 and not p.stderr and json.loads(p.stdout)==want,"different pinned native SDK")
    p,listed=record(stage,"native-source-list",[go,"list","-deps","-json","-mod=readonly","."],src,env,120)
    need(p.returncode==0 and not p.stderr,"native pure source listing refused")
    listed_rows=list(ns["stream_json"](p.stdout));need(all(row.get("Standard") is True or row.get("ImportPath","").startswith("treedb.dev") for row in listed_rows),"unexpected nonstandard native dependency")
    actual={str(Path(row["Dir"])/n) for row in listed_rows if row.get("ImportPath","").startswith("treedb.dev") for n in row["GoFiles"]}
    need(actual=={str(src/n) for n in files if n.endswith(".go")},"different actual isolated native application sources")
    exe=private/"native";p,build=record(stage,"native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-gcflags=all=-d=variablemakethreshold=0","-o",exe,"."],src,env,600)
    need(p.returncode==0 and exe.is_file(),"actual isolated unchanged Go method+encoder compile refused")
    binary=pin(exe.read_bytes());run=observe(ns,stage,"native",exe,src,env,plan,expected)
    need(pin(exe.read_bytes())==binary and all((src/n).read_bytes()==b for n,b in files.items()),"different native source or binary after execution")
    return {"profile":profile,"source_list":listed,"build":build,"run":run,"binary":binary,"sources":{n:pin(b) for n,b in files.items()},"actual_native_once":True}
def observe(ns,stage,label,exe,cwd,env,plan,expected):
    p=subprocess.run([str(exe)],cwd=cwd,env=env,input=plan,capture_output=True,timeout=180,check=False)
    ns["put"](stage/(label+".stdout"),p.stdout);ns["put"](stage/(label+".stderr"),p.stderr)
    r={"status":p.returncode,"stdout":ns["pin"](p.stdout),"stderr":ns["pin"](p.stderr)}
    if p.returncode or p.stderr or p.stdout!=expected:
        index=next((i for i,(a,b) in enumerate(zip(p.stdout,expected)) if a!=b),min(len(p.stdout),len(expected)))
        print("FIRST_RUNTIME_DIFFERENCE",label,index,r,flush=True)
        raise ValueError("actual "+label+" differs independent in-memory model")
    return r
def rust(ns,stage,private,rustc,wa,ea,parser,plan,expected,after_both_builds):
    need=ns["need"];put=ns["put"];pin=ns["pin"];record=ns["record"]
    src=private/"rust";src.mkdir()
    shared=("go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs")
    need(all(wa[n]==ea[n] for n in shared),"different common Rust runtime assets")
    files={n:wa[n] for n in shared}
    files.update({n:ea[n] for n in ("root.rs","closure.rs","go_root_observation_abi.rs")})
    files.update({"encoder-types.rs":ea["go_memory_types.rs"],"writer-types.rs":wa["go_memory_types.rs"],"writer.rs":wa["writer.rs"],"go_root_cut_abi.rs":wa["go_root_cut_abi.rs"],"leaf_read.rs":parser})
    old=ns["RUST_DRIVER"]
    anchor="mod go_memory_types;";need(old.count(anchor)==1 and old.count("fn main(){")==1,"different exact historical adapter definitions")
    # Keep both generated type files byte-exact. The independently authenticated complete
    # Record declaration is shared by alias, not a copied header or unsafe layout cast.
    wrapper=("mod writer_types { include!(\"writer-types.rs\"); } "
             "mod encoder_types { include!(\"encoder-types.rs\"); } "
             "mod go_memory_types { pub use crate::writer_types::{Record_3,Record_14,Record_691}; "
             "pub use crate::encoder_types::{Record_6,Record_10,Record_11,Record_20,Record_21,Record_26,Record_27,Record_30,Record_31,Record_33,Record_34,Record_42,Record_43}; "
             "pub type Record_5 = Record_3; } "
             "mod go_root_cut_abi; mod writer;")
    files["main.rs"]=(old.split("fn main(){")[0].replace(anchor,wrapper)+RUST_TAIL).encode()
    for n,b in files.items():put(src/n,b)
    link=private/"linker";link.mkdir();tools={}
    for n in ("cc","ld","as","gcc","ar","nm","ranlib","strip","objcopy"):
        found=shutil.which(n)
        if found is None and n not in ("cc","ld","as"):continue
        need(found is not None,"missing actual linker");p=Path(found).resolve(strict=True);need(p.is_file() and os.access(p,os.X_OK),"different actual linker executable");(link/n).symlink_to(p);tools[n]=pin(p.read_bytes())
    need(shutil.which("go",path=str(link)) is None,"Go executable in Rust build/run PATH")
    for n in ("rust-home","rust-tmp"):(private/n).mkdir()
    env={"PATH":str(link),"HOME":str(private/"rust-home"),"TMPDIR":str(private/"rust-tmp"),"LC_ALL":"C","TZ":"UTC"}
    p,version=record(stage,"rust-version",[rustc,"--version","--verbose"],src,env,30)
    need(p.returncode==0 and not p.stderr and p.stdout.startswith(b"rustc 1.93.1 ") and b"host: x86_64-unknown-linux-gnu" in p.stdout,"different actual Rust SDK")
    profiles={};binaries={}
    for name,opt in (("debug","0"),("release","3")):
        work=private/name;work.mkdir();exe=work/"writer_trailer"
        p,build=record(stage,name+"-build",[rustc,"--edition=2021","--crate-name","writer_trailer","--emit=link,dep-info","--out-dir",work,"-C","opt-level="+opt,"-C","debuginfo="+("2" if name=="debug" else "0"),src/"main.rs"],src,env,300)
        need(p.returncode==0 and exe.is_file(),"actual generated Rust "+name+" method+encoder compile refused")
        dep=(work/"writer_trailer.d").read_bytes();found=[]
        for line in dep.decode().replace("\\\n"," ").splitlines():
            if not line.strip():continue
            target,sep,sources=line.partition(":");need(bool(sep),"different actual rustc dependency rule")
            if Path(target).resolve()==exe:
                tokens=sources.split();paths=[(src/Path(x)).absolute() for x in tokens]
                need(len(tokens)==len(set(tokens))==len(set(paths)) and all(x.resolve(strict=True)==x and x.is_file() and not x.is_symlink() for x in paths),"different canonical linked prerequisites");found.append({str(x) for x in paths})
        need(found==[{str(src/n) for n in files}],"different complete actual linked source roster")
        put(stage/(name+".d"),dep);binary=pin(exe.read_bytes());binaries[name]=exe
        profiles[name]={"build":build,"binary":binary,"dep_info":pin(dep),"actual_source_count":len(files)}
    # Both complete generated builds and their exact dependencies must exist before consuming the one native reference.
    need(all(pin(exe.read_bytes())==profiles[name]["binary"] for name,exe in binaries.items()) and {p.name for p in src.iterdir()}==set(files) and all((src/n).read_bytes()==b for n,b in files.items()),"different complete Rust preflight custody")
    after_both_builds()
    need(all(pin(exe.read_bytes())==profiles[name]["binary"] for name,exe in binaries.items()) and {p.name for p in src.iterdir()}==set(files) and all((src/n).read_bytes()==b for n,b in files.items()),"different Rust preflight custody after native")
    for name,exe in binaries.items():
        binary=profiles[name]["binary"];need(pin(exe.read_bytes())==binary,"different preflight Rust binary")
        profiles[name]["run"]=observe(ns,stage,name,exe,src,env,plan,expected)
        need(pin(exe.read_bytes())==binary and {p.name for p in src.iterdir()}==set(files) and all((src/n).read_bytes()==b for n,b in files.items()),"different generated Rust source/binary afterward")
    return {"toolchain":version,"linker_tools":tools,"go_free":True,"staged_sources":{n:pin(b) for n,b in files.items()},"profiles":profiles}
def main():
    ap=argparse.ArgumentParser()
    for n in ("repository","original-source","writer","composed","go","rustc","out"):ap.add_argument("--"+n,type=Path,required=True)
    a=ap.parse_args();stage=a.out;stage.mkdir();private=stage.with_name(stage.name+"-private");private.mkdir()
    result={"status":"ERROR","whole_writer_startup":False,"database_opened_or_written":False,"old_writer_replayed":False,"prior_page_reconstruction_replayed":False,"source_compiler_replayed":False,"crypto_exercised":False,"compact_decode_exercised":False}
    def need(ok,why):
        if not ok:raise ValueError(why)
    def pin(b):return {"bytes":len(b),"sha256":hashlib.sha256(b).hexdigest()}
    try:
        need(sys.platform=="linux" and os.uname().machine=="x86_64","different qualified host")
        old=a.repository/OLD
        need(pin(old.read_bytes())=={"bytes":28049,"sha256":"f8d2404e70e6e8f2dc421c1aa91bd16df195aeddee358e5762efa188a04bd102"},"different historical definitions-only support")
        ns=runpy.run_path(str(old),run_name="prior_encoder_definitions_only")
        git=ns["git"];need(git(a.original_source,"rev-parse","HEAD").decode().strip()==ORIGINAL and git(a.original_source,"status","--porcelain=v1","--untracked-files=all")==b"","different clean original source")
        ea,e=ns["source_assets"](a.repository,a.original_source)
        wa={n:ns["pinned"](a.repository/WREL/n,tuple(v)) for n,v in WPINS.items()};need(all(git(a.repository,"show","HEAD:"+WREL+"/"+n)==b for n,b in wa.items()),"different tracked writer source")
        w=json.loads(wa["writer-fragment.json"])
        need(w["status"]=="fragment_rendered" and w["schema"]=="go2rust-focused-root-cut-rust-fragment/v1" and len(w["cuts"])==4 and len(w["records"])==3 and not w["application_authority"] and not w["cut_implementation_authority"],"different bounded Writer fragment")
        need(w["rust_sha256"]==pin(wa["writer.rs"])["sha256"] and w["rust_types_sha256"]==pin(wa["go_memory_types.rs"])["sha256"] and w["cut_trait_sha256"]==pin(wa["go_root_cut_abi.rs"])["sha256"],"different generated Writer asset receipt")
        for cut in w["cuts"]:
            row=cut["declaration"];raw=git(a.original_source,"show","HEAD:"+row["go_file"])
            need(pin(raw)["sha256"]==row["go_sha256"] and pin(raw[row["go_start"]:row["go_end"]])["sha256"]==row["declaration_sha256"] and (a.original_source/row["go_file"]).read_bytes()==raw,"different exact Writer cut declaration")
        need([x["rust_name"] for x in w["cuts"]]==["cut_9","cut_12","cut_13","cut_21"] and w["cuts"][1]["declaration"]==e["root"],"different actual generated encoder cut declaration")
        wr=w["records"][0];er=e["records"][0]
        need(wr["disposition"]=="complete_checked_data_record" and wr["go_type"]==er["go_type"]=="treedb.dev/internal/valuelog.Record" and wr["rust_name"]=="Record_3" and er["rust_name"]=="Record_5" and [{k:v for k,v in x.items() if k!="disposition"} for x in wr["fields"]]==er["fields"],"different exact complete Record ABI bridge")
        parser=ns["pinned"](a.repository/ns["PARSER"],ns["PARSER_PIN"]);need(git(a.repository,"show","HEAD:"+ns["PARSER"])==parser,"different retained bounded parser")
        pages,trailers=ns["get_pages"](a.composed,a.writer);plan,expected,facts=model(ns,pages,trailers)
        result.update({"cases":facts,"plan":pin(plan),"expected_output":pin(expected),"actual_four_trailers":[pin(x) for x in trailers],"generated_writer_sources":{n:pin(b) for n,b in wa.items()},"generated_encoder_sources":{n:pin(b) for n,b in ea.items()},"scope":"one in-memory original Go Writer method and encoder body with explicit matched pure cut adapters, identical four retained expanded pages, nil cipher, caller-owned allow and limit, no actual disk/cache writer"})
        def once_native():result["native"]=native(ns,stage,private,a.original_source,a.go,plan,expected,w,e)
        result["rust"]=rust(ns,stage,private,a.rustc,wa,ea,parser,plan,expected,once_native)
        need(all((a.repository/WREL/n).read_bytes()==b for n,b in wa.items()) and all((a.repository/ns["REL"]/n).read_bytes()==b for n,b in ea.items()) and (a.repository/ns["PARSER"]).read_bytes()==parser and old.read_bytes()==git(a.repository,"show","HEAD:"+OLD) and git(a.original_source,"status","--porcelain=v1","--untracked-files=all")==b"","different immutable inputs after runtime")
        result["status"]="PASS"
    except Exception as ex:result["error"]=str(ex);raise
    finally:
        raw=(json.dumps(result,sort_keys=True,indent=2)+"\n").encode();(stage/"RESULT.json").write_bytes(raw)
        print("ORIGINAL_WRITER_TRAILER_PARITY "+json.dumps({"status":result["status"],"result":pin(raw),"cases":len(result.get("cases",[])),"expected_output":result.get("expected_output"),"actual_four_trailers":result.get("actual_four_trailers"),"native":result.get("native",{}).get("run"),"rust":{k:v["run"] for k,v in result.get("rust",{}).get("profiles",{}).items()},"error":result.get("error")},sort_keys=True))
if __name__=="__main__":main()
