#!/usr/bin/env python3
"""Qualify actual original frozen TreeDB root-page candidate Rust output.

The first final attempt stopped before publishing a crate because the
carrier-dependent physical receipt was materialized before body capture.
This route authenticates that exact retained no-grant compiler/census
as historical provenance only, plus the exact original native/source
inputs and the same measured final manifest. It builds the corrected
current source compiler once cache-only; the current compiler must
independently validate those same exact closed observer rows on each of
two deterministic actual final translations. No old no-grant/native
execution, writer or new original source acquisition. Independent
physical proofs precede the first Go-free Rust D/R comparisons.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import zipfile

PREFLIGHT_SOURCE_SHA="2d8d6d1fbccd67172fe003e1c794183f3dfb9c47f405a7be299eb9aca1676347"
ROOT_QUALIFIER_SHA="aca01721c7bb4ef918ec8dabd8adb69bf41f31a5047936ddd5b5d380523d4bde"
RAW_CENSUS_RESTORE_SHA="40c5a5320f09df5460d0e112384020a1b344d6d64c0cf1d834200feda7937ff0"
RAW_CENSUS_LEDGER_SHA="7e6156412c4a0090865ae346a83c92ce066116f0f1de8cd21ff8b9487a6d8922"
EXACT_CENSUS_SHA="fbbc65ee4bb854b464974a6d715203bf170b4d5fbea51f40ba30aa0bb8d92108"
BINDER_SHA="5b1f56b3ea4383a8285e18f77d2525a68f9696c6df78e32881e6e27274555817"
REVIEWED_SCOPE_SHA="6c252bc0304a9e8d9694ceab840d5903257cb0b6132b29793429628ff81e3dfd"
RUST_STAGE_SHA="52d1c395e802b4831ce4268157e19e381b81b9a43eaf10dd09a3eb7d035544c7"
EMITTED_CHECKER_SHA="9e296a6d93e454826f0f432eba59613b83b4956d6155f75da035811b71f3b007"
NODE_CHECKER_SHA="afe15c78a9d702fe6f2d4d618ecbf9af16d28e40992784426409b67b3c5da204"
NODE_SOURCE_EVIDENCE_SHA="cc88bb4a169b53033b3581f494614c9bc5e80c9c5b12f05b009a358e9d4f4a81"
CURRENT_COMPILER=(40061634,"442484502b09085aa5a6922edc85a52d7fab0561ac2e874d5b5790f9305689d1")
CURRENT_CANDIDATES=(15224232,"6ab86b7dd585cac1069090e821c3e310ba224cf2d7c1cb88bac052088ba8e181")
CURRENT_NATIVE=(43402166,"c6bc026b935e0c200bb76cc42edae5ec61b6e943b0526460357d0ef234eeed48")
CURRENT_NO_GRANT=(22235460,"27fae77d8c8398555d2f0c35490052110b0b1da39b6695b2a537e137c0ef56a2")
CURRENT_CHECKED_SOURCE_SHA="a0af5553ea4ef15d1325008b3120b1548cbb1147888abede621760bb82e39170"
CURRENT_NATIVE_SHA="ae280d91e0a170383d0f6e1297b99cd704619377a6930c6e49e9770de70ba29b"
CURRENT_HEAD="2984b27e981ec1775670ff8f8c7e69e851754ef6"
CURRENT_HEAD_TREE="5052ba8193945987ce600204b3df7f211ec062b7"
CURRENT_INTERNAL="f96ef372b448e56ee43dc5a107bca15db4ee5caf"
CURRENT_COMPILER_TREE="d8b3533b99c7914bb79422b2c13867dd9603d6b4"
CURRENT_RUNTIME="5b396a1060da51945351b6712d3bd455cb0518b7"
CLI_GIT="11a28ea72f57d1e03a247db323822e2a460efb6b"
GO_MOD_GIT="3223af785ef8fd36f09ed8c6fe066122929e8197"
# The actual first final attempt measured the entire reviewed manifest.
# Its old retained compiler is never executed by the corrected route.
FINAL_MANIFEST_BYTES=6690753
MEASURED_FINAL_MANIFEST_SHA="57f21b48664d1db051e53186892982f2a64356ad2fd6b0f12da4d4150c661b8a"
FIRST_FINAL_STOP_ARCHIVE=(44790323,"28bebd3dabdf8f77b1702c57f79d8ed7f122b4275e3547adce8bf4c2d0ba657a")
CORRECTED_INTERNAL="ad62fe1eb1f25d062bc5d681e0df2803e29ca6fe"
CORRECTED_COMPILER_TREE="49d9f96eeaf1c0b4308c6ec760087b44d5db5887"
CORRECTED_RUNTIME="b2b259b864cd3c4e6055ead4b2617f3320eb129f"
FINAL_TRANSLATION_SECONDS=1800
EXACT_REVIEWED_ROLE_ROWS=(7307,"2fbf35d1557a14d23eef0966a13c9dbd362a890659085568561bc12c813fca36")
_PHASE,_PROOF="prerequisite",None

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def module(path,digest,name):
    import types
    req(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),
        "different canonical final root-page source helper")
    raw=path.read_bytes()
    req(sha(raw)==digest,"different exact final root-page source helper: "+str(path))
    obj=types.ModuleType(name);obj.__file__=str(path)
    exec(compile(raw,str(path),"exec"),obj.__dict__)
    return obj

def phase(name):
    global _PHASE
    _PHASE=name

def current_compiler_tree(repo):
    env={"PATH":"/usr/bin:/bin","LC_ALL":"C","TZ":"UTC"}
    def git(*args):
        return subprocess.check_output(["git","--no-replace-objects",*args],cwd=repo,env=env,text=True).strip()
    actual={"commit":git("rev-parse","--verify","HEAD"),"tree":git("rev-parse","--verify","HEAD^{tree}"),
        "internal":git("rev-parse","--verify","HEAD:internal"),"compiler":git("rev-parse","--verify","HEAD:internal/compiler"),
        "runtime":git("rev-parse","--verify","HEAD:internal/compiler/runtime"),"cli":git("rev-parse","--verify","HEAD:cli.go"),
        "go_mod":git("rev-parse","--verify","HEAD:go.mod")}
    req(actual["commit"]==os.environ.get("GITHUB_SHA") and actual["internal"]==CORRECTED_INTERNAL
        and actual["compiler"]==CORRECTED_COMPILER_TREE and actual["runtime"]==CORRECTED_RUNTIME
        and actual["cli"]==CLI_GIT and actual["go_mod"]==GO_MOD_GIT
        and git("status","--porcelain=v1","--untracked-files=all")==""
        and [name for name in git("ls-tree","--name-only","HEAD").splitlines() if name.endswith(".go")]==["cli.go"]
        and not any(os.path.lexists(repo/name) for name in ("main.go","go.sum")),
        "different exact corrected current compiler source tree")
    return actual

def main():
    global _PROOF
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("native-artifact","root-page-artifact","latest-artifact","eight-artifact","preseed-artifact",
                 "candidate-artifact","sha-artifact","no-grant-artifact","repository","evidence"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different exact final qualification host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify"
    assets=repo/"testdata/typed_ir/treedb_root_page_capsule_policy"
    proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),
        "expected fresh final root-page Rust evidence")
    proof.mkdir(mode=0o700);_PROOF=proof
    phase("authenticate_exact_corrected_current_source_and_retained_measured_final_inputs")
    tree=current_compiler_tree(repo)
    preflight=module(tools/"qualify-treedb-root-page-generated-subset-preflight.py",PREFLIGHT_SOURCE_SHA,"preflight_pure_inputs")
    qual=module(tools/"qualify-treedb-root-record-frozen-reader.py",ROOT_QUALIFIER_SHA,"prior_root_record_pure_helpers")
    # The exact pinned helper uses this single bounded duration for
    # request/status/timeout. The first final attempt took 1149.6 s
    # before body materialization; each corrected final process needs
    # independent additional room, without changing earlier helpers.
    req(qual.FINAL_TRANSLATION_TIMEOUT==1200,"different retained final compiler timing helper")
    qual.FINAL_TRANSLATION_TIMEOUT=FINAL_TRANSLATION_SECONDS
    root_driver=module(tools/"capture-treedb-root-record-native-baseline.py",qual.ROOT_DRIVER_SHA,"root_record_custody")
    nd=module(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"native_helpers_only")
    replay=module(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    collector=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"collector_pure")
    wire=module(tools/"qualify-treedb-page-frozen-reader.py",qual.WIRE_VERIFIER_SHA,"prior_wire_pure")
    prior=module(tools/"qualify-treedb-page-meta-frozen-reader.py",qual.META_QUALIFIER_SHA,"prior_meta_pure")
    resume=module(tools/"resume-treedb-page-meta-frozen-reader-rust.py",qual.META_RESUME_SHA,"prior_rust_tool_identity")
    author=module(tools/"verify-typed-ir.py",wire.AUTHOR_SHA,"independent_author")
    manual=module(tools/"verify-typed-ir-manual.py",wire.MANUAL_VERIFIER_SHA,"independent_manual")
    cargo_source=module(tools/"restore-treedb-meta-sha256-cargo-custody.py",prior.CARGO_RESTORE_SHA,"locked_old_sha")
    census_restore=module(tools/"restore-treedb-root-page-observer-census.py",RAW_CENSUS_RESTORE_SHA,"retained_current_no_grant")
    binder=module(tools/"bind-treedb-root-page-capsule-observers.py",BINDER_SHA,"reviewed_current_observer_policy")
    emission=module(tools/"verify-treedb-root-page-emitted-physical.py",EMITTED_CHECKER_SHA,"independent_actual_emission")
    prior_emission=module(tools/"verify-treedb-root-record-emitted-physical.py",qual.EMISSION_VERIFIER_SHA,"prior_physical_helpers")
    node_checker=module(tools/"verify-treedb-root-page-node-physical.py",NODE_CHECKER_SHA,"independent_original_node")
    rust_stage=module(tools/"qualify-treedb-root-page-go-free-rust.py",RUST_STAGE_SHA,"first_go_free_rust")
    native_checker_path=tools/"verify-treedb-root-page-native-transcript.py"
    nd.raw(native_checker_path,digest=preflight.load_exact(tools/"capture-treedb-root-page-native-baseline.py",
        preflight.ROOT_PAGE_DRIVER_SHA,"native_source_only").ROOT_PAGE_CHECKER_SHA)
    source_evidence=assets/"node-physical-source-evidence.json"
    reviewed_scope=assets/"reviewed-observer-scope.json"
    nd.raw(source_evidence,digest=NODE_SOURCE_EVIDENCE_SHA)
    nd.raw(reviewed_scope,digest=REVIEWED_SCOPE_SHA)
    ledger=nd.object_json(nd.raw(assets/"actual-no-grant-member-ledger.json",digest=RAW_CENSUS_LEDGER_SHA))
    req(ledger["head_commit"]==CURRENT_HEAD and ledger["head_tree"]==CURRENT_HEAD_TREE
        and ledger["compiler_tree"]==CURRENT_COMPILER_TREE and ledger["internal_tree"]==CURRENT_INTERNAL
        and (ledger["archive"]["bytes"],ledger["archive"]["sha256"])==CURRENT_NO_GRANT,
        "different actual measured no-grant compiler source ledger")
    nd.raw(a.no_grant_artifact,*CURRENT_NO_GRANT)
    nd.raw(a.root_page_artifact,*CURRENT_NATIVE)
    retained=None
    final_pin=None
    def reviewed_scope_callback(nd_arg,wire_arg,policy,proof_arg,raw,actual,candidate):
        nonlocal retained,final_pin
        req(nd_arg is not None and wire_arg is not None and proof_arg==proof and retained is None
            and (len(raw),sha(raw))==preflight.PREFLIGHT and actual["root"].is_absolute(),
            "different exact independent actual original preflight source")
        native=actual["native_proof"]
        candidate_raw=nd.raw(actual["candidate_json"],*CURRENT_CANDIDATES)
        retained=census_restore.restore_root_page_observer_census(nd,root_driver,collector,wire,
            a.no_grant_artifact,proof,ledger,CURRENT_CHECKED_SOURCE_SHA,CURRENT_NATIVE_SHA,
            preflight.PREFLIGHT,CURRENT_CANDIDATES,CURRENT_NATIVE)
        req(tuple(retained["compiler_pin"])==CURRENT_COMPILER and nd.raw(retained["manifest"])==raw
            and retained["actual_result"]["actual_observer_roles"]==25,
            "different actual current compiler and exact measured empty-observer manifest")
        raw_dir=proof/"retained-actual-no-grant"
        build_req=nd.object_json(nd.raw(raw_dir/"compiler-build.request.json"))
        old_req=nd.object_json(nd.raw(raw_dir/"root-page-preflight.request.json"))
        expected_build_env=dict(actual["env"],GOCACHE=str(Path(retained["actual_result"]["compiler"]["path"]).parent/"compiler-gocache"))
        req(build_req["cwd"]==str(repo) and build_req["environment"]==expected_build_env
            and old_req["environment"]==actual["env"] and old_req["cwd"]==str(actual["root"]),
            "different exact measured Go/compiler source profile")
        census_raw=nd.raw(raw_dir/"ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json",2894,EXACT_CENSUS_SHA)
        specs=binder.bind_root_page_observers(census_raw,reviewed_scope,raw,
            compiler_sha256=CURRENT_COMPILER[1],native_source=nd.raw(native/"source.json"),
            native_candidates=candidate_raw,native_listed=nd.raw(native/"selection.stdout"),
            native_linked=nd.raw(native/"linked-native-init.stdout"),
            native_binary_sha256=nd.record(native/"native.bin")["sha256"])
        req([{k:s[k] for k in ("role","observed_packages")} for s in specs]==retained["observed"]["roles"],
            "different exact reviewed current measured observer scope")
        nd.emit_json(proof/"ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json",retained["observed"])
        canonical=policy.old_helper().canonical
        role_bytes=canonical(specs)
        req((len(role_bytes),sha(role_bytes))==EXACT_REVIEWED_ROLE_ROWS,
            "different exact separately reviewed ordered closed observer role rows")
        final=nd.object_json(raw);final["provider_observers"]=specs
        final_raw=canonical(final)
        anchor=b'"provider_observers":[]'
        req(raw.count(anchor)==1 and final_raw==raw.replace(anchor,b'"provider_observers":'+role_bytes,1)
            and (len(final_raw),sha(final_raw))==(FINAL_MANIFEST_BYTES,MEASURED_FINAL_MANIFEST_SHA),
            "different exact measured single reviewed observer field change in final original manifest")
        final_pin=(len(final_raw),sha(final_raw))
        return specs
    phase("restore_exact_original_source_and_actual_closed_observer_scope_before_freeze")
    prepared=preflight.prepare_root_page_inputs(a,repo,proof,reviewed_scope_callback)
    req(retained is not None and final_pin is not None,"missing actual retained no-grant and final reviewed source proof")
    actual=prepared["actual"];root,work,env=prepared["root"],prepared["work"],prepared["env"]
    native=actual["native_proof"];manifest=prepared["manifest"];local=prepared["local_manifest"]
    req(nd.raw(manifest,*final_pin)==nd.raw(proof/"FINAL-DEPENDENCY-CAPSULE-MANIFEST.json",*final_pin),
        "different final exact original root-page closed policy")
    actual["check_root_page_custody"](prepared["staged"])
    req(current_compiler_tree(repo)==tree,"different actual current compiler source after input rejoin")
    phase("build_exact_current_carrier_physical_emission_corrected_compiler_once")
    compiler=proof/"go2rust"
    compiler_cache=proof/"compiler-gocache"
    req(not os.path.lexists(compiler) and not os.path.lexists(compiler_cache)
        and nd.raw(retained["compiler_data"],*CURRENT_COMPILER) and not os.access(retained["compiler_data"],os.X_OK),
        "different unexecuted retained no-grant compiler custody")
    compiler_cache.mkdir(mode=0o700)
    nd.command(proof,"compiler-build",[prepared["go"],"build","-p=2","-mod=readonly","-trimpath",
        "-buildvcs=false","-o",compiler,"."],repo,dict(env,GOCACHE=str(compiler_cache)),timeout=600)
    compiler.chmod(0o500)
    compiler_pin=nd.record(compiler)
    req(compiler_pin["sha256"]!=CURRENT_COMPILER[1] and current_compiler_tree(repo)==tree and
        nd.raw(retained["compiler_data"],*CURRENT_COMPILER) and not os.access(retained["compiler_data"],os.X_OK),
        "different actual freshly corrected compiler and retained prior provenance")
    actual["check_root_page_custody"](prepared["staged"])
    nd.emit_json(proof/"ACTUAL-CORRECTED-CURRENT-COMPILER-CUSTODY.json",{
        "schema":"treedb-root-page-final-corrected-current-compiler/v1","current_source":tree,
        "retained_actual_source_head":CURRENT_HEAD,"retained_actual_source_head_tree":CURRENT_HEAD_TREE,
        "actual_prior_no_grant_archive":nd.record(a.no_grant_artifact),"retained_compiler_hash_only":nd.record(retained["compiler_data"]),
        "actual_first_final_stop":{"run":51692118528,"job":159792826254,"artifact":17811668287,
            "bytes":FIRST_FINAL_STOP_ARCHIVE[0],"sha256":FIRST_FINAL_STOP_ARCHIVE[1],
            "detail":"incomplete actual resource carrier physical receipt","emitted_crate":False},
        "corrected_current_compiler":compiler_pin,"prior_empty_observer_manifest":nd.record(retained["manifest"]),
        "same_measured_final_manifest":nd.record(manifest),"exact_25_roles":True,
        "compiler_rebuilt":True,"prior_no_grant_reexecuted":False,"retained_compiler_executed":False,"native_reexecuted":False})
    cargo_custody=cargo_source.restore_sha256_cargo_custody(a.sha_artifact,proof/"locked-sha-source")
    generated,repeat=proof/"generated",proof/"repeat"
    for ordinal,out in enumerate((generated,repeat),1):
        phase("actual_final_explicit_root_page_translation_"+str(ordinal))
        req(not os.path.lexists(out),"different fresh final physical crate output")
        argv=[compiler,"translate","--backend","typed-ir","--source",root,"--package",prepared["page_driver"].SELECTOR,
            "--tests","omit","--postprocess","none","--out",out,"--manual-adapters",local,
            "--manual-dependency-capsules",manifest,"--native-init-evidence",actual["native_manifest"]]
        try:
            qual.final_translate(nd,proof,"translate-"+str(ordinal),argv,root,env)
        finally:
            req(nd.record(compiler)==compiler_pin and nd.raw(retained["compiler_data"],*CURRENT_COMPILER)
                and not os.access(retained["compiler_data"],os.X_OK) and nd.raw(manifest,*final_pin),
                "changed actual corrected compiler, retained hash-only custody or exact reviewed final manifest")
            actual["check_root_page_custody"](prepared["staged"])
    phase("actual_independent_physical_original_root_page_emission_and_effect_scope")
    selected=manual.generated_snapshot(generated)
    req(manual.generated_snapshot(repeat)==selected,"different actual repeated original root-page generated physical crate")
    summary=emission.validate_root_page_emission(generated,root,native/"source.json",
        native/"linked-native-init.stdout",actual["native_manifest"],manifest,local,actual["candidate_json"],
        manual,node_checker,source_evidence,prior_emission)
    nd.emit_json(proof/"INDEPENDENT-ROOT-PAGE-EMISSION.json",summary)
    nd.emit_json(proof/"GENERATED-SNAPSHOT.json",selected)
    nd.emit(proof/"LICENSE-TreeDB",nd.raw(root/"LICENSE"))
    actual["check_root_page_custody"](prepared["staged"])
    req(current_compiler_tree(repo)==tree,"different exact corrected current compiler source after actual final translation")
    outputs=rust_stage.qualify_root_page_rust(nd,root_driver,manual,prior,resume,author,cargo_source,
        node_checker,native_checker_path,proof,prepared,compiler,compiler_pin,compiler_cache,generated,repeat,selected,
        summary,cargo_custody,phase)
    req(set(outputs)=={"debug","release"} and current_compiler_tree(repo)==tree
        and nd.record(compiler)==compiler_pin and nd.raw(retained["compiler_data"],*CURRENT_COMPILER)
        and not os.access(retained["compiler_data"],os.X_OK),"different final actual output and corrected/retained compiler custody")
    nd.emit_json(proof/"RESULT.json",{
        "schema":"treedb-original597-root-page-candidate-go-free-rust/v1","status":"PASS",
        "compiler":compiler_pin,"actual_checked_source_sha256":CURRENT_CHECKED_SOURCE_SHA,
        "actual_original_native_sha256":CURRENT_NATIVE_SHA,"final_manifest_sha256":final_pin[1],
        "actual_reviewed_observer_roles":25,"actual_generated_translations":2,"actual_repeated_generated_equal":True,
        "physical_emission":nd.record(proof/"INDEPENDENT-ROOT-PAGE-EMISSION.json"),"rust_outputs":outputs,
        "actual_original_native_root_page_checks":4,"compiler_rebuilt":True,"prior_no_grant_reexecuted":False,
        "retained_no_grant_compiler_executed":False,"actual_first_final_stop_preserved":True,
        "native_reexecution":False,"new_source_acquisition":False,"selected_root_claim":False,
        "node_traversal":False,"database_open":False,"full_root_closure_validation":False,"manifest_validation":False})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,TypeError,KeyError,RuntimeError,subprocess.TimeoutExpired,subprocess.CalledProcessError,zipfile.BadZipFile) as exc:
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump({"schema":"treedb-original597-root-page-candidate-go-free-rust/stop-v1","phase":_PHASE,
                    "reason":str(exc),"prior_no_grant_reexecuted":False,"native_reexecution":False,
                    "new_source_acquisition":False,"selected_root_claim":False,"database_open":False},out,sort_keys=True);out.write("\n")
        print("STOP: "+str(exc),file=sys.stderr);raise SystemExit(1)
