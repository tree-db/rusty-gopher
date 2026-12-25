#!/usr/bin/env python3
"""Current debug-only original retry against retained native and historical release evidence."""
import argparse, hashlib, json, os, re, runpy, shutil, subprocess, time, tomllib
from pathlib import Path

ROOT=Path(__file__).resolve().parents[2]
helpers=runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need,sha,pin,json_records=(helpers[x] for x in ("need","sha","pin","json_records"))
source={"path":"test/fixedbugs/issue13169.go","bytes":703,"git":"03c52e2951d7c132462841d3fbe104f506aeec69","sha256":"8b4a6fef5f628c9f7fe9bd047510731dbda7641e5e82b7acb3b52f86201df8d6"}
root=ROOT/"testdata/typed_ir/retained-issue13169-shared-array-debug"
empty_sha=sha(b"")
native={"exit":0,"stdout":empty_sha,"stderr":empty_sha}
def pinned(path,n,digest):
    raw=path.read_bytes()
    need(len(raw)==n and sha(raw)==digest,"different retained artifact member: "+path.name)
    return raw
def streams(r):
    return {"exit":r.returncode,"stdout":sha(r.stdout),"stderr":sha(r.stderr)}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("compiler","go","cargo","rustc","out"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    cli,go,cargo,rustc=(x.resolve(strict=True) for x in (a.compiler,a.go,a.cargo,a.rustc))
    out=a.out.resolve();out.mkdir()
    old_raw=pinned(root/"retained-1043-receipt.json",4002,"d9c6f8a373138549568635b44a274aa03b86ff9dfc9826121520b0d3413bb736")
    timing_raw=pinned(root/"retained-1043-timing.json",252,"c491ad2b86228725a926a7fe40f61427a8e78d47115e6b36f0d58c50c5cf43b8")
    native_raw=pinned(ROOT/"testdata/typed_ir/entry-global-channel/retained-1014.json",5519,"a763fd8c4dca1df9125ea65d914b895e0e513c93ae4d524315c8db8a15105620")
    for name,raw in (("retained-1043-receipt.json",old_raw),("retained-1043-timing.json",timing_raw),("retained-1014-native.json",native_raw)):
        (out/name).write_bytes(raw)
    old=json.loads(old_raw);timing=json.loads(timing_raw)
    prior,=[x for x in old["cases"] if x["id"]=="fixedbugs-issue13169"]
    oldnative,=[x for x in json.loads(native_raw)["cases"] if x["id"]==prior["id"]]
    need(prior["native"]==oldnative["native"]==native and prior["source_sha256"]==oldnative["source_sha256"]==source["sha256"] and prior["native_reexecution"] is False,"different retained original oracle")
    need(prior["translation"]["exit"]==0 and prior["profiles"]["debug"]["build"]["exit"]==0 and prior["profiles"]["debug"]["run"]["exit"]==-9 and timing["debug"]["timed_out"] is True and timing["debug"]["budget_seconds"]==300,"different actual prior debug stop")
    need(prior["profiles"]["release"]["status"]=="pass" and prior["profiles"]["release"]["build"]["exit"]==0 and prior["profiles"]["release"]["run"]==native and timing["release"]["timed_out"] is False and timing["release"]["exit"]==0,"different actual prior release success")
    need(old["compiler_sha256"]=="f0a978034e04dfd26f2c4eefd9f793bb5691997ada6792466f390bb5a92a5e71" and sha(cli.read_bytes())=="8438fafb8c5d5ca142e126b84397bdd1a96b60816948dfde4ad6e8621bd03a5d","different qualified candidate compiler")
    native_env={k:v for k,v in os.environ.items() if not k.startswith(("GO","CGO","RUST","CARGO"))}
    native_env.update(PATH=os.pathsep.join((str(go.parent),str(cargo.parent),native_env.get("PATH",""))),GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOFLAGS="",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOPROXY="off",GOSUMDB="off",GOMAXPROCS="2",GOTELEMETRY="off",GOEXPERIMENT="",GODEBUG="",GOFIPS140="off",GOCACHEPROG="",LC_ALL="C")
    src=out/"source";dest=out/"generated";empty=out/"empty";tools=out/"link-tools";cargo_home=out/"cargo-home"
    for x in (src,empty,tools,cargo_home):x.mkdir()
    def run(label,cmd,cwd=out,env=native_env,timeout=180):
        r=subprocess.run(cmd,cwd=cwd,env=env,capture_output=True,timeout=timeout)
        save(label,r)
        return r
    def save(label,r):
        for suffix,data in (("stdout",r.stdout),("stderr",r.stderr),("status",f"{r.returncode}\n".encode())):
            (out/(label+"."+suffix)).write_bytes(data)
    for name in ("cc","gcc","ld","as","ar","strip","ranlib","nm","objcopy","sh"):
        path=shutil.which(name,path="/usr/bin:/bin")
        if path:(tools/name).symlink_to(Path(path).resolve())
    need((tools/"cc").exists() and (tools/"ld").exists() and shutil.which("go",path=str(tools)) is None,"not Go-free link PATH")
    rust_env={"PATH":str(tools),"HOME":str(empty),"CARGO_HOME":str(cargo_home),"RUSTC":str(rustc),"CARGO_NET_OFFLINE":"true","CARGO_INCREMENTAL":"0","LC_ALL":"C"}
    run_env={"PATH":"","HOME":str(empty),"TZ":"UTC","LC_ALL":"C"}
    gv=run("go-version",[go,"version"]);rv=run("rustc-version",[rustc,"-Vv"])
    need(gv.returncode==rv.returncode==0 and gv.stdout==b"go version go1.26.3 linux/amd64\n" and b"\nrelease: 1.93.1\n" in rv.stdout and b"\nhost: x86_64-unknown-linux-gnu\n" in rv.stdout,"different actual pinned toolchain")
    gr=run("goroot",[go,"env","GOROOT"]);need(gr.returncode==0,"missing actual SDK")
    sdk=Path(gr.stdout.decode().strip()).resolve(strict=True)
    need(sha((sdk/"LICENSE").read_bytes())=="911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad","different SDK license")
    original=pin(sdk,source)
    need(original.startswith(b"// run\n") and not (sdk/source["path"]).with_suffix(".out").exists(),"changed original output scope")
    module=b"module example.invalid/official-ordinary/fixedbugs-issue13169\n\ngo 1.26.3\n"
    (src/"issue13169.go").write_bytes(original);(src/"go.mod").write_bytes(module)
    report=out/"batch-diagnostics.json"
    tr=run("translate",[cli,"translate","--backend","typed-ir","--source",src,"--package",".","--out",dest,"--tests","omit","--postprocess","none","--diagnostics",report,"--diagnostic-scope","reachable"],cwd=src)
    need(tr.returncode==0,"current original translation failed")
    need(not report.exists() and not any(x.is_symlink() or x.suffix==".go" for x in dest.rglob("*")),"successful output contains failure report/Go source")
    manifest=tomllib.loads((dest/"Cargo.toml").read_text());lock=tomllib.loads((dest/"Cargo.lock").read_text())
    need(not any(manifest.get(k) for k in ("dependencies","build-dependencies","dev-dependencies","target","workspace")) and len(lock.get("package",[]))==1 and not lock["package"][0].get("dependencies") and not (dest/"build.rs").exists() and not (dest/".cargo").exists(),"unexpected generated dependency/effect")
    notices={"LICENSE-Go":"911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad","PATENTS-Go":"96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"}
    for leaf in dest.rglob("*"):
        if leaf.is_file():
            rel=leaf.relative_to(dest)
            if len(rel.parts)==1:
                allowed=leaf.name in ("Cargo.toml","Cargo.lock","rustfmt.toml","LICENSE",*notices) or re.fullmatch(r"go2rust-[a-z0-9-]+\.json",leaf.name)
                if leaf.name in notices:need(sha(leaf.read_bytes())==notices[leaf.name],"different attribution")
            else:allowed=rel.parts[0]=="src" and leaf.suffix==".rs"
            need(allowed,"unexpected generated leaf: "+str(rel))
    mapping=json.loads((dest/"go2rust-manifest.json").read_bytes());ir=json.loads((dest/"go2rust-typed-ir.json").read_bytes())
    row,=mapping["files"]
    need(mapping["backend"]==ir["backend"]=="typed-ir" and ir["legacy_fallback"] is False and row["go"]=="issue13169.go" and row["sha256"]==sha(original) and row["rust"]==prior["mapped"]["path"] and row["role"]=="production","wrong checked physical original mapping")
    mapped=dest/prior["mapped"]["path"]; raw=mapped.read_bytes()
    old_expr=b"<crate::go_memory::Array<u8, 1024>>::default()"
    expr=b"crate::go_memory::Array::<u8, 1024>([0; 1024])"
    need(raw.count(expr)==4 and old_expr not in raw and sha(raw.replace(expr,old_expr))==prior["mapped"]["sha256"],"current mapped original differs beyond four exact generic zero substitutions")
    # All other actual previously linked Rust source and Cargo inputs
    # must remain byte-identical, not merely present in the current crate.
    unchanged=[["Cargo.lock",91,"b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"],["Cargo.toml",85,"e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"],["src/go_callable.rs",4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"],["src/go_channel.rs",18335,"d318acb9e257e8cd2528fa802e51cdc7f539c8b2d9da7099aca9a6e2571f79c5"],["src/go_exit.rs",4859,"f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"],["src/go_fmt_scalar.rs",77657,"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"],["src/go_interface.rs",21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"],["src/go_interface_std.rs",12871,"eae27509cff21c9b9df41e8045daa65f48517d9f6fe97e48701519b829b4e254"],["src/go_map.rs",6971,"1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"],["src/go_memory.rs",26913,"996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79"],["src/go_memory_types.rs",538,"1cb310df89a88b4783afcf4ca6a923c4e36cc11bdd177715b3356c24cdc43677"],["src/go_shared_empty_interface.rs",1482,"e31da0dcf3ff0ddc9e42bd87e7794fccc27f62cbb7d57b331f6c8fae3fc1a8a7"],["src/go_shared_memory.rs",9292,"cf30ff0abcb5e408fab09bf11414951fc7af3baea3a7b9e9e4e204c4525b6633"],["src/go_shared_memory_compat.rs",1043,"e0b89df5021f6861de781d535ff8a62930907e788b4cb71e4497716d397ae738"],["src/go_string_range.rs",2044,"b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"],["src/ir_pkg_1_g_main.rs",242,"3fd4b47dd1b555faf177afd0c71302201962cb7194cff274034b26f77fdb3eb0"],["src/main.rs",519,"99500740f4bee14273e9248a20668f05fb98e5b07573b36f590384113b294788"],["src/typed_ir_runtime.rs",279,"0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"]]
    for rel,n,digest in unchanged:
        pinned(dest/rel,n,digest)
    need({str(x.relative_to(dest)) for x in (dest/"src").rglob("*.rs")}=={rel for rel,_,_ in unchanged if rel.startswith("src/")}|{prior["mapped"]["path"]},"different current executable source roster")
    built=run("debug-build",[cargo,"build","--offline","--locked","--jobs","1","--message-format=json-render-diagnostics"],cwd=dest,env=rust_env)
    need(built.returncode==0,"current actual debug Cargo failed")
    found,=[x for x in json_records(built.stdout) if x.get("reason")=="compiler-artifact" and x.get("executable") and x.get("target",{}).get("kind")==["bin"]]
    exe=Path(found["executable"])
    need(found.get("fresh") is False and exe.parent==dest/"target"/"debug" and found.get("manifest_path")==str(dest/"Cargo.toml") and exe.is_file() and not exe.is_symlink(),"not actual fresh debug executable")
    crate=found["target"]["name"].replace("-","_")
    linked,=[x for x in (exe.parent/"deps").iterdir() if re.fullmatch(re.escape(crate)+r"-[0-9a-f]+",x.name) and x.is_file() and not x.is_symlink() and x.samefile(exe)]
    dep_path=linked.with_suffix(".d")
    need(dep_path.is_file() and not dep_path.is_symlink(),"missing actual debug dep-info")
    dep=dep_path.read_bytes()
    expected=str(linked).replace("\\","\\\\").replace(" ","\\ ")+": "
    rule,=[line[len(expected):] for line in dep.decode().splitlines() if line.startswith(expected)]
    tokens=re.findall(r"(?:\\[^\r\n]|[^\\\s])+",rule)
    physical=[(dest/Path(re.sub(r"\\(.)",r"\1",token))).resolve(strict=True) for token in tokens]
    need(len(physical)==len(set(physical))==17 and set(physical)=={x.resolve(strict=True) for x in (dest/"src").rglob("*.rs")} and mapped.resolve() in physical and all(x.is_relative_to(dest/"src") and x.is_file() for x in physical) and {x.name for x in physical}>={"go_channel.rs","go_shared_memory.rs","go_shared_memory_compat.rs","go_shared_empty_interface.rs"},"different actual physical debug source links")
    (out/"debug-actual-rustc.d").write_bytes(dep)
    start=time.monotonic()
    with subprocess.Popen([exe],cwd=empty,env=run_env,stdout=subprocess.PIPE,stderr=subprocess.PIPE) as p:
        timed_out=False
        try:stdout,stderr=p.communicate(timeout=300)
        except subprocess.TimeoutExpired:
            timed_out=True;p.kill();stdout,stderr=p.communicate()
        status=p.returncode
    measured={"elapsed_seconds":time.monotonic()-start,"budget_seconds":300,"timed_out":timed_out,"exit":status}
    actual=subprocess.CompletedProcess([exe],status,stdout,stderr);save("debug",actual)
    need((src/"issue13169.go").read_bytes()==original and (src/"go.mod").read_bytes()==module,"original source modified")
    for rel,n,digest in unchanged:
        pinned(dest/rel,n,digest)
    need(mapped.read_bytes()==raw,"current mapped source modified during actual build/run")
    current_pass=not timed_out and streams(actual)==native
    receipt={"schema":"rusty-gopher-retained-affected-debug-only/v1","id":prior["id"],"source_sha256":sha(original),"native_reexecution":False,"native_reference":native,"previous_release_reexecution":False,"historical_release":{"compiler_sha256":old["compiler_sha256"],"receipt_sha256":sha(old_raw),"timing_sha256":sha(timing_raw),"profile":prior["profiles"]["release"],"timing":timing["release"]},"prior_debug_timing":timing["debug"],"current_compiler_sha256":sha(cli.read_bytes()),"current_mapped_sha256":sha(raw),"current_mapped_exact_four_zero_replacements":True,"unchanged_executable_input_pins":unchanged,"current_debug":{"build":streams(built),"run":streams(actual),"timing":measured,"binary_sha256":sha(exe.read_bytes()),"dep_info_sha256":sha(dep),"status":"pass" if current_pass else "runtime-mismatch"},"current_release":"not-executed","current_full_two_profile_parity":False}
    (out/"receipt.json").write_text(json.dumps(receipt,sort_keys=True,indent=2)+"\n")
    return 0 if current_pass else 1

if __name__=="__main__":
    raise SystemExit(main())
