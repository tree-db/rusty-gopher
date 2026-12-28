#!/usr/bin/env python3
"""Native isolated original guarded Writer method vs retained generated Rust.
No old compiler/application startup, persistent data, storage or crypto execution.
"""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys

ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
EVIDENCE="docs/evidence/treedb-valuelog-leaf-compact-eligibility-2026-12-28"
PROVENANCE_SHA="43ee3a2dc00385429605569812d365ca35fd22f7758b13b338d89853cfa6d4aa"
PRIOR="scripts/verify/qualify-treedb-valuelog-leaf-compact-eligibility-lexical-fragment.py"
PRIOR_BLOB="172c65b86e1d036d16ad8ceec7d2599598163c8f"
ADAPTER="internal/compiler/runtime/go_native_byte_lexical.rs"
ADAPTER_PIN=(8584,"b9bfc14af7e81c632308ec50125cbd5da5f8074c4afbfc9f0a3746dd86a72448","32c56377d94c9ceb04e3455bba9050061a21477a")
PINS={
 "go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
 "go_root_observation_abi.rs":(445,"fc260486700707c52935ac3b661e90d60ecc1bb1519081da7e5f2c3e3591fe70"),
 "leaf-compact-fragment.json":(53001,"be5fc3acffe95fb53449741488383183d95d17a59b141941305b899b43b0cbba"),
 "leaf-compact.rs":(9737,"e8374dbf2a30db8e78555edb51304b9534340d0227019aa6dd3f1ad6d6de192d")
}
IDS=(0x0,0x7f7fffff,0x7f800000,0xff7fffff,0xff800000,0xffffffff)
PATHS=(
 ("empty",bytes.fromhex("")),
 ("root",bytes.fromhex("2f")),
 ("all_slashes",bytes.fromhex("2f2f2f2f")),
 ("only_leaf",bytes.fromhex("6c6561665f766c6f67")),
 ("absolute_only_leaf",bytes.fromhex("2f6c6561665f766c6f67")),
 ("relative",bytes.fromhex("6c6561665f766c6f672f78")),
 ("absolute_fast",bytes.fromhex("2f6c6561665f766c6f672f78")),
 ("dot_tail",bytes.fromhex("2f6c6561665f766c6f672f2e")),
 ("dotdot_tail",bytes.fromhex("2f6c6561665f766c6f672f2e2e")),
 ("empty_tail",bytes.fromhex("2f6c6561665f766c6f672f")),
 ("duplicate_slash",bytes.fromhex("2f6c6561665f766c6f672f2f78")),
 ("clean_earlier",bytes.fromhex("2f666f6f2f2e2e2f6c6561665f766c6f672f78")),
 ("not_leaf",bytes.fromhex("2f6c6561665f766c6f67732f78")),
 ("suffix_false",bytes.fromhex("2f6e6f746c6561665f766c6f672f78")),
 ("relative_parent",bytes.fromhex("2e2e2f6c6561665f766c6f672f78")),
 ("drive_slash",bytes.fromhex("433a2f6c6561665f766c6f672f78")),
 ("drive_backslash",bytes.fromhex("433a5c6c6561665f766c6f675c78")),
 ("double_root",bytes.fromhex("2f2f7365727665722f6c6561665f766c6f672f78")),
 ("raw_nonutf_tail",bytes.fromhex("2f6c6561665f766c6f672ffffe")),
 ("raw_nul_tail",bytes.fromhex("2f6c6561665f766c6f672f0078")),
 ("raw_nonutf_parent",bytes.fromhex("2fff2f6c6561665f766c6f672f78")),
 ("raw_nonutf_name",bytes.fromhex("2f6c6561665f766c6fff2f78")),
 ("dot_parent",bytes.fromhex("2f6c6561665f766c6f672f2e2f78")),
 ("space_tail",bytes.fromhex("2f6c6561665f766c6f672f207820")),
 ("fallback_parent_clean",b"/leaf_vlog/tmp/../x"),
 ("fallback_parent_escape",b"/leaf_vlog/../x"),
)
# The expected root outcome is computed independently by normalizing only
# the lexical parent, not by reimplementing the original positive shortcut.
# The independent caller ledger separately models reached calls.
CUT_KEYS=(
 "go.func/v1:path/filepath#Base","go.func/v1:path/filepath#Dir","go.func/v1:path/filepath#VolumeName",
 "go.func/v1:strings#HasSuffix","go.func/v1:strings#LastIndexByte","go.func/v1:treedb.dev/internal/valuelog#isLeafLogFileID")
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
 need(digest(prov)==PROVENANCE_SHA and git(repo,"show","HEAD:"+EVIDENCE+"/SOURCE_PROVENANCE.json")==prov,"different compact lexical source provenance")
 runtime_proof=physical(d/"RUNTIME-PROVENANCE.json")
 need(git_blob(runtime_proof)=="b7ad74b1c29eb39389b751460a9405452de8d350" and git(repo,"show","HEAD:"+EVIDENCE+"/RUNTIME-PROVENANCE.json")==runtime_proof,"different exact qualified lexical runtime provenance")
 p=json.loads(prov);assets={}
 for n,pair in PINS.items():
  b=physical(d/n);need((len(b),digest(b))==pair and git(repo,"show","HEAD:"+EVIDENCE+"/"+n)==b,"different exact durable generated lexical source")
  assets[n]=b
 need({x.name for x in d.iterdir()}==set(PINS)|{"SOURCE_PROVENANCE.json","RUNTIME-PROVENANCE.json"} and p["source_commit"]==ORIGINAL and
      p["files"]=={n:pin(b) for n,b in assets.items()} and p["qualified_source"]["original_native_executed"] is False and
      p["qualified_source"]["rust_application_built_or_executed"] is False,"different exact generated source-only custody roster")
 clean_original(source);originals={}
 for name,want in p["original_files"].items():
  b=physical(source/name);need(pin(b)=={"bytes":want["bytes"],"sha256":want["sha256"]} and git_blob(b)==want["git_blob"] and
       git(source,"show","HEAD:"+name)==b,"different exact original source selection")
  originals[name]=b
 need(set(originals)=={"internal/valuelog/leaf_page_payload.go","internal/valuelog/reader_mmap.go","internal/valuelog/segment_id.go","engine/page/value_log.go"},
      "different exact pure original source roster")
 selected={}
 for label,row in p["source_spans"].items():
  raw=originals[row["file"]];lo,hi=row["span"];b=raw[lo:hi]
  need(0<=lo<hi<=len(raw) and pin(b)=={"bytes":hi-lo,"sha256":row["sha256"]},"different exact original pure declaration source")
  selected[label]=b
 need(set(selected)=={"root","leaf_dir","leaf_cut","segment_constants","decode_segment","decode_file","page_mask","page_segment"},
      "different selected pure declarations")
 need(selected["root"].startswith(b"func allowsCompactLeafLogPayload(") and selected["leaf_cut"].startswith(b"func isLeafLogFileID(") and
      selected["leaf_dir"]==b'const compactLeafPagePayloadDirName = "leaf_vlog"' and
      selected["page_mask"]==b"const valueLogFileIDMask uint32 = 0x80000000",
      "different actual checked root/leaf cut constant identity")
 adapter=physical(repo/ADAPTER)
 need((len(adapter),digest(adapter),git_blob(adapter))==ADAPTER_PIN and git(repo,"show","HEAD:"+ADAPTER)==adapter,
      "different existing qualified raw-byte hand adapter bytes")
 return p,assets,originals,selected,adapter

def executable_text(raw):
 # Preserve ordinary string literal bytes, mask comments only, and
 # refuse unrelated Rust lexical forms. Bounded source-only receipt.
 need(0<len(raw.encode())<=128<<10,"different bounded emitted lexical source")
 out=[];i=0;depth=0
 while i<len(raw):
  if depth:
   if raw.startswith("/*",i):depth+=1;out.extend("  ");i+=2;continue
   if raw.startswith("*/",i):depth-=1;out.extend("  ");i+=2;continue
   out.append("\n" if raw[i]=="\n" else " ");i+=1;continue
  if raw.startswith("/*",i):depth=1;out.extend("  ");i+=2;continue
  if raw.startswith("//",i):
   end=raw.find("\n",i)
   if end<0:end=len(raw)
   out.extend(" "*(end-i));i=end;continue
  need(raw[i]!="'" and not raw.startswith('r"',i) and not re.match(r'r#+["]',raw[i:i+130]),"unexpected nonordinary lexical Rust token")
  if raw[i]=='"':
   end=i+1
   while end<len(raw) and raw[end]!='"':end+=2 if raw[end]=="\\" else 1
   need(end<len(raw),"unterminated emitted lexical string literal")
   out.append(raw[i:end+1]);i=end+1;continue
  out.append(raw[i]);i+=1
 need(depth==0,"unterminated emitted lexical comment")
 return "".join(out)

def lexical_arms(ir,raw):
 clean=executable_text(raw)
 prefix,sep,dispatch=clean.partition("loop {\nmatch pc {\n")
 need(sep and prefix.endswith("let mut pc: u32 = "+str(ir["entry"])+";\n"),"different executable lexical dispatcher entry")
 matches=list(re.finditer(r"(?m)^([1-9][0-9]*) => \{\n((?:[^\n]*\n)*?)^\}\n",dispatch))
 need([int(m.group(1)) for m in matches]==list(range(1,ir["blocks"]+1)) and matches[0].start()==0 and
      all(a.end()==b.start() for a,b in zip(matches,matches[1:])) and
      dispatch[matches[-1].end():]=='_ => unreachable!("invalid Go IR program counter"),\n}\n}\n}\n',
      "different exact executable lexical dispatcher arms")
 return {int(m.group(1)):[x.strip() for x in m.group(2).splitlines() if x.strip()] for m in matches}

def access_line(op,places):
 def ix(v):return "i64::try_from(t_"+str(v)+".clone()).unwrap_or(-1)"
 if op["op"]=="load":
  place=places[op["places"][0]]
  expr="*(t_"+str(place["base"])+').get(usize::try_from('+ix(place["index"])+').expect("string index out of range")).expect("string index out of range")'
 else:
  base,bound=op["inputs"];low=ix(bound) if op["bound_mask"]==1 else "0i64"
  high=ix(bound) if op["bound_mask"]==2 else 'i64::try_from(__rg_bytes.len()).expect("Go string length overflow")'
  expr="{ let __rg_bytes = &(t_"+str(base)+'); let lo = usize::try_from('+low+').expect("string bounds out of range"); let hi = usize::try_from('+high+').expect("string bounds out of range"); __rg_bytes.get(lo..hi).expect("string bounds out of range").to_vec() }'
 return "t_"+str(op["results"][0])+" = "+expr+";"

def verify_retained_source(ir,r,old):
 # Actual retained checked source and real emitted root, no old
 # compiler/reexecution. These strengthen the independent receipt,
 # not the already-qualified compiler's source proof.
 arms=lexical_arms(ir,r["rust_fragment"])
 for t in ir["terminators"]:
  kind=t["kind"];inputs=t["inputs"];targets=t["targets"];arm=arms[t["block"]]
  need(kind in (1,2,3),"different exact bounded lexical terminator kind")
  if kind==1:line="pc = "+str(targets[0])+";"
  elif kind==2:line="pc = if t_"+str(inputs[0])+" { "+str(targets[0])+" } else { "+str(targets[1])+" };"
  else:line="return t_"+str(inputs[0])+".clone();"
  need(arm and arm[-1]==line and not re.search(r"\b(?:pc|return|break|continue)\b",old["lexical_code"]("\n".join(arm[:-1]))),
       "different effective final lexical emitted arm terminator")
 guarantees={"go.func/v1:strings#LastIndexByte":"-1 <= result < len(input), or -1 when empty",
             "go.func/v1:path/filepath#VolumeName":"Linux: result is empty; in particular len(result) <= len(input)"}
 need({x["cut_key"]:x["guarantee"] for x in r["lexical_contracts"]}==guarantees,
      "different exact lexical caller contract guarantee")
 ops=ir["instruction_rows"];coords={(op["block"],op["index"]):op for op in ops}
 prod={v:op for op in ops for v in op["results"]};places={p["id"]:p for p in ir["place_rows"]};terms={t["block"]:t for t in ir["terminators"]}
 path=ir["formal_rows"][1]["symbol"]
 def reaches(begin,end,avoid=0):
  stack=[begin];seen=set()
  while stack:
   b=stack.pop()
   if b==avoid or b in seen:continue
   if b==end:return True
   seen.add(b);stack.extend(terms[b]["targets"])
  return False
 def along(a,z):return a["index"]<z["index"] if a["block"]==z["block"] else reaches(a["block"],z["block"])
 def dominates(a,z):return along(a,z) and (a["block"]==z["block"] or not reaches(ir["entry"],z["block"],a["block"]))
 def slot(a):
  need(a["op"]=="load" and len(a["places"])==1 and places[a["places"][0]]["kind"]=="symbol","different actual lexical bound origin load")
  return places[a["places"][0]]["symbol"]
 def stores(symbol):
  return [op for op in ops if op["op"]=="store" and len(op["places"])==1 and places[op["places"][0]].get("symbol")==symbol]
 for x in r["lexical_bounds"]:
  site=x["site"];op=coords[(site["block"],site["instruction"])]
  line=access_line(op,places)
  need(arms[site["block"]].count(line)==1,"different executable lexical string access")
  if op["op"]!="slice_view":continue
  base,bound=op["inputs"];sample=prod[base];b=prod[bound]
  if b["op"] in ("binary","len"):b=prod[b["inputs"][0]]
  symbol=x["BoundSymbol"];store_rows=stores(symbol)
  key=x["Contract"]
  candidates=[c for c in ir["calls"] if "go.func/v1:"+c["source"]["target_package"]+"#"+c["source"]["target_name"]==key
              and slot(prod[c["inputs"][0]])==path]
  need(len(store_rows)==len(candidates)==1 and slot(b)==symbol and slot(sample)==path,"different exact lexical bounded reaching caller result")
  store=store_rows[0];call=candidates[0];callop=coords[(call["block"],call["instruction"])]
  owner=prod[call["inputs"][0]]
  known=tuple(old["PRIOR"]["actual_span"](store) or ())
  want=(6803,6840) if key=="go.func/v1:strings#LastIndexByte" else (7343,7378)
  need(known==want and store["inputs"]==call["results"]==callop["results"] and dominates(callop,store) and dominates(store,b) and
       dominates(owner,sample) and not any(along(owner,w) and along(w,sample) for w in stores(path)),
       "different exact lexical bounded reaching caller result")
 # Actual original lexical scalar constants and their executable
 # assignments, including the slash byte and suffix argument to cuts.
 need(not any(a["op"]=="convert" for a in ops),"different retained lexical constant conversion roster")
 for a in ops:
  if a["op"]!="const":continue
  value=a["scalar_constant"];ty=a["type"]
  if ty in ("bool","untyped bool"):need(value in ("true","false"),"different lexical bool literal");expr=value
  elif ty in ("int","byte","uint8"):
   need(re.fullmatch(r"[0-9]+",value) is not None,"different lexical integer literal")
   expr="("+value+("i64" if ty=="int" else "u8")+")"
  elif ty=="string":
   parsed=json.loads(value);need(isinstance(parsed,str) and parsed.isascii(),"different lexical string literal")
   expr="b"+json.dumps(parsed,separators=(",",":"))+".to_vec()"
  else:raise ValueError("different bounded lexical literal type")
  need(arms[a["block"]].count("t_"+str(a["results"][0])+" = "+expr+";")==1,
       "different executable lexical constant producer")
 return True

def source_controls(repo,p,assets):
 prior=repo/PRIOR;raw=physical(prior)
 need(git_blob(raw)==PRIOR_BLOB and git(repo,"show","HEAD:"+PRIOR)==raw,"different exact historical lexical source verifier")
 old={"__file__":str(prior),"__name__":"retained_lexical_fragment_definitions"}
 exec(compile(raw,str(prior),"exec"),old,old)
 r=json.loads(assets["leaf-compact-fragment.json"])
 need(r["declaration"]==p["root"] and r["rust_fragment"].encode()==assets["leaf-compact.rs"] and
      r["cut_trait_rust"].encode()==assets["go_root_observation_abi.rs"] and
      [(x["path"],pin(x["source"].encode())) for x in r["runtime_sources"]]==[("go_memory.rs",pin(assets["go_memory.rs"]))],
      "different exact retained lexical source/trait/runtime manifest")
 class ProbeError(ValueError):pass
 def old_need(ok,why):
  if not ok:raise ProbeError(why)
 ns={"need":old_need,"ProbeError":ProbeError}
 need(digest(json.dumps(p["actual_ir"],sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()+b"\n")=="06e815042d45b6fc7a96b0e5f9ec965193d22cbf83a1b4efebf2e5ec02fc111d","different exact independently retained original physical receipt bytes")
 ir=copy.deepcopy(p["actual_ir"]);focus={"bodies":[r["declaration"]]}
 ir["fragment"]={"status":"fragment_rendered","receipt":r}
 summary,files=old["check_fragment"](ns,ir,focus)
 need(summary["status"]=="fragment_rendered" and files==assets and [x["stable_cut_key"] for x in r["cuts"]]==list(CUT_KEYS),
      "different exact independently validated retained source assets/Cut ABI")
 # Same emitted root and mask/call dispatcher; one rehashed copied
 # swapped guard is not permitted to reach runtime.
 bad=copy.deepcopy(ir);rr=bad["fragment"]["receipt"]
 t=next(t for t in ir["terminators"] if t["kind"]==2)
 cond="pc = if t_"+str(t["inputs"][0])+" { "
 anchor=cond+str(t["targets"][0])+" } else { "+str(t["targets"][1])+" };"
 new=cond+str(t["targets"][1])+" } else { "+str(t["targets"][0])+" };"
 need(rr["rust_fragment"].count(anchor)==1,"different exact copied lexical dispatcher seam")
 rr["rust_fragment"]=rr["rust_fragment"].replace(anchor,new,1);rr["rust_sha256"]=digest(rr["rust_fragment"].encode())
 try:old["check_fragment"](ns,bad,focus)
 except ProbeError as e:need(str(e)=="different exact lexical emitted dispatcher terminator","different rehashed dispatcher control refusal")
 else:raise ValueError("accepted copied wrong lexical dispatcher")
 verify_retained_source(ir,r,old)
 controls={"actual_retained_source_receipt":True,"copied_rehashed_dispatch_refused":True,"actual_strengthened_source_receipt":True}
 def refuse(change,why):
  forged=copy.deepcopy(ir);frag=forged["fragment"]["receipt"]
  change(forged,frag)
  observed,_=old["check_fragment"](ns,forged,focus)
  need(observed["status"]=="fragment_rendered","different historical serialized lexical acceptance control")
  try:verify_retained_source(forged,frag,old)
  except ValueError as e:need(str(e)==why,"different strengthened retained lexical receipt refusal: "+str(e));return True
  raise ValueError("accepted copied retained lexical receipt contradiction")
 def replace_code(frag,old_line,new_line):
  need(frag["rust_fragment"].count(old_line)==1,"different exact copied lexical source seam")
  frag["rust_fragment"]=frag["rust_fragment"].replace(old_line,new_line,1)
  frag["rust_sha256"]=digest(frag["rust_fragment"].encode())
 def extra_jump(forged,frag):
  # Exact actual empty source continuation arm; expected transfer
  # remains once, but the later conflicting write owns execution.
  t=next(t for t in forged["terminators"] if t["kind"]==1 and
         not any(op["block"]==t["block"] for op in forged["instruction_rows"]))
  line="pc = "+str(t["targets"][0])+";"
  anchor=str(t["block"])+" => {\n"+line+"\n}\n"
  replace_code(frag,anchor,str(t["block"])+" => {\n"+line+"\npc = "+str(t["block"])+";\n}\n")
 def stale_bound(forged,frag):
  call=next(c for c in forged["calls"] if c["source"]["target_name"]=="VolumeName")
  stores=[op for op in forged["instruction_rows"] if op["op"]=="store" and op["inputs"]==call["results"]]
  need(len(stores)==1,"different actual volume initializer store")
  stores[0]["inputs"]=copy.deepcopy(call["inputs"])
 def commented_access(forged,frag):
  site=next(x["site"] for x in frag["lexical_bounds"] if x["Basis"]=="nonnegative_last_byte_position_or_successor")
  op=next(a for a in forged["instruction_rows"] if (a["block"],a["index"])==(site["block"],site["instruction"]))
  places={p["id"]:p for p in forged["place_rows"]};line=access_line(op,places)
  alternate="t_"+str(op["results"][0])+" = Vec::new();"
  replace_code(frag,line,"/*"+line+"*/\n"+alternate)
 def changed_guarantee(forged,frag):frag["lexical_contracts"][0]["guarantee"]="arbitrary unchecked guarantee"
 def wrong_slash(forged,frag):
  call=next(c for c in forged["calls"] if c["source"]["target_name"]=="LastIndexByte")
  a=next(op for op in forged["instruction_rows"] if call["inputs"][1] in op["results"])
  need(a["op"]=="const" and a["scalar_constant"]=="47","different actual checked slash literal")
  target="t_"+str(a["results"][0])+" = (47u8);"
  replace_code(frag,target,target.replace("47u8","46u8"))
 controls.update({
  "copied_extra_pc_after_expected_terminator":refuse(extra_jump,"different effective final lexical emitted arm terminator"),
  "copied_stale_volume_store_input":refuse(stale_bound,"different exact lexical bounded reaching caller result"),
  "copied_commented_expected_access":refuse(commented_access,"different executable lexical string access"),
  "copied_wrong_guarantee":refuse(changed_guarantee,"different exact lexical caller contract guarantee"),
  "copied_rehashed_wrong_slash_constant":refuse(wrong_slash,"different executable lexical constant producer")})
 return r,controls

def canonical_parent(raw):
 pos=raw.rfind(b"/")
 parent=raw[:pos+1] if pos>=0 else b""
 rooted=parent.startswith(b"/");stack=[]
 for part in parent.split(b"/"):
  if part in (b"",b"."):continue
  if part==b"..":
   if stack and stack[-1]!=b"..":stack.pop()
   elif not rooted:stack.append(part)
  else:stack.append(part)
 return stack[-1] if stack else (b"/" if rooted else b".")
def oracle(file_id,raw):
 # Removing the value-log marker leaves identical 31-bit segment
 # identity for marked and unmarked IDs; reserve the final lane.
 leaf=0x7f800000<=file_id%0x80000000<=0x7fffffff
 return leaf and bool(raw) and canonical_parent(raw)==b"leaf_vlog"
def reach_ledger(file_id,raw):
 # Independent reach accounting for the exact caller-owned functions.
 # Linux VolumeName is empty, so the second call is not reached.
 if (file_id&0x7fffffff)>>23!=255 or not raw:return (0,0,0,0,0,1)
 last=raw.rfind(b"/") if raw.startswith(b"/") else -1
 suffix=raw[last+1:] if last>=0 else b""
 has=last>len(b"leaf_vlog") and suffix not in (b"",b".",b"..")
 fast=has and raw[:last].endswith(b"/leaf_vlog")
 fallback=int(not fast)
 return (fallback,fallback,fallback,int(has),int(raw.startswith(b"/")),1)

METHOD_EVIDENCE="docs/evidence/treedb-valuelog-writer-compact-eligibility-method-2026-12-28"
METHOD_PROV="f9e49df1a0ff20abc991dd750882257932cd783c1f6acb8253914f9c2b6b959d"
METHOD_PRIOR="scripts/verify/qualify-treedb-valuelog-writer-compact-eligibility-method-metadata-fragment.py"
METHOD_PRIOR_BLOB="e650f6f51a12d3059562ad98ea5eec7602f76dcd"
METHOD_PINS={
 "writer-eligibility.rs":(2733,"49a08214fe563f61a9f7ae13c54be60386ebf9f556fb5b45e9948742ce3fbfbd"),
 "go_memory_types.rs":(267,"1737703a68ecde555a2484402616ee63737ae79f39f7b19ec47211ab96a7d3f8"),
 "go_root_cut_abi.rs":(186,"708311e68c62c61a8c551c0b1db3cbd83f60548c054afdf0dcd0374257540723"),
 "writer-eligibility-fragment.json":(20929,"9531170aeee05b631dcd14aabf66076dba2689d7fe2819916c64bcb56acc9835")}
def method_custody(repo,source,assets,originals,selected):
 d=repo/METHOD_EVIDENCE
 need(d.resolve(strict=True)==d and d.is_dir() and {p.name for p in d.iterdir()}==set(METHOD_PINS)|{"SOURCE_PROVENANCE.json"},"different exact method source custody roster")
 raw=physical(d/"SOURCE_PROVENANCE.json")
 need(digest(raw)==METHOD_PROV and git(repo,"show","HEAD:"+METHOD_EVIDENCE+"/SOURCE_PROVENANCE.json")==raw,"different exact method source provenance")
 p=json.loads(raw);method_assets={}
 for name,pair in METHOD_PINS.items():
  b=physical(d/name);need((len(b),digest(b))==pair and git(repo,"show","HEAD:"+METHOD_EVIDENCE+"/"+name)==b,"different exact durable actual method asset")
  method_assets[name]=b
 callable_path="docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/go_callable.rs"
 b=physical(repo/callable_path)
 need(len(b)==4908 and digest(b)=="c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90" and git_blob(b)=="eb70fa53d8757686ca6398009ed34cc52bdaedf8" and git(repo,"show","HEAD:"+callable_path)==b,"different exact prior actual callable asset")
 method_assets["go_callable.rs"]=b;method_assets["go_memory.rs"]=assets["go_memory.rs"]
 need(p["files"]=={n:pin(b) for n,b in method_assets.items()} and p["source_commit"]==ORIGINAL and p["source_only"] is True,"different exact original method source receipt")
 name="internal/valuelog/writer.go";b=physical(source/name)
 need(pin(b)=={"bytes":111030,"sha256":"685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109"} and git(source,"show","HEAD:"+name)==b,"different exact actual writer source")
 originals[name]=b;method=b[9770:9930]
 need(digest(method)=="19b52f5670a77eec38df3ff361d71701dd8686a031eecdc4d95f70d0baafc3fe" and method.startswith(b"func (w *Writer) allowsCompactLeafLogPayload() bool"),"different exact original method declaration")
 selected["method"]=method
 assets.update(method_assets)
 return p,method_assets

def method_source_controls(repo,source,p,assets,selected):
 prior=repo/METHOD_PRIOR;raw=physical(prior)
 need(git_blob(raw)==METHOD_PRIOR_BLOB and git(repo,"show","HEAD:"+METHOD_PRIOR)==raw,"different exact historical method verifier bytes")
 old=b'frag.get("params")==[]'
 new=b'"params" not in frag'
 need(raw.count(old)==1,"different exact historical strict zero-parameter guard")
 # Exact previously qualified artifact-only normalization, never a compiler run.
 defs={"__file__":str(prior),"__name__":"retained_metadata_fragment_definitions"}
 exec(compile(raw.replace(old,new,1),str(prior),"exec"),defs,defs)
 ir=copy.deepcopy(p["actual_ir"])
 need(pin(json.dumps(ir,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode())=={"bytes":11557,"sha256":"896f7fbd9ce40d20325614399094e9bd9b905a0ec4f3310eaad7b6e32491e39d"},"different independently qualified actual method IR")
 frag=json.loads(assets["writer-eligibility-fragment.json"])
 for k,n in (("rust_fragment","writer-eligibility.rs"),("rust_types","go_memory_types.rs"),("cut_trait_rust","go_root_cut_abi.rs")):frag[k]=assets[n].decode()
 frag["metadata_runtime_sources"]=[{"path":n,"source":assets[n].decode(),"sha256":digest(assets[n])} for n in ("go_memory.rs","go_callable.rs")]
 class ProbeError(ValueError):pass
 def check(ok,why):
  if not ok:raise ProbeError(why)
 def under(root,name):
  x=root/name;need(x.resolve(strict=True)==x and x.is_relative_to(root) and x.is_file(),"different exact original source path");return x
 ns={"need":check,"ProbeError":ProbeError,"under":under}
 actual,summary=defs["fragment_assets"](ns,ir,frag,source)
 need(summary["status"]=="fragment_rendered" and actual==assets and frag["cuts"][0]["declaration"]["declaration_sha256"]==digest(selected["root"]),"different exact actual linked generated Writer and lexical cut source")
 controls=defs["emitted_controls"](ns,ir,frag,source)
 for name,value in (("empty",[]),("null",None),("argument",[{"go_type":"int","rust_type":"i64"}])):
  forged=copy.deepcopy(frag);forged["params"]=value
  try:defs["fragment_assets"](ns,ir,forged,source)
  except ProbeError as e:need(str(e)=="different exact original emitted bool ABI","different provided parameter copied refusal");controls["copied_params_"+name]=True
  else:raise ValueError("accepted copied nonomitted method parameter metadata")
 need(len(controls)==7 and all(v is True for v in controls.values()),"different actual method source control roster")
 return frag,controls

def expected():
 need(len(IDS)==6 and len(PATHS)==26 and len({label for label,_ in PATHS})==26 and len({raw for _,raw in PATHS})==26,"different exact method row roster")
 rows=[(id,label,False,0,(0,0,0,0,0,0,0,0)) for id in (0,0x7f800000) for label in ("nil_root","nil_file")]
 rows += [(id,label,oracle(id,raw),1+at%2,(1,1)+reach_ledger(id,raw)) for at,(id,label,raw) in enumerate((id,label,raw) for id in IDS for label,raw in PATHS)]
 need(len(rows)==160 and sum(x[2] for x in rows)==48,"different independent original method matrix")
 stdout="".join(f"{id:08x}|{label}|{str(ok).lower()}\n" for id,label,ok,_,_ in rows).encode()
 ledger="".join(f"{id:08x}|{label}|{counts[0]}|{counts[1]}|{token}|"+"|".join(map(str,counts[2:]))+"\n" for id,label,_,token,counts in rows).encode()
 counts=[sum(row[4][j] for row in rows) for j in range(8)]
 need(pin(stdout)=={"bytes":4458,"sha256":"97720f57ae83f86695a69a303095f44dd6165838a017ff05204a3d478114a4c5"} and pin(ledger)=={"bytes":6426,"sha256":"d6687c3fc6bd1cc2f6e3598fd6ce9f3db686ecb57b1813cc3fe6b9ec9c4ba5f0"} and counts==[156,156,54,54,54,42,60,156],"different independently cross-calculated method oracle/ledger")
 return stdout,ledger,dict(zip(("metadata_name","direct_lexical")+CUT_KEYS,counts))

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

def native(stage,result,private,go,originals,selected,want):
 src=private/"native-src";src.mkdir()
 driver=rb"""package main
import (
 "encoding/hex"
 "fmt"
 "os"
 "syscall"
 "treedb.dev/internal/valuelog"
)
func handle(base *os.File, raw []byte) *os.File {
 fd,err:=syscall.Dup(int(base.Fd()));if err!=nil{panic(err)}
 f:=os.NewFile(uintptr(fd),string(raw));if f==nil{syscall.Close(fd);panic("nil test handle")};return f
}
func main() {
 for _,id:=range []uint32{0,0x7f800000}{
  fmt.Printf("%08x|nil_root|%t\n",id,valuelog.RGWriterEligibility(id,nil,true))
  fmt.Printf("%08x|nil_file|%t\n",id,valuelog.RGWriterEligibility(id,nil,false))
 }
 first,second,err:=os.Pipe();if err!=nil{panic(err)};defer first.Close();defer second.Close()
 at:=0
 for _,id:=range []uint32{""" + ",".join(str(id) for id in IDS).encode()+b"""} {
  for _,x:=range []struct{label,hex string}{
"""
 driver+=("".join("   {%s,%s},\n"%(json.dumps(label),json.dumps(raw.hex())) for label,raw in PATHS)).encode()
 driver+=rb"""  } {
   raw,err:=hex.DecodeString(x.hex); if err!=nil{panic(err)}
   peer:=[]byte("unselected-peer");if x.label=="absolute_fast"||x.label=="raw_nonutf_tail"{peer=raw}
   a,b:=raw,peer;if at%2!=0{a,b=b,a}
   fa,fb:=handle(first,a),handle(second,b);f:=fa;if at%2!=0{f=fb};at++
   if fa==fb||f.Name()!=string(raw){panic("wrong test handle")}
   ok:=valuelog.RGWriterEligibility(id,f,false)
   if err:=fa.Close();err!=nil{panic(err)};if err:=fb.Close();err!=nil{panic(err)}
   fmt.Printf("%08x|%s|%t\n",id,x.label,ok)
  }
 }
}
"""
 ordered=("leaf_dir","segment_constants","decode_segment","decode_file","leaf_cut","root")
 selected_go=b'package valuelog\nimport ("os";"path/filepath";"strings";"treedb.dev/engine/page")\n'+b"\n\n".join(selected[key] for key in ordered)+b"\n\ntype Writer struct {f *os.File;fileID uint32}\n\n"+selected["method"]+b"\n"
 files={
  "go.mod":b"module treedb.dev\n\ngo 1.26.3\n",
  "engine/page/value_log.go":originals["engine/page/value_log.go"],
  "internal/valuelog/selected.go":selected_go,
  "internal/valuelog/wrapper.go":b"package valuelog\nimport \"os\"\nfunc RGWriterEligibility(id uint32,f *os.File,nilRoot bool) bool { if nilRoot {var w *Writer;return w.allowsCompactLeafLogPayload()};return (&Writer{f:f,fileID:id}).allowsCompactLeafLogPayload() }\n",
  "cmd/ref/main.go":driver,
 }
 for name,b in files.items():
  x=src/name;x.parent.mkdir(parents=True,exist_ok=True);put(x,b)
 need(all(selected_go.count(selected[key])==1 for key in ordered) and selected_go.endswith(selected["method"]+b"\n") and
      all(files["engine/page/value_log.go"].count(selected[key])==1 for key in ("page_mask","page_segment")),
      "different byte-identical isolated original lexical source")
 for name in ("go-home","go-cache","go-modcache","go-tmp","go-path"):(private/name).mkdir()
 env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(private/"go-home"),"TMPDIR":str(private/"go-tmp"),"LC_ALL":"C","TZ":"UTC",
      "GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","GOTOOLCHAIN":"local",
      "GOTELEMETRY":"off","CGO_ENABLED":"0","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
      "GOPATH":str(private/"go-path"),"GOCACHE":str(private/"go-cache"),"GOMODCACHE":str(private/"go-modcache")}
 v=run(stage,result,"go-version",[go,"env","GOVERSION"],src,env,30)
 need(v.returncode==0 and v.stdout==b"go1.26.3\n" and not v.stderr,"different actual pinned Go SDK")
 listing=run(stage,result,"go-list",[go,"list","-deps","-json","./cmd/ref"],src,env,120)
 need(listing.returncode==0 and not listing.stderr,"different actual isolated Go package roster")
 data=listing.stdout.decode();dec=json.JSONDecoder();i=0;local={};standard={}
 while i<len(data):
  while i<len(data) and data[i].isspace():i+=1
  if i==len(data):break
  pkg,i=dec.raw_decode(data,i)
  if pkg.get("Standard"):
   name=pkg["ImportPath"];need(name not in standard and pkg.get("Goroot") is True and not pkg.get("Error") and not pkg.get("Incomplete"),"different actual standard Go package metadata")
   standard[name]=pkg;continue
  name=pkg["ImportPath"];need(name not in local and not pkg.get("Error") and not pkg.get("Incomplete"),"different actual isolated package")
  need(not any(pkg.get(k) for k in ("CgoFiles","SFiles","CFiles","CXXFiles","EmbedFiles","SwigFiles","SysoFiles","IgnoredGoFiles","IgnoredOtherFiles")),"unexpected isolated active or ignored non-Go source")
  local[name]=(pkg["Dir"],sorted(pkg["GoFiles"]))
 expected_local={
  "treedb.dev/engine/page":(str(src/"engine/page"),["value_log.go"]),
  "treedb.dev/internal/valuelog":(str(src/"internal/valuelog"),["selected.go","wrapper.go"]),
  "treedb.dev/cmd/ref":(str(src/"cmd/ref"),["main.go"]),
 }
 need(local==expected_local,"different exact local isolated original package/source roster")
 sdk={
  "strings/strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
  "internal/bytealg/lastindexbyte_generic.go":"632273eb2537352d9c14c6f37bf531bf95ff98431e212a24ce3777f436331c2d",
  "path/filepath/path.go":"eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a",
  "internal/filepathlite/path.go":"dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223",
  "internal/filepathlite/path_unix.go":"91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af",
  "os/path_unix.go":"8a5d4913c2ffd085b54df516e983916ac56c660de9123c0877d57788267861c1",
  "os/file.go":"85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"}
 sdk_paths={}
 for name,sha in sdk.items():
  owner,file=name.rsplit("/",1);pkg=standard.get(owner)
  need(pkg is not None and pkg.get("GoFiles",[]).count(file)==1,"different selected actual native SDK owner/file")
  directory=Path(pkg["Dir"])
  need(directory.is_absolute() and directory.resolve(strict=True)==directory and directory.as_posix().endswith("/src/"+owner),"different actual native SDK directory")
  path=directory/file;need(digest(physical(path))==sha,"different selected actual native SDK source")
  sdk_paths[name]=path
 def rejoin_sdk():need(all(digest(physical(path))==sdk[name] for name,path in sdk_paths.items()),"different actual native SDK source after preflight")
 exe=private/"native-original"
 build=run(stage,result,"native-build",[go,"build","-trimpath","-buildvcs=false","-o",exe,"./cmd/ref"],src,env,300)
 need(build.returncode==0 and not build.stderr and exe.is_file(),"actual native original helper compile refused")
 exact_sources(src,files);binary=pin(physical(exe))
 rejoin_sdk()
 need(digest(physical(sdk_paths["os/file.go"])[2015:2061])=="864ada6f103e2f3a0e490ea8b4490dde145a1f493e6032a738ebf993182efdc1","different exact original os.File.Name declaration")
 result["native"]={"selected_sdk_source_sha256":sdk,"source_files":{n:pin(b) for n,b in files.items()},"local_packages":sorted(local),"binary":binary,"actual_once":False}
 result["native"]["attempted"]=True
 q=run(stage,result,"native", [exe],src,env,60)
 result["native"]["actual_once"]=True
 result["original_native_executed"]=True
 result["original_writer_method_executed"]=True
 need(q.returncode==0 and not q.stderr and q.stdout==want,"actual native original lexical mismatch")
 exact_sources(src,files);rejoin_sdk();need(pin(physical(exe))==binary,"different native original binary afterward")

def rust(stage,result,private,rustc,r,assets,adapter,want,ledger_expected,after_both_builds):
 src=private/"rust-src";src.mkdir()
 names={c["stable_cut_key"]:c["rust_name"] for c in r["cuts"]}
 need(set(names)==set(CUT_KEYS) and r["rust_symbol"]=="s_1_g_allowsCompactLeafLogPayload","different actual generated lexical root/Cut ABI")
 driver=r'''#![allow(dead_code, non_snake_case, unused_mut, unused_variables, unused_assignments, unused_parens)]
#[path="leaf-compact.rs"] mod root;
mod go_root_observation_abi;
#[path="writer-eligibility.rs"] mod writer_root;
mod go_root_cut_abi;
mod go_memory_types;
mod go_callable;
mod go_memory;
mod byte_lexical;
use std::cell::{Cell,RefCell};
use go_memory::Ptr;
use go_memory_types::{Record_4,Record_102};
struct State {id:u32,names:[Vec<u8>;2],tokens:[Ptr<Record_102>;2],selected:usize,metadata:usize,direct:usize}
thread_local!{static STATE:RefCell<Option<State>>=const{RefCell::new(None)};}
thread_local!{static COUNTS:Cell<[usize;6]>=const{Cell::new([0;6])};}
fn reached(j:usize){COUNTS.with(|c|{let mut v=c.get();v[j]+=1;c.set(v)});}
struct Cut;
impl go_root_observation_abi::RootCuts for Cut {
 fn @BASE@(raw:Vec<u8>)->Vec<u8>{reached(0);byte_lexical::base(&raw)}
 fn @DIR@(raw:Vec<u8>)->Vec<u8>{reached(1);byte_lexical::dir(&raw)}
 fn @VOLUME@(_raw:Vec<u8>)->Vec<u8>{reached(2);Vec::new()}
 fn @SUFFIX@(raw:Vec<u8>,suffix:Vec<u8>)->bool{reached(3);byte_lexical::has_suffix(&raw,&suffix)}
 fn @LAST@(raw:Vec<u8>,byte:u8)->i64{reached(4);raw.iter().rposition(|&v|v==byte).map_or(-1,|i|i as i64)}
 fn @LEAF@(id:u32)->bool{reached(5);((id&0x7fffffff)>>23)==255}
}
struct WriterCut;
impl go_root_cut_abi::RootCuts for WriterCut {
 fn metadata_name_6(receiver:Ptr<Record_102>)->Vec<u8>{
  STATE.with(|s|{let mut state=s.borrow_mut();let st=state.as_mut().expect("active metadata row");
    assert!(st.selected>0);let i=st.selected-1;
    assert!(receiver.same(&st.tokens[i]));assert!(!receiver.same(&st.tokens[1-i]));
    st.metadata+=1;st.names[i].clone()})
 }
 fn cut_5(id:u32,raw:Vec<u8>)->bool{
  STATE.with(|s|{let mut state=s.borrow_mut();let st=state.as_mut().expect("active direct row");
    assert_eq!(id,st.id);assert_eq!(raw,st.names[st.selected-1]);assert_eq!(st.metadata,1);st.direct+=1;});
  root::@ROOT@::<Cut>(id,raw)
 }
}
fn row(id:u32,label:&str,raw:&[u8],selected:usize,nil_root:bool,ledger:&mut String){
 let p1=Ptr::new(Record_102);let p2=Ptr::new(Record_102);
 assert!(!p1.same(&p2));
 let mut names=[b"unselected-peer".to_vec(),b"unselected-peer".to_vec()];
 if selected>0{names[selected-1]=raw.to_vec();if label=="absolute_fast"||label=="raw_nonutf_tail"{names[2-selected]=raw.to_vec();}}
 let token=if selected==1{p1.clone()}else if selected==2{p2.clone()}else{Ptr::default()};
 let w=if nil_root{Ptr::default()}else{Ptr::new(Record_4{f_13_g_f:token,f_33_g_fileID:id})};
 STATE.with(|s|{assert!(s.borrow().is_none());*s.borrow_mut()=Some(State{id,names,tokens:[p1,p2],selected,metadata:0,direct:0});});
 COUNTS.with(|c|c.set([0;6]));
 let ok=writer_root::s_1_g_allowsCompactLeafLogPayload::<WriterCut>(w);
 println!("{:08x}|{}|{}",id,label,ok);
 let st=STATE.with(|s|s.borrow_mut().take().unwrap());
 COUNTS.with(|c|{let a=c.get();ledger.push_str(&format!("{:08x}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}\n",id,label,st.metadata,st.direct,st.selected,a[0],a[1],a[2],a[3],a[4],a[5]));});
}
fn main(){
 let path=std::env::args_os().nth(1).expect("ledger path");
 assert_eq!(std::env::args_os().count(),2);
 let mut ledger=String::new();
 let cases:&[(&str,&[u8])]=&[
'''
 driver+="".join(" (%s,&[%s]),\n"%(json.dumps(label),",".join(str(v)+"u8" for v in raw)) for label,raw in PATHS)
 driver+=r''' ];
 for id in [0u32,0x7f800000u32]{
  row(id,"nil_root",b"",0,true,&mut ledger);
  row(id,"nil_file",b"",0,false,&mut ledger);
 }
 let mut at=0usize;
 for id in [@IDS@]{
  for &(name,raw) in cases{
   row(id,name,raw,1+at%2,false,&mut ledger);at+=1;
  }
 }
 std::fs::write(path,ledger).expect("harness caller reach ledger");
}
'''
 for mark,key in zip(("@BASE@","@DIR@","@VOLUME@","@SUFFIX@","@LAST@","@LEAF@"),CUT_KEYS):driver=driver.replace(mark,names[key])
 driver=driver.replace("@IDS@",",".join(str(id)+"u32" for id in IDS)).replace("@ROOT@",r["rust_symbol"])
 need("@" not in driver,"different exact resolved lexical caller adapter ABI")
 files={"leaf-compact.rs":assets["leaf-compact.rs"],"go_root_observation_abi.rs":assets["go_root_observation_abi.rs"],
        "go_memory.rs":assets["go_memory.rs"],"byte_lexical.rs":adapter,"main.rs":driver.encode(),
        **{n:assets[n] for n in ("writer-eligibility.rs","go_root_cut_abi.rs","go_memory_types.rs","go_callable.rs")}}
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
  work=private/name;work.mkdir();exe=work/"leaf_compact"
  args=[rustc,"--edition=2021","--crate-name","leaf_compact","--crate-type","bin","--emit=link,dep-info","--out-dir",work,
        "-C","opt-level="+opt,"-C","debuginfo="+("2" if name=="debug" else "0"),src/"main.rs"]
  build=run(stage,result,name+"-build",args,src,env,300)
  need(build.returncode==0 and exe.is_file(),"actual generated lexical Rust "+name+" compile refused")
  dep=physical(work/"leaf_compact.d");found=[]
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
  need(all(pin(physical(exe))==profiles[name]["binary"] for name,exe in binaries.items()) and all(pin(physical((link/n).resolve(strict=True)))==want for n,want in tools.items()),
       "different complete Rust/linker preflight binary custody")
 rejoin()
 result["both_rust_preflight_passed"]=True
 after_both_builds()
 rejoin()
 for name,exe in binaries.items():
  profiles[name]["attempted"]=True
  ledger=private/(name+"-ledger.tsv");need(not ledger.exists() and not ledger.is_symlink(),"different fresh caller reach ledger path")
  q=run(stage,result,name,[exe,ledger],src,env,60)
  profiles[name]["executed"]=True
  need(q.returncode==0 and not q.stderr and q.stdout==want,"actual generated lexical Rust "+name+" mismatch")
  actual_ledger=physical(ledger);need(len(actual_ledger)<=64<<10,"different bounded actual Rust caller reach ledger")
  put(stage/(name+"-ledger.tsv"),actual_ledger)
  need(actual_ledger==ledger_expected,"different actual Rust caller reach ledger")
  measured=[line.split(b"|") for line in actual_ledger.splitlines()]
  need(len(measured)==160 and all(len(row)==11 and row[4] in (b"0",b"1",b"2") and all(v in (b"0",b"1") for v in row[2:4]+row[5:]) for row in measured),"different actual caller ledger row/schema")
  profiles[name]["actual_rows"]=len(measured)
  profiles[name]["actual_caller_reach_counts"]={"metadata_name":sum(int(row[2]) for row in measured),"direct_lexical":sum(int(row[3]) for row in measured),**{key:sum(int(row[j+5]) for row in measured) for j,key in enumerate(CUT_KEYS)}}
  profiles[name]["caller_reach_ledger"]=pin(actual_ledger)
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
 result={"schema":"rg-treedb-original-writer-compact-eligibility-method-runtime/v1","status":"ERROR","commands":{},
         "original_native_executed":False,"both_rust_preflight_passed":False,"original_writer_method_executed":False,"full_writer_executed":False,"test_owned_anonymous_pipes_only":True,
         "original_application_startup":False,"database_opened_or_written":False,"source_compiler_replayed":False,
         "crypto_exercised":False,"runtime_ledger_rust_only":True,"volume_nonempty_branch_exercised":False}
 try:
  need(sys.platform=="linux" and os.uname().machine=="x86_64","different qualified Linux amd64 host")
  p,assets,originals,selected,adapter=custody(a.repository,a.original_source)
  r,controls=source_controls(a.repository,p,assets)
  mp,ma=method_custody(a.repository,a.original_source,assets,originals,selected)
  mf,mc=method_source_controls(a.repository,a.original_source,mp,ma,selected)
  result["method_source_receipt_controls"]=mc
  result["method_direct_and_metadata_abi"]={"direct":mf["cuts"],"metadata":mf["readonly_metadata_abi"]}
  result["source_receipt_controls"]=controls
  result["source_assets"]={n:pin(b) for n,b in assets.items()}
  result["original_declarations"]={n:pin(b) for n,b in selected.items()}
  result["caller_cut_abi"]=r["cuts"]
  result["hand_adapter_source"]=pin(adapter)
  want,ledger,counts=expected();put(stage/"expected.stdout",want);put(stage/"expected-ledger.tsv",ledger)
  result["expected"]=pin(want);result["expected_caller_reach_ledger"]=pin(ledger);result["expected_caller_reach_counts"]=counts
  result["row_count"]=4+len(IDS)*len(PATHS);result["path_count"]=len(PATHS);result["id_count"]=len(IDS)
  rust(stage,result,private,a.rustc,r,assets,adapter,want,ledger,lambda:native(stage,result,private,a.go,originals,selected,want))
  after=custody(a.repository,a.original_source)
  after_method=method_custody(a.repository,a.original_source,after[1],after[2],after[3])
  need(after_method==(mp,ma) and after==(p,assets,originals,selected,adapter),"different checked original/generated source after runtime")
  need(all(result["rust"]["profiles"][name]["caller_reach_ledger"]==pin(ledger) and result["rust"]["profiles"][name]["actual_caller_reach_counts"]==counts for name in ("debug","release")),
       "different complete measured caller reach ledger")

  need(result["native"]["actual_once"] and all(result["commands"][n]["status"]==0 and result["commands"][n]["stdout"]==pin(want) and
       result["commands"][n]["stderr"]==pin(b"") for n in ("native","debug","release")),"different complete actual runtime parity streams")
  result["status"]="PASS"
 except Exception as err:
  result["failure"]=str(err)[:2048]
 raw=json.dumps(result,sort_keys=True,separators=(",",":")).encode()+b"\n";put(stage/"RESULT.json",raw)
 print(json.dumps({"result":result,"result_sha256":digest(raw)},sort_keys=True),flush=True)
 return 0 if result["status"]=="PASS" else 1
if __name__=="__main__":sys.exit(main())
