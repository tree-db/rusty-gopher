#!/usr/bin/env python3
"""Hosted fresh native authored long381 and original retained combined leaf range state.
Default explicit heap only; bounded hybrid reader, not original whole iterator/tree.
No physical private pages, generated private literals, transcripts or private ledgers published.
"""
import argparse,hashlib,importlib.util,json,os,re,signal,shutil,stat,subprocess,sys
from pathlib import Path
DIR="testdata/typed_ir/treedb_readonly_generated_combined_scan"
OLD_DIR="testdata/typed_ir/treedb_readonly_generated_root_long"
OLD_RUNTIME="scripts/verify/qualify-treedb-original-generated-root-long-runtime.py"
OLD_SHA="c1d2ed6bb00d46052db5b5611492b79689d371a44812f4ce90c241740142ee54"
ASSEMBLER="scripts/verify/qualify-treedb-readonly-generated-combined-scan.py"
PACKAGE="treedb-readonly-generated-combined-scan"
INPUTS={
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/generated_root.rs": "ca73bdf0ca8788dcc26976054fb4ae9739a53d2fb135db026dce0f55d84bd89b",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/root_read.rs": "f566e9a71ac861ac14f24cf0ea77d8be1ab79b46a8d8208cbf1643c87a5678fb",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/generated_combined.rs": "c482bce6933378f622a30137d5e10c5dd8dd403cfa5fdd1608a844f61e5a2622",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/generated_keyflags.rs": "0a1f92100ceb550325f5ed87a0e68f181986d9b9b89e5f2369e37ebbc156a348",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/leaf_read.rs": "db3a7ec3c9684762a62ed269f30c43882a7ea470c96ff2bd848cc36139925897",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/reader.rs": "39cb2cb6742d0491234aa4afba6d19846ba9994f15df817a8d7171bb60b33e28",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/reader_driver.rs": "72fdad49561a9aadd3286a5b7ff146453989f922ef99beba8d8760ea1ad04c79",
  "scripts/verify/qualify-treedb-readonly-generated-combined-scan.py": "1ec15d10244fdb5e4ca314df72158cd0e9dc85658fd7d922cd2823542fba0ee3",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/node-data-original.txt": "719da81d66b55dba6bd8ac588f83ca4eedab69ae25d5f6631d64e65ffb8f8bc0",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/combined-leaf-state.txt": "33ec335d9c4ec0a5a217857be3b845990eb0c29aac836f4456215d1809f83eca",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/combined-leaf-bridge.txt": "4f06c5f54fa5231dd1f3e61427502966841faf78f65b46486b3f27259f13c81c",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/probe-driver-append.txt": "b8e301d94a7a536c4e8691dfc4621c518e60de3f0a807f8bc97441192ce21fa9",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/native-page-capture.txt": "c6563f0980ab32435c18bd76a78588426af6296dd32c9afe216f80a24e907f27",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/native-main-prefix.txt": "ff2f3a21b9f623deabeefb116e61feac502c18377a5e4f733687d258a110dc06",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/native-checker.py": "6ab8bdae012523fafe8478c8c624e8c9e5f26fbaa7713b9875573ef5ad28e600",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/selected-source-fill.py": "d5b9c8ce859b517e5041ef69105213d40213fc25e68cac882a6cf5e94a2fe791",
  "testdata/typed_ir/treedb_readonly_generated_combined_scan/reader-oracle.py": "b5dbf2321d31c517a5dcc3eadfe8893300c5e2a2fd243ff72621920e717bafd7"
}
# Exact actual complete historical state/bridge/function-body and module
# bytes whose balanced dispatch, direct call/data flow and ABI were separately
# checked and linked natively comparable. Fresh private main differs by data.
# Any actual changed physical implementation refuses; no guessed ABI fallback.
ABI_PINS={
  "src/go/internal/tree/combined_leaf_state.rs": "543ed001e3c810be560bb6478e5ef277c2cdb15b10d5aa98d744406caf770ab3",
  "src/go/internal/tree/combined_leaf_bridge.rs": "81fb14aa749d8245bd775279dbdae9fbc1065a6517e2a38cee9ee4ab92022dce",
  "src/go_memory_types.rs": "a097d5a48e25fb9a02e75344183275c0f0d778a919ee1c3440a3e838eeda1072",
  "src/ir_pkg_4_g_tree.rs": "ba6dbb0658f4e04344941029d19742ccf7b960c1d160dbced59e395a2402d813",
  "src/ir_pkg_3_g_node.rs": "fd963d025e6d7649b83905cad6a6fab70dd1b70d6f3a1a29f4939425bf8435c1",
  "src/go/internal/node/root_bridge.rs": "21287883471d1bc92b37362f4515db9c82d3588e7ab516670de5213cba6fd77d",
  "src/go/internal/node/internal_prefix.rs": "994d0f7f6fc846a97a9b74226ab7f0803817a0861d76e17b809edf01aae7b409",
  "src/go/engine/page/child_ref.rs": "399dd5b06d1415fd0fd46d2d464e0ebf8f3b9304d3b08300db87f5d689f3ccf9",
  "src/go/internal/node/node.rs": "aaaa98bf37bc2df59c47a4ccbee9068dd76bc48adc3090d053468c192c07aa43",
  "src/go/internal/node/leaf.rs": "332e16f6cab9d2df06080233469271bf1d7674d48b782f394bd1d1edd810bd54",
  "src/go/internal/node/value_bridge.rs": "88461a76d600227e8da2101e09dd63b6209a5c8ea1f2fecacf2bc5093e0e8cbe",
  "src/go/internal/node/search_bridge.rs": "bd1a7c0b7159d2692399c5fc5a6b171ca487edb8c6c8bf178de134569a86b855",
  "src/go/engine/page/page.rs": "acffbaa131d49fa1cbf82c6a0dd3735936eafd8a1795bbbfb9e70fe1da00fa1d"
}
SOURCE_ORACLE_SHA="9a6830e75330130eff68d9b9d73bdf1bc2498a725a26c7458c2134fe2cc62520"
PROFILE_SHA="f58518d4f11c8faade3aeb6788e9462f19a6c48799ca4206756e9efb924472c6"
HEAP_FLAG="-gcflags=all=-d=variablemakethreshold=0"
PHASE="initial"
def req(x,msg):
    if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def read(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"noncanonical input")
    return p.read_bytes()
def prior_module(repo):
    p=repo/OLD_RUNTIME
    req(sha(read(p))==OLD_SHA,"different previously qualified root runtime")
    sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location("qualified_root_runtime",p)
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    req(sha(read(p))==OLD_SHA,"changed prior root runtime")
    return module,module.load_prior(repo)
def safe_failure(label,out,err):
    # Never emit raw diagnostics; filled sources carry private actual page bytes.
    codes=set(re.findall(rb"(?m)^error\[(E[0-9]{4})\]:",err))
    if label.endswith("-build"):
        for line in out.splitlines():
            try:row=json.loads(line)
            except (ValueError,UnicodeError):continue
            if not isinstance(row,dict) or row.get("reason")!="compiler-message":continue
            message=row.get("message")
            code=message.get("code") if isinstance(message,dict) else None
            if isinstance(code,dict) and isinstance(code.get("code"),str) and re.fullmatch("E[0-9]{4}",code["code"]):codes.add(code["code"].encode())
    # Labels supplied only by internal fixed steps and numeric acquisition indices.
    req(re.fullmatch("[a-z0-9-]+",label) is not None,"different internal process label")
    report={"step":label,"rust_error_codes":[x.decode() for x in sorted(codes)[:16]]}
    if label=="default-combined-same-ref-test":
        # The positive test uses only fixed checkpoint tokens. Never emit
        # panic/assertion text, file paths, private source bytes or values.
        unit=b"leaf_read::stored_leaf_tests::same_ref_mismatch_refuses_before_original_init"
        failed=bool(re.search(rb"(?m)^test "+re.escape(unit)+rb" \.\.\. FAILED\r?$",out))
        report["same_ref_unit_failed"]=failed
        if failed:
            phases=(
                (b"RG_A19_SR_FIRST_DECODE","FIRST_DECODE"),(b"RG_A19_SR_FIRST_SEARCH","FIRST_SEARCH"),
                (b"RG_A19_SR_FIRST_ATTEMPTS","FIRST_ATTEMPTS"),(b"RG_A19_SR_FIRST_SHORT_SCRATCH","FIRST_SHORT_SCRATCH"),
                (b"RG_A19_SR_DESCRIPTOR_REFUSAL","DESCRIPTOR_REFUSAL"),
                (b"RG_A19_SR_DESCRIPTOR_LOCAL_ATTEMPTS","DESCRIPTOR_LOCAL_ATTEMPTS"),(b"RG_A19_SR_DESCRIPTOR_GLOBAL_ATTEMPTS","DESCRIPTOR_GLOBAL_ATTEMPTS"),
                (b"RG_A19_SR_BACKING_REFUSAL","BACKING_REFUSAL"),(b"RG_A19_SR_BACKING_LOCAL_ATTEMPTS","BACKING_LOCAL_ATTEMPTS"),
                (b"RG_A19_SR_BACKING_GLOBAL_ATTEMPTS","BACKING_GLOBAL_ATTEMPTS"),(b"RG_A19_SR_SECOND_DECODE","SECOND_DECODE"),
                (b"RG_A19_SR_SECOND_ATTEMPTS","SECOND_ATTEMPTS"),(b"RG_A19_SR_SECOND_SHORT_SCRATCH","SECOND_SHORT_SCRATCH"),
                (b"RG_A19_SR_SECOND_GLOBAL_ATTEMPTS","SECOND_GLOBAL_ATTEMPTS"),
                (b"RG_A19_SR_EXPECTED_KEY","EXPECTED_KEY"),(b"RG_A19_SR_OWNED_KEY","OWNED_KEY"),
                (b"RG_A19_SR_REPEATED_KEY","REPEATED_KEY"),
            )
            both=out+b"\n"+err
            found=[code for marker,code in phases if marker in both]
            report["same_ref_checkpoint"]=found[0] if len(found)==1 else ("AMBIGUOUS" if found else "UNLOCATED")
            locations={
                b"src/leaf_read.rs":"LEAF_TEST",b"src/generated_combined.rs":"COMBINED_ADAPTER",
                b"src/generated_keyflags.rs":"KEYFLAGS_ADAPTER",b"src/go_memory.rs":"MEMORY",
                b"src/go_iter_startup.rs":"ITER_STARTUP",b"src/go/internal/node/node.rs":"ORIGINAL_NODE",
                b"src/go/internal/node/leaf.rs":"ORIGINAL_LEAF",b"src/go/internal/tree/combined_leaf_state.rs":"ORIGINAL_COMBINED",
                b"src/go/internal/tree/combined_leaf_bridge.rs":"ORIGINAL_COMBINED_BRIDGE",
            }
            pattern=rb"(?m)^thread '"+re.escape(unit)+rb"'(?: \([0-9]+\))? panicked at ("+b"|".join(re.escape(x) for x in locations)+rb"):(\d{1,5}):\d{1,4}:"
            observed={(locations[path],int(line)) for path,line in re.findall(pattern,both) if 1<=int(line)<=10000}
            if len(observed)==1:
                source,line=observed.pop()
                report["same_ref_panic_source"]=source
                report["same_ref_panic_line"]=line
    print("private qualification step failed: "+json.dumps(report,sort_keys=True),flush=True)
def safe_run(prior,logs,label,argv,cwd,env,timeout=600,status=0):
    req(re.fullmatch("[a-z0-9-]+",label) is not None,"different internal process label")
    out=logs/(label+".stdout");err=logs/(label+".stderr");st=logs/(label+".status")
    req(not out.exists() and not err.exists() and not st.exists(),"duplicate private step")
    try:
        with out.open("xb") as a,err.open("xb") as b:
            p=subprocess.Popen([str(x) for x in argv],cwd=cwd,env=env,stdout=a,stderr=b,start_new_session=True)
            try:p.wait(timeout=timeout)
            finally:
                if p.poll() is None:
                    try:os.killpg(p.pid,signal.SIGKILL)
                    except ProcessLookupError:pass
                    finally:p.wait()
    except subprocess.TimeoutExpired:
        prior.write(st,b"timeout\n");safe_failure(label,prior.raw(out),prior.raw(err));raise
    prior.write(st,(str(p.returncode)+"\n").encode())
    a=prior.raw(out);b=prior.raw(err)
    if p.returncode!=status:safe_failure(label,a,b)
    req(p.returncode==status,"private process status")
    return a,b
def input_(prior,repo,name):
    k=DIR+"/"+name
    return prior.checked(repo,k,INPUTS[k])
def native_state(old,prior,repo,r,go,env,native,proof,logs):
    original=r/"original";before=prior.tree(original)
    req(len(before)==5702 and env["GOPROXY"]=="off","different native original/offline scope")
    overlay={
      "readonly/qualification_long381_geometry.go":prior.checked(repo,OLD_DIR+"/native-geometry.go",old.INPUTS[OLD_DIR+"/native-geometry.go"]),
      "readonly/qualification_combined_capture.go":input_(prior,repo,"native-page-capture.txt"),
      "internal/tree/qualification_combined_bridge.go":input_(prior,repo,"combined-leaf-bridge.txt"),
      "cmd/qualification_combined_observer/main.go":input_(prior,repo,"native-main-prefix.txt")+input_(prior,repo,"probe-driver-append.txt")
    }
    db=proof/"database";db_before=native.census(db)
    req(db_before==json.loads(prior.raw(proof/"database.before.json")),"different fresh frozen native DB")
    try:
        for k,b in overlay.items():prior.write(original/k,b)
        run=prior.run;target="./cmd/qualification_combined_observer";pkg="treedb.dev/cmd/qualification_combined_observer"
        run(logs,"combined-observer-list",[go,"list","-mod=readonly","-deps","-compiled","-json",target],original,env)
        graph=old.selection(prior,native,logs,"combined-observer",pkg)
        run(logs,"combined-go-verify-before",[go,"mod","verify"],original,env)
        exe=r/"native-combined-observer"
        run(logs,"combined-observer-build",[go,"build","-p=1","-mod=readonly","-trimpath","-buildvcs=false",HEAP_FLAG,"-o",exe,target],original,env,timeout=600)
        nenv={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
        a,b=run(logs,"native-combined-observer",[exe,db,proof/"combined.json"],proof,nenv,timeout=180)
        req(a==b"","unexpected original state observer stdout")
        gate,_=run(logs,"native-combined-independent-checker",[Path(sys.executable).resolve(strict=True),"-B",repo/DIR/"native-checker.py",repo/OLD_DIR/"native-checker.py",proof/"reference.json",proof/"native.json",proof/"combined.json",logs/"native-combined-observer.stderr"],proof,nenv,timeout=120)
        checked=json.loads(gate)
        req(checked["base_geometry_inverse"] and checked["actual_owned_copy"] and checked["actual_scratch_growth"]>0 and checked["actual_adjacent_scratch_reuse"]>0 and checked["stderr_sha256"]==sha(b) and len(b.splitlines())==checked["actual_key_calls"]+checked["actual_inits"]+1,"missing exact actual original state gate")
        run(logs,"combined-go-verify-after",[go,"mod","verify"],original,env)
        req(prior.raw(logs/"combined-go-verify-before.stdout")==prior.raw(logs/"combined-go-verify-after.stdout") and native.census(db)==db_before,"original offline module or DB inverse")
        result={k:v for k,v in checked.items() if k not in ("proof_sha256","stderr_sha256")}
        result.update({"observer_status":0,"source_files":len(before),"actual_selected_graph":graph,"direct_native_state_rows":len(b.splitlines()),"frozen_database_inverse":True})
    finally:
        for k,b in overlay.items():
            path=original/k
            if path.exists():req(prior.raw(path)==b,"changed native overlay");path.unlink()
        d=original/"cmd/qualification_combined_observer"
        if d.is_dir():d.rmdir()
        req(prior.tree(original)==before and native.census(db)==db_before,"original source/DB inverse")
    result["original_source_inverse"]=True
    return result
def source_assembly(old,prior,repo,r,go,env,proof,logs):
    py=Path(sys.executable).resolve(strict=True);run=prior.run
    base=r/"prior-source";source=r/"source";generated=r/"generated-default";assembled=r/"assembly-default";compiler=r/"compiler"
    run(logs,"prepare-prior-selected-source",[py,"-B",repo/old.ASSEMBLER,"prepare","--repository",repo,"--out",base,"--receipt",r/"prior-source.json"],r,env)
    base_before=prior.tree(base);req(len(base_before)==17,"different prior source17")
    filled,_=run(logs,"fill-private-selected-source",[py,"-B",repo/DIR/"selected-source-fill.py",base,repo/DIR/"combined-leaf-state.txt",repo/DIR/"combined-leaf-bridge.txt",repo/DIR/"probe-driver-append.txt",repo/DIR/"node-data-original.txt",proof/"combined.json",logs/"native-combined-independent-checker.stdout"],r,env,timeout=120)
    selected=json.loads(filled)
    req(selected["schema"]=="TREEDB_ORIGINAL_COMBINED_LEAF_SELECTED_SOURCE_V1" and selected["native_proof_sha256"]==sha(prior.raw(proof/"combined.json")) and {k:x["sha256"] for k,x in base_before.items()}==selected["prior_source"] and len(selected["files"])==19,"different privately filled exact source")
    prior.mkdir(source)
    for k,text in selected["files"].items():
        path=Path(k);req(not path.is_absolute() and path.as_posix()==k and ".." not in path.parts and sha(text.encode())==selected["selected_source"][k],"different private source path")
        prior.write(source/path,text.encode())
    before_source=prior.tree(source)
    req({k:x["sha256"] for k,x in before_source.items()}==selected["selected_source"] and prior.tree(base)==base_before,"filled source/prior inverse")
    probe=r/"source-probe-native"
    run(logs,"source-probe-native-build",[go,"build","-p=1","-buildvcs=false",HEAP_FLAG,"-o",probe,"."],source,env,timeout=600)
    a,b=run(logs,"source-probe-native",[probe],source,{"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"},timeout=120)
    direct=prior.raw(logs/"native-combined-observer.stderr");oldb=b"".join(b.splitlines(keepends=True)[:173])
    req(a==b"" and len(oldb.splitlines())==173 and sha(oldb)==SOURCE_ORACLE_SHA and b==oldb+direct,"different exact direct native retained state/source oracle")
    run(logs,"build-current-compiler",[go,"build","-p=1","-buildvcs=false","-o",compiler,"."],repo,env,timeout=600)
    run(logs,"default-emit",[compiler,"translate","--source",source,"--package",".","--postprocess","none","--backend","typed-ir","--tests","omit","--append-profile","go1.26.3-linux-amd64-v1-heap","--out",generated],r,env,timeout=240)
    before=prior.tree(generated)
    req(len(before)==42 and sum(k.endswith(".rs") for k in before)==34 and sha(prior.raw(generated/"go2rust-append-profile.json"))==PROFILE_SHA,"different actual explicit profile/source roster")
    req(all(before[k]["sha256"]==v for k,v in ABI_PINS.items()),"actual complete selected original ABI/call/control bytes differ from independently verified historical source; no waiver")
    run(logs,"default-assemble",[py,"-B",repo/ASSEMBLER,"--repository",repo,"--source",source,"--generated",generated,"--out",assembled,"--receipt",r/"assembly-default.json"],r,env,timeout=120)
    rec=json.loads(prior.raw(r/"assembly-default.json"))
    req(rec["runtime_qualified"] is False and rec["selected_source"]==before_source and rec["generated_original"]==before and rec["assembled"]==prior.tree(assembled) and prior.tree(generated)==before and prior.tree(source)==before_source and prior.tree(base)==base_before and len(rec["assembled"])==53 and len(rec["exact_retained_generated_files"])==39,"different exact fresh assembly/source inverse")
    return {"source_files":len(before_source),"physical_go_counterparts":18,"generated_files":len(before),"assembled_files":len(rec["assembled"]),"retained_generated_files":len(rec["exact_retained_generated_files"]),"native_source_probe_rows":len(b.splitlines()),"native_prior_source_rows":173,"native_direct_state_rows":len(direct.splitlines()),"complete_original_abi_bytes_rejoined":True,"source_inverse":True,"compiler":prior.pin(prior.raw(compiler))}
V4_HEADER=b"RG_GENERATED_KEYFLAGS_VALUES_SEARCH_V4\tpage_sha256\tpage_count\tpage_reads\tgenerated_calls\tdirect_alias_rows\tvalue_meta_calls\trevision_calls\tpacked_pointer_calls\texpected_packed_pointer_calls\tnonzero_revision_rows\tsearch_calls\texpected_search_calls\tsearch_hits\tsearch_misses\tsearch_at_end\tcombined_calls\n"
def controls(old,prior,r,logs,db,exe,env,tag):
    # Preserve exact previously accepted five ordinary bounded Open controls.
    # Add fresh separate scan ledger per actual control, no private raw output.
    original_run=prior.run;original_ledger=prior.ledger
    def wrapped(logs_,label,argv,cwd,env_,timeout=600,status=0):
        req(label.startswith(tag+"-control-") and "RG_COMBINED_SCAN_LEDGER" not in env_,"different bounded control invocation")
        path=logs_/(label+".scan-ledger")
        a,b=original_run(logs_,label,argv,cwd,dict(env_,RG_COMBINED_SCAN_LEDGER=str(path)),timeout,status)
        req(prior.raw(path)==b"RG_GENERATED_COMBINED_RANGE_V1\nattempts\t0\t0\n","actual state attempt on rejected Open")
        return a,b
    def empty_ledger(path,positive):
        req(not positive and prior.raw(path)==V4_HEADER,"actual generated leaf work on rejected Open")
    prior.run=wrapped;prior.ledger=empty_ledger
    try:return old.controls(prior,r,logs,db,exe,env,tag)
    finally:prior.run=original_run;prior.ledger=original_ledger
def exact_unit(prior,r,logs,cargo,crate,env,label,name):
    a,_=prior.run(logs,label,[cargo,"test","--offline","--locked","--bin",PACKAGE,name,"--","--exact"],crate,env,timeout=1200)
    req(("test "+name+" ... ok").encode() in a and re.search(rb"test result: ok\. 1 passed; 0 failed; 0 ignored;",a),"missing exact synthetic pre-init/control unit pass")
def elf_no_go(prior,r,logs,tag,exe,env):
    tool=Path("/usr/bin/readelf").resolve(strict=True)
    for name,flag in (("elf-header","-h"),("elf-needed","-d"),("elf-sections","-S"),("elf-symbols","-s")):
        out,_=prior.run(logs,tag+"-"+name,[tool,"-W",flag,exe],r,env,timeout=30)
        if name=="elf-header":req(b"ELF64" in out and b"Advanced Micro Devices X86-64" in out,"different actual ELF")
        if name=="elf-needed":
            needed=re.findall(rb"\(NEEDED\)[^\n]*\[([^\]\n]+)\]",out)
            allowed={b"libgcc_s.so.1",b"libc.so.6",b"ld-linux-x86-64.so.2",b"libm.so.6",b"libpthread.so.0",b"libdl.so.2",b"librt.so.1"}
            req(needed and len(needed)==len(set(needed))==out.count(b"(NEEDED)") and set(needed)<=allowed and b"libc.so.6" in needed,"different platform-only actual ELF dependency roster")
        if name in ("elf-sections","elf-symbols"):req(not re.search(rb"\.go\.buildinfo|\.gopclntab|\.note\.go\.buildid|runtime\.main|_cgo_",out),"Go ELF sections/symbols")
    return True
def rust_runtime(old,prior,repo,r,logs,proof,native,minlz,result):
    crate=r/"assembly-default";src=crate/"src";before=prior.tree(crate);db=proof/"database";db_before=native.census(db)
    orig=prior.PACKAGE;orig_old=old.PACKAGE;prior.PACKAGE=PACKAGE;old.PACKAGE=PACKAGE
    try:
        cargo,base,vendor,registry,licenses,lock=prior.rust_env(r,logs,crate,minlz)
        vend_before=prior.tree(vendor);min_before=prior.tree(minlz)
        target=r/"target-default";env=dict(base,CARGO_TARGET_DIR=str(target))
        count=prior.offline_metadata(logs,cargo,crate,env,minlz,vendor,registry,licenses,"default")
        empty=r/"empty-runtime-path";prior.mkdir(empty)
        run_base={"PATH":str(empty),"HOME":base["HOME"],"TMPDIR":base["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
        req(shutil.which("go",path=env["PATH"]) is None and shutil.which("go",path=run_base["PATH"]) is None,"unexpected Go in Rust-only build/runtime path")
        preflight=old.root_preflight_test(prior,repo,r,logs,cargo,crate,env)
        exact_unit(prior,r,logs,cargo,crate,env,"default-combined-preflight-test","leaf_read::stored_leaf_tests::combined_preflight_refuses_before_any_original_state_attempt")
        exact_unit(prior,r,logs,cargo,crate,env,"default-combined-same-ref-test","leaf_read::stored_leaf_tests::same_ref_mismatch_refuses_before_original_init")
        profiles=[];first=None
        for mode in ("debug","release"):
            tag="default-"+mode;flags=["--release"] if mode=="release" else []
            a,_=prior.run(logs,tag+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env,timeout=1200)
            exe=target/mode/PACKAGE;msgs=[json.loads(line) for line in a.splitlines()]
            bins=[x for x in msgs if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
            req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml") and bins[0]["target"]["src_path"]==str(src/"main.rs") and bins[0]["profile"]["opt_level"]==("3" if mode=="release" else "0") and any(x.get("reason")=="build-finished" and x.get("success") is True for x in msgs),"different actual Cargo executable/mode")
            dep=prior.raw(exe.with_suffix(".d"));prior.write(logs/(tag+".d"),dep)
            rules=[line for line in dep.decode().splitlines() if line.startswith(str(exe)+": ")]
            req(len(rules)==1 and Path(rules[0].split(": ",1)[0]).resolve(strict=True)==exe.resolve(strict=True),"missing exact executable dep-info target")
            tokens=rules[0].split(": ",1)[1].split()
            req(tokens and len(tokens)==len(set(tokens)),"duplicate actual executable dep-info token")
            linked=set(tokens);wanted={str(crate/k) for k in before if k.startswith("src/") and k.endswith(".rs")}
            req(len(wanted)==45 and {x for x in linked if x.startswith(str(crate)+"/")}==wanted and not any(x.endswith(".go") for x in linked),"different actual full local Rust linkage")
            req(elf_no_go(prior,r,logs,tag,exe,run_base),"actual no-Go ELF")
            ps,pe=prior.run(logs,tag+"-source-probe",[exe,"--qualify-original-source-probe"],r,run_base,timeout=180)
            req(ps==b"" and pe==prior.raw(logs/"source-probe-native.stderr"),"different native actual retained original state source probe")
            rootledger=logs/(tag+".root-ledger");leafledger=logs/(tag+".leaf-ledger");routeledger=logs/(tag+".route-ledger");rootsearchledger=logs/(tag+".root-search-ledger");scanledger=logs/(tag+".combined-ledger")
            try:
                prior.run(logs,tag+"-reader",[exe,db,proof/"queries.hex",proof/"tagged-queries.tsv"],r,dict(run_base,RG_ROOT_LEDGER=str(rootledger),RG_KEYFLAGS_LEDGER=str(leafledger),RG_ROOT_ROUTE_LEDGER=str(routeledger),RG_ROOT_SEARCH_LEDGER=str(rootsearchledger),RG_COMBINED_SCAN_LEDGER=str(scanledger)),timeout=180)
            except Exception:
                result["first_runtime_boundary"]=old.safe_runtime_refusal(prior,logs,tag+"-reader");raise
            raw_result,_=prior.run(logs,tag+"-independent-oracle",[Path(sys.executable).resolve(strict=True),"-B",repo/DIR/"reader-oracle.py",repo,proof/"native.json",logs/"native-long-independent-checker.stdout",proof/"combined.json",logs/"native-combined-independent-checker.stdout",proof/"queries.hex",proof/"expected.stderr",proof/"tagged-queries.tsv",logs/(tag+"-reader.stdout"),logs/(tag+"-reader.stderr"),logs/(tag+"-reader.status"),rootledger,leafledger,routeledger,rootsearchledger,scanledger],r,run_base,timeout=120)
            measure=json.loads(raw_result);both=tuple(prior.raw(p) for p in (rootledger,leafledger,routeledger,rootsearchledger,scanledger))
            if first is None:first=both
            else:req(both==first,"different actual original state/root/leaf private ledgers across modes")
            refusal=controls(old,prior,r,logs,db,exe,run_base,tag)
            req(prior.tree(crate)==before and prior.tree(vendor)==vend_before and prior.tree(minlz)==min_before and prior.raw(crate/"Cargo.lock")==lock and native.census(db)==db_before,"actual source/lock/vendor/MinLZ/frozen database inverse")
            profiles.append({"layout":"default","mode":mode,"status":0,"actual_source_probe_rows_equal":len(pe.splitlines()),"linked_local_rust_files":len(wanted),"go_in_build_or_runtime_path":False,"actual_elf_no_go":True,"actual_registry_packages":count,"actual_open_refusals":refusal,"actual_long_reader":measure,"binary":prior.pin(prior.raw(exe))})
        return {"profiles":profiles,"prior_root_preflight":preflight,"combined_preflight_before_constructor_and_init":True,"same_ref_mismatch_before_init":True,"actual_typed_combined_control_tests":2,"both_private_ledgers_equal":True,"locked_registry":registry,"registry_licenses":licenses,"vendor_exact_file_census_inverse":True,"minlz_exact_source_inverse":True,"actual_database_inverse":True}
    finally:
        prior.PACKAGE=orig;old.PACKAGE=orig_old
        req(prior.tree(crate)==before and native.census(db)==db_before,"actual crate/database inverse after runtime")
def main():
    global PHASE
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","original-checkout","minlz-checkout","work","evidence"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);old,prior=prior_module(repo);r=a.work;evidence=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and r.is_absolute() and evidence.is_absolute() and repo not in r.parents and repo not in evidence.parents and r not in evidence.parents and evidence not in r.parents and r!=evidence,"different hosted private scope")
    os.umask(0o077);prior.mkdir(r);prior.mkdir(evidence);logs=r/"private-logs";prior.mkdir(logs)
    # Whole private source/fixture never in public artifact or textual diagnostic.
    prior.run=lambda logs,label,argv,cwd,env,timeout=600,status=0:safe_run(prior,logs,label,argv,cwd,env,timeout,status)
    result={"schema":"treedb-bounded-explicit-heap-generated-combined-range-runtime/v1","status":"FAIL","layout":"default","append_profile":"go1.26.3-linux-amd64-v1-heap","full_original_transpilation":False,"whole_original_iterator":False,"reverse_public_range_not_descending_internal_decoder_claim":True,"private_raw_database_source_transcript_or_ledger_published":False}
    failed=False
    try:
        for k,h in INPUTS.items():prior.checked(repo,k,h)
        for k,h in old.INPUTS.items():prior.checked(repo,k,h)
        PHASE="fresh_authored_native_long_fixture"
        prior.exact_checkout(a.original_checkout.resolve(strict=True),prior.ORIGINAL,prior.ORIGINAL_TREE)
        prior.exact_checkout(a.minlz_checkout.resolve(strict=True),prior.MINLZ,prior.MINLZ_TREE)
        native=prior.load_native(repo);go,env=prior.go_pin_and_env(r)
        proof,receipt=old.native_long(prior,repo,a.original_checkout.resolve(strict=True),r,go,env,native,logs)
        result["native_public_bounded_oracle"]=receipt
        PHASE="actual_direct_native_original_state"
        result["native_original_state_oracle"]=native_state(old,prior,repo,r,go,env,native,proof,logs)
        PHASE="explicit_default_current_source_assembly"
        result["source"]=source_assembly(old,prior,repo,r,go,env,proof,logs)
        PHASE="actual_default_only_go_free_combined_range_reader"
        prior.extract_checkout(a.minlz_checkout.resolve(strict=True),prior.MINLZ,r/"minlz")
        result["runtime"]=rust_runtime(old,prior,repo,r,logs,proof,native,r/"minlz",result)
        result["status"]="PASS"
    except Exception:
        failed=True
        print("private qualification stopped at fixed phase: "+PHASE,flush=True)
    finally:
        result["phase"]=PHASE
        result["compiler_head"]=subprocess.check_output(["git","-C",str(repo),"rev-parse","HEAD"],text=True).strip()
        result["compiler_tree"]=subprocess.check_output(["git","-C",str(repo),"rev-parse","HEAD^{tree}"],text=True).strip()
        prior.emit(evidence/"RESULT.json",result);print(json.dumps(result,sort_keys=True))
    if failed:raise SystemExit(1)
if __name__=="__main__":main()
