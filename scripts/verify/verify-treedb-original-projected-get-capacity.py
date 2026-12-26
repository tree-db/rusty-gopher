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
    alias_tree=physical(source/"src/ir_pkg_53_g_tree.rs")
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
    generated=b"\n".join(physical(source/name) for name in sorted(ctx.census) if name.endswith(".rs"))
    def exact_signature(name):
        sig=re.findall(rb"(?:pub(?:\(crate\))?\s+)?fn\s+"+name.encode()+rb"\s*\([^\{]*?\)\s*->\s*[^\{]+\{",generated)
        req(len(sig)==1,"different unique actual checked original wrapper "+name);return sig[0]
    open_sig=exact_signature("s_73_g_Open");close_sig=exact_signature("s_90_g_Close")
    req(b"Record_16" in open_sig and b"LocalResourceHandle" in open_sig and b"hand_operations::Database" in open_sig and b"InterfaceValue" in open_sig
        and b"LocalResourceHandle" in close_sig and b"hand_operations::Database" in close_sig and b"InterfaceValue" in close_sig
        and b"s_73_g_Open" in alias_ro and b"s_90_g_Close" in alias_ro,
        "different actual current checked original Open/Close wrapper and alias ABI")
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
        "codec-artifact","sha-artifact","reader-artifact","go-driver","rust-driver"):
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
    goexe,go_binary,native_env,check_native=build_new_native_test(ctx,root,go,goenv,check_source,go_raw)
    check_native();check_input()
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
