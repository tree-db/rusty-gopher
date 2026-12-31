#!/usr/bin/env python3
"""Fresh one-writer native physical/public/direct and Go-free reader gate.
No CLI; a reviewed outer runner owns actual checkout, custody, bounded
dependencies and private output. Retained source probe and fresh database
are different evidence partitions; never give expected output to Rust.
"""
import hashlib,importlib.util,json,os,re,shutil,stat,sys,tomllib
from pathlib import Path
A19="scripts/verify/qualify-treedb-readonly-generated-combined-scan-runtime.py"
A19_SHA="2b1a325cb9e2ef6ebdd7954ba22079f16bf381f305aea319ce7f7b4289a1cc51"
PACKAGE="treedb-readonly-generated-durable-scalar"
SCALAR_LEDGER_SHA="e80d73958b6c65c4390a19ab55e45c7ed7f41102330eacd9317cf7bc5f90041f"
FINALIZER_HELPER_SHA="ed403cccdc49a7575040bc1512d94c0b62ebd15adfdd585a09bc51fc30c9c036"
NATIVE_MAIN_SHA="57d33801a3cc58cb4f8db8ea62d74ded4e5c0ab20c2a7f85c0ebf0b7d42363d7"
PHYSICAL_CHECKER_SHA="4ec8966c72045da3867cc9149308267c2ec33231e8e5606c37ef691d761f9fe9"
ORDERED_ORACLE_SHA="24c60744a66da8b1a0be0ade6704ff5d89f27081d71762420955deb3821349f9"
BUILDER="testdata/typed_ir/treedb_original_builder_valuemeta/native-fixtures.json"
BUILDER_SHA="5567d9f056aedbd9e73f2d2515514b670524748c1a31e5d60ffe88b891aed506"
OLD_DIR="testdata/typed_ir/treedb_readonly_generated_root_long"
A19_DIR="testdata/typed_ir/treedb_readonly_generated_combined_scan"
HEAP_FLAG="-gcflags=all=-d=variablemakethreshold=0"
def req(x,why):
    if not x:raise ValueError(why)
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical private evidence")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def checked(p,want):
    b=raw(p);req(sha(b)==want,"different exact reviewed input");return b
def load(p,want,name):
    checked(p,want);sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location(name,p);mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    checked(p,want);return mod
def helpers(repo):
    a19=load(repo/A19,A19_SHA,"qualified_combined_native_and_rust_runtime")
    old,prior=a19.prior_module(repo)
    for k,h in a19.INPUTS.items():prior.checked(repo,k,h)
    for k,h in old.INPUTS.items():prior.checked(repo,k,h)
    # Existing sanitizer emits only fixed internal step and selected E codes,
    # never diagnostic lines, private filled source, page/row data or digests.
    prior.run=lambda logs,label,argv,cwd,env,timeout=600,status=0:a19.safe_run(prior,logs,label,argv,cwd,env,timeout,status)
    return a19,old,prior
def native_finalizer(a19,old,prior,repo,r,go,env,native,proof,logs,inputs):
    original=r/"original";before=prior.tree(original);db=proof/"database";db_before=native.census(db)
    req(len(before)==5702 and env["GOPROXY"]=="off" and env["GOSUMDB"]=="off" and db_before==json.loads(prior.raw(proof/"database.before.json")),"different independently frozen actual original native scope")
    overlay={
      "readonly/qualification_long381_geometry.go":prior.checked(repo,OLD_DIR+"/native-geometry.go",old.INPUTS[OLD_DIR+"/native-geometry.go"]),
      "readonly/qualification_combined_capture.go":prior.checked(repo,A19_DIR+"/native-page-capture.txt",a19.INPUTS[A19_DIR+"/native-page-capture.txt"]),
      "readonly/qualification_finalizer_observer.go":checked(inputs["native_helper"],FINALIZER_HELPER_SHA),
      "cmd/qualification_finalizer_observer/main.go":checked(inputs["native_main"],NATIVE_MAIN_SHA)
    }
    builder=repo/BUILDER;prior.checked(repo,BUILDER,BUILDER_SHA)
    checker=inputs["physical_checker"];checked(checker,PHYSICAL_CHECKER_SHA)
    req(all(not (original/k).exists() for k in overlay),"different original native observation overlay")
    try:
        for k,b in overlay.items():prior.write(original/k,b)
        run=prior.run;target="./cmd/qualification_finalizer_observer";pkg="treedb.dev/cmd/qualification_finalizer_observer"
        run(logs,"finalizer-observer-list",[go,"list","-mod=readonly","-deps","-compiled","-json",target],original,env)
        graph=old.selection(prior,native,logs,"finalizer-observer",pkg)
        req(graph=={"packages":212,"modules":11,"external_files":388},"different exact native original dependency closure")
        run(logs,"finalizer-go-verify-before",[go,"mod","verify"],original,env)
        exe=r/"native-finalizer-observer"
        run(logs,"finalizer-observer-build",[go,"build","-p=1","-mod=readonly","-trimpath","-buildvcs=false",HEAP_FLAG,"-o",exe,target],original,env,timeout=600)
        nenv={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
        a,b=run(logs,"native-finalizer-observer",[exe,db,builder,proof/"finalizer.json"],proof,nenv,timeout=180)
        req(a==b==b"","unexpected original finalizer observer streams")
        gate,err=run(logs,"native-finalizer-independent-checker",[Path(sys.executable).resolve(strict=True),"-B",checker,repo/OLD_DIR/"native-checker.py",proof/"reference.json",proof/"native.json",builder,proof/"finalizer.json",db,proof/"database.before.json",logs/"one-native-long-writer.status",logs/"one-native-long-observer.status",logs/"native-finalizer-observer.status"],proof,nenv,timeout=120)
        checked_result=json.loads(gate)
        req(err==b"" and checked_result["proof_sha256"]==sha(raw(proof/"finalizer.json")) and checked_result["independent_frozen_database_full_inverse"] and checked_result["fresh_actual_native_writer_public_direct_statuses_zero"] and checked_result["actual_native_public_reference_equal"] and checked_result["actual_original_typed_owned_finalizer_equal"] and checked_result["actual_occurrence_counts"]["compact"]>0 and checked_result["actual_occurrence_counts"]["ordinary"]>0 and checked_result["genuine_compact_input_source"]=="real-native" and checked_result["direct_controls"]==17,"missing actual fresh finalizer physical/native gate")
        run(logs,"finalizer-go-verify-after",[go,"mod","verify"],original,env)
        req(prior.raw(logs/"finalizer-go-verify-before.stdout")==prior.raw(logs/"finalizer-go-verify-after.stdout") and native.census(db)==db_before and sha(raw(checker))==PHYSICAL_CHECKER_SHA,"original cache/db/checker inverse")
        result={k:v for k,v in checked_result.items() if k!="proof_sha256"}
        result.update({"observer_status":0,"source_files":len(before),"actual_selected_graph":graph,"frozen_database_inverse":True,"native_grouped_decode_only":True})
    finally:
        for k,b in overlay.items():
            path=original/k
            if path.exists():req(prior.raw(path)==b,"changed native overlay");path.unlink()
        d=original/"cmd/qualification_finalizer_observer"
        if d.is_dir():d.rmdir()
        req(prior.tree(original)==before and native.census(db)==db_before,"original source/DB inverse")
    result["original_source_inverse"]=True
    return result
def native_grouped(a19,old,prior,repo,r,go,env,native,proof,logs,inputs):
    original=r/"original";before=prior.tree(original);db=proof/"database";db_before=native.census(db)
    req(len(before)==5702 and env["GOPROXY"]=="off" and env["GOSUMDB"]=="off" and db_before==json.loads(prior.raw(proof/"database.before.json")),"different independently frozen original native grouped scope")
    checker=inputs["grouped_checker"];checker_bytes=checked(checker,"3949e3a97bedc9207d947beb11235a64053404200df4a4fd1ec15098cd1e33b2")
    overlay={
      "internal/valuelog/qualification_grouped_bridge.go":checked(inputs["grouped_bridge"],"bda477226f3b8e0d6183beea33698bef1f9aa2ac4632554759b79d823faffe54"),
      "cmd/qualification_grouped_observer/shared_probe.go":checked(inputs["grouped_shared"],"7e9d25abf72876ae439889127542760b642048dbf438dd570faeac82ee3bc2d5"),
      "cmd/qualification_grouped_observer/main.go":checked(inputs["grouped_main"],"0f2bbfcc3b5eaea744cd40d08c9880e5049d2363970d34fdd71faa710246f6cd")
    }
    identity=load(inputs["grouped_identity"],"a40496ffb861f11878e9a528cc65530404f62a5e800be753d9aa85dc701aeca6","exact_original_grouped_identity")
    identity_gate=identity.verify(original,inputs["grouped_template"])
    req(identity_gate["actual_selected_source_byte_identity"] and identity_gate["input_inverse"] and all(not (original/k).exists() and not (original/k).is_symlink() for k in overlay),"different actual original template identity/observation overlay")
    real=proof/"grouped-real.json";cases=proof/"grouped-cases.json";expected=proof/"grouped-expected.stderr"
    nenv={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
    py=Path(sys.executable).resolve(strict=True);run=prior.run
    phys=(proof/"finalizer.json",logs/"native-finalizer-independent-checker.stdout",logs/"native-finalizer-observer.status")
    snapshot=tuple(raw(p) for p in phys)
    out,err=run(logs,"native-grouped-prepare-inputs",[py,"-B",checker,"prepare",*phys,real],proof,nenv,timeout=60)
    req(err==b"" and json.loads(out)["actual_real_bodies"]==194 and tuple(raw(p) for p in phys)==snapshot,"different actual fresh independently physical grouped input-only roster")
    try:
        for k,b in overlay.items():prior.write(original/k,b)
        target="./cmd/qualification_grouped_observer";pkg="treedb.dev/cmd/qualification_grouped_observer"
        run(logs,"grouped-observer-list",[go,"list","-mod=readonly","-deps","-compiled","-json",target],original,env,timeout=120)
        graph=old.selection(prior,native,logs,"grouped-observer",pkg)
        req(graph=={"packages":209,"modules":11,"external_files":388},"different actual original grouped dependency graph")
        verified,_=run(logs,"grouped-go-verify-before",[go,"mod","verify"],original,env,timeout=120)
        req(verified==b"all modules verified\n","different actual modules verify")
        exe=r/"native-grouped-observer"
        run(logs,"grouped-observer-build",[go,"build","-p=1","-mod=readonly","-trimpath","-buildvcs=false","-o",exe,target],original,env,timeout=600)
        run(logs,"native-grouped-observer",[exe,real,cases],proof,nenv,timeout=180)
        gate,err=run(logs,"native-grouped-independent-checker",[py,"-B",checker,"verify",*phys,real,cases,logs/"native-grouped-observer.stderr",logs/"native-grouped-observer.status",logs/"native-grouped-observer.stdout",expected],proof,nenv,timeout=120)
        actual=json.loads(gate)
        req(err==b"" and actual["actual_complete_native_typed_tuple_alias_equal"] and actual["actual_input_inverse"] and actual["fresh_readonly_physical_proof_rejoined"] and actual["actual_native_rows"]==210 and actual["actual_real_bodies"]==194 and actual["actual_direct_controls"]==15 and actual["actual_typed_errors"]==9 and actual["actual_all_fixed_offset_cells"]==256 and actual["actual_array_value_copy"] and raw(expected)==raw(logs/"native-grouped-observer.stderr"),"different actual original grouped parser native direct comparator")
        verify_after,_=run(logs,"grouped-go-verify-after",[go,"mod","verify"],original,env,timeout=120)
        req(verified==verify_after,"original grouped selected cache inverse")
        run(logs,"grouped-observer-after-list",[go,"list","-mod=readonly","-deps","-compiled","-json",target],original,env,timeout=120)
        graph_after=old.selection(prior,native,logs,"grouped-observer-after",pkg)
        oldsel=json.loads(raw(logs/"grouped-observer.selection.json"));newsel=json.loads(raw(logs/"grouped-observer-after.selection.json"))
        req(graph_after==graph and all(oldsel[k]==newsel[k] for k in ("packages","modules","files")) and native.census(db)==db_before and tuple(raw(p) for p in phys)==snapshot and raw(checker)==checker_bytes,"actual native grouped selection/DB/direct input inverse")
        result={k:v for k,v in actual.items() if k not in ("raw_cases_sha256","actual_stderr_sha256","actual_stderr_bytes")}
        result.update({"observer_status":0,"actual_selected_graph":graph,"frozen_database_inverse":True,"actual_selected_external_inverse":True,"actual_original_checkout_template_identity":True})
    finally:
        for k,b in overlay.items():
            path=original/k
            if path.exists():req(prior.raw(path)==b,"changed native grouped overlay");path.unlink()
        d=original/"cmd/qualification_grouped_observer"
        if d.is_dir():d.rmdir()
        req(prior.tree(original)==before and native.census(db)==db_before and tuple(raw(p) for p in phys)==snapshot and raw(checker)==checker_bytes,"actual native source/database/physical proof inverse")
    result["original_source_inverse"]=True
    return result

def fresh_native(a19,old,prior,repo,checkout,r,go,env,native,logs,inputs):
    # Exactly one fresh original writer and one public original observer;
    # separate direct original combined-state and finalizer observations on
    # that very same frozen physical DB, with their independent checkers.
    proof,public=old.native_long(prior,repo,checkout,r,go,env,native,logs)
    before=native.census(proof/"database")
    state=a19.native_state(old,prior,repo,r,go,env,native,proof,logs)
    finalizer=native_finalizer(a19,old,prior,repo,r,go,env,native,proof,logs,inputs)
    grouped=native_grouped(a19,old,prior,repo,r,go,env,native,proof,logs,inputs)
    req(public["writer_status"]==public["observer_status"]==state["observer_status"]==finalizer["observer_status"]==grouped["observer_status"]==0 and native.census(proof/"database")==before and public["actual_native_two_modes_exact_reference"] and public["actual_database_inverse"] and state["frozen_database_inverse"] and finalizer["frozen_database_inverse"] and grouped["frozen_database_inverse"],"one actual common fresh writer/DB/public/direct gate")
    return proof,{"native_public_bounded_oracle":public,"native_original_state_oracle":state,"native_original_finalizer_oracle":finalizer,"native_original_grouped_parser_oracle":grouped,"fresh_writer_runs":1,"same_frozen_db":True}
def controls(a19,old,prior,r,logs,db,exe,env,tag,proof,scalar,physical_checker):
    # Existing five ordinary Open refusal controls plus separate private
    # finalizer attempt ledger each. No reuse or raw diagnostics.
    original=prior.run;scalar_controls=[]
    def wrapped(logs_,label,argv,cwd,env_,timeout=600,status=0):
        req(label.startswith(tag+"-control-") and "RG_FINALIZER_LEDGER" not in env_ and "RG_GROUPED_PARSER_LEDGER" not in env_ and "RG_SCALAR_VALIDATOR_LEDGER" not in env_ and len(argv)==4 and argv[0]==exe and argv[1]=="--expect-open-error" and argv[3] in ("wal","store","root","manifest","lock"),"different bounded control invocation")
        path=logs_/(label+".finalizer-ledger");grouped=logs_/(label+".grouped-ledger");scalar_path=logs_/(label+".scalar-ledger")
        a,b=original(logs_,label,argv,cwd,dict(env_,RG_FINALIZER_LEDGER=str(path),RG_GROUPED_PARSER_LEDGER=str(grouped),RG_SCALAR_VALIDATOR_LEDGER=str(scalar_path)),timeout,status)
        req(prior.raw(path)==b"RG_GENERATED_FINALIZER_V1\t0\n" and prior.raw(grouped)==b"RG_GENERATED_GROUPED_PARSER_V1\t0\n","actual original finalizer attempted on rejected Open")
        scalar_controls.append(scalar.controls(physical_checker,proof,logs,Path(argv[2]),argv[3],scalar_path))
        return a,b
    prior.run=wrapped
    try:
        result=a19.controls(old,prior,r,logs,db,exe,env,tag)
        req(result==["wal","store","root","manifest","lock"] and [x["kind"] for x in scalar_controls]==result,"different actual scalar control roster")
        return result,scalar_controls
    finally:prior.run=original
def registry_check(prior,crate,minlz,prepared):
    # The outer establishes authenticated acquisition custody separately
    # (established hosted prelocked cargo vendor, or an already complete
    # independently authenticated existing local vendor). This only rechecks
    # the exact immutable lock/tool/vendor before offline builds; no fetch.
    cargo,base,vendor,registry,licenses,lock=prepared
    req(raw(crate/"Cargo.lock")==lock and base["CARGO_NET_OFFLINE"]=="true" and base["RUSTUP_TOOLCHAIN"]=="1.93.1" and set(base)=={"PATH","HOME","TMPDIR","LC_ALL","TZ","CARGO_HOME","RUSTC","CARGO_INCREMENTAL","CARGO_TERM_COLOR","RUSTUP_TOOLCHAIN","CARGO_NET_OFFLINE"},"different exact offline locked environment")
    for d in (crate,*crate.parents):
        for name in ("config","config.toml"):
            p=d/".cargo"/name
            req(not p.exists() and not p.is_symlink(),"unexpected crate/ancestor Cargo config")
        req(not (d/".cargo").is_symlink(),"unexpected crate/ancestor Cargo config symlink")
    req(all(p.is_absolute() and p.resolve(strict=True)==p and p.is_dir() for p in (crate,vendor,minlz,Path(base["CARGO_HOME"]),Path(base["HOME"]),Path(base["TMPDIR"]))),"different canonical private Rust input roots")
    rust=Path(base["RUSTC"]).resolve(strict=True);cargo=cargo.resolve(strict=True)
    for p,want in ((rust,prior.RUST_PIN),(cargo,prior.CARGO_PIN)):
        b=raw(p);req((len(b),sha(b))==want,"different pinned Rust tool bytes")
    req(shutil.which("go",path=base["PATH"]) is None and Path(base["HOME"]).is_dir() and Path(base["TMPDIR"]).is_dir() and raw(Path(base["CARGO_HOME"])/"config.toml")==('[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n').encode(),"different exact Go-free offline Cargo source ownership")
    pkgs=tomllib.loads(lock.decode())["package"]
    local=[];wanted={}
    for p in pkgs:
        if "source" not in p:local.append((p["name"],p["version"]));continue
        k=p["name"]+"-"+p["version"]
        req(k not in wanted and p["source"]=="registry+https://github.com/rust-lang/crates.io-index" and re.fullmatch("[0-9a-f]{64}",p["checksum"]),"different exact locked registry package")
        wanted[k]=p["checksum"]
    req(wanted==registry and len(wanted)==31 and sorted(local)==[("minio-minlz","1.3.0"),(PACKAGE,"0.1.0")] and {p.name for p in vendor.iterdir()}==set(wanted),"different exact authenticated registry/local roster")
    for k,digest in wanted.items():
        d=vendor/k;files=prior.tree(d);receipt=json.loads(raw(d/".cargo-checksum.json"))
        req(receipt["package"]==digest and set(files)==set(receipt["files"])|{".cargo-checksum.json"} and all(files[name]["sha256"]==v for name,v in receipt["files"].items()),"different exact locked vendor file closure")
        manifest=tomllib.loads(raw(d/"Cargo.toml").decode())["package"]
        req(manifest["name"]+"-"+manifest["version"]==k and manifest.get("license")==licenses[k] and licenses[k],"different actual registry identity/license")
    return cargo,base,vendor,registry,licenses,lock
def exact_unit(prior,r,logs,cargo,crate,env,label,name):
    a,_=prior.run(logs,label,[cargo,"test","--offline","--locked","--bin",PACKAGE,name,"--","--exact"],crate,env,timeout=1200)
    req(("test "+name+" ... ok").encode() in a and re.search(rb"test result: ok\. 1 passed; 0 failed; 0 ignored;",a),"missing exact neutral finalizer/control unit pass")
def elf_no_go(prior,r,logs,tag,exe,env,readelf_pin):
    # Trusted installed readelf is pinned by the reviewed outer before any
    # build, and checked again here and at the final inverse. A local host
    # with an already known binary must match its authenticated exact pin.
    tool=Path(readelf_pin["path"])
    req(tool==Path("/usr/bin/readelf").resolve(strict=True) and tool.is_absolute() and tool.resolve(strict=True)==tool and prior.pin(raw(tool))==readelf_pin["binary"],"different exact pinned readelf")
    out,_=prior.run(logs,tag+"-elf",[tool,"-W","-h","-d","-S","-s",exe],r,env,timeout=30)
    req(b"ELF64" in out and b"Advanced Micro Devices X86-64" in out,"different actual ELF")
    needed=re.findall(rb"\(NEEDED\)[^\n]*\[([^\]\n]+)\]",out)
    allowed={b"libgcc_s.so.1",b"libc.so.6",b"ld-linux-x86-64.so.2",b"libm.so.6",b"libpthread.so.0",b"libdl.so.2",b"librt.so.1"}
    req(needed and len(needed)==len(set(needed))==out.count(b"(NEEDED)") and set(needed)<=allowed and b"libc.so.6" in needed and not re.search(rb"\.go\.buildinfo|\.gopclntab|\.gosymtab|\.note\.go\.buildid|runtime\.main|runtime\.morestack|runtime\.newproc|_cgo_|libgccgo|libgo\.so",out),"different platform-only actual ELF/no-Go marker roster")
    req(prior.pin(raw(tool))==readelf_pin["binary"],"actual readelf inverse")
    return True

def run_integrated(a19,old,prior,repo,r,logs,proof,native,minlz,crate,assembly_receipt,source_probe_oracle,source_probe_scope,prepared,readelf_pin,inputs,result):
    # Inputs must be independently authenticated actual assembly and source
    # oracle; the outer supplies exact current retained historical source
    # probe or genuinely freshly emitted source with its own independent
    # actual fresh comparator. Fresh reader always uses current one-writer DB.
    actual=assembly_receipt;before=prior.tree(crate);db=proof/"database";db_before=native.census(db)
    req(actual["schema"]=="M_DURABLE_SCALAR_PRIVATE_ASSEMBLY_ONLY_V1" and actual["runtime_qualified"] is False and actual["retained_generated_count"]==58 and actual["complete_inverse"] is True and actual["native_source_probe_rows"]==1498 and actual["native_scalar_direct_cases"]==8 and {k:{"bytes":v["bytes"],"sha256":v["sha256"]} for k,v in actual["assembled"].items()}==before and len(before)==73 and db_before==json.loads(prior.raw(proof/"database.before.json")),"different actual assembled source or fresh frozen DB")
    req(source_probe_scope=="fresh_same_native_fixture_source_1498","different honest source probe scope")
    expected=raw(source_probe_oracle);req(len(expected.splitlines())==1498,"different actual selected source native comparator rows")
    oracle=load(inputs["ordered_oracle"],ORDERED_ORACLE_SHA,"independent_ordered_native_finalizer_gate")
    scalar=load(inputs["scalar_checker"],SCALAR_LEDGER_SHA,"independent_ordered_scalar_ledger_gate")
    physical_checker=inputs["scalar_physical_checker"]
    # Independently snapshot the exact custodial inputs before the first
    # Rust build and retain inverse checks even when a later gate refuses.
    vendor=prepared[2];lock=prepared[5];vend_before=prior.tree(vendor);min_before=prior.tree(minlz)
    saved=(prior.PACKAGE,old.PACKAGE,a19.PACKAGE);prior.PACKAGE=old.PACKAGE=a19.PACKAGE=PACKAGE
    try:
        cargo,base,vendor,registry,licenses,lock=registry_check(prior,crate,minlz,prepared)
        req(prior.tree(vendor)==vend_before and prior.tree(minlz)==min_before,"different actual prepared custody before build")
        target=r/"target-default";req(target.is_absolute() and target.parent.resolve(strict=True)==target.parent and not target.exists() and not target.is_symlink(),"nonfresh private Cargo target");env=dict(base,CARGO_TARGET_DIR=str(target),CARGO_NET_OFFLINE="true")
        count=prior.offline_metadata(logs,cargo,crate,env,minlz,vendor,registry,licenses,"default")
        empty=r/"empty-runtime-path";prior.mkdir(empty)
        run_base={"PATH":str(empty),"HOME":base["HOME"],"TMPDIR":base["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
        req(shutil.which("go",path=env["PATH"]) is None and shutil.which("go",path=run_base["PATH"]) is None,"unexpected Go in build/runtime path")
        preflight=old.root_preflight_test(prior,repo,r,logs,cargo,crate,env)
        exact_unit(prior,r,logs,cargo,crate,env,"default-combined-preflight-test","leaf_read::stored_leaf_tests::combined_preflight_refuses_before_any_original_state_attempt")
        exact_unit(prior,r,logs,cargo,crate,env,"default-combined-same-ref-test","leaf_read::stored_leaf_tests::same_ref_mismatch_refuses_before_original_init")
        unit_names=["ieee_known_and_split_identity","actual_flag_layout_all_grouped_subindices_and_hint","grouped_original_offsets_trailer_hints_and_no_silent_fallback","grouped_original_parser_preserves_readonly_resource_precedence","actual_host_checksum_flag_hint_and_subindex_error_classes","checkpoint_frontier_owned_read","source_compact_reconstitution_template_and_empty_owned_result"]
        for i,name in enumerate(unit_names):exact_unit(prior,r,logs,cargo,crate,env,f"default-finalizer-unit-{i}","vlog_read::grouped_read_tests::"+name)
        exact_unit(prior,r,logs,cargo,crate,env,"default-scalar-typed-fault-unit","generated_scalar_validators::tests::actual_typed_scalar_fault_boundary")
        profiles=[];first=None
        for mode in ("debug","release"):
            tag="default-"+mode;flags=["--release"] if mode=="release" else []
            a,_=prior.run(logs,tag+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env,timeout=1200)
            exe=target/mode/PACKAGE;src=crate/"src";msgs=[json.loads(line) for line in a.splitlines()]
            bins=[x for x in msgs if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
            req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml") and bins[0]["target"]["src_path"]==str(src/"main.rs") and bins[0]["target"]["kind"]==["bin"] and bins[0]["target"]["crate_types"]==["bin"] and bins[0]["target"]["name"]==PACKAGE and bins[0]["fresh"] is False and bins[0]["profile"]["debug_assertions"] is (mode=="debug") and bins[0]["profile"]["opt_level"]==("3" if mode=="release" else "0") and any(x.get("reason")=="build-finished" and x.get("success") is True for x in msgs),"different actual Cargo executable/mode")
            dep=prior.raw(exe.with_suffix(".d"));prior.write(logs/(tag+".d"),dep)
            rules=[line for line in dep.decode().splitlines() if line.startswith(str(exe)+": ")]
            req(len(rules)==1 and Path(rules[0].split(": ",1)[0]).resolve(strict=True)==exe.resolve(strict=True),"missing exact executable dep-info target")
            tokens=rules[0].split(": ",1)[1].split()
            req(tokens and len(tokens)==len(set(tokens)),"duplicate actual executable dep-info token")
            linked=set(tokens);wanted={str(crate/k) for k in before if k.startswith("src/") and k.endswith(".rs")}
            req(len(wanted)==65 and {x for x in linked if x.startswith(str(crate)+"/")}==wanted and not any(x.endswith(".go") for x in linked),"different actual full local Rust linkage")
            for x in linked:
                physical=Path(x)
                req(physical.is_absolute() and physical.as_posix()==x and physical.resolve(strict=True)==physical and stat.S_ISREG(physical.lstat().st_mode),"noncanonical actual dep-info source path")
                # Any nonlocal source must be in the exact authenticated
                # vendor/MinLZ input or an actual own generated build output.
                if x not in wanted:
                    scoped_output=target/mode/"build"
                    req(vendor in physical.parents or minlz in physical.parents or scoped_output in physical.parents,"unexpected external dep-info source ownership")
            req(elf_no_go(prior,r,logs,tag,exe,run_base,readelf_pin),"actual no-Go ELF")
            ps,pe=prior.run(logs,tag+"-source-probe",[exe,"--qualify-original-source-probe"],r,run_base,timeout=180)
            req(ps==b"" and pe==expected,"different exact actual selected original source probe")
            rootledger=logs/(tag+".root-ledger");leafledger=logs/(tag+".leaf-ledger");routeledger=logs/(tag+".route-ledger");rootsearchledger=logs/(tag+".root-search-ledger");scanledger=logs/(tag+".combined-ledger");finalledger=logs/(tag+".finalizer-ledger");groupedledger=logs/(tag+".grouped-ledger");scalarledger=logs/(tag+".scalar-ledger")
            # Only DB and key-only query/tag rosters enter Rust; expected
            # public values, physical proof and expected ledger never do.
            try:
                prior.run(logs,tag+"-reader",[exe,db,proof/"queries.hex",proof/"tagged-queries.tsv"],r,dict(run_base,RG_ROOT_LEDGER=str(rootledger),RG_KEYFLAGS_LEDGER=str(leafledger),RG_ROOT_ROUTE_LEDGER=str(routeledger),RG_ROOT_SEARCH_LEDGER=str(rootsearchledger),RG_COMBINED_SCAN_LEDGER=str(scanledger),RG_FINALIZER_LEDGER=str(finalledger),RG_GROUPED_PARSER_LEDGER=str(groupedledger),RG_SCALAR_VALIDATOR_LEDGER=str(scalarledger)),timeout=180)
            except Exception:
                result["first_runtime_boundary"]=old.safe_runtime_refusal(prior,logs,tag+"-reader");raise
            raw_result,_=prior.run(logs,tag+"-independent-oracle",[Path(sys.executable).resolve(strict=True),"-B",repo/A19_DIR/"reader-oracle.py",repo,proof/"native.json",logs/"native-long-independent-checker.stdout",proof/"combined.json",logs/"native-combined-independent-checker.stdout",proof/"queries.hex",proof/"expected.stderr",proof/"tagged-queries.tsv",logs/(tag+"-reader.stdout"),logs/(tag+"-reader.stderr"),logs/(tag+"-reader.status"),rootledger,leafledger,routeledger,rootsearchledger,scanledger],r,run_base,timeout=120)
            measure=json.loads(raw_result)
            final,grouped=oracle.check(inputs["grouped_checker"],inputs["ordered_finalizer_callback"],proof/"native.json",logs/"native-long-independent-checker.stdout",proof/"finalizer.json",logs/"native-finalizer-independent-checker.stdout",logs/"native-finalizer-observer.status",proof/"grouped-real.json",proof/"grouped-cases.json",logs/"native-grouped-observer.stderr",logs/"native-grouped-observer.stdout",logs/"native-grouped-observer.status",proof/"grouped-expected.stderr",logs/"native-grouped-independent-checker.stdout",logs/"native-grouped-independent-checker.status",finalledger,groupedledger,measure)
            req(final["ordered_actual_native_physical_payload_and_return_equality"] and final["actual_role_class_counts"]["compact"]>0 and final["actual_role_class_counts"]["ordinary"]>0 and final["raw_private_ledger_not_published"],"missing actual finalizer integrated reader gate")
            req(grouped["ordered_actual_native_frame_array_payload_and_route_equality"] and grouped["actual_one_to_one_grouped_parser_finalizer"] and grouped["raw_private_ledger_not_published"] and grouped["actual_original_grouped_parser_calls"]==final["actual_original_finalizer_calls"],"missing actual original grouped parser ordered physical replay")
            measure["finalizer"]=final;measure["grouped_parser"]=grouped
            measure["scalar_validators"]=scalar.positive(physical_checker,proof,logs,scalarledger)
            both=tuple(prior.raw(p) for p in (rootledger,leafledger,routeledger,rootsearchledger,scanledger,finalledger,groupedledger,scalarledger))
            if first is None:first=both
            else:req(both==first,"different actual private root/leaf/scan/finalizer ledgers across modes")
            refusal,scalar_controls=controls(a19,old,prior,r,logs,db,exe,run_base,tag,proof,scalar,physical_checker)
            # Exact private control on one pristine copy per mode, generated
            # own-format failure and actual older candidate selection. No
            # expected fields/row outputs enter the executable.
            fallback_db=r/(tag+"-scalar-selection-fallback")
            scalar.prepare_fallback(physical_checker,proof,logs,fallback_db)
            fb=tag+"-scalar-selection-fallback";fbledger=logs/(fb+".scalar-ledger")
            prior.run(logs,fb,[exe,"--qualify-scalar-fallback",fallback_db],r,dict(run_base,RG_SCALAR_VALIDATOR_LEDGER=str(fbledger)),timeout=90)
            fallback=scalar.check_fallback(physical_checker,proof,logs,fallback_db,fbledger,logs/(fb+".stdout"),logs/(fb+".stderr"),logs/(fb+".status"))
            req(prior.tree(crate)==before and prior.tree(vendor)==vend_before and prior.tree(minlz)==min_before and raw(crate/"Cargo.lock")==lock and native.census(db)==db_before and raw(source_probe_oracle)==expected,"actual source/lock/vendor/MinLZ/frozen DB/oracle inverse")
            profiles.append({"layout":"default","mode":mode,"status":0,"actual_source_probe_rows_equal":len(pe.splitlines()),"source_probe_scope":source_probe_scope,"linked_local_rust_files":len(wanted),"go_in_build_or_runtime_path":False,"actual_elf_no_go":True,"actual_registry_packages":count,"actual_open_refusals":refusal,"actual_scalar_control_boundaries":scalar_controls,"actual_scalar_selection_fallback":fallback,"actual_long_reader":measure})
        return {"profiles":profiles,"prior_root_preflight":preflight,"combined_preflight_before_constructor_and_init":True,"same_ref_mismatch_before_init":True,"actual_typed_combined_control_tests":2,"actual_finalizer_host_unit_tests":len(unit_names),"actual_typed_scalar_fault_unit_tests":1,"both_private_ledgers_equal":True,"actual_locked_registry_count":len(registry),"registry_licenses_verified":True,"vendor_exact_file_census_inverse":True,"minlz_exact_source_inverse":True,"actual_database_inverse":True}
    finally:
        prior.PACKAGE,old.PACKAGE,a19.PACKAGE=saved
        req(prior.tree(crate)==before and prior.tree(vendor)==vend_before and prior.tree(minlz)==min_before and raw(crate/"Cargo.lock")==lock and prior.pin(raw(Path(readelf_pin["path"])))==readelf_pin["binary"] and native.census(db)==db_before and raw(source_probe_oracle)==expected,"actual crate/vendor/MinLZ/readelf/lock/frozen DB/source oracle inverse after runtime")
