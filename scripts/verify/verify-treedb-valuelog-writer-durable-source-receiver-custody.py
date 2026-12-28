#!/usr/bin/env python3
"""Authenticate durable actual generated Writer source and receiver custody.

Only exact retained source/diagnostic ZIPs and original pinned source
bytes are read. No original compiler, native/Rust program, or writer is
executed. Copied receipt control is serialized evidence, not executable
or claimed verifier-valid ordinary IR.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import runpy
import stat
import subprocess
import zipfile

PARENT="eb2ad86fc74e9354fcaf166e995f2d44057cd582"
DIAG_ID=18021524698
DIAG_ZIP_SIZE=1515493
DIAG_ZIP_SHA="ed6498ecef30abbab8628a4a39755e84018bf587c32708ec6d84037aaf08591f"
SOURCE_ID=18022222823
SOURCE_ZIP_SIZE=108552
SOURCE_ZIP_SHA="a238deefc365342a3713cccd055464480f9fa96fed87f9a5c62b59f30df090de"
RESULT_SHA="ad1b8dddc549a0976ef38c5a3abe8391fbb49e2cfacf109e7651d42fbf8ef8eb"
DIAG_SHA="d86592e533694b81156883b6cb6dac12a32d0fe3f9de95fb96cbd45c2b86457d"
DIAG_SIZE=10273392
BUNDLE_SHA="59aad315b35c168de2d47465709493118983413c2008369bd33d140e3c238757"
SOURCE_ROOT="docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28"
PURE="scripts/verify/verify-treedb-valuelog-writer-retained-five-physical-controls.py"
PURE_BLOB="a11219e15badad151fd719a4ca5d9e421962aae1"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
WRITER_FILE="internal/valuelog/writer.go"
WRITER_BLOB="5eca591bef595c7b51cc036c4098090637f4f90e"
WRITER_SHA="685bc2c11ae6168b402a91cf0b4c642ee5eb4bdb5a1a2540c920d5de56e65109"
DIAG_ROSTER={"RESULT.json","profile.stdout","profile.stderr","cache.stdout","cache.stderr","go-list.stdout","go-list.stderr","translate.stdout","translate.stderr","diagnostics.json"}
EXPECTED={
    "go_callable.rs": {
        "sha256": "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
        "size": 4908
    },
    "go_fmt_scalar.rs": {
        "sha256": "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c",
        "size": 77657
    },
    "go_interface.rs": {
        "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
        "size": 21738
    },
    "go_interface_std.rs": {
        "sha256": "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
        "size": 27581
    },
    "go_memory.rs": {
        "sha256": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
        "size": 29410
    },
    "go_memory_types.rs": {
        "sha256": "168118ec67b1f354885f60a3e4b32bb14f59772a46e49f958ab340c67a65e705",
        "size": 465
    },
    "go_root_cut_abi.rs": {
        "sha256": "7118eee254808f20c3e87b10d8609099de4abeacb311d822ecaa3803973d3022",
        "size": 546
    },
    "writer-fragment.json": {
        "sha256": "84731e6f9192fd38c4d8755c43fb5c4a70197f7d728d28817400697afc92a78e",
        "size": 34463
    },
    "writer.rs": {
        "sha256": "a1cd366f2f2d1485bd1ab77bbe2da3844ab596dba4ae825f8a9110694bf8b659",
        "size": 13789
    }
}

class ProbeError(RuntimeError):pass
def need(ok,reason):
    if not ok:raise ProbeError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def span(row,start,end):return row=={"known":True,"go_start":start,"go_end":end}
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"different physical input file")
    return p
def pinned_file(root,relative,expected):
    p=physical(root/relative);raw=p.read_bytes()
    need(blob(raw)==expected,"different exact pinned source file")
    return p

def read_archive(path,size,digest,roster,wanted,max_size):
    path=physical(path)
    need(path.stat().st_size==size and sha(path.read_bytes())==digest,"different exact final prior artifact ZIP bytes")
    members={}
    with zipfile.ZipFile(path) as z:
        rows=z.infolist()
        need(len(rows)==len(roster) and {r.filename for r in rows}==roster and len({r.filename for r in rows})==len(rows),
             "different exact prior artifact member roster")
        need(sum(r.file_size for r in rows)<=max_size,"different bounded retained artifact expansion")
        for r in rows:
            need(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and r.file_size>=0,"different regular retained member")
            if r.filename in wanted:members[r.filename]=z.read(r)
    need(set(members)==wanted,"different requested retained member roster")
    return members

def verify_receiver(ir,original,fragment):
    owner=ir["formal_rows"][0]
    ops={(x["block"],x["index"]):x for x in ir["instruction_rows"]}
    places={x["id"]:x for x in ir["place_rows"]};values={x["id"]:x for x in ir["value_rows"]}
    dst,parent,sample=places[20],places[19],places[18]
    load,store=ops[(7,0)],ops[(7,4)]
    field=[x for x in ir["fields"] if x["place"]==20]
    need(owner.get("index")==-1 and owner.get("name")=="w" and owner.get("symbol")==2 and owner.get("type")=="*treedb.dev/internal/valuelog.Writer" and
         span(owner.get("span"),10622,10623) and original[10622:10623]==b"w",
         "different independently pinned actual formal receiver")
    need(original[10939:10940]==b"w" and original[10939:10955]==b"w.summaryScratch" and
         len(field)==1 and field[0].get("parent")==19 and field[0].get("ordinal")==88 and field[0].get("name")=="summaryScratch" and field[0].get("direct_receiver") is True and
         dst.get("kind")=="field" and dst.get("parent")==19 and dst.get("field_path")==[88] and dst.get("type")=="[]byte" and span(dst.get("span"),10939,10955) and
         parent.get("kind")=="deref" and parent.get("base")==23 and parent.get("type")=="treedb.dev/internal/valuelog.Writer" and span(parent.get("span"),10939,10955) and
         not any(parent.get(x) for x in ("symbol","parent","index","field_path")),
         "different exact independently verified descriptor store receiver dereference")
    need(load.get("op")=="load" and load.get("places")==[18] and load.get("results")==[23] and not load.get("inputs") and
         load.get("type")==owner["type"] and span(load.get("span"),10939,10940) and
         values[23].get("type")==owner["type"] and span(values[23].get("span"),10939,10940) and
         sample.get("kind")=="symbol" and sample.get("name")=="w" and sample.get("symbol")==owner["symbol"] and sample.get("type")==owner["type"] and span(sample.get("span"),10939,10940) and
         not any(sample.get(x) for x in ("parent","base","index","field_path")) and
         [(k,x) for k,x in ops.items() if 23 in (x.get("results") or [])]==[((7,0),load)],
         "different exact earlier source receiver load into descriptor store")
    need([p["id"] for p in ir["place_rows"] if p.get("base")==23]==[19] and
         not any(p.get("index")==23 for p in ir["place_rows"]) and
         not any(23 in (x.get("inputs") or []) or x.get("callee")==23 for x in ir["instruction_rows"]) and
         not any(23 in (x.get("inputs") or []) for x in ir["terminator_rows"]) and
         store.get("op")=="store" and store.get("places")==[20] and store.get("inputs")==[26] and span(store.get("span"),10939,10965),
         "different exact solely sampled descriptor store receiver and ordering")
    writes=fragment["writes"]
    need(len(writes)==1 and writes[0]["field"]==field[0] and writes[0]["block"]==7 and writes[0]["instruction"]==4 and writes[0]["value"]==26 and
         span(writes[0]["source_span"],10939,10965),"different generated Writer descriptor store receipt")
    return {"formal":2,"formal_place":18,"dereference_place":19,"receiver_value":23,"block":7,"load":0,"store":4,"destination_place":20,"field":88}

def main():
    ap=argparse.ArgumentParser();ap.add_argument("--diagnostic-artifact",type=Path,required=True);ap.add_argument("--source-artifact",type=Path,required=True)
    ap.add_argument("--repository",type=Path,required=True);ap.add_argument("--original-source",type=Path,required=True);ap.add_argument("--out",type=Path,required=True);a=ap.parse_args()
    need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists(),"different fresh evidence output")
    a.out.mkdir(mode=0o700)
    result={"schema":"rg-retained-original-writer-source-receiver-custody/v1","parent":PARENT,"outcome":"failed",
            "diagnostic_artifact":DIAG_ID,"source_artifact":SOURCE_ID,"diagnostic_zip_sha256":DIAG_ZIP_SHA,"source_zip_sha256":SOURCE_ZIP_SHA,
            "retained_result_sha256":RESULT_SHA,"retained_diagnostics_sha256":DIAG_SHA,"public_source_bundle_sha256":BUNDLE_SHA,
            "compiler_executed":False,"native_executed":False,"rust_executed":False,"database_executed":False,"raw_zip_preserved":False}
    try:
        d=read_archive(a.diagnostic_artifact,DIAG_ZIP_SIZE,DIAG_ZIP_SHA,DIAG_ROSTER,{"RESULT.json","diagnostics.json"},32*1024*1024)
        source_roster={"RESULT.json"}|{"fragment-assets/"+n for n in EXPECTED}
        z=read_archive(a.source_artifact,SOURCE_ZIP_SIZE,SOURCE_ZIP_SHA,source_roster,source_roster,2*1024*1024)
        need(sha(d["RESULT.json"])==RESULT_SHA and d["RESULT.json"]==z["RESULT.json"] and len(d["diagnostics.json"])==DIAG_SIZE and sha(d["diagnostics.json"])==DIAG_SHA,
             "different finalized actual Writer RESULT and diagnostic bytes")
        report,diag=json.loads(d["RESULT.json"]),json.loads(d["diagnostics.json"])
        focus=report["archive_admission"]["focused_source_calls"];raw_focus=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]
        raw=raw_focus["root_cut_local_ir"];fragment=raw["fragment"];ir=copy.deepcopy(raw);ir.pop("fragment")
        need(ir==focus["method_local_ir"] and ir.get("status")=="local_ir_checked" and fragment.get("status")=="fragment_rendered" and
             focus["checked_method_fragment"]["status"]=="fragment_rendered" and report["outcome"]=="original_writer_summary_trailer_named_length_method_fragment_private_method_fragment_rendered_no_execution" and
             report.get("native_original_executed") is False and report.get("rust_application_built_or_executed") is False and fragment.get("application_authority") is False and
             fragment.get("cut_implementation_authority") is False and fragment.get("full_go_layout") is False,
             "different actual source-only generated Writer evidence")
        source=physical(a.original_source/WRITER_FILE)
        original=source.read_bytes()
        head=subprocess.run(["git","-C",str(a.original_source),"rev-parse","HEAD"],check=True,capture_output=True).stdout.decode().strip()
        need(head==ORIGINAL and len(original)==111030 and blob(original)==WRITER_BLOB and sha(original)==WRITER_SHA,"different exact original Writer source")
        old=runpy.run_path(str(pinned_file(a.repository,PURE,PURE_BLOB)),run_name="retained_writer_prior_physical_definitions")
        ns={"need":need,"ProbeError":ProbeError}
        old["independent"](ns,ir,original)
        result["receiver_chain"]=verify_receiver(ir,original,fragment)
        # A real, same-typed earlier receiver sample (loaded in the
        # entry arm) has the wrong sampled source occurrence. No change
        # to field metadata or the checked descriptor RHS is needed.
        stale=copy.deepcopy(ir)
        old_base=next(x for x in stale["value_rows"] if x["id"]==4)
        current_base=next(x for x in stale["value_rows"] if x["id"]==23)
        need(old_base["type"]==current_base["type"] and old_base["id"]!=current_base["id"],"different actual earlier same-type receiver sample")
        next(x for x in stale["place_rows"] if x["id"]==19)["base"]=4
        old["independent"](ns,stale,original)
        try:verify_receiver(stale,original,fragment)
        except ProbeError as error:need("descriptor store receiver dereference" in str(error),"different copied receiver custody refusal")
        else:need(False,"accepted copied previous receiver sample")
        result["copied_stale_same_type_receiver"]={"old_serialized_predicate_accepted":True,"new_independent_predicate_refused":True}
        source_files={}
        for name,want in EXPECTED.items():
            raw_bytes=z["fragment-assets/"+name];durable=physical(a.repository/SOURCE_ROOT/name).read_bytes()
            need(len(raw_bytes)==want["size"] and sha(raw_bytes)==want["sha256"] and raw_bytes==durable,"different exact durable generated source asset")
            source_files[name]=raw_bytes
        for field,name in (("rust_fragment","writer.rs"),("rust_types","go_memory_types.rs"),("cut_trait_rust","go_root_cut_abi.rs")):
            need(fragment[field].encode()==source_files[name],"different durable raw compiler generated source")
        receipt={k:v for k,v in fragment.items() if k not in ("rust_fragment","rust_types","cut_trait_rust","caller_runtime_sources")}
        need(receipt==json.loads(source_files["writer-fragment.json"]),"different exact durable fragment manifest from raw compiler receipt")
        runtime={x["path"]:x["source"].encode() for x in fragment["caller_runtime_sources"]}
        need(set(runtime)==set(EXPECTED)-{"writer.rs","go_memory_types.rs","go_root_cut_abi.rs","writer-fragment.json"} and
             all(v==source_files[k] for k,v in runtime.items()),"different complete durable raw runtime source")
        result["exact_durable_assets"]=len(EXPECTED);result["assets"]=EXPECTED
        result["outcome"]="durable_actual_original_writer_source_receiver_custody_passed"
    finally:
        (a.out/"RESULT.json").write_text(json.dumps(result,sort_keys=True,indent=2)+"\n")
        print(json.dumps(result,sort_keys=True))
    return 0
if __name__=="__main__":raise SystemExit(main())
