#!/usr/bin/env python3
"""Pure fresh scalar union/reader assembly; current source/backend identity required.
No native/Go/compiler/Rust/Cargo execution here; no expected data in Rust.
"""
import hashlib,json,re,stat,sys
from pathlib import Path
A19="testdata/typed_ir/treedb_readonly_generated_combined_scan/"
F="testdata/typed_ir/treedb_readonly_generated_finalizer/"
G="testdata/typed_ir/treedb_readonly_generated_grouped_parser/"
D="testdata/typed_ir/treedb_readonly_generated_durable_scalar/"
LOCK="docs/evidence/treedb-original-lower-generated-reader-2026-12-29/Cargo.lock"
PACKAGE="treedb-readonly-generated-durable-scalar"
PLAN_SHA="830f89ca878c5903d77cf268536d87e292ce3cf207a2f04b979f0a025dd6a764"
ABI_SHA="fc5717e17a561c76afcbdf6bd65c3e9275c6e7a5433f2bde67750332d3740fb6"
OBSERVE_SHA="4d57df183ab1416ef12ba1f42af876c62c4451e34b8c10396fb223d5bf4f6cc6"
FALLBACK_TRANSFORM_SHA="63597ac09b4dd68f2be72b0d6122c3e82e572082338e0e1340f9b10df105ce91"
T1=re.compile(rb"\b(?:Record_[0-9]+|s_[0-9]+_g_[A-Za-z0-9_]*)\b")
T2=re.compile(rb"\b(?:Record_[0-9]+|s_[0-9]+_g_[A-Za-z0-9_]*|ir_pkg_[0-9]+_g_[A-Za-z0-9_]*)\b")
def req(ok,m):
 if not ok:raise ValueError(m)
def sha(b):return hashlib.sha256(b).hexdigest()
def raw(p):
 req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical actual assembly input")
 return p.read_bytes()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def checked(p,v):
 b=raw(p);req(pin(b)=={k:v[k] for k in ("bytes","sha256")},"different exact reviewed input")
 return b
def exact_sha(p,digest):
 b=raw(p);req(sha(b)==digest,"different exact pinned source/ABI asset");return b
def public_inputs(repo,plan):
 out={}
 req(len(plan["public_inputs"])==19,"different exact protected source roster")
 for p,v in plan["public_inputs"].items():
  path=repo/p;b=raw(path)
  g=hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
  req({"bytes":len(b),"sha256":sha(b),"git":g,"mode":"100644"}==v and stat.S_IMODE(path.lstat().st_mode)==0o644,"different exact previous protected input")
  out[p]=b
 return out
def load(p,h,name):
 import importlib.util
 exact_sha(p,h);sys.dont_write_bytecode=True
 spec=importlib.util.spec_from_file_location(name,p);req(spec and spec.loader,"missing exact observed ABI module")
 m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);exact_sha(p,h);return m
def fresh_abi(inputs,source,generated,fresh):
 # Independently reobserve actual on-disk emitted counterparts and bind to
 # complete original body, runtime, nominal and physical reexport pins
 # established by the prior actual independently reviewed rejoin.
 pins=json.loads(exact_sha(inputs/"static-abi-pins.json",ABI_SHA))
 req(pins["schema"]=="TREEDB_DURABLE_SCALAR_ACTUAL_SAFE_STATIC_ABI_PINS_V1","different observed safe source pin schema")
 b=load(inputs/"observe-emit.py",OBSERVE_SHA,"fresh_actual_scalar_abi_observation")
 sc=b.census(source)
 req(sc==fresh["selected_source"] and set(sc)==set(pins["source_roster"]) and len(sc)==34 and sum(p.endswith(".go") for p in sc)==33,
     "different actual fresh physical source selection")
 req({k:sc[k] for k in sc if k not in pins["dynamic_source"]}==pins["static_source"],"different exact complete fixed original source union")
 before,obs=b.observe_emit(generated,sc)
 req(before==fresh["generated"] and obs==fresh["observation"] and set(before)==set(pins["generated_roster"]) and len(before)==61 and sum(k.endswith(".rs") for k in before)==53,
     "different actual complete fresh emitted source roster")
 req({k:v for k,v in before.items() if k.endswith(".rs") and k not in pins["dynamic_generated"]}==pins["static_generated_rust"],"different complete static original generated implementation; no ABI guess")
 req(all(before[k]==v for k,v in pins["static_other"].items()),"different exact common runtime/profile/Cargo pins")
 req({k:v for k,v in obs["actual_physical_symbols"].items() if v["physical_file"] not in pins["dynamic_generated"]}==pins["actual_physical_symbols"] and obs["actual_outer_calls"]==pins["actual_outer_calls"] and obs["actual_nominal_carriers_file"]==pins["actual_nominal_carriers_file"],
     "different exact actual current physical source/ABI/startup")
 for pkg,fn,path in (("ir_pkg_2_g_page","s_1_g_ErrDurableMetaFormat","src/go/engine/page/durable_meta_v1.rs"),("ir_pkg_5_g_rootpublication","s_9_g_ErrDurableRootRecordFormat","src/go/internal/rootpublication/durable_format_v1.rs")):
  req(raw(generated/path).count(("pub static "+fn+":").encode())==1 and len(re.findall(rb"(?m)^pub use self::source_\d+::"+fn.encode()+rb";$",raw(generated/"src"/(pkg+".rs"))))==1,"different actual distinct scalar sentinel export")
 for k,pkg,fn,rec in (("QualificationMetaValidateV1","ir_pkg_2_g_page","s_264_g_QualificationMetaValidateV1","Record_49"),("QualificationRootValidateV1","ir_pkg_5_g_rootpublication","s_267_g_QualificationRootValidateV1","Record_53")):
  row=obs["actual_physical_symbols"][k]
  req(row["export"]==f"crate::{pkg}::{fn}" and rec in row["signature"],"different actual scalar original method carrier")
 req(b.census(source)==sc and b.census(generated)==before,"actual full physical fresh ABI inverse")
 return b,sc,before,obs
def one(b,a,c,n=1):
 req(a and n>0 and b.count(a)==n,"different exact unique transformation anchor")
 return b.replace(a,c)
def literal(b,ops):
 d=b
 for v in ops:d=one(d,v["old"].encode(),v["new"].encode(),v.get("count",1))
 inv=d
 for v in reversed(ops):inv=one(inv,v["new"].encode(),v["old"].encode(),v.get("count",1))
 req(inv==b,"exact host literal inverse")
 return d
def token(b,regex,mapping,expected):
 m={a.encode():c.encode() for a,c in mapping.items()};counts={}
 req(len(set(m.values()))==len(m),"nonbijective actual host token map")
 def sub(x):
  k=x.group();req(k in m,"unreviewed existing host generated ID")
  counts[k.decode()]=counts.get(k.decode(),0)+1
  return m[k]
 d=regex.sub(sub,b);back={v:k for k,v in m.items()}
 req(counts==expected and regex.sub(lambda x:back[x.group()],d)==b,"complete host token counts/inverse")
 return d
def shape(b,length,digest):
 req(len(b)==length and sha(b)==digest,"different exact reviewed derived host")
def prior_hosts(pub):
 old=json.loads(pub[F+"a19-host-rebind.json"]);group=json.loads(pub[G+"host-rebind.json"]);host={}
 for row in old["file_rows"]:
  name=row["name"];b=pub[A19+name];shape(b,row["old_bytes"],row["old_sha"])
  d=token(b,T1,old["old_to_actual_tokens"],row["substitutions"])
  if row["additional_actual_readonly_startup"]:
   a="        crate::ir_pkg_3_g_node::s_12_g_init_vars_3();"
   d=literal(d,[{"old":a,"new":a+"\n        crate::ir_pkg_5_g_readonly::s_13_g_init_vars_5();"}])
  shape(d,row["derived_bytes"],row["derived_sha"]);host[name]=d
 for name,asset,ops,oldkey,newkey,oldlen,newlen in (
   ("reader_driver.rs","driver-transform.json","operations","old_sha","new_sha","old_bytes","new_bytes"),
   ("vlog_read.rs","host-transform.json","changes","base_sha","derived_sha","base_bytes","derived_bytes")):
  v=json.loads(pub[F+asset]);b=pub["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"] if name=="vlog_read.rs" else host[name]
  shape(b,v[oldlen],v[oldkey]);d=literal(b,v[ops]);shape(d,v[newlen],v[newkey]);host[name]=d
 for row in group["rows"]:shape(host[row["name"]],row["prior_bytes"],row["prior_sha"])
 for name,asset,ops in (("reader_driver.rs","driver-transform.json","operations"),("vlog_read.rs","host-transform.json","changes")):
  host[name]=literal(host[name],json.loads(pub[G+asset])[ops])
 for row in group["rows"]:
  name=row["name"];b=host[name];shape(b,row["symbolic_bytes"],row["symbolic_sha"])
  d=literal(b,row["pre_startup_operations"]);d=token(d,T2,row["actual_token_mapping"],row["token_counts"])
  d=literal(d,row["post_operations"]);shape(d,row["derived_bytes"],row["derived_sha"]);host[name]=d
 host["go_native_local_inventory.rs"]=pub["internal/compiler/runtime/go_native_local_inventory.rs"]+pub["internal/compiler/runtime/go_native_local_inventory_read.rs"]
 host["codec.rs"]=pub["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"]
 host["root_v1.rs"]=pub["testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"]
 req(len(host)==11,"different exact prior A21 effective host roster")
 return host
def new_hosts(pub,plan,inputs,generated,obs):
 prior=prior_hosts(pub);host=dict(prior);t=json.loads(checked(inputs/"scalar-transform.json",plan["private_inputs"]["scalar_transform"]))
 for row in t["rows"]:
  name=row["name"].removeprefix("src/");b=host[name];shape(b,row["old_bytes"],row["old_sha256"])
  d=literal(b,row["operations"]);shape(d,row["new_bytes"],row["new_sha256"]);host[name]=d
 actual=obs["actual_physical_symbols"]
 for row in plan["host_rows"]:
  name=row["name"];shape(prior[name],row["old_bytes"],row["old_sha256"]);b=host[name];shape(b,row["after_scalar_literal_bytes"],row["after_scalar_literal_sha256"])
  if row["old_startup_replaced"]:
   b=literal(b,[{"old":plan["previous_test_startup"],"new":"        __SCALAR_CURRENT_STARTUP__"}])
  for k,v in row["actual_mapping"].items():
   if k.startswith("s_"):
    suffix=k.split("_g_",1)[1]
    req(suffix in actual and actual[suffix]["export"].endswith("::"+v),"different actual source function binding")
   elif k.startswith("Record_"):
    req(raw(generated/"src/go_memory_types.rs").count(("pub struct "+v+" {").encode())==1,"different actual nominal carrier binding")
   elif k.startswith("ir_pkg_"):
    req((generated/"src"/(v+".rs")).is_file() and raw(generated/"src/main.rs").count(("pub mod "+v+";\n").encode())==1,"different actual package owner binding")
   else:raise ValueError("unknown old host generated binding")
  d=token(b,T2,row["actual_mapping"],row["old_tokens"])
  if row["old_startup_replaced"]:
   d=literal(d,[{"old":"        __SCALAR_CURRENT_STARTUP__","new":plan["new_test_startup"]}])
  shape(d,row["derived_bytes"],row["derived_sha256"]);host[name]=d
 b=checked(inputs/"scalar-symbolic.rs",plan["private_inputs"]["scalar_symbolic"])
 d=literal(b,plan["actual_scalar_binding_operations"])
 req(not re.search(rb"__[A-Z0-9_]+__",d),"unbound scalar ABI placeholder")
 host["generated_scalar_validators.rs"]=d
 return {"src/"+k:v for k,v in host.items()}
def outer_and_cargo(pub,plan,generated,obs):
 b=raw(generated/"src/main.rs");start=b"fn main() {\n";terminal=b"    crate::ir_pkg_1_g_main::s_17_g_main();\n"
 req(b.count(start)==1 and b.endswith(terminal+b"}\n"),"different original generated outer entry")
 pre,body=b.split(start);startup=body[:-len(terminal+b"}\n")]
 req(startup==("\n".join(plan["actual_outer_startup"][:-1])+"\n").encode(),"different preserved physical startup")
 mods=b"mod go_native_local_inventory;\nmod codec;\nmod vlog_read;\nmod leaf_read;\nmod root_read;\nmod root_v1;\nmod reader;\nmod generated_keyflags;\nmod generated_root;\nmod generated_combined;\nmod generated_scalar_validators;\nmod reader_driver;\n"
 req(all(line not in pre.splitlines(keepends=True) for line in mods.splitlines(keepends=True)),"generated original owns host module")
 ns=b"fn main() -> std::process::ExitCode {\n"
 nt=b"    if std::env::args_os().skip(1).eq([std::ffi::OsString::from(\"--qualify-original-source-probe\")]) {\n"+b"    "+terminal+b"        return std::process::ExitCode::SUCCESS;\n    }\n"+b"    crate::reader_driver::run_reader()\n"
 d=pre+mods+ns+startup+nt+b"}\n"
 req(one(one(one(d,mods,b""),ns,start),nt,terminal)==b,"complete outer startup and entry inverse")
 cargo=(f'[package]\nname = "{PACKAGE}"\nversion = "0.1.0"\nedition = "2021"\npublish = false\n\n'
        '[dependencies]\nminlz = { package = "minio-minlz", version = "=1.3.0", path = "../minlz/crates/minlz" }\n'
        'zstd = "=0.13.3"\nserde_json = "=1.0.145"\nsha2 = "=0.10.9"\n').encode()
 old=pub[LOCK];a=b'name = "original-node-lower-search-live"\n';c=('name = "'+PACKAGE+'"\n').encode();lock=one(old,a,c)
 req(one(lock,c,a)==old,"exact existing locked dependency union inverse")
 return {"src/main.rs":d,"Cargo.toml":cargo,"Cargo.lock":lock}
def write(p,b):
 p.parent.mkdir(parents=True,exist_ok=True,mode=0o700)
 with p.open("xb") as f:f.write(b)
def assemble(repo,source,generated,out,receipt,fresh,scalar_gate,bound_expected):
 inputs=repo/D
 paths=(repo,source,generated,out,receipt)
 req(all(p.is_absolute() for p in paths) and len(set(paths))==len(paths) and all(x not in y.parents for x in paths for y in paths if x!=y),"distinct private assembly roots")
 req(not out.exists() and not out.is_symlink() and not receipt.exists() and not receipt.is_symlink(),"fresh private assembly output")
 plan=json.loads(exact_sha(inputs/"host-binding-plan.json",PLAN_SHA))
 req(plan["schema"]=="TREEDB_DURABLE_SCALAR_FRESH_HOST_BINDING_PLAN_V1","different reviewed exact host binding schema")
 req(fresh["actual_cli_status"]==0 and fresh["actual_selected_native_union_equal"] is True and fresh["actual_original_source_identity"] is True
     and fresh["native_source_probe_rows"]==1498 and len(bound_expected.splitlines())==1498 and scalar_gate["actual_native_direct_cases"]==8
     and scalar_gate["actual_independent_complete_physical_fields_digests"] is True and scalar_gate["actual_public_root_matches_highest_physical_v1"] is True,
     "missing independently actual fresh native union and scalar gate")
 b,sc,before,obs=fresh_abi(inputs,source,generated,fresh)
 req(obs["actual_outer_calls"]==plan["actual_outer_startup"],"different actual accepted startup")
 pub=public_inputs(repo,plan);host=new_hosts(pub,plan,inputs,generated,obs);replace=outer_and_cargo(pub,plan,generated,obs)
 expected={row["path"]:{k:row[k] for k in ("bytes","sha256")} for row in plan["expected_assets"]}
 req(len(host)==12 and not set(host)&set(before) and set(replace)=={"src/main.rs","Cargo.toml","Cargo.lock"} and {k:pin(v) for k,v in {**host,**replace}.items()}==expected,"different exact reviewed adapter/outer/lock bytes")
 # Only after complete previously qualified host proof, apply the separate
 # selection qualification observer; original generated body and accepted
 # Open code remain byte-identical.
 fallback=json.loads(exact_sha(inputs/"fallback-host-transform.json",FALLBACK_TRANSFORM_SHA))
 req(fallback["schema"]=="M_DURABLE_SCALAR_FALLBACK_QUALIFICATION_HOST_TRANSFORM_V1"
     and [v["path"] for v in fallback["rows"]]==["src/reader.rs","src/reader_driver.rs"],"different exact fallback qualification roster")
 for row in fallback["rows"]:
  p=row["path"];old_host_bytes=host[p];shape(old_host_bytes,row["old_bytes"],row["old_sha256"])
  if p=="src/reader.rs":
   extra=row["append"].encode();req(extra and extra not in old_host_bytes,"different fresh qualification append")
   y=old_host_bytes+extra;req(y.endswith(extra) and y[:-len(extra)]==old_host_bytes,"fallback append inverse")
  else:y=literal(old_host_bytes,[row])
  shape(y,row["new_bytes"],row["new_sha256"]);host[p]=y;expected[p]=pin(y)
 out.mkdir(mode=0o700)
 for p,v in sorted(before.items()):
  data=raw(generated/p);req(pin(data)=={k:v[k] for k in ("bytes","sha256")},"different actual original generated byte")
  write(out/p,replace.get(p,data))
 for p,data in sorted(host.items()):write(out/p,data)
 actual=b.census(out);kept=set(before)-set(replace)
 req(len(actual)==73 and sum(p.endswith(".rs") for p in actual)==65 and len(kept)==58 and set(actual)==set(before)|set(host) and all(actual[p]==before[p] for p in kept) and all({k:actual[p][k] for k in ("bytes","sha256")}==v for p,v in expected.items()),"complete actual source/generated/assembly roster")
 req(b.census(source)==sc and b.census(generated)==before and public_inputs(repo,plan)==pub,"complete actual source/binding input inverse")
 result={"schema":"M_DURABLE_SCALAR_PRIVATE_ASSEMBLY_ONLY_V1","scope":"fresh private hosted assembly only, runtime separate","status":"ASSEMBLED_ABI_BOUND_RUNTIME_UNTESTED","runtime_qualified":False,"source":sc,"original_generated":before,"assembled":actual,"retained_generated_count":len(kept),"host_added":{k:pin(v) for k,v in host.items()},"actual_startup":obs["actual_outer_calls"][:-1],"complete_inverse":True,"native_source_probe_rows":1498,"native_scalar_direct_cases":8}
 write(receipt,(json.dumps(result,sort_keys=True,indent=2)+"\n").encode())
 return result
