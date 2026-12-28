#!/usr/bin/env python3
"""Run exact original record-size scalar helper once vs retained generated Rust.
No old compiler, Writer, storage, crypto, startup or whole application replay.
"""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import sys

ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
EVIDENCE="docs/evidence/treedb-valuelog-record-size-scalar-2026-12-28"
PROVENANCE_SHA="dc577a0b89f24eb61086da5eeb4297ea3f0a50160cfeb496c42558480a103160"
PRIOR="scripts/verify/qualify-treedb-valuelog-record-size-scalar-fragment.py"
PRIOR_BLOB="aa1a0da1d54f060423a5c49fb14535d65fbe4df7"
PINS={
 "record-size.rs":(955,"29637885d17bb65eccbdabe0f470e218aef9dfc07182a8b89e67d1a4939bdb66"),
 "go_root_observation_abi.rs":(63,"28e2d9baa3241d9105b0a05aa3abc51767abbcab0aa193a621be9207c84c8667"),
 "record-size-fragment.json":(4611,"025b633905d8a7186959a863d92c8f558492571ad98f17b53c17265daf9c47d2"),
}
I64MIN=-(1<<63)
I64MAX=(1<<63)-1
U32MAX=(1<<32)-1
CASES=(
 ("min-disabled",0,I64MIN),("negative-disabled",U32MAX,-1),("zero-disabled",U32MAX,0),
 ("empty-low",0,1),("empty-below",0,19),("empty-equal",0,20),("empty-above",0,21),
 ("one-below",1,20),("one-equal",1,21),("one-above",1,22),("two-equal",2,22),
 ("signed-max-below",2147483647,2147483666),("signed-max-equal",2147483647,2147483667),
 ("signed-cross-above",2147483648,2147483669),
 ("maximum-below",U32MAX,4294967314),("maximum-equal",U32MAX,4294967315),("maximum-above",U32MAX,4294967316),
 ("max-limit",U32MAX,I64MAX),("default-equal",67108844,67108864),("default-over",67108845,67108864),
)
# Caller-provided values change between actual reached Rust reads only.
# These are not a Go concurrency or source race-equivalence claim.
SCRIPTED=((0,21,19,True,2),(0,19,21,False,2),(U32MAX,0,1,False,1),(U32MAX,-1,1,False,1))
def digest(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":digest(b)}
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def need(ok,reason):
 if not ok:raise ValueError(reason)
def physical(path):
 need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different canonical physical input file")
 return path.read_bytes()
def put(path,data):
 need(not path.exists() and not path.is_symlink(),"different fresh output path")
 with path.open("xb") as f:f.write(data)
def git(repo,*args):
 p=subprocess.run(["git","--no-replace-objects","-C",str(repo),*args],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=30,check=False)
 need(p.returncode==0 and not p.stderr,"different authenticated Git source object")
 return p.stdout
def clean_original(source):
 need(git(source,"rev-parse","HEAD").decode().strip()==ORIGINAL and
      git(source,"status","--porcelain=v1","--untracked-files=all")==b"","different clean exact original source")

def custody(repo,source):
 d=repo/EVIDENCE;need(d.resolve(strict=True)==d and d.is_dir(),"different exact durable generated source directory")
 prov=physical(d/"SOURCE_PROVENANCE.json")
 need(digest(prov)==PROVENANCE_SHA and git(repo,"show","HEAD:"+EVIDENCE+"/SOURCE_PROVENANCE.json")==prov,
      "different compact checked source provenance bytes")
 p=json.loads(prov);assets={}
 for name,pair in PINS.items():
  b=physical(d/name);need((len(b),digest(b))==pair and git(repo,"show","HEAD:"+EVIDENCE+"/"+name)==b,"different exact durable original generated source")
  assets[name]=b
 need({x.name for x in d.iterdir()}==set(PINS)|{"SOURCE_PROVENANCE.json"} and p["source_commit"]==ORIGINAL and
      p["files"]=={n:pin(b) for n,b in assets.items()} and not p["qualified_source"]["original_native_executed"] and
      not p["qualified_source"]["rust_application_built_or_executed"],"different exact generated source-only custody roster")
 clean_original(source)
 originals={}
 for name,want in p["original_files"].items():
  b=physical(source/name);need(pin(b)=={"bytes":want["bytes"],"sha256":want["sha256"]} and git_blob(b)==want["git_blob"] and
       git(source,"show","HEAD:"+name)==b,"different exact original source selection")
  originals[name]=b
 need(set(originals)=={"internal/valuelog/writer.go","internal/limits/record.go","internal/valuelog/valuelog.go"},
      "different exact bounded original file roster")
 s=p["source_spans"]
 def span(name,key):
  lo,hi=s[key];b=originals[name][lo:hi]
  need(0<=lo<hi<=len(originals[name]) and digest(b)==s[key+"_sha256"],"different original declaration source span")
  return b
 root=span("internal/valuelog/writer.go","function")
 header=originals["internal/valuelog/valuelog.go"][149:183]
 need(digest(header)==s["header_sha256"] and s["header_size"]==[149,183] and header==b"HeaderSize = 4 + 1 + 1 + 2 + 8 + 4" and
      s["header_value"]==20 and b"const (\n\tVersion = 1\n\n\t"+header+b"\n)" in originals["internal/valuelog/valuelog.go"],
      "different original checked HeaderSize constant declaration")
 lim=span("internal/limits/record.go","limit")
 need(lim==b"MaxRecordSize int64 = 64 * 1024 * 1024" and b"var "+lim in originals["internal/limits/record.go"],
      "different actual mutable scalar declaration")
 need(root.startswith(b"func recordSizeExceedsMax(valueLen uint32) bool {") and root.count(b"limits.MaxRecordSize")==2 and root.endswith(b"}"),
      "different exact original Go scalar function")
 return p,assets,originals,root,header

def verify_dispatch(p,r,source,scalar_code):
 ir=p["actual_ir"];t=ir["terminators"]
 need(ir["entry"]==1 and ir["blocks"]==4 and ir["instructions"]==13 and ir["values"]==11 and ir["places"]==5 and
      [x["block"] for x in t]==[1,2,3,4] and all(x["use_result_slots"] is False for x in t) and
      [(x["kind"],x["inputs"],x["targets"]) for x in t]==[(2,[3],[2,3]),(3,[4],[]),(1,[],[4]),(3,[11],[])],
      "different actual verified prior scalar CFG/terminators")
 q=r["read_only_scalar"]
 reads=q["scalar_global_reads"]
 need(reads==ir["scalar_reads"] and q["guard_blocks"]==[1] and q["return_blocks"]==[2,4] and
      [(x["block"],x["instruction"],x["value"],x["compare_instruction"],x["compare_operand"],x["symbol"]) for x in reads]==
      [(1,0,1,2,0,4),(4,7,10,8,1,4)],"different exact actual two source scalar read sites")
 code=scalar_code(source)
 prefix,sep,dispatch=code.partition("loop {\nmatch pc {\n")
 need(sep and prefix.endswith("let mut pc: u32 = "+str(ir["entry"])+";\n"),"different actual generated scalar dispatcher entry")
 arms={}
 for m in re.finditer(r"(?m)^([0-9]+) => \{\n((?:[^\n]*\n)*?)^\}\n",dispatch):
  n=int(m.group(1));need(n not in arms,"duplicate generated scalar dispatcher arm")
  arms[n]=[x.strip() for x in m.group(2).splitlines() if x.strip()]
 matches=list(re.finditer(r"(?m)^([0-9]+) => \{\n((?:[^\n]*\n)*?)^\}\n",dispatch))
 need(list(arms)==[1,2,3,4] and matches[0].start()==0 and all(a.end()==b.start() for a,b in zip(matches,matches[1:])) and
      re.fullmatch(r"_ => unreachable!\(\s*\),\n\}\n\}\n\}\n?",dispatch[matches[-1].end():]) is not None,
      "different exact generated scalar dispatcher arm roster")
 need(arms[1]==["t_1 = Cut::read_scalar_4();","t_2 = (0i64);","t_3 = (t_1 <= t_2);",
               "pc = if t_"+str(t[0]["inputs"][0])+" { "+str(t[0]["targets"][0])+" } else { "+str(t[0]["targets"][1])+" };"] and
      arms[2]==["t_4 = false;","return t_"+str(t[1]["inputs"][0])+".clone();"] and
      arms[3]==["pc = "+str(t[2]["targets"][0])+";"] and
      arms[4][-3:]==["t_10 = Cut::read_scalar_4();","t_11 = (t_9 > t_10);","return t_"+str(t[3]["inputs"][0])+".clone();"] and
      all("Cut::" not in line for line in arms[4][:-3]) and code.count("Cut::")==2,
      "different generated scalar guard/return/second-read dispatcher")

def source_controls(repo,p,assets):
 # The old successful source receipt is used only for its verifier
 # definitions; no Go compiler/application or old workflow is replayed.
 prior_path=repo/PRIOR;old_bytes=physical(prior_path)
 need(git_blob(old_bytes)==PRIOR_BLOB and git(repo,"show","HEAD:"+PRIOR)==old_bytes,"different exact prior source-only verifier")
 old=runpy.run_path(str(prior_path),run_name="retained_original_scalar_source_verifier")
 r=json.loads(assets["record-size-fragment.json"])
 need(r["declaration"]==p["root"] and r["rust_fragment"].encode()==assets["record-size.rs"] and
      r["cut_trait_rust"].encode()==assets["go_root_observation_abi.rs"] and r["runtime_sources"]==[],
      "different complete exact retained scalar source/trait manifest")
 class ProbeError(ValueError):pass
 def old_need(ok,why):
  if not ok:raise ProbeError(why)
 ns={"need":old_need,"ProbeError":ProbeError}
 focus={"bodies":[r["declaration"]]}
 def old_check(r):
  ir={"read_only_scalar":r["read_only_scalar"],"fragment":{"status":"fragment_rendered","receipt":r}}
  summary,files=old["check_fragment"](ns,ir,focus)
  need(summary["status"]=="fragment_rendered" and files is not None,"different exact historical source receipt matcher")
  return summary
 old_check(r);verify_dispatch(p,r,r["rust_fragment"],old["scalar_code"])
 bad=copy.deepcopy(r)
 anchor="pc = if t_3 { 2 } else { 3 };"
 need(bad["rust_fragment"].count(anchor)==1,"different exact copied dispatcher negative seam")
 bad["rust_fragment"]=bad["rust_fragment"].replace(anchor,"pc = if t_3 { 3 } else { 2 };",1)
 bad["rust_sha256"]=digest(bad["rust_fragment"].encode())
 old_check(bad)
 try:verify_dispatch(p,bad,bad["rust_fragment"],old["scalar_code"])
 except ValueError as e:need(str(e)=="different generated scalar guard/return/second-read dispatcher","different copied rehashed dispatcher refusal")
 else:raise ValueError("copied swapped semantic dispatcher accepted")
 return r,{"actual_verified_dispatcher":True,"copied_swapped_guard_old_serialized_accept_new_refuse":True}

def expected():
 need(len(CASES)==20 and len({x[0] for x in CASES})==20 and all(0<=n<=U32MAX and I64MIN<=v<=I64MAX for _,n,v in CASES),"different independent stable boundary case roster")
 rows=[(label,n,v,(v>0 and n+20>v)) for label,n,v in CASES]
 lookup={label:ok for label,n,v,ok in rows}
 need(lookup["maximum-below"] and not lookup["maximum-equal"] and not lookup["maximum-above"] and
      lookup["default-over"] and not lookup["default-equal"] and not lookup["zero-disabled"],"different actual independent boundary arithmetic")
 data="".join(f"{label}|{n}|{v}|{str(ok).lower()}\n" for label,n,v,ok in rows).encode()
 need(pin(data)=={"bytes":665,"sha256":"cc78d4491e195ec54acb67651fdb1a9fdfb52fda7d7152358d738ecfff354fc4"},"different exact independent stable reference transcript")
 return data

def run(stage,result,label,args,cwd,env,timeout):
 need(label not in result["commands"],"duplicate execution role")
 rec={"status":"attempted"};result["commands"][label]=rec
 try:p=subprocess.run([str(a) for a in args],cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=timeout)
 except subprocess.TimeoutExpired as exc:
  rec["status"]="timeout"
  for suffix,b in (("stdout",exc.stdout or b""),("stderr",exc.stderr or b"")):put(stage/(label+"."+suffix),b[:1<<20]);rec[suffix]=pin(b)
  raise ValueError("actual "+label+" timed out")
 rec.update({"status":p.returncode,"stdout":pin(p.stdout),"stderr":pin(p.stderr)})
 for suffix,b in (("stdout",p.stdout),("stderr",p.stderr)):put(stage/(label+"."+suffix),b[:4<<20])
 need(len(p.stdout)<=4<<20 and len(p.stderr)<=4<<20,"different bounded "+label+" output")
 return p

def exact_sources(root,files):
 need({str(p.relative_to(root)) for p in root.rglob("*") if p.is_file()}==set(files) and
      all(physical(root/n)==b for n,b in files.items()),"different complete staged source bytes")

def native(stage,result,private,go,originals,root,header,want):
 src=private/"native-src";src.mkdir()
 driver=b"""package main
import (
 "fmt"
 "treedb.dev/internal/limits"
 "treedb.dev/internal/valuelog"
)
func main() {
 for _,x:=range []struct{label string;n uint32;limit int64}{
"""
 driver+=("".join("  {%s,%d,%d},\n"%(json.dumps(label),n,limit) for label,n,limit in CASES)).encode()
 driver+=rb""" } {
  limits.MaxRecordSize=x.limit
  fmt.Printf("%s|%d|%d|%t\n",x.label,x.n,x.limit,valuelog.RGRecordSizeScalar(x.n))
 }
}
"""
 files={
  "go.mod":b"module treedb.dev\n\ngo 1.26.3\n",
  "internal/limits/record.go":originals["internal/limits/record.go"],
  "internal/valuelog/selected.go":b'package valuelog\nimport "treedb.dev/internal/limits"\nconst '+header+b"\n"+root+b"\n",
  "internal/valuelog/wrapper.go":b"package valuelog\nfunc RGRecordSizeScalar(n uint32) bool { return recordSizeExceedsMax(n) }\n",
  "cmd/ref/main.go":driver,
 }
 for name,b in files.items():
  x=src/name;x.parent.mkdir(parents=True,exist_ok=True);put(x,b)
 # Source custody is checked against original declaration slices
 # independently of the isolated wrapper/driver around them.
 selected=files["internal/valuelog/selected.go"]
 need(selected.endswith(header+b"\n"+root+b"\n") and files["internal/limits/record.go"]==originals["internal/limits/record.go"],
      "different byte-exact isolated original Go source")
 for name in ("go-home","go-cache","go-modcache","go-tmp","go-path"):(private/name).mkdir()
 env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(private/"go-home"),"TMPDIR":str(private/"go-tmp"),"LC_ALL":"C","TZ":"UTC",
      "GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","GOTOOLCHAIN":"local",
      "GOTELEMETRY":"off","CGO_ENABLED":"0","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
      "GOPATH":str(private/"go-path"),"GOCACHE":str(private/"go-cache"),"GOMODCACHE":str(private/"go-modcache")}
 v=run(stage,result,"go-version",[go,"env","GOVERSION"],src,env,30)
 need(v.returncode==0 and v.stdout==b"go1.26.3\n" and not v.stderr,"different actual pinned Go SDK")
 listing=run(stage,result,"go-list",[go,"list","-deps","-json","./cmd/ref"],src,env,120)
 need(listing.returncode==0 and not listing.stderr,"different actual isolated Go package roster")
 data=listing.stdout.decode();dec=json.JSONDecoder();i=0;local={}
 while i<len(data):
  while i<len(data) and data[i].isspace():i+=1
  if i==len(data):break
  pkg,i=dec.raw_decode(data,i)
  if pkg.get("Standard"):continue
  name=pkg["ImportPath"];need(name not in local and not pkg.get("Error") and not pkg.get("Incomplete"),"different actual isolated package")
  need(not any(pkg.get(k) for k in ("CgoFiles","SFiles","CFiles","CXXFiles","EmbedFiles","SwigFiles","SysoFiles","IgnoredGoFiles","IgnoredOtherFiles")),"unexpected isolated active or ignored non-Go source")
  local[name]=(pkg["Dir"],sorted(pkg["GoFiles"]))
 expected_local={
  "treedb.dev/internal/limits":(str(src/"internal/limits"),["record.go"]),
  "treedb.dev/internal/valuelog":(str(src/"internal/valuelog"),["selected.go","wrapper.go"]),
  "treedb.dev/cmd/ref":(str(src/"cmd/ref"),["main.go"]),
 }
 need(local==expected_local,"different exact local isolated original package/source roster")
 exe=private/"native-original"
 build=run(stage,result,"native-build",[go,"build","-trimpath","-buildvcs=false","-o",exe,"./cmd/ref"],src,env,300)
 need(build.returncode==0 and not build.stderr and exe.is_file(),"actual native original helper compile refused")
 exact_sources(src,files);binary=pin(physical(exe))
 result["native"]={"source_files":{n:pin(b) for n,b in files.items()},"local_packages":sorted(local),"binary":binary,"actual_once":False}
 result["native"]["actual_once"]=True
 result["original_native_executed"]=True
 q=run(stage,result,"native", [exe],src,env,60)
 need(q.returncode==0 and not q.stderr and q.stdout==want,"actual native original scalar mismatch")
 exact_sources(src,files);need(pin(physical(exe))==binary,"different native original binary afterward")

def rust_i64(n):
 if n==I64MIN:return "i64::MIN"
 if n==I64MAX:return "i64::MAX"
 return str(n)+"i64"

def rust(stage,result,private,rustc,r,assets,want,after_both_builds):
 src=private/"rust-src";src.mkdir()
 driver=r'''#![allow(dead_code, non_snake_case, unused_mut, unused_variables, unused_assignments, unused_parens)]
#[path="record-size.rs"] mod root;
mod go_root_observation_abi;
use std::cell::Cell;
thread_local! {
 static VALUES: Cell<[i64;2]> = const { Cell::new([0,0]) };
 static COUNT: Cell<usize> = const { Cell::new(0) };
}
struct Cut;
impl go_root_observation_abi::RootCuts for Cut {
 fn read_scalar_4() -> i64 {
  COUNT.with(|c| {
   let i=c.get();
   assert!(i<2);
   c.set(i+1);
   VALUES.with(|v|v.get()[i])
  })
 }
}
fn observe(n:u32, first:i64, second:i64, want_reads:usize) -> bool {
 VALUES.with(|v|v.set([first,second])); COUNT.with(|c|c.set(0));
 let answer=root::s_1_g_recordSizeExceedsMax::<Cut>(n);
 COUNT.with(|c|assert_eq!(c.get(),want_reads));
 answer
}
fn main() {
 for (label,n,limit) in [
'''
 driver+="".join("  (%s,%du32,%s),\n"%(json.dumps(label),n,rust_i64(limit)) for label,n,limit in CASES)
 driver+=r''' ] {
  let got=observe(n,limit,limit,if limit<=0{1}else{2});
  println!("{}|{}|{}|{}",label,n,limit,got);
 }
 // Separate Rust-only scripted caller state. No emitted stdout.
'''
 driver+="".join(" assert_eq!(observe(%du32,%s,%s,%d),%s);\n"%(n,rust_i64(a),rust_i64(b),count,str(ok).lower()) for n,a,b,ok,count in SCRIPTED)
 driver+="}\n"
 need(r["rust_symbol"]=="s_1_g_recordSizeExceedsMax" and r["scalar_methods"][0]["rust_name"]=="read_scalar_4","different exact generated root/caller ABI")
 files={"record-size.rs":assets["record-size.rs"],"go_root_observation_abi.rs":assets["go_root_observation_abi.rs"],"main.rs":driver.encode()}
 for n,b in files.items():put(src/n,b)
 link=private/"linker";link.mkdir();tools={}
 for n in ("cc","ld","as","gcc","ar","nm","ranlib","strip","objcopy"):
  found=shutil.which(n)
  if found is None and n not in ("cc","ld","as"):continue
  need(found is not None,"missing actual required linker")
  target=Path(found).resolve(strict=True)
  need(target.is_file() and os.access(target,os.X_OK),"different actual linker executable")
  (link/n).symlink_to(target);tools[n]=pin(physical(target))
 need(shutil.which("go",path=str(link)) is None,"Go executable in Rust build/run PATH")
 for n in ("rust-home","rust-tmp"):(private/n).mkdir()
 env={"PATH":str(link),"HOME":str(private/"rust-home"),"TMPDIR":str(private/"rust-tmp"),"LC_ALL":"C","TZ":"UTC"}
 version=run(stage,result,"rust-version",[rustc,"--version","--verbose"],src,env,30)
 need(version.returncode==0 and not version.stderr and version.stdout.startswith(b"rustc 1.93.1 ") and
      b"host: x86_64-unknown-linux-gnu" in version.stdout,"different actual pinned Rust SDK")
 profiles={};binaries={}
 result["rust"]={"go_free":True,"linked_sources":{n:pin(b) for n,b in files.items()},"linker_tools":tools,"profiles":profiles}
 for name,opt in (("debug","0"),("release","3")):
  work=private/name;work.mkdir();exe=work/"record_size"
  args=[rustc,"--edition=2021","--crate-name","record_size","--crate-type","bin","--emit=link,dep-info","--out-dir",work,
        "-C","opt-level="+opt,"-C","debuginfo="+("2" if name=="debug" else "0"),src/"main.rs"]
  build=run(stage,result,name+"-build",args,src,env,300)
  need(build.returncode==0 and exe.is_file(),"actual generated scalar Rust "+name+" compile refused")
  dep=physical(work/"record_size.d");found=[]
  for line in dep.decode().replace("\\\n"," ").splitlines():
   if not line.strip():continue
   target,sep,sources=line.partition(":");need(bool(sep),"different actual rustc dependency rule")
   if (src/Path(target)).resolve()==exe:
    tokens=sources.split();paths=[(src/Path(x)).absolute() for x in tokens]
    need(len(tokens)==len(set(tokens))==len(set(paths)) and all(x.resolve(strict=True)==x and x.is_file() and not x.is_symlink() for x in paths),
         "different canonical duplicate-free linked Rust prerequisites")
    found.append({str(x) for x in paths})
  need(found==[{str(src/n) for n in files}],"different exact complete linked Rust source roster")
  put(stage/(name+".d"),dep)
  binary=pin(physical(exe));binaries[name]=exe
  profiles[name]={"binary":binary,"dep_info":pin(dep),"actual_source_count":len(files),"executed":False}
 def rejoin():
  exact_sources(src,files)
  need(all(pin(physical(exe))==profiles[name]["binary"] for name,exe in binaries.items()),
       "different complete Rust preflight binary custody")
 rejoin()
 result["both_rust_preflight_passed"]=True
 after_both_builds()
 rejoin()
 for name,exe in binaries.items():
  profiles[name]["executed"]=True
  q=run(stage,result,name,[exe],src,env,60)
  need(q.returncode==0 and not q.stderr and q.stdout==want,"actual generated scalar Rust "+name+" mismatch")
  profiles[name]["stable_rows"]=len(CASES)
  profiles[name]["scripted_rust_only_read_count_controls"]=len(SCRIPTED)
  rejoin()

def main():
 ap=argparse.ArgumentParser()
 for name in ("repository","original-source","go","rustc","out"):ap.add_argument("--"+name,type=Path,required=True)
 a=ap.parse_args()
 for x in (a.repository,a.original_source,a.go,a.rustc):
  need(x.is_absolute() and x.resolve(strict=True)==x,"different canonical actual runtime input path")
 stage=a.out
 need(stage.is_absolute() and stage.parent.resolve(strict=True)==stage.parent and not stage.exists() and not stage.is_symlink(),
      "different fresh bounded output directory")
 stage.mkdir();private=stage.with_name(stage.name+"-private")
 need(not private.exists() and not private.is_symlink(),"different fresh private runtime workspace")
 private.mkdir()
 result={"schema":"rg-treedb-original-record-size-scalar-runtime/v1","status":"ERROR","commands":{},
         "original_native_executed":False,"both_rust_preflight_passed":False,"original_writer_replayed":False,
         "original_application_startup":False,"database_opened_or_written":False,"source_compiler_replayed":False,
         "crypto_exercised":False,"go_concurrent_read_race_claim":False}
 try:
  need(sys.platform=="linux" and os.uname().machine=="x86_64","different qualified Linux amd64 host")
  p,assets,originals,root,header=custody(a.repository,a.original_source)
  r,controls=source_controls(a.repository,p,assets)
  result["source_receipt_controls"]=controls
  result["source_assets"]={n:pin(b) for n,b in assets.items()}
  result["original_function"]=pin(root);result["original_header_size_value_spec"]=pin(header)
  result["original_limit_source_file"]=pin(originals["internal/limits/record.go"])
  result["caller_scalar_abi"]=r["scalar_methods"]
  want=expected();put(stage/"expected.stdout",want)
  result["expected"]=pin(want);result["stable_case_count"]=len(CASES)
  result["scripted_rust_only_control_count"]=len(SCRIPTED)
  rust(stage,result,private,a.rustc,r,assets,want,lambda:native(stage,result,private,a.go,originals,root,header,want))
  after=custody(a.repository,a.original_source)
  need(after==(p,assets,originals,root,header),"different checked original/generated source after runtime")
  need(result["native"]["actual_once"] and all(result["commands"][n]["status"]==0 and result["commands"][n]["stdout"]==pin(want) and
       result["commands"][n]["stderr"]==pin(b"") for n in ("native","debug","release")),"different complete actual runtime parity streams")
  result["status"]="PASS"
 except Exception as err:
  result["failure"]=str(err)[:2048]
 raw=json.dumps(result,sort_keys=True,separators=(",",":")).encode()+b"\n";put(stage/"RESULT.json",raw)
 print(json.dumps({"result":result,"result_sha256":digest(raw)},sort_keys=True),flush=True)
 return 0 if result["status"]=="PASS" else 1
if __name__=="__main__":sys.exit(main())
