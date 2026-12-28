#!/usr/bin/env python3
"""Extract only exact public comparator/adapter source and compact observed proof.
Authenticate the immutable standalone comparator and six-body artifacts. Never
build or run the compiler, original native code, Rust, writer or database.
"""
import argparse
import base64
import hashlib
import io
import json
from pathlib import Path,PurePosixPath
import stat
import zipfile

COMPARE_ARTIFACT={"id":18007434385,"bytes":706173,"sha256":"a8f22e6849180153d89f4106ded78ae74f6c5c7026ed198a8e1aab74c6de3b56"}
SIXTH_ARTIFACT={"id":18010270458,"bytes":557517,"sha256":"340416a6c6da7c243c479eb8cb55d9389182c34d30c8ae372a131ef243672001"}
COMPARE_HEAD="bac8b41a1c3d4737cc166cf6f9d412701e783c63"
SIXTH_HEAD="5a053b0bd3c2a36a3a462c26a6568a0d032ac115"
FIFTH_DURABLE_HEAD="b59b8506c8259fcb0efba987f59bc0a6890129d5"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
COMPARE_SOURCE_SHA="f645d1abb435f47035c15be3c236469c2d12d6119813e64c3d538732dd5e13e8"
COMPARE_TYPES_SHA="58a6544b8fe85733bf83a2e4f411eb59bc356ebf6443a0623b84217061c0025d"
COMPARE_RESULT_SHA="2edcdb04b2adba469886e484c26951a8fec53a83a8ebc17f2f4872a3c4092408"
COMPARE_DIAGNOSTICS_SHA="e40f2a6ec626a6f4d5551a8c58b003e811cf273d63daab72825d4fba7ce9a39e"
COMPARE_PARITY_SHA="f2c3c69514370797776b3487a8e5c9b64237c47f434fefb12c93f8714ac994a0"
LINKED_SHA="039d2c9c84fdd6b95295bc84584e79452516a1a275cfbc0d7ceaf45eaec9a09e"
SIXTH_PARITY=[2779,"7c68a5905cf61c278d50109f3be744083472fe5eeb035127cfc4d5c1fa07616f"]
METHODS=["Iterator.Next","combinedLeafKeyState.advanceOne","combinedLeafKeyState.setKey","getUint16LEAt","combinedLeafKeyState.ensureScratch","compareTreeKey"]
COUNTS={"generated_advanceOne":4,"generated_setKey":4,"generated_getUint16LEAt":8,"generated_ensureScratch":1,"generated_compareTreeKey":3,"hand_SearchLeaf":1}
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return [len(raw),sha(raw)]
def read_selected(path,spec,count,names):
    need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different physical authenticated proof archive")
    with path.open("rb") as f:raw=f.read(spec["bytes"]+1)
    need(pin(raw)==[spec["bytes"],spec["sha256"]],"different immutable authenticated proof archive")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist();actual={r.filename for r in rows}
        need(len(rows)==len(actual)==count and set(names)<=actual and sum(r.file_size for r in rows)<=64<<20,"different exact bounded archive member census")
        for row in rows:
            p=PurePosixPath(row.filename)
            need(not p.is_absolute() and str(p)==row.filename and all(x not in ("",".","..") for x in p.parts) and
                 not row.is_dir() and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG) and not(row.flag_bits&1) and 0<=row.file_size<=32<<20,
                 "different safe regular exact archive member")
        result={}
        for name in names:
            data=z.read(name);need(len(data)==z.getinfo(name).file_size,"different exact member extent");result[name]=data
    return result

def observed(data,prefix,labels,expected,rows):
    for name in labels:
        stderr=data[prefix+name+".stderr"];stdout=data[prefix+name+".stdout"]
        status=json.loads(data[prefix+name+".status.json"])
        need(stdout==b"" and stderr.endswith(b"\n") and len(stderr.splitlines())==rows and pin(stderr)==expected and
             status=={"exit":0,"stdout":pin(stdout),"stderr":pin(stderr)},"different exact actual retained successful observation streams")
    return data[prefix+labels[0]+".stderr"]

def collect(compare,sixth):
    cs="compare-stock-source-proof/";cl="compare-stock-live-work/"
    compare_members=[cs+"RESULT.json",cs+"diagnostics.json",cl+"proof/RESULT.json",cl+"proof/source-result.json",cl+"proof/source-diagnostics.json"]
    compare_members.extend(cl+"rust-src/"+n for n in ("root.rs","go_memory_types.rs","go_memory.rs","go_callable.rs"))
    compare_labels=("native-original","rust-debug-compare","rust-release-compare")
    compare_members.extend(cl+"proof/"+n+ext for n in compare_labels for ext in (".stdout",".stderr",".status.json"))
    c=read_selected(compare,COMPARE_ARTIFACT,51,compare_members)
    original=c[cl+"rust-src/root.rs"];types=c[cl+"rust-src/go_memory_types.rs"]
    src=c[cs+"RESULT.json"];diag=c[cs+"diagnostics.json"];prior_result=c[cl+"proof/RESULT.json"]
    need(sha(original)==COMPARE_SOURCE_SHA and sha(types)==COMPARE_TYPES_SHA and sha(src)==COMPARE_RESULT_SHA and sha(diag)==COMPARE_DIAGNOSTICS_SHA and
         src==c[cl+"proof/source-result.json"] and diag==c[cl+"proof/source-diagnostics.json"],"different original compare source custody")
    result=json.loads(prior_result);source=result["generated_source"]
    need(result["status"]=="PASS" and result["observations"]==14 and result["native_original_replayed"] is False and
         result["source_translation_replayed"] is False and source["rust_sha256"]==COMPARE_SOURCE_SHA and source["types_sha256"]==COMPARE_TYPES_SHA and
         source["source_result_sha256"]==COMPARE_RESULT_SHA and source["diagnostics_sha256"]==COMPARE_DIAGNOSTICS_SHA and
         result["native"]["stderr_sha256"]==COMPARE_PARITY_SHA and set(result["rust"])=={"debug","release"} and
         all(v["stderr_sha256"]==COMPARE_PARITY_SHA and v["source_prerequisites"]==5 for v in result["rust"].values()),
         "different actual prior original comparator result")
    compare_extent=pin(c[cl+"proof/native-original.stderr"]);need(compare_extent[1]==COMPARE_PARITY_SHA,"different old oracle digest")
    comparator_observed=observed(c,cl+"proof/",compare_labels,compare_extent,14)
    need(all(c[cl+"proof/"+label+".stderr"]==comparator_observed for label in compare_labels),"different prior raw comparator equality")
    p="proof/";linked="rust-live/src/"
    sixth_members=[p+"RESULT.json",p+"rust-source-dependency-custody.json",p+"hand-adapter-authority.json",
        p+"retained-fifth-manifest.json",p+"retained-fifth-provenance.json",
        p+"compare-source/source-result.json",p+"compare-source/source-diagnostics.json",p+"compare-source/prior-parity-result.json",
        p+"compare-source/relocation.json",p+"materialized-hand-adapter.rs",
        linked+"compare_generated.rs",linked+"go_compare_types.rs"]
    labels=("native-original-next","rust-debug-next","rust-release-next")
    sixth_members.extend(p+n+ext for n in labels for ext in (".stdout",".stderr",".status.json"))
    s=read_selected(sixth,SIXTH_ARTIFACT,69,sixth_members)
    linked_body=s[linked+"compare_generated.rs"];linked_types=s[linked+"go_compare_types.rs"];adapter=s[p+"materialized-hand-adapter.rs"]
    need(pin(linked_body)==[4752,LINKED_SHA] and linked_types==types and
         b"crate::go_compare_types::" in linked_body and linked_body.replace(b"crate::go_compare_types::",b"crate::go_memory_types::")==original,
         "different exact original to actual linked comparator namespace inverse")
    need(s[p+"compare-source/source-result.json"]==src and s[p+"compare-source/source-diagnostics.json"]==diag and
         s[p+"compare-source/prior-parity-result.json"]==prior_result,"different rejoined original comparator receipts")
    relocation=json.loads(s[p+"compare-source/relocation.json"])
    need(relocation["original_body"]==pin(original) and relocation["new_linked_body"]==pin(linked_body) and
         relocation["original_and_linked_type_body"]==pin(types) and relocation["module_inverse"] is True and
         relocation["prior_native_or_translation_executed"] is False,"different exact selected comparator relocation receipt")
    sixth_result=json.loads(s[p+"RESULT.json"])
    need(sixth_result["status"]=="PASS" and sixth_result["actual_generated_methods"]==METHODS and
         sixth_result["rust_asserted_cut_counts"]==COUNTS and sixth_result["native_cut_counts_observed"] is False and
         sixth_result["selected_restart_index"]==80 and sixth_result["exclusive_end_before_leaf_advance"] is True and
         sixth_result["numeric_leaf_current_backing_capacity_compared"] is True and sixth_result["same_live_checked_record_and_memory"] is True and
         sixth_result["comparator_original_source_sha256"]==COMPARE_SOURCE_SHA and sixth_result["comparator_linked_source"]==pin(linked_body) and
         sixth_result["hand_initialization_storage"] is True and sixth_result["loadCurrent_unentered"] is True and
         sixth_result["independent_error_read_cut_unentered"] is True and sixth_result["prior_source_translation_replayed"] is False and
         sixth_result["old_writer_or_application_executed"] is False and sixth_result["generated_root_traversal"] is False and
         sixth_result["full_go_layout"] is False and sixth_result["general_next_authority"] is False and
         set(sixth_result["rust"])=={"debug","release"} and
         all(v["source_prerequisites"]==24 and v["minlz_prerequisites"]==50 for v in sixth_result["rust"].values()),
         "different actual six-body selected movement receipt")
    transcript=observed(s,p,labels,SIXTH_PARITY,24)
    need(all(s[p+label+".stderr"]==transcript for label in labels) and sixth_result["observations"].encode()==transcript,
         "different actual native and Rust D/R sixth observed equality")
    need(b"alias true/true/true len=10 caps=134/134/134\n" in transcript and
         b"iterator false/true/false/false/false/true ptr=false val=false/true mode=0 bound=82/4 valueptr=0/0/0\n" in transcript,
         "different measured bounded restart capacities/invalidation")
    fifth=json.loads(s[p+"retained-fifth-manifest.json"]);custody=json.loads(s[p+"rust-source-dependency-custody.json"])["source"]
    need(fifth["qualified_witness_head"]=="2665430029b0bdb6e25b94d60fe57fb61512b2f2" and
         sha(s[p+"retained-fifth-provenance.json"])=="906c69b271cfb87ef3235357535895d9c58fe81cfe6b35262dfd1beb6af19f64" and
         len(fifth["linked_public_source"])==12 and len([n for n in custody if n.startswith("src/")])==24,
         "different actual prior durable movement and linked source custody")
    for filename,pins in fifth["linked_public_source"].items():
        if filename!="next_adapter.rs":need(custody["src/"+filename]==pins,"different unchanged actual generated movement source "+filename)
    hand=json.loads(s[p+"hand-adapter-authority.json"])
    need(hand["prior"]==fifth["linked_public_source"]["next_adapter.rs"] and hand["actual_materialized"]==pin(adapter) and
         hand["generated_compare"]=="s_1_g_compareTreeKey" and hand["selected_hand_searchLeaf"] is True and
         hand["hand_initial_physical_seed"] is True and hand["loadCurrent_and_error_cuts_unentered"] is True and
         hand["no_general_layout_authority"] is True and custody["src/next_adapter.rs"]==pin(adapter) and
         custody["src/compare_generated.rs"]==pin(linked_body) and custody["src/go_compare_types.rs"]==pin(linked_types),
         "different exact actual selected hand adapter and linked comparator custody")
    for n in ("go_memory.rs","go_callable.rs"):
        actual=pin(c[cl+"rust-src/"+n])
        need(actual==fifth["ordinary_runtime_asset_pins"][n]==relocation["shared_runtime"][n]==custody["src/"+n],
             "different actual shared ordinary runtime source")
    files={"compare_original.rs":original,"compare_original_types.rs":types,"compare_generated.rs":linked_body,
        "go_compare_types.rs":linked_types,"next_adapter.rs":adapter}
    compact={"schema":"rg-durable-public-sixth-iterator-source-and-observation/v1","original_commit":ORIGINAL,"original_tree":ORIGINAL_TREE,
        "compare":{"qualified_head":COMPARE_HEAD,"artifact":COMPARE_ARTIFACT,"source_result_sha256":COMPARE_RESULT_SHA,
        "diagnostics_sha256":COMPARE_DIAGNOSTICS_SHA,"original_body":pin(original),"types":pin(types),
        "native_rust_debug_release_exact_14_rows":compare_extent},
        "sixth":{"qualified_head":SIXTH_HEAD,"artifact":SIXTH_ARTIFACT,"native_rust_debug_release_exact_24_rows":SIXTH_PARITY,
        "generated_methods":METHODS,"selected_rust_asserted_cut_counts":COUNTS,"native_cut_counts_observed":False,
        "local_and_minlz_source_prerequisites":[24,50],"restart_index":80,"restart_numeric_capacities":[134,134,134],
        "last_valid_scratch_capacities":[10,10,10],"final_invalid_stack_and_leaf_indices":[82,81],
        "exclusive_end_bound_and_steps":[82,4],"selected_handoff":hand},
        "prior_fifth_durable_head":FIFTH_DURABLE_HEAD,"prior_fifth_manifest":pin(s[p+"retained-fifth-manifest.json"]),
        "prior_fifth_relocation_supplement":pin(s[p+"retained-fifth-provenance.json"]),
        "linked_comparator_relocation":relocation,"public_source":{n:pin(b) for n,b in sorted(files.items())},
        "hand_initialization_storage":True,"hand_SearchLeaf":True,"general_layout_traversal_or_error_identity_authority":False,
        "compiler_native_rust_executed":False}
    return files,compact

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--compare",type=Path,required=True);p.add_argument("--sixth",type=Path,required=True)
    a=p.parse_args();files,manifest=collect(a.compare,a.sixth)
    print("RG_SIXTH_PUBLIC_SOURCE_MANIFEST "+json.dumps(manifest,sort_keys=True,separators=(",",":")),flush=True)
    for name,data in sorted(files.items()):
        need(0<len(data)<=128<<10,"different bounded public source extent")
        parts=[data[i:i+3072] for i in range(0,len(data),3072)]
        need(0<len(parts)<=43,"different bounded chunk roster")
        for index,part in enumerate(parts):
            row={"name":name,"index":index,"count":len(parts),"file_pin":pin(data),"chunk_pin":pin(part),"base64":base64.b64encode(part).decode()}
            print("RG_SIXTH_PUBLIC_SOURCE_CHUNK "+json.dumps(row,sort_keys=True,separators=(",",":")),flush=True)
if __name__=="__main__":main()
