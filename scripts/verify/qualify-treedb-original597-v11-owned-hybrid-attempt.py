#!/usr/bin/env python3
"""Resume only a genuinely emitted private original library from exact retained raw evidence.
No prior compiler, author, native, source graph, or Rust execution. Revalidate complete
actual physical generated ownership and startup-unexecuted census before Go-free Cargo.
"""
import argparse, hashlib, io, json, os, re, stat, sys, types, zipfile
from pathlib import Path, PurePosixPath

FULL_NATIVE_DRIVER_SHA="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
EMISSION_ZIP=(40667311,"d57b8ae0606e5ea18e589026176b9432410a0f8cd4b9b08a0122ed50747c971f")
EMISSION_MEMBER_COUNT=199
EXACT_MEMBER_ROSTER_SHA="30a4bf05e46a75e691461fba5db339d943c4d1523857b76d01a14febf4d775e3"
EXACT_PHYSICAL_ROSTER_SHA="4ef007912a18823799f2ccbceb38cf6521fdbd6bd535f230832cf4e48f61970c"
PHASE="authenticate_exact_retained_original_library_emission"
PROOF=None
LIBRARY_MANIFEST_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/library-adapters.json"
LIBRARY_MANIFEST_SHA="f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"
LIBRARY_CARGO_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/Cargo.library.toml"
LIBRARY_CARGO_SHA="9623497bc846da1b210925a985c812d76ff01dacf92a2b5750889652d5410e2d"

def req(ok,reason):
    if not ok:
        raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def load_exact(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "different exact helper physical path")
    raw=path.read_bytes()
    req(sha(raw)==digest,"different exact retained helper:"+str(path))
    m=types.ModuleType(name)
    m.__file__=str(path)
    exec(compile(raw,str(path),"exec"),m.__dict__)
    return m



def main():
    global PHASE,PROOF
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","prior-emission","evidence"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned original library host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and repo not in proof.parents
        and not os.path.lexists(proof),"different fresh retained-emission evidence root")
    proof.mkdir(mode=0o700);PROOF=proof
    nd_full=load_exact(tools/"capture-treedb-original597-full-readonly-native.py",FULL_NATIVE_DRIVER_SHA,"full_source_custody_only")
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",nd_full.ROOT_DRIVER_SHA,"prior_writer_archive_helpers")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"physical_artifact_helpers")
    previous=proof/"retained-actual-library-emission";previous.mkdir()
    output=proof/"generated-library"
    member_pins={}
    with zipfile.ZipFile(io.BytesIO(nd.raw(a.prior_emission,*EMISSION_ZIP))) as z:
        rows=z.infolist();names={x.filename for x in rows}
        req(len(rows)==len(names)==EMISSION_MEMBER_COUNT,"different exact prior actual private emission ZIP member count")
        for row in rows:
            name=row.filename;parts=PurePosixPath(name).parts
            req(parts and "/".join(parts)==name and not name.startswith("/") and not any(c in name for c in (chr(92),chr(0),":"))
                and all(x not in ("",".","..") for x in parts) and not row.is_dir()
                and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
                and 0<=row.file_size<=128*1024*1024,"invalid exact retained physical member "+name)
            data=z.read(row)
            req(len(data)==row.file_size,"different exact retained member size "+name)
            member_pins[name]={"bytes":len(data),"sha256":sha(data)}
            dst=proof/name if name.startswith("generated-library/") else previous/name
            req(dst.resolve()==dst and not os.path.lexists(dst),"different retained archive extraction path "+name)
            nd.emit(dst,data)
    def roster_sha(rows):
        return sha("".join(f"{name} {row['bytes']} {row['sha256']}\n" for name,row in sorted(rows.items())).encode("utf-8"))
    req(roster_sha(member_pins)==EXACT_MEMBER_ROSTER_SHA,
        "different independently authenticated prior raw 199-member roster")
    nd.emit_json(proof/"RETAINED-EMISSION-ARCHIVE-MEMBER-PINS.json",member_pins)
    PHASE="rejoin_prior_actual_successful_compiler_and_emission_no_execution"
    old_stop=nd.object_json(nd.raw(previous/"STOP.json"))
    req(old_stop=={"phase":"actual_original_private_compile_only_library_translation","reason":"'globals'","translation_launched":True},
        "different exact retained prior host schema-key failure")
    build=nd.object_json(nd.raw(previous/"compiler-build.status.json"))
    translation=nd.object_json(nd.raw(previous/"translation.status.json"))
    request=nd.object_json(nd.raw(previous/"translation.request.json"))
    req(build["exit"]==translation["exit"]==0
        and all(row["stdout_sha256"]==sha(nd.raw(previous/(tag+".stdout"))) and row["stderr_sha256"]==sha(nd.raw(previous/(tag+".stderr")))
            for tag,row in (("compiler-build",build),("translation",translation))),
        "different retained actual successful compiler build/translation raw process statuses")
    req(sha(nd.raw(previous/"translation.stdout"))=="41c4cb35e4081ea44aa0775044e15993f07bdc82c94ca9e46b874a1cb5c8a544"
        and nd.raw(previous/"translation.stderr")==b"" and len(request["argv"])>=2 and request["argv"][1]=="translate"
        and request["argv"][2:4]==["--backend","typed-ir"] and request["argv"][-2]=="--out"
        and Path(request["argv"][-1]).name=="generated-library"
        and "--diagnostics" not in request["argv"] and "--manual-adapters" in request["argv"]
        and Path(request["argv"][request["argv"].index("--manual-adapters")+1]).name=="library-adapters.json",
        "different actual retained compile-only command")
    compiler_pin=nd.record(previous/"go2rust")
    req(compiler_pin["bytes"]==47391034 and compiler_pin["sha256"]=="1ef98cfc89fc064b9530dd1c9b71ee697086711a425e1e57c774efc3c76c9787",
        "different actual prior compiler binary, not reexecuted")
    previous_dynamic=previous/"retained-v13-dynamic-attempt"
    prior_dynamic=nd.object_json(nd.raw(previous_dynamic/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    manifest=previous/"actual-v11-manifest.json";report=previous/"actual-v11-author-report.json"
    req(sha(nd.raw(manifest))=="8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb",
        "different actual previously authored original source ABI manifest")
    m=nd.object_json(nd.raw(manifest));authored=nd.object_json(nd.raw(report))
    req(authored["schema"]=="go2rust-owned-archive-cut-author-report/v1" and not authored["refusals"]
        and len(authored["operations"])==17 and all(x["status"]=="checked_source_abi_shape_only" for x in authored["operations"]),
        "different actual original authored source operation roster")
    native=previous/"retained/reader-proof/native-reference.stderr"
    req(len(nd.raw(native))==2013481 and sha(nd.raw(native))=="ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363"
        and nd.raw(previous/"retained/reader-proof/native-reference.stdout")==b"",
        "different retained native original source transcript, not executed")
    library_raw=nd.raw(previous/"candidate-library-assets/library-adapters.json",digest=LIBRARY_MANIFEST_SHA)
    library_cargo=nd.raw(previous/"candidate-library-assets/Cargo.library.toml",digest=LIBRARY_CARGO_SHA)
    req(nd.raw(repo/LIBRARY_MANIFEST_PATH,digest=LIBRARY_MANIFEST_SHA)==library_raw
        and nd.raw(repo/LIBRARY_CARGO_PATH,digest=LIBRARY_CARGO_SHA)==library_cargo,
        "different immutable actual compile-only library source inputs")
    library=nd.object_json(library_raw)
    lib_ops={x["declaration"]:x for x in library["operations"]}
    req(len(lib_ops)==len(library["operations"])==13,
        "different exact explicit original hand ABI operation input")
    PHASE="revalidate_actual_emitted_private_library_with_correct_global_declaration_schema"
    req(output.is_dir() and not output.is_symlink(),"different successful actual compiler library output")
    physical=nd.census(output)
    req(len(physical)==52 and sum(name.endswith(".rs") for name in physical)==46
        and roster_sha(physical)==EXACT_PHYSICAL_ROSTER_SHA,
        "different complete actual retained 52-file/46-Rust compiler output")
    req(physical and "src/lib.rs" in physical and "Cargo.toml" in physical and "Cargo.lock" in physical
        and not any(n in ("build.rs","src/main.rs") or n.startswith(("src/bin/","examples/","tests/","benches/")) for n in physical),
        "different actual compiler-emitted private library-only source roster")
    req(sha(nd.raw(output/"Cargo.toml"))==LIBRARY_CARGO_SHA and sha(nd.raw(output/"Cargo.lock"))=="c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec",
        "different actual emitted library-only Cargo manifest or retained exact dependency lock")
    receipt_path=output/"go2rust-archived-owned-library.json"
    receipt=nd.object_json(nd.raw(receipt_path))
    req(receipt["schema"]=="go2rust-archived-owned-library/receipt-v1"
        and receipt["status"]=="generated_private_compile_only_library_no_startup_or_execution_authority"
        and receipt["runnable"] is False and receipt["startup_authority"] is False
        and receipt["root_path"]=="src/lib.rs"
        and receipt["request_sha256"]==sha(library_raw)
        and receipt["resource_manifest_sha256"]==sha(nd.raw(manifest))
        and receipt["cargo_manifest_sha256"]==LIBRARY_CARGO_SHA
        and receipt["cargo_lock_sha256"]=="c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec"
        and receipt["nil_copy_maximum"]==library["nil_copy_maximum"]
        and receipt["archive_native_inputs_source_only"],
        "different actual private compile-only output receipt/source identity")
    binding=receipt["binding"]
    req(binding["status"]=="actual_compile_only_source_and_shell_binding_not_executable"
        and len(binding["hand"])==13 and len(binding["generated"])==8
        and len(binding["startup_inventory_unexecuted"])==168,
        "different actual selected generated/hand/startup-unexecuted source binding")
    roots=binding["startup_inventory_unexecuted"]
    req(len({x["package"] for x in roots})==168
        and sum(x["checked_initializers"] for x in roots)==384
        and sum(x["explicit_init_functions"] for x in roots)==8
        and sum(x["status"]=="checked_roster_not_execution_authority" for x in roots)==54
        and sum(x["status"]=="opaque_export_startup_unprobed" for x in roots)==114,
        "different exact actual retained startup census; no omission/readiness authority")
    hand_rows=binding["hand"]
    hand_by={x["operation"]["declaration"]:x for x in hand_rows}
    req(len(hand_by)==len(hand_rows)==13 and set(hand_by)==set(lib_ops)
        and all(x["operation"]==lib_ops[k] and x["source"]["id"]==k
                and x["checked_shell"]["declaration"]==k
                and x["checked_shell"]["checked_source_abi_sha256"]==lib_ops[k]["checked_source_abi_sha256"]
                for k,x in hand_by.items()),"different actual checked source ABI/manual shell library binding")
    generated_rows=binding["generated"]
    generated_ids={x["id"] for x in generated_rows}
    expected_generated={x["id"] for x in m["adapters"] if x["mode"]=="generated_method"}
    expected_generated|={x["declaration"] for x in prior_dynamic["entry_only_ir"]["frames"]}
    req(len(generated_rows)==len(generated_ids)==8 and generated_ids==expected_generated
        and len(binding["single_view_entry_only_ir"])==2
        and all(x["policy"]=="entry-only-disposable-source-and-ir-nil-copy-observation-not-execution"
            and not x["outside_discharged"] and x.get("copy_append_site") is not None
            for x in binding["single_view_entry_only_ir"]),
        "different actual generated source frames or proven nil-copy-only library observations")
    prior_checked=nd.object_json(nd.raw(previous_dynamic/"actual-v11-selected-diagnostics.json"))["archive_source_admission"]["diagnostic_checked_source"]
    req(prior_checked["diagnostic_roster_complete"] and prior_checked["typechecked_packages"]==54,
        "missing previous actual full checked original selected source inventory")
    prior_source={(p["package"],f["go_file"]):f["sha256"] for p in prior_checked["packages"] for f in p["sources"]}
    source_rows=receipt["source_files"]
    source_by={(x["package"],x["go_file"]):x for x in source_rows}
    req(len(source_rows)==len(source_by)==len(prior_source)
        and set(source_by)==set(prior_source)
        and all(x["go_sha256"]==prior_source[k] and x["status"] in (
            "actual_compile_only_source_counterpart","source_checked_no_compile_only_generated_frame") for k,x in source_by.items()),
        "different actual complete checked original file/source counterpart census")
    req(all(source_by[(x["package"],x["go_file"])]["status"]=="actual_compile_only_source_counterpart"
            and source_by[(x["package"],x["go_file"])]["rust_path"] in physical for x in generated_rows),
        "actual ordinary generated original frame missing physical file counterpart")
    wrappers=receipt["wrappers"]
    wrapper_by={x["declaration"]:x for x in wrappers}
    req(len(wrappers)==len(wrapper_by)==13 and set(wrapper_by)==set(lib_ops)
        and len({x["wrapper_path"] for x in wrappers})==13,
        "different exact one materialized wrapper per checked selected hand operation")
    for k,row in wrapper_by.items():
        req(row["checked_source_abi_sha256"]==lib_ops[k]["checked_source_abi_sha256"]
            and row["wrapper_path"] in physical and physical[row["wrapper_path"]]["sha256"]==row["wrapper_sha256"]
            and row["hand_path"]=="src/hand_operations.rs" and row["hand_path"] in physical
            and row["hand_sha256"]=="729bd6142e1ecec4cc9585ea4e91781746cb0507735678facc14bed060e7e7ac"
            and physical[row["hand_path"]]["sha256"]==row["hand_sha256"]
            and row["original_rust_path"] in physical
            and source_by[(hand_by[k]["source"]["package"],hand_by[k]["source"]["go_file"])]["rust_path"]==row["original_rust_path"],
            "different actual wrapper/ABI/hand source physical ownership")
    slots=receipt["global_slots"]
    startup_slots=slots["all_original_startup_roots_unexecuted"]
    slot_rows=slots["global_slots"]
    slot_ids={x["source"]["id"] for x in slot_rows}
    prior_globals={x["id"]:x for x in prior_checked["source_references"]["global_declarations"]}
    startup_roots=[x for p in startup_slots["packages"] for x in p["variable_initializers"]]
    req(startup_slots==prior_checked["startup_roots"] and startup_slots["complete"] is True
        and startup_slots["variable_initializer_count"]==384 and startup_slots["explicit_init_function_count"]==8
        and slots["opaque_startup_packages_unprobed"]==114
        and len(slot_rows)==len(slot_ids)==2
        and slot_ids=={"go.global/v1:treedb.dev/cmd/readonly_full_probe#liveKeys","go.global/v1:treedb.dev/readonly#ErrClosed"}
        and all(x["source"]==prior_globals[x["source"]["id"]] and x["original_startup_root"] in startup_roots
            and x["symbol"]>0 and x["type"]>0 and x["status"]=="actual_source_slot_uninitialized_compile_only_no_startup_authority"
            and x["actual_generated_places"]>0 for x in slot_rows),
        "different actual compile-only global slot storage and original startup roots retained unexecuted")
    standard=nd.object_json(nd.raw(output/"go2rust-manifest.json"))
    counterpart={x["go"]:x for x in standard["files"]}
    expected_counterpart={x["go_file"]:x for x in source_rows if x["status"]=="actual_compile_only_source_counterpart"}
    req(standard["schema"]=="go2rust-manifest/v1" and standard["backend"]=="typed-ir-compile-only-library"
        and len(standard["files"])==len(counterpart)==len(expected_counterpart)
        and set(counterpart)==set(expected_counterpart)
        and all(x["role"]=="compile_only_source" and x["rust"]==expected_counterpart[k]["rust_path"]
            and x["package"]==expected_counterpart[k]["package"] and x["sha256"]==expected_counterpart[k]["go_sha256"]
            and x["rust"] in physical for k,x in counterpart.items())
        and len(standard["not_selected"])==len(set(standard["not_selected"]))
        and set(standard["not_selected"])=={x["go_file"] for x in source_rows if x["status"]=="source_checked_no_compile_only_generated_frame"},
        "different actual standard source counterpart/unselected library manifest")
    files=receipt["physical_files"]
    by_path={x["path"]:x for x in files}
    req(receipt["receipt_excludes_self"] is True and len(files)==len(by_path)
        and set(by_path)==set(physical)-{"go2rust-archived-owned-library.json"}
        and all(x["sha256"]==physical[k]["sha256"] and x["bytes"]==physical[k]["bytes"] and x["role"]
            for k,x in by_path.items()),"different actual compiler private library physical ownership census")
    req(all("src/"+x["module"]+".rs" in by_path
            and by_path["src/"+x["module"]+".rs"]["role"]=="user_owned_handwritten_source"
            and by_path["src/"+x["module"]+".rs"]["sha256"]==x["rust_sha256"]
            for x in m["hand_assets"])
        and all(by_path[x["wrapper_path"]]["role"]=="compiler_generated_hand_abi_wrapper"
            and by_path[x["original_rust_path"]]["role"]=="compiler_generated_original_source_counterpart"
            for x in wrappers)
        and by_path["src/lib.rs"]["role"]=="compiler_generated_private_library_root"
        and by_path["Cargo.toml"]["role"]=="user_owned_compile_only_cargo_manifest"
        and by_path["Cargo.lock"]["role"]=="user_owned_original_cargo_lock",
        "different actual compiler-generated and stable user hand/asset ownership roles")
    lib_root=nd.raw(output/"src/lib.rs").decode("utf-8")
    req(not re.search(r"(?m)^\s*pub\s+(?:mod|fn|use|static|const|struct|enum|trait|type)\b",lib_root)
        and not re.search(r"(?m)^\s*fn\s+main\s*\(",lib_root)
        and "no_mangle" not in lib_root and "export_name" not in lib_root,
        "unexpected exported executable/entry authority in private library root")
    req("go2rust-manifest.json" in physical and "src/go_native_checked_nil_copy.rs" in physical
        and "src/go_native_nil_copy_classes.rs" in physical and "src/generated_resource.rs" in physical
        and sha(nd.raw(output/"src/go_native_nil_copy_classes.rs"))=="2866a9b74822af7a31ae75ad9e9307ddc76990873f58330d78e07388b44df291",
        "different actual emitted private wrapper/runtime/stock table custody")
    nd.emit_json(proof/"GENERATED-LIBRARY-PHYSICAL-CENSUS.json",physical)
    status="LIBRARY_EMITTED"
    details={"generated_source_files":len(physical),"actual_generated_library_census":nd.record(proof/"GENERATED-LIBRARY-PHYSICAL-CENSUS.json"),
        "actual_compile_only_library_receipt":nd.record(receipt_path)}

    nd.emit_json(proof/"RESULT.json",{"status":status,"schema":"treedb-original-archived-owned-library-attempt/v1",
        "actual_original_v11_manifest":nd.record(manifest),"actual_compile_only_input":nd.record(previous/"candidate-library-assets/library-adapters.json"),
        "actual_author_report":nd.record(report),"actual_requested_operations":17,"compiler":compiler_pin,
        "retained_exact_emission_artifact":{"id":17869477507,"bytes":EMISSION_ZIP[0],"sha256":EMISSION_ZIP[1],"member_count":EMISSION_MEMBER_COUNT},
        "retained_successful_translation":nd.record(previous/"translation.status.json"),
        "retained_prior_host_stop":nd.record(previous/"STOP.json"),"native_reexecution":False,"manifest_author_reexecution":False,
        "original_source_rejoined":True,"actual_original_library_reemitted":False,"actual_compiler_rebuilt":False,
        "source_startup_execution_authority":False,"runnable_entrypoint":False,"original_runtime_parity":False,"rust_runtime_executed":False,**details})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,TypeError,KeyError,AttributeError,RuntimeError,zipfile.BadZipFile) as exc:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(exc),"translation_launched":False},indent=2)+"\n")
        print("STOP: "+str(exc),file=sys.stderr);sys.exit(1)
