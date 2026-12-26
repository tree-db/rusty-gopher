#!/usr/bin/env python3
"""One isolated new read-only benchmark, no compiler or historical app replay."""
import argparse, hashlib, io, json, os, platform, shutil, stat, statistics, subprocess, sys, time, zipfile
from pathlib import Path
from types import SimpleNamespace

CURRENT=(85322580,"0d451daf3a78ad0e4e8ee6ccbfb7e70fa9aa60a534780527f9028438a362fff0")
CENSUS="75806b5d9cb5fba0e2e21d007d9aaf7b22765382c765e1a5297d491b979e8d32"
PRIMARY="0c373eaadebbb3c862f4241c861a1720db0a7d5b1183437f51a9ba42c09b9749"
OWNERSHIP="3e298d6692061a47394b31fecb05d69b57ed7d8222e54a6e9b96e5f59c67957f"
PREFIX="generated-projected-methods-current-integrated/"
HELPER="9458c96f0886f110f96a2b589f034e54dfbb4ae85f5ca020d29706fffb69a30c"
NATIVE_HELPER="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
MAIN=(4023,"c51eb5fa1703f96e09c4efad6270cd1bb5e75f473e3d80ad73be6d6a8fb2e442")
GO_DRIVER=(5062,"62cca32fefbfb0aa6b2273d844ac0b17381da80a01696b97ad8156b2c022ef07")
RUST_DRIVER=(5998,"62c1f00758b2785c16e3d8c5f6619f88b6b0d0b123bba75d0d2e34fea49dd8b3")
FNV_OFFSET=14695981039346656037
FNV_PRIME=1099511628211
MASK=(1<<64)-1
REPEATS=5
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
    req(not path.exists() and not path.is_symlink(),"refuse existing benchmark output "+str(path))
    path.parent.mkdir(parents=True,exist_ok=True);path.write_bytes(data)
def js(path,obj):write(path,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode())
def assert_rel(name):
    req(isinstance(name,str) and name and not name.startswith("/") and "\\" not in name and all(x not in ("",".","..") for x in name.split("/")),"unsafe archive member")
def extract_current(archive,dest):
    raw=exact(archive,CURRENT)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist()
        req(len(members)==921 and sum(m.file_size for m in members)==242710101,"different exact current artifact expanded roster")
        ix={m.filename:m for m in members};req(len(ix)==len(members),"duplicate artifact member")
        for name in ix:assert_rel(name)
        census_raw=z.read(ix["CURRENT-PROJECTED-PHYSICAL-CENSUS.json"])
        req(len(census_raw)==28223 and sha(census_raw)==CENSUS,"different authenticated prior actual generated census")
        census=json.loads(census_raw)
        req(len(census)==178 and sum(n.endswith(".rs") for n in census)==171 and {n[len(PREFIX):] for n in ix if n.startswith(PREFIX)}==set(census),"different current protected generated file roster")
        for name,p in sorted(census.items()):
            assert_rel(name);m=ix[PREFIX+name]
            req(stat.S_IFMT(m.external_attr>>16)==stat.S_IFREG and m.file_size==p["bytes"],"different current regular emitted leaf")
            data=z.read(m);req(pin(data)==p,"different exact emitted source leaf "+name)
            write(dest/name,data)
    return census_raw

def fnv(h,raw):
    for b in raw:h=((h^b)*FNV_PRIME)&MASK
    return h
def field(h,raw):return fnv(fnv(h,len(raw).to_bytes(8,"little")),raw)
def record(h,key,val,present):return field(fnv(field(h,key),bytes([int(present)])),val)
def mini(v,present):
    n=len(v)*257+int(present)
    if v:n=(n*257+v[0])*257+v[-1]
    return n
def mix(h,v):return ((h^v)*FNV_PRIME)&MASK
def bench_plan(checker,reference,path):
    rows=checker.reference_rows(reference);mapping=dict(rows)
    live=[k for k,_ in rows];miss=list(checker.MISSES)
    req(len(live)==597 and len(miss)==7 and set(live).isdisjoint(miss),"different actual key roster")
    # Independent deterministic fixed unsigned xorshift32 schedule.
    state=0x5972026
    def draw(keys):
        nonlocal state
        state^=(state<<13)&0xffffffff;state^=state>>17;state^=(state<<5)&0xffffffff
        return keys[state%len(keys)]
    hits=[draw(live) for _ in range(8192)]
    misses=[draw(miss) for _ in range(8192)]
    req(set(hits)==set(live) and set(misses)==set(miss),"query schedule did not cover every key")
    raw=b"TREEDB_READONLY_BENCH_KEYS_V1\n"+b"".join(b"hit\t"+k.hex().encode()+b"\n" for k in hits)+b"".join(b"miss\t"+k.hex().encode()+b"\n" for k in misses)
    write(path,raw);path.chmod(0o444)
    expected={}
    for name,keys,get in (("get_hit",hits,True),("get_miss",misses,True),("has_hit",hits,False),("has_miss",misses,False)):
        d=s=FNV_OFFSET
        for k in keys:
            present=k in mapping;v=mapping.get(k,b"") if get else b""
            d=record(d,k,v,present)
            s=mix(s,mini(v,present) if get else int(present))
        expected[name]={"digest":f"{d:016x}","sink":s,"operations":len(keys),"unit":"point_operation"}
    beta=[(k,v) for k,v in rows if b"beta/"<=k<b"beta0"]
    req(len(beta)==199,"different exact beta range")
    for name,subset,count in (("forward_full",rows,20),("forward_beta_range",beta,40)):
        d=s=FNV_OFFSET
        for k,v in subset:
            # Original KeyCopy/ValueCopy append into dst[:0] with nil
            # destination, so empty ValueCopy is nil even for live value.
            d=record(d,k,v,bool(v))
        for _ in range(count):
            for k,v in subset:s=mix(mix(s,mini(k,True)),mini(v,bool(v)))
        expected[name]={"digest":f"{d:016x}","sink":s,"operations":len(subset)*count,"unit":"row"}
    return expected,raw

def run_capture(proof,label,cmd,cwd,env,timeout=900,cpu=None):
    req(not any((proof/(label+"."+n)).exists() for n in ("stdout","stderr","request.json","status.json")),"different unique benchmark process label")
    cp=None if cpu is None else lambda:os.sched_setaffinity(0,{cpu})
    argv=list(map(str,cmd));write_req={"argv":argv,"cwd":str(cwd),"environment":env,"cpu_affinity":cpu,"timeout_seconds":timeout}
    js(proof/(label+".request.json"),write_req)
    start=time.monotonic_ns()
    result=subprocess.run(argv,cwd=cwd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout,preexec_fn=cp)
    elapsed=time.monotonic_ns()-start
    write(proof/(label+".stdout"),result.stdout);write(proof/(label+".stderr"),result.stderr)
    js(proof/(label+".status.json"),{"exit":result.returncode,"stdout":pin(result.stdout),"stderr":pin(result.stderr),"process_elapsed_ns_informational":elapsed})
    req(result.returncode==0,"benchmark subprocess failed: "+label+" "+result.stderr[-3000:].decode("utf-8","replace"))
    return result.stdout,result.stderr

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

def validate_output(data,stderr,expected):
    req(stderr==b"","unexpected benchmark application stderr")
    rows=[json.loads(line) for line in data.splitlines()]
    keys={(v,w,j) for v in (True,False) for w in expected for j in range(REPEATS)}
    found={}
    for row in rows:
        req(set(row)=={"verify_checksums","workload","repeat","operations","elapsed_ns","sink","digest"} and type(row["verify_checksums"]) is bool and type(row["repeat"]) is int and type(row["elapsed_ns"]) is int and row["elapsed_ns"]>0,"different actual timed result row")
        key=(row["verify_checksums"],row["workload"],row["repeat"])
        req(key in keys and key not in found,"duplicate or unexpected timed sample")
        want=expected[key[1]]
        req(row["operations"]==want["operations"] and row["sink"]==want["sink"] and row["digest"]==want["digest"],"actual result/count/digest differs from independently retained writer rows "+str(key))
        found[key]=row
    req(set(found)==keys,"missing actual timing samples")
    return found

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser()
    for k in ("repository","evidence","current-artifact","writer-artifact","latest-artifact","eight-artifact","preseed-artifact","codec-artifact","sha-artifact","reader-artifact","go-driver","rust-driver"):
        p.add_argument("--"+k,type=Path,required=True)
    a=p.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different exact hosted reader profile")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";parent=a.evidence.parent
    req(parent.resolve(strict=True)==parent and not a.evidence.exists() and repo not in a.evidence.parents,"fresh isolated benchmark evidence")
    PROOF=a.evidence
    PHASE="authenticate_current_protected_emitted_source"
    runtime=module(tools/"verify-treedb-original-observer-only-rust.py",HELPER,"benchmark_pure_runtime_custody")
    source=parent/"benchmark-current-protected-output";req(not source.exists(),"fresh protected source extraction")
    source.mkdir()
    census_raw=extract_current(a.current_artifact,source)
    census_path=parent/"benchmark-current-protected-census.json";write(census_path,census_raw)
    a.generated=source;a.census=census_path;a.census_sha256=CENSUS
    a.trusted_primary_sha256=PRIMARY;a.trusted_ownership_sha256=OWNERSHIP
    ctx=runtime.prepare_frozen_runtime_inputs(a);proof,work,nd=ctx.proof,ctx.work,ctx.nd;PROOF=proof
    primary,ownership,assets=runtime.validate_actual_runnable_source(source,ctx.census,PRIMARY,OWNERSHIP,True)
    write(proof/"CURRENT-PROTECTED-PRIMARY.json",primary);write(proof/"CURRENT-PROTECTED-OWNERSHIP.json",ownership)
    write(proof/"CURRENT-PROTECTED-CENSUS.json",census_raw)
    nd.freeze(source)
    PHASE="restore_actual_immutable_frozen_writer_database_and_new_key_only_plan"
    full=module(tools/"capture-treedb-original597-full-readonly-native.py",NATIVE_HELPER,"benchmark_pure_go_custody")
    root_driver=full.load_exact(tools/"capture-treedb-root-record-native-baseline.py",full.ROOT_DRIVER_SHA,"benchmark_existing_writer_custody")
    native=full.load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"benchmark_existing_custody")
    restore=full.load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"benchmark_custody_constants")
    collector=native.module(tools/"capture-treedb-page-library-selection.py",restore.COLLECTOR_SHA,"benchmark_existing_fixture_custody")
    checker=full.load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",full.CHECKER_SHA,"benchmark_independent_writer_rows")
    db,reference,check_input=full.fixture(native,collector,root_driver,checker,a.writer_artifact,proof)
    plan=proof/"benchmark-key-only.tsv";expected,plan_raw=bench_plan(checker,reference,plan)
    js(proof/"BENCHMARK-INDEPENDENT-EXPECTED-COUNTS-DIGESTS.json",expected)
    PHASE="build_new_pinned_optimized_native_go_driver_only"
    root,go,go_pin,goenv,check_source=restore_go(full,ctx,a,reference)
    go_driver=work/"benchmark_driver.go";go_raw=exact(a.go_driver,GO_DRIVER);write(go_driver,go_raw);go_driver.chmod(0o444)
    write(proof/"NEW-NATIVE-BENCHMARK-DRIVER.go.txt",go_raw)
    goexe=work/"new-native-readonly-benchmark"
    go_version,_=run_capture(proof,"go-version",[go,"version"],root,goenv,60)
    req(go_version==b"go version go1.26.3 linux/amd64\n","different actual pinned Go benchmark toolchain")
    run_capture(proof,"go-optimized-build",[go,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",goexe,go_driver],root,goenv)
    run_capture(proof,"go-buildinfo",[go,"version","-m",goexe],root,goenv,60)
    go_binary=pin(physical(goexe));check_source();check_input()
    PHASE="build_new_release_rust_driver_with_exact_protected_generated_modules"
    crate=work/"generated-runnable";shutil.copytree(source,crate)
    main_src=crate/"src/main.rs";before=exact(main_src,MAIN)
    old=b"    crate::ir_pkg_37_g_main::s_35_g_main();\n"
    req(before.count(old)==1 and before.endswith(old+b"}\n") and before.count(b"fn main() {\n")==1,"different exact old entry invocation")
    # Preserve every other generated line, especially exact original startup
    # order; swap only the prior authored app call, append isolated driver module.
    after=before.replace(b"fn main() {\n",b"mod benchmark_driver;\nfn main() {\n",1).replace(old,b"    benchmark_driver::run();\n",1)
    (crate/"src").chmod(0o755)
    main_src.chmod(0o644);main_src.write_bytes(after);main_src.chmod(0o444)
    r_raw=exact(a.rust_driver,RUST_DRIVER);write(crate/"src/benchmark_driver.rs",r_raw)
    write(proof/"NEW-RUST-BENCHMARK-DRIVER.rs.txt",r_raw);write(proof/"NEW-DETACHED-BENCHMARK-MAIN.rs.txt",after)
    derived=dict(ctx.census);derived["src/main.rs"]=pin(after);derived["src/benchmark_driver.rs"]=pin(r_raw)
    req(nd.census(crate)==derived and nd.census(source)==ctx.census,"different exact detached benchmark source/custody")
    nd.freeze(crate)
    js(proof/"DETACHED-BENCHMARK-SOURCE-CENSUS.json",derived)
    cargo,rustenv,target,binname,empty,home,tmp,minsrc,vendor,check_rust=rust_dependencies(runtime,ctx,a,crate)
    rustexe=target/"release"/binname
    rustbuild,_=run_capture(proof,"rust-release-build",[cargo,"build","--bin",binname,"--release","--locked","--offline","--message-format=json-render-diagnostics"],crate,rustenv)
    events=[json.loads(line) for line in rustbuild.splitlines()]
    arts=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")]
    req(len(arts)==1 and arts[0]["fresh"] is False and arts[0]["executable"]==str(rustexe) and sum(x.get("reason")=="build-finished" and x.get("success") is True for x in events)==1,"different actual release benchmark executable")
    dep=physical(target/"release"/(binname+".d"));write(proof/"rust-release-benchmark.d",dep)
    rules=[l for l in dep.decode().splitlines() if l.startswith(str(rustexe)+": ")]
    req(len(rules)==1,"missing unique actual linked benchmark root")
    paths=[Path(s) for s in rules[0].split(": ",1)[1].split()]
    req(paths and len(paths)==len(set(paths)) and all(path.is_absolute() and (crate in path.parents or minsrc in path.parents or vendor in path.parents) for path in paths),"different actual complete linked source path closure")
    linked={path.relative_to(crate).as_posix():pin(physical(path)) for path in paths if crate in path.parents}
    external={str(path):pin(physical(path)) for path in paths if crate not in path.parents}
    expected_rust={n for n in derived if n.endswith(".rs")}
    req(len(expected_rust)==172 and {n for n in linked if n.endswith(".rs")}==expected_rust and set(linked)<=set(derived) and all(p==derived[n] for n,p in linked.items()) and {"src/main.rs","src/benchmark_driver.rs","src/go/readonly/readonly.rs","src/hand_operations.rs","src/manual_adapter_10.rs","src/manual_adapter_11.rs"}<=set(linked) and external,"different actual complete linked detached benchmark module source")
    js(proof/"ACTUAL-LINKED-DETACHED-BENCHMARK-SOURCE.json",{"generated":linked,"external":external})
    rust_binary=pin(physical(rustexe));check_rust();check_source();check_input()
    req(nd.census(source)==ctx.census and nd.census(crate)==derived,"different generated input after both builds")
    PHASE="one_new_warm_readonly_benchmark_workload_same_runner_same_cpu"
    cpus=sorted(os.sched_getaffinity(0));req(cpus,"missing actual allowed host CPU")
    cpu=cpus[0]
    host={"platform":platform.platform(),"cpu_affinity_before":cpus,"selected_cpu":cpu,"cpuinfo":Path("/proc/cpuinfo").read_text().split("\n\n")[0],"logical_cpu_count":os.cpu_count(),"runner_image":os.environ.get("ImageOS","")}
    js(proof/"ACTUAL-BENCHMARK-HOST.json",host)
    go_run_env={"PATH":"/usr/bin:/bin","HOME":goenv["HOME"],"TMPDIR":goenv["TMPDIR"],"LC_ALL":"C","TZ":"UTC","GOMAXPROCS":"1"}
    rust_run_env={"PATH":str(empty),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    check_input()
    goout,goerr=run_capture(proof,"new-go-benchmark",[goexe,plan],db,go_run_env,1800,cpu)
    check_input()
    rustout,rusterr=run_capture(proof,"new-rust-benchmark",[rustexe,plan],db,rust_run_env,1800,cpu)
    check_input();check_rust();check_source()
    req(pin(physical(goexe))==go_binary and pin(physical(rustexe))==rust_binary and physical(plan)==plan_raw and nd.census(source)==ctx.census and nd.census(crate)==derived,"different actual benchmark final input custody")
    PHASE="exact_actual_counts_digests_sinks_and_summary"
    g=validate_output(goout,goerr,expected);r=validate_output(rustout,rusterr,expected)
    summary=[]
    for verify in (True,False):
        for name,want in expected.items():
            samples={lang:[x[(verify,name,j)]["elapsed_ns"]/want["operations"] for j in range(REPEATS)] for lang,x in (("go",g),("rust",r))}
            row={"verify_checksums":verify,"workload":name,"unit":want["unit"],"operations_per_sample":want["operations"],"repeats":REPEATS,"warm_content_digest":want["digest"],"timed_sink":want["sink"]}
            for lang in ("go","rust"):
                ns=statistics.median(samples[lang])
                row[lang]={"samples_ns_per_operation":samples[lang],"median_ns_per_operation":ns,"min_ns_per_operation":min(samples[lang]),"max_ns_per_operation":max(samples[lang]),"median_operations_per_second":1e9/ns}
            row["rust_over_go_elapsed_ratio"]=row["rust"]["median_ns_per_operation"]/row["go"]["median_ns_per_operation"]
            summary.append(row)
    js(proof/"RESULT.json",{"schema":"treedb-current-protected-readonly-hybrid-informational-benchmark/v1","status":"PASS","source_artifact":17889067364,"original_commit":native.ORIGINAL_COMMIT,"original_frozen_rows":597,"no_compiler_or_historical_application_reexecution":True,"source_main_only_detached_driver":True,"current_get_hand":True,"current_has_original_generated":True,"immutable_database":True,"same_host_cpu":cpu,"schedule":pin(plan_raw),"go_binary":go_binary,"rust_binary":rust_binary,"execution_order":["go","rust"],"samples":summary})
    print(json.dumps(summary,indent=2))
if __name__=="__main__":
    try:main()
    except Exception as e:
        if PROOF is not None and not (PROOF/"STOP.json").exists():
            PROOF.mkdir(parents=True,exist_ok=True)
            js(PROOF/"STOP.json",{"schema":"treedb-readonly-benchmark-stop/v1","phase":PHASE,"error":str(e)})
        raise
