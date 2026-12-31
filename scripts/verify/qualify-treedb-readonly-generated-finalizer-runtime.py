#!/usr/bin/env python3
"""Hosted-only fresh original native and Go-free bounded finalizer integration.
One fresh writer, one public/native direct state/finalizer capture each, one
fresh selected source emit for genuinely fresh input; no retained private
historical source/DB/oracle is transferred into this workflow or public output.
"""
import argparse,hashlib,importlib.util,json,os,re,stat,subprocess,sys,time
from pathlib import Path
DIR="testdata/typed_ir/treedb_readonly_generated_finalizer"
A19_DIR="testdata/typed_ir/treedb_readonly_generated_combined_scan"
PACKAGE="treedb-readonly-generated-finalizer"
RUNTIME_SHA="c476ec56416b469d21784deb5eb5a06a09850f41f1681fd46826bace9c2c0826"
ASSETS={
 "fresh-runtime.py":RUNTIME_SHA,
 "native-finalizer-helper.txt":"ed403cccdc49a7575040bc1512d94c0b62ebd15adfdd585a09bc51fc30c9c036",
 "native-finalizer-main.txt":"57d33801a3cc58cb4f8db8ea62d74ded4e5c0ab20c2a7f85c0ebf0b7d42363d7",
 "native-finalizer-physical-checker.py":"4ec8966c72045da3867cc9149308267c2ec33231e8e5606c37ef691d761f9fe9",
 "ordered-finalizer-oracle.py":"bdc7a622db6292af1ee7b24cce6b6ff7166379aad57f37ebce9a2b7814687895",
 "selected-finalizer-template.json":"0a4f75eca22fa71f41031a5281d312a69891037d727072b2495063fbe5310f15",
 "fresh-selected-finalizer-fill.py":"7452eab80a5c5d996ca32b16514ee2a9dc3ac177b418f39b8e5d0b4bb623d895",
 "source-graft.py":"04ae392b2dc460821daf0b175869a29ce20004a14bb91f9f3861644ff26acdb2",
 "fresh-source-abi-binder.py":"60082e6ece3f93ac6752e1385bd5d758a2b4ff68f24781e088154363bb04ba8e",
 "static-abi-pins.json":"e7815d45a93d90bef74dfae92bfe0b0f1da3d2f85aaf577870746efc3e6bccca",
 "recursive-record-rejoin.json":"10efa270645525fcb9168206aa4c908fa3d43fb700c95a06b7fc320bce4fdc41",
 "body-rejoin.json":"ae77cd8cf1be169df36fa5cb5c0d41118299afbd6b33480deb817675f9bb7f75",
 "lexical-rejoin.json":"d3f3e9d09a8f6442f6891eb1128bf84d499961c28ae9f9fd6f316e7ad6bdb5c7",
 "host-transform.json":"a09b1ab328427648a1abb3f6bed965bb81be8dc5364bbfdc9d6365bfdde754d1",
 "driver-transform.json":"d479a638b3dfef2aaa9e5ab9d7bc13f4ba11312f1fc583dd47f8aa45863578bd",
 "a19-host-rebind.json":"c8e5d61d0b6f771f778428d8ee1f80e6ea4147b1436ad17e872314b441dcda31",
 "assemble-finalizer.py":"e221ee8a1ef22c0b3dd6c57458921dea9f4927917f4de6e0e7a5a83022e7e81d",
}
PHASE="initial"
def req(x,why):
    if not x:raise ValueError(why)
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical controlled input")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def checked(p,want):
    b=raw(p);req(sha(b)==want,"different exact held source/ABI asset");return b
def load(p,want,name):
    checked(p,want);sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location(name,p);module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    checked(p,want);return module
def roster(repo):
    return {k:{"bytes":len(checked(repo/DIR/k,h)),"sha256":h} for k,h in ASSETS.items()}
def git(repo,*args):
    return subprocess.check_output(["git","-C",str(repo),*args],stderr=subprocess.DEVNULL,timeout=30)
def current(repo):
    head=git(repo,"rev-parse","HEAD").decode().strip();tree=git(repo,"rev-parse","HEAD^{tree}").decode().strip()
    req(os.environ.get("GITHUB_SHA")==head and re.fullmatch("[0-9a-f]{40}",head) and re.fullmatch("[0-9a-f]{40}",tree) and git(repo,"status","--porcelain","--untracked-files=no")==b"","different exact prospective hosted compiler checkout")
    return {"head":head,"tree":tree}
def inputs(repo):
    p=repo/DIR
    return {"native_helper":p/"native-finalizer-helper.txt","native_main":p/"native-finalizer-main.txt","physical_checker":p/"native-finalizer-physical-checker.py","ordered_oracle":p/"ordered-finalizer-oracle.py"}
def fresh_source(runtime,a19,old,prior,repo,r,go,env,proof,logs):
    # The full actual fresh native physical and state gates have completed;
    # their fresh input rows, not any historical literal/source oracle, fill
    # only the dynamic synthetic source main/probe. Do not emit twice.
    py=Path(sys.executable).resolve(strict=True);run=prior.run;asset=repo/DIR
    base=r/"prior-source";source=r/"source";generated=r/"generated-default";assembled=r/"assembly-default";compiler=r/"compiler"
    run(logs,"prepare-prior-selected-source",[py,"-B",repo/old.ASSEMBLER,"prepare","--repository",repo,"--out",base,"--receipt",r/"prior-source.json"],r,env)
    base_before=prior.tree(base);req(len(base_before)==17,"different prior exact source17")
    filled,_=run(logs,"fill-private-selected-state-source",[py,"-B",repo/A19_DIR/"selected-source-fill.py",base,repo/A19_DIR/"combined-leaf-state.txt",repo/A19_DIR/"combined-leaf-bridge.txt",repo/A19_DIR/"probe-driver-append.txt",repo/A19_DIR/"node-data-original.txt",proof/"combined.json",logs/"native-combined-independent-checker.stdout"],r,env,timeout=120)
    state=json.loads(filled)
    req(state["schema"]=="TREEDB_ORIGINAL_COMBINED_LEAF_SELECTED_SOURCE_V1" and state["native_proof_sha256"]==sha(raw(proof/"combined.json")) and {k:x["sha256"] for k,x in base_before.items()}==state["prior_source"] and len(state["files"])==19,"different independently fresh state source fill")
    filled,_=run(logs,"fill-private-selected-finalizer-source",[py,"-B",asset/"fresh-selected-finalizer-fill.py",asset/"selected-finalizer-template.json",proof/"finalizer.json",logs/"native-finalizer-independent-checker.stdout"],r,env,timeout=120)
    finalizer=json.loads(filled)
    req(finalizer["schema"]=="TREEDB_ORIGINAL_FINALIZER_SELECTED_FILLED_V1" and finalizer["native_proof_sha256"]==sha(raw(proof/"finalizer.json")) and finalizer["actual_real_rows"]==194 and finalizer["actual_direct_controls"]==17 and len(finalizer["files"])==6 and sha(finalizer["private_expected_stderr"].encode())==finalizer["private_expected_sha256"],"different independently fresh finalizer source fill")
    graft=load(asset/"source-graft.py",ASSETS["source-graft.py"],"reviewed_exact_private_source_graft")
    state_map={k:v.encode() for k,v in state["files"].items()};final_map={k:v.encode() for k,v in finalizer["files"].items()}
    source_map=graft.compose(state_map,state["selected_source"],final_map,finalizer["source_sha256"],finalizer["actual_real_rows"],finalizer["actual_direct_controls"])
    prior.mkdir(source)
    for k,b in source_map.items():
        p=Path(k);req(not p.is_absolute() and p.as_posix()==k and ".." not in p.parts,"different exact private source path")
        prior.write(source/p,b)
    binder=load(asset/"fresh-source-abi-binder.py",ASSETS["fresh-source-abi-binder.py"],"reviewed_fresh_source_abi")
    before=binder.census(source)
    req(len(before)==22 and {k:v["sha256"] for k,v in before.items()}=={k:sha(v) for k,v in source_map.items()} and prior.tree(base)==base_before,"fresh original source/input inverse")
    raw_before=None
    try:
        probe=r/"source-probe-native"
        run(logs,"source-union-native-build",[go,"build","-p=1","-buildvcs=false",runtime.HEAP_FLAG,"-o",probe,"."],source,env,timeout=600)
        a,b=run(logs,"source-union-native",[probe],source,{"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"},timeout=180)
        original173=b"".join(b.splitlines(keepends=True)[:173]);state_direct=raw(logs/"native-combined-observer.stderr");final_direct=finalizer["private_expected_stderr"].encode()
        req(a==b"" and len(original173.splitlines())==173 and sha(original173)==a19.SOURCE_ORACLE_SHA and len(state_direct.splitlines())==895 and len(final_direct.splitlines())==211 and len(b.splitlines())==1279 and b==original173+state_direct+final_direct and b"PRIVATE_OVERLAP_GUARD_REFUSED" not in b,"different actual independent native union oracle")
        expected=proof/"source-probe-expected.stderr";prior.write(expected,b)
        # Actual new fixture fills different private source; one current explicit
        # compiler source emit is necessary for normal hosted reproducibility.
        # A retained-private assembly run would not perform these steps.
        run(logs,"build-current-compiler",[go,"build","-p=1","-buildvcs=false","-o",compiler,"."],repo,env,timeout=600)
        run(logs,"default-emit",[compiler,"translate","--source",source,"--package",".","--postprocess","none","--backend","typed-ir","--tests","omit","--append-profile","go1.26.3-linux-amd64-v1-heap","--out",generated],r,env,timeout=240)
        raw_before=binder.census(generated)
        asm=load(asset/"assemble-finalizer.py",ASSETS["assemble-finalizer.py"],"reviewed_finalizer_exact_assembly")
        paths={k:asset/v for k,v in {"binder":"fresh-source-abi-binder.py","abi_pins":"static-abi-pins.json","record_rejoin":"recursive-record-rejoin.json","body_gate":"body-rejoin.json","lexical_gate":"lexical-rejoin.json","host_transform":"host-transform.json","driver_transform":"driver-transform.json","rebind":"a19-host-rebind.json"}.items()}
        receipt=r/"assembly-default.json";asm.assemble(repo,source,generated,assembled,receipt,before,paths)
        actual=json.loads(raw(receipt))
        req(actual["runtime_qualified"] is False and actual["source"]==before and actual["generated_original"]==raw_before and actual["assembled"]==binder.census(assembled) and binder.census(source)==before and binder.census(generated)==raw_before and prior.tree(base)==base_before and len(actual["assembled"])==57 and actual["retained_generated_count"]==43 and raw(expected)==b,"actual fresh source/assembly/oracle/old input inverse")
        return assembled,actual,expected,{"source_files":22,"physical_go_counterparts":21,"generated_files":46,"assembled_files":57,"retained_generated_files":43,"native_source_probe_rows":1279,"native_prior_source_rows":173,"native_direct_state_rows":895,"native_direct_finalizer_rows":211,"complete_original_abi_bytes_rejoined":True,"fresh_actual_source_input":True,"source_inverse":True}
    finally:
        req(binder.census(source)==before and prior.tree(base)==base_before,"final fresh source/prior input inverse")
        if raw_before is not None:req(binder.census(generated)==raw_before,"final fresh generated input inverse")

def take(obj,keys):
    out={}
    for k in keys:
        v=obj[k];req(type(v) in (int,bool),"nonaggregate field");out[k]=v
    return out
def clean_native(n):
    public=take(n["native_public_bounded_oracle"],("actual_live","actual_empty_live","actual_distinct_leaf_pages","actual_inline_live","actual_pointer_live","actual_long_restart_boundaries","actual_long_root_separators","actual_native_root_search_observations","actual_native_two_modes_exact_reference","actual_root_rows","actual_tagged_query_keys","actual_tombstones","point_hits","point_misses","point_queries","writer_status","observer_status","actual_database_inverse","original_source_inverse"))
    state=take(n["native_original_state_oracle"],("actual_key_calls","actual_valid","actual_errors","actual_inits","actual_direct_alias","actual_scratch_alias","actual_scratch_growth","actual_adjacent_scratch_reuse","actual_owned_copy","base_geometry_inverse","frozen_database_inverse","original_source_inverse","direct_native_state_rows","observer_status"))
    f=n["native_original_finalizer_oracle"]
    finalizer=take(f,("actual_distinct_logical_pointers","actual_distinct_physical_records","actual_distinct_segment_files","actual_native_public_reference_equal","actual_original_typed_owned_finalizer_equal","actual_overlap_observed_not_safe_claim","actual_owned_dst_alias_controls","actual_real_logical_rows","direct_controls","direct_native_observation_not_public_internal_call_count","independent_frozen_physical_record_bytes","independent_frozen_database_full_inverse","fresh_actual_native_writer_public_direct_statuses_zero","native_grouped_decode_only","ordinary_nonnil_empty","typed_corrupt_and_template_sentinel","frozen_database_inverse","original_source_inverse","observer_status"))
    finalizer["actual_occurrence_counts"]=take(f["actual_occurrence_counts"],("leaf","value","compact","ordinary","grouped","ungrouped","empty"))
    return {"fresh_writer_runs":n["fresh_writer_runs"],"same_frozen_db":n["same_frozen_db"],"native_public_bounded_oracle":public,"native_original_state_oracle":state,"native_original_finalizer_oracle":finalizer}
def clean_runtime(rt):
    out=take(rt,("combined_preflight_before_constructor_and_init","same_ref_mismatch_before_init","actual_typed_combined_control_tests","actual_finalizer_host_unit_tests","both_private_ledgers_equal","actual_locked_registry_count","registry_licenses_verified","vendor_exact_file_census_inverse","minlz_exact_source_inverse","actual_database_inverse"))
    out["prior_root_preflight"]=take(rt["prior_root_preflight"],("actual_test_roots","generated_node_construction_attempts_on_rejection","private_fixture_unchanged","typed_corrupt","typed_key_budget","valid_actual_builder20_preflight_rows"))
    profiles=[]
    for p in rt["profiles"]:
        req(p["layout"]=="default" and p["mode"] in ("debug","release") and p["source_probe_scope"]=="fresh_same_native_fixture_source_1279" and p["actual_open_refusals"]==["wal","store","root","manifest","lock"],"different actual bounded runtime aggregate")
        row=take(p,("status","actual_source_probe_rows_equal","linked_local_rust_files","go_in_build_or_runtime_path","actual_elf_no_go","actual_registry_packages"))
        row.update({"layout":p["layout"],"mode":p["mode"],"source_probe_scope":p["source_probe_scope"],"actual_open_refusals":p["actual_open_refusals"]})
        m=p["actual_long_reader"];mout=take(m,("actual_reader_rows_equal","actual_status","raw_private_ledger_not_published"))
        mout["root"]=take(m["root"],("actual_generated_root_construction_attempts","actual_generated_root_entry_calls","actual_generated_root_pointer_calls","actual_root_opens","actual_root_rows","all_rows_exact_native"))
        mout["root_search"]=take(m["root_search"],("actual_base_root_search_calls","actual_native_direct_root_search_observations","actual_root_search_calls","actual_root_search_pointer_calls","actual_tagged_root_search_calls","all_actual_generated_root_search_rows_equal_native"))
        mout["tagged"]=take(m["tagged"],("actual_get_routes","actual_has_routes","actual_tagged_queries","actual_total_routes","exact_independent_native_geometry_routes"))
        mout["leaf"]=take(m["leaf"],("combined_calls","direct_alias","meta_calls","nonzero_revisions","packed_calls","page_decodes","point_key_calls","revision_calls","search_at_end","search_calls","search_hits","search_misses"))
        mout["range"]=take(m["range"],("actual_combined_calls","actual_combined_direct","actual_combined_empty_direct","actual_combined_growth","actual_combined_init_attempts","actual_combined_reuse","actual_combined_scratch","actual_combined_states","actual_prior_generated_view_mutation_witnesses","exact_native_range_page_order"))
        fin=m["finalizer"];mout["finalizer"]=take(fin,("actual_original_finalizer_calls","actual_distinct_native_logical_pointers","ordered_actual_native_physical_payload_and_return_equality","raw_private_ledger_not_published","native_direct_observation_not_public_internal_call_count"))
        mout["finalizer"]["actual_role_class_counts"]=take(fin["actual_role_class_counts"],("leaf","value","compact","ordinary","grouped","ungrouped"))
        mout["finalizer"]["actual_context_counts"]=take(fin["actual_context_counts"],("point_get","point_has","scan"))
        row["actual_long_reader"]=mout;profiles.append(row)
    req([x["mode"] for x in profiles]==["debug","release"],"different actual complete D/R profile aggregate")
    out["profiles"]=profiles
    return out
def main():
    global PHASE
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("repository","original-checkout","minlz-checkout","work","evidence"):p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);r=a.work;evidence=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and os.environ.get("GITHUB_ACTIONS")=="true" and os.environ.get("GITHUB_REPOSITORY")=="tree-db/rusty-gopher" and r.is_absolute() and evidence.is_absolute() and r.parent.resolve(strict=True)==r.parent==evidence.parent and repo not in r.parents and repo not in evidence.parents and r!=evidence and not r.exists() and not evidence.exists(),"hosted-only fresh owned private scope")
    req(str(r.parent)==os.environ.get("RUNNER_TEMP"),"different hosted owned temporary parent")
    os.umask(0o077);sys.dont_write_bytecode=True
    checkout=current(repo);asset_before=roster(repo)
    runtime=load(repo/DIR/"fresh-runtime.py",RUNTIME_SHA,"reviewed_fresh_finalizer_runtime")
    a19,old,prior=runtime.helpers(repo)
    deadline=time.monotonic()+2400
    def remaining(cap=2400):
        n=min(cap,deadline-time.monotonic());req(n>0,"hosted private phase deadline");return n
    # In addition to the hosted hard 45 minute job cap, leave five minutes
    # for final inverse and cleanup; each child retains own group termination.
    prior.run=lambda logs,label,argv,cwd,env,timeout=600,status=0:a19.safe_run(prior,logs,label,argv,cwd,env,remaining(timeout),status)
    prior.mkdir(r);prior.mkdir(evidence);logs=r/"private-logs";prior.mkdir(logs)
    result={"schema":"treedb-bounded-explicit-heap-generated-finalizer-runtime/v1","status":"FAIL","layout":"default","append_profile":"go1.26.3-linux-amd64-v1-heap","full_original_transpilation":False,"whole_original_iterator":False,"generated_grouped_decoder":False,"private_raw_database_source_transcript_or_ledger_published":False}
    failed=False;fixture=None;vendor=None;minlz=None;crate=None;before=None;vendor_before=None;minlz_before=None;lock=None;readelf_pin=None
    try:
        remaining();PHASE="fresh_authored_native_long_fixture"
        prior.exact_checkout(a.original_checkout.resolve(strict=True),prior.ORIGINAL,prior.ORIGINAL_TREE)
        prior.exact_checkout(a.minlz_checkout.resolve(strict=True),prior.MINLZ,prior.MINLZ_TREE)
        native=prior.load_native(repo);go,env=prior.go_pin_and_env(r);native_inputs=inputs(repo)
        proof,n=runtime.fresh_native(a19,old,prior,repo,a.original_checkout.resolve(strict=True),r,go,env,native,logs,native_inputs)
        fixture=native.census(proof/"database");result["native"]=clean_native(n)
        remaining();PHASE="fresh_actual_selected_finalizer_source"
        crate,assembly,expected,source_aggregate=fresh_source(runtime,a19,old,prior,repo,r,go,env,proof,logs)
        result["source"]=source_aggregate;before=prior.tree(crate);lock=raw(crate/"Cargo.lock")
        remaining();PHASE="authenticated_hosted_locked_dependency_acquisition"
        prior.extract_checkout(a.minlz_checkout.resolve(strict=True),prior.MINLZ,r/"minlz");minlz=r/"minlz";minlz_before=prior.tree(minlz)
        readelf=Path("/usr/bin/readelf").resolve(strict=True);readelf_pin={"path":str(readelf),"binary":prior.pin(raw(readelf))}
        saved=prior.PACKAGE;prior.PACKAGE=PACKAGE
        try:prepared=prior.rust_env(r,logs,crate,minlz)
        finally:prior.PACKAGE=saved
        vendor=prepared[2];vendor_before=prior.tree(vendor)
        remaining();PHASE="actual_default_only_go_free_fresh_reader"
        rt=runtime.run_integrated(a19,old,prior,repo,r,logs,proof,native,minlz,crate,assembly,expected,"fresh_same_native_fixture_source_1279",prepared,readelf_pin,native_inputs,{})
        result["runtime"]=clean_runtime(rt)
        req(current(repo)==checkout and roster(repo)==asset_before and native.census(proof/"database")==fixture and prior.tree(crate)==before and prior.tree(vendor)==vendor_before and prior.tree(minlz)==minlz_before and raw(crate/"Cargo.lock")==lock and prior.pin(raw(readelf))==readelf_pin["binary"],"actual hosted complete input inverse")
        result["status"]="PASS"
    except Exception:
        failed=True
        print("private qualification stopped at fixed phase: "+PHASE,flush=True)
    finally:
        # Even a partially completed run never publishes raw diagnostics or
        # files. Completed owned inputs must retain exact inverse; failure
        # is fail-closed, and the workflow removes its entire owned work.
        try:
            req(current(repo)==checkout and roster(repo)==asset_before,"final protected compiler/asset inverse")
            if fixture is not None:req(native.census(proof/"database")==fixture,"final frozen DB inverse")
            if before is not None:req(prior.tree(crate)==before and raw(crate/"Cargo.lock")==lock,"final assembled source/lock inverse")
            if vendor_before is not None:req(prior.tree(vendor)==vendor_before,"final vendor inverse")
            if minlz_before is not None:req(prior.tree(minlz)==minlz_before,"final MinLZ inverse")
            if readelf_pin is not None:req(prior.pin(raw(Path(readelf_pin["path"])))==readelf_pin["binary"],"final installed readelf inverse")
        except Exception:
            failed=True;result["status"]="FAIL";PHASE="final_input_inverse"
        result["phase"]=PHASE;result["compiler_head"]=checkout["head"];result["compiler_tree"]=checkout["tree"]
        prior.emit(evidence/"RESULT.json",result);print(json.dumps(result,sort_keys=True))
    if failed:raise SystemExit(1)
if __name__=="__main__":main()
