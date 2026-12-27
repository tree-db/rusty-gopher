#!/usr/bin/env python3
"""Actual retained 597 VLog grouped reader through exact generated original trailer strip.
Distinct current hand bridge + local generated crate; no old writer/codec/compiler/native replay.
"""
import argparse,hashlib,io,json,os,pathlib,re,shutil,stat,subprocess,sys,tarfile,time,tomllib,types,zipfile,zlib
from pathlib import Path

# Read only exact immutable historical custody helper definitions. The old
# composition main is not executed and its source/pin recipe is unchanged.
prior_path=Path(__file__).resolve(strict=True).with_name("qualify-treedb-original597-vlog-owned-read.py")
prior_raw=prior_path.read_bytes()
if prior_path.is_symlink() or hashlib.sha1(b"blob "+str(len(prior_raw)).encode()+b"\0"+prior_raw).hexdigest()!="5fbd9829c2563cc6388d6343a0ad45403a496e85":
    raise RuntimeError("different exact historical custody helper source")
prior=types.ModuleType("prior_vlog_custody")
prior.__file__=str(prior_path)
exec(compile(prior_raw,str(prior_path),"exec"),prior.__dict__)
req,sha,pin,pair,checkpin,regular,write,emit,rel,census,run=(
    prior.req,prior.sha,prior.pin,prior.pair,prior.checkpin,prior.regular,prior.write,prior.emit,prior.rel,prior.census,prior.run)
RAW_LOGS=prior.RAW_LOGS;RAW_CONCAT=prior.RAW_CONCAT;TOOL=prior.TOOL
codec_custody,host_rejoin,input_and_expected=prior.codec_custody,prior.host_rejoin,prior.input_and_expected
SOURCES={
  "internal/compiler/runtime/go_memory.rs": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
  "internal/compiler/runtime/go_native_local_inventory.rs": "f7b22ba1119296fa431b136c628b93dca1662a9cda1411b2e8b6abdd2654b3b6",
  "internal/compiler/runtime/go_native_local_inventory_read.rs": "7ca24a5c9ee6fafff5f4526b14eb94c82fe8d5e823e22458fc80a9255fc043d9",
  "testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs": "15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527",
  "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs": "140b9c3b52ccb7f5e2615c4f1ebf592b2f8ad9544c1bc06c4e9feef955d120d6",
  "testdata/typed_ir/treedb_readonly_vlog_owned_read/main.rs": "7bdc7191c98b4bd20045cc48cf9384f2b813860318f6160e01f8eb156e88762c",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/Cargo.toml": "416ef28a61b2866ab9e2c1f87a77cecbba8d568426a3f76bb0ce7dcd28d9e8d0",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/lib.rs": "41765429d2c61450e05caff228e9943b63763ec9f4ac08fa7993cfddf33947fb",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/RUNTIME-QUALIFICATION.json": "58815d503f3fdd8173182bf8c51e419e37cc61873ec5b56b31e9f71934e63801",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/PROVENANCE.json": "a3a5a94e45a8ce37c255dd504a866fc8be435f63aa7bfc6a413c085ac824972d",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/endian-read-fragment.json": "98ace95d3393050c225a12e5128b25325963e659eff4e6036627a8eae75912d1",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/go_callable.rs": "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/go_fmt_scalar.rs": "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/go_interface.rs": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/go_interface_std.rs": "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/go_memory.rs": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/go_memory_types.rs": "d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1",
  "testdata/typed_ir/treedb_readonly_vlog_generated_strip/method.rs": "832e5dafd99133ce5078745021896f1541b03c285976ce84e293d78a2c954b40"
}
GENERATED_DIR="testdata/typed_ir/treedb_readonly_vlog_generated_strip"
LOCAL_PACKAGE="rg_valuelog_strip_fragment"
RUNTIME_RECEIPT_SHA="58815d503f3fdd8173182bf8c51e419e37cc61873ec5b56b31e9f71934e63801"
GENERATED_FILES={
  "endian-read-fragment.json": {
    "bytes": 184447,
    "sha256": "98ace95d3393050c225a12e5128b25325963e659eff4e6036627a8eae75912d1",
    "git_blob": "d6ab026a31887a4005b3976d3041f6888f81ea03"
  },
  "go_callable.rs": {
    "bytes": 4908,
    "sha256": "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
    "git_blob": "eb70fa53d8757686ca6398009ed34cc52bdaedf8"
  },
  "go_fmt_scalar.rs": {
    "bytes": 77657,
    "sha256": "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c",
    "git_blob": "aab5f29a7e08f4bcfd2824632f51aba789e54b7f"
  },
  "go_interface.rs": {
    "bytes": 21738,
    "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
    "git_blob": "af8651238c34a06ff19e25f8313a81b87d888fc0"
  },
  "go_interface_std.rs": {
    "bytes": 27581,
    "sha256": "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
    "git_blob": "fbbc13def0fa79fd3367a53cf229d666fe9194c7"
  },
  "go_memory.rs": {
    "bytes": 29410,
    "sha256": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
    "git_blob": "9a2453b43cde07f10468294e8a01f75e20b13665"
  },
  "go_memory_types.rs": {
    "bytes": 82,
    "sha256": "d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1",
    "git_blob": "d5fa3af555807313d01c6f20c70a9f9031e1172e"
  },
  "method.rs": {
    "bytes": 9013,
    "sha256": "832e5dafd99133ce5078745021896f1541b03c285976ce84e293d78a2c954b40",
    "git_blob": "44c3e446114f6296abcdb8c97ae8d5c11e70a202"
  }
}
PHASE="initial";PROOF=None

def actual_generated_inputs(data):
    proof=json.loads(data[GENERATED_DIR+"/PROVENANCE.json"])
    runtime=json.loads(data[GENERATED_DIR+"/RUNTIME-QUALIFICATION.json"])
    req(proof["schema"]=="rg-original-valuelog-strip-generated-source-custody/v1" and
        proof["generated"]["files"]==GENERATED_FILES and proof["generated"]["symbol"]=="s_1_g_stripFrameSummaryTrailerBytes" and
        proof["scope"]["ordinary_startup_authority"] is False and proof["scope"]["application_authority"] is False and
        proof["scope"]["original_zip_durable"] is False,"different durable exact generated source provenance")
    for name,want in GENERATED_FILES.items():
        raw=data[GENERATED_DIR+"/"+name]
        req(len(raw)==want["bytes"] and sha(raw)==want["sha256"] and
            hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()==want["git_blob"],
            "different exact durable generated file "+name)
    req(sha(data[GENERATED_DIR+"/RUNTIME-QUALIFICATION.json"])==RUNTIME_RECEIPT_SHA and
        runtime["expected"]=={"rows":19,"bytes":960,"sha256":"4fd94338277fd4f13f782bcb3827bd3c9931154729ab2865ecf53ff24d9f39c1"} and
        runtime["build_status"]=={"debug":0,"native":0,"release":0} and
        runtime["abi_controls"]=={"caller_error_type":True,"flags_width":True,"returned_descriptor_type":True} and
        all(row["status"]==0 and row["stdout_bytes"]==960 and row["stdout_sha256"]==runtime["expected"]["sha256"] and
            row["stderr_bytes"]==0 for row in runtime["runs"].values()) and
        set(runtime["runs"])=={"native","debug","release"} and runtime["scope"]["source_compiler_invoked"] is False and
        runtime["scope"]["original_application_executed"] is False,"different prior actual isolated parity receipt")
    for name,want in GENERATED_FILES.items():
        if name.endswith(".rs"):req(runtime["source_receipts"].get(name)=={"bytes":want["bytes"],"sha256":want["sha256"]},
                                     "different actual prior compiled asset "+name)
    req(data["internal/compiler/runtime/go_memory.rs"]==data[GENERATED_DIR+"/go_memory.rs"],"different current memory/runtime variant")
    return {"original":proof["original"],"source_candidate":proof["source_candidate"],"runtime_candidate":runtime["runtime_candidate"],
            "generated_files":GENERATED_FILES,"prior_runtime_expected":runtime["expected"],"raw_zip_durable":False}

def original_summary_flag_census(root,proof):
    rows=[]
    for kind,(name,p) in zip(("value","leaf"),RAW_LOGS.items()):
        data=regular(root/name,p);off=0
        while off<len(data):
            n=int.from_bytes(data[off+16:off+20],"little");end=off+20+n
            req(off+20<end<=len(data) and data[off+4:off+6]==b"\x01\x01","different actual retained record layout")
            flags=data[off+21]
            req(flags== (1 if kind=="value" else 5),"different retained grouped summary/compression flag")
            if flags&4:rows.append({"kind":kind,"record_start":off,"body_bytes":n,"flags":flags})
            off=end
    req(len(rows)==4 and all(row["kind"]=="leaf" for row in rows),"different actual summary-marked grouped record count")
    emit(proof/"ACTUAL-SUMMARY-FLAG-CENSUS.json",{"physical_summary_records":rows,"per_profile_expected_generated_calls":8,
                                                "checksum_settings":[True,False]})
    return rows

def lock_with_one_local_dependency(lock,manifest):
    old=tomllib.loads(lock.decode());root=tomllib.loads(manifest.decode())["package"]
    old_rows=old["package"];req(len(old_rows)==14 and all(p["name"]!=LOCAL_PACKAGE for p in old_rows),"different prior exact lock row inventory")
    chunks=lock.split(b"[[package]]\n");req(len(chunks)==15,"different exact retained Cargo.lock structure")
    found=False;parts=[]
    for chunk in chunks[1:]:
        row=tomllib.loads(("[[package]]\n"+chunk.decode()))["package"][0]
        if row["name"]==root["name"] and row["version"]==root["version"] and "source" not in row:
            req(not found and "dependencies" in row,"different prior exact root dependency lock row")
            old_deps=row["dependencies"];new_deps=sorted([*old_deps,LOCAL_PACKAGE])
            before=b"dependencies = [\n"+b"".join((" "+json.dumps(dep)+",\n").encode() for dep in old_deps)+b"]"
            after=b"dependencies = [\n"+b"".join((" "+json.dumps(dep)+",\n").encode() for dep in new_deps)+b"]"
            req(chunk.count(before)==1,"different exact root dependency list formatting")
            chunk=chunk.replace(before,after)
            found=True
        parts.append((row["name"],chunk))
    req(found,"missing prior actual root dependency lock row")
    local=(LOCAL_PACKAGE,(f'name = "{LOCAL_PACKAGE}"\nversion = "0.1.0"\n\n').encode())
    first=next((i for i,(name,_) in enumerate(parts) if name>LOCAL_PACKAGE),len(parts))
    parts.insert(first,local)
    new=chunks[0]+b"".join(b"[[package]]\n"+chunk for _,chunk in parts)
    doc=tomllib.loads(new.decode());new_rows=doc["package"]
    req(len(new_rows)==15 and [r for r in new_rows if r["name"]==LOCAL_PACKAGE]==[{"name":LOCAL_PACKAGE,"version":"0.1.0"}],
        "different exact one local package lock row")
    restored=[]
    for row in new_rows:
        if row["name"]==LOCAL_PACKAGE:continue
        if row["name"]==root["name"] and row["version"]==root["version"] and "source" not in row:
            row=dict(row,dependencies=[x for x in row["dependencies"] if x!=LOCAL_PACKAGE])
        restored.append(row)
    req(dict(doc,package=restored)==old,"different prior registry/local dependency graph after exact local insertion")
    return new

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser()
    for n in ("repository","codec-artifact","read-artifact","evidence"):p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.parent==proof.parent.resolve()
        and not proof.exists() and repo not in proof.parents,"different fresh pinned Linux profile")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="exact_retained_codec_dependency_and_raw_record_custody"
    root,minsrc,min_before,vendor,vendor_before,retained=codec_custody(a,proof,work)
    PHASE="exact_prior_host_source_and_source_bound_composition"
    data={name:regular(repo/name) for name in SOURCES}
    req(all(sha(data[n])==p for n,p in SOURCES.items()),"different exact qualified/new source")
    combined=data["internal/compiler/runtime/go_native_local_inventory.rs"]+data["internal/compiler/runtime/go_native_local_inventory_read.rs"]
    host_rejoin(a,proof,combined)
    inp,expected=input_and_expected(root,retained,proof)
    raw_summary=original_summary_flag_census(root,proof)
    generated_evidence=actual_generated_inputs(data)
    crate=work/"vlog-probe";src=crate/"src";src.mkdir(parents=True)
    write(src/"go_memory.rs",data["internal/compiler/runtime/go_memory.rs"])
    write(src/"go_native_local_inventory.rs",combined)
    write(src/"codec.rs",data["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"])
    write(src/"vlog_read.rs",data["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"])
    write(src/"main.rs",data["testdata/typed_ir/treedb_readonly_vlog_owned_read/main.rs"])
    # Preserve the prior exact registry/other local dependency graph; add
    # one private generated crate and the fixture-only observation feature.
    manifest=retained["Cargo.toml"].replace(b"[dependencies]\n",b"autobins = false\n[dependencies]\nrg_valuelog_strip_fragment = { path = \"generated-strip\", features = [\"observe_calls\"] }\n",1)+b'\n[[bin]]\nname = "treedb-readonly-vlog-owned-probe"\npath = "src/main.rs"\n'
    lib=crate/"generated-strip"
    lib.mkdir()
    for name in sorted([*GENERATED_FILES,"PROVENANCE.json","RUNTIME-QUALIFICATION.json","Cargo.toml","lib.rs"]):
        write(lib/name,data[GENERATED_DIR+"/"+name])
    lock=lock_with_one_local_dependency(retained["Cargo.lock"],retained["Cargo.toml"])
    write(crate/"Cargo.toml",manifest);write(crate/"Cargo.lock",lock)
    crate_before=census(crate)
    emit(proof/"ACTUAL-COMPOSITION-SOURCE.json",{"source_paths":SOURCES,"combined":pin(combined),
        "actual_build_sources":crate_before,"prior_dependency_lock":pin(retained["Cargo.lock"]),"actual_local_dependency_lock":pin(lock),
        "generated_source":generated_evidence,"provider_grant":False})
    PHASE="pinned_go_free_Rust_offline_only"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    cargo=Path(run(proof,"cargo-path",[rustup,"which","cargo"],work,base)[0].decode().strip()).resolve(strict=True)
    regular(rust,TOOL["rustc"]);regular(cargo,TOOL["cargo"])
    tools=work/"tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    cargo_home=work/"offline-cargo";cargo_home.mkdir();tmp=work/"tmp";tmp.mkdir();target=work/"target"
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        ex=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        ex=ex.resolve(strict=True);req(ex.is_file() and os.access(ex,os.X_OK),"missing pinned build tool")
        (tools/name).symlink_to(ex)
    config='[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    write(cargo_home/"config.toml",config.encode());write(proof/"CARGO-OFFLINE-CONFIG.toml",config.encode())
    env={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rust),"TMPDIR":str(tmp),
        "LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true"}
    run_env=dict(env,PATH=str(empty))
    req(not shutil.which("go",path=env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    metadata=run(proof,"cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],crate,env)[0]
    meta_doc=json.loads(metadata);packages=meta_doc["packages"];prior=json.loads(retained["CARGO-ACTUAL-LICENSES.json"])
    key=lambda x:(x["name"],x["version"],x["source"],x["license"])
    local=[p for p in packages if p["name"]==LOCAL_PACKAGE]
    req(len(packages)==15 and len(prior)==14 and len(local)==1 and local[0]["source"] is None and
        local[0]["version"]=="0.1.0" and local[0]["manifest_path"]==str(lib/"Cargo.toml") and
        local[0]["dependencies"]==[] and {key(x) for x in packages if x["name"]!=LOCAL_PACKAGE}=={key(x) for x in prior},
        "different exact prior offline Cargo dependencies and one local generated unit")
    root_rows=[p for p in packages if p["manifest_path"]==str(crate/"Cargo.toml")]
    req(len(root_rows)==1,"different exact current grouped reader root package")
    declared=[d for d in root_rows[0]["dependencies"] if d["name"]==LOCAL_PACKAGE]
    req(len(declared)==1 and declared[0]["path"]==str(lib) and declared[0]["source"] is None and
        declared[0]["features"]==["observe_calls"] and declared[0]["optional"] is False and
        declared[0]["kind"] is None and declared[0]["target"] is None,"different explicit local generated dependency declaration")
    nodes={n["id"]:n for n in meta_doc["resolve"]["nodes"]};root_id=root_rows[0]["id"];unit_id=local[0]["id"]
    req(meta_doc["resolve"]["root"]==root_id and unit_id in nodes[root_id]["dependencies"] and
        nodes[unit_id]["features"]==["observe_calls"] and nodes[unit_id]["dependencies"]==[],
        "different actual selected local generated dependency/fixture feature")
    PHASE="actual_composed_source_owned_Rust_debug_release_and_all_original_records_both_checksum_modes"
    results=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        t,_=run(proof,mode+"-composed-tests",[cargo,"test","--offline","--locked",*flags,"grouped_read_tests"],crate,env)
        req(b"7 passed; 0 failed" in t,"different actual focused composition test results")
        out,_=run(proof,mode+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env)
        exe=target/mode/"treedb-readonly-vlog-owned-probe"
        arts=[json.loads(line) for line in out.splitlines()]
        bins=[x for x in arts if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
        req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml")
            and bins[0]["target"]["src_path"]==str(src/"main.rs"),"different actual composed executable artifact")
        generated=[x for x in arts if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(lib/"Cargo.toml") and
                   x["target"]["name"]==LOCAL_PACKAGE and x["target"]["kind"]==["lib"]]
        req(len(generated)==1 and generated[0]["target"]["src_path"]==str(lib/"lib.rs") and
            generated[0]["features"]==["observe_calls"],"missing actual generated local crate compilation and observation feature")
        library_files=[Path(p) for p in generated[0]["filenames"] if p.endswith(".rlib")]
        req(len(library_files)==1,"missing actual generated library artifact")
        libdep=library_files[0].with_name(library_files[0].name.removeprefix("lib").removesuffix(".rlib")+".d")
        libdep_raw=regular(libdep);write(proof/(mode+"-generated-library.d"),libdep_raw)
        expected_lib={lib/n for n in GENERATED_FILES if n.endswith(".rs")}|{lib/"lib.rs"}
        def exact_dep_tokens(tokens):
            found=set()
            for token in tokens:
                path=Path(token)
                if path.is_absolute():
                    candidates={path}
                else:
                    req(".." not in path.parts,"nonlocal generated dependency token")
                    candidates={base/path for base in (crate,lib)}
                for actual_path in candidates&expected_lib:
                    req(actual_path.resolve(strict=True)==actual_path and actual_path.is_file(),"different physical generated dependency")
                    found.add(actual_path)
            return found
        req(any(expected_lib==exact_dep_tokens(line.split(": ",1)[1].split()) for line in libdep_raw.decode().splitlines() if ": " in line),
            "actual compiled generated library missing exact source assets")
        dep=target/mode/"treedb-readonly-vlog-owned-probe.d";dep_raw=regular(dep);write(proof/(mode+"-executable.d"),dep_raw)
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and {str(src/n) for n in ("go_memory.rs","go_native_local_inventory.rs","codec.rs","vlog_read.rs","main.rs")}
            <=set(rules[0].split(": ",1)[1].split()),"actual executable missing exact composition source files")
        binary=pin(regular(exe))
        out,err=run(proof,mode+"-actual-owned-vlog-read",[exe,root,inp],work,run_env)
        req(out==expected and err==b"actual local VLog owned reads 608 records across checksum true/false; generated trailer strip calls 8\n",
            "actual composed owned read differs from retained decoded value/expanded leaf oracle")
        req(census(crate)==crate_before and census(minsrc)==min_before and census(vendor)==vendor_before
            and pin(regular(exe))==binary and pair(b"".join(regular(root/n,p) for n,p in RAW_LOGS.items()))==RAW_CONCAT,
            "different actual composed source/input/dependency custody")
        results.append({"mode":mode,"binary":binary,"actual_executable_dep_info":pin(dep_raw),
            "actual_owned_read_output":pin(out),"actual_record_reads":608,"actual_checksum_settings":[True,False],
            "actual_generated_trailer_strip_calls":8,"generated_library":pin(regular(library_files[0])),"actual_generated_library_dep_info":pin(libdep_raw)})
    emit(proof/"RESULT.json",{"schema":"original597-actual-vlog-owned-read-generated-trailer-strip/v1","status":"PASS",
        "profiles":results,"full_value_and_expanded_leaf_oracle_exact":True,"physical_record_derived_pointer_count":304,
        "physical_summary_records":raw_summary,"generated_original_trailer_strip":True,"stored_leaf_pointer_inputs":False,"full_public_reader":False,"database_open":False,"provider_grant":False,
        "native_execution":False,"new_dependency_acquisition":False})
    print("PASS actual grouped VLog uses generated original trailer strip 8 times in each Rust profile, 304 records x both checksum flags exactly match retained values and reconstructed leaves")
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile,tarfile.TarError) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"native_execution":False})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
