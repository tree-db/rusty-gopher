#!/usr/bin/env python3
"""Verify only durable public generated source bytes and the exact
independent Get16 off-formal load provenance. No compiler/native/Rust
execution, no raw DB, old executable or observation extraction.
"""
import argparse
import hashlib
import io
import json
from pathlib import Path
import zipfile

ARTIFACT_SIZE=872483
ARTIFACT_SHA="9c3604af2808cb9bcd44cfdb85945b374182ffe386db3f5e4bcc4cc7a3ed3159"
HISTORICAL_DIAGNOSTICS_SHA="6b07db80e982b6c30b9cc10bdf37fd439075ca922ec0fdf2c211315da47c1c"
SOURCE_SHA="22ae852b9286679565ecc60874900595ff447fe6ac2d4d16e993df2bee223064"
NAMES=("advance_generated.rs","ensure_generated.rs","get16_generated.rs","go_advance_cut_abi.rs","go_advance_types.rs","go_ensure_types.rs",
       "go_memory_types.rs","go_root_cut_abi.rs","go_setkey_types.rs","next_adapter.rs","root.rs","setkey_generated.rs")
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return [len(raw),sha(raw)]
def read(path,limit):
    need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and path.stat().st_size<=limit,"different actual bounded physical source file")
    return path.read_bytes()
def span(a,b):return {"known":True,"go_start":a,"go_end":b}
def main():
    p=argparse.ArgumentParser();p.add_argument("--archive",type=Path,required=True);p.add_argument("--source",type=Path,required=True);a=p.parse_args()
    directory=a.source
    need(directory.is_absolute() and directory.resolve(strict=True)==directory and directory.is_dir() and
         {p.name for p in directory.iterdir()}==set(NAMES)|{"manifest.json"},"different exact durable public source file roster")
    manifest=json.loads(read(directory/"manifest.json",32768))
    need(manifest["schema"]=="rg-durable-public-generated-iterator-movement-source/v1" and
         manifest["qualified_witness_head"]=="2665430029b0bdb6e25b94d60fe57fb61512b2f2" and
         manifest["qualified_source_artifact"]=={"id":18004185590,"bytes":ARTIFACT_SIZE,"sha256":ARTIFACT_SHA} and
         set(manifest["linked_public_source"])==set(NAMES) and manifest["entered_hand_movement_cut"] is False and
         manifest["compiler_native_rust_executed"] is False,"different exact compact source custody")
    raw={name:read(directory/name,128<<10) for name in NAMES}
    need(all(pin(data)==manifest["linked_public_source"][name] for name,data in raw.items()),"different durable public linked source bytes")
    archive=read(a.archive,ARTIFACT_SIZE)
    need(len(archive)==ARTIFACT_SIZE and sha(archive)==ARTIFACT_SHA,"different exact previously qualified source proof archive")
    with zipfile.ZipFile(io.BytesIO(archive)) as z:
        member="proof/get16-source/retained-diagnostics.json"
        rows=z.infolist()
        need(len(rows)==len({r.filename for r in rows})==98 and member in {r.filename for r in rows},"different exact actual retained source proof member roster")
        # Each durable file is joined directly to its authenticated archive
        # member, not just to a simultaneously supplied manifest.
        retained={}
        for name in NAMES:
            source_member=("proof/materialized-hand-adapter.rs" if name=="next_adapter.rs" else "rust-live/src/"+name)
            need(source_member in {r.filename for r in rows},"missing exact authenticated public source member")
            source_info=z.getinfo(source_member)
            need(not source_info.is_dir() and not(source_info.flag_bits&1) and 0<source_info.file_size<=128<<10,"different bounded public source member")
            retained[name]=z.read(source_member)
            need(len(retained[name])==source_info.file_size,"different exact public source member extent")
        def verify_public(candidate,pins):
            need(set(candidate)==set(pins)==set(retained)==set(NAMES) and
                all(pin(candidate[name])==pins[name] and candidate[name]==retained[name] for name in NAMES),
                "different directly authenticated public source bytes")
        verify_public(raw,manifest["linked_public_source"])
        # A changed non-Get16 source and a recomputed manifest pin must
        # still fail the immutable archive equality, not the hash check.
        forged={**raw,"root.rs":raw["root.rs"]+b"\\n"}
        forged_pins={**manifest["linked_public_source"],"root.rs":pin(forged["root.rs"])}
        try:verify_public(forged,forged_pins)
        except ValueError:pass
        else:raise ValueError("accepted copied source and recomputed public manifest pin")
        verify_public(raw,manifest["linked_public_source"])
        info=z.getinfo(member);need(not info.is_dir() and not(info.flag_bits&1) and 0<info.file_size<=8<<20,"different bounded prior public checked source receipt")
        data=z.read(member)
    need(len(data)==info.file_size,"different actual bounded member extent in the exact immutable authenticated ZIP")
    actual_diagnostics_sha=sha(data)
    print("RG_DURABLE_GET16_AUTHENTICATED_MEMBER",json.dumps({"member":member,"bytes":len(data),"sha256":actual_diagnostics_sha,"historical_diagnostics_sha256":HISTORICAL_DIAGNOSTICS_SHA,"byte_equal_to_historical_digest":actual_diagnostics_sha==HISTORICAL_DIAGNOSTICS_SHA},sort_keys=True))
    local=json.loads(data)["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    decl=local["declaration"]
    need(local["status"]=="local_ir_checked" and decl["id"]=="go.func/v1:treedb.dev/internal/tree#getUint16LEAt" and
         decl["go_sha256"]=="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c" and
         decl["go_start"]==3011 and decl["go_end"]==3118 and local["blocks"]==1 and local["instructions"]==18,
         "different original independently verified Get16 source/physical frame")
    frag=local["fragment"]["primitive_read_receipt"]
    source=raw["get16_generated.rs"]
    need(frag["rust_fragment"].encode()==source and frag["rust_sha256"]==SOURCE_SHA==sha(source),"different exact qualified generated Get16 bytes")
    formal=[r for r in local["formal_rows"] if r["index"]==1]
    need(len(formal)==1 and formal[0]["name"]=="off" and formal[0]["type"]=="int" and formal[0]["symbol"]==3,
         "different exact checked off formal identity")
    points={v:r for r in local["instruction_rows"] for v in r["results"]}
    values={r["id"]:r for r in local["value_rows"]}
    places={r["id"]:r for r in local["place_rows"]}
    need(len(points)==len(values)==18 and len(places)==9,"different complete prior physical source roster")
    reads=frag["primitive_read_proof"]["reads"]
    need(len(reads)==3,"different exact original three indexed read roles")
    checks=[]
    for read_row,source_extent,expected in ((reads[0],(3065,3068),2),(reads[2],(3106,3109),11)):
        index=points[read_row["index"]]
        need(index["op"]=="binary" and index["token"]=="+" and len(index["inputs"])==2,"different exact checked original index addition")
        left,right=index["inputs"];load=points[left];constant=points[right]
        need(left==expected and load["op"]=="load" and load["inputs"]==[] and len(load["places"])==1 and load["results"]==[left] and
             load["span"]==values[left]["span"]==span(*source_extent) and values[left]["type"]=="int",
             "different actual checked off source and sampled physical load")
        place=places[load["places"][0]]
        need(place["kind"]=="symbol" and place["symbol"]==formal[0]["symbol"] and place["type"]=="int" and place["span"]==span(*source_extent) and
             not place.get("parent") and not place.get("base") and not place.get("index") and not place.get("field_path") and
             constant["op"]=="const" and constant.get("scalar_constant")=="1" and
             load["block"]==constant["block"]==index["block"]==1 and load["index"]<constant["index"]<index["index"],
             "different actual canonical checked formal place and ordered addition producers")
        checks.append({"left":left,"right":right,"index":read_row["index"],"source_span":list(source_extent),
            "formal_symbol":formal[0]["symbol"],"place":place["id"],"load_instruction":load["index"],"addition_instruction":index["index"]})
    def verify(candidate,digest):
        need(sha(candidate)==digest,"different actual source byte digest")
        lines=[line.strip() for line in candidate.decode().splitlines() if line.strip()]
        for row in checks:
            left=row["left"];symbol=row["formal_symbol"];index=row["index"];right=row["right"]
            load=f"t_{left} = (v_{symbol}_g_off).load();";addition=f"t_{index} = t_{left}.wrapping_add(t_{right});"
            need(sum(x.startswith(f"t_{left} = ") for x in lines)==1 and lines.count(load)==1 and lines.count(addition)==1 and lines.index(load)<lines.index(addition),
                 "different exact emitted off formal load and addition use")
    verify(source,SOURCE_SHA)
    for row in checks:
        left=row["left"];symbol=row["formal_symbol"]
        old=f"t_{left} = (v_{symbol}_g_off).load();".encode()
        need(source.count(old)==1,"missing exact copied off formal source control")
        changed=source.replace(old,f"t_{left} = (0i64);".encode(),1)
        try:verify(changed,sha(changed))
        except ValueError:pass
        else:raise ValueError("accepted copied wrong emitted off sampling with recomputed digest")
    verify(source,SOURCE_SHA)
    print("RG_DURABLE_GET16_OFF_PROOF "+json.dumps({"source_sha256":SOURCE_SHA,"checked_diagnostics_sha256":actual_diagnostics_sha,"checks":checks,
        "copied_recomputed_zero_loads_refused":2,"public_source_files_verified":len(NAMES),"copied_public_source_recomputed_manifest_refused":True,"compiler_native_rust_executed":False},sort_keys=True),flush=True)
if __name__=="__main__":main()
