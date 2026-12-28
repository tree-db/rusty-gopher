#!/usr/bin/env python3
"""Fresh actual original pendingOuterLeaf helpers and genuine page dependencies."""
import argparse, copy, hashlib, io, json, os, re, shutil, stat, subprocess, tempfile, zipfile
from pathlib import Path, PurePosixPath
OLD_HEAD="254b6c6fee4bd0de556f52dfeea4fdc23c4b48f1"
OLD_SCRIPT="scripts/verify/qualify-treedb-original-logrecordref-valueptr-runtime.py"
OLD_BLOB="50856cd4dc31d8ab6099c295ac7fd3daf1ce19c1"
OLD_DRIVER="scripts/verify/original-logrecordref-valueptr-driver.go.txt"
OLD_DRIVER_BLOB="55854d03899d098c770a186f2b063a4536d228ae"
OLD_PAGE_DIAG=(18011096391,133920,"1a7fe322fdee863f19794d9379997dee633302bfa3332acc77ead56cd0356bf1")
OLD_PAGE_RUST=(18010353671,73929,"877ab40e5a8ce34dad49adda29ddbe30f0c6f70ecb9b7e906a198f152d89f30f")
OLD_PAGE_RESULT="1271ab72d23090861aac1ee700bc896421bd08b9ef5f057c4c79b3619febc01d"
OLD_ROOT_HEAD="565718e74fc11a510d157c764f2953e804cd01b2"
OLD_ROOT_ARCHIVE=(17850994220,278433,"835787b7e776a5e4728588337599e40b7aba2f56cf5d0783f0cf5025f80c4a4c")
ROOT_ROW=b"root\t1\t2\t11\t9\t3\t15\t10\t12611770119823220057"
ROOT_CHILDREN=[(b"",4,0x40000e02),(b"alpha/0161",3594,0x40000c02),(b"beta/0122",6672,0x40000bef),(b"gamma/0081",9731,0x4000090e)]
ORIGINAL_DB="engine/db/maintenance_reachability.go"
DB_PACKAGE="treedb.dev/engine/db";PAGE_PACKAGE="treedb.dev/engine/page"
PROBE="engine/db/pending_outer_leaf_probe.go"
COMMAND="cmd/rg-pending-outer-leaf-probe/main.go"
COMMAND_PACKAGE="treedb.dev/cmd/rg-pending-outer-leaf-probe"
ENTRY="./cmd/rg-pending-outer-leaf-probe"
MAIN=b'package main\n\nimport "treedb.dev/engine/db"\n\nfunc main() { db.PendingOuterLeafProbe() }\n'
DB_PIN=(69585,"bc282aef646e51a73cbfed5f787d8fa6ae37e5e3","53b8c3980d74075abb3b5715df64af69244ccaa95e4a031d6617ca60b5cc2ef8")
DB_SPANS=[
 ("type","pendingOuterLeaf",58033,58228,"98b911c1f17b3fcd3454a977a6d89f83eef508f28016c3dc7a9e3b560b8a167e"),
 ("function","makePendingOuterLeaf",58230,58552,"fd6c43358565f651905d6f0f7ea220c4f0c0b4d733a35fe5f9b7da8d99797fd6"),
 ("method","pendingOuterLeaf.ptr",58554,58765,"0b0cc6a6cb638847c2dd876f9fbd67f48fcb739d354b5729dbdf3d983edc782c"),
 ("method","pendingOuterLeaf.groupedSubIndex",58767,58876,"68479fe7ec77b532b47163dd6cbebf925b6322b004280d4009e8b4422005aebd"),
 ("method","pendingOuterLeaf.leafWeight",58878,58984,"d21ea95e3f93fb32e3386c34f348639b5504ae058d7b6e18997b0bf968aeca19"),
]
TEMPLATE_PIN={"bytes":1755,"sha256":"885ce7c781ef93e0fa75701d1d2e11d3f11cb4d2c3d1e5fa7cfde1788d39a0a1"}
ORACLE={"bytes":4215,"rows":16,"sha256":"6233447063006432dc1f25d6c39459f1593ef0782132d1cb6d6694c03c2641aa"}
def need(x,why):
 if not x:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+bytes(1)+b).hexdigest()
def physical(p):
 p=Path(p);need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact physical regular input")
 return p.read_bytes()
def load_old(root):
 def git(*args):
  z=subprocess.run(["git","--no-replace-objects","-C",str(root),*args],capture_output=True,check=False)
  need(z.returncode==0 and not z.stderr,"different original prior proof Git custody");return z.stdout
 need(git("rev-parse","HEAD").strip().decode()==OLD_HEAD and git("status","--porcelain=v1","--untracked-files=all")==b"","different prior fully qualified exact selected page proof source")
 b=physical(root/OLD_SCRIPT);driver=physical(root/OLD_DRIVER)
 need(git_blob(b)==OLD_BLOB and git_blob(driver)==OLD_DRIVER_BLOB and git("rev-parse","HEAD:"+OLD_SCRIPT).strip().decode()==OLD_BLOB and git("rev-parse","HEAD:"+OLD_DRIVER).strip().decode()==OLD_DRIVER_BLOB,"different exact prior source and authored driver")
 text=b.decode()
 need(text.count('if __name__=="__main__":main()')==1,"different previous definitions-only guard")
 ns={"__name__":"authenticated_prior_selected_page_definitions","__file__":str(root/OLD_SCRIPT)}
 exec(compile(text,str(root/OLD_SCRIPT),"exec"),ns,ns)
 start=text.index("def generated_coverage(");end=text.index("\ndef execute(",start)
 code=text[start:end]
 def replace(a,b):
  nonlocal code
  need(code.count(a)==1,"different prior source coverage specialization seam")
  code=code.replace(a,b)
 replace('typed["packages"]==2 and typed["files"]==5','typed["packages"]==3 and typed["files"]==7')
 replace('owners={n:(COMMAND_PACKAGE if n==COMMAND else PACKAGE) for n in files if n.endswith(".go")}','owners={n:(COMMAND_PACKAGE if n==COMMAND else DB_PACKAGE if n.startswith("engine/db/") else PACKAGE) for n in files if n.endswith(".go")}')
 replace('len(manifest["files"])==len(owners)==5','len(manifest["files"])==len(owners)==7')
 replace('{"source_type_metadata_only":3,"generated_body":18}','{"source_type_metadata_only":5,"generated_body":23}')
 replace('proof["original_callable_declarations"]==proof["original_covered_callable_declarations"]==18','proof["original_callable_declarations"]==proof["original_covered_callable_declarations"]==23')
 replace("different exact 17 original callable and one authored driver physical emitted bodies","different exact 21 original callable and two authored driver physical emitted bodies")
 replace('"go.method/v1:"+PACKAGE+"#LogRecordRef.ValuePtr"','"go.method/v1:"+DB_PACKAGE+"#pendingOuterLeaf.ptr"')
 replace('"go.method/v1:"+PACKAGE+"#LogRecordRef.GroupedSubIndex"','"go.method/v1:"+DB_PACKAGE+"#pendingOuterLeaf.groupedSubIndex"')
 updated={**ns,"COMMAND":COMMAND,"COMMAND_PACKAGE":COMMAND_PACKAGE,"DB_PACKAGE":DB_PACKAGE}
 exec(compile(code,"new_pending_outer_leaf_ordinary_coverage","exec"),updated,updated)
 return ns,driver,updated["generated_coverage"]
def archive(path,pinrow,selected=None):
 raw=physical(path);need(pin(raw)=={"bytes":pinrow[1],"sha256":pinrow[2]},"different exact prior retained archive bytes")
 with zipfile.ZipFile(io.BytesIO(raw)) as z:
  rows=z.infolist();names=[]
  for x in rows:
   q=PurePosixPath(x.filename)
   need(not q.is_absolute() and str(q)==x.filename and ".." not in q.parts and "\\" not in x.filename and not x.is_dir() and not x.flag_bits&1 and stat.S_IFMT(x.external_attr>>16) in (0,stat.S_IFREG) and 0<=x.file_size<=16<<20,"different bounded retained regular archive member")
   names.append(x.filename)
  need(len(names)==len(set(names))<=512 and sum(x.file_size for x in rows)<=128<<20,"different bounded exact retained archive roster")
  if selected is None:selected=set(names)
  need(set(selected)<=set(names),"missing exact retained selected archive evidence")
  out={n:z.read(n) for n in selected}
  need(all(len(b)==z.getinfo(n).file_size for n,b in out.items()),"different exact retained member bytes")
 return out
def retained_children(path):
 data=archive(path,OLD_ROOT_ARCHIVE,{"RESULT.json","debug-actual-selected-root-scans.stdout","release-actual-selected-root-scans.stdout"})
 result=json.loads(data["RESULT.json"]);raw=data["debug-actual-selected-root-scans.stdout"]
 need(data["release-actual-selected-root-scans.stdout"]==raw and result["schema"]=="original597-actual-selected-root-stored-pointer-scans/v1" and result["status"]=="PASS" and result["root_selection"] is True and result["root_prior_authenticated_v1_closure"] is True and result["database_open"] is False and result["native_execution"] is False,"different actual prior selected-root proof")
 profiles=result["profiles"];need([x["mode"] for x in profiles]==["debug","release"] and all(x["actual_output"]==pin(raw) and x["actual_logical_scan_rows"]==2388 and x["actual_leaf_ptr_reads"]==16 and x["actual_stored_value_ptr_reads"]==1192 for x in profiles),"different actual prior selected-root Rust raw output custody")
 rows=raw.splitlines();need(len(rows)==2393 and rows[0]==ROOT_ROW,"different actual prior root observation")
 actual=[]
 for line,(key,offset,hint) in zip(rows[1:5],ROOT_CHILDREN):
  expected=b"\t".join([b"child",b"4286578689",str(offset).encode(),str(hint).encode(),b"0",str(hint).encode(),key.hex().encode()])
  need(line==expected,"different exact actual retained stored child pointer row")
  f=line.split(b"\t");actual.append({"marked_file_id":int(f[1]),"offset":int(f[2]),"raw_hint":int(f[3]),"subindex":int(f[4]),"converted_length":int(f[5]),"separator_hex":f[6].decode()})
 need(all(line.startswith(b"scan\t") for line in rows[5:]),"different actual complete retained scan row role")
 return actual,{"prior_head":OLD_ROOT_HEAD,"artifact":{"id":OLD_ROOT_ARCHIVE[0],"bytes":OLD_ROOT_ARCHIVE[1],"sha256":OLD_ROOT_ARCHIVE[2]},"actual_raw_prior_output":pin(raw),"actual_Rust_modes":["debug","release"],"actual_root_row":ROOT_ROW.decode(),"stored_child_rows":actual,"raw_persisted_file_table_id_not_independently_reported":True,"caller_unmarked_segment_id_derived_from_actual_marked_pointer":True,"caller_page_id_and_weight_not_persisted_observations":True}
def encode_grouped(hint,i):
 return hint%2**23+2**30+sum(2**bit for j,bit in enumerate((26,27,28,29,31,24,25,23)) if (i//2**j)%2)
def cases_and_oracle(actual):
 w=[0,1,2,0xffffffff,32,65535];hints=[0,1,0x7fffff,3586];subs=[1,15,16,31,32,63,64,127,128,254,255]
 cases=[]
 for i,row in enumerate(actual):
  cases.append(("a"+str(i),0x100000000+i,row["marked_file_id"]%2**31,row["offset"],row["raw_hint"],row["subindex"],w[i]))
 for j,i in enumerate(subs):
  cases.append(("s"+str(j),0x200000000+j,0x100+j+(2**31 if j%2 else 0),0x0102030405060708+j*17,encode_grouped(hints[j%4],i^0x5a),i|0x200|(0x100 if j%2 else 0),w[j%len(w)]))
 cases.append(("u0",0xffffffffffffffff,0x7fffffff,0xfffffffffffffff0,0x8000002b,0x3a5,0xffffffff))
 def line(*args):return " ".join("true" if x is True else "false" if x is False else str(x) for x in args)+"\n"
 lines=[]
 for label,id,file,offset,raw,sub,weight in cases:
  grouped=bool(raw&2**30);low=sub%256;length=raw%(2**23 if grouped else 2**26)
  converted=encode_grouped(length,low) if grouped else raw;marked=file|2**31
  lines.append(line(label,id,offset,file,raw,sub,weight,low,max(1,weight),file,offset,raw,sub,length,grouped,low,bool(sub&2**8),
   sub|2**8,True,sub&~(2**8),False,sub,offset,converted,marked,marked,grouped,not grouped and bool(converted&2**31),
   low if grouped else 0,length,True,length==0,converted|2**31,encode_grouped(length,low),True,marked,marked%2**31))
 expected="".join(lines).encode()
 need({**pin(expected),"rows":len(lines)}==ORACLE,"different independent actual/authored pending helper fixed oracle")
 rendered=[]
 for name,*v in cases:rendered.append("\t\t{"+json.dumps(name)+", "+", ".join(str(i) for i in v)+"},")
 return cases,expected,"\n".join(rendered).encode()

def qualify_prior_page_assets(diag_zip,rust_zip,page_inputs):
 d=archive(diag_zip,OLD_PAGE_DIAG,{"RESULT.json","SOURCE-CUSTODY.json","PHYSICAL-COVERAGE.json"})
 result=json.loads(d["RESULT.json"]);custody=json.loads(d["SOURCE-CUSTODY.json"]);coverage=json.loads(d["PHYSICAL-COVERAGE.json"])
 need(sha(d["RESULT.json"])==OLD_PAGE_RESULT and result["outcome"]=="actual_selected_original_page_declarations_native_Rust_debug_release" and coverage==result["coverage"] and result["original_callable_declarations"]==17 and result["authored_callable_declarations"]==1 and result["full_original_application_executed"] is False,"different actual qualified original page source/coverage receipt")
 expected={"bytes":287879,"sha256":"dcd6b90ad03a879a5b2068f9e3daf7da8e7cc91c9126987b0998191e3f7e7d9d"}
 for q in (result["native"]["run"],result["rust"]["debug"]["run"],result["rust"]["release"]["run"]):
  need(q["status"]==0 and q["stdout"]["bytes"]==0 and q["stderr"]==expected,"different retained actual prior page parity receipt")
 prior=archive(rust_zip,OLD_PAGE_RUST)
 need({n:pin(b) for n,b in prior.items()}==coverage["generated_file_inventory"],"different complete actual retained page generated source inventory")
 need(all(custody["isolated_inputs"][n]==pin(b) for n,b in page_inputs.items() if n.startswith("engine/page/")),"different exact new page dependency input versus prior qualified original selected bytes")
 counterpart={n:{"path":coverage["counterparts"][n],**pin(prior[coverage["counterparts"][n]])} for n in page_inputs if n.startswith("engine/page/")}
 need(len(counterpart)==4 and all(n["path"] in result["rust"]["debug"]["dep_info"]["sources"] and n["path"] in result["rust"]["release"]["dep_info"]["sources"] for n in counterpart.values()),"different prior actual linked page counterpart custody")
 return {"prior_head":OLD_HEAD,"prior_diagnostics_artifact":{"id":OLD_PAGE_DIAG[0],"bytes":OLD_PAGE_DIAG[1],"sha256":OLD_PAGE_DIAG[2]},"prior_generated_source_artifact":{"id":OLD_PAGE_RUST[0],"bytes":OLD_PAGE_RUST[1],"sha256":OLD_PAGE_RUST[2]},"prior_result_sha256":OLD_PAGE_RESULT,"prior_actual_page_counterparts":counterpart,"prior_page_source_input_bytes_exact":True,"new_distinct_DB_graph_compiles_same_original_dependencies_not_old_driver":True,"no_prior_transient_Rust_module_id_or_binary_reuse_claim":True}
def prepare_sources(ns,original,old_driver,template,case_rows):
 files,decls,receipt=ns["source_inputs"](original,old_driver)
 del files[ns["COMMAND"]];decls=[x for x in decls if x["go_file"]!=ns["COMMAND"]]
 need(len(decls)==20,"different unchanged original page dependency declaration roster")
 b=physical(original/ORIGINAL_DB)
 need((len(b),git_blob(b),sha(b))==DB_PIN and ns["git"](original,"rev-parse","HEAD:"+ORIGINAL_DB).strip().decode()==DB_PIN[1] and b.count(b'"treedb.dev/engine/page"')==1,"different exact pinned original DB source/import")
 db=b'package db\n\nimport "treedb.dev/engine/page"\n\n'
 evidence=[]
 def declaration(n,kind,name,start,end,source,owner):
  p={"type":"go.type/v1:","function":"go.func/v1:","method":"go.method/v1:"}[kind]
  return {"id":p+owner+"#"+name,"kind":kind,"go_package":owner,"go_file":n,"go_sha256":sha(source),"declaration_start":start,"declaration_end":end,"declaration_sha256":sha(source[start:end])}
 slots=[]
 for kind,name,start,end,h in DB_SPANS:
  q=b[start:end];need(sha(q)==h,"different exact original pending helper declaration bytes")
  off=len(db);db+=q+b"\n\n"
  slots.append((kind,name,off+(5 if kind=="type" else 0),off+len(q)))
  evidence.append({"kind":kind,"name":name,"original_start":start,"original_end":end,"sha256":h,"isolated_start":off,"isolated_end":off+len(q)})
 files[ORIGINAL_DB]=db
 decls.extend(declaration(ORIGINAL_DB,k,n,a,z,db,DB_PACKAGE) for k,n,a,z in slots)
 receipt[ORIGINAL_DB]={"original":pin(b),"git_blob":git_blob(b),"full_original_file":False,"exact_original_selected_declarations":evidence,"authored_minimal_package_header_import":True}
 need(pin(template)==TEMPLATE_PIN and template.count(b"@ACTUAL_AND_BOUNDED_CASE_ROWS@")==1,"different exact authored pending driver template seam")
 probe=template.replace(b"@ACTUAL_AND_BOUNDED_CASE_ROWS@",case_rows)
 pstart=probe.index(b"type rgPendingCase")+5;pend=probe.index(b"\n}",pstart)+2
 fstart=probe.index(b"func PendingOuterLeafProbe()");fend=probe.rindex(b"\n}")+2
 files[PROBE]=probe;files[COMMAND]=MAIN
 decls.extend([declaration(PROBE,"type","rgPendingCase",pstart,pend,probe,DB_PACKAGE),
  declaration(PROBE,"function","PendingOuterLeafProbe",fstart,fend,probe,DB_PACKAGE),
  declaration(COMMAND,"function","main",MAIN.index(b"func main()"),MAIN.index(b"\n",MAIN.index(b"func main()")),MAIN,COMMAND_PACKAGE)])
 need(len(decls)==28 and ns["CounterKind"](decls)=={"type":5,"function":13,"method":10},"different actual original 21 callable, four original type and authored two callables/one type roster")
 return files,decls,receipt
def main():
 ap=argparse.ArgumentParser()
 for n in ("original","compiler","go","rustc","old-page-harness","old-root","old-page-diagnostics","old-page-source","driver-template","out"):ap.add_argument("--"+n,required=True,type=Path)
 a=ap.parse_args();repo=Path(__file__).resolve(strict=True).parents[2]
 need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists() and not a.out.is_relative_to(a.original),"different fresh isolated actual pending source proof extent")
 stage=Path(tempfile.mkdtemp(prefix=".pending-outer-leaf-proof-",dir=a.out.parent));private=Path(tempfile.mkdtemp(prefix=".pending-outer-leaf-private-",dir=a.out.parent))
 scope={"database_opened_or_written":False,"old_writer_reexecuted":False,"old_native_or_Rust_driver_reexecuted":False,"old_source_compiler_reexecuted":False,"full_original_application_executed":False,"original_source_commit":"2981ed978647a4c197912596e2581eec663cd9fd","isolated_selected_original_declarations_not_full_package":True}
 phase="prior_authentication"
 def put(path,b):
  path.parent.mkdir(parents=True,exist_ok=True)
  with path.open("xb") as f:f.write(b)
 try:
  ns,old_driver,check_generated=load_old(a.old_page_harness)
  actual_children,child_receipt=retained_children(a.old_root)
  cases,expected,rows=cases_and_oracle(actual_children)
  template=physical(a.driver_template)
  files,decls,receipt=prepare_sources(ns,a.original,old_driver,template,rows)
  prior=qualify_prior_page_assets(a.old_page_diagnostics,a.old_page_source,files)
  src=private/"source";src.mkdir()
  for k,b in files.items():put(src/k,b)
  input_pins={n:pin(b) for n,b in files.items()}
  need(ns["tree"](src)==input_pins,"different complete exact new isolated pending source roster")
  source_proof={"actual_retained_stored_child_receipt":child_receipt,"prior_page_dependency_custody":prior,"original_source":receipt,"isolated_inputs":input_pins,"explicit_declarations":decls,"authored_driver_template":pin(template),"authored_case_rows":cases,"native_and_Rust_oracle":ORACLE}
  put(stage/"SOURCE-CUSTODY.json",(json.dumps(source_proof,sort_keys=True,indent=2)+"\n").encode())
  go=a.go;compiler=a.compiler;rust=a.rustc
  tools={k:pin(physical(v)) for k,v in (("go",go),("compiler",compiler),("rustc",rust))}
  home=private/"go-home";tmp=private/"go-tmp";cache=private/"go-cache";path=private/"go-path"
  for q in (home,tmp,cache,path):q.mkdir()
  modcache=path/"pkg"/"mod";modcache.mkdir(parents=True)
  env={**ns["GO_ENV"],"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),"GOCACHE":str(cache),"GOPATH":str(path),"GOMODCACHE":str(modcache)}
  run=ns["execute"]
  phase="pinned_go_profile"
  v,so,se=run(stage,"go-version",[go,"version"],src,env,30)
  need(v["status"]==0 and so==b"go version go1.26.3 linux/amd64\n" and not se,"different actual pinned Go toolchain")
  phase="ordinary_source_first"
  generated=stage/"generated"
  x,_,_=run(stage,"translate",[compiler,"translate","--backend","typed-ir","--source",src,"--package",ENTRY,"--tests","omit","--postprocess","none","--rust-source-map","--out",generated],src,env,180)
  need(x["status"]==0 and generated.is_dir(),"actual ordinary original pending helper source emission refused")
  cov=check_generated(src,generated,files,decls,ns["load_coverage"](repo))
  put(stage/"PHYSICAL-COVERAGE.json",(json.dumps(cov,sort_keys=True,indent=2)+"\n").encode())
  need(ns["tree"](src)==input_pins,"different exact isolated original pending source after compiler")
  phase="one_distinct_original_native"
  native=private/"native"
  b,_,_=run(stage,"native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",native,ENTRY],src,env,120);need(b["status"]==0,"actual distinct original pending helper native build refused")
  nativepin=pin(physical(native));n,so,se=run(stage,"native-run",[native],src,env,60)
  need(n["status"]==0 and not so and se==expected and pin(physical(native))==nativepin and ns["tree"](src)==input_pins,"different actual distinct original pending helper native observations")
  detached=private/"source-detached";src.rename(detached);need(not src.exists() and ns["tree"](detached)==input_pins,"different exact original selected input detached")
  clean,linkers=ns["rust_env"](private)
  v,so,se=run(stage,"rust-version",[rust,"--version","--verbose"],private,clean,30)
  need(v["status"]==0 and not se and so.startswith(b"rustc 1.93.1 ") and b"host: x86_64-unknown-linux-gnu" in so,"different actual pinned Rust toolchain")
  runtime={};linked={k for k in cov["generated_file_inventory"] if k.endswith(".rs")}
  for label,opt in (("debug","0"),("release","3")):
   phase="fresh_go_free_rust_"+label
   target=private/label;target.mkdir();exe=target/"go2rust_output";dep=target/"go2rust_output.d"
   x,_,_=run(stage,label+"-build",[rust,"--edition=2021","--crate-name","go2rust_output","-C","opt-level="+opt,"--emit=link,dep-info","--out-dir",target,generated/"src/main.rs"],target,clean,180)
   need(x["status"]==0,"actual distinct ordinary pending helper Rust build refused "+label)
   binary=pin(physical(exe));deps=ns["deps"](dep,exe,generated,linked);put(stage/(label+"-linked.d"),physical(dep))
   y,so,se=run(stage,label+"-run",[exe],private,clean,60)
   need(y["status"]==0 and not so and se==expected,"different actual distinct generated pending helper Rust parity "+label)
   need(pin(physical(exe))==binary and ns["deps"](dep,exe,generated,linked)==deps and ns["tree"](generated)==cov["generated_file_inventory"],"different immutable generated pending source and linked binary")
   runtime[label]={"build":x,"run":y,"binary":binary,"dep_info":deps}
  need(ns["tree"](detached)==input_pins and ns["git"](a.original,"status","--porcelain=v1","--untracked-files=all")==b"" and all(pin(physical(v))==tools[k] for k,v in (("go",go),("compiler",compiler),("rustc",rust))) and all(pin(physical(q["path"]))=={k:q[k] for k in ("bytes","sha256")} for q in linkers.values()),"different actual unchanged exact original source/native/Rust tools")
  result={"schema":"rg-original-pending-outer-leaf-ordinary-parity/v1","outcome":"actual_original_pending_outer_leaf_and_page_dependency_native_Rust_debug_release","source":source_proof,"coverage":cov,"new_original_pending_callable_declarations":4,"already_qualified_original_page_dependency_callables":17,"authored_callable_declarations":2,"actual_stored_child_tuple_inputs":4,"authored_adjacent_pointer_weight_controls":12,"expected":ORACLE,"native":{"build":b,"run":n,"binary":nativepin},"rust":runtime,"tool_pins":tools,"linker_pins":linkers,**scope}
  put(stage/"RESULT.json",(json.dumps(result,sort_keys=True,indent=2)+"\n").encode());stage.rename(a.out)
  print(json.dumps({"result_sha256":sha(physical(a.out/"RESULT.json")),"outcome":result["outcome"],"actual_stored_child_tuple_inputs":4,"authored_adjacent_pointer_weight_controls":12,"expected":ORACLE,"native":result["native"],"rust":runtime,"coverage_counts":cov["physical_declaration_coverage"]["status_counts"],"copied_controls":cov["copied_controls"],**scope},sort_keys=True))
 except Exception as e:
  failed={"outcome":"original_pending_outer_leaf_selected_boundary_refused","phase":phase,"first_reason":str(e),**scope}
  if stage.exists():
   if not (stage/"RESULT.json").exists():put(stage/"RESULT.json",(json.dumps(failed,sort_keys=True)+"\n").encode())
   if not a.out.exists():stage.rename(a.out)
  print(json.dumps(failed,sort_keys=True),flush=True);raise
if __name__=="__main__":main()
