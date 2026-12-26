#!/usr/bin/env python3
"""One distinct actual original Node metadata/revision/packed decoder component.
New fixture-only raw leaf preparation; no old app or provider unit replay.
Fresh generated Rust debug/release and one new original Node-only native oracle."""
import argparse,hashlib,io,json,os,re,shutil,stat,struct,subprocess,sys,types,zipfile,zlib
from pathlib import Path
from types import SimpleNamespace
SOURCE_HELPER_SHA="0b01bdcaa1723ae1e2e861559b93137b9ad39c2a038078b04dd9de8cbeb02f82"
RUNTIME_HELPER_SHA="b3909d505086671f4ff993829efaa3552edc206be5b60c02cfcc55570414a3f3"
NATIVE_HELPER_SHA="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
CURRENT=(89514905,"4642541c89547c018e0a30eea4db91c17f6312e6cd132975a953b21b0881c9ce",1159,
    "5062a9ef7ac1f594c379cf684bb7610f486ace65b88df65c0681e25f5807d4af",282956972)
CENSUS="576e9e288bed21f1793294a78e97cdfebaaa2bdc74cede935baffbfec3693c86"
PRIMARY="b31817bb511d2fd852314908419f6122b9c09b814c4705c031626a3fa6bbc5fa"
OWNERSHIP="468617896756ac2bc21617ec6a939413f595728f6d10440864a018071c26cb12"
PRIMARY_NAME="go2rust-archived-owned-projected-methods-get-append-experiment.json"
OWNERSHIP_NAME="go2rust-archived-owned-projected-methods-get-append-ownership.json"
HAND={"hand_operations.rs":"a2cd87f039bb9d366dc64f0b8b7261b5f7083e1e528a30dc493f7ead26766a7c",
    "reader.rs":"7549c710eded56ddc9bd566657eff2077de98fd090464026bdc1e7a19d47daaa",
    "vlog_read.rs":"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"}
MAIN=(4007,"c777970ccbdb4fb0e499bb6555745ffdb52ad8f397eacb03a77ffbe6c5e4175a")
PREP=(4152,"0c190187b2de06259d0e654977f475186cb1797783d9ef1494f9ab19e881e1a0")
DRIVER=(2422,"c99376e7c8a1ea55d304e0205a62d461d2b289ba6034d6d38d52325d78ba8f83")
NATIVE=(3615,"3a4ff59401ae8f2fedbbbd46beaabd401d54e9ab0e1634cd3b0cdb18ac90f4de")
COMPONENT_RECEIPT="go2rust-original-node-physical-prefixv2-component.json"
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
    data=physical(path);req(sha(data)==digest,"different retained ordinary proof helper "+str(path))
    scope={"__name__":name,"__file__":str(path)}
    exec(compile(data,str(path),"exec"),scope,scope);return SimpleNamespace(**scope)
def write(path,data):
    req(not path.exists() and not path.is_symlink(),"refuse existing node observation output "+str(path))
    path.parent.mkdir(parents=True,exist_ok=True);path.write_bytes(data)
def js(path,obj):write(path,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode())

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


def retained_current_source(a,shared,runtime,dest):
    with shared.exact_known_archive(a.qualified_get_append_source_artifact,CURRENT) as z:
        ix,rows=shared.archive_index(z,CURRENT)
        req(sum(r["bytes"] for r in rows.values())==CURRENT[4],"different exact previous actual source raw expanded")
        census_raw=shared.member(z,ix,rows,"GENERATED-PROJECTED-METHODS-GET-APPEND-PHYSICAL-CENSUS.json",CENSUS)
        census=json.loads(census_raw);prefix="generated-projected-methods-get-append/"
        req(len(census_raw)==28109 and sum(n.endswith(".rs") for n in census)==170 and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census),
            "different exact previous actual physical reader source")
        for name,p in sorted(census.items()):
            value=shared.member(z,ix,rows,prefix+name);req(pin(value)==p,"different actual previous reader physical source");write(dest/name,value)
        result=json.loads(shared.member(z,ix,rows,"RESULT.json","9fdd1d84a1e7f5b6ce6d2d5a1df10d441a2a343b19ba38f3acad013069efee13"))
        req(result["status"]=="PROJECTED_METHODS_GET_APPEND_SOURCE_EMITTED_NOT_EXECUTED" and result["actual_current_generated_count"]==16
            and result["actual_retained_manual_count"]==11 and result["actual_primary_receipt"]["sha256"]==PRIMARY
            and result["actual_ownership_ledger"]["sha256"]==OWNERSHIP and result["actual_generated_census"]["sha256"]==CENSUS,
            "different exact previous actual source-only qualification")
        runtime.validate_actual_runnable_source(dest,census,PRIMARY,OWNERSHIP,True,True,HAND,True)
    return census_raw,census

def derive_fixture_prep(nd,source,prior,work,proof,prep):
    crate=work/"generated-runnable";shutil.copytree(source,crate)
    req(nd.census(crate)==prior,"different immutable prior copied fixture preparation source")
    crate.chmod(0o700);(crate/"src").chmod(0o700)
    for receipt in (PRIMARY_NAME,OWNERSHIP_NAME):
        (crate/receipt).unlink()
    path=crate/"src/reader.rs";reader=exact(path,(44954,HAND["reader.rs"]))
    req(b"prepare_exact_node_leaf_fixture" not in reader,"unexpected prior fixture prep helper")
    path.chmod(0o600);path.write_bytes(reader+prep);path.chmod(0o400)
    main_path=crate/"src/main.rs";main=exact(main_path,MAIN)
    token=b"\nfn main() {"
    req(main.count(token)==1 and main.rstrip().endswith(b"}") and b"mod reader;" in main,"different actual original main layout")
    before=main.split(token)[0]
    new_main=before+b'''
fn main() {
    let db=std::path::PathBuf::from(std::env::var_os("RG_NODE_PREP_DB").expect("exact frozen database"));
    let out=std::path::PathBuf::from(std::env::var_os("RG_NODE_LEAF_DIR").expect("exact raw leaf destination"));
    crate::reader::prepare_exact_node_leaf_fixture(&db,&out).expect("exact checked four selected physical leaf pages");
}
'''
    main_path.chmod(0o600);main_path.write_bytes(new_main);main_path.chmod(0o400)
    census=nd.census(crate)
    req(set(census)==set(prior)-{PRIMARY_NAME,OWNERSHIP_NAME}
        and {n for n in census if census[n]!=prior[n]}=={"src/main.rs","src/reader.rs"}
        and physical(path)==reader+prep and physical(main_path)==new_main,"different distinct fixture-only derivative")
    nd.freeze(crate);js(proof/"DERIVED-FIXTURE-PREP-PHYSICAL-CENSUS.json",census)
    js(proof/"DERIVED-FIXTURE-PREP-ONLY.json",{"previous_generated_main_executed":False,"prior_startup_executed":False,"old_apps_or_provider_tests_executed":False,
        "physical_differing_source_paths":["src/main.rs","src/reader.rs"],"old_main":pin(main),"new_main":pin(new_main),"old_reader":pin(reader),"new_reader":pin(reader+prep),
        "all_other_nonreceipt_bytes_unchanged":True})
    return crate,census

def actual_build(nd,proof,label,cargo,env,target,crate,census,binname,mode,dependencies=()):
    flags=["--release"] if mode=="release" else []
    data,_=nd.run(proof,label,[cargo,"build","--bin",binname,"--locked","--offline","--message-format=json-render-diagnostics",*flags],crate,env,timeout=900)
    exe=target/mode/binname;dep=target/mode/(binname+".d")
    events=[json.loads(l) for l in data.splitlines()]
    arts=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")]
    req(len(arts)==1 and arts[0]["fresh"] is False and arts[0]["executable"]==str(exe) and str(exe) in arts[0]["filenames"]
        and len([x for x in events if x.get("reason")=="build-finished" and x.get("success") is True])==1,"different actual compiled test executable")
    dep_raw=physical(dep);write(proof/(label+".d"),dep_raw)
    rules=[l for l in dep_raw.decode().splitlines() if l.startswith(str(exe)+": ")]
    req(len(rules)==1,"missing exact actual compiled dependency rule")
    names=rules[0].split(": ",1)[1].split();req(names and len(names)==len(set(names)),"different compiled prerequisite roster")
    linked={};external={}
    for n in names:
        path=Path(n);req(path.is_absolute(),"different exact absolute compiled prerequisite")
        raw=physical(path)
        if crate in path.parents:
            rel=path.relative_to(crate).as_posix();req(rel in census and pin(raw)==census[rel],"different actual linked source bytes")
            if path.suffix==".rs":linked[rel]=pin(raw)
        else:
            req(any(parent in path.parents for parent in dependencies),"unexpected compiled external dependency");external[n]=pin(raw)
    req(linked=={n:p for n,p in census.items() if n.endswith(".rs")},"different exact compiled source roster")
    req(nd.census(crate)==census,"different immutable source after build")
    binary=physical(exe);req(binary.startswith(b"\x7fELF"),"different actual compiled ELF")
    detached=proof.parent/(label+"-detached");detached.mkdir();actual=detached/binname
    write(actual,binary);actual.chmod(0o500);write(proof/(label+".elf"),binary)
    js(proof/(label+".linked.json"),{"generated_or_derived":linked,"retained_dependencies":external})
    return actual,pin(binary),pin(dep_raw)

def leaf_fixture_receipt(proof,leafdir,stdout):
    lines=stdout.splitlines();req(len(lines)==4,"different exact four fixture leaf outputs")
    pat=rb"leaf=(\d+) page=(\d+) flags=([0-9a-f]{4}) count=(\d+) page_checksum=(\d+) offset=(\d+) length=(\d+) file_id=(\d+) bytes=(\d+) sha256=([a-f0-9]{64})"
    rows=[];record_offsets=set();pointers=set()
    prior_headers={0:(0,0xf044,160,0x2deab519),3590:(0,0xf044,160,0x7b1bf428),6668:(0,0xf044,159,0x56970588),9727:(0,0xf044,118,0xc047c327)}
    for i,line in enumerate(lines):
        m=pat.fullmatch(line);req(m is not None,"different raw fixture leaf receipt row")
        a=m.groups();index,page,flags,count,crc,offset,length,file_id,size,digest=int(a[0]),int(a[1]),int(a[2],16),int(a[3]),int(a[4]),int(a[5]),int(a[6]),int(a[7]),int(a[8]),a[9].decode()
        path=leafdir/f"leaf-{i}.bin";raw=physical(path)
        req((index,size,len(raw),flags,count)==(i,4096,4096,0xf044,[160,160,159,118][i])
            and struct.unpack_from("<QIHH",raw)==(page,crc,flags,count) and zlib.crc32(raw[:8]+b"\0"*4+raw[12:])==crc
            and sha(raw)==digest and ((file_id&0x7fffffff)>>23)==255 and (page,flags,count,crc)==prior_headers.get(offset-4)
            and offset-4 not in record_offsets and (offset,length,file_id) not in pointers,
            "different actual selected leaf raw header/CRC/hash/pointer/count")
        record_offsets.add(offset-4);pointers.add((offset,length,file_id))
        rows.append({"path":path.name,"page":page,"crc":crc,"flags":flags,"count":count,"ptr":[offset,length,file_id],"raw":pin(raw)})
        path.chmod(0o400)
    req(set(p.name for p in leafdir.iterdir())=={row["path"] for row in rows} and sum(r["count"] for r in rows)==597 and record_offsets==set(prior_headers),
        "different exact four authenticated physical leaf files")
    leafdir.chmod(0o500)
    js(proof/"RAW-PHYSICAL-LEAF-FIXTURE.json",{"rows":rows,"old_application_invoked":False,"user_value_record_reads":0,"selected_leaf_record_reads":4,"total_rows":597})
    def check():
        req(set(p.name for p in leafdir.iterdir())=={r["path"] for r in rows}
            and all(pin(physical(leafdir/r["path"]))==r["raw"] and stat.S_IMODE((leafdir/r["path"]).lstat().st_mode)==0o400 for r in rows)
            and stat.S_IMODE(leafdir.lstat().st_mode)==0o500,"different immutable physical leaf fixture")
        return True
    check();return rows,check

def native_test(nd,proof,work,ctx,prior_source,go_raw):
    root,go,env,check_source=ctx.root,ctx.go,dict(ctx.env),ctx.check_source
    package=root/"internal/node";req(package.resolve(strict=True)==package,"different exact original node package")
    check_source();old_tests={str(p):pin(physical(p)) for p in sorted(package.glob("*_test.go"))}
    authored=work/"exact_physical_prefixv2_leaf_oracle_test.go";write(authored,go_raw);authored.chmod(0o444)
    virtual=package/authored.name;req(not virtual.exists() and not virtual.is_symlink(),"different fresh authored node test")
    overlay=work/"node-native-overlay.json";js(overlay,{"Replace":{**{n:"" for n in old_tests},str(virtual):str(authored)}})
    js(proof/"ACTUAL-OLD-NODE-TEST-PHYSICAL-PINS.json",old_tests);write(proof/"ACTUAL-NODE-NATIVE-OVERLAY.json",physical(overlay))
    write(proof/"ACTUAL-NEW-NODE-ORACLE.go.txt",go_raw)
    req(env["GOPROXY"]=="off" and env["GOSUMDB"]=="off" and env["GOTOOLCHAIN"]=="local" and env["GOVCS"]=="*:off","different pinned offline original SDK/cache profile")
    data,_=nd.run(proof,"node-native-package-list",[go,"list","-json","-mod=readonly","-overlay",overlay,"./internal/node"],root,env,timeout=600)
    selection=json.loads(data);ledger=json.loads(physical(prior_source/OWNERSHIP_NAME))
    expected={Path(row["go_file"]).name for row in ledger["actual_source_files"] if row["package"]=="treedb.dev/internal/node"}
    req(selection["ImportPath"]=="treedb.dev/internal/node" and selection["Dir"]==str(package) and expected
        and set(selection["GoFiles"])==expected and len(selection["GoFiles"])==len(expected)
        and selection.get("TestGoFiles")==[virtual.name] and not selection.get("XTestGoFiles")
        and not selection.get("CgoFiles") and not selection.get("Error") and not selection.get("DepsErrors"),"different exact original node production files and sole new oracle")
    js(proof/"ACTUAL-AUTHORED-ONLY-NODE-PACKAGE.json",selection)
    def immutable():
        check_source()
        req({str(p):pin(physical(p)) for p in sorted(package.glob("*_test.go"))}==old_tests and physical(authored)==go_raw and not virtual.exists(),
            "different exact unchanged original node source/test overlay")
        return True
    immutable()
    exe=work/"native-physical-node-oracle"
    nd.run(proof,"node-native-build",[go,"test","-c","-p=2","-trimpath","-buildvcs=false","-mod=readonly","-overlay",overlay,"-o",exe,"./internal/node"],root,env,timeout=900)
    binary=physical(exe);req(binary.startswith(b"\x7fELF"),"different fresh actual native Node test ELF")
    write(proof/"node-native.elf",binary);immutable()
    return exe,pin(binary),env,immutable

def validate_observations(stderr,leafdir,leaves):
    rows=[];pattern=rb"leaf=(\d+) page=(\d+) row=(\d+) flags=(\d+) start=(\d+) end=(\d+) revision=(\d+) nil=(true|false) len=(\d+) value_hex=([a-f0-9]*) offset=(\d+) length=(\d+) file_id=(\d+)"
    lines=stderr.splitlines();req(len(lines)==597 and stderr.endswith(b"\n"),"different complete actual 597 raw leaf tuple rows")
    pos=0;counts={"inline":0,"pointer":0,"tombstone":0,"inline_empty":0}
    for i,l in enumerate(leaves):
        raw=physical(leafdir/l["path"])
        for row in range(l["count"]):
            m=pattern.fullmatch(lines[pos]);req(m is not None,"different actual leaf tuple row envelope");pos+=1;a=m.groups()
            leaf,page,index,flags,start,end,revision=[int(x) for x in a[:7]]
            nil=a[7]==b"true";length=int(a[8]);value=bytes.fromhex(a[9].decode());pointer=tuple(int(x) for x in a[10:])
            req((leaf,page,index)==(i,l["page"],row) and 0<=start<=end<=4096 and length==len(value),"different actual physical leaf identity/bounds")
            if flags&2:
                req(nil and not value and pointer==(0,0,0),"different actual tombstone tuple");counts["tombstone"]+=1
            elif flags&1:
                req(nil and not value and end-start==12 and pointer==struct.unpack("<III",raw[start:end]),"different actual packed pointer tuple from raw leaf bytes");counts["pointer"]+=1
            else:
                req(not nil and pointer==(0,0,0) and value==raw[start:end],"different actual inline physical bytes/nilness")
                counts["inline"]+=1;counts["inline_empty"]+=int(not value)
            rows.append({"leaf":leaf,"page":page,"row":index,"flags":flags,"revision":revision,"nil":nil,"length":length,"value_sha256":sha(value),"ptr":pointer})
    req(pos==597,"different complete actual physical row count")
    return {"rows":len(rows),"counts":counts,"actual_raw_observations":rows}


def validate_component(ctx,out,driver):
    nd=ctx.nd
    census=nd.census(out);receipt_raw=nd.raw(out/COMPONENT_RECEIPT);receipt=nd.object_json(receipt_raw)
    req(receipt["Schema"]=="go2rust-archived-original-node-physical-prefixv2-component/v1"
        and receipt["Status"]=="actual_checked_original_node_metadata_revision_packed_decoder_emission_not_executed"
        and receipt["HandObservationDriver"] is True and not receipt["GeneratedFullValueView"] and not receipt["OriginalWholeStartupExecuted"] and not receipt["RustExecuted"]
        and len(receipt["SelectedOriginalRoots"])==6 and receipt["ActualSingletonStore"] and receipt["SelectedStartup"],"different actual original selected component scope")
    physical_rows={r["path"]:r for r in receipt["PhysicalFiles"]}
    req(len(physical_rows)==len(receipt["PhysicalFiles"]) and set(physical_rows)==set(census)-{COMPONENT_RECEIPT}
        and all({"bytes":p["bytes"],"sha256":p["sha256"]}==census[n] for n,p in physical_rows.items())
        and nd.raw(out/"src/observation_driver.rs")==driver
        and physical_rows["src/observation_driver.rs"]["role"]=="explicit_hand_physical_observation_driver",
        "different exact actual emitted component files and explicit observation driver")
    frames=receipt["ActualGeneratedFrames"];instances=set();spans={}
    required={"NewNodeView","PageID","Count","leafColumnarPrefixV2ValueMetaAt","leafColumnarPrefixV2RevisionAt","DecodePackedValuePtr"}
    actual=set()
    for row in frames:
        inst=row["source_instance"];name=row.get("original_declaration","")
        source=ctx.root/row["original_go_file"];path=row["actual_generated_rust_file"];data=nd.raw(out/path)
        start,end=row["RustStart"],row["RustEnd"]
        req(inst>0 and inst not in instances and sha(nd.raw(source))==row["original_go_sha256"]
            and 0<=start<end<=len(data) and sha(data[start:end])==row["RustSHA256"] and path in census,"different exact original source frame and physical Rust span")
        req(all(end<=a or b<=start for a,b in spans.get(path,[])),"overlapping actual source frame spans")
        spans.setdefault(path,[]).append((start,end));instances.add(inst)
        if name:actual.add(name.split("#",1)[-1].rsplit(".",1)[-1])
    req(required<=actual,"missing selected actual ordinary generated Node/page roots")
    nd.readonly(out);return census,receipt_raw,receipt

def main():
    global PROOF,PHASE
    boot=argparse.ArgumentParser(add_help=False);boot.add_argument("--repository",type=Path,required=True)
    initial,_=boot.parse_known_args();repo=initial.repository.resolve(strict=True);tools=repo/"scripts/verify"
    shared=module(tools/"qualify-treedb-original-observer-maintained.py",SOURCE_HELPER_SHA,"node_existing_source_custody")
    runtime=module(tools/"verify-treedb-original-projected-getappend-rust.py",RUNTIME_HELPER_SHA,"node_existing_runtime_custody")
    p=argparse.ArgumentParser(description=__doc__);shared.add_retained_observer_source_arguments(p)
    for k in ("qualified-get-append-source-artifact","writer-artifact","codec-artifact","sha-artifact","reader-artifact","rust-driver","go-oracle","fixture-prep"):
        p.add_argument("--"+k,type=Path,required=True)
    a=p.parse_args();PROOF=a.evidence
    PHASE="existing_original_source_custody_no_prior_native"
    ctx=shared.prepare_retained_observer_inputs(a);proof=ctx.proof;PROOF=proof
    prep_raw=exact(a.fixture_prep,PREP);driver=exact(a.rust_driver,DRIVER);go_raw=exact(a.go_oracle,NATIVE)
    prior_source=proof/"retained-exact-actual-GetAppend-source";prior_source.mkdir()
    raw_census,prior=retained_current_source(a,shared,runtime,prior_source)
    census_path=proof/"RETAINED-EXACT-GETAPPEND-CENSUS.json";write(census_path,raw_census)
    ctx.nd.readonly(prior_source)
    # The existing direct read-only dependency setup is used in this fresh
    # fixture-only preparation proof directory, never its prior runtime path.
    detached_args=SimpleNamespace(**vars(a))
    detached_args.generated=prior_source;detached_args.census=census_path;detached_args.census_sha256=CENSUS
    detached_args.trusted_primary_sha256=PRIMARY;detached_args.trusted_ownership_sha256=OWNERSHIP
    detached_args.evidence=proof/"fixture-prep-rust-proof"
    rc=runtime.prepare_frozen_runtime_inputs(detached_args);nd=rc.nd;rp=rc.proof;work=rc.work
    PHASE="actual_new_ordinary_node_source_component_emission"
    component=proof/"actual-generated-node-component"
    env=dict(ctx.env,RG_NODE_ORIGINAL_SOURCE=str(ctx.root),RG_NODE_OWNED_V11_MANIFEST=str(ctx.stage/"adapters.json"),RG_NODE_LEAF_EMIT_OUT=str(component))
    stdout,stderr=nd.run(proof,"actual-compiler-node-emission",[ctx.go,"test","-p=2","-mod=readonly","-buildvcs=false","-count=1","-v","./internal/compiler","-run","^TestTypedIRArchivedOriginalNodePhysicalPrefixV2Component$"],ctx.repo,env,timeout=1800)
    req(b"--- PASS: TestTypedIRArchivedOriginalNodePhysicalPrefixV2Component" in stdout and not stderr and component.is_dir(),
        "different actual current Node component emission; absence of source is not success")
    ctx.check_source();ctx.immutable_prior()
    census,receipt_raw,receipt=validate_component(ctx,component,driver);js(proof/"ACTUAL-GENERATED-NODE-PHYSICAL-CENSUS.json",census)
    PHASE="new_fixture_only_preparation_source_and_exact_offline_rust_tools"
    prep_crate,prep_census=derive_fixture_prep(nd,prior_source,prior,work,rp,prep_raw)
    cargo,build_env,target,prep_bin,empty,home,tmp,minsrc,vendor,check_deps=rust_dependencies(runtime,rc,detached_args,prep_crate)
    component_target=work/"component-target";component_env=dict(build_env,CARGO_TARGET_DIR=str(component_target))
    meta=json.loads(nd.run(proof,"node-component-cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],component,component_env)[0])
    req(len(meta["packages"])==1 and meta["packages"][0]["manifest_path"]==str(component/"Cargo.toml")
        and meta["packages"][0]["dependencies"]==[] and len(meta["packages"][0]["targets"])==1
        and meta["packages"][0]["targets"][0]["name"]=="original_node_physical_prefixv2","different no-external-dependency ordinary Node component crate")
    PHASE="fresh_both_actual_generated_rust_builds_before_any_native"
    binaries={}
    for mode in ("debug","release"):
        binaries[mode]=actual_build(nd,proof,mode+"-node-component-build",cargo,component_env,component_target,component,census,"original_node_physical_prefixv2",mode)
    check_deps();ctx.check_source();ctx.immutable_prior()
    PHASE="distinct_fixture_only_raw_four_leaf_preparation"
    full=module(tools/"capture-treedb-original597-full-readonly-native.py",NATIVE_HELPER_SHA,"node_existing_immutable_fixture_setup")
    root_driver=full.load_exact(tools/"capture-treedb-root-record-native-baseline.py",full.ROOT_DRIVER_SHA,"node_existing_writer_custody")
    native=full.load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"node_existing_fixture_custody")
    restore=full.load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"node_existing_fixture_constants")
    collector=native.module(tools/"capture-treedb-page-library-selection.py",restore.COLLECTOR_SHA,"node_existing_fixture_collector")
    checker=full.load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",full.CHECKER_SHA,"node_existing_writer_reference")
    db,reference,check_db=full.fixture(native,collector,root_driver,checker,a.writer_artifact,rp)
    req(len(checker.reference_rows(reference))==597 and check_db(),"different exact frozen fixture input")
    prep_exe,prep_bin_pin,prep_dep_pin=actual_build(nd,rp,"new-leaf-fixture-prep-build",cargo,build_env,target,prep_crate,prep_census,prep_bin,"release",(minsrc,vendor))
    leafdir=proof/"frozen-physical-leaf-pages";leafdir.mkdir()
    prep_env={"PATH":str(empty),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC","RG_NODE_PREP_DB":str(db),"RG_NODE_LEAF_DIR":str(leafdir)}
    try:stdout,stderr=nd.run(rp,"new-leaf-fixture-prep-run",[prep_exe],work,prep_env,timeout=180)
    finally:check_db();check_deps();req(pin(physical(prep_exe))==prep_bin_pin and nd.census(prior_source)==prior,"different prior source or fixture-only test ELF")
    req(not stderr,"unexpected raw fixture preparation stderr")
    leaves,check_leaves=leaf_fixture_receipt(proof,leafdir,stdout)
    PHASE="one_new_actual_native_node_only_oracle"
    exe,native_pin,native_env,check_native=native_test(nd,proof,work,ctx,prior_source,go_raw)
    native_env={"PATH":str(empty),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC","RG_NODE_LEAF_DIR":str(leafdir)}
    try:native_out,native_err=nd.run(proof,"node-native-run",[exe,"-test.run=^TestRustyGopherPhysicalPrefixV2ValueView$","-test.count=1","-test.parallel=1"],work,native_env,timeout=180)
    finally:check_db();check_leaves();check_native();req(pin(physical(exe))==native_pin,"different actual standalone Node oracle ELF")
    req(native_out==b"PASS\n","different actual sole native Node oracle output")
    observed=validate_observations(native_err,leafdir,leaves)
    PHASE="actual_go_free_fresh_node_component_debug_release_parity"
    profiles=[]
    for mode in ("debug","release"):
        exe,bin_pin,dep_pin=binaries[mode]
        env={"PATH":str(empty),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC","RG_NODE_LEAF_DIR":str(leafdir)}
        req(not shutil.which("go",path=env["PATH"]) and not shutil.which("cargo",path=env["PATH"]),"different Go-free component run")
        try:actual_out,actual_err=nd.run(proof,mode+"-node-generated-run",[exe],work,env,timeout=180)
        finally:check_db();check_leaves();check_deps();check_native();req(pin(physical(exe))==bin_pin and nd.census(component)==census,"different immutable actual compiled component/source")
        req(actual_out==b"" and actual_err==native_err and validate_observations(actual_err,leafdir,leaves)==observed,
            "different actual generated Node metadata/revision/packed pointer and inline observation vs native")
        profiles.append({"mode":mode,"binary":bin_pin,"dep_info":dep_pin,"actual_rows":597,"raw_stderr":pin(actual_err)})
    ctx.check_source();ctx.immutable_prior()
    js(proof/"ACTUAL-NODE-LEAF-TUPLE-OBSERVATIONS.json",observed)
    js(proof/"RESULT.json",{"schema":"original-node-physical-prefixv2-component-qualification/v1","status":"PASS",
        "actual_compiler_emission":True,"generated_original_node_metadata_revision_packed_decoder":True,"generated_full_original_value_view":False,
        "explicit_hand_observation_driver":True,"original_whole_startup_or_application_executed":False,"actual_selected_raw_leaf_records":4,
        "actual_user_value_record_reads":0,"actual_native_new_run_count":1,"prior_native_rust_app_or_provider_reexecution":False,
        "actual_frozen_database_and_leaf_pages_immutable":True,"actual_native_rows":597,"actual_native_stderr":pin(native_err),
        "actual_component_receipt":pin(receipt_raw),"actual_component_census":census,"actual_generated_frames":len(receipt["ActualGeneratedFrames"]),
        "actual_leaf_tuple_counts":observed["counts"],"profiles":profiles,"expected_transcript_input":False})
if __name__=="__main__":
    try:main()
    except (OSError,TypeError,ValueError,KeyError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None and PROOF.is_dir():
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"old_native_or_application_reexecution":False},indent=2)+"\n")
        print("STOP:",e,file=sys.stderr);sys.exit(1)
