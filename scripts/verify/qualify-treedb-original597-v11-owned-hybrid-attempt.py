#!/usr/bin/env python3
"""One actual original archived owned-resource source/CLI attempt.\nPreserve the exact prior full native reference and original source/cache;\nno prior native replay, no Rust execution until actual emitted crate.\n"""
import argparse, hashlib, io, json, os, stat, subprocess, sys, time, types, zipfile
from pathlib import Path

FULL_NATIVE_DRIVER_SHA="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
FULL_NATIVE_ZIP=(73612657,"ceb5af461c62d5996dee7e213cd7f70a7bc7052dc9bc23a5e1f185a450155ba4")
PHASE="authenticate_prior_full_native_source"
PROOF=None
LAUNCHED=False
ASSET_SOURCES=[
  [
    "hand_operations.rs",
    [
      "testdata/typed_ir/treedb_readonly_original_owned_hybrid/hand_operations.rs"
    ],
    "729bd6142e1ecec4cc9585ea4e91781746cb0507735678facc14bed060e7e7ac"
  ],
  [
    "reader.rs",
    [
      "testdata/typed_ir/treedb_readonly_original_owned_hybrid/reader.rs"
    ],
    "34927b9670b71e191c08cae96063860dba4e9d13ce9b55dc7dc7f73bb488b8a9"
  ],
  [
    "codec.rs",
    [
      "testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"
    ],
    "15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527"
  ],
  [
    "vlog_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"
    ],
    "56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71"
  ],
  [
    "leaf_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs"
    ],
    "9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120"
  ],
  [
    "root_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_selected_root/root_read.rs"
    ],
    "4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e"
  ],
  [
    "root_v1.rs",
    [
      "testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"
    ],
    "874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1"
  ],
  [
    "go_native_local_inventory.rs",
    [
      "internal/compiler/runtime/go_native_local_inventory.rs",
      "internal/compiler/runtime/go_native_local_inventory_read.rs"
    ],
    "ddce459b8edfb6ee41828bed2c9c48b370a6cc86524d46bb90f6891d4156c40f"
  ]
]
INTENT_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/intent.json"
INTENT_SHA="b793e8d54d9d0a61a6616c9d947b20446ac0edbdf52c842d845da176ea62f946"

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


def retained(nd,a,proof):
    names={
        "RESULT.json": (3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1"),
        "expected-reference.tsv":(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd"),
        "reader-proof/source.json":(1287008,"4c54a81fcee0541bd7c3370e18612f46bad9f4fc711890f193bb06208d9a000b"),
        "reader-proof/selection.stdout":(451632,"8aba354fae323cc064e5412209baa97b306155bad2fd2dbc2bd5c7b64562a5ef"),
        "reader-proof/build-receipt.json":(928766,"139e095c5a676b3eed7760a3d6c6174998aa013e93162070e1584ca5765e7543"),
        "reader-proof/go-env-before.stdout":(834,"f31ff352757fcdbd5d593a65529ba52faf7d25193cde74a855600a5cedcb9acc"),
        "reader-proof/native-reference.stderr":(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363"),
        "reader-proof/native-reference.stdout":(0,sha(b""))}
    out={}
    with zipfile.ZipFile(io.BytesIO(nd.raw(a.native_artifact,*FULL_NATIVE_ZIP))) as z:
        rows=z.infolist();lookup={x.filename:x for x in rows}
        req(len(rows)==len(lookup)==4428,"different retained full native archive census")
        for name,pin in names.items():
            row=lookup[name]
            req(not row.is_dir() and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
                and not row.flag_bits&1 and row.file_size<=128*1024*1024,"different retained member:"+name)
            data=z.read(row)
            req(len(data)==row.file_size and (pin is None or pin==(len(data),sha(data))),"different retained member bytes:"+name)
            nd.emit(proof/"retained"/name,data);out[name]=data
    result=nd.object_json(out["RESULT.json"])
    req(result["status"]=="PASS" and result["actual_native_full_reader_run_count"]==1
        and result["actual_database_open"] is True and result["rust_translation"] is False
        and result["actual_selected_packages"]==168 and result["actual_source_content_objects"]==3063,
        "different retained full native reference")
    return out

def main():
    global PHASE,PROOF,LAUNCHED
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","native-artifact","latest-artifact","eight-artifact","preseed-artifact","reader-artifact","evidence"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned native reader host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and repo not in proof.parents and not os.path.lexists(proof),"different fresh native full reader evidence")
    proof.mkdir(mode=0o700);PROOF=proof
    nd_full=load_exact(tools/"capture-treedb-original597-full-readonly-native.py",FULL_NATIVE_DRIVER_SHA,"full_source_custody")
    ROOT_DRIVER_SHA=nd_full.ROOT_DRIVER_SHA
    CHECKER_SHA=nd_full.CHECKER_SHA
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",ROOT_DRIVER_SHA,"prior_writer_archive_helpers")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"native_helpers")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"writer_custody_only")
    c=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"actual_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_eight_cache_only")
    checker=load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",CHECKER_SHA,"independent_full_reader_checker")

    old=retained(nd,a,proof)
    reference=old["expected-reference.tsv"]
    req(len(checker.reference_rows(reference))==597,"different actual writer reference")
    selected=nd.object_json(old["reader-proof/source.json"])
    prior=nd.object_json(old["reader-proof/build-receipt.json"])
    old_profile=nd.object_json(old["reader-proof/go-env-before.stdout"])
    req(selected["main"]==nd_full.MAIN and len(selected["packages"])==168
        and prior["source_snapshot"]["sha256"]==sha(old["reader-proof/source.json"])
        and prior["selection"]["sha256"]==sha(old["reader-proof/selection.stdout"])
        and prior["effective_go_profile"]==old_profile,"different retained source/profile joins")
    old_root=Path(selected["root"]);work=old_root.parent
    req(work.parent==proof.parent and work.name=="treedb-original597-full-readonly-native-proof-work"
        and work.resolve()==work,"different retained source location")
    PHASE="restore_exact_original_full_source_profile"
    root,go,go_pin,env,scope,expected,check_source=nd_full.source(nd,c,root_driver,replay,historical,writer,
        restore,eight,checker,repo,proof,work,a,reference)
    req(root==old_root and expected==prior["source_census"] and go_pin==prior["go"],
        "different actual prior source/SDK custody")
    profile=nd.effective(proof,"go-env-before",go,root,env)
    req(profile==old_profile,"different actual prior effective Go profile")
    count=0
    for package in selected["packages"]:
        for row in package["files"]:
            nd.raw(Path(row["physical"]),row["bytes"],row["sha256"]);count+=1
    nd.emit_json(proof/"RETAINED-SOURCE-REJOIN.json",{
        "selected_packages":168,"physical_source_rows":count,"effective_go_profile":profile,
        "source_snapshot":nd.record(proof/"retained/reader-proof/source.json"),
        "prior_native_result":nd.record(proof/"retained/RESULT.json"),"native_execution":False,"export_rebuilt":False})
    check_source()
    req(len(expected)==5704,"different actual original unchanged full source roster")
    PHASE="stage_explicit_original_owned_resource_candidate_inputs"
    # Candidate Rust assets are separate from the original Go files. Preserve
    # the actual previous original source census and only add named assets.
    cmd=root/"cmd/readonly_full_probe"
    stage=cmd/"owned-v11-inputs"
    previous=dict(expected)
    mode=stat.S_IMODE(cmd.lstat().st_mode);cmd.chmod(mode|stat.S_IWUSR)
    try:
        stage.mkdir(mode=0o700)
        staged={}
        for name,paths,pin in ASSET_SOURCES:
            data=b"".join(nd.raw(repo/path) for path in paths)
            req(sha(data)==pin,"different exact candidate hand asset "+name)
            target=stage/name
            req(not os.path.lexists(target),"hand asset path overlaps original source")
            nd.emit(target,data);target.chmod(0o444)
            rel=target.relative_to(root).as_posix()
            expected[rel]={"bytes":len(data),"sha256":sha(data)};staged[name]=expected[rel]
            nd.emit(proof/"candidate-hand-assets"/name,data)
        # Exact prior Rust dependency metadata only; no vendor/source extraction.
        with zipfile.ZipFile(io.BytesIO(nd.raw(a.reader_artifact,1487847,"3e9731bae0fa9198a678926a211fb06f22dc2640e602aba150f5bde379ad961c"))) as z:
            members=z.infolist();names={x.filename:x for x in members}
            req(len(members)==len(names)==152,"different prior exact bounded reader archive")
            for member,name,size,digest in (
                ("PUBLIC-Cargo.toml","Cargo.toml",358,"81c3c5e5d481fbf3224528618001ea7d66e1bb8980b278ea5ea237c8e93cccd6"),
                ("ACTUAL-COMBINED-Cargo.lock","Cargo.lock",7155,"c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec"),
            ):
                zi=names[member];req(not zi.is_dir() and not zi.flag_bits&1 and stat.S_IFMT(zi.external_attr>>16) in (0,stat.S_IFREG) and zi.file_size==size,"different prior Cargo metadata member")
                data=z.read(zi);req((len(data),sha(data))==(size,digest),"different prior Cargo metadata bytes")
                target=stage/name;req(not os.path.lexists(target),"Cargo metadata overlaps candidate hand assets")
                nd.emit(target,data);target.chmod(0o444)
                expected[target.relative_to(root).as_posix()]={"bytes":size,"sha256":digest};staged[name]=expected[target.relative_to(root).as_posix()]
                nd.emit(proof/"candidate-hand-assets"/name,data)
        # Exact intent is declarations and requested modes only; checked
        # compiler author computes current real ABI, no host ABI invention.
        intent_data=nd.raw(repo/INTENT_PATH,digest=INTENT_SHA)
        intent=stage/"intent.json";nd.emit(intent,intent_data);intent.chmod(0o444)
        expected[intent.relative_to(root).as_posix()]={"bytes":len(intent_data),"sha256":sha(intent_data)}
    finally:
        stage.chmod(0o500);cmd.chmod(mode)
    req(all(expected[k]==v for k,v in previous.items()) and len(expected)==len(previous)+len(ASSET_SOURCES)+3
        and nd.census(root)==expected,"different original source and candidate asset inventory")
    check_source()
    nd.emit_json(proof/"EXACT-ORIGINAL-HAND-ASSETS.json",{"original_source":prior["source_census"],"added_candidate_inputs":staged,
        "intent_sha256":INTENT_SHA,"native_execution":False,"runtime_grant":False})

    PHASE="actual_checked_archived_owned_cut_manifest_author"
    report=proof/"actual-v11-author-report.json";manifest=stage/"adapters.json"
    author_env=dict(env,RG_OWNED_V11_ROOT=str(root),RG_OWNED_V11_SELECTOR=nd_full.SELECTOR,
        RG_OWNED_V11_INTENT=str(intent),RG_OWNED_V11_MANIFEST=str(manifest),RG_OWNED_V11_REPORT=str(report))
    author_argv=[str(x) for x in (go,"test","-p=2","-buildvcs=false","-mod=readonly","-count=1",
        "./internal/compiler","-run","^TestTypedIROwnedV11ActualArchiveCutAuthor$")]
    nd.emit_json(proof/"author.request.json",{"argv":author_argv,"cwd":str(repo),"environment":author_env})
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    started=time.monotonic_ns()
    try:
        try:result=subprocess.run(author_argv,cwd=repo,env=author_env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=2400,check=False)
        except subprocess.TimeoutExpired as exc:
            nd.emit(proof/"author.stdout",exc.stdout or b"");nd.emit(proof/"author.stderr",exc.stderr or b"")
            nd.emit_json(proof/"author.status.json",{"timed_out":True,"elapsed_ns":time.monotonic_ns()-started});raise
        nd.emit(proof/"author.stdout",result.stdout);nd.emit(proof/"author.stderr",result.stderr)
        nd.emit_json(proof/"author.status.json",{"exit":result.returncode,"elapsed_ns":time.monotonic_ns()-started,
            "stdout_sha256":sha(result.stdout),"stderr_sha256":sha(result.stderr)})
        if manifest.exists():
            req(not manifest.is_symlink() and stat.S_ISREG(manifest.lstat().st_mode),"different actual authored manifest physical identity")
            data=nd.raw(manifest);manifest.chmod(0o444)
            expected[manifest.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)}
            nd.emit(proof/"actual-v11-manifest.json",data)
    finally:stage.chmod(old_stage_mode)
    check_source()
    req(nd.effective(proof,"go-env-after-author",go,root,env)==profile,"different actual retained Go profile after author")
    req(report.is_file() and not report.is_symlink(),"actual author did not record structured source/operation report")
    authored=nd.object_json(nd.raw(report))
    req(authored["schema"]=="go2rust-owned-archive-cut-author-report/v1" and isinstance(authored["operations"],list)
        and isinstance(authored["startup"],list) and isinstance(authored["refusals"],list),"different actual checked archive author report")
    intent_doc=nd.object_json(intent_data)
    specs={x["id"]:x for x in intent_doc["adapters"]}
    rows=authored["operations"];seen=set()
    for row in rows:
        ident=row["id"];spec=specs.get(ident)
        req(spec is not None and ident not in seen and row["owner"]==spec["owner"] and row["function"]==spec["function"]
            and row["status"] in ("checked_source_abi_shape_only","refused","not_probed_source_acquisition_refused") and isinstance(row.get("detail",""),str),"different exact requested operation row")
        seen.add(ident)
        if row.get("source") is not None:
            actual_source=row["source"]
            req(all(actual_source[k]==spec[k] for k in ("id","function","go_file","go_sha256","declaration_sha256","body_sha256")),
                "different actual rejoined original declaration source row")
        if row["status"]=="checked_source_abi_shape_only":
            req(row.get("source") is not None and re.fullmatch(r"[0-9a-f]{64}",row.get("abi_sha256","")) is not None,
                "missing actual checked source/ABI receipt")
        elif row["status"]=="not_probed_source_acquisition_refused":
            req(row.get("source") is None and not row.get("abi_sha256"),"unprobed source row carries fake source/ABI")
    req(seen==set(specs),"missing independently requested operation in actual author report")
    startup=authored["startup"]
    if startup:
        checked=[x for x in startup if x["status"]=="checked_roster_not_execution_authority"]
        opaque=[x for x in startup if x["status"]=="opaque_export_startup_unprobed"]
        req(len(startup)==168 and len({x["package"] for x in startup})==168 and len(checked)==54 and len(opaque)==114
            and sum(x["checked_initializers"] for x in checked)==384 and sum(x["explicit_init_functions"] for x in checked)==8
            and all(x["checked_initializers"]==x["explicit_init_functions"]==0 for x in opaque),
            "different actual previously checked original startup roster; no execution authority")
    else:
        req(bool(authored["refusals"]) and all(x["status"]=="not_probed_source_acquisition_refused" for x in rows),
            "missing explicit global source acquisition refusal and unprobed roster")
    if not manifest.exists():
        # Exact measured source-stage refusal is valuable, but no IR,
        # generated output, startup authorization or caller parity follows.
        req(not authored.get("manifest_sha256") and bool(authored["refusals"]) and result.returncode==1,"different actual source-only refusal")
        nd.emit_json(proof/"RESULT.json",{"status":"AUTHOR_REFUSED","schema":"treedb-original-v11-owned-hybrid-attempt/v1",
            "actual_author_report":nd.record(report),"actual_requested_operations":len(specs),"rust_emitted":False,
            "native_reexecution":False,"original_source_rejoined":True,"provider_grant":False})
        return
    req(result.returncode==0 and not authored["refusals"] and all(x["status"]=="checked_source_abi_shape_only" for x in rows) and authored.get("manifest_sha256")==sha(nd.raw(manifest)),"different exact actual manifest author result")
    m=nd.object_json(nd.raw(manifest))
    actual={x["id"]:x for x in m["adapters"]}
    req(m["schema"]=="go2rust-manual-adapters/v11" and m["source_policy"]=="ordinary-archived-owned-cut-v1"
        and len(actual)==len(m["adapters"])==len(specs) and set(actual)==set(specs),"different actual V11 manifest operation roster")
    for ident,spec in specs.items():
        row=actual[ident]
        req(all(row[k]==spec[k] for k in spec if k!="abi_sha256") and re.fullmatch(r"[0-9a-f]{64}",row["abi_sha256"]) is not None,
            "different exact checked source/operation policy for "+ident)
    PHASE="build_current_explicit_archive_owned_compiler"
    for name in ("compiler-cache","compiler-gopath","compiler-modcache"):(work/name).mkdir()
    build_env=dict(env,GOCACHE=str(work/"compiler-cache"),GOPATH=str(work/"compiler-gopath"),GOMODCACHE=str(work/"compiler-modcache"))
    compiler=proof/"go2rust"
    nd.command(proof,"compiler-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly","-o",compiler,"."],repo,build_env,timeout=600)
    compiler_pin=nd.record(compiler);check_source()
    PHASE="actual_original_archived_owned_cut_ordinary_translation"
    argv=[str(x) for x in (compiler,"translate","--backend","typed-ir","--source",root,"--package",nd_full.SELECTOR,
        "--tests","omit","--postprocess","none","--manual-adapters",manifest,"--out",proof/"generated")]
    nd.emit_json(proof/"translation.request.json",{"argv":argv,"cwd":str(root),"environment":env})
    started=time.monotonic_ns();LAUNCHED=True
    try:
        result=subprocess.run(argv,cwd=root,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=2700,check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof/"translation.stdout",exc.stdout or b"");nd.emit(proof/"translation.stderr",exc.stderr or b"")
        nd.emit_json(proof/"translation.status.json",{"timed_out":True,"elapsed_ns":time.monotonic_ns()-started});raise
    nd.emit(proof/"translation.stdout",result.stdout);nd.emit(proof/"translation.stderr",result.stderr)
    nd.emit_json(proof/"translation.status.json",{"exit":result.returncode,"elapsed_ns":time.monotonic_ns()-started,
        "stdout_sha256":sha(result.stdout),"stderr_sha256":sha(result.stderr)})
    check_source();req(nd.record(compiler)==compiler_pin and nd.effective(proof,"go-env-after",go,root,env)==profile,
        "different actual current compiler/original source profile")
    output=proof/"generated"
    if result.returncode==0:
        req(output.is_dir() and not output.is_symlink(),"different successful generated output")
        physical=nd.census(output);nd.emit_json(proof/"GENERATED-PHYSICAL-CENSUS.json",physical)
        status="EMITTED";details={"generated_files":len(physical),"generated_census":nd.record(proof/"GENERATED-PHYSICAL-CENSUS.json")}
    else:
        req(result.returncode==2 and not output.exists(),"actual compiler refused with partial or unexpected generated output")
        diagnostics=[]
        for line in result.stderr.splitlines():
            try:row=nd.object_json(line)
            except (ValueError,TypeError):continue
            if isinstance(row,dict) and set(row)=={"code","path","line","column","detail"} and isinstance(row["detail"],str):
                diagnostics.append(row)
        req(len(diagnostics)==1,"missing exact structured current CLI refusal")
        diag=diagnostics[0]
        nested=None
        try:nested=nd.object_json(diag["detail"].encode())
        except (ValueError,TypeError):pass
        if isinstance(nested,dict) and nested.get("schema")=="go2rust-owned-archive-cut-refusal/v1":
            req(nested["stage"]=="source_prebind" and nested["emission"]=="refused_before_terminal_or_ir_grant"
                and isinstance(nested["operation_boundaries"],list) and isinstance(nested["source"],dict),"different actual owned cut boundary refusal")
            current_source=nested["source"]
            req(current_source["schema"]==authored["schema"] and current_source["startup"]==authored["startup"],
                "different actual source-prebind startup roster")
            source_rows=current_source["operations"];source_by_id={x["id"]:x for x in source_rows};prior_by_id={x["id"]:x for x in rows}
            req(len(source_rows)==len(source_by_id)==len(specs) and set(source_by_id)==set(prior_by_id),
                "missing actual source-prebind operation roster")
            for ident,row in source_by_id.items():
                first=prior_by_id[ident]
                req(all(row.get(k)==first.get(k) for k in ("owner","id","function","source","abi_sha256","status"))
                    and row["status"]=="checked_source_abi_shape_only","different actual rejoined shape-only source prebind row")
            boundaries=nested["operation_boundaries"]
            req(len(boundaries)==len(specs) and {x["id"] for x in boundaries}==set(specs),
                "missing actual independently requested boundary rows")
            for row in boundaries:
                first=source_by_id[row["id"]]
                req(all(row.get(k)==first.get(k) for k in ("owner","id","function","source","abi_sha256"))
                    and row["status"] in ("refused_unimplemented_executable_contract","refused") and bool(row.get("detail")),
                    "different actual explicit refused executable boundary row")
            nd.emit_json(proof/"ACTUAL-V11-BOUNDARY-REFUSAL.json",nested)
            details={"actual_cut_boundary_refusal":nd.record(proof/"ACTUAL-V11-BOUNDARY-REFUSAL.json")}
        else:
            nd.emit_json(proof/"ACTUAL-V11-GLOBAL-CLI-REFUSAL.json",diag)
            details={"actual_global_cli_refusal":nd.record(proof/"ACTUAL-V11-GLOBAL-CLI-REFUSAL.json")}
        status="TRANSLATION_REFUSED"
    nd.emit_json(proof/"RESULT.json",{"status":status,"schema":"treedb-original-v11-owned-hybrid-attempt/v1",
        "actual_author_report":nd.record(report),"actual_manifest":nd.record(manifest),"actual_requested_operations":len(specs),
        "compiler":compiler_pin,"native_reexecution":False,"original_source_rejoined":True,
        "rust_runtime_executed":False,"original_runtime_parity":False,**details})

if __name__=="__main__":
    import re
    try:main()
    except (OSError,ValueError,TypeError,KeyError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as exc:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(exc),"translation_launched":LAUNCHED},indent=2)+"\n")
        print("STOP: "+str(exc),file=sys.stderr);sys.exit(1)
