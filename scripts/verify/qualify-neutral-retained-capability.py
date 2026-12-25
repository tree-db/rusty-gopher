#!/usr/bin/env python3
"""Independently qualify the ordinary retained capability command.

This exact authored fixture has no manual adapter or capsule grant.
The optional Rust source map must establish distinct physical original
method bodies, not infer a body from a Rust method-name suffix. Actual
native and Go-free Rust debug/release output is compared to the fixed
source-derived oracle. No original TreeDB or other workload is run here.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import types

HELPER_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
COVERAGE_SHA = "cb63c1c124df0cce9ad6cdbe813b1f7e65bf3542312b0dac748a031638205b4f"
TABLE_SHA = "415417f6419b5ff296448cf378e2e21b3c49d8532970ac8d6ea8def7c4e2afeb"
TABLE_PATH = "testdata/typed_ir/retained_capability_neutral/source-abi-method-table.json"
FIXTURE = {"go.mod":{"sha256":"608bb6973ef38ed8314ef7f6dfd8a868b7a4e9e43df3717f6c5b614c32defc9e","bytes":47},"cmd/probe/main.go":{"sha256":"6da4c46463f9a26769e962ca0363d89916af1e899c1dd22b8b87193a3b8eb840","bytes":87},"desk/capability.go":{"sha256":"6ac3aa8f4e7c8196880d528e7364857d4c04a6a138e076382dfe28341166716d","bytes":1460},"desk/probe.go":{"sha256":"86c7872ae4dadd512a747bd20fa3eb4367a74653eea30fdbcd82d982d669bd88","bytes":1866}}
ENTRY = "./cmd/probe"
MODULE = "example.invalid/retaineddesk"
SOURCE_OWNERS = {"cmd/probe/main.go": MODULE+"/cmd/probe",
                 "desk/capability.go": MODULE+"/desk", "desk/probe.go": MODULE+"/desk"}
EXPECTED = "retained true true true 10 2 true true false true true\nalias 10 17 17 17 17 71\nsample 29 50 29 29 50 true true true true false true\ngate true true false true true true 17\nnil false false false true true 1000 0 true true true false true\noptional 91 false false false true true true false true\n".encode("ascii")
EXPECTED_SHA = "d892ddf0472c9fead68f65f759e83ed9de3caeb833f9f75e3e8f67ba5a136a5c"
MAP = "go2rust-rust-source-map.json"
MAX_BYTES = 128 * 1024 * 1024
_PROOF = None
_PHASE = "initial_source_custody"


def require(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def raw(path):
    path = Path(path)
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode) and path.stat().st_size <= MAX_BYTES,
            "missing canonical regular bounded proof member: " + str(path))
    data = path.read_bytes()
    require(len(data) <= MAX_BYTES, "oversized physical proof member")
    return data


def json_strict(data):
    def pairs(values):
        out = {}
        for key, value in values:
            require(key not in out, "duplicate JSON proof key")
            out[key] = value
        return out
    out = json.loads(data, object_pairs_hook=pairs)
    require(type(out) is dict, "different proof object root")
    return out


def rel(name):
    require(type(name) is str and name and not any(ch in name for ch in ("\\", "\r", "\n", "\0", ":")),
            "invalid proof relative path")
    p = PurePosixPath(name)
    require(not p.is_absolute() and p.as_posix() == name
            and all(x not in ("", ".", "..") for x in p.parts), "noncanonical proof path")
    return Path(*p.parts)


def inventory(root):
    result = {}
    require(root.is_absolute() and root.resolve(strict=True) == root and root.is_dir(),
            "different canonical inventory root")
    def walk_error(error):
        raise error
    for directory, dirs, files in os.walk(root, topdown=True, followlinks=False, onerror=walk_error):
        dirs.sort()
        files.sort()
        for name in dirs:
            path = Path(directory) / name
            require(not path.is_symlink() and stat.S_ISDIR(path.lstat().st_mode),
                    "nonphysical project directory")
        for name in files:
            path = Path(directory) / name
            value = raw(path)
            result[path.relative_to(root).as_posix()] = {"bytes": len(value), "sha256": sha(value)}
    require(len(result)<=32768 and sum(x["bytes"] for x in result.values())<=512*1024*1024,
            "oversized physical generated/source inventory")
    return result


def load_protected(path, digest, name):
    data = raw(path)
    require(sha(data) == digest, "different pinned helper " + name)
    module = types.ModuleType(name)
    module.__file__ = str(path)
    exec(compile(data, str(path), "exec"), module.__dict__)
    return module


def source_table(path):
    data = raw(path)
    require(sha(data) == TABLE_SHA, "different exact authored source/ABI table")
    table = json_strict(data)
    require(table["schema"] == "rustygopher-neutral-retained-capability-source-abi-method-table/v1"
            and table["entry"] == MODULE+"/cmd/probe" and table["manual_adapter_policy"]["manual_adapters"] == []
            and table["analytic_expected"]["stderr_sha256"] == EXPECTED_SHA
            and table["analytic_expected"]["stderr"].encode("ascii") == EXPECTED,
            "different authored ordinary source/oracle table")
    return table


def physical_declarations(table):
    result = []
    selections = [
        ("type", table["interfaces"]),
        ("type", table["concrete_types"]),
        ("method", table["concrete_methods"]),
        ("function", table["other_original_functions"]),
    ]
    for kind, rows in selections:
        for item in rows:
            stable_id = item.get("source_id", item.get("source_type_id", item.get("id")))
            physical = item["physical"]
            declared = physical["declaration"]
            package = stable_id.split(":", 1)[1].split("#", 1)[0]
            result.append({"id": stable_id, "kind": kind, "go_package": package,
                           "go_file": physical["go_file"], "go_sha256": physical["go_file_sha256"],
                           "declaration_start": declared["start"], "declaration_end": declared["end"],
                           "declaration_sha256": declared["sha256"]})
    require(len(result)==18 and len({x["id"] for x in result})==18
            and len([x for x in result if x["kind"]=="type"])==7,
            "different exact original source declaration census")
    return result


def check_generated(source, generated, table, coverage_helper):
    require(inventory(source) == FIXTURE, "different complete original fixture source")
    actual = inventory(generated)
    require(not any(p.endswith(".go") or "manual_adapter" in p or "go_manual_" in p
                    or "go2rust-manual-" in p or p == "go2rust-generated-ownership.json"
                    for p in actual), "unexpected hand input/manual or Go source in wholly generated fixture")
    manifest = json_strict(raw(generated / "go2rust-manifest.json"))
    typed = json_strict(raw(generated / "go2rust-typed-ir.json"))
    require(typed["backend"] == manifest["backend"] == "typed-ir"
            and typed["legacy_fallback"] is False and typed["packages"] == 2 and typed["files"] == 3
            and all(type(typed[x]) is int and typed[x] > 0 for x in ("functions","blocks","operations")),
            "different ordinary common typed-IR source or body census")
    counterparts = {}
    require(type(manifest["files"]) is list and len(manifest["files"]) == 3,
            "different complete Go counterpart census")
    for row in manifest["files"]:
        name, path = row["go"], row["rust"]
        require(name in SOURCE_OWNERS and name not in counterparts and row["package"]==SOURCE_OWNERS[name]
                and row["role"]=="production" and row["sha256"]==FIXTURE[name]["sha256"]
                and path not in counterparts.values() and path.endswith(".rs"),
                "different exact original Go counterpart mapping")
        require(raw(generated / rel(path)).startswith(("// Typed Go source counterpart: "+name+"\n").encode()),
                "different actual physical Rust counterpart header")
        counterparts[name] = path
    require(set(counterparts) == set(SOURCE_OWNERS), "omitted original source counterpart")
    source_map = json_strict(raw(generated / MAP))
    require(set(source_map)=={"schema","scope","emitted_functions","ownership","files","unmapped_intervals"}
            and source_map["schema"]=="go2rust-rust-source-map/v1" and source_map["scope"]=="emitted"
            and source_map["emitted_functions"]==typed["functions"],
            "different actual ordinary emitted physical source map")
    ownership = source_map["ownership"]
    require(set(ownership)=={"schema","files"} and ownership["schema"]=="go2rust-generated-ownership/v1"
            and type(ownership["files"]) is list,
            "different embedded actual physical project ownership")
    owners = {}
    for own in ownership["files"]:
        path=own["path"]
        require(path not in owners and path!=MAP and path in actual
                and own["role"] in ("generated","go_counterpart")
                and type(own["bytes"]) is int
                and {"bytes":own["bytes"],"sha256":own["sha256"]}==actual[path],
                "different embedded original generated source ownership")
        rel(path)
        base={"path","role","owner","bytes","sha256"}
        if own["role"]=="generated":
            require(set(own)==base and own["owner"]=="compiler", "different compiler-generated asset role")
        else:
            require(set(own)==base|{"input","input_role","input_sha256"},"different Go counterpart owner row")
        owners[path]=own
    require(set(owners)|{MAP}==set(actual) and len({p.lower() for p in actual})==len(actual),
            "incomplete or ambiguous independently measured generated ownership inventory")
    require({p for p,row in owners.items() if row["role"]=="go_counterpart"}==set(counterparts.values()),
            "different exact generated Go counterpart ownership roster")
    for name,path in counterparts.items():
        row=owners[path]
        require(row["role"]=="go_counterpart" and row["owner"]==SOURCE_OWNERS[name]
                and row.get("input")==name and row.get("input_role")=="production"
                and row.get("input_sha256")==FIXTURE[name]["sha256"],
                "different original counterpart ownership")
    ranges, unmapped = source_map["files"], source_map["unmapped_intervals"]
    require(type(ranges) is list and [r["path"] for r in ranges]==sorted(counterparts.values())
            and type(unmapped) is list, "different exact physical source-map file roster")
    expected_count = 0
    intervals = {path: [] for path in counterparts.values()}
    for file in ranges:
        require(file["sha256"]==owners[file["path"]]["sha256"] and type(file["ranges"]) is list,
                "different physical generated source map file bytes")
        for row in file["ranges"]:
            require(row["ownership"]=="generated_body", "unexpected manual/bridge original body role")
            intervals[file["path"]].append((row["rust_start"],row["rust_end"]))
            expected_count+=1
    for row in unmapped:
        require(set(row) in ({"path","rust_start","rust_end","reason"},
                             {"path","rust_start","rust_end","reason","declaration_id"})
                and row["path"] in counterparts.values()
                and row["reason"] in ("synthetic_package_initializer","synthetic_lexical_frame"),
                "unproved original emitted body or unsupported coordinate interval")
        intervals[row["path"]].append((row["rust_start"],row["rust_end"]))
        expected_count+=1
    require(expected_count == source_map["emitted_functions"], "different emitted body interval census")
    for path, bounds in intervals.items():
        prior=0
        for start,end in sorted(bounds):
            require(type(start) is int and type(end) is int and prior<=start<end<=actual[path]["bytes"],
                    "overlapping or invalid physical original/synthetic function intervals")
            prior=end
    physical = coverage_helper.verify_original_declaration_coverage(
        source, generated, physical_declarations(table), counterparts, ranges, ownership["files"])
    require(physical["status_counts"]=={"source_type_metadata_only":7,"generated_body":11}
            and physical["original_callable_declarations"]==physical["original_covered_callable_declarations"]==11
            and not physical["additional_mapped_declarations_not_counted"],
            "unobserved original callable physical body; explicit source-map proof required")
    # Same At spelling on two nominal types must resolve to two original
    # physical ranges. The actual map, not a Rust function suffix, joins them.
    ats=[x for x in physical["original_declarations"] if x["id"].endswith(("#panel.At","#simple.At"))]
    require(len(ats)==2 and len({(r["rust_file"],r["rust_start"],r["rust_end"])
            for x in ats for r in x["physical_ranges"]})>=2,
            "different actual physical distinct nominal At method identities")
    require(raw(generated/"Cargo.toml")==b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n'
            and raw(generated/"Cargo.lock")==b'# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',
            "different fixed ordinary dependency-free Cargo crate")
    require(not any(p in {"build.rs",".cargo","rust-toolchain","rust-toolchain.toml","src/lib.rs"}
                    or p.startswith((".cargo/","src/bin/","examples/","tests/","benches/")) for p in actual),
            "unexpected alternate ordinary build target, toolchain, or build script")
    return {"physical":physical,"files":actual,"counterparts":counterparts,
            "source_map_sha256":actual[MAP]["sha256"],"typed_ir_sha256":actual["go2rust-typed-ir.json"]["sha256"]}


def verify_oracle(proof):
    require(sha(EXPECTED)==EXPECTED_SHA, "different source-derived neutral oracle")
    results = {}
    for label in ("native-run", "debug-run", "release-run"):
        status=raw(proof/(label+".status"))
        stdout=raw(proof/(label+".stdout"))
        stderr=raw(proof/(label+".stderr"))
        require(status==b"0\n" and stdout==b"" and stderr==EXPECTED,
                label+": different actual original ordinary capability transcript")
        results[label]={"exit":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),"stderr_bytes":len(stderr)}
    return results


def main():
    global _PROOF, _PHASE
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary",required=True,type=Path)
    parser.add_argument("--source",required=True,type=Path)
    parser.add_argument("--evidence",required=True,type=Path)
    args=parser.parse_args()
    repo=Path(__file__).resolve().parents[2]
    binary=args.binary.resolve(strict=True)
    original=args.source.resolve(strict=True)
    proof=args.evidence.resolve()
    require(proof!=original and not proof.is_relative_to(original) and not original.is_relative_to(proof),
            "overlapping source/evidence custody")
    require(inventory(original)==FIXTURE,"different exact held ordinary source fixture")
    helper=load_protected(repo/"scripts/verify/verify-typed-ir.py",HELPER_SHA,"ordinary")
    coverage=load_protected(repo/"scripts/verify/verify-original-declaration-coverage.py",COVERAGE_SHA,"physical_coverage")
    table=source_table(repo/TABLE_PATH)
    proof.mkdir(parents=True,exist_ok=False)
    _PROOF=proof
    _PHASE="ordinary_source_snapshot_and_tool_custody"
    source, source_expected=helper.snapshot_source(original,proof)
    require(source_expected==FIXTURE,"different staged source fixture")
    (proof/"SOURCE-ABI-METHOD-TABLE.json").write_bytes(raw(repo/TABLE_PATH))
    env=os.environ.copy()
    env.update(GOWORK="off",GOPROXY="off",GOSUMDB="off",GOTOOLCHAIN="local",GOENV="off",
               GOFLAGS="",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
               GOEXPERIMENT="",GODEBUG="",GOCACHEPROG="",RUSTUP_TOOLCHAIN="1.93.1",LC_ALL="C",TZ="UTC")
    go=Path(shutil.which("go") or "").resolve(strict=True)
    require(go.is_file(),"missing pinned Go executable")
    require(helper.successful("go-version",[go,"version"],source,env,proof).stdout.strip()
            ==b"go version go1.26.3 linux/amd64","different pinned Go version")
    rust=Path(helper.successful("rustc-path",["rustup","which","rustc"],source,env,proof).stdout.decode().strip()).resolve(strict=True)
    cargo=Path(helper.successful("cargo-path",["rustup","which","cargo"],source,env,proof).stdout.decode().strip()).resolve(strict=True)
    rust_tools,empty_path,home,tmp,cargo_home=(proof/x for x in ("rust-tools","empty-path","rust-home","rust-tmp","rust-cargo-home"))
    for p in (rust_tools,empty_path,home,tmp,cargo_home):
        p.mkdir()
    tools={}
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld"):
        found=(rust.parent/name if name in ("cargo","rustc","rustdoc") else shutil.which(name))
        require(found is not None,"missing allowed Rust tool "+name)
        p=Path(found).resolve(strict=True)
        require(p.is_file() and os.access(p,os.X_OK),"different actual executable "+name)
        (rust_tools/name).symlink_to(p)
        tools[name]={"path":str(p),"sha256":helper.sha(p)}
    clean={"PATH":str(rust_tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC",
           "CARGO_HOME":str(cargo_home),"RUSTC":str(rust),"CARGO_NET_OFFLINE":"true"}
    run_env=clean|{"PATH":str(empty_path)}
    require(not shutil.which("go",path=clean["PATH"]) and not shutil.which("go",path=run_env["PATH"]),
            "Go unexpectedly on Rust process path")
    require(helper.successful("rustc-version",[rust,"--version"],proof,clean,proof).stdout.startswith(b"rustc 1.93.1 "),
            "different pinned Rust version")
    require(helper.successful("cargo-version",[cargo,"--version"],proof,clean,proof).stdout.startswith(b"cargo 1.93.1 "),
            "different pinned Cargo version")
    native=proof/"native"
    _PHASE="ordinary_original_native_oracle"
    helper.successful("native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",native,ENTRY],source,env,proof)
    n=helper.run("native-run",[native],source,env,proof)
    require((n.returncode,n.stdout,n.stderr)==(0,b"",EXPECTED),"different actual native ordinary source oracle")
    helper.require_source_snapshot(source,FIXTURE)
    generated=proof/"generated"
    _PHASE="ordinary_generated_source_map_translation"
    helper.successful("translate",[binary,"translate","--backend","typed-ir","--source",source,"--package",ENTRY,
                                  "--tests","omit","--postprocess","none","--rust-source-map","--out",generated],
                      source,env,proof)
    _PHASE="ordinary_independent_physical_declaration_coverage"
    initial=check_generated(source,generated,table,coverage)
    (proof/"PHYSICAL-DECLARATION-COVERAGE.json").write_text(json.dumps(initial["physical"],indent=2)+"\n")
    target=proof/"rust-target"
    detached=proof/"source-detached"
    source.rename(detached)
    require(not source.exists(),"staged original Go module was not detached")
    bind={}
    try:
        for mode in ("debug","release"):
            _PHASE="ordinary_go_free_rust_"+mode
            command=[cargo,"build","--locked","--offline","--target-dir",target]
            if mode=="release":
                command.append("--release")
            helper.successful(mode+"-build",command,generated,clean,proof)
            exe=target/mode/"go2rust-output"
            dep=target/mode/"go2rust-output.d"
            data=raw(dep)
            (proof/(mode+"-sources.d")).write_bytes(data)
            linked=helper.bound_dependency_sources(data,dep,exe,generated)
            require(all(p.is_relative_to(generated) and p.is_file() and p.resolve(strict=True)==p for p in linked)
                    and all(generated/rel(p) in linked for p in initial["counterparts"].values()),
                    "non-generated source or missing counterpart in actual rustc linkage")
            bind[mode]={"binary_sha256":helper.sha(exe),"linked_sources":sorted(p.relative_to(generated).as_posix() for p in linked)}
            require(inventory(generated)==initial["files"],"generated project changed during Rust build")
            r=helper.run(mode+"-run",[exe],generated,run_env,proof)
            require((r.returncode,r.stdout,r.stderr)==(0,b"",EXPECTED),mode+": actual ordinary capability oracle differs")
            # Retain the actual measured executable, separate from Cargo
            # cache/target cleanup. No new Rust invocation or source change.
            retained=proof/("rust-"+mode)
            require(not retained.exists() and not retained.is_symlink()
                    and helper.sha(exe)==bind[mode]["binary_sha256"],
                    "different actual measured Rust executable before retention")
            shutil.copyfile(exe,retained)
            retained.chmod(0o755)
            require(helper.sha(retained)==bind[mode]["binary_sha256"],
                    "different retained actual measured Rust executable")
            bind[mode]["retained_executable"]=retained.name
    finally:
        detached.rename(source)
    require(inventory(original)==FIXTURE and inventory(source)==FIXTURE,"original source custody changed")
    final=check_generated(source,generated,table,coverage)
    require(final==initial,"generated physical source/map receipt changed")
    _PHASE="ordinary_complete_independent_oracle"
    results=verify_oracle(proof)
    custody={"compiler_sha256":helper.sha(binary),"native_binary_sha256":helper.sha(native),"go":str(go),
             "rust":str(rust),"cargo":str(cargo),"rust_tools":tools,"build_environment":clean,
             "run_environment":run_env,"staged_source_detached_during_rust":True,"go_on_rust_path":False}
    (proof/"TOOL-CUSTODY.json").write_text(json.dumps(custody,indent=2)+"\n")
    (proof/"RESULT.json").write_text(json.dumps({"schema":"go2rust-neutral-retained-capability-ordinary-oracle/v1",
        "status":"PASS","process_results":results,"source_table_sha256":TABLE_SHA,
        "source_map_sha256":initial["source_map_sha256"],"generated_file_census":initial["files"],
        "original_generated_callable_bodies":11,"original_type_metadata":7,"linked":bind,
        "manual_adapters":False,"capsule":False,"TreeDB_workload":False,
        "typed_dynamic_method_set_abi_receipt_claim":False,"provider_grant":False},indent=2)+"\n")
    # Keep the exact measured native and Rust executable copies plus
    # process/.d evidence. Only the ephemeral Cargo target cache is removed.
    shutil.rmtree(target)


if __name__=="__main__":
    try:
        main()
    except Exception as exc:
        if _PROOF is not None and _PROOF.is_dir():
            (_PROOF/"STOP.json").write_text(json.dumps({
                "schema":"go2rust-neutral-retained-capability-ordinary-oracle/stop-v1",
                "phase":_PHASE,"reason":str(exc)},indent=2)+"\n")
        raise
