#!/usr/bin/env python3
"""Selected V1 root membership composition using exact prior closure proof.
New Rust reads actual frozen index and stored children, scans these leaf/value
bytes in both orders and checksum modes. No old native/compiler replay;
the V1 closure authority is specific to authenticated retained frozen bytes.
"""
import argparse, ast, hashlib, io, json, os, shutil, stat, subprocess, sys, types, zipfile, zlib
from pathlib import Path

PRIOR_DRIVER_SHA="15c2d46498c62d14f3d488bea235c8307d23ba9c601d9b3d7b2fd594609405e0"
VLOG_ZIP=(219607,"63621216c3124c04dc7be236c19da230637e836d4bb4dd1af83790075ceb8334")
VLOG_OUTPUT=(677720,"2f20e2a0353779710df7dfd890e0194ef31f953f01f9077719551495008187be")
REFERENCE=(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")
LEAF_HEADERS={
 0:(0,0xf044,160,0x2deab519),
 3590:(0,0xf044,160,0x7b1bf428),
 6668:(0,0xf044,159,0x56970588),
 9727:(0,0xf044,118,0xc047c327)}
NEW_SOURCES={
 "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs":"aab45b27bb64b904ce8ba6befccfdb2480b983d244d6bb23141a14113152bee1",
 "testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs":"9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120",
 "testdata/typed_ir/treedb_readonly_stored_leaf_read/main.rs":"a81180f83e1512a23a7c7d385150cf583d2f77df681ee575002ee2fa34929f15"}
ROOT_PROOF=(4246016,"10756905cd4ec5cde83dcf5a8c8b2f1229e638c1509e06aa6ab9b76a19f1a426")
WRITER_ZIP=(23347868,"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
V1_NATIVE_ARCHIVE_SHA="bcee5426c7f7378cdbd734d87335b836498ef26449525c759f7cf484771c3b30"
PRIOR_LEAF=(251018,"3c68bc7f11cdc8ff223944ad5be00d19348821cd2efa85a0a057949d2821c2f2")
INDEX=(262144,"d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931")
V1_STDERR=(2548,"6c4a49eaa98ca46bd023f7846d8cf5979bd58ab3fbd8c4ad1b9043d0cd238c4d")
ROOT_SOURCES={
 "testdata/typed_ir/treedb_readonly_selected_root/root_read.rs":"4ffb9656b0ecbdffdb3a00faae8fafa3bad18af5ed38751c0b7287272e9096f7",
 "testdata/typed_ir/treedb_readonly_selected_root/main.rs":"09757d47faa3d9338159cc6e5923fd954421ede2e63a6f26bc60935560933215"}
PHASE="initial";PROOF=None;nd=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(v):return hashlib.sha256(v).hexdigest()
def pin(v):return {"bytes":len(v),"sha256":sha(v)}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),
        "different physical input "+str(p));return p.read_bytes()
def helper(path):
    source=raw(path);req(sha(source)==PRIOR_DRIVER_SHA,"different exact prior composed custody helper")
    module=types.ModuleType("retained_vlog_custody_only");module.__file__=str(path)
    exec(compile(source,str(path),"exec"),module.__dict__)
    return module

def retained_reference(a,proof):
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.codec_artifact,nd.CODEC_ZIP))) as z:
        rows=nd.archive_rows(z,1028)
        ref=nd.member(z,rows,"retained/expected-reference.tsv",REFERENCE)
    nd.write(proof/"retained-writer-reference.tsv",ref)
    lines=ref.splitlines();req(len(lines)==598 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597",
        "different exact independent writer reference")
    expected={}
    for line in lines[1:]:
        k,v,nil=line.split(b"\t");key=bytes.fromhex(k.decode());value=bytes.fromhex(v.decode())
        req(nil==b"0" and key not in expected,"different prior reference nil/key roster");expected[key]=value
    req(len(expected)==597 and list(expected)==sorted(expected),"different actual writer reference keys")
    return expected

def prior_closure(a,proof,root,repo):
    prior_v1=raw(repo/"scripts/verify/verify-treedb-retained-manifest-native-proof.py")
    req(sha(prior_v1)=="50893426d94bcc0d6bfb5c9d8c648f52eadc5e946c717a8e8f1c33959825f7e7",
        "different exact prior V1 authenticated FROZEN pins source")
    node=[x.value for x in ast.parse(prior_v1).body if isinstance(x,ast.Assign)
        and any(isinstance(t,ast.Name) and t.id=="FROZEN" for t in x.targets)]
    req(len(node)==1,"different old FROZEN pin definition")
    frozen=ast.literal_eval(node[0])
    req(frozen.get("index.db")==INDEX and all(frozen.get(n)==p for n,p in nd.RAW_LOGS.items()),
        "different exact prior V1 frozen index/log pins")
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.root_artifact,ROOT_PROOF))) as z:
        rows=nd.archive_rows(z,54)
        result=nd.member(z,rows,"RESULT.json")
        r=json.loads(result)
        req(r["schema"]=="treedb-original597-v1-go-free-rust-positive/v1" and r["status"]=="PASS"
            and r["candidate_manifest_observations"]==2 and r["database_open"] is False
            and r["complete_597_key_reader_claim"] is False and r["native_or_go_compiler_reexecution"] is False
            and r["native_archive_sha256"]==V1_NATIVE_ARCHIVE_SHA
            and r["actual_native_stderr_sha256"]==V1_STDERR[1],"different actual prior generated V1 validation")
        err=nd.member(z,rows,"RETAINED-NATIVE.stderr",V1_STDERR)
        for mode in ("debug","release"):
            req(nd.member(z,rows,mode+"-run.stderr",V1_STDERR)==err
                and nd.member(z,rows,mode+"-run.stdout")==b""
                and r["rust"][mode]["status"]==0 and r["rust"][mode]["stderr_sha256"]==V1_STDERR[1],
                "different prior actual generated V1 manifest parity")
    # #950 upload intentionally excludes the restored physical frozen
    # input tree. The exact #950 driver validated the five FROZEN pins
    # (see authenticated prior V1 normal source); rejoin the same bytes
    # from original writer custody and existing codec input, not a replay.
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.writer_artifact,WRITER_ZIP))) as z:
        rows=nd.archive_rows(z,59)
        index=nd.member(z,rows,"database/index.db",INDEX)
        for name,p in nd.RAW_LOGS.items():
            req(nd.member(z,rows,"database/"+name,p)==nd.regular(root/name,p),
                "different retained V1 closure log bytes")
        for n,p in (
            ("leaf_vlog/manifest.durable.0000000000000001.json",(343,"fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5")),
            ("leaf_vlog/manifest.durable.0000000000000002.json",(391,"3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4"))):
            req(frozen.get(n)==p,"different exact prior V1 auxiliary pin")
            nd.write(proof/"retained-v1-aux"/n,nd.member(z,rows,"database/"+n,p))
    nd.emit(proof/"RETAINED-FROZEN-V1-REJOIN.json",{"index":pin(index),"logs":nd.RAW_LOGS,
        "aux":nd.census(proof/"retained-v1-aux"),"prior_frozen_pin_source":pin(prior_v1),"original_writer_archive":WRITER_ZIP,
        "prior_generated_archive":ROOT_PROOF,"prior_native_archive_sha256":V1_NATIVE_ARCHIVE_SHA})
    root.chmod(stat.S_IMODE(root.lstat().st_mode)|0o200)
    nd.write(root/"index.db",index);nd.freeze(root)
    nd.write(proof/"retained-index.db",index)
    nd.write(proof/"retained-v1-result.json",result);nd.write(proof/"retained-v1-native-and-rust.stderr",err)
    metas={};records={};candidates={};results={}
    for l in err.splitlines():
        f=l.decode().split()
        if f[0]=="manifest_meta":metas[int(f[1])]=tuple(map(int,f[2:]))
        elif f[0]=="manifest_record":records[int(f[1])]=(int(f[2]),f[3])
        elif f[0]=="manifest_candidate":candidates[int(f[1])]=tuple(map(int,f[2:]))
        elif f[0]=="manifest_result":results[int(f[1])]=f[2]
    req(set(metas)==set(records)==set(candidates)==set(results)=={0,1}
        and results=={0:"true",1:"true"} and b"manifest_summary 2 2 2 2 true true\n" in err,
        "different exact prior V1 closed candidate census")
    out=["ORIGINAL597_PRIOR_V1_CLOSURE_V1\t2"]
    for slot in (0,1):
        seq,durable,record=metas[slot]
        s,manifest,length,entries,pages,total,limit=candidates[slot]
        req(s==seq==durable and total==limit and records[slot]==(record,"true"),
            "different exact prior candidate projection")
        out.append("\t".join(map(str,(slot,seq,record,manifest,length,entries,pages,total))))
    path=proof/"prior-v1-closure.tsv";nd.write(path,("\n".join(out)+"\n").encode());path.chmod(0o444)
    return path

def prior_leaf(a,proof,expected):
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.leaf_artifact,PRIOR_LEAF))) as z:
        rows=nd.archive_rows(z,69)
        result=nd.member(z,rows,"RESULT.json")
        facts=json.loads(result)
        out=nd.member(z,rows,"debug-actual-stored-leaf-read.stdout",(703612,"4d33cc369566a4410b4d272ab9210bbec0f420816a916877bd1f901aa02e00e9"))
        req(facts["status"]=="PASS" and facts["root_selection"] is False and facts["native_execution"] is False
            and nd.member(z,rows,"release-actual-stored-leaf-read.stdout")==out,"different prior actual all597 values")
    modes={1:{},0:{}}
    for l in out.splitlines():
        f=l.split(b"\t");req(len(f)==15,"different retained leaf physical output row")
        key=bytes.fromhex(f[9].decode());value=bytes.fromhex(f[14].decode());mode=modes[int(f[0])]
        req(key not in mode,"different prior unique actual key");mode[key]=value
    req(modes[1]==modes[0]==expected and list(modes[1])==sorted(expected),
        "different retained leaf actual vs independent writer bytes")
    nd.write(proof/"retained-leaf-result.json",result)
    nd.write(proof/"retained-leaf-actual.stdout",out)

def root_oracle(expected):
    # Independent H physical index audit: exact root9 bytes and four decoded
    # source ranges. These are test oracle only, never a program pointer input.
    rows=["root\t1\t2\t11\t9\t3\t15\t10\t12611770119823220057"]
    for key,offset,hint in ((b"",4,0x40000e02),(b"alpha/0161",3594,0x40000c02),
        (b"beta/0122",6672,0x40000bef),(b"gamma/0081",9731,0x4000090e)):
        rows.append(f"child\t{0xff800001}\t{offset}\t{hint}\t0\t{hint}\t{key.hex()}")
    for verify in (1,0):
        for reverse in (0,1):
            for key in sorted(expected,reverse=bool(reverse)):
                rows.append(f"scan\t{verify}\t{reverse}\t{key.hex()}\t{expected[key].hex()}")
    return ("\n".join(rows)+"\n").encode()

def main():
    global PHASE,PROOF,nd
    p=argparse.ArgumentParser()
    for n in ("repository","codec-artifact","read-artifact","root-artifact","leaf-artifact","writer-artifact","evidence"):p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.parent==proof.parent.resolve()
        and not proof.exists() and repo not in proof.parents,"different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="exact_prior_Rust_dependency_and_selected_root_source_custody"
    nd=helper(repo/"scripts/verify/qualify-treedb-original597-vlog-owned-read.py")
    root,minsrc,min_before,vendor,vendor_before,retained=nd.codec_custody(a,proof,work)
    independent=retained_reference(a,proof)
    sources={k:v for k,v in nd.SOURCES.items() if not k.endswith("/main.rs")}
    req(NEW_SOURCES["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"]==sources["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"],
        "different actual prior VLog read source")
    selected=dict(sources,**NEW_SOURCES,**ROOT_SOURCES)
    data={n:raw(repo/n) for n in selected}
    req(all(sha(data[n])==v for n,v in selected.items()),"different exact prior/new leaf data-path source")
    combined=data["internal/compiler/runtime/go_native_local_inventory.rs"]+data["internal/compiler/runtime/go_native_local_inventory_read.rs"]
    nd.host_rejoin(a,proof,combined)
    inp=prior_closure(a,proof,root,repo)
    input_before=nd.census(root);prior_before=pin(raw(inp))
    prior_leaf(a,proof,independent)
    expected=root_oracle(independent)
    nd.write(proof/"EXPECTED-ROOT-ORDERED-SCANS.stdout",expected)
    facts={"root_selected_order":True,"root_prior_frozen_closure":True,"independent_writer_raw_all_597":True,
        "both_scan_directions":True,"expected_output":pin(expected),"stored_child_pointer_input":True}
    PHASE="actual_exact_leaf_source_and_pinned_offline_Rust_tools"
    crate=work/"root-probe";src=crate/"src";src.mkdir(parents=True)
    nd.write(src/"go_memory.rs",data["internal/compiler/runtime/go_memory.rs"])
    nd.write(src/"go_native_local_inventory.rs",combined)
    nd.write(src/"codec.rs",data["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"])
    nd.write(src/"vlog_read.rs",data["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"])
    nd.write(src/"leaf_read.rs",data["testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs"])
    nd.write(src/"root_read.rs",data["testdata/typed_ir/treedb_readonly_selected_root/root_read.rs"])
    nd.write(src/"main.rs",data["testdata/typed_ir/treedb_readonly_selected_root/main.rs"])
    manifest=retained["Cargo.toml"].replace(b"[dependencies]\n",b"autobins = false\n[dependencies]\n",1)
    manifest+=b'\n[[bin]]\nname = "treedb-readonly-selected-root-probe"\npath = "src/main.rs"\n'
    nd.write(crate/"Cargo.toml",manifest);nd.write(crate/"Cargo.lock",retained["Cargo.lock"])
    crate_before=nd.census(crate)
    nd.emit(proof/"ACTUAL-SELECTED-ROOT-SOURCE.json",{"source_paths":selected,"actual_build_sources":crate_before,
        "prior_lock":pin(retained["Cargo.lock"]),"provider_grant":False})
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
    run_env=dict(env,PATH=str(empty))
    req(not shutil.which("go",path=env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go")
    nd.run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    nd.run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    meta=nd.run(proof,"cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],crate,env)[0]
    key=lambda x:(x["name"],x["version"],x["source"],x["license"])
    actual=json.loads(meta)["packages"];prior=json.loads(retained["CARGO-ACTUAL-LICENSES.json"])
    req(len(actual)==len(prior)==14 and {key(x) for x in actual}=={key(x) for x in prior},
        "different exact retained locked dependency/license identities")
    PHASE="actual_selected_root_597_forward_reverse_Rust_D_R_both_checksum_flags"
    profiles=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        t,_=nd.run(proof,mode+"-stored-leaf-tests",[cargo,"test","--offline","--locked",*flags,"root_tests"],crate,env)
        req(b"2 passed; 0 failed" in t,"different actual focused root test result")
        out,_=nd.run(proof,mode+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env)
        exe=target/mode/"treedb-readonly-selected-root-probe"
        arts=[json.loads(line) for line in out.splitlines()]
        bins=[x for x in arts if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
        req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml")
            and bins[0]["target"]["src_path"]==str(src/"main.rs"),"different actual stored-leaf binary")
        dep=target/mode/"treedb-readonly-selected-root-probe.d";dep_raw=raw(dep);nd.write(proof/(mode+"-executable.d"),dep_raw)
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and {str(src/n) for n in ("go_memory.rs","go_native_local_inventory.rs","codec.rs","vlog_read.rs","leaf_read.rs","root_read.rs","main.rs")}
            <=set(rules[0].split(": ",1)[1].split()),"different actual stored-leaf executable prerequisites")
        binary=pin(raw(exe))
        out,err=nd.run(proof,mode+"-actual-selected-root-scans",[exe,root,inp],work,run_env)
        req(out==expected and err==b"root selected scans 2388 stored leaf reads 16 stored value reads 1192\n",
            "actual Rust logical rows/stored pointers/physical metadata differ from independent all597 oracle")
        req(nd.census(crate)==crate_before and nd.census(minsrc)==min_before and nd.census(vendor)==vendor_before
            and pin(raw(exe))==binary and nd.census(root)==input_before and pin(raw(inp))==prior_before
            and nd.pair(raw(root/"index.db"))==INDEX and nd.pair(b"".join(nd.regular(root/n,p) for n,p in nd.RAW_LOGS.items()))==nd.RAW_CONCAT,
            "different actual immutable source/dependency/input")
        profiles.append({"mode":mode,"binary":binary,"executable_dep_info":pin(dep_raw),"actual_output":pin(out),
            "actual_logical_scan_rows":2388,"actual_leaf_ptr_reads":16,"actual_stored_value_ptr_reads":1192,"checksum_settings":[True,False]})
    nd.emit(proof/"RESULT.json",{"schema":"original597-actual-selected-root-stored-pointer-scans/v1","status":"PASS",
        "profiles":profiles,"actual_independent_597_key_value_oracle":facts,"root_selection":True,"root_prior_authenticated_v1_closure":True,
        "database_open":False,"full_public_reader":False,"provider_grant":False,"native_execution":False,
        "new_dependency_acquisition":False})
    print("PASS actual selected root and four stored child refs: all597 original raw key/value rows forward/reverse, both checksum flags and Rust modes")
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None and nd is not None:nd.emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"native_execution":False})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
