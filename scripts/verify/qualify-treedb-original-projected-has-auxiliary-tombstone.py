#!/usr/bin/env python3
"""One fresh native original auxiliary-root oracle and two new Go-free
test-only projected Has components. Never public readonly.Open on an auxiliary
root, never execute an earlier application, native or Rust test binary."""
import argparse,bisect,hashlib,io,json,os,shutil,stat,subprocess,sys,tomllib,types,zipfile,zlib
from pathlib import Path
from types import SimpleNamespace

SHARED_SOURCE_SHA="0b01bdcaa1723ae1e2e861559b93137b9ad39c2a038078b04dd9de8cbeb02f82"
SHARED_RUNTIME_SHA="9458c96f0886f110f96a2b589f034e54dfbb4ae85f5ca020d29706fffb69a30c"
PRIOR_SOURCE=(112272185,"e046b30dcfaf0a47e0c98fd1aad972cf409eb6882e9e13604ca35e53a70ca436",928,
    "6f21dca8d99db036eb8cdbc4f5a834a9d0836f1ac02b76ecfb955857f7f35b74",269707795)
PRIOR_CENSUS="3503c3a9f1bb2062efade6ab469ddcf104630ecb7ff33fe90687c719f0a6dcf8"
PRIMARY="go2rust-archived-owned-projected-methods-experiment.json"
PRIMARY_SHA="e792dff4752f3093328af28d032436d2def8aaa89ebde5c7611a1332b33e95b7"
LEDGER="go2rust-archived-owned-projected-methods-ownership.json"
LEDGER_SHA="1e7e8815822157f0efbbeef7102f31847446259f71b53985bad4b4e2f96d724d"
FIXTURE="testdata/typed_ir/treedb_readonly_original_projected_methods/auxiliary_component/"
FIXTURE_PINS={
    "native_fixture_test.go.txt":(11284,"c1a0a9bd6d8248a3d4db1342448e1d71a22e933974b620d2adbd891909cc0b50"),
    "root_scope.rs":(452,"09bf2eb865fb7fe0e2d2e343bdcc4ac7f172b996d4bdf367790ed107958accd9"),
    "reader_scope.rs":(2905,"bdec8cf0c10343bed4e6f8aef1c626b84a019056ef5df25ad8432ddc02612485"),
    "hand_scope.rs":(964,"959c77da990275743c2ae21476ea6a9ae151f7061138d1a30ce4b29686224e8c"),
    "test_driver.rs":(7516,"ac8a31b82e69108e35c5d68efa55a3792d0c40da77929702ff72efbe3cdbadf6"),
}
TREE_FRAME=("src/go/internal/tree/charged_projection.rs",5245,"32ec879be58b9f1f707bfc252730450c052e960bd86cdfd1aa604072c3abf730",
    1115,5186,"11e096b4921b7c0f1bdd46a8e561f0d3281d28c224ebba9a0d76dadf213db72f","crate::ir_pkg_53_g_tree::s_32_g_init_vars_53",10)
READONLY_FRAME=("src/go/readonly/readonly.rs",10077,"765a8290a5d9501a8e28b5f74a62452c32c62fd94cd4dc05da7fbebcaca3bd76",
    1720,8986,"3d965816e265b2e9655d33aa8a0bbd103adfe2fe1c8d58ccf1ef637cf164e703","crate::ir_pkg_54_g_readonly::s_33_g_init_vars_54",13)
OWNER_SPAN=("src/go/readonly/readonly.rs",9171,9868,"0c6f0a9b9818d5e0718f9ee157ed70c205ea96d5c31a76422c828baebb9d562d")
CHILD_SPAN=("src/go/internal/tree/tree.rs",289,4018,"1e7b1c35b316b17b79816531598a3b457c0d67e1ba4b273b2e8f31602278dbe6")
MAIN_SHA="c51eb5fa1703f96e09c4efad6270cd1bb5e75f473e3d80ad73be6d6a8fb2e442"
TEST_NAME="auxiliary_has_component::actual_auxiliary_persisted_tombstone_generated_has"
NATIVE_TEST="TestProjectedHasAuthenticAuxiliaryRoot"
PHASE="initial";PROOF=None;NATIVE_LAUNCHED=False

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(data):return hashlib.sha256(data).hexdigest()
def load_helper(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact helper physical path")
    raw=path.read_bytes();req(sha(raw)==digest,"different exact helper bytes")
    m=types.ModuleType(name);m.__file__=str(path);exec(compile(raw,str(path),"exec"),m.__dict__)
    return m
def replace_exact(data,old,new):
    req(data.count(old)==1,"different exact prior source transform anchor")
    return data.replace(old,new)

def restore_actual_projected_source(shared,runtime,ctx,archive):
    nd=ctx.nd;proof=ctx.proof;prior=proof/"RETAINED-ACTUAL-PROJECTED-CRATE"
    with shared.exact_known_archive(archive,PRIOR_SOURCE) as z:
        ix,rows=shared.archive_index(z,PRIOR_SOURCE)
        census_raw=shared.member(z,ix,rows,"GENERATED-PROJECTED-METHODS-PHYSICAL-CENSUS.json",PRIOR_CENSUS)
        census=nd.object_json(census_raw);prefix="generated-projected-methods/"
        req(len(census)==178 and sum(name.endswith(".rs") for name in census)==171
            and {name[len(prefix):] for name in ix if name.startswith(prefix)}==set(census),
            "different exact original projected actual emitted crate roster")
        for name,pin in sorted(census.items()):
            data=shared.member(z,ix,rows,prefix+name);req(shared.pin(data)==pin,"different prior actual source leaf")
            nd.emit(prior/name,data)
        result=nd.object_json(shared.member(z,ix,rows,"RESULT.json","0ac3b67971e100d351bdb5fdb8ad71d44521292355946f7296ee5cbeb000022c"))
        req(result["status"]=="PROJECTED_METHODS_SOURCE_EMITTED_NOT_EXECUTED" and result["rust_emitted"] is True
            and result["actual_primary_receipt"]["sha256"]==PRIMARY_SHA and result["actual_ownership_ledger"]["sha256"]==LEDGER_SHA
            and result["actual_generated_census"]["sha256"]==PRIOR_CENSUS and result["actual_retained_manual_count"]==12
            and result["actual_projected_lower_hand"]=="go.method/v1:treedb.dev/internal/tree#Tree.GetEntry"
            and result["native_reexecution"] is False and result["prior_rust_reexecution"] is False,
            "different exact prior genuine projected source result scope")
        nd.emit(proof/"RETAINED-ACTUAL-PROJECTED-SOURCE-RESULT.json",shared.member(z,ix,rows,"RESULT.json"))
        nd.emit_json(proof/"RETAINED-ACTUAL-PROJECTED-SOURCE-RAW-PINS.json",rows)
    req(nd.census(prior)==census,"different exact prior actual immutable source crate")
    runtime.validate_actual_runnable_source(prior,census,PRIMARY_SHA,LEDGER_SHA,True)
    nd.emit(proof/"RETAINED-ACTUAL-PROJECTED-CENSUS.json",census_raw)
    nd.readonly(prior)
    old=ctx.immutable_prior
    def immutable():
        old()
        req(nd.census(prior)==census,"different immutable prior actual projected source")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    return prior,census

def stage_component(shared,ctx,prior,census,assets):
    nd=ctx.nd;proof=ctx.proof;crate=proof/"AUXILIARY-HAS-TEST-COMPONENT"
    for name,pin in sorted(census.items()):
        if name in (PRIMARY,LEDGER):continue
        data=nd.raw(prior/name);req(shared.pin(data)==pin,"different exact prior source copy")
        nd.emit(crate/name,data)
    main=nd.raw(crate/"src/main.rs");req(len(main)==4023 and sha(main)==MAIN_SHA,"different prior actual generated main")
    frames=[]
    for name,size,digest,start,end,frame_digest,symbol,count in (TREE_FRAME,READONLY_FRAME):
        raw=nd.raw(crate/name)
        req(len(raw)==size and sha(raw)==digest and sha(raw[start:end])==frame_digest
            and main.count((symbol+"();").encode())==1,"different actual prior selected grouped generated initializer frame")
        frame=raw[start:end]
        req(frame.count(b".store(")==count and b".load()" not in frame,
            "different actual selected grouped generated local initializer stores")
        frames.append({"actual_source":name,"source_sha256":digest,"frame_start":start,"frame_end":end,
            "frame_sha256":frame_digest,"actual_symbol":symbol,"exact_generated_local_store_count":count})
    for name,start,end,digest in (OWNER_SPAN,CHILD_SPAN):
        req(sha(nd.raw(crate/name)[start:end])==digest,"different actual original generated Has method span")
    root=nd.raw(crate/"src/root_read.rs")
    root=replace_exact(root,b"pub(crate) fn decode_children(index:&[u8],root:Selected,key_budget:usize)->R<Vec<Child>>{\n    let p=page(index,root.user)?;",
        b"pub(crate) fn decode_children(index:&[u8],root:Selected,key_budget:usize)->R<Vec<Child>>{\n    decode_children_from_page(index,root.user,key_budget)\n}\nfn decode_children_from_page(index:&[u8],root_id:u64,key_budget:usize)->R<Vec<Child>>{\n    let p=page(index,root_id)?;")+assets["root_scope.rs"]
    reader=nd.raw(crate/"src/reader.rs")
    reader=replace_exact(reader,b"    #[cfg(test)] read_trace:Mutex<Vec<ReadPtr>>,",
        b"    #[cfg(test)] read_trace:Mutex<Vec<ReadPtr>>,\n    #[cfg(test)] auxiliary_completed_reads:Mutex<Vec<(ReadPtr,[u8;32])>>,")
    reader=replace_exact(reader,b"            #[cfg(test)] read_trace:Mutex::new(Vec::new())})",
        b"            #[cfg(test)] read_trace:Mutex::new(Vec::new()),\n            #[cfg(test)] auxiliary_completed_reads:Mutex::new(Vec::new())})")
    reader=replace_exact(reader,b"        read_owned_before(&self.owner,p,self.opts.verify_checksums,max_rec,i64::MAX as u64,\n            self.opts.max_record_bytes,self.opts.max_decoded_bytes,frontier).map_err(other)",
        b"        let result=read_owned_before(&self.owner,p,self.opts.verify_checksums,max_rec,i64::MAX as u64,\n            self.opts.max_record_bytes,self.opts.max_decoded_bytes,frontier).map_err(other)?;\n        #[cfg(test)] {\n            use sha2::{Digest,Sha256};\n            self.auxiliary_completed_reads.lock().map_err(other)?.push((p,Sha256::digest(&result).into()));\n        }\n        Ok(result)")+assets["reader_scope.rs"]
    hand=nd.raw(crate/"src/hand_operations.rs")
    hand=replace_exact(hand,b"pub(crate) fn lookup_entry_flags(db:&Database,key:Option<&[u8]>)->Outcome<EntryFlagsLookup,RootRole>{",
        b"pub(crate) fn lookup_entry_flags(db:&Database,key:Option<&[u8]>)->Outcome<EntryFlagsLookup,RootRole>{\n    #[cfg(test)] AUXILIARY_LOWER_CALLS.with(|n|n.set(n.get()+1));")+assets["hand_scope.rs"]
    for name,data,digest in (("src/root_read.rs",root,"85fbed109a9b01a940e30c08d35971573f4f5286065b92eaa9c5e42e26e9b92c"),
        ("src/reader.rs",reader,"a81492321eece98466584bce9b3048cda2cbc58f13bad758b6878817097b2a1f"),
        ("src/hand_operations.rs",hand,"f4981e9a650388472fe71e78189e445cf1cb7a1f06dd14b9325c59b6540360c2")):
        req(sha(data)==digest,"different exact held test-only component overlay "+name)
        path=crate/name;path.write_bytes(data)
    (crate/"src/main.rs").write_bytes(main+b"\n#[cfg(test)] mod auxiliary_has_component;\n")
    nd.emit(crate/"src/auxiliary_has_component.rs",assets["test_driver.rs"])
    physical=nd.census(crate)
    req(len(physical)==177 and sum(name.endswith(".rs") for name in physical)==172
        and set(physical)==set(census)-{PRIMARY,LEDGER}|{"src/auxiliary_has_component.rs"}
        and {name for name in census if name in physical and physical[name]!=census[name]}
            =={"src/main.rs","src/root_read.rs","src/reader.rs","src/hand_operations.rs"},
        "different exact test-only component physical delta from prior immutable projected output")
    for name,start,end,digest in (OWNER_SPAN,CHILD_SPAN):
        req(sha(nd.raw(crate/name)[start:end])==digest,"different actual unchanged generated Has bytes")
    nd.emit_json(proof/"AUXILIARY-COMPONENT-PHYSICAL-OWNERSHIP.json",{
        "schema":"treedb-explicit-auxiliary-has-test-component-source/v1","prior_actual_primary_sha256":PRIMARY_SHA,
        "prior_actual_ledger_sha256":LEDGER_SHA,"prior_actual_physical_census_sha256":PRIOR_CENSUS,
        "prior_emitted_crate_immutable":True,"prior_primary_ledger_not_reissued_or_copied_as_component_authority":True,
        "unchanged_actual_generated_owner_child_bytes":True,"original_main_executed":False,
        "explicit_test_only_overlay_paths":["src/root_read.rs","src/reader.rs","src/hand_operations.rs","src/main.rs","src/auxiliary_has_component.rs"],
        "actual_grouped_generated_initializer_frames":frames,"actual_selected_initializer_global_count":23,
        "opaque_or_unentered_original_startup_executed":False,"public_readonly_user_root_claim":False,
        "actual_component_physical_census":physical})
    nd.readonly(crate);ctx.immutable_prior()
    return crate,physical

FIRST_AUX_COMPILE_STOP=(20832385,"aba4999a3a9df7b0fdd5745d29980f1736559e05284777eb95ecc0f913e43aa5",848,
    "2d3763af8786ba54ba067ec60389eecf991f2ce70bdd6f3c4fc4c891420f6930",113448935)

def retain_first_aux_compile_stop(shared,ctx,work,crate,census,archive):
    nd=ctx.nd;proof=ctx.proof;retained=proof/"RETAINED-FIRST-ACTUAL-AUXILIARY-COMPILE-STOP";retained.mkdir()
    with shared.exact_known_archive(archive,FIRST_AUX_COMPILE_STOP) as z:
        index,rows=shared.archive_index(z,FIRST_AUX_COMPILE_STOP)
        req("RESULT.json" not in index and not any(n.startswith(("actual-native-auxiliary-database/","debug-actual-auxiliary-test",
            "release-actual-auxiliary-test","actual-native-auxiliary-fixture-test-elf")) for n in index),
            "different prior compile-only scope; actual native or Rust must not have run")
        def keep(name,digest=None):
            data=shared.member(z,index,rows,name,digest);nd.emit(retained/name,data);return data
        stop=nd.object_json(keep("STOP.json","ce796d8c040fffd325497f6c69dcef7d1d9d3c8d2628fbd2484a68c3b11bca7c"))
        req(stop=={"phase":"compile_one_fresh_original_auxiliary_fixture_test_only",
            "reason":"failed actual native stage: actual-native-auxiliary-fixture-compile",
            "actual_new_native_fixture_launched":False,"old_native_or_application_reexecution":False},
            "different exact prior actual compile-only refusal")
        before=nd.object_json(keep("actual-native-auxiliary-fixture-compile.request.json","0cd252233e7b850851143fdc396fcd3fdab61570a2a6fe6e25100da7108d924e"))
        status=nd.object_json(keep("actual-native-auxiliary-fixture-compile.status.json","47bda28ea1e99d12494927d2fa70afb46363b8bcc0493080d1d3d7b4667bc509"))
        stdout=keep("actual-native-auxiliary-fixture-compile.stdout","a7ff7d2b4c77829ece0812d41d4dbb2039ae4bbda360565ff67dfa6a89f6c104")
        stderr=keep("actual-native-auxiliary-fixture-compile.stderr","fee3825bbd791ef0e1317155647dcf8d775cfeb55e4d85846849e4ce38df1af2")
        req(before=={"argv":[str(x) for x in (ctx.go,"test","-c","-p=2","-trimpath","-buildvcs=false","-mod=readonly",
            "-overlay",work/"native-test-overlay.json","-o",work/"actual-native-auxiliary-fixture.test","./engine/db")],
            "cwd":str(ctx.root),"environment":ctx.env}
            and status=={"exit":1,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr)}
            and b"engine/db/leak_test.go:6:2:" in stderr and b"go.uber.org/goleak" in stderr
            and b"permission denied" in stderr and ctx.env["GOPROXY"]=="off" and ctx.env["GOVCS"]=="*:off",
            "different actual prior unrelated original test dependency compile-only stop")
        prior_overlay=nd.object_json(keep("ACTUAL-NATIVE-FIXTURE-OVERLAY.json"))
        req(prior_overlay=={"Replace":{str(ctx.root/"engine/db/projected_has_auxiliary_fixture_test.go"):str(work/"native-fixture_test.go")}},
            "different exact prior authored fixture-only overlay")
        prior_fixture=keep("ACTUAL-NATIVE-FIXTURE-SOURCE.go")
        req(shared.pin(prior_fixture)=={"bytes":11284,"sha256":FIXTURE_PINS["native_fixture_test.go.txt"][1]},
            "different exact prior authored native fixture")
        comp_prefix="AUXILIARY-HAS-TEST-COMPONENT/"
        req({name[len(comp_prefix):] for name in index if name.startswith(comp_prefix)}==set(census),"different prior actual staged component roster")
        for name,pin in census.items():
            req(rows[comp_prefix+name]==pin and shared.member(z,index,rows,comp_prefix+name)==nd.raw(crate/name),
                "different exact previous actual staged Rust component bytes")
        for name in ("ACTUAL-FULL-READONLY-SOURCE-ANCHORS.json","ACTUAL-RESTORED-CURRENT-SELECTED-EXPORTS.json",
            "go-env-before.stdout","AUXILIARY-COMPONENT-PHYSICAL-OWNERSHIP.json"):
            data=keep(name);req(data==nd.raw(proof/name),"different exact unchanged previous actual source/component custody")
        nd.emit_json(proof/"RETAINED-FIRST-AUXILIARY-COMPILE-STOP-RAW-PINS.json",rows)
    archive_raw=nd.raw(archive,digest=FIRST_AUX_COMPILE_STOP[1])
    req(len(archive_raw)==FIRST_AUX_COMPILE_STOP[0],"different prior actual compile-only archive extent")
    immutable_archive=proof/"RETAINED-FIRST-AUXILIARY-COMPILE-STOP.zip";nd.emit(immutable_archive,archive_raw);immutable_archive.chmod(0o444)
    nd.readonly(retained);prior_census=nd.census(retained);old=ctx.immutable_prior
    def immutable():
        old()
        req(nd.census(retained)==prior_census and nd.record(immutable_archive)["sha256"]==FIRST_AUX_COMPILE_STOP[1],
            "different exact immutable prior compile-only refusal custody")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()

SECOND_AUX_COMPILE_STOP=(53532755,"2b61da60c194475306a2160a58636a65f89f27b21e5631746031ddf0095a313b",868,
    "918698bc029811778c50da47e7f9490bccd314982eb097f4439db1f0c4bba422",158299098)
PRIOR_NATIVE_ELF=(23569287,"06401a73d0d740951df00ca268622eb27b8b8c8aa205cd98565c090e119decf4")

def retain_successful_unexecuted_native_fixture(shared,ctx,work,crate,census,assets,archive):
    global PHASE
    PHASE="retain_exact_actual_successful_authored_only_native_fixture_compile"
    nd=ctx.nd;proof=ctx.proof;retained=proof/"RETAINED-SECOND-ACTUAL-AUXILIARY-COMPILE-STOP";retained.mkdir()
    source=work/"native-fixture_test.go";overlay=work/"native-test-overlay.json";binary=work/"actual-native-auxiliary-fixture.test"
    virt=ctx.root/"engine/db/projected_has_auxiliary_fixture_test.go"
    with shared.exact_known_archive(archive,SECOND_AUX_COMPILE_STOP) as z:
        index,rows=shared.archive_index(z,SECOND_AUX_COMPILE_STOP)
        req("RESULT.json" not in index and not any(n.startswith(("actual-native-auxiliary-database/","debug-actual-auxiliary-test",
            "release-actual-auxiliary-test","actual-native-auxiliary-fixture.request")) for n in index),
            "different actual prior successful compile-only scope; native/Rust must not have executed")
        def keep(name,digest=None):
            data=shared.member(z,index,rows,name,digest);nd.emit(retained/name,data);return data
        stop=nd.object_json(keep("STOP.json","01e1377fd57e56dc80f68b23c8f3e75c73c3c7da244424ddfc121b442ae17195"))
        req(stop=={"phase":"retained_exact_component_rust_dependency_union_no_new_acquisition",
            "reason":"a bytes-like object is required, not 'str'","actual_new_native_fixture_launched":False,"old_native_or_application_reexecution":False},
            "different exact prior Rust dependency host TOML-only failure")
        original=shared.member(z,index,rows,"RETAINED-FIRST-AUXILIARY-COMPILE-STOP.zip",FIRST_AUX_COMPILE_STOP[1])
        req(len(original)==FIRST_AUX_COMPILE_STOP[0],"different exact nested first compile-only raw ZIP")
        first=work/"prior-first-auxiliary-compile-stop.zip";nd.emit(first,original);first.chmod(0o444)
        retain_first_aux_compile_stop(shared,ctx,work,crate,census,first)
        for name,digest in (("ACTUAL-FULL-READONLY-SOURCE-ANCHORS.json","da8e4546c3079c456c5f03e875d2a9679d636833534c050d0530e757fdd1478f"),
            ("ACTUAL-RESTORED-CURRENT-SELECTED-EXPORTS.json","c5e576f0bcdc86ea3824f2d6b5b591b4248ab62ab1d89483823597475a1350dd"),
            ("go-env-before.stdout","f31ff352757fcdbd5d593a65529ba52faf7d25193cde74a855600a5cedcb9acc"),
            ("EXACT-AUXILIARY-COMPONENT-FIXTURE-PINS.json","7e7bf2e2a069333d85d0b988a3f6fb2898d5d5d09d881e955018a8babd420f7c"),
            ("AUXILIARY-COMPONENT-PHYSICAL-OWNERSHIP.json",None)):
            data=keep(name,digest);req(data==nd.raw(proof/name),"different exact previous actual restored source/component identity")
        comp_prefix="AUXILIARY-HAS-TEST-COMPONENT/"
        req({name[len(comp_prefix):] for name in index if name.startswith(comp_prefix)}==set(census),
            "different exact prior successful compile prepared component roster")
        for name,pin in census.items():
            req(rows[comp_prefix+name]==pin and shared.member(z,index,rows,comp_prefix+name)==nd.raw(crate/name),
                "different exact previous prepared component source bytes")
        native_source=keep("ACTUAL-NATIVE-FIXTURE-SOURCE.go","c1a0a9bd6d8248a3d4db1342448e1d71a22e933974b620d2adbd891909cc0b50")
        req(native_source==assets["native_fixture_test.go.txt"] and not os.path.lexists(virt),"different exact prior authored native fixture")
        old_tests={name:pin for name,pin in ctx.expected.items() if Path(name).parent==Path("engine/db") and Path(name).name.endswith("_test.go")}
        actual_tests={p.relative_to(ctx.root).as_posix() for p in virt.parent.iterdir() if p.name.endswith("_test.go")}
        req(len(old_tests)==516 and set(old_tests)==actual_tests and "engine/db/leak_test.go" in old_tests,
            "different exact prior successful authored-only original test roster")
        replace={}
        for name,pin in sorted(old_tests.items()):
            path=ctx.root/name
            req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode) and shared_pin(nd.raw(path))==pin,
                "different exact unchanged physical original test source")
            replace[str(path)]=""
        replace[str(virt)]=str(source)
        overlay_raw=keep("ACTUAL-NATIVE-FIXTURE-OVERLAY.json","8e9fba8bed476511f26de3cad022a9b50c25bdbc291e4336cb2d2e55ff1ff60c")
        req(nd.object_json(overlay_raw)=={"Replace":replace},"different actual prior authored-only overlay physical paths")
        selection_pin=nd.object_json(keep("ACTUAL-UNRELATED-ORIGINAL-TEST-OVERLAY-SELECTION.json","e96ef753e61b3a7f42996b881465120e94d57dc64821eb8985b3635255842eae"))
        req(selection_pin["exact_excluded_unrelated_original_test_source_pins"]==old_tests
            and selection_pin["original_test_sources_physically_immutable"] is True and selection_pin["original_production_source_changed"] is False
            and selection_pin["new_authored_test"]==str(virt) and selection_pin["new_dependency_acquisition"] is False,
            "different actual prior exact original test-only overlay scope")
        list_request=nd.object_json(keep("actual-native-auxiliary-test-package-selection.request.json","075c25474ff8d18fc9863cab539f4e91b65ad9662dcd562ad0a9e952a3172912"))
        list_status=nd.object_json(keep("actual-native-auxiliary-test-package-selection.status.json","be115f35c41606c21069db514e2b3b42fc485429e675effe747d7e64fbfac9be"))
        list_stdout=keep("actual-native-auxiliary-test-package-selection.stdout","1edbcd61dd34799ed517279cbf2ea8e039778f381a623fe37d7a8f55420b7935")
        req(list_request=={"argv":[str(x) for x in (ctx.go,"list","-json","-mod=readonly","-overlay",overlay,"./engine/db")],
            "cwd":str(ctx.root),"environment":ctx.env} and list_status=={"exit":0,"stdout_sha256":sha(list_stdout),"stderr_sha256":sha(b"")}
            and keep("actual-native-auxiliary-test-package-selection.stderr")==b"",
            "different actual prior successful package-only source selection request/profile")
        selected=nd.object_json(list_stdout)
        req(selected["ImportPath"]=="treedb.dev/engine/db" and selected["Name"]=="db" and selected["Dir"]==str(virt.parent)
            and selected["TestGoFiles"]==[virt.name] and not selected.get("XTestGoFiles") and not selected.get("CgoFiles")
            and not selected.get("Error") and not selected.get("DepsErrors") and not selected.get("Incomplete"),
            "different actual prior package production/authored-only identity")
        production=selected["GoFiles"]
        req(production and len(production)==len(set(production)),"different prior actual production source roster")
        for name in production:
            rel="engine/db/"+name
            req(Path(name).name==name and not name.endswith("_test.go") and rel in ctx.expected
                and shared_pin(nd.raw(ctx.root/rel))==ctx.expected[rel],"different actual current original production source")
        selection=nd.object_json(keep("ACTUAL-AUTHORED-ONLY-NATIVE-PACKAGE-SELECTION.json","766296e653233c2f5e1507a86a2b383526a2c6c0b6cd72a27ac15a10680b6568"))
        req(selection["actual_package"]=="treedb.dev/engine/db" and selection["actual_selected_production_files"]==production
            and selection["actual_selected_test_files"]==[virt.name] and selection["actual_excluded_unrelated_original_test_count"]==516
            and selection["physical_original_source_unchanged"] is True and selection["no_dependency_acquisition"] is True,
            "different exact prior successful package source selection receipt")
        req(ctx.env["GOPROXY"]=="off" and ctx.env["GOVCS"]=="*:off","different exact cache-only native compile SDK")
        compile_request=nd.object_json(keep("actual-native-auxiliary-fixture-compile.request.json","0cd252233e7b850851143fdc396fcd3fdab61570a2a6fe6e25100da7108d924e"))
        compile_status=nd.object_json(keep("actual-native-auxiliary-fixture-compile.status.json","cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"))
        req(compile_request=={"argv":[str(x) for x in (ctx.go,"test","-c","-p=2","-trimpath","-buildvcs=false","-mod=readonly",
            "-overlay",overlay,"-o",binary,"./engine/db")],"cwd":str(ctx.root),"environment":ctx.env}
            and compile_status=={"exit":0,"stdout_sha256":sha(b""),"stderr_sha256":sha(b"")}
            and keep("actual-native-auxiliary-fixture-compile.stdout")==keep("actual-native-auxiliary-fixture-compile.stderr")==b"",
            "different exact prior actual successful fresh native fixture compile request/status")
        raw=shared.member(z,index,rows,"actual-native-auxiliary-fixture-test-elf",PRIOR_NATIVE_ELF[1])
        req(len(raw)==PRIOR_NATIVE_ELF[0] and raw.startswith(b"\x7fELF"),"different actual prior compiled unexecuted native test ELF")
        nd.emit(binary,raw);binary.chmod(0o500);nd.emit(proof/"actual-native-auxiliary-fixture-test-elf",raw)
        binary_pin=shared_pin(raw)
        nd.emit(source,native_source);source.chmod(0o444)
        nd.emit(overlay,overlay_raw);overlay.chmod(0o444)
        nd.emit_json(proof/"RETAINED-SECOND-ONCE-ACTUAL-AUXILIARY-COMPILE-RAW-PINS.json",rows)
    archive_raw=nd.raw(archive,digest=SECOND_AUX_COMPILE_STOP[1])
    req(len(archive_raw)==SECOND_AUX_COMPILE_STOP[0],"different prior exact successful compile-only archive extent")
    archive_copy=proof/"RETAINED-SECOND-ACTUAL-AUXILIARY-COMPILE-STOP.zip";nd.emit(archive_copy,archive_raw);archive_copy.chmod(0o444)
    nd.readonly(retained);retained_census=nd.census(retained);old=ctx.immutable_prior
    def immutable():
        old()
        req(nd.census(retained)==retained_census and shared_pin(nd.raw(binary))==binary_pin
            and nd.raw(source)==native_source and nd.raw(overlay)==overlay_raw and nd.record(archive_copy)["sha256"]==SECOND_AUX_COMPILE_STOP[1],
            "different prior actual compiled unexecuted native ELF/selection/raw custody")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    nd.emit_json(proof/"REUSED-ACTUAL-AUXILIARY-NATIVE-FIXTURE-COMPILE-CUSTODY.json",{
        "actual_prior_native_fixture_test_elf":binary_pin,"actual_prior_compile_exit":0,
        "actual_prior_authored_only_package_selection":True,"old_original_tests_physically_immutable":True,
        "new_go_list_or_native_compile_reexecution":False,"actual_native_fixture_executed":False})
    return binary,binary_pin

def shared_pin(data):return {"bytes":len(data),"sha256":sha(data)}

THIRD_AUX_METADATA_STOP=(107664687,"9d260aa24ab965c97685d5b0ad67ef31fa1c0f6c5e80b354a0874567b9117751",923,
    "fcd7118e2baf374d17d5bbc61be5f0ec43ac33226c0465908a3cf6ef0533c806",214293699)
def retain_measured_component_metadata_stop(shared,ctx,work,crate,census,archive):
    nd=ctx.nd;proof=ctx.proof
    with shared.exact_known_archive(archive,THIRD_AUX_METADATA_STOP) as z:
        ix,rows=shared.archive_index(z,THIRD_AUX_METADATA_STOP)
        stop_raw=shared.member(z,ix,rows,"STOP.json","55d20e448aa370ab08f8ff399e7e42df17602076d704d140487060eaf7c83e2d")
        stop=nd.object_json(stop_raw)
        req(len(stop_raw)==204 and stop=={"phase":"actual_go_free_pinned_rust_runnable_toolchain",
            "reason":"actual failed cargo-metadata","actual_new_native_fixture_launched":False,"old_native_or_application_reexecution":False}
            and not any(n.startswith(("actual-native-auxiliary-database/","debug-actual-auxiliary-test","release-actual-auxiliary-test",
                "actual-native-auxiliary-fixture.request","debug-auxiliary-harness-build","release-auxiliary-harness-build")) for n in ix),
            "different exact measured prior Cargo metadata-only refusal")
        for name in ("cargo-metadata.request.json","cargo-metadata.status.json","cargo-metadata.stdout","cargo-metadata.stderr",
            "REUSED-ACTUAL-AUXILIARY-NATIVE-FIXTURE-COMPILE-CUSTODY.json"):
            nd.emit(proof/"RETAINED-THIRD-AUX-METADATA-STOP"/name,shared.member(z,ix,rows,name))
        status=nd.object_json(shared.member(z,ix,rows,"cargo-metadata.status.json"))
        error=shared.member(z,ix,rows,"cargo-metadata.stderr")
        req(status["exit"]==101 and b"minlz-source/crates/minlz/Cargo.toml" in error and b"No such file or directory" in error,
            "different measured physical relative MinLZ dependency refusal")
        prefix="AUXILIARY-HAS-TEST-COMPONENT/"
        req({n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census),"different actual previous component physical roster")
        for name,pin in census.items():
            req(rows[prefix+name]==pin and shared.member(z,ix,rows,prefix+name)==nd.raw(crate/name),
                "different exact prior attempted immutable component")
        previous=shared.member(z,ix,rows,"RETAINED-SECOND-ACTUAL-AUXILIARY-COMPILE-STOP.zip",SECOND_AUX_COMPILE_STOP[1])
        req(len(previous)==SECOND_AUX_COMPILE_STOP[0],"different nested successful prior native compile archive")
        second=work/"prior-successful-auxiliary-compile-stop.zip";nd.emit(second,previous);second.chmod(0o444)
        nd.emit(proof/"RETAINED-THIRD-AUX-METADATA-STOP"/"STOP.json",stop_raw)
        nd.emit_json(proof/"RETAINED-THIRD-AUX-METADATA-STOP-RAW-PINS.json",rows)
    raw=archive.read_bytes();req(shared.pin(raw)=={"bytes":THIRD_AUX_METADATA_STOP[0],"sha256":THIRD_AUX_METADATA_STOP[1]},
        "different exact prior measured metadata STOP archive")
    out=proof/"RETAINED-THIRD-AUX-METADATA-STOP.zip";nd.emit(out,raw);out.chmod(0o444)
    return second

def stage_component_for_relative_cargo(shared,ctx,work,immutable_crate,census):
    nd=ctx.nd;proof=ctx.proof;crate=work/"AUXILIARY-HAS-TEST-COMPONENT"
    req(not os.path.lexists(crate) and nd.census(immutable_crate)==census,
        "different canonical fresh component staging path or prior source")
    for name,pin in sorted(census.items()):
        data=nd.raw(immutable_crate/name)
        req(shared.pin(data)==pin,"different actual component copy bytes")
        nd.emit(crate/name,data)
    req(nd.census(crate)==census,"different actual physical copy for sibling MinLZ path")
    nd.readonly(crate)
    previous=ctx.immutable_prior
    def immutable():
        previous()
        req(nd.census(immutable_crate)==nd.census(crate)==census,
            "different actual original evidence component or staged physical Cargo source")
    ctx.immutable_prior=immutable;immutable()
    nd.emit_json(proof/"ACTUAL-CANONICAL-CARGO-SIBLING-COMPONENT-STAGING.json",{
        "schema":"actual-auxiliary-component-unchanged-physical-cargo-sibling-copy/v1",
        "evidence_component":str(immutable_crate),"cargo_component":str(crate),
        "all_physical_source_bytes_identical":True,"physical_files":len(census),
        "cargo_manifest_modified":False,"symlink_used":False})
    return crate

def prepare_component_rust(a,runtime,repo,proof,work,crate):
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
    binname=root[0]["targets"][0]["name"]
    req(binname and binname.replace("_","").replace("-","").isalnum(),"different exact component binary target")
    return SimpleNamespace(nd=nd,env=env,cargo=cargo,target=target,binname=binname,empty=empty,
        minsrc=minsrc,min_before=min_before,codec_vendor=codec_vendor,codec_before=codec_before,
        sha_vendor=sha_vendor,sha_before=sha_before,vendor=vendor,vendor_before=vendor_before)
def check_component_dependencies(r):
    nd=r.nd
    req(nd.census(r.minsrc)==r.min_before and nd.census(r.codec_vendor)==r.codec_before
        and nd.census(r.sha_vendor)==r.sha_before and nd.census(r.vendor)==r.vendor_before,
        "different immutable actual retained component dependencies")
def compile_component_harnesses(ctx,r,proof,crate,census):
    global PHASE
    PHASE="compile_two_fresh_go_free_auxiliary_test_harnesses_before_native"
    nd=r.nd;rows=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        try:
            stdout,_=nd.run(proof,mode+"-auxiliary-harness-build",[r.cargo,"test","--no-run","--bin",r.binname,
                "--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,r.env,timeout=900)
        finally:
            check_component_dependencies(r);ctx.check_source();ctx.immutable_prior()
            req(nd.census(crate)==census,"different immutable component source after test harness build")
        events=[json.loads(line) for line in stdout.splitlines()]
        artifacts=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")
            and x.get("profile",{}).get("test") is True and x.get("executable")]
        req(len(artifacts)==1 and artifacts[0]["fresh"] is False and len([x for x in events if x.get("reason")=="build-finished" and x.get("success") is True])==1,
            "different actual fresh test-only Cargo harness event")
        artifact=artifacts[0];exe=Path(artifact["executable"])
        req(exe.is_absolute() and exe.resolve(strict=True)==exe and exe.parent==r.target/mode/"deps"
            and str(exe) in artifact["filenames"] and artifact["target"]["name"]==r.binname,
            "different actual test-only executable physical path")
        binary=runtime_raw(exe);req(binary[:4]==b"\x7fELF","different actual new Rust test harness ELF")
        dep_raw=runtime_raw(exe.with_suffix(".d"))
        rules=[line for line in dep_raw.decode("utf-8").splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1,"missing unique actual linked test harness dependency rule")
        inputs=rules[0].split(": ",1)[1].split();linked_source={};linked_external={}
        for value in inputs:
            p=Path(value);req(".." not in p.parts and "." not in p.parts,"noncanonical actual test dependency path")
            physical=p if p.is_absolute() else crate/p
            req(physical.resolve(strict=True)==physical and physical.is_file(),"different actual harness dependency physical path")
            data=runtime_raw(physical)
            if crate in physical.parents:
                rel=physical.relative_to(crate).as_posix()
                req(rel in census and shared_pin(data)==census[rel],"different actual linked component source")
                if rel.endswith(".rs"):linked_source[rel]=shared_pin(data)
            else:
                req(r.minsrc in physical.parents or r.vendor in physical.parents,"actual test linked dependency outside retained source closure")
                linked_external[str(physical)]=shared_pin(data)
        req(len(inputs)==len(set(inputs)) and set(linked_source)=={name for name in census if name.endswith(".rs")},
            "different exact full linked component Rust source roster")
        exe.chmod(0o500);nd.write(proof/(mode+"-actual-auxiliary-test-elf"),binary)
        nd.write(proof/(mode+"-actual-auxiliary-test.d"),dep_raw)
        nd.emit(proof/(mode+"-actual-auxiliary-linked-source.json"),{"component":linked_source,"direct_external_prerequisites":linked_external})
        rows.append({"mode":mode,"exe":exe,"binary":shared_pin(binary),"dep":shared_pin(dep_raw),
            "actual_linked_component_rust_files":len(linked_source),"actual_direct_external_prerequisites":len(linked_external)})
    return rows

def runtime_raw(path):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact physical component binary/source")
    return path.read_bytes()

def db_snapshot(nd,db):
    req(db.is_absolute() and db.resolve(strict=True)==db and db.is_dir() and not db.is_symlink(),"different actual fresh auxiliary DB directory")
    dirs=[]
    for base,subdirs,files in os.walk(db,followlinks=False):
        base_path=Path(base)
        for name in subdirs:
            p=base_path/name;req(p.resolve(strict=True)==p and stat.S_ISDIR(p.lstat().st_mode),"different actual auxiliary DB directory")
            dirs.append(p.relative_to(db).as_posix())
        for name in files:
            p=base_path/name;req(p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different actual auxiliary DB regular member")
    return {"actual_database":nd.census(db),"actual_database_directories":sorted(dirs)}
def prefixed_json(raw,marker):
    found=[]
    for line in raw.decode("utf-8",errors="strict").splitlines():
        if marker in line:
            req(line.count(marker)==1,"different actual unique observation prefix")
            value=json.loads(line.split(marker,1)[1]);req(isinstance(value,dict),"different actual observation object")
            found.append(value)
    return found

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
        and bytes.fromhex(receipt["descriptor_value_hex"])==root.to_bytes(8,"little"),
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

def compare_observations(stdout,receipt,probes,actual_rows,separators):
    rows=prefixed_json(stdout,"AUX_HAS_RUST_ROW ");guards=prefixed_json(stdout,"AUX_HAS_OWNER_GUARD ")
    req(len(rows)==10 and len(guards)==3,"different exact actual auxiliary component and owner guard observation counts")
    observed={}
    for row in rows:
        key=bytes.fromhex(row["key_hex"]);verify=row["verify_checksums"]
        req(type(verify) is bool and key in probes and (verify,key) not in observed,"different duplicate or unknown actual Rust auxiliary probe")
        observed[verify,key]=row
        native=probes[key];found=key in actual_rows
        child_index=bisect.bisect_right(separators,key)-1;child=receipt["children"][child_index]
        keys=[bytes.fromhex(v["key_hex"]) for v in child["rows"]]
        row_or_insertion=bisect.bisect_left(keys,key)
        req(row["actual_generated_has"]==native["actual_has"]
            and row["actual_generated_has_error_nil"]==native["actual_has_error_nil"] is True
            and row["actual_generated_has_error_missing"] is False
            and row["actual_raw_found"]==native["actual_get_entry_found"] is found
            and native["actual_err_key_not_found_identity"] is (not found)
            and row["actual_child_index"]==child_index and row["actual_row_or_insertion"]==row_or_insertion
            and row["actual_page_id"]==child["page_id"] and row["actual_page_checksum"]==child["page_checksum"]
            and row["actual_page_flags"]==child["page_flags"] and row["actual_page_count"]==child["page_count"]
            and row["actual_value_ptr_file_id"]==child["value_ptr_file_id"] and row["actual_value_ptr_offset"]==child["value_ptr_offset"]
            and row["actual_value_ptr_length"]==child["value_ptr_length"] and row["actual_leaf_page_sha256"]==child["page_sha256"]
            and row["direct_lower_requested_leaf_records"]==row["generated_child_requested_leaf_records"]==1
            and row["actual_user_value_record_reads"]==0,
            "different actual generated Has/lower outcome or physical selected leaf evidence")
        if found:
            _,physical_index,physical_row=actual_rows[key]
            req(row_or_insertion==physical_index and row["actual_raw_flags"]==native["flags"]==physical_row["flags"]
                and row["actual_raw_revision"]==native["revision"]==physical_row["revision"],
                "different actual raw found flags/revision incl persisted tombstone")
        else:
            req(row["actual_raw_flags"] is None and row["actual_raw_revision"] is None,
                "missing actual raw observation must not invent a full record")
    req(set(observed)=={(verify,key) for verify in (True,False) for key in probes},
        "different complete actual checksum/probe observation roster")
    guard_rows={row["label"]:row for row in guards}
    req(set(guard_rows)=={"nil","retired-checksum","retired-no-checksum"} and len(guard_rows)==3
        and all(row["actual_generated_has"] is False and row["actual_error_nil"] is False
            and row["actual_error_closed_identity"] is True and row["actual_lower_call_count_delta"]==0 for row in guards),
        "different actual generated original owner nil/retired no-delegate canonical ErrClosed controls")
    return {"actual_native_rust_same_auxiliary_probe_rows":rows,"actual_generated_original_owner_guard_controls":guards,
        "actual_checksum_modes":[True,False],"actual_stored_tombstone_raw_found_and_generated_has_false":True,
        "actual_no_user_value_record_reads":True,"actual_probe_count":len(rows)}

def run_component(ctx,r,proof,work,crate,census,harnesses,db,snap,authority,receipt,probes,actual_rows,separators):
    global PHASE
    PHASE="fresh_go_free_actual_generated_has_auxiliary_component_debug_release"
    nd=r.nd;results=[];first_comparison=None
    def immutable():
        req(db_snapshot(ctx.nd,db)==snap and nd.census(crate)==census,"different actual immutable auxiliary DB or new component source")
        check_component_dependencies(r);ctx.check_source();ctx.immutable_prior()
    for row in harnesses:
        mode=row["mode"];detached=work/(mode+"-auxiliary-detached");detached.mkdir()
        exe=detached/"actual-auxiliary-has-test";data=runtime_raw(row["exe"]);req(shared_pin(data)==row["binary"],"different actual compiled test harness bytes")
        nd.write(exe,data);exe.chmod(0o500)
        home=detached/"home";home.mkdir();tmp=detached/"tmp";tmp.mkdir()
        env={"PATH":str(r.empty),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC",
            "RG_HAS_AUX_FIXTURE_DIR":str(db),**authority}
        req(not shutil.which("go",path=env["PATH"]) and not shutil.which("cargo",path=env["PATH"]),
            "different actual detached Go-free test-only runtime PATH")
        immutable()
        try:
            stdout,stderr=nd.run(proof,mode+"-actual-auxiliary-component",[exe,TEST_NAME,"--exact","--ignored","--test-threads=1","--nocapture"],
                detached,env,timeout=300)
        finally:immutable()
        req(stdout.count(b"running 1 test")==1 and stdout.count(b"test result: ok. 1 passed; 0 failed;")==1,
            "different actual exactly one new test-only component harness invocation")
        comparison=compare_observations(stdout,receipt,probes,actual_rows,separators)
        if first_comparison is None:first_comparison=comparison
        else:req(comparison==first_comparison,"different actual debug/release auxiliary observations")
        nd.emit(proof/(mode+"-actual-auxiliary-comparison.json"),comparison)
        results.append({"mode":mode,"actual_test_harness":row["binary"],"actual_dep_info":row["dep"],
            "actual_linked_component_rust_files":row["actual_linked_component_rust_files"],
            "actual_direct_external_prerequisites":row["actual_direct_external_prerequisites"],
            "stdout":shared_pin(stdout),"stderr":shared_pin(stderr),"actual_one_named_test_passed":True})
    immutable()
    return results

def main():
    global PHASE,PROOF,NATIVE_LAUNCHED
    initial=argparse.ArgumentParser(add_help=False);initial.add_argument("--repository",type=Path,required=True)
    early,_=initial.parse_known_args();repo=early.repository.resolve(strict=True);tools=repo/"scripts/verify"
    shared=load_helper(tools/"qualify-treedb-original-observer-maintained.py",SHARED_SOURCE_SHA,"original_source_custody")
    runtime=load_helper(tools/"verify-treedb-original-observer-only-rust.py",SHARED_RUNTIME_SHA,"prior_projected_source_and_dependency_custody")
    p=argparse.ArgumentParser(description=__doc__);shared.add_retained_observer_source_arguments(p)
    for name in ("projected-source-artifact","codec-artifact","sha-artifact","reader-artifact","prior-aux-metadata-stop"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    try:
        ctx=shared.prepare_retained_observer_inputs(a);PROOF=ctx.proof;proof=ctx.proof
        nd=ctx.nd;work=proof.with_name("original-projected-auxiliary-has-component-work")
        req(work.parent==proof.parent and not os.path.lexists(work),"different fresh component scratch");work.mkdir()
        PHASE="exact_explicit_distinct_auxiliary_fixture_source_assets"
        fixture=repo/FIXTURE;assets={}
        req(fixture.resolve(strict=True)==fixture,"different exact explicit auxiliary fixture directory")
        for name,(size,digest) in FIXTURE_PINS.items():
            data=nd.raw(fixture/name,size,digest);assets[name]=data;req(len(data)==size and sha(data)==digest,"different exact held fixture source asset")
        nd.emit_json(proof/"EXACT-AUXILIARY-COMPONENT-FIXTURE-PINS.json",{name:shared.pin(raw) for name,raw in sorted(assets.items())})
        PHASE="retain_prior_actual_projected_source_no_reemission"
        prior,prior_census=restore_actual_projected_source(shared,runtime,ctx,a.projected_source_artifact)
        PHASE="stage_new_explicit_test_only_component_no_old_generated_ownership_claim"
        crate,census=stage_component(shared,ctx,prior,prior_census,assets)
        second=retain_measured_component_metadata_stop(shared,ctx,work,crate,census,a.prior_aux_metadata_stop)
        native,binary_pin=retain_successful_unexecuted_native_fixture(shared,ctx,work,crate,census,assets,second)
        crate=stage_component_for_relative_cargo(shared,ctx,work,crate,census)
        rust=prepare_component_rust(a,runtime,repo,proof,work,crate)
        harnesses=compile_component_harnesses(ctx,rust,proof,crate,census)
        db,snap,authority,receipt,probes,rows,separators=run_native_once(ctx,work,native,binary_pin)
        profiles=run_component(ctx,rust,proof,work,crate,census,harnesses,db,snap,authority,receipt,probes,rows,separators)
        nd.emit_json(proof/"RESULT.json",{"schema":"treedb-actual-auxiliary-persisted-tombstone-projected-has-component/v1","status":"PASS",
            "actual_new_native_fixture_and_oracle_runs":1,"actual_new_go_free_test_harness_profiles":profiles,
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
            "actual_native_test_elf":binary_pin,"actual_prior_successful_go_list_and_compile_reused":True,"new_go_list_or_native_compile_reexecution":False})
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        where=PROOF or shared.PROOF
        if where is not None:(where/"STOP.json").write_text(json.dumps({"phase":PHASE if PROOF else shared.PHASE,
            "reason":str(e),"actual_new_native_fixture_launched":NATIVE_LAUNCHED,"old_native_or_application_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
if __name__=="__main__":main()
