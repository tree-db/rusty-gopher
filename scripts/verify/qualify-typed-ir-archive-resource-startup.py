#!/usr/bin/env python3
"""One explicit archive+resource source/foreign-custody witness.

The selected Go assembly object is present in the native fixture only.
Generated Rust uses an exact original source counterpart and a separate
local hand resource, with no foreign implementation or provider.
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
import zipfile

OLD_SHA="c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
FIXTURE={"consumer/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"consumer/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"consumer/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"revisions/main.go.txt":[275,"005bff71fff7db7772bc2b4ab40cca5913e4ca7510d20b6e1ff087b7d655f34c"],"donor/go.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"donor/foreign.go":[215,"9e521a47171adabee85fad1868c26a23123dd16f40419138e8f0cad3dcd9f694"],"donor/foreign_amd64.s":[309,"0e0e94f9f8934aeb0776c4e41e3d82b5a6d87f6af7a87c855f93337e562daf56"],"hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"hand/ledger-accepts.rs":[257,"f53004cee32144f46953cbb17b5c0d59416f1528f2c3e1d18eab4cb5ffb973eb"],"hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"manual/startup.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"manual/manifest.json":[461,"10302bf4133a88661771fd8ce15b08625b1d43dd4a457b8280feb065a8840872"]}
MANIFEST="resource-manifest.json"
DONOR="example.test/foreign"
MODULE="neutral.example/archiveresource"
SCHEMA="go2rust-manual-local-resources/v3"
ENTRY="./cmd/probe"
EXPECTED={"positive":b"seed 5 7 12\nresource true\n","reached":b"seed 5 7 12\nresource true\nstartup true\n"}
MANIFEST_SHA="3224b7ee4df0d4fda5987c54c754a0f821ea43ea02d070cdfdbce51a4e36683d"

def require(ok,detail):
    if not ok:raise RuntimeError(detail)

def sha(raw):return hashlib.sha256(raw).hexdigest()

def load_old(repo):
    path=repo/"scripts/verify/qualify-typed-ir-manual-regeneration.py"
    require(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different pinned verifier")
    raw=path.read_bytes();require(sha(raw)==OLD_SHA,"different pinned old verifier")
    mod=types.ModuleType("archive_resource_existing_tools");mod.__file__=str(path)
    exec(compile(raw,str(path),"exec"),mod.__dict__)
    return mod

def emit_case(nd,proof,case,raw,manifest):
    root=proof/(case+"-source");root.mkdir()
    source={k.removeprefix("consumer/"):v for k,v in raw.items() if k.startswith("consumer/")}
    source.update({k:v for k,v in raw.items() if k.startswith("hand/") or k.startswith("manual/")})
    if case=="reached":source["cmd/probe/main.go"]=raw["revisions/main.go.txt"]
    source[MANIFEST]=manifest
    for name,data in source.items():
        target=root/nd.rel(name);target.parent.mkdir(parents=True,exist_ok=True);target.write_bytes(data)
    return root,source

def proxy_fixture(nd,proof,raw):
    proxy=proof/"proxy";where=proxy/"example.test/foreign/@v";where.mkdir(parents=True)
    mod=raw["donor/go.mod"]
    (where/"v1.0.0.mod").write_bytes(mod)
    (where/"v1.0.0.info").write_bytes(b'{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}\n')
    archive=where/"v1.0.0.zip"
    with zipfile.ZipFile(archive,"x",compression=zipfile.ZIP_DEFLATED) as z:
        for k,v in sorted(raw.items()):
            if k.startswith("donor/"):
                info=zipfile.ZipInfo(DONOR+"@v1.0.0/"+k.removeprefix("donor/"),date_time=(1980,1,1,0,0,0))
                info.compress_type=zipfile.ZIP_DEFLATED
                z.writestr(info,v)
    nd.emit_json(proof/"donor-proxy-pins.json",{"archive":nd.record(archive),"module":nd.record(where/"v1.0.0.mod")})
    return proxy

def selected_rows(raw):
    text=raw.decode("utf-8");decoder=json.JSONDecoder();rows=[];offset=0
    while offset<len(text):
        while offset<len(text) and text[offset].isspace():offset+=1
        if offset==len(text):break
        row,offset=decoder.raw_decode(text,offset);rows.append(row)
    require(len({r["ImportPath"] for r in rows})==len(rows),"different selected Go package identity roster")
    return {r["ImportPath"]:r for r in rows}

def assembly_object(nd,proof,tag,rows,raw,go,env,src):
    row=rows[DONOR]
    require(row["GoFiles"]==["foreign.go"] and nd.names(Path(row["Dir"]),row["CompiledGoFiles"],absolute=True)==["foreign.go"] and row["SFiles"]==["foreign_amd64.s"]
            and row["Module"]["Path"]==DONOR and row["Module"]["Version"]=="v1.0.0" and not row["Module"].get("Replace")
            and row["Module"]["GoVersion"]=="1.26.3","different exact actual module/assembly selection")
    owner=nd.directory(Path(row["Dir"]))
    for name in ("foreign.go","foreign_amd64.s","go.mod"):
        actual=nd.raw(owner/name);require(actual==raw["donor/"+name],"different actual authenticated original donor source")
    export=nd.regular(Path(row["Export"]));archive=nd.raw(export)
    require(export.is_relative_to(Path(env["GOCACHE"])) and archive.startswith(b"!<arch>\n"),"different actual selected Go export archive")
    retained=proof/(tag+"-foreign-export.a");nd.emit(retained,archive)
    # Independent actual Go tool member census, then extract physical
    # object by bounded ar header walk without executing/linking it.
    roster=nd.command(proof,tag+"-pack-list",[go,"tool","pack","t",retained],src,env)[0].decode().splitlines()
    require(roster==["__.PKGDEF","_go_.o","foreign_amd64.o"],"different exact actual Go package object roster")
    members={};at=8
    while at<len(archive):
        h=archive[at:at+60];at+=60
        require(len(h)==60 and h[58:]==b"`\n","different actual bounded archive header")
        name=h[:16].decode("ascii").rstrip(" ");n=int(h[48:58].decode("ascii").strip())
        require(name in roster and name not in members and n>0 and at+n<=len(archive),"different actual archive member")
        members[name]=archive[at:at+n];at+=n
        if n&1:
            require(archive[at:at+1]==b"\0","different actual archive pad");at+=1
    require(at==len(archive) and set(members)==set(roster),"different actual archive object extent")
    obj=proof/(tag+"-foreign_amd64.o");nd.emit(obj,members["foreign_amd64.o"])
    nm=nd.command(proof,tag+"-nm",[go,"tool","nm","-sort","name",obj],src,env)[0]
    require(b"example.test/foreign.Dormant" in nm and b"example.test/foreign.StartupCapability" in nm and b"valueTable<1>" in nm,"different actual named assembly contents")
    return {"archive":nd.record(retained),"object":nd.record(obj),"nm_sha256":sha(nm),"row":row}

def reject(nd,proof,tag,argv,src,env,out,detail):
    argv=[str(x) for x in argv];nd.emit_json(proof/(tag+".request.json"),{"argv":argv,"cwd":str(src),"environment":env})
    r=subprocess.run(argv,cwd=src,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=600,check=False)
    nd.emit(proof/(tag+".stdout"),r.stdout);nd.emit(proof/(tag+".stderr"),r.stderr)
    nd.emit_json(proof/(tag+".status.json"),{"exit":r.returncode,"stdout_sha256":sha(r.stdout),"stderr_sha256":sha(r.stderr)})
    require(r.returncode==2 and r.stdout==b"" and not os.path.lexists(out),"different actual atomic archived resource refusal")
    actual=nd.object_json(r.stderr);require(detail in actual["detail"],"different observed archived resource refusal: "+str(actual))
    return actual

def actual_receipts(nd,out,raw,manifest,object_proof):
    foreign=nd.object_json(nd.raw(out/"go2rust-archive-resource-foreign-custody.json"))
    require(foreign["schema"]=="go2rust-archived-resource-foreign-custody/v1"
            and foreign["native_linked"] is False and foreign["provider_authority"] is False
            and len(foreign["assembly_files"])==1 and len(foreign["unentered_bodyless"])==1,
            "different actual archived foreign source no-entry proof")
    file=foreign["assembly_files"][0];row=foreign["unentered_bodyless"][0]
    asm=raw["donor/foreign_amd64.s"];body=raw["donor/foreign.go"];decl=b"func Dormant() bool"
    at=body.index(decl)
    require(file["package"]==DONOR and file["assembly_go_path"]=="@modules/"+DONOR+"@v1.0.0/foreign_amd64.s"
            and file["assembly_sha256"]==sha(asm) and file["assembly_bytes"]==len(asm)
            and file["object_member"]=="foreign_amd64.o"
            and file["go_archive_sha256"]==object_proof["archive"]["sha256"]
            and file["object_sha256"]==object_proof["object"]["sha256"]
            and file["nm_stdout_sha256"]==object_proof["nm_sha256"]
            and row["id"]=="go.func/v1:"+DONOR+"#Dormant" and row["declaration_start"]==at
            and row["declaration_end"]==at+len(decl) and row["declaration_sha256"]==sha(decl),
            "different exact original assembly and object source custody")
    use=foreign["complete_actual_no_entry"]
    require(use["manifest_sha256"]==sha(manifest) and use["unentered_bodyless"]==[row]
            and use["checked_instances"]>0 and use["checked_functions"]>0 and use["checked_symbols"]>0,
            "different final actual selected no-entry graph")
    action=foreign["explicit_startup_action"];adapted=foreign["adapted_startup_bodyless"]
    spec=json.loads(manifest)["startup"]
    require(action["source"]==spec and action["native_linked"] is False and action["assembly"]==file and
            len(adapted)==1 and adapted==use["adapted_bodyless"] and adapted[0]["id"]==spec["bodyless_id"] and
            adapted[0]["declaration_sha256"]==spec["declaration_sha256"] and action["manual_symbol"]==adapted[0]["symbol"] and
            action["manual_instance"]==adapted[0]["instance"] and action["store_index"]==action["call_index"]+1 and action["global_symbol"]>0,
            "different exact original startup-only adapted source/actual Store")
    root=next(x for x in use["packages"] if x["package"]==DONOR)
    init=root["initializers"]
    at=body.index(b"7",body.index(b"var Seed"))
    require(len(init)==2 and init[0]["ordinal"]==0 and init[0]["lhs"]==["Seed"]
            and init[0]["start"]==at and init[0]["end"]==at+1 and init[0]["rhs_sha256"]==sha(b"7")
            and init[1]["ordinal"]==spec["ordinal"] and init[1]["lhs"]==[spec["variable"]] and init[1]["start"]==spec["rhs_start"] and
            init[1]["end"]==spec["rhs_end"] and init[1]["rhs_sha256"]==spec["rhs_sha256"] and
            root["init_owner_instance"]==action["initializer_instance"] and root["init_owner_symbol"]==action["initializer_symbol"] and root["explicit_inits"]==[],
            "different actual preserved original foreign-owner InitOrder")
    archive=nd.object_json(nd.raw(out/"go2rust-ordinary-archive-source.json"))
    source_rows=archive["Sources"]
    require(len(source_rows)==1 and source_rows[0]["Go"]=="@modules/"+DONOR+"@v1.0.0/foreign.go"
            and source_rows[0]["SHA256"]==sha(body),"different original archived Go source mapping")
    startup=nd.object_json(nd.raw(out/"go2rust-ordinary-archive-stock-actions.json"))
    source_order=[x["Owner"] for x in startup["Steps"] if x["Kind"]=="source"]
    require(source_order==[DONOR,MODULE+"/store",MODULE+"/cmd/probe"] and not any(x["Kind"]=="stock-action" for x in startup["Steps"]),
            "different original native lexical resource startup projection")
    resource=nd.object_json(nd.raw(out/"go2rust-manual-local-resources.json"))
    require(resource["schema"]=="go2rust-manual-local-resources/ordinary-receipt-v1"
            and resource["input_sha256"]==sha(manifest) and len(resource["operations"])==3
            and not resource["host"]["host_imports"] and not resource["stock_startup_ranges"],
            "different actual resource wrapper/startup ownership")
    expected={x["role"]:x for x in json.loads(manifest)["resources"][0]["source"]["operations"]}
    emitted={x["role"]:x for x in resource["operations"]}
    require(len(emitted)==len(resource["operations"]) and set(emitted)==set(expected),"different exact resource operation role roster")
    required=set()
    for role,spec in expected.items():
        x=emitted[role]
        require(x["owner"]=="ledger" and x["role"]==spec["role"] and x["mode"]==spec["mode"]
                and x["go_file"]==spec["go_file"] and x["go_sha256"]==spec["go_sha256"]
                and x["declaration_sha256"]==spec["declaration_sha256"] and x["body_sha256"]==spec["body_sha256"]
                and x["function_symbol"]>0 and x["instance"]>0 and not x["callbacks"],"different actual hand resource declaration/ABI")
        w,h=x["wrapper"],x["hand_snapshot"]
        require(w!=h and sha(nd.raw(out/nd.rel(w)))==x["wrapper_sha256"]
                and nd.raw(out/nd.rel(h))==raw[spec["rust_file"]],"different physical generated wrapper and authored hand")
        required.update((w,h))
    require(resource["host"]["explicit_archived_bodyless_startup"]==action,"different actual ordinary resource startup proof")
    manual=nd.object_json(nd.raw(out/"go2rust-manual-adapters.json"))
    require(manual["schema"]=="go2rust-manual-bodyless-adapters/receipt-v1" and manual["manifest_path"]=="manual/manifest.json"
            and manual["manifest_sha256"]==sha(raw["manual/manifest.json"]) and manual["manual_bodies"]==1 and len(manual["adapters"])==1,
            "different actual explicit startup hand ABI manifest")
    adapter=manual["adapters"][0]
    require(adapter["foreign_bodyless_id"]==spec["bodyless_id"] and adapter["go_file"]==spec["go_file"] and
            adapter["go_sha256"]==spec["go_sha256"] and adapter["go_signature"]=="func() bool" and adapter["argument_modes"]==[] and
            adapter["symbol"]==action["manual_symbol"] and adapter["instance"]==action["manual_instance"] and adapter["rust_sha256"]==sha(raw["manual/startup.rs"]),
            "different exact original startup-only bool ABI")
    w,src=adapter["wrapper_path"],adapter["source_path"]
    require(nd.raw(out/nd.rel(src))==raw["manual/startup.rs"] and sha(nd.raw(out/nd.rel(w)))==adapter["wrapper_sha256"],
            "different actual separate original hand and safe ABI wrapper")
    require(b"const IMPLEMENTATION: fn() -> Result0 = source::invoke;" in nd.raw(out/nd.rel(w)),
            "missing actual typed startup hand callable")
    required.update((w,src))
    mapped=nd.object_json(nd.raw(out/"go2rust-manifest.json"))
    source_map={"cmd/probe/main.go":raw["consumer/cmd/probe/main.go"],"store/ledger.go":raw["consumer/store/ledger.go"],
                "@modules/"+DONOR+"@v1.0.0/foreign.go":raw["donor/foreign.go"]}
    require(mapped["backend"]=="typed-ir" and {x["go"] for x in mapped["files"]}==set(source_map)
            and len(mapped["files"])==3,"different exact source file-for-file mapping")
    for x in mapped["files"]:
        require(x["sha256"]==sha(source_map[x["go"]]) and x["role"]=="production","different mapped source bytes")
        required.add(x["rust"]);nd.raw(out/nd.rel(x["rust"]))
    require(all(not f.is_file() or f.suffix not in (".a",".o",".s",".go") for f in out.rglob("*")),
            "foreign or Go compilation inputs copied to Rust output")
    return {"required":sorted(required),"foreign":foreign,"archive":archive,"resource":resource,"startup":startup}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","out"):p.add_argument("--"+key,required=True,type=Path)
    a=p.parse_args();repo=a.repository;proof=a.out
    require(sys.platform=="linux" and os.uname().machine=="x86_64" and repo.resolve(strict=True)==repo and repo.is_absolute(),"different pinned host/repo")
    old=load_old(repo)
    nd=old.load_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py",old.NATIVE_HELPER_SHA,"archive_resource_native")
    author=old.load_helper(repo/"scripts/verify/verify-typed-ir.py",old.AUTHOR_SHA,"archive_resource_author")
    manual=old.load_helper(repo/"scripts/verify/verify-typed-ir-manual.py",old.MANUAL_HELPER_SHA,"archive_resource_rust")
    compiler=nd.regular(a.compiler);compiler_pin=nd.record(compiler)
    prior_fixture=nd.directory(repo/"testdata/typed_ir/archive_resource_foreign_neutral")
    fixture=nd.directory(repo/"testdata/typed_ir/archive_resource_startup_neutral")
    distinct={"donor/foreign.go","donor/foreign_amd64.s","revisions/main.go.txt","manual/startup.rs","manual/manifest.json"}
    raw={name:nd.raw((fixture if name in distinct else prior_fixture)/nd.rel(name)) for name in FIXTURE}
    require(all([len(v),sha(v)]==FIXTURE[k] for k,v in raw.items()),"different independent frozen source/hand bytes")
    manifest=nd.raw(fixture/"resource-manifest.json.txt");require(sha(manifest)==MANIFEST_SHA,"different exact resource manifest")
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof) and repo not in proof.parents,"different fresh proof directory")
    proof.mkdir(mode=0o700)
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):(proof/name).mkdir()
    go=Path(shutil.which("go") or "").resolve(strict=True);goroot=nd.directory(go.parent.parent);go_pin=nd.record(go)
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),"TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC",
         "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"on","GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),
         "GOMODCACHE":str(proof/"modcache"),"GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
         "CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off",
         "GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","GOTELEMETRY":"off"}
    proxy=proxy_fixture(nd,proof,raw)
    cases={tag:emit_case(nd,proof,tag,raw,manifest) for tag in EXPECTED}
    first=cases["positive"][0]
    require(nd.command(proof,"go-version",[go,"version"],first,env)[0]==b"go version go1.26.3 linux/amd64\n","different actual pinned Go SDK")
    nd.command(proof,"go-telemetry-off",[go,"telemetry","off"],first,env)
    profile=nd.effective(proof,"go-env-before",go,first,env)
    results={};failures={};oracle=None;receipt=None
    for tag,(src,source) in cases.items():
        try:
            local=dict(env,GOPROXY=proxy.as_uri())
            nd.command(proof,tag+"-download",[go,"mod","download","all"],src,local)
            source["go.sum"]=nd.raw(src/"go.sum")
            require(nd.census(src)==old.source_map(source),"different exact staged original source/hand")
            rows=selected_rows(nd.command(proof,tag+"-go-list",[go,"list","-mod=readonly","-deps","-export","-compiled","-json",ENTRY],src,env)[0])
            require({k for k,v in rows.items() if not v.get("Standard",False)}=={DONOR,MODULE+"/store",MODULE+"/cmd/probe"},"different actual source selection closure")
            obj=assembly_object(nd,proof,tag,rows,raw,go,env,src)
            binary=proof/("native-"+tag)
            nd.command(proof,tag+"-native-build",[go,"build","-mod=readonly","-o",binary,ENTRY],src,env)
            output=nd.command(proof,tag+"-native-run",[binary],proof/"native-run-cwd",env,silent=False)
            require(output==(b"",EXPECTED[tag]),"different independent expected native output")
            results[tag]={"native":nd.record(binary),"source_object":obj}
            out=proof/("generated-"+tag)
            args=[compiler,"translate","--backend","typed-ir","--source",src,"--package",ENTRY,"--tests","omit","--postprocess","none","--manual-local-resources",src/MANIFEST,"--manual-adapters",src/"manual/manifest.json","--out",out]
            if tag=="reached":
                results[tag]["refusal"]=reject(nd,proof,tag+"-translate",args,src,env,out,"explicit archived resource startup bodyless call is used outside its original root")
            else:
                nd.command(proof,tag+"-translate",args,src,env,timeout=600)
                selected=manual.generated_snapshot(out);nd.emit_json(proof/"generated-positive-snapshot.json",selected)
                receipt=actual_receipts(nd,out,raw,manifest,obj)
                results[tag]["actual_emission"]=receipt;oracle=output
            require(nd.census(src)==old.source_map(source),"different actual final source custody")
        except (OSError,RuntimeError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
            failures[tag]=str(exc)
            for label in ("translate","native-build","nm"):
                stop=proof/(tag+"-"+label+".stderr")
                if stop.is_file():print("ACTUAL_ARCHIVE_RESOURCE_STOP",json.dumps({"case":tag,"phase":label,"sha256":sha(stop.read_bytes()),"detail":stop.read_bytes()[:1400].decode("utf-8","replace")}))
    # New compiler-only adverse manifest checks use the already exact
    # native-valid source. Do not repeat either native workload.
    for tag,mutator,expected in (
        ("stale-root",lambda v:v["startup"].__setitem__("rhs_sha256","0"*64),"unproved exact archived resource startup-only source call"),
        ("wrong-order",lambda v:v["startup"].__setitem__("ordinal",0),"unproved exact archived resource startup-only source call"),
        ("old-profile",lambda v:(v.__setitem__("schema","go2rust-manual-local-resources/v2"),v.pop("startup")),"standalone local resources require fresh ordinary"),
    ):
        try:
            src=first;value=json.loads(manifest);mutator(value)
            path=src/(tag+".json");body=(json.dumps(value,indent=2)+"\n").encode();path.write_bytes(body)
            nd.emit(proof/(tag+"-manifest.json"),body)
            out=proof/("generated-"+tag)
            args=[compiler,"translate","--backend","typed-ir","--source",src,"--package",ENTRY,"--tests","omit","--postprocess","none",
                  "--manual-local-resources",path,"--manual-adapters",src/"manual/manifest.json","--out",out]
            results[tag]=reject(nd,proof,tag,args,src,env,out,expected)
        except (OSError,RuntimeError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:failures[tag]=str(exc)
        finally:
            if path.is_file():path.unlink()
    if receipt is not None and oracle is not None:
        try:
            require(nd.effective(proof,"go-env-after",go,first,env)==profile,"different actual source Go profile after translation")
            hidden=proof/"detached-inputs";hidden.mkdir()
            for src,_ in cases.values():src.rename(hidden/src.name)
            for name in ("gocache","modcache","proxy"):(proof/name).rename(hidden/name)
            out=proof/"generated-positive"
            require(not first.exists() and not (proof/"modcache").exists(),"original Go source/cache still at translation path")
            selected=manual.generated_snapshot(out)
            results["positive"]["rust"]=old.qualify_rust(nd,author,manual,proof,"positive",out,selected,receipt,oracle,old.tool_environment(nd,proof))
            require(all(nd.census(hidden/src.name)==old.source_map(source) for src,source in cases.values())
                    and nd.record(compiler)==compiler_pin and nd.record(go)==go_pin and manual.generated_snapshot(out)==selected,
                    "changed final original/Go/hand/generated custody")
        except (OSError,RuntimeError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:failures["rust"]=str(exc)
    result={"schema":"rg-explicit-archive-resource-startup-only-bodyless-proof/v1","status":"PASS" if not failures and
            "rust" in results.get("positive",{}) and "refusal" in results.get("reached",{}) and all(k in results for k in ("stale-root","wrong-order","old-profile")) else "FAIL",
            "cases":results,"failures":failures,"compiler":compiler_pin,"native_source_cases":sum((proof/(tag+"-native-run.status.json")).is_file() for tag in EXPECTED),"previous_native_replay":False,
            "foreign_native_linked_in_rust":False,"ordinary_resource_manual_code":True,"actual_original_treedb_reader":False}
    nd.emit_json(proof/"RESULT.json",result)
    print("ACTUAL_ARCHIVE_RESOURCE_RESULT",json.dumps({"status":result["status"],"failures":failures},sort_keys=True))
    if result["status"]!="PASS":raise SystemExit(1)

if __name__=="__main__":main()
