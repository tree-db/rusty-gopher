#!/usr/bin/env python3
"""Qualify one explicitly selected live pointer-receiver method across fresh regeneration.

Reuse the immutable ordinary lifecycle and physical Rust-body helpers.
No candidate, promotion, compiler-upgrade or native-resource capability:
only a finite owned Go referent through the checked short-lived receiver
view, with actual original Go and detached Go-free Rust debug/release.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys

OLD_SHA = "c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
V4_SHA = "31865a507fc9ed62e17546ae26bfd8c8c0b8c5ff159012512e0aa15e7b411a3a"
RUNTIME_SHA = "031d2d00ec85ef2985f650817c399d3b9a2a642e974e235282faee1cdcd9bd70"
FIXTURE = {
    "consumer/go.mod": "c1f42d42f87ac0a92c9eb78fb544e9eac749d45a572e8a063d827f2cb4522142",
    "consumer/counter.go": "7b8e88a75d96ae2574a42edaadea20211613a7292cefa7335e199a355248f7e8",
    "consumer/main.go": "51369ed032c2067f17754922b872350e9caa74e9f79f806466f606a6cb9c93b1",
    "consumer/manual/counter_add.rs": "b4d45ba67ea12c5c404d97ffd15a17876da35b65549d99f962ab84f048960fd8",
    "consumer/manual/manual-adapters.json": "5afba72f243dc4db375968d43c146d5d013061dd7c9606fc0bdb05b5a8b31b9a",
    "revisions/counter-v2.go.txt": "e4d20e07cb2c46b64a520b234ad1a79cc3081c83d52b33401b8d032a2d400580",
    "revisions/manual-adapters-v2.json.txt": "e7be6982242e5cab1d7b54ed4a6c0766af228eb13131a6add49e9f15e2841c27"
}
MODULE = "example.invalid/manualpointerreceiver"
PLAN = "manual/manual-adapters.json"
HAND = "manual/counter_add.rs"
RUNTIME = "src/go_manual_receiver.rs"
MAINTENANCE = "go2rust-manual-maintenance.json"
OWNERSHIP = "go2rust-generated-ownership.json"
MODE = "pointer_receiver_readwrite_borrow"
METHOD_ABI = "4e19acd0e18664c146ca8eec9b0ef3533ab2b0c2238ce12d7286f92425416c6d"
SCALE_ABI = "614b013df5ea23f9b16614239862d8d51afcba4b7cc0bcfc67a3302a91c4c134"
BASE = b"16 36 110 8 51\n46 5 46 5 110 5 110 5\n33 73 221\n"
UPDATE = b"16 36 110 8 53\n46 5 46 5 110 5 110 5\n35 75 223\n"
_PROOF = None
_PHASE = "prerequisite"


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(name):
    return ("go.method/v1:" + MODULE + "#Counter.Add" if name == "Add"
            else "go.func/v1:" + MODULE + "#" + name)


def original_decl(raw, name):
    prefix = b"func (m *Counter) Add(" if name == "Add" else b"func Scale("
    require(raw.count(prefix) == 1, "different original checked declaration anchor")
    start = raw.index(prefix)
    end = raw.index(b"\n}", start) + 2
    body = raw.index(b"{", start, end)
    return sha(raw[start:end]), sha(raw[body:end]), start, end


def fixture_census(nd, root):
    rows = nd.census(root)
    require({name: row["sha256"] for name, row in rows.items()} == FIXTURE,
            "different immutable ordinary pointer-method fixture")
    return rows


def check_program(nd, v4, output, raw, compiler):
    common = nd.object_json(nd.raw(output / "go2rust-typed-ir.json"))
    manifest = nd.object_json(nd.raw(output / "go2rust-manifest.json"))
    require(common["backend"] == manifest["backend"] == "typed-ir"
            and common["legacy_fallback"] is False and common["packages"] == 1
            and common["files"] == 2
            and all(type(common[k]) is int and common[k] > 0 for k in ("functions","blocks","operations")),
            "different actual ordinary typed IR command")
    counterparts = {}
    require(len(manifest["files"]) == 2, "different actual original Go source census")
    for row in manifest["files"]:
        name = row["go"]
        require(name in ("counter.go","main.go") and name not in counterparts
                and row["package"] == MODULE and row["role"] == "production"
                and row["sha256"] == sha(raw[name]), "different actual original Go file ownership")
        path = str(nd.rel(row["rust"]))
        require(path.endswith(".rs") and path not in counterparts.values(), "different actual source counterpart")
        nd.raw(output / path)
        counterparts[name] = path

    report = nd.object_json(nd.raw(output / MAINTENANCE))
    keys = {"schema","entry_package","source_sha256","compiler_sha256","manual_manifest_sha256",
            "candidate_id","generated_bodies","manual_bodies","explicitly_promoted","declarations"}
    selected = [{"Path": name,"SHA256": sha(raw[name])} for name in ("go.mod","counter.go","main.go")]
    selected.append({"Path":"go.sum","SHA256":"absent"})
    selected.sort(key=lambda row:row["Path"])
    profile = {"Files":selected,"GoVersion":"go1.26.3","GoOS":"linux",
               "GoArch":"amd64","GoFlags":"","IntBits":64}
    require(set(report) == keys and report["schema"] == "go2rust-manual-maintenance/v4"
            and report["entry_package"] == MODULE and report["compiler_sha256"] == compiler["sha256"]
            and report["manual_manifest_sha256"] == sha(raw[PLAN])
            and report["source_sha256"] == sha(json.dumps(profile,separators=(",",":")).encode())
            and report["candidate_id"] == "" and report["explicitly_promoted"] == []
            and type(report["manual_bodies"]) is int and report["manual_bodies"] == 1
            and type(report["generated_bodies"]) is int and report["generated_bodies"] > 0
            and report["generated_bodies"] + report["manual_bodies"] == common["functions"],
            "different actual pointer-method report/regeneration-only scope")
    declarations = report["declarations"]
    # Pointer arguments and pointer returns in generated ordinary callers
    # are not a manually owned ABI. Only Add and the scalar Scale sibling
    # have an actual admitted stable maintenance contract in this fixture.
    require(isinstance(declarations,list)
            and [row["id"] for row in declarations] == sorted(identity(n) for n in ("Add","Scale"))
            and len({row["go_file_version"] for row in declarations}) == 1
            and all(row["go_file_version"] in ("go1.26","go1.26.0") for row in declarations),
            "different actual checked method/function declaration census")
    by_id = {row["id"]:row for row in declarations}
    rows, spans = {}, {}
    for name in ("Add","Scale"):
        row = by_id[identity(name)]
        method = name == "Add"
        decl_sha,body_sha,start,end = original_decl(raw["counter.go"],name)
        row_keys = {"id","package","function","go_file","go_sha256","go_file_version","declaration_sha256",
                    "body_sha256","signature_sha256","go_signature","argument_modes","ownership","counterpart"}
        if method:
            row_keys |= {"receiver_type","receiver_mode","rust_input","rust_sha256","wrapper_path","snapshot_path"}
        require(set(row)==row_keys and row["package"]==MODULE and row["function"]==name
                and row["go_file"]=="counter.go" and row["go_sha256"]==sha(raw["counter.go"])
                and row["declaration_sha256"]==decl_sha and row["body_sha256"]==body_sha
                and row["go_signature"]==("func(delta uint32) uint32" if method else "func(value uint32) uint32")
                and row["signature_sha256"]==(METHOD_ABI if method else SCALE_ABI)
                and row["argument_modes"]==["value"] and row["ownership"]==("manual" if method else "generated")
                and row["counterpart"]==counterparts["counter.go"]
                and (not method or (row["receiver_type"],row["receiver_mode"])==("Counter",MODE)),
                "different actual stable individual checked pointer method/scalar ABI: "+name)
        rows[name],spans[name]=row,(start,end)

    evidence=nd.object_json(nd.raw(output/"go2rust-manual-adapters.json"))
    require(set(evidence)=={"schema","manifest_path","manifest_sha256","manual_bodies",
                 "generated_concrete_instances","generated_closure_bodies","generated_package_initializers",
                 "generated_operations","manual_wrapper_operations","receiver_runtime_path","receiver_runtime_sha256","adapters"}
            and evidence["schema"]=="go2rust-manual-adapters/receipt-v4"
            and evidence["manifest_path"]==PLAN and evidence["manifest_sha256"]==sha(raw[PLAN])
            and evidence["manual_bodies"]==1 and evidence["manual_wrapper_operations"]==3
            and evidence["generated_concrete_instances"]>0 and evidence["generated_operations"]>0
            and evidence["generated_closure_bodies"]==evidence["generated_package_initializers"]==0
            and evidence["receiver_runtime_path"]==RUNTIME
            and evidence["receiver_runtime_sha256"]==RUNTIME_SHA
            and sha(nd.raw(output/RUNTIME))==RUNTIME_SHA and len(evidence["adapters"])==1,
            "different actual selected live receiver runtime/body operation receipt")
    item=evidence["adapters"][0]
    require(set(item)=={"module","go_package","go_file","go_sha256","function","receiver_type",
                "receiver_mode","go_signature","instance","symbol","span","original_rust","wrapper_path",
                "source_path","input_rust_file","rust_sha256","wrapper_sha256","argument_modes","role","readonly_bytes","receiver_borrow"}
            and item["go_package"]==MODULE and item["go_file"]=="counter.go"
            and item["go_sha256"]==sha(raw["counter.go"]) and item["function"]=="Add"
            and item["receiver_type"]=="Counter" and item["receiver_mode"]==MODE
            and item["go_signature"]==rows["Add"]["go_signature"] and item["argument_modes"]==["value"]
            and item["role"]=="manual" and item["readonly_bytes"] is False
            and item["receiver_borrow"] is True
            and item["original_rust"]==counterparts["counter.go"] and item["input_rust_file"]==Path(HAND).name
            and item["rust_sha256"]==sha(raw[HAND]) and item["module"]=="manual_adapter_1"
            and all(type(item[k]) is int and item[k]>0 for k in ("instance","symbol"))
            and set(item["span"])=={"File","Start","End"} and type(item["span"]["File"]) is int
            and item["span"]["File"]>0 and (item["span"]["Start"],item["span"]["End"])==spans["Add"],
            "different actual original pointer method source/ABI receipt")
    snapshot,wrapper=str(nd.rel(item["source_path"])),str(nd.rel(item["wrapper_path"]))
    manual=rows["Add"]
    require((snapshot,wrapper)==("src/manual_adapter_1_source.rs","src/manual_adapter_1.rs")
            and not {snapshot,wrapper,RUNTIME}&set(counterparts.values())
            and manual["rust_input"]==HAND and manual["rust_sha256"]==sha(raw[HAND])
            and manual["snapshot_path"]==snapshot and manual["wrapper_path"]==wrapper
            and nd.raw(output/snapshot)==raw[HAND],
            "different actual separate original hand source/typed receiver bridge")
    bridge=nd.raw(output/wrapper)
    carriers=re.findall(rb"(?m)^pub\(crate\) type ReceiverValue = ([^;\n]+);$",bridge)
    require(len(carriers)==1 and sha(bridge)==item["wrapper_sha256"],
            "different actual checked receiver value carrier")
    carrier=carriers[0].decode("ascii")
    require(re.fullmatch(r"(?:[A-Za-z_][A-Za-z_0-9]*::)*[A-Za-z_][A-Za-z_0-9]*",carrier),
            "different actual finite owned receiver value carrier")
    ptr=f"crate::go_memory::Ptr<{carrier}>"
    expected_bridge=(
        '// Explicit manually owned Rust callable; generated ABI only.\n'
        '#[forbid(unsafe_code)]\n#[path = "manual_adapter_1_source.rs"]\nmod source;\n'
        f'pub(crate) type ReceiverValue = {carrier};\n'
        "pub(crate) type Receiver<'a> = crate::go_manual_receiver::ReadWriteReceiver<'a, ReceiverValue>;\n"
        'pub(crate) type Arg0 = u32;\npub(crate) type Result0 = u32;\n'
        "const IMPLEMENTATION: for<'a> fn(Receiver<'a>, Arg0) -> Result0 = source::invoke;\n"
        f'pub(crate) fn call(receiver: {ptr}, a0: u32) -> Result0 {{\n'
        '    IMPLEMENTATION(crate::go_manual_receiver::ReadWriteReceiver::from_ptr(&receiver), a0)\n}\n')
    require(bridge==expected_bridge.encode(), "different actual sampled live pointer receiver wrapper")

    go_body=nd.raw(output/counterparts["counter.go"])
    caller=nd.raw(output/counterparts["main.go"])
    funcs={name:v4.rust_function(go_body,name) for name in ("Add","Scale","Combine","sample","repoint")}
    main_fn=v4.rust_function(caller,"main")
    require(len({f[0] for f in funcs.values()})==len(funcs)
            and funcs["Add"][0]==f's_{item["symbol"]}_g_Add'.encode(),
            "different actual original emitted pointer method symbol")
    for name,(_,body) in funcs.items():
        actual=re.findall(rb"crate::(manual_adapter_[0-9]+)::",body)
        require(actual==([b"manual_adapter_1"] if name=="Add" else []),
                "different actual per-method hand module caller: "+name)
    require(not re.search(rb"crate::manual_adapter_[0-9]+::",main_fn[1]),
            "actual generated caller bypasses original method symbol")
    reference=lambda body,name:len(re.findall(rb"\b"+re.escape(funcs[name][0])+rb"\b",body))
    require(reference(funcs["Combine"][1],"Add")==1 and reference(funcs["Combine"][1],"Scale")==1
            and reference(main_fn[1],"Add")==4 and reference(main_fn[1],"Scale")==3
            and reference(main_fn[1],"Combine")==1 and reference(main_fn[1],"sample")==1
            and reference(main_fn[1],"repoint")==1,
            "different actual independent generated caller/selected method references")
    sampled=lambda body:list(re.finditer(rb"\b"+re.escape(funcs["Add"][0])+rb"\(_g_receiver\.clone\(\),",body))
    sites=sampled(main_fn[1])
    require(len(sites)==4 and len(sampled(funcs["Combine"][1]))==1
            and main_fn[1].find(funcs["sample"][0])<sites[1].start()<main_fn[1].find(funcs["repoint"][0]),
            "different actual sampled pointer header before later argument rebind")
    return {"maintenance":report,"common":common,"counterparts":counterparts,"rows":rows,
            "manuals":{"Add":item},"required":sorted(set(counterparts.values())|{snapshot,wrapper,RUNTIME})}


def ownership(nd, output, selected, receipt, raw):
    report=nd.object_json(nd.raw(output/OWNERSHIP))
    rows=report["files"]
    paths=[r["path"] for r in rows]
    require(set(report)=={"schema","files"} and report["schema"]=="go2rust-generated-ownership/v1"
            and paths==sorted(set(paths)) and set(paths)==set(selected)-{OWNERSHIP},
            "different actual complete generated ownership census")
    physical_go={path:name for name,path in receipt["counterparts"].items()}
    item=receipt["manuals"]["Add"]
    hand_paths={item["source_path"]:"manual_snapshot",item["wrapper_path"]:"manual_wrapper"}
    base={"path","role","owner","bytes","sha256"}
    seen=set()
    for row in rows:
        path=str(nd.rel(row["path"]))
        data=nd.raw(output/path)
        require(type(row["bytes"]) is int and row["bytes"]==len(data) and row["sha256"]==sha(data),
                "different actual physical generated ownership digest")
        if path in physical_go:
            name=physical_go[path]
            require(set(row)==base|{"input","input_role","input_sha256"} and row["role"]=="go_counterpart"
                    and row["owner"]==MODULE and row["input"]==name and row["input_role"]=="production"
                    and row["input_sha256"]==sha(raw[name]), "different actual original Go counterpart")
        elif path in hand_paths:
            role=hand_paths[path]
            require(set(row)==base|{"input","input_sha256"} and row["role"]==role
                    and row["owner"]==identity("Add") and row["input"]==HAND
                    and row["input_sha256"]==sha(raw[HAND]) and (role!="manual_snapshot" or data==raw[HAND]),
                    "different actual stable pointer-method hand owner")
            seen.add(path)
        else:
            require(set(row)==base and row["role"]=="generated" and row["owner"]=="compiler",
                    "unexpected unowned or falsely retained manual file")
            if path==RUNTIME:
                require(row["sha256"]==RUNTIME_SHA,"different actual generated receiver runtime ownership")
    require(seen==set(hand_paths) and RUNTIME in paths,"missing actual scoped hand/receiver runtime assets")
    return report


def contract(row):
    return (row.get("receiver_type"),row.get("receiver_mode"))+tuple(
        row[k] for k in ("id","package","function","go_file","go_file_version","declaration_sha256",
                         "body_sha256","signature_sha256","go_signature","argument_modes"))


def main():
    global _PROOF,_PHASE
    parser=argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","out"):
        parser.add_argument("--"+key,required=True,type=Path)
    a=parser.parse_args()
    require(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned host")
    repo=a.repository
    require(repo.is_absolute() and repo.resolve(strict=True)==repo and repo.is_dir(),"different actual repository")
    # Keep actual protected earlier proof helpers untouched; reuse only
    # their generic source and lifecycle tools.
    import stat
    import types
    old_path=repo/"scripts/verify/qualify-typed-ir-manual-regeneration.py"
    require(old_path.resolve(strict=True)==old_path and stat.S_ISREG(old_path.lstat().st_mode),
            "different immutable lifecycle helper")
    old_raw=old_path.read_bytes()
    require(sha(old_raw)==OLD_SHA,"different immutable lifecycle helper bytes")
    old=types.ModuleType("pointer_method_lifecycle")
    old.__file__=str(old_path)
    exec(compile(old_raw,str(old_path),"exec"),old.__dict__)
    v4=old.load_helper(repo/"scripts/verify/qualify-typed-ir-manual-value-method-regeneration.py",
                       V4_SHA,"pointer_method_physical_rust_tools")
    nd=old.load_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py",
                       old.NATIVE_HELPER_SHA,"pointer_method_native_tools")
    author=old.load_helper(repo/"scripts/verify/verify-typed-ir.py",old.AUTHOR_SHA,"pointer_method_author_tools")
    manual=old.load_helper(repo/"scripts/verify/verify-typed-ir-manual.py",old.MANUAL_HELPER_SHA,"pointer_method_manual_tools")
    require(sha(nd.raw(repo/"internal/compiler/runtime/go_manual_receiver.rs"))==RUNTIME_SHA,
            "different exact checked scoped receiver runtime input")
    compiler=nd.regular(a.compiler)
    compiler_pin=nd.record(compiler)
    fixture=nd.directory(repo/"testdata/typed_ir/manual_pointer_receiver_regeneration_fixture")
    fixture_pin=fixture_census(nd,fixture)
    proof=a.out
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
            and not os.path.lexists(proof) and repo not in proof.parents,"different fresh proof directory")
    proof.mkdir(mode=0o700)
    _PROOF=proof
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):
        (proof/name).mkdir()
    source=proof/"consumer"
    shutil.copytree(fixture/"consumer",source)
    baseline={name.removeprefix("consumer/"):nd.raw(fixture/name)
              for name in FIXTURE if name.startswith("consumer/")}
    update=dict(baseline,**{"counter.go":nd.raw(fixture/"revisions/counter-v2.go.txt"),
                            PLAN:nd.raw(fixture/"revisions/manual-adapters-v2.json.txt")})
    for data in (baseline,update):
        plan=nd.object_json(data[PLAN])
        require(plan=={"schema":"go2rust-manual-adapters/v5","adapters":[{
            "package":MODULE,"go_file":"counter.go","go_sha256":sha(data["counter.go"]),
            "function":"Add","rust_file":Path(HAND).name,"rust_sha256":sha(data[HAND]),
            "args":["value"],"receiver_type":"Counter","receiver_mode":MODE}]},
            "different exact explicit pointer receiver plan")
    require(baseline[HAND]==update[HAND] and baseline["main.go"]==update["main.go"]
            and baseline["counter.go"].replace(b"return value*2 + 1",b"return value*2 + 3",1)==update["counter.go"],
            "different authored generated-only scalar sibling edit")
    go=Path(shutil.which("go") or "").resolve(strict=True)
    goroot=nd.directory(go.parent.parent)
    go_pin=nd.record(go)
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),
         "TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC",
         "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"",
         "GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),"GOMODCACHE":str(proof/"modcache"),
         "GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
         "CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"",
         "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"",
         "GONOSUMDB":"none","GOINSECURE":""}
    require(nd.command(proof,"go-version",[go,"version"],source,env)[0]
            ==b"go version go1.26.3 linux/amd64\n","different actual Go profile")
    profile=nd.effective(proof,"go-env-before",go,source,env)
    records,docs,ow,full,natives={},{},{},{},{}
    hand_pin=sha(baseline[HAND])

    def unchanged(raw):
        require(nd.census(source)==old.source_map(raw) and fixture_census(nd,fixture)==fixture_pin
                and nd.record(compiler)==compiler_pin and nd.record(go)==go_pin
                and sha(nd.raw(source/HAND))==hand_pin,
                "actual original source, user hand input, compiler, Go or fixture drift")
        for key,(path,snapshot) in records.items():
            require(manual.generated_snapshot(path)==snapshot and nd.census(path)==full[key],
                    "actual earlier generated directory changed")

    def native(key,raw,expected):
        unchanged(raw)
        binary=proof/("native-"+key)
        nd.command(proof,"native-"+key+"-build",[go,"build","-mod=readonly","-trimpath",
                   "-buildvcs=false","-o",binary,"."],source,env,timeout=600)
        pin=nd.record(binary)
        actual=nd.command(proof,"native-"+key+"-run",[binary],proof/"native-run-cwd",env,timeout=30,silent=False)
        require(actual==(b"",expected) and nd.record(binary)==pin,"different actual original Go pointer semantics")
        natives[key]=actual
        unchanged(raw)

    def generate(key,raw,previous=None):
        unchanged(raw)
        out=proof/("generated-"+key)
        require(not os.path.lexists(out),"existing generated destination")
        argv=[compiler,"translate","--backend","typed-ir","--source",source,"--package",".","--tests","omit",
              "--postprocess","none","--manual-maintain","--out",out,"--manual-adapters",source/PLAN]
        if previous is not None:
            argv.extend(("--manual-previous",records[previous][0]))
        nd.emit_json(proof/(key+"-source-before.json"),nd.census(source))
        nd.command(proof,key+"-translate",argv,source,env,timeout=600)
        receipt=check_program(nd,v4,out,raw,compiler_pin)
        snapshot=manual.generated_snapshot(out)
        actual=nd.census(out)
        owned=ownership(nd,out,actual,receipt,raw)
        old.human_report(nd,proof,key,receipt,owned,None if previous is None else ow[previous])
        records[key],full[key],docs[key],ow[key]=(out,snapshot),actual,receipt,owned
        nd.emit_json(proof/(key+"-generated-snapshot.json"),snapshot)
        nd.emit_json(proof/(key+"-ownership.json"),owned)
        nd.emit_json(proof/(key+"-source-after.json"),nd.census(source))
        unchanged(raw)
        return receipt

    _PHASE="ordinary_explicit_live_pointer_method_repeat"
    native("baseline",baseline,BASE)
    first=generate("baseline",baseline)
    repeated=generate("repeat",baseline,previous="baseline")
    require(full["baseline"]==full["repeat"] and first["rows"]==repeated["rows"],
            "same-input complete fresh regeneration drift")

    _PHASE="generated_same_file_scalar_sibling_revision"
    old.author_work(nd,source,update)
    native("updated",update,UPDATE)
    current=generate("updated",update,previous="repeat")
    require(contract(first["rows"]["Add"])==contract(current["rows"]["Add"])
            and first["rows"]["Add"]["go_sha256"]!=current["rows"]["Add"]["go_sha256"]
            and first["rows"]["Add"]["rust_sha256"]==current["rows"]["Add"]["rust_sha256"]==hand_pin,
            "actual generated sibling revision changed retained manual pointer method contract")
    require(first["rows"]["Scale"]["body_sha256"]!=current["rows"]["Scale"]["body_sha256"]
            and first["rows"]["Scale"]["signature_sha256"]==current["rows"]["Scale"]["signature_sha256"],
            "different actual generated scalar sibling revision")
    before=nd.raw(records["baseline"][0]/first["counterparts"]["counter.go"])
    after=nd.raw(records["updated"][0]/current["counterparts"]["counter.go"])
    require(v4.rust_function(before,"Scale")[1]!=v4.rust_function(after,"Scale")[1],
            "missing actual changed generated same-file sibling code")
    require(nd.effective(proof,"go-env-after",go,source,env)==profile,"different actual Go profile")

    hidden=proof/"final-detached-inputs"
    hidden.mkdir()
    for path in (source,proof/"modcache",proof/"gocache"):
        path.rename(hidden/path.name)
        require(not os.path.lexists(path),"actual original input at translation path")
    _PHASE="ordinary_actual_go_free_rust_live_pointer_method_lifecycle"
    tools=old.tool_environment(nd,proof)
    results={}
    for key in ("baseline","updated"):
        out,snapshot=records[key]
        results[key]=old.qualify_rust(nd,author,manual,proof,key,out,snapshot,docs[key],natives[key],tools)
    require(nd.census(hidden/"consumer")==old.source_map(update)
            and fixture_census(nd,fixture)==fixture_pin and nd.record(compiler)==compiler_pin
            and all(manual.generated_snapshot(path)==snapshot and nd.census(path)==full[key]
                    for key,(path,snapshot) in records.items()),
            "actual final original/user hand/generated custody drift")
    nd.emit_json(proof/"RESULT.json",{
        "schema":"go2rust-manual-live-pointer-method-regeneration/v1","status":"PASS",
        "manual_id":identity("Add"),"receiver_type":"Counter","receiver_mode":MODE,
        "receiver_abi_sha256":METHOD_ABI,"receiver_runtime_sha256":RUNTIME_SHA,
        "generated_sibling_id":identity("Scale"),"same_checked_go_file":"counter.go",
        "hand_input_sha256":hand_pin,"same_input_complete_regeneration_equal":True,
        "generated_sibling_edit_retained_manual_receiver_contract":True,"previous_outputs_retained":True,
        "actual_raw_go_and_rust_outputs_equal":True,"native_oracles":2,
        "sampled_pointer_header_and_live_shared_alias":True,"actual_nil_receiver_ordinary_result":True,
        "go_on_rust_path":False,"source_at_translation_path":False,
        "candidate_or_promotion":False,"compiler_upgrade":False,"native_resource":False,
        "compiler":compiler_pin,"rounds":results})


if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
        stop={"schema":"go2rust-manual-live-pointer-method-regeneration/stop-v1","phase":_PHASE,"reason":str(exc)}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as f:
                json.dump(stop,f,sort_keys=True,indent=2)
                f.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
