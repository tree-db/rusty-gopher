#!/usr/bin/env python3
"""Actual ordinary source-first regexp commands, native Go vs Go-free Rust."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import time


repo=Path(__file__).resolve().parents[2]
spec=importlib.util.spec_from_file_location("approved_regexp_cargo",repo/"tooling/ci/approved_regexp_cargo.py")
graph=importlib.util.module_from_spec(spec);spec.loader.exec_module(graph)
require=graph.require
sha=graph.sha

# Independent native Go regexp oracle rows; only source input bytes enter
# the two Go commands. Neither normalized descriptors nor expected match
# results are supplied to the translated source or runtime.
ROWS=json.loads("""[["pl-case","283f69295e286361747c646f67292873293f24","444f4753","5b247b317d5d2d247b327d",true,[0,4,0,3,3,4],"5b444f475d2d53"],["pl-absent","283f69295e286361747c646f67292873293f24","636174","5b247b317d5d2d247b327d",true,[0,3,0,3,-1,-1],"5b6361745d2d"],["pl-no","283f69295e286361747c646f67292873293f24","66697368","5b247b317d5d2d247b327d",false,null,"66697368"],["knife","283f3a285b5e665d2966657c285b6c725d29662924","6b6e696665","247b317d247b327d766573",true,[2,5,2,3,-1,-1],"6b6e69766573"],["wolf","283f3a285b5e665d2966657c285b6c725d29662924","776f6c66","247b317d247b327d766573",true,[2,4,-1,-1,2,3],"776f6c766573"],["case-kelvin","283f69295e285b6b735d2b2924","e284aac5bf4b","247b317d21",true,[0,6,0,6],"e284aac5bf4b21"],["class-fold","283f69295e285b612d7a5d2b2924","e284aac5bf","5b247b317d5d",true,[0,5,0,5],"5be284aac5bf5d"],["ascii-classes","5e285c642b295c73285c772b2924","313220616263","247b327d2d247b317d",true,[0,6,0,2,3,6],"6162632d3132"],["ascii-no-digit","5e285c642b295c73285c772b2924","d9a120616263","247b327d2d247b317d",false,null,"d9a120616263"],["ascii-no-word","5e285c642b295c73285c772b2924","313220c3a9","247b327d2d247b317d",false,null,"313220c3a9"],["ascii-no-space","5e285c642b295c73285c772b2924","3132c2a0616263","247b327d2d247b317d",false,null,"3132c2a0616263"],["leftmost-first","28617c616229","7a6162616261","3c247b317d3e",true,[1,2,1,2],"7a3c613e623c613e623c613e"],["leftmost-longer-option","2861627c6129","7a6162616261","3c247b317d3e",true,[1,3,1,3],"7a3c61623e3c61623e3c613e"],["lazy","28612b3f2961","6161616161","5b247b317d5d",true,[0,2,0,1],"5b615d5b615d61"],["greedy","28612b2961","6161616161","5b247b317d5d",true,[0,5,0,4],"5b616161615d"],["exact-end","7824","780a","59",false,null,"780a"],["multi-end","283f6d295e7824","780a780a","59",true,[0,1],"590a590a"],["empty","283f3a29","61c3a9ff","21",true,[0,0],"216121c3a921ff21"],["empty-adjacent","612a","61616162","21",true,[0,3],"216221"],["empty-no-capture","783f","617862","5a",true,[0,0],"5a615a625a"],["nul","285c787b307d292b","41000042","5b24305d",true,[1,3,2,3],"415b00005d42"],["invalid-rune","285c787b464646447d29","41ffe28242efbfbd","3c247b317d3e",true,[1,2,1,2],"413cff3e3ce23e3c823e423cefbfbd3e"],["invalid-dot","282e2b29","ff41800a42","28247b317d29",true,[0,3,0,3],"28ff4180290a284229"],["word-boundary","5c6228636174295c62","c3a963617420636174c3a92073636174","5b247b317d5d",true,[2,5,2,5],"c3a95b6361745d205b6361745dc3a92073636174"],["nonword-boundary","5c4228636174295c42","736361747320636174","5b247b317d5d",true,[1,4,1,4],"735b6361745d7320636174"],["named","283f503c776f72643e612b292862293f","7a616162","247b776f72647d2f247b327d2f24302f2424",true,[1,4,1,3,3,4],"7a61612f622f6161622f24"],["dup-name","283f503c783e61297c283f503c783e6229","6162","3c247b787d3e",true,[0,1,0,1,-1,-1],"3c613e3c623e"],["template-longest","286129286229","6162","2431782f247b317d782f24322f24242f2430312f247b6d697373696e677d",true,[0,2,0,1,1,2],"2f61782f622f242f2f"],["template-malformed","286129","61","247b6261642f242f24c3a92f2431ff",true,[0,1,0,1],"247b6261642f242f2f61ff"],["repeat-range","5e28617b322c347d2924","616161","5b24315d",true,[0,3,0,3],"5b6161615d"]]""")
ROWS += [
    ["go-class-literal-ampersands","5b612626625d","6326612062","58",True,[1,2],"6358582058"],
    ["go-class-no-intersection","5b612626625d","63","58",False,None,"63"],
    ["nested-nullable-capture","282861293f29286229","62","247b317d2f247b327d2f247b337d",True,[0,1,0,0,-1,-1,0,1],"2f2f62"],
    ["ascii-nonword-unicode-edge","5c4228636174295c42","c3a9636174c3a9207363617478","5b24315d",True,[9,12,9,12],"c3a9636174c3a920735b6361745d78"],
]
for n in range(16):
    # Complete capture array including group zero; Go's pinned initial
    # even noscan int capacity equals its length in these 16 size classes.
    ROWS.append(["capture-cap-"+str(n),"2829"*n,"58","3c24303e",True,[0,0]*(n+1),"3c3e583c3e"])


def literal(raw):
    return '"'+''.join('\\x%02x'%b for b in raw)+'"'


def output_row(label,matched,indices,replacement):
    out=[label.encode(),b"true" if matched else b"false"]
    n=0 if indices is None else len(indices)
    out.append((("true" if indices is None else "false")+" "+str(n)+" "+str(n)).encode())
    if indices is not None:out.extend(str(x).encode() for x in indices)
    out.append(str(len(replacement)).encode())
    out.extend(str(x).encode() for x in replacement)
    return b"\n".join(out)+b"\n"


def first_program():
    source="""package main
import "regexp"
func observe(label,pattern,input,replacement string){
    re:=regexp.MustCompile(pattern)
    alias:=re
    println(label)
    println(alias.MatchString(input))
    idx:=re.FindStringSubmatchIndex(input)
    println(idx==nil,len(idx),cap(idx))
    for i:=0;i<len(idx);i++{println(idx[i])}
    result:=alias.ReplaceAllString(input,replacement)
    println(len(result))
    for i:=0;i<len(result);i++{println(result[i])}
}
func main(){
"""
    want=b""
    for label,pattern,data,repl,matched,indices,replacement in ROWS:
        args=[label.encode(),bytes.fromhex(pattern),bytes.fromhex(data),bytes.fromhex(repl)]
        source+="    observe("+",".join(literal(x) for x in args)+")\n"
        want+=output_row(label,matched,indices,bytes.fromhex(replacement))
    return source+"}\n",want,len(ROWS)


def second_program():
    # A structurally separate dynamic pattern construction has two
    # genuine checked helper calls and a branch-mutated local. Input and
    # replacement are arbitrary runtime byte-to-string conversions, not
    # finite pattern rows and not precomputed normalized text.
    source="""package main
import r "regexp"
func tail(flag bool,head string)string{
    suffix:="b"
    if flag{suffix="a"}
    return head+suffix
}
func pattern(flag bool,head string)string{
    return "^("+tail(flag,head)+")$"
}
func inspect(label string,flag bool,head string,data []byte){
    p:=pattern(flag,head)
    first:=r.MustCompile(p)
    same:=first
    raw:=string(data)
    repl:=string([]byte{36,49,33,255})
    println(label)
    found:=same.MatchString(raw)
    indexes:=first.FindStringSubmatchIndex(raw)
    result:=same.ReplaceAllString(raw,repl)
    println(found)
    println(indexes==nil,len(indexes),cap(indexes))
    for j:=0;j<len(indexes);j++{println(indexes[j])}
    println(len(result))
    for j:=0;j<len(result);j++{println(result[j])}
}
func main(){
    inspect("runtime-branch-a",true,"c",[]byte{99,97})
    inspect("runtime-branch-b",false,"d",[]byte{100,98})
    inspect("runtime-invalid-data",true,"c",[]byte{99,255})
}
"""
    want=output_row("runtime-branch-a",True,[0,2,0,2],b"ca!\xff")
    want+=output_row("runtime-branch-b",True,[0,2,0,2],b"db!\xff")
    want+=output_row("runtime-invalid-data",False,None,b"c\xff")
    return source,want,3


def invoke(args,env,cwd,timeout=60):
    started=time.monotonic()
    run=subprocess.run([str(x) for x in args],env=env,cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout)
    elapsed=time.monotonic()-started
    return run,elapsed


def checked(args,env,cwd,timeout=60):
    run,elapsed=invoke(args,env,cwd,timeout)
    if run.returncode:
        # All program source is authored public neutral data. Keep
        # infrastructure/error output bounded instead of spilling caches.
        raise RuntimeError("actual command failed: "+str(args[0])+" status "+str(run.returncode)
            +" stderr sha256 "+sha(run.stderr)+" "+run.stderr[:2048].decode(errors="replace"))
    return run,elapsed


def go_profile(environ=None):
    env={**(os.environ if environ is None else environ),"GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOTOOLCHAIN":"local",
         "GOTELEMETRY":"off","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOPROXY":"off","GOSUMDB":"off","GOCOMPILEDEBUG":""}
    inherited=env.pop("GOROOT",None)
    selected=shutil.which("go",path=env["PATH"])
    require(selected is not None,"missing actual selected Go tool")
    tool=Path(selected).resolve(strict=True)
    require(tool.is_file() and os.access(tool,os.X_OK),"different actual selected Go tool")
    run,_=checked([tool,"env","GOROOT"],env,repo)
    reported=run.stdout.decode("utf-8").strip()
    require(reported and "\n" not in reported and Path(reported).is_absolute() and not run.stderr,
            "different actual selected Go root")
    root=Path(reported).resolve(strict=True)
    require(root.is_dir() and (root/"bin/go").resolve(strict=True)==tool,"different actual selected Go SDK root")
    if inherited is not None:
        require(bool(inherited) and Path(inherited).is_absolute() and Path(inherited).resolve()==root,
                "inherited GOROOT differs from the actual selected Go SDK root")
    # The normal CLI is built with -trimpath. Give that actual process
    # runtime.GOROOT through the independently selected pinned Go tool,
    # not a guessed path or a skipped compiler source-authentication gate.
    env["GOROOT"]=str(root)
    run,_=checked([tool,"version"],env,repo)
    require(run.stdout.strip()==b"go version go1.26.3 linux/amd64","different pinned actual Go toolchain")
    return env


def rust_profile(root,go_env):
    sysroot,_=checked(["rustc","--print","sysroot"],go_env,repo)
    sysroot=Path(sysroot.stdout.decode().strip()).resolve(strict=True)
    cargo=sysroot/"bin/cargo";rustc=sysroot/"bin/rustc"
    for tool in (cargo,rustc):require(tool.is_file() and os.access(tool,os.X_OK),"missing actual pinned Rust tools")
    tools=root/"rust-tools";tools.mkdir(mode=0o700)
    for name,path in [("cargo",cargo),("rustc",rustc)]+[(n,Path(shutil.which(n,path=go_env["PATH"])).resolve(strict=True))
            for n in ("cc","gcc","ar","as","ld","ranlib","strip","sh","uname") if shutil.which(n,path=go_env["PATH"])]:
        (tools/name).symlink_to(path)
    require((tools/"cc").is_symlink() and shutil.which("go",path=str(tools)) is None,"Rust profile unexpectedly resolves Go")
    home=root/"rust-home";home.mkdir(mode=0o700)
    env={"PATH":str(tools),"HOME":str(home),"LC_ALL":"C","TZ":"UTC","CARGO_NET_OFFLINE":"true","CARGO_INCREMENTAL":"0",
         "CARGO_BUILD_JOBS":"1","CARGO_TERM_COLOR":"never","RUSTC":str(rustc),"RUSTFLAGS":"-C linker="+str(tools/"cc")}
    version,_=checked([rustc,"-vV"],env,root)
    require(b"release: 1.93.1\n" in version.stdout and b"host: x86_64-unknown-linux-gnu\n" in version.stdout,
            "different actual pinned Rust compiler")
    version,_=checked([cargo,"--version"],env,root)
    require(version.stdout.startswith(b"cargo 1.93.1 "),"different actual pinned Cargo tool")
    return cargo,rustc,env


def verify_emitted(generated,source,package,wanted):
    snapshot=graph.common.generated_snapshot(generated)
    manifest=json.loads(graph.exact_bytes(generated/"go2rust-manifest.json"))
    require(manifest["schema"]=="go2rust-manifest/v1" and manifest["backend"]=="typed-ir" and manifest["not_selected"]==[],
            "different ordinary regexp source manifest")
    require(len(manifest["files"])==1,"different regexp generated source counterpart roster")
    row=manifest["files"][0]
    require(row["go"]=="main.go" and row["package"]==package and row["role"]=="production" and row["sha256"]==sha(source)
            and row["rust"] in snapshot,"different exact regexp original source counterpart")
    ir=json.loads(graph.exact_bytes(generated/"go2rust-typed-ir.json"))
    require(ir["schema"]=="go2rust-typed-ir/v1" and ir["backend"]=="typed-ir" and not ir["legacy_fallback"]
            and ir["packages"]==1 and ir["files"]==1 and ir["original_test_roots"]==0,"different ordinary checked regexp IR route")
    graph.approved_pair(graph.exact_bytes(generated/"Cargo.toml"),graph.exact_bytes(generated/"Cargo.lock"))
    receipt=json.loads(graph.exact_bytes(generated/"go2rust-stock-regexp.json"))
    require(set(receipt)=={"Schema","GoVersion","UnicodeVersion","RuntimeSHA256","CargoManifestSHA256","CargoLockSHA256","ReplacementRanges","Sites"}
            and receipt["Schema"]=="go2rust-stock-regexp/v1" and receipt["GoVersion"]=="go1.26.3"
            and receipt["UnicodeVersion"]=="15.0.0" and receipt["ReplacementRanges"]==706
            and receipt["CargoManifestSHA256"]==graph.MANIFEST_SHA and receipt["CargoLockSHA256"]==graph.LOCK_SHA
            and receipt["RuntimeSHA256"]==snapshot["src/go_regexp.rs"],"different actual prepared regexp runtime receipt")
    sites=receipt["Sites"]
    require(len(sites)==4 and {row["Operation"] for row in sites}=={"must_compile","match_string","find_string_submatch_index","replace_all_string"},
            "different actual regexp native call roster")
    ctor=[r for r in sites if r["Operation"]=="must_compile"][0]
    descriptors=ctor["Descriptors"]
    raw_hashes={r["RawSHA256"] for r in descriptors}
    require(len(raw_hashes)==len(descriptors)==wanted and all(0<=r["Captures"]<=15 for r in descriptors),
            "different actual finite runtime regexp pattern origin census")
    root=graph.exact_bytes(generated/"src/main.rs")
    require(root.count(b"mod go_regexp;")==1 and root.count(b"crate::go_regexp::initialize();")==1
            and root.count(b"crate::go_iter_startup::initialize();")==1
            and root.index(b"crate::go_iter_startup::initialize();")<root.index(b"crate::go_regexp::initialize();")
            and "src/go_iter_startup.rs" in snapshot,"different actual regexp/iter startup order")
    return snapshot,receipt


def qualify(name,source,want,rows,patterns,compiler,cache,root,go_env):
    directory=root/name;directory.mkdir(mode=0o700)
    src=directory/"source";src.mkdir(mode=0o700)
    package="example.invalid/ordinary-regexp-"+name
    raw=source.encode()
    (src/"go.mod").write_text("module "+package+"\n\ngo 1.23\n")
    (src/"main.go").write_bytes(raw)
    original=graph.common.physical_files(src)
    generated=directory/"generated"
    # Exercise the actual normal trimpath CLI with no exported GOROOT.
    # The selected PATH Go tool and its canonical SDK were authenticated
    # by go_profile; native Go below keeps that explicit SDK environment.
    source_env={**go_env}
    source_env.pop("GOROOT")
    require("GOROOT" not in source_env,"trimpath regexp source profile unexpectedly exports GOROOT")
    translated,translateSeconds=checked([compiler,"translate","--source",src,"--package",".","--postprocess","none","--backend","typed-ir","--tests","omit","--out",generated],
                                       source_env,src,timeout=45)
    require(not translated.stderr and graph.common.physical_files(src)==original,"actual source-first regexp changed original or emitted diagnostic")
    snapshot,receipt=verify_emitted(generated,raw,package,patterns)
    native=directory/"native"
    _,nativeBuild=checked(["go","build","-buildvcs=false","-mod=readonly","-o",native,"."],go_env,src,timeout=45)
    observed,nativeSeconds=checked([native],go_env,directory,timeout=10)
    require(observed.stdout==b"" and observed.stderr==want,"different independent actual native regexp transcript")
    cargo,rustc,env=rust_profile(directory,go_env)
    before=graph.validate_cache(cache)
    output={}
    for profile in ("debug","release"):
        target=directory/("target-"+profile)
        home=directory/("cargo-home-"+profile);home.mkdir(mode=0o700)
        (home/"config.toml").write_bytes(graph.common.vendor_config(cache/"vendor"))
        build_env={**env,"CARGO_HOME":str(home),"CARGO_TARGET_DIR":str(target)}
        args=[cargo,"build","--locked","--offline","--message-format=json","--bin","go2rust-output"]
        if profile=="release":args.append("--release")
        build,seconds=checked(args,build_env,generated,timeout=90)
        binary,linked=graph.linked_binary(build.stdout,generated,target,profile,cache,snapshot)
        actual,runSeconds=checked([binary],env,directory,timeout=10)
        require(actual.stdout==observed.stdout and actual.stderr==observed.stderr==want,"actual native and Go-free Rust regexp transcript differs")
        require(graph.common.generated_snapshot(generated)==snapshot and graph.common.physical_files(src)==original
                and graph.validate_cache(cache)==before,"actual offline regexp build mutated source/cache custody")
        output[profile]={**linked,"binary_sha256":sha(graph.exact_bytes(binary)),"stdout_sha256":sha(actual.stdout),
                         "stderr_sha256":sha(actual.stderr),"build_seconds":seconds,"run_seconds":runSeconds}
    return {"case":name,"rows":rows,"patterns":patterns,"source_sha256":sha(raw),"native_sha256":sha(graph.exact_bytes(native)),
            "expected_native_rust_stderr_sha256":sha(want),"expected_bytes":len(want),"source_first_seconds":translateSeconds,
            "native_build_seconds":nativeBuild,"native_run_seconds":nativeSeconds,"profiles":output,
            "actual_source_roster":snapshot,"actual_provider_receipt":receipt}


def verify_postprocessed_receipt(source,prior,compiler,cache,root,go_env):
    # Re-emit the exact first fixture with actual normal cargo fmt
    # publication. No native/Rust program build or execution is repeated.
    directory=root/"published-fmt";directory.mkdir(mode=0o700)
    src=directory/"source";src.mkdir(mode=0o700)
    package="example.invalid/ordinary-regexp-first"
    raw=source.encode()
    (src/"go.mod").write_text("module "+package+"\n\ngo 1.23\n")
    (src/"main.go").write_bytes(raw)
    original=graph.common.physical_files(src)
    home=directory/"cargo-home";home.mkdir(mode=0o700)
    (home/"config.toml").write_bytes(graph.common.vendor_config(cache/"vendor"))
    cache_before=graph.validate_cache(cache)
    generated=directory/"generated"
    source_env={**go_env,"CARGO_HOME":str(home),"CARGO_NET_OFFLINE":"true"}
    source_env.pop("GOROOT")
    translated,seconds=checked([compiler,"translate","--source",src,"--package",".","--postprocess","fmt","--backend","typed-ir","--tests","omit","--out",generated],
                              source_env,src,timeout=120)
    require(not translated.stderr and graph.common.physical_files(src)==original,"actual postprocessed regexp changed original or emitted diagnostic")
    snapshot,receipt=verify_emitted(generated,raw,package,prior["patterns"])
    old=prior["actual_source_roster"]
    require(set(snapshot)==set(old)|{"go2rust-postprocess.json","rustfmt.toml"},"different formatted regexp publication roster")
    for rel,digest in old.items():
        if not rel.endswith(".rs") and rel!="go2rust-stock-regexp.json":
            require(snapshot[rel]==digest,"different protected published regexp asset: "+rel)
    require(snapshot["src/go_regexp.rs"]!=old["src/go_regexp.rs"],"actual regexp runtime was not reformatted")
    expect={**prior["actual_provider_receipt"],"RuntimeSHA256":snapshot["src/go_regexp.rs"]}
    require(receipt==expect,"formatted runtime refresh changed other regexp receipt fields")
    post=json.loads(graph.exact_bytes(generated/"go2rust-postprocess.json"))
    require(post["schema"]=="go2rust-postprocess/v1" and post["mode"]=="fmt" and post["fixed_files"]==[] and post["warnings"]==[],
            "different actual fmt publication receipt")
    require(graph.exact_bytes(generated/"rustfmt.toml")==b'edition = "2021"\nstyle_edition = "2021"\n',
            "different actual fmt config")
    require(graph.validate_cache(cache)==cache_before,"actual fmt publication changed pinned cache custody")
    return {"source_sha256":sha(raw),"source_first_seconds":seconds,"before_runtime_sha256":old["src/go_regexp.rs"],
            "published_runtime_sha256":snapshot["src/go_regexp.rs"],"published_asset_roster":snapshot,
            "published_provider_receipt":receipt,"postprocess_receipt":post}


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compiler",type=Path,required=True)
    parser.add_argument("--cache",type=Path,required=True)
    parser.add_argument("--out",type=Path,required=True)
    args=parser.parse_args()
    compiler=graph.common.resolved_path(args.compiler)
    require(stat.S_ISREG(compiler.lstat().st_mode) and os.access(compiler,os.X_OK),"missing actual compiler")
    cache=graph.actual_directory(args.cache)
    original=graph.validate_cache(cache)
    # Actual copied vendor file contradiction must not survive the full
    # archive-to-vendor inverse. Restore and recheck before any build.
    member=cache/"vendor"/graph.package_id("regex")/"Cargo.toml"
    saved=graph.exact_bytes(member)
    member.write_bytes(saved+b"\n")
    try:
        try:graph.validate_cache(cache)
        except ValueError:pass
        else:raise RuntimeError("copied regexp vendor mutation admitted")
    finally:member.write_bytes(saved)
    require(graph.validate_cache(cache)==original,"different restored exact regexp vendor cache")
    root=args.out
    require(root.is_absolute() and not os.path.lexists(root),"regexp verifier output must be fresh absolute")
    root.mkdir(mode=0o700)
    go_env=go_profile()
    # The copied ambient root must not silently select another SDK.
    try:go_profile({**os.environ,"GOROOT":str(root)})
    except ValueError as err:require("inherited GOROOT differs" in str(err),"different copied Go root refusal")
    else:raise RuntimeError("copied wrong GOROOT admitted")
    first,want,count=first_program()
    second,want2,count2=second_program()
    pattern_count=len({row[1] for row in ROWS})
    # Dynamic helper/local with conservative zero values may add empty
    # and head-only alternatives; exact current branch corpus is tested
    # by the Go compiler source/physical proof as well.
    reports=[qualify("first",first,want,count,pattern_count,compiler,cache,root,go_env),
             qualify("second",second,want2,count2,7,compiler,cache,root,go_env)]
    formatted=verify_postprocessed_receipt(first,reports[0],compiler,cache,root,go_env)
    require(graph.validate_cache(cache)==original,"different final exact regexp cache")
    print(json.dumps({"schema":"ordinary-regexp-native-parity/v1","compiler_sha256":sha(graph.exact_bytes(compiler)),
                      "approved_graph":graph.GRAPH,"registry_archives":original,"cases":reports,"postprocess":formatted},sort_keys=True))


if __name__=="__main__":main()
