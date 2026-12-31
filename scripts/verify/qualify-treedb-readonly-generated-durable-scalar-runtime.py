#!/usr/bin/env python3
"""Hosted-only fresh original scalar validators on the complete Go-free bounded reader.
One fresh native writer and actual direct/public proof, one current explicit heap
selected source emit, full existing grouped/finalizer/scan/reader replay and new
scalar ledger. No retained historical private source/DB/oracle is published.
"""
import argparse,contextlib,hashlib,importlib.util,json,os,re,signal,stat,subprocess,sys,time
from pathlib import Path
FINALIZER_DIR="testdata/typed_ir/treedb_readonly_generated_finalizer"
DIR="testdata/typed_ir/treedb_readonly_generated_grouped_parser"
A19_DIR="testdata/typed_ir/treedb_readonly_generated_combined_scan"
PACKAGE="treedb-readonly-generated-durable-scalar"
SCALAR_DIR="testdata/typed_ir/treedb_readonly_generated_durable_scalar"
RUNTIME_SHA="2f106e86b4b96ba2351c1968674a2dd06833534789e6b9e7c68e95dd07c14ed9"
SCALAR_ASSETS={
  "native-observer.go": "f118434bed4977cc1b2c247ea5730557b6461c5b7ba0878bcb8d958fc9db4db6",
  "physical-checker.py": "9baab3440e8878b6dad769c39344ee845b351e153edbd95476ba5316bc955c84",
  "original-template-identity.py": "5f9392bf028a03b8d851a8f7e4fe74808108eb006d8f6c7465fc374f49c877a0",
  "source-graft.py": "3172ecad31f4627356571aaaf704d005d687f8c4db083adbd41ad9ad655f36be",
  "observe-emit.py": "4d57df183ab1416ef12ba1f42af876c62c4451e34b8c10396fb223d5bf4f6cc6",
  "template.json": "4111b602e06e144dc840aa80df2bd3b7588914a86a53e9b10a5677b4fc3d5f08",
  "meta-bridge.go": "40c94257e1d8f69bd71eff0e599817ec14e5c2afcd9ac33f0468e7db5c93c063",
  "root-bridge.go": "94c04f39f44c572d223cd0e78c3a62e820ca8235ce77ad990865275ddb5c14f1",
  "scalar-transform.json": "5a3f884d5fcbe03d938d9a3c29e54a36bfb0eb9e4424f98cf447ac61ffb6c392",
  "scalar-symbolic.rs": "b45edd81b87ef6ccfd5a8d10087c580d210cdefd140bd9ae407c4fac17730d24",
  "static-abi-pins.json": "fc5717e17a561c76afcbdf6bd65c3e9275c6e7a5433f2bde67750332d3740fb6",
  "host-binding-plan.json": "830f89ca878c5903d77cf268536d87e292ce3cf207a2f04b979f0a025dd6a764",
  "assemble-scalar.py": "30fc876b3deddb8f719d98b1658b0cd303d344b92649089f0aecbca3909f0091",
  "fresh-runtime.py": "2f106e86b4b96ba2351c1968674a2dd06833534789e6b9e7c68e95dd07c14ed9",
  "ordered-scalar-ledger-checker.py": "e80d73958b6c65c4390a19ab55e45c7ed7f41102330eacd9317cf7bc5f90041f",
  "fallback-host-transform.json": "63597ac09b4dd68f2be72b0d6122c3e82e572082338e0e1340f9b10df105ce91"
}
GROUPED_OUTER="scripts/verify/qualify-treedb-readonly-generated-grouped-parser-runtime.py"
GROUPED_OUTER_SHA="396cb80c18745ce64cee468e8035a8d5d8564ee1fc76ab68e848897400f5a595"
FINALIZER_ASSETS={
 "fresh-runtime.py":"c476ec56416b469d21784deb5eb5a06a09850f41f1681fd46826bace9c2c0826",
 "native-finalizer-helper.txt":"ed403cccdc49a7575040bc1512d94c0b62ebd15adfdd585a09bc51fc30c9c036",
 "native-finalizer-main.txt":"57d33801a3cc58cb4f8db8ea62d74ded4e5c0ab20c2a7f85c0ebf0b7d42363d7",
 "native-finalizer-physical-checker.py":"4ec8966c72045da3867cc9149308267c2ec33231e8e5606c37ef691d761f9fe9",
 "ordered-finalizer-oracle.py":"bdc7a622db6292af1ee7b24cce6b6ff7166379aad57f37ebce9a2b7814687895",
 "selected-finalizer-template.json":"0a4f75eca22fa71f41031a5281d312a69891037d727072b2495063fbe5310f15",
 "fresh-selected-finalizer-fill.py":"7452eab80a5c5d996ca32b16514ee2a9dc3ac177b418f39b8e5d0b4bb623d895",
 "source-graft.py":"04ae392b2dc460821daf0b175869a29ce20004a14bb91f9f3861644ff26acdb2",
 "fresh-source-abi-binder.py":"53a212e9455ae2e3e0e5a81c0d318bee55de0df2e217c6b7a7a3bbe94acf36f6",
 "static-abi-pins.json":"d1bbef2d1a12221153a51a1bc90810ad63f6e5fdf1dfa1ccdacc684da4d99c75",
 "recursive-record-rejoin.json":"10efa270645525fcb9168206aa4c908fa3d43fb700c95a06b7fc320bce4fdc41",
 "body-rejoin.json":"ae77cd8cf1be169df36fa5cb5c0d41118299afbd6b33480deb817675f9bb7f75",
 "lexical-rejoin.json":"d3f3e9d09a8f6442f6891eb1128bf84d499961c28ae9f9fd6f316e7ad6bdb5c7",
 "host-transform.json":"a09b1ab328427648a1abb3f6bed965bb81be8dc5364bbfdc9d6365bfdde754d1",
 "driver-transform.json":"d479a638b3dfef2aaa9e5ab9d7bc13f4ba11312f1fc583dd47f8aa45863578bd",
 "a19-host-rebind.json":"c8e5d61d0b6f771f778428d8ee1f80e6ea4147b1436ad17e872314b441dcda31",
 "assemble-finalizer.py":"be3046223651edb5d7944fc0c4f443b73d10190872e21161da7cc4b81eeb10a8",
}
ASSETS={
  "fresh-runtime.py": "e5644218a8d97c7fd76140451b6e0a87ffa060107a12e24f8400559aff09ee2c",
  "fresh-source-abi-binder.py": "6ae8307ca9f9f531d8bf4a500b22aa0ef7b4a1d7cbc17bdaf8d093ec3c536a50",
  "static-abi-pins.json": "4787fdc39888eab3038e88fb80d19b3345e3635e5281378a06a755791320b7b2",
  "host-rebind.json": "99b380ac54d020596007e18fe1bacf5a8456e0ac5e9b60d8525c50ce8e9fc3a4",
  "assemble-grouped.py": "3bfef14902ce1ebbcb8d09dd867b05871b63492b22f412b8878219de0c26779a",
  "host-transform.json": "de1604038bee02db56e813607ac4c1fee037424fcd2564a7e315affb5b1eae2b",
  "driver-transform.json": "f367f460a6bf1d1fee2433f241b3b21581c215b48f0a76e7244aba9c893bb10a",
  "grouped-source-graft.py": "4f8d258f5efee27ac9d9732933e29a8ad34e9830221df9a32804e591d5f5423a",
  "source-template.json": "d53e53d4c6f3e1ec4e95584da0774ed0a4594d5668eab24eed7ff59a15951265",
  "bridge.go": "bda477226f3b8e0d6183beea33698bef1f9aa2ac4632554759b79d823faffe54",
  "shared-probe.go": "7e9d25abf72876ae439889127542760b642048dbf438dd570faeac82ee3bc2d5",
  "native-main.go": "0f2bbfcc3b5eaea744cd40d08c9880e5049d2363970d34fdd71faa710246f6cd",
  "fresh-native-checker.py": "3949e3a97bedc9207d947beb11235a64053404200df4a4fd1ec15098cd1e33b2",
  "fresh-grouped-source-fill.py": "c0dc2880ad4ca01869b06aee74569a3915aa431074c0170d916976395f1ebe34",
  "original-grouped-template-identity.py": "a40496ffb861f11878e9a528cc65530404f62a5e800be753d9aa85dc701aeca6",
  "original-finalizer-template-identity.py": "abd4bc868ec056009e8f69e4f0b74f622a9276f765fc00bce01957900f788b28",
  "ordered-finalizer-callback.py": "c9e65e8dba9e09bb5b4283beadc1d51bbe4ad6c3e51e1d3cc852eb91ddabbeda",
  "ordered-grouped-oracle.py": "24c60744a66da8b1a0be0ade6704ff5d89f27081d71762420955deb3821349f9",
  "absolute-budget.py": "e5a7c0e17b582a59c8f592c2a5eb9c576e9eb1449e1e1b75abcbd9218aac7c70"
}
PREDECESSOR_OUTER="scripts/verify/qualify-treedb-readonly-generated-finalizer-runtime.py"
PREDECESSOR_OUTER_SHA="7fd6e9c0798a9308b1bbe10ccfa5adef567d16228cfd40323d9cc177fc4f16eb"
PHASE="initial";BUDGET=None
def req(x,why):
    if not x:raise ValueError(why)
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical controlled input")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def checked(p,want):
    b=raw(p);req(sha(b)==want,"different exact held source/ABI asset");return b
def load(p,want,name):
    checked(p,want);sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location(name,p);module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    checked(p,want);return module
def roster(repo):
    return {**{DIR+"/"+k:{"bytes":len(checked(repo/DIR/k,h)),"sha256":h} for k,h in ASSETS.items()},**{FINALIZER_DIR+"/"+k:{"bytes":len(checked(repo/FINALIZER_DIR/k,h)),"sha256":h} for k,h in FINALIZER_ASSETS.items()},PREDECESSOR_OUTER:{"bytes":len(checked(repo/PREDECESSOR_OUTER,PREDECESSOR_OUTER_SHA)),"sha256":PREDECESSOR_OUTER_SHA},**{SCALAR_DIR+"/"+k:{"bytes":len(checked(repo/SCALAR_DIR/k,h)),"sha256":h} for k,h in SCALAR_ASSETS.items()},GROUPED_OUTER:{"bytes":len(checked(repo/GROUPED_OUTER,GROUPED_OUTER_SHA)),"sha256":GROUPED_OUTER_SHA}}
def git(repo,*args):
    req(BUDGET is not None,"missing absolute workflow setup budget")
    return BUDGET.check_output(["git","-C",str(repo),*args],stderr=subprocess.DEVNULL,timeout=30)
@contextlib.contextmanager
def bounded_readonly_inverse():
    # Only pure file/tree/hash checks enter this timer. Git queries retain
    # their existing bounded process-group handling outside this scope.
    req(BUDGET is not None and signal.getitimer(signal.ITIMER_REAL)==(0.0,0.0),"different private inverse timer ownership")
    cap=BUDGET.remaining(45*60);saved=signal.getsignal(signal.SIGALRM)
    def expired(signum,frame):raise TimeoutError("hosted absolute readonly inverse deadline")
    signal.signal(signal.SIGALRM,expired)
    try:
        signal.setitimer(signal.ITIMER_REAL,cap)
        yield
    finally:
        try:signal.setitimer(signal.ITIMER_REAL,0)
        finally:signal.signal(signal.SIGALRM,saved)
    BUDGET.remaining(45*60)
def current(repo):
    head=git(repo,"rev-parse","HEAD").decode().strip();tree=git(repo,"rev-parse","HEAD^{tree}").decode().strip()
    req(os.environ.get("GITHUB_SHA")==head and re.fullmatch("[0-9a-f]{40}",head) and re.fullmatch("[0-9a-f]{40}",tree) and git(repo,"status","--porcelain","--untracked-files=no")==b"","different exact prospective hosted compiler checkout")
    return {"head":head,"tree":tree}
def inputs(repo):
    p=repo/FINALIZER_DIR;g=repo/DIR
    return {"native_helper":p/"native-finalizer-helper.txt","native_main":p/"native-finalizer-main.txt","physical_checker":p/"native-finalizer-physical-checker.py","grouped_checker":g/"fresh-native-checker.py","grouped_bridge":g/"bridge.go","grouped_shared":g/"shared-probe.go","grouped_main":g/"native-main.go","grouped_identity":g/"original-grouped-template-identity.py","grouped_template":g/"source-template.json","ordered_finalizer_callback":g/"ordered-finalizer-callback.py","ordered_oracle":g/"ordered-grouped-oracle.py","scalar_checker":repo/SCALAR_DIR/"ordered-scalar-ledger-checker.py","scalar_physical_checker":repo/SCALAR_DIR/"physical-checker.py"}
def fresh_native_scalar(old,prior,r,go,env,native,proof,logs,assets,identity):
    # Original scalar observer runs only on the already frozen one-writer
    # database. No source/writer/DB recreation or accepted handwritten result.
    original=r/"original";before=prior.tree(original);db=proof/"database";db_before=native.census(db)
    req(len(before)==5702 and env["GOPROXY"]=="off" and env["GOSUMDB"]=="off"
        and db_before==json.loads(prior.raw(proof/"database.before.json")),"different common frozen native scalar scope")
    selected,identity_gate=identity.verify(original,assets["template"],assets["bridges"])
    req(identity_gate["actual_original_source_identity"] and identity_gate["input_inverse"]
        and len(selected)==6 and prior.tree(original)==before,"different actual original scalar declaration identity")
    overlay={**{p:selected[p] for p in assets["bridges"]},
             "cmd/qualification_scalar_validator_observer/main.go":checked(assets["native_observer"],"f118434bed4977cc1b2c247ea5730557b6461c5b7ba0878bcb8d958fc9db4db6")}
    checker=assets["physical_checker"]
    checker_bytes=checked(checker,"9baab3440e8878b6dad769c39344ee845b351e153edbd95476ba5316bc955c84")
    req(all(not (original/k).exists() and not (original/k).is_symlink() for k in overlay)
        and not (original/"cmd/qualification_scalar_validator_observer").exists(),"different isolated native scalar overlay")
    try:
        for k,b in overlay.items():prior.write(original/k,b)
        run=prior.run;target="./cmd/qualification_scalar_validator_observer";pkg="treedb.dev/cmd/qualification_scalar_validator_observer"
        run(logs,"scalar-observer-list",[go,"list","-mod=readonly","-deps","-compiled","-json",target],original,env)
        graph=old.selection(prior,native,logs,"scalar-observer",pkg)
        selected_before=json.loads(prior.raw(logs/"scalar-observer.selection.json"))
        req(graph["packages"]>0 and graph["modules"]>0 and graph["external_files"]>0,"missing actual original scalar external closure")
        run(logs,"scalar-go-verify-before",[go,"mod","verify"],original,env)
        exe=r/"native-scalar-validator-observer"
        run(logs,"scalar-observer-build",[go,"build","-p=1","-mod=readonly","-trimpath","-buildvcs=false","-gcflags=all=-d=variablemakethreshold=0","-o",exe,target],original,env,timeout=600)
        nenv={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
        a,b=run(logs,"native-scalar-observer",[exe,db/"index.db"],proof,nenv,timeout=120)
        req(a and b==b"","unexpected private actual scalar observer streams")
        prior.write(proof/"scalar.json",a)
        gate,err=run(logs,"native-scalar-independent-checker",[Path(sys.executable).resolve(strict=True),"-B",checker,
            "--database",db,"--before",proof/"database.before.json","--proof",proof/"scalar.json",
            "--public",proof/"native.json","--public-checker",logs/"native-long-independent-checker.stdout",
            "--writer-status",logs/"one-native-long-writer.status","--public-status",logs/"one-native-long-observer.status",
            "--scalar-status",logs/"native-scalar-observer.status"],proof,nenv,timeout=120)
        result=json.loads(gate)
        req(err==b"" and result["schema"]=="M_FRESH_ORIGINAL_DURABLE_SCALAR_NATIVE_8_CHECK_V1"
            and result["proof"]==prior.pin(raw(proof/"scalar.json")) and result["actual_two_physical_v1_slots"]==2
            and result["actual_native_direct_cases"]==8 and result["actual_known_meta_format"]==2
            and result["actual_known_root_format"]==2 and result["actual_independent_complete_physical_fields_digests"]
            and result["actual_public_root_matches_highest_physical_v1"] and result["same_owned_physical_inverse"]
            and result["full_frozen_database_inverse"],"missing actual independent compact scalar gate")
        run(logs,"scalar-observer-final-list",[go,"list","-mod=readonly","-deps","-compiled","-json",target],original,env)
        same_graph=old.selection(prior,native,logs,"scalar-observer-final",pkg)
        selected_after=json.loads(prior.raw(logs/"scalar-observer-final.selection.json"))
        req(same_graph==graph and {k:selected_before[k] for k in ("packages","modules","files")}==
            {k:selected_after[k] for k in ("packages","modules","files")},"actual original scalar selected external inverse")
        run(logs,"scalar-go-verify-after",[go,"mod","verify"],original,env)
        req(prior.raw(logs/"scalar-go-verify-before.stdout")==prior.raw(logs/"scalar-go-verify-after.stdout") and native.census(db)==db_before and raw(checker)==checker_bytes,"scalar original cache/db/checker inverse")
    finally:
        for k,b in overlay.items():
            path=original/k
            if path.exists():req(prior.raw(path)==b,"changed original scalar observation overlay");path.unlink()
        d=original/"cmd/qualification_scalar_validator_observer"
        if d.is_dir():d.rmdir()
        req(prior.tree(original)==before and native.census(db)==db_before,"actual original scalar source/DB inverse")
    selected_after,identity_after=identity.verify(original,assets["template"],assets["bridges"])
    req(selected_after==selected and identity_after==identity_gate,"actual original scalar declaration inverse")
    return selected,result,{"actual_original_source_identity":True,"native_observer_status":0,
        "actual_selected_graph":graph,"actual_selected_external_inverse":True,
        "original_source_inverse":True,"frozen_database_inverse":True}

def fresh_scalar_source(runtime,a19,old,prior,repo,r,go,env,proof,logs,scalar_selected,scalar_gate,scalar_graft,scalar_observe):
    # The full actual fresh native physical and state gates have completed;
    # their fresh input rows, not any historical literal/source oracle, fill
    # only the dynamic synthetic source main/probe. Do not emit twice.
    py=Path(sys.executable).resolve(strict=True);run=prior.run;asset=repo/FINALIZER_DIR;group=repo/DIR
    base=r/"prior-source";source=r/"source";generated=r/"generated-default";compiler=r/"compiler"
    run(logs,"prepare-prior-selected-source",[py,"-B",repo/old.ASSEMBLER,"prepare","--repository",repo,"--out",base,"--receipt",r/"prior-source.json"],r,env)
    base_before=prior.tree(base);req(len(base_before)==17,"different prior exact source17")
    filled,_=run(logs,"fill-private-selected-state-source",[py,"-B",repo/A19_DIR/"selected-source-fill.py",base,repo/A19_DIR/"combined-leaf-state.txt",repo/A19_DIR/"combined-leaf-bridge.txt",repo/A19_DIR/"probe-driver-append.txt",repo/A19_DIR/"node-data-original.txt",proof/"combined.json",logs/"native-combined-independent-checker.stdout"],r,env,timeout=120)
    state=json.loads(filled)
    req(state["schema"]=="TREEDB_ORIGINAL_COMBINED_LEAF_SELECTED_SOURCE_V1" and state["native_proof_sha256"]==sha(raw(proof/"combined.json")) and {k:x["sha256"] for k,x in base_before.items()}==state["prior_source"] and len(state["files"])==19,"different independently fresh state source fill")
    filled,_=run(logs,"fill-private-selected-finalizer-source",[py,"-B",asset/"fresh-selected-finalizer-fill.py",asset/"selected-finalizer-template.json",proof/"finalizer.json",logs/"native-finalizer-independent-checker.stdout"],r,env,timeout=120)
    finalizer=json.loads(filled)
    req(finalizer["schema"]=="TREEDB_ORIGINAL_FINALIZER_SELECTED_FILLED_V1" and finalizer["native_proof_sha256"]==sha(raw(proof/"finalizer.json")) and finalizer["actual_real_rows"]==194 and finalizer["actual_direct_controls"]==17 and len(finalizer["files"])==6 and sha(finalizer["private_expected_stderr"].encode())==finalizer["private_expected_sha256"],"different independently fresh finalizer source fill")
    graft=load(asset/"source-graft.py",FINALIZER_ASSETS["source-graft.py"],"reviewed_exact_private_source_graft")
    state_map={k:v.encode() for k,v in state["files"].items()};final_map={k:v.encode() for k,v in finalizer["files"].items()}
    source_map=graft.compose(state_map,state["selected_source"],final_map,finalizer["source_sha256"],finalizer["actual_real_rows"],finalizer["actual_direct_controls"])
    # Both original template identities are rechecked from the actual frozen native checkout.
    final_identity=load(group/"original-finalizer-template-identity.py",ASSETS["original-finalizer-template-identity.py"],"direct_original_finalizer_template_identity")
    group_identity=load(group/"original-grouped-template-identity.py",ASSETS["original-grouped-template-identity.py"],"direct_original_grouped_template_identity")
    original=r/"original";original_before=prior.tree(original)
    final_proof=final_identity.verify(original,asset/"selected-finalizer-template.json")
    gp=group_identity.verify(original,group/"source-template.json")
    req(final_proof["actual_original_source_identity"] and final_proof["input_inverse"] and gp["actual_selected_source_byte_identity"] and gp["input_inverse"] and prior.tree(original)==original_before,"different direct original checkout declaration identities")
    identity=proof/"grouped-template-identity.json";prior.write(identity,(json.dumps(gp,sort_keys=True,separators=(",",":"))+"\n").encode())
    group_filler=load(group/"fresh-grouped-source-fill.py",ASSETS["fresh-grouped-source-fill.py"],"reviewed_fresh_grouped_input_only_fill")
    gfiles,gproof=group_filler.fill({k:group/k for k in group_filler.ASSETS},proof/"finalizer.json",logs/"native-finalizer-independent-checker.stdout",logs/"native-finalizer-observer.status",proof/"grouped-real.json",proof/"grouped-cases.json",logs/"native-grouped-observer.stderr",logs/"native-grouped-observer.stdout",logs/"native-grouped-observer.status",proof/"grouped-expected.stderr",logs/"native-grouped-independent-checker.stdout",logs/"native-grouped-independent-checker.status",identity)
    req(gproof["native_oracle_rows"]==210 and gproof["input_inverse"] and gproof["source_only_input_literals"] and gproof["actual_real_input_rows"]==194 and gproof["actual_control_input_rows"]==15 and gproof["actual_copy_input_pairs"]==1,"different verified original grouped source fill")
    group_graft=load(group/"grouped-source-graft.py",ASSETS["grouped-source-graft.py"],"reviewed_private_exact_original_grouped_graft")
    source_map=group_graft.compose(source_map,{k:group_graft.pin(v) for k,v in source_map.items()},gfiles,gproof["source"],gproof["actual_real_input_rows"],gproof["actual_control_input_rows"],gproof["actual_copy_input_pairs"])
    # Compact scalar probe uses only eight actual same-owned native input
    # records, with separate independently checked output and sentinel guard.
    scalar_raw=raw(proof/"scalar.json")
    req(scalar_gate["proof"]==prior.pin(scalar_raw) and scalar_gate["actual_native_direct_cases"]==8
        and scalar_gate["actual_independent_complete_physical_fields_digests"]
        and scalar_gate["actual_public_root_matches_highest_physical_v1"],"missing actual fresh scalar physical proof")
    source_map,scalar_expected,graft_proof=scalar_graft.compose(source_map,{k:scalar_graft.pin(v) for k,v in source_map.items()},
        scalar_selected,{k:scalar_graft.pin(v) for k,v in scalar_selected.items()},scalar_raw,scalar_gate["proof"])
    req(graft_proof["source_and_prior_main_inverse"] and graft_proof["actual_selected_direct_rows"]==8
        and graft_proof["derived_expected_rows"]==9 and len(scalar_expected.splitlines())==9,"different compact eight-input scalar graft")
    prior.write(proof/"scalar-source-graft.json",(json.dumps(graft_proof,sort_keys=True,separators=(",",":"))+"\n").encode())
    prior.mkdir(source)
    for k,b in source_map.items():
        p=Path(k);req(not p.is_absolute() and p.as_posix()==k and ".." not in p.parts,"different exact private source path")
        prior.write(source/p,b)
    binder=load(group/"fresh-source-abi-binder.py",ASSETS["fresh-source-abi-binder.py"],"reviewed_fresh_source_abi")
    before=binder.census(source)
    req(len(before)==34 and sum(k.endswith(".go") for k in before)==33
        and {k:v["sha256"] for k,v in before.items()}=={k:sha(v) for k,v in source_map.items()}
        and prior.tree(base)==base_before,"fresh original scalar source/input inverse")
    raw_before=None
    try:
        probe=r/"source-probe-native"
        run(logs,"source-union-native-build",[go,"build","-p=1","-buildvcs=false",runtime.HEAP_FLAG,"-o",probe,"."],source,env,timeout=600)
        a,b=run(logs,"source-union-native",[probe],source,{"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"},timeout=180)
        original173=b"".join(b.splitlines(keepends=True)[:173]);state_direct=raw(logs/"native-combined-observer.stderr");final_direct=finalizer["private_expected_stderr"].encode();group_direct=raw(proof/"grouped-expected.stderr")
        req(a==b"" and len(original173.splitlines())==173 and sha(original173)==a19.SOURCE_ORACLE_SHA and len(state_direct.splitlines())==895 and len(final_direct.splitlines())==211 and len(group_direct.splitlines())==210 and raw(logs/"native-grouped-observer.stderr")==group_direct and len(b.splitlines())==1498 and b==original173+state_direct+final_direct+group_direct+scalar_expected and b"PRIVATE_OVERLAP_GUARD_REFUSED" not in b,"different actual fresh independent scalar native union oracle")
        expected=proof/"source-probe-expected.stderr";prior.write(expected,b)
        # Actual new fixture fills different private source; one current explicit
        # compiler source emit is necessary for normal hosted reproducibility.
        # A retained-private assembly run would not perform these steps.
        run(logs,"build-current-compiler",[go,"build","-p=1","-buildvcs=false","-o",compiler,"."],repo,env,timeout=600)
        emit_stdout,emit_stderr=run(logs,"default-emit",[compiler,"translate","--source",source,"--package",".","--postprocess","none","--backend","typed-ir","--tests","omit","--append-profile","go1.26.3-linux-amd64-v1-heap","--out",generated],r,env,timeout=240)
        req(emit_stderr==b"" and 0<len(emit_stdout)<1024,"unexpected actual selected scalar source emitter streams")
        raw_before=binder.census(generated)
        observed_before,observation=scalar_observe.observe_emit(generated,before)
        req(observed_before==raw_before and observation["physical_go_counterparts"]==33 and observation["abi_review_required"]
            and observation["startup_semantics_qualified"] is False and observation["runtime_qualified"] is False
            and binder.census(source)==before and binder.census(generated)==raw_before and prior.tree(base)==base_before and raw(expected)==b,
            "actual fresh scalar source observation inverse")
        return {"selected_source":before,"generated":raw_before,"observation":observation,
                "source_files":34,"physical_go_counterparts":33,"native_source_probe_rows":1498,
                "native_prior_source_rows":173,"native_direct_state_rows":895,"native_direct_finalizer_rows":211,
                "native_direct_grouped_rows":210,"native_direct_scalar_rows":8,"native_scalar_sentinel_guard_rows":1,
                "actual_selected_native_union_equal":True,"actual_original_source_identity":True,
                "source_inverse":True,"actual_cli_status":0,"actual_cli_stdout":pin(emit_stdout),"actual_cli_stderr":pin(emit_stderr),
                "abi_review_required":True,"runtime_qualified":False}
    finally:
        req(binder.census(source)==before and prior.tree(base)==base_before and prior.tree(original)==original_before,"final fresh source/prior/original input inverse")
        if raw_before is not None:req(binder.census(generated)==raw_before,"final fresh generated input inverse")

def scalar_inputs(repo):
    d=repo/SCALAR_DIR
    return {"template":d/"template.json","native_observer":d/"native-observer.go","physical_checker":d/"physical-checker.py",
            "bridges":{"engine/page/qualification_scalar_meta_bridge.go":d/"meta-bridge.go",
                       "internal/rootpublication/qualification_scalar_root_bridge.go":d/"root-bridge.go"}}
def fresh_source(runtime,a19,old,prior,repo,r,go,env,proof,logs,selected,scalar_gate):
    d=repo/SCALAR_DIR
    scalar_graft=load(d/"source-graft.py",SCALAR_ASSETS["source-graft.py"],"fresh_original_scalar_graft")
    scalar_observe=load(d/"observe-emit.py",SCALAR_ASSETS["observe-emit.py"],"fresh_actual_scalar_source_observer")
    fresh=fresh_scalar_source(runtime,a19,old,prior,repo,r,go,env,proof,logs,selected,scalar_gate,scalar_graft,scalar_observe)
    source=r/"source";generated=r/"generated-default";assembled=r/"assembly-default";receipt=r/"assembly-default.json"
    expected=proof/"source-probe-expected.stderr";oracle=raw(expected)
    asm=load(d/"assemble-scalar.py",SCALAR_ASSETS["assemble-scalar.py"],"exact_fresh_scalar_assembly")
    actual=asm.assemble(repo,source,generated,assembled,receipt,fresh,scalar_gate,oracle)
    req(json.loads(raw(receipt))==actual and actual["runtime_qualified"] is False and actual["complete_inverse"] is True and actual["source"]==fresh["selected_source"]
        and actual["original_generated"]==fresh["generated"] and actual["assembled"]==scalar_observe.census(assembled)
        and scalar_observe.census(source)==actual["source"] and scalar_observe.census(generated)==actual["original_generated"]
        and len(actual["assembled"])==73 and actual["retained_generated_count"]==58 and raw(expected)==oracle,
        "actual fresh scalar source/assembly/oracle input inverse")
    aggregate=take(fresh,("source_files","physical_go_counterparts","native_source_probe_rows","native_prior_source_rows","native_direct_state_rows","native_direct_finalizer_rows","native_direct_grouped_rows","native_direct_scalar_rows","native_scalar_sentinel_guard_rows","actual_selected_native_union_equal","actual_original_source_identity","source_inverse","actual_cli_status"))
    aggregate.update({"generated_files":len(actual["original_generated"]),"assembled_files":len(actual["assembled"]),
                      "retained_generated_files":actual["retained_generated_count"],"complete_original_abi_bytes_rejoined":True,
                      "fresh_actual_source_input":True,"actual_finalizer_checkout_template_identity":True,
                      "actual_grouped_checkout_template_identity":True,"actual_scalar_checkout_template_identity":True})
    return assembled,actual,expected,aggregate,scalar_observe
def clean_scalar_native(gate,details):
    out=take(gate,("actual_two_physical_v1_slots","actual_meta_controls","actual_root_controls","actual_native_direct_cases","actual_known_meta_format","actual_known_root_format",
                   "actual_independent_complete_physical_fields_digests","actual_public_root_matches_highest_physical_v1","same_owned_physical_inverse","full_frozen_database_inverse"))
    out.update(take(details,("actual_original_source_identity","native_observer_status","actual_selected_external_inverse","original_source_inverse","frozen_database_inverse")))
    out["actual_selected_graph"]=take(details["actual_selected_graph"],("packages","modules","external_files"))
    return out

def take(obj,keys):
    out={}
    for k in keys:
        v=obj[k];req(type(v) in (int,bool),"nonaggregate field");out[k]=v
    return out
def numeric_counts(obj,maximum):
    req(type(obj) is dict and obj and all(type(k) is str and k.isascii() and k.isdigit() and str(int(k))==k and 0<=int(k)<=maximum and type(v) is int and v>=0 for k,v in obj.items()),"different safe numeric aggregate")
    return dict(obj)
def clean_native(n):
    public=take(n["native_public_bounded_oracle"],("actual_live","actual_empty_live","actual_distinct_leaf_pages","actual_inline_live","actual_pointer_live","actual_long_restart_boundaries","actual_long_root_separators","actual_native_root_search_observations","actual_native_two_modes_exact_reference","actual_root_rows","actual_tagged_query_keys","actual_tombstones","point_hits","point_misses","point_queries","writer_status","observer_status","actual_database_inverse","original_source_inverse"))
    state=take(n["native_original_state_oracle"],("actual_key_calls","actual_valid","actual_errors","actual_inits","actual_direct_alias","actual_scratch_alias","actual_scratch_growth","actual_adjacent_scratch_reuse","actual_owned_copy","base_geometry_inverse","frozen_database_inverse","original_source_inverse","direct_native_state_rows","observer_status"))
    f=n["native_original_finalizer_oracle"]
    finalizer=take(f,("actual_distinct_logical_pointers","actual_distinct_physical_records","actual_distinct_segment_files","actual_native_public_reference_equal","actual_original_typed_owned_finalizer_equal","actual_overlap_observed_not_safe_claim","actual_owned_dst_alias_controls","actual_real_logical_rows","direct_controls","direct_native_observation_not_public_internal_call_count","independent_frozen_physical_record_bytes","independent_frozen_database_full_inverse","fresh_actual_native_writer_public_direct_statuses_zero","native_grouped_decode_only","ordinary_nonnil_empty","typed_corrupt_and_template_sentinel","frozen_database_inverse","original_source_inverse","observer_status"))
    finalizer["actual_occurrence_counts"]=take(f["actual_occurrence_counts"],("leaf","value","compact","ordinary","grouped","ungrouped","empty"))
    g=n["native_original_grouped_parser_oracle"]
    grouped=take(g,("actual_real_bodies","actual_direct_controls","actual_native_rows","actual_typed_errors","actual_nonempty_alias_mutation_controls","actual_array_value_copy","actual_real_body_bytes","actual_all_fixed_offset_cells","actual_complete_native_typed_tuple_alias_equal","actual_input_inverse","fresh_readonly_physical_proof_rejoined","native_internal_public_method_instrumentation","observer_status","frozen_database_inverse","actual_selected_external_inverse","actual_original_checkout_template_identity","original_source_inverse"))
    grouped["actual_real_flags"]=numeric_counts(g["actual_real_flags"],255);grouped["actual_real_k"]=numeric_counts(g["actual_real_k"],256)
    return {"fresh_writer_runs":n["fresh_writer_runs"],"same_frozen_db":n["same_frozen_db"],"native_public_bounded_oracle":public,"native_original_state_oracle":state,"native_original_finalizer_oracle":finalizer,"native_original_grouped_parser_oracle":grouped}
def clean_runtime(rt):
    out=take(rt,("combined_preflight_before_constructor_and_init","same_ref_mismatch_before_init","actual_typed_combined_control_tests","actual_finalizer_host_unit_tests","actual_typed_scalar_fault_unit_tests","both_private_ledgers_equal","actual_locked_registry_count","registry_licenses_verified","vendor_exact_file_census_inverse","minlz_exact_source_inverse","actual_database_inverse"))
    out["prior_root_preflight"]=take(rt["prior_root_preflight"],("actual_test_roots","generated_node_construction_attempts_on_rejection","private_fixture_unchanged","typed_corrupt","typed_key_budget","valid_actual_builder20_preflight_rows"))
    profiles=[]
    for p in rt["profiles"]:
        req(p["layout"]=="default" and p["mode"] in ("debug","release") and p["source_probe_scope"]=="fresh_same_native_fixture_source_1498" and p["actual_open_refusals"]==["wal","store","root","manifest","lock"],"different actual bounded runtime aggregate")
        row=take(p,("status","actual_source_probe_rows_equal","linked_local_rust_files","go_in_build_or_runtime_path","actual_elf_no_go","actual_registry_packages"))
        row.update({"layout":p["layout"],"mode":p["mode"],"source_probe_scope":p["source_probe_scope"],"actual_open_refusals":p["actual_open_refusals"]})
        controls=p["actual_scalar_control_boundaries"];req([x["kind"] for x in controls]==["wal","store","root","manifest","lock"] and [x["actual_scalar_calls"] for x in controls]==[0,4,2,4,0],"different fixed actual scalar control boundaries")
        row["actual_scalar_control_boundaries"]=[{"kind":x["kind"],**take(x,("actual_scalar_calls","actual_meta_calls","actual_root_calls","derived_modified_manifest_copy_projection","new_native_execution","raw_private_ledger_not_published"))} for x in controls]
        fallback=p["actual_scalar_selection_fallback"]
        req(fallback=={"actual_original_scalar_calls":4,"actual_older_nil_calls":2,"actual_newer_nil_calls":1,"actual_newer_known_own_format_calls":1,"actual_older_slot_selected":True,"actual_canonical_sha_crc_valid":True,"complete_control_and_original_database_inverse":True,"full_reader_open_success_claimed":False,"new_native_execution":False,"raw_private_ledger_not_published":True},"different actual selection fallback control")
        row["actual_scalar_selection_fallback"]=take(fallback,("actual_original_scalar_calls","actual_older_nil_calls","actual_newer_nil_calls","actual_newer_known_own_format_calls","actual_older_slot_selected","actual_canonical_sha_crc_valid","complete_control_and_original_database_inverse","full_reader_open_success_claimed","new_native_execution","raw_private_ledger_not_published"))
        m=p["actual_long_reader"];mout=take(m,("actual_reader_rows_equal","actual_status","raw_private_ledger_not_published"))
        mout["root"]=take(m["root"],("actual_generated_root_construction_attempts","actual_generated_root_entry_calls","actual_generated_root_pointer_calls","actual_root_opens","actual_root_rows","all_rows_exact_native"))
        mout["root_search"]=take(m["root_search"],("actual_base_root_search_calls","actual_native_direct_root_search_observations","actual_root_search_calls","actual_root_search_pointer_calls","actual_tagged_root_search_calls","all_actual_generated_root_search_rows_equal_native"))
        mout["tagged"]=take(m["tagged"],("actual_get_routes","actual_has_routes","actual_tagged_queries","actual_total_routes","exact_independent_native_geometry_routes"))
        mout["leaf"]=take(m["leaf"],("combined_calls","direct_alias","meta_calls","nonzero_revisions","packed_calls","page_decodes","point_key_calls","revision_calls","search_at_end","search_calls","search_hits","search_misses"))
        mout["range"]=take(m["range"],("actual_combined_calls","actual_combined_direct","actual_combined_empty_direct","actual_combined_growth","actual_combined_init_attempts","actual_combined_reuse","actual_combined_scratch","actual_combined_states","actual_prior_generated_view_mutation_witnesses","exact_native_range_page_order"))
        fin=m["finalizer"];mout["finalizer"]=take(fin,("actual_original_finalizer_calls","actual_distinct_native_logical_pointers","ordered_actual_native_physical_payload_and_return_equality","raw_private_ledger_not_published","native_direct_observation_not_public_internal_call_count"))
        mout["finalizer"]["actual_role_class_counts"]=take(fin["actual_role_class_counts"],("leaf","value","compact","ordinary","grouped","ungrouped"))
        mout["finalizer"]["actual_context_counts"]=take(fin["actual_context_counts"],("point_get","point_has","scan"))
        group=m["grouped_parser"]; mout["grouped_parser"]=take(group,("actual_original_grouped_parser_calls","actual_distinct_native_logical_pointers","actual_one_to_one_grouped_parser_finalizer","actual_native_direct_parser_rows","ordered_actual_native_frame_array_payload_and_route_equality","native_direct_observation_not_public_internal_call_count","raw_private_ledger_not_published","input_inverse"))
        mout["grouped_parser"]["actual_role_counts"]=take(group["actual_role_counts"],("leaf","value"))
        mout["grouped_parser"]["actual_context_counts"]=take(group["actual_context_counts"],("point_get","point_has","scan"))
        mout["grouped_parser"]["actual_grouped_frame_flags"]=numeric_counts(group["actual_grouped_frame_flags"],255)
        mout["scalar_validators"]=take(m["scalar_validators"],("actual_original_scalar_calls","actual_meta_calls","actual_root_calls","actual_native_two_slot_typed_order_and_values_equal","actual_both_checksum_modes","actual_known_format_controls_measured_separately_in_source_probe","raw_private_ledger_not_published"))
        row["actual_long_reader"]=mout;profiles.append(row)
    req([x["mode"] for x in profiles]==["debug","release"],"different actual complete D/R profile aggregate")
    out["profiles"]=profiles
    return out
def clean_boundary(boundary):
    if not boundary:return {}
    v=boundary["first_runtime_boundary"];c=v["category"]
    categories=("no_runtime_diagnostic","UnsupportedProfile","Layout(Corrupt)","InvalidFormat","StoreMismatch","RecoveryRequired","Locked","Layout(KeyBudget)","Layout(UnsupportedLayout)","unclassified_runtime_refusal")
    req(c in categories,"different safe first boundary")
    if c=="UnsupportedProfile":
        req(set(v)=={"category","codec_id","nonzero_dictionary"} and type(v["codec_id"]) is int and 0<=v["codec_id"]<=255 and type(v["nonzero_dictionary"]) is bool,"different safe profile boundary")
    else:req(set(v)=={"category"},"different safe runtime boundary fields")
    return v

def main():
    global PHASE,BUDGET
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("repository","original-checkout","minlz-checkout","work","evidence"):p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);r=a.work;evidence=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and os.environ.get("GITHUB_ACTIONS")=="true" and os.environ.get("GITHUB_REPOSITORY")=="tree-db/rusty-gopher" and r.is_absolute() and evidence.is_absolute() and r.parent.resolve(strict=True)==r.parent==evidence.parent and repo not in r.parents and repo not in evidence.parents and r!=evidence and not r.exists() and not r.is_symlink() and not evidence.exists() and not evidence.is_symlink(),"hosted-only fresh owned private scope")
    req(str(r.parent)==os.environ.get("RUNNER_TEMP"),"different hosted owned temporary parent")
    os.umask(0o077);sys.dont_write_bytecode=True
    start=os.environ.get("RG_QUALIFICATION_START","")
    req(re.fullmatch("[0-9]{10}",start) is not None,"missing exact first workflow setup clock")
    budget_module=load(repo/DIR/"absolute-budget.py",ASSETS["absolute-budget.py"],"absolute_first_setup_deadline")
    BUDGET=budget_module.Budget(int(start));remaining=BUDGET.remaining
    checkout=current(repo);asset_before=roster(repo)
    runtime=load(repo/SCALAR_DIR/"fresh-runtime.py",RUNTIME_SHA,"reviewed_fresh_scalar_runtime")
    a19,old,prior=runtime.helpers(repo)
    prior.mkdir(r);prior.mkdir(evidence);logs=r/"private-logs";prior.mkdir(logs)
    result={"schema":"treedb-bounded-explicit-heap-generated-durable-scalar-runtime/v1","status":"FAIL","layout":"default","append_profile":"go1.26.3-linux-amd64-v1-heap","full_original_transpilation":False,"whole_original_iterator":False,"generated_grouped_decoder":False,"generated_scalar_validators_runtime_qualified":False,"private_raw_database_source_transcript_or_ledger_published":False}
    failed=False;fixture=None;vendor=None;minlz=None;crate=None;before=None;vendor_before=None;minlz_before=None;lock=None;readelf_pin=None;boundary={};source_observe=None;source_before=None;generated_before=None;oracle_before=None
    try:
        with BUDGET.install(prior,a19,r,logs):
            remaining();PHASE="fresh_authored_native_long_fixture"
            prior.exact_checkout(a.original_checkout.resolve(strict=True),prior.ORIGINAL,prior.ORIGINAL_TREE)
            prior.exact_checkout(a.minlz_checkout.resolve(strict=True),prior.MINLZ,prior.MINLZ_TREE)
            native=prior.load_native(repo);go,env=prior.go_pin_and_env(r);native_inputs=inputs(repo)
            proof,n=runtime.fresh_native(a19,old,prior,repo,a.original_checkout.resolve(strict=True),r,go,env,native,logs,native_inputs)
            fixture=native.census(proof/"database");result["native"]=clean_native(n)
            remaining();PHASE="actual_fresh_native_scalar_observer"
            identity=load(repo/SCALAR_DIR/"original-template-identity.py",SCALAR_ASSETS["original-template-identity.py"],"actual_original_scalar_source_identity")
            selected,scalar_gate,scalar_detail=fresh_native_scalar(old,prior,r,go,env,native,proof,logs,scalar_inputs(repo),identity)
            result["native"]["native_original_scalar_validators"]=clean_scalar_native(scalar_gate,scalar_detail)
            remaining();PHASE="fresh_actual_selected_scalar_source"
            crate,assembly,expected,source_aggregate,source_observe=fresh_source(runtime,a19,old,prior,repo,r,go,env,proof,logs,selected,scalar_gate)
            result["source"]=source_aggregate;before=prior.tree(crate);lock=raw(crate/"Cargo.lock")
            source_before=assembly["source"];generated_before=assembly["original_generated"];oracle_before=raw(expected)
            remaining();PHASE="authenticated_hosted_locked_dependency_acquisition"
            prior.extract_checkout(a.minlz_checkout.resolve(strict=True),prior.MINLZ,r/"minlz");minlz=r/"minlz";minlz_before=prior.tree(minlz)
            readelf=Path("/usr/bin/readelf").resolve(strict=True);readelf_pin={"path":str(readelf),"binary":prior.pin(raw(readelf))}
            saved=prior.PACKAGE;prior.PACKAGE=PACKAGE
            try:prepared=prior.rust_env(r,logs,crate,minlz)
            finally:prior.PACKAGE=saved
            vendor=prepared[2];vendor_before=prior.tree(vendor)
            remaining();PHASE="actual_default_only_go_free_fresh_reader"
            rt=runtime.run_integrated(a19,old,prior,repo,r,logs,proof,native,minlz,crate,assembly,expected,"fresh_same_native_fixture_source_1498",prepared,readelf_pin,native_inputs,boundary)
            result["runtime"]=clean_runtime(rt)
            PHASE="primary_input_inverse"
            req(current(repo)==checkout,"actual hosted compiler checkout inverse")
            with bounded_readonly_inverse():
                req(roster(repo)==asset_before and native.census(proof/"database")==fixture and prior.tree(crate)==before and prior.tree(vendor)==vendor_before and prior.tree(minlz)==minlz_before and raw(crate/"Cargo.lock")==lock and prior.pin(raw(readelf))==readelf_pin["binary"] and source_observe.census(r/"source")==source_before and source_observe.census(r/"generated-default")==generated_before and raw(expected)==oracle_before,"actual hosted full input inverse")
            remaining();PHASE="actual_default_only_go_free_fresh_reader"
            result["generated_scalar_validators_runtime_qualified"]=True
            result["status"]="PASS"
    except Exception:
        failed=True;result["status"]="FAIL"
        print("private qualification stopped at fixed phase: "+PHASE,flush=True)
        if boundary:
            try:result["first_runtime_boundary"]=clean_boundary(boundary)
            except Exception:result["first_runtime_boundary"]={"category":"unclassified_runtime_refusal"}
    finally:
        # Same absolute epoch, reserved only for inverse and owned cleanup.
        # The workflow hard limit remains 45 minutes; cleanup is not promised
        # following infrastructure termination or external cancellation.
        BUDGET.begin_inverse()
        try:
            remaining();req(current(repo)==checkout,"final protected compiler checkout inverse")
            with bounded_readonly_inverse():
                req(roster(repo)==asset_before,"final protected asset inverse")
                if fixture is not None:req(native.census(proof/"database")==fixture,"final frozen DB inverse")
                if before is not None:req(prior.tree(crate)==before and raw(crate/"Cargo.lock")==lock,"final assembled source/lock inverse")
                if source_before is not None:req(source_observe.census(r/"source")==source_before and source_observe.census(r/"generated-default")==generated_before and raw(expected)==oracle_before,"final original selected source/generated/oracle inverse")
                if vendor_before is not None:req(prior.tree(vendor)==vendor_before,"final vendor inverse")
                if minlz_before is not None:req(prior.tree(minlz)==minlz_before,"final MinLZ inverse")
                if readelf_pin is not None:req(prior.pin(raw(Path(readelf_pin["path"])))==readelf_pin["binary"],"final installed readelf inverse")
            remaining()
        except Exception:
            failed=True;result["status"]="FAIL";result["generated_scalar_validators_runtime_qualified"]=False;PHASE="final_input_inverse"
        result["phase"]=PHASE;result["compiler_head"]=checkout["head"];result["compiler_tree"]=checkout["tree"]
        prior.emit(evidence/"RESULT.json",result)  # Workflow publishes only after verified private cleanup.
    # A local PASS that crossed the reserve during RESULT emission must not
    # let qualification exit successfully. The workflow outcome gate rejects it.
    if result["status"]=="PASS":remaining()
    if failed:raise SystemExit(1)
if __name__=="__main__":main()
