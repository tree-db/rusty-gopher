#!/usr/bin/env python3
"""Actual emitted distinct observer-only original runnable hybrid offline Rust D/R fixture parity. Unentered original startup NOT EXECUTED; no universal startup claim. No compiler/native/author/codec old workload or dependency acquisition."""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, zipfile
from pathlib import Path
from types import SimpleNamespace

PUBLIC_HELPER_SHA="49d33a1d839607418e0bd0c6d6d6cfb8663d28996e61055daa35ee7aaa4eea72"
CODEC_HELPER_SHA="15c2d46498c62d14f3d488bea235c8307d23ba9c601d9b3d7b2fd594609405e0"
READER_ZIP=(1487847,"3e9731bae0fa9198a678926a211fb06f22dc2640e602aba150f5bde379ad961c")
LOCK_SHA="c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec"
CARGO_SHA="81c3c5e5d481fbf3224528618001ea7d66e1bb8980b278ea5ea237c8e93cccd6"
NATIVE_ZIP=(73612657,"ceb5af461c62d5996dee7e213cd7f70a7bc7052dc9bc23a5e1f185a450155ba4")
NATIVE_DRIVER_SHA="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
PRIMARY="go2rust-archived-owned-observer-only-experiment.json"
OWNERSHIP="go2rust-archived-owned-observer-only-ownership.json"
RAW_HAND={"hand_operations.rs":"729bd6142e1ecec4cc9585ea4e91781746cb0507735678facc14bed060e7e7ac",
          "reader.rs":"34927b9670b71e191c08cae96063860dba4e9d13ce9b55dc7dc7f73bb488b8a9",
          "codec.rs":"15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527",
          "vlog_read.rs":"56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71",
          "leaf_read.rs":"9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120",
          "root_read.rs":"4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e",
          "root_v1.rs":"874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1",
          "go_native_local_inventory.rs":"ddce459b8edfb6ee41828bed2c9c48b370a6cc86524d46bb90f6891d4156c40f"}
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical regular file "+str(p))
    return p.read_bytes()
def module(path,pin):
    data=raw(path);req(sha(data)==pin,"different exact authenticated pure custody helper")
    env={"__name__":"retained_custody_only","__file__":str(path)}
    exec(compile(data,str(path),"exec"),env,env)
    return env

def add_frozen_runtime_arguments(p):
    for n in ("repository","generated","census","codec-artifact","sha-artifact","reader-artifact","native-artifact","writer-artifact","evidence"):
        p.add_argument("--"+n,type=Path,required=True)
    p.add_argument("--census-sha256",required=True)
    p.add_argument("--trusted-primary-sha256",required=True)
    p.add_argument("--trusted-ownership-sha256",required=True)

def prepare_frozen_runtime_inputs(a):
    global PHASE,PROOF
    repo=a.repository.resolve(strict=True);source=a.generated.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute() and proof.parent.resolve()==proof.parent
        and not proof.exists() and repo not in proof.parents and source not in proof.parents,"different fresh pinned bounded runnable proof scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="authenticate_actual_emitted_runnable_physical_source"
    ndctx=module(repo/"scripts/verify/qualify-treedb-original597-vlog-owned-read.py",CODEC_HELPER_SHA)
    public=module(repo/"scripts/verify/qualify-treedb-original597-public-bounded.py",PUBLIC_HELPER_SHA)
    nd=SimpleNamespace(**ndctx);public["nd"]=nd
    census_raw=raw(a.census);req(sha(census_raw)==a.census_sha256,"different independently pinned compiler physical census")
    census=json.loads(census_raw)
    req(isinstance(census,dict) and census and nd.census(source)==census,"different actual immutable emitted runnable source")
    req(raw(source/"Cargo.toml") and sha(raw(source/"Cargo.toml"))==CARGO_SHA and sha(raw(source/"Cargo.lock"))==LOCK_SHA,
        "different emitted runnable manifest/previous authenticated dependency lock")
    manifest=tomllib.loads(raw(source/"Cargo.toml").decode("utf-8"))
    req(set(manifest)=={"package","dependencies","bin"} and len(manifest["bin"])==1
        and manifest["bin"][0]["path"]=="src/main.rs" and "src/main.rs" in census
        and not any(n in ("build.rs","src/lib.rs") or n.startswith(("src/bin/","examples/","tests/","benches/")) for n in census),
        "different original exact single executable target")
    return SimpleNamespace(
        a=a,
        repo=repo,
        source=source,
        proof=proof,
        work=work,
        nd=nd,
        public=public,
        census_raw=census_raw,
        census=census,
        manifest=manifest,
    )

def stage_authenticated_runnable_crate(ctx,primary_raw,ownership_raw,assets):
    nd,proof,work,source,census,census_raw=ctx.nd,ctx.proof,ctx.work,ctx.source,ctx.census,ctx.census_raw
    nd.write(proof/"ACTUAL-RUNNABLE-PRIMARY.json",primary_raw)
    nd.write(proof/"ACTUAL-RUNNABLE-OWNERSHIP.json",ownership_raw)
    crate=work/"generated-runnable";shutil.copytree(source,crate)
    req(nd.census(crate)==census,"different physical copied actual compiler output")
    nd.freeze(crate);nd.write(proof/"ACTUAL-EMITTED-RUNNABLE-CENSUS.json",census_raw)
    ctx.crate=crate;ctx.assets=assets

def validate_actual_runnable_source(source,census,trusted_primary_sha256,trusted_ownership_sha256,projected=False,projected_get=False,get_hand_pins=None,projected_get_append=False,projected_pointer_append=False):
    req(type(projected) is bool and type(projected_get) is bool and type(projected_get_append) is bool and type(projected_pointer_append) is bool and (not projected_pointer_append or projected_get_append) and (not projected_get_append or projected_get) and (not projected_get or projected)
        and (projected_get or get_hand_pins is None),"different explicit runtime ownership mode")
    primary_name,ownership_name=PRIMARY,OWNERSHIP
    primary_schema="go2rust-archived-owned-observer-only-experiment/receipt-v1"
    primary_status="generated_observer_only_experiment_unentered_original_startup_not_executed_not_yet_observed"
    ownership_schema="go2rust-archived-owned-observer-only/ownership-v1"
    ownership_status="actual_observer_only_source_ownership_unentered_startup_not_executed_not_yet_observed"
    ownership_role="compiler_generated_observer_only_runnable_ownership"
    root_role="compiler_generated_observer_only_experiment_root"
    backend="typed-ir-bounded-observer-only-experiment"
    hand_pins=RAW_HAND
    manual_count=13
    if projected:
        primary_name="go2rust-archived-owned-projected-methods-experiment.json"
        ownership_name="go2rust-archived-owned-projected-methods-ownership.json"
        primary_schema="go2rust-archived-owned-projected-methods-experiment/receipt-v1"
        primary_status="generated_projected_methods_observer_experiment_unentered_original_startup_not_executed_not_yet_observed"
        ownership_schema="go2rust-archived-owned-projected-methods/ownership-v1"
        ownership_status="actual_projected_methods_source_ownership_unentered_startup_not_executed_not_yet_observed"
        ownership_role="compiler_generated_projected_methods_runnable_ownership"
        root_role="compiler_generated_projected_methods_experiment_root"
        backend="typed-ir-bounded-projected-methods-experiment"
        hand_pins=dict(RAW_HAND,**{"reader.rs":"357bb4404c10ad2b35b4b65dab414e578a06c4ecd64e40fa93e2bae78a03b8e2","hand_operations.rs":"c4f07dbb744e19a9bf066ab3dd03cdcc27209bd9bea8082ed8c2097604659251"})
        manual_count=12
    if projected_get:
        primary_name="go2rust-archived-owned-projected-methods-get-experiment.json"
        ownership_name="go2rust-archived-owned-projected-methods-get-ownership.json"
        primary_schema="go2rust-archived-owned-projected-methods-get-experiment/receipt-v1"
        primary_status="generated_projected_methods_get_experiment_unentered_original_startup_not_executed_not_yet_observed"
        ownership_schema="go2rust-archived-owned-projected-methods-get/ownership-v1"
        ownership_status="actual_projected_methods_get_source_ownership_unentered_startup_not_executed_not_yet_observed"
        ownership_role="compiler_generated_projected_methods_get_runnable_ownership"
        root_role="compiler_generated_projected_methods_get_experiment_root"
        backend="typed-ir-bounded-projected-methods-get-experiment"
        req(isinstance(get_hand_pins,dict) and set(get_hand_pins)=={"reader.rs","hand_operations.rs","vlog_read.rs"}
            and all(isinstance(x,str) and len(x)==64 and x==x.lower() and bytes.fromhex(x).hex()==x for x in get_hand_pins.values()),
            "different independently pinned current three projected Get hand assets")
        hand_pins=dict(hand_pins,**get_hand_pins);manual_count=11
    if projected_get_append:
        primary_name="go2rust-archived-owned-projected-methods-get-append-experiment.json"
        ownership_name="go2rust-archived-owned-projected-methods-get-append-ownership.json"
        primary_schema="go2rust-archived-owned-projected-methods-get-append-experiment/receipt-v1"
        primary_status="generated_projected_methods_get_append_experiment_unentered_original_startup_not_executed_not_yet_observed"
        ownership_schema="go2rust-archived-owned-projected-methods-get-append/ownership-v1"
        ownership_status="actual_projected_methods_get_append_source_ownership_unentered_startup_not_executed_not_yet_observed"
        ownership_role="compiler_generated_projected_methods_get_append_runnable_ownership"
        root_role="compiler_generated_projected_methods_get_append_experiment_root"
        backend="typed-ir-bounded-projected-methods-get-append-experiment"
    if projected_pointer_append:
        primary_name="go2rust-archived-owned-projected-methods-pointer-append-experiment.json"
        ownership_name="go2rust-archived-owned-projected-methods-pointer-append-ownership.json"
        primary_schema="go2rust-archived-owned-projected-methods-pointer-append-experiment/receipt-v1"
        primary_status="generated_projected_methods_pointer_append_experiment_unentered_original_startup_not_executed_not_yet_observed"
        ownership_schema="go2rust-archived-owned-projected-methods-pointer-append/ownership-v1"
        ownership_status="actual_projected_methods_pointer_append_source_ownership_unentered_startup_not_executed_not_yet_observed"
        ownership_role="compiler_generated_projected_methods_pointer_append_runnable_ownership"
        root_role="compiler_generated_projected_methods_pointer_append_experiment_root"
        backend="typed-ir-bounded-projected-methods-pointer-append-experiment"
    primary_raw=raw(source/primary_name);ownership_raw=raw(source/ownership_name)
    req(sha(primary_raw)==trusted_primary_sha256 and sha(ownership_raw)==trusted_ownership_sha256,
        "different external authenticated actual source/ownership receipt")
    primary=json.loads(primary_raw);ownership=json.loads(ownership_raw)
    req(primary["schema"]==primary_schema
        and primary["status"]==primary_status
        and primary["runnable"] is True and primary["startup_authority"] is False and primary["root_path"]=="src/main.rs"
        and primary["receipt_excludes_self"] is True
        and ownership["schema"]==ownership_schema
        and ownership["runnable"] is True and ownership["startup_authority"] is False
        and ownership["status"]==ownership_status
        and ownership["observer_only_experiment"] is True and ownership["active_selected_startup_authority"] is True
        and ownership["original_unentered_startup_executed"] is False and ownership["universal_original_startup_equivalence"] is False
        and ownership["startup_disposition_input_role"]=="all_original_root_and_owner_identity_custody_only_unentered_startup_not_executed"
        and ownership["rust_runtime_executed"] is False and ownership["implicit_promotion"] is False
        and set(ownership["excluded_receipt_paths"])=={primary_name,ownership_name},
        "different actual bounded runnable and explicit ownership/startup receipt")
    primary_rows={r["path"]:r for r in primary["physical_files"]}
    owned_rows={r["path"]:r for r in ownership["physical_files"]}
    req(len(primary_rows)==len(primary["physical_files"]) and set(primary_rows)==set(census)-{primary_name}
        and len(owned_rows)==len(ownership["physical_files"]) and set(owned_rows)==set(census)-{primary_name,ownership_name}
        and primary_rows[ownership_name]["role"]==ownership_role
        and primary_rows["src/main.rs"]["role"]==root_role
        and all({"bytes":row["bytes"],"sha256":row["sha256"]}==census[n] for n,row in primary_rows.items())
        and all(row==primary_rows[n] for n,row in owned_rows.items()),
        "different complete actual primary and ownership physical source ledger")
    assets={r["rust_path"]:r for r in ownership["user_owned_assets"]}
    req(len(assets)==len(ownership["user_owned_assets"]) and len(assets)>=len(hand_pins)
        and all(n in owned_rows and r["bytes"]==owned_rows[n]["bytes"] and r["sha256"]==owned_rows[n]["sha256"]
            and owned_rows[n]["role"] in ("user_owned_handwritten_source","user_owned_explicit_startup_hand_source") for n,r in assets.items())
        and set(assets)=={n for n,r in owned_rows.items() if r["role"] in ("user_owned_handwritten_source","user_owned_explicit_startup_hand_source")},
        "different complete original user-owned hand/startup asset inventory")
    req(len(assets)==10 and set(assets)=={"src/"+n for n in hand_pins}|{"src/startup_bmi_pair.rs","src/startup_lz4_capabilities.rs"},
        "different exact eight original user hand assets and two explicit startup modules")
    req(assets["src/startup_bmi_pair.rs"]["sha256"]=="b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"
        and assets["src/startup_lz4_capabilities.rs"]["sha256"]=="26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac",
        "different exact actually qualified host startup hand assets")
    manual={r["source"]["id"]:r for r in ownership["manual_declarations"]}
    wrappers={r["declaration"]:r for r in primary["wrappers"]}
    bound_hand={r["source"]["id"]:r for r in primary["binding"]["hand"]}
    req(len(manual)==len(wrappers)==len(bound_hand)==manual_count and len(ownership["manual_declarations"])==len(primary["wrappers"])==len(primary["binding"]["hand"])==manual_count
        and set(manual)==set(wrappers)==set(bound_hand)
        and primary["binding"]["status"]=="actual_observer_only_experiment_source_and_shell_binding",
        "different exact original thirteen actual manual ABI/source/wrapper roles")
    for ident,m in manual.items():
        w=wrappers[ident];g=bound_hand[ident]
        req(m["current_physical_wrapper"]==w and m["stable_checked_contract"]["abi_sha256"]==w["checked_source_abi_sha256"]
            and m["stable_hand_state_access"]==g["operation"]
            and m["source"]["go_file"]==g["source"]["go_file"] and m["source"]["go_sha256"]==g["source"]["go_sha256"]
            and m["source"]["declaration_sha256"]==g["source"]["declaration_sha256"]
            and m["source"]["body_sha256"]==g["source"]["body_sha256"]
            and owned_rows[w["wrapper_path"]]["role"]=="compiler_generated_hand_abi_wrapper"
            and owned_rows[w["wrapper_path"]]["sha256"]==w["wrapper_sha256"]
            and owned_rows[w["original_rust_path"]]["sha256"]==m["current_original_rust_sha256"]
            and w["hand_path"] in assets and assets[w["hand_path"]]["sha256"]==w["hand_sha256"],
            "different exact prior authored source/checked hand ABI and physical generated wrapper ownership")
    generated={r["source"]["id"]:r for r in ownership["generated_declarations"]}
    primary_generated={r["id"]:r for r in primary["binding"]["generated"]}
    req(len(generated)==len(ownership["generated_declarations"])==len(primary_generated)==len(primary["binding"]["generated"])
        and set(generated)==set(primary_generated) and not (set(generated)&set(manual))
        and sum(r.get("stable_selected_generated_contract") is not None for r in generated.values())==4
        and ownership["stable_entry_source"]==primary["runnable_entry_source"] in generated,
        "different exact generated source identity/selected method role")
    for ident,g in generated.items():
        row=primary_generated[ident]
        req(g["source"]["go_file"]==row["go_file"] and g["source"]["go_sha256"]==row["go_sha256"]
            and g["source"]["declaration_sha256"]==row["declaration_sha256"] and g["source"]["body_sha256"]==row["body_sha256"]
            and owned_rows[g["current_rust_path"]]["sha256"]==g["current_rust_sha256"]
            and (g.get("stable_selected_generated_contract") is None or g["stable_selected_generated_contract"]["mode"]=="generated_method"),
            "different actual generated source declaration/counterpart physical ownership")
    if projected:
        projection=primary["projected_methods"];boundary=primary["projected_lower_hand_boundary"]
        lower=ownership["projected_lower"];prior=ownership["prior_manual_contract_custody_only"]
        parent=projection["promoted_original_parent_declaration"];child=projection["original_generated_projected_child_declaration"]
        lower_id=lower["source"]["id"];lower_src=boundary["source"]
        req(ownership["projected_methods_experiment"] is True and projection==ownership["projected_methods"]
            and primary["projected_outer_request_sha256"]==ownership["projected_outer_request_sha256"]
            and parent in generated and child in generated and len({parent,child,lower_id})==3
            and lower_id not in generated and lower_id not in manual and parent not in manual and child not in manual
            and prior["id"]==parent and prior["mode"]!="generated_method"
            and generated[parent].get("stable_selected_generated_contract") is None
            and boundary["operation"]==projection["explicit_projected_lower_hand_descriptor"]==lower["actual_checked_projected_hand_descriptor"]
            and boundary["checked_shell"]==lower["actual_checked_hand_shell"]
            and all(lower["source"][k]==lower_src[k] for k in ("id","package","function","go_file","go_sha256","declaration_sha256","body_sha256"))
            and lower["full_record_body_emitted"] is False
            and lower["hand_path"] in assets and lower["hand_sha256"]==assets[lower["hand_path"]]["sha256"]
            and lower["current_original_rust_path"] in owned_rows
            and owned_rows[lower["current_original_rust_path"]]["sha256"]==lower["current_original_rust_sha256"]
            and len([p for p,row in owned_rows.items() if row["role"]=="compiler_generated_hand_abi_wrapper"])==manual_count,
            "different explicit projected lower boundary, actual generated parent/child ownership or retained manual roster")
        for kind,ident in (("owner",parent),("child",child)):
            current=primary["actual_projected_generated_"+kind+"_rust"]
            span=primary["actual_projected_"+kind+"_rust_span"]
            req(current==ownership["projected_"+kind+"_rust"] and span==ownership["projected_"+kind+"_rust_span"]
                and span["rust_path"]==generated[ident]["current_rust_path"],
                "different actual projected generated Rust receipt and source counterpart")
            data=raw(source/span["rust_path"]);start,end=span["start"],span["end"]
            req(type(start) is int and type(end) is int and 0<=start<end<=len(data)
                and sha(data[start:end])==current["actual_emitted_rust_sha256"],
                "different actual projected generated Rust byte span")
    else:
        req("projected_methods" not in primary and "projected_methods" not in ownership,
            "different ordinary observer-only receipt mode")
    if projected_get:
        get=primary["projected_get"];prior=ownership["prior_get_manual_contract_custody_only"]
        boundary=primary.get("projected_get_nil_only_lower_hand_boundary");lower=ownership.get("projected_get_lower")
        parent_get=get["promoted_original_parent_declaration"];child_get=get["original_generated_projected_child_declaration"]
        lower_id_get=get["explicit_nil_only_lower_hand_descriptor"]["declaration"]
        has_parent=primary["projected_methods"]["promoted_original_parent_declaration"]
        has_child=primary["projected_methods"]["original_generated_projected_child_declaration"]
        has_lower=ownership["projected_lower"]["source"]["id"]
        capacity_source=get["actual_checked_original_nil_append_capacity_source"]
        capacity=capacity_source["Capacity"];classes=capacity["SizeClasses"]
        req(get["execution_authority"] is False
            and get["requested_actual_lower_capacity_policy"]=="checked-stock-default-nil-byte-spread-capacity/v1"
            and capacity_source["Status"]=="checked_original_nil_append_capacity_source_profile_only_no_provider_authority"
            and capacity_source["SourceAuthority"] is False
            and capacity["Status"]=="checked_pinned_default_nil_byte_spread_allocator_source_only_no_lower_or_runtime_authority"
            and capacity["CapacityAuthority"] is False and capacity["Maximum"]==65536
            and capacity["GoVersion"]=="go1.26.3" and capacity["GoOS"]=="linux" and capacity["GoArch"]=="amd64" and capacity["GoAMD64"]=="v1"
            and capacity["GoFlags"]==capacity["GoExperiment"]==""
            and isinstance(classes,list) and classes and all(type(n) is int and n>=0 for n in classes)
            and classes==sorted(set(classes))
            and raw(source/"src/go_native_nil_copy_classes.rs")==("pub const GO_CLASSES:&[usize]=&["+",".join(str(n) for n in classes)+"];\n").encode("ascii"),
            "different explicit checked default-source-only nil-append capacity and no execution authority")
        req(ownership["projected_methods_get_experiment"] is True and get==ownership["projected_get"]
            and primary["projected_get_outer_request_sha256"]==ownership["projected_get_outer_request_sha256"]
            and len({has_parent,has_child,has_lower,parent_get,child_get,lower_id_get})==6
            and parent_get in generated and child_get in generated and not ({parent_get,child_get,lower_id_get}&set(manual))
            and prior["id"]==parent_get and prior["mode"]=="read_owned_observed" and prior["result_policy"]=="observer_owned_bytes"
            and generated[parent_get].get("stable_selected_generated_contract") is None,"different actual Get owner/child and prior source contracts")
        if not projected_get_append:
            lower_src=boundary["source"]
            req(ownership["projected_methods_get_experiment"] is True and get==ownership["projected_get"]
                and primary["projected_get_outer_request_sha256"]==ownership["projected_get_outer_request_sha256"]
                and len({has_parent,has_child,has_lower,parent_get,child_get,lower_id_get})==6
                and parent_get in generated and child_get in generated and lower_id_get not in generated
                and not ({parent_get,child_get,lower_id_get}&set(manual))
                and prior["id"]==parent_get and prior["mode"]=="read_owned_observed" and prior["result_policy"]=="observer_owned_bytes"
                and generated[parent_get].get("stable_selected_generated_contract") is None
                and boundary["operation"]==get["explicit_nil_only_lower_hand_descriptor"]==lower["actual_checked_projected_hand_descriptor"]
                and boundary["checked_shell"]==lower["actual_checked_hand_shell"]
                and all(lower["source"][k]==lower_src[k] for k in ("id","package","function","go_file","go_sha256","declaration_sha256","body_sha256"))
                and lower["complete_original_body_emitted"] is False and lower["nil_destination_only"] is True
                and lower["explicit_selected_value_maximum"]==get["explicit_value_maximum"]==65536
                and lower["hand_path"] in assets and lower["hand_sha256"]==assets[lower["hand_path"]]["sha256"]
                and lower["current_original_rust_path"] in owned_rows
                and owned_rows[lower["current_original_rust_path"]]["sha256"]==lower["current_original_rust_sha256"],
                "different actual explicit nil-only lower Get boundary or generated parent/child and retained manual custody")
        else:
            req(boundary is None and lower is None and lower_id_get in generated and generated[lower_id_get].get("stable_selected_generated_contract") is None,
                "different promoted prior GetAppend lower now generated, old collapsed hand boundary absent")
        spans=[primary["actual_projected_owner_rust_span"],primary["actual_projected_child_rust_span"]]
        for kind,ident in (("owner",parent_get),("child",child_get)):
            actual=primary["actual_projected_get_generated_"+kind+"_rust"]
            span=primary["actual_projected_get_"+kind+"_rust_span"]
            req(actual==ownership["projected_get_"+kind+"_rust"] and span==ownership["projected_get_"+kind+"_rust_span"]
                and span["rust_path"]==generated[ident]["current_rust_path"],
                "different actual original generated Get Rust source span ownership")
            data=raw(source/span["rust_path"]);start,end=span["start"],span["end"]
            req(type(start) is int and type(end) is int and 0<=start<end<=len(data)
                and sha(data[start:end])==actual["actual_emitted_rust_sha256"],
                "different actual original projected Get rendered Rust byte span")
            spans.append(span)
            if kind=="child" and not projected_get_append:
                n=actual["actual_emitted_nil_only_lower_adapter_bytes"];adapter=actual["actual_emitted_nil_only_lower_adapter"]
                req(type(n) is int and 0<n<end-start
                    and sha(data[start:start+n])==actual["actual_emitted_nil_only_lower_adapter_sha256"]==lower["actual_emitted_nil_only_lower_adapter_sha256"]
                    and n==lower["actual_emitted_nil_only_lower_adapter_bytes"]
                    and adapter==lower["actual_emitted_nil_only_lower_adapter"]
                    and ("pub(crate) fn "+adapter+"(").encode("ascii") in data[start:start+n]
                    and actual["actual_raw_value_upper_bound"]==65536
                    and owned_rows["src/go_native_nil_copy_classes.rs"]["role"]=="compiler_runtime"
                    and sha(raw(source/"src/go_native_nil_copy_classes.rs"))==actual["actual_pinned_capacity_classes_sha256"]==lower["actual_emitted_capacity_class_sha256"],
                    "different actual private nil-only adapter and physical capacity class table")
            if kind=="child" and projected_get_append:
                req(actual["actual_generated_lower"] is True and actual["actual_emitted_nil_only_lower_adapter"]==""
                    and actual["actual_emitted_nil_only_lower_adapter_sha256"]=="" and actual["actual_emitted_nil_only_lower_adapter_bytes"]==0
                    and actual["actual_raw_value_upper_bound"]==65536,"different actual generated Tree.Get directly calling original generated GetAppend")
        if projected_get_append:
            plan=primary["projected_get_append"];renderer=primary["actual_projected_generated_get_append_rust"]
            stats=plan["original_generated_disabled_stats_declaration"];append_id=plan["original_generated_get_append_declaration"]
            req(ownership["projected_methods_get_append_experiment"] is True and plan==ownership["projected_get_append"]
                and primary["projected_get_append_outer_request_sha256"]==ownership["projected_get_append_outer_request_sha256"]
                and plan["source_authority"] is False and plan["explicit_value_maximum"]==65536
                and append_id==lower_id_get and append_id in generated and stats in generated and stats not in manual
                and ownership["prior_get_append_nil_only_lower_custody"]==plan["prior_nil_only_lower_custody"]==get["explicit_nil_only_lower_hand_descriptor"]
                and renderer==ownership["projected_get_append_rust"] and renderer["private_single_use_pointer_witness_not_go_value"] is True
                and renderer["actual_raw_value_upper_bound"]==65536 and len(renderer["actual_lookup_result_type_ids"])==6
                and renderer["actual_generated_get_append_instance"]==primary["actual_projected_get_generated_child_rust"]["actual_projected_nil_only_lower_instance"],
                "different actual separate generated GetAppend/disabled stats and prior lower custody")
            lowers=[]
            lower_roles=[("lookup","explicit_six_result_lookup_hand_descriptor","projected_get_append_lookup_lower","projected_get_append_six_result_lookup_hand_boundary","actual_selected_six_result_lower_instance")]
            if not projected_pointer_append:
                lower_roles.append(("pointer","explicit_selected_pointer_hand_descriptor","projected_get_append_pointer_lower","projected_get_append_selected_pointer_hand_boundary","actual_selected_pointer_lower_instance"))
            for kind,desc,field,primary_key,instance_key in lower_roles:
                lr=ownership[field];br=primary[primary_key];lid=lr["source"]["id"];lowers.append(lid)
                req(lid not in generated and lid not in manual and lr["actual_checked_projected_hand_descriptor"]==br["operation"]==plan[desc]
                    and br["checked_shell"]==lr["actual_checked_hand_shell"] and lid==plan[desc]["declaration"]
                    and br["checked_shell"]["instance"]==renderer[instance_key]
                    and all(lr["source"][k]==br["source"][k] for k in ("id","package","function","go_file","go_sha256","declaration_sha256","body_sha256"))
                    and lr["complete_original_body_emitted"] is False and lr["nil_destination_only"] is True
                    and lr["hand_path"] in assets and lr["hand_sha256"]==assets[lr["hand_path"]]["sha256"]
                    and lr["current_original_rust_path"] in owned_rows and owned_rows[lr["current_original_rust_path"]]["sha256"]==lr["current_original_rust_sha256"],
                    "different actual explicitly bound selected raw "+kind+" lower ownership")
            req(len({has_parent,has_child,has_lower,parent_get,child_get,append_id,stats,*lowers})==(8 if projected_pointer_append else 9),"different exact distinct projected source declaration roles")
            for ident,span,expected,digest in (
                (append_id,primary["actual_projected_get_append_rust_span"],ownership["projected_get_append_rust_span"],renderer["actual_emitted_rust_sha256"]),
                (stats,primary["actual_projected_get_append_stats_rust_span"],ownership["projected_get_append_stats_rust_span"],primary["actual_projected_get_append_stats_rust_sha256"])):
                req(span==expected and span["rust_path"]==generated[ident]["current_rust_path"],"different actual generated GetAppend/stats counterpart")
                data=raw(source/span["rust_path"]);start,end=span["start"],span["end"]
                req(type(start) is int and type(end) is int and 0<=start<end<=len(data) and sha(data[start:end])==digest,
                    "different actual original generated GetAppend/stats byte span")
                spans.append(span)
            req(primary["actual_projected_get_append_stats_rust_sha256"]==ownership["projected_get_append_stats_rust_sha256"]
                and owned_rows["src/go_native_nil_copy_classes.rs"]["role"]=="compiler_runtime"
                and sha(raw(source/"src/go_native_nil_copy_classes.rs"))==ownership["actual_emitted_capacity_class_sha256"]==primary["actual_projected_get_generated_child_rust"]["actual_pinned_capacity_classes_sha256"],
                "different exact actual GetAppend stats and physical capacity module")
        if projected_pointer_append:
            pp=primary["projected_pointer_append"];pr=primary["actual_projected_generated_pointer_append_rust"]
            pointer_id=pp["original_generated_pointer_append_declaration"];pointer_stats=pp["original_generated_disabled_pointer_stats_declaration"]
            old=plan["explicit_selected_pointer_hand_descriptor"]
            req(ownership["projected_methods_pointer_append_experiment"] is True and pp==ownership["projected_pointer_append"]
                and primary["projected_pointer_append_outer_request_sha256"]==ownership["projected_pointer_append_outer_request_sha256"]
                and pp["source_authority"] is False and pp["explicit_value_maximum"]==65536
                and pp["prior_selected_pointer_lower_custody"]==ownership["prior_pointer_append_selected_lower_custody"]==old
                and pointer_id==old["declaration"] and pointer_id in generated and pointer_stats in generated and pointer_id not in manual and pointer_stats not in manual
                and "projected_get_append_pointer_lower" not in ownership and "projected_get_append_selected_pointer_hand_boundary" not in primary
                and renderer["actual_generated_pointer_lower"] is True and renderer["actual_selected_pointer_lower_instance"]==pr["actual_generated_pointer_append_instance"]
                and pr==ownership["projected_pointer_append_rust"] and pr["ConditionalOnly"] is True and pr["WitnessPrivate"] is True
                and pr["actual_selected_interface_appender_symbol"]>0 and pr["actual_generated_pointer_statistics_instance"]>0
                and isinstance(pr["Reached"],list) and pr["Reached"] and isinstance(pr["Unsupported"],list) and pr["Unsupported"],
                "different actual generated pointer helper and stats, prior lower custody and direct generated call")
            lr=ownership["projected_pointer_append_concrete_lower"];br=primary["projected_pointer_append_concrete_interface_hand_boundary"]
            lid=lr["source"]["id"];descriptor=pp["explicit_concrete_interface_provider_hand_descriptor"]
            req(lid not in generated and lid not in manual and lid==descriptor["declaration"]
                and lr["actual_checked_projected_hand_descriptor"]==br["operation"]==descriptor
                and br["checked_shell"]==lr["actual_checked_hand_shell"] and br["checked_shell"]["instance"]>0
                and all(lr["source"][k]==br["source"][k] for k in ("id","package","function","go_file","go_sha256","declaration_sha256","body_sha256"))
                and lr["complete_original_body_emitted"] is False and lr["nil_destination_only"] is True
                and lr["hand_path"] in assets and lr["hand_sha256"]==assets[lr["hand_path"]]["sha256"]
                and lr["current_original_rust_path"] in owned_rows and owned_rows[lr["current_original_rust_path"]]["sha256"]==lr["current_original_rust_sha256"],
                "different actual selected concrete interface hand provider shell and counterpart")
            req(len({has_parent,has_child,has_lower,parent_get,child_get,append_id,stats,*lowers,pointer_id,pointer_stats,lid})==11,
                "different eleven actual distinct projected source declaration roles")
            for ident,span,expected,digest in (
                (pointer_id,primary["actual_projected_pointer_append_rust_span"],ownership["projected_pointer_append_rust_span"],pr["RustSHA256"]),
                (pointer_stats,primary["actual_projected_pointer_append_stats_rust_span"],ownership["projected_pointer_append_stats_rust_span"],primary["actual_projected_pointer_append_stats_rust_sha256"])):
                req(span==expected and span["rust_path"]==generated[ident]["current_rust_path"],"different actual generated pointer/stats counterpart")
                data=raw(source/span["rust_path"]);start,end=span["start"],span["end"]
                req(type(start) is int and type(end) is int and 0<=start<end<=len(data) and sha(data[start:end])==digest,
                    "different actual generated pointer helper/stats byte span")
                spans.append(span)
            req(primary["actual_projected_pointer_append_stats_rust_sha256"]==ownership["projected_pointer_append_stats_rust_sha256"],
                "different actual generated pointer statistics renderer hash")
        req(all(a["rust_path"]!=b["rust_path"] or a["end"]<=b["start"] or b["end"]<=a["start"]
            for i,a in enumerate(spans) for b in spans[i+1:]),"different non-overlapping actual rendered spans")
    else:
        req("projected_get" not in primary and "projected_get" not in ownership
            and "projected_get_nil_only_lower_hand_boundary" not in primary and "projected_get_lower" not in ownership,
            "different explicit non-Get receipt authority")
    if not projected_get_append:
        req("projected_get_append" not in primary and "projected_get_append" not in ownership
            and "projected_get_append_six_result_lookup_hand_boundary" not in primary and "projected_get_append_selected_pointer_hand_boundary" not in primary,
            "different explicit non-GetAppend receipt authority")
    if not projected_pointer_append:
        req("projected_pointer_append" not in primary and "projected_pointer_append" not in ownership and "projected_pointer_append_concrete_interface_hand_boundary" not in primary,"different explicit non-pointer append receipt authority")
    startup=primary["observer_only_experiment"]
    roots=startup["all_original_source_root_dispositions"];opaque=startup["all_original_opaque_startup_dispositions"]
    active_status="observer_experiment_actual_generated_original_root_checked_same_registry"
    unentered_status="original_source_startup_NOT_EXECUTED_unentered_no_equivalence"
    opaque_status="original_opaque_startup_NOT_EXECUTED_no_equivalence"
    opaque_provider_status="original_opaque_startup_NOT_EXECUTED_canonical_rust_operations_only_no_equivalence"
    req(primary.get("runnable_startup_disposition") is None
        and startup["status"]=="checked_actual_active_observer_closure_experiment_only_not_strict_startup_sealed"
        and startup["prior_startup_disposition_manifest_sha256_custody_only"]==ownership["startup_disposition_sha256"]
        and startup["startup_authority"] is False and startup["strict_startup_sealed"] is False
        and startup["universal_original_startup_equivalence"] is False
        and startup["explicit_observer_only_runnable_experiment"] is True
        and startup["requires_actual_frozen_fixture_external_parity"] is True
        and len(roots)==startup["all_original_source_root_count"]==ownership["original_source_root_count"]==392
        and len(opaque)==startup["original_opaque_startup_not_executed_count"]==ownership["original_unentered_opaque_owner_count"]==114
        and len({(r["source_disposition"]["source"]["package"],r["source_disposition"]["source"]["kind"],
            r["source_disposition"]["source"]["ordinal"]) for r in roots})==392
        and len({r["opaque_owner_disposition"]["package"] for r in opaque})==114
        and all(not r.get("checked_explicit_ownership_contract") for r in roots+opaque),
        "different exact bounded observer-only original startup identity ledger, no universal startup authority")
    active=[r for r in roots if r["status"]==active_status];unentered=[r for r in roots if r["status"]==unentered_status]
    providers=[r["opaque_owner_disposition"]["package"] for r in opaque if r["status"]==opaque_provider_status]
    req(len(active)==startup["actual_selected_generated_original_root_count"]==ownership["active_selected_source_root_count"]
        and len(unentered)==startup["original_unentered_source_startup_not_executed_count"]==ownership["original_unentered_source_root_count"]
        and len(active)+len(unentered)==392 and active and unentered
        and all(not r.get("failure") for r in active)
        and all(not r.get("generated_original_initializer_stores") and not r.get("generated_explicit_init_frame") for r in unentered)
        and all(r["status"] in (opaque_status,opaque_provider_status) for r in opaque)
        and providers==startup["actual_bound_active_stock_operation_owners"]
        and len(providers)==ownership["canonical_active_stock_operation_owner_count"],
        "different explicit active generated root and NOT EXECUTED original source/opaque startup statuses")
    actual_map=json.loads(raw(source/"go2rust-manifest.json"))
    req(actual_map["backend"]==backend,"different exact separate observer-only source-map backend")
    # The actual primary emitter orders by GoFile; its independently
    # constructed ownership ledger orders the same full rows by package
    # then GoFile. Rejoin exact keyed row values, not unequal list order.
    primary_sources=primary["source_files"];owned_sources=ownership["actual_source_files"]
    source_key=lambda row:(row["package"],row["go_file"])
    primary_source_rows={source_key(row):row for row in primary_sources}
    owned_source_rows={source_key(row):row for row in owned_sources}
    req(len(primary_source_rows)==len(primary_sources) and len(owned_source_rows)==len(owned_sources)
        and primary_source_rows==owned_source_rows
        and primary_sources==sorted(primary_sources,key=lambda row:row["go_file"])
        and owned_sources==sorted(owned_sources,key=source_key),
        "different actual complete source mapping rows or canonical primary/ledger order")
    req(primary["runnable_startup_rust"]==ownership["current_startup_rust_spans"]
        and ownership["source_mapping_sha256"]==census["go2rust-manifest.json"]["sha256"],
        "different actual startup span ownership or mapping file digest")
    startup_spans=primary["runnable_startup_rust"];root_bytes=raw(source/"src/main.rs")
    last_end=-1;last_index=-1
    req(startup_spans and ownership["actual_runnable_root_sha256"]==sha(root_bytes),"different actual emitted original runnable root")
    for row in startup_spans:
        start=row["rust_start"];end=row["rust_end"];native_index=row["native_index"]
        req(type(start) is int and type(end) is int and 0<=start<end<=len(root_bytes) and start>=last_end
            and type(native_index) is int and native_index>=max(last_index,0)
            and sha(root_bytes[start:end])==row["rust_span_sha256"],
            "different actual native-order startup emitted Rust physical span")
        last_end=end;last_index=native_index
    startup_adapters=ownership["stable_original_startup_adapter_contracts"]
    req(len(startup_adapters)==4 and len({x["source"]["bodyless_id"] for x in startup_adapters})==4,
        "different actual original four explicit startup ABI/object adapter ownership contracts")
    req(all("src/"+n in census and census["src/"+n]["sha256"]==h for n,h in hand_pins.items()),
        "different physical original separately owned handwritten reader assets")
    return primary_raw,ownership_raw,assets

def authenticate_observer_only_runtime_inputs(ctx,projected=False,projected_get=False,get_hand_pins=None,projected_get_append=False,projected_pointer_append=False):
    primary_raw,ownership_raw,assets=validate_actual_runnable_source(ctx.source,ctx.census,ctx.a.trusted_primary_sha256,ctx.a.trusted_ownership_sha256,projected,projected_get,get_hand_pins,projected_get_append,projected_pointer_append)
    stage_authenticated_runnable_crate(ctx,primary_raw,ownership_raw,assets)
    ctx.projected_get=projected_get
    ctx.projected_get_append=projected_get_append
    ctx.projected_pointer_append=projected_pointer_append

def run_prepared_frozen_observer_runtime(ctx,provider_tests=None):
    global PHASE
    a=ctx.a
    repo=ctx.repo
    source=ctx.source
    proof=ctx.proof
    work=ctx.work
    nd=ctx.nd
    public=ctx.public
    census_raw=ctx.census_raw
    census=ctx.census
    manifest=ctx.manifest
    crate,assets=ctx.crate,ctx.assets
    PHASE="retained_exact_rust_source_dependency_union_no_new_acquisition"
    _,minsrc,min_before,codec_vendor,codec_before,_=nd.codec_custody(a,proof,work)
    sha_vendor=public["sha_custody"](a,repo,proof,work);sha_before=nd.census(sha_vendor)
    vendor=work/"combined-vendor";vendor.mkdir()
    public["merge_vendor"](vendor,codec_vendor);public["merge_vendor"](vendor,sha_vendor)
    serde_dir=work/"retained-serde-archives";serde_dir.mkdir()
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.reader_artifact,READER_ZIP))) as z:
        rows=nd.archive_rows(z,152)
        names={name+"-"+pin[0]+".crate":pin[1] for name,pin in public["SERDE_PACKAGES"].items()}
        req(len(names)==11,"different actual exact retained serde registry roster")
        for name,digest in names.items():
            data=nd.member(z,rows,"serde-archives/"+name)
            req(sha(data)==digest,"different exact retained serde package archive "+name)
            nd.write(serde_dir/name,data)
        lock=nd.member(z,rows,"ACTUAL-COMBINED-Cargo.lock",(7155,LOCK_SHA))
        req(lock==raw(crate/"Cargo.lock"),"different exact generated lock bytes from prior authenticated union")
    public["serde_custody"](SimpleNamespace(serde_archives=serde_dir),proof,vendor)
    vendor_before=nd.census(vendor);nd.freeze(vendor)
    PHASE="actual_go_free_pinned_rust_runnable_toolchain"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    rust=Path(nd.run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    cargo=Path(nd.run(proof,"cargo-path",[rustup,"which","cargo"],work,base)[0].decode().strip()).resolve(strict=True)
    nd.regular(rust,nd.TOOL["rustc"]);nd.regular(cargo,nd.TOOL["cargo"])
    tools=work/"tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    cargo_home=work/"offline-cargo";cargo_home.mkdir();tmp=work/"tmp";tmp.mkdir();target=work/"target"
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        ex=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        ex=ex.resolve(strict=True);req(ex.is_file() and os.access(ex,os.X_OK),"missing pinned build tool")
        (tools/name).symlink_to(ex)
    config='[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    nd.write(cargo_home/"config.toml",config.encode());nd.write(proof/"CARGO-OFFLINE-CONFIG.toml",config.encode())
    env={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rust),"TMPDIR":str(tmp),
         "LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true"}
    req(not shutil.which("go",path=env["PATH"]),"unexpected actual Go build PATH")
    nd.run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    nd.run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    meta_raw=nd.run(proof,"cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],crate,env)[0]
    meta=json.loads(meta_raw)
    root=[x for x in meta["packages"] if x["manifest_path"]==str(crate/"Cargo.toml")]
    req(len(root)==1 and root[0]["name"]==manifest["package"]["name"] and root[0]["version"]==manifest["package"]["version"]
        and len(root[0]["targets"])==1 and root[0]["targets"][0]["kind"]==["bin"]
        and root[0]["targets"][0]["crate_types"]==["bin"] and root[0]["targets"][0]["src_path"]==str(crate/"src/main.rs")
        and root[0]["targets"][0]["name"]==manifest["bin"][0]["name"],
        "different actual Cargo original single executable metadata target")
    local=[x for x in meta["packages"] if x["source"] is None and x is not root[0]]
    req(len(local)==1 and local[0]["name"]=="minio-minlz" and local[0]["manifest_path"]==str(minsrc/"crates/minlz/Cargo.toml"),
        "different actual local MinLZ source closure")
    solution=public["verify_union"](vendor,lock,meta)
    nd.emit(proof/"ACTUAL-OFFLINE-RUNNABLE-DEPENDENCY-SET.json",solution)
    PHASE="authenticate_exact_frozen_original_db_and_prior_native_oracle"
    scripts=repo/"scripts/verify"
    full=SimpleNamespace(**module(scripts/"capture-treedb-original597-full-readonly-native.py",NATIVE_DRIVER_SHA))
    root_driver=full.load_exact(scripts/"capture-treedb-root-record-native-baseline.py",full.ROOT_DRIVER_SHA,"retained_writer_fixture")
    native=full.load_exact(scripts/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"retained_native_receipt")
    restore=full.load_exact(scripts/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"custody_constants_only")
    collector=native.module(scripts/"capture-treedb-page-library-selection.py",restore.COLLECTOR_SHA,"retained_fixture_custody")
    checker=full.load_exact(scripts/"verify-treedb-original597-full-readonly-transcript.py",full.CHECKER_SHA,"retained_native_transcript_checker")
    db,reference,check_input=full.fixture(native,collector,root_driver,checker,a.writer_artifact,proof)
    native_kept={}
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.native_artifact,NATIVE_ZIP))) as z:
        raw_rows=nd.archive_rows(z,4428)
        for name,pin in (
            ("reader-proof/native-reference.stdout",(0,sha(b""))),
            ("reader-proof/native-reference.stderr",(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363")),
            ("expected-reference.tsv",(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")),
            ("reader-proof/process-receipt.json",(928886,"51c4d2888558075c4556232e815e27397806551aa71bf3250869d80d1ebc94ac")),("reader-proof/process.request.json",None),("reader-proof/process.status.json",None),
            ("reader-proof/process.stdout",None),("reader-proof/process.stderr",None),("FULL-READONLY-INPUT-FREEZE.json",None),
        ):
            data=nd.member(z,raw_rows,name,pin);native_kept[name]=data;nd.write(proof/"retained-native"/name,data)
    old_receipt=json.loads(native_kept["reader-proof/process-receipt.json"])
    old_request=json.loads(native_kept["reader-proof/process.request.json"])
    old_status=json.loads(native_kept["reader-proof/process.status.json"])
    old_freeze=json.loads(native_kept["FULL-READONLY-INPUT-FREEZE.json"])
    for key,name in (("process_request","reader-proof/process.request.json"),("process_status","reader-proof/process.status.json"),
        ("stdout","reader-proof/process.stdout"),("stderr","reader-proof/process.stderr"),("input_freeze","FULL-READONLY-INPUT-FREEZE.json")):
        data=native_kept[name];req(old_receipt[key]["bytes"]==len(data) and old_receipt[key]["sha256"]==sha(data),
            "different exact retained original native process receipt raw member")
    native_out=native_kept["reader-proof/native-reference.stdout"];native_err=native_kept["reader-proof/native-reference.stderr"]
    req(native_kept["expected-reference.tsv"]==reference and old_receipt["exit"]==old_status["exit"]==0
        and native_kept["reader-proof/process.stdout"]==native_out and native_kept["reader-proof/process.stderr"]==native_err
        and old_request["argv"]==[old_receipt["binary"]["path"]]
        and old_request["cwd"]==old_receipt["process_cwd"]==old_freeze["process_cwd"]
        and old_request["environment"]==old_receipt["process_environment"]
        and old_request["environment"]=={"PATH":"/usr/bin:/bin","HOME":"/home/runner/work/_temp/treedb-original597-full-readonly-native-proof-work/home",
            "TMPDIR":"/home/runner/work/_temp/treedb-original597-full-readonly-native-proof-work/tmp","LC_ALL":"C","TZ":"UTC"}
        and old_status["stdout_sha256"]==sha(native_out) and old_status["stderr_sha256"]==sha(native_err)
        and old_freeze["actual_database"]=={n:{"bytes":pin[0],"sha256":pin[1]} for n,pin in full.DB_PINS.items()}
        and old_freeze["actual_database_directories"]==full.DB_DIRS and check_input(),
        "different exact retained original native argv, immutable DB and raw streams")
    native_oracle=checker.verify(reference,native_out,native_err,0)
    nd.emit(proof/"RETAINED-NATIVE-ALL-ITEM-PROOF.json",native_oracle)
    PHASE="actual_go_free_bounded_original_runnable_build_and_detached_run_debug_release"
    rows=[]
    binname=root[0]["targets"][0]["name"]
    req(binname and binname.replace("_","").replace("-","").isalnum(),"different safe original binary target")
    projected_test_result=None
    get_mode=getattr(ctx,"projected_get",False)
    append_mode=getattr(ctx,"projected_get_append",False)
    pointer_mode=getattr(ctx,"projected_pointer_append",False)
    req(not get_mode or provider_tests is not None or (pointer_mode and getattr(ctx,"retained_get_append_provider_proof",False) is True),"current projected Get runtime requires distinct new selected value provider tests or exact unchanged retained pointer provider proof")
    if pointer_mode: req(provider_tests is None,"no unchanged prior provider test replay")
    if provider_tests is not None:
        PHASE="actual_new_projected_entry_provider_tests_on_frozen_db"
        try:
            projected_test_result=provider_tests(nd,proof,cargo,binname,crate,source,census,env,db,check_input)
            req(isinstance(projected_test_result,dict) and projected_test_result.get("schema")==("treedb-projected-get-append-provider-new-tests/v1" if append_mode else "treedb-projected-get-provider-new-tests/v1" if get_mode else "treedb-projected-entry-provider-new-tests/v1"),
                "different or missing actual explicit projected provider-test receipt")
        finally:
            req(check_input() and nd.census(crate)==census and nd.census(source)==census,
                "different immutable projected provider test inputs at common runtime boundary")
        PHASE="actual_go_free_bounded_original_runnable_build_and_detached_run_debug_release"
    try:
        for mode in ("debug","release"):
            flags=["--release"] if mode=="release" else []
            out,_=nd.run(proof,mode+"-runnable-build",[cargo,"build","--bin",binname,"--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env)
            lib=target/mode/binname;dep=target/mode/(binname+".d")
            events=[json.loads(line) for line in out.splitlines()]
            arts=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")]
            req(len(arts)==1 and arts[0]["fresh"] is False and arts[0]["executable"]==str(lib) and arts[0]["target"]==root[0]["targets"][0]
                and str(lib) in arts[0]["filenames"] and len([x for x in events if x.get("reason")=="build-finished" and x.get("success") is True])==1,
                "different actual generated executable artifact")
            dep_raw=raw(dep);nd.write(proof/(mode+"-runnable.d"),dep_raw)
            rules=[l for l in dep_raw.decode("utf-8").splitlines() if l.startswith(str(lib)+": ")]
            req(len(rules)==1,"missing unique actual runnable dependency rule")
            inputs=rules[0].split(": ",1)[1].split()
            req(inputs and len(inputs)==len(set(inputs)),"duplicate or missing actual linked Rust source prerequisites")
            actual_generated={};actual_dependency={}
            for name in inputs:
                path=Path(name)
                req(path.is_absolute() and (crate in path.parents or minsrc in path.parents or vendor in path.parents),"actual dependency outside retained owned source closure "+name)
                data=raw(path)
                if crate in path.parents:
                    rel=path.relative_to(crate).as_posix()
                    req(rel in census and nd.pin(data)==census[rel],"different actually linked generated source")
                    if path.suffix==".rs":actual_generated[rel]=nd.pin(data)
                else:actual_dependency[name]=nd.pin(data)
            expected_rust={n for n in census if n.endswith(".rs")}
            req("src/main.rs" in actual_generated and all(n in actual_generated for n in assets)
                and set(actual_generated)==expected_rust,
                "actual runtime did not link exact complete compiler-emitted Rust source roster")
            req(nd.census(crate)==census and nd.census(source)==census and nd.census(minsrc)==min_before
                and nd.census(codec_vendor)==codec_before and nd.census(sha_vendor)==sha_before and nd.census(vendor)==vendor_before,
                "different actual immutable source/dependency after runnable build")
            binary_bytes=raw(lib);binary=nd.pin(binary_bytes)
            detached=work/(mode+"-detached");detached.mkdir();exe=detached/binname
            nd.write(exe,binary_bytes);exe.chmod(0o500)
            req(set(x.name for x in detached.iterdir())=={binname} and nd.pin(raw(exe))==binary and binary_bytes.startswith(b"\x7fELF"),
                "different actual detached Rust executable")
            run_home=work/(mode+"-runtime-home");run_home.mkdir()
            run_tmp=work/(mode+"-runtime-tmp");run_tmp.mkdir()
            run_path=work/(mode+"-runtime-path");run_path.mkdir()
            run_env={"PATH":str(run_path),"HOME":str(run_home),"TMPDIR":str(run_tmp),"LC_ALL":"C","TZ":"UTC"}
            req(not shutil.which("go",path=run_env["PATH"]) and not shutil.which("cargo",path=run_env["PATH"]) and check_input(),
                "different actual isolated original runtime environment or frozen DB")
            try:actual_out,actual_err=nd.run(proof,mode+"-detached-original-reader",[exe],db,run_env,timeout=180)
            finally:
                check_input();req(nd.pin(raw(exe))==binary,"different actual executable after detached run")
            req(actual_out==native_out and actual_err==native_err,"actual generated original readonly transcript differs from exact retained native Go")
            observed=checker.verify(reference,actual_out,actual_err,0)
            req(observed==native_oracle and check_input() and nd.census(crate)==census and nd.census(source)==census
                and nd.census(minsrc)==min_before and nd.census(codec_vendor)==codec_before and nd.census(sha_vendor)==sha_before
                and nd.census(vendor)==vendor_before,"different independently checked all-item transcript or immutable inputs")
            exe.chmod(0o400);nd.write(proof/(mode+"-executable.bin"),binary_bytes)
            nd.emit(proof/(mode+"-actual-linked-runnable-source.json"),{"generated":actual_generated,"retained_dependencies":actual_dependency})
            nd.emit(proof/(mode+"-independent-all-item-transcript-proof.json"),observed)
            rows.append({"mode":mode,"executable":binary,"actual_linked_generated_rust":len(actual_generated),
                "actual_dep_info":nd.pin(dep_raw),"runtime_stdout":nd.pin(actual_out),"runtime_stderr":nd.pin(actual_err)})
    finally:
        check_input()
        req(nd.census(crate)==census and nd.census(source)==census,
            "different immutable actual emitted source after runtime proof")
    result={"status":"PASS","schema":"original-generated-archived-owned-observer-only-experiment-offline-parity/v1",
        "profiles":rows,"actual_runnable_compiled":True,"native_reexecution":False,"rust_runtime_executed":True,
        "original_runtime_parity":True,"source_startup_execution_authority":False,"runnable_entrypoint":True,
        "explicit_observer_only_runnable_experiment":True,"active_selected_startup_authority":True,
        "original_unentered_startup_executed":False,"universal_original_startup_equivalence":False,
        "actual_frozen_database_immutable":True,"new_dependency_acquisition":False,"actual_emitted_census_sha256":a.census_sha256,
        "trusted_primary_sha256":a.trusted_primary_sha256,"trusted_ownership_sha256":a.trusted_ownership_sha256,"implicit_promotion":False}
    if projected_test_result is not None:
        if append_mode:
            result["schema"]="original-generated-archived-owned-projected-methods-get-append-experiment-offline-parity/v1"
            result["actual_new_projected_get_append_provider_tests"]=projected_test_result
        elif get_mode:
            result["schema"]="original-generated-archived-owned-projected-methods-get-experiment-offline-parity/v1"
            result["actual_new_projected_get_provider_tests"]=projected_test_result
        else:
            result["schema"]="original-generated-archived-owned-projected-methods-experiment-offline-parity/v1"
            result["actual_new_projected_entry_provider_tests"]=projected_test_result
    if pointer_mode:
        result["schema"]="original-generated-archived-owned-projected-methods-pointer-append-experiment-offline-parity/v1"
        result["retained_exact_unchanged_get_append_provider_proof"]=True
        result["prior_provider_test_reexecution"]=False
    nd.emit(proof/"RESULT.json",result)

def main():
    raise SystemExit("Import-only explicit generated pointer-append runtime verifier; invoke its distinct current qualifier.")

if __name__=="__main__":main()
