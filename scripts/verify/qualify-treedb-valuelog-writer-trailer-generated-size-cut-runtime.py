#!/usr/bin/env python3
"""Fresh generated Writer/encoder + generated scalar Cut21, retained native oracle.
No historical writer/native/compiler/reconstruction replay; no disk/crypto path.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import zipfile
import io

OLD_WRITER="scripts/verify/qualify-treedb-valuelog-writer-trailer-original-runtime.py"
OLD_WRITER_BLOB="c2de9c4d8d6ef97ff98d1db6da9da8fabb08425e"
OLD_ENCODER="scripts/verify/qualify-treedb-valuelog-summary-encoder-original-runtime.py"
OLD_ENCODER_SHA="f8d2404e70e6e8f2dc421c1aa91bd16df195aeddee358e5762efa188a04bd102"
HELPER="scripts/verify/qualify-treedb-valuelog-record-size-scalar-runtime.py"
HELPER_BLOB="4f7ee1d0fb560a3daa487622f5b83ae1f32b9200"
HELPER_RUNTIME="docs/evidence/treedb-valuelog-record-size-scalar-runtime-2026-12-28/RUNTIME_PROVENANCE.json"
HELPER_RUNTIME_SHA="accaa71a3eac5d13a3821ea11056461894114c880b3915fb70873077339ca124"
WRITER_RUNTIME="docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/RUNTIME_PROVENANCE.json"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
REF_ZIP={"bytes":22400,"sha256":"120127813b180a9d466492aa48bdb1a9b105b955b305cb4ceb19a78ac1b560d6"}
REF_RESULT={"bytes":21312,"sha256":"00f8a09e18873934b5c5cae7dcfdd1985dc71c38c91dfb955e115acc19a83d70"}
REF_OUTPUT={"bytes":227387,"sha256":"8a46f426a8f8fd41413152fd068a297ca79f7a184da46d8399ba879e2179fed6"}
REF_PLAN={"bytes":51090,"sha256":"9c6cce9da77ab74439fa6421f79f6f80512d09333fab7b19500a052697568a9b"}
OLD_DRIVER={"bytes":6469,"sha256":"dd55b5b631654d47f95d5f0f1c2b171f65af4b7ca2a60adbafdebee196f04b95"}
LEDGER={"bytes":712,"sha256":"d8bc634dc5a3c5870dadddc8c59e58196e4d3407a488515557a9921e988fb430"}
WRITER_INPUT={"bytes":23347868,"sha256":"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6"}
PAGES_INPUT={"bytes":219607,"sha256":"63621216c3124c04dc7be236c19da230637e836d4bb4dd1af83790075ceb8334"}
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
 return runpy.run_path(str(repo/path),run_name="immutable_prior_definitions")
def clean(source):
 need(git(source,"rev-parse","HEAD").decode().strip()==ORIGINAL and
      git(source,"status","--porcelain=v1","--untracked-files=all")==b"","different clean exact original source")

def reference(path):
 raw=physical(path);need(pin(raw)==REF_ZIP,"different exact retained original native Writer oracle archive")
 z=zipfile.ZipFile(io.BytesIO(raw))
 names=z.namelist()
 expected={"RESULT.json","debug.d","debug.stderr","debug.stdout","native.stderr","native.stdout","release.d","release.stderr","release.stdout"}
 need(len(names)==len(set(names))==len(expected) and set(names)==expected and
      all(0<=x.file_size<=1<<20 and not x.is_dir() for x in z.infolist()) and z.testzip() is None,
      "different exact retained native Writer artifact members")
 result=z.read("RESULT.json");need(pin(result)==REF_RESULT,"different retained original Writer RESULT")
 r=json.loads(result);native=z.read("native.stdout")
 need(r["status"]=="PASS" and r["plan"]==REF_PLAN and r["expected_output"]==REF_OUTPUT and r["native"]["run"]=={
      "status":0,"stdout":REF_OUTPUT,"stderr":pin(b"")} and pin(native)==REF_OUTPUT and
      all(z.read(n+".stdout")==native and z.read(n+".stderr")==b"" for n in ("native","debug","release")) and
      not any(r[k] for k in ("database_opened_or_written","whole_writer_startup","source_compiler_replayed","crypto_exercised","compact_decode_exercised","old_writer_replayed","prior_page_reconstruction_replayed")),
      "different successful old native Writer scoped reference")
 return r,native

def prepare(repo,source,writer_input,pages_input,reference_path):
 clean(source)
 prior=defs(repo,OLD_WRITER,blob=OLD_WRITER_BLOB)
 ns=defs(repo,OLD_ENCODER,sha=OLD_ENCODER_SHA)
 helper=defs(repo,HELPER,blob=HELPER_BLOB)
 hp=tracked(repo,HELPER_RUNTIME)
 need(pin(hp)["sha256"]==HELPER_RUNTIME_SHA,"different standalone actual original helper runtime provenance")
 hpr=json.loads(hp);need(hpr["actual"]["status"]=="PASS" and hpr["actual"]["artifact_id"]==18036096109 and
      hpr["scope"]["unchanged_original_function"] and hpr["scope"]["original_native_reference_once"] and
      hpr["scope"]["stable_native_rust_rows"]==20 and hpr["scope"]["rust_only_scripted_read_count_per_profile"]==4 and
      not hpr["scope"]["original_writer_executed"],"different actual qualified standalone scalar helper")
 hprov,ha,_,_,_=helper["custody"](repo,source)
 h=json.loads(ha["record-size-fragment.json"])
 need(hpr["generated"]["files"]=={n:pin(v) for n,v in ha.items()} and hpr["generated"]["caller_scalar_abi"]==h["scalar_methods"],
      "different actual runtime helper source receipt")
 wp=json.loads(tracked(repo,WRITER_RUNTIME))
 need(wp["actual_dedicated"]["artifact"]=={"id":18025860751,**REF_ZIP,
      "retention_expires":"2027-01-11T05:41:45Z","raw_archive_preserved_in_git":False} and
      wp["actual_dedicated"]["result"]==REF_RESULT and wp["actual_dedicated"]["plan_digest"]==REF_PLAN and
      wp["actual_dedicated"]["exact_expected_output"]==REF_OUTPUT and wp["scope"]["native_references"]==1,
      "different prior Writer actual runtime custody")
 ea,e=ns["source_assets"](repo,source)
 wa={n:ns["pinned"](repo/prior["WREL"]/n,tuple(v)) for n,v in prior["WPINS"].items()}
 need(all(tracked(repo,prior["WREL"]+"/"+n)==b for n,b in wa.items()),"different exact durable Writer generated source")
 w=json.loads(wa["writer-fragment.json"])
 need(w["status"]=="fragment_rendered" and w["schema"]=="go2rust-focused-root-cut-rust-fragment/v1" and len(w["cuts"])==4 and len(w["records"])==3 and
      not w["application_authority"] and not w["cut_implementation_authority"],"different actual bounded generated Writer receipt")
 need(w["rust_sha256"]==pin(wa["writer.rs"])["sha256"] and w["rust_types_sha256"]==pin(wa["go_memory_types.rs"])["sha256"] and
      w["cut_trait_sha256"]==pin(wa["go_root_cut_abi.rs"])["sha256"],"different exact generated Writer asset receipt")
 for cut in w["cuts"]:
  row=cut["declaration"];raw=git(source,"show","HEAD:"+row["go_file"])
  need(pin(raw)["sha256"]==row["go_sha256"] and pin(raw[row["go_start"]:row["go_end"]])["sha256"]==row["declaration_sha256"] and
       physical(source/row["go_file"])==raw,"different exact Writer original cut source declaration")
 need([x["rust_name"] for x in w["cuts"]]==["cut_9","cut_12","cut_13","cut_21"] and w["cuts"][1]["declaration"]==e["root"],
      "different original Writer explicit cut roster")
 size=w["cuts"][3]
 need(size["declaration"]==h["declaration"]==hprov["root"] and size["instance"]==5 and size["symbol"]==21 and size["calls"]==1 and
      size["params"]==h["params"]==[{"go_type":"uint32","rust_type":"u32"}] and
      size["results"]==h["results"]==[{"go_type":"bool","rust_type":"bool"}] and h["rust_symbol"]=="s_1_g_recordSizeExceedsMax" and
      h["runtime_sources"]==[] and h["cuts"]==[] and h["records"]==[] and not h["cut_implementation_authority"],
      "different exact generated scalar replacement cut identity/ABI")
 ws=w["caller_state"]["scalar_read_cuts"];hs=h["scalar_methods"]
 keys=("go_owner","variable","go_type","declaration_file","declaration_file_sha256","declaration_sha256","declaration_start","declaration_end")
 need(len(ws)==len(hs)==1 and ws[0]["rust_name"]=="read_scalar_19" and ws[0]["symbol"]==19 and
      hs[0]["rust_name"]=="read_scalar_4" and hs[0]["symbol"]==4 and ws[0]["calls"]==hs[0]["calls"]==2 and
      ws[0]["result"]==hs[0]["result"]=={"go_type":"int64","rust_type":"i64"} and
      all(ws[0]["declaration_and_first_read"][k]==hs[0]["declaration_and_first_read"][k] for k in keys) and
      ws[0]["declaration_and_first_read"]["go_owner"]=="treedb.dev/internal/limits" and ws[0]["declaration_and_first_read"]["variable"]=="MaxRecordSize",
      "different exact shared Go mutable limit identity across distinct physical cut ABI namespaces")
 need(wa["writer.rs"].count(b"Cut::cut_21(t_83.clone())")==1 and ha["record-size.rs"].count(b"Cut::read_scalar_4()")==2,
      "different unchanged generated direct Writer size cut/actual helper read sites")
 wr=w["records"][0];er=e["records"][0]
 need(wr["disposition"]=="complete_checked_data_record" and wr["go_type"]==er["go_type"]=="treedb.dev/internal/valuelog.Record" and
      wr["rust_name"]=="Record_3" and er["rust_name"]=="Record_5" and
      [{k:v for k,v in x.items() if k!="disposition"} for x in wr["fields"]]==er["fields"],
      "different exact prior complete Record ABI bridge")
 parser=ns["pinned"](repo/ns["PARSER"],ns["PARSER_PIN"]);need(tracked(repo,ns["PARSER"])==parser,"different retained bounded parser")
 need(pin(physical(writer_input))==WRITER_INPUT and pin(physical(pages_input))==PAGES_INPUT,"different exact old Writer and expanded page input artifacts")
 pages,trailers=ns["get_pages"](pages_input,writer_input)
 plan,expected,facts=prior["model"](ns,pages,trailers)
 ref,native=reference(reference_path)
 need(pin(plan)==REF_PLAN and pin(expected)==REF_OUTPUT and native==expected and facts==ref["cases"] and
      [pin(x) for x in trailers]==ref["actual_four_trailers"] and ref["generated_writer_sources"]=={n:pin(b) for n,b in wa.items()} and
      ref["generated_encoder_sources"]=={n:pin(b) for n,b in ea.items()},
      "different actual same old native input/model/source/output receipt")
 return prior,ns,wa,ea,ha,parser,w,h,plan,native,facts,trailers,ref

def expected_ledger(plan,facts):
 case_rows=[x.split("\t") for x in plan.decode().splitlines() if x.startswith("case\t")]
 need(len(case_rows)==len(facts)==24 and len({x["case"] for x in facts})==24,"different old Writer case roster")
 rows=[];calls=0;reads=0;direct=0
 for p,f in zip(case_rows,facts):
  need(len(p)==14 and p[1]==f["case"] and [int(x) for x in p[13].split(",")]==[f["encoder_cut_calls"],f["scalar_reads"],f["size_cut_calls"]],
       "different same old Writer case/model identity")
  count=f["size_cut_calls"];direct+=f["scalar_reads"];calls+=count
  if count:
   need(count==1 and f["ok"] and f["returned"] is not None,"different exact expected reached size cut")
   n=int(p[9])+f["returned"]["bytes"]+4;limit=int(p[8]);helper_reads=1 if limit<=0 else 2
   need(0<=n<=4294967295 and not(limit>0 and 20+n>limit),"different expected exact size helper argument/result")
   reads+=helper_reads
   rows.append((p[1],f["scalar_reads"],1,n,helper_reads,"false"))
  else:
   need(not f["ok"],"different expected unreached size cut")
   rows.append((p[1],f["scalar_reads"],0,"-",0,"-"))
 need(calls==13 and reads==18 and direct==20 and sum(x[2]==0 for x in rows)==11 and
      [x for x in rows if x[0]=="max_body_exact"]==[("max_body_exact",1,1,4294967295,1,"false")],
      "different complete exact writer/helper separate read/call ledger")
 data=("\n".join("|".join(map(str,x)) for x in rows)+"\n").encode()
 need(pin(data)==LEDGER,"different independently pinned expected complete Cut21 actual ledger")
 return data,rows

def old_driver(prior,ns):
 old=ns["RUST_DRIVER"];anchor="mod go_memory_types;"
 need(old.count(anchor)==1 and old.count("fn main(){")==1,"different exact prior driver source definitions")
 wrapper=("mod writer_types { include!(\"writer-types.rs\"); } "
          "mod encoder_types { include!(\"encoder-types.rs\"); } "
          "mod go_memory_types { pub use crate::writer_types::{Record_3,Record_14,Record_691}; "
          "pub use crate::encoder_types::{Record_6,Record_10,Record_11,Record_20,Record_21,Record_26,Record_27,Record_30,Record_31,Record_33,Record_34,Record_42,Record_43}; "
          "pub type Record_5 = Record_3; } "
          "mod go_root_cut_abi; mod writer;")
 data=old.split("fn main(){")[0].replace(anchor,wrapper)+prior["RUST_TAIL"]
 need(pin(data.encode())==OLD_DRIVER,"different actual prior complete Writer driver bytes")
 return data

def driver(prior,ns):
 old=old_driver(prior,ns);s=old;changes=[]
 def replace(a,b):
  nonlocal s
  need(s.count(a)==1,"different exact old adapter patch seam")
  s=s.replace(a,b,1);changes.append((a,b))
 replace("static SIZE:Cell<u64>=const{Cell::new(0)};}",
         "static SIZE:Cell<u64>=const{Cell::new(0)};static SIZE_ARG:Cell<Option<u32>>=const{Cell::new(None)};static SIZE_RESULT:Cell<Option<bool>>=const{Cell::new(None)};static SIZE_READS:Cell<u64>=const{Cell::new(0)};}")
 replace("fn cut_21(n:u32)->bool{SIZE.with(|x|x.set(x.get()+1));let m=LIMIT.with(Cell::get);m>0&&20+i64::from(n)>m}",
         "fn cut_21(n:u32)->bool{SIZE.with(|x|x.set(x.get()+1));SIZE_ARG.with(|x|assert!(x.replace(Some(n)).is_none()));let answer=record_size_generated::root::s_1_g_recordSizeExceedsMax::<Cut>(n);SIZE_RESULT.with(|x|assert!(x.replace(Some(answer)).is_none()));answer}")
 replace("fn tail(x:&Slice<u8>)->String",
         "impl record_size_generated::go_root_observation_abi::RootCuts for Cut{fn read_scalar_4()->i64{SIZE_READS.with(|x|x.set(x.get()+1));LIMIT.with(Cell::get)}}\nfn tail(x:&Slice<u8>)->String")
 replace("let mut pages:Vec<Slice<u8>>=Vec::new();",
         "let mut pages:Vec<Slice<u8>>=Vec::new();let mut size_ledger=String::new();")
 replace("for x in [&CALLS,&VISITS,&ALLOWS,&READS,&ENCODE,&SIZE]{x.with(|v|v.set(0));}",
         "for x in [&CALLS,&VISITS,&ALLOWS,&READS,&ENCODE,&SIZE,&SIZE_READS]{x.with(|v|v.set(0));}SIZE_ARG.with(|x|x.set(None));SIZE_RESULT.with(|x|x.set(None));")
 replace("let initial=snap(&out);",
         'let arg=SIZE_ARG.with(Cell::get).map(|x|x.to_string()).unwrap_or_else(||"-".to_string());let result=SIZE_RESULT.with(Cell::get).map(|x|x.to_string()).unwrap_or_else(||"-".to_string());size_ledger.push_str(&format!("{}|{}|{}|{}|{}|{}\\n",p[1],READS.with(Cell::get),SIZE.with(Cell::get),arg,SIZE_READS.with(Cell::get),result));\n let initial=snap(&out);')
 replace(" }}\n",
         " }\n use std::io::Write;let ledger_path=std::env::args().nth(1).expect(\"missing test-owned cut ledger output\");let mut ledger=std::fs::OpenOptions::new().write(true).create_new(true).open(ledger_path).expect(\"fresh test ledger\");ledger.write_all(size_ledger.as_bytes()).expect(\"write test ledger\");\n}\n")
 inverse=s
 for a,b in reversed(changes):
  need(inverse.count(b)==1,"different unique exact old adapter inverse seam");inverse=inverse.replace(b,a,1)
 need(inverse==old and "m>0&&20+i64::from(n)>m" not in s and
      s.count("record_size_generated::root::s_1_g_recordSizeExceedsMax::<Cut>(n)")==1 and s.count("fn read_scalar_19()")==1 and
      s.count("fn read_scalar_4()")==1,"different exact one generated replacement hand-cut adapter")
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

def rust(stage,private,rustc,prepared,ledger,result):
 prior,ns,wa,ea,ha,parser,w,h,plan,native,facts,trailers,ref=prepared
 scalar_src=private/"scalar-src";scalar_src.mkdir()
 scalar_files={"record-size.rs":ha["record-size.rs"],"go_root_observation_abi.rs":ha["go_root_observation_abi.rs"],
               "lib.rs":b'#![allow(dead_code, non_snake_case, unused_mut, unused_variables, unused_assignments, unused_parens)]\n#[path="record-size.rs"] pub mod root;\npub mod go_root_observation_abi;\n'}
 for name,b in scalar_files.items():put(scalar_src/name,b)
 writer_src=private/"writer-src";writer_src.mkdir()
 shared=("go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs")
 need(all(wa[n]==ea[n] for n in shared),"different exact common generated runtime bytes")
 files={n:wa[n] for n in shared}
 files.update({n:ea[n] for n in ("root.rs","closure.rs","go_root_observation_abi.rs")})
 files.update({"encoder-types.rs":ea["go_memory_types.rs"],"writer-types.rs":wa["go_memory_types.rs"],"writer.rs":wa["writer.rs"],"go_root_cut_abi.rs":wa["go_root_cut_abi.rs"],"leaf_read.rs":parser})
 files["main.rs"]=driver(prior,ns)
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
                 "writer_staged_sources":{n:pin(b) for n,b in files.items()},"old_writer_driver":OLD_DRIVER,"profiles":profiles}
 for name,opt in (("debug","0"),("release","3")):
  work=private/name;work.mkdir();rlib=work/"librecord_size_generated.rlib";exe=work/"writer_trailer"
  common=[rustc,"--edition=2021","--emit=link,dep-info","--out-dir",work,"-C","opt-level="+opt,"-C","debuginfo="+("2" if name=="debug" else "0")]
  p,sb=ns["record"](stage,name+"-scalar-build",common+["--crate-name","record_size_generated","--crate-type=rlib",scalar_src/"lib.rs"],scalar_src,env,300)
  need(p.returncode==0 and rlib.is_file(),"actual generated scalar rlib "+name+" compile refused")
  sdep,sraw=verify_dep(work/"record_size_generated.d",rlib,scalar_src,scalar_files,[])
  put(stage/(name+"-scalar.d"),sraw);sh=pin(physical(rlib))
  p,wb=ns["record"](stage,name+"-writer-build",common+["--crate-name","writer_trailer","--crate-type=bin","--extern","record_size_generated="+str(rlib),
       "-L","dependency="+str(work),writer_src/"main.rs"],writer_src,env,300)
  need(p.returncode==0 and exe.is_file(),"actual generated Writer linked scalar "+name+" build refused")
  wdep,wraw=verify_dep(work/"writer_trailer.d",exe,writer_src,files,[rlib]);put(stage/(name+"-writer.d"),wraw)
  need(pin(physical(rlib))==sh,"different actual linked scalar rlib after Writer build")
  binaries[name]=(rlib,exe)
  profiles[name]={"scalar_build":sb,"writer_build":wb,"scalar_rlib":sh,"writer_binary":pin(physical(exe)),
                  "scalar_dep_info":sdep,"writer_dep_info":wdep,"linked_extern":sh,"run_attempted":False}
 def rejoin():
  exact_sources(scalar_src,scalar_files);exact_sources(writer_src,files)
  for name,(rlib,exe) in binaries.items():
   need(pin(physical(rlib))==profiles[name]["scalar_rlib"] and pin(physical(exe))==profiles[name]["writer_binary"],"different exact staged scalar rlib or Writer binary")
 rejoin()
 result["both_rust_profiles_preflight_passed"]=True
 for name,(rlib,exe) in binaries.items():
  out=private/(name+"-cut21-ledger.tsv");need(not out.exists() and not out.is_symlink(),"different fresh test-owned ledger output")
  profiles[name]["run_attempted"]=True
  q=subprocess.run([str(exe),str(out)],cwd=writer_src,env=env,input=plan,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=180,check=False)
  run={"status":q.returncode,"stdout":pin(q.stdout),"stderr":pin(q.stderr)}
  profiles[name]["run"]=run
  put(stage/(name+".stdout"),q.stdout[:4<<20]);put(stage/(name+".stderr"),q.stderr[:1<<20])
  need(q.returncode==0 and not q.stderr and q.stdout==native,"actual fresh linked generated Writer "+name+" differs from retained original native")
  actual=physical(out);put(stage/(name+"-cut21-ledger.tsv"),actual[:64<<10])
  need(actual==ledger,"actual linked generated Writer "+name+" size-cut argument/result/read ledger mismatch")
  profiles[name]["actual_size_cut_ledger"]=pin(actual);profiles[name]["actual_case_count"]=24
  rejoin()
 return {"writer_driver":pin(files["main.rs"]),"scalar_wrapper":pin(scalar_files["lib.rs"])}

def main():
 ap=argparse.ArgumentParser()
 for n in ("repository","original-source","writer","composed","native-reference","rustc","out"):ap.add_argument("--"+n,type=Path,required=True)
 a=ap.parse_args()
 for path in (a.repository,a.original_source,a.writer,a.composed,a.native_reference,a.rustc):
  need(path.is_absolute() and path.resolve(strict=True)==path,"different exact physical runtime input")
 stage=a.out;need(stage.is_absolute() and stage.parent.resolve(strict=True)==stage.parent and not stage.exists() and not stage.is_symlink(),"different fresh composition stage")
 stage.mkdir();private=stage.with_name(stage.name+"-private");need(not private.exists() and not private.is_symlink(),"different fresh private composition workspace");private.mkdir()
 result={"schema":"rg-treedb-writer-trailer-generated-size-cut-runtime/v1","status":"ERROR","original_native_replayed":False,
         "old_writer_replayed":False,"prior_page_reconstruction_replayed":False,"source_compiler_replayed":False,
         "database_opened_or_written":False,"whole_writer_startup":False,"crypto_exercised":False,"compact_decode_exercised":False,
         "both_rust_profiles_preflight_passed":False}
 try:
  need(sys.platform=="linux" and os.uname().machine=="x86_64","different qualified Linux amd64 host")
  prepared=prepare(a.repository,a.original_source,a.writer,a.composed,a.native_reference)
  prior,ns,wa,ea,ha,parser,w,h,plan,native,facts,trailers,ref=prepared
  ledger,ledger_rows=expected_ledger(plan,facts)
  put(stage/"retained-native.stdout",native);put(stage/"expected-cut21-ledger.tsv",ledger)
  result.update({"retained_native_reference":REF_ZIP,"retained_native_result":REF_RESULT,"retained_native_output":pin(native),"same_plan":pin(plan),
                 "same_actual_four_trailers":[pin(b) for b in trailers],"identical_prior_case_count":len(facts),
                 "prior_original_native_once":True,"actual_generated_scalar_source":{n:pin(b) for n,b in ha.items()},
                 "cut21":{"writer_artifact_cut":w["cuts"][3],"generated_helper_declaration":h["declaration"],
                          "generated_helper_symbol":h["rust_symbol"],"shared_live_limit_identity":True,"handwritten_numeric_predicate_remaining":False,
                          "direct_writer_scalar_symbol":19,"generated_helper_scalar_symbol":4,"direct_writer_reads":20,"generated_helper_reads":18,"reached_generated_helper_calls":13,"unreached_cases":11,
                          "expected_ledger":pin(ledger),"columns":["case","writer_direct_scalar_reads","size_cut_calls","actual_u32_argument","helper_scalar_reads","helper_bool_result"],
                          "expected_rows":ledger_rows},
                 "retained_native_compared":False,"remaining_hand_boundaries":["caller-owned allowsCompactLeafLogPayload boolean","nil-only fail-closed sealSummaryAt; no crypto","bounded expanded leaf parser/type/pointer traversal and classification/CRC/template adapters; compact decode fail closed"],
                 "scope":"same prior bounded in-memory Writer+encoder with nil cipher/expanded pages and one generated scalar Cut21 replacement; all other explicit hand boundaries remain"})
  result["actual_driver_bridge"]=rust(stage,private,a.rustc,prepared,ledger,result)
  after=prepare(a.repository,a.original_source,a.writer,a.composed,a.native_reference)
  # Rejoin the actual immutable data/plan/receipts, not the loaded module
  # objects or definitions registry identities. No old execution.
  need(after[2:]==prepared[2:],"different exact final source/input/native reference receipt")
  result["retained_native_compared"]=True;result["status"]="PASS"
 except Exception as err:
  result["failure"]=str(err)[:2048]
 raw=json.dumps(result,sort_keys=True,separators=(",",":")).encode()+b"\n";put(stage/"RESULT.json",raw)
 print(json.dumps({"result":result,"result_sha256":pin(raw)["sha256"]},sort_keys=True),flush=True)
 return 0 if result["status"]=="PASS" else 1
if __name__=="__main__":sys.exit(main())
