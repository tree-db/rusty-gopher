#!/usr/bin/env python3
"""Retained #2012 selected-literal first refusal: exact owner index geometry.
No source/compiler/native/Rust execution or raw ZIP reconstruction."""
import argparse,copy,hashlib,io,json,re,stat,zipfile
from pathlib import Path
ARCHIVE_BYTES=2374106
ARCHIVE_SHA="269b92b8765169f80259fc8ab680a8ed451ccdae5f1f0a23d10c2354f777e1a7"
RESULT_SHA="a735cc82c891cb44424035aaf5a8358850670ccc8957a313df483e3e2c8eff9e"
DIAG_SHA="23a2689b9c62288bc6a849592160d4f9551fc8d18502e90fbfb55d2938df6ba4"
LEX_SHA="ed3c6c60d3f02d93eeee8d48cd36d2af9dd34fe44735316700c5a8e45ba157eb"
FOCUS_BLOB="ba3cae5836d37b1e648f4b907c1412d61a78cc7c"
OWNER="treedb.dev/engine/db"
ROOT="go.method/v1:treedb.dev/engine/db#DB.maintenanceReachabilityScan"
MEMBERS={"RESULT.json","LEXICAL-CLOSURES.json","profile.stdout","profile.stderr","cache.stdout","cache.stderr","go-list.stdout","go-list.stderr","translate.stdout","translate.stderr","diagnostics.json"}
def sha(b):return hashlib.sha256(b).hexdigest()
def blob(b):return hashlib.sha1(("blob %d\0"%len(b)).encode()+b).hexdigest()
def need(ok,why):
 if not ok:raise ValueError(why)
def regular(p):
 need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact physical input")
 return p.read_bytes()
def archive(p):
 b=regular(p)
 need(len(b)==ARCHIVE_BYTES and sha(b)==ARCHIVE_SHA,"different exact retained selected source ZIP")
 with zipfile.ZipFile(io.BytesIO(b)) as z:
  rows=z.infolist()
  need(len(rows)==len(MEMBERS) and set(x.filename for x in rows)==MEMBERS and all(not x.is_dir() and 0<=x.file_size<=64*1024*1024 and stat.S_IFMT(x.external_attr>>16) in (0,stat.S_IFREG) for x in rows) and sum(x.file_size for x in rows)<=128*1024*1024,"different exact retained regular source-only member roster")
  return {x.filename:z.read(x) for x in rows}
def stream(data):
 s=data.decode();d=json.JSONDecoder();i=0;rows=[]
 while True:
  while i<len(s) and s[i].isspace():i+=1
  if i==len(s):return rows
  value,i=d.raw_decode(s,i);rows.append(value)
  need(len(rows)<=4096 and isinstance(value,dict),"different retained selected package stream")
def caps(raw):
 need(blob(raw)==FOCUS_BLOB,"different exact selected compiler focus source")
 s=raw.decode()
 literals={k:int(v) for k,v in re.findall(r"(?m)^\s*typedIRArchiveFocus(MaxOwners|MaxFiles|MaxIndexRows) = (\d+)$",s)}
 need(literals=={"MaxOwners":32,"MaxFiles":512,"MaxIndexRows":4096},"different actual existing focus owner caps")
 clause="if len(indexes)>=typedIRArchiveFocusMaxOwners||len(p.Files)>typedIRArchiveFocusMaxFiles-indexedFiles||len(item.Declarations)>typedIRArchiveFocusMaxIndexRows-out.IndexedDeclarations{"
 need(s.count(clause)==1 and s.count('fmt.Errorf("focused checked source owner index budget exceeded")')==1 and s.index("idx,e:=indexOwner(rootOwner)")<s.index("typedIRArchiveSelectedLiteralCapture(l,current"),"different actual selected initial owner index guard chronology")
 return literals
def inspect(typed,listed,limits):
 a=typed["archive_source_admission"];c=a["diagnostic_checked_source"];f=c["focused_source_calls"]
 need(typed["stage"]=="source" and typed["status"]=="failed" and typed["graph_state"]=="not_built" and typed["functions"]==[] and typed["override_candidates"]==[] and a["diagnostic_focus"]==ROOT and a["diagnostic_focus_closure"]=="36061" and a["diagnostic_focus_cuts_only"] is True and not a.get("diagnostic_focus_cut_local_ir") and c["diagnostic_roster_complete"] is True,"different retained selected original source-only authority")
 need(f["status"]=="incomplete" and f["failure"]=="focused checked source owner index budget exceeded" and f["root"]==ROOT and f["selected_literal_offset"]=="36061" and f["indexed_owners"]==f["indexed_declarations"]==f["visited_nodes"]==0 and f["bodies"]==f["sites"]==[] and not f.get("cut_declarations") and not f.get("selected_literal") and not f.get("complete_selected_literal_cut_census"),"not initial selected root index boundary")
 rows=c["packages"]
 need(len(rows)==94 and len({r["package"] for r in rows})==94 and c["typechecked_packages"]==94 and c["checked_declarations"]==16540 and sum(len(r["declarations"]) for r in rows)==16540,"different exact retained checked package/declaration roster")
 roots=[r for r in rows if r["package"]==OWNER]
 need(len(roots)==1 and roots[0]["status"]=="source_typechecked","different exact independently checked root owner")
 owner=roots[0];files=owner["sources"];decls=owner["declarations"]
 selected=[r for r in listed if r["ImportPath"]==OWNER]
 need(len(listed)==229 and len(selected)==1,"different exact prior selected root package")
 expected=["engine/db/"+x for x in selected[0]["GoFiles"]]
 pin=a["selected_source_input"]["LocalSourceSHA"]
 need(len(files)==len(expected) and len(set(expected))==len(expected) and set(x["go_file"] for x in files)==set(expected) and len({x["go_file"] for x in files})==len(files) and all(pin.get(x["go_file"])==x["sha256"] and type(x["bytes"]) is int and x["bytes"]>0 for x in files),"different actual checked root owner file census")
 ids=[r["id"] for r in decls]
 need(ids==sorted(set(ids)) and all(r["go_file"] in expected and pin.get(r["go_file"])==r["go_sha256"] and r["status"] in ("source_checked_unprobed","bodyless_source_checked_unprobed") for r in decls),"different actual root owner declaration ancestry")
 matches=[r for r in decls if r["id"]==ROOT]
 need(len(matches)==1 and matches[0]["go_file"]=="engine/db/maintenance_reachability.go" and matches[0]["go_start"]==7003 and matches[0]["go_end"]==57885 and matches[0]["declaration_sha256"]=="9b1d14516987bd674e19ce0731dcd698ce62935135319e4b5df015ad9c3654fb","different actual independently checked root declaration")
 exceeded={"files":len(files)>limits["MaxFiles"],"declarations":len(decls)>limits["MaxIndexRows"]}
 need(any(exceeded.values()),"different exact measured root-owner budget cause")
 return {"actual_checked_owner":OWNER,"selected_file_count":len(files),"checked_declaration_count":len(decls),"existing_caps":limits,"initial_index_counters":{"owners":0,"declarations":0,"nodes":0},"exceeded":exceeded,"root_declaration":matches[0],"checked_roster_complete":True,"typechecked_packages":94,"checked_declarations":16540,"selected_packages":229,"actual_root_owner_files_sha256":sha(json.dumps(files,sort_keys=True,separators=(",",":")).encode()),"actual_root_owner_declarations_sha256":sha(json.dumps(decls,sort_keys=True,separators=(",",":")).encode())}
def main():
 p=argparse.ArgumentParser()
 for k in ("zip","focus-source","out"):p.add_argument("--"+k,type=Path,required=True)
 a=p.parse_args()
 m=archive(a.zip)
 need(sha(m["RESULT.json"])==RESULT_SHA and len(m["diagnostics.json"])==15638773 and sha(m["diagnostics.json"])==DIAG_SHA and len(m["LEXICAL-CLOSURES.json"])==68166 and sha(m["LEXICAL-CLOSURES.json"])==LEX_SHA,"different exact retained result, diagnostics or independent lexical receipt")
 result=json.loads(m["RESULT.json"]);lex=json.loads(m["LEXICAL-CLOSURES.json"]);typed=json.loads(m["diagnostics.json"]);listed=stream(m["go-list.stdout"])
 need(result["outcome"]=="original_selected_process_range_literal_source_boundary_observed_no_complete_root_cuts" and result["diagnostics_sha256"]==DIAG_SHA and result["archive_admission"]["focused_source_calls"]["selected_checked_capture_source"]["complete_checked_capture_identities"] is False and result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and len(lex["closures"])==21 and len(lex["calls"])==353,"different exact prior measured nonqualifying source scope")
 limits=caps(regular(a.focus_source))
 proof=inspect(typed,listed,limits)
 def mutated(edit,why):
  t=copy.deepcopy(typed)
  edit(t["archive_source_admission"]["diagnostic_checked_source"])
  try:inspect(t,listed,limits)
  except ValueError as e:need(str(e)==why,"different copied root owner refusal: "+str(e));return True
  raise ValueError("copied contradictory root owner receipt admitted")
 controls={
  "later_index_counter":mutated(lambda c:c["focused_source_calls"].update(indexed_owners=1),"not initial selected root index boundary"),
  "missing_actual_file":mutated(lambda c:next(r for r in c["packages"] if r["package"]==OWNER)["sources"].pop(),"different actual checked root owner file census"),
  "missing_actual_declaration":mutated(lambda c:next(r for r in c["packages"] if r["package"]==OWNER)["declarations"].pop(),"different exact retained checked package/declaration roster")}
 out={"schema":"rg-retained-selected-root-owner-index-geometry/v1","outcome":"actual_retained_initial_root_owner_index_boundary","archive":{"bytes":ARCHIVE_BYTES,"sha256":ARCHIVE_SHA},"retained_result_sha256":RESULT_SHA,"retained_diagnostics_sha256":DIAG_SHA,"retained_lexical_sha256":LEX_SHA,"proof":proof,"copied_controls":controls,"source_compiler_reexecuted":False,"native_reexecuted":False,"rust_reexecuted":False,"typed_capture_source_qualified":False}
 need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists(),"different fresh retained proof output")
 a.out.mkdir(mode=0o700)
 raw=(json.dumps(out,sort_keys=True,indent=2)+"\n").encode()
 with (a.out/"RESULT.json").open("xb") as f:f.write(raw)
 print(json.dumps({**out,"result_sha256":sha(raw)},sort_keys=True))
if __name__=="__main__":main()
