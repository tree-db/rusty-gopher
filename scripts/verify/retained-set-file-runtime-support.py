# Retained Set to File runtime support draft. No old command invoked.
import copy, hashlib, io, json, re, stat, zipfile
from collections import Counter
from pathlib import Path

SET_HEAD="eac6834c9358c08c2886d4e8f13318d2c7e769e2"
SET_TREE="93caf5d27eeeeadf83ce23dc44e117227fad5334"
SET_DIAG=(18010245076,1499868,"33a7e60b7fa881a3b4b2a70ef577ad419e0154a3874d0f50268695b16217c0b1")
SET_ASSETS=(18009751104,114307,"b7801826fb7a97b9cfee79e4bd94af04b742432c0cfa201900e8084c94241d25")
SET_RESULT_SHA="c110fa8a200f47dc753872462a862449bc8f18113f535b98274014cdc9f964cf"
SET_DIAGNOSTICS={"bytes":10154601,"sha256":"6928d9897501a81b022d884ef90417ec2f12a8eebb99c38bc86b79b696915fd5"}
SET_NATIVE=(18004569260,10281,"790a95e704cd816f33dc79786e24148fef9de1d4d24a7bbb38954da4bddfd0cf")
SET_NATIVE_STATUS={"status":2,"stdout":{"bytes":963,"sha256":"3df75fe30230a2f91f5bf599c2456f0baa49f7bceddfa2474413a02c2256dab9"},"stderr":{"bytes":227,"sha256":"ee4182913f3186333332f6a58d0adaf2b9def2e1c19af71586ef41f4cad31e5f"}}
SET_INSPECT=(18005254075,2058,"f696699781887d3be3946f7d11faf9784f7ce54e7c8c377a71ec9500797125af")
SET_PRIOR_RESULT={"bytes":533,"sha256":"78cfd3f84dceecf9b1ef33303fa19903806acc48100c160861e50bb7bfde4477"}
SET_NATIVE_ROWS=[
 {"Role":"nil-set","Found":False,"ErrorType":"*errors.errorString","ErrorText":"valuelog: corrupt record","CorruptIdentity":True,"FileNotFoundIdentity":False,"FileNotFoundMatch":False,"DistinctFresh":False},
 {"Role":"missing-key","Found":False,"ErrorType":"*valuelog.fileNotFoundError","ErrorText":"valuelog file 4286578689 not found in snapshot","CorruptIdentity":False,"FileNotFoundIdentity":False,"FileNotFoundMatch":True,"DistinctFresh":True},
 {"Role":"present-nil-file","Found":False,"ErrorType":"*errors.errorString","ErrorText":"valuelog: nil file","CorruptIdentity":False,"FileNotFoundIdentity":False,"FileNotFoundMatch":False,"DistinctFresh":True},
]
def need(v,why):
 if not v:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def physical(p):
 p=Path(p);need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact physical regular input")
 return p.read_bytes()
def zipped(path,credential,names):
 raw=physical(path);need(pin(raw)=={"bytes":credential[1],"sha256":credential[2]},"different exact retained archive bytes")
 with zipfile.ZipFile(io.BytesIO(raw)) as z:
  rows=z.infolist()
  need(len(rows)==len(names) and {x.filename for x in rows}==set(names) and all(not x.is_dir() and not x.flag_bits&1 and x.file_size<=12<<20 and stat.S_IFMT(x.external_attr>>16) in (0,stat.S_IFREG) for x in rows),"different exact retained regular archive roster")
  result={x.filename:z.read(x) for x in rows}
  need(all(len(result[x.filename])==x.file_size for x in rows),"different exact retained uncompressed member")
 return result
def doc(b):return json.loads(b)
def native_set_controls(raw_archive,inspection_archive):
 phases=("profile","cache","native-build","native")
 names={"RESULT.json","INPUT-RECEIPT.json",*(p+s for p in phases for s in (".request.json",".status.json",".stdout",".stderr"))}
 raw=zipped(raw_archive,SET_NATIVE,names);inspect=zipped(inspection_archive,SET_INSPECT,{"RESULT.json"})
 rr=doc(raw["RESULT.json"]);i=doc(inspect["RESULT.json"])
 need(pin(raw["RESULT.json"])==SET_PRIOR_RESULT and i["prior_RESULT"]==SET_PRIOR_RESULT and i["prior_artifact"]=={"id":SET_NATIVE[0],"bytes":SET_NATIVE[1],"sha256":SET_NATIVE[2]} and i["outcome"]=="authenticated_first_actual_native_status_and_bounded_diagnostics","different retained exact original native Set inspection identity")
 st=doc(raw["native.status.json"])
 need(all(st.get(k)==v for k,v in SET_NATIVE_STATUS.items()) and i["processes"]["native"]["status"]==st and pin(raw["native.stdout"])==st["stdout"] and pin(raw["native.stderr"])==st["stderr"],"different original partial native actual status/streams")
 rows=raw["native.stdout"].splitlines(keepends=True);need(len(rows)==4 and all(x.endswith(b"\n") for x in rows),"different actual three Set controls and distinct Open refusal")
 parsed=[doc(x) for x in rows]
 need(parsed[:3]==SET_NATIVE_ROWS and i["actual_native_rows"]==parsed and parsed[3]["Opened"] is False and parsed[3]["Closed"] is False and 'no_wal_fast' in parsed[3]["Error"],"different exact original Set controls/DB.Open refusal")
 return b"".join(rows[:3]),{"actual_original_set_rows":parsed[:3],"original_process_status":2,"separate_original_Open_refusal":parsed[3],"native_set_control_calls":6,"retained_source":{"artifact":SET_NATIVE[0],"inspection":SET_INSPECT[0],"stdout":pin(raw["native.stdout"])}}

def set_sources(diag_archive,asset_archive):
 files={"set.rs","go_memory_types.rs","go_root_cut_abi.rs","go_memory.rs","go_map.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs","set-fragment.json"}
 names={"RESULT.json","diagnostics.json",*(p+s for p in ("profile","cache","go-list","translate") for s in (".stdout",".stderr"))}
 d=zipped(diag_archive,SET_DIAG,names);a=zipped(asset_archive,SET_ASSETS,files);r=doc(d["RESULT.json"])
 need(sha(d["RESULT.json"])==SET_RESULT_SHA and pin(d["diagnostics.json"])==SET_DIAGNOSTICS and r["diagnostics_sha256"]==SET_DIAGNOSTICS["sha256"] and r["diagnostics_bytes"]==SET_DIAGNOSTICS["bytes"] and r["outcome"]=="original_set_summary_selected_map_emitted_private_selected_map_fragment_rendered_no_execution" and r["native_original_executed"] is False and r["rust_application_built_or_executed"] is False,"different actual original Set source-only result")
 local=doc(d["diagnostics.json"])["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
 f=local["fragment"]
 need(doc(a["set-fragment.json"])==f and f["status"]=="fragment_rendered" and f["error_nilness_only"] is False and f["cut_implementation_authority"] is False and f["application_authority"] is False,"different exact retained generated Set fragment")
 done=r["archive_admission"]["focused_source_calls"]
 need(done["selected_map_fragment_rendered"] is True and all(done["emitted_controls"].values()) and len(done["emitted_controls"])==4 and done["generated_files"]=={n:pin(b) for n,b in a.items() if n!="set-fragment.json"},"different exact source asset roster/controls")
 for n,k in (("set.rs","rust_fragment"),("go_memory_types.rs","rust_types"),("go_root_cut_abi.rs","cut_trait_rust")):need(a[n]==f[k].encode(),"different exact emitted Set source member")
 for row in f["selected_map_runtime_sources"]:need(a[row["path"]]==row["source"].encode() and sha(a[row["path"]])==row["sha256"],"different exact authenticated selected map runtime member")
 controls=retained_map_controls(local,f)
 return f,a,controls

def alias_set(sr,dr,a,df):
 # Set TypeSpecs were separately authenticated in original emitted gate.
 # Decoder owner/complete record proof retains named and underlying rows.
 l={x["rust_name"]:x for x in sr["records"]}
 r={x["rust_name"]:x for x in dr["records"]}
 mapping={"Record_2":"Record_13","Record_8":"Record_5","Record_13":"Record_10"}
 identities={"Record_2":"treedb.dev/engine/page.ValuePtr","Record_8":"treedb.dev/internal/valuelog.LeafFrameValuePtrSummary","Record_13":"treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"}
 need(set(l)==set(mapping)|{"Record_19","Record_33","Record_556"} and len(l)==len(sr["records"])==6,"different complete actual Set projection roster")
 pattern=r"crate::go_memory_types::(Record_[0-9]+)"
 def normalized(t):
  def field(m):
   need(m.group(1) in mapping,"different unproved Set nominal alias reference")
   return "crate::go_memory_types::"+mapping[m.group(1)]
  return re.sub(pattern,field,t)
 proof=[]
 for k,v in mapping.items():
  x,y=l[k],r[v];owner=identities[k].rsplit(".",1)[0]
  need(x["go_type"]==y["go_type"]==identities[k] and y["go_owner"]==owner and x["disposition"]=="complete_checked_data_record" and len(x["fields"])==len(y["fields"]),"different exact complete checked Set/Decoder nominal identity")
  for m,n in zip(x["fields"],y["fields"]):
   need(m["disposition"]=="complete_checked_data","different non-complete Set shared field")
   q={u:w for u,w in m.items() if u!="disposition"};q["rust_type"]=normalized(q["rust_type"])
   need(q==n,"different checked Set/Decoder complete field identity and normalized Rust ABI")
  proof.append({"go_type":identities[k],"go_owner":owner,"set_rust_name":k,"decoder_rust_name":v,"set_record_sha256":x["rust_sha256"],"decoder_record_sha256":y["rust_sha256"],"set_declaration_sha256":x["declaration_sha256"]})
 original=a["go_memory_types.rs"].decode()
 blocks=re.findall(r"#\[allow\(non_camel_case_types\)\]\n#\[derive\(Clone, Default\)\]\npub struct (Record_[0-9]+) \{\n(?:    pub [^\n]+\n)*\}\n\n",original)
 pieces=re.findall(r"#\[allow\(non_camel_case_types\)\]\n#\[derive\(Clone, Default\)\]\npub struct Record_[0-9]+ \{\n(?:    pub [^\n]+\n)*\}\n\n",original)
 need("".join(pieces)==original and blocks==list(l),"different exact generated Set type definition roster")
 link=[]
 for k,raw in zip(blocks,pieces):
  need(sha(raw[:-1].encode())==l[k]["rust_sha256"],"different exact original projected Set record bytes")
  if k in mapping:link.append("pub type "+k+" = decoder_types_runtime::go_memory_types::"+mapping[k]+";\n")
  else:link.append(raw)
 for n in ("go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"):
  need(a[n]==df["decoder/"+n],"different exact single shared memory/interface runtime")
 return proof,"".join(link).encode()

EXPECTED_OPS={"box":1,"call":1,"composite":1,"const":3,"declare":2,"is_nil":1,"load":11,"map_lookup":1,"method_ref":1,"store":2,"unary":1}
def independently_join_map(local,f):
 ops=local["instruction_rows"]
 actual=dict(Counter(x["op"] for x in ops))
 need(actual==local["operations"] and len(ops)==local["instructions"],"different recomputed actual physical operation census")
 need(actual==EXPECTED_OPS and [local[k] for k in ("type_rows","blocks","instructions","values","places")]==[557,7,25,23,17],"different exact original verified effect/physical roster")
 m=local["selected_map_lookup"]
 need([m[k] for k in ("nil_guard","nil_return","lookup","absent_guard","absent_return","cut_return","nil_targets","absent_targets")]==[1,2,4,4,5,7,[2,3],[5,6]],"different exact ordered original nil/absence target roles")
 coords=[(x["block"],x["index"]) for x in ops];need(len(set(coords))==len(coords) and coords==sorted(coords),"different actual instruction coordinate order")
 for i in range(1,8):
  n=[j for b,j in coords if b==i];need(n==list(range(len(n))),"different complete actual source block coordinate extent")
 def one(k):
  q=[x for x in ops if x["op"]==k];need(len(q)==1,"different exact one physical source effect "+k);return q[0]
 call=one("call");c=local["calls"];need(len(c)==1,"different one retained checked target")
 c=c[0];need((call["block"],call["index"],call["inputs"],call["results"],call["callee"],call.get("symbol",0),call.get("instance",0))==(c["block"],c["instruction"],[19,20,21],[22,23],18,0,0) and c["instance"]==2 and c["symbol"]==11 and c["method_value"]==18 and c["receiver_value"]==17,"different exact actual source cut instruction")
 method=one("method_ref");need(method["inputs"]==[17] and method["results"]==[18] and method["symbol"]==11 and method["instance"]==2,"different actual sampled method producer")
 lookup=one("map_lookup");need(lookup["block"]==4 and lookup["places"]==[10] and lookup["results"]==[8,9],"different exact physical map effect")
 box=one("box");comp=one("composite");need(box["block"]==comp["block"]==5 and box["inputs"]==[15] and box["results"]==[16] and comp["inputs"]==[13,14] and comp["results"]==[15],"different exact fresh checked error effect")
 rr={x["block"]:x for x in local["returns"]};need(set(rr)=={2,5,7} and [rr[k]["inputs"] for k in (2,5,7)]==[[3,4],[12,16],[22,23]],"different ordered actual return roles")
 # The local diagnostic does not expose jump terminators independently.
 # Join the actual retained emitted block/branch lines as distinct proof.
 parts=re.split(r"(?m)^([1-9][0-9]*) => \{$",f["rust_fragment"])
 need(len(parts)==15,"different actual emitted block role extent")
 blocks={int(parts[j]):[x.strip() for x in parts[j+1].splitlines() if x.strip()] for j in range(1,len(parts),2)}
 for b,line in {1:"pc = if t_2 { 2 } else { 3 };",3:"pc = 4;",4:"pc = if t_11 { 5 } else { 6 };",6:"pc = 7;"}.items():
  need(blocks[b].count(line)==1,"different actual emitted ordered source branch/jump")
 return {"operations":actual,"ordered_nil_targets":m["nil_targets"],"ordered_absent_targets":m["absent_targets"],"actual_emitted_jumps":[[3,4],[6,7]],"exact_call":[call["block"],call["index"]]}
def retained_map_controls(local,f):
 proof=independently_join_map(local,f)
 controls={}
 def reject(key,m,reason):
  try:independently_join_map(m,f)
  except ValueError as e:need(str(e)==reason,"different copied retained physical control rejection")
  else:raise ValueError("different copied retained accepted negative "+key)
  controls[key]=True
 for k in ("nil_targets","absent_targets"):
  m=copy.deepcopy(local);m["selected_map_lookup"][k].reverse()
  reject("reversed_"+k,m,"different exact ordered original nil/absence target roles")
 m=copy.deepcopy(local);row=copy.deepcopy(next(x for x in m["instruction_rows"] if x["op"]=="call"));row["index"]+=1;row["results"]=[]
 m["instruction_rows"].append(row);m["instructions"]+=1
 reject("extra_physical_call_stale_census",m,"different recomputed actual physical operation census")
 m["operations"]["call"]+=1
 reject("extra_physical_call_consistent_census",m,"different exact original verified effect/physical roster")
 return {"actual":proof,"copied_controls":controls}
