#!/usr/bin/env python3
"""Qualify an explicitly selected owned value-receiver method across fresh generation.

Actual native Go and Go-free Rust debug/release must retain original value-copy
and receiver-before-argument evaluation behavior. A generated same-file method
changes while the handwritten method contract, separate Rust source, and every
earlier generated directory remain intact. No candidate or promotion in v4.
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
    "consumer/go.mod": "b469697a6c0ac50dba8a5776f2afe8e0361724e0258d90dd5dd6c50e1fbaa0ad",
    "consumer/meter.go": "a495b3298830584f2cc0c0d4d837fccc29fef95721393885e11de235ef4e981f",
    "consumer/main.go": "707bdc8097464ffd736b789f90de3e9357fbc6a7a494443adc946ce8f4b936ce",
    "consumer/manual/meter_add.rs": "b085f48c4c0a97c0b7ea6a935af5e0c93d9738ecf3454e21971513625db2228e",
    "revisions/meter-v2.go.txt": "23d087ed0a1f60e46fd02066460237ff60f928b2ca6c1711bc7bb94b5059d53f",
    "consumer/manual/manual-adapters.json": "9bdf8a0454625de8bd476b1aeede0fb745f151c1c59617a3a0fbe48cb4146992",
    "revisions/manual-adapters-v2.json.txt": "b097d4fc968ee926502736beca996a5bcbf551d4dcf77d4df61541816ab7a890"
}
MODULE = "example.invalid/manualvaluereceiver"
PLAN = "manual/manual-adapters.json"
HAND = "manual/meter_add.rs"
MAINTENANCE = "go2rust-manual-maintenance.json"
OWNERSHIP = "go2rust-generated-ownership.json"
ADD, SCALE, COMBINE = "Add", "Scale", "Combine"
METHOD_ABI = "1e194ac147942c7105071eaa9aa201060fcab4eead873b94bb8296a6b27c63dd"
COMBINE_ABI = "1cafd7e7ee81352ef24986eb4050cb850227dbeb80ed7f7d8038371e30b67415"
BASE = b"12 5 17 27\n15 6 3 29\n"
UPDATE = b"12 5 19 29\n15 6 3 30\n"
_PROOF = None
_PHASE = "prerequisite"


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(name):
    return ("go.method/v1:" + MODULE + "#Meter." + name if name in (ADD, SCALE)
            else "go.func/v1:" + MODULE + "#" + name)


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
            "different immutable ordinary value-method fixture")
    return rows


def original_decl(raw, name):
    prefix = ("func (m Meter) " if name in (ADD, SCALE) else "func ") + name + "("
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


def check_program(nd, output, raw, compiler):
    common = nd.object_json(nd.raw(output / "go2rust-typed-ir.json"))
    manifest = nd.object_json(nd.raw(output / "go2rust-manifest.json"))
    require(common["backend"] == manifest["backend"] == "typed-ir" and common["legacy_fallback"] is False
            and common["packages"] == 1 and common["files"] == 2
            and all(type(common[k]) is int and common[k] > 0 for k in ("functions", "blocks", "operations")),
            "different actual ordinary typed IR command")
    counterparts = {}
    require(len(manifest["files"]) == 2, "different original source census")
    for row in manifest["files"]:
        name = row["go"]
        require(name in ("meter.go", "main.go") and name not in counterparts
                and row["package"] == MODULE and row["role"] == "production"
                and row["sha256"] == sha(raw[name]), "different actual Go source mapping")
        path = str(nd.rel(row["rust"]))
        require(path.endswith(".rs") and path not in counterparts.values(), "different actual source counterpart")
        nd.raw(output / path)
        counterparts[name] = path

    report = nd.object_json(nd.raw(output / MAINTENANCE))
    keys = {"schema", "entry_package", "source_sha256", "compiler_sha256", "manual_manifest_sha256",
            "candidate_id", "generated_bodies", "manual_bodies", "explicitly_promoted", "declarations"}
    selected = [{"Path": name, "SHA256": sha(raw[name])} for name in ("go.mod", "main.go", "meter.go")]
    selected.append({"Path": "go.sum", "SHA256": "absent"})
    selected.sort(key=lambda row: row["Path"])
    profile = {"Files": selected, "GoVersion": "go1.26.3", "GoOS": "linux",
               "GoArch": "amd64", "GoFlags": "", "IntBits": 64}
    require(set(report) == keys and report["schema"] == "go2rust-manual-maintenance/v3"
            and report["entry_package"] == MODULE and report["compiler_sha256"] == compiler["sha256"]
            and report["manual_manifest_sha256"] == sha(raw[PLAN])
            and report["source_sha256"] == sha(json.dumps(profile, separators=(",", ":")).encode())
            and report["candidate_id"] == "" and report["explicitly_promoted"] == []
            and type(report["manual_bodies"]) is int and report["manual_bodies"] == 1
            and type(report["generated_bodies"]) is int and report["generated_bodies"] > 0
            and report["generated_bodies"] + report["manual_bodies"] == common["functions"],
            "different actual report/regeneration-only method scope")
    declarations = report["declarations"]
    require(isinstance(declarations, list)
            and [row["id"] for row in declarations] == sorted(identity(n) for n in (ADD,SCALE,COMBINE))
            and len({row["go_file_version"] for row in declarations}) == 1
            and all(row["go_file_version"] in ("go1.26","go1.26.0") for row in declarations),
            "different actual checked method/function declaration census")
    by_id = {row["id"]: row for row in declarations}
    source_rows, spans = {}, {}
    for name in (ADD,SCALE,COMBINE):
        row = by_id[identity(name)]
        method = name != COMBINE
        mode = ["value"] if method else ["value","value"]
        sig = ("func(value uint32) uint32" if method else
               "func(m " + MODULE + ".Meter, value uint32) uint32")
        abi = METHOD_ABI if method else COMBINE_ABI
        decl_sha, body_sha, start, end = original_decl(raw["meter.go"], name)
        row_keys = {"id","package","function","go_file","go_sha256","go_file_version","declaration_sha256",
                    "body_sha256","signature_sha256","go_signature","argument_modes","ownership","counterpart"}
        if method:
            row_keys.update(("receiver_type","receiver_mode"))
        if name == ADD:
            row_keys.update(("rust_input","rust_sha256","wrapper_path","snapshot_path"))
        require(set(row) == row_keys and row["package"] == MODULE and row["function"] == name
                and row["go_file"] == "meter.go" and row["go_sha256"] == sha(raw["meter.go"])
                and row["declaration_sha256"] == decl_sha and row["body_sha256"] == body_sha
                and row["go_signature"] == sig and row["signature_sha256"] == abi
                and row["argument_modes"] == mode and row["ownership"] == ("manual" if name==ADD else "generated")
                and row["counterpart"] == counterparts["meter.go"]
                and (not method or (row["receiver_type"],row["receiver_mode"]) == ("Meter","value_receiver")),
                "different actual stable individual original declaration/receiver ABI: " + name)
        source_rows[name], spans[name] = row, (start,end)

    evidence = nd.object_json(nd.raw(output / "go2rust-manual-adapters.json"))
    require(set(evidence) == {"schema","manifest_path","manifest_sha256","manual_bodies",
                "generated_concrete_instances","generated_closure_bodies","generated_package_initializers",
                "generated_operations","manual_wrapper_operations","adapters"}
            and evidence["schema"] == "go2rust-manual-adapters/receipt-v3"
            and evidence["manifest_path"] == PLAN and evidence["manifest_sha256"] == sha(raw[PLAN])
            and evidence["manual_bodies"] == 1 and evidence["manual_wrapper_operations"] == 3
            and evidence["generated_concrete_instances"] > 0 and evidence["generated_operations"] > 0
            and evidence["generated_closure_bodies"] == 0 and len(evidence["adapters"]) == 1,
            "different actual selected owned receiver/body operation receipt")
    item = evidence["adapters"][0]
    require(set(item) == {"module","go_package","go_file","go_sha256","function","receiver_type",
                "receiver_mode","go_signature","instance","symbol","span","original_rust","wrapper_path",
                "source_path","input_rust_file","rust_sha256","wrapper_sha256","argument_modes","role","readonly_bytes"}
            and item["go_package"] == MODULE and item["go_file"] == "meter.go"
            and item["go_sha256"] == sha(raw["meter.go"]) and item["function"] == ADD
            and item["receiver_type"] == "Meter" and item["receiver_mode"] == "value_receiver"
            and item["go_signature"] == source_rows[ADD]["go_signature"] and item["argument_modes"] == ["value"]
            and item["role"] == "manual" and item["readonly_bytes"] is False
            and item["original_rust"] == counterparts["meter.go"] and item["input_rust_file"] == Path(HAND).name
            and item["rust_sha256"] == sha(raw[HAND]) and item["module"] == "manual_adapter_1"
            and all(type(item[k]) is int and item[k] > 0 for k in ("instance","symbol"))
            and set(item["span"]) == {"File","Start","End"} and type(item["span"]["File"]) is int
            and item["span"]["File"] > 0 and (item["span"]["Start"],item["span"]["End"]) == spans[ADD],
            "different actual method body source/typed receiver receipt")
    snapshot, wrapper = str(nd.rel(item["source_path"])), str(nd.rel(item["wrapper_path"]))
    row = source_rows[ADD]
    require((snapshot,wrapper) == ("src/manual_adapter_1_source.rs","src/manual_adapter_1.rs")
            and not {snapshot,wrapper} & set(counterparts.values())
            and row["rust_input"] == HAND and row["rust_sha256"] == sha(raw[HAND])
            and row["snapshot_path"] == snapshot and row["wrapper_path"] == wrapper
            and nd.raw(output / snapshot) == raw[HAND],
            "different actual separate user hand source/typed bridge")
    bridge = nd.raw(output / wrapper)
    # The actual generated nominal carrier is selected by the compiler; bind
    # the receiver alias, actual first parameter and exact checked function
    # pointer to the same non-pointer carrier, without guessing its type ID.
    alias = re.findall(rb"(?m)^pub\(crate\) type Receiver = ([^;\n]+);$",bridge)
    require(len(alias) == 1 and sha(bridge) == item["wrapper_sha256"], "different actual receiver alias")
    carrier = alias[0].decode("ascii")
    require(re.fullmatch(r"(?:[A-Za-z_][A-Za-z_0-9]*::)*[A-Za-z_][A-Za-z_0-9]*",carrier),
            "different owned nominal receiver carrier")
    expected_bridge = (
        '// Explicit manually owned Rust callable; generated ABI only.\n'
        '#[forbid(unsafe_code)]\n#[path = "manual_adapter_1_source.rs"]\nmod source;\n'
        f'pub(crate) type Receiver = {carrier};\n'
        'pub(crate) type Arg0 = u32;\npub(crate) type Result0 = u32;\n'
        'const IMPLEMENTATION: fn(Receiver, Arg0) -> Result0 = source::invoke;\n'
        f'pub(crate) fn call(receiver: {carrier}, a0: u32) -> Result0 {{\n'
        '    IMPLEMENTATION(receiver, a0)\n}\n')
    require(bridge == expected_bridge.encode(), "different actual receiver-first checked wrapper")
    go_body = nd.raw(output / counterparts["meter.go"])
    caller = nd.raw(output / counterparts["main.go"])
    funcs = {name: rust_function(go_body,name) for name in (ADD,SCALE,COMBINE,"sample","bump")}
    main_fn = rust_function(caller,"main")
    require(len({f[0] for f in funcs.values()}) == len(funcs)
            and funcs[ADD][0] == f's_{item["symbol"]}_g_Add'.encode(),
            "different actual original emitted method identity")
    for name,(_,body) in funcs.items():
        actual = re.findall(rb"crate::(manual_adapter_[0-9]+)::",body)
        require(actual == ([b"manual_adapter_1"] if name == ADD else []),
                "actual per-method Rust body invokes wrong or extra hand module: " + name)
    require(not re.search(rb"crate::manual_adapter_[0-9]+::",main_fn[1]),
            "actual original generated caller bypasses method symbol")
    # Ordinary MethodVal uses a sampled Func construction referencing the real
    # original method symbol; do not assume direct textual method-call syntax.
    reference = lambda body,name: len(re.findall(rb"\b"+re.escape(funcs[name][0])+rb"\b",body))
    require(reference(funcs[COMBINE][1],ADD) == 1 and reference(funcs[COMBINE][1],SCALE) == 1
            and reference(main_fn[1],ADD) == 2 and reference(main_fn[1],SCALE) == 1
            and reference(main_fn[1],COMBINE) == 2 and reference(main_fn[1],"sample") == 1
            and reference(main_fn[1],"bump") == 1,
            "missing actual individual generated method/caller references")
    sampled = lambda body,name: list(re.finditer(
        rb"\b"+re.escape(funcs[name][0])+rb"\(_g_receiver\.clone\(\),",body))
    add_in_main=sampled(main_fn[1],ADD)
    require(len(add_in_main)==2 and len(sampled(main_fn[1],SCALE))==1
            and len(sampled(funcs[COMBINE][1],ADD))==1 and len(sampled(funcs[COMBINE][1],SCALE))==1
            and main_fn[1].find(funcs["sample"][0]) < add_in_main[1].start() <
                main_fn[1].find(funcs["bump"][0]),
            "different physical sampled MethodVal receiver-before-argument evaluation")
    return {"maintenance": report,"common":common,"counterparts":counterparts,"rows":source_rows,
            "manuals":{ADD:item},"required":sorted(set(counterparts.values())|{snapshot,wrapper})}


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
                    and row["owner"] == MODULE and row["input"] == name and row["input_role"] == "production"
                    and row["input_sha256"] == sha(raw[name]), "different actual original Go counterpart owner")
        elif path in hand_paths:
            name, role = hand_paths[path]
            hand = HAND
            require(set(row) == base|{"input","input_sha256"} and row["role"] == role
                    and row["owner"] == identity(name) and row["input"] == hand
                    and row["input_sha256"] == sha(raw[hand])
                    and (role != "manual_snapshot" or data == raw[hand]),
                    "different actual stable per-method hand output owner")
            seen.add(path)
        else:
            require(set(row) == base and row["role"] == "generated" and row["owner"] == "compiler",
                    "unexpected unowned or falsely retained manual file")
    require(seen == set(hand_paths), "missing actual selected individual hand wrapper/snapshot")
    return report


def contract(row):
    # Whole-file pin is separate from actual declaration, body and receiver ABI.
    return (row.get("receiver_type"),row.get("receiver_mode")) + tuple(row[k] for k in ("id","package","function","go_file","go_file_version",
        "declaration_sha256","body_sha256","signature_sha256","go_signature","argument_modes"))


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
                         old.NATIVE_HELPER_SHA, "valuemethod_native_tools")
    author = old.load_helper(repo / "scripts/verify/verify-typed-ir.py",
                            old.AUTHOR_SHA, "valuemethod_author_tools")
    manual = old.load_helper(repo / "scripts/verify/verify-typed-ir-manual.py",
                            old.MANUAL_HELPER_SHA, "valuemethod_manual_tools")
    compiler = nd.regular(a.compiler)
    compiler_pin = nd.record(compiler)
    fixture = nd.directory(repo / "testdata/typed_ir/manual_value_receiver_regeneration_fixture")
    fixture_pin = fixture_census(nd, fixture)
    proof = a.out
    require(proof.is_absolute() and proof.parent.resolve(strict=True) == proof.parent
            and not os.path.lexists(proof) and repo not in proof.parents, "different fresh proof directory")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):
        (proof / name).mkdir()
    source = proof / "consumer"
    shutil.copytree(fixture / "consumer", source)
    baseline = {name.removeprefix("consumer/"):nd.raw(fixture/name)
                for name in FIXTURE if name.startswith("consumer/")}
    update = dict(baseline, **{"meter.go": nd.raw(fixture/"revisions/meter-v2.go.txt"),
                               PLAN: nd.raw(fixture/"revisions/manual-adapters-v2.json.txt")})
    for data in (baseline,update):
        plan = nd.object_json(data[PLAN])
        require(plan == {"schema":"go2rust-manual-adapters/v4","adapters":[{
            "package":MODULE,"go_file":"meter.go","go_sha256":sha(data["meter.go"]),
            "function":ADD,"rust_file":Path(HAND).name,"rust_sha256":sha(data[HAND]),
            "args":["value"],"receiver_type":"Meter","receiver_mode":"value_receiver"}]},
            "different exact explicit value receiver plan")
    require(baseline[HAND] == update[HAND] and baseline["main.go"] == update["main.go"],
            "different authored generated-only sibling edit")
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
                and nd.record(compiler) == compiler_pin and nd.record(go) == go_pin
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
        require(actual == (b"",expected) and nd.record(binary) == pin, "different actual original Go receiver semantics")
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

    _PHASE="ordinary_explicit_owned_value_method_repeat"
    native("baseline",baseline,BASE)
    first=generate("baseline",baseline)
    repeat=generate("repeat",baseline,previous="baseline")
    require(full["baseline"] == full["repeat"] and first["rows"] == repeat["rows"],
            "same-input complete fresh regeneration drift")

    _PHASE="generated_same_file_method_revision"
    old.author_work(nd,source,update)
    native("updated",update,UPDATE)
    current=generate("updated",update,previous="repeat")
    require(contract(first["rows"][ADD]) == contract(current["rows"][ADD])
            and first["rows"][ADD]["go_sha256"] != current["rows"][ADD]["go_sha256"]
            and first["rows"][ADD]["rust_sha256"] == current["rows"][ADD]["rust_sha256"] == hand_pin,
            "generated sibling revision changed retained manual receiver contract")
    require(first["rows"][SCALE]["body_sha256"] != current["rows"][SCALE]["body_sha256"]
            and first["rows"][SCALE]["signature_sha256"] == current["rows"][SCALE]["signature_sha256"]
            and contract(first["rows"][COMBINE]) == contract(current["rows"][COMBINE]),
            "different explicit generated same-file declaration revision")
    before=nd.raw(records["baseline"][0]/first["counterparts"]["meter.go"])
    after=nd.raw(records["updated"][0]/current["counterparts"]["meter.go"])
    require(rust_function(before,SCALE)[1] != rust_function(after,SCALE)[1],
            "missing actual changed generated sibling method body")
    require(nd.effective(proof,"go-env-after",go,source,env)==profile, "different actual Go profile")

    hidden=proof/"final-detached-inputs"
    hidden.mkdir()
    for path in (source,proof/"modcache",proof/"gocache"):
        path.rename(hidden/path.name)
        require(not os.path.lexists(path), "actual original input at translation path")
    _PHASE="ordinary_actual_go_free_rust_method_lifecycle"
    tools=old.tool_environment(nd,proof)
    results={}
    for key in ("baseline","updated"):
        out,snapshot=records[key]
        results[key]=old.qualify_rust(nd,author,manual,proof,key,out,snapshot,docs[key],natives[key],tools)
    require(nd.census(hidden/"consumer")==old.source_map(update)
            and fixture_census(nd,fixture)==fixture_pin and nd.record(compiler)==compiler_pin
            and all(manual.generated_snapshot(path)==snapshot and nd.census(path)==full[key]
                    for key,(path,snapshot) in records.items()),
            "actual final physical user/generated custody drift")
    nd.emit_json(proof/"RESULT.json",{
        "schema":"go2rust-manual-owned-value-method-regeneration/v1","status":"PASS",
        "manual_id":identity(ADD),"receiver_type":"Meter","receiver_mode":"value_receiver",
        "receiver_abi_sha256":METHOD_ABI,"generated_sibling_id":identity(SCALE),
        "generated_caller_id":identity(COMBINE),"same_checked_go_file":"meter.go",
        "hand_input_sha256":hand_pin,"same_input_complete_regeneration_equal":True,
        "generated_sibling_edit_retained_manual_receiver_contract":True,"previous_outputs_retained":True,
        "actual_raw_go_and_rust_outputs_equal":True,"native_oracles":2,
        "go_on_rust_path":False,"source_at_translation_path":False,
        "candidate_or_promotion":False,"compiler_upgrade":False,
        "compiler":compiler_pin,"rounds":results})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired) as exc:
        stop={"schema":"go2rust-manual-owned-value-method-regeneration/stop-v1","phase":_PHASE,"reason":str(exc)}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as f:
                json.dump(stop,f,sort_keys=True,indent=2)
                f.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
