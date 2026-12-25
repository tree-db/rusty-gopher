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
FIXTURE={"consumer/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"consumer/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"consumer/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"revisions/main.go.txt":[265,"9b6655ef6d0ed1abd7d806d6b0dc95df11f41fc2085494e49a4b630ffd54294d"],"donor/go.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"donor/foreign.go":[109,"87a50be339926ed6fbfd61eb3b9e382d225f0803322cbd3c328bec5b0d316b5b"],"donor/foreign_amd64.s":[239,"71dee200115c642fa0741a6d17b6d977d726995fae9f640f47b500bdc55c5eb5"],"hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"hand/ledger-accepts.rs":[252,"262f72b204f6aa33e247d438bb0c514775b02a9973771ea9c76764e250e0b17e"],"hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"]}
MANIFEST="resource-manifest.json"
DONOR="example.test/foreign"
MODULE="neutral.example/archiveresource"
SCHEMA="go2rust-manual-local-resources/v2"
ENTRY="./cmd/probe"
EXPECTED={"positive":b"seed 5 7 12\nresource true\n","reached":b"seed 5 7 12\nresource true\ndormant true\n"}
MANIFEST_SHA="a084dafecf148912efab99947cdbfb4f2cc1782af489b7303b63d205d24a784a"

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
    source.update({k:v for k,v in raw.items() if k.startswith("hand/")})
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
    require(b"example.test/foreign.Dormant" in nm and b"valueTable<1>" in nm,"different actual named assembly contents")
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
    root=next(x for x in use["packages"] if x["package"]==DONOR)
    init=root["initializers"]
    at=body.index(b"7",body.index(b"var Seed"))
    require(len(init)==1 and init[0]["ordinal"]==0 and init[0]["lhs"]==["Seed"]
            and init[0]["start"]==at and init[0]["end"]==at+1 and init[0]["rhs_sha256"]==sha(b"7")
            and root["init_owner_instance"]>0 and root["init_owner_symbol"]>0 and root["explicit_inits"]==[],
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
    fixture=nd.directory(repo/"testdata/typed_ir/archive_resource_foreign_neutral")
    raw={name:nd.raw(fixture/nd.rel(name)) for name in FIXTURE}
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
            args=[compiler,"translate","--backend","typed-ir","--source",src,"--package",ENTRY,"--tests","omit","--postprocess","none","--manual-local-resources",src/MANIFEST,"--out",out]
            if tag=="reached":
                results[tag]["refusal"]=reject(nd,proof,tag+"-translate",args,src,env,out,"archived resource foreign body is reached: go.func/v1:"+DONOR+"#Dormant")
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
    # Existing v1 never opts into archived source/resource coexistence.
    # No new native workload; change only the explicit manifest version
    # for an independent compiler-only atomic refusal after actual source custody.
    try:
        src=first
        old_manifest=json.loads(manifest);old_manifest["schema"]="go2rust-manual-local-resources/v1"
        old_path=src/"old-manifest.json";old_bytes=(json.dumps(old_manifest,indent=2)+"\n").encode();old_path.write_bytes(old_bytes)
        nd.emit(proof/"old-profile-manifest.json",old_bytes)
        out=proof/"generated-old-profile"
        args=[compiler,"translate","--backend","typed-ir","--source",src,"--package",ENTRY,"--tests","omit","--postprocess","none","--manual-local-resources",old_path,"--out",out]
        results["old-profile"]=reject(nd,proof,"old-profile",args,src,env,out,"typed-ir source package has foreign code: "+DONOR)
        old_path.unlink()
    except (OSError,RuntimeError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:failures["old-profile"]=str(exc)
    finally:
        old_path=first/"old-manifest.json"
        if old_path.is_file():old_path.unlink()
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
    result={"schema":"rg-explicit-archive-resource-foreign-custody-proof/v1","status":"PASS" if not failures and
            "rust" in results.get("positive",{}) and "refusal" in results.get("reached",{}) and "old-profile" in results else "FAIL",
            "cases":results,"failures":failures,"compiler":compiler_pin,"native_source_cases":2,"previous_native_replay":False,
            "foreign_native_linked_in_rust":False,"ordinary_resource_manual_code":True,"actual_original_treedb_reader":False}
    nd.emit_json(proof/"RESULT.json",result)
    print("ACTUAL_ARCHIVE_RESOURCE_RESULT",json.dumps({"status":result["status"],"failures":failures},sort_keys=True))
    if result["status"]!="PASS":raise SystemExit(1)

if __name__=="__main__":main()
