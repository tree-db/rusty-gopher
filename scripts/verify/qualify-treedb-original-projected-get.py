#!/usr/bin/env python3
"""Actual original DB.Get / Tree.Get projected methods experiment.
Reuse historic exact frozen writer/native oracle and prior Has runtime and
protected source-only proof; never reexecute those workloads."""
import argparse,hashlib,json,os,stat,subprocess,sys,types,zipfile
from pathlib import Path
SOURCE_HELPER_SHA="0b01bdcaa1723ae1e2e861559b93137b9ad39c2a038078b04dd9de8cbeb02f82"
HAS_HELPER_SHA="6eb825a9c8d8ed15175325dfed780b8af10cba4e11d38d0a0f83e1b6cfcf13c5"
RUNTIME_HELPER_SHA="fa15e47954b6f56213ccc07c66da12533534615f380b81b635cd5c88814e992b"
GET_PRIMARY="go2rust-archived-owned-projected-methods-get-experiment.json"
GET_LEDGER="go2rust-archived-owned-projected-methods-get-ownership.json"
FIXTURE="testdata/typed_ir/treedb_readonly_original_projected_get/"
SOURCE_PINS_SHA="20909419f107fe4858589e15816534d49a657b50da43a3a64c44496df5421ff4"
ASSETS={
    "hand_operations":("hand_operations.rs","projected-get-hand-operations.rs",7524,"22a770a77627e465972dad0c1081af3fceb28c5d18220d7a1ad78a949d361de8"),
    "reader":("reader.rs","projected-get-reader.rs",37634,"21feb000745679441b40b4b2079f81f06248ff82f9f4f9173641a932f7138d16"),
    "vlog_read":("vlog_read.rs","projected-get-vlog-read.rs",22181,"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"),
}
def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def load_helper(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact ordinary helper path")
    raw=path.read_bytes();req(sha(raw)==digest,"different exact authenticated current helper bytes")
    m=types.ModuleType(name);m.__file__=str(path);exec(compile(raw,str(path),"exec"),m.__dict__)
    return m
# Future explicit Get qualification may authenticate both historical actual
# Has full runtime and current protected source-only equivalence. Never run
# either prior compiler, native process, emitted application or provider test.
MAINTAINED_HAS_SOURCE=(85322580,"0d451daf3a78ad0e4e8ee6ccbfb7e70fa9aa60a534780527f9028438a362fff0",921,
    "2267ff0e4f284fcda2f1da5e75fc10a49aea31eba05559c0bea6fda337ea417f",242710101)
MAINTAINED_HAS_PRIMARY="0c373eaadebbb3c862f4241c861a1720db0a7d5b1183437f51a9ba42c09b9749"
MAINTAINED_HAS_LEDGER="3e298d6692061a47394b31fecb05d69b57ed7d8222e54a6e9b96e5f59c67957f"
MAINTAINED_HAS_CENSUS="75806b5d9cb5fba0e2e21d007d9aaf7b22765382c765e1a5297d491b979e8d32"
MAINTAINED_HAS_RESULT="ba8a159c6cec5609cd152a769c350f40c2f5c5a4b1188b48c4f292b592091078"
MAINTAINED_HAS_COMPILER=(50324560,"d80d9104c518c953594e01c1eb6538c844ebc8bb7a64c55888c29476115f2ae6")
def retain_protected_actual_has_source_only(shared,runtime,ctx,has,prior,prior_census,previous_inputs,archive):
    nd=ctx.nd;proof=ctx.proof;current=proof/"RETAINED-MAIN-QUALIFIED-HAS-SOURCE-ONLY"
    crate=current/"generated-projected-methods-current-integrated"
    with shared.exact_known_archive(archive,MAINTAINED_HAS_SOURCE) as z:
        ix,rows=shared.archive_index(z,MAINTAINED_HAS_SOURCE)
        req(sum(r["bytes"] for r in rows.values())==MAINTAINED_HAS_SOURCE[4],"different exact prior protected source-only expanded bytes")
        raw=shared.member(z,ix,rows,"CURRENT-PROJECTED-PHYSICAL-CENSUS.json",MAINTAINED_HAS_CENSUS)
        census=nd.object_json(raw);prefix="generated-projected-methods-current-integrated/"
        req(len(census)==178 and sum(n.endswith(".rs") for n in census)==171
            and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census)==set(prior_census),
            "different exact prior protected source-only versus historical Has source roster")
        for name,pin in sorted(census.items()):
            raw=shared.member(z,ix,rows,prefix+name);req(shared.pin(raw)==pin,"different exact prior protected generated source file")
            nd.emit(crate/name,raw)
            if name not in (has.PRIMARY,has.LEDGER):
                req(pin==prior_census[name] and raw==nd.raw(prior/name),
                    "different actual protected source-only nonreceipt bytes versus historical runtime source")
        runtime.validate_actual_runnable_source(crate,census,MAINTAINED_HAS_PRIMARY,MAINTAINED_HAS_LEDGER,True)
        result=nd.object_json(shared.copy_member(nd,z,ix,rows,"RESULT.json",current/"RESULT.json",MAINTAINED_HAS_RESULT))
        req(result["schema"]=="treedb-current-integrated-projected-has-source-only-rejoin/v1"
            and result["status"]=="PASS_CURRENT_SOURCE_ONLY_EXACT_PRIOR_RUNTIME_SOURCE_EQUIVALENCE"
            and result["actual_current_primary"]["sha256"]==MAINTAINED_HAS_PRIMARY
            and result["actual_current_ownership"]["sha256"]==MAINTAINED_HAS_LEDGER
            and result["actual_current_census"]["sha256"]==MAINTAINED_HAS_CENSUS
            and result["actual_current_rust_files"]==171 and result["actual_retained_manual_count"]==12
            and result["actual_separate_projected_lower_count"]==1 and result["physical_nonreceipt_source_identical"] is True
            and result["prior_source_and_runtime_immutable"] is True and result["historical_original_runtime_parity_previously_verified"] is True
            and all(result[k] is False for k in ("current_native_executed","current_rust_executed","current_provider_tests_executed",
                "current_cargo_executed","host_go_list_reexecution","manifest_author_reexecution","prior_native_reexecution",
                "prior_rust_reexecution","source_startup_execution_authority","original_unentered_startup_executed","universal_original_startup_equivalence")),
            "different exact protected prior source-only result scope or false runtime authority")
        comparison=nd.object_json(shared.copy_member(nd,z,ix,rows,"ACTUAL-CURRENT-PROJECTED-PHYSICAL-SOURCE-COMPARISON.json",current/"COMPARISON.json","e65e3f2dada232ccb371ae3c3661cda285f5f353134905bf09dff05e052743a4"))
        req(comparison["all_nonreceipt_physical_source_identical"] is True and not comparison["nonreceipt_changed_physical_rows"]
            and {x["path"] for x in comparison["all_changed_physical_rows"]}=={has.PRIMARY,has.LEDGER}
            and all(row["prior"]==prior_census[row["path"]] and row["current"]==census[row["path"]] for row in comparison["all_changed_physical_rows"]),
            "different actual metadata-only receipts vs prior native-qualified Rust physical bytes")
        for name,data in previous_inputs.items():
            name_raw=shared.member(z,ix,rows,"RETAINED-ACTUAL-QUALIFIED-PROJECTED-INPUTS/"+name)
            req(name_raw==data,"different exact prior protected actual authored Has input bytes "+name)
        source_compiler=shared.member(z,ix,rows,"go2rust",MAINTAINED_HAS_COMPILER[1])
        req(len(source_compiler)==MAINTAINED_HAS_COMPILER[0] and source_compiler.startswith(b"\x7fELF")
            and result["actual_new_integrated_compiler"]["sha256"]==sha(source_compiler),"different actual prior protected compiler binary")
        nd.emit(current/"retained-unexecuted-here-go2rust",source_compiler);(current/"retained-unexecuted-here-go2rust").chmod(0o400)
        status=nd.object_json(shared.copy_member(nd,z,ix,rows,"compiler-build.status.json",current/"compiler-build.status.json","cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"))
        translation=nd.object_json(shared.copy_member(nd,z,ix,rows,"translation.status.json",current/"translation.status.json","9bf47a82848ea82f5747adff9503713e9a33fcb190f77c508502be74d168ae4b"))
        req(status["exit"]==translation["exit"]==0,"different actual previous protected compiler/translation status")
        nd.emit_json(proof/"RETAINED-MAIN-QUALIFIED-HAS-SOURCE-RAW-PINS.json",rows)
    nd.readonly(current);current_pin=nd.census(current);previous=ctx.immutable_prior
    def immutable():
        previous();req(nd.census(current)==current_pin and nd.census(crate)==census,"different immutable prior protected source-only proof")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    return crate,census

# Held pure outer metadata successor. Inputs are exact previously
# qualified Has raw metadata and separately pinned new user-owned sources.
# No old Go author, compiler, archive source discovery or native execution.
def explicit_projected_get_inputs(shared,ctx,previous,get_pins,asset_pins):
    import copy
    nd=ctx.nd;old=ctx.actual_inputs
    expected_prior={"projected-v11-adapters.json","projected-library-adapters.json","projected-startup-adapters.json",
        "projected-startup-registrations.json","projected-material-startup-adapters.json","projected-startup-disposition.json",
        "projected-observer-adapters.json","projected-methods-adapters.json","projected-hand-operations.rs","projected-reader.rs"}
    req(set(previous)==expected_prior,"different exact previous qualified Has input roster")
    combined={**old,**previous};files={}
    def obj(name):return nd.object_json(combined[name])
    def encode(value):return (json.dumps(value,ensure_ascii=False,indent=2)+"\n").encode()
    def joins(row,file,key,target):
        req(row[file]==target and row[key]==sha(combined[target]),"different exact prior input chain "+target)
    def put(name,row):
        req(name not in combined and name not in files and Path(name).name==name,"different new explicit material path")
        files[name]=encode(row)
    def link(row,file,key,target):
        req(target in files,"different fresh exact chain target")
        row[file]=target;row[key]=sha(files[target])
    def changes(old_row,new_row,fields):
        req(set(old_row)==set(new_row) and {k for k in old_row if old_row[k]!=new_row[k]}==set(fields),
            "different exact explicit successor metadata-only fields")
    req(set(asset_pins)=={"hand_operations","reader","vlog_read"},"different explicit current hand asset roster")
    for module,stage_name in (("hand_operations","projected-get-hand-operations.rs"),("reader","projected-get-reader.rs"),("vlog_read","projected-get-vlog-read.rs")):
        repo_file,pin=asset_pins[module]
        data=nd.raw(ctx.repo/repo_file)
        req(shared.pin(data)==pin and stage_name not in combined and stage_name not in files,
            "different separately pinned current handwritten provider source")
        files[stage_name]=data
    v11_old=obj("projected-v11-adapters.json");v11=copy.deepcopy(v11_old)
    adapters={r["id"]:r for r in v11["adapters"]}
    req(len(adapters)==len(v11["adapters"]) and get_pins["promote_parent_id"] in adapters,"different checked prior source ABI")
    get_old=adapters[get_pins["promote_parent_id"]]
    req(get_old["mode"]=="read_owned_observed" and get_old["result_policy"]=="observer_owned_bytes"
        and get_old["byte_inputs"]==[{"maximum":65536,"mode":"synchronous_readonly","parameter":0}],
        "different original prior Get adapter contract custody")
    modules={r["module"]:r for r in v11["hand_assets"]};old_modules={r["module"]:r for r in v11_old["hand_assets"]}
    req(len(modules)==len(old_modules)==8,"different exact old hand asset modules")
    for module,old_name,new_name in (("hand_operations","projected-hand-operations.rs","projected-get-hand-operations.rs"),
        ("reader","projected-reader.rs","projected-get-reader.rs"),("vlog_read","vlog_read.rs","projected-get-vlog-read.rs")):
        row=modules[module]
        req(row["rust_file"]==old_name and row["rust_sha256"]==sha(combined[old_name]),"different exact previous hand module bytes")
        row["rust_file"]=new_name;row["rust_sha256"]=sha(files[new_name])
        changes(old_modules[module],row,("rust_file","rust_sha256"))
    req(v11_old["resource"]["rust_file"]=="projected-hand-operations.rs"
        and v11_old["resource"]["rust_sha256"]==sha(previous["projected-hand-operations.rs"]),
        "different exact old owner hand source")
    v11["resource"]["rust_file"]="projected-get-hand-operations.rs";v11["resource"]["rust_sha256"]=sha(files["projected-get-hand-operations.rs"])
    changes(v11_old["resource"],v11["resource"],("rust_file","rust_sha256"))
    changes(v11_old,v11,("resource","hand_assets"));put("projected-get-v11-adapters.json",v11)
    lib_old=obj("projected-library-adapters.json");lib=copy.deepcopy(lib_old)
    joins(lib,"resource_manifest_file","resource_manifest_sha256","projected-v11-adapters.json")
    link(lib,"resource_manifest_file","resource_manifest_sha256","projected-get-v11-adapters.json")
    changes(lib_old,lib,("resource_manifest_file","resource_manifest_sha256"));put("projected-get-library-adapters.json",lib)
    start_old=obj("projected-startup-adapters.json");start=copy.deepcopy(start_old)
    joins(start,"source_manifest_file","source_manifest_sha256","projected-v11-adapters.json")
    link(start,"source_manifest_file","source_manifest_sha256","projected-get-v11-adapters.json")
    changes(start_old,start,("source_manifest_file","source_manifest_sha256"));put("projected-get-startup-adapters.json",start)
    reg_old=obj("projected-startup-registrations.json");reg=copy.deepcopy(reg_old)
    joins(reg,"startup_manifest_file","startup_manifest_sha256","projected-startup-adapters.json")
    link(reg,"startup_manifest_file","startup_manifest_sha256","projected-get-startup-adapters.json")
    changes(reg_old,reg,("startup_manifest_file","startup_manifest_sha256"));put("projected-get-startup-registrations.json",reg)
    mat_old=obj("projected-material-startup-adapters.json");mat=copy.deepcopy(mat_old)
    joins(mat,"library_manifest_file","library_manifest_sha256","projected-library-adapters.json")
    joins(mat,"registration_manifest_file","registration_manifest_sha256","projected-startup-registrations.json")
    link(mat,"library_manifest_file","library_manifest_sha256","projected-get-library-adapters.json")
    link(mat,"registration_manifest_file","registration_manifest_sha256","projected-get-startup-registrations.json")
    changes(mat_old,mat,("library_manifest_file","library_manifest_sha256","registration_manifest_file","registration_manifest_sha256"))
    put("projected-get-material-startup-adapters.json",mat)
    disp_old=obj("projected-startup-disposition.json");disp=copy.deepcopy(disp_old)
    req(disp["combined_input_sha256"]==sha(previous["projected-material-startup-adapters.json"])
        and len(disp["original_root_dispositions"])==392 and len(disp["opaque_owner_dispositions"])==114,
        "different exact previous active original startup custody")
    disp["combined_input_sha256"]=sha(files["projected-get-material-startup-adapters.json"])
    changes(disp_old,disp,("combined_input_sha256",));put("projected-get-startup-disposition.json",disp)
    obs_old=obj("projected-observer-adapters.json");obs=copy.deepcopy(obs_old)
    joins(obs,"material_manifest_file","material_manifest_sha256","projected-material-startup-adapters.json")
    joins(obs,"startup_disposition_file","startup_disposition_sha256","projected-startup-disposition.json")
    link(obs,"material_manifest_file","material_manifest_sha256","projected-get-material-startup-adapters.json")
    link(obs,"startup_disposition_file","startup_disposition_sha256","projected-get-startup-disposition.json")
    changes(obs_old,obs,("material_manifest_file","material_manifest_sha256","startup_disposition_file","startup_disposition_sha256"))
    put("projected-get-observer-adapters.json",obs)
    has_old=obj("projected-methods-adapters.json");has=copy.deepcopy(has_old)
    joins(has,"observer_manifest_file","observer_manifest_sha256","projected-observer-adapters.json")
    link(has,"observer_manifest_file","observer_manifest_sha256","projected-get-observer-adapters.json")
    has["hand_provider"]["rust_file"]="projected-get-hand-operations.rs"
    has["hand_provider"]["rust_sha256"]=sha(files["projected-get-hand-operations.rs"])
    changes(has_old["hand_provider"],has["hand_provider"],("rust_file","rust_sha256"))
    changes(has_old,has,("observer_manifest_file","observer_manifest_sha256","hand_provider"))
    put("projected-get-has-methods-adapters.json",has)
    outer=copy.deepcopy(get_pins)
    req(outer["schema"]=="go2rust-archived-owned-projected-methods-get-experiment/v1"
        and outer["source_policy"]=="bounded-readonly-checked-owner-bytes-nil-append/v1"
        and outer["capacity_policy"]=="checked-stock-default-nil-byte-spread-capacity/v1"
        and outer["value_maximum"]==65536 and outer["hand_provider"]=={"module":"hand_operations",
            "function":"lookup_entry_bytes","result_enum":"EntryBytesLookup","rust_file":"projected-get-hand-operations.rs",
            "rust_sha256":sha(files["projected-get-hand-operations.rs"]),"maximum":65536}
        and "has_manifest_file" not in outer and "has_manifest_sha256" not in outer,
        "different exact distinct explicit source Get promotion and nil-only provider descriptor")
    link(outer,"has_manifest_file","has_manifest_sha256","projected-get-has-methods-adapters.json")
    put("projected-get-methods-adapters.json",outer)
    req(len(files)==12,"different complete fresh distinct Get metadata and hand assets")
    shared.stage_additional_explicit_inputs(ctx,files)
    # Physical join the complete new chain. No stale old V11 through registration.
    staged={**old,**files}
    def physical(name):
        req(name in staged and Path(name).name==name,"different physical current nested input leaf")
        path=ctx.stage/name
        req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode) and nd.raw(path)==staged[name],
            "different exact physical current nested input bytes")
        return staged[name]
    def joined(row,file,key):
        name=row[file];data=physical(name)
        req(sha(data)==row[key],"different physical current nested input digest")
        return name,nd.object_json(data)
    get=nd.object_json(physical("projected-get-methods-adapters.json"))
    hn,has=joined(get,"has_manifest_file","has_manifest_sha256")
    on,obs=joined(has,"observer_manifest_file","observer_manifest_sha256")
    mn,mat=joined(obs,"material_manifest_file","material_manifest_sha256")
    dn,disp=joined(obs,"startup_disposition_file","startup_disposition_sha256")
    ln,lib=joined(mat,"library_manifest_file","library_manifest_sha256")
    rn,reg=joined(mat,"registration_manifest_file","registration_manifest_sha256")
    sn,start=joined(reg,"startup_manifest_file","startup_manifest_sha256")
    v11n,v11=joined(lib,"resource_manifest_file","resource_manifest_sha256")
    v11n2,resource=joined(start,"source_manifest_file","source_manifest_sha256")
    req(v11n==v11n2=="projected-get-v11-adapters.json" and v11==resource
        and len({hn,on,mn,dn,ln,rn,sn,v11n})==8
        and disp["combined_input_sha256"]==sha(physical(mn))
        and disp["stock_source_snapshot_sha256"]==mat["opaque_source_snapshot_sha256"]
        and sha(physical(mat["opaque_source_snapshot_file"]))==mat["opaque_source_snapshot_sha256"]
        and sha(physical(lib["cargo_library_manifest_file"]))==lib["cargo_library_manifest_sha256"],
        "different exact common physical current Get V11 and all source chain joins")
    for row in v11["hand_assets"]+obs["startup_hand_modules"]+[r["hand"] for r in start["startup_adapters"]]+[v11["resource"],has["hand_provider"],get["hand_provider"]]:
        req(sha(physical(row["rust_file"]))==row["rust_sha256"],"different checked current user hand source hash")
    cargo=v11["cargo"];profile=disp["language_runtime_bootstrap_profile"]
    req(sha(physical(cargo["manifest_file"]))==cargo["manifest_sha256"] and sha(physical(cargo["lock_file"]))==cargo["lock_sha256"]
        and sha(physical(profile["native_reference_result_file"]))==profile["native_reference_result_sha256"]
        and sha(physical(profile["native_reference_process_receipt_file"]))==profile["native_reference_process_receipt_sha256"],
        "different exact original Cargo and historical native profile custody")
    req(get["hand_provider"]["rust_file"]==has["hand_provider"]["rust_file"]==v11["resource"]["rust_file"],
        "different exact shared projected hand source module")
    nd.emit_json(ctx.proof/"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-INPUTS.json",{
        "prior_actual_qualified_has_inputs":{k:shared.pin(v) for k,v in sorted(previous.items())},
        "actual_current_get_inputs":{k:shared.pin(v) for k,v in sorted(files.items())},
        "exact_current_physical_v11_joint":v11n,"all_nested_physical_source_and_manifest_joins":True,
        "prior_author_reexecution":False,"host_go_list_reexecution":False,"original_selected_source_changed":False})
    return ctx.stage/"projected-get-methods-adapters.json"

def qualify_projected_get_provider_tests(nd,proof,cargo,binname,crate,source,census,env,db,check_input):
    """New Get provider scopes only; prior Has/native/observer workload not replayed."""
    import re
    reference_path=proof/"retained-native/expected-reference.tsv"
    req(reference_path.resolve(strict=True)==reference_path and stat.S_ISREG(reference_path.lstat().st_mode)
        and reference_path.stat().st_size==316975,"different exact ordinary retained writer reference location")
    ref=reference_path.read_bytes()
    req(len(ref)==316975 and sha(ref)=="7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd",
        "different exact independently retained writer reference raw bytes")
    lines=ref.split(b"\n")
    req(len(lines)==599 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597" and lines[-1]==b"",
        "different complete original writer reference envelope")
    live={}
    for line in lines[1:-1]:
        key,value,non_nil=line.split(b"\t")
        req(non_nil==b"0" and key not in live,"different canonical live writer row")
        live[key.decode("ascii")]=bytes.fromhex(value.decode("ascii"))
    req(len(live)==597,"different actual original live reference roster")
    names=(
        ("selected-group-value-bound","vlog_read::grouped_read_tests::selected_value_budget_is_distinct_from_group_decode_budget",False),
        ("selected-single-value-bound","vlog_read::grouped_read_tests::selected_single_value_budget_precedes_payload_read",False),
        ("physical-selected-value-read-trace","reader::public_reader_tests::actual_entry_bytes_lookup_reads_only_selected_leaf_and_live_pointer",True),
    )
    req("RG_PROJECTED_GET_FIXTURE_DB" not in env and "RG_PROJECTED_HAS_FIXTURE_DB" not in env,
        "unexpected fixture environment input before selected provider test")
    tests=[];observations=[]
    for label,test,physical in names:
        req(check_input() and nd.census(crate)==census and nd.census(source)==census,"different exact immutable current input")
        test_env=dict(env);flags=[]
        if physical:test_env["RG_PROJECTED_GET_FIXTURE_DB"]=str(db);flags=["--ignored"]
        argv=[cargo,"test","--bin",binname,"--offline","--locked","--",test,"--exact","--test-threads=1","--nocapture",*flags]
        try:stdout,stderr=nd.run(proof,label,argv,crate,test_env,timeout=600)
        finally:req(check_input() and nd.census(crate)==census and nd.census(source)==census,"different actual immutable source/database after selected unit")
        req(stdout.count(b"running 1 test")==1 and stdout.count(b"test result: ok. 1 passed; 0 failed;")==1,
            "different actual exact named new provider unit execution")
        found=re.findall(rb"lookup_bytes checksum=(true|false) key_hex=([0-9a-f]*) kind=(empty|inline|pointer) flags=(\d+) revision=(\d+) row=(\d+) page=(\d+) len=(\d+) sha256=([0-9a-f]{64}) reads=([12])(?:\r?\n)",stdout)
        missing=re.findall(rb"lookup_bytes_missing checksum=(true|false) key_hex=([0-9a-f]*) reads=1 page=(\d+)(?:\r?\n)",stdout)
        rejected=re.findall(rb"lookup_budget checksum=(true|false) key_hex=([0-9a-f]*) kind=(inline|pointer) selected_max=1 reads=([12])(?:\r?\n)",stdout)
        if not physical:
            req(not found and not missing and not rejected,"neutral budget unit must not claim a real stored database observation")
        else:
            expected_live={x.hex() for x in (b"alpha/0000",b"alpha/0001",b"alpha/0002",b"alpha/0003")}
            expected_miss={x.hex() for x in (b"alpha/0005",b"alpha/9999",b"",b"beta/0042")}
            req(len(found)==len(missing)==8 and len(set((x[0],x[1]) for x in found))==8 and len(set((x[0],x[1]) for x in missing))==8,
                "different actual selected physical live and missing observation census")
            identity=lambda x: tuple(x[1:])
            req(sorted(identity(x) for x in found if x[0]==b"false")==sorted(identity(x) for x in found if x[0]==b"true")
                and sorted(identity(x) for x in missing if x[0]==b"false")==sorted(identity(x) for x in missing if x[0]==b"true")
                and sorted(identity(x) for x in rejected if x[0]==b"false")==sorted(identity(x) for x in rejected if x[0]==b"true"),
                "different actual physical row/revision/page/source and provider trace across checksum profiles")
            for profile in (b"false",b"true"):
                rows=[x for x in found if x[0]==profile];miss=[x for x in missing if x[0]==profile];narrow=[x for x in rejected if x[0]==profile]
                req({x[1].decode() for x in rows}==expected_live and {x[1].decode() for x in miss}==expected_miss
                    and {x[2] for x in rows}=={b"empty",b"inline",b"pointer"} and {x[2] for x in narrow}=={b"inline",b"pointer"},
                    "different exact actual live/miss/empty/pointer/inline or oversmall selected budget roles")
                for _,key,kind,flags,revision,row,page,length,digest,reads in rows:
                    key=key.decode();value=live[key];n=int(length)
                    req(n==len(value) and digest.decode()==sha(value) and int(reads)==(2 if kind==b"pointer" else 1)
                        and (int(flags)&3)==(1 if kind==b"pointer" else 0)
                        and (n==0 if kind==b"empty" else n>0),
                        "different actual raw selected value vs independently retained writer bytes or read count")
                    observations.append({"checksum":profile.decode(),"key_hex":key,"actual_kind":kind.decode(),
                        "flags":int(flags),"revision":int(revision),"row":int(row),"page":int(page),"length":n,
                        "sha256":digest.decode(),"actual_record_requests":int(reads)})
                req(all(x[1].decode() not in live for x in miss)
                    and len({x[1] for x in narrow})==len(narrow)
                    and all(x[1].decode() in expected_live and len(live[x[1].decode()])>1
                        and any(x[1]==found_row[1] and x[2]==found_row[2] for found_row in rows)
                        and int(x[3])==(2 if x[2]==b"pointer" else 1) for x in narrow),
                    "different actual physical miss or over-budget row")
        tests.append({"test":test,"test_label":label,"physical_database":physical,
            "stdout_bytes":len(stdout),"stdout_sha256":sha(stdout),"stderr_bytes":len(stderr),"stderr_sha256":sha(stderr),
            "actual_found_lookup_count":len(found),"actual_missing_lookup_count":len(missing),
            "actual_too_small_budget_refusal_count":len(rejected),"actual_one_unit_passed":True})
    result={"schema":"treedb-projected-get-provider-new-tests/v1","actual_tests":tests,
        "actual_full_raw_selected_value_digests_match_independent_retained_writer":True,
        "actual_selected_value_observations":observations,"actual_selected_leaf_request_one_inline_empty_and_miss":True,
        "actual_selected_value_pointer_record_request_one_additional_only_for_pointer":True,
        "actual_retired_and_zero_budget_no_record_request":True,"actual_new_raw_value_budget_controls":True,
        "actual_no_prior_has_provider_unit_reexecution":True,"stored_tombstone_on_this_user_root_claimed":False,
        "prior_native_or_rust_application_reexecution":False,"expected_values_or_transcript_supplied_to_tests":False,
        "database_and_emitted_source_immutable":True}
    nd.write(proof/"ACTUAL-NEW-PROJECTED-GET-PROVIDER-TESTS.json",(json.dumps(result,sort_keys=True,indent=2)+"\n").encode())
    return result

NEUTRAL_GET_ACTUAL=(4379573,"e063aedb1efc34c6edf8b68ac9de62a4e608041f7a242a78b34792db1edb32c1",93,
    "f5d8a13dc3a36dbb11882473119c2301037458f0bee7b7a722c105bcc6e886f1",11693336)
NEUTRAL_GET_RESULT="c9855add59988b5abb07863eb62264380bf823a8eb715ea98e9e453c821c3430"
NEUTRAL_GET_RECEIPT="0d9dc878b7e2372c3447cadf7f46f6137554e50f630c092e7d6036e9a2958536"
NEUTRAL_GET_NATIVE=(1858409,"17da0ede5e12c7a217ac525860d1b572db29ba3b09b08b8fa020eb570f6d5d60")
NEUTRAL_GET_ELFS={"debug":(6142512,"b626327118c671c8c25a4a2bb40a3c0096c3c4c51d6fff2ca88c2551eb6769e1"),
    "release":(582656,"ac5a2b62de929f728d4432af58557af78010564a4971c133cc86ad446d6c3aa6")}
def retain_neutral_get_actual(shared,ctx,archive):
    nd=ctx.nd;proof=ctx.proof;retained=proof/"RETAINED-QUALIFIED-ACTUAL-NEUTRAL-GET"
    with shared.exact_known_archive(archive,NEUTRAL_GET_ACTUAL) as z:
        ix,rows=shared.archive_index(z,NEUTRAL_GET_ACTUAL)
        req(sum(r["bytes"] for r in rows.values())==NEUTRAL_GET_ACTUAL[4],"different exact actual prior neutral Get raw expanded size")
        result=nd.object_json(shared.copy_member(nd,z,ix,rows,"RESULT.json",retained/"RESULT.json",NEUTRAL_GET_RESULT))
        req(result["schema"]=="treedb-neutral-projected-get-actual-component-qualification/v1" and result["status"]=="PASS"
            and result["actual_native_new_run_count"]==1 and result["actual_generated_owner_child_methods"]==2
            and result["explicit_hand_construction_retirement_lower_and_driver"] is True
            and all(result[k] is False for k in ("prior_native_or_rust_reexecution","expected_transcript_input","generated_original_main",
                "original_unentered_effects_executed","universal_equivalence","original_treedb_storage_claim")),
            "different actual prior neutral Get bounded qualification scope")
        for name,size,digest in (
            ("actual-compiler-projected-emission.status.json",279,"a3a0e855f68d063d53acb8e44e5490294ed04364046c013e3c7c73d30924b65e"),
            ("debug-build.status.json",280,"69d0e9e3d1d9561035faa82ead61b7f782977b83409a0ef3833286b435c14768"),
            ("debug-generated-run.status.json",280,"efa1e3b4ec4fde91d4e06a575eec397cb362e0ef38e5654d75ae5f31a13396e5"),
            ("native-build.status.json",276,"538ffb59cdebab9661160980fea96b98b75d590cbd2beb5e7c928038ddc0c8f8"),
            ("native-run.status.json",278,"bf176c35e4c1090da9c1b462c14ba1d7f085649fe6622e0ec40777fb07d829e4"),
            ("release-build.status.json",280,"e773c42e75fed6913c2bd20fe5c4cc08c1e0b0f727b9a1159ca8ef36703def70"),
            ("release-generated-run.status.json",279,"43d49aed5cabe9a7a4d81321d1ee50dabd2acd044bdd46a5d3556af76faffa80"),
        ):
            raw=shared.copy_member(nd,z,ix,rows,name,retained/name,digest)
            req(len(raw)==size and nd.object_json(raw)["exit"]==0,"different exact prior neutral actual successful process status")
        census=nd.object_json(shared.copy_member(nd,z,ix,rows,"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",retained/"CENSUS.json","521122ae223609238e76f6b785b02d73632e5e85e9544edb12daf03e73d1adf9"))
        req(census==result["actual_component_census"] and len(census)==25 and sum(n.endswith(".rs") for n in census)==20,
            "different actual prior neutral Get source-only physical census")
        prefix="actual-generated-neutral-component/"
        req({n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census),"different actual prior neutral Get complete source path roster")
        for name,pin in sorted(census.items()):
            data=shared.member(z,ix,rows,prefix+name);req(shared.pin(data)==pin,"different exact prior neutral source file")
            nd.emit(retained/"source"/name,data)
        receipt=nd.object_json(nd.raw(retained/"source/go2rust-projected-get-neutral-emission.json",15243,NEUTRAL_GET_RECEIPT))
        req(receipt["explicit_same_generated_nil_only_adapter_observation"] is True
            and receipt["actual_checked_pinned_nil_spread_capacity_source"]["CapacityAuthority"] is False
            and receipt["actual_checked_pinned_nil_spread_capacity_source"]["Maximum"]==65536,
            "different actual prior neutral source-derived nil-only capacity observation scope")
        native=shared.member(z,ix,rows,"neutral-native",NEUTRAL_GET_NATIVE[1])
        req(len(native)==NEUTRAL_GET_NATIVE[0] and native.startswith(b"\x7fELF"),"different prior actual neutral native ELF")
        nd.emit(retained/"native-elf",native);(retained/"native-elf").chmod(0o400)
        native_out=shared.member(z,ix,rows,"native-run.stdout",sha(b""))
        native_err=shared.member(z,ix,rows,"native-run.stderr","d4ce9ee082823be3a2980ea662da0cc827d8484fd9369e14ee30c4add782017d")
        req(not native_out and len(native_err)==298379,"different actual raw prior neutral native stream")
        nd.emit(retained/"native.stdout",native_out);nd.emit(retained/"native.stderr",native_err)
        for mode,row in zip(("debug","release"),result["profiles"],strict=True):
            size,digest=NEUTRAL_GET_ELFS[mode];binary=shared.member(z,ix,rows,mode+"-generated-elf",digest)
            req(len(binary)==size and binary.startswith(b"\x7fELF") and row["mode"]==mode and row["binary"]==shared.pin(binary)
                and row["actual_linked_rust_source_count"]==20 and row["observed"]["actual_rows"]==59
                and len(row["observed"]["actual_intermediate_nil_spread_headers"])==19
                and row["actual_generated_owner_guard_and_lower_call_audit_pass"] is True
                and shared.member(z,ix,rows,mode+"-generated-run.stdout")==native_out
                and shared.member(z,ix,rows,mode+"-generated-run.stderr")==native_err,
                "different exact prior actual neutral Get D/R raw transcript or intermediate header coverage")
            nd.emit(retained/(mode+"-elf"),binary);(retained/(mode+"-elf")).chmod(0o400)
        nd.emit_json(proof/"RETAINED-QUALIFIED-NEUTRAL-GET-RAW-PINS.json",rows)
    archive_raw=nd.raw(archive,NEUTRAL_GET_ACTUAL[0],NEUTRAL_GET_ACTUAL[1])
    nd.emit(retained/"actual-neutral-get-proof.zip",archive_raw)
    nd.readonly(retained);before=nd.census(retained);previous=ctx.immutable_prior
    def immutable():
        previous();req(nd.census(retained)==before,"different exact retained previous actual neutral Get source and native/runtime proof")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()

# Retain the measured actual prior compiler/source refusal. The prior
# executable and diagnosis are evidence only. The changed compiler is
# freshly built and only its new translation is entered.
PRIOR_GET_REFUSAL=(92567340,"90aedb153cb8b1632a314c919b0b8c3809ecee55f5636bb21d2f9bc9159cf928",961,
    "370a4ed185c2aa88471d63922474a65a8ffea7ea128eae603c31b19c4c3d0c4a",284281998)
def retain_actual_prior_get_refusal(shared,ctx,archive):
    nd=ctx.nd;proof=ctx.proof;retained=proof/"RETAINED-PRIOR-ACTUAL-PROJECTED-GET-SOURCE-REFUSAL"
    with shared.exact_known_archive(archive,PRIOR_GET_REFUSAL) as z:
        ix,rows=shared.archive_index(z,PRIOR_GET_REFUSAL)
        req(sum(r["bytes"] for r in rows.values())==PRIOR_GET_REFUSAL[4],"different exact actual prior Get source-refusal expanded size")
        req(not any(n.startswith("generated-projected-methods-get/") for n in ix),"unexpected prior generated Get output")
        specs=(
            ("compiler-build.status.json",190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"),
            ("translation.request.json",2060,"21e564ec178a9f62e5ff70f822ce34c15d2d5cee275856aed172aa6298fe70ff"),
            ("translation.status.json",220,"ed4ef0feea00222afaa9f6c4768e44efadff59f547dae25b9c68af8fd8774b39"),
            ("translation.stderr",5911845,"79f645cba74203505ef58c24ee396f2f15a83206628a43168d3b6fc53454b971"),
            ("translation.stdout",0,sha(b"")),
            ("STOP.json",201,"dbdd7f4c3567a2b7c1f39dd0aa39b15e15b15f7ec98c667b0b0c2b9daf1015af"),
            ("ACTUAL-NEW-EXPLICIT-PROJECTED-GET-INPUTS.json",3726,"7f30e29511d937f2ee3fbb3ebd2b425042d4448e37e4026cf1b8b5d69b66f467"),
        )
        for name,size,digest in specs:
            raw=shared.copy_member(nd,z,ix,rows,name,retained/name,digest)
            req(len(raw)==size,"different exact prior Get raw source refusal member size")
        compiler=shared.member(z,ix,rows,"go2rust","0649b8a914e68decc514f6731c74bced01525a3177f2e09e2ad85549cc72c8b0")
        req(len(compiler)==51139542 and compiler.startswith(b"\x7fELF"),"different actual prior source-refused compiler ELF")
        req(nd.object_json(nd.raw(retained/"compiler-build.status.json"))["exit"]==0
            and nd.object_json(nd.raw(retained/"translation.status.json"))["exit"]==2
            and nd.object_json(nd.raw(retained/"STOP.json"))=={
                "phase":"actual_new_original_projected_methods_get_translation",
                "reason":"actual new projected Get translation refused; exact raw status and stderr retained",
                "translation_launched":True}
            and b"unproved actual owned-byte source observer: unique actual generated source frame" in nd.raw(retained/"translation.stderr"),
            "different exact measured prior Get source-frame refusal")
        req(nd.raw(retained/"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-INPUTS.json")==nd.raw(proof/"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-INPUTS.json"),
            "unexpected current authored Get input change against actual prior source-refusal custody")
        nd.emit_json(retained/"ACTUAL-PRIOR-RAW-CENSUS.json",rows)
    nd.emit(retained/"actual-prior-get-source-refusal.zip",nd.raw(archive,PRIOR_GET_REFUSAL[0],PRIOR_GET_REFUSAL[1]))
    nd.readonly(retained);before=nd.census(retained);previous=ctx.immutable_prior
    def immutable():
        previous();req(nd.census(retained)==before,"different immutable measured prior Get compiler/source refusal custody")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()

def qualify_source(a,shared,has,runtime):
    ctx=shared.prepare_retained_observer_inputs(a)
    nd=ctx.nd;proof=ctx.proof
    shared.PHASE="retain_prior_actual_has_source_runtime_and_current_protected_source_only"
    prior,prior_census,census_raw,previous=has.restore_actual_projected_source(shared,runtime,ctx,a.projected_source_artifact)
    has.retain_qualified_projected_runtime(shared,ctx,prior,prior_census,census_raw,a.projected_runtime_artifact)
    current,current_census=retain_protected_actual_has_source_only(shared,runtime,ctx,has,prior,prior_census,previous,a.maintained_has_source_artifact)
    retain_neutral_get_actual(shared,ctx,a.neutral_get_artifact)
    shared.PHASE="exact_new_get_input_chain_without_old_author"
    pins_raw=nd.raw(ctx.repo/(FIXTURE+"projection-source-pins.json"),5290,SOURCE_PINS_SHA);pins=nd.object_json(pins_raw)
    assets={m:(FIXTURE+name,{"bytes":size,"sha256":digest}) for m,(name,stage,size,digest) in ASSETS.items()}
    outer=explicit_projected_get_inputs(shared,ctx,previous,pins,assets)
    shared.PHASE="retain_exact_prior_actual_get_source_refusal_without_execution"
    retain_actual_prior_get_refusal(shared,ctx,a.prior_get_refusal_artifact)
    compiler,compiler_pin=shared.build_fresh_integrated_compiler(ctx)
    output=proof/"generated-projected-methods-get"
    result=shared.run_fresh_integrated_translation(ctx,compiler,outer,output,"actual_new_original_projected_methods_get_translation")
    if result.returncode!=0:
        req(not os.path.lexists(output),"refused current actual projected Get compiler output must not emit source")
        raise ValueError("actual new projected Get translation refused; exact raw status and stderr retained")
    req(not result.stderr and output.is_dir() and output.resolve(strict=True)==output and compiler_pin==nd.record(compiler)
        and nd.effective(proof,"go-env-after",ctx.go,ctx.root,ctx.env)==ctx.profile,"different actual new projected Get source emission")
    shared.PHASE="validate_fresh_projected_get_source_complete_ownership"
    census=nd.census(output);primary_raw=nd.raw(output/GET_PRIMARY);ledger_raw=nd.raw(output/GET_LEDGER)
    hand_pins={name:digest for name,stage,size,digest in ASSETS.values()}
    runtime.validate_actual_runnable_source(output,census,sha(primary_raw),sha(ledger_raw),True,True,hand_pins)
    primary=nd.object_json(primary_raw);ledger=nd.object_json(ledger_raw)
    req(primary["request_sha256"]==sha(nd.raw(ctx.stage/"projected-get-observer-adapters.json"))
        and primary["projected_outer_request_sha256"]==sha(nd.raw(ctx.stage/"projected-get-has-methods-adapters.json"))
        and primary["projected_get_outer_request_sha256"]==sha(nd.raw(outer))
        and ledger["compiler_sha256"]==compiler_pin["sha256"] and shared.REGEN not in census,
        "different current exact Get explicit nested source request or actual compiler identity")
    parent=pins["promote_parent_id"];child=pins["generated_method"]["id"];lower=pins["lower_method"]["id"]
    plan=ledger["projected_get"]
    req(plan["promoted_original_parent_declaration"]==parent and plan["original_generated_projected_child_declaration"]==child
        and plan["explicit_nil_only_lower_hand_descriptor"]["declaration"]==lower
        and ledger["projected_get_lower"]["source"]["id"]==lower,"different exact explicit current projected Get source declarations")
    old=nd.object_json(nd.raw(current/has.LEDGER))
    stable=lambda row:(row["source"],row["stable_checked_contract"],row["stable_hand_state_access"])
    old_manual={r["source"]["id"]:r for r in old["manual_declarations"]}
    manual={r["source"]["id"]:r for r in ledger["manual_declarations"]}
    req(len(old_manual)==12 and len(manual)==11 and set(manual)==set(old_manual)-{parent}
        and parent in old_manual and ledger["prior_get_manual_contract_custody_only"]==old_manual[parent]["stable_checked_contract"]
        and all(stable(row)==stable(old_manual[ident]) for ident,row in manual.items()),
        "different exact retained eleven original manual source and ABI identities or promoted Get parent custody")
    old_generated={r["source"]["id"]:r for r in old["generated_declarations"]}
    generated={r["source"]["id"]:r for r in ledger["generated_declarations"]}
    req(set(old_generated).issubset(generated) and set(generated)-set(old_generated)=={parent,child}
        and all(generated[ident]["source"]==row["source"] and generated[ident].get("stable_selected_generated_contract")==row.get("stable_selected_generated_contract")
            for ident,row in old_generated.items()),"different exact old generated source identity roster plus newly generated actual Get owner/child")
    req(ledger["projected_lower"]["source"]==old["projected_lower"]["source"]
        and ledger["projected_lower"]["actual_checked_projected_hand_descriptor"]==old["projected_lower"]["actual_checked_projected_hand_descriptor"]
        and ledger["prior_manual_contract_custody_only"]==old["prior_manual_contract_custody_only"],
        "different prior exact original Has lower source and checked hand contract or old prior promoted parent custody")
    old_assets={r["rust_path"]:r for r in old["user_owned_assets"]};current_assets={r["rust_path"]:r for r in ledger["user_owned_assets"]}
    changed={"src/hand_operations.rs","src/reader.rs","src/vlog_read.rs"}
    req(len(old_assets)==len(current_assets)==10 and set(old_assets)==set(current_assets)
        and {path for path,row in current_assets.items() if row!=old_assets[path]}==changed,"different exact three explicit new projected Get user hand assets")
    for module,(name,stage,size,digest) in ASSETS.items():
        path="src/"+name
        req(census[path]=={"bytes":size,"sha256":digest} and nd.raw(output/path)==nd.raw(ctx.stage/stage),
            "different actual new projected Get hand source materialization")
    req(b"fn get(db:" not in nd.raw(output/"src/hand_operations.rs") and b"fn get(&self,key:" not in nd.raw(output/"src/reader.rs")
        and b"fn find(&self,key:" not in nd.raw(output/"src/reader.rs"),"old manual Get convenience body unexpectedly present")
    for path in set(current_assets)-changed:
        req(census[path]==current_census[path] and nd.raw(output/path)==nd.raw(current/path),
            "different unchanged actual old hand/startup physical source asset")
    old_sources={(row["package"],row["go_file"]):row["go_sha256"] for row in old["actual_source_files"]}
    sources={(row["package"],row["go_file"]):row["go_sha256"] for row in ledger["actual_source_files"]}
    req(sources==old_sources and ledger["actual_archive_pin_sha256"]==old["actual_archive_pin_sha256"]
        and ledger["actual_archive_native_input_sha256"]==old["actual_archive_native_input_sha256"]
        and ledger["stable_original_startup_adapter_contracts"]==old["stable_original_startup_adapter_contracts"]
        and ledger["cargo_manifest_sha256"]==old["cargo_manifest_sha256"] and ledger["cargo_lock_sha256"]==old["cargo_lock_sha256"],
        "different same prior original archive native/source and stable startup adapter/Cargo identity")
    ctx.immutable_prior();ctx.check_source()
    nd.emit_json(proof/"GENERATED-PROJECTED-METHODS-GET-PHYSICAL-CENSUS.json",census)
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original-projected-methods-get-source-qualification/v1",
        "status":"PROJECTED_METHODS_GET_SOURCE_EMITTED_NOT_EXECUTED","actual_generated_original_parent":parent,
        "actual_generated_original_child":child,"actual_projected_nil_only_lower_hand":lower,
        "actual_retained_manual_count":11,"actual_previous_manual_count":12,"actual_separate_projected_lower_count":2,
        "actual_total_hand_logical_boundaries":13,"actual_deliberately_changed_hand_assets":sorted(changed),
        "actual_new_integrated_compiler":compiler_pin,"actual_generated_census":nd.record(proof/"GENERATED-PROJECTED-METHODS-GET-PHYSICAL-CENSUS.json"),
        "actual_primary_receipt":nd.record(output/GET_PRIMARY),"actual_ownership_ledger":nd.record(output/GET_LEDGER),
        "actual_prior_protected_has_primary_sha256":MAINTAINED_HAS_PRIMARY,"actual_prior_protected_has_ownership_sha256":MAINTAINED_HAS_LEDGER,
        "actual_prior_source_and_runtime_immutable":True,"actual_prior_neutral_get_proof_retained":True,"runnable_entrypoint":True,"rust_emitted":True,
        "source_startup_execution_authority":False,"original_unentered_startup_executed":False,"universal_original_startup_equivalence":False,
        "original_runtime_parity":False,"rust_runtime_executed":False,"native_reexecution":False,"prior_rust_reexecution":False,
        "host_go_list_reexecution":False,"manifest_author_reexecution":False})

    return ctx,output,census

def main():
    bootstrap=argparse.ArgumentParser(add_help=False)
    bootstrap.add_argument("mode",choices=("source","runtime"));bootstrap.add_argument("--repository",type=Path,required=True)
    initial,_=bootstrap.parse_known_args();repo=initial.repository.resolve(strict=True);tools=repo/"scripts/verify"
    shared=load_helper(tools/"qualify-treedb-original-observer-maintained.py",SOURCE_HELPER_SHA,"retained_source_only")
    has=load_helper(tools/"qualify-treedb-original-projected-has-maintained.py",HAS_HELPER_SHA,"retained_has_source_and_runtime_custody")
    runtime=load_helper(tools/"verify-treedb-original-projected-get-rust.py",RUNTIME_HELPER_SHA,"retained_runtime_shared")
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument("mode",choices=("source","runtime"))
    if initial.mode=="source":
        shared.add_retained_observer_source_arguments(parser)
        for name in ("projected-source-artifact","projected-runtime-artifact","maintained-has-source-artifact","neutral-get-artifact","prior-get-refusal-artifact"):
            parser.add_argument("--"+name,type=Path,required=True)
    else:runtime.add_frozen_runtime_arguments(parser)
    a=parser.parse_args()
    try:
        if a.mode=="source":qualify_source(a,shared,has,runtime)
        else:
            ctx=runtime.prepare_frozen_runtime_inputs(a)
            hand_pins={name:digest for name,stage,size,digest in ASSETS.values()}
            runtime.authenticate_observer_only_runtime_inputs(ctx,True,True,hand_pins)
            runtime.run_prepared_frozen_observer_runtime(ctx,provider_tests=qualify_projected_get_provider_tests)
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        m=shared if a.mode=="source" else runtime
        if m.PROOF is not None:
            (m.PROOF/"STOP.json").write_text(json.dumps({"phase":m.PHASE,"reason":str(e),"translation_launched":getattr(m,"LAUNCHED",False)},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
if __name__=="__main__":main()
