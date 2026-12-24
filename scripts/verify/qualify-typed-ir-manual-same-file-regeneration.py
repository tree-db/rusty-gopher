#!/usr/bin/env python3
"""Qualify two independent per-function overrides sharing one original Go file.

Reuse the exact ordinary lifecycle tools. A source edit to a generated sibling
re-pins the whole file while preserving both manual declarations; candidate
qualification precedes selective promotion. Never mutate prior output or hand
sources. This is an author test, not a blind acceptance or a compiler upgrade.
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
    "consumer/go.mod": "90603de66bfb8feac262d7ff0ac333f3484d6409e032b89fe68ce23b45f760d3",
    "consumer/sample.go": "e7d20fc8afd08e320dce5b98e933c1f1499f4d38303082a4ed1879a70ddfceb5",
    "consumer/main.go": "b855a848514bcd8fc8d987d980211ac56dd8768cf73c8a649b6352d420bd8965",
    "consumer/manual/fold_visible.rs": "cb65e1032dd8d6447961da289ce6e38b698f4a4cb2975dba5677c71e26ff8c37",
    "consumer/manual/mix_word.rs": "f1ff09062255a82d6f16e63ebe941e10626ce89f23d8648fcc6a80314db8c869",
    "revisions/sample-v2.go.txt": "1683054c8825018ea7d74b3995cfb12bcde106437511959044b64003b3ca3e6e",
    "consumer/manual/manual-adapters.json": "473b85cd33698bda02f510efa0f39ec64483a2b571fd6dc9a5692f534fe0f3f3",
    "revisions/manual-adapters-v2.json.txt": "f6a46f465bb6a55114bab96220ea15eb2122a90957d1f466c9fbf8492d14ebe9",
    "revisions/manual-adapters-promoted.json.txt": "d8721431d55f0631182fe9ae05d01ee1443388f89e46a0d0472d4a3cfa3cab34",
    "revisions/sample-stale-second.go.txt": "212d709b94f6b7c3814334ebbebb8b0569111551892c7256518e43f10e556c77",
    "revisions/manual-adapters-stale-second.json.txt": "a40c303052e02e467ed841b9b86c9ef2633d2c1075f9d0184e34e29f9db2a30b"
}
MODULE = "example.invalid/manualsamefile"
PLAN = "manual/manual-adapters.json"
MAINTENANCE = "go2rust-manual-maintenance.json"
OWNERSHIP = "go2rust-generated-ownership.json"
FIRST = "FoldVisible"
SECOND = "MixWord"
SIBLING = "CombineVisible"
HANDS = {
    FIRST: ("manual/fold_visible.rs", "readonly_visible_bytes", "func(data []byte) uint32",
            "e3c45663d48b3692213ecd9af32ce30528eac445ad7a2e0d63512ab75ee22bca"),
    SECOND: ("manual/mix_word.rs", "value", "func(value uint32) uint32",
             "614b013df5ea23f9b16614239862d8d51afcba4b7cc0bcfc67a3302a91c4c134"),
}
BASE = b"78 34 245\n94 7 293\n7\n"
UPDATE = b"78 34 249\n94 7 297\n7\n"
_PROOF = None
_PHASE = "prerequisite"


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(name):
    return "go.func/v1:" + MODULE + "#" + name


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
            "different immutable ordinary same-file fixture")
    return rows


def original_decl(raw, name):
    start = raw.index(("func " + name + "(").encode())
    end = raw.index(b"\n}", start) + 2
    body = raw.index(b"{", start, end)
    return sha(raw[start:end]), sha(raw[body:end])


# The original counterpart contains ordinary Rust function definitions.
# Get the exact physical function body, not a module-wide string search.
# Ignore ordinary rust quoted literals and comments in the delimiter walk;
# this deliberately small extractor fails closed outside the emitted scope.
TOKEN = re.compile(rb'//[^\n]*|/\*.*?\*/|(?:b|c)?"(?:\\.|[^"\\])*"|(?:b)?\'(?:\\.|[^\'\\])\'|[{}()]|[A-Za-z_][A-Za-z_0-9]*', re.S)


def rust_function(raw, name):
    matches = list(re.finditer(rb"\bfn\s+(s_[0-9]+_g_" + name.encode() + rb")\s*\(", raw))
    require(len(matches) == 1, "different actual same-file original Rust function: " + name)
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
    raise ValueError("missing actual same-file original Rust function interval: " + name)


def check_program(old, nd, output, raw, chosen, candidate, promoted, compiler):
    common = nd.object_json(nd.raw(output / "go2rust-typed-ir.json"))
    manifest = nd.object_json(nd.raw(output / "go2rust-manifest.json"))
    require(common["backend"] == manifest["backend"] == "typed-ir" and common["legacy_fallback"] is False
            and common["packages"] == 1 and common["files"] == 2
            and all(type(common[k]) is int and common[k] > 0 for k in ("functions", "blocks", "operations")),
            "different actual ordinary typed IR command")
    counterparts = {}
    require(len(manifest["files"]) == 2, "different same-file original source census")
    for row in manifest["files"]:
        name = row["go"]
        require(name in ("sample.go", "main.go") and name not in counterparts
                and row["package"] == MODULE and row["role"] == "production"
                and row["sha256"] == sha(raw[name]), "different actual Go source mapping")
        path = str(nd.rel(row["rust"]))
        require(path.endswith(".rs") and path not in counterparts.values(), "different actual source counterpart")
        nd.raw(output / path)
        counterparts[name] = path

    report = nd.object_json(nd.raw(output / MAINTENANCE))
    keys = {"schema", "entry_package", "source_sha256", "compiler_sha256", "manual_manifest_sha256",
            "candidate_id", "generated_bodies", "manual_bodies", "explicitly_promoted", "declarations"}
    if candidate:
        keys.update(("candidate_status", "candidate_original_rust", "candidate_original_rust_sha256"))
    selected = [{"Path": name, "SHA256": sha(raw[name])} for name in ("go.mod", "main.go", "sample.go")]
    selected.append({"Path": "go.sum", "SHA256": "absent"})
    selected.sort(key=lambda row: row["Path"])
    profile = {"Files": selected, "GoVersion": "go1.26.3", "GoOS": "linux",
               "GoArch": "amd64", "GoFlags": "", "IntBits": 64}
    require(set(report) == keys and report["schema"] == "go2rust-manual-maintenance/v1"
            and report["entry_package"] == MODULE and report["compiler_sha256"] == compiler["sha256"]
            and report["manual_manifest_sha256"] == sha(raw[PLAN])
            and report["source_sha256"] == sha(json.dumps(profile, separators=(",", ":")).encode())
            and report["candidate_id"] == (identity(FIRST) if candidate else "")
            and report["explicitly_promoted"] == ([identity(FIRST)] if promoted else [])
            and type(report["manual_bodies"]) is int and report["manual_bodies"] == len(chosen)
            and type(report["generated_bodies"]) is int and report["generated_bodies"] > 0
            and report["generated_bodies"] + report["manual_bodies"] == common["functions"],
            "different actual per-function selected source/compiler/ownership report")
    if candidate:
        require(report["candidate_status"] == "compiler_generated_candidate_not_promoted"
                and report["candidate_original_rust"] == HANDS[FIRST][0]
                and report["candidate_original_rust_sha256"] == sha(raw[HANDS[FIRST][0]]),
                "different actual isolated unpromoted candidate")

    declarations = report["declarations"]
    require(isinstance(declarations, list) and
            [row["id"] for row in declarations] == sorted({row["id"] for row in declarations})
            and len({row["go_file_version"] for row in declarations}) == 1
            and all(row["go_file_version"] in ("go1.26", "go1.26.0") for row in declarations),
            "different actual checked declaration/version census")
    by_id = {row["id"]: row for row in declarations}
    source_rows = {}
    for name in (FIRST, SECOND, SIBLING):
        row = by_id[identity(name)]
        wanted = "manual" if name in chosen else "generated"
        mode, sig, abi = (HANDS[name][1:] if name in HANDS else HANDS[FIRST][1:])
        decl_sha, body_sha = original_decl(raw["sample.go"], name)
        row_keys = {"id","package","function","go_file","go_sha256","go_file_version","declaration_sha256",
                    "body_sha256","signature_sha256","go_signature","argument_modes","ownership","counterpart"}
        if wanted == "manual":
            row_keys.update(("rust_input","rust_sha256","wrapper_path","snapshot_path"))
        require(set(row) == row_keys and row["package"] == MODULE and row["function"] == name
                and row["go_file"] == "sample.go" and row["go_sha256"] == sha(raw["sample.go"])
                and row["declaration_sha256"] == decl_sha and row["body_sha256"] == body_sha
                and row["go_signature"] == sig and row["signature_sha256"] == abi
                and row["argument_modes"] == [mode] and row["ownership"] == wanted
                and row["counterpart"] == counterparts["sample.go"],
                "different actual stable individual original declaration/contract: " + name)
        source_rows[name] = row
    require({row["id"] for row in declarations if row["ownership"] == "manual"}
            == {identity(name) for name in chosen}, "different actual manual body ownership census")

    go_body = nd.raw(output / counterparts["sample.go"])
    caller = nd.raw(output / counterparts["main.go"])
    funcs = {name: rust_function(go_body, name) for name in (FIRST, SECOND, SIBLING)}
    require(len({f[0] for f in funcs.values()}) == 3, "different actual individual Rust body identities")
    for name in (FIRST, SECOND, SIBLING):
        require(funcs[name][0] + b"(" in caller, "missing actual generated caller site: " + name)
    require(funcs[FIRST][0] + b"(" in funcs[SIBLING][1]
            and funcs[SECOND][0] + b"(" in funcs[SIBLING][1],
            "missing actual generated same-file sibling calls to two distinct declarations")

    evidence = nd.object_json(nd.raw(output / "go2rust-manual-adapters.json"))
    require(evidence["schema"] == "go2rust-manual-adapters/receipt-v1"
            and evidence["manifest_sha256"] == sha(raw[PLAN])
            and evidence["manual_bodies"] == len(chosen)
            and len(evidence["adapters"]) == len(chosen), "different actual selected hand body receipt")
    assets, required = {}, set(counterparts.values())
    modules = {}
    for item in evidence["adapters"]:
        name = item["function"]
        require(name in chosen and name not in assets, "unexpected actual individual hand body receipt")
        hand, mode, sig, _ = HANDS[name]
        row = source_rows[name]
        require(item["go_package"] == MODULE and item["go_file"] == "sample.go"
                and item["go_sha256"] == sha(raw["sample.go"]) and item["go_signature"] == sig
                and item["argument_modes"] == [mode] and item["role"] == "manual"
                and item["readonly_bytes"] is (mode == "readonly_visible_bytes")
                and item["original_rust"] == counterparts["sample.go"]
                and item["input_rust_file"] == Path(hand).name and item["rust_sha256"] == sha(raw[hand]),
                "different actual selected individual hand ABI/source ownership")
        snapshot, wrapper = str(nd.rel(item["source_path"])), str(nd.rel(item["wrapper_path"]))
        require(snapshot != wrapper and not {snapshot,wrapper} & required
                and row["rust_input"] == hand and row["rust_sha256"] == sha(raw[hand])
                and row["snapshot_path"] == snapshot and row["wrapper_path"] == wrapper
                and nd.raw(output / snapshot) == raw[hand]
                and sha(nd.raw(output / wrapper)) == item["wrapper_sha256"],
                "different actual individual physical hand snapshot/bridge")
        required.update((snapshot, wrapper))
        require(isinstance(item["module"], str) and re.fullmatch(r"manual_adapter_[0-9]+", item["module"]),
                "different actual manual module identity")
        modules[name] = item["module"].encode()
        assets[name] = item
    require(set(assets) == chosen and len(set(modules.values())) == len(chosen),
            "different actual disjoint selected manual module ownership")
    for name, (_,body) in funcs.items():
        actual = re.findall(rb"crate::(manual_adapter_[0-9]+)::", body)
        require(actual == ([modules[name]] if name in chosen else []),
                "actual individual same-file Rust function invokes wrong or extra hand module: " + name)
    require(not re.search(rb"crate::manual_adapter_[0-9]+::", caller),
            "actual generated caller bypasses original individual function")
    emitted = nd.census(output)
    for name in set(HANDS)-chosen:
        old_hand = raw[HANDS[name][0]]
        require(all(nd.raw(output / nd.rel(path)) != old_hand for path in emitted if path.endswith(".rs")),
                "unselected hand implementation still copied into candidate or promoted output")
    return {"maintenance": report, "common": common, "counterparts": counterparts,
            "rows": source_rows, "manuals": assets, "required": sorted(required)}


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
                    and row["input_sha256"] == sha(raw[name]), "different actual shared original Go counterpart owner")
        elif path in hand_paths:
            name, role = hand_paths[path]
            hand = HANDS[name][0]
            require(set(row) == base|{"input","input_sha256"} and row["role"] == role
                    and row["owner"] == identity(name) and row["input"] == hand
                    and row["input_sha256"] == sha(raw[hand])
                    and (role != "manual_snapshot" or data == raw[hand]),
                    "different actual stable per-function hand output owner")
            seen.add(path)
        else:
            require(set(row) == base and row["role"] == "generated" and row["owner"] == "compiler",
                    "unexpected unowned or falsely retained manual file")
    require(seen == set(hand_paths), "missing actual selected individual hand wrapper/snapshot")
    return report


def contract(row):
    # Whole-file hash is a separate source input pin, not a function's
    # canonical stable identity, source declaration/body or ABI.
    return tuple(row[k] for k in ("id","package","function","go_file","go_file_version",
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
                         old.NATIVE_HELPER_SHA, "samefile_native_tools")
    author = old.load_helper(repo / "scripts/verify/verify-typed-ir.py",
                            old.AUTHOR_SHA, "samefile_author_tools")
    manual = old.load_helper(repo / "scripts/verify/verify-typed-ir-manual.py",
                            old.MANUAL_HELPER_SHA, "samefile_manual_tools")
    compiler = nd.regular(a.compiler)
    compiler_pin = nd.record(compiler)
    fixture = nd.directory(repo / "testdata/typed_ir/manual_same_file_regeneration_fixture")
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
    update = dict(baseline, **{"sample.go": nd.raw(fixture/"revisions/sample-v2.go.txt"),
                               PLAN: nd.raw(fixture/"revisions/manual-adapters-v2.json.txt")})
    promoted_input = dict(update, **{PLAN:nd.raw(fixture/"revisions/manual-adapters-promoted.json.txt")})
    stale = dict(update, **{"sample.go":nd.raw(fixture/"revisions/sample-stale-second.go.txt"),
                           PLAN:nd.raw(fixture/"revisions/manual-adapters-stale-second.json.txt")})
    for wanted, data in (({FIRST,SECOND},baseline),({FIRST,SECOND},update),({SECOND},promoted_input),
                         ({FIRST,SECOND},stale)):
        plan = nd.object_json(data[PLAN])
        require(plan["schema"] == "go2rust-manual-adapters/v1"
                and {row["function"] for row in plan["adapters"]} == wanted
                and len(plan["adapters"]) == len(wanted)
                and all(row["go_sha256"] == sha(data["sample.go"])
                        and row["rust_sha256"] == sha(data[HANDS[row["function"]][0]])
                        for row in plan["adapters"]), "different exact authored per-function selection revision")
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
    hand_pins = {name: sha(baseline[spec[0]]) for name,spec in HANDS.items()}

    def unchanged(raw):
        require(nd.census(source) == old.source_map(raw) and fixture_census(nd, fixture) == fixture_pin
                and nd.record(compiler) == compiler_pin and nd.record(go) == go_pin
                and all(sha(nd.raw(source/HANDS[name][0])) == pin for name,pin in hand_pins.items()),
                "actual user source, hand implementation, tool or fixture drift")
        for key,(path,snapshot) in records.items():
            require(manual.generated_snapshot(path) == snapshot and nd.census(path) == full[key],
                    "actual earlier generation changed during work")

    def native(key, raw, expected):
        unchanged(raw)
        binary = proof/("native-"+key)
        nd.command(proof,"native-"+key+"-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false",
                                              "-o",binary,"."],source,env,timeout=600)
        pin = nd.record(binary)
        actual = nd.command(proof,"native-"+key+"-run",[binary],proof/"native-run-cwd",env,timeout=30,silent=False)
        require(actual == (b"",expected) and nd.record(binary) == pin, "different actual original authored Go output")
        natives[key] = actual
        unchanged(raw)

    def args(key, previous=None, candidate=False):
        out = proof/("generated-"+key)
        require(not os.path.lexists(out), "existing generation")
        argv = [compiler,"translate","--backend","typed-ir","--source",source,"--package",".","--tests","omit",
                "--postprocess","none","--manual-maintain","--out",out,"--manual-adapters",source/PLAN]
        if previous is not None:
            argv.extend(("--manual-previous",records[previous][0]))
        if candidate:
            require(previous is not None, "missing actual previous active ownership")
            argv.extend(("--manual-candidate",identity(FIRST)))
        return out,argv

    def generate(key,raw,chosen,previous=None,candidate=False,promoted=False):
        unchanged(raw)
        out,argv=args(key,previous,candidate)
        nd.emit_json(proof/(key+"-source-before.json"),nd.census(source))
        nd.command(proof,key+"-translate",argv,source,env,timeout=600)
        receipt=check_program(old,nd,out,raw,chosen,candidate,promoted,compiler_pin)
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

    _PHASE="ordinary_two_distinct_manual_bodies_repeat"
    native("baseline",baseline,BASE)
    first=generate("baseline",baseline,{FIRST,SECOND})
    repeat=generate("repeat",baseline,{FIRST,SECOND},previous="baseline")
    keep=lambda row:{k:v for k,v in row.items() if k not in (OWNERSHIP,MAINTENANCE)}
    require(keep(full["baseline"]) == keep(full["repeat"])
            and first["rows"] == repeat["rows"], "same-input regeneration drift")

    _PHASE="same_file_generated_sibling_revision"
    old.author_work(nd,source,update)
    native("updated",update,UPDATE)
    current=generate("updated",update,{FIRST,SECOND},previous="repeat")
    for name in (FIRST,SECOND):
        require(contract(first["rows"][name]) == contract(current["rows"][name])
                and first["rows"][name]["go_sha256"] != current["rows"][name]["go_sha256"],
                "same-file generated edit changed a retained manual declaration")
    require(first["rows"][SIBLING]["body_sha256"] != current["rows"][SIBLING]["body_sha256"]
            and first["rows"][SIBLING]["signature_sha256"] == current["rows"][SIBLING]["signature_sha256"]
            and nd.raw(records["baseline"][0]/first["counterparts"]["sample.go"]) !=
                nd.raw(records["updated"][0]/current["counterparts"]["sample.go"]),
            "missing actual changed generated sibling in same physical counterpart")

    _PHASE="individual_stale_second_function_review"
    old.author_work(nd,source,stale)
    unchanged(stale)
    out,argv=args("stale-second",previous="updated")
    # Use the unchanged original exact refusal helper for this fixture's
    # actual second stable declaration identity, never edit its source.
    old.IDENTITY=identity(SECOND)
    reject=old.reject_attempt(nd,proof,"stale-second",argv,source,env,out,"declaration/body changed")
    unchanged(stale)
    old.author_work(nd,source,update)
    unchanged(update)

    _PHASE="candidate_first_only_second_stays_manual"
    candidate=generate("candidate",update,{SECOND},previous="updated",candidate=True)
    require(all(contract(current["rows"][name]) == contract(candidate["rows"][name])
                for name in (FIRST,SECOND,SIBLING))
            and nd.raw(source/PLAN)==update[PLAN], "candidate changed active manifest or stable source identities")

    _PHASE="candidate_actual_go_free_debug_release_before_selective_promotion"
    hidden=proof/"candidate-detached-inputs"
    hidden.mkdir()
    paths=(source,proof/"modcache",proof/"gocache")
    for path in paths:
        path.rename(hidden/path.name)
        require(not os.path.lexists(path), "actual candidate original input still at translation path")
    require(nd.census(hidden/"consumer")==old.source_map(update),"different detached actual inputs")
    tools=old.tool_environment(nd,proof)
    results={"candidate":old.qualify_rust(nd,author,manual,proof,"candidate",
                records["candidate"][0],records["candidate"][1],docs["candidate"],natives["updated"],tools)}
    require(nd.census(hidden/"consumer")==old.source_map(update) and fixture_census(nd,fixture)==fixture_pin,
            "candidate changed user inputs")
    for path in paths:
        (hidden/path.name).rename(path)
    unchanged(update)

    _PHASE="deliberate_one_function_promotion_after_qualification"
    # Explicit test-author selection change only: the second handwritten
    # function remains active and both user-owned Rust files remain.
    old.author_work(nd,source,promoted_input)
    selected=generate("promoted",promoted_input,{SECOND},previous="updated",promoted=True)
    require(all(contract(candidate["rows"][name])==contract(selected["rows"][name])
                for name in (FIRST,SECOND,SIBLING))
            and selected["rows"][SECOND]["rust_sha256"]==hand_pins[SECOND]
            and sha(nd.raw(source/HANDS[FIRST][0]))==hand_pins[FIRST],
            "selective promotion removed or changed a user implementation")
    require(nd.effective(proof,"go-env-after",go,source,env)==profile, "different actual Go profile")

    final_hidden=proof/"final-detached-inputs"
    final_hidden.mkdir()
    for path in paths:
        path.rename(final_hidden/path.name)
        require(not os.path.lexists(path), "actual original input at translation path")
    _PHASE="ordinary_actual_go_free_rust_lifecycle"
    for key in ("baseline","updated","promoted"):
        out,snapshot=records[key]
        results[key]=old.qualify_rust(nd,author,manual,proof,key,out,snapshot,docs[key],
                 natives["baseline" if key=="baseline" else "updated"],tools)
    require(nd.census(final_hidden/"consumer")==old.source_map(promoted_input)
            and fixture_census(nd,fixture)==fixture_pin and nd.record(compiler)==compiler_pin
            and all(manual.generated_snapshot(path)==snapshot and nd.census(path)==full[key]
                    for key,(path,snapshot) in records.items()), "actual final physical user/generated custody drift")
    nd.emit_json(proof/"RESULT.json",{
        "schema":"go2rust-manual-same-file-per-function-lifecycle/v1","status":"PASS",
        "same_checked_go_file":"sample.go","original_manual_ids":[identity(FIRST),identity(SECOND)],
        "generated_sibling_id":identity(SIBLING),"hand_input_sha256":hand_pins,
        "same_input_regeneration_equal":True,"generated_sibling_edit_retained_both_manual_contracts":True,
        "stale_second_refusal":reject,"candidate_id":identity(FIRST),"candidate_debug_release_before_promotion":True,
        "explicitly_promoted":[identity(FIRST)],"retained_manual":[identity(SECOND)],
        "both_original_hand_inputs_retained":True,"actual_raw_go_and_rust_outputs_equal":True,
        "native_oracles":2,"go_on_rust_path":False,"source_at_translation_path":False,
        "compiler":compiler_pin,"rounds":results})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired) as exc:
        stop={"schema":"go2rust-manual-same-file-per-function-lifecycle/stop-v1","phase":_PHASE,"reason":str(exc)}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as f:
                json.dump(stop,f,sort_keys=True,indent=2)
                f.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
