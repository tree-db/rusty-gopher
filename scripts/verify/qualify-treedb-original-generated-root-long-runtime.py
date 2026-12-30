#!/usr/bin/env python3
"""Hosted qualification only: fresh authored long-key native writer/reader,
explicit heap default-layout source and generated root+leaf reader D/R.
Existing short both-layout workflow unchanged. No full TreeDB claim.
"""
import argparse,gzip,hashlib,importlib.util,json,os,re,stat,subprocess,sys,tarfile
from pathlib import Path

PRIOR="scripts/verify/qualify-treedb-original-generated-keyflags-runtime.py"
PRIOR_SHA="a0b0a4397bbbd235f601430264ff769afdc7a8551839b71d6f7d2e4c5f507297"
DIR="testdata/typed_ir/treedb_readonly_generated_root_long"
ASSEMBLER="scripts/verify/qualify-treedb-original-generated-root-long.py"
PACKAGE="treedb-readonly-generated-root-long"
INPUTS={
  "scripts/verify/qualify-treedb-original-generated-root-long.py": "5f13b9de03efc136834885a33ea50ba88d327c9cc7e86f03d6d320bbb141ecd3",
  "testdata/typed_ir/treedb_readonly_generated_root_long/root-source.json": "eab9d2c217e3869681221b8f05f73faf02250ec9383c1fc88b7de7beb54e857d",
  "testdata/typed_ir/treedb_readonly_generated_root_long/generated-root.rs": "16fd62a9bed53655786da2ac498acf10e9269817a072fea460767de9d9d74cec",
  "testdata/typed_ir/treedb_readonly_generated_root_long/root-read-derived.rs": "25c78a28adcc7930b537d75013cee545bc10bf1bbe0a1b4204f2178676ba4323",
  "testdata/typed_ir/treedb_readonly_generated_root_long/reader-driver.rs": "d2ae6b498dab1f2788a105c30000ab0c1091fe4597e5d06e4141b4d674b0a20c",
  "testdata/typed_ir/treedb_readonly_generated_root_long/reader-oracle.py": "01205bb939bfe9efe9b649d84197405951ed5b15dbd72113471366b2d2341268",
  "testdata/typed_ir/treedb_readonly_generated_root_long/native-writer.go": "ed5451fadc480d756da0eaa4e4c299daf5a87382ec8f073d500cdad138e14d8b",
  "testdata/typed_ir/treedb_readonly_generated_root_long/native-geometry.go": "2c3e466902b638bc2c08d413cd1f25f1bba691b35819f8be3e55d760667d5461",
  "testdata/typed_ir/treedb_readonly_generated_root_long/native-observer.go": "4b5c559c9c3269b73a286846395b345e69234d4dcbfd573b5986c00258bacd8b",
  "testdata/typed_ir/treedb_readonly_generated_root_long/native-checker.py": "0188e7edce518f2de6115049e9dd3937fb2248a915f5b9a74df433b997486c6a"
}
SOURCE_ORACLE_SHA="524d4a0be06d5b54988b5031f5cd8de64a23b2221c949ebc4bbcc9088e353a08"
PROFILE_SHA="f58518d4f11c8faade3aeb6788e9462f19a6c48799ca4206756e9efb924472c6"
HEAP_FLAG="-gcflags=all=-d=variablemakethreshold=0"
PHASE="initial"

def req(x,why):
    if not x:raise ValueError(why)
def load_prior(repo):
    p=repo/PRIOR
    req(p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode) and hashlib.sha256(p.read_bytes()).hexdigest()==PRIOR_SHA,"different exact prior qualification helper")
    sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location("prior_qualified_reader_runtime",p)
    obj=importlib.util.module_from_spec(spec);spec.loader.exec_module(obj)
    req(hashlib.sha256(p.read_bytes()).hexdigest()==PRIOR_SHA,"prior helper changed")
    return obj
def selection(prior,native,logs,kind,pkg):
    data=prior.raw(logs/(kind+"-list.stdout"));rows=native.decode_list(data)
    allowed={tuple(x) for x in native.PINS};seen=set();mods=set();files={}
    for row in rows:
        req(not(row.get("Error") or row.get("DepsErrors") or row.get("Incomplete")),"incomplete actual native package metadata")
        name=row["ImportPath"];req(name not in seen,"duplicate actual native package");seen.add(name)
        m=row.get("Module")
        if m and not m.get("Main"):
            key=(m["Path"],m["Version"],m.get("Sum"),m.get("GoModSum"))
            req(key in allowed and not m.get("Replace"),"unowned selected external module")
            mods.add(key)
            for field in ("GoFiles","CompiledGoFiles","CgoFiles","SFiles","HFiles","CFiles","CXXFiles","SysoFiles"):
                for file in row.get(field,[]):
                    p=Path(file);p=p if p.is_absolute() else Path(row["Dir"])/p;module=Path(m["Dir"])
                    req(module in p.parents,"nonphysical actual selected external file")
                    k=m["Path"]+"@"+m["Version"]+"/"+p.relative_to(module).as_posix();v=prior.pin(prior.raw(p))
                    req(k not in files or files[k]==v,"different duplicate actual source");files[k]=v
    req(pkg in seen and mods and files,"missing actual native selected graph")
    if kind=="writer":req({pkg,pkg+".test",pkg+" ["+pkg+".test]"}.issubset(seen),"missing actual three writer roots")
    prior.emit(logs/(kind+".selection.json"),{"packages":len(rows),"modules":sorted(mods),"files":files,"raw_list":prior.pin(data)})
    return {"packages":len(rows),"modules":len(mods),"external_files":len(files)}
def native_long(prior,repo,checkout,r,go,env,native,logs):
    prior.extract_checkout(checkout,prior.ORIGINAL,r/"original")
    original=r/"original";before=prior.tree(original);req(len(before)==5702,"different authentic original source archive")
    prior.acquire_go(logs,r,go,env,native)
    overlay={"cmd/qualification_long381_writer/writer_test.go":"native-writer.go",
        "readonly/qualification_long381_geometry.go":"native-geometry.go","cmd/qualification_long381_observer/main.go":"native-observer.go"}
    for target,asset in overlay.items():prior.write(original/target,prior.checked(repo,DIR+"/"+asset,INPUTS[DIR+"/"+asset]))
    run=prior.run
    proof=r/"proof";prior.mkdir(proof);prior.mkdir(proof/"database")
    try:
        writer_pkg="treedb.dev/cmd/qualification_long381_writer";observer_pkg="treedb.dev/cmd/qualification_long381_observer"
        run(logs,"writer-list",[go,"list","-mod=readonly","-test","-deps","-compiled","-json","./cmd/qualification_long381_writer"],original,env)
        run(logs,"observer-list",[go,"list","-mod=readonly","-deps","-compiled","-json","./cmd/qualification_long381_observer"],original,env)
        selected={"writer":selection(prior,native,logs,"writer",writer_pkg),"observer":selection(prior,native,logs,"observer",observer_pkg)}
        run(logs,"go-verify-before",[go,"mod","verify"],original,env)
        writer=r/"native-writer";observer=r/"native-observer"
        run(logs,"native-writer-build",[go,"test","-c","-p=1","-mod=readonly","-trimpath","-buildvcs=false",HEAP_FLAG,"-o",writer,"./cmd/qualification_long381_writer"],original,env,timeout=600)
        run(logs,"native-observer-build",[go,"build","-p=1","-mod=readonly","-trimpath","-buildvcs=false",HEAP_FLAG,"-o",observer,"./cmd/qualification_long381_observer"],original,env,timeout=600)
        native_env={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
        run(logs,"one-native-long-writer",[writer,"-test.run=^TestFreezeAuthoredLong381$","-test.count=1","-test.parallel=1"],proof,dict(native_env,TREEDB_LONG_DB_DIR=str(proof/"database"),TREEDB_LONG_REFERENCE=str(proof/"reference.json")),timeout=180)
        native.freeze(r)
        run(logs,"one-native-long-observer",[observer,proof/"database",proof/"native.json"],proof,native_env,timeout=180)
        run(logs,"native-long-independent-checker",[Path(sys.executable).resolve(strict=True),"-B",repo/DIR/"native-checker.py",proof/"reference.json",proof/"native.json"],proof,native_env,timeout=60)
        oracle=json.loads(prior.raw(logs/"native-long-independent-checker.stdout"))
        req(oracle["actual_native_two_modes_exact_reference"] is True and oracle["actual_live"]==381 and oracle["actual_empty_live"]==95 and oracle["actual_distinct_leaf_pages"]>=2 and oracle["actual_long_root_separators"]>0 and oracle["actual_long_restart_boundaries"]>0,"authored native fixture actual coverage gate")
        run(logs,"go-verify-after",[go,"mod","verify"],original,env)
        req(native.census(proof/"database")==json.loads(prior.raw(proof/"database.before.json")),"native fixture bytes changed")
        # Independent preparation consumes only checked native actual receipt;
        # no expected value ever enters the Rust binary.
        run(logs,"private-long-key-only-oracle",[Path(sys.executable).resolve(strict=True),"-B",repo/DIR/"reader-oracle.py","prepare",proof/"native.json",logs/"native-long-independent-checker.stdout",proof/"queries.hex",proof/"expected.stderr"],proof,native_env,timeout=60)
        result={k:v for k,v in oracle.items() if k not in ("query_keys_hex","native","reference")}
        result.update({"writer_status":0,"observer_status":0,"source_files":len(before),"selected_external":selected,"actual_database_inverse":True,
            "native_writer_scope":"separate authored long fixture using untouched original public writer","source_probe_oracle_separate":True})
    finally:
        for target,asset in overlay.items():
            p=original/target;req(prior.raw(p)==prior.checked(repo,DIR+"/"+asset,INPUTS[DIR+"/"+asset]),"native overlay changed");p.unlink()
        for target in ("cmd/qualification_long381_writer","cmd/qualification_long381_observer"):(original/target).rmdir()
        req(prior.tree(original)==before,"original source inverse failed")
    result["original_source_inverse"]=True
    return proof,result
def source_assembly(prior,repo,r,go,env,logs):
    py=Path(sys.executable).resolve(strict=True)
    compiler=r/"compiler";source=r/"source";generated=r/"generated-default";assembled=r/"assembly-default"
    run=prior.run
    run(logs,"prepare-selected-source",[py,"-B",repo/ASSEMBLER,"prepare","--repository",repo,"--out",source,"--receipt",r/"source.json"],r,env)
    native_probe=r/"source-probe-native"
    run(logs,"source-probe-native-build",[go,"build","-p=1","-buildvcs=false",HEAP_FLAG,"-o",native_probe,"."],source,env,timeout=600)
    out,err=run(logs,"source-probe-native",[native_probe],source,{"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"},timeout=60)
    req(out==b"" and len(err.splitlines())==136 and prior.sha(err)==SOURCE_ORACLE_SHA
        and sum(x.startswith(b"internal-root ") for x in err.splitlines())==26 and sum(x.startswith(b"restart-search ") for x in err.splitlines())==28,"different exact independent source-union native oracle")
    run(logs,"build-current-compiler",[go,"build","-p=1","-buildvcs=false","-o",compiler,"."],repo,env,timeout=600)
    run(logs,"default-emit",[compiler,"translate","--source",source,"--package",".","--postprocess","none","--backend","typed-ir","--tests","omit","--append-profile","go1.26.3-linux-amd64-v1-heap","--out",generated],r,env,timeout=180)
    before=prior.tree(generated)
    req(prior.sha(prior.raw(generated/"go2rust-append-profile.json"))==PROFILE_SHA,"different actual explicit heap receipt")
    run(logs,"default-assemble",[py,"-B",repo/ASSEMBLER,"assemble","--repository",repo,"--source",source,"--generated",generated,"--out",assembled,"--receipt",r/"assembly-default.json"],r,env,timeout=120)
    rec=json.loads(prior.raw(r/"assembly-default.json"))
    req(rec["runtime_qualified"] is False and rec["generated_original"]==before and rec["assembled"]==prior.tree(assembled) and prior.tree(generated)==before,"different actual source assembly inverse")
    return compiler,{"generated_files":len(before),"assembled_files":len(rec["assembled"]),"retained_generated_files":len(rec["exact_retained_generated_files"]),"native_source_probe_rows":136,"assembly":prior.pin(prior.raw(r/"assembly-default.json"))}
def public_source_evidence(prior,r,evidence,compiler):
    # Only explicit source, source receipt, generated physical artifacts and
    # assembly receipt. No private native fixture, DB, transcript or ledger.
    names=["source","source.json","generated-default","assembly-default","assembly-default.json"]
    archive=evidence/"generated-root-long-source.tar.gz"
    with archive.open("xb") as f,gzip.GzipFile(fileobj=f,mode="wb",mtime=0,filename="") as gz,tarfile.open(fileobj=gz,mode="w|") as tar:
        for name in names:
            p=r/name
            for item in ([p]+sorted(p.rglob("*")) if p.is_dir() else [p]):
                info=tar.gettarinfo(str(item),arcname=item.relative_to(r).as_posix())
                req(info.isfile() or info.isdir(),"nonphysical public source evidence member")
                info.uid=info.gid=0;info.uname=info.gname="";info.mtime=0
                if info.isfile():
                    with item.open("rb") as b:tar.addfile(info,b)
                else:tar.addfile(info)
    return {"archive":prior.pin(prior.raw(archive)),"compiler":prior.pin(prior.raw(compiler))}
def controls(prior,r,logs,db,exe,env,tag):
    # Reuse existing exact baseline Open rejection controls, not new
    # corruption recipes. Every invocation has an independent root/leaf
    # ledger; no reuse, and both are empty if the existing gate refuses.
    original_run=prior.run
    def run(logs_,label,argv,cwd,env_,timeout=600,status=0):
        req(label.startswith(tag+"-control-") and "RG_KEYFLAGS_LEDGER" in env_ and "RG_ROOT_LEDGER" not in env_,"different existing bounded control invocation")
        rootpath=logs_/(label+".root-ledger")
        out,err=original_run(logs_,label,argv,cwd,dict(env_,RG_ROOT_LEDGER=str(rootpath)),timeout,status)
        req(prior.raw(rootpath)==b"RG_GENERATED_ROOT_ROWS_V1\nattempts\t0\n","generated root completion on rejected Open")
        return out,err
    prior.run=run
    try:return prior.controls(r,logs,db,exe,env,tag)
    finally:prior.run=original_run
def safe_runtime_refusal(prior,logs,label):
    # Report only the known bounded semantic error category from the
    # final diagnostic line. Never publish raw user/key/reference streams.
    p=logs/(label+".stderr")
    if not p.is_file():return {"category":"no_runtime_diagnostic"}
    b=prior.raw(p);last=b.splitlines()[-1] if b else b""
    m=re.fullmatch(rb'Other\("UnsupportedProfile \{ codec_id: ([0-9]+), dict_id: ([0-9]+) \}"\)',last)
    if m:return {"category":"UnsupportedProfile","codec_id":int(m[1]),"nonzero_dictionary":int(m[2])!=0}
    if last in (b"Layout(Corrupt)",b"InvalidFormat",b"StoreMismatch",b"RecoveryRequired",b"Locked",b"Layout(KeyBudget)",b"Layout(UnsupportedLayout)"):
        return {"category":last.decode()}
    return {"category":"unclassified_runtime_refusal"}
def safe_preflight_failure(prior,logs,label):
    # Private test streams can contain fixture or assertion values. Do not
    # route them through the general public-source build text publisher.
    # Emit only fixed categories and bounded Rust diagnostic code identifiers.
    out=logs/(label+".stdout");err=logs/(label+".stderr")
    stdout=prior.raw(out) if out.is_file() else b""
    stderr=prior.raw(err) if err.is_file() else b""
    # A test result can be absent on timeout or before the harness starts.
    failed=re.search(rb"(?m)^test result: FAILED\.",stdout) is not None
    codes=sorted(set(re.findall(rb"(?m)^error\[(E[0-9]{4})\]:",stderr)))[:16]
    category="test_failed" if failed else ("compiler_error" if codes else "nonzero_or_incomplete")
    print("public root preflight diagnostic: "+json.dumps({"category":category,"rust_error_codes":[c.decode("ascii") for c in codes]},sort_keys=True),flush=True)
def root_preflight_test(prior,repo,r,logs,cargo,crate,env):
    # Exact actual original native Builder20 source page, not the mutable
    # authored long database. The test also constructs an independent
    # benign empty compact-root envelope for typed Corrupt.
    ext=json.loads(prior.checked(repo,DIR+"/root-source.json",INPUTS[DIR+"/root-source.json"]))
    payload=re.findall(rb'data:=\[\]byte\("((?:\\x[0-9a-f]{2}){4096})"\)',ext["main_append"].encode())
    req(len(payload)==1,"different exact native Builder20 root page literal")
    page=bytes.fromhex(payload[0].replace(b"\\x",b"").decode("ascii"))
    req(len(page)==4096 and prior.sha(page)==ext["native_builder_page_sha256"]=="4de81f5fb22bc98ccd43dea420c521c70999790a9469d75a01a5c44af3ae7a31","different exact original Builder20 root page")
    path=r/"actual-native-builder20-root-control.bin";prior.write(path,page)
    name="root_read::root_tests::compact_root_preflight_before_generated_node"
    label="default-root-preflight-test"
    try:
        out,_=prior.run(logs,label,[cargo,"test","--offline","--locked","--bin",PACKAGE,name,"--","--exact"],crate,
            dict(env,RG_ROOT_CONTROL_PAGE=str(path)),timeout=1200)
        req(("test "+name+" ... ok").encode() in out and re.search(rb"test result: ok\. 1 passed; 0 failed; 0 ignored;",out) is not None,
            "missing actual exact compact-root preflight regression pass")
    except (ValueError,subprocess.TimeoutExpired):
        safe_preflight_failure(prior,logs,label)
        raise
    req(prior.raw(path)==page,"actual native Builder20 control mutated")
    return {"actual_test_roots":1,"typed_corrupt":True,"typed_key_budget":True,"generated_node_construction_attempts_on_rejection":0,
        "valid_actual_builder20_preflight_rows":20,"private_fixture_unchanged":True}
def rust_runtime(prior,repo,r,logs,proof,native,minlz,result):
    crate=r/"assembly-default";src=crate/"src";before=prior.tree(crate);db=proof/"database";db_before=native.census(db)
    old_package=prior.PACKAGE;prior.PACKAGE=PACKAGE
    try:
        # Existing normal hosted dependency acquisition, exact locked
        # checksum/licenses then offline-only build, no local install.
        cargo,base,vendor,registry,licenses,lock=prior.rust_env(r,logs,crate,minlz)
        vend_before=prior.tree(vendor);min_before=prior.tree(minlz)
        target=r/"target-default";env=dict(base,CARGO_TARGET_DIR=str(target))
        package_count=prior.offline_metadata(logs,cargo,crate,env,minlz,vendor,registry,licenses,"default")
        empty=r/"empty-runtime-path";prior.mkdir(empty)
        run_base={"PATH":str(empty),"HOME":base["HOME"],"TMPDIR":base["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
        profiles=[];first=None
        preflight=root_preflight_test(prior,repo,r,logs,cargo,crate,env)
        for mode in ("debug","release"):
            tag="default-"+mode;flags=["--release"] if mode=="release" else []
            out,_=prior.run(logs,tag+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env,timeout=1200)
            exe=target/mode/PACKAGE;msgs=[json.loads(line) for line in out.splitlines()]
            bins=[x for x in msgs if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
            req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml") and bins[0]["target"]["src_path"]==str(src/"main.rs") and any(x.get("reason")=="build-finished" and x.get("success") is True for x in msgs),"different actual compiled executable")
            dep=prior.raw(exe.with_suffix(".d"));prior.write(logs/(tag+".d"),dep)
            rule=[line for line in dep.decode().splitlines() if line.startswith(str(exe)+": ")]
            req(len(rule)==1,"missing actual linked source rule")
            linked=set(rule[0].split(": ",1)[1].split());wanted={str(crate/k) for k in before if k.startswith("src/") and k.endswith(".rs")}
            local={x for x in linked if x.startswith(str(crate)+"/")}
            req(wanted==local and not any(x.endswith(".go") for x in linked),"different actual exact local Rust linkage")
            ps,pe=prior.run(logs,tag+"-source-probe",[exe,"--qualify-original-source-probe"],r,run_base,timeout=180)
            req(ps==b"" and pe==prior.raw(logs/"source-probe-native.stderr") and len(pe.splitlines())==136,"actual generated original union probe mismatch")
            rootledger=logs/(tag+".root-ledger");leafledger=logs/(tag+".leaf-ledger")
            try:
                prior.run(logs,tag+"-reader",[exe,db,proof/"queries.hex"],r,dict(run_base,RG_ROOT_LEDGER=str(rootledger),RG_KEYFLAGS_LEDGER=str(leafledger)),timeout=180)
            except Exception:
                result["first_runtime_boundary"]=safe_runtime_refusal(prior,logs,tag+"-reader")
                raise
            receipt,_=prior.run(logs,tag+"-independent-oracle",[Path(sys.executable).resolve(strict=True),"-B",repo/DIR/"reader-oracle.py","verify",
                    proof/"native.json",logs/"native-long-independent-checker.stdout",proof/"queries.hex",proof/"expected.stderr",logs/(tag+"-reader.stdout"),
                    logs/(tag+"-reader.stderr"),logs/(tag+"-reader.status"),rootledger,leafledger],r,run_base,timeout=60)
            measure=json.loads(receipt);both=(prior.raw(rootledger),prior.raw(leafledger))
            if first is None:first=both
            else:req(both==first,"different actual original root/leaf ledgers across build modes")
            refusal=controls(prior,r,logs,db,exe,run_base,tag)
            req(prior.tree(crate)==before and prior.tree(vendor)==vend_before and prior.tree(minlz)==min_before and prior.raw(crate/"Cargo.lock")==lock and native.census(db)==db_before,"source/lock/vendor/MinLZ/database inverse")
            # Only aggregate counts published, no private ledger or transcript hashes/keys.
            measure.pop("root_ledger");measure.pop("leaf_ledger")
            profiles.append({"layout":"default","mode":mode,"status":0,"actual_source_probe_rows_equal":136,"linked_local_rust_files":len(wanted),
                "go_in_build_or_runtime_path":False,"actual_registry_packages":package_count,"actual_open_refusals":refusal,"actual_long_reader":measure,"binary":prior.pin(prior.raw(exe))})
        return {"profiles":profiles,"compact_root_preflight_typed_controls":preflight,"both_private_ledgers_equal":True,"locked_registry":registry,"registry_licenses":licenses,
            "vendor_exact_file_census_inverse":True,"minlz_exact_source_inverse":True,"actual_database_inverse":True}
    finally:
        prior.PACKAGE=old_package
        req(prior.tree(crate)==before and native.census(db)==db_before,"actual crate/database inverse after runtime")
def main():
    global PHASE
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","original-checkout","minlz-checkout","work","evidence"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);prior=load_prior(repo);r=a.work;evidence=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and repo not in r.parents and repo not in evidence.parents and r not in evidence.parents and r!=evidence,"different hosted private scope")
    os.umask(0o077);prior.mkdir(r);prior.mkdir(evidence);logs=r/"private-logs";prior.mkdir(logs)
    result={"schema":"treedb-bounded-explicit-heap-generated-root-long-runtime/v1","status":"FAIL","layout":"default","append_profile":"go1.26.3-linux-amd64-v1-heap","full_original_transpilation":False,"specialized_combined_iterator_claim":False,"private_raw_database_or_transcript_published":False}
    try:
        for k,h in INPUTS.items():prior.checked(repo,k,h)
        PHASE="fresh_authored_native_long_fixture"
        prior.exact_checkout(a.original_checkout.resolve(strict=True),prior.ORIGINAL,prior.ORIGINAL_TREE)
        prior.exact_checkout(a.minlz_checkout.resolve(strict=True),prior.MINLZ,prior.MINLZ_TREE)
        native=prior.load_native(repo);go,env=prior.go_pin_and_env(r)
        proof,receipt=native_long(prior,repo,a.original_checkout.resolve(strict=True),r,go,env,native,logs)
        result["native"]=receipt
        PHASE="explicit_default_current_source_assembly"
        compiler,source=source_assembly(prior,repo,r,go,env,logs)
        source.update(public_source_evidence(prior,r,evidence,compiler));result["source"]=source
        PHASE="actual_default_only_go_free_long_reader"
        prior.extract_checkout(a.minlz_checkout.resolve(strict=True),prior.MINLZ,r/"minlz")
        result["runtime"]=rust_runtime(prior,repo,r,logs,proof,native,r/"minlz",result)
        result["status"]="PASS"
    finally:
        result["phase"]=PHASE
        result["compiler_head"]=subprocess.check_output(["git","-C",str(repo),"rev-parse","HEAD"],text=True).strip()
        result["compiler_tree"]=subprocess.check_output(["git","-C",str(repo),"rev-parse","HEAD^{tree}"],text=True).strip()
        prior.emit(evidence/"RESULT.json",result);print(json.dumps(result,sort_keys=True))
if __name__=="__main__":main()
