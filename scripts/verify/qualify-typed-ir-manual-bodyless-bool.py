#!/usr/bin/env python3
"""Explicit checked local bodyless bool ABI, original native and detached Rust proof.

Only the selected, separately hand-authored function is callable in Rust.
Original Go selected native file and dormant declaration remain exact custody.
The three distinct native-valid source cases execute Go once apiece; all
metadata/stale-input controls are compiler-only.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import types

MODULE="neutral.example/bodylessprobe"
SCHEMA="go2rust-manual-bodyless-adapters/v1"
DISPOSITIONS="source-dispositions.json"
PLAN="manual/manual-adapters.json"
HAND="manual/probe.rs"
OLD_SHA="c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
FIXTURE={"go.mod":"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918","main.go":"05ad176d7c747c4b1d832872eb7ebf35d96fbc62f437e2b5589e4be1de52c3cd","probe_amd64.s":"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"}
VARIANTS={"reached-dormant":{"sha256":"af078108756bd2b7be5411dadc6c20a4196e17b2fbaa60b7811c2d00fc8bfb19","stderr":"true true false\n"},"wrong-signature":{"sha256":"1dc55d0a6047e97c358f0e9c6f7f6daf3aeabe23d7e6af2924800fa3a39b6d8e","stderr":"1 1\n"}}
EXPECTED=b"true true\n"
HAND_BYTES=b"pub(super) fn invoke() -> super::Result0 { true }\n"

def require(ok,detail):
    if not ok:raise ValueError(detail)

def sha(raw):return hashlib.sha256(raw).hexdigest()

def load_old(repo):
    path=repo/"scripts/verify/qualify-typed-ir-manual-regeneration.py"
    require(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different old verifier path")
    raw=path.read_bytes();require(sha(raw)==OLD_SHA,"different pinned old verifier")
    mod=types.ModuleType("bodyless_manual_previous_tools");mod.__file__=str(path)
    exec(compile(raw,str(path),"exec"),mod.__dict__)
    return mod

def write_case(nd,proof,tag,raw,schema=SCHEMA,mutation=None):
    src=proof/(tag+"-source");src.mkdir()
    go=raw["main.go"];asm=raw["probe_amd64.s"];hand=HAND_BYTES
    bodyless=[]
    for name in ("probeCapability","dormantCapability"):
        declaration=("func "+name+"() "+("uint8" if name=="probeCapability" and tag=="wrong-signature" else "bool")).encode()
        start=go.index(declaration);directive=start-len(b"//go:noescape\n")
        require(go[directive:start]==b"//go:noescape\n","different exact original directive/declaration")
        bodyless.append({"id":"go.func/v1:"+MODULE+"#"+name,"go_file":"main.go","go_sha256":sha(go),
            "declaration_start":start,"declaration_end":start+len(declaration),"declaration_sha256":sha(declaration),
            "asm_symbol":"·"+name+"(SB)","directive_start":directive,"directive_end":directive+len(b"//go:noescape"),
            "directive_sha256":sha(b"//go:noescape")})
    spec={"schema":"go2rust-selected-source-dispositions/v1","packages":[{"go_package":MODULE,
        "disposition":"generated_unentered_assembly","assembly_files":[{"file":"probe_amd64.s","bytes":len(asm),"sha256":sha(asm)}],
        "bodyless_functions":sorted(bodyless,key=lambda x:x["id"])}]}
    manifest={"schema":schema,"adapters":[{"package":MODULE,"go_file":"main.go","go_sha256":sha(go),
        "function":"probeCapability","rust_file":"probe.rs","rust_sha256":sha(hand),"args":[]}]}
    if mutation=="wrong-owner":manifest["adapters"][0]["package"]="neutral.example/other"
    if mutation=="stale-rust":hand=hand.replace(b"true",b"false")
    if mutation=="stale-asm":asm=asm+b"\n"
    if mutation=="stale-source":go=go+b"\n"
    expected=dict(raw,**{"main.go":go,"probe_amd64.s":asm,HAND:hand,
        PLAN:(json.dumps(manifest,sort_keys=True,indent=2)+"\n").encode(),
        DISPOSITIONS:(json.dumps(spec,sort_keys=True,indent=2)+"\n").encode()})
    for file,data in expected.items():
        p=src/nd.rel(file);p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(data)
    return src,expected,spec

def reject(nd,proof,tag,argv,src,env,out,detail):
    argv=[str(x) for x in argv]
    nd.emit_json(proof/(tag+".request.json"),{"argv":argv,"cwd":str(src),"environment":env})
    r=subprocess.run(argv,cwd=src,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=600,check=False)
    nd.emit(proof/(tag+".stdout"),r.stdout);nd.emit(proof/(tag+".stderr"),r.stderr)
    nd.emit_json(proof/(tag+".status.json"),{"exit":r.returncode,"stdout_sha256":sha(r.stdout),"stderr_sha256":sha(r.stderr)})
    require(r.returncode==2 and r.stdout==b"" and not os.path.lexists(out),"different atomic explicit bodyless refusal: "+tag)
    actual=nd.object_json(r.stderr)
    require(isinstance(actual.get("detail"),str) and detail in actual["detail"],"different bodyless refusal detail: "+tag+":"+str(actual))
    return actual

def positive_receipts(nd,out,raw,spec):
    source=nd.object_json(nd.raw(out/"go2rust-source-dispositions.json"))
    require(source["schema"]=="go2rust-source-dispositions-receipt/v2" and source["unentered_assembly"] is True
        and source["whole_init_order_preserved"] is True and source["foreign_implementation_generated"] is False and source["provider_grant"] is False
        and source["source"]["packages"]==spec["packages"] and source["source"]["manifest_sha256"]==sha(raw[DISPOSITIONS]),
        "different exact bodyless source/native assembly custody receipt")
    rows=source["proof"];adapted=rows["adapted_bodyless"];unentered=rows["unentered_bodyless"]
    require(len(adapted)==len(unentered)==1,"different adapted/unentered declaration partition")
    expected={d["id"]:d for d in spec["packages"][0]["bodyless_functions"]}
    for x,name in ((adapted[0],"probeCapability"),(unentered[0],"dormantCapability")):
        ident="go.func/v1:"+MODULE+"#"+name
        d=expected[ident]
        require(x["id"]==ident and x["package"]==MODULE and x["go_file"]=="main.go"
            and all(x[k]==d[k] for k in ("declaration_start","declaration_end","declaration_sha256")),"different exact selected declaration")
    packages=rows["packages"]
    require(len(packages)==1 and packages[0]["package"]==MODULE and packages[0]["globals"]==["initialized"]
        and packages[0]["explicit_inits"]==[] and packages[0]["init_owner_instance"]>0 and packages[0]["init_owner_symbol"]>0
        and len(packages[0]["initializers"])==1,"different original actual package initialization roster")
    init=packages[0]["initializers"][0];rhs=b"probeCapability()";start=raw["main.go"].index(rhs,raw["main.go"].index(b"var initialized"))
    require(init["ordinal"]==0 and init["lhs"]==["initialized"] and init["go_file"]=="main.go" and init["start"]==start
        and init["end"]==start+len(rhs) and init["rhs_sha256"]==sha(rhs),"different original actual initializer expression/ordinal")
    manual=nd.object_json(nd.raw(out/"go2rust-manual-adapters.json"))
    require(manual["schema"]=="go2rust-manual-bodyless-adapters/receipt-v1" and manual["manifest_path"]==PLAN
        and manual["manifest_sha256"]==sha(raw[PLAN]) and manual["manual_bodies"]==1 and manual["manual_wrapper_operations"]==1
        and manual["generated_package_initializers"]==1 and manual["generated_operations"]>0 and len(manual["adapters"])==1,
        "different actual manual bodyless wrapper census")
    item=manual["adapters"][0];a=adapted[0];decl=expected[a["id"]]
    require(item["foreign_bodyless_id"]==a["id"] and item["go_package"]==MODULE and item["go_file"]=="main.go"
        and item["go_sha256"]==sha(raw["main.go"]) and item["function"]=="probeCapability" and item["go_signature"]=="func() bool"
        and item["argument_modes"]==[] and not item["readonly_bytes"] and item["role"]=="manual"
        and item["input_rust_file"]=="probe.rs" and item["rust_sha256"]==sha(raw[HAND])
        and item["symbol"]==a["symbol"] and item["instance"]==a["instance"] and a["manual_adapter"]==1
        and item["span"]["Start"]==decl["declaration_start"] and item["span"]["End"]==decl["declaration_end"],
        "different actual checked bool bodyless ABI/physical source")
    wrapper=str(nd.rel(item["wrapper_path"]));hand=str(nd.rel(item["source_path"]))
    expected_wrapper=(
        '// Explicit manually owned Rust callable; generated ABI only.\n'
        '#[forbid(unsafe_code)]\n#[path = "manual_adapter_1_source.rs"]\nmod source;\n'
        'pub(crate) type Result0 = bool;\n'
        'const IMPLEMENTATION: fn() -> Result0 = source::invoke;\n'
        'pub(crate) fn call() -> Result0 {\n    IMPLEMENTATION()\n}\n').encode()
    require(wrapper=="src/manual_adapter_1.rs" and hand=="src/manual_adapter_1_source.rs"
        and nd.raw(out/hand)==raw[HAND] and nd.raw(out/wrapper)==expected_wrapper
        and item["wrapper_sha256"]==sha(expected_wrapper),"different exact separately owned hand bool ABI wrapper")
    mapping=nd.object_json(nd.raw(out/"go2rust-manifest.json"))
    require(mapping["backend"]=="typed-ir" and len(mapping["files"])==1,"different selected Go source mapping")
    go=mapping["files"][0]
    require(go["go"]=="main.go" and go["package"]==MODULE and go["sha256"]==sha(raw["main.go"])
        and go["rust"]==item["original_rust"] and go["role"]=="production","different actual selected Go Rust counterpart")
    counterpart=str(nd.rel(go["rust"]));nd.raw(out/counterpart)
    require(len({wrapper,hand,counterpart})==3,"different source mapping/hand ownership separation")
    return {"required":[wrapper,hand,counterpart],"source_dispositions":source,"manual":manual}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","out"):p.add_argument("--"+key,required=True,type=Path)
    a=p.parse_args();repo=a.repository;proof=a.out
    require(sys.platform=="linux" and os.uname().machine=="x86_64" and repo.resolve(strict=True)==repo and repo.is_absolute(),"different pinned host/repo")
    old=load_old(repo)
    nd=old.load_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py",old.NATIVE_HELPER_SHA,"bodyless_native_tools")
    author=old.load_helper(repo/"scripts/verify/verify-typed-ir.py",old.AUTHOR_SHA,"bodyless_author_tools")
    manual=old.load_helper(repo/"scripts/verify/verify-typed-ir-manual.py",old.MANUAL_HELPER_SHA,"bodyless_rust_tools")
    compiler=nd.regular(a.compiler);compiler_pin=nd.record(compiler)
    fixture=nd.directory(repo/"testdata/typed_ir/manual_bodyless_bool_fixture")
    raw={file:nd.raw(fixture/"consumer"/file) for file in FIXTURE}
    require({name:sha(data) for name,data in raw.items()}==FIXTURE,"different independent frozen positive source")
    revisions={name:nd.raw(fixture/"revisions"/(name+".go.txt")) for name in VARIANTS}
    require(all(sha(rawgo)==VARIANTS[name]["sha256"] for name,rawgo in revisions.items()),"different independent frozen native-valid controls")
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof) and repo not in proof.parents,"different fresh proof directory")
    proof.mkdir(mode=0o700)
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):(proof/name).mkdir()
    go=Path(shutil.which("go") or "").resolve(strict=True);goroot=nd.directory(go.parent.parent)
    go_pin=nd.record(go)
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),"TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC",
        "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"","GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),
        "GOMODCACHE":str(proof/"modcache"),"GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"","GOPROXY":"off",
        "GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","GOTELEMETRY":"off"}
    positive,baseline,spec=write_case(nd,proof,"positive",raw)
    require(nd.command(proof,"go-version",[go,"version"],positive,env)[0]==b"go version go1.26.3 linux/amd64\n","different Go profile")
    nd.command(proof,"go-telemetry-off",[go,"telemetry","off"],positive,env)
    profile=nd.effective(proof,"go-env-before",go,positive,env)
    cases=[("positive",positive,baseline,spec,EXPECTED,"")]
    variants_detail={"reached-dormant":"selected source-only foreign body is reached: go.func/v1:"+MODULE+"#dormantCapability",
        "wrong-signature":"unproved explicit selected source bodyless bool declaration: probeCapability"}
    for name,newgo in revisions.items():
        src,actual,policy=write_case(nd,proof,name,dict(raw,**{"main.go":newgo}))
        cases.append((name,src,actual,policy,VARIANTS[name]["stderr"].encode(),variants_detail[name]))
    controls=[("old-v1","go2rust-manual-adapters/v1",None,"different actual manual Go function declaration"),
        ("without-source-dispositions",SCHEMA,None,"typed-ir source package has foreign code"),
        ("stale-rust",SCHEMA,"stale-rust","different manual Rust source digest"),
        ("stale-asm",SCHEMA,"stale-asm","changed selected assembly source bytes"),
        ("stale-source",SCHEMA,"stale-source","different explicit selected bodyless source/symbol"),
        ("wrong-owner",SCHEMA,"wrong-owner","different actual manual Go package")]
    for name,schema,mutation,detail in controls:
        src,actual,policy=write_case(nd,proof,name,raw,schema,mutation)
        cases.append((name,src,actual,policy,None,detail))
    results={};failures={};receipt=None;oracle=None
    for name,src,source,policy,expected,detail in cases:
        try:
            require(nd.census(src)==old.source_map(source),"different captured source fixture")
            if expected is not None:
                stdout,stderr=nd.command(proof,name+"-go-list",[go,"list","-json","-compiled","-mod=readonly","."],src,env,timeout=600)
                selection=nd.object_json(stdout)
                require(stderr==b"" and selection["ImportPath"]==MODULE and selection["GoFiles"]==selection["CompiledGoFiles"]==["main.go"]
                        and selection["SFiles"]==["probe_amd64.s"] and selection["Module"]["Path"]==MODULE,"different actual native source/assembly input")
                for key in ("CgoFiles","IgnoredGoFiles","IgnoredOtherFiles","CFiles","CXXFiles","MFiles","HFiles","FFiles","SwigFiles","SwigCXXFiles","SysoFiles","EmbedFiles"):
                    require(not selection.get(key),"unexpected actual foreign metadata")
                exe=proof/("native-"+name)
                nd.command(proof,name+"-native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",exe,"."],src,env,timeout=600)
                pin=nd.record(exe)
                native=nd.command(proof,name+"-native-run",[exe],proof/"native-run-cwd",env,timeout=30,silent=False)
                require(native==(b"",expected) and nd.record(exe)==pin,"different actual original native output")
                if name=="positive":oracle=native
            out=proof/("generated-"+name)
            argv=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".","--tests","omit","--postprocess","none","--manual-adapters",src/PLAN,"--out",out]
            if name!="without-source-dispositions":argv.extend(("--source-dispositions",src/DISPOSITIONS))
            if detail:
                results[name]={"refusal":reject(nd,proof,name,argv,src,env,out,detail),"native_executed":expected is not None}
            else:
                nd.command(proof,name+"-translate",argv,src,env,timeout=600)
                receipt=positive_receipts(nd,out,source,policy)
                results[name]={"actual_source_binding":receipt,"native_executed":True}
            require(nd.census(src)==old.source_map(source),"actual input changed during selected translation")
        except (OSError,ValueError,RuntimeError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
            failures[name]=str(exc)
    if receipt is not None and oracle is not None and "positive" in results:
        try:
            require(nd.effective(proof,"go-env-after",go,positive,env)==profile,"different exact Go profile")
            hidden=proof/"detached-inputs";hidden.mkdir()
            for _,src,_,_,_,_ in cases:src.rename(hidden/src.name)
            for path in (proof/"modcache",proof/"gocache"):path.rename(hidden/path.name)
            out=proof/"generated-positive";selected=manual.generated_snapshot(out)
            nd.emit_json(proof/"generated-positive-snapshot.json",selected)
            require(not positive.exists() and not (proof/"modcache").exists(),"Go source/cache still at translation path")
            results["positive"]["rust"]=old.qualify_rust(nd,author,manual,proof,"positive",out,selected,receipt,oracle,old.tool_environment(nd,proof))
            require(all(nd.census(hidden/src.name)==old.source_map(source) for _,src,source,_,_,_ in cases)
                and nd.record(compiler)==compiler_pin and nd.record(go)==go_pin and manual.generated_snapshot(out)==selected,"actual final source/tool/generated custody drift")
        except (OSError,ValueError,RuntimeError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
            failures["rust"]=str(exc)
    result={"schema":"go2rust-manual-bodyless-bool-proof/v1","status":"PASS" if not failures and len(results)==len(cases) and "rust" in results["positive"] else "FAIL",
        "cases":results,"failures":failures,"compiler":compiler_pin,"old_native_replayed":False,"foreign_assembly_implementation_granted":False}
    nd.emit_json(proof/"RESULT.json",result)
    if result["status"]!="PASS":raise SystemExit(1)

if __name__=="__main__":main()
