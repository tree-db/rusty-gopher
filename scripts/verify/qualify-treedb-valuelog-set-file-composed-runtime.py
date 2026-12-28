#!/usr/bin/env python3
"""Retained exact native Set controls + native File reference, fresh Go-free Rust composition only."""
import argparse, hashlib, importlib.util, json, os, re, shutil, subprocess, tempfile
from pathlib import Path
_support_path=Path(__file__).resolve(strict=True).with_name("retained-set-file-runtime-support.py")
_spec=importlib.util.spec_from_file_location("retained_set_file_runtime_support",_support_path)
_support=importlib.util.module_from_spec(_spec);_spec.loader.exec_module(_support)
from_support=("need","sha","pin","physical","doc","SET_HEAD","native_set_controls","set_sources","alias_set")
globals().update({n:getattr(_support,n) for n in from_support})
OLD_HEAD="799629deb8698337d9721f1a44ac08c4db8b59de"
OLD_SCRIPT="scripts/verify/qualify-treedb-valuelog-file-summary-read-hybrid-runtime.py"
OLD_BLOB="aa9971d9db6748df6a3e01b47a62b9cec6afa095"
FILE_SOURCE_HEAD="32b6998031bdebdeb1cd826a54e4cced1a9ac260"
FILE_REL="docs/evidence/treedb-valuelog-file-summary-hybrid-2026-12-27"
FILE_PINS={"PROVENANCE.json":[37886,"dec5675ca4dd92afd02a75e9090924260702a077ae4c4e00f0b0e2671ef12e5a"],"driver/file_adapter.rs":[8623,"d29188a5b05cf0fe0cae895217b0887f1058e3b5d5a228ce78e245ecfbd3dbe7"],"driver/main.rs":[26350,"c37c7a910b1edf09226ac3b73f281710acd363b2de8d94e13ab210b95e97a29e"],"driver/summary_abi.rs":[431,"23d965ddc19450a31bda2668c237a148352c3f7a24d9b5bd2a48cf02d0feeec6"],"split/lib.rs":[454,"fdd8db56b092787ead95fcd2671ef8af1b5b1c2086ba509958c2fb7e96bb89f5"],"strip/lib.rs":[586,"eb172f3ae61b0dcc73981174951f95179384c2996c8d35bdacf057b800dda41f"]}
SET_LIB=b"""pub use decoder_types_runtime::{go_memory,go_callable,go_interface,go_interface_std,go_fmt_scalar};
pub mod go_map;
pub mod go_memory_types;
pub mod go_root_cut_abi;
pub mod set;
"""
def prior_definitions(root):
 def git(*args):
  p=subprocess.run(["git","--no-replace-objects","-C",str(root),*args],capture_output=True,check=False)
  need(p.returncode==0 and not p.stderr,"different exact prior source Git custody");return p.stdout
 need(git("rev-parse","HEAD").strip().decode()==OLD_HEAD and git("status","--porcelain=v1","--untracked-files=all")==b"","different clean prior File runtime harness")
 raw=physical(root/OLD_SCRIPT);need(hashlib.sha1(b"blob "+str(len(raw)).encode()+bytes(1)+raw).hexdigest()==OLD_BLOB and git("rev-parse","HEAD:"+OLD_SCRIPT).strip().decode()==OLD_BLOB,"different exact authenticated prior definitions")
 source=raw.decode()
 start=source.index("def compile_and_run(");stop=source.index("\ndef record_owner(",start)
 old=source[start:stop]
 new=old
 def replace(a,b):
  nonlocal new
  need(new.count(a)==1,"different exact prior Rust-only specialization seam")
  new=new.replace(a,b)
 replace('"driver":("decoder","reset","strip","split")','"set":("decoder",),"driver":("decoder","reset","strip","split","set")')
 replace('"driver":"driver"}','"set":"set_adapter","driver":"driver"}')
 replace('"driver":{"main.rs","file_adapter.rs","summary_abi.rs"},','"set":{"lib.rs","set.rs","go_map.rs","go_memory_types.rs","go_root_cut_abi.rs"},\n        "driver":{"main.rs","file_adapter.rs","summary_abi.rs"},')
 replace('("decoder","reset","strip","split","driver")','("decoder","reset","strip","split","set","driver")')
 replace('"logical_positional_requests":88}', '"logical_positional_requests":88,"set_global_reads":2,"set_fresh_error_boxes":2,"set_file_cuts":92,"set_opaque_identity_controls":True}')
 replace('"different actual bounded File hybrid native parity "', '"different actual composed Set+File retained native parity "')
 need(source.count('if __name__=="__main__":main()')==1,"different old definitions-only guard")
 # Define authenticated old helpers; do not invoke prior main, old native,
 # compiler, writer or prior File Rust driver.
 text=source[:start]+new+source[stop:]
 ns={"__name__":"retained_file_hybrid_definitions_only","__file__":str(root/OLD_SCRIPT)}
 exec(compile(text,str(root/OLD_SCRIPT),"exec"),ns,ns)
 return ns

def main():
 p=argparse.ArgumentParser()
 for n in ("native","writer","split","decoder-source","strip-source","split-source","file-source","old-file-harness","set-diagnostics","set-assets","set-native","set-inspection","rustc","out"):p.add_argument("--"+n,required=True,type=Path)
 a=p.parse_args();out=a.out
 need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists(),"different fresh bounded Set runtime scope")
 stage=Path(tempfile.mkdtemp(prefix=".set-file-composed-proof-",dir=out.parent))
 private=Path(tempfile.mkdtemp(prefix=".set-file-composed-private-",dir=out.parent))
 scope={"native_reexecuted":False,"original_writer_reexecuted":False,"source_compiler_reexecuted":False,"full_original_application_executed":False,"encrypted_branch_executed":False,"persisted_database_modified":False,"native_set_90_row_equivalence_claim":False,"native_syscall_offsets_independently_observed":False,"zero_copy_mmap_go_descriptor_claim":False}
 def put(path,b):
  with path.open("xb") as f:f.write(b)
 try:
  ns=prior_definitions(a.old_file_harness)
  prior,retained=ns["native_oracle"](a.native)
  old=ns["native_definitions"](a.old_file_harness)
  rows,inventory=ns["reproduce_inputs"](old,a.writer,stage,private,prior,retained)
  logical=ns["native_logical_proof"](private,prior,rows,retained)
  put(stage/"native-logical-proof.json",(json.dumps(logical,indent=2,sort_keys=True)+"\n").encode())
  set_expected,set_native=native_set_controls(a.set_native,a.set_inspection)
  sr,setfiles,map_controls=set_sources(a.set_diagnostics,a.set_assets)
  split,sf,splitproof=ns["split_artifact"](a.split)
  sg=ns["github_source"](a.split_source,ns["SPLIT_DURABLE_HEAD"],ns["SPLIT_DURABLE_REL"],{**ns["SPLIT_SOURCE_PINS"],"PROVENANCE.json":ns["SPLIT_PROVENANCE_PIN"]})
  need({n:sg[n] for n in ns["SPLIT_SOURCE_PINS"]}==sf,"different exact durable Split Git/artifact source bytes")
  sp=doc(sg["PROVENANCE.json"]);candidate=sp["source_candidate"]
  need(sp.get("schema")=="rg-original-valuelog-split-generated-source-custody/v1" and candidate["head"]==ns["SPLIT_HEAD"] and candidate["result_sha256"]==ns["SPLIT_RESULT_SHA"] and candidate["diagnostics"]==ns["SPLIT_DIAG"] and candidate["artifact"]=={"id":ns["SPLIT"][0],"bytes":ns["SPLIT"][1],"sha256":ns["SPLIT"][2]} and sp["original"]["declaration"]==split["declaration"] and sp["generated"]["cut"]==split["cuts"][0],"different exact durable Split source provenance")
  sf={n:sg[n] for n in ns["SPLIT_SOURCE_PINS"]}
  df=ns["github_source"](a.decoder_source,ns["DECODER_HEAD"],ns["DECODER_REL"],ns["DECODER_PINS"])
  strip=ns["github_source"](a.strip_source,ns["STRIP_HEAD"],ns["STRIP_REL"],ns["STRIP_PINS"])
  dr,rr,stripr=ns["common_assets"](df,strip,sf)
  reset_aliases=ns["verify_shared_aliases"](df,dr,rr);owner_adverse=ns["owner_controls"](df,dr,rr);cut_join=ns["join_split_strip"](split,stripr)
  set_aliases,set_types=alias_set(sr,dr,setfiles,df)
  file=ns["github_source"](a.file_source,FILE_SOURCE_HEAD,FILE_REL,FILE_PINS)
  old_driver=ns["DRIVER_TEMPLATE"]
  need(old_driver.count("@EXACT_AUTHENTICATED_PLAN_CASES@")==1,"different exact prior File source plan seam")
  old_driver=old_driver.replace("@EXACT_AUTHENTICATED_PLAN_CASES@",ns["plan_cases"](rows,private))
  need(old_driver.encode()==file["driver/main.rs"] and ns["FILE_ADAPTER"]==file["driver/file_adapter.rs"] and ns["stable_summary_abi"](dr)==file["driver/summary_abi.rs"] and ns["STRIP_LIB"]==file["strip/lib.rs"] and ns["SPLIT_LIB"]==file["split/lib.rs"],"different exact previous actual File composition source bytes")
  need(old_driver.count("fn main(){")==1,"different exact historical File driver entry")
  tail=physical(Path(__file__).resolve(strict=True).parent/"retained-set-file-driver-tail.rs")
  driver=old_driver[:old_driver.index("fn main(){")].encode()+tail
  groups={
   "decoder":{n.split("/",1)[1]:b for n,b in df.items() if n.startswith("decoder/")},
   "reset":{n.split("/",1)[1]:b for n,b in df.items() if n.startswith("reset/")},
   "strip":{"lib.rs":file["strip/lib.rs"],"method.rs":strip["method.rs"],"go_memory_types.rs":strip["go_memory_types.rs"],"endian-read-fragment.json":strip["endian-read-fragment.json"]},
   "split":{"lib.rs":file["split/lib.rs"],"split.rs":sf["split.rs"],"go_root_observation_abi.rs":sf["go_root_observation_abi.rs"],"split-fragment.json":sf["split-fragment.json"]},
   "set":{"lib.rs":SET_LIB,"set.rs":setfiles["set.rs"],"go_map.rs":setfiles["go_map.rs"],"go_memory_types.rs":set_types,"go_root_cut_abi.rs":setfiles["go_root_cut_abi.rs"],"original-types.rs":setfiles["go_memory_types.rs"],"set-fragment.json":setfiles["set-fragment.json"]},
   "driver":{"main.rs":driver,"file_adapter.rs":file["driver/file_adapter.rs"],"summary_abi.rs":file["driver/summary_abi.rs"]},
  }
  proof={"schema":"rg-retained-original-set-and-file-summary-composed-rust/v1","outcome":"incomplete","original_Set_source_head":SET_HEAD,"set_native_controls":set_native,"set_native_control_stdout":pin(set_expected),"file_native_reference_head":ns["NATIVE_HEAD"],"file_native_reference_stdout":pin(retained["native.stdout"]),"actual_original_physical_records":prior["physical_original_records"],"independent_logical_trailer_comparison":logical,"set_map_physical_receipt":map_controls,"source_pins":{k:{n:pin(b) for n,b in q.items()} for k,q in groups.items()},"set_nominal_aliases":set_aliases,"reset_nominal_aliases":reset_aliases,"named_owner_controls":owner_adverse,"split_cut_join":cut_join,"split_source_proof":splitproof,"reconstructed_immutable_inputs":inventory,"hand_boundary":"exact retained local owned File I/O facade under actual generated Set map wrapper; caller-owned opaque identity registry and error adapters",**scope}
  expected=set_expected+retained["native.stdout"]
  need(expected.count(b"\n")==93,"different exact 3 native Set controls + 90 direct native File reference rows")
  print(json.dumps({"retained_pre_rust":{"set_controls":set_native,"set_map_physical_receipt":map_controls,"set_nominal_aliases":set_aliases,"expected":pin(expected)}},sort_keys=True),flush=True)
  proof["rust"]=ns["compile_and_run"](stage,private,a.rustc,groups,expected)
  for label in ("debug","release"):
   actual=physical(stage/("run-"+label+".stdout"))
   need(actual[:len(set_expected)]==set_expected and actual[len(set_expected):]==retained["native.stdout"],"different separate exact native Set/control and direct File transcript comparison")
  need({p.name:pin(physical(p)) for p in (private/"input").iterdir()}==inventory,"different unchanged exact immutable copied inputs after fresh Rust")
  proof["outcome"]="actual_generated_Set_composed_with_exact_File_facade_retained_native_controls_and_File_reference"
  put(stage/"RESULT.json",(json.dumps(proof,indent=2,sort_keys=True)+"\n").encode());stage.rename(out)
  print(json.dumps({"result_sha256":sha(physical(out/"RESULT.json")),**proof},sort_keys=True),flush=True)
 except Exception as e:
  refused={"outcome":"actual_set_file_composed_runtime_refused","first_reason":str(e),**scope}
  if stage.exists():
   if not (stage/"RESULT.json").exists():put(stage/"RESULT.json",(json.dumps(refused,sort_keys=True)+"\n").encode())
   if not out.exists():stage.rename(out)
  print(json.dumps(refused,sort_keys=True),flush=True);raise
 finally:
  if stage.exists():shutil.rmtree(stage)
if __name__=="__main__":main()
