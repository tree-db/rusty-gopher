#!/usr/bin/env python3
"""Fresh actual in-memory composed Writer, generated eligibility/lexical and size helpers.
No historical native/compiler/page reconstruction replay or persistent Writer/DB/crypto.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
BASE="scripts/verify/qualify-treedb-valuelog-writer-trailer-generated-size-cut-runtime.py"
BASE_BLOB="eb6de25de32c82f7e24f1377613b5681f0789fcb"
META="scripts/verify/qualify-treedb-valuelog-writer-compact-eligibility-method-runtime.py"
META_BLOB="a38265c3d06f4658e28c6a95d89e11ead94feef8"
META_PROOF="docs/evidence/treedb-valuelog-writer-compact-eligibility-method-2026-12-28/RUNTIME_PROVENANCE.json"
META_PROOF_SHA="b681ef3586194a64ddf483d7660df2dbc2428eaca936fe08c123ad99279d62f4"
OLD_DRIVER={"bytes":6469,"sha256":"dd55b5b631654d47f95d5f0f1c2b171f65af4b7ca2a60adbafdebee196f04b95"}
def pin(b):return {"bytes":len(b),"sha256":hashlib.sha256(b).hexdigest()}
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def need(ok,why):
 if not ok:raise ValueError(why)
def physical(path):
 need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different canonical retained input file")
 return path.read_bytes()
def put(path,data):
 need(not path.exists() and not path.is_symlink(),"different fresh proof output")
 with path.open("xb") as f:f.write(data)
def git(repo,*args):
 p=subprocess.run(["git","--no-replace-objects","-C",str(repo),*args],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=30)
 need(p.returncode==0 and not p.stderr,"different authenticated Git object")
 return p.stdout
def tracked(repo,path):
 data=physical(repo/path);need(git(repo,"show","HEAD:"+path)==data,"different actual tracked input")
 return data
def defs(repo,path,blob=None,sha=None):
 b=tracked(repo,path);need((blob is None or git_blob(b)==blob) and (sha is None or pin(b)["sha256"]==sha),"different exact prior definitions only")
 d={"__file__":str(repo/path),"__name__":"immutable_prior_definitions"}
 exec(compile(b,str(repo/path),"exec"),d,d);return d
def clean(source):
 need(git(source,"rev-parse","HEAD").decode().strip()==ORIGINAL and
      git(source,"status","--porcelain=v1","--untracked-files=all")==b"","different clean exact original source")


def metadata_source(repo,source,w):
 proof=tracked(repo,META_PROOF);need(pin(proof)["sha256"]==META_PROOF_SHA,"different actual qualified method runtime provenance")
 p=json.loads(proof)
 need(p["actual"]["status"]=="PASS" and p["actual"]["rows"]==160 and p["actual"]["native_once"] is True and p["actual"]["rust_go_free"] is True and p["actual"]["artifact"]["id"]==18064323695 and
      all(row["status"]==0 and row["stdout"]=={"bytes":4458,"sha256":"97720f57ae83f86695a69a303095f44dd6165838a017ff05204a3d478114a4c5"} and row["stderr"]==pin(b"") for row in p["actual"]["streams"].values()),
      "different prior actual original metadata runtime scope")
 raw=tracked(repo,META);need(git_blob(raw)==META_BLOB,"different exact prior method runtime definitions")
 old=b'set(METHOD_PINS)|{"SOURCE_PROVENANCE.json"}'
 new=b'set(METHOD_PINS)|{"SOURCE_PROVENANCE.json","RUNTIME_PROVENANCE.json"}'
 need(raw.count(old)==1,"different exact prior durable source roster definition")
 md={"__file__":str(repo/META),"__name__":"immutable_prior_metadata_definitions"}
 exec(compile(raw.replace(old,new,1),str(repo/META),"exec"),md,md)
 lp,assets,originals,selected,adapter=md["custody"](repo,source)
 lexical,lc=md["source_controls"](repo,lp,assets)
 mp,ma=md["method_custody"](repo,source,assets,originals,selected)
 method,mc=md["method_source_controls"](repo,source,mp,ma,selected)
 cut=w["cuts"][0]
 need(cut["rust_name"]=="cut_9" and cut["instance"]==2 and cut["symbol"]==9 and cut["calls"]==1 and cut["params"]==[] and
      cut["declaration"]==mp["actual_ir"]["declaration"] and cut["declaration"]["id"]==method["root"] and cut["results"]==method["results"]==[{"go_type":"bool","rust_type":"bool"}] and
      cut["receiver"]=={"go_type":"*treedb.dev/internal/valuelog.Writer","rust_type":"crate::go_memory::Ptr<crate::go_memory_types::Record_14>"} and
      method["receiver"]=={"go_type":cut["receiver"]["go_type"],"rust_type":"crate::go_memory::Ptr<crate::go_memory_types::Record_4>"} and "params" not in method,
      "different original direct Writer eligibility cut identity/ABI")
 a=next(r for r in w["records"] if r["rust_name"]=="Record_14");b=method["records"][0]
 field_source=lambda r:[(f["ordinal"],f["go_name"],f["go_type"]) for f in r["fields"]]
 active=lambda r:[(f["ordinal"],f["go_name"]) for f in r["fields"] if f["disposition"]=="root_projected"]
 need(a["go_type"]==b["go_type"]=="treedb.dev/internal/valuelog.Writer" and a["declaration_sha256"]==b["declaration_sha256"] and field_source(a)==field_source(b) and
      active(a)==[(86,"cipher"),(88,"summaryScratch")] and active(b)==[(13,"f"),(33,"fileID")] and a["rust_name"]!=b["rust_name"] and
      a["disposition"]==b["disposition"]=="root_field_projection",
      "different actual same source Writer identity/distinct partial receiver projections")
 need(p["generated"]["files"]=={n:pin(b) for n,b in assets.items()} and p["actual"]["method_source_controls"]==mc and p["actual"]["lexical_source_controls"]==lc,
      "different exact prior qualified metadata source/runtime reauthentication")
 return md,assets,originals,selected,adapter,lexical,method,{"method":mc,"lexical":lc}


CUT_KEYS=("go.func/v1:path/filepath#Base","go.func/v1:path/filepath#Dir","go.func/v1:path/filepath#VolumeName","go.func/v1:strings#HasSuffix","go.func/v1:strings#LastIndexByte","go.func/v1:treedb.dev/internal/valuelog#isLeafLogFileID")
def expand(base,metadata,plan,expected,facts):
 old_size,_=base["expected_ledger"](plan,facts)
 pages=[];old_rows=[];old_stdout={};old_ledger={}
 for line in plan.decode().splitlines():
  row=line.split("\t")
  if row[0]=="page":pages.append(line);continue
  need(row[0]=="case" and len(row)==14,"different prior exact case row shape")
  old_rows.append(row)
 need(len(old_rows)==24 and len(facts)==24 and len(pages)==7,"different prior authentic/synthetic page and old case roster")
 for line in expected.splitlines():
  label=line.split(b"|",1)[0].decode();need(label not in old_stdout,"duplicate prior expected output case");old_stdout[label]=line
 for line in old_size.splitlines():
  label=line.split(b"|",1)[0].decode();need(label not in old_ledger,"duplicate old size ledger case");old_ledger[label]=line
 by={row[1]:row for row in old_rows};byfacts={row["case"]:row for row in facts}
 need(set(by)==set(byfacts)==set(old_stdout)==set(old_ledger),"different independent exact prior case/output/ledger correspondence")
 positive=[
  (0x7f800000,b"/leaf_vlog/x",1,b"peer"),
  (0xff800000,b"/leaf_vlog/tmp/../x",2,b"peer"),
  (0xffffffff,b"/leaf_vlog/\xff\xfe",1,b"peer"),
  (0x7f800000,b"/leaf_vlog/\0x",2,b"peer")]
 cases=[]
 for at,row in enumerate(old_rows):
  cfg=positive[at%len(positive)] if row[6]=="1" else (0x7f7fffff,b"/leaf_vlog/x",2,b"peer")
  cases.append((row[1],row[1],cfg))
 cases.extend([
  ("metadata_nil_file","disabled",(0x7f800000,b"",0,b"")),
  ("metadata_nonleaf","disabled",(0x7f7fffff,b"/leaf_vlog/x",1,b"other")),
  ("metadata_wrong_parent","disabled",(0x7f800000,b"/notleaf_vlog/x",2,b"other")),
  ("metadata_fallback_escape","disabled",(0xffffffff,b"/leaf_vlog/../x",1,b"other")),
  ("metadata_fallback_clean","authentic_0_fresh",(0xff800000,b"/leaf_vlog/tmp/../x",2,b"other")),
  ("metadata_raw_malformed","authentic_1_reuse",(0xffffffff,b"/leaf_vlog/\xff\xfe",1,b"other")),
  ("metadata_raw_nul","authentic_2_fresh",(0x7f800000,b"/leaf_vlog/\0x",2,b"other")),
  ("metadata_same_name_peer","authentic_3_reuse",(0xff800000,b"/leaf_vlog/x",1,b"/leaf_vlog/x"))])
 rows=[];output=[];size=[];reach=[];details=[]
 for label,template,(id,raw,token,peer) in cases:
  row=list(by[template]);row[1]=label
  allow=bool(token) and metadata["oracle"](id,raw)
  need(allow==(row[6]=="1") and (token in (1,2) or (token==0 and not raw and not peer)),"different independent composed eligibility and prior trailer-model state")
  counts=(1,1)+metadata["reach_ledger"](id,raw) if token else (0,)*8
  row.extend((str(id),raw.hex(),str(token),peer.hex()))
  rows.append("\t".join(row))
  output.append(label.encode()+b"|"+old_stdout[template].split(b"|",1)[1])
  size.append(label.encode()+b"|"+old_ledger[template].split(b"|",1)[1])
  reach.append(f"{id:08x}|{label}|{token}|{str(allow).lower()}|"+"|".join(map(str,counts)))
  details.append({**byfacts[template],"case":label,"prior_model_template":template,"file_id":id,"raw_name_hex":raw.hex(),"peer_name_hex":peer.hex(),"token":token,"eligibility":allow,"expected_metadata_reach":list(counts)})
 need(len(cases)==32 and len({row["case"] for row in details})==32 and len(output)==32 and
      b"\n".join(output[:24])+b"\n"==expected and b"\n".join(size[:24])+b"\n"==old_size,
      "different exact prior expected rows in new actual composed fixture")
 need(sum(row["eligibility"] for row in details)==27 and sum(row["ok"] for row in details)==17 and
      [sum(row["expected_metadata_reach"][j] for row in details) for j in range(8)]==[31,31,9,9,9,29,29,31],
      "different independent eligibility/success and exact reached-call totals")
 return ("\n".join(pages+rows)+"\n").encode(),b"\n".join(output)+b"\n",b"\n".join(size)+b"\n",("\n".join(reach)+"\n").encode(),details

def native_driver(prior):
 header=prior["GO_WRITER"];driver=prior["GO_DRIVER"]
 def once(raw,a,b):
  need(raw.count(a)==1,"different exact prior native fixture adapter seam")
  return raw.replace(a,b,1)
 header=once(header,'import("encoding/binary";"math";"slices";','import("encoding/binary";"math";"slices";"os";"path/filepath";"strings";')
 header=once(header,'type Writer struct{cipher *opaqueCipher;summaryScratch []byte;allow bool}\nvar AllowCalls int\nfunc(w *Writer)allowsCompactLeafLogPayload()bool{AllowCalls++;return w.allow}',
             'type Writer struct{cipher *opaqueCipher;summaryScratch []byte;f *os.File;fileID uint32}')
 header=once(header,'func Run(s []byte,a bool,r []Record,start int64,body int)([]byte,bool,error,[]byte){w:=Writer{summaryScratch:s,allow:a};',
             'func Run(s []byte,id uint32,f *os.File,r []Record,start int64,body int)([]byte,bool,error,[]byte){w:=Writer{summaryScratch:s,fileID:id,f:f};')
 driver=once(driver,';"os";"strconv";',';"os";"syscall";"strconv";')
 driver=once(driver,'func main(){var pages [][]byte;', '''func handle(base *os.File,name []byte)*os.File{fd,e:=syscall.Dup(int(base.Fd()));must(e);f:=os.NewFile(uintptr(fd),string(name));if f==nil{syscall.Close(fd);panic("nil fixture handle")};return f}
func main(){first,second,e:=os.Pipe();must(e);defer first.Close();defer second.Close();var pages [][]byte;''')
 driver=once(driver,'p[0]!="case"||len(p)!=14','p[0]!="case"||len(p)!=18')
 driver=once(driver,'limits.MaxRecordSize=int64(num(p[8]));node.Calls=0;node.Visits=0;valuelog.AllowCalls=0',
 '''limits.MaxRecordSize=int64(num(p[8]));node.Calls=0;node.Visits=0
id64,e:=strconv.ParseUint(p[14],10,32);must(e);raw,e:=hex.DecodeString(p[15]);must(e);peer,e:=hex.DecodeString(p[17]);must(e);which:=num(p[16])
var f,fa,fb *os.File
if which!=0{a,b:=raw,peer;if which==2{a,b=b,a};fa,fb=handle(first,a),handle(second,b);f=fa;if which==2{f=fb};if fa==fb||f.Name()!=string(raw){panic("native fixture identity")}}''')
 driver=once(driver,'out,ok,err,scratch:=valuelog.Run(scratch,p[6]=="1",recs,int64(num(p[7])),num(p[9]));if err!=nil||ok!=(p[10]=="1")||node.Calls!=num(p[11])||node.Visits!=num(p[12])||valuelog.AllowCalls!=1{panic("native exact case")}',
 '''out,ok,err,scratch:=valuelog.Run(scratch,uint32(id64),f,recs,int64(num(p[7])),num(p[9]));if fa!=nil{must(fa.Close());must(fb.Close())};if err!=nil||ok!=(p[10]=="1")||node.Calls!=num(p[11])||node.Visits!=num(p[12]){panic("native exact case")}''')
 need("AllowCalls" not in header+driver and "allow bool" not in header and "valuelog.Run(scratch,uint32(id64),f," in driver,"different exact native actual method replacement")
 return header.encode(),driver.encode()

def native(prior,ns,stage,private,original,go,plan,expected,w,e,lexical,originals):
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
    header,driver=native_driver(prior)
    selected=("leaf_dir","segment_constants","decode_segment","decode_file","leaf_cut","root","method")
    exact_lexical=b"\n\n".join(lexical[k] for k in selected)+b"\n"
    files={
    "go.mod":b"module treedb.dev\ngo 1.26.0\n",
    "main.go":driver,
    "engine/page/page.go":b"package page\nconst PageSize=4096\nconst PageTypeLeaf uint16=4\ntype ValuePtr struct{Offset uint64;Length uint32;FileID uint32}\n",
    "engine/page/value_log.go":originals["engine/page/value_log.go"],
    "internal/node/node.go":prior["GO_NODE"].encode(),
    "internal/crc/crc.go":b"package crc\nimport \"hash/crc32\"\nfunc Checksum(p []byte)uint32{return crc32.ChecksumIEEE(p)}\n",
    "internal/template/template.go":b"package template\nfunc IsEncodedPayload(p []byte)bool{return len(p)>=4&&p[0]=='T'&&p[1]=='M'&&p[2]==1&&p[3]&1!=0}\n",
    "internal/limits/record.go":limit,
    "internal/valuelog/roots.go":header+outer_constants+constants+prefix+rec+b"\n"+encoder+b"\n"+writer+b"\n"+record_size+b"\n"+exact_lexical,
    }
    need(all(files["internal/valuelog/roots.go"].count(lexical[k])==1 for k in selected) and files["internal/valuelog/roots.go"].count(writer)==1 and files["internal/valuelog/roots.go"].count(encoder)==1 and files["internal/valuelog/roots.go"].count(record_size)==1,"different exact isolated original composed declarations")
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
    standard={row["ImportPath"]:row for row in listed_rows if row.get("Standard") is True}
    need(len(standard)==sum(row.get("Standard") is True for row in listed_rows) and all(row.get("Goroot") is True and not row.get("Error") and not row.get("Incomplete") for row in standard.values()),"different exact standard SDK source roster")
    sdk={"strings/strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef","internal/bytealg/lastindexbyte_generic.go":"632273eb2537352d9c14c6f37bf531bf95ff98431e212a24ce3777f436331c2d","path/filepath/path.go":"eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a","internal/filepathlite/path.go":"dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223","internal/filepathlite/path_unix.go":"91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af","os/path_unix.go":"8a5d4913c2ffd085b54df516e983916ac56c660de9123c0877d57788267861c1","os/file.go":"85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"}
    sdk_paths={}
    for n,want_sha in sdk.items():
        owner,file=n.rsplit("/",1);pkg=standard.get(owner);need(pkg is not None and pkg.get("GoFiles",[]).count(file)==1,"different selected native SDK declaration owner")
        directory=Path(pkg["Dir"]);need(directory.is_absolute() and directory.resolve(strict=True)==directory and directory.as_posix().endswith("/src/"+owner),"different selected native SDK directory")
        path=directory/file;need(pin(physical(path))["sha256"]==want_sha,"different selected SDK source bytes");sdk_paths[n]=path
    need(pin(physical(sdk_paths["os/file.go"])[2015:2061])["sha256"]=="864ada6f103e2f3a0e490ea8b4490dde145a1f493e6032a738ebf993182efdc1","different exact SDK Name method")
    exe=private/"native";p,build=record(stage,"native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-gcflags=all=-d=variablemakethreshold=0","-o",exe,"."],src,env,600)
    need(p.returncode==0 and exe.is_file(),"actual isolated unchanged Go method+encoder compile refused")
    binary=pin(exe.read_bytes());run=prior["observe"](ns,stage,"native",exe,src,env,plan,expected)
    need(pin(exe.read_bytes())==binary and all((src/n).read_bytes()==b for n,b in files.items()) and all(pin(physical(path))["sha256"]==sdk[n] for n,path in sdk_paths.items()),"different native source or binary after execution")
    return {"profile":profile,"source_list":listed,"build":build,"run":run,"binary":binary,"sources":{n:pin(b) for n,b in files.items()},"actual_native_once":True,"selected_sdk":sdk,"test_owned_pipe_metadata_only":True}

def metadata_lib(mr):
 names={c["stable_cut_key"]:c["rust_name"] for c in mr["cuts"]}
 need(set(names)==set(CUT_KEYS) and mr["rust_symbol"]=="s_1_g_allowsCompactLeafLogPayload","different actual lexical cut ABI")
 data=r'''#![allow(dead_code,non_snake_case,unused_mut,unused_variables,unused_assignments,unused_parens)]
#[path="writer-eligibility.rs"] mod writer_root;
#[path="leaf-compact.rs"] mod lexical_root;
mod go_root_cut_abi;
mod go_root_observation_abi;
mod go_memory_types;
mod go_memory;
mod go_callable;
mod byte_lexical;
use go_memory::Ptr;
use go_memory_types::{Record_4,Record_102};
use std::cell::{RefCell,Cell};
struct Caller{id:u32,names:[Vec<u8>;2],tokens:[Ptr<Record_102>;2],selected:usize}
thread_local!{
 static CALLER:RefCell<Option<Caller>>=const{RefCell::new(None)};
 static REACH:Cell<[usize;8]>=const{Cell::new([0;8])};
}
fn reached(i:usize){REACH.with(|c|{let mut a=c.get();a[i]+=1;c.set(a)});}
struct Lexical;
impl go_root_observation_abi::RootCuts for Lexical{
 fn @BASE@(raw:Vec<u8>)->Vec<u8>{reached(2);byte_lexical::base(&raw)}
 fn @DIR@(raw:Vec<u8>)->Vec<u8>{reached(3);byte_lexical::dir(&raw)}
 fn @VOLUME@(_raw:Vec<u8>)->Vec<u8>{reached(4);Vec::new()}
 fn @SUFFIX@(raw:Vec<u8>,suffix:Vec<u8>)->bool{reached(5);byte_lexical::has_suffix(&raw,&suffix)}
 fn @LAST@(raw:Vec<u8>,byte:u8)->i64{reached(6);raw.iter().rposition(|&v|v==byte).map_or(-1,|i|i as i64)}
 fn @LEAF@(id:u32)->bool{reached(7);((id&0x7fffffff)>>23)==255}
}
struct Writer;
impl go_root_cut_abi::RootCuts for Writer{
 fn metadata_name_6(receiver:Ptr<Record_102>)->Vec<u8>{
  let raw=CALLER.with(|c|{let s=c.borrow();let st=s.as_ref().expect("active projected metadata caller");assert!(st.selected>0);let actual=if receiver.same(&st.tokens[0]){0}else if receiver.same(&st.tokens[1]){1}else{panic!("unknown actual opaque caller token")};assert_eq!(actual,st.selected-1);st.names[actual].clone()});
  reached(0);raw
 }
 fn cut_5(id:u32,raw:Vec<u8>)->bool{
  CALLER.with(|c|{let s=c.borrow();let st=s.as_ref().expect("active direct metadata caller");assert!(st.selected>0);assert_eq!(id,st.id);assert_eq!(raw,st.names[st.selected-1]);});
  assert_eq!(REACH.with(|c|c.get()[0]),1);reached(1);lexical_root::@ROOT@::<Lexical>(id,raw)
 }
}
pub fn evaluate(id:u32,raw:Vec<u8>,peer:Vec<u8>,selected:usize)->(bool,[usize;8]){
 assert!(selected<=2);
 let a=Ptr::new(Record_102);let b=Ptr::new(Record_102);assert!(!a.same(&b));
 let f=if selected==1{a.clone()}else if selected==2{b.clone()}else{Ptr::default()};
 CALLER.with(|c|{assert!(c.borrow().is_none());*c.borrow_mut()=Some(Caller{id,names:if selected==2{[peer,raw]}else{[raw,peer]},tokens:[a,b],selected});});
 REACH.with(|c|c.set([0;8]));
 let answer=writer_root::s_1_g_allowsCompactLeafLogPayload::<Writer>(Ptr::new(Record_4{f_13_g_f:f,f_33_g_fileID:id}));
 CALLER.with(|c|{c.borrow_mut().take().expect("exact active projected metadata row");});
 (answer,REACH.with(Cell::get))
}
'''
 for mark,key in zip(("@BASE@","@DIR@","@VOLUME@","@SUFFIX@","@LAST@","@LEAF@"),CUT_KEYS):data=data.replace(mark,names[key])
 data=data.replace("@ROOT@",mr["rust_symbol"])
 need("@" not in data,"different exact caller lexical ABI")
 return data.encode()

def composed_driver(base,prior,ns):
 old=base["driver"](prior,ns).decode();s=old;changes=[]
 def replace(a,b):
  nonlocal s
  need(s.count(a)==1,"different exact prior scalar-linked driver seam")
  s=s.replace(a,b,1);changes.append((a,b))
 replace("impl go_root_cut_abi::RootCuts for Cut{",
         '''struct EligibilityState{owner:Ptr<Record_14>,id:u32,raw:Vec<u8>,peer:Vec<u8>,token:usize,result:Option<(bool,[usize;8])>}
thread_local!{static ELIGIBILITY:std::cell::RefCell<Option<EligibilityState>>=const{std::cell::RefCell::new(None)};}
impl go_root_cut_abi::RootCuts for Cut{''')
 replace("fn cut_9(_:Ptr<Record_14>)->bool{ALLOWS.with(|x|x.set(x.get()+1));ALLOW.with(Cell::get)}",
         '''fn cut_9(receiver:Ptr<Record_14>)->bool{ALLOWS.with(|x|x.set(x.get()+1));ELIGIBILITY.with(|x|{
 let mut st=x.borrow_mut();let s=st.as_mut().expect("active exact projected trailer receiver");assert!(receiver.same(&s.owner));assert!(s.result.is_none());
 let answer=metadata_generated::evaluate(s.id,s.raw.clone(),s.peer.clone(),s.token);
 assert_eq!(answer.0,ALLOW.with(Cell::get));s.result=Some(answer);answer.0
 })}''')
 replace('let mut size_ledger=String::new();','let mut size_ledger=String::new();let mut eligibility_ledger=String::new();')
 replace('assert_eq!(p.len(),14);','assert_eq!(p.len(),18);')
 replace('let owner=Place::new(Record_14{f_86_g_cipher:Ptr::default(),f_88_g_summaryScratch:scratch});',
         '''let owner=Place::new(Record_14{f_86_g_cipher:Ptr::default(),f_88_g_summaryScratch:scratch});
 let id=p[14].parse::<u32>().unwrap();let token=p[16].parse::<usize>().unwrap();assert!(token<=2);
 ELIGIBILITY.with(|x|{assert!(x.borrow().is_none());*x.borrow_mut()=Some(EligibilityState{owner:owner.address(),id,raw:decode(p[15]),peer:decode(p[17]),token,result:None});});''')
 replace('let arg=SIZE_ARG.with(Cell::get)', '''let st=ELIGIBILITY.with(|x|x.borrow_mut().take().expect("exact completed projected root"));
 let (allow,counts)=st.result.expect("actual generated metadata cut executed");assert_eq!(allow,p[6]=="1");
 eligibility_ledger.push_str(&format!("{:08x}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}\\n",st.id,p[1],st.token,allow,counts[0],counts[1],counts[2],counts[3],counts[4],counts[5],counts[6],counts[7]));
 let arg=SIZE_ARG.with(Cell::get)''')
 # This is Python triple-string text for Rust format. A literal backslash
 # is preserved in generated driver rather than introducing Go newlines.
 replace('ledger.write_all(size_ledger.as_bytes()).expect("write test ledger");',
         '''ledger.write_all(size_ledger.as_bytes()).expect("write test ledger");
 let metadata_path=std::env::args().nth(2).expect("missing actual projected eligibility ledger path");assert_eq!(std::env::args().count(),3);
 let mut metadata=std::fs::OpenOptions::new().write(true).create_new(true).open(metadata_path).expect("fresh metadata ledger");metadata.write_all(eligibility_ledger.as_bytes()).expect("write metadata ledger");''')
 inverse=s
 for a,b in reversed(changes):
  need(inverse.count(b)==1,"different exact composed adapter inverse seam");inverse=inverse.replace(b,a,1)
 need(inverse==old and s.count("metadata_generated::evaluate(")==1 and s.count("record_size_generated::root::s_1_g_recordSizeExceedsMax::<Cut>(n)")==1 and "fn cut_9(_:Ptr<Record_14>)" not in s,"different exact one actual eligibility cut replacement")
 return s.encode()

def exact_sources(root,files):
 need({p.name for p in root.iterdir()}==set(files) and all(physical(root/n)==b for n,b in files.items()),
      "different complete actual staged Rust source bytes")
def verify_dep(path,output,src,files,externs):
 raw=physical(path);need(0<len(raw)<=256<<10,"different actual bounded Rust dependency info")
 source_set={src/n for n in files};extern_set=set(externs);outputs={path,output};allowed=source_set|extern_set|outputs
 seen=set();observed=set();dep=None
 def resolve(token):
  need(token and "\\" not in token and not token.startswith("#"),"unexpected dep-info token")
  p=Path(token);p=p if p.is_absolute() else src/p
  need(p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"different canonical linked Rust prerequisite")
  return p
 for row in raw.decode().replace("\\\n"," ").splitlines():
  if not row.strip():continue
  left,sep,right=row.partition(":");need(bool(sep) and left.strip(),"different actual Rust dep-info row")
  lt=left.split();rt=right.split();targets={resolve(x) for x in lt};prereq={resolve(x) for x in rt}
  need(len(targets)==len(lt) and len(prereq)==len(rt) and targets<=allowed,"duplicate or unexpected exact linked Rust dep-info row")
  if not prereq:
   need(targets<=source_set|extern_set,"different exact phony Rust prerequisite rule")
   continue
  need(targets<=outputs and prereq<=source_set|extern_set and source_set<=prereq,"different exact actual Rust source/extern closure")
  if dep is None:dep=prereq
  need(prereq==dep,"different output/dep-info source closure")
  seen|=targets;observed|=prereq
 need(seen==outputs and source_set<=observed<=source_set|extern_set,"different actual Rust output/source prerequisites")
 return {"dep_info":pin(raw),"source_count":len(source_set),"observed_extern_count":len(observed&extern_set)},raw

def rust(base,stage,private,rustc,prepared,meta_assets,meta_receipt,adapter,ledger,eligibility_ledger,result,after_both_builds):
 prior,ns,wa,ea,ha,parser,w,h,plan,native,facts,trailers,ref=prepared
 scalar_src=private/"scalar-src";scalar_src.mkdir()
 scalar_files={"record-size.rs":ha["record-size.rs"],"go_root_observation_abi.rs":ha["go_root_observation_abi.rs"],
               "lib.rs":b'#![allow(dead_code, non_snake_case, unused_mut, unused_variables, unused_assignments, unused_parens)]\n#[path="record-size.rs"] pub mod root;\npub mod go_root_observation_abi;\n'}
 for name,b in scalar_files.items():put(scalar_src/name,b)
 metadata_src=private/"metadata-src";metadata_src.mkdir()
 metadata_files={n:meta_assets[n] for n in ("writer-eligibility.rs","leaf-compact.rs","go_root_cut_abi.rs","go_root_observation_abi.rs","go_memory_types.rs","go_memory.rs","go_callable.rs")}
 metadata_files["byte_lexical.rs"]=adapter;metadata_files["lib.rs"]=metadata_lib(meta_receipt)
 for name,b in metadata_files.items():put(metadata_src/name,b)
 writer_src=private/"writer-src";writer_src.mkdir()
 shared=("go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs")
 need(all(wa[n]==ea[n] for n in shared),"different exact common generated runtime bytes")
 files={n:wa[n] for n in shared}
 files.update({n:ea[n] for n in ("root.rs","closure.rs","go_root_observation_abi.rs")})
 files.update({"encoder-types.rs":ea["go_memory_types.rs"],"writer-types.rs":wa["go_memory_types.rs"],"writer.rs":wa["writer.rs"],"go_root_cut_abi.rs":wa["go_root_cut_abi.rs"],"leaf_read.rs":parser})
 files["main.rs"]=composed_driver(base,prior,ns)
 old_staged=ref["rust"]["staged_sources"]
 need(len(files)==len(old_staged)==14 and set(files)==set(old_staged) and
      all(pin(b)==old_staged[n] for n,b in files.items() if n!="main.rs") and old_staged["main.rs"]==OLD_DRIVER,
      "different untouched prior generated Writer/encoder and hand parser source roster")
 for name,b in files.items():put(writer_src/name,b)
 link=private/"linker";link.mkdir();tools={}
 for n in ("cc","ld","as","gcc","ar","nm","ranlib","strip","objcopy"):
  found=shutil.which(n)
  if found is None and n not in ("cc","ld","as"):continue
  need(found is not None,"missing actual required linker")
  p=Path(found).resolve(strict=True);need(p.is_file() and os.access(p,os.X_OK),"different exact actual linker executable")
  (link/n).symlink_to(p);tools[n]=pin(physical(p))
 need(shutil.which("go",path=str(link)) is None,"Go executable in fresh Rust build/run PATH")
 for n in ("rust-home","rust-tmp"):(private/n).mkdir()
 env={"PATH":str(link),"HOME":str(private/"rust-home"),"TMPDIR":str(private/"rust-tmp"),"LC_ALL":"C","TZ":"UTC"}
 version,vr=ns["record"](stage,"rust-version",[rustc,"--version","--verbose"],writer_src,env,30)
 need(version.returncode==0 and not version.stderr and version.stdout.startswith(b"rustc 1.93.1 ") and
      b"host: x86_64-unknown-linux-gnu" in version.stdout,"different actual pinned Rust SDK")
 profiles={};binaries={}
 result["rust"]={"go_free":True,"toolchain":vr,"linker_tools":tools,"scalar_staged_sources":{n:pin(b) for n,b in scalar_files.items()},
                 "metadata_staged_sources":{n:pin(b) for n,b in metadata_files.items()},"writer_staged_sources":{n:pin(b) for n,b in files.items()},"old_writer_driver":OLD_DRIVER,"profiles":profiles}
 for name,opt in (("debug","0"),("release","3")):
  work=private/name;work.mkdir();rlib=work/"librecord_size_generated.rlib";mlib=work/"libmetadata_generated.rlib";exe=work/"writer_trailer"
  common=[rustc,"--edition=2021","--emit=link,dep-info","--out-dir",work,"-C","opt-level="+opt,"-C","debuginfo="+("2" if name=="debug" else "0")]
  p,sb=ns["record"](stage,name+"-scalar-build",common+["--crate-name","record_size_generated","--crate-type=rlib",scalar_src/"lib.rs"],scalar_src,env,300)
  need(p.returncode==0 and rlib.is_file(),"actual generated scalar rlib "+name+" compile refused")
  sdep,sraw=verify_dep(work/"record_size_generated.d",rlib,scalar_src,scalar_files,[])
  put(stage/(name+"-scalar.d"),sraw);sh=pin(physical(rlib))
  p,mb=ns["record"](stage,name+"-metadata-build",common+["--crate-name","metadata_generated","--crate-type=rlib",metadata_src/"lib.rs"],metadata_src,env,300)
  need(p.returncode==0 and mlib.is_file(),"actual generated metadata rlib "+name+" compile refused")
  mdep,mraw=verify_dep(work/"metadata_generated.d",mlib,metadata_src,metadata_files,[])
  put(stage/(name+"-metadata.d"),mraw);mh=pin(physical(mlib))
  p,wb=ns["record"](stage,name+"-writer-build",common+["--crate-name","writer_trailer","--crate-type=bin","--extern","record_size_generated="+str(rlib),"--extern","metadata_generated="+str(mlib),
       "-L","dependency="+str(work),writer_src/"main.rs"],writer_src,env,300)
  need(p.returncode==0 and exe.is_file(),"actual generated Writer linked scalar "+name+" build refused")
  wdep,wraw=verify_dep(work/"writer_trailer.d",exe,writer_src,files,[rlib,mlib]);put(stage/(name+"-writer.d"),wraw)
  need(pin(physical(rlib))==sh and pin(physical(mlib))==mh,"different actual linked scalar or metadata rlib after Writer build")
  binaries[name]=(rlib,mlib,exe)
  profiles[name]={"scalar_build":sb,"metadata_build":mb,"writer_build":wb,"scalar_rlib":sh,"metadata_rlib":mh,"writer_binary":pin(physical(exe)),
                  "scalar_dep_info":sdep,"metadata_dep_info":mdep,"writer_dep_info":wdep,"explicit_linked_externs":{"record_size_generated":sh,"metadata_generated":mh},"run_attempted":False}
 def rejoin():
  exact_sources(scalar_src,scalar_files);exact_sources(metadata_src,metadata_files);exact_sources(writer_src,files)
  need(all(pin(physical((link/n).resolve(strict=True)))==want for n,want in tools.items()),"different exact linker executable bytes")
  for name,(rlib,mlib,exe) in binaries.items():
   need(pin(physical(rlib))==profiles[name]["scalar_rlib"] and pin(physical(mlib))==profiles[name]["metadata_rlib"] and pin(physical(exe))==profiles[name]["writer_binary"],"different exact staged scalar rlib or Writer binary")
 rejoin()
 result["both_rust_profiles_preflight_passed"]=True
 after_both_builds();rejoin()
 for name,(rlib,mlib,exe) in binaries.items():
  out=private/(name+"-cut21-ledger.tsv");need(not out.exists() and not out.is_symlink(),"different fresh test-owned ledger output")
  md=private/(name+"-cut9-ledger.tsv");need(not md.exists() and not md.is_symlink(),"different fresh metadata reach ledger")
  profiles[name]["run_attempted"]=True
  q=subprocess.run([str(exe),str(out),str(md)],cwd=writer_src,env=env,input=plan,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=180,check=False)
  run={"status":q.returncode,"stdout":pin(q.stdout),"stderr":pin(q.stderr)}
  profiles[name]["run"]=run
  put(stage/(name+".stdout"),q.stdout[:4<<20]);put(stage/(name+".stderr"),q.stderr[:1<<20])
  need(q.returncode==0 and not q.stderr and q.stdout==native,"actual fresh linked generated Writer "+name+" differs from fresh actual native and independent model")
  actual=physical(out);put(stage/(name+"-cut21-ledger.tsv"),actual[:64<<10])
  need(actual==ledger,"actual linked generated Writer "+name+" size-cut argument/result/read ledger mismatch")
  actual_meta=physical(md);put(stage/(name+"-cut9-ledger.tsv"),actual_meta[:64<<10]);need(actual_meta==eligibility_ledger,"actual linked generated Writer "+name+" metadata identity/reach ledger mismatch")
  profiles[name]["actual_size_cut_ledger"]=pin(actual);profiles[name]["actual_eligibility_ledger"]=pin(actual_meta);profiles[name]["actual_case_count"]=32
  rejoin()
 return {"writer_driver":pin(files["main.rs"]),"scalar_wrapper":pin(scalar_files["lib.rs"]),"metadata_wrapper":pin(metadata_files["lib.rs"])}


def main():
 os.umask(0o077)
 ap=argparse.ArgumentParser()
 for n in ("repository","original-source","writer","composed","native-reference","go","rustc","out"):ap.add_argument("--"+n,type=Path,required=True)
 a=ap.parse_args()
 for p in (a.repository,a.original_source,a.writer,a.composed,a.native_reference,a.go,a.rustc):
  need(p.is_absolute() and p.resolve(strict=True)==p,"different canonical actual composition input")
 stage=a.out;need(stage.is_absolute() and stage.parent.resolve(strict=True)==stage.parent and not stage.exists() and not stage.is_symlink(),"different fresh output")
 stage.mkdir();private=stage.with_name(stage.name+"-private");need(not private.exists() and not private.is_symlink(),"different fresh private workspace");private.mkdir(mode=0o700)
 result={"schema":"rg-original-writer-trailer-generated-eligibility-and-size-runtime/v1","status":"ERROR","both_rust_profiles_preflight_passed":False,
  "original_native_executed":False,"historical_native_replayed":False,"original_compiler_replayed":False,"prior_page_reconstruction_replayed":False,
  "whole_writer_startup":False,"database_opened_or_written":False,"persistent_writer_data_read_or_written":False,"crypto_exercised":False,"compact_decode_exercised":False,
  "remaining_hand_boundaries":["caller-owned opaque File.Name token metadata","six scoped lexical cut implementations (Linux VolumeName empty)","nil-only fail-closed sealSummaryAt (no crypto)","bounded parser/type/pointer traversal / CRC / template classification; compact decode fail closed"]}
 try:
  need(sys.platform=="linux" and os.uname().machine=="x86_64","different qualified Linux amd64 host")
  base=defs(a.repository,BASE,blob=BASE_BLOB);base["defs"]=defs
  prepared=base["prepare"](a.repository,a.original_source,a.writer,a.composed,a.native_reference)
  prior,ns,wa,ea,ha,parser,w,h,old_plan,old_expected,old_facts,trailers,ref=prepared
  md,assets,originals,selected,adapter,lexical,method,controls=metadata_source(a.repository,a.original_source,w)
  plan,expected,ledger,meta_ledger,facts=expand(base,md,old_plan,old_expected,old_facts)
  put(stage/"expected.stdout",expected);put(stage/"expected-cut21-ledger.tsv",ledger);put(stage/"expected-cut9-ledger.tsv",meta_ledger)
  result.update({"actual_four_trailers":[pin(x) for x in trailers],"prior_native_reference":pin(old_expected),"plan":pin(plan),"expected_output":pin(expected),
    "expected_size_cut_ledger":pin(ledger),"expected_eligibility_cut_ledger":pin(meta_ledger),"cases":facts,"row_count":32,
    "expected_reach_counts":dict(zip(("metadata_name","direct_lexical")+CUT_KEYS,(sum(row["expected_metadata_reach"][j] for row in facts) for j in range(8)))),
    "method_source_controls":controls,"method_source_assets":{n:pin(b) for n,b in assets.items()},
    "source_projections":{"trailer":"Ptr<Record_14> : cipher and summaryScratch","eligibility":"Ptr<Record_4> : fileID and opaque file token","same_source_identity":True,"shared_layout_claim":False,"caller_checks_actual_trailer_receiver_identity":True},
    "writer_sources":{n:pin(b) for n,b in wa.items()},"encoder_sources":{n:pin(b) for n,b in ea.items()},"scalar_sources":{n:pin(b) for n,b in ha.items()}})
  def once_native():
   result["native_attempted"]=True
   result["native"]=native(prior,ns,stage,private,a.original_source,a.go,plan,expected,w,ns["source_assets"](a.repository,a.original_source)[1],selected,originals)
   result["original_native_executed"]=True
  composed=list(prepared);composed[8:11]=[plan,expected,facts]
  # The new actual native reference is independently compared to plan model;
  # Rust compares the same full output only after native callback completed.
  result["adapter_sources"]=rust(base,stage,private,a.rustc,tuple(composed),assets,lexical,adapter,ledger,meta_ledger,result,once_native)
  need(result["original_native_executed"] is True and result["native"]["actual_native_once"] is True and result["native"]["run"]["stdout"]==pin(expected) and
       all(v["run"]["stdout"]==pin(expected) and v["actual_eligibility_ledger"]==pin(meta_ledger) and v["actual_size_cut_ledger"]==pin(ledger) for v in result["rust"]["profiles"].values()),
       "different complete actual composed native/Rust output and caller ledgers")
  clean(a.original_source)
  after=base["prepare"](a.repository,a.original_source,a.writer,a.composed,a.native_reference)
  need(after[2:]==prepared[2:],"different complete original prior artifact/model/source custody after new runtime")
  _,aa,oo,ss,ad,ll,mm,cc=metadata_source(a.repository,a.original_source,w)
  need((aa,oo,ss,ad,ll,mm,cc)==(assets,originals,selected,adapter,lexical,method,controls),"different exact metadata source custody after composition")
  result["status"]="PASS"
 except Exception as e:result["failure"]=str(e)[:2048]
 raw=json.dumps(result,sort_keys=True,separators=(",",":")).encode()+b"\n";put(stage/"RESULT.json",raw)
 print(json.dumps({"status":result["status"],"result":pin(raw),"row_count":result.get("row_count"),"expected_output":result.get("expected_output"),
   "native":result.get("native",{}).get("run"),"rust":{n:{k:v.get(k) for k in ("run","actual_eligibility_ledger","actual_size_cut_ledger","actual_case_count")} for n,v in result.get("rust",{}).get("profiles",{}).items()},
   "reach_counts":result.get("expected_reach_counts"),"failure":result.get("failure")},sort_keys=True),flush=True)
 return 0 if result["status"]=="PASS" else 1
if __name__=="__main__":sys.exit(main())
