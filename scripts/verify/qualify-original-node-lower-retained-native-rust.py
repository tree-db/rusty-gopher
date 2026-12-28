#!/usr/bin/env python3
"""First fresh Rust D/R using the actual retained original native diagnostic.
No native application/Go compiler/original writer replay. Authenticated real
leaf independently decoded; actual generated lower+metadata, explicit cuts.
"""
import argparse,hashlib,importlib.util,json,os
from pathlib import Path
FIXTURE="testdata/typed_ir/treedb_original_node_lower_retained_native_rust/"
PRIOR_DRIVER="4841b3b9e45d30c3a9d81988c77e93ee621a1b50"
DIAGNOSTIC_DRIVER="11db2ce7d00c0b91ba698af93eeea1d5f96b2edb"
DIAGNOSTIC_HEAD="284dbb353dc60f36037135dc9f814daef0856535"
DIAGNOSTIC_TREE="18fd0669cc3a0b6b8466dd3b509a5396c4879533"
DIAGNOSTIC_ARTIFACT=(110537,"24bb21f20f23c4b50a349277d8017a5bb556442fdfd6120ff1b2480613005db8")
DIAGNOSTIC_OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
LOWER_PURE_HEAD="5649b970952f0e5d37ec41d40d4934d6bfed0693"
LOWER_PURE_TREE="2f40f75885c28eb34ea08ded76b182b6f53e92de"
LOWER_PURE_BLOB="ad7c60565d10537a0871cbafb9a1fbe6f71ada25"
def exact_module(path,name,digest):
    raw=path.read_bytes()
    if path.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=digest:raise ValueError("different exact prior definition-only helper "+str(path))
    spec=importlib.util.spec_from_file_location(name,path)
    if spec is None or spec.loader is None:raise ValueError("unavailable exact helper")
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    if path.read_bytes()!=raw:raise ValueError("changed exact helper")
    return module
def retained_native(lower,diagnostic,archive):
    files=lower.read_zip(archive,DIAGNOSTIC_ARTIFACT)
    require=lower.require;pin=lower.pin
    # The independently measured exact immutable upload contains only
    # these 22 top-level members. Archive upload strips the common proof
    # directory; do not infer or normalize alternate path spellings.
    expected_members={
        "RESULT.json",
        "fresh-native-module-cache.status.json",
        "fresh-native-module-cache.stderr",
        "fresh-native-module-cache.stdout",
        "fresh-native-module-custody.json",
        "fresh-native-profile.status.json",
        "fresh-native-profile.stderr",
        "fresh-native-profile.stdout",
        "frozen-input.json",
        "native-build.status.json",
        "native-build.stderr",
        "native-build.stdout",
        "native-discovery-source.status.json",
        "native-discovery-source.stderr",
        "native-discovery-source.stdout",
        "native-original-source-snapshot.json",
        "native-original.status.json",
        "native-original.stderr",
        "native-original.stdout",
        "native-snapshot-selected-source.status.json",
        "native-snapshot-selected-source.stderr",
        "native-snapshot-selected-source.stdout",
    }
    require(len(expected_members)==22 and set(files)==expected_members,
         "different exact actual native-only diagnostic member roster")
    result=json.loads(files["RESULT.json"])
    stdout,stderr=files["native-original.stdout"],files["native-original.stderr"]
    require(result["status"]=="native_diagnostic_measured" and result["native_original_attempted"] is True and
         result["native_original_executed"] is True and result["rust_executed"] is False and
         result["old_writer_replayed"] is False and result["old_assertion_stop_not_relabelled"] is True and
         tuple(result["native_observations"])==tuple(pin(stderr))==DIAGNOSTIC_OBS and stdout==b"",
         "different actual retained successful native-only diagnostic")
    measured=diagnostic.verify_diagnostic(stdout,stderr)
    require(measured==result["actual_lower_native_diagnostic"] and len(measured["actual_rows"])==14 and
         measured["prior_mismatches"]==2 and measured["decoded_mismatches"]==measured["data_mismatches"]==measured["errors"]==0,
         "different exact measured native actual/decoded parity versus historical guesses")
    differences={r["label"]:(r["actual"],r["decoded"],r["prior"]) for r in measured["actual_rows"] if not r["prior_match"]}
    require(differences=={"before":([0,True,True],[0,True],[0,False]),
                          "first":([1,True,True],[1,True],[0,True])},
         "different exact actual prior oracle discrepancy labels")
    # Complete retained diagnostic output, not a reconstructed or
    # projected expected byte stream, drives the Rust-only comparison.
    return stderr,result
def main():
    ap=argparse.ArgumentParser(description=__doc__)
    for n in ("repo","original","minlz","writer","work","lower-pure","lower-archive","metadata-source-archive",
              "metadata-runtime-archive","compare-archive","native-diagnostic-archive"):
        ap.add_argument("--"+n,type=Path,required=True)
    a=ap.parse_args()
    prior=exact_module(a.repo/"scripts/verify/qualify-original-node-lower-search-live.py","prior_exact_lower_source_and_rust_helpers",PRIOR_DRIVER)
    diag=exact_module(a.repo/"scripts/verify/measure-original-node-lower-native-diagnostic.py","prior_actual_native_diagnostic_helper",DIAGNOSTIC_DRIVER)
    require=prior.require;pin=prior.pin;physical=prior.physical;source_pin=prior.source_pin;jsonfile=prior.jsonfile
    for path in (a.repo,a.original,a.minlz,a.lower_pure,prior.fifth_repo,prior.compare_repo):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different exact source directory")
    for path in (a.writer,a.lower_archive,a.metadata_source_archive,a.metadata_runtime_archive,a.compare_archive,a.native_diagnostic_archive):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different selected physical archive")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh private Rust-only runtime path")
    work.mkdir();proof=work/"proof";proof.mkdir();db=work/"db"
    outcome={"status":"failed","new_native_executed":False,"historical_compiler_native_writer_replayed":False,"rust_modes_executed":[]}
    try:
        source_pin(prior.fifth_repo,prior.FIFTH_COMMIT,prior.FIFTH_TREE)
        source_pin(prior.compare_repo,prior.COMPARE_HEAD,prior.COMPARE_TREE)
        source_pin(a.original,prior.old.ORIGINAL,prior.old.ORIGINAL_TREE)
        source_pin(a.lower_pure,LOWER_PURE_HEAD,LOWER_PURE_TREE)
        require(prior.LOWER_HELPER=="2d01c4a6bbbe792b35cc0704eaaa160858fb7bf6" and prior.FIXTURE=="testdata/typed_ir/treedb_original_node_lower_search_live/",
            "different exact qualified prior helper scope")
        # Explicitly select only the newer authenticated purely retained
        # source checker and the new Rust-only adapter. Other prior helper
        # definitions and the real storage/cargo routes remain exact.
        prior.LOWER_HELPER=LOWER_PURE_BLOB
        prior.FIXTURE=FIXTURE
        expected,native=retained_native(prior,diag,a.native_diagnostic_archive)
        lower,join=prior.lower_receipt(a.lower_pure,a.original,a.lower_archive)
        meta,shared_sources,prior_meta=prior.metadata_receipt(a.metadata_source_archive,a.metadata_runtime_archive)
        compare=prior.compare_receipt(a.original,a.compare_archive)
        generated=prior.materialize(a.repo,lower,meta,shared_sources,proof)
        jsonfile(proof/"retained-lower-source-branch-custody.json",join)
        jsonfile(proof/"retained-leaf-comparator-source-boundary.json",compare)
        jsonfile(proof/"retained-native-diagnostic-reference.json",{"artifact":DIAGNOSTIC_ARTIFACT,
            "scope":native["actual_lower_native_diagnostic"],"observations":DIAGNOSTIC_OBS,"new_native_executed":False})
        prior.old.restore_db(a.writer,db,proof)
        print("RETAINED ACTUAL ORIGINAL LOWER NATIVE DIAGNOSTIC:\n"+expected.decode(),end="",flush=True)
        results=prior.build_and_run(a.repo,a.original,a.minlz,work,db,proof,generated,expected)
        for mode in ("debug","release"):
            print("ACTUAL FIRST "+mode+" LOWER GENERATED SEARCH AGAINST RETAINED NATIVE:\n"+physical(proof/("rust-"+mode+"-lower-search.stderr")).decode(),end="",flush=True)
        prior.old.check_db(db)
        source_pin(a.original,prior.old.ORIGINAL,prior.old.ORIGINAL_TREE)
        source_pin(prior.fifth_repo,prior.FIFTH_COMMIT,prior.FIFTH_TREE)
        source_pin(a.lower_pure,LOWER_PURE_HEAD,LOWER_PURE_TREE)
        source_pin(prior.compare_repo,prior.COMPARE_HEAD,prior.COMPARE_TREE)
        require(tuple(pin(physical(a.native_diagnostic_archive)))==DIAGNOSTIC_ARTIFACT,"changed exact retained native diagnostic archive")
        outcome.update({"status":"PASS","retained_native_observations":DIAGNOSTIC_OBS,"native_rows":14,"old_oracle_mismatches":2,
          "independently_decoded_native_mismatch":0,"rust_modes_executed":["debug","release"],"rust":results,
          "generated_methods":["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta"],
          "explicit_hand_cuts":["Count","leafEntryRevisions","getUint16At","selected lexicographic compareLeafKey","selected final BlockWithMeta","ErrCorruptedNode nilness"],
          "same_live_complete_Node":True,"independently_decoded_actual_key_roster_and_selected_interval":True,
          "error_read_unentered":True,"no_general_go_layout_or_error_identity":True})
    finally:
        jsonfile(proof/"RESULT.json",outcome);print("RG_ORIGINAL_LOWER_RETAINED_NATIVE_RUST "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
