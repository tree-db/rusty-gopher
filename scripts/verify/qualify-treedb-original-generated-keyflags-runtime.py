#!/usr/bin/env python3
"""Dedicated hosted qualification of generated original key/flags, values and point search in real bounded reader.

One fresh original writer/reference and one fresh native public observer;
two current compiler source layouts; one pinned authenticated dependency
acquisition then offline Rust debug/release builds and actual reader runs.
Private database, projections, logs and page digests never enter the public
artifact. The original tree/store decoder scope is bounded, not whole Go
TreeDB or the original specialized combined iterator call graph.
"""
import argparse, base64, fcntl, hashlib, importlib.util, json, os, re, shutil
import stat, subprocess, sys, tarfile, tomllib, urllib.error, urllib.parse, urllib.request, zlib
from pathlib import Path

ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
MINLZ="46b55a4e86b79c6a11a69af23345277524996004"
MINLZ_TREE="b6980d45264f6c9950c6780bcb576e6d26f6fa07"
PACKAGE="treedb-readonly-generated-keyflags"
ASSEMBLER="scripts/verify/qualify-treedb-original-generated-keyflags.py"
ASSEMBLER_SHA="9e1cda07de98910dd22c39952f8612e6b5d1eaf032531b31dce51e27d97a2114"
NATIVE_HELPER="scripts/verify/prepare-treedb-generated-keyflags-native.py"
NATIVE_HELPER_SHA="2c8d534cfc9800549eb176df5b7f987150247670df7e1646edc83c4fa2d3c109"
GENERATOR="scripts/verify/treedb-original-writer-source/main.go"
REFERENCE="testdata/treedb_original_597_native_writer/reference_test.go"
OBSERVER="testdata/typed_ir/treedb_readonly_full_native/cmd/readonly_full_probe/main.go"
GENERATOR_SHA="27d7f64bc7c726928ab99baaacda68f7be3b7095b7c14be60a23fe3958ecd105"
REFERENCE_SHA="a199a2a676dfad3f3060c9364ff46f333faa384ee598806ca896f1630dd0feb9"
OBSERVER_SHA="a52613099eb9d238502df3829d3e5e347ee3a87e1553590c3ac4932bb1a97e65"
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
PHASE="initial"

def req(ok,msg):
    if not ok: raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"noncanonical input")
    return p.read_bytes()
def write(p,b):
    req(not p.exists() and not p.is_symlink(),"nonfresh output")
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(b)
def emit(p,obj):write(p,(json.dumps(obj,indent=2,sort_keys=True)+"\n").encode())
def checked(repo,path,digest):
    b=raw(repo/path);req(sha(b)==digest,"different pinned source "+path);return b
def tree(p):
    out={}
    for x in sorted(p.rglob("*")):
        mode=x.lstat().st_mode
        req(not stat.S_ISLNK(mode),"unexpected symlink in source tree")
        if stat.S_ISDIR(mode):continue
        req(stat.S_ISREG(mode),"unexpected physical file")
        out[x.relative_to(p).as_posix()]=pin(raw(x))
    return out
def tree_digest(row):return sha(json.dumps(row,sort_keys=True,separators=(",",":")).encode())
def mkdir(p):
    req(p.is_absolute() and p.parent.resolve()==p.parent and not p.exists(),"nonfresh private directory")
    p.mkdir(mode=0o700)
def run(logs,label,argv,cwd,env,timeout=600,status=0):
    out=logs/(label+".stdout");err=logs/(label+".stderr")
    req(not out.exists() and not err.exists(),"duplicate actual process label")
    with out.open("xb") as a,err.open("xb") as b:
        p=subprocess.run([str(x) for x in argv],cwd=cwd,env=env,stdout=a,stderr=b,timeout=timeout,check=False)
    write(logs/(label+".status"),(str(p.returncode)+"\n").encode())
    if p.returncode!=status:
        publish_build_failure(label,raw(out),raw(err))
    req(p.returncode==status,"actual "+label+" status "+str(p.returncode))
    return raw(out),raw(err)

def publish_build_failure(label,out,err):
    # Only selected public-source build steps. Never publish any actual
    # database/observer/control execution, reference, ledger or environment.
    cargo_build=bool(re.fullmatch(r"(default|readable)-(debug|release)-build",label))
    source_build=(label in {"build-current-compiler","prepare-selected-source","extract-writer",
        "native-writer-build","native-observer-build","source-probe-native-build"} or
        bool(re.fullmatch(r"(default|readable)-(emit|assemble)",label)))
    if not (cargo_build or source_build):return
    lines=[]
    if cargo_build:
        for line in out.splitlines():
            try:row=json.loads(line)
            except (ValueError,UnicodeError):continue
            if not isinstance(row,dict) or row.get("reason")!="compiler-message":continue
            msg=row.get("message")
            if isinstance(msg,dict) and msg.get("level") in {"error","failure-note"}:
                lines.append("compiler error: "+str(msg.get("message","")))
    for line in err.decode("utf-8",errors="replace").splitlines():
        if re.match(r"^(?:error(?:\[[A-Z0-9]+\])?:|[A-Za-z_]*(?:Error|Exception):|[^ ]{1,240}\.go:\d+:\d+:)",line):
            lines.append(line)
    for line in lines[:30]:
        if re.search(r"(?i)token|password|secret|credential|authorization|https?://|bearer",line):continue
        line=re.sub(r"[^\x20-\x7e]","?",line)[:500]
        print("public source build diagnostic ["+label+"]: "+line,flush=True)
def exact_checkout(path,commit,tree_hash):
    out=subprocess.check_output(["git","-C",str(path),"show","-s","--format=%H %T",commit],text=True).strip()
    req(out==commit+" "+tree_hash and subprocess.check_output(["git","-C",str(path),"rev-parse","HEAD"],text=True).strip()==commit,
        "different exact immutable checkout")
def extract_checkout(path,commit,out):
    mkdir(out)
    p=subprocess.Popen(["git","-C",str(path),"archive",commit],stdout=subprocess.PIPE)
    q=subprocess.run(["tar","-x","-C",str(out)],stdin=p.stdout,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False)
    p.stdout.close();req(p.wait()==0 and q.returncode==0,"actual archive extraction failed")
def load_native(repo):
    path=repo/NATIVE_HELPER
    checked(repo,NATIVE_HELPER,NATIVE_HELPER_SHA)
    spec=importlib.util.spec_from_file_location("fresh_generated_keyflags_native",path)
    req(spec is not None and spec.loader is not None,"missing exact native helper")
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    return module

def go_pin_and_env(work):
    go=Path(shutil.which("go") or "").resolve(strict=True)
    home=work/"home";tmp=work/"tmp";cache=work/"cache";mod=work/"mod"
    for path in (home,tmp,cache,mod):mkdir(path)
    env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC",
        "GOROOT":str(go.parent.parent),"GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOCACHEPROG":"","GOFIPS140":"off","GODEBUG":"",
        "GOTELEMETRY":"off","GOPROXY":"off","GOSUMDB":"off","GONOPROXY":"none","GONOSUMDB":"none","GOPRIVATE":"",
        "GOVCS":"*:off","GOCACHE":str(cache),"GOMODCACHE":str(mod),"GOMAXPROCS":"2"}
    version=subprocess.check_output([go,"version"],env=env)
    compiler=subprocess.check_output([go,"tool","compile","-V"],env=env)
    linker=subprocess.check_output([go,"tool","link","-V"],env=env)
    req(version==b"go version go1.26.3 linux/amd64\n" and compiler==b"compile version go1.26.3\n"
        and linker==b"link version go1.26.3\n","different pinned native Go compiler")
    return go,env

def module_mod_h1(data):
    # Go module's go.mod h1 is dirhash.Hash1 on the sole go.mod file.
    return "h1:"+base64.b64encode(hashlib.sha256((sha(data)+"  go.mod\n").encode()).digest()).decode()
def acquire_go(logs,r,go,env,native):
    # Acquisition only, no application execution. Exactly eleven selected
    # archive versions from original go.sum. Other .mod metadata only
    # when an original Go.sum line authenticates its exact content.
    acquire=r/"go-acquire-cache";project=r/"go-acquire-project"
    mkdir(acquire);mkdir(project)
    original_sum=raw(r/"original/go.sum")
    write(project/"go.mod",b"module example.invalid/fresh-keyflags-deps\n\ngo 1.26.3\n")
    write(project/"go.sum",original_sum)
    sums={}
    for line in original_sum.decode().splitlines():
        m,v,h=line.split();sums[(m,v)]=h
    net=dict(env,GOMODCACHE=str(acquire),GOPROXY="https://proxy.golang.org",GOSUMDB="sum.golang.org")
    for i,(module,v,h,hm) in enumerate(native.PINS):
        req(sums[(module,v)]==h and sums[(module,v+"/go.mod")]==hm,"different actual original Go.sum")
        out,err=run(logs,"acquire-go-"+str(i),[go,"mod","download","-json",module+"@"+v],project,net,timeout=180)
        row=json.loads(out)
        req(row["Path"]==module and row["Version"]==v and row["Sum"]==h and row["GoModSum"]==hm and not row.get("Error"),
            "different acquired exact Go module")
    download=acquire/"cache/download"
    metadata=[]
    for (module,v),checksum in sorted(sums.items()):
        if not v.endswith("/go.mod"):continue
        version=v.removesuffix("/go.mod")
        rel=native.escaped(module)+"/@v/"+version+".mod"
        dst=download/rel
        if dst.is_file():
            req(module_mod_h1(raw(dst))==checksum,"different acquired existing Go.mod")
            continue
        url="https://proxy.golang.org/"+urllib.parse.quote(rel,safe="/!.-_@")
        try:
            with urllib.request.urlopen(url,timeout=30) as response:
                req(response.status==200 and response.geturl().startswith("https://"),"different Go metadata transport")
                b=response.read(1024*1024+1)
        except urllib.error.HTTPError as e:
            if e.code in (404,410):
                metadata.append({"path":rel,"status":e.code});continue
            raise
        req(len(b)<=1024*1024 and module_mod_h1(b)==checksum,"different exact pinned acquired Go.mod")
        write(dst,b);metadata.append({"path":rel,"sha256":sha(b)})
    emit(logs/"go-metadata-acquisition.json",metadata)
    os.environ["RG_KEYFLAGS_ACQUIRED_GO_CACHE"]=str(acquire)
    native.copy_cache(r)
    # All Go application builds below are explicitly offline.
    req(env["GOPROXY"]=="off" and env["GOSUMDB"]=="off","different offline Go phase")

def native_fixture(repo,original_checkout,r,go,env,native,logs):
    extract_checkout(original_checkout,ORIGINAL,r/"original")
    original=r/"original";before=tree(original);req(len(before)==5702,"different exact original tracked source roster")
    req(sha(raw(original/"readonly/readonly_test.go"))==native.ORIGINAL_TEST_SHA,"different original writer source")
    acquire_go(logs,r,go,env,native)
    writer_dir=original/"cmd/readonly_597_native_writer";observer_dir=original/"cmd/readonly_full_probe"
    mkdir(writer_dir);mkdir(observer_dir)
    generator=r/"writer-generator.go"
    write(generator,checked(repo,GENERATOR,GENERATOR_SHA))
    write(writer_dir/"reference_test.go",checked(repo,REFERENCE,REFERENCE_SHA))
    write(observer_dir/"main.go",checked(repo,OBSERVER,OBSERVER_SHA))
    run(logs,"extract-writer",[go,"run","-mod=readonly",generator,"--original",original/"readonly/readonly_test.go",
        "--out",writer_dir/"writer_test.go","--receipt",r/"writer-source.json"],original,env,timeout=180)
    native.check_extractor(r)
    out,_=run(logs,"writer-list",[go,"list","-mod=readonly","-test","-deps","-compiled","-json","./cmd/readonly_597_native_writer"],original,env)
    write(r/"writer.list.json",out);native.check_selection(r,"writer")
    run(logs,"go-verify-before",[go,"mod","verify"],original,env)
    writer=r/"native-writer"
    run(logs,"native-writer-build",[go,"test","-c","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",writer,"./cmd/readonly_597_native_writer"],original,env)
    proof=r/"proof";mkdir(proof);mkdir(proof/"database")
    run_env={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC",
        "TREEDB_ORIGINAL_WRITER_DB_DIR":str(proof/"database"),"TREEDB_ORIGINAL_WRITER_REFERENCE":str(proof/"expected-reference.tsv")}
    run(logs,"one-native-writer",[writer,"-test.run=^TestFreezeOriginal597$","-test.count=1","-test.parallel=1"],proof,run_env,timeout=180)
    native.freeze(r);native.prepare_native_observer(r)
    ls,_=run(logs,"observer-list",[go,"list","-mod=readonly","-deps","-compiled","-json","./cmd/readonly_full_probe"],original,env)
    write(r/"observer.list.json",ls);native.check_selection(r,"observer")
    observer=r/"native-observer"
    run(logs,"native-observer-build",[go,"build","-p=1","-mod=readonly","-trimpath","-buildvcs=false","-o",observer,"./cmd/readonly_full_probe"],original,env)
    out,err=run(proof,"native-observer",[observer],proof/"database",
        {"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"},timeout=180)
    native.verify(r)
    run(logs,"go-verify-after",[go,"mod","verify"],original,env)
    cache=json.loads(raw(r/"cache-preseed.json"))
    for name,pin0 in cache["files"].items():req(pin(raw(r/"mod"/name))==pin0,"changed selected cached archive/metadata")
    selected={}
    for name in ("writer","observer"):
        q=json.loads(raw(r/(name+".selection.json")))
        for file,pin0 in q["physical_selected_external"].items():
            req(pin(raw(r/"mod"/file))==pin0,"changed actual selected external source")
        selected[name]={"packages":q["rows"],"modules":len(q["modules"]),"external_files":len(q["physical_selected_external"]),
            "module_pins":q["modules"]}
    for directory,files in ((writer_dir,("writer_test.go","reference_test.go")),(observer_dir,("main.go","keys.go"))):
        for file in files:(directory/file).unlink()
        directory.rmdir()
    req(tree(original)==before,"original source archive inverse failed")
    req(native.census(proof/"database")==json.loads(raw(proof/"database.before.json")),"different actual fresh DB after native")
    return proof,{"native_writer_status":0,"native_observer_status":0,"actual_live_keys":597,"actual_empty_live_values":149,
        "actual_reference_rows":4405,"native_equals_fresh_independent_reference":True,"original_source_files":len(before),"original_source_inverse":True,
        "database_files":sum(x["kind"]=="file" for x in native.census(proof/"database").values()),
        "database_inverse":True,"selected_external":selected,"original_native_binary":pin(raw(observer))}

def source_assemblies(repo,r,go,env,logs):
    checked(repo,ASSEMBLER,ASSEMBLER_SHA)
    py=Path(sys.executable).resolve(strict=True)
    source=r/"source"
    run(logs,"prepare-selected-source",[py,"-B",repo/ASSEMBLER,"prepare","--repository",repo,"--out",source,"--receipt",r/"source.json"],r,env)
    native_probe=r/"source-probe-native"
    run(logs,"source-probe-native-build",[go,"build","-p=1","-buildvcs=false","-o",native_probe,"."],source,env)
    probe_stdout,probe_stderr=run(logs,"source-probe-native",[native_probe],source,
        {"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"})
    probe_rows=probe_stderr.splitlines()
    req(probe_stdout==b"" and len(probe_rows)==110 and sha(probe_stderr)=="3cf37919d958e54ebd7bf11df8423147b5efa6eb8661de21375dbf9f94490be8" and
        sum(x.startswith(b"restart-search ") for x in probe_rows)==28 and
        sum(x.startswith(b"value-meta-revision ") for x in probe_rows)==8 and
        sum(x.startswith(b"packed-value ") for x in probe_rows)==2 and
        b"value-meta-revision 1 1 3974 3986 1001 true true" in probe_rows and
        b"packed-value 1 4227 17 4" in probe_rows and b"packed-value 16 6192 32 19" in probe_rows,
        "different actual native revision/packed-pointer/restart-search source oracle")
    compiler=r/"compiler"
    run(logs,"build-current-compiler",[go,"build","-p=1","-buildvcs=false","-o",compiler,"."],repo,env)
    for layout in ("default","readable"):
        generated=r/("generated-"+layout);assembled=r/("assembly-"+layout)
        args=[compiler,"translate","--source",source,"--package",".","--postprocess","none","--backend","typed-ir","--tests","omit","--out",generated]
        if layout=="readable":args+=["--rust-layout","readable"]
        run(logs,layout+"-emit",args,r,env)
        run(logs,layout+"-assemble",[py,"-B",repo/ASSEMBLER,"assemble","--repository",repo,"--source",source,
            "--generated",generated,"--out",assembled,"--receipt",r/("assembly-"+layout+".json")],r,env)
    return compiler

def rust_env(r,logs,crate,minlz):
    tools=r/"rust-tools";mkdir(tools)
    rust=Path(subprocess.check_output(["rustup","which","--toolchain","1.93.1","rustc"],text=True).strip()).resolve(strict=True)
    cargo=Path(subprocess.check_output(["rustup","which","--toolchain","1.93.1","cargo"],text=True).strip()).resolve(strict=True)
    for n,p in (("rustc",rust),("cargo",cargo)):
        b=raw(p);want=RUST_PIN if n=="rustc" else CARGO_PIN
        req((len(b),sha(b))==want,"different actual pinned Rust tool bytes "+n)
    for name in ("rustc","cargo","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        p=rust if name=="rustc" else cargo if name=="cargo" else rust.parent/name if name=="rustdoc" else Path(shutil.which(name) or "").resolve(strict=True)
        req(p.is_file() and os.access(p,os.X_OK),"missing exact pinned build tool")
        (tools/name).symlink_to(p)
    req(shutil.which("go",path=str(tools)) is None,"Go tool present in Rust-only path")
    home=r/"rust-home";tmp=r/"rust-tmp";acquire=r/"cargo-acquire";offline=r/"cargo-offline"
    for p in (home,tmp,acquire,offline):mkdir(p)
    base={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC","CARGO_HOME":str(acquire),
          "RUSTC":str(rust),"CARGO_INCREMENTAL":"0","CARGO_TERM_COLOR":"never","RUSTUP_TOOLCHAIN":"1.93.1"}
    out,_=run(logs,"rust-version",[rust,"--version","--verbose"],crate,base)
    req(b"rustc 1.93.1 " in out and b"host: x86_64-unknown-linux-gnu" in out,"different actual Rust host")
    lock=raw(crate/"Cargo.lock");packages=tomllib.loads(lock.decode())["package"]
    registry={};local=[]
    for p in packages:
        key=p["name"]+"-"+p["version"]
        if "source" not in p:local.append((p["name"],p["version"]));continue
        req(p["source"]=="registry+https://github.com/rust-lang/crates.io-index" and re.fullmatch("[0-9a-f]{64}",p["checksum"])
            and key not in registry,"different exact locked registry package")
        registry[key]=p["checksum"]
    req(sorted(local)==[("minio-minlz","1.3.0"),(PACKAGE,"0.1.0")] and len(registry)==31,"different prelocked dependency roster")
    vendor=r/"vendor"
    run(logs,"fresh-vendor",[cargo,"vendor","--locked","--versioned-dirs",vendor],crate,
        dict(base,CARGO_REGISTRIES_CRATES_IO_PROTOCOL="sparse",CARGO_NET_RETRY="0"),timeout=600)
    req(raw(crate/"Cargo.lock")==lock and {p.name for p in vendor.iterdir()}==set(registry),
        "different locked registry acquisition result")
    licenses={}
    for name,digest in registry.items():
        d=vendor/name;files=tree(d);receipt=json.loads(raw(d/".cargo-checksum.json"))
        req(receipt["package"]==digest and set(files)==set(receipt["files"])|{".cargo-checksum.json"}
            and all(files[n]["sha256"]==v for n,v in receipt["files"].items()),"different locked vendor file bytes")
        manifest=tomllib.loads(raw(d/"Cargo.toml").decode())["package"]
        req(manifest["name"]+"-"+manifest["version"]==name and manifest.get("license"),"different registry identity/license")
        licenses[name]=manifest["license"]
    config='[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    write(offline/"config.toml",config.encode())
    base=dict(base,CARGO_HOME=str(offline),CARGO_NET_OFFLINE="true")
    return cargo,base,vendor,registry,licenses,lock

def offline_metadata(logs,cargo,crate,env,minlz,vendor,registry,licenses,layout):
    out,_=run(logs,layout+"-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],crate,env)
    m=json.loads(out);actual={p["name"]+"-"+p["version"]:p for p in m["packages"] if p.get("source") is not None}
    req(set(actual)<=set(registry) and {"zstd-0.13.3","sha2-0.10.9","serde_json-1.0.145"}<=set(actual)
       and all(actual[n]["source"]=="registry+https://github.com/rust-lang/crates.io-index" and actual[n]["license"]==licenses[n]
           and Path(actual[n]["manifest_path"])==vendor/n/"Cargo.toml" for n in actual),"different actual offline registry closure")
    local={p["name"]:p["manifest_path"] for p in m["packages"] if p.get("source") is None}
    req(local=={"minio-minlz":str(minlz/"crates/minlz/Cargo.toml"),PACKAGE:str(crate/"Cargo.toml")},"different actual offline local roots")
    return len(actual)

def ledger(path,positive):
    lines=raw(path).decode("ascii").splitlines()
    req(lines and lines[0]=="RG_GENERATED_KEYFLAGS_VALUES_SEARCH_V3\tpage_sha256\tpage_count\tpage_reads\tgenerated_calls\tdirect_alias_rows\tvalue_meta_calls\trevision_calls\tpacked_pointer_calls\texpected_packed_pointer_calls\tnonzero_revision_rows\tsearch_calls\texpected_search_calls\tsearch_hits\tsearch_misses\tsearch_at_end",
        "different actual private generated invocation ledger")
    seen=set();pages=calls=aliases=metas=revisions=packed=expected_packed=nonzero=searches=expected_searches=hits=misses=at_end=0
    for line in lines[1:]:
        label,digest,count,reads,used,direct,meta,revision,pointer,expected,nonzero_rows,search,expected_search,hit,miss,atend=line.split("\t")
        c,n,k,a,m,v,p,e,z,t,q,h,w,j=map(int,(count,reads,used,direct,meta,revision,pointer,expected,nonzero_rows,search,expected_search,hit,miss,atend))
        req(label=="page" and bool(re.fullmatch("[0-9a-f]{64}",digest)) and (digest,c) not in seen and c>=0 and n>0
            and k==c*n==m==v and 0<=a<=k and 0<=p==e<=k and 0<=z<=k
            and 0<=t==q<=n and h>=0 and w>=0 and h+w==t and 0<=j<=w,
            "different actual generated call/physical leaf row coverage")
        seen.add((digest,c));pages+=n;calls+=k;aliases+=a;metas+=m;revisions+=v;packed+=p;expected_packed+=e;nonzero+=z
        searches+=t;expected_searches+=q;hits+=h;misses+=w;at_end+=j
    if positive:
        req(len(seen)>1 and pages>0 and calls>=597 and aliases>0 and metas==revisions==calls and packed==expected_packed and packed>0,
            "missing real generated key/value/revision/packed-pointer path")
        req(searches==expected_searches==4*(597+7) and hits>=4*597 and hits+misses==searches and misses>0 and at_end>0,
            "missing exact generated point Get/Has search coverage")
    else:req(not seen,"generated page completions on rejected Open")
    return {"distinct_page_count":len(seen),"page_decodes":pages,"generated_keyflags_calls":calls,"direct_alias_rows":aliases,
        "generated_value_meta_calls":metas,"generated_revision_calls":revisions,"generated_packed_pointer_calls":packed,
        "expected_packed_pointer_calls":expected_packed,"nonzero_revision_rows":nonzero,
        "generated_search_calls":searches,"expected_search_calls":expected_searches,
        "generated_search_hits":hits,"generated_search_misses":misses,"generated_search_at_end":at_end}

def controls(r,logs,db,exe,env,tag):
    # Same exact known original bounded-reader refusal profile, but fresh
    # copies of the actual new writer database; never mutate the oracle.
    reference=tree(db);results=[]
    def copy(name):
        d=r/("control-"+tag+"-"+name);shutil.copytree(db,d)
        for p in (d,*d.rglob("*")):p.chmod(stat.S_IMODE(p.stat().st_mode)|0o200)
        req(tree(d)==reference,"different fresh control input")
        return d
    def attempt(name,d,must):
        before=tree(d)
        changed=sorted(k for k in set(before)|set(reference) if before.get(k)!=reference.get(k))
        req(changed==must,"different actual control mutation file scope")
        path=logs/(tag+"-control-"+name+".ledger")
        out,err=run(logs,tag+"-control-"+name,[exe,"--expect-open-error",d,name],r,dict(env,RG_KEYFLAGS_LEDGER=str(path)))
        req(not out and err==("actual_open_refused "+name+"\n").encode() and tree(d)==before,"different actual bounded Open refusal")
        ledger(path,False);results.append(name)
    d=copy("wal");write(d/"wal/wal-actual-control.log",b"nonempty");attempt("wal",d,["wal/wal-actual-control.log"])
    d=copy("store");p=d/"format.json";j=json.loads(raw(p));j["store_id"]+=1;p.write_text(json.dumps(j));attempt("store",d,["format.json"])
    d=copy("root");p=d/"index.db";b=bytearray(raw(p))
    for slot in (0,1):
        off=int.from_bytes(b[slot*4096+48:slot*4096+56],"little")*4096
        req(0<off and off+4096<=len(b),"different fresh root control extent")
        b[off+80]^=1;b[off+8:off+12]=bytes(4)
        b[off+8:off+12]=zlib.crc32(b[off:off+4096]).to_bytes(4,"little")
    p.write_bytes(b);attempt("root",d,["index.db"])
    d=copy("manifest");p=d/"index.db";b=bytearray(raw(p))
    slot=max((0,1),key=lambda s:int.from_bytes(b[s*4096+32:s*4096+40],"little"))
    meta=slot*4096;rec=int.from_bytes(b[meta+48:meta+56],"little")*4096
    man=int.from_bytes(b[rec+176:rec+184],"little")*4096;n=int.from_bytes(b[rec+184:rec+192],"little")
    req(0<rec and rec+4096<=len(b) and 0<man and man+4096<=len(b) and n<=4000
        and int.from_bytes(b[rec+196:rec+200],"little")==1,"different fresh manifest control extent")
    payload=bytearray(b[man+96:man+96+n]);kind_len=int.from_bytes(payload[20:24],"little")
    req(kind_len==9 and payload[24:33]==b"value-log","different actual manifest control kind")
    payload[24:33]=b"bad--kind";digest=hashlib.sha256(payload).digest()
    b[man+96:man+96+n]=payload;b[man+56:man+88]=digest
    b[rec+200:rec+232]=digest;b[rec+8:rec+12]=bytes(4);b[rec+312:rec+344]=bytes(32)
    root_digest=hashlib.sha256(b[rec:rec+4096]).digest()
    b[rec+312:rec+344]=root_digest;b[meta+88:meta+120]=root_digest
    for off in (man,rec,meta):
        b[off+8:off+12]=bytes(4);b[off+8:off+12]=zlib.crc32(b[off:off+4096]).to_bytes(4,"little")
    p.write_bytes(b);attempt("manifest",d,["index.db"])
    d=copy("lock")
    with (d/"LOCK").open("rb") as f:
        fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB);attempt("lock",d,[])
    return results

def rust_runtime(r,logs,proof,native,minlz):
    first=r/"assembly-default"
    cargo,base,vendor,registry,licenses,lock=rust_env(r,logs,first,minlz)
    req(raw(r/"assembly-readable/Cargo.lock")==lock,"different layout dependency lock")
    vendor_before=tree(vendor);min_before=tree(minlz);db=proof/"database";database_before=native.census(db)
    expected=raw(proof/"writer-derived-expected.stderr")
    req(expected==raw(proof/"native-observer.stderr"),"different actual native oracle")
    empty=r/"empty-runtime-path";mkdir(empty)
    run_base={"PATH":str(empty),"HOME":base["HOME"],"TMPDIR":base["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
    req(shutil.which("go",path=run_base["PATH"]) is None,"Go tool present in runtime path")
    profiles=[];first_ledger=None
    for layout in ("default","readable"):
        crate=r/("assembly-"+layout);src=crate/"src";before=tree(crate)
        target=r/("target-"+layout);env=dict(base,CARGO_TARGET_DIR=str(target))
        package_count=offline_metadata(logs,cargo,crate,env,minlz,vendor,registry,licenses,layout)
        for mode in ("debug","release"):
            tag=layout+"-"+mode;flags=["--release"] if mode=="release" else []
            out,_=run(logs,tag+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env,timeout=1200)
            exe=target/mode/PACKAGE
            msgs=[json.loads(line) for line in out.splitlines()]
            bins=[x for x in msgs if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
            req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml") and bins[0]["target"]["src_path"]==str(src/"main.rs"),
                "different actual generated-keyflags executable")
            dep=raw(exe.with_suffix(".d"));write(logs/(tag+".d"),dep)
            rule=[line for line in dep.decode().splitlines() if line.startswith(str(exe)+": ")]
            req(len(rule)==1,"missing actual linked source dependency rule")
            linked=set(rule[0].split(": ",1)[1].split())
            wanted={str(crate/name) for name in before if name.startswith("src/") and name.endswith(".rs")}
            req(wanted<=linked and not any(name.endswith(".go") for name in linked),"missing actual generated or host Rust counterpart linkage")
            probe_stdout,probe_stderr=run(logs,tag+"-source-probe",[exe,"--qualify-original-source-probe"],r,run_base,timeout=180)
            req(probe_stdout==raw(logs/"source-probe-native.stdout") and probe_stderr==raw(logs/"source-probe-native.stderr")
                and len(probe_stderr.splitlines())==110,"actual generated standalone value/search source probe differs from native")
            ledger_path=logs/(tag+".ledger")
            stdout,stderr=run(logs,tag+"-reader",[exe,db,proof/"keys-only.hex"],r,dict(run_base,RG_KEYFLAGS_LEDGER=str(ledger_path)),timeout=180)
            req(stdout==b"" and stderr==expected and len(stderr.splitlines())==4405,"actual Rust full reader differs from fresh native oracle")
            measured=ledger(ledger_path,True)
            body=raw(ledger_path)
            if first_ledger is None:first_ledger=body
            else:req(body==first_ledger,"different actual generated page/row call ledger between layouts/build modes")
            refusals=controls(r,logs,db,exe,run_base,tag)
            req(tree(crate)==before and tree(vendor)==vendor_before and tree(minlz)==min_before and raw(crate/"Cargo.lock")==lock
                and native.census(db)==database_before,"actual source, locked dependencies or frozen DB changed")
            profiles.append({"layout":layout,"mode":mode,"status":0,"actual_native_rows_equal":4405,"actual_standalone_source_probe_rows_equal":110,"actual_standalone_restart_search_rows_equal":28,
                "actual_standalone_nonzero_revision_and_packed_oracle":True,"go_in_build_or_runtime_path":False,
                "linked_local_rust_files":len(wanted),"actual_registry_packages":package_count,"generated_keyflags":measured,"actual_open_refusals":refusals,
                "binary":pin(raw(exe))})
    return {"profiles":profiles,"all_four_private_page_ledgers_equal":True,
        "vendor_exact_file_census_inverse":True,"locked_registry":registry,"registry_licenses":licenses,
        "minlz_exact_source_inverse":True,"actual_database_inverse":True}

def source_evidence(r,evidence,compiler):
    import gzip
    names=["source","source.json","generated-default","generated-readable","assembly-default","assembly-readable",
           "assembly-default.json","assembly-readable.json"]
    archive=evidence/"generated-keyflags-source.tar.gz"
    # All inputs here are the explicit public selected source/ABI, no DB
    # or private transcript. Canonical tar metadata.
    with archive.open("xb") as f,gzip.GzipFile(fileobj=f,mode="wb",mtime=0,filename="") as gz,tarfile.open(fileobj=gz,mode="w|") as tar:
        for name in names:
            p=r/name
            items=[p]+sorted(p.rglob("*")) if p.is_dir() else [p]
            for item in items:
                info=tar.gettarinfo(str(item),arcname=item.relative_to(r).as_posix())
                req(info.isfile() or info.isdir(),"different public source evidence member")
                info.uid=info.gid=0;info.uname=info.gname="";info.mtime=0
                if info.isfile():
                    with item.open("rb") as b:tar.addfile(info,b)
                else:tar.addfile(info)
    return {"archive":pin(raw(archive)),"compiler":pin(raw(compiler)),
        "assembly_receipts":{layout:pin(raw(r/("assembly-"+layout+".json"))) for layout in ("default","readable")}}

def main():
    global PHASE
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","original-checkout","minlz-checkout","work","evidence"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    repo=a.repository.resolve(strict=True);r=a.work;evidence=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and repo not in r.parents and repo not in evidence.parents,
        "different hosted bounded qualification scope")
    os.umask(0o077);mkdir(r);mkdir(evidence);logs=r/"private-logs";mkdir(logs)
    result={"schema":"treedb-bounded-generated-keyflags-values-restart-search-runtime/v3","status":"FAIL","full_original_transpilation":False,
            "specialized_combined_iterator_claim":False,"private_raw_database_or_transcript_published":False}
    try:
        PHASE="native_original_source_and_reference"
        exact_checkout(a.original_checkout.resolve(strict=True),ORIGINAL,ORIGINAL_TREE)
        exact_checkout(a.minlz_checkout.resolve(strict=True),MINLZ,MINLZ_TREE)
        native=load_native(repo);go,env=go_pin_and_env(r)
        proof,receipt=native_fixture(repo,a.original_checkout.resolve(strict=True),r,go,env,native,logs)
        result["native"]=receipt
        PHASE="exact_current_generated_source_assembly"
        compiler=source_assemblies(repo,r,go,env,logs)
        result["source"]=source_evidence(r,evidence,compiler)
        PHASE="private_actual_go_free_bounded_reader"
        extract_checkout(a.minlz_checkout.resolve(strict=True),MINLZ,r/"minlz")
        result["runtime"]=rust_runtime(r,logs,proof,native,r/"minlz")
        result["status"]="PASS"
    finally:
        result["phase"]=PHASE
        result["compiler_head"]=subprocess.check_output(["git","-C",str(repo),"rev-parse","HEAD"],text=True).strip()
        result["compiler_tree"]=subprocess.check_output(["git","-C",str(repo),"rev-parse","HEAD^{tree}"],text=True).strip()
        emit(evidence/"RESULT.json",result)
        print(json.dumps(result,sort_keys=True))
if __name__=="__main__":
    main()
