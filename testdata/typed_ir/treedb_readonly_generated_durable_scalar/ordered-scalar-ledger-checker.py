#!/usr/bin/env python3
"""Independent actual scalar ledger comparison; never supply expected rows to Rust.
Uses exact independently observed native typed two-slot witness and physical gate.
Existing negative controls' modified bytes are separate derived projection, not
new native original method executions or a reconstructed acceptance path.
"""
import copy,hashlib,importlib.util,json,stat,sys,zlib
from pathlib import Path
PHYSICAL_SHA="9baab3440e8878b6dad769c39344ee845b351e153edbd95476ba5316bc955c84"
SIZE=4096
MAX_INDEX=64*1024*1024
def req(x,m):
 if not x:raise ValueError(m)
def sha(b):return hashlib.sha256(b).hexdigest()
def raw(p):
 req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical independent scalar input")
 return p.read_bytes()
def unique(rows):
 d={}
 for k,v in rows:
  req(k not in d,"duplicate scalar JSON key");d[k]=v
 return d
def doc(p):return json.loads(raw(p),object_pairs_hook=unique)
def canonical(x):return json.dumps(x,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False)
def same(a,b):return canonical(a)==canonical(b)
def module(path):
 b=raw(path);req(sha(b)==PHYSICAL_SHA and sys.dont_write_bytecode,"different exact independent physical checker")
 spec=importlib.util.spec_from_file_location("independent_actual_scalar_physical",path)
 req(spec and spec.loader,"missing independent physical checker")
 m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
 req(raw(path)==b,"independent physical checker changed");return m
def ledger(path):
 b=raw(path)
 req(stat.S_IMODE(path.lstat().st_mode)==0o600 and len(b)<=128*1024 and (not b or b.endswith(b"\n")),"noncanonical bounded private scalar ledger")
 rows=[json.loads(line,object_pairs_hook=unique) for line in b.splitlines()]
 req(all(isinstance(r,dict) and set(r)=={"context","role","slot","page_id","input","tag"} and type(r["slot"])is int and type(r["page_id"])is int and r["slot"] in (0,1) and r["role"] in ("meta","root") and r["tag"]=="nil" for r in rows),"unexpected actual scalar ledger row/error tag")
 return rows
def row(context,role,slot,page,value):
 return {"context":context,"role":role,"slot":slot,"page_id":page,"input":value,"tag":"nil"}
def expected_rows(slots,context):
 out=[]
 for s in slots:
  i=s["Slot"];out.append(row(context,"meta",i,i,s["Meta"]));out.append(row(context,"root",i,s["RecordPageID"],s["Root"]))
 return out
def open_proof(physical_path,proof_dir,logs):
 # The outer authenticates exact current physical proof/manifest and its
 # complete historical runner receipt before the first Rust command.
 m=module(physical_path);db=proof_dir/"database";before=doc(proof_dir/"database.before.json")
 req(m.db_census(db)==before,"different full frozen scalar DB")
 native=doc(proof_dir/"scalar.json")
 independent=doc(logs/"native-scalar-independent-checker.stdout")
 req(raw(logs/"native-scalar-observer.status")==raw(logs/"native-scalar-independent-checker.status")==b"0\n"
     and independent["schema"]=="M_FRESH_ORIGINAL_DURABLE_SCALAR_NATIVE_8_CHECK_V1" and independent["actual_native_direct_cases"]==8
     and independent["actual_two_physical_v1_slots"]==2 and independent["actual_meta_controls"]==2 and independent["actual_root_controls"]==2
     and independent["actual_known_meta_format"]==independent["actual_known_root_format"]==2
     and independent["actual_independent_complete_physical_fields_digests"] is True
     and independent["actual_public_root_matches_highest_physical_v1"] is True
     and independent["full_frozen_database_inverse"] is True and independent["same_owned_physical_inverse"] is True,
     "different actual native scalar independent proof")
 b=raw(db/"index.db")
 req(len(b)<=MAX_INDEX and len(b)%SIZE==0 and independent["index"]==m.pin(b) and independent["proof"]==m.pin(raw(proof_dir/"scalar.json")) and native["IndexBytes"]==len(b) and native["SameOwnedFile"] is True and native["ValuesUnchanged"] is True,"different actual bounded native scalar input")
 slots=[]
 for i,s in enumerate(native["Slots"]):
  req(i in (0,1) and s["Slot"]==i and all(s[k]=="nil" for k in ("MetaDecode","RecordDecode","MetaValidate","RootValidate")),"different actual native typed scalar slot")
  p=m.exact_page(b,i,1,0);meta=m.meta_values(p);id=meta["RootRecordPageID"]
  q=m.exact_page(b,id,10,0);root=m.root_values(q,id,meta)
  req(id==s["RecordPageID"] and sha(p)==s["MetaImageSHA"] and sha(q)==s["RecordImageSHA"] and same(meta,s["Meta"]) and same(root,s["Root"]),"actual native scalar fields differ from independent physical view")
  slots.append(s)
 req(len(slots)==2 and slots[0]["Meta"]["CommitSeq"]<slots[1]["Meta"]["CommitSeq"] and m.db_census(db)==before,"different actual physical native slot order")
 return m,slots,b,before
def positive(physical_path,proof_dir,logs,ledger_path):
 m,slots,b,before=open_proof(physical_path,proof_dir,logs)
 actual=ledger(ledger_path);expected=expected_rows(slots,"open:true")+expected_rows(slots,"open:false")
 req(len(actual)==8 and same(actual,expected),"actual original scalar open ledger differs from full native physical typed rows")
 req(raw(proof_dir/"database/index.db")==b and m.db_census(proof_dir/"database")==before,"scalar reader frozen proof inverse")
 return {"actual_original_scalar_calls":8,"actual_meta_calls":4,"actual_root_calls":4,"actual_native_two_slot_typed_order_and_values_equal":True,"actual_both_checksum_modes":True,"actual_known_format_controls_measured_separately_in_source_probe":True,"raw_private_ledger_not_published":True}
def crc_replace(x,off):
 x[off+8:off+12]=bytes(4);x[off+8:off+12]=zlib.crc32(x[off:off+SIZE]).to_bytes(4,"little")
def controls(physical_path,proof_dir,logs,control_db,kind,ledger_path):
 m,slots,original,before=open_proof(physical_path,proof_dir,logs)
 index=control_db/"index.db";b=raw(index);req(len(b)==len(original),"control index extent changed")
 expected=[]
 if kind in ("lock","wal"):
  req(b==original,"unexpected control index mutation before any scalar call")
 elif kind=="store":
  req(b==original,"store control unexpectedly changed actual index")
  expected=expected_rows(slots,"negative-open")
 elif kind=="root":
  # Original A21 root SHA refusal: exact prior mutation in each record,
  # correct CRC but untouched canonical root digest. Meta method is called
  # on unchanged physical slot before SHA rejects the corresponding record.
  copy_bytes=bytearray(original)
  for s in slots:
   i=s["Slot"];id=s["RecordPageID"];off=id*SIZE
   copy_bytes[off+80]^=1;crc_replace(copy_bytes,off)
   meta=m.meta_values(m.exact_page(b,i,1,0));r=m.exact_page(b,id,10,0)
   canonical_root=bytearray(r);canonical_root[8:12]=bytes(4);canonical_root[312:344]=bytes(32)
   req(same(meta,s["Meta"]) and hashlib.sha256(canonical_root).digest()!=r[312:344],"root control does not isolate prior SHA refusal")
   expected.append(row("negative-open","meta",i,i,s["Meta"]))
  req(b==copy_bytes,"different exact prior root-control mutation bytes")
 elif kind=="manifest":
  # Same previous A21 existing unsupported-kind copy, not a new native
  # experiment. Rejoin modified digest bytes to independent physical values;
  # all remaining scalar fields are exactly actual measured native values.
  latest=slots[1];i=latest["Slot"];off=latest["RecordPageID"]*SIZE;meta_off=i*SIZE
  mo=latest["Root"]["Manifest"]["FirstPageID"]*SIZE;n=latest["Root"]["Manifest"]["ByteLength"]
  req(latest["Root"]["Manifest"]["PageCount"]==1 and 33<=n<=4000 and mo+SIZE<=len(original),"manifest control exact extent")
  changed=bytearray(original);payload=bytearray(changed[mo+96:mo+96+n])
  req(int.from_bytes(payload[20:24],"little")==9 and payload[24:33]==b"value-log","different exact old manifest control")
  payload[24:33]=b"bad--kind";digest=hashlib.sha256(payload).digest()
  changed[mo+96:mo+96+n]=payload;changed[mo+56:mo+88]=digest
  changed[off+200:off+232]=digest;changed[off+8:off+12]=bytes(4);changed[off+312:off+344]=bytes(32)
  root_digest=hashlib.sha256(changed[off:off+SIZE]).digest()
  changed[off+312:off+344]=root_digest;changed[meta_off+88:meta_off+120]=root_digest
  for o in (mo,off,meta_off):crc_replace(changed,o)
  req(b==changed and any(digest) and any(root_digest),"different actual prior manifest-control mutation/retained digest")
  expected_slots=copy.deepcopy(slots);expected_slots[1]["Meta"]["RootRecordDigest"]=list(root_digest);expected_slots[1]["Root"]["Manifest"]["Digest"]=list(digest)
  for s in expected_slots:
   i=s["Slot"];id=s["RecordPageID"]
   meta=m.meta_values(m.exact_page(b,i,1,0));root=m.root_values(m.exact_page(b,id,10,0),id,meta)
   req(same(meta,s["Meta"]) and same(root,s["Root"]),"different independently projected control-copy scalar fields")
  expected=expected_rows(expected_slots,"negative-open")
 else:raise ValueError("unknown fixed prior scalar Open control")
 actual=ledger(ledger_path);req(same(actual,expected),"different actual scalar control invocation boundary")
 req(raw(index)==b and raw(proof_dir/"database/index.db")==original and m.db_census(proof_dir/"database")==before,"scalar control and original frozen proof inverse")
 return {"kind":kind,"actual_scalar_calls":len(actual),"actual_meta_calls":sum(r["role"]=="meta" for r in actual),"actual_root_calls":sum(r["role"]=="root" for r in actual),"derived_modified_manifest_copy_projection":kind=="manifest","new_native_execution":False,"raw_private_ledger_not_published":True}

# Separate qualification-only physical control. Preserve ledger()'s strict
# nil requirement for every existing positive and negative boundary.
def fallback_projection(physical_path,proof_dir,logs):
 m,slots,original,before=open_proof(physical_path,proof_dir,logs)
 older,newer=slots
 old_id=older["RecordPageID"];new_id=newer["RecordPageID"];i=newer["Slot"]
 req(older["Slot"]==0 and i==1 and old_id!=new_id and newer["Root"]["Freelist"]["GenerationID"]>0,"different actual two-slot fallback fixture")
 off=new_id*SIZE;mo=i*SIZE
 changed=bytearray(original)
 # A scalar-only invalid value in the newest root. All earlier physical
 # identities, wire fields, meta projection, page/extent and CRC/SHA gates
 # remain valid. The later original method alone owns this rejection.
 changed[off+104:off+112]=bytes(8)
 changed[off+8:off+12]=bytes(4);changed[off+312:off+344]=bytes(32)
 root_digest=hashlib.sha256(changed[off:off+SIZE]).digest()
 changed[off+312:off+344]=root_digest;changed[mo+88:mo+120]=root_digest
 crc_replace(changed,off);crc_replace(changed,mo)
 changed=bytes(changed)
 req(any(root_digest) and changed!=original,"different actual fallback mutation")
 new_meta=copy.deepcopy(newer["Meta"]);new_meta["RootRecordDigest"]=list(root_digest)
 new_root=copy.deepcopy(newer["Root"]);new_root["Freelist"]["GenerationID"]=0
 # Independent checks of the original and exact changed physical fields.
 old_meta=m.meta_values(m.exact_page(changed,0,1,0))
 old_root=m.root_values(m.exact_page(changed,old_id,10,0),old_id,old_meta)
 req(same(old_meta,older["Meta"]) and same(old_root,older["Root"]),"older original slot changed")
 nm=m.exact_page(changed,i,1,0);nr=m.exact_page(changed,new_id,10,0)
 req(same(m.meta_values(nm),new_meta) and nr[312:344]==root_digest and nr[280:312]==nm[56:88]
     and m.u64(nr,104)==0 and m.u64(nr,32)==newer["Root"]["CommitSeq"],"different exact independent fallback fields")
 canonical=bytearray(nr);canonical[8:12]=bytes(4);canonical[312:344]=bytes(32)
 req(hashlib.sha256(canonical).digest()==root_digest,"fallback root digest not canonical")
 expected=expected_rows([older],"scalar-fallback-selection")
 expected.append(row("scalar-fallback-selection","meta",i,i,new_meta))
 last=row("scalar-fallback-selection","root",i,new_id,new_root);last["tag"]="format";expected.append(last)
 selected=("scalar_fallback_selection %d %d %d %d %d\n"%(older["Slot"],older["Meta"]["CommitSeq"],old_id,older["Root"]["UserRootPageID"],older["Root"]["TotalPages"])).encode()
 expected_census=copy.deepcopy(before);expected_census["index.db"].update(m.pin(changed))
 return m,original,before,changed,expected_census,expected,selected

def prepare_fallback(physical_path,proof_dir,logs,control_db):
 # Copy the frozen writer DB without links; never mutate source.
 import os,shutil
 m,original,before,changed,expected_census,_,_=fallback_projection(physical_path,proof_dir,logs)
 db=proof_dir/"database"
 req(control_db.is_absolute() and control_db.parent.resolve(strict=True)==control_db.parent
     and not control_db.exists() and not control_db.is_symlink() and control_db.parent!=db
     and db not in control_db.parents,"fallback copy is not a fresh owned sibling")
 shutil.copytree(db,control_db,symlinks=False)
 req(m.db_census(control_db)==before,"fallback copy initially differs from frozen DB")
 p=control_db/"index.db";req(raw(p)==original,"fallback copied index bytes")
 p.chmod(0o600)
 try:
  fd=os.open(p,os.O_WRONLY|os.O_NOFOLLOW)
  with os.fdopen(fd,"wb") as f:
   req(f.write(changed)==len(changed),"short fallback copy write")
   f.flush()
 finally:p.chmod(0o400)
 req(raw(p)==changed and m.db_census(control_db)==expected_census
     and m.db_census(db)==before,"fallback mutation or original inverse")
 return expected_census

def check_fallback(physical_path,proof_dir,logs,control_db,ledger_path,stdout,stderr,status):
 m,original,before,changed,expected_census,expected,selected=fallback_projection(physical_path,proof_dir,logs)
 req(raw(status)==b"0\n" and raw(stdout)==b"" and raw(stderr)==selected,"actual older slot was not selected")
 b=raw(ledger_path)
 req(stat.S_IMODE(ledger_path.lstat().st_mode)==0o600 and 0<len(b)<=128*1024 and b.endswith(b"\n"),"noncanonical fallback scalar ledger")
 actual=[json.loads(line,object_pairs_hook=unique) for line in b.splitlines()]
 # Entire row equality enforces exactly the known own format tag at the
 # last call and all preceding original nil calls. No adapter fault accepted.
 req(len(actual)==4 and same(actual,expected),"actual typed selection fallback ledger differs")
 req(raw(control_db/"index.db")==changed and m.db_census(control_db)==expected_census
     and raw(proof_dir/"database/index.db")==original and m.db_census(proof_dir/"database")==before,"complete fallback and original fixture inverse")
 return {"actual_original_scalar_calls":4,"actual_older_nil_calls":2,"actual_newer_nil_calls":1,"actual_newer_known_own_format_calls":1,"actual_older_slot_selected":True,"actual_canonical_sha_crc_valid":True,"complete_control_and_original_database_inverse":True,"full_reader_open_success_claimed":False,"new_native_execution":False,"raw_private_ledger_not_published":True}
