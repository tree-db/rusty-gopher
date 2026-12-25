#!/usr/bin/env python3
"""One selected diagnostic with the current qualified archive+manual-v1 compiler after #959.
Use only the prior DecodeHeader v1 body; omit nativeLittleEndian initializer unsupported in diagnostics.
Preserve exact prior source custody; no native or Rust replay."""
import argparse, hashlib, io, json, os, stat, subprocess, sys, time, types, zipfile
from pathlib import Path

FULL_NATIVE_DRIVER_SHA="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
FULL_NATIVE_ZIP=(73612657,"ceb5af461c62d5996dee7e213cd7f70a7bc7052dc9bc23a5e1f185a450155ba4")
PHASE="authenticate_prior_full_native_source"
PROOF=None
LAUNCHED=False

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

def manual(nd,repo,root,expected,proof):
    old=nd.object_json(nd.raw(repo/"testdata/typed_ir/treedb_page_meta_native/cmd/page_meta_probe/page-local-adapters.json",
        digest="86e6a67f457b422ce0a5a89d2baa95e434c3b1ddf66a30d19089905d12e8ba6f"))
    req(old["schema"]=="go2rust-manual-adapters/v3" and len(old["adapters"])==len(old["initializers"])==1
        and len(old["omissions"])==4,"different old page manifest")
    manifest={"schema":"go2rust-manual-adapters/v1","adapters":old["adapters"]}
    req(manifest["adapters"][0]["function"]=="DecodeHeader",
        "different bounded qualified hand bodies")
    cmd_dir=root/"cmd/readonly_full_probe"
    assets=repo/"testdata/typed_ir/treedb_page_wire_native/cmd/page_wire_probe"
    inputs={"page-local-adapters-diagnostic.json":(json.dumps(manifest,indent=2)+"\n").encode()}
    for row in (manifest["adapters"][0],):
        nd.raw(root/row["go_file"],digest=row["go_sha256"])
        inputs[row["rust_file"]]=nd.raw(assets/row["rust_file"],digest=row["rust_sha256"])
    old_mode=stat.S_IMODE(cmd_dir.lstat().st_mode);before=dict(expected)
    cmd_dir.chmod(old_mode|stat.S_IWUSR)
    try:
        for name,data in inputs.items():
            path=cmd_dir/nd.rel(name);rel=path.relative_to(root).as_posix()
            req(rel not in expected and not os.path.lexists(path),"manual input overlaps original source")
            nd.emit(path,data);path.chmod(0o444);nd.emit(proof/"manual-inputs"/name,data)
            expected[rel]={"bytes":len(data),"sha256":sha(data)}
    finally:
        cmd_dir.chmod(old_mode)
    req(len(expected)==len(before)+2 and all(expected[k]==v for k,v in before.items())
        and nd.census(root)==expected,"unexpected manual source custody changes")
    nd.emit_json(proof/"ACTUAL-DIAGNOSTIC-MANUAL-INPUTS.json",{
        "prior_source_count":len(before),"current_source_count":len(expected),"omissions":[],
        "added_manual_inputs":{name:expected[name] for name in sorted(set(expected)-set(before))},
        "provider_grant":False,"old_go_source_changed":False})
    return cmd_dir/"page-local-adapters-diagnostic.json"

def main():
    global PHASE,PROOF,LAUNCHED
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","native-artifact","latest-artifact","eight-artifact","preseed-artifact","evidence"):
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
    PHASE="restore_original_full_source_profile_and_v1_manual_body"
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
    nd.emit_json(proof/"CHANGED-AXIS.json",{"prior_pr":959,"prior_artifact":17849520302,
        "prior_artifact_sha256":"2d9d7a4a0ab0759c55124a50ca82a11865a342631adb28e4abfb2bd89629e476",
        "prior_report_sha256":"4e8d4607e623652694eb98bc723cbcd6812341ada777a47a1fb18baecf099e3d",
        "prior_global_source_refusal":"typed-ir source dependency outside selected main module: github.com/pierrec/lz4/v4/internal/lz4errors",
        "removed_manual_initializer":"nativeLittleEndian","manual_body":"DecodeHeader",
        "manual_schema":"go2rust-manual-adapters/v1","ordinary_archive_discovery_requested_profile":True,"native_execution":False,"provider_grant":False})
    manifest=manual(nd,repo,root,expected,proof);check_source()
    PHASE="build_current_generic_typed_compiler"
    for name in ("compiler-cache","compiler-gopath","compiler-modcache"):(work/name).mkdir()
    build_env=dict(env,GOCACHE=str(work/"compiler-cache"),GOPATH=str(work/"compiler-gopath"),
                   GOMODCACHE=str(work/"compiler-modcache"))
    compiler=proof/"go2rust"
    nd.command(proof,"compiler-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly","-o",compiler,"."],
        repo,build_env,timeout=600)
    compiler_pin=nd.record(compiler);check_source()
    PHASE="one_actual_full_ordinary_selected_diagnostic_translation"
    argv=[str(x) for x in (compiler,"translate","--backend","typed-ir","--source",root,"--package",nd_full.SELECTOR,
        "--tests","omit","--postprocess","none","--manual-adapters",manifest,"--diagnostics",proof/"diagnostics.json",
        "--diagnostic-scope","selected","--out",proof/"generated")]
    nd.emit_json(proof/"translation.request.json",{"argv":argv,"cwd":str(root),"environment":env})
    started=time.monotonic_ns();LAUNCHED=True
    try:
        result=subprocess.run(argv,cwd=root,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,
                              stderr=subprocess.PIPE,timeout=2700,check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof/"translation.stdout",exc.stdout or b"");nd.emit(proof/"translation.stderr",exc.stderr or b"")
        nd.emit_json(proof/"translation.status.json",{"timed_out":True,"elapsed_ns":time.monotonic_ns()-started})
        raise
    nd.emit(proof/"translation.stdout",result.stdout);nd.emit(proof/"translation.stderr",result.stderr)
    nd.emit_json(proof/"translation.status.json",{"exit":result.returncode,"elapsed_ns":time.monotonic_ns()-started,
        "stdout_sha256":sha(result.stdout),"stderr_sha256":sha(result.stderr)})
    check_source()
    req(nd.record(compiler)==compiler_pin and nd.effective(proof,"go-env-after",go,root,env)==profile,
        "different current compiler or source profile")
    output=proof/"generated";report=proof/"diagnostics.json"
    if result.returncode==0:
        req(output.is_dir() and not output.is_symlink() and not report.exists(),"different successful generated output")
        status="EMITTED";details={"generated_files":nd.census(output)}
    else:
        req(result.returncode==2 and report.is_file() and not output.exists(),
            "actual compiler stopped without complete ordinary diagnostic report")
        d=nd.object_json(nd.raw(report))
        req(d["scope"]=="selected" and isinstance(d["normal_failure"],dict) and isinstance(d["functions"],list)
            and isinstance(d["override_candidates"],list) and isinstance(d["summary"],dict),"different actual diagnostic report")
        rejects=[]
        for line in result.stderr.splitlines():
            try:
                candidate=nd.object_json(line)
            except (ValueError,TypeError):
                continue
            if set(candidate)==set(d["normal_failure"]):rejects.append(candidate)
        req(rejects==[d["normal_failure"]],"different actual structured CLI rejection and diagnostic normal_failure")
        status="REFUSED_WITH_DIAGNOSTICS"
        details={k:d.get(k) for k in ("schema","status","stage","normal_failure","global_failure","graph_state","summary")}
        details["report"]=nd.record(report);details["function_rows"]=len(d["functions"])
        details["override_candidates"]=len(d["override_candidates"])
    nd.emit_json(proof/"RESULT.json",{"schema":"original597-full-local-ordinary-diagnostic-attempt/v1",
        "status":status,"details":details,"compiler":compiler_pin,"actual_compiler_attempt_count":1,
        "native_execution":False,"rust_execution":False,"database_open":False,
        "dependency_capsule":False,"manual_manifest":"v1","provider_grant":False,"new_source_acquisition":False})
    print(status,json.dumps({k:v for k,v in details.items() if k!="generated_files"},sort_keys=True))

if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile,zipfile.LargeZipFile) as exc:
        if PROOF is not None:
            with (PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump({"phase":PHASE,"reason":str(exc),"actual_compiler_attempted":LAUNCHED,
                    "native_execution":False,"rust_execution":False},out,sort_keys=True)
                out.write("\n")
        print("STOP: "+str(exc),file=sys.stderr);raise SystemExit(1)
