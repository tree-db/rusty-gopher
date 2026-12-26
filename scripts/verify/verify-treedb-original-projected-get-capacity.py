#!/usr/bin/env python3
"""Distinct focused actual original generated Get capacity control. New native test and new derived Rust observation driver only. No historical app/compiler replay."""
import argparse, hashlib, io, json, os, re, shutil, stat, subprocess, sys, time, zipfile
from pathlib import Path
from types import SimpleNamespace

CURRENT=(185070312,"4de8d82a5c3d951fd6460f09a9db8a5cfb927c65d28b7d3933f53999c93c01a6")
CENSUS="352cd3819de7edc873ad77d02d05dc3fccd5cbb3dcf34e767d7ee2df3ed89459"
PRIMARY="7bf77a7473accf1426218c37f73dac515beaf091100717d5db6e64212e20cb91"
OWNERSHIP="ab54f5a6429d38fed8d49de06bd2dc8c91a2a9f441567bc55e5881f48484d417"
PREFIX="generated-projected-methods-get/"
HELPER="fa15e47954b6f56213ccc07c66da12533534615f380b81b635cd5c88814e992b"
NATIVE_HELPER="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
MAIN=(4012,"9d17bb0ad423e0b0b2e5c03a393d09953124ec552a953dbeb91694ae786db908")
GO_DRIVER=(2159,"ce58307164d5293696914d60d968e438ce6e722e9490dce27cc7d2bf965eb657")
RUST_DRIVER=(2666,"fe4e5dd2e8c28fd5e94a1257d0a05b96294f39a98d6f191e9af477192a2a1257")
PHASE="initial"
PROOF=None
NATIVE_STARTED=False

def req(ok,message):
    if not ok: raise ValueError(message)
def sha(data):return hashlib.sha256(data).hexdigest()
def pin(data):return {"bytes":len(data),"sha256":sha(data)}
def physical(path):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different regular physical input "+str(path))
    return path.read_bytes()
def exact(path,size_digest):
    data=physical(path);req((len(data),sha(data))==size_digest,"different exact physical input "+str(path));return data
def module(path,digest,name):
    data=physical(path);req(sha(data)==digest,"different retained pure custody helper "+str(path))
    scope={"__name__":name,"__file__":str(path)}
    exec(compile(data,str(path),"exec"),scope,scope);return SimpleNamespace(**scope)
def write(path,data):
    req(not path.exists() and not path.is_symlink(),"refuse existing capacity-control output "+str(path))
    path.parent.mkdir(parents=True,exist_ok=True);path.write_bytes(data)
def js(path,obj):write(path,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode())
def assert_rel(name):
    req(isinstance(name,str) and name and not name.startswith("/") and "\\" not in name and all(x not in ("",".","..") for x in name.split("/")),"unsafe archive member")
def extract_current(archive,dest):
    raw=exact(archive,CURRENT)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist();ix={m.filename:m for m in members}
        req(len(members)==len(ix)==1152 and sum(m.file_size for m in members)==382783856,"different exact qualified Get raw roster")
        pins={}
        for name,m in ix.items():
            assert_rel(name);req(not m.is_dir() and not m.flag_bits&1 and stat.S_IFMT(m.external_attr>>16) in (0,stat.S_IFREG)
                and 0<=m.file_size<=128*1024*1024,"different exact regular prior artifact member")
            data=z.read(m);req(len(data)==m.file_size,"different actual expanded prior member size");pins[name]=pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())=="07ed77346f126440f697a135492212cb1a59f8ef02ca60eb7c307d9c2399dcc4",
            "different exact independently authenticated qualified Get complete raw roster")
        census_raw=z.read(ix["GENERATED-PROJECTED-METHODS-GET-PHYSICAL-CENSUS.json"])
        req(len(census_raw)==28095 and sha(census_raw)==CENSUS,"different actual prior source census")
        census=json.loads(census_raw)
        req(len(census)==177 and sum(n.endswith(".rs") for n in census)==170 and {n[len(PREFIX):] for n in ix if n.startswith(PREFIX)}==set(census),
            "different exact historical runtime-qualified original Get physical roster")
        for name,p in sorted(census.items()):
            data=z.read(ix[PREFIX+name]);req(pin(data)==p,"different exact previously runtime-qualified source "+name);write(dest/name,data)
    return census_raw,pins

def prepare_actual_cap_driver(ctx,crate,driver_template):
    source=ctx.source;proof=ctx.proof;nd=ctx.nd;before=exact(source/"src/main.rs",MAIN)
    old=b"    crate::ir_pkg_37_g_main::s_35_g_main();\n"
    req(before.count(old)==1 and before.endswith(old+b"}\n") and before.count(b"fn main() {\n")==1,
        "different exact old application entry invocation")
    tree=exact(source/"src/go/internal/tree/tree.rs",(11027,"8d6b5109e78a4fc00a7980a42ee9f2ba232df04746c130ca153182bfa4453c6f"))
    ro=exact(source/"src/go/readonly/readonly.rs",(11567,"268d9bad8f49d8cba07a2cf258526561fa5687a2ff7cd6f6acff3e8fd00caf7c"))
    alias_ro=exact(source/"src/ir_pkg_54_g_readonly.rs",(1263,"480c06709d9f6be31d9a9f02081c26cfe51730cd74ab9fead91a4057508a0f39"))
    alias_tree=exact(source/"src/ir_pkg_53_g_tree.rs",(1636,"79089988cabdbca999139992c29bcca0edf1cbf87eb677df71ee983414d0491a"))
    req(b"pub fn s_77_g_Get(" in ro and b"pub fn s_108_g_Get(" in tree
        and b"pub(crate) fn s_124_g_GetAppend_nil_only_projected(" in tree
        and b"LocalResourceProjectedRef<'_, crate::hand_operations::Database>" in tree
        and b"s_108_g_Get" in alias_tree and b"s_77_g_Get" in alias_ro,
        "different exact prior current Get owner/child/private lower physical source")
    def unique_symbol(raw,pattern):
        match=set(re.findall(pattern,raw.decode("utf-8")));req(len(match)==1,"different unique actual generated selected root/module symbol")
        return next(iter(match))
    missing=unique_symbol(tree,r"\b(s_[0-9]+_g_ErrKeyNotFound)\b")
    closed=unique_symbol(ro,r"\b(s_[0-9]+_g_ErrClosed)\b")
    req(missing.encode() in alias_tree and closed.encode() in alias_ro,"different actual selected root package alias")
    tree_module=unique_symbol(alias_tree,r'#\[path\s*=\s*"go/internal/tree/tree\.rs"\]\s*(?:pub(?:\(crate\))?\s+)?mod\s+([A-Za-z_][A-Za-z0-9_]*)\s*;')
    lower_alias="capacity_probe_get_append_nil"
    req(lower_alias.encode() not in alias_tree,"different exact fresh explicit capacity test-only alias")
    # The actual private adapter is inside the authenticated package module,
    # not a crate-root file. Preserve its source byte-for-byte and append a
    # single explicitly named crate-only test re-export to the derived copy.
    alias_append=("pub(crate) use self::"+tree_module+"::s_124_g_GetAppend_nil_only_projected as "+lower_alias+";\n").encode("ascii")
    alias_after=alias_tree+(b"" if alias_tree.endswith(b"\n") else b"\n")+alias_append
    req(alias_after.startswith(alias_tree),"different exact original package alias source prefix")
    req(ro.count(b"pub(crate) use crate::manual_adapter_1::invoke as s_73_g_Open;")==1
        and ro.count(b"pub(crate) use crate::manual_adapter_9::invoke as s_90_g_Close;")==1
        and alias_ro.count(b"pub(crate) use self::source_386::s_73_g_Open;")==1
        and alias_ro.count(b"pub(crate) use self::source_386::s_90_g_Close;")==1,
        "different exact actual checked original wrapper reexport chain")
    wrapper_pins={"manual_adapter_1":(1209,"92956bc28f1f7ce044ceecde957723b0492ff70a497ba63a7358b58dbb62336d"),
        "manual_adapter_9":(1069,"178acb6ed53341672d0adf4665d32902786947824598ac10fb90a258900b3447")}
    def exact_signature(module):
        name="src/"+module+".rs"
        data=exact(source/name,wrapper_pins[module]);req(pin(data)==ctx.census[name],"different actual physical manual wrapper source")
        sig=re.findall(rb"(?:pub(?:\(crate\))?\s+)?fn\s+invoke\s*\([^\{]*?\)\s*->\s*[^\{]+\{",data)
        req(len(sig)==1,"different unique actual checked wrapper invoke "+module);return sig[0]
    open_sig=exact_signature("manual_adapter_1");close_sig=exact_signature("manual_adapter_9")
    req(open_sig==b"pub(crate) fn invoke(a0: crate::go_memory_types::Record_16) -> (crate::go_memory::Ptr<crate::go_native_local_resource::LocalResourceHeader<crate::hand_operations::Database>>, crate::go_interface::InterfaceValue) {"
        and close_sig==b"pub(crate) fn invoke(receiver: crate::go_memory::Ptr<crate::go_native_local_resource::LocalResourceHeader<crate::hand_operations::Database>>) -> crate::go_interface::InterfaceValue {",
        "different exact actual Open/Close manual wrapper pointer-header ABI")
    handle_source=physical(source/"src/go_native_local_resource.rs")
    req(re.search(rb"\btype\s+LocalResourceHandle\s*<[^>]+>\s*=\s*(?:crate::go_memory::)?Ptr\s*<\s*LocalResourceHeader\s*<[^>]+>\s*>\s*;",handle_source) is not None,"different actual equivalent LocalResourceHandle type alias")
    type_source=physical(source/"src/go_memory_types.rs")
    record=re.findall(rb"(?:pub(?:\(crate\))?\s+)?struct\s+Record_16\s*\{[^}]*\}",type_source)
    req(len(record)==1 and all(field in record[0] for field in (b"f_0_g_Dir",b"f_1_g_RemoteSegments",b"f_2_g_VerifyChecksums",b"f_3_g_RequireLatestRoot")),
        "different exact current checked original Options record")
    # Retain each actual generated source except the two historical receipt
    # files (not current derived source ownership) and only change app entry.
    names=set(ctx.census)-{"go2rust-archived-owned-projected-methods-get-experiment.json","go2rust-archived-owned-projected-methods-get-ownership.json"}
    after=before.replace(b"fn main() {\n",b"mod capacity_driver;\nfn main() {\n",1).replace(old,b"    capacity_driver::run();\n",1)
    req(after.replace(b"mod capacity_driver;\n",b"",1).replace(b"    capacity_driver::run();\n",old,1)==before,
        "unexpected original generated main/startup change beyond one explicit observation call")
    template=driver_template;bound=template
    for field,value in ((b"__LOWER_ALIAS__",lower_alias),(b"__MISSING_ROOT__",missing),(b"__CLOSED_ROOT__",closed)):
        req(bound.count(field)==1,"different exact explicit template binding")
        bound=bound.replace(field,value.encode("ascii"),1)
    req(not any(x in bound for x in (b"__LOWER_ALIAS__",b"__MISSING_ROOT__",b"__CLOSED_ROOT__")),"unbound actual source symbol")
    for name in sorted(names):
        write(crate/name,after if name=="src/main.rs" else alias_after if name=="src/ir_pkg_53_g_tree.rs" else physical(source/name))
    write(crate/"src/capacity_driver.rs",bound)
    derived={n:ctx.census[n] for n in names};derived["src/main.rs"]=pin(after);derived["src/ir_pkg_53_g_tree.rs"]=pin(alias_after);derived["src/capacity_driver.rs"]=pin(bound)
    req(nd.census(crate)==derived and nd.census(source)==ctx.census,"different exact detached capacity component source")
    nd.freeze(crate);js(proof/"DETACHED-CAPACITY-SOURCE-CENSUS.json",derived)
    write(proof/"NEW-CAPACITY-DRIVER.rs.txt",bound);write(proof/"NEW-DETACHED-CAPACITY-MAIN.rs.txt",after)
    write(proof/"NEW-EXPLICIT-CAPACITY-LOWER-ALIAS.rs.txt",alias_append)
    js(proof/"ACTUAL-CURRENT-GENERATED-CAPACITY-SYMBOLS.json",{
        "tree_module":tree_module,"lower_test_only_alias":lower_alias,"actual_original_alias_source":pin(alias_tree),"actual_derived_alias_source":pin(alias_after),"missing_root":missing,"closed_root":closed,"open_signature":open_sig.decode(),"close_signature":close_sig.decode(),
        "original_source_main":pin(before),"derived_main":pin(after),"actual_driver_template":pin(template),"actual_bound_driver":pin(bound),
        "old_original_application_invoked":False,"original_selected_startup_lines_unchanged":True,"original_generated_get_append_lower_body_unchanged":True})
    return derived

def build_new_native_test(ctx,root,go,goenv,check_source,go_raw):
    nd,proof,work=ctx.nd,ctx.proof,ctx.work
    package=root/"readonly";req(package.resolve(strict=True)==package,"different actual original readonly package")
    check_source()
    old_tests={}
    for path in sorted(package.glob("*_test.go")):
        data=physical(path);old_tests[str(path)]=pin(data)
    authored=work/"exact_frozen_get_capacity_observation_test.go";write(authored,go_raw);authored.chmod(0o444)
    virtual=package/"exact_frozen_get_capacity_observation_test.go"
    req(not virtual.exists() and not virtual.is_symlink(),"different fresh authored Go test path")
    replace={name:"" for name in old_tests};replace[str(virtual)]=str(authored)
    overlay=work/"native-capacity-overlay.json";js(overlay,{"Replace":replace})
    js(proof/"ACTUAL-CAPACITY-OLD-TEST-PHYSICAL-PINS.json",old_tests)
    write(proof/"NEW-CAPACITY-FIXTURE.go.txt",go_raw);write(proof/"ACTUAL-CAPACITY-TEST-OVERLAY.json",physical(overlay))
    env=dict(goenv)
    req(env["GOPROXY"]=="off" and env["GOSUMDB"]=="off" and env["GOTOOLCHAIN"]=="local" and env["GOVCS"]=="*:off",
        "different exact offline cache-only original Go build environment")
    data,_=nd.run(proof,"native-capacity-package-list",[go,"list","-json","-mod=readonly","-overlay",overlay,"./readonly"],root,env,timeout=600)
    selection=json.loads(data);actual_files=selection["GoFiles"]
    ledger=json.loads(physical(ctx.source/"go2rust-archived-owned-projected-methods-get-ownership.json"))
    expected={Path(row["go_file"]).name for row in ledger["actual_source_files"] if row["package"]=="treedb.dev/readonly"}
    req(selection["ImportPath"]=="treedb.dev/readonly" and selection["Dir"]==str(package)
        and expected and set(actual_files)==expected and len(actual_files)==len(expected)
        and selection.get("TestGoFiles")==[virtual.name] and not selection.get("XTestGoFiles")
        and not selection.get("CgoFiles") and not selection.get("Error") and not selection.get("DepsErrors"),
        "different actual selected production package and sole new authored test closure")
    js(proof/"ACTUAL-CAPACITY-AUTHORED-ONLY-GO-PACKAGE.json",selection)
    def immutable():
        check_source();req({str(p):pin(physical(p)) for p in sorted(package.glob("*_test.go"))}==old_tests
            and physical(authored)==go_raw and not virtual.exists(),"different immutable original package/test overlay custody")
    immutable()
    exe=work/"native-original-frozen-get-capacity"
    nd.run(proof,"native-capacity-build",[go,"test","-c","-p=2","-trimpath","-buildvcs=false","-mod=readonly",
        "-overlay",overlay,"-o",exe,"./readonly"],root,env,timeout=900)
    binary=physical(exe);req(binary.startswith(b"\x7fELF"),"different actual new native test ELF")
    write(proof/"native-capacity-elf",binary);immutable()
    return exe,pin(binary),env,immutable

def restore_previous_capacity_compile(ctx,a,root,go_raw,check_source):
    proof,work=ctx.proof,ctx.work
    raw=exact(a.previous_capacity_stop_artifact,(4422242,"534310df79b2daebead75670c5059c435c4a4dd23bf18e602c4f05eb6fa44f4a"))
    write(proof/"RETAINED-FIRST-CAPACITY-STOP.zip",raw)
    expected=json.loads("{\"ACTUAL-CAPACITY-OLD-TEST-PHYSICAL-PINS.json\":[754,\"5e780671b928bf9257d326dcdc71864f3ae683e92dd0838cd2018b9b330a4719\"],\"ACTUAL-CAPACITY-AUTHORED-ONLY-GO-PACKAGE.json\":[6740,\"ed14493e4a97196789114dc2ca2ada7790304d49416a4439acf7f38432e86c2f\"],\"ACTUAL-CAPACITY-TEST-OVERLAY.json\":[760,\"e8c4d990b520f9afed726304d1d79950f96a29adb0087ee7abd080cd4f855134\"],\"ACTUAL-FULL-READONLY-SOURCE-ANCHORS.json\":[2304,\"e38e74d4cf93f8fc7566bbe36a8207e6a89956b7b06510fd9a9a4a647ff29af7\"],\"FULL-READONLY-INPUT-FREEZE.json\":[2725,\"17f3445ac4e62c2567cd9c724bf0d98fcb7353ee67b1a63b74f7aca27e6f63b9\"],\"NEW-CAPACITY-FIXTURE.go.txt\":[2159,\"ce58307164d5293696914d60d968e438ce6e722e9490dce27cc7d2bf965eb657\"],\"PRIOR-ACTUAL-GET-CENSUS.json\":[28095,\"352cd3819de7edc873ad77d02d05dc3fccd5cbb3dcf34e767d7ee2df3ed89459\"],\"PRIOR-ACTUAL-GET-OWNERSHIP.json\":[366345,\"ab54f5a6429d38fed8d49de06bd2dc8c91a2a9f441567bc55e5881f48484d417\"],\"PRIOR-ACTUAL-GET-PRIMARY.json\":[4418551,\"7bf77a7473accf1426218c37f73dac515beaf091100717d5db6e64212e20cb91\"],\"PRIOR-ACTUAL-GET-RAW-PINS.json\":[237625,\"e2e358e14372dc2e2cbb735c1bd6756846036153d2b176159b86d68a4749de13\"],\"RETAINED-FROZEN-ORIGINAL-597.json\":[3291,\"c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005\"],\"authored-source/cmd/readonly_full_probe/main.go\":[3919,\"a52613099eb9d238502df3829d3e5e347ee3a87e1553590c3ac4932bb1a97e65\"],\"authored-source/cmd/readonly_full_probe/keys.go\":[10669,\"2fdad4bf82e03ae440fbf840a3eaa623c5ae1216a7960a1b111ce2bdb8a33eaa\"],\"STOP.json\":[307,\"cce8d4650fed23a91faad7081ab6f93c7f80a6ba71f1a6fd8b75c054e71aaaee\"],\"expected-reference.tsv\":[316975,\"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd\"],\"frozen-readonly-database/INIT.LOCK\":[9,\"b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7\"],\"frozen-readonly-database/format.json\":[552,\"18740044b3108800dcbfb9f3b2580a1b65cea2b36d71eefe654b850beeec218e\"],\"frozen-readonly-database/index.db\":[262144,\"d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931\"],\"frozen-readonly-database/LOCK\":[9,\"b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7\"],\"frozen-readonly-database/leaf_vlog/manifest.durable.0000000000000001.json\":[343,\"fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5\"],\"frozen-readonly-database/leaf_vlog/manifest.durable.0000000000000002.json\":[391,\"3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4\"],\"frozen-readonly-database/leaf_vlog/value-l255-000001.log\":[12049,\"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4\"],\"frozen-readonly-database/value_vlog/value-l0-000001.log\":[62650,\"2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0\"],\"frozen-readonly-database/vlog_ref_counts.meta\":[156,\"8be2b9ce30421dfbb6d7d47ef322e0086c1e6b06090854838c9b8bc6e448f9f6\"],\"frozen-readonly-database/vlog_rid_watermark.json\":[357,\"a9ae71352c5d2381ff23d1e6a1afacd8310112228290c4e61f62ec6614f1c6fd\"],\"frozen-readonly-database/vlog_seg_ledger.meta\":[208,\"a1280b8f234b24981683271147e28cf43604c82f29d4409248f4b7f67cea90c9\"],\"native-capacity-build.status.json\":[277,\"37aa1c27b3bff4dad27c4890ee344cde1fc1405d1d4e0e8689e28df424b57071\"],\"native-capacity-build.request.json\":[2032,\"1bdee779c533863c2167940e71b3048d759c4881192c59e40495bd455ef2da61\"],\"native-capacity-build.stderr\":[0,\"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855\"],\"native-capacity-build.stdout\":[0,\"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855\"],\"native-capacity-elf\":[6803031,\"4850b5eeea66eb529d5476d16462c1e04ce5f17ea252a2d1519724ad623ff83c\"],\"native-capacity-package-list.request.json\":[1858,\"528fd9384c49936e8c7cedb9815edb1fafca2c82f81eef040d7bc942be5195b5\"],\"native-capacity-package-list.status.json\":[277,\"fbdaea7e0f430b8bc5302379d3e180bd7aaeffc829f566d0a7da2bb79378a9de\"],\"native-capacity-package-list.stderr\":[0,\"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855\"],\"native-capacity-package-list.stdout\":[6305,\"3a479fbc3751d3d66349c5e61a891c3319ac612f171fe8e25d47ada655d46ef7\"]}")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist(); ix={m.filename:m for m in members}
        req(len(members)==len(ix)==35 and set(ix)==set(expected) and sum(m.file_size for m in members)==12553867,"different exact prior capacity STOP roster")
        data={}
        for name,m in ix.items():
            assert_rel(name);req(not m.is_dir() and not m.flag_bits&1 and stat.S_IFMT(m.external_attr>>16) in (0,stat.S_IFREG) and 0<=m.file_size<=128*1024*1024,"different retained regular capacity STOP member")
            data[name]=z.read(m);req([len(data[name]),sha(data[name])]==expected[name],"different actual prior capacity STOP member")
    req(sha("".join(f"{n} {v[0]} {v[1]}\n" for n,v in sorted(expected.items())).encode())=="1cadeea68bfdd276cadcaae118411190d079a60766343a1e7d8f5c7928d06ca6","different exact prior raw roster")
    stop=json.loads(data["STOP.json"])
    req(stop["distinct_native_capacity_launched"] is False and stop["prior_native_or_rust_reexecution"] is False and stop["error"]=="different unique actual checked original wrapper s_73_g_Open","different actual measured pre-Rust/pre-native STOP")
    for name in ("native-capacity-package-list","native-capacity-build"):
        status=json.loads(data[name+".status.json"])
        req(status["exit"]==0 and status["stdout"]==pin(data[name+".stdout"]) and status["stderr"]==pin(data[name+".stderr"]) and data[name+".stderr"]==b"","different prior native build/selection successful process")
    req(data["native-capacity-build.stdout"]==b"" and data["NEW-CAPACITY-FIXTURE.go.txt"]==go_raw,"different authored source or prior build output")
    for name in ("PRIOR-ACTUAL-GET-CENSUS.json","PRIOR-ACTUAL-GET-OWNERSHIP.json","PRIOR-ACTUAL-GET-PRIMARY.json","PRIOR-ACTUAL-GET-RAW-PINS.json","expected-reference.tsv","RETAINED-FROZEN-ORIGINAL-597.json"):
        req(physical(proof/name)==data[name],"different current authenticated prior source/reference custody "+name)
    check_source()
    package=root/"readonly"
    prior_tests=json.loads(data["ACTUAL-CAPACITY-OLD-TEST-PHYSICAL-PINS.json"])
    old_tests={str(p):pin(physical(p)) for p in sorted(package.glob("*_test.go"))}
    req({Path(k).name:v for k,v in prior_tests.items()}=={Path(k).name:v for k,v in old_tests.items()} and len(prior_tests)==len(old_tests),"different exact original unrelated test bytes")
    selection=json.loads(data["ACTUAL-CAPACITY-AUTHORED-ONLY-GO-PACKAGE.json"])
    req(json.loads(data["native-capacity-package-list.stdout"])==selection,"different actual prior package selection raw")
    ledger=json.loads(physical(ctx.source/"go2rust-archived-owned-projected-methods-get-ownership.json"))
    expected_go={Path(r["go_file"]).name for r in ledger["actual_source_files"] if r["package"]=="treedb.dev/readonly"}
    test_name="exact_frozen_get_capacity_observation_test.go"
    req(selection["ImportPath"]=="treedb.dev/readonly" and set(selection["GoFiles"])==expected_go and len(selection["GoFiles"])==len(expected_go) and selection["TestGoFiles"]==[test_name] and not selection.get("XTestGoFiles") and not selection.get("CgoFiles") and not selection.get("Error") and not selection.get("DepsErrors"),"different exact prior actual authored-only production package")
    overlay=json.loads(data["ACTUAL-CAPACITY-TEST-OVERLAY.json"])["Replace"]
    req({k:v for k,v in overlay.items() if v==""}=={k:"" for k in prior_tests} and len(overlay)==len(prior_tests)+1 and all(Path(k).name==test_name and Path(v).name==test_name for k,v in overlay.items() if v!=""),"different authenticated previous authored-only overlay")
    virtual=package/test_name
    req(not virtual.exists() and not virtual.is_symlink(),"different original physical package test path")
    binary=data["native-capacity-elf"];req(binary.startswith(b"\x7fELF"),"different retained actual unexecuted native fixture executable")
    exe=work/"native-original-frozen-get-capacity";write(exe,binary);exe.chmod(0o500)
    def immutable():
        check_source();req({str(p):pin(physical(p)) for p in sorted(package.glob("*_test.go"))}==old_tests and not virtual.exists() and physical(exe)==binary,"different untouched source/test/oracle executable")
    immutable()
    js(proof/"ACTUAL-REUSED-UNEXECUTED-NATIVE-CAPACITY-COMPILE.json",{"prior_raw_artifact":17893158488,"native_binary":pin(binary),"package_selection":pin(data["ACTUAL-CAPACITY-AUTHORED-ONLY-GO-PACKAGE.json"]),"build_status":pin(data["native-capacity-build.status.json"]),"prior_native_launched":False,"go_list_or_compile_reexecuted":False})
    return exe,pin(binary),{},immutable

def retain_second_capacity_stop(ctx,a):
    proof=ctx.proof
    raw=exact(a.second_capacity_stop_artifact,(4998605,"19d2e23364fadf7775aa0f3997829e24d22f1dfb917dcf5491294ae5d8445af2"))
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist();ix={m.filename:m for m in members};req(len(members)==len(ix)==24 and sum(m.file_size for m in members)==10152426,"different exact second capacity STOP raw roster")
        pins={}
        for name,m in ix.items():
            assert_rel(name);req(not m.is_dir() and not m.flag_bits&1 and stat.S_IFMT(m.external_attr>>16) in (0,stat.S_IFREG) and 0<=m.file_size<=128*1024*1024,"different second retained regular capacity STOP member")
            data=z.read(m);req(len(data)==m.file_size,"different second expanded member");pins[name]=pin(data)
        req(sha("".join(f"{n} {v['bytes']} {v['sha256']}\n" for n,v in sorted(pins.items())).encode())=="68c8db4a03f7a3773257fcf8b55493b298f764626be3f5e561ee3cbb58eae23d","different independently authenticated second STOP roster")
        stop=json.loads(z.read(ix["STOP.json"]))
        req(stop["distinct_native_capacity_launched"] is False and stop["prior_native_or_rust_reexecution"] is False and stop["error"]=="different actual current checked original Open/Close wrapper invoke ABI","different measured second pre-Rust/pre-native STOP")
        for name in ("RETAINED-FIRST-CAPACITY-STOP.zip","PRIOR-ACTUAL-GET-CENSUS.json","PRIOR-ACTUAL-GET-OWNERSHIP.json","PRIOR-ACTUAL-GET-PRIMARY.json","PRIOR-ACTUAL-GET-RAW-PINS.json","ACTUAL-REUSED-UNEXECUTED-NATIVE-CAPACITY-COMPILE.json"):
            req(z.read(ix[name])==physical(proof/name),"different current exact previous authenticated STOP/native custody "+name)
    write(proof/"RETAINED-SECOND-CAPACITY-STOP.zip",raw)
    js(proof/"RETAINED-SECOND-CAPACITY-STOP-RAW-PINS.json",pins)

def validate_cap_rows(stderr,reference_rows):
    lines=stderr.splitlines();req(len(lines)==30,"different exact new 30 actual capacity observations")
    index=0;observed=[]
    for checksum in ("false","true"):
        for key in (b"alpha/0000",b"alpha/0001",b"alpha/0002",b"alpha/0003",b"alpha/0005"):
            live=key in reference_rows;want=reference_rows.get(key,b"")
            for op in ("lower","tree","owner"):
                line=lines[index].decode("ascii");index+=1
                match=re.fullmatch(r"cap checksum=(true|false) key=([a-f0-9]+) op=(lower|tree|owner) nil=(true|false) len=([0-9]+) cap=([0-9]+) err_nil=(true|false) missing=(true|false) closed=(true|false) value_hex=([a-f0-9]*)",line)
                req(match is not None,"different actual capacity row format")
                c,k,o,nil,n,cap,err_nil,missing,closed,raw=match.groups();n=int(n);cap=int(cap)
                req((c,k,o)==(checksum,key.hex(),op) and bytes.fromhex(raw)==want and n==len(want)
                    and closed=="false" and (err_nil,missing)==(("true","false") if live or op=="owner" else ("false","true"))
                    and (nil=="true")==(not live or (op=="lower" and n==0))
                    and n<=cap<=65536 and (cap==n if op!="lower" or n==0 else True),
                    "different actual original selected value/error/nil/capacity semantics")
                observed.append({"checksum":c,"key_hex":k,"op":o,"nil":nil=="true","len":n,"cap":cap,"missing":missing=="true",
                    "raw_sha256":sha(want)})
    return observed

def restore_go(full,ctx,a,reference):
    repo,proof=ctx.repo,ctx.proof;tools=repo/"scripts/verify"
    root_driver=full.load_exact(tools/"capture-treedb-root-record-native-baseline.py",full.ROOT_DRIVER_SHA,"benchmark_retained_writer_custody")
    nd=full.load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"benchmark_native_custody")
    replay=full.load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"benchmark_retained_source_only")
    historical=full.load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"benchmark_cache_only")
    c=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"benchmark_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"benchmark_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"benchmark_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"benchmark_cache_only")
    checker=full.load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",full.CHECKER_SHA,"benchmark_reference_checker")
    # This reusable function restores original source and cache only;
    # the two old authored command files are authenticated inert bytes.
    # No old original probe is built, or executed, or used as benchmark main.
    root,go,go_pin,env,scope,expected,check_source=full.source(nd,c,root_driver,replay,historical,writer,restore,eight,
        checker,repo,proof,ctx.work/"native-source-custody",a,reference)
    check_source()
    return root,go,go_pin,env,check_source

def rust_dependencies(runtime,ctx,a,crate):
    nd,proof,work,public=ctx.nd,ctx.proof,ctx.work,ctx.public
    _,minsrc,min_before,codec_vendor,codec_before,_=nd.codec_custody(a,proof,work)
    sha_vendor=public["sha_custody"](a,ctx.repo,proof,work)
    sha_before=nd.census(sha_vendor)
    vendor=work/"combined-vendor";vendor.mkdir()
    public["merge_vendor"](vendor,codec_vendor);public["merge_vendor"](vendor,sha_vendor)
    serde_dir=work/"retained-serde-archives";serde_dir.mkdir()
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.reader_artifact,runtime.READER_ZIP))) as z:
        rows=nd.archive_rows(z,152)
        names={name+"-"+p[0]+".crate":p[1] for name,p in public["SERDE_PACKAGES"].items()}
        req(len(names)==11,"different actual serde registry archive roster")
        for n,d in names.items():
            data=nd.member(z,rows,"serde-archives/"+n);req(sha(data)==d,"different retained serde archive")
            nd.write(serde_dir/n,data)
        req(nd.member(z,rows,"ACTUAL-COMBINED-Cargo.lock",(7155,runtime.LOCK_SHA))==physical(crate/"Cargo.lock"),"different exact retained Cargo lock")
    public["serde_custody"](SimpleNamespace(serde_archives=serde_dir),proof,vendor)
    vendor_before=nd.census(vendor);nd.freeze(vendor)
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    rust=Path(nd.run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    cargo=Path(nd.run(proof,"cargo-path",[rustup,"which","cargo"],work,base)[0].decode().strip()).resolve(strict=True)
    nd.regular(rust,nd.TOOL["rustc"]);nd.regular(cargo,nd.TOOL["cargo"])
    tools=work/"tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    cargo_home=work/"offline-cargo";cargo_home.mkdir();tmp=work/"tmp";tmp.mkdir();target=work/"target"
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        ex=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        ex=ex.resolve(strict=True);req(ex.is_file() and os.access(ex,os.X_OK),"missing pinned Rust build tool")
        (tools/name).symlink_to(ex)
    config='[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    nd.write(cargo_home/"config.toml",config.encode());nd.write(proof/"CARGO-OFFLINE-CONFIG.toml",config.encode())
    env={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rust),"TMPDIR":str(tmp),
         "LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true"}
    req(not shutil.which("go",path=env["PATH"]),"unexpected Go build PATH in Rust")
    nd.run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    nd.run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    meta=json.loads(nd.run(proof,"cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],crate,env)[0])
    roots=[p for p in meta["packages"] if p["manifest_path"]==str(crate/"Cargo.toml")]
    req(len(roots)==1 and roots[0]["name"]==ctx.manifest["package"]["name"] and len(roots[0]["targets"])==1 and roots[0]["targets"][0]["src_path"]==str(crate/"src/main.rs"),"different detached benchmark crate binary")
    local=[p for p in meta["packages"] if p["source"] is None and p is not roots[0]]
    req(len(local)==1 and local[0]["name"]=="minio-minlz" and local[0]["manifest_path"]==str(minsrc/"crates/minlz/Cargo.toml"),"different exact local MinLZ source closure")
    js(proof/"ACTUAL-OFFLINE-DEPENDENCY-SET.json",public["verify_union"](vendor,physical(crate/"Cargo.lock"),meta))
    def check():
        req(nd.census(minsrc)==min_before and nd.census(codec_vendor)==codec_before and nd.census(sha_vendor)==sha_before and nd.census(vendor)==vendor_before,"different retained Rust dependency custody")
    check()
    return cargo,env,target,roots[0]["targets"][0]["name"],empty,home,tmp,minsrc,vendor,check

def main():
    global PHASE,PROOF,NATIVE_STARTED
    p=argparse.ArgumentParser(description=__doc__)
    for k in ("repository","evidence","current-artifact","writer-artifact","latest-artifact","eight-artifact","preseed-artifact",
        "codec-artifact","sha-artifact","reader-artifact","go-driver","rust-driver","previous-capacity-stop-artifact","second-capacity-stop-artifact"):
        p.add_argument("--"+k,type=Path,required=True)
    a=p.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different actual exact hosted reader profile")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";parent=a.evidence.parent
    req(parent.resolve(strict=True)==parent and not a.evidence.exists() and repo not in a.evidence.parents,
        "fresh isolated capacity-only evidence")
    PROOF=a.evidence;PHASE="authenticate_exact_historical_qualified_original_get_source"
    runtime=module(tools/"verify-treedb-original-projected-get-rust.py",HELPER,"capacity_pure_runtime_custody")
    source=parent/"capacity-actual-qualified-get-source";source.mkdir()
    census_raw,raw_pins=extract_current(a.current_artifact,source)
    census_path=parent/"capacity-actual-qualified-get-census.json";write(census_path,census_raw)
    a.generated=source;a.census=census_path;a.census_sha256=CENSUS
    a.trusted_primary_sha256=PRIMARY;a.trusted_ownership_sha256=OWNERSHIP
    ctx=runtime.prepare_frozen_runtime_inputs(a);proof,work,nd=ctx.proof,ctx.work,ctx.nd;PROOF=proof
    hand_pins={"hand_operations.rs":"22a770a77627e465972dad0c1081af3fceb28c5d18220d7a1ad78a949d361de8",
        "reader.rs":"21feb000745679441b40b4b2079f81f06248ff82f9f4f9173641a932f7138d16",
        "vlog_read.rs":"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"}
    primary,ownership,assets=runtime.validate_actual_runnable_source(source,ctx.census,PRIMARY,OWNERSHIP,True,True,hand_pins)
    write(proof/"PRIOR-ACTUAL-GET-PRIMARY.json",primary);write(proof/"PRIOR-ACTUAL-GET-OWNERSHIP.json",ownership)
    write(proof/"PRIOR-ACTUAL-GET-CENSUS.json",census_raw);js(proof/"PRIOR-ACTUAL-GET-RAW-PINS.json",raw_pins);nd.freeze(source)
    PHASE="restore_exact_frozen_writer_database_and_original_native_source"
    full=module(tools/"capture-treedb-original597-full-readonly-native.py",NATIVE_HELPER,"capacity_pure_go_custody")
    root_driver=full.load_exact(tools/"capture-treedb-root-record-native-baseline.py",full.ROOT_DRIVER_SHA,"capacity_existing_writer_custody")
    native=full.load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"capacity_existing_fixture_custody")
    restore=full.load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"capacity_custody_constants")
    collector=native.module(tools/"capture-treedb-page-library-selection.py",restore.COLLECTOR_SHA,"capacity_existing_fixture_collector")
    checker=full.load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",full.CHECKER_SHA,"capacity_independent_writer_rows")
    db,reference,check_input=full.fixture(native,collector,root_driver,checker,a.writer_artifact,proof)
    expected_rows=dict(checker.reference_rows(reference))
    req(len(expected_rows)==597 and all(k in expected_rows for k in (b"alpha/0000",b"alpha/0001",b"alpha/0002",b"alpha/0003"))
        and b"alpha/0005" not in expected_rows,"different independent frozen original live/missing row custody")
    root,go,go_pin,goenv,check_source=restore_go(full,ctx,a,reference)
    check_input();check_source()
    PHASE="build_distinct_same_package_original_capacity_native_test"
    go_raw=exact(a.go_driver,GO_DRIVER)
    goexe,go_binary,native_env,check_native=restore_previous_capacity_compile(ctx,a,root,go_raw,check_source)
    check_native();check_input()
    retain_second_capacity_stop(ctx,a)
    PHASE="derive_exact_generated_get_capacity_driver_and_fresh_rust_builds"
    crate=work/"generated-runnable";crate.mkdir()
    driver_template=exact(a.rust_driver,RUST_DRIVER)
    derived=prepare_actual_cap_driver(ctx,crate,driver_template)
    cargo,rustenv,target,binname,empty,home,tmp,minsrc,vendor,check_rust=rust_dependencies(runtime,ctx,a,crate)
    built=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        out,_=nd.run(proof,mode+"-capacity-build",[cargo,"build","--bin",binname,"--locked","--offline",
            "--message-format=json-render-diagnostics",*flags],crate,rustenv,timeout=900)
        exe=target/mode/binname;events=[json.loads(line) for line in out.splitlines()]
        arts=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")]
        req(len(arts)==1 and arts[0]["fresh"] is False and arts[0]["executable"]==str(exe)
            and sum(x.get("reason")=="build-finished" and x.get("success") is True for x in events)==1,
            "different actual current detached capacity executable")
        dep=physical(target/mode/(binname+".d"));write(proof/(mode+"-capacity.d"),dep)
        rules=[l for l in dep.decode().splitlines() if l.startswith(str(exe)+": ")]
        req(len(rules)==1,"missing unique actual linked capacity root")
        paths=[Path(x) for x in rules[0].split(": ",1)[1].split()]
        req(paths and len(paths)==len(set(paths)) and all(path.is_absolute()
            and (crate in path.parents or minsrc in path.parents or vendor in path.parents) for path in paths),
            "different actual complete linked capacity source path closure")
        linked={p.relative_to(crate).as_posix():pin(physical(p)) for p in paths if crate in p.parents}
        external={str(p):pin(physical(p)) for p in paths if crate not in p.parents}
        expected_rust={n for n in derived if n.endswith(".rs")}
        req(len(expected_rust)==171 and {n for n in linked if n.endswith(".rs")}==expected_rust
            and set(linked)<=set(derived) and all(p==derived[n] for n,p in linked.items())
            and {"src/main.rs","src/capacity_driver.rs","src/go/readonly/readonly.rs","src/go/internal/tree/tree.rs","src/hand_operations.rs"}<=set(linked)
            and len(external)==50,"different exact actual linked capacity component source and retained dependencies")
        js(proof/(mode+"-ACTUAL-LINKED-CAPACITY-SOURCE.json"),{"generated":linked,"external":external})
        binary=physical(exe);req(binary.startswith(b"\x7fELF"),"different actual new Go-free Rust ELF")
        write(proof/(mode+"-capacity-elf"),binary);detached=work/(mode+"-detached");detached.mkdir()
        rbin=detached/binname;write(rbin,binary);rbin.chmod(0o500);built.append((mode,exe,rbin,pin(binary),pin(dep)))
        check_rust();check_native();check_input()
        req(nd.census(source)==ctx.census and nd.census(crate)==derived,"different actual immutable source after new Rust build")
    req(len(built)==2,"both new actual Rust builds required before one new native observation")
    PHASE="one_new_original_native_capacity_only_observation"
    check_input();check_native()
    native_run_home=work/"native-capacity-home";native_run_tmp=work/"native-capacity-tmp"
    native_run_home.mkdir();native_run_tmp.mkdir()
    go_run_env={"PATH":"/usr/bin:/bin","HOME":str(native_run_home),"TMPDIR":str(native_run_tmp),"LC_ALL":"C","TZ":"UTC",
        "RG_GET_CAPACITY_FROZEN_DB":str(db)}
    NATIVE_STARTED=True
    try:native_out,native_err=nd.run(proof,"native-capacity-run",[goexe,"-test.run=^TestExactFrozenReadOnlyGetCapacityObservation$","-test.count=1"],db,go_run_env,timeout=120)
    finally:
        check_input();check_native();req(pin(physical(goexe))==go_binary,"different actual new native test ELF after execution")
    req(native_out==b"PASS\n","different actual native test harness single successful output")
    native_rows=validate_cap_rows(native_err,expected_rows)
    PHASE="actual_new_go_free_original_get_capacity_debug_release_observations"
    profiles=[]
    for mode,exe,rbin,binary,dep in built:
        check_input();check_rust();check_native()
        run_home=work/(mode+"-capacity-run-home");run_tmp=work/(mode+"-capacity-run-tmp");run_home.mkdir();run_tmp.mkdir()
        env={"PATH":str(empty),"HOME":str(run_home),"TMPDIR":str(run_tmp),"LC_ALL":"C","TZ":"UTC"}
        req(not shutil.which("go",path=env["PATH"]) and set(x.name for x in rbin.parent.iterdir())=={binname},"different detached binary-only capacity observation path")
        try:out,err=nd.run(proof,mode+"-capacity-run",[rbin],db,env,timeout=120)
        finally:
            check_input();check_rust();check_native()
            req(pin(physical(exe))==binary==pin(physical(rbin)) and nd.census(source)==ctx.census and nd.census(crate)==derived,
                "different immutable actual source/executable after new capacity observation")
        rows=validate_cap_rows(err,expected_rows)
        req(out==b"" and err==native_err and rows==native_rows,"different exact actual original native vs generated Get capacity observation")
        profiles.append({"mode":mode,"binary":binary,"dep_info":dep,"stdout":pin(out),"stderr":pin(err),"actual_rows":len(rows)})
    js(proof/"RESULT.json",{"schema":"treedb-actual-original-frozen-get-capacity-control/v1","status":"PASS",
        "historical_qualified_source_artifact":17891632358,"new_native_capacity_only_process_count":1,
        "old_application_entry_invoked":False,"compiler_or_historical_application_reexecution":False,"original_selected_startup_preserved":True,
        "actual_frozen_database_immutable":True,"actual_current_source_derived_driver_only":True,
        "native_binary":go_binary,"native_stdout":pin(native_out),"native_stderr":pin(native_err),"actual_observations":native_rows,
        "expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except Exception as e:
        if PROOF is not None and not (PROOF/"STOP.json").exists():
            PROOF.mkdir(parents=True,exist_ok=True)
            js(PROOF/"STOP.json",{"schema":"treedb-actual-original-get-capacity-stop/v1","phase":PHASE,"error":str(e),
                "distinct_native_capacity_launched":NATIVE_STARTED,"prior_native_or_rust_reexecution":False})
        raise
