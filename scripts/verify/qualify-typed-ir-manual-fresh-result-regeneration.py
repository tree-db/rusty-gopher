#!/usr/bin/env python3
"""Qualify an explicitly mediated fresh-byte/checked-error result across regeneration.

The original native Go and Go-free Rust debug/release must preserve nil versus
nonnil empty slice, initialized tail capacity, mutation aliasing, independent
fresh storage and actual error identity. Separate user-owned hand inputs stay
unchanged across a harmless generated sibling-only revision. No candidate,
promotion, compiler upgrade or hand source-root singleton is admitted.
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

OLD_SHA = "c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
FIXTURE = {
    "go.mod": "2ed191122d18940b5d02b503b30b6dc5fad90fb2f58e6976975baa2a1d5f7d6a",
    "sample/sample.go": "87895f4f8fb735bbdc25047e4507e62b3376d709d2eea9457dd8c6ed2b673664",
    "main.go": "b09d09e5a4b668e9aae03a8ab5f0c0868f480278a5ce93b72b9561369a7ad9b6",
    "manual-fresh.rs": "2aa301ffa88e6599633f90a55d2b9a4e90960f9ef699611b86545a1501756f1f"
}
METADATA = {
    "manual-adapters-baseline.json.txt": "db89cd61ff8108ad153dee7b7b59c7e93fdf5935ef9e238586db4c23d72978de",
    "manual-adapters-revised.json.txt": "4b404bf4c8d1fb50720d956fa945d0bfe7c0e3d475ebc0fdba16cf0f2f4d7fbd",
    "sample-v2.go.txt": "f2f7ae3488dd2c16ca204fcbaa446563fc468becd85385b2ec7db0d626c0e479"
}
MODULE = "example.org/manualresults"
SAMPLE = MODULE + "/sample"
GO_FILE = "sample/sample.go"
PLAN = "manual-adapters.json"
HAND = "manual-fresh.rs"
MAINTENANCE = "go2rust-manual-maintenance.json"
OWNERSHIP = "go2rust-generated-ownership.json"
RESULT_MODES = ["owned_fresh_bytes","checked_error"]
RESULT_RUNTIME = "src/go_manual_results.rs"
RESULT_RUNTIME_SHA = "3126596b273dfb7bcee81196d14d89e3773bcf49ee5e23d3c7cc378b60a7f24f"
MANUAL_ABI = "f78956b2e1c6fd9433182e07541440fae28cbb6a98cb8b7b0225ca580fa0c472"
FRESH_DECL_SHA = "f6fc4994af8b237ec5f07faa33687548e384a65e1f40df4266ab3e5fca1ce17d"
FRESH_BODY_SHA = "a521ed56b0feea794a5c33ad8dcad16b8d3bb3304cbc8a4be8d235908b841b26"
UPDATE_GO_SHA = "f2f7ae3488dd2c16ca204fcbaa446563fc468becd85385b2ec7db0d626c0e479"
BASE_PLAN_SHA = "db89cd61ff8108ad153dee7b7b59c7e93fdf5935ef9e238586db4c23d72978de"
UPDATE_PLAN_SHA = "4b404bf4c8d1fb50720d956fa945d0bfe7c0e3d475ebc0fdba16cf0f2f4d7fbd"
SOURCE_OLD = b"func Persistent() error {\n\treturn persistent\n}"
SOURCE_NEW = b"func Persistent() error {\n\tresult := persistent\n\treturn result\n}"
ORACLE = b"true 0 0 true\nfalse 0 0 true\n2 4 11 22 33 44\n91 77 11 33\ntrue true false false true\nsame same\n"
ORACLE_SHA = "30d3e90a49b566732480a047d5eb9c76d291dca2b3c0d1dd68b31c078578f184"
_PROOF = None
_PHASE = "prerequisite"


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(name):
    return "go.func/v1:" + SAMPLE + "#" + name


def load(path, digest, name):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "different immutable original verifier")
    raw = path.read_bytes()
    require(sha(raw) == digest, "different exact original verifier bytes")
    module = types.ModuleType(name)
    module.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), module.__dict__)
    return module


def fixture_census(nd, root):
    rows = nd.census(root)
    require({name: row["sha256"] for name, row in rows.items()} == FIXTURE,
            "different immutable ordinary fresh-result fixture")
    return rows


def metadata_census(nd, root):
    rows = nd.census(root)
    require({name:row["sha256"] for name,row in rows.items()}==METADATA,
            "different immutable explicit author revision metadata")
    return rows


def original_decl(raw, name):
    prefix = "func " + name + "("
    start = raw.index(prefix.encode())
    end = raw.index(b"\n}", start) + 2
    body = raw.index(b"{", start, end)
    return sha(raw[start:end]), sha(raw[body:end]), start, end


# The original counterpart contains ordinary Rust function definitions.
# Get the exact physical function body, not a module-wide string search.
# Ignore ordinary rust quoted literals and comments in the delimiter walk;
# this deliberately small extractor fails closed outside the emitted scope.
TOKEN = re.compile(rb'//[^\n]*|/\*.*?\*/|(?:b|c)?"(?:\\.|[^"\\])*"|(?:b)?\'(?:\\.|[^\'\\])\'|[{}()]|[A-Za-z_][A-Za-z_0-9]*', re.S)


def rust_function(raw, name):
    matches = list(re.finditer(rb"\bfn\s+(s_[0-9]+_g_" + name.encode() + rb")\s*\(", raw))
    require(len(matches) == 1, "different actual original Rust function: " + name)
    m = matches[0]
    depth, start = 0, None
    for tok in TOKEN.finditer(raw, m.end()):
        t = tok.group()
        if start is None:
            if t != b"{":
                continue
            start, depth = tok.start(), 1
        elif t == b"{":
            depth += 1
        elif t == b"}":
            depth -= 1
            if depth == 0:
                return m.group(1), raw[start:tok.end()]
    raise ValueError("missing actual original Rust function interval: " + name)


def result_source_proof(x, data, file_id, semantic_sha):
    require(set(x) == {"id","go_file","go_sha256","declaration_sha256","body_sha256",
                     "checked_result_semantics_sha256","result_modes","fresh_text_error","returns"}
            and x["id"] == identity("Fresh") and x["go_file"] == GO_FILE
            and x["go_sha256"] == sha(data) and x["declaration_sha256"] == FRESH_DECL_SHA
            and x["body_sha256"] == FRESH_BODY_SHA and x["checked_result_semantics_sha256"] == semantic_sha
            and x["result_modes"] == RESULT_MODES and x["fresh_text_error"] is True,
            "different actual original fresh result source proof")
    expected = [
        (267,282,274,277,"nil",None,279,282,"nil"),
        (304,324,311,319,"fresh_allocation",(311,319),321,324,"nil"),
        (364,404,371,384,"fresh_local_zero_start_view",(340,362),386,404,"fresh_text"),
    ]
    s = lambda a,b:{"File":file_id,"Start":a,"End":b}
    rows=[]
    for a,b,c,d,byte_role,allocation,e,f,error_role in expected:
        row={"return":s(a,b),"bytes":s(c,d),"bytes_role":byte_role,
             "error":s(e,f),"error_role":error_role}
        if allocation is not None:
            row["allocation"]=s(*allocation)
        rows.append(row)
    require(x["returns"] == rows
            and [data[r["bytes"]["Start"]:r["bytes"]["End"]] for r in rows] ==
                [b"nil",b"[]byte{}",b"backing[:2:4]"]
            and [data[r["error"]["Start"]:r["error"]["End"]] for r in rows] ==
                [b"nil",b"nil",b'errors.New("same")']
            and data[340:362] == b"[]byte{11, 22, 33, 44}",
            "different original return roles, independent allocation or exact source intervals")
    return rows


def check_program(nd,output,raw,compiler):
    common=nd.object_json(nd.raw(output/"go2rust-typed-ir.json"))
    manifest=nd.object_json(nd.raw(output/"go2rust-manifest.json"))
    require(common["backend"]==manifest["backend"]=="typed-ir"
            and common["legacy_fallback"] is False
            and common["packages"]==2 and common["files"]==2
            and all(type(common[k]) is int and common[k]>0 for k in ("functions","blocks","operations")),
            "different actual ordinary fresh-result typed IR command")
    counterparts={}
    source_owners={"main.go":MODULE,GO_FILE:SAMPLE}
    require(len(manifest["files"])==2, "different actual original physical Go source census")
    for r in manifest["files"]:
        name=r["go"]
        require(name in source_owners and name not in counterparts and r["package"]==source_owners[name]
                and r["role"]=="production" and r["sha256"]==sha(raw[name]),
                "different actual physical original source mapping")
        path=str(nd.rel(r["rust"]))
        require(path not in counterparts.values() and path.endswith(".rs"),"different actual original counterpart")
        data=nd.raw(output/path)
        require(data.startswith(("// Typed Go source counterpart: "+name+"\n").encode()),
                "different actual original counterpart physical header")
        counterparts[name]=path

    report=nd.object_json(nd.raw(output/MAINTENANCE))
    keys={"schema","entry_package","source_sha256","compiler_sha256","manual_manifest_sha256",
          "candidate_id","generated_bodies","manual_bodies","explicitly_promoted","declarations"}
    selected=[{"Path":name,"SHA256":sha(raw[name])} for name in ("go.mod","main.go",GO_FILE)]
    selected.append({"Path":"go.sum","SHA256":"absent"})
    selected.sort(key=lambda r:r["Path"])
    profile={"Files":selected,"GoVersion":"go1.26.3","GoOS":"linux","GoArch":"amd64","GoFlags":"","IntBits":64}
    require(set(report)==keys and report["schema"]=="go2rust-manual-maintenance/v5"
            and report["entry_package"]==MODULE and report["compiler_sha256"]==compiler["sha256"]
            and report["manual_manifest_sha256"]==sha(raw[PLAN])
            and report["source_sha256"]==sha(json.dumps(profile,separators=(",",":")).encode())
            and report["candidate_id"]=="" and report["explicitly_promoted"]==[]
            and type(report["manual_bodies"]) is int and report["manual_bodies"]==1
            and type(report["generated_bodies"]) is int and report["generated_bodies"]>0
            and report["generated_bodies"]+report["manual_bodies"]==common["functions"],
            "different actual explicit report/regeneration-only fresh result scope")
    # Persistent has a generated canonical error-only return; it is
    # deliberately not represented as a manual-eligible declaration.
    require(isinstance(report["declarations"],list) and len(report["declarations"])==1,
            "different actual ordinary manual eligible declaration inventory")
    row=report["declarations"][0]
    row_keys={"id","package","function","go_file","go_sha256","go_file_version","declaration_sha256",
              "body_sha256","signature_sha256","go_signature","argument_modes","result_modes",
              "checked_result_semantics_sha256","ownership","counterpart","rust_input",
              "rust_sha256","wrapper_path","snapshot_path"}
    decl,body,start,end=original_decl(raw[GO_FILE],"Fresh")
    semantic_sha=row["checked_result_semantics_sha256"]
    require(set(row)==row_keys and row["id"]==identity("Fresh")
            and row["package"]==SAMPLE and row["function"]=="Fresh"
            and row["go_file"]==GO_FILE and row["go_sha256"]==sha(raw[GO_FILE])
            and row["go_file_version"]=="go1.26.3"
            and row["declaration_sha256"]==decl==FRESH_DECL_SHA
            and row["body_sha256"]==body==FRESH_BODY_SHA
            and row["signature_sha256"]==MANUAL_ABI
            and re.fullmatch(r"func\(mode int\) \(\[\](?:byte|uint8), error\)",row["go_signature"])
            and row["argument_modes"]==["value"] and row["result_modes"]==RESULT_MODES
            and isinstance(semantic_sha,str) and re.fullmatch(r"[0-9a-f]{64}",semantic_sha)
            and row["ownership"]=="manual" and row["counterpart"]==counterparts[GO_FILE]
            and row["rust_input"]==HAND and row["rust_sha256"]==sha(raw[HAND]),
            "different actual original fresh result stable body, ABI, or checked semantics")

    evidence=nd.object_json(nd.raw(output/"go2rust-manual-adapters.json"))
    require(set(evidence)=={"schema","manifest_path","manifest_sha256","manual_bodies",
                 "generated_concrete_instances","generated_closure_bodies","generated_package_initializers",
                 "generated_operations","manual_wrapper_operations","result_runtime_path","result_runtime_sha256","adapters"}
            and evidence["schema"]=="go2rust-manual-adapters/receipt-v5"
            and evidence["manifest_path"]==PLAN and evidence["manifest_sha256"]==sha(raw[PLAN])
            and evidence["manual_bodies"]==1 and evidence["manual_wrapper_operations"]==2
            and evidence["generated_concrete_instances"]>0 and evidence["generated_operations"]>0
            and evidence["generated_closure_bodies"]==0 and evidence["generated_package_initializers"]==1
            and evidence["result_runtime_path"]==RESULT_RUNTIME
            and evidence["result_runtime_sha256"]==RESULT_RUNTIME_SHA
            and sha(nd.raw(output/RESULT_RUNTIME))==RESULT_RUNTIME_SHA
            and len(evidence["adapters"])==1,
            "different actual selected fresh result runtime and operation receipt")
    item=evidence["adapters"][0]
    require(set(item)=={"module","go_package","go_file","go_sha256","function","go_signature",
                "instance","symbol","span","original_rust","wrapper_path","source_path","input_rust_file",
                "rust_sha256","wrapper_sha256","argument_modes","role","readonly_bytes",
                "result_modes","fresh_result_source","fresh_result_error_bridge"}
            and item["go_package"]==SAMPLE and item["go_file"]==GO_FILE
            and item["go_sha256"]==sha(raw[GO_FILE]) and item["function"]=="Fresh"
            and item["go_signature"]==row["go_signature"] and item["argument_modes"]==["value"]
            and item["result_modes"]==RESULT_MODES and item["role"]=="manual"
            and item["readonly_bytes"] is False and item["original_rust"]==counterparts[GO_FILE]
            and item["input_rust_file"]==HAND and item["rust_sha256"]==sha(raw[HAND])
            and item["module"]=="manual_adapter_1"
            and all(type(item[k]) is int and item[k]>0 for k in ("instance","symbol"))
            and set(item["span"])=={"File","Start","End"} and type(item["span"]["File"]) is int
            and item["span"]["File"]>0 and (item["span"]["Start"],item["span"]["End"])==(start,end),
            "different actual original explicit mediated fresh result source/ABI receipt")
    source_roles=result_source_proof(item["fresh_result_source"],raw[GO_FILE],item["span"]["File"],semantic_sha)
    error=item["fresh_result_error_bridge"]
    require(set(error)=={"schema","id","family","error_method","existing_new_sites"}
            and error["schema"]=="go2rust-manual-fresh-result-error-bridge/v1"
            and error["id"]==identity("Fresh") and error["family"]=="canonical_fresh_text"
            and type(error["error_method"]) is int and error["error_method"]>0
            and len(error["existing_new_sites"])==1,
            "different actual existing ordinary canonical error family bridge")
    site=error["existing_new_sites"][0]
    require(set(site)=={"function","instance","symbol","block","index","go_span","go_file","go_sha256"}
            and all(type(site[k]) is int and site[k]>0 for k in ("function","instance","symbol","block"))
            and type(site["index"]) is int and site["index"]>=0
            and site["function"]!=item["symbol"] and site["symbol"]!=item["symbol"]
            and site["instance"]!=item["instance"]
            and site["go_file"]==GO_FILE and site["go_sha256"]==sha(raw[GO_FILE])
            and site["go_span"]=={"File":item["span"]["File"],"Start":50,"End":68}
            and raw[GO_FILE][50:68]==b'errors.New("same")',
            "different independently retained generated original Persistent singleton constructor site")
    snapshot,wrapper=str(nd.rel(item["source_path"])),str(nd.rel(item["wrapper_path"]))
    require((snapshot,wrapper)==("src/manual_adapter_1_source.rs","src/manual_adapter_1.rs")
            and not {snapshot,wrapper,RESULT_RUNTIME}&set(counterparts.values())
            and row["snapshot_path"]==snapshot and row["wrapper_path"]==wrapper
            and nd.raw(output/snapshot)==raw[HAND],
            "different actual separate user hand source/mediated ABI wrapper")
    bridge=nd.raw(output/wrapper)
    method="crate::go_interface::MethodKey("+str(error["error_method"])+")"
    expected_bridge=(
        '// Explicit manually owned Rust callable; generated ABI only.\n'
        '#[forbid(unsafe_code)]\n#[path = "manual_adapter_1_source.rs"]\nmod source;\n'
        'pub(crate) type Arg0 = i64;\n'
        'pub(crate) type Result0 = crate::go_manual_results::FreshBytes;\n'
        'pub(crate) enum UninhabitedRoot {}\n'
        'pub(crate) type Result1 = crate::go_manual_results::CheckedError<UninhabitedRoot>;\n'
        'pub(crate) type ResultFault = crate::go_manual_results::ManualResultFault;\n'
        'const IMPLEMENTATION: fn(Arg0) -> Result<(Result0, Result1), ResultFault> = source::invoke;\n'
        'pub(crate) fn call(a0: i64) -> (crate::go_memory::Slice<u8>, crate::go_interface::InterfaceValue) {\n'
        '    let (bytes, error) = IMPLEMENTATION(a0).unwrap_or_else(|fault| panic!("manual mediated result outside checked contract: {:?}", fault));\n'
        f'    let error = error.into_interface({method}, |root| match root {{}}).unwrap_or_else(|fault| panic!("manual mediated result outside checked contract: {{:?}}", fault));\n'
        '    (bytes.into_slice(), error)\n}\n')
    require(sha(bridge)==item["wrapper_sha256"] and bridge==expected_bridge.encode(),
            "different actual checked descriptor conversion and uninhabited hand source-root ABI")
    # Bind the independently retained generated source operation and the
    # separate original generated reader to actual emitted symbols, not
    # merely a wrapper/manifest claiming those bodies exist.
    go_body=nd.raw(output/counterparts[GO_FILE])
    caller=nd.raw(output/counterparts["main.go"])
    fresh=rust_function(go_body,"Fresh")
    persistent=rust_function(go_body,"Persistent")
    main_fn=rust_function(caller,"main")
    prefix=b"s_"+str(site["function"]).encode()+b"_g_"
    owner_names=re.findall(rb"\bfn\s+"+re.escape(prefix)+rb"([A-Za-z_][A-Za-z_0-9]*)\s*\(",go_body)
    require(len(owner_names)==1,"missing exact physical original generated package initializer owner symbol")
    init_fn=rust_function(go_body,owner_names[0].decode())
    factory=b"crate::go_interface_std::new_text_error("
    require(init_fn[0].startswith(prefix)
            and len({fresh[0],persistent[0],main_fn[0],init_fn[0]})==4
            and fresh[0]==f's_{item["symbol"]}_g_Fresh'.encode()
            and re.findall(rb"crate::(manual_adapter_[0-9]+)::",fresh[1])==[b"manual_adapter_1"]
            and all(not re.search(rb"crate::manual_adapter_[0-9]+::",f[1]) for f in (persistent,main_fn,init_fn))
            and init_fn[1].count(factory)==1 and method.encode() in init_fn[1]
            and all(factory not in f[1] for f in (fresh,persistent,main_fn)),
            "different actual original generated error identity source and hand-only mediated bridge")
    references=lambda body,symbol:sum(t.group()==symbol for t in TOKEN.finditer(body))
    require(references(main_fn[1],fresh[0])==4 and references(main_fn[1],persistent[0])==2,
            "different actual original generated caller references")
    return {"maintenance":report,"common":common,"counterparts":counterparts,"rows":{"Fresh":row},
            "source_roles":source_roles,"manuals":{"Fresh":item},
            "required":sorted(set(counterparts.values())|{snapshot,wrapper,RESULT_RUNTIME})}


def ownership(nd, output, selected, receipt, raw):
    report = nd.object_json(nd.raw(output / OWNERSHIP))
    rows = report["files"]
    paths = [r["path"] for r in rows]
    require(set(report) == {"schema", "files"} and report["schema"] == "go2rust-generated-ownership/v1"
            and paths == sorted(set(paths)) and set(paths) == set(selected)-{OWNERSHIP},
            "different complete physical generated ownership census")
    physical_go = {path: name for name,path in receipt["counterparts"].items()}
    hand_paths = {}
    for name, item in receipt["manuals"].items():
        for path, role in ((item["source_path"],"manual_snapshot"),(item["wrapper_path"],"manual_wrapper")):
            require(path not in hand_paths, "duplicate actual individual hand owned output")
            hand_paths[path] = (name, role)
    base = {"path","role","owner","bytes","sha256"}
    seen = set()
    for row in rows:
        path = str(nd.rel(row["path"]))
        data = nd.raw(output / path)
        require(type(row["bytes"]) is int and row["bytes"] == len(data)
                and row["sha256"] == sha(data), "different actual physical ownership digest")
        if path in physical_go:
            name = physical_go[path]
            require(set(row) == base|{"input","input_role","input_sha256"} and row["role"] == "go_counterpart"
                    and row["owner"] == (MODULE if name=="main.go" else SAMPLE) and row["input"] == name and row["input_role"] == "production"
                    and row["input_sha256"] == sha(raw[name]), "different actual original Go counterpart owner")
        elif path in hand_paths:
            name, role = hand_paths[path]
            hand = HAND
            require(set(row) == base|{"input","input_sha256"} and row["role"] == role
                    and row["owner"] == identity(name) and row["input"] == hand
                    and row["input_sha256"] == sha(raw[hand])
                    and (role != "manual_snapshot" or data == raw[hand]),
                    "different actual stable hand result output owner")
            seen.add(path)
        else:
            require(set(row) == base and row["role"] == "generated" and row["owner"] == "compiler",
                    "unexpected unowned or falsely retained manual file")
    require(seen == set(hand_paths), "missing actual selected individual hand wrapper/snapshot")
    return report


def contract(row):
    # Checked meaning, not whole-file pin, wrapper path or transient IDs.
    return tuple(row[k] for k in ("id","package","function","go_file","go_file_version",
        "declaration_sha256","body_sha256","signature_sha256","go_signature","argument_modes",
        "result_modes","checked_result_semantics_sha256"))


def main():
    global _PROOF, _PHASE
    p = argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","out"):
        p.add_argument("--"+key, required=True, type=Path)
    a = p.parse_args()
    require(sys.platform == "linux" and os.uname().machine == "x86_64", "different pinned host")
    repo = a.repository
    require(repo.is_absolute() and repo.resolve(strict=True) == repo and repo.is_dir(),
            "different actual repository")
    old = load(repo / "scripts/verify/qualify-typed-ir-manual-regeneration.py", OLD_SHA, "old_lifecycle_tools")
    nd = old.load_helper(repo / "scripts/verify/capture-treedb-page-native-baseline.py",
                         old.NATIVE_HELPER_SHA, "freshresult_native_tools")
    author = old.load_helper(repo / "scripts/verify/verify-typed-ir.py",
                            old.AUTHOR_SHA, "freshresult_author_tools")
    manual = old.load_helper(repo / "scripts/verify/verify-typed-ir-manual.py",
                            old.MANUAL_HELPER_SHA, "freshresult_manual_tools")
    compiler = nd.regular(a.compiler)
    compiler_pin = nd.record(compiler)
    fixture = nd.directory(repo / "testdata/typed_ir/manual_fresh_bytes_error")
    fixture_pin = fixture_census(nd, fixture)
    metadata = nd.directory(repo / "testdata/typed_ir/manual_fresh_bytes_error_regeneration_metadata")
    metadata_pin = metadata_census(nd, metadata)
    proof = a.out
    require(proof.is_absolute() and proof.parent.resolve(strict=True) == proof.parent
            and not os.path.lexists(proof) and repo not in proof.parents, "different fresh proof directory")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):
        (proof / name).mkdir()
    source = proof / "consumer"
    shutil.copytree(fixture, source)
    baseline = {name:nd.raw(fixture/name) for name in FIXTURE}
    require(SOURCE_OLD in baseline[GO_FILE] and baseline[GO_FILE].count(SOURCE_OLD)==1,
            "different exact original ordinary generated sibling body")
    update = dict(baseline, **{GO_FILE:baseline[GO_FILE].replace(SOURCE_OLD,SOURCE_NEW)})
    require(sha(update[GO_FILE]) == UPDATE_GO_SHA
            and update[GO_FILE] == nd.raw(metadata/"sample-v2.go.txt"),
            "different exact authored harmless generated sibling revision")
    for data,pin,filename in ((baseline,BASE_PLAN_SHA,"manual-adapters-baseline.json.txt"),
                              (update,UPDATE_PLAN_SHA,"manual-adapters-revised.json.txt")):
        plan = {"schema":"go2rust-manual-adapters/v6","adapters":[{
            "package":SAMPLE,"go_file":GO_FILE,"go_sha256":sha(data[GO_FILE]),
            "function":"Fresh","rust_file":HAND,"rust_sha256":sha(data[HAND]),
            "args":["value"],"results":RESULT_MODES}]}
        encoded = (json.dumps(plan,indent=2)+"\n").encode()
        require(sha(encoded)==pin and encoded==nd.raw(metadata/filename),
                "different exact declared manual result plan")
        data[PLAN] = encoded
    require(baseline[HAND] == update[HAND] and baseline["main.go"] == update["main.go"]
            and original_decl(baseline[GO_FILE],"Fresh")==original_decl(update[GO_FILE],"Fresh"),
            "different authored generated-only sibling edit or original hand body")
    with (source/PLAN).open("xb") as f:
        f.write(baseline[PLAN])
    go = Path(shutil.which("go") or "").resolve(strict=True)
    goroot = nd.directory(go.parent.parent)
    go_pin = nd.record(go)
    env = {"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),
           "TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC",
           "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"",
           "GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),"GOMODCACHE":str(proof/"modcache"),
           "GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
           "CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"",
           "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"",
           "GONOSUMDB":"none","GOINSECURE":""}
    require(nd.command(proof,"go-version",[go,"version"],source,env)[0]
            == b"go version go1.26.3 linux/amd64\n", "different actual Go profile")
    profile = nd.effective(proof,"go-env-before",go,source,env)
    records, docs, ow, full, natives = {}, {}, {}, {}, {}
    hand_pin = sha(baseline[HAND])

    def unchanged(raw):
        require(nd.census(source) == old.source_map(raw) and fixture_census(nd, fixture) == fixture_pin
                and metadata_census(nd,metadata)==metadata_pin and nd.record(compiler) == compiler_pin and nd.record(go) == go_pin
                and sha(nd.raw(source/HAND)) == hand_pin,
                "actual user source, hand implementation, tool or fixture drift")
        for key,(path,snapshot) in records.items():
            require(manual.generated_snapshot(path) == snapshot and nd.census(path) == full[key],
                    "actual earlier generation changed during work")

    def native(key, raw, expected):
        unchanged(raw)
        binary = proof/("native-"+key)
        nd.command(proof,"native-"+key+"-build",[go,"build","-mod=readonly","-trimpath",
                   "-buildvcs=false","-o",binary,"."],source,env,timeout=600)
        pin = nd.record(binary)
        actual = nd.command(proof,"native-"+key+"-run",[binary],proof/"native-run-cwd",env,timeout=30,silent=False)
        require(actual == (b"",expected) and nd.record(binary) == pin, "different actual original Go fresh byte/error identity semantics")
        natives[key] = actual
        unchanged(raw)

    def generate(key,raw,previous=None):
        unchanged(raw)
        out=proof/("generated-"+key)
        require(not os.path.lexists(out), "existing generation")
        argv=[compiler,"translate","--backend","typed-ir","--source",source,"--package",".","--tests","omit",
              "--postprocess","none","--manual-maintain","--out",out,"--manual-adapters",source/PLAN]
        if previous is not None:
            argv.extend(("--manual-previous",records[previous][0]))
        nd.emit_json(proof/(key+"-source-before.json"),nd.census(source))
        nd.command(proof,key+"-translate",argv,source,env,timeout=600)
        receipt=check_program(nd,out,raw,compiler_pin)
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

    _PHASE="ordinary_explicit_fresh_result_repeat"
    require(sha(ORACLE)==ORACLE_SHA,"different exact analytic ordinary native comparator")
    native("baseline",baseline,ORACLE)
    first=generate("baseline",baseline)
    repeat=generate("repeat",baseline,previous="baseline")
    require(full["baseline"]==full["repeat"] and first["rows"]==repeat["rows"]
            and first["source_roles"]==repeat["source_roles"],
            "same-input complete fresh result regeneration drift")

    _PHASE="generated_same_file_persistent_error_revision"
    old.author_work(nd,source,update)
    native("updated",update,ORACLE)
    current=generate("updated",update,previous="repeat")
    require(contract(first["rows"]["Fresh"])==contract(current["rows"]["Fresh"])
            and first["rows"]["Fresh"]["go_sha256"]!=current["rows"]["Fresh"]["go_sha256"]
            and first["rows"]["Fresh"]["rust_sha256"]==current["rows"]["Fresh"]["rust_sha256"]==hand_pin
            and first["source_roles"]==current["source_roles"],
            "generated sibling revision changed retained actual manual result source or checked semantics")
    require(original_decl(baseline[GO_FILE],"Persistent")[:2]!=original_decl(update[GO_FILE],"Persistent")[:2],
            "missing actual original generated sibling source revision")
    before=nd.raw(records["baseline"][0]/first["counterparts"][GO_FILE])
    after=nd.raw(records["updated"][0]/current["counterparts"][GO_FILE])
    require(rust_function(before,"Persistent")[1]!=rust_function(after,"Persistent")[1],
            "missing actual changed generated Persistent Rust body")
    require(nd.effective(proof,"go-env-after",go,source,env)==profile,"different actual Go profile")

    hidden=proof/"final-detached-inputs"
    hidden.mkdir()
    for path in (source,proof/"modcache",proof/"gocache"):
        path.rename(hidden/path.name)
        require(not os.path.lexists(path), "actual original input at translation path")
    _PHASE="ordinary_actual_go_free_rust_fresh_result_lifecycle"
    tools=old.tool_environment(nd,proof)
    results={}
    for key in ("baseline","updated"):
        out,snapshot=records[key]
        results[key]=old.qualify_rust(nd,author,manual,proof,key,out,snapshot,docs[key],natives[key],tools)
    require(nd.census(hidden/"consumer")==old.source_map(update)
            and fixture_census(nd,fixture)==fixture_pin and metadata_census(nd,metadata)==metadata_pin
            and nd.record(compiler)==compiler_pin
            and all(manual.generated_snapshot(path)==snapshot and nd.census(path)==full[key]
                    for key,(path,snapshot) in records.items()),
            "actual final physical user/generated custody drift")
    nd.emit_json(proof/"RESULT.json",{
        "schema":"go2rust-manual-fresh-byte-error-result-regeneration/v1","status":"PASS",
        "manual_id":identity("Fresh"),"argument_modes":["value"],"result_modes":RESULT_MODES,
        "checked_result_abi_sha256":MANUAL_ABI,
        "checked_result_semantics_sha256":first["rows"]["Fresh"]["checked_result_semantics_sha256"],
        "generated_sibling_id":identity("Persistent"),"same_checked_go_file":GO_FILE,
        "hand_input_sha256":hand_pin,"same_input_complete_regeneration_equal":True,
        "generated_sibling_edit_retained_manual_result_contract":True,
        "same_source_return_role_and_span_proof":True,
        "generated_sibling_physical_body_changed":True,"previous_outputs_retained":True,
        "actual_raw_go_and_rust_outputs_equal":True,"native_oracles":2,
        "observed_nil_vs_nonnil_empty":True,"observed_initialized_tail_capacity":True,
        "observed_fresh_storage_and_header_aliasing":True,"observed_fresh_error_identity":True,
        "observed_separate_generated_persistent_error_identity":True,
        "hand_source_root_singleton":False,"candidate_or_promotion":False,"compiler_upgrade":False,
        "go_on_rust_path":False,"source_at_translation_path":False,
        "compiler":compiler_pin,"rounds":results})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired) as exc:
        stop={"schema":"go2rust-manual-fresh-byte-error-result-regeneration/stop-v1","phase":_PHASE,"reason":str(exc)}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as f:
                json.dump(stop,f,sort_keys=True,indent=2)
                f.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
