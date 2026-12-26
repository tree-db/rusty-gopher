#!/usr/bin/env python3
"""Distinct corrected native auxiliary fixture, canonical production descriptor
ABI. Restore, never rebuild, both already-compiled unexecuted Rust test
harnesses from the measured prior failed native attempt. No historical
application/native replay, no public readonly user-root authority."""
import argparse,bisect,hashlib,io,json,os,shutil,stat,subprocess,sys,tomllib,types,zipfile,zlib
from pathlib import Path
from types import SimpleNamespace

OLD_HOST_SHA="8b4d1b94454e252e43ab8d1a491edcf846081f483e4122ac349681b87961e743"
SHARED_SOURCE_SHA="0b01bdcaa1723ae1e2e861559b93137b9ad39c2a038078b04dd9de8cbeb02f82"
SHARED_RUNTIME_SHA="9458c96f0886f110f96a2b589f034e54dfbb4ae85f5ca020d29706fffb69a30c"
CORRECTED_SOURCE="native_fixture_descriptor_be_test.go.txt"
CORRECTED_SOURCE_PIN=(11616,"58d659ad5d76d57e5b29f7c0a3fd0cc8e9497679d7c111e01f13451f528fb1c8")
ORIGINAL_DESCRIPTOR_SOURCE="engine/db/vacuum_collection_roots.go"
ORIGINAL_DESCRIPTOR_PIN={"bytes":94475,"sha256":"a881ac747a079aa21fd19cce9268b407ef7f9f65463691573f0991816da83288"}
FAILED_NATIVE_ARCHIVE=(223020773,"0808e2284f3fb34315183e2060012d2e9c963340a8f5bd2a84663e8ac522bc4b",957,
    "e7c49ffcce953d51f56a0dcf7e7647c02ea9857b2ef9d0359b771f46a307aa7b",351945220)
NATIVE_TEST="TestProjectedHasAuthenticAuxiliaryRoot"
PHASE="initial";PROOF=None;NATIVE_LAUNCHED=False

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(data):return hashlib.sha256(data).hexdigest()
def shared_pin(data):return {"bytes":len(data),"sha256":sha(data)}
def load_helper(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact retained source helper path")
    data=path.read_bytes();req(sha(data)==digest,"different exact helper source bytes")
    m=types.ModuleType(name);m.__file__=str(path)
    exec(compile(data,str(path),"exec"),m.__dict__)
    return m

def compile_native_fixture(ctx,work,assets):
    global PHASE
    nd=ctx.nd;proof=ctx.proof
    PHASE="compile_one_fresh_original_auxiliary_fixture_test_only"
    virt=ctx.root/"engine/db/projected_has_auxiliary_descriptor_be_fixture_test.go"
    req(virt.parent.resolve(strict=True)==virt.parent and not os.path.lexists(virt),"different fresh virtual original Go test fixture path")
    source=work/"native-fixture_test.go";nd.emit(source,assets["native_fixture_test.go.txt"]);source.chmod(0o444)
    # Exact measured fix: original test-only dependencies are outside this
    # one newly authored fixture. Official Go overlay deletion affects only
    # test selection; every physical original production/test byte stays.
    old_tests={name:pin for name,pin in ctx.expected.items() if Path(name).parent==Path("engine/db") and Path(name).name.endswith("_test.go")}
    actual_tests={p.relative_to(ctx.root).as_posix() for p in virt.parent.iterdir() if p.name.endswith("_test.go")}
    req(len(old_tests)==516 and set(old_tests)==actual_tests and "engine/db/leak_test.go" in old_tests,
        "different complete independently authenticated old original engine/db test roster")
    replace={}
    for name,pin in sorted(old_tests.items()):
        path=ctx.root/name
        req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode) and shared_pin(nd.raw(path))==pin,
            "different exact original physically retained unrelated test source")
        replace[str(path)]=""
    req(str(virt) not in replace,"different new authored fixture path overlaps old tests")
    replace[str(virt)]=str(source)
    overlay=work/"native-test-overlay.json";nd.emit_json(overlay,{"Replace":replace});overlay.chmod(0o444)
    nd.emit(proof/"ACTUAL-NATIVE-FIXTURE-SOURCE.go",assets["native_fixture_test.go.txt"])
    nd.emit(proof/"ACTUAL-NATIVE-FIXTURE-OVERLAY.json",nd.raw(overlay))
    nd.emit_json(proof/"ACTUAL-UNRELATED-ORIGINAL-TEST-OVERLAY-SELECTION.json",{
        "original_test_sources_physically_immutable":True,"original_production_source_changed":False,
        "exact_excluded_unrelated_original_test_source_pins":old_tests,
        "new_authored_test":str(virt),"new_dependency_acquisition":False,
        "actual_go_package_identity_required":"treedb.dev/engine/db"})
    PHASE="verify_actual_new_authored_test_only_package_selection"
    try:
        selected_raw,_=nd.command(proof,"actual-native-auxiliary-test-package-selection",[ctx.go,"list","-json","-mod=readonly",
            "-overlay",overlay,"./engine/db"],ctx.root,ctx.env,timeout=120)
        selected=nd.object_json(selected_raw)
        req(selected["ImportPath"]=="treedb.dev/engine/db" and selected["Name"]=="db" and selected["Dir"]==str(virt.parent)
            and selected["TestGoFiles"]==[virt.name] and not selected.get("XTestGoFiles") and not selected.get("CgoFiles")
            and not selected.get("Error") and not selected.get("DepsErrors") and not selected.get("Incomplete"),
            "different actual Go package identity or authored-only overlay test selection")
        production=selected["GoFiles"];req(production and len(production)==len(set(production)),"different actual selected production source names")
        for name in production:
            rel="engine/db/"+name
            req(Path(name).name==name and not name.endswith("_test.go") and rel in ctx.expected
                and shared_pin(nd.raw(ctx.root/rel))==ctx.expected[rel],"different actual unchanged selected original production source")
    finally:ctx.check_source();ctx.immutable_prior()
    nd.emit_json(proof/"ACTUAL-AUTHORED-ONLY-NATIVE-PACKAGE-SELECTION.json",{
        "actual_package":"treedb.dev/engine/db","actual_selected_production_files":production,
        "actual_selected_test_files":[virt.name],"actual_excluded_unrelated_original_test_count":len(old_tests),
        "physical_original_source_unchanged":True,"no_dependency_acquisition":True})
    PHASE="compile_one_fresh_original_auxiliary_fixture_test_only"
    binary=work/"actual-native-auxiliary-fixture.test"
    try:
        nd.command(proof,"actual-native-auxiliary-fixture-compile",[ctx.go,"test","-c","-p=2","-trimpath","-buildvcs=false","-mod=readonly",
            "-overlay",overlay,"-o",binary,"./engine/db"],ctx.root,ctx.env,timeout=900)
    finally:
        ctx.check_source();ctx.immutable_prior()
        req(nd.raw(source)==assets["native_fixture_test.go.txt"],"different immutable auxiliary fixture source")
    raw=nd.raw(binary);req(raw[:4]==b"\x7fELF","different actual fresh native test ELF")
    binary.chmod(0o500);nd.emit(proof/"actual-native-auxiliary-fixture-test-elf",raw)
    return binary,shared_pin(raw)


def restore_exact_harness_dependencies(a,runtime,repo,proof,work,crate):
    global PHASE
    PHASE="retained_exact_component_rust_dependency_union_no_new_acquisition"
    ndctx=runtime.module(repo/"scripts/verify/qualify-treedb-original597-vlog-owned-read.py",runtime.CODEC_HELPER_SHA)
    public=runtime.module(repo/"scripts/verify/qualify-treedb-original597-public-bounded.py",runtime.PUBLIC_HELPER_SHA)
    nd=SimpleNamespace(**ndctx);public["nd"]=nd
    raw=runtime.raw;READER_ZIP=runtime.READER_ZIP;LOCK_SHA=runtime.LOCK_SHA
    manifest=tomllib.loads(raw(crate/"Cargo.toml").decode("utf-8"))
    _,minsrc,min_before,codec_vendor,codec_before,_=nd.codec_custody(a,proof,work)
    req((crate/"../minlz-source").resolve(strict=True)==minsrc and crate.parent==minsrc.parent,
        "different exact physical sibling dependency resolution for unchanged manifest")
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
    empty=work/"empty-runtime-path";empty.mkdir()
    return SimpleNamespace(nd=nd,empty=empty,minsrc=minsrc,min_before=min_before,codec_vendor=codec_vendor,codec_before=codec_before,
        sha_vendor=sha_vendor,sha_before=sha_before,vendor=vendor,vendor_before=vendor_before)


FAILED_SELECTED_PINS={
    "actual-native-auxiliary-database/format.json":(551,"1310c2862340785af17bed513d8c442fe950da1b58a2fa0442ee7aca5de1bb70"),
    "actual-native-auxiliary-database/index.db":(262144,"cf9f80f40f6bdb2cd315a942cb05af2919796e6a8a8f6579fcf426db61e7afe6"),
    "actual-native-auxiliary-database/leaf_vlog/manifest.durable.0000000000000001.json":(343,"fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5"),
    "actual-native-auxiliary-database/leaf_vlog/value-l255-000001.log":(2969,"5d8941768e3b780a617765da1b59fbd1da407e42c4eb16bf2087744b0746fb69"),
    "actual-native-auxiliary-database/LOCK":(9,"f71d00c4d1f394386e8dbbf8150f3e5421704937786e0ec329fb1d0f1938b5d5"),
    "actual-native-auxiliary-database/vlog_ref_counts.meta":(144,"e26de37a27797661ae6a6d05535ed65451f27c50059715d00e7b3ae545c8decb"),
    "ACTUAL-OFFLINE-RUNNABLE-DEPENDENCY-SET.json":(5988,"3ba3480f742b4fa6ca5b080708b9fd36f49cbf63fc44ea22517b036d8cb372e2"),
    "AUXILIARY-COMPONENT-PHYSICAL-OWNERSHIP.json":(31310,"7c3ac8275b25d2521b066322ca6f38e88e5cf310fadfc9f23af35a0052330679"),
    "debug-actual-auxiliary-linked-source.json":(28834,"a077dcc3a9c853dc5174bb8ed6bab2ca5a5c4d42a07e71bcaa44cd57ff79fa48"),
    "debug-actual-auxiliary-test-elf":(25181248,"097065d0e39bb30543ce67eb51f8ce0105cd3ee1d6442813d1ef0a73474bf26a"),
    "debug-actual-auxiliary-test.d":(25054,"bc7cce169149e5eeb804c5c19a065e78baf72e27a42d2965c29d55b9fa8d48b3"),
    "debug-auxiliary-harness-build.request.json":(1080,"f0f9749615fbe7b7acbe20f3f2bac3b274c733479b52ca699a97766750dbf5ab"),
    "debug-auxiliary-harness-build.status.json":(286,"a8c9aad007fc76778d9ae68002953144324124815e32b7f97d7659fbbaacc813"),
    "debug-auxiliary-harness-build.stderr":(639214,"19292aa47b6f357b73214e8126d9bc84faad524ac4d9903b1f524c4fcbdb03b9"),
    "debug-auxiliary-harness-build.stdout":(31425,"d8bd662b132540c3f8ee00057667b6b3f762669414493effecc99c15ccfc632d"),
    "release-actual-auxiliary-linked-source.json":(28834,"a077dcc3a9c853dc5174bb8ed6bab2ca5a5c4d42a07e71bcaa44cd57ff79fa48"),
    "release-actual-auxiliary-test-elf":(2769256,"071659878d49e6f8537fddbb10ccba1030c95da6f498c261af4c75284474bf88"),
    "release-actual-auxiliary-test.d":(25058,"f1a34dd1b9b6f851d740bf4787fa72fceccadbb8aa30e7062044411c25277704"),
    "release-auxiliary-harness-build.request.json":(1097,"0f7dd233b924439d508637f0a07f46fba3660e87545d00b0e42720cb2f48071c"),
    "release-auxiliary-harness-build.status.json":(286,"6ee03e35f98fdaacd64d5ca8a26463c7ae454809d5231cf513d69c351a592d44"),
    "release-auxiliary-harness-build.stderr":(639203,"0d00bbf978337e5c1d5a42c1ab071d2615078881ba86c99d42e4f11b2ea7dc89"),
    "release-auxiliary-harness-build.stdout":(31619,"c851f9003c5b2e97647420de15f32f9b2410899e1277b705828e36898d30e565"),
}
def restore_failed_native_and_unexecuted_harnesses(shared,old,ctx,r,work,crate,census,assets,archive):
    global PHASE
    PHASE="retain_failed_distinct_native_partial_database_and_already_compiled_unexecuted_rust_harnesses"
    nd=ctx.nd;proof=ctx.proof
    retained=proof/"RETAINED-FAILED-LITTLE-ENDIAN-NATIVE-ATTEMPT";retained.mkdir()
    harnesses=[]
    with shared.exact_known_archive(archive,FAILED_NATIVE_ARCHIVE) as z:
        ix,rows=shared.archive_index(z,FAILED_NATIVE_ARCHIVE)
        req(sum(x["bytes"] for x in rows.values())==FAILED_NATIVE_ARCHIVE[4]
            and not any(n.startswith(("debug-actual-auxiliary-component.","release-actual-auxiliary-component.","debug-actual-auxiliary-comparison","release-actual-auxiliary-comparison")) for n in ix)
            and "RESULT.json" not in ix,"different actual prior failed native and unexecuted harness scope")
        def keep(name,digest=None):
            data=shared.member(z,ix,rows,name,digest);nd.emit(retained/name,data);return data
        stop=nd.object_json(keep("STOP.json","6e6415815aeae45a7461af2dbbae8fc07e607b91ec43a0934c26abf8fccec6f4"))
        req(stop=={"phase":"one_new_actual_original_native_auxiliary_fixture_and_oracle",
            "reason":"failed actual native stage: actual-native-auxiliary-fixture","actual_new_native_fixture_launched":True,
            "old_native_or_application_reexecution":False},"different exact measured failed prior native")
        native_status=nd.object_json(keep("actual-native-auxiliary-fixture.status.json","4adc34a2b57d3a7641fd71cf0d623922a104a0e55f165fc904aef618cd5e4112"))
        native_out=keep("actual-native-auxiliary-fixture.stdout","8737b91b0335675639767bf1487f050bf8b05a56d0b01adf6903e83f9f90c98a")
        native_err=keep("actual-native-auxiliary-fixture.stderr",sha(b""))
        req(native_status=={"exit":1,"stdout_sha256":sha(native_out),"stderr_sha256":sha(native_err)}
            and len(native_out)==219 and b"projected_has_auxiliary_fixture_test.go:124: capture queued root dependencies: page index out of bounds" in native_out,
            "different actual prior native source failure reason/status")
        keep("actual-native-auxiliary-fixture.request.json","ea5c55e1a2684f66498454417321452d20b853de1dbf63a076eaf935ca191a63")
        failed_elf=keep("actual-native-auxiliary-fixture-test-elf","06401a73d0d740951df00ca268622eb27b8b8c8aa205cd98565c090e119decf4")
        req(len(failed_elf)==23569287 and failed_elf.startswith(b"\x7fELF"),"different prior actually executed failed fixture binary")
        old_source=keep("RETAINED-SECOND-ACTUAL-AUXILIARY-COMPILE-STOP/ACTUAL-NATIVE-FIXTURE-SOURCE.go",old.FIXTURE_PINS["native_fixture_test.go.txt"][1])
        req(old_source==assets["native_fixture_test.go.txt"],"different exact prior authored failed fixture source")
        prefix="actual-native-auxiliary-database/"
        req({n for n in ix if n.startswith(prefix)}=={n for n in FAILED_SELECTED_PINS if n.startswith(prefix)},
            "different actual failed native partial DB physical file roster")
        for name,(size,digest) in FAILED_SELECTED_PINS.items():
            if name.startswith(prefix):
                data=keep(name,digest);req(len(data)==size,"different prior partial DB extent")
        physical_raw=keep("AUXILIARY-COMPONENT-PHYSICAL-OWNERSHIP.json",FAILED_SELECTED_PINS["AUXILIARY-COMPONENT-PHYSICAL-OWNERSHIP.json"][1])
        req(physical_raw==nd.raw(proof/"AUXILIARY-COMPONENT-PHYSICAL-OWNERSHIP.json"),
            "different actual prior/current exact test-only Rust ownership and source")
        comp_prefix="AUXILIARY-HAS-TEST-COMPONENT/"
        req({n[len(comp_prefix):] for n in ix if n.startswith(comp_prefix)}==set(census),"different prior exact test-only physical component roster")
        for name,pin in census.items():
            req(rows[comp_prefix+name]==pin and shared.member(z,ix,rows,comp_prefix+name)==nd.raw(crate/name),
                "different actual old/current Rust component bytes")
        old_deps=keep("ACTUAL-OFFLINE-RUNNABLE-DEPENDENCY-SET.json",FAILED_SELECTED_PINS["ACTUAL-OFFLINE-RUNNABLE-DEPENDENCY-SET.json"][1])
        req(bool(nd.object_json(old_deps)),"missing actual prior offline dependency solution")
        expected_component={n:p for n,p in census.items() if n.endswith(".rs")}
        for mode in ("debug","release"):
            def selected(name):
                size,digest=FAILED_SELECTED_PINS[name];data=keep(name,digest);req(len(data)==size,"different exact prior build member extent");return data
            request=nd.object_json(selected(mode+"-auxiliary-harness-build.request.json"))
            status=nd.object_json(selected(mode+"-auxiliary-harness-build.status.json"))
            stdout=selected(mode+"-auxiliary-harness-build.stdout");stderr=selected(mode+"-auxiliary-harness-build.stderr")
            req(status["exit"]==0 and status["stdout"]==shared_pin(stdout) and status["stderr"]==shared_pin(stderr)
                and request["cwd"]==str(crate) and request["argv"][1:3]==["test","--no-run"]
                and "--locked" in request["argv"] and "--offline" in request["argv"]
                and request["environment"]["CARGO_NET_OFFLINE"]=="true"
                and ("--release" in request["argv"])==(mode=="release"),"different exact prior successful actual test-only Cargo build")
            events=[json.loads(line) for line in stdout.splitlines()]
            matches=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")
                and x.get("profile",{}).get("test") is True and x.get("executable")]
            req(len(matches)==1 and matches[0]["fresh"] is False and len([x for x in events if x.get("reason")=="build-finished" and x.get("success") is True])==1,
                "different actual prior successful linker test artifact")
            artifact=matches[0];prior_exe=Path(artifact["executable"])
            req(prior_exe.is_absolute() and prior_exe.parent==work/"target"/mode/"deps" and str(prior_exe) in artifact["filenames"],
                "different actual prior Rust harness executable build identity")
            elf=selected(mode+"-actual-auxiliary-test-elf");dep_raw=selected(mode+"-actual-auxiliary-test.d")
            linked=nd.object_json(selected(mode+"-actual-auxiliary-linked-source.json"))
            req(elf.startswith(b"\x7fELF") and linked["component"]==expected_component and linked["direct_external_prerequisites"]=={},
                "different exact actual test harness ELF/component linked bytes")
            rules=[l for l in dep_raw.decode("utf-8").splitlines() if l.startswith(str(prior_exe)+": ")]
            req(len(rules)==1,"different exact earlier linked test dependency rule")
            inputs=rules[0].split(": ",1)[1].split();actual_component={};external={}
            for value in inputs:
                p=Path(value);req(".." not in p.parts and "." not in p.parts,"different earlier dependency path")
                physical=p if p.is_absolute() else crate/p
                req(physical.resolve(strict=True)==physical and physical.is_file(),"missing authenticated actual earlier linked dependency")
                data=old.runtime_raw(physical)
                if crate in physical.parents:
                    name=physical.relative_to(crate).as_posix();req(name in census and census[name]==shared_pin(data),"different component source bytes")
                    if name.endswith(".rs"):actual_component[name]=shared_pin(data)
                else:
                    req(r.minsrc in physical.parents or r.vendor in physical.parents,"different retained external source closure")
                    external[str(physical)]=shared_pin(data)
            req(len(inputs)==len(set(inputs)) and actual_component==linked["component"]
                and external==linked["direct_external_prerequisites"],"different exact prior build linked component and retained dependency physical hashes")
            path=retained/(mode+"-actual-auxiliary-test-elf")
            req(nd.raw(path)==elf,"different actual copied previously unexecuted harness binary")
            path.chmod(0o400)
            harnesses.append({"mode":mode,"exe":path,"binary":shared_pin(elf),"dep":shared_pin(dep_raw),
                "actual_linked_component_rust_files":len(actual_component),"actual_direct_external_prerequisites":len(external)})
        nd.emit_json(proof/"RETAINED-FAILED-NATIVE-RAW-MEMBER-PINS.json",rows)
    # One exact known large previous archive only; do not widen the ordinary
    # source/member limit. Whole authenticated failed job stays immutable.
    before=archive.stat()
    with archive.open("rb") as stream:raw=stream.read(FAILED_NATIVE_ARCHIVE[0]+1)
    after=archive.stat()
    req(len(raw)==FAILED_NATIVE_ARCHIVE[0] and sha(raw)==FAILED_NATIVE_ARCHIVE[1]
        and (before.st_dev,before.st_ino,before.st_size,before.st_mtime_ns)==(after.st_dev,after.st_ino,after.st_size,after.st_mtime_ns),
        "different exact prior failed native raw archive after full member verification")
    whole=proof/"RETAINED-FAILED-LITTLE-ENDIAN-NATIVE-ATTEMPT.zip"
    with whole.open("xb") as stream:stream.write(raw)
    whole.chmod(0o400)
    checked=whole.stat()
    req(whole.resolve(strict=True)==whole and stat.S_ISREG(whole.lstat().st_mode)
        and checked.st_size==FAILED_NATIVE_ARCHIVE[0],"different exact large prior archive immutable destination")
    with whole.open("rb") as stream:physical=stream.read(FAILED_NATIVE_ARCHIVE[0]+1)
    req(len(physical)==FAILED_NATIVE_ARCHIVE[0] and sha(physical)==FAILED_NATIVE_ARCHIVE[1],
        "different exactly bounded copied prior raw archive")
    del physical,raw
    whole_identity=(checked.st_dev,checked.st_ino,checked.st_size,checked.st_mtime_ns)
    nd.readonly(retained);prior_census=nd.census(retained);previous=ctx.immutable_prior
    def immutable():
        previous();old.check_component_dependencies(r)
        current=whole.stat()
        req(nd.census(retained)==prior_census and whole.resolve(strict=True)==whole
            and (current.st_dev,current.st_ino,current.st_size,current.st_mtime_ns)==whole_identity,
            "different retained failed native source/partial DB or previously compiled not-executed harness evidence")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    nd.emit_json(proof/"ACTUAL-REUSED-UNEXECUTED-RUST-HARNESSES.json",{
        "schema":"treedb-auxiliary-previously-built-unexecuted-rust-harness-custody/v1",
        "prior_failed_native_archive":{"bytes":FAILED_NATIVE_ARCHIVE[0],"sha256":FAILED_NATIVE_ARCHIVE[1]},
        "prior_failed_native_executed_once_exit":1,"prior_rust_harnesses_executed":False,
        "current_rust_compiler_or_cargo_reexecution":False,"exact_actual_prior_linked_component_and_dependencies_rejoined":True,
        "actual_harnesses":[{k:v for k,v in row.items() if k!="exe"} for row in harnesses]})
    return harnesses

def run_native_once(ctx,work,binary,binary_pin):
    global PHASE,NATIVE_LAUNCHED
    nd=ctx.nd;proof=ctx.proof;PHASE="one_new_actual_original_native_auxiliary_fixture_and_oracle"
    db=proof/"actual-native-auxiliary-database";db.mkdir()
    detached=work/"native-detached";detached.mkdir()
    exe=detached/"native-auxiliary-fixture.test";nd.emit(exe,nd.raw(binary));exe.chmod(0o500)
    req(shared_pin(nd.raw(exe))==binary_pin and not list(db.iterdir()),"different actual one fresh native fixture scope")
    tools=work/"native-empty-path";tools.mkdir();home=work/"native-home";home.mkdir();tmp=work/"native-tmp";tmp.mkdir()
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC","RG_HAS_AUX_FIXTURE_DIR":str(db)}
    NATIVE_LAUNCHED=True
    try:
        stdout,stderr=nd.command(proof,"actual-native-auxiliary-fixture",[exe,"-test.run=^"+NATIVE_TEST+"$","-test.v","-test.count=1"],
            detached,env,timeout=300,silent=False)
    finally:
        ctx.check_source();ctx.immutable_prior()
    receipts=prefixed_json(stdout,"AUX_HAS_FIXTURE_RECEIPT ")
    req(len(receipts)==1 and (b"--- PASS: "+NATIVE_TEST.encode()) in stdout and stdout.count(b"=== RUN   "+NATIVE_TEST.encode())==1,
        "different one actual original native fixture test receipt")
    receipt=receipts[0];snap=db_snapshot(nd,db)
    req(receipt["schema"]=="treedb-original-auxiliary-root-projected-has-fixture/v1"
        and receipt["public_readonly_user_root_claim"] is False and receipt["actual_stored_tombstone_count"]==1
        and receipt["actual_leaf_row_count"]==192,"different actual native auxiliary persisted tombstone census")
    root=receipt["actual_original_auxiliary_root_page_id"];user=receipt["original_user_root_page_id"];system=receipt["original_system_root_page_id"]
    total=receipt["original_checkpoint_total_pages"];sequence=receipt["original_commit_seq"]
    req(all(type(x) is int for x in (root,user,system,total,sequence)) and root>=2 and root<total
        and len({root,user,system})==3 and min(user,system)>=2 and max(user,system)<total and sequence>0
        and bytes.fromhex(receipt["descriptor_value_hex"])==root.to_bytes(8,"big"),
        "different exact native published auxiliary descriptor/metadata scope")
    candidates=[db/p for p in ("index.db","maindb/index.db") if (db/p).is_file()]
    req(len(candidates)==1,"different unique actual native auxiliary index location")
    index=nd.raw(candidates[0]);root_page=index[root*4096:(root+1)*4096]
    req(len(index)%4096==0 and total<=len(index)//4096 and len(root_page)==4096
        and int.from_bytes(root_page[:8],"little")==root and sha(root_page)==receipt["root_page_sha256"]
        and int.from_bytes(root_page[12:14],"little")==receipt["root_page_flags"]==0x9083
        and int.from_bytes(root_page[14:16],"little")==receipt["root_page_count"]>=2
        and int.from_bytes(root_page[8:12],"little")==receipt["root_page_checksum"]==zlib.crc32(root_page[:8]+b"\x00"*4+root_page[12:]),
        "different actual physical persisted compact auxiliary root page header/hash/checksum")
    children=receipt["children"];req(len(children)==receipt["root_page_count"],"different actual native child roster")
    separators=[];actual_rows={};tombstones=[]
    for i,child in enumerate(children):
        sep=bytes.fromhex(child["separator_hex"]);separators.append(sep)
        req(child["child_index"]==i and child["page_flags"]==0xf044 and child["page_count"]==len(child["rows"])>0
            and (child["value_ptr_file_id"]&0x7fffffff)>>23==255,
            "different native supported leaf-log child/page profile")
        for j,row in enumerate(child["rows"]):
            key=bytes.fromhex(row["key_hex"])
            req(key not in actual_rows and row["row"]==j and type(row["flags"]) is int and 0<=row["flags"]<=255
                and type(row["revision"]) is int,"different actual unique native physical row")
            actual_rows[key]=(i,j,row)
            if row["flags"]&2:tombstones.append((key,row))
        keys=[bytes.fromhex(row["key_hex"]) for row in child["rows"]]
        req(keys==sorted(keys) and len(keys)==len(set(keys)) and keys[0]>=sep,"different actual native ordered leaf interval")
    req(separators[0]==b"" and separators==sorted(set(separators))
        and set(actual_rows)=={f"aux-has/key/{i:04d}".encode() for i in range(192)}
        and len(tombstones)==1 and tombstones[0][0]==b"aux-has/key/0075" and tombstones[0][1]["revision"]==41,
        "different exact actual persisted native tombstone and unique source fixture keys")
    for key,(i,j,row) in actual_rows.items():
        req(i==bisect.bisect_right(separators,key)-1
            and row["revision"]==(41 if key==b"aux-has/key/0075" else 1000+int(key[-4:])),
            "different actual native physical leaf membership/revision")
    probes={bytes.fromhex(x["key_hex"]):x for x in receipt["actual_original_tree_probes"]}
    expected_keys={b"aux-has/key/0000",b"aux-has/key/0001",b"aux-has/key/0075",b"aux-has/key/0075x",b"aux-has/key/9999"}
    req(len(probes)==len(receipt["actual_original_tree_probes"])==5 and set(probes)==expected_keys,"different actual native probe roster")
    for key,p in probes.items():
        found=key in actual_rows
        flags=actual_rows[key][2]["flags"] if found else None
        req(p["actual_get_entry_found"] is found and p["actual_err_key_not_found_identity"] is (not found)
            and p["actual_has_error_nil"] is True and p["actual_has"] is (found and not bool(flags&2))
            and (not found or p["flags"]==flags and p["revision"]==actual_rows[key][2]["revision"]),
            "different actual native original Tree.Has/GetEntry vs persisted physical flags")
    nd.readonly(db);req(db_snapshot(nd,db)==snap,"different native auxiliary DB while freezing")
    nd.emit_json(proof/"ACTUAL-NATIVE-AUXILIARY-ROOT-RECEIPT.json",receipt)
    nd.emit_json(proof/"ACTUAL-NATIVE-AUXILIARY-DB-FREEZE.json",snap)
    authority={"RG_HAS_AUX_ROOT_PAGE":str(root),"RG_HAS_AUX_USER_ROOT":str(user),"RG_HAS_AUX_SYSTEM_ROOT":str(system),
        "RG_HAS_AUX_COMMIT_SEQ":str(sequence),"RG_HAS_AUX_TOTAL_PAGES":str(total),"RG_HAS_AUX_ROOT_SHA256":receipt["root_page_sha256"]}
    nd.emit_json(proof/"ACTUAL-AUXILIARY-ROOT-IDENTITY-INPUT-ONLY.json",authority)
    return db,snap,authority,receipt,probes,actual_rows,separators


def retain_measured_prior_harness_link_stop(shared,ctx,work,archive):
    expected=(60694527,"756bbe1ed12df1069376a7f02d37548d061e68cda6d4c775b5153355613143ea",894,
        "80c039a3b11f715b32b9e08a5c3c0d7f11dd9282e3dc42852b9f5c90f6abb3d8",185318018)
    with shared.exact_known_archive(archive,expected) as z:
        ix,rows=shared.archive_index(z,expected)
        raw=shared.member(z,ix,rows,"STOP.json","ee3b2bd35a7e45c0d23ddc53482ea83900602ffd539b9ce71d5f9ae6fc758cec")
        stop=ctx.nd.object_json(raw)
        req(len(raw)==345 and stop["phase"]=="retain_failed_distinct_native_partial_database_and_already_compiled_unexecuted_rust_harnesses"
            and stop["reason"]=="different exact actual test harness ELF/component linked bytes"
            and stop["actual_distinct_corrected_native_fixture_launched"] is False
            and stop["prior_failed_native_reexecution"] is False and stop["old_native_or_application_reexecution"] is False
            and not any(n.startswith(("actual-native-auxiliary-fixture-compile","actual-native-auxiliary-fixture.request",
                "actual-native-auxiliary-database/","debug-actual-auxiliary-component.","release-actual-auxiliary-component.")) for n in ix),
            "different exact measured previous harness-link guard refusal before new corrected native")
        link=shared.member(z,ix,rows,"RETAINED-FAILED-LITTLE-ENDIAN-NATIVE-ATTEMPT/debug-actual-auxiliary-linked-source.json",
            "a077dcc3a9c853dc5174bb8ed6bab2ca5a5c4d42a07e71bcaa44cd57ff79fa48")
        linked=ctx.nd.object_json(link)
        req(len(link)==28834 and len(linked["component"])==172 and linked["direct_external_prerequisites"]=={},
            "different actual earlier test-harness .d component-only direct prerequisite map")
        earlier=shared.member(z,ix,rows,"RETAINED-CORRECTED-PRE-NATIVE-BYTE-PIN-STOP.zip","58ac43831626c0d4165b286f3d47f4498c54e040d784f949ac4e8ed1ccb4c881")
        req(len(earlier)==19785829,"different exact previous nested corrected pre-native UTF8 pin STOP")
        leaf=work/"prior-corrected-byte-pin-stop.zip";ctx.nd.emit(leaf,earlier);leaf.chmod(0o400)
        ctx.nd.emit(ctx.proof/"RETAINED-CORRECTED-HARNESS-LINK-STOP.json",raw)
        ctx.nd.emit_json(ctx.proof/"RETAINED-CORRECTED-HARNESS-LINK-RAW-PINS.json",rows)
    body=ctx.nd.raw(archive,expected[0],expected[1]);path=ctx.proof/"RETAINED-CORRECTED-HARNESS-LINK-STOP.zip"
    ctx.nd.emit(path,body);path.chmod(0o400)
    return leaf

def retain_measured_corrected_pre_native_stop(shared,ctx,archive):
    expected=(19785829,"58ac43831626c0d4165b286f3d47f4498c54e040d784f949ac4e8ed1ccb4c881",482,
        "ae7d65eee71341d0e1ee95d681ff53c79cfad653b2e1cde00743534ed2259287",106819457)
    with shared.exact_known_archive(archive,expected) as z:
        ix,rows=shared.archive_index(z,expected)
        raw=shared.member(z,ix,rows,"STOP.json","afa49a4593bec01419abe5c3ca90290af9ca5e78dc313f69e87e373a9641389b")
        stop=ctx.nd.object_json(raw)
        req(len(raw)==324 and stop["phase"]=="exact_distinct_corrected_native_fixture_and_prior_component_source"
            and stop["reason"]=="different exact original production collection descriptor source/ABI"
            and stop["actual_distinct_corrected_native_fixture_launched"] is False
            and stop["prior_failed_native_reexecution"] is False and stop["old_native_or_application_reexecution"] is False
            and not any(n.startswith(("actual-native-auxiliary-fixture-compile","actual-native-auxiliary-fixture.request",
                "actual-native-auxiliary-database/","debug-actual-auxiliary-component.","release-actual-auxiliary-component.")) for n in ix),
            "different exact prior corrected pre-native physical UTF8 pin refusal")
        ctx.nd.emit(ctx.proof/"RETAINED-CORRECTED-PRE-NATIVE-BYTE-PIN-STOP.json",raw)
        ctx.nd.emit_json(ctx.proof/"RETAINED-CORRECTED-PRE-NATIVE-BYTE-PIN-RAW-PINS.json",rows)
    body=ctx.nd.raw(archive,expected[0],expected[1])
    ctx.nd.emit(ctx.proof/"RETAINED-CORRECTED-PRE-NATIVE-BYTE-PIN-STOP.zip",body)
    (ctx.proof/"RETAINED-CORRECTED-PRE-NATIVE-BYTE-PIN-STOP.zip").chmod(0o400)

def main():
    global PHASE,PROOF,NATIVE_LAUNCHED,db_snapshot,prefixed_json
    initial=argparse.ArgumentParser(add_help=False);initial.add_argument("--repository",type=Path,required=True)
    early,_=initial.parse_known_args();repo=early.repository.resolve(strict=True);tools=repo/"scripts/verify"
    old=load_helper(tools/"qualify-treedb-original-projected-has-auxiliary-tombstone.py",OLD_HOST_SHA,"qualified_prior_auxiliary_test_only_helpers")
    shared=load_helper(tools/"qualify-treedb-original-observer-maintained.py",SHARED_SOURCE_SHA,"original_source_custody")
    runtime=load_helper(tools/"verify-treedb-original-observer-only-rust.py",SHARED_RUNTIME_SHA,"retained_actual_dependency_custody")
    db_snapshot=old.db_snapshot;prefixed_json=old.prefixed_json
    p=argparse.ArgumentParser(description=__doc__);shared.add_retained_observer_source_arguments(p)
    for name in ("projected-source-artifact","codec-artifact","sha-artifact","reader-artifact","prior-failed-native-artifact","prior-corrected-harness-link-stop"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    try:
        ctx=shared.prepare_retained_observer_inputs(a);PROOF=ctx.proof;proof=ctx.proof;nd=ctx.nd
        work=proof.with_name("original-projected-auxiliary-has-component-work")
        req(work.parent==proof.parent and not os.path.lexists(work),"different fresh corrected component scratch");work.mkdir()
        earlier=retain_measured_prior_harness_link_stop(shared,ctx,work,a.prior_corrected_harness_link_stop)
        retain_measured_corrected_pre_native_stop(shared,ctx,earlier)
        PHASE="exact_distinct_corrected_native_fixture_and_prior_component_source"
        fixture=repo/old.FIXTURE;assets={}
        req(fixture.resolve(strict=True)==fixture,"different exact explicit auxiliary fixture directory")
        for name,(size,digest) in old.FIXTURE_PINS.items():
            data=nd.raw(fixture/name,size,digest);req(len(data)==size and sha(data)==digest,"different exact earlier unchanged fixture asset");assets[name]=data
        corrected=nd.raw(fixture/CORRECTED_SOURCE,CORRECTED_SOURCE_PIN[0],CORRECTED_SOURCE_PIN[1])
        req(len(corrected)==CORRECTED_SOURCE_PIN[0] and sha(corrected)==CORRECTED_SOURCE_PIN[1]
            and corrected!=assets["native_fixture_test.go.txt"]
            and b"encodeCollectionRootDescriptorRootID(root)" in corrected
            and b"decodeCollectionRootDescriptorRootIDs(descriptorKey,descriptor,false)" in corrected,
            "different exact distinct corrected originally authored native fixture")
        descriptor=nd.raw(ctx.root/ORIGINAL_DESCRIPTOR_SOURCE)
        req(ctx.expected[ORIGINAL_DESCRIPTOR_SOURCE]==ORIGINAL_DESCRIPTOR_PIN==shared_pin(descriptor)
            and b"func encodeCollectionRootDescriptorRootID(rootID uint64) []byte" in descriptor
            and b"func decodeCollectionRootDescriptorRootIDs(key, val []byte, allowList bool) ([]uint64, error)" in descriptor,
            "different exact original production collection descriptor source/ABI")
        nd.emit_json(proof/"EXACT-AUXILIARY-COMPONENT-FIXTURE-PINS.json",{name:shared_pin(raw) for name,raw in sorted(assets.items())})
        nd.emit_json(proof/"ACTUAL-DISTINCT-CORRECTED-NATIVE-FIXTURE-SOURCE.json",{
            "prior_failed_fixture_source":shared_pin(assets["native_fixture_test.go.txt"]),
            "new_distinct_corrected_fixture_source":shared_pin(corrected),
            "actual_original_production_descriptor_source":ORIGINAL_DESCRIPTOR_PIN,
            "new_source_artifact_path":CORRECTED_SOURCE,
            "actual_original_production_encoder":"encodeCollectionRootDescriptorRootID",
            "actual_original_production_decoder":"decodeCollectionRootDescriptorRootIDs",
            "descriptor_byte_order":"big","raw_page_header_byte_order_unchanged":"little",
            "prior_native_or_application_reexecution":False})
        PHASE="retain_prior_actual_projected_source_no_reemission"
        prior,prior_census=old.restore_actual_projected_source(shared,runtime,ctx,a.projected_source_artifact)
        PHASE="stage_exact_unchanged_test_only_rust_component"
        crate,census=old.stage_component(shared,ctx,prior,prior_census,assets)
        crate=old.stage_component_for_relative_cargo(shared,ctx,work,crate,census)
        dependencies=restore_exact_harness_dependencies(a,runtime,repo,proof,work,crate)
        harnesses=restore_failed_native_and_unexecuted_harnesses(shared,old,ctx,dependencies,work,crate,census,assets,a.prior_failed_native_artifact)
        # Only this materially corrected new Go fixture is compiled. The
        # earlier failed Go ELF and both prior Rust harnesses are immutable.
        new_assets=dict(assets);new_assets["native_fixture_test.go.txt"]=corrected
        binary,binary_pin=compile_native_fixture(ctx,work,new_assets)
        req(binary_pin!={"bytes":23569287,"sha256":"06401a73d0d740951df00ca268622eb27b8b8c8aa205cd98565c090e119decf4"},
            "different genuine corrected native fixture binary required")
        db,snap,authority,receipt,probes,rows,separators=run_native_once(ctx,work,binary,binary_pin)
        PHASE="first_actual_executions_of_retained_already_compiled_unexecuted_rust_harnesses"
        profiles=old.run_component(ctx,dependencies,proof,work,crate,census,harnesses,db,snap,authority,receipt,probes,rows,separators)
        ctx.immutable_prior()
        with (proof/"RETAINED-FAILED-LITTLE-ENDIAN-NATIVE-ATTEMPT.zip").open("rb") as stream:prior_raw=stream.read(FAILED_NATIVE_ARCHIVE[0]+1)
        req(len(prior_raw)==FAILED_NATIVE_ARCHIVE[0] and sha(prior_raw)==FAILED_NATIVE_ARCHIVE[1],
            "different full raw prior failed native archive at current proof completion")
        nd.emit_json(proof/"RESULT.json",{"schema":"treedb-actual-auxiliary-persisted-tombstone-projected-has-corrected-descriptor-component/v1","status":"PASS",
            "actual_distinct_corrected_native_fixture_and_oracle_runs":1,"actual_prior_failed_native_executed_once_exit":1,
            "prior_failed_native_reexecuted":False,"actual_previously_compiled_unexecuted_rust_harnesses_reused":True,
            "actual_go_free_test_harness_profiles":profiles,"current_rust_compiler_or_cargo_executed":False,
            "prior_projected_generated_source_immutable":True,"prior_projected_compiler_translation_reexecuted":False,
            "prior_native_or_application_or_provider_tests_reexecuted":False,
            "actual_original_native_auxiliary_root_publication":True,"actual_original_auxiliary_root_page_id":receipt["actual_original_auxiliary_root_page_id"],
            "actual_original_user_root_page_id":receipt["original_user_root_page_id"],"public_readonly_user_root_claim":False,
            "actual_native_persisted_tombstone_count":1,"actual_native_persisted_row_count":192,
            "actual_native_original_tree_has_getentry_probe_count":5,"actual_rust_checksum_mode_probe_count_per_profile":10,
            "actual_generated_original_owner_guard_controls_per_profile":3,"actual_user_value_record_reads":0,
            "actual_complete_grouped_generated_initializer_frames_executed_per_profile":2,
            "actual_selected_generated_initializer_globals_per_profile":23,"original_unentered_or_opaque_startup_executed":False,
            "prior_original_main_executed":False,"actual_auxiliary_database_immutable_after_native":True,
            "expected_native_results_supplied_to_rust":False,"universal_original_startup_equivalence":False,
            "actual_corrected_native_test_elf":binary_pin})
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        where=PROOF or shared.PROOF
        if where is not None:(where/"STOP.json").write_text(json.dumps({"phase":PHASE if PROOF else shared.PHASE,
            "reason":str(e),"actual_distinct_corrected_native_fixture_launched":NATIVE_LAUNCHED,
            "prior_failed_native_reexecution":False,"old_native_or_application_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
if __name__=="__main__":main()
