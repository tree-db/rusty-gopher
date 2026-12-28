#!/usr/bin/env python3
"""Fresh isolated actual TreeDB encoder vs exact retained generated Rust root/closure; no prior writer/page reconstruction/source compiler replay."""
import argparse,hashlib,io,json,os,shutil,struct,subprocess,sys,zipfile,zlib
from pathlib import Path
PINS={"closure.rs":[3193,"7dbe4036e4821507ec0526acebaca81a2a02dac190e3eef8dd7f6fda6028e400"],"encoder-fragment.json":[295890,"64f1c995a3844f533631902f057746bb9543b9e7852e7fa6c3fb380769d07142"],"go_callable.rs":[4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"],"go_fmt_scalar.rs":[77657,"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"],"go_interface.rs":[21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"],"go_interface_std.rs":[27581,"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"],"go_memory.rs":[29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"],"go_memory_types.rs":[4624,"e99d615b6bde3ee6474c4d78d94e33fb33065c6057604a40989eb24db4c30188"],"go_root_observation_abi.rs":[1075,"7fd59b0feee8367a6a66d5979beaaa671f065502042da540823da372d61be9cb"],"root.rs":[42787,"e89f7ca647a077f8c334fae5d1df145b624c6e971f20f73fecd2e30e67b3b370"]}
GO_WRAPPER="package valuelog\nfunc RustyGopherEncoderFixture(dst []byte, records []Record)([]byte,bool){return encodeLeafValuePtrSummaryTo(dst,records)}\n"
GO_DRIVER="package main\nimport(\"bufio\";\"encoding/hex\";\"fmt\";\"os\";\"strconv\";\"strings\";\"treedb.dev/internal/valuelog\")\nfunc must(err error){if err!=nil{panic(err)}}\nfunc num(v string)int{x,e:=strconv.Atoi(v);must(e);return x}\nfunc snap(x []byte)string{n:=0;if x==nil{n=1};return fmt.Sprintf(\"%d:%d:%d:%x\",n,len(x),cap(x),x)}\nfunc main(){\n f,e:=os.Open(os.Args[1]);must(e);defer f.Close()\n var pages [][]byte\n scanner:=bufio.NewScanner(f);for scanner.Scan(){p:=strings.Split(scanner.Text(),\"\\t\");if p[0]==\"page\"{if len(p)!=2{panic(\"page row\")};raw,e:=hex.DecodeString(p[1]);must(e);pages=append(pages,raw);continue}\n if p[0]!=\"case\"||len(p)!=10{panic(\"case row\")};size,start,length:=num(p[3]),num(p[4]),num(p[5])\n var arena,dst []byte\n if size>=0{arena=make([]byte,size);for i:=range arena{arena[i]=byte((i*37+11)%251)};dst=arena[start:start+length]}\n var records []valuelog.Record\n if p[2]!=\"nil\"{records=make([]valuelog.Record,0);if p[2]!=\"empty\"{for i,id:=range strings.Split(p[2],\",\"){records=append(records,valuelog.Record{RID:uint64(i),Value:pages[num(id)]})}}}\n out,ok:=valuelog.RustyGopherEncoderFixture(dst,records);if ok!=(p[8]==\"1\")||cap(out)!=num(p[9]){panic(\"native case oracle\")}\n initial,afterCall:=snap(out),snap(arena)\n if arena!=nil&&start<len(arena){arena[start]=201}\n afterOld:=snap(out);if len(out)>1{out[1]=202}\n yes:=0;if ok{yes=1};fmt.Printf(\"%s|%d|%s|%s|%s|%s|%s\\n\",p[1],yes,initial,afterCall,afterOld,snap(out),snap(arena))\n };must(scanner.Err())\n}\n"
RUST_DRIVER="#![allow(dead_code,unused_assignments,unused_mut,non_snake_case,non_camel_case_types,unused_variables)]\nmod go_memory; mod go_callable; mod go_interface; mod go_interface_std; mod go_fmt_scalar; mod go_memory_types; mod go_root_observation_abi;\nmod ir_pkg_1_g_valuelog {include!(\"root.rs\");include!(\"closure.rs\");}\nmod vlog_read {#[derive(Clone,Copy,Debug)]pub(crate) struct ReadPtr{pub offset:u64,pub length:u32,pub file_id:u32}}\nmod leaf_read;\nuse go_memory::{Slice,Ptr};use go_memory_types::{Record_5,Record_10,Record_26};use go_interface::InterfaceValue;use go_callable::Func;use go_root_observation_abi::RootCuts;\nuse std::cell::Cell;\nthread_local!{static VISITS:Cell<u64>=const{Cell::new(0)};static CALLS:Cell<u64>=const{Cell::new(0)};}\nstruct Cut;\nimpl RootCuts for Cut {\n fn cut_g_IsValueLogFileID_07ed25fb6190342a(id:u32)->bool{id&0x80000000!=0}\n fn cut_g_Checksum_cc3471f5aee664c0(x:Slice<u8>)->u32{let mut c=!0u32;for b in x.to_vec(){c^=u32::from(b);for _ in 0..8{c=if c&1!=0{(c>>1)^0xedb88320}else{c>>1};}}!c}\n fn cut_g_NewNodeView_4d4cb74db4a0379e(x:Slice<u8>)->Record_26{let b=x.to_vec();assert_eq!(b.len(),4096);Record_26{f_0_g_data:x,f_1_g_count:u16::from_le_bytes(b[14..16].try_into().unwrap()),f_2_g_ptype:u16::from_le_bytes(b[12..14].try_into().unwrap())&0x003f,..Default::default()}}\n fn cut_g_IsEncodedPayload_7dcff9bb18a4425d(x:Slice<u8>)->bool{let b=x.to_vec();b.len()>=4&&b[0]==b'T'&&b[1]==b'M'&&b[2]==1&&b[3]&1!=0}\n fn cut_g_HasCompactLeafLogPayload_af2b0eb2cabcf8d0(x:Slice<u8>)->bool{let b=x.to_vec();b.len()>=12&&b.starts_with(&[0x8a,b'L',b'F',b'P',b'G',1,0x91,0x3c])}\n fn cut_g_decodeCompactLeafLogPayloadTo_e3812f8ae2319575(_:Slice<u8>,_:Slice<u8>)->(Slice<u8>,bool,bool,InterfaceValue){panic!(\"compact leaf cut not authorized\")}\n fn cut_g_ForEachLeafValuePtr_3b7016c9cf000472(ptr:Ptr<Record_26>,cb:Func<(Record_10,),InterfaceValue>)->InterfaceValue{\n   CALLS.with(|n|n.set(n.get()+1));\n   let node=ptr.deref_place().load();let bytes=node.f_0_g_data.to_vec();\n   let (header,rows)=leaf_read::decode_leaf(&bytes,true,4096).expect(\"caller-owned bounded expanded leaf decoder\");\n   assert_eq!(header.count,node.f_1_g_count);\n   for row in rows {if let leaf_read::LeafValue::Pointer(p)=row.value {\n      VISITS.with(|n|n.set(n.get()+1));\n      let err=cb.call_or((Record_10{f_0_g_Offset:p.offset,f_1_g_Length:p.length,f_2_g_FileID:p.file_id},),go_callable::nil_call);\n      if !err.is_nil(){return err}\n   }}InterfaceValue::nil()\n }\n fn cut_g_Type_218d296b886d1090(ptr:Ptr<Record_26>)->u16{ptr.deref_place().load().f_2_g_ptype}\n}\nfn decode(s:&str)->Vec<u8>{assert_eq!(s.len()%2,0);(0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect()}\nfn hex(x:&Slice<u8>)->String{x.to_vec().iter().map(|b|format!(\"{:02x}\",b)).collect()}\nfn snap(x:&Slice<u8>)->String{format!(\"{}:{}:{}:{}\",u8::from(x.is_nil()),x.len(),x.cap(),hex(x))}\nfn main(){\n let path=std::env::args().nth(1).expect(\"plan\");let text=std::fs::read_to_string(path).unwrap();\n let mut pages:Vec<Slice<u8>>=Vec::new();\n for line in text.lines(){let p:Vec<_>=line.split('\\t').collect();if p[0]==\"page\"{assert_eq!(p.len(),2);pages.push(Slice::literal(decode(p[1])));continue}\n   assert_eq!(p[0],\"case\");assert_eq!(p.len(),10);\n   let start:i64=p[4].parse().unwrap();let length:i64=p[5].parse().unwrap();let size:i64=p[3].parse().unwrap();\n   let arena=if p[3]==\"-1\"{Slice::default()}else{Slice::literal((0..size).map(|i|((i*37+11)%251)as u8).collect())};\n   let dst=if arena.is_nil(){Slice::default()}else{arena.view(Some(start),Some(start+length),None)};\n   let recs:Slice<Record_5>=if p[2]==\"nil\"{Slice::default()}else{let ids:Vec<Record_5>=if p[2]==\"empty\"{vec![]}else{p[2].split(',').enumerate().map(|(i,id)|Record_5{f_0_g_RID:i as u64,f_1_g_Value:pages[id.parse::<usize>().unwrap()].clone()}).collect()};Slice::literal(ids)};\n   CALLS.with(|x|x.set(0));VISITS.with(|x|x.set(0));\n   let (out,ok)=ir_pkg_1_g_valuelog::s_1_g_encodeLeafValuePtrSummaryTo::<Cut>(dst.clone(),recs);\n   assert_eq!(CALLS.with(|x|x.get()),p[6].parse::<u64>().unwrap());assert_eq!(VISITS.with(|x|x.get()),p[7].parse::<u64>().unwrap());\n   assert_eq!(ok,p[8]==\"1\");assert_eq!(out.cap(),p[9].parse::<i64>().unwrap());\n   let initial=snap(&out);let after_call=snap(&arena);\n   if !arena.is_nil()&&start<arena.len(){arena.set(start,201)}\n   let after_old=snap(&out);if out.len()>1{out.set(1,202)}\n   println!(\"{}|{}|{}|{}|{}|{}|{}\",p[1],u8::from(ok),initial,after_call,after_old,snap(&out),snap(&arena));\n }\n}\n"
def sha(v):return hashlib.sha256(v).hexdigest()
def need(ok,why):
    if not ok:raise ValueError(why)
def pin(v):return {"bytes":len(v),"sha256":sha(v)}
def pinned(path, expected):
    need(path.is_file() and not path.is_symlink() and path.resolve()==path,"different physical input")
    v=path.read_bytes();need((len(v),sha(v))==expected,"different exact retained bytes");return v
def member(z,name,expected):
    rows=[x for x in z.infolist() if x.filename==name]
    need(len(rows)==1 and not rows[0].is_dir() and rows[0].file_size==expected[0],"different exact ZIP member")
    v=z.read(rows[0]);need((len(v),sha(v))==expected,"different exact ZIP member digest");return v
def u16(b,p):return int.from_bytes(b[p:p+2],"little")
def u32(b,p):return int.from_bytes(b[p:p+4],"little")
def crcpage(b):return zlib.crc32(b[:8]+bytes(4)+b[12:])
def fixcrc(b):
    b[8:12]=struct.pack("<I",crcpage(b));return bytes(b)
def get_pages(composed,writer):
    expected_headers=[(0,160,0x2deab519),(3590,160,0x7b1bf428),(6668,159,0x56970588),(9727,118,0xc047c327)]
    with zipfile.ZipFile(io.BytesIO(pinned(composed,(219607,"63621216c3124c04dc7be236c19da230637e836d4bb4dd1af83790075ceb8334")))) as z:
        prev=(677720,"2f20e2a0353779710df7dfd890e0194ef31f953f01f9077719551495008187be")
        d=member(z,"debug-actual-owned-vlog-read.stdout",prev)
        need(d==member(z,"release-actual-owned-vlog-read.stdout",prev),"different prior debug/release")
        result=json.loads(z.read("RESULT.json"));need(result["status"]=="PASS" and result["native_execution"] is False and result["full_public_reader"] is False,"different retained actual composed scope")
    by={b"1":{},b"0":{}}
    for row in d.splitlines():
        mode,kind,off,h=row.split(b"\t")
        if kind==b"leaf":
            need(int(off) not in by[mode],"duplicate leaf");by[mode][int(off)]=bytes.fromhex(h.decode())
    need(by[b"1"]==by[b"0"] and list(by[b"1"])==[a[0] for a in expected_headers],"different actual retained expanded pages")
    pages=[]
    for off,n,crc in expected_headers:
        p=by[b"1"][off];need(len(p)==4096 and p[:8]==bytes(8) and u16(p,12)==0xf044 and u16(p,14)==n and u32(p,8)==crc==crcpage(p),"different original expanded leaf header/CRC");pages.append(p)
    with zipfile.ZipFile(io.BytesIO(pinned(writer,(23347868,"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")))) as z:
        member(z,"FROZEN-ORIGINAL-597.json",(3291,"c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005"))
        leaf=member(z,"database/leaf_vlog/value-l255-000001.log",(12049,"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4"))
    trailers=[]
    for ix,(off,_,_) in enumerate(expected_headers):
        end=off+20+u32(leaf,off+16);body=leaf[off+20:end]
        need(end==(expected_headers[ix+1][0] if ix<3 else len(leaf)) and zlib.crc32(leaf[off+4:end])==u32(leaf,off) and leaf[off+4:off+6]==b"\x01\x01" and body[:4]==b"\x01\x05\x01\x05" and body[4:12]==bytes(8),"different original grouped outer frame")
        width=u32(body,len(body)-4);need(width==[1121,1135,1121,855][ix],"different original summary width")
        env=body[-4-width:-4];need(zlib.crc32(env[:-4])==u32(env,len(env)-4),"different original summary CRC")
        trailers.append(env)
    return pages,trailers
def pointers(p):
    need(len(p)==4096 and u16(p,12)==0xf044 and u32(p,8)==crcpage(p),"different bounded model page")
    n=u16(p,14);vd=16+2*n;fd=vd+2*n;pd=fd+n;rd=pd+2*n;end=rd+8*n
    if n==0:return []
    kb=u16(p,16);need(end<=kb<=4096,"bad bounded original directory")
    ret=[];previous=b""
    for i in range(n):
        k0=u16(p,16+2*i);k1=u16(p,16+2*(i+1)) if i+1<n else 4096
        prefix=u16(p,pd+2*i);need(kb<=k0<=k1<=4096 and prefix<=len(previous) and (i%16!=0 or prefix==0),"different key prefix directory")
        k=previous[:prefix]+p[k0:k1];need(not i or previous<k,"different key order");previous=k
        v0=u16(p,vd+2*i);v1=u16(p,vd+2*(i+1)) if i+1<n else kb
        need(end<=v0<=v1<=kb,"different value directory")
        if p[fd+i]&2:continue
        if p[fd+i]&1:
            need(v1-v0==12,"different actual packed ptr")
            ret.append((u32(p,v0),u32(p,v0+4),u32(p,v0+8),v0,fd+i))
    return ret
def envelope(entries):
    ids=sorted({x[2] for _,xs in entries for x in xs});need(len(ids)>0,"empty summary")
    b=bytearray(struct.pack("<BBH",1,len(entries),len(ids)))
    for fid in ids:b+=struct.pack("<I",fid)
    for sub,xs in entries:
        b+=struct.pack("<BH",sub,len(xs))
        for off,length,fid,*_ in xs:b+=struct.pack("<HQI",ids.index(fid),off,length)
    b+=struct.pack("<I",zlib.crc32(b));return bytes(b)
def case_result(records):
    if not records or len(records)>255:return None,0,0
    entries=[];calls=visits=0
    for i,p in enumerate(records):
        if (len(p)>=4 and p[:3]==b"TM\x01" and p[3]&1) or len(p)!=4096 or u16(p,12)&0x3f!=4:return None,calls,visits
        xs=pointers(p);calls+=1;visits+=len(xs)
        xs=[x for x in xs if x[2]&0x80000000]
        if xs:entries.append((i,xs))
    return (envelope(entries) if entries else None),calls,visits
def model_plan(pages,trailers):
    actual=[pointers(x) for x in pages];need([len(x) for x in actual]==[79,80,79,60],"different actual physical pointer counts")
    need(all(x[2]==0x80000001 for xs in actual for x in xs),"different actual packed value-log file ID")
    need([envelope([(0,x)]) for x in actual]==trailers,"independent actual stored summary bytes differ from archived trailer")
    inline=bytearray(pages[0]);forflags=pointers(inline)
    for *_,flag in forflags:inline[flag]&=~1
    pages.append(fixcrc(inline));need(not pointers(pages[-1]),"different all-inline control")
    mixed=bytearray(pages[1]);ids=[0xffffffff,0x1234,0x80000020,0x80000000,0x80000020]
    for ix,(_,_,_,off,_) in enumerate(pointers(mixed)):mixed[off+8:off+12]=struct.pack("<I",ids[ix%len(ids)])
    pages.append(fixcrc(mixed))
    badtype=bytearray(pages[0]);badtype[12:14]=struct.pack("<H",0xf043);pages.append(fixcrc(badtype))
    pages.extend([b"TM\x01\x01",bytes(17),b""])
    cases=[("authentic_0","0",-1,0,0),("authentic_1","1",1200,3,5),("authentic_2","2",1123,2,0),("authentic_3","3",800,4,3),
        ("grouped_four","0,1,2,3",5000,7,17),("omitted_subindex","4,0,4,3",2048,1,19),("file_sort_filter","5,0,5",0,0,0),
        ("all_inline","4",20,2,3),("nil_records","nil",-1,0,0),("empty_records","empty",20,0,5),("wrong_type","6",20,1,1),
        ("late_wrong_type","0,6",25,4,4),("templ_payload","7",20,1,1),("short_payload","8",20,1,1),("empty_payload","9",0,0,0),
        ("over_max_k",",".join(["4"]*256),25,3,7)]
    plan=["page\t"+p.hex() for p in pages];rows=[];facts=[]
    def snap(v,n,cap):return f"{int(v is None)}:{n}:{cap}:"+("" if v is None else bytes(v[:n]).hex())
    for label,source,size,start,l in cases:
        records=[] if source in ("nil","empty") else [pages[int(i)] for i in source.split(",")]
        out,calls,visits=case_result(records);ok=out is not None
        arena=None if size<0 else bytearray((i*37+11)%251 for i in range(size))
        available=max(0,size-start);n=len(out) if ok else 0;cap=available if ok and available>=n else n
        reuse=ok and available>=n
        if reuse:arena[start:start+n]=out
        own=None if not ok else (None if reuse else bytearray(out))
        def outbytes():return None if not ok else (arena[start:start+n] if reuse else own)
        def area():return snap(arena,0 if arena is None else size,0 if arena is None else size)
        initial=snap(outbytes(),n,cap);aftercall=area()
        if arena is not None and start<size:arena[start]=201
        afterold=snap(outbytes(),n,cap)
        if n>1:
            if reuse:arena[start+1]=202
            else:own[1]=202
        rows.append("|".join((label,str(int(ok)),initial,aftercall,afterold,snap(outbytes(),n,cap),area())))
        plan.append("\t".join(map(str,("case",label,source,size,start,l,calls,visits,int(ok),cap))))
        facts.append({"case":label,"ok":ok,"caller_cut_calls":calls,"caller_pointer_visits":visits,"out":None if not ok else pin(out),"cap":cap,"aliases_old_dst":reuse})
    return ("\n".join(plan)+"\n").encode(),("\n".join(rows)+"\n").encode(),facts
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
REL="docs/evidence/treedb-valuelog-summary-encoder-2026-12-28"
PARSER="testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs"
PARSER_PIN=(8148,"9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120")
def put(path,data):
    with path.open("xb") as out:out.write(data)
def git(repo,*args):
    p=subprocess.run(["git","--no-replace-objects","-C",str(repo),*args],capture_output=True,check=False)
    need(p.returncode==0 and not p.stderr,"different exact Git custody command");return p.stdout
def record(stage,label,args,cwd,env,timeout):
    p=subprocess.run([str(x) for x in args],cwd=cwd,env=env,capture_output=True,timeout=timeout,check=False)
    put(stage/(label+".stdout"),p.stdout);put(stage/(label+".stderr"),p.stderr)
    return p,{"status":p.returncode,"stdout":pin(p.stdout),"stderr":pin(p.stderr)}
def source_assets(repo,original):
    assets={}
    for n,expected in PINS.items():
        p=repo/REL/n;raw=pinned(p,tuple(expected));need(git(repo,"show","HEAD:"+REL+"/"+n)==raw,"different tracked public generated source");assets[n]=raw
    m=json.loads(assets["encoder-fragment.json"])
    need(m["schema"]=="go2rust-focused-broad-callback-fragment/v1","different exact fragment schema")
    need(len(m["cuts"])==8 and len(m["records"])==14 and m["heap_profile"]=="go1.26.3-linux-amd64-v1-heap" and not any(m[k] for k in ("application_authority","startup_authority","provider_authority","execution_authority","cut_implementation_authority")),"different bounded generated authority")
    for row in [m["root"],*[c["declaration"] for c in m["cuts"]]]:
        path=row["go_file"];raw=git(original,"show","HEAD:"+path)
        need(sha(raw)==row["go_sha256"] and sha(raw[row["go_start"]:row["go_end"]])==row["declaration_sha256"] and (original/path).read_bytes()==raw,"different actual original root or explicit cut declaration")
    for manifest,name in (("root","root.rs"),("closure","closure.rs"),("types","go_memory_types.rs"),("trait","go_root_observation_abi.rs")):
        need(m[manifest+"_rust"].encode()==assets[name] and m[manifest+"_sha256"]==sha(assets[name]),"different exact embedded emitted component "+name)
    return assets,m
def stream_json(v):
    dec=json.JSONDecoder();s=v.decode();i=0
    while i<len(s):
        while i<len(s) and s[i].isspace():i+=1
        if i==len(s):break
        x,i=dec.raw_decode(s,i);yield x
def run_native(stage,private,original,go,plan,expected):
    need(git(original,"rev-parse","HEAD").decode().strip()==ORIGINAL and git(original,"status","--porcelain=v1","--untracked-files=all")==b"","different clean original checkout")
    initial={n:git(original,"show","HEAD:"+n) for n in ("go.mod","go.sum")}
    for n,b in initial.items():need((original/n).read_bytes()==b,"different pinned original dependency inputs")
    for n in ("home","gopath","gocache","gomodcache","tmp"): (private/n).mkdir()
    env={"PATH":os.environ["PATH"],"HOME":str(private/"home"),"GOPATH":str(private/"gopath"),"GOCACHE":str(private/"gocache"),"GOMODCACHE":str(private/"gomodcache"),"TMPDIR":str(private/"tmp"),"GOTMPDIR":str(private/"tmp"),"GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOTELEMETRY":"off","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","LC_ALL":"C","TZ":"UTC"}
    keys=["GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOTOOLCHAIN","GOPROXY","GOSUMDB","GOWORK","GOENV"]
    want={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOENV":""}
    p,profile=record(stage,"go-profile",[go,"env","-json",*keys],original,env,120)
    need(p.returncode==0 and not p.stderr and json.loads(p.stdout)==want,"different exact native profile")
    setup=dict(env,GOPROXY="https://proxy.golang.org",GOSUMDB="sum.golang.org")
    p,cache=record(stage,"cache",[go,"mod","download","-json"],original,setup,900);need(p.returncode==0,"different pinned native module acquisition")
    pinned_sums={tuple(l.split()) for l in initial["go.sum"].decode().splitlines()};count=0
    for row in stream_json(p.stdout):
        path,v=row.get("Path"),row.get("Version");need(isinstance(path,str) and isinstance(v,str) and not row.get("Error"),"different actual dependency receipt")
        for f,k,version in (("Zip","Sum",v),("GoMod","GoModSum",v+"/go.mod")):
            d=row.get(k)
            if row.get(f) or d:need(isinstance(d,str) and (path,version,d) in pinned_sums,"native actual module receipt absent original go.sum")
        count+=1
    need(count>0 and all((original/n).read_bytes()==b for n,b in initial.items()),"different original module bytes after acquisition")
    wrapper=original/"internal/valuelog/rg_encoder_fixture.go";cmd=original/"cmd/rg-encoder-fixture";cmd.mkdir()
    driver=cmd/"main.go";put(wrapper,GO_WRAPPER.encode());put(driver,GO_DRIVER.encode())
    roster=b"?? cmd/rg-encoder-fixture/main.go\n?? internal/valuelog/rg_encoder_fixture.go\n"
    def custody():
        need(git(original,"status","--porcelain=v1","--untracked-files=all")==roster and git(original,"diff","--exit-code")==b"" and git(original,"diff","--cached","--exit-code")==b"" and wrapper.read_bytes()==GO_WRAPPER.encode() and driver.read_bytes()==GO_DRIVER.encode(),"different native isolated source ownership")
    custody();exe=private/"native"
    p,build=record(stage,"native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-gcflags=all=-d=variablemakethreshold=0","-o",exe,"./cmd/rg-encoder-fixture"],original,env,1200)
    need(p.returncode==0 and exe.is_file(),"actual isolated original encoder native build refused");custody();binary=pin(exe.read_bytes())
    p,native=record(stage,"native",[exe,plan],private,env,180)
    need(p.returncode==0 and not p.stderr and p.stdout==expected,"actual original native encoder differs independent model")
    custody();need(pin(exe.read_bytes())==binary,"different actual native binary after execution")
    return {"profile":profile,"cache_modules":count,"cache":cache,"build":build,"run":native,"binary":binary,"original_declaration_unmodified":True,"one_actual_native_run":True}
def run_rust(stage,private,rustc,assets,parser,plan,expected):
    src=private/"rust";src.mkdir();expected_sources={}
    for n,b in assets.items():
        if n.endswith(".rs"):expected_sources[n]=b
    expected_sources["leaf_read.rs"]=parser;expected_sources["main.rs"]=RUST_DRIVER.encode()
    for n,b in expected_sources.items():put(src/n,b)
    link=private/"linker";link.mkdir()
    tools={}
    for n in ("cc","ld","as","gcc","ar","nm","ranlib","strip","objcopy"):
        found=shutil.which(n)
        if found is None and n not in ("cc","ld","as"):continue
        need(found is not None,"missing actual linker")
        path=Path(found).resolve(strict=True);need(path.is_file() and os.access(path,os.X_OK),"different actual linker executable");(link/n).symlink_to(path);tools[n]=pin(path.read_bytes())
    need(shutil.which("go",path=str(link)) is None,"Go executable in Rust build/run PATH")
    for n in ("rust-home","rust-tmp"): (private/n).mkdir()
    env={"PATH":str(link),"HOME":str(private/"rust-home"),"TMPDIR":str(private/"rust-tmp"),"LC_ALL":"C","TZ":"UTC"}
    p,version=record(stage,"rust-version",[rustc,"--version","--verbose"],src,env,30)
    need(p.returncode==0 and not p.stderr and p.stdout.startswith(b"rustc 1.93.1 ") and b"host: x86_64-unknown-linux-gnu" in p.stdout,"different exact direct rustc")
    results={}
    for name,opt in (("debug","0"),("release","3")):
        work=private/name;work.mkdir();exe=work/"encoder"
        p,build=record(stage,name+"-build",[rustc,"--edition=2021","--crate-name","encoder","--emit=link,dep-info","--out-dir",work,"-C","opt-level="+opt,"-C","debuginfo="+("2" if name=="debug" else "0"),src/"main.rs"],src,env,300)
        need(p.returncode==0 and exe.is_file(),"actual generated Rust encoder "+name+" compile refused")
        dep=work/"encoder.d";raw=dep.read_bytes()
        # The primary actual dependency rule for the linked executable must
        # name exactly every staged Rust source, not the public manifest.
        rules=[l for l in raw.decode().replace("\\\n"," ").splitlines() if l.strip()]
        found=[]
        for line in rules:
            target,sep,sources=line.partition(":")
            need(bool(sep),"different actual rustc dependency rule")
            if Path(target).resolve()==exe:
                tokens=sources.split();paths=[(src/Path(x)).absolute() for x in tokens]
                need(len(tokens)==len(set(tokens)) and len(paths)==len(set(paths)) and all(x.is_absolute() and x.resolve(strict=True)==x and x.is_file() and not x.is_symlink() for x in paths),"different canonical actual linked prerequisites")
                found.append({str(x) for x in paths})
        want={str(src/n) for n in expected_sources}
        need(len(found)==1 and found[0]==want,"different exact actually linked Rust source dependencies")
        put(stage/(name+".d"),raw);binary=pin(exe.read_bytes())
        p,run=record(stage,name,[exe,plan],src,env,180);need(p.returncode==0 and not p.stderr and p.stdout==expected,"actual generated Rust encoder "+name+" differs independent model")
        need(pin(exe.read_bytes())==binary and {p.name for p in src.iterdir()}==set(expected_sources) and all((src/n).read_bytes()==b for n,b in expected_sources.items()),"different generated source/binary after execution")
        results[name]={"build":build,"run":run,"binary":binary,"dep_info":pin(raw),"actual_source_count":len(want)}
    return {"toolchain":version,"linker_tools":tools,"go_free":True,"staged_sources":{n:pin(b) for n,b in expected_sources.items()},"profiles":results}
def main():
    ap=argparse.ArgumentParser()
    for n in ("repository","original-source","writer","composed","go","rustc","out"):ap.add_argument("--"+n,type=Path,required=True)
    a=ap.parse_args();stage=a.out;need(not stage.exists() and stage.parent.resolve()==stage.parent,"different new evidence path");stage.mkdir()
    private=stage.with_name(stage.name+"-private");private.mkdir()
    result={"status":"ERROR","source_compiler_replayed":False,"writer_replayed":False,"prior_page_reconstruction_replayed":False,"original_application_executed":False,"compact_decode_exercised":False}
    try:
        need(sys.platform=="linux" and os.uname().machine=="x86_64","different qualified host")
        assets,m=source_assets(a.repository,a.original_source);parser=pinned(a.repository/PARSER,PARSER_PIN)
        need(git(a.repository,"show","HEAD:"+PARSER)==parser,"different prior actual bounded leaf decoder")
        pages,trailers=get_pages(a.composed,a.writer)
        plan,expected,facts=model_plan(pages,trailers)
        plan_path=private/"plan.tsv";put(plan_path,plan)
        result.update({"generated_sources":{n:pin(b) for n,b in assets.items()},"actual_four_trailers":[pin(x) for x in trailers],"cases":facts,"plan":pin(plan),"expected_output":pin(expected),"compiled_cut_scope":"expanded 0xf044 original leaf pages, portable IEEE checksum, direct source-derived checked adapters; compact decode fail-closed unexercised"})
        result["native"]=run_native(stage,private,a.original_source,a.go,plan_path,expected)
        result["rust"]=run_rust(stage,private,a.rustc,assets,parser,plan_path,expected)
        need(plan_path.read_bytes()==plan and all((a.repository/REL/n).read_bytes()==b for n,b in assets.items()),"different actual input after runtime")
        result["status"]="PASS"
    except Exception as err:
        result["error"]=str(err);raise
    finally:
        raw=(json.dumps(result,sort_keys=True,indent=2)+"\n").encode();put(stage/"RESULT.json",raw)
        print("ORIGINAL_ENCODER_PARITY "+json.dumps({"status":result["status"],"result":pin(raw),"cases":len(result.get("cases",[])),"expected_output":result.get("expected_output"),"actual_four_trailers":result.get("actual_four_trailers"),"native":result.get("native",{}).get("run"),"rust":{k:v["run"] for k,v in result.get("rust",{}).get("profiles",{}).items()},"error":result.get("error")},sort_keys=True))
if __name__=="__main__":main()
