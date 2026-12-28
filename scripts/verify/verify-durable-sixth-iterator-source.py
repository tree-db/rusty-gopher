#!/usr/bin/env python3
"""Verify durable public sixth iterator source directly against the actual
immutable qualified source/proof artifacts. No application or compiler run.
"""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path

HELPER_BLOB="756d2c3c6ef3fd9f012f8178676d18f384eeda02"
helper_path=Path(__file__).resolve(strict=True).with_name("extract-qualified-sixth-iterator-source.py")
raw=helper_path.read_bytes()
if helper_path.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=HELPER_BLOB:
    raise ValueError("different exact previously qualified extraction helper")
spec=importlib.util.spec_from_file_location("qualified_sixth_source_extraction",helper_path)
if spec is None or spec.loader is None:raise ValueError("missing exact qualified extraction helper")
helper=importlib.util.module_from_spec(spec);spec.loader.exec_module(helper)
need,pin=helper.need,helper.pin

def encode(manifest):
    return (json.dumps(manifest,sort_keys=True,separators=(",",":"))+"\n").encode()

def verify(candidate,manifest,files,actual):
    need(set(candidate)==set(files)==set(actual["public_source"]) and len(files)==5,
        "different exact durable public source roster")
    claimed=json.loads(manifest)
    need(manifest==encode(claimed) and set(claimed["public_source"])==set(candidate),
        "different canonical candidate manifest")
    for name,raw in candidate.items():
        need(pin(raw)==claimed["public_source"][name],"different candidate source pin: "+name)
    validate_namespace(candidate,claimed["linked_comparator_relocation"])
    for name,raw in candidate.items():
        need(raw==files[name] and pin(raw)==actual["public_source"][name],
            "different durable source bytes from qualified archive: "+name)
    need(manifest==encode(actual),"different actual immutable archive-derived compact manifest")

def validate_namespace(files,relocation):
    original,linked=files["compare_original.rs"],files["compare_generated.rs"]
    types=files["compare_original_types.rs"]
    need(relocation["original_body"]==pin(original) and relocation["new_linked_body"]==pin(linked) and
         relocation["original_and_linked_type_body"]==pin(types) and types==files["go_compare_types.rs"],
         "different exact candidate comparator relocation pins")
    need(b"crate::go_compare_types::" in linked and
         linked.replace(b"crate::go_compare_types::",b"crate::go_memory_types::")==original,
         "different exact candidate comparator namespace inverse")

def reject(fn,why,reason):
    try:fn()
    except ValueError as error:
        need(str(error)==reason,"copied control refused at unexpected boundary: "+why+" "+str(error))
        return
    raise ValueError("durable source adversarial control accepted: "+why)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--compare",type=Path,required=True);p.add_argument("--sixth",type=Path,required=True);p.add_argument("--source",type=Path,required=True)
    a=p.parse_args()
    need(a.source.is_absolute() and a.source.resolve(strict=True)==a.source and a.source.is_dir(),"different exact durable public source directory")
    files,actual=helper.collect(a.compare,a.sixth)
    expected=set(files)|{"manifest.json"}
    paths={x.name:x for x in a.source.iterdir()}
    need(set(paths)==expected,"different complete durable public source directory roster")
    for x in paths.values():
        need(x.is_file() and not x.is_symlink() and x.resolve(strict=True)==x and x.stat().st_size<=128<<10,"different bounded durable regular file")
    candidate={n:paths[n].read_bytes() for n in files};manifest=paths["manifest.json"].read_bytes()
    verify(candidate,manifest,files,actual)
    mutated=dict(candidate);mutated["next_adapter.rs"]+=b"\n"
    forged=json.loads(manifest);forged["public_source"]["next_adapter.rs"]=pin(mutated["next_adapter.rs"])
    reject(lambda:verify(mutated,encode(forged),files,actual),"changed adapter plus recomputed manifest",
        "different durable source bytes from qualified archive: next_adapter.rs")
    # A copied consistent inverse and matching mutable pins still cannot
    # replace the independently authenticated original and linked source.
    changed=dict(candidate)
    for name in ("compare_original.rs","compare_generated.rs"):changed[name]+=b"\n"
    forged=json.loads(manifest)
    for name in ("compare_original.rs","compare_generated.rs"):forged["public_source"][name]=pin(changed[name])
    forged["linked_comparator_relocation"]["original_body"]=pin(changed["compare_original.rs"])
    forged["linked_comparator_relocation"]["new_linked_body"]=pin(changed["compare_generated.rs"])
    reject(lambda:verify(changed,encode(forged),files,actual),"changed original and linked source plus recomputed pins",
        "different durable source bytes from qualified archive: compare_original.rs")
    changed=dict(candidate);changed["compare_generated.rs"]=changed["compare_generated.rs"].replace(
        b"crate::go_compare_types::",b"crate::go_wrong_types::",1)
    forged=json.loads(manifest);forged["public_source"]["compare_generated.rs"]=pin(changed["compare_generated.rs"])
    forged["linked_comparator_relocation"]["new_linked_body"]=pin(changed["compare_generated.rs"])
    reject(lambda:verify(changed,encode(forged),files,actual),"changed linked namespace plus recomputed pins",
        "different exact candidate comparator namespace inverse")
    forged=json.loads(manifest);forged["hand_SearchLeaf"]=False
    reject(lambda:verify(candidate,encode(forged),files,actual),"false generated search authority claim",
        "different actual immutable archive-derived compact manifest")
    verify(candidate,manifest,files,actual)
    need(helper_path.read_bytes()==raw,"changed exact extraction helper")
    print("RG_SIXTH_DURABLE_SOURCE_VERIFIED "+json.dumps({"source_files":len(files),"manifest_pin":pin(manifest),
        "all_source_bytes_match_immutable_archives":True,"copied_recomputed_source_manifest_controls_refused":2,"copied_recomputed_namespace_inverse_refused":True,
        "copied_false_search_authority_refused":True,"native_rust_debug_release_exact_24_rows":actual["sixth"]["native_rust_debug_release_exact_24_rows"],
        "compiler_native_rust_executed":False},sort_keys=True,separators=(",",":")),flush=True)
if __name__=="__main__":main()
