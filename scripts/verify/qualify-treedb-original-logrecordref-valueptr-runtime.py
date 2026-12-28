#!/usr/bin/env python3
"""Exact isolated original TreeDB page ValuePtr/LogRecordRef declarations, ordinary Go and Rust parity."""
import argparse, hashlib, importlib.util, json, os, re, shutil, stat, subprocess, tempfile
from pathlib import Path, PurePosixPath

ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
PACKAGE="treedb.dev/engine/page"
COMMAND="cmd/rg-leafptr-probe/main.go"
ENTRY="./cmd/rg-leafptr-probe"
COMMAND_PACKAGE="treedb.dev/cmd/rg-leafptr-probe"
DRIVER_PIN={"bytes":2496,"sha256":"18ee5615c5c0c6f3ebf1e6633bdc16716778fd7db9864eb2d6cc17dacfb6ae7a"}
SOURCE_PINS={
 "engine/page/page.go":(11054,"fa4c8cffe1867a3d27013114be62233a4c87cce7","912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40"),
 "engine/page/child_ref.go":(4466,"b67896ef0819271935013d5bd0bf0ca0c1935eeb","6a1981d159a54c2d245aa6035bd39bc73a942bbfa12a852972e6276fe9fd602f"),
 "engine/page/value_ptr_flags.go":(3420,"b0ae9af515fd01ba4c42b30161f87af6f26c7f83","0693297e92a3f68a81ef7ac5981f0f9cb1491faf5ebd44b2b7cac12c6f971141"),
 "engine/page/value_log.go":(513,"ab4b274c28c386ede931f045b0a6dafb9d8bd70c","5daa429d4be36177e181de4a8cf10bab96fa8bd39d852b53de53c422dbfb9e03"),
}
CHILD_SPANS=[
 ("type","LogRecordRef",776,1035,"eddbbb3f643e352f23f58a2554da707c94d16044bcc18761bb8439522d3cc1c8"),
 ("type","LeafLogPtr",1169,1199,"0ce8e6397f48493914eb0b82a33070191466be79118fc028a37d37874438de64"),
 ("const","LeafLogPtrSubIndexMask+LeafLogPtrFlagKnownNoValuePtrs",1350,1886,"9d1e33bf3e167e8e6f2a8a7a45c5a0b18641b889caec259cfb061274f0004cb1"),
 ("method","LogRecordRef.ValueLogFileID",2981,3067,"8b657f8da8fc7c51836a6ecc014948c0f454e4036c7310db0102c0b4ed623470"),
 ("method","LogRecordRef.RecordLength",3069,3187,"4ae73f6eacba4bfcb9a2124c971cda6f56fdc88b14791123e77107423f414985"),
 ("method","LogRecordRef.IsGrouped",3189,3299,"d9cddb0ac5eaf8951ab9258381083df392d7f889ffeabe36830193332171be24"),
 ("method","LogRecordRef.GroupedSubIndex",3301,3405,"3992ef59c9cd7bef32031b5e42d7f992c3f03de8cd460ab4721b108d9d2b7bca"),
 ("method","LogRecordRef.HasKnownNoValuePtrs",3407,3518,"0669742123615bf8e039b449e5c5366e66013c8af155b54ddd5dca779a9f5d3a"),
 ("method","LogRecordRef.WithKnownNoValuePtrs",3520,3729,"20adc5c9dfd00f27c61ba96fdb5d3996539e68d0d3266c544042c046d5586b68"),
 ("method","LogRecordRef.ValuePtr",3731,4058,"31fcfb22ac20fa70f7f9cf72e77dfe96d44c12e2870e044dd14e72d21a2bb886"),
]
PAGE_SPANS=[("type","ValuePtr",2137,2206,"e08ca9405e47350d669c861e60140a61cfe2d1c2b31b181ca495203858251f18")]
EXPECTED={"bytes":287879,"sha256":"dcd6b90ad03a879a5b2068f9e3daf7da8e7cc91c9126987b0998191e3f7e7d9d","rows":1806}
HELPER_SHA="cb63c1c124df0cce9ad6cdbe813b1f7e65bf3542312b0dac748a031638205b4f"
GO_ENV={"GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","GOTOOLCHAIN":"local","GOTELEMETRY":"off","CGO_ENABLED":"0","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","LC_ALL":"C","TZ":"UTC"}
def need(ok,why):
 if not ok:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+bytes(1)+b).hexdigest()
def physical(p):
 p=Path(p);need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact physical regular file")
 return p.read_bytes()
def put(p,b):
 p.parent.mkdir(parents=True,exist_ok=True)
 with p.open("xb") as f:f.write(b)
def tree(root):
 need(root.is_absolute() and root.resolve(strict=True)==root and root.is_dir(),"different exact physical inventory root")
 out={};total=0
 for q in root.rglob("*"):
  need(not q.is_symlink() and q.resolve(strict=True)==q and (q.is_dir() or q.is_file()),"different ordinary generated regular project")
  if q.is_dir():continue
  b=physical(q);name=q.relative_to(root).as_posix();total+=len(b)
  need(name not in out and 0<=len(b)<=32<<20 and total<=128<<20 and len(out)<1024,"different bounded ordinary source inventory")
  out[name]=pin(b)
 return out
def git(root,*args):
 x=subprocess.run(["git","--no-replace-objects","-C",str(root),*args],capture_output=True,check=False)
 need(x.returncode==0 and not x.stderr,"different exact original source Git query")
 return x.stdout
def source_inputs(original,driver):
 need(git(original,"rev-parse","HEAD").strip().decode()==ORIGINAL and git(original,"status","--porcelain=v1","--untracked-files=all")==b"","different clean exact original TreeDB source")
 original_mod=physical(original/"go.mod")
 need((len(original_mod),git_blob(original_mod),sha(original_mod))==(1613,"01d10380cb96f256d108836a4a5dce102752068d","679b967af91fa4bd4ddcbe4da953fb069c840d9d1abc07e39c4bdfaa13154bdd") and original_mod.startswith(b"module treedb.dev\n\ngo 1.26.0\n") and pin(driver)==DRIVER_PIN,"different exact original module owner/language version or authored driver")
 source={};declarations=[];receipt={"go.mod":{"original":pin(original_mod),"git_blob":git_blob(original_mod),"full_original_file":False,"isolated_module_owner_and_language_version_only":True}}
 for n,(size,blob,h) in SOURCE_PINS.items():
  b=physical(original/n);need((len(b),git_blob(b),sha(b))==(size,blob,h) and git(original,"rev-parse","HEAD:"+n).strip().decode()==blob,"different exact pinned original page source")
  spans=PAGE_SPANS if n.endswith("/page.go") else CHILD_SPANS if n.endswith("/child_ref.go") else None
  if spans is None:
   extract=b;selected=[(m.group(1).decode(),m.start(),b.index(b"\n}",m.start())+2) for m in re.finditer(rb"(?m)^func ([A-Za-z0-9_]+)\(",b)]
   for name,start,end in selected:declarations.append((n,"function",name,start,end))
   receipt[n]={"original":pin(b),"git_blob":blob,"full_original_file":True,"callable_spans":[{"name":name,"start":start,"end":end,"sha256":sha(b[start:end])} for name,start,end in selected]}
  else:
   extract=b"package page\n\n";rows=[]
   for kind,name,start,end,h in spans:
    q=b[start:end];need(sha(q)==h and start<end<=len(b),"different exact original Go declaration bytes")
    off=len(extract);extract+=q+b"\n\n"
    rows.append({"kind":kind,"name":name,"original_start":start,"original_end":end,"sha256":h,"isolated_start":off,"isolated_end":off+len(q)})
    if kind!="const":
     if kind=="type":need(q.startswith(b"type "),"different exact original type syntax")
     declarations.append((n,kind,name,off+(5 if kind=="type" else 0),off+len(q)))
   receipt[n]={"original":pin(b),"git_blob":blob,"full_original_file":False,"isolated_declaration_spans":rows}
  source[n]=extract
 source["go.mod"]=b"module treedb.dev\n\ngo 1.26.0\n"
 source[COMMAND]=driver
 start=driver.index(b"func main()");end=driver.rindex(b"\n}")+2
 declarations.append((COMMAND,"function","main",start,end))
 def row(n,kind,name,start,end):
  owner=COMMAND_PACKAGE if n==COMMAND else PACKAGE
  prefix={"method":"go.method/v1:","function":"go.func/v1:","type":"go.type/v1:"}[kind]
  b=source[n]
  return {"id":prefix+owner+"#"+name,"kind":kind,"go_package":owner,"go_file":n,"go_sha256":sha(b),"declaration_start":start,"declaration_end":end,"declaration_sha256":sha(b[start:end])}
 rows=[row(*x) for x in declarations]
 need(CounterKind(rows)=={"type":3,"method":7,"function":11},"different exact selected original 17 callable declarations plus authored driver and 3 type metadata rows")
 return source,rows,receipt
def CounterKind(rows):
 from collections import Counter
 return dict(Counter(x["kind"] for x in rows))
def oracle():
 hints=[0,1,3586,0x007fffff,0x00800000,0x03ffffff,0xffffffff]
 pos=(26,27,28,29,31,24,25,23)
 def encoded(value,sub):
  return value%2**23+2**30+sum(2**bit for j,bit in enumerate(pos) if (sub//2**j)%2)
 def line(*args):return " ".join("true" if x is True else "false" if x is False else str(x) for x in args)+"\n"
 lines=[]
 for i in range(256):
  for j,hint in enumerate(hints):
   raw=encoded(hint,i);length=hint%2**23;off=0x0102030405060708+i*16+j
   file=(i+1)|0x80000000
   lines.append(line("g",i,j,hint,raw,length,i,True,False,True,length==0,encoded(hint,i^0xa5),length,True,i,i|0x200,False,i|0x300,True,i|0x200,False,file,off,raw,file))
 raws=[0,1,0x007fffff,0x00800000,0x03000000,0x03ffffff,0x80000011,0x83ffffff,0x3c000023]
 for j,raw in enumerate(raws):
  length=raw%2**26
  lines.append(line("u",j,raw,length,0,False,raw>=2**31,True,length==0,raw|2**31,length,False,0xa5,True,0x2a5,False,0x3a5,0x80000123,j+4,raw,0x80000123))
 for j,id in enumerate([0,1,0x7fffffff,0x80000000,0xffffffff]):
  lines.append(line("f",j,id,id>=2**31,id|2**31,id%2**31))
 out="".join(lines).encode("ascii")
 need({**pin(out),"rows":len(lines)}==EXPECTED,"different independently pinned original integer/flag oracle")
 return out

def load_coverage(repo):
 raw=physical(repo/"scripts/verify/verify-original-declaration-coverage.py")
 need(sha(raw)==HELPER_SHA,"different exact existing independent source-map helper")
 ns={"__name__":"authenticated_declaration_coverage_definitions"}
 exec(compile(raw,str(repo/"scripts/verify/verify-original-declaration-coverage.py"),"exec"),ns,ns)
 return ns["verify_original_declaration_coverage"]
def generated_coverage(src,out,files,decls,coverage):
 actual=tree(out)
 need(not any(n.endswith(".go") or "manual_adapter" in n or "go_manual_" in n or "go2rust-manual-" in n or n=="go2rust-generated-ownership.json" for n in actual),"unexpected handwritten/Go input in ordinary generated selected page source")
 typed=json.loads(physical(out/"go2rust-typed-ir.json"));manifest=json.loads(physical(out/"go2rust-manifest.json"))
 need(typed["backend"]==manifest["backend"]=="typed-ir" and typed["legacy_fallback"] is False and typed["packages"]==2 and typed["files"]==5 and all(type(typed[x]) is int and typed[x]>0 for x in ("functions","blocks","operations")),"different ordinary exact typed-IR source/body census")
 counterparts={};owners={n:(COMMAND_PACKAGE if n==COMMAND else PACKAGE) for n in files if n.endswith(".go")}
 need(len(manifest["files"])==len(owners)==5,"different explicit complete Go counterpart census")
 for row in manifest["files"]:
  n,path=row["go"],row["rust"]
  need(n in owners and n not in counterparts and row["package"]==owners[n] and row["role"]=="production" and row["sha256"]==sha(files[n]) and path not in counterparts.values() and path.endswith(".rs") and path in actual,"different exact selected original Go counterpart")
  need(physical(out/path).startswith(("// Typed Go source counterpart: "+n+"\n").encode()),"different physical generated counterpart header")
  counterparts[n]=path
 sm=json.loads(physical(out/"go2rust-rust-source-map.json"))
 need(set(sm)=={"schema","scope","emitted_functions","ownership","files","unmapped_intervals"} and sm["schema"]=="go2rust-rust-source-map/v1" and sm["scope"]=="emitted" and sm["emitted_functions"]==typed["functions"],"different actual ordinary emitted physical source-map")
 ownership=sm["ownership"];need(ownership["schema"]=="go2rust-generated-ownership/v1" and set(ownership)=={"schema","files"},"different actual generated ownership schema")
 own={}
 for q in ownership["files"]:
  name=q["path"];role=q["role"]
  need(name not in own and name in actual and role in ("generated","go_counterpart") and pin(physical(out/name))=={"bytes":q["bytes"],"sha256":q["sha256"]},"different exact actual physical source ownership")
  base={"path","role","owner","bytes","sha256"}
  if role=="generated":need(set(q)==base and q["owner"]=="compiler","different generated runtime asset ownership")
  else:need(set(q)==base|{"input","input_role","input_sha256"},"different actual source counterpart owner row")
  own[name]=q
 need(set(own)|{"go2rust-rust-source-map.json"}==set(actual) and {n for n,v in own.items() if v["role"]=="go_counterpart"}==set(counterparts.values()) and len({n.lower() for n in actual})==len(actual),"different exact complete generated ownership census")
 for n,path in counterparts.items():
  q=own[path];need(q["owner"]==owners[n] and q["input"]==n and q["input_role"]=="production" and q["input_sha256"]==sha(files[n]),"different exact original selected source owner")
 ranges,unmapped=sm["files"],sm["unmapped_intervals"]
 need([r["path"] for r in ranges]==sorted(counterparts.values()),"different actual source-map file census")
 intervals={p:[] for p in counterparts.values()};num=0
 for f in ranges:
  need(f["sha256"]==own[f["path"]]["sha256"],"different actual source-map counterpart bytes")
  for row in f["ranges"]:
   need(row["ownership"]=="generated_body","different actual original emitted body ownership")
   intervals[f["path"]].append((row["rust_start"],row["rust_end"]));num+=1
 for row in unmapped:
  need(row["path"] in intervals and row["reason"] in ("synthetic_package_initializer","synthetic_lexical_frame"),"different explicitly unclaimed synthetic body")
  intervals[row["path"]].append((row["rust_start"],row["rust_end"]));num+=1
 need(num==sm["emitted_functions"],"different actual complete emitted physical body census")
 for path,rows in intervals.items():
  prior=0
  for start,end in sorted(rows):
   need(type(start) is int and type(end) is int and prior<=start<end<=actual[path]["bytes"],"different complete nonoverlapping physical emitted region")
   prior=end
 proof=coverage(src,out,decls,counterparts,ranges,ownership["files"])
 need(proof["status_counts"]=={"source_type_metadata_only":3,"generated_body":18} and proof["original_callable_declarations"]==proof["original_covered_callable_declarations"]==18 and not proof["additional_mapped_declarations_not_counted"],"different exact 17 original callable and one authored driver physical emitted bodies")
 # Keep actual independent normalized declaration coverage; do not infer
 # output from symbol names or source counterpart alone.
 import copy
 controls={}
 for k in ("changed_original_span","changed_original_method_identity"):
  bad=copy.deepcopy(ranges)
  exact=next(x for f in bad for x in f["ranges"] if x["declaration_id"]=="go.method/v1:"+PACKAGE+"#LogRecordRef.ValuePtr")
  if k=="changed_original_span":exact["go_start"]+=1
  else:exact["declaration_id"]="go.method/v1:"+PACKAGE+"#LogRecordRef.GroupedSubIndex"
  try:coverage(src,out,decls,counterparts,bad,ownership["files"])
  except ValueError as e:need(str(e)=="different exact original declaration range for stable mapped owner","different independent copied physical source-map control failure")
  else:raise ValueError("accepted copied inconsistent original physical source map")
  controls[k]=True
 need(physical(out/"Cargo.toml")==b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n' and physical(out/"Cargo.lock")==b'# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',"different exact dependency-free ordinary generated Rust project")
 need("src/main.rs" in actual and not any(n in {"build.rs","src/lib.rs",".cargo","rust-toolchain","rust-toolchain.toml"} or n.startswith((".cargo/","src/bin/","examples/","tests/","benches/")) for n in actual),"different single ordinary generated Rust entry")
 return {"physical_declaration_coverage":proof,"copied_controls":controls,"generated_file_inventory":actual,"counterparts":counterparts,"typed_ir":typed,"source_map":pin(physical(out/"go2rust-rust-source-map.json"))}
def execute(stage,name,argv,cwd,env,timeout):
 ask={"argv":[str(x) for x in argv],"cwd":str(cwd),"timeout":timeout,"environment":env}
 put(stage/(name+".request.json"),(json.dumps(ask,sort_keys=True)+"\n").encode())
 try:
  proc=subprocess.Popen(ask["argv"],cwd=cwd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 except OSError as e:
  result={"launch_started":False,"outcome":"launch_refused","error":type(e).__name__}
  put(stage/(name+".status.json"),(json.dumps(result,sort_keys=True)+"\n").encode())
  raise ValueError("actual launch refused "+name) from e
 timed=False
 try:out,err=proc.communicate(timeout=timeout)
 except subprocess.TimeoutExpired:
  timed=True;proc.kill();out,err=proc.communicate()
 need(len(out)<=8<<20 and len(err)<=8<<20,"different bounded actual subprocess stream extent")
 put(stage/(name+".stdout"),out);put(stage/(name+".stderr"),err)
 result={"launch_started":True,"outcome":"timeout" if timed else "exited","status":proc.returncode,"stdout":pin(out),"stderr":pin(err)}
 put(stage/(name+".status.json"),(json.dumps(result,sort_keys=True)+"\n").encode())
 need(not timed,"actual subprocess timeout "+name)
 return result,out,err
def rust_env(private):
 link=private/"rust-link";link.mkdir();home=private/"rust-home";home.mkdir();tmp=private/"rust-tmp";tmp.mkdir()
 tools={}
 for name in ("cc","gcc","as","ld","ar"):
  q=shutil.which(name);need(q is not None,"missing approved native linker tool")
  p=Path(q).resolve(strict=True);(link/name).symlink_to(p);tools[name]={"path":str(p),**pin(physical(p))}
 need(shutil.which("go",path=str(link)) is None,"different Go-free Rust linker path")
 return {"PATH":str(link),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"},tools
def deps(path,exe,generated,expected):
 raw=physical(path);need(0<len(raw)<=256<<10,"different bounded actual direct Rust dep-info")
 lines=raw.decode().replace("\\\n"," ").splitlines()
 target=[]
 for line in lines:
  key,sep,rest=line.partition(":")
  if sep and key==str(exe):target.append(rest.split())
 need(len(target)==1 and len(target[0])==len(set(target[0])),"different exact actual single linked executable dependency rule")
 actual=set()
 for token in target[0]:
  p=Path(token);need(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and p.is_relative_to(generated),"different actual direct Rust absolute generated dependency")
  actual.add(p.relative_to(generated).as_posix())
 need(actual==expected,"different complete actual Rust linked source roster")
 return {"target":exe.name,**pin(raw),"sources":sorted(actual)}
def main():
 p=argparse.ArgumentParser()
 for n in ("original","compiler","go","rustc","driver","out"):p.add_argument("--"+n,required=True,type=Path)
 a=p.parse_args();repo=Path(__file__).resolve(strict=True).parents[2]
 need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists() and not a.out.is_relative_to(a.original),"different fresh isolated original page proof extent")
 private=Path(tempfile.mkdtemp(prefix=".original-page-pointer-private-",dir=a.out.parent));stage=Path(tempfile.mkdtemp(prefix=".original-page-pointer-proof-",dir=a.out.parent))
 scope={"original_source_commit":ORIGINAL,"isolated_selected_declarations_not_full_original_package":True,"old_writer_reexecuted":False,"database_opened_or_written":False,"full_original_application_executed":False,"original_compiler_replay":False}
 phase="source_receipt"
 try:
  driver=physical(a.driver);files,decls,receipt=source_inputs(a.original,driver);expected=oracle()
  src=private/"source";src.mkdir()
  for n,b in files.items():put(src/n,b)
  input_pins={n:pin(b) for n,b in files.items()};need(tree(src)==input_pins,"different exact isolated source file inventory")
  put(stage/"SOURCE-CUSTODY.json",(json.dumps({"source":receipt,"isolated_inputs":input_pins,"explicit_declarations":decls,"authored_driver":pin(driver)},sort_keys=True,indent=2)+"\n").encode())
  go=a.go;compiler=a.compiler;rustc=a.rustc
  go_home=private/"go-home";go_home.mkdir();go_tmp=private/"go-tmp";go_tmp.mkdir();go_cache=private/"go-cache";go_cache.mkdir();go_path=private/"go-path";go_path.mkdir();go_modcache=go_path/"pkg"/"mod";go_modcache.mkdir(parents=True)
  env={**GO_ENV,"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(go_home),"TMPDIR":str(go_tmp),"GOCACHE":str(go_cache),"GOPATH":str(go_path),"GOMODCACHE":str(go_modcache)}
  tool_pins={k:pin(physical(v)) for k,v in (("go",go),("compiler",compiler),("rustc",rustc))}
  phase="pinned_go_profile"
  v,stdout,stderr=execute(stage,"go-version",[go,"version"],src,env,30)
  need(v["status"]==0 and stdout==b"go version go1.26.3 linux/amd64\n" and not stderr,"different actual pinned Go profile")
  phase="ordinary_source_first"
  generated=stage/"generated"
  x,stdout,stderr=execute(stage,"translate",[compiler,"translate","--backend","typed-ir","--source",src,"--package",ENTRY,"--tests","omit","--postprocess","none","--rust-source-map","--out",generated],src,env,180)
  need(x["status"]==0 and generated.is_dir(),"actual ordinary selected original page source emission refused")
  coverage=generated_coverage(src,generated,files,decls,load_coverage(repo))
  put(stage/"PHYSICAL-COVERAGE.json",(json.dumps(coverage,sort_keys=True,indent=2)+"\n").encode())
  need(tree(src)==input_pins,"different exact isolated selected source after translation")
  phase="single_actual_original_native"
  native=private/"native"
  b,_,_=execute(stage,"native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",native,ENTRY],src,env,120);need(b["status"]==0,"actual original isolated native build refused")
  nativepin=pin(physical(native));n,ns,ne=execute(stage,"native-run",[native],src,env,60)
  need(n["status"]==0 and not ns and ne==expected,"different actual original page native transcript")
  need(pin(physical(native))==nativepin and tree(src)==input_pins,"different exact isolated native source/binary custody")
  detached=private/"source-detached";src.rename(detached);need(not src.exists() and tree(detached)==input_pins,"different detached actual original source")
  clean,linkers=rust_env(private)
  v,rs,rust_err=execute(stage,"rust-version",[rustc,"--version","--verbose"],private,clean,30)
  need(v["status"]==0 and not rust_err and rs.startswith(b"rustc 1.93.1 ") and b"host: x86_64-unknown-linux-gnu" in rs,"different actual pinned Rust compiler")
  actual={}
  generated_rs={k for k in coverage["generated_file_inventory"] if k.endswith(".rs")}
  for label,opt in (("debug","0"),("release","3")):
   phase="fresh_go_free_rust_"+label
   target=private/label;target.mkdir();exe=target/"go2rust_output";d=target/"go2rust_output.d"
   x,_,_=execute(stage,label+"-build",[rustc,"--edition=2021","--crate-name","go2rust_output","-C","opt-level="+opt,"--emit=link,dep-info","--out-dir",target,generated/"src/main.rs"],target,clean,180)
   need(x["status"]==0,"actual fresh ordinary generated Rust compile refused "+label)
   exe_pin=pin(physical(exe));dep=deps(d,exe,generated,generated_rs);put(stage/(label+"-linked.d"),physical(d))
   r,so,se=execute(stage,label+"-run",[exe],private,clean,60)
   need(r["status"]==0 and not so and se==expected,"different actual ordinary generated Rust native parity "+label)
   need(pin(physical(exe))==exe_pin and deps(d,exe,generated,generated_rs)==dep and tree(generated)==coverage["generated_file_inventory"],"different unchanged exact linked source/binary after Rust execution")
   actual[label]={"build":x,"run":r,"binary":exe_pin,"dep_info":dep}
  need(tree(detached)==input_pins and git(a.original,"status","--porcelain=v1","--untracked-files=all")==b"" and all(pin(physical(v))==tool_pins[k] for k,v in (("go",go),("compiler",compiler),("rustc",rustc))) and all(pin(physical(q["path"]))=={k:q[k] for k in ("bytes","sha256")} for q in linkers.values()),"different exact original/isolated source and native tool custody")
  result={"schema":"rg-ordinary-original-page-logrecordref-valueptr/v1","outcome":"actual_selected_original_page_declarations_native_Rust_debug_release","source":receipt,"authored_driver":pin(driver),"original_callable_declarations":17,"authored_callable_declarations":1,"grouped_cases":1792,"ungrouped_cases":9,"file_id_cases":5,"expected":EXPECTED,"coverage":coverage,"native":{"build":b,"run":n,"binary":nativepin},"rust":actual,"tool_pins":tool_pins,"linker_pins":linkers,**scope}
  put(stage/"RESULT.json",(json.dumps(result,sort_keys=True,indent=2)+"\n").encode());stage.rename(a.out)
  print(json.dumps({"result_sha256":sha(physical(a.out/"RESULT.json")),"outcome":result["outcome"],"expected":EXPECTED,"native":result["native"],"rust":actual,"coverage_counts":coverage["physical_declaration_coverage"]["status_counts"],"copied_controls":coverage["copied_controls"],**scope},sort_keys=True))
 except Exception as e:
  failed={"outcome":"original_selected_page_boundary_refused","phase":phase,"first_reason":str(e),**scope}
  if stage.exists():
   if not (stage/"RESULT.json").exists():put(stage/"RESULT.json",(json.dumps(failed,sort_keys=True)+"\n").encode())
   if not a.out.exists():stage.rename(a.out)
  print(json.dumps(failed,sort_keys=True),flush=True);raise
if __name__=="__main__":main()
