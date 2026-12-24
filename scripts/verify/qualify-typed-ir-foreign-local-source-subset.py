#!/usr/bin/env python3
"""Qualify the explicit ordinary generated local unentered-assembly scope.

Only the positive original ordinary command has native and Go-free Rust
debug/release execution. The two separately valid-Go foreign crossings
are compiler-only refusals; neither negative native program is built or
run. Exact original source, bodyless/assembly inventory and hand source
are retained and no whole source file or initialization is silently lost.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import types

OLD_SHA="c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
V4_SHA="31865a507fc9ed62e17546ae26bfd8c8c0b8c5ff159012512e0aa15e7b411a3a"
FIXTURE={
    "consumer/go.mod": "276bd95bbcc790bd01e50caad01b5d57ac686843beebfbd4ecd5e92c64fcbdf1",
    "consumer/arith.go": "f772d0beb43adbd28b1e1eb0617b2b4ac4da660574b1c39912ae90bb4fbaab53",
    "consumer/main.go": "21b519171c6b27412ec673e22f6f891b4e94ebcb6685a4dfd806a4ce05554626",
    "consumer/foreign_amd64.s": "538efc6e66cc30a46dc1487c99692df16e405c77f467281efa2fbbe58bc2f234",
    "consumer/manual/manual_word.rs": "8cbe6647902c963843296c46e4a60178787cf4f0064ed5f0a7c1f5a807b1b42a",
    "consumer/manual/manual-adapters.json": "53e95fd945643ab237fa798fc66273a8421200746769b90f500f5069e3abb0e0",
    "consumer/source-dispositions.json": "dff676269e2e6434f6028d45266254e77ff22ea5031102b6a7775f9f6c377f3e",
    "revisions/direct-crossing-arith.go.txt": "9d6ee883b046031c57df6e976ee99018c56b035bfac85a41658f87fd766d6fe1",
    "revisions/direct-crossing-manual-adapters.json.txt": "e0a29b361481cf7c0bb747e150388f5a29490f3a5afc563e3ed8c814c2aa5ec4",
    "revisions/direct-crossing-source-dispositions.json.txt": "7379c113580a031ccf799bfc8e795a7aa87985c1d55c907ab56ea5539ca007f3",
    "revisions/initializer-crossing-arith.go.txt": "00b4cde41cc35d3c0b76f73bd651426616b870bc3dae5d50368332592458cdb5",
    "revisions/initializer-crossing-manual-adapters.json.txt": "ba8ef182ad596907a1ba5572439072a406c6ddfaa8c58e4618e4d16886d16cbd",
    "revisions/initializer-crossing-source-dispositions.json.txt": "97be3aea0421bbdeeae6ee345374b7174e53e85440cfdbabc6523790be1c87a6",
    "author-source-contract.json": "745feee47e4fcc9c9de3086c44660d177cab3f27e3781d8037189ea747c3ed2f"
}
MODULE="example.invalid/foreignsubset"
TARGET="go.func/v1:"+MODULE+"#dormantWord"
PLAN="manual/manual-adapters.json"
HAND="manual/manual_word.rs"
DISPOSITIONS="source-dispositions.json"
RECEIPT="go2rust-source-dispositions.json"
EXPECTED=b"35 22 47\n"
_PROOF=None
_PHASE="prerequisite"


def require(ok,detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def fixture_census(nd,root):
    rows=nd.census(root)
    require({name:row["sha256"] for name,row in rows.items()}==FIXTURE,"different exact neutral foreign source fixture")
    return rows


def load_old(repo):
    path=repo/"scripts/verify/qualify-typed-ir-manual-regeneration.py"
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
            "different immutable previous ordinary lifecycle helper")
    raw=path.read_bytes()
    require(sha(raw)==OLD_SHA,"different immutable previous ordinary lifecycle helper bytes")
    old=types.ModuleType("foreign_subset_lifecycle_tools")
    old.__file__=str(path)
    exec(compile(raw,str(path),"exec"),old.__dict__)
    return old


def check_policy(nd, raw):
    data=nd.object_json(raw[DISPOSITIONS])
    body=raw["arith.go"]
    decl=b"func dormantWord() uint64"
    noescape=b"//go:noescape"
    d=body.index(decl);q=body.index(noescape)
    require(data=={"schema":"go2rust-selected-source-dispositions/v1","packages":[{
        "go_package":MODULE,"disposition":"generated_unentered_assembly",
        "assembly_files":[{"file":"foreign_amd64.s","bytes":len(raw["foreign_amd64.s"]),
                           "sha256":sha(raw["foreign_amd64.s"])}],
        "bodyless_functions":[{"id":TARGET,"go_file":"arith.go","go_sha256":sha(body),
            "declaration_start":d,"declaration_end":d+len(decl),"declaration_sha256":sha(decl),
            "asm_symbol":"·dormantWord(SB)","directive_start":q,"directive_end":q+len(noescape),
            "directive_sha256":sha(noescape)}]}]},
        "different actual independent authored source-only foreign declaration policy")
    manual=nd.object_json(raw[PLAN])
    require(manual=={"schema":"go2rust-manual-adapters/v1","adapters":[{
        "package":MODULE,"go_file":"arith.go","go_sha256":sha(body),"function":"ManualWord",
        "rust_file":"manual_word.rs","rust_sha256":sha(raw[HAND]),"args":["value"]}]},
        "different actual independent hand body ownership input")
    return data


def check_native_selection(nd,proof,go,source,env):
    stdout,stderr=nd.command(proof,"positive-go-list",[go,"list","-json","-compiled","-mod=readonly","."],
                             source,env,timeout=600)
    require(stderr==b"","different complete actual native source selection stderr")
    row=nd.object_json(stdout)
    require(row["ImportPath"]==MODULE and row["Name"]=="main" and row["Dir"]==str(source)
            and row["GoFiles"]==row["CompiledGoFiles"]==["arith.go","main.go"]
            and row["SFiles"]==["foreign_amd64.s"] and row["Module"]["Path"]==MODULE
            and row["Module"]["GoVersion"]=="1.26.0" and row["Module"]["Main"] is True
            and row.get("DefaultGODEBUG","")==""
            and not row.get("Error") and not row.get("DepsErrors") and not row.get("Incomplete"),
            "different exact actual ordinary selected Go/assembly source")
    for key in ("CgoFiles","IgnoredGoFiles","IgnoredOtherFiles","CFiles","CXXFiles","HFiles","MFiles",
                "FFiles","SwigFiles","SwigCXXFiles","SysoFiles","EmbedFiles","TestGoFiles","XTestGoFiles"):
        require(not row.get(key),"unexpected actual selected foreign/source role: "+key)
    return row


def check_source_dispositions(nd,out,raw,policy,author_contract,header_pin):
    receipt=nd.object_json(nd.raw(out/RECEIPT))
    require(set(receipt)=={"schema","source","proof","unentered_assembly","whole_init_order_preserved",
                           "foreign_implementation_generated","provider_grant"}
            and receipt["schema"]=="go2rust-source-dispositions-receipt/v1"
            and receipt["unentered_assembly"] is True
            and receipt["whole_init_order_preserved"] is True
            and receipt["foreign_implementation_generated"] is False
            and receipt["provider_grant"] is False,
            "different actual explicit unentered foreign source ownership claims")
    selected=[{"go_package":MODULE,"file":name,"bytes":len(raw[name]),"sha256":sha(raw[name])}
              for name in ("arith.go","main.go")]
    want={"schema":"go2rust-selected-source-dispositions/receipt-v1",
          "manifest_path":DISPOSITIONS,"manifest_sha256":sha(raw[DISPOSITIONS]),
          "go_version":"go1.26.3","go_os":"linux","go_arch":"amd64","go_amd64":"v1",
          "selected_go_files":selected,"packages":policy["packages"],"textflag_header":header_pin}
    require(receipt["source"]==want,"different actual original full selected Go/assembly/bodyless/source-disposition custody")
    proof=receipt["proof"]
    require(set(proof)=={"manifest_sha256","unentered_bodyless","checked_instances","checked_callable_references",
                         "checked_symbols","checked_functions","checked_dynamic_types","packages"}
            and proof["manifest_sha256"]==sha(raw[DISPOSITIONS]),
            "different actual final checked no-entry proof identity")
    bodyless=author_contract["positive"]["bodyless"]
    declaration=bodyless["declaration"]
    require(proof["unentered_bodyless"]==[{
                "id":TARGET,"package":MODULE,"go_file":bodyless["go_file"],
                "declaration_start":declaration["start"],"declaration_end":declaration["end"],
                "declaration_sha256":declaration["sha256"]}],
            "different actual original unentered bodyless declaration proof")
    for key in ("checked_instances","checked_callable_references","checked_symbols","checked_functions"):
        require(type(proof[key]) is int and proof[key]>0,"missing actual checked source/graph/IR inventory: "+key)
    require(type(proof["checked_dynamic_types"]) is int and proof["checked_dynamic_types"]>=0,
            "different actual checked dynamic type inventory")
    packages=proof["packages"]
    require(isinstance(packages,list) and len(packages)==1,
            "different actual complete original generated owner inventory")
    package=packages[0]
    require(set(package)=={"package","globals","initializers","explicit_inits","init_owner_instance","init_owner_symbol"}
            and package["package"]==MODULE and package["globals"]==["observedBias","dormantBias"]
            and package["explicit_inits"]==[]
            and all(type(package[k]) is int and package[k]>0 for k in ("init_owner_instance","init_owner_symbol")),
            "different actual full original generated package/global/initializer owner")
    expected_rows=[]
    for ordinal,row in enumerate(author_contract["positive"]["actual_original_init_order_candidates"]):
        rhs=row["rhs"]
        expected_rows.append({"ordinal":ordinal,"go_file":"arith.go","start":rhs["start"],"end":rhs["end"],
                              "rhs_sha256":rhs["sha256"],"lhs":[row["var"]]})
    require(package["initializers"]==expected_rows,
            "different actual complete ordered original InitOrder, including unused scalar global")
    return receipt


def check_positive(nd,v4,out,raw,policy,author_contract,header_pin):
    common=nd.object_json(nd.raw(out/"go2rust-typed-ir.json"))
    mapping=nd.object_json(nd.raw(out/"go2rust-manifest.json"))
    require(common["backend"]==mapping["backend"]=="typed-ir" and common["legacy_fallback"] is False
            and common["packages"]==1 and common["files"]==2 and common["package_initializers"]==1
            and common["functions"]==5 and all(type(common[k]) is int and common[k]>0 for k in ("blocks","operations")),
            "different actual complete generated/manual/initializer source graph")
    rows=mapping["files"]
    require(len(rows)==2,"different actual original selected Go counterpart census")
    counterpart={}
    for row in rows:
        name=row["go"]
        require(name in ("arith.go","main.go") and name not in counterpart and row["package"]==MODULE
                and row["role"]=="production" and row["sha256"]==sha(raw[name]),
                "different actual original checked source counterpart")
        path=str(nd.rel(row["rust"]))
        require(path.endswith(".rs") and path not in counterpart.values(),"different actual emitted counterpart")
        nd.raw(out/path)
        counterpart[name]=path
    receipt=check_source_dispositions(nd,out,raw,policy,author_contract,header_pin)
    manual=nd.object_json(nd.raw(out/"go2rust-manual-adapters.json"))
    require(set(manual)=={"schema","manifest_path","manifest_sha256","manual_bodies",
                "generated_concrete_instances","generated_closure_bodies","generated_package_initializers",
                "generated_operations","manual_wrapper_operations","adapters"}
            and manual["schema"]=="go2rust-manual-adapters/receipt-v1"
            and manual["manifest_path"]==PLAN and manual["manifest_sha256"]==sha(raw[PLAN])
            and manual["manual_bodies"]==1 and type(manual["generated_concrete_instances"]) is int
            and manual["generated_concrete_instances"]>=3
            and manual["generated_closure_bodies"]==0 and manual["generated_package_initializers"]==1
            and common["functions"]==manual["manual_bodies"]+manual["generated_concrete_instances"]+
                manual["generated_closure_bodies"]+manual["generated_package_initializers"]
            and receipt["proof"]["checked_functions"]==common["functions"]
            and manual["manual_wrapper_operations"]==2 and manual["generated_operations"]>0
            and len(manual["adapters"])==1,
            "different actual original generated/hand/initializer operation census")
    item=manual["adapters"][0]
    body=raw["arith.go"]
    start=body.index(b"func ManualWord(")
    end=body.index(b"\n}",start)+2
    require(set(item)=={"module","go_package","go_file","go_sha256","function","go_signature",
                        "instance","symbol","span","original_rust","wrapper_path","source_path","input_rust_file",
                        "rust_sha256","wrapper_sha256","argument_modes","role","readonly_bytes"}
            and item["module"]=="manual_adapter_1" and item["go_package"]==MODULE
            and item["go_file"]=="arith.go" and item["go_sha256"]==sha(body)
            and item["function"]=="ManualWord" and item["go_signature"]=="func(value uint32) uint32"
            and item["argument_modes"]==["value"] and item["role"]=="manual" and item["readonly_bytes"] is False
            and item["original_rust"]==counterpart["arith.go"] and item["input_rust_file"]==Path(HAND).name
            and item["rust_sha256"]==sha(raw[HAND])
            and all(type(item[k]) is int and item[k]>0 for k in ("instance","symbol"))
            and set(item["span"])=={"File","Start","End"} and item["span"]["File"]>0
            and (item["span"]["Start"],item["span"]["End"])==(start,end),
            "different actual checked original individual manual body")
    snapshot,wrapper=str(nd.rel(item["source_path"])),str(nd.rel(item["wrapper_path"]))
    require((snapshot,wrapper)==("src/manual_adapter_1_source.rs","src/manual_adapter_1.rs")
            and not {snapshot,wrapper}&set(counterpart.values()) and nd.raw(out/snapshot)==raw[HAND],
            "different actual separate hand implementation/module")
    bridge=nd.raw(out/wrapper)
    expected_bridge=(
        '// Explicit manually owned Rust callable; generated ABI only.\n'
        '#[forbid(unsafe_code)]\n#[path = "manual_adapter_1_source.rs"]\nmod source;\n'
        'pub(crate) type Arg0 = u32;\npub(crate) type Result0 = u32;\n'
        'const IMPLEMENTATION: fn(Arg0) -> Result0 = source::invoke;\n'
        'pub(crate) fn call(a0: u32) -> Result0 {\n    IMPLEMENTATION(a0)\n}\n')
    require(bridge==expected_bridge.encode() and sha(bridge)==item["wrapper_sha256"],
            "different actual original manual scoped scalar ABI")
    arith=nd.raw(out/counterpart["arith.go"])
    main=nd.raw(out/counterpart["main.go"])
    funcs={name:v4.rust_function(arith,name) for name in ("Fold","ManualWord","combine")}
    main_fn=v4.rust_function(main,"main")
    require(funcs["ManualWord"][0]==f's_{item["symbol"]}_g_ManualWord'.encode()
            and len({v[0] for v in funcs.values()})==3,"different actual original generated/manual function symbols")
    for name,(_,code) in funcs.items():
        refs=re.findall(rb"crate::(manual_adapter_[0-9]+)::",code)
        require(refs==([b"manual_adapter_1"] if name=="ManualWord" else []),
                "different actual original individual hand source call")
    require(not re.search(rb"crate::manual_adapter_[0-9]+::",main_fn[1]),
            "actual generated main bypasses original manual body wrapper")
    ref=lambda code,name:len(re.findall(rb"\b"+re.escape(funcs[name][0])+rb"\b",code))
    require(ref(funcs["combine"][1],"Fold")==ref(funcs["combine"][1],"ManualWord")==1
            and ref(main_fn[1],"Fold")==ref(main_fn[1],"ManualWord")==ref(main_fn[1],"combine")==1,
            "different actual generated caller and individual body ownership")
    for name in nd.census(out):
        if name.endswith(".rs"):
            code=nd.raw(out/name)
            require(not re.search(rb"\bs_[0-9]+_g_dormantWord\b",code),
                    "unentered bodyless declaration received actual emitted Rust callable")
    return {"required":sorted(set(counterpart.values())|{snapshot,wrapper}),
            "source_dispositions":receipt,"manual_asset":item,"common":common,"counterparts":counterpart}


def check_reject(nd,proof,tag,argv,source,env,out,author_contract):
    argv=[str(v) for v in argv]
    nd.emit_json(proof/(tag+".request.json"),{"argv":argv,"cwd":str(source),"environment":env})
    try:
        r=subprocess.run(argv,cwd=source,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,
                         stderr=subprocess.PIPE,timeout=600,check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof/(tag+".stdout"),exc.stdout or b"")
        nd.emit(proof/(tag+".stderr"),exc.stderr or b"")
        nd.emit_json(proof/(tag+".status.json"),{"timed_out":True})
        raise
    nd.emit(proof/(tag+".stdout"),r.stdout)
    nd.emit(proof/(tag+".stderr"),r.stderr)
    nd.emit_json(proof/(tag+".status.json"),{"exit":r.returncode,"stdout_sha256":sha(r.stdout),
                 "stderr_sha256":sha(r.stderr)})
    reject=nd.object_json(r.stderr)
    require(r.returncode==2 and r.stdout==b"" and not os.path.lexists(out)
            and set(reject)=={"code","path","line","column","detail"},
            "different actual compiler-only foreign crossing refusal")
    case=("direct_crossing" if tag=="direct-crossing" else "initializer_crossing")
    call=author_contract[case]["actual_original_call"]
    span=call["span"]
    physical=str(source/call["source_file"])
    require(reject["code"]=="typed-ir-unsupported"
            and reject["path"] in (call["source_file"],physical)
            and (reject["line"],reject["column"])==(span["line"],span["column"])
            and reject["detail"]=="selected source-only foreign body is reached: "+TARGET,
            "different actual original foreign declaration/caller-use diagnostic")
    return reject


def main():
    global _PROOF,_PHASE
    parser=argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","out"):
        parser.add_argument("--"+key,required=True,type=Path)
    a=parser.parse_args()
    require(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned host")
    repo=a.repository
    require(repo.is_absolute() and repo.resolve(strict=True)==repo and repo.is_dir(),"different actual repository")
    old=load_old(repo)
    v4=old.load_helper(repo/"scripts/verify/qualify-typed-ir-manual-value-method-regeneration.py",
                       V4_SHA,"foreign_subset_physical_rust_tools")
    nd=old.load_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py",
                       old.NATIVE_HELPER_SHA,"foreign_subset_native_tools")
    author=old.load_helper(repo/"scripts/verify/verify-typed-ir.py",old.AUTHOR_SHA,"foreign_subset_author_tools")
    manual=old.load_helper(repo/"scripts/verify/verify-typed-ir-manual.py",old.MANUAL_HELPER_SHA,"foreign_subset_manual_tools")
    compiler=nd.regular(a.compiler)
    compiler_pin=nd.record(compiler)
    fixture=nd.directory(repo/"testdata/typed_ir/foreign_local_body_subset_fixture")
    fixture_pin=fixture_census(nd,fixture)
    author_contract=nd.object_json(nd.raw(fixture/"author-source-contract.json"))
    proof=a.out
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
            and not os.path.lexists(proof) and repo not in proof.parents,"different fresh proof directory")
    proof.mkdir(mode=0o700)
    _PROOF=proof
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):
        (proof/name).mkdir()
    baseline={name.removeprefix("consumer/"):nd.raw(fixture/name) for name in FIXTURE if name.startswith("consumer/")}
    positive=proof/"positive-source"
    shutil.copytree(fixture/"consumer",positive)
    revisions={}
    for tag in ("direct-crossing","initializer-crossing"):
        raw=dict(baseline,**{"arith.go":nd.raw(fixture/("revisions/"+tag+"-arith.go.txt")),
                            PLAN:nd.raw(fixture/("revisions/"+tag+"-manual-adapters.json.txt")),
                            DISPOSITIONS:nd.raw(fixture/("revisions/"+tag+"-source-dispositions.json.txt"))})
        path=proof/(tag+"-source")
        shutil.copytree(fixture/"consumer",path)
        old.author_work(nd,path,raw)
        check_policy(nd,raw)
        require(nd.census(path)==old.source_map(raw),"different actual authored compiler-only revision")
        revisions[tag]=(path,raw)
    policy=check_policy(nd,baseline)
    go=Path(shutil.which("go") or "").resolve(strict=True)
    goroot=nd.directory(go.parent.parent)
    go_pin=nd.record(go)
    header_path=goroot/"pkg/include/textflag.h"
    header_raw=nd.raw(header_path)
    header_pin={"file":"pkg/include/textflag.h","bytes":len(header_raw),"sha256":sha(header_raw)}
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),
         "TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC",
         "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"",
         "GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),"GOMODCACHE":str(proof/"modcache"),
         "GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
         "CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"",
         "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"",
         "GONOSUMDB":"none","GOINSECURE":""}
    require(nd.command(proof,"go-version",[go,"version"],positive,env)[0]
            ==b"go version go1.26.3 linux/amd64\n","different actual Go profile")
    profile=nd.effective(proof,"go-env-before",go,positive,env)
    def unchanged():
        require(nd.census(positive)==old.source_map(baseline) and fixture_census(nd,fixture)==fixture_pin
                and nd.record(compiler)==compiler_pin and nd.record(go)==go_pin
                and nd.raw(header_path)==header_raw
                and all(nd.census(path)==old.source_map(raw) for path,raw in revisions.values()),
                "actual original source, selected assembly/hand, compiler, Go or fixture drift")
    def args(src,out):
        return [compiler,"translate","--backend","typed-ir","--source",src,"--package",".","--tests","omit",
                "--postprocess","none","--source-dispositions",src/DISPOSITIONS,
                "--manual-adapters",src/PLAN,"--out",out]

    _PHASE="ordinary_positive_original_source_selection_and_go_oracle"
    unchanged()
    selection=check_native_selection(nd,proof,go,positive,env)
    native=proof/"native-positive"
    nd.command(proof,"positive-native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",native,"."],
               positive,env,timeout=600)
    native_pin=nd.record(native)
    oracle=nd.command(proof,"positive-native-run",[native],proof/"native-run-cwd",env,timeout=30,silent=False)
    require(oracle==(b"",EXPECTED) and nd.record(native)==native_pin,"different actual original unentered-assembly Go oracle")
    unchanged()
    _PHASE="ordinary_positive_generated_and_individual_hand_body_source_disposition"
    out=proof/"generated-positive"
    require(not os.path.lexists(out),"different fresh generated positive output")
    nd.command(proof,"positive-translate",args(positive,out),positive,env,timeout=600)
    receipt=check_positive(nd,v4,out,baseline,policy,author_contract,header_pin)
    selected=manual.generated_snapshot(out)
    full=nd.census(out)
    nd.emit_json(proof/"positive-generated-snapshot.json",selected)
    unchanged()

    rejected={}
    for tag,(src,raw) in revisions.items():
        _PHASE="compiler_only_"+tag.replace("-","_")
        bad=proof/("generated-"+tag)
        require(not os.path.lexists(bad),"different fresh rejected output destination")
        rejected[tag]=check_reject(nd,proof,tag,args(src,bad),src,env,bad,author_contract)
        unchanged()
        require(manual.generated_snapshot(out)==selected and nd.census(out)==full,
                "actual previously generated positive output changed on compiler refusal")
    require(nd.effective(proof,"go-env-after",go,positive,env)==profile,"different actual Go profile")
    hidden=proof/"final-detached-inputs"
    hidden.mkdir()
    for path in (positive,*(x[0] for x in revisions.values()),proof/"modcache",proof/"gocache"):
        path.rename(hidden/path.name)
        require(not os.path.lexists(path),"actual original input retained at translation path")
    _PHASE="ordinary_positive_actual_go_free_rust_debug_release"
    tools=old.tool_environment(nd,proof)
    result=old.qualify_rust(nd,author,manual,proof,"positive",out,selected,receipt,oracle,tools)
    require(nd.census(hidden/positive.name)==old.source_map(baseline)
            and all(nd.census(hidden/path.name)==old.source_map(raw) for path,raw in revisions.values())
            and fixture_census(nd,fixture)==fixture_pin and nd.record(compiler)==compiler_pin
            and nd.record(go)==go_pin and nd.raw(header_path)==header_raw
            and nd.record(native)==native_pin and manual.generated_snapshot(out)==selected and nd.census(out)==full,
            "actual final original/hand/assembly/generated proof custody drift")
    nd.emit_json(proof/"RESULT.json",{
        "schema":"go2rust-ordinary-foreign-local-source-subset-author/v1","status":"PASS",
        "positive_native_oracles":1,"negative_native_oracles":0,"negative_compiler_only_refusals":2,
        "actual_raw_go_and_rust_outputs_equal":True,"actual_source_scope":receipt["source_dispositions"],
        "original_bodyless_id":TARGET,"actual_original_go_selection":selection,
        "manual_body_id":"go.func/v1:"+MODULE+"#ManualWord","whole_original_initialization_retained":True,
        "actual_negative_rejects":rejected,"no_partial_negative_output":True,
        "go_on_rust_path":False,"source_at_translation_path":False,
        "candidate_or_promotion":False,"foreign_operation_admitted":False,
        "compiler":compiler_pin,"native":native_pin,"rust":result})


if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
        stop={"schema":"go2rust-ordinary-foreign-local-source-subset-author/stop-v1","phase":_PHASE,"reason":str(exc)}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as f:
                json.dump(stop,f,sort_keys=True,indent=2)
                f.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
