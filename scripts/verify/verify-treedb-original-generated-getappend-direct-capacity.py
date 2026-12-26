#!/usr/bin/env python3
"""Distinct Rust-only direct observed original generated Tree.GetAppend(key,nil).
Prior actual capacity native direct rows are retained evidence, never runtime input.
No original Go app, translator, native compiler or prior provider/runtime replay."""
import argparse, hashlib, io, json, os, re, shutil, stat, subprocess, sys, time, zipfile
from pathlib import Path
from types import SimpleNamespace

CURRENT=(89514905,"4642541c89547c018e0a30eea4db91c17f6312e6cd132975a953b21b0881c9ce")
CURRENT_COUNT=1159
CURRENT_EXPANDED=282956972
CURRENT_ROSTER="5062a9ef7ac1f594c379cf684bb7610f486ace65b88df65c0681e25f5807d4af"
CENSUS="576e9e288bed21f1793294a78e97cdfebaaa2bdc74cede935baffbfec3693c86"
CENSUS_BYTES=28109
PRIMARY="b31817bb511d2fd852314908419f6122b9c09b814c4705c031626a3fa6bbc5fa"
OWNERSHIP="468617896756ac2bc21617ec6a939413f595728f6d10440864a018071c26cb12"
PRIMARY_NAME="go2rust-archived-owned-projected-methods-get-append-experiment.json"
OWNERSHIP_NAME="go2rust-archived-owned-projected-methods-get-append-ownership.json"
PREFIX="generated-projected-methods-get-append/"
HELPER="b3909d505086671f4ff993829efaa3552edc206be5b60c02cfcc55570414a3f3"
NATIVE_HELPER="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
RUST_DRIVER=(2267,"9b063c1a190d66eb1680b28b56d30174d4e5b9cc7a929431c3127b013e9066d9")
PRIOR_CAPACITY=(18528934,"16327ada47f98a64bed4b99474fb1071fae5c7562c1a4c228e1d49ca4e0783a6")
PRIOR_CAPACITY_ROSTER="e7386e15cdb536dc32e32b093551e4073de725eb7298c95dd9e87a814e5c4487"
PHASE="initial"
PROOF=None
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
def archive_members(archive,expected,count,expanded,roster):
    raw=exact(archive,expected)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist();ix={m.filename:m for m in members}
        req(len(members)==len(ix)==count and sum(m.file_size for m in members)==expanded,"different independently authenticated ordinary proof roster")
        pins={};data={}
        for name,m in ix.items():
            assert_rel(name);req(not m.is_dir() and not m.flag_bits&1 and stat.S_IFMT(m.external_attr>>16) in (0,stat.S_IFREG)
                and 0<=m.file_size<=128*1024*1024,"different regular actual prior proof member")
            value=z.read(m);req(len(value)==m.file_size,"different expanded actual proof member")
            pins[name]=pin(value);data[name]=value
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())==roster,"different actual proof member roster")
    return data,pins

def extract_current(archive,dest):
    data,pins=archive_members(archive,CURRENT,CURRENT_COUNT,CURRENT_EXPANDED,CURRENT_ROSTER)
    census_raw=data["GENERATED-PROJECTED-METHODS-GET-APPEND-PHYSICAL-CENSUS.json"]
    req(len(census_raw)==CENSUS_BYTES and sha(census_raw)==CENSUS,"different exact qualified original GetAppend census")
    census=json.loads(census_raw)
    req({n[len(PREFIX):] for n in data if n.startswith(PREFIX)}==set(census),"different complete actual generated source physical roster")
    for name,p in sorted(census.items()):
        value=data[PREFIX+name];req(pin(value)==p,"different actual qualified GetAppend physical source");write(dest/name,value)
    req((len(data["RESULT.json"]),sha(data["RESULT.json"]))==(2810,"9fdd1d84a1e7f5b6ce6d2d5a1df10d441a2a343b19ba38f3acad013069efee13"),"different actual qualified source RESULT")
    result=json.loads(data["RESULT.json"])
    req(result["status"]=="PROJECTED_METHODS_GET_APPEND_SOURCE_EMITTED_NOT_EXECUTED" and result["actual_retained_manual_count"]==11
        and result["actual_separate_projected_lower_count"]==3 and result["actual_generated_census"]["sha256"]==CENSUS
        and result["actual_primary_receipt"]["sha256"]==PRIMARY and result["actual_ownership_ledger"]["sha256"]==OWNERSHIP
        and result["native_reexecution"] is False and result["prior_rust_reexecution"] is False,"different bounded current emitted source receipt")
    return census_raw,pins

def direct_native_baseline(proof,archive):
    data,pins=archive_members(archive,PRIOR_CAPACITY,104,49614551,PRIOR_CAPACITY_ROSTER)
    prior=json.loads(data["RESULT.json"]);req(prior["schema"]=="treedb-actual-original-frozen-get-capacity-control/v1" and prior["status"]=="PASS"
        and prior["new_native_capacity_only_process_count"]==1 and prior["old_application_entry_invoked"] is False and prior["actual_frozen_database_immutable"] is True,
        "different prior actual original capacity-only native proof")
    n=data["native-capacity-run.stderr"];req((len(n),sha(n))==(16071,"b68cb298d5f427480edfece6b202564f4bed564f2b709567d8b7032b9636d0e8")
        and data["native-capacity-run.stdout"]==b"PASS\n" and json.loads(data["native-capacity-run.status.json"])["exit"]==0,
        "different exact actual prior native capacity-only process")
    for mode in ("debug","release"):
        req(data[mode+"-capacity-run.stdout"]==b"" and data[mode+"-capacity-run.stderr"]==n and json.loads(data[mode+"-capacity-run.status.json"])["exit"]==0,
            "different actual prior native/Rust capacity equality")
    rows=n.splitlines(keepends=True);req(len(rows)==30 and all(b" op="+op+b" " in rows[i] for i in range(30) for op in [(b"lower",b"tree",b"owner")[i%3]]),"different exact prior thirty rows role sequence")
    direct=b"".join(rows[::3]);req(len(direct.splitlines())==10,"different native direct GetAppend nil-destination rows")
    write(proof/"RETAINED-ACTUAL-NATIVE-CAPACITY-ONLY.stderr",n);write(proof/"RETAINED-ACTUAL-NATIVE-DIRECT-GET-APPEND.stderr",direct)
    js(proof/"RETAINED-ACTUAL-CAPACITY-RAW-PINS.json",pins)
    return direct,json.loads(data["FULL-READONLY-INPUT-FREEZE.json"])

def bind_driver(ctx,crate,template,primary,ownership):
    source=ctx.source;proof=ctx.proof;nd=ctx.nd
    generated={r["source"]["id"]:r for r in ownership["generated_declarations"]}
    manual={r["source"]["id"]:r for r in ownership["manual_declarations"]}
    append_id=ownership["projected_get_append"]["original_generated_get_append_declaration"]
    entry_id=ownership["stable_entry_source"]
    req(append_id in generated and entry_id in generated,"different actual generated GetAppend and original app source identities")
    def physical_source(name):
        value=physical(source/name);req(pin(value)==ctx.census[name],"different current actual physical source "+name);return value
    span=ownership["projected_get_append_rust_span"];append_raw=physical_source(span["rust_path"]);fragment=append_raw[span["start"]:span["end"]]
    req(sha(fragment)==ownership["projected_get_append_rust"]["actual_emitted_rust_sha256"] and span["rust_path"]==generated[append_id]["current_rust_path"],"different actual generated GetAppend source counterpart")
    sig=re.findall(rb"(?:pub(?:\(crate\))?\s+)?fn\s+(s_\d+_g_GetAppend)\s*\([^\{]*?\)\s*->\s*[^\{]+\{",fragment)
    req(sig==[b"s_124_g_GetAppend"] and b"pub(crate) fn s_124_g_GetAppend(projected_owner: &crate::go_native_local_resource::LocalResourceProjectedRef<\'_, crate::hand_operations::Database>, mut v_126_g_key: crate::go_memory::Slice<u8>, mut v_127_g_dst: crate::go_memory::Slice<u8>) -> (crate::go_memory::Slice<u8>, crate::go_interface::InterfaceValue) {" in fragment and len(append_raw)==22349 and sha(append_raw)=="f80f4a2db5b1a4378c0a32bfe12cf9e7c610f81fef6a250669bad065653ff8f4","different exact actual generated GetAppend nil destination scoped receiver and byte ABI")
    append_symbol=sig[0].decode("ascii")
    def alias_for(source_path):
        rel=source_path.removeprefix("src/")
        pattern=rb'#\[path\s*=\s*"'+re.escape(rel.encode())+rb'"\]\s*(?:pub(?:\(crate\))?\s+)?mod\s+([A-Za-z_][A-Za-z0-9_]*)\s*;'
        choices=[]
        for name in sorted(ctx.census):
            if re.fullmatch(r"src/ir_pkg_\d+_g_[A-Za-z0-9_]+\.rs",name):
                data=physical_source(name);matches=re.findall(pattern,data)
                if matches:choices.append((name,data,matches))
        req(len(choices)==1 and len(choices[0][2])==1,"different exact unique source package alias/module ownership")
        name,data,match=choices[0];return name,data,match[0].decode("ascii")
    tree_path,tree_alias,tree_module=alias_for(span["rust_path"])
    req(tree_path=="src/ir_pkg_53_g_tree.rs" and tree_module=="source_384" and len(tree_alias)==1756
        and sha(tree_alias)=="829f09f6ea799502c970192ced4f342b97ba81c87e795833e1cc041f4eb24ca2"
        and b"pub(crate) use self::source_384::s_124_g_GetAppend;" in tree_alias,
        "different exact actual direct generated GetAppend package alias; no test-only reexport necessary")
    lower_alias=append_symbol
    def manual_wrapper(ident,suffix):
        row=manual[ident];w=row["current_physical_wrapper"];data=physical_source(w["wrapper_path"]);original=physical_source(w["original_rust_path"])
        module=Path(w["wrapper_path"]).stem
        found=re.findall(rb"pub\(crate\) use crate::"+re.escape(module.encode())+rb"::invoke as (s_\d+_g_"+suffix.encode()+rb");",original)
        req(len(found)==1 and sha(data)==w["wrapper_sha256"] and sha(original)==row["current_original_rust_sha256"],"different exact actual original wrapper source/reexport")
        signature=re.findall(rb"pub\(crate\) fn invoke\s*\([^\{]*?\)\s*->\s*[^\{]+\{",data)
        req(len(signature)==1 and b"crate::go_memory::Ptr<crate::go_native_local_resource::LocalResourceHeader<crate::hand_operations::Database>>" in signature[0]
            and b"crate::go_interface::InterfaceValue" in signature[0],"different actual current wrapper checked pointer-header/error ABI")
        return found[0].decode("ascii"),w["original_rust_path"],signature[0]
    open_symbol,ro_path,open_signature=manual_wrapper("go.func/v1:treedb.dev/readonly#Open","Open")
    close_symbol,close_path,close_signature=manual_wrapper("go.method/v1:treedb.dev/readonly#DB.Close","Close")
    req(ro_path==close_path,"different actual original readonly wrapper counterpart")
    ro_alias_path,ro_alias,ro_module=alias_for(ro_path)
    for symbol in (open_symbol,close_symbol):
        req(("pub(crate) use self::"+ro_module+"::"+symbol+";").encode() in ro_alias,"different exact original wrapper package alias")
    opts=re.findall(rb"crate::go_memory_types::(Record_\d+)",open_signature)
    req(len(opts)==1,"different actual checked original Options nominal Rust record");options=opts[0].decode("ascii")
    type_source=physical_source("src/go_memory_types.rs")
    record=re.findall(rb"(?:pub(?:\(crate\))?\s+)?struct\s+"+options.encode()+rb"\s*\{[^}]*\}",type_source)
    req(len(record)==1 and all(field in record[0] for field in (b"f_0_g_Dir",b"f_1_g_RemoteSegments",b"f_2_g_VerifyChecksums",b"f_3_g_RequireLatestRoot")),"different actual original Options fields")
    ro_raw=physical_source(ro_path)
    req(ro_path=="src/go/readonly/readonly.rs" and len(ro_raw)==11567 and sha(ro_raw)=="b2a181282c54153ed47b8c66887a6234f8cc00b3c62f18c80de87c0c9cb2fec8"
        and ro_alias_path=="src/ir_pkg_54_g_readonly.rs" and len(ro_alias)==1263 and sha(ro_alias)=="32aa9af56f56703f5542ab77bc5c540aaf51db12f07e03d82b836f192c5c95a3","different exact actual readonly source and alias")
    def selected_root(raw,marker,alias):
        names=set(re.findall(rb"\b(s_\d+_g_"+marker.encode()+rb")\b",raw))
        req(len(names)==1,"different unique actual selected original root "+marker)
        result=next(iter(names));req(result in alias,"different actual selected original root package alias");return result.decode("ascii")
    missing=selected_root(append_raw,"ErrKeyNotFound",tree_alias);closed=selected_root(ro_raw,"ErrClosed",ro_alias)
    before=physical_source("src/main.rs")
    req(len(before)==4007 and sha(before)=="c777970ccbdb4fb0e499bb6555745ffdb52ad8f397eacb03a77ffbe6c5e4175a","different exact current actual generated startup/main")
    calls=re.findall(rb"^    crate::ir_pkg_\d+_g_main::s_\d+_g_main\(\);\n",before,re.M)
    req(len(calls)==1 and before.endswith(calls[0]+b"}\n") and before.count(b"fn main() {\n")==1,"different exact original generated main call at tail")
    old=calls[0];after=before.replace(b"fn main() {\n",b"mod direct_capacity_driver;\nfn main() {\n",1).replace(old,b"    direct_capacity_driver::run();\n",1)
    req(after.replace(b"mod direct_capacity_driver;\n",b"",1).replace(b"    direct_capacity_driver::run();\n",old,1)==before,"different actual original startup bytes")
    bindings={"__OPTIONS_RECORD__":options,"__READONLY_ALIAS__":Path(ro_alias_path).stem,"__TREE_ALIAS__":Path(tree_path).stem,"__MISSING_ROOT__":missing,"__CLOSED_ROOT__":closed,
        "__GENERATED_APPEND__":lower_alias,"__OPEN__":open_symbol,"__CLOSE__":close_symbol}
    bound=template
    for field,value in bindings.items():
        req(bound.count(field.encode())==1,"different explicit direct test template binding")
        bound=bound.replace(field.encode(),value.encode(),1)
    names=set(ctx.census)-{PRIMARY_NAME,OWNERSHIP_NAME}
    for name in sorted(names):write(crate/name,after if name=="src/main.rs" else physical_source(name))
    write(crate/"src/direct_capacity_driver.rs",bound)
    derived={n:ctx.census[n] for n in names};derived["src/main.rs"]=pin(after);derived["src/direct_capacity_driver.rs"]=pin(bound)
    req(nd.census(crate)==derived and nd.census(source)==ctx.census,"different exact immutable current original/derived direct source")
    nd.freeze(crate);js(proof/"ACTUAL-DERIVED-DIRECT-CAPACITY-SOURCE-CENSUS.json",derived)
    js(proof/"ACTUAL-DIRECT-CAPACITY-SYMBOLS.json",{"bindings":bindings,"actual_generated_append_symbol":append_symbol,"actual_generated_append_span":span,
        "original_main":pin(before),"derived_main":pin(after),"original_tree_alias":pin(tree_alias),"tree_alias_unchanged":True,"old_main_invoked":False,"original_startup_unchanged":True})
    write(proof/"NEW-DIRECT-CAPACITY-DRIVER.rs.txt",bound)
    return derived

RUNTIME_ACTUAL=(10248567,"ae36f2f2968cacdc5b92329b475744af0645d98775f6da7ae6f12e10fd783456")
def verify_current_runtime_evidence(proof,archive,census_raw,primary_raw,ownership_raw):
    data,pins=archive_members(archive,RUNTIME_ACTUAL,108,53197671,"b454db3c947f054692ece4518c5bf4dbee0b46181806b9a6feef9eca8485e902")
    req((len(data["RESULT.json"]),sha(data["RESULT.json"]))==(8228,"aab1973dcd81cab8d5820b306a1ed43675a1d2a5d2c0ce9364c547fdf683d39e"),"different actual current runtime RESULT")
    row=json.loads(data["RESULT.json"])
    req(row["schema"]=="original-generated-archived-owned-projected-methods-get-append-experiment-offline-parity/v1" and row["status"]=="PASS"
        and row["actual_runnable_compiled"] is True and row["rust_runtime_executed"] is True and row["original_runtime_parity"] is True
        and row["actual_frozen_database_immutable"] is True and row["native_reexecution"] is False
        and data["ACTUAL-EMITTED-RUNNABLE-CENSUS.json"]==census_raw and data["ACTUAL-RUNNABLE-PRIMARY.json"]==primary_raw and data["ACTUAL-RUNNABLE-OWNERSHIP.json"]==ownership_raw,
        "different current actual original GetAppend successful runtime/current source custody")
    for mode in ("debug","release"):
        req(json.loads(data[mode+"-runnable-build.status.json"])["exit"]==0
            and json.loads(data[mode+"-detached-original-reader.status.json"])["exit"]==0
            and data[mode+"-detached-original-reader.stdout"]==b""
            and pin(data[mode+"-detached-original-reader.stderr"])=={"bytes":2013481,"sha256":"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363"},
            "different current actual original GetAppend full D/R and retained native parity")
    req(row["actual_new_projected_get_append_provider_tests"]["schema"]=="treedb-projected-get-append-provider-new-tests/v1","different actual current new provider proof")
    write(proof/"RETAINED-ACTUAL-QUALIFIED-GET-APPEND-RUNTIME-RESULT.json",data["RESULT.json"])
    js(proof/"RETAINED-ACTUAL-QUALIFIED-GET-APPEND-RUNTIME-RAW-PINS.json",pins)
    return json.loads(data["FULL-READONLY-INPUT-FREEZE.json"])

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
    global PHASE,PROOF
    p=argparse.ArgumentParser(description=__doc__)
    for k in ("repository","evidence","current-artifact","current-runtime-artifact","prior-capacity-artifact","writer-artifact","codec-artifact","sha-artifact","reader-artifact","rust-driver"):
        p.add_argument("--"+k,type=Path,required=True)
    a=p.parse_args();req(sys.platform=="linux" and os.uname().machine=="x86_64","different exact current hosted reader profile")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";parent=a.evidence.parent
    req(parent.resolve(strict=True)==parent and not a.evidence.exists() and repo not in a.evidence.parents,"fresh isolated actual direct capacity evidence")
    PROOF=a.evidence;PHASE="authenticate_exact_current_qualified_original_get_append_source_and_runtime"
    runtime=module(tools/"verify-treedb-original-projected-getappend-rust.py",HELPER,"direct_capacity_pure_runtime_custody")
    source=parent/"direct-capacity-actual-qualified-get-append-source";source.mkdir()
    census_raw,raw_pins=extract_current(a.current_artifact,source)
    census_path=parent/"direct-capacity-actual-qualified-get-append-census.json";write(census_path,census_raw)
    a.generated=source;a.census=census_path;a.census_sha256=CENSUS;a.trusted_primary_sha256=PRIMARY;a.trusted_ownership_sha256=OWNERSHIP
    ctx=runtime.prepare_frozen_runtime_inputs(a);proof,work,nd=ctx.proof,ctx.work,ctx.nd;PROOF=proof
    hand_pins={"hand_operations.rs":"a2cd87f039bb9d366dc64f0b8b7261b5f7083e1e528a30dc493f7ead26766a7c","reader.rs":"7549c710eded56ddc9bd566657eff2077de98fd090464026bdc1e7a19d47daaa","vlog_read.rs":"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"}
    primary_raw,ownership_raw,assets=runtime.validate_actual_runnable_source(source,ctx.census,PRIMARY,OWNERSHIP,True,True,hand_pins,True)
    primary=json.loads(primary_raw);ownership=json.loads(ownership_raw)
    write(proof/"ACTUAL-QUALIFIED-GET-APPEND-PRIMARY.json",primary_raw);write(proof/"ACTUAL-QUALIFIED-GET-APPEND-OWNERSHIP.json",ownership_raw)
    write(proof/"ACTUAL-QUALIFIED-GET-APPEND-CENSUS.json",census_raw);js(proof/"ACTUAL-QUALIFIED-GET-APPEND-RAW-PINS.json",raw_pins);nd.freeze(source)
    runtime_freeze=verify_current_runtime_evidence(proof,a.current_runtime_artifact,census_raw,primary_raw,ownership_raw)
    PHASE="restore_exact_prior_native_direct_rows_and_same_frozen_readonly_database"
    baseline,prior_freeze=direct_native_baseline(proof,a.prior_capacity_artifact)
    full=module(tools/"capture-treedb-original597-full-readonly-native.py",NATIVE_HELPER,"direct_capacity_pure_frozen_fixture")
    root_driver=full.load_exact(tools/"capture-treedb-root-record-native-baseline.py",full.ROOT_DRIVER_SHA,"direct_capacity_writer_custody")
    native=full.load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"direct_capacity_existing_fixture_custody")
    restore=full.load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"direct_capacity_fixture_constants")
    collector=native.module(tools/"capture-treedb-page-library-selection.py",restore.COLLECTOR_SHA,"direct_capacity_existing_fixture_collector")
    checker=full.load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",full.CHECKER_SHA,"direct_capacity_independent_writer_rows")
    db,reference,check_input=full.fixture(native,collector,root_driver,checker,a.writer_artifact,proof)
    db_map={n:{"bytes":p[0],"sha256":p[1]} for n,p in full.DB_PINS.items()}
    req(len(db_map)==11 and len(full.DB_DIRS)==4 and all(fr["actual_database"]==db_map and fr["actual_database_directories"]==full.DB_DIRS for fr in (runtime_freeze,prior_freeze)) and check_input(),
        "different exact frozen DB physical input for current actual runtime and prior native capacity direct rows")
    live=dict(checker.reference_rows(reference));req(len(live)==597,"different independent frozen DB live reference")
    expected=[(flag,key) for flag in (b"false",b"true") for key in (b"alpha/0000",b"alpha/0001",b"alpha/0002",b"alpha/0003",b"alpha/0005")]
    parsed=[]
    pattern=rb"cap checksum=(true|false) key=([a-f0-9]+) op=lower nil=(true|false) len=([0-9]+) cap=([0-9]+) err_nil=(true|false) missing=(true|false) closed=(true|false) value_hex=([a-f0-9]*)"
    for (flag,key),line in zip(expected,baseline.splitlines(),strict=True):
        row=re.fullmatch(pattern,line);req(row is not None,"different actual prior direct row format")
        c,k,nil,n,cap,err_nil,missing,closed,value=row.groups();raw=bytes.fromhex(value.decode())
        req((c,bytes.fromhex(k.decode()))==(flag,key) and raw==live.get(key,b"") and int(n)==len(raw)
            and closed==b"false" and (err_nil,missing)==((b"true",b"false") if key in live else (b"false",b"true"))
            and (nil==b"true")== (len(raw)==0) and len(raw)<=int(cap)<=65536,"different actual prior native direct lower source bytes/header/singleton role")
        parsed.append({"checksum":c.decode(),"key_hex":k.decode(),"nil":nil==b"true","len":int(n),"cap":int(cap),"err_nil":err_nil==b"true","missing":missing==b"true","value_sha256":sha(raw)})
    req(len(parsed)==10 and check_input(),"different complete prior actual direct capacity rows")
    PHASE="derive_direct_generated_get_append_only_driver_preserving_startup_and_selected_body"
    crate=work/"generated-runnable";crate.mkdir();template=exact(a.rust_driver,RUST_DRIVER)
    derived=bind_driver(ctx,crate,template,primary,ownership)
    cargo,rustenv,target,binname,empty,home,tmp,minsrc,vendor,check_rust=rust_dependencies(runtime,ctx,a,crate)
    built=[]
    PHASE="actual_new_go_free_direct_capacity_debug_release_build"
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        out,_=nd.run(proof,mode+"-direct-capacity-build",[cargo,"build","--bin",binname,"--locked","--offline","--message-format=json-render-diagnostics",*flags],crate,rustenv,timeout=900)
        exe=target/mode/binname;events=[json.loads(line) for line in out.splitlines()]
        arts=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")]
        req(len(arts)==1 and arts[0]["fresh"] is False and arts[0]["executable"]==str(exe)
            and sum(x.get("reason")=="build-finished" and x.get("success") is True for x in events)==1,"different actual new direct capacity ELF")
        dep=physical(target/mode/(binname+".d"));write(proof/(mode+"-direct-capacity.d"),dep)
        rules=[l for l in dep.decode().splitlines() if l.startswith(str(exe)+": ")];req(len(rules)==1,"different actual new linked root")
        paths=[Path(x) for x in rules[0].split(": ",1)[1].split()]
        req(paths and len(paths)==len(set(paths)) and all(path.is_absolute() and (crate in path.parents or minsrc in path.parents or vendor in path.parents) for path in paths),"different actual complete linked source closure")
        linked={p.relative_to(crate).as_posix():pin(physical(p)) for p in paths if crate in p.parents}
        external={str(p):pin(physical(p)) for p in paths if crate not in p.parents}
        expected_rust={n for n in derived if n.endswith(".rs")}
        req({n for n in linked if n.endswith(".rs")}==expected_rust and set(linked)<=set(derived) and all(p==derived[n] for n,p in linked.items())
            and {"src/main.rs","src/direct_capacity_driver.rs","src/go/internal/tree/tree.rs","src/go/readonly/readonly.rs","src/hand_operations.rs"}<=set(linked) and len(external)==50,"different actual exact linked direct component/dependencies")
        js(proof/(mode+"-ACTUAL-LINKED-DIRECT-CAPACITY-SOURCE.json"),{"generated":linked,"external":external})
        binary=physical(exe);req(binary.startswith(b"\x7fELF"),"different actual new Go-free direct capacity ELF")
        write(proof/(mode+"-direct-capacity-elf"),binary);detached=work/(mode+"-detached");detached.mkdir()
        rbin=detached/binname;write(rbin,binary);rbin.chmod(0o500);built.append((mode,exe,rbin,pin(binary),pin(dep)))
        check_rust();req(check_input() and nd.census(source)==ctx.census and nd.census(crate)==derived,"different immutable frozen DB/source after current direct Rust build")
    req(len(built)==2,"both new direct capacity Rust builds required")
    PHASE="actual_new_go_free_generated_get_append_direct_capacity_only_runs"
    profiles=[]
    for mode,exe,rbin,binary,dep in built:
        req(check_input(),"different immutable real DB before actual direct capacity run");check_rust()
        home=work/(mode+"-direct-capacity-home");tmp=work/(mode+"-direct-capacity-tmp");home.mkdir();tmp.mkdir()
        env={"PATH":str(empty),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
        req(not shutil.which("go",path=env["PATH"]) and not shutil.which("cargo",path=env["PATH"]) and set(x.name for x in rbin.parent.iterdir())=={binname},"different exact detached binary-only actual direct capacity input")
        try:out,err=nd.run(proof,mode+"-direct-capacity-run",[rbin],db,env,timeout=120)
        finally:
            check_rust();req(check_input() and pin(physical(exe))==binary==pin(physical(rbin)) and nd.census(source)==ctx.census and nd.census(crate)==derived,"different immutable DB/source/executable after actual direct capacity")
        req(out==b"" and err==baseline,"different actual generated direct GetAppend nil/len/cap/error/value vs exact prior native direct rows")
        profiles.append({"mode":mode,"binary":binary,"dep_info":dep,"stdout":pin(out),"stderr":pin(err),"actual_rows":10})
    js(proof/"RESULT.json",{"schema":"treedb-actual-original-generated-get-append-direct-capacity-control/v1","status":"PASS",
        "actual_current_generated_get_append_called_directly_literal_nil_destination":True,"prior_native_capacity_direct_rows":10,"actual_prior_native_direct_stderr":pin(baseline),
        "new_native_process_count":0,"prior_native_or_broad_application_reexecution":False,"compiler_reexecution":False,"expected_transcript_input":False,
        "original_selected_startup_preserved":True,"actual_frozen_database_immutable":True,"actual_observations":parsed,"profiles":profiles})
if __name__=="__main__":
    try:main()
    except Exception as e:
        if PROOF is not None and not (PROOF/"STOP.json").exists():
            PROOF.mkdir(parents=True,exist_ok=True);js(PROOF/"STOP.json",{"schema":"treedb-actual-original-generated-get-append-direct-capacity-stop/v1","phase":PHASE,"error":str(e),"new_native_process_count":0})
        raise
