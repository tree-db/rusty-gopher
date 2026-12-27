#!/usr/bin/env python3
"""Fresh bounded full original observer reader with one explicit hand-asset generated-strip overlay.
Prior compiler-emitted ownership remains historical, no original compiler/source/native replay.
"""
import argparse,hashlib,io,json,os,pathlib,shutil,stat,subprocess,sys,tomllib,types,zipfile
from pathlib import Path,PurePosixPath
from types import SimpleNamespace

SOURCE_ZIP=(185070312,"4de8d82a5c3d951fd6460f09a9db8a5cfb927c65d28b7d3933f53999c93c01a6")
RUNTIME_ZIP=(10229651,"6e193d15a3b6d58cb41b6fb41930420ac67c2a0747fd67298e928f2828991edc")
CENSUS_SHA="352cd3819de7edc873ad77d02d05dc3fccd5cbb3dcf34e767d7ee2df3ed89459"
PRIMARY_SHA="7bf77a7473accf1426218c37f73dac515beaf091100717d5db6e64212e20cb91"
OWNERSHIP_SHA="ab54f5a6429d38fed8d49de06bd2dc8c91a2a9f441567bc55e5881f48484d417"
PRIOR_HAND={"hand_operations.rs":"22a770a77627e465972dad0c1081af3fceb28c5d18220d7a1ad78a949d361de8",
            "reader.rs":"21feb000745679441b40b4b2079f81f06248ff82f9f4f9173641a932f7138d16",
            "vlog_read.rs":"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"}
NEW_HAND="testdata/typed_ir/treedb_readonly_original_projected_get_strip/vlog_read.rs"
NEW_HAND_SHA="d9d1823de3381cbf74bf1893dfe4c71b9eeab4dfa49b2507b29c36fc52881143"
LIBRARY_SOURCE="testdata/typed_ir/treedb_readonly_vlog_generated_strip"
LOCAL_PACKAGE="rg_valuelog_strip_fragment"
LOCAL_FILES={
  "endian-read-fragment.json": {
    "bytes": 184447,
    "sha256": "98ace95d3393050c225a12e5128b25325963e659eff4e6036627a8eae75912d1"
  },
  "go_callable.rs": {
    "bytes": 4908,
    "sha256": "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"
  },
  "go_fmt_scalar.rs": {
    "bytes": 77657,
    "sha256": "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"
  },
  "go_interface.rs": {
    "bytes": 21738,
    "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
  },
  "go_interface_std.rs": {
    "bytes": 27581,
    "sha256": "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"
  },
  "go_memory.rs": {
    "bytes": 29410,
    "sha256": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
  },
  "go_memory_types.rs": {
    "bytes": 82,
    "sha256": "d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1"
  },
  "method.rs": {
    "bytes": 9013,
    "sha256": "832e5dafd99133ce5078745021896f1541b03c285976ce84e293d78a2c954b40"
  },
  "Cargo.toml": {
    "bytes": 151,
    "sha256": "416ef28a61b2866ab9e2c1f87a77cecbba8d568426a3f76bb0ce7dcd28d9e8d0"
  },
  "lib.rs": {
    "bytes": 3117,
    "sha256": "41765429d2c61450e05caff228e9943b63763ec9f4ac08fa7993cfddf33947fb"
  },
  "PROVENANCE.json": {
    "bytes": 4498,
    "sha256": "a3a5a94e45a8ce37c255dd504a866fc8be435f63aa7bfc6a413c085ac824972d"
  },
  "RUNTIME-QUALIFICATION.json": {
    "bytes": 3750,
    "sha256": "58815d503f3fdd8173182bf8c51e419e37cc61873ec5b56b31e9f71934e63801"
  }
}
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(data):return hashlib.sha256(data).hexdigest()
def raw(path):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different physical regular file "+str(path))
    return path.read_bytes()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def write(path,data):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as f:f.write(data)
def emit(path,doc):write(path,(json.dumps(doc,sort_keys=True,indent=2)+"\n").encode())
def module(path,expected):
    data=raw(path);req(sha(data)==expected,"different immutable historical custody helper")
    env={"__name__":"retained_custody_only","__file__":str(path)}
    exec(compile(data,str(path),"exec"),env,env)
    return env
def checked_archive(path,expected):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode) and path.stat().st_size==expected[0],
        "different retained physical archive extent")
    digest=hashlib.sha256()
    with path.open("rb") as f:
        while True:
            block=f.read(1<<20)
            if not block:break
            digest.update(block)
    req(digest.hexdigest()==expected[1] and path.stat().st_size==expected[0],"different exact retained artifact ZIP")
    return zipfile.ZipFile(path,"r")
def index_archive(z):
    rows=z.infolist();indexed={r.filename:r for r in rows}
    req(0<len(rows)<=30000 and len(rows)==len(indexed),"different bounded unique retained archive inventory")
    return indexed
def member(z,index,name,expected=None,limit=32<<20):
    r=index[name];p=PurePosixPath(name)
    req(name and p.as_posix()==name and not p.is_absolute() and ".." not in p.parts and "\\" not in name and
        not r.is_dir() and not r.flag_bits&1 and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and
        0<=r.file_size<=limit,"different retained regular archive member")
    if expected is not None:req(r.file_size==expected["bytes"],"different exact selected retained member extent")
    with z.open(r) as f:data=f.read(limit+1)
    req(len(data)==r.file_size and len(data)<=limit and (expected is None or pin(data)==expected),"different exact retained member bytes")
    return data

def restore_prior(a,retained):
    retained.mkdir(mode=0o700)
    with checked_archive(a.source_artifact,SOURCE_ZIP) as z:
        rows=index_archive(z)
        source_result_raw=member(z,rows,"RESULT.json")
        census_raw=member(z,rows,"GENERATED-PROJECTED-METHODS-GET-PHYSICAL-CENSUS.json")
        req(sha(census_raw)==CENSUS_SHA,"different exact prior compiler physical census")
        census=json.loads(census_raw);source_result=json.loads(source_result_raw)
        req(source_result["schema"]=="treedb-original-projected-methods-get-source-qualification/v1" and
            source_result["status"]=="PROJECTED_METHODS_GET_SOURCE_EMITTED_NOT_EXECUTED" and
            source_result["runnable_entrypoint"] is True and source_result["rust_emitted"] is True and
            source_result["actual_retained_manual_count"]==11 and source_result["actual_separate_projected_lower_count"]==2 and
            source_result["source_startup_execution_authority"] is False and source_result["original_unentered_startup_executed"] is False and
            source_result["universal_original_startup_equivalence"] is False and source_result["original_runtime_parity"] is False and
            source_result["actual_generated_census"]["bytes"]==len(census_raw) and source_result["actual_generated_census"]["sha256"]==CENSUS_SHA and
            source_result["actual_primary_receipt"]["sha256"]==PRIMARY_SHA and source_result["actual_ownership_ledger"]["sha256"]==OWNERSHIP_SHA,
            "different actual prior source emitted receipt")
        req(len(census)==177 and sum(n.endswith(".rs") for n in census)==170,
            "different actual original emitted source file roster")
        prefix="generated-projected-methods-get/"
        req({name[len(prefix):] for name,r in rows.items() if name.startswith(prefix) and not r.is_dir()}==set(census),
            "different actual retained emitted source paths")
        total=0;source=retained/"generated";source.mkdir()
        for name,p in sorted(census.items()):
            req(isinstance(p,dict) and set(p)=={"bytes","sha256"} and type(p["bytes"]) is int and p["bytes"]>=0,
                "different exact prior source census row")
            total+=p["bytes"];req(total<=96<<20,"different bounded complete prior emitted crate bytes")
            data=member(z,rows,prefix+name,p)
            write(source/PurePosixPath(name),data)
        write(retained/"SOURCE-RESULT.json",source_result_raw)
        write(retained/"CENSUS.json",census_raw)
    with checked_archive(a.prior_runtime_artifact,RUNTIME_ZIP) as z:
        rows=index_archive(z);result_raw=member(z,rows,"RESULT.json");result=json.loads(result_raw)
        req(result["schema"]=="original-generated-archived-owned-projected-methods-get-experiment-offline-parity/v1" and result["status"]=="PASS" and
            result["actual_emitted_census_sha256"]==CENSUS_SHA and result["trusted_primary_sha256"]==PRIMARY_SHA and result["trusted_ownership_sha256"]==OWNERSHIP_SHA and
            result["native_reexecution"] is False and result["actual_frozen_database_immutable"] is True and
            result["original_runtime_parity"] is True and result["original_unentered_startup_executed"] is False and
            result["actual_new_projected_get_provider_tests"]["schema"]=="treedb-projected-get-provider-new-tests/v1" and
            [r["mode"] for r in result["profiles"]]==["debug","release"],
            "different prior actual projected Get D/R evidence")
        for profile in result["profiles"]:
            mode=profile["mode"];stem=mode+"-detached-original-reader"
            for stream,want in (("stdout",{"bytes":0,"sha256":sha(b"")}),
                                ("stderr",{"bytes":2013481,"sha256":"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363"})):
                req(profile["runtime_"+stream]==want,"different prior exact all-line raw profile receipt")
                member(z,rows,stem+"."+stream,want)
        write(retained/"PRIOR-RUNTIME-RESULT.json",result_raw)
    return source,retained/"CENSUS.json"

def add_local_lock(old,manifest):
    parsed=tomllib.loads(old.decode());root=tomllib.loads(manifest.decode())["package"];rows=parsed["package"]
    req(rows and all(p["name"]!=LOCAL_PACKAGE for p in rows),"different prior exact dependency lock roster")
    chunks=old.split(b"[[package]]\n");req(len(chunks)==len(rows)+1,"different prior exact lock section count")
    parts=[];found=False
    for chunk in chunks[1:]:
        row=tomllib.loads(("[[package]]\n"+chunk.decode()))["package"][0]
        if row["name"]==root["name"] and row["version"]==root["version"] and "source" not in row:
            req(not found and isinstance(row.get("dependencies"),list),"different exact prior root package dependency row")
            deps=row["dependencies"]
            fmt=lambda values:b"dependencies = [\n"+b"".join((" "+json.dumps(x)+",\n").encode() for x in values)+b"]"
            before,after=fmt(deps),fmt(sorted([*deps,LOCAL_PACKAGE]))
            req(chunk.count(before)==1,"different precise old root dependency formatting")
            chunk=chunk.replace(before,after);found=True
        parts.append((row["name"],chunk))
    req(found,"missing actual prior root package lock row")
    i=next((i for i,(name,_) in enumerate(parts) if name>LOCAL_PACKAGE),len(parts))
    parts.insert(i,(LOCAL_PACKAGE,(f'name = "{LOCAL_PACKAGE}"\nversion = "0.1.0"\n\n').encode()))
    new=chunks[0]+b"".join(b"[[package]]\n"+chunk for _,chunk in parts)
    updated=tomllib.loads(new.decode());new_rows=updated["package"]
    req(len(new_rows)==len(rows)+1 and [r for r in new_rows if r["name"]==LOCAL_PACKAGE]==[{"name":LOCAL_PACKAGE,"version":"0.1.0"}],
        "different exact local generated package insertion")
    reverted=[]
    for row in new_rows:
        if row["name"]==LOCAL_PACKAGE:continue
        if row["name"]==root["name"] and row["version"]==root["version"] and "source" not in row:
            row=dict(row,dependencies=[n for n in row["dependencies"] if n!=LOCAL_PACKAGE])
        reverted.append(row)
    req(dict(updated,package=reverted)==parsed,"different prior immutable registry and local dependency graph")
    return new

def prepare_overlay(ctx,primary,ownership,assets):
    proof,work,source,nd,old=ctx.proof,ctx.work,ctx.source,ctx.nd,ctx.census
    req(nd.census(source)==old and assets["src/vlog_read.rs"]["sha256"]==PRIOR_HAND["vlog_read.rs"],
        "different prior actual user-owned hand asset")
    crate=work/"generated-with-strip-overlay";shutil.copytree(source,crate)
    req(nd.census(crate)==old and not (crate/"generated-strip").exists(),"different copied exact prior compiler source")
    req(raw(ctx.repo/"testdata/typed_ir/treedb_readonly_original_projected_get/vlog_read.rs")==raw(source/"src/vlog_read.rs"),
        "different protected historical projected Get hand preimage")
    overlay=raw(ctx.repo/NEW_HAND);req(sha(overlay)==NEW_HAND_SHA,"different explicit new hand overlay")
    old_manifest=raw(source/"Cargo.toml");old_lock=raw(source/"Cargo.lock")
    marker=b"[dependencies]\n";req(old_manifest.count(marker)==1,"different exact prior Cargo manifest heading")
    manifest=old_manifest.replace(marker,marker+b'rg_valuelog_strip_fragment = { path = "generated-strip" }\n')
    req(manifest.replace(b'rg_valuelog_strip_fragment = { path = "generated-strip" }\n',b"")==old_manifest,
        "different nonlocal manifest edit")
    parsed=tomllib.loads(manifest.decode());old_parsed=tomllib.loads(old_manifest.decode())
    req(parsed["dependencies"][LOCAL_PACKAGE]=={"path":"generated-strip"} and
        dict(parsed,dependencies={k:v for k,v in parsed["dependencies"].items() if k!=LOCAL_PACKAGE})==old_parsed,
        "different only explicit generated local dependency")
    lock=add_local_lock(old_lock,old_manifest)
    replacements={"src/vlog_read.rs":overlay,"Cargo.toml":manifest,"Cargo.lock":lock}
    expected=dict(old);changes={}
    for name,data in replacements.items():
        path=crate/name;pre=raw(path)
        req(pin(pre)==old[name] and pre==raw(source/name),"different exact overlay old preimage")
        path.unlink();write(path,data);expected[name]=pin(data)
        changes[name]={"previous":old[name],"actual":expected[name],"role":"explicit_hand_generated_strip_overlay" if name.endswith(".rs") else "explicit_local_dependency_composition"}
    lib=crate/"generated-strip";lib.mkdir()
    local_root=ctx.repo/LIBRARY_SOURCE
    req({p.name for p in local_root.iterdir()}==set(LOCAL_FILES),"different exact local generated source asset inventory")
    for name,p in sorted(LOCAL_FILES.items()):
        data=raw(local_root/name);req(pin(data)==p,"different exact durable generated library asset "+name)
        write(lib/name,data);expected["generated-strip/"+name]=p
    req(nd.census(crate)==expected and nd.census(source)==old and set(expected)-set(old)=={"generated-strip/"+n for n in LOCAL_FILES} and
        {n for n in old if expected[n]!=old[n]}==set(replacements),"different exact finite overlay source census")
    nd.write(proof/"PRIOR-COMPILER-PRIMARY.json",primary);nd.write(proof/"PRIOR-COMPILER-OWNERSHIP.json",ownership)
    nd.write(proof/"PRIOR-COMPILER-CENSUS.json",ctx.census_raw)
    receipt={"schema":"rg-explicit-retained-compiled-hand-overlay/v1","previous_actual_source":{"pr":1120,"artifact":17891632358,
        "census_sha256":CENSUS_SHA,"primary_sha256":PRIMARY_SHA,"ownership_sha256":OWNERSHIP_SHA},
        "prior_ownership_applies_to_prior_unmodified_source_only":True,"compiler_reemitted":False,
        "actual_overlay_changes":changes,"actual_local_library_files":LOCAL_FILES,"actual_complete_physical_census":expected,
        "current_generated_root_and_other_prior_files_unchanged":True,"unchanged_prior_physical_files":len(old)-len(replacements),
        "unchanged_prior_rust_files":sum(n.endswith(".rs") and n not in replacements for n in old),
        "explicit_caller_owned_error_bridge":True,"ordinary_startup_authority_granted":False,"implicit_promotion":False}
    emit(proof/"ACTUAL-EXPLICIT-HAND-OVERLAY.json",receipt)
    nd.freeze(source);nd.freeze(crate)
    ctx.crate=crate;ctx.assets=assets;ctx.prior_census=old;ctx.census=expected;ctx.local_crate=lib
    ctx.manifest=parsed;ctx.overlay_receipt=receipt

def actual_summary_widths(db,nd,proof):
    rows=[]
    for kind,(name,p) in zip(("value","leaf"),nd.RAW_LOGS.items()):
        data=nd.regular(db/name,p);off=0
        while off<len(data):
            size=int.from_bytes(data[off+16:off+20],"little");end=off+20+size
            req(off+20<end<=len(data) and data[off+4:off+6]==b"\x01\x01","different authentic grouped record layout")
            body=data[off+20:end];flags=body[1]
            req(flags==(1 if kind=="value" else 5),"different actual grouped compression/summary flag geometry")
            if flags&4:
                count=body[2];prefix=12+count*8+(count+1)*4
                req(len(body)>=prefix+4,"truncated actual physical trailer delimiter")
                octets=body[-4:];length=int.from_bytes(octets,"little")
                req(0<length<=len(body)-prefix-4,"different exact authentic physical summary length")
                rows.append({"kind":kind,"record_start":off,"length":length,"octets":list(octets),"nonzero_upper_octets":sum(x!=0 for x in octets[1:])})
            off=end
    req(len(rows)==4 and all(r["kind"]=="leaf" for r in rows),"different authentic summary-marked leaf record census")
    emit(proof/"ACTUAL-PHYSICAL-SUMMARY-WIDTHS.json",{"records":rows,"any_nonzero_upper_octet":any(r["nonzero_upper_octets"] for r in rows)})
    return rows

def run_actual_overlay(ctx,legacy):
    global PHASE
    a=ctx.a
    repo=ctx.repo
    source=ctx.source
    proof=ctx.proof
    work=ctx.work
    nd=ctx.nd
    public=ctx.public
    census_raw=ctx.census_raw
    census=ctx.census;prior_census=ctx.prior_census
    manifest=ctx.manifest
    crate,assets=ctx.crate,ctx.assets;local_crate=ctx.local_crate
    PHASE="retained_exact_rust_source_dependency_union_no_new_acquisition"
    _,minsrc,min_before,codec_vendor,codec_before,_=nd.codec_custody(a,proof,work)
    sha_vendor=public["sha_custody"](a,repo,proof,work);sha_before=nd.census(sha_vendor)
    vendor=work/"combined-vendor";vendor.mkdir()
    public["merge_vendor"](vendor,codec_vendor);public["merge_vendor"](vendor,sha_vendor)
    serde_dir=work/"retained-serde-archives";serde_dir.mkdir()
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.reader_artifact,legacy["READER_ZIP"]))) as z:
        rows=nd.archive_rows(z,152)
        names={name+"-"+pin[0]+".crate":pin[1] for name,pin in public["SERDE_PACKAGES"].items()}
        req(len(names)==11,"different actual exact retained serde registry roster")
        for name,digest in names.items():
            data=nd.member(z,rows,"serde-archives/"+name)
            req(sha(data)==digest,"different exact retained serde package archive "+name)
            nd.write(serde_dir/name,data)
        lock=nd.member(z,rows,"ACTUAL-COMBINED-Cargo.lock",(7155,legacy["LOCK_SHA"]))
        req(lock==raw(source/"Cargo.lock"),"different exact prior generated lock bytes from authenticated union")
    lock=raw(crate/"Cargo.lock")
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
    by_local={x["name"]:x for x in local}
    req(len(local)==len(by_local)==2 and set(by_local)=={"minio-minlz",LOCAL_PACKAGE} and
        by_local["minio-minlz"]["manifest_path"]==str(minsrc/"crates/minlz/Cargo.toml") and
        by_local[LOCAL_PACKAGE]["manifest_path"]==str(local_crate/"Cargo.toml") and by_local[LOCAL_PACKAGE]["version"]=="0.1.0" and
        by_local[LOCAL_PACKAGE]["dependencies"]==[],"different exact prior MinLZ and one explicitly composed local fragment package")
    local_decl=[d for d in root[0]["dependencies"] if d["name"]==LOCAL_PACKAGE]
    req(len(local_decl)==1 and local_decl[0]["path"]==str(local_crate) and local_decl[0]["source"] is None and
        local_decl[0]["features"]==[] and local_decl[0]["optional"] is False and local_decl[0]["kind"] is None and
        local_decl[0]["target"] is None,"different exact explicit local production dependency")
    nodes={n["id"]:n for n in meta["resolve"]["nodes"]};root_id=root[0]["id"];unit_id=by_local[LOCAL_PACKAGE]["id"]
    req(meta["resolve"]["root"]==root_id and unit_id in nodes[root_id]["dependencies"] and
        nodes[unit_id]["features"]==[] and nodes[unit_id]["dependencies"]==[],"different actual selected no-instrumentation local unit")
    solution=public["verify_union"](vendor,lock,meta)
    nd.emit(proof/"ACTUAL-OFFLINE-RUNNABLE-DEPENDENCY-SET.json",solution)
    PHASE="authenticate_exact_frozen_original_db_and_prior_native_oracle"
    scripts=repo/"scripts/verify"
    full=SimpleNamespace(**module(scripts/"capture-treedb-original597-full-readonly-native.py",legacy["NATIVE_DRIVER_SHA"]))
    root_driver=full.load_exact(scripts/"capture-treedb-root-record-native-baseline.py",full.ROOT_DRIVER_SHA,"retained_writer_fixture")
    native=full.load_exact(scripts/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"retained_native_receipt")
    restore=full.load_exact(scripts/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"custody_constants_only")
    collector=native.module(scripts/"capture-treedb-page-library-selection.py",restore.COLLECTOR_SHA,"retained_fixture_custody")
    checker=full.load_exact(scripts/"verify-treedb-original597-full-readonly-transcript.py",full.CHECKER_SHA,"retained_native_transcript_checker")
    db,reference,check_input=full.fixture(native,collector,root_driver,checker,a.writer_artifact,proof)
    native_kept={}
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.native_artifact,legacy["NATIVE_ZIP"]))) as z:
        raw_rows=nd.archive_rows(z,4428)
        for name,expected_member in (
            ("reader-proof/native-reference.stdout",(0,sha(b""))),
            ("reader-proof/native-reference.stderr",(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363")),
            ("expected-reference.tsv",(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")),
            ("reader-proof/process-receipt.json",(928886,"51c4d2888558075c4556232e815e27397806551aa71bf3250869d80d1ebc94ac")),("reader-proof/process.request.json",None),("reader-proof/process.status.json",None),
            ("reader-proof/process.stdout",None),("reader-proof/process.stderr",None),("FULL-READONLY-INPUT-FREEZE.json",None),
        ):
            data=nd.member(z,raw_rows,name,expected_member);native_kept[name]=data;nd.write(proof/"retained-native"/name,data)
    old_receipt=json.loads(native_kept["reader-proof/process-receipt.json"])
    old_request=json.loads(native_kept["reader-proof/process.request.json"])
    old_status=json.loads(native_kept["reader-proof/process.status.json"])
    old_freeze=json.loads(native_kept["FULL-READONLY-INPUT-FREEZE.json"])
    for key,name in (("process_request","reader-proof/process.request.json"),("process_status","reader-proof/process.status.json"),
        ("stdout","reader-proof/process.stdout"),("stderr","reader-proof/process.stderr"),("input_freeze","FULL-READONLY-INPUT-FREEZE.json")):
        data=native_kept[name];req(old_receipt[key]["bytes"]==len(data) and old_receipt[key]["sha256"]==sha(data),
            "different exact retained original native process receipt raw member")
    native_out=native_kept["reader-proof/native-reference.stdout"];native_err=native_kept["reader-proof/native-reference.stderr"]
    req(native_kept["expected-reference.tsv"]==reference and old_receipt["exit"]==old_status["exit"]==0
        and native_kept["reader-proof/process.stdout"]==native_out and native_kept["reader-proof/process.stderr"]==native_err
        and old_request["argv"]==[old_receipt["binary"]["path"]]
        and old_request["cwd"]==old_receipt["process_cwd"]==old_freeze["process_cwd"]
        and old_request["environment"]==old_receipt["process_environment"]
        and old_request["environment"]=={"PATH":"/usr/bin:/bin","HOME":"/home/runner/work/_temp/treedb-original597-full-readonly-native-proof-work/home",
            "TMPDIR":"/home/runner/work/_temp/treedb-original597-full-readonly-native-proof-work/tmp","LC_ALL":"C","TZ":"UTC"}
        and old_status["stdout_sha256"]==sha(native_out) and old_status["stderr_sha256"]==sha(native_err)
        and old_freeze["actual_database"]=={n:{"bytes":pin[0],"sha256":pin[1]} for n,pin in full.DB_PINS.items()}
        and old_freeze["actual_database_directories"]==full.DB_DIRS and check_input(),
        "different exact retained original native argv, immutable DB and raw streams")
    native_oracle=checker.verify(reference,native_out,native_err,0)
    nd.emit(proof/"RETAINED-NATIVE-ALL-ITEM-PROOF.json",native_oracle)
    physical_widths=actual_summary_widths(db,nd,proof)
    PHASE="actual_go_free_bounded_original_runnable_build_and_detached_run_debug_release"
    rows=[]
    binname=root[0]["targets"][0]["name"]
    req(binname and binname.replace("_","").replace("-","").isalnum(),"different safe original binary target")
    try:
        for mode in ("debug","release"):
            flags=["--release"] if mode=="release" else []
            test_out,_=nd.run(proof,mode+"-fresh-upper-width-controls",
                [cargo,"test","--bin",binname,"--offline","--locked",*flags,"generated_trailer_bridge_upper_byte_controls"],crate,env)
            req(b"1 passed; 0 failed" in test_out and b"generated_trailer_bridge_upper_byte_controls" in test_out,
                "different three upper-byte isolated negative controls and one adjacent valid control")
            out,_=nd.run(proof,mode+"-runnable-build",[cargo,"build","--bin",binname,"--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env)
            lib=target/mode/binname;dep=target/mode/(binname+".d")
            events=[json.loads(line) for line in out.splitlines()]
            arts=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")]
            req(len(arts)==1 and arts[0]["fresh"] is False and arts[0]["executable"]==str(lib) and arts[0]["target"]==root[0]["targets"][0]
                and str(lib) in arts[0]["filenames"] and len([x for x in events if x.get("reason")=="build-finished" and x.get("success") is True])==1,
                "different actual generated executable artifact")
            local_events=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(local_crate/"Cargo.toml") and
                          x["target"]["name"]==LOCAL_PACKAGE and x["target"]["kind"]==["lib"]]
            req(len(local_events)==1 and local_events[0]["target"]["src_path"]==str(local_crate/"lib.rs") and
                local_events[0]["features"]==[],"different actual compiled local generated library target without fixture instrumentation")
            library_paths=[Path(n) for n in local_events[0]["filenames"] if n.endswith(".rlib")]
            req(len(library_paths)==1,"different actual local library artifact")
            library=library_paths[0];library_dep=library.with_name(library.name.removeprefix("lib").removesuffix(".rlib")+".d")
            library_dep_raw=raw(library_dep);nd.write(proof/(mode+"-generated-library.d"),library_dep_raw)
            expected_library={local_crate/n for n in LOCAL_FILES if n.endswith(".rs")}
            def exact_lib_tokens(tokens):
                found=set()
                for n in tokens:
                    path=Path(n)
                    if path.is_absolute():candidates={path}
                    else:
                        req(".." not in path.parts,"nonlocal library dependency token")
                        candidates={base/path for base in (crate,local_crate)}
                    for resolved in candidates&expected_library:
                        req(resolved.resolve(strict=True)==resolved and pin(raw(resolved))==census[resolved.relative_to(crate).as_posix()],
                            "different exact physical local library dependency")
                        found.add(resolved)
                return found
            req(any(exact_lib_tokens(line.split(": ",1)[1].split())==expected_library for line in library_dep_raw.decode().splitlines() if ": " in line),
                "missing actual complete compiled local generated source prerequisites")
            dep_raw=raw(dep);nd.write(proof/(mode+"-runnable.d"),dep_raw)
            rules=[l for l in dep_raw.decode("utf-8").splitlines() if l.startswith(str(lib)+": ")]
            req(len(rules)==1,"missing unique actual runnable dependency rule")
            inputs=rules[0].split(": ",1)[1].split()
            req(inputs and len(inputs)==len(set(inputs)),"duplicate or missing actual linked Rust source prerequisites")
            actual_generated={};actual_dependency={}
            for name in inputs:
                path=Path(name)
                req(path.is_absolute() and (crate in path.parents or minsrc in path.parents or vendor in path.parents),"actual dependency outside retained owned source closure "+name)
                data=raw(path)
                if crate in path.parents:
                    rel=path.relative_to(crate).as_posix()
                    req(rel in census and nd.pin(data)==census[rel],"different actually linked generated source")
                    if path.suffix==".rs":actual_generated[rel]=nd.pin(data)
                else:actual_dependency[name]=nd.pin(data)
            expected_prior_rust={n for n in prior_census if n.endswith(".rs")}
            expected_local_rust={"generated-strip/"+n for n in LOCAL_FILES if n.endswith(".rs")}
            req("src/main.rs" in actual_generated and all(n in actual_generated for n in assets)
                and set(actual_generated)-expected_local_rust==expected_prior_rust,
                "actual root runtime did not link exact all prior emitted paths and actual overlaid hand source")
            # The exact local crate was separately linked and its full .d
            # source set rejoined above. Root .d may repeat those paths.
            req(nd.census(crate)==census and nd.census(source)==prior_census and nd.census(minsrc)==min_before
                and nd.census(codec_vendor)==codec_before and nd.census(sha_vendor)==sha_before and nd.census(vendor)==vendor_before,
                "different actual immutable source/dependency after runnable build")
            binary_bytes=raw(lib);binary=nd.pin(binary_bytes)
            detached=work/(mode+"-detached");detached.mkdir();exe=detached/binname
            nd.write(exe,binary_bytes);exe.chmod(0o500)
            req(set(x.name for x in detached.iterdir())=={binname} and nd.pin(raw(exe))==binary and binary_bytes.startswith(b"\x7fELF"),
                "different actual detached Rust executable")
            run_home=work/(mode+"-runtime-home");run_home.mkdir()
            run_tmp=work/(mode+"-runtime-tmp");run_tmp.mkdir()
            run_path=work/(mode+"-runtime-path");run_path.mkdir()
            run_env={"PATH":str(run_path),"HOME":str(run_home),"TMPDIR":str(run_tmp),"LC_ALL":"C","TZ":"UTC"}
            req(not shutil.which("go",path=run_env["PATH"]) and not shutil.which("cargo",path=run_env["PATH"]) and check_input(),
                "different actual isolated original runtime environment or frozen DB")
            try:actual_out,actual_err=nd.run(proof,mode+"-detached-original-reader",[exe],db,run_env,timeout=180)
            finally:
                check_input();req(nd.pin(raw(exe))==binary,"different actual executable after detached run")
            req(actual_out==native_out and actual_err==native_err,"actual generated original readonly transcript differs from exact retained native Go")
            observed=checker.verify(reference,actual_out,actual_err,0)
            req(observed==native_oracle and check_input() and nd.census(crate)==census and nd.census(source)==prior_census
                and nd.census(minsrc)==min_before and nd.census(codec_vendor)==codec_before and nd.census(sha_vendor)==sha_before
                and nd.census(vendor)==vendor_before,"different independently checked all-item transcript or immutable inputs")
            exe.chmod(0o400);nd.write(proof/(mode+"-executable.bin"),binary_bytes)
            nd.emit(proof/(mode+"-actual-linked-runnable-source.json"),{"actual_prior_paths_and_overlay":actual_generated,
                "actual_local_library":{p.relative_to(crate).as_posix():pin(raw(p)) for p in expected_library},
                "retained_dependencies":actual_dependency})
            nd.emit(proof/(mode+"-independent-all-item-transcript-proof.json"),observed)
            rows.append({"mode":mode,"executable":binary,"actual_linked_prior_rust_paths":len(expected_prior_rust),
                "actual_linked_local_library_rust":len(expected_library),"actual_linked_generated_library":pin(raw(library)),
                "actual_library_dep_info":pin(library_dep_raw),"actual_dep_info":nd.pin(dep_raw),
                "runtime_stdout":nd.pin(actual_out),"runtime_stderr":nd.pin(actual_err),
                "fresh_upper_byte_controls":3,"fresh_adjacent_valid_control":True})
    finally:
        check_input()
        req(nd.census(crate)==census and nd.census(source)==prior_census,
            "different immutable actual emitted source after runtime proof")
    result={"status":"PASS","schema":"rg-original-projected-get-explicit-generated-strip-overlay-offline-parity/v1",
        "profiles":rows,"actual_runnable_compiled":True,"native_reexecution":False,"source_compiler_reexecuted":False,
        "prior_original_source_unchanged_except_explicit_hand_and_dependency_overlay":True,
        "original_runtime_parity":True,"source_startup_execution_authority":False,"runnable_entrypoint":True,
        "explicit_observer_only_runnable_experiment":True,"active_selected_startup_authority":True,
        "original_unentered_startup_executed":False,"universal_original_startup_equivalence":False,
        "actual_frozen_database_immutable":True,"new_dependency_acquisition":False,"previous_actual_emitted_census_sha256":CENSUS_SHA,
        "previous_trusted_primary_sha256":PRIMARY_SHA,"previous_trusted_ownership_sha256":OWNERSHIP_SHA,
        "actual_overlay_receipt":pin(raw(proof/"ACTUAL-EXPLICIT-HAND-OVERLAY.json")),"actual_physical_summary_widths":physical_widths,
        "implicit_promotion":False}
    nd.emit(proof/"RESULT.json",result)
    print(json.dumps(result,sort_keys=True))

def verify_first_failed_overlay(archive):
    expected=(107657,"a910084ed569aef8a9fabf8fd552c89f80f2891c76db054867bd2806909b7d65")
    with checked_archive(archive,expected) as z:
        rows=index_archive(z)
        stop=json.loads(member(z,rows,"STOP.json"))
        req(stop=={"phase":"actual_go_free_bounded_original_runnable_build_and_detached_run_debug_release",
                   "reason":"'NoneType' object is not callable","source_compiler_reexecuted":False,"native_reexecution":False}
            and "RESULT.json" not in rows,"different actual retained first qualification failure")
        statuses={}
        for stage in ("debug-fresh-upper-width-controls","debug-runnable-build"):
            status=json.loads(member(z,rows,stage+".status.json"))
            req(status.get("exit")==0 and status.get("stdout",{}).get("bytes",0)>0 and status.get("stderr",{}).get("bytes",0)>=0,
                "different actual retained completed first Rust build/test status")
            stderr=member(z,rows,stage+".stderr",status["stderr"])
            req(pin(stderr)==status["stderr"],"different retained exact first build/test stderr")
            statuses[stage]=status
        req(not any(n.endswith("-detached-original-reader.status.json") for n in rows) and
            not any(n.startswith("release-") and n.endswith(".status.json") for n in rows),
            "different prior actual execution frontier (no previous runtime or release expected)")
    return {"artifact":{"id":17993126619,"bytes":expected[0],"sha256":expected[1]},"actual_stop":stop,
            "completed_debug_build_and_test_statuses":statuses,"prior_debug_runtime_executed":False,
            "prior_release_build_or_run":False,"old_source_compiler_or_native_reexecuted":False}

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("repository","source-artifact","prior-runtime-artifact","prior-failed-overlay-artifact","codec-artifact","sha-artifact","reader-artifact","native-artifact","writer-artifact","evidence"):
        p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute() and
        proof.parent.resolve(strict=True)==proof.parent and not proof.exists() and repo not in proof.parents,"different fresh bounded hybrid successor profile")
    PROOF=proof
    PHASE="authenticate_actual_first_failed_overlay_frontier"
    failure=verify_first_failed_overlay(a.prior_failed_overlay_artifact)
    print(json.dumps({"retained_first_overlay_failure":failure},sort_keys=True))
    PHASE="restore_exact_prior_emitted_source_and_actual_runtime_receipts"
    retained=proof.with_name(proof.name+"-prior-source")
    req(not retained.exists() and not retained.is_symlink(),"different fresh prior source restore path")
    source,census_path=restore_prior(a,retained)
    legacy=module(repo/"scripts/verify/verify-treedb-original-projected-get-rust.py",
                  "fa15e47954b6f56213ccc07c66da12533534615f380b81b635cd5c88814e992b")
    a.generated=source;a.census=census_path;a.census_sha256=CENSUS_SHA
    a.trusted_primary_sha256=PRIMARY_SHA;a.trusted_ownership_sha256=OWNERSHIP_SHA
    PHASE="authenticate_exact_prior_complete_compiler_ownership"
    ctx=legacy["prepare_frozen_runtime_inputs"](a)
    primary,ownership,assets=legacy["validate_actual_runnable_source"](source,ctx.census,PRIMARY_SHA,OWNERSHIP_SHA,
                                                    projected=True,projected_get=True,get_hand_pins=PRIOR_HAND)
    emit(proof/"RETAINED-FIRST-OVERLAY-FAILURE.json",failure)
    write(proof/"RETAINED-PRIOR-SOURCE-RESULT.json",raw(retained/"SOURCE-RESULT.json"))
    write(proof/"RETAINED-PRIOR-RUNTIME-RESULT.json",raw(retained/"PRIOR-RUNTIME-RESULT.json"))
    PHASE="explicit_finite_hand_overlay_and_one_local_library"
    prepare_overlay(ctx,primary,ownership,assets)
    run_actual_overlay(ctx,legacy)

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None and PROOF.is_dir():
            emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"source_compiler_reexecuted":False,"native_reexecution":False})
        print("STOP ["+PHASE+"]: "+str(e),file=sys.stderr);raise SystemExit(1)
