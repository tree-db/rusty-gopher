#!/usr/bin/env python3
"""Actual ordinary v1 maintenance source-map Cargo diagnostic qualification."""
import argparse
import base64
import hashlib
import json
import os
import shutil
import stat
import subprocess
import sys
from pathlib import Path

MAP = "go2rust-rust-source-map.json"
OWNER = "go2rust-generated-ownership.json"
MAINT = "go2rust-manual-maintenance.json"
IDENTITY = "go.func/v1:example.invalid/mapped-maintenance#Score"
MODULE = "example.invalid/mapped-maintenance"
GO_MAIN = b"package main\nfunc main(){ println(Score(4)) }\n"
GO_SCORE = b"package main\nfunc Score(v int) int { return v+2 }\n"
HAND_GOOD = b"use super::{Arg0, Result0};\npub(super) fn invoke(v: Arg0) -> Result0 { v.wrapping_add(2) }\n"
# Authored deliberately invalid Rust replacement; actual Cargo must
# attribute its type mismatch to the handwritten owner, not generated Go.
HAND_BAD = b"use super::{Arg0, Result0};\npub(super) fn invoke(_v: Arg0) -> Result0 { \"not an integer\" }\n"

def need(ok, detail):
    if not ok:
        raise ValueError(detail)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def raw(path):
    need(path.resolve(strict=True) == path and stat.S_ISREG(path.lstat().st_mode), "different regular physical file")
    return path.read_bytes()

def emit_json(path, obj):
    need(not path.exists(), "nonfresh proof file")
    path.write_text(json.dumps(obj, sort_keys=True, indent=2) + "\n")

def doc(path):
    return json.loads(raw(path))

def census(root):
    need(root.resolve(strict=True) == root and root.is_dir(), "different proof root")
    result = {}
    for path in sorted(root.rglob("*")):
        need(not path.is_symlink(), "symlink in proof tree")
        if path.is_dir():
            continue
        body = raw(path)
        result[str(path.relative_to(root))] = {"bytes": len(body), "sha256": sha(body)}
    return result

def record(out, name, argv, cwd, env, code=0):
    argv = [str(value) for value in argv]
    emit_json(out / (name + ".request.json"), {"argv": argv, "cwd": str(cwd)})
    result = subprocess.run(argv, cwd=cwd, env=env, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, timeout=420, check=False)
    (out / (name + ".stdout")).write_bytes(result.stdout)
    (out / (name + ".stderr")).write_bytes(result.stderr)
    emit_json(out / (name + ".status.json"), {"exit": result.returncode,
              "stdout_sha256": sha(result.stdout), "stderr_sha256": sha(result.stderr)})
    need(result.returncode == code, f"{name} actual exit {result.returncode}, expected {code}")
    return result

def make_manifest(source, hand):
    (source / "owned/bridge.rs").write_bytes(hand)
    manifest = {"schema": "go2rust-manual-adapters/v1", "adapters":[{
        "package": MODULE, "go_file": "score.go", "go_sha256": sha(GO_SCORE),
        "function": "Score", "rust_file": "bridge.rs", "rust_sha256": sha(hand), "args": ["value"]}]}
    (source / "owned/manual.json").write_text(json.dumps(manifest, indent=2) + "\n")

def verify_map(project, has_hand, compiler_sha):
    snap = census(project)
    mapping = doc(project / MAP)
    ownership = doc(project / OWNER)
    maintenance = doc(project / MAINT)
    need(mapping["scope"] == "emitted" and mapping["schema"] == "go2rust-rust-source-map/v2"
         and maintenance["schema"] == "go2rust-manual-maintenance/v1"
         and maintenance["compiler_sha256"] == compiler_sha, "different emitted v1 maintenance map/compiler")
    inner = mapping["ownership"]["files"]
    expected = sorted(inner + [{"path": MAP, "role": "generated", "owner": "compiler",
            "bytes": snap[MAP]["bytes"], "sha256": snap[MAP]["sha256"]}], key=lambda row: row["path"])
    need(ownership["schema"] == mapping["ownership"]["schema"] == "go2rust-generated-ownership/v1"
         and ownership["files"] == expected,
         "different acyclic emitted map / maintenance ownership envelopes")
    rows = {row["path"]: row for row in ownership["files"]}
    need(set(rows) == set(snap) - {OWNER} and len(rows) == len(ownership["files"])
         and all({"bytes": row["bytes"], "sha256": row["sha256"]} == snap[name] for name,row in rows.items())
         and MAINT in {item["path"] for item in inner} and MAP not in {item["path"] for item in inner},
         "different complete generated physical source and ledger")
    roles=[]
    for file in mapping["files"]:
        need(sha(raw(project / file["path"])) == file["sha256"], "different emitted mapped source bytes")
        for interval in file["ranges"]:
            if interval["declaration_id"] == IDENTITY:
                need(interval["go_sha256"] == sha(GO_SCORE) and interval["go_file"] == "score.go",
                     "different stable original declaration identity")
                roles.append(interval["ownership"])
    if has_hand:
        need(sorted(roles) == ["generated_abi_bridge","generated_abi_bridge","handwritten_adapter"],
             "different actual hand and bridge ownership")
    else:
        need(roles == ["generated_body"], "different actual generated candidate ownership")
    return snap,mapping,maintenance

def verify_report(out, label, compiler, project, expected_map, env, want_code):
    pin=sha(raw(project / MAP))
    report=out/(label+"-rust-check.json")
    before=census(project)
    record(out,label+"-diagnose",[compiler,"diagnose-rust","--generated",project,"--report",report,
           "--expected-source-map-sha256",pin],out,env,want_code)
    need(census(project)==before,"diagnostic modified original maintenance output")
    actual=doc(report)
    need(actual["map_scope"]=="emitted" and actual["source_map"]==expected_map
         and actual["source_map_sha256"]==pin and actual["expected_source_map_sha256"]==pin
         and actual["map_integrity"]=="caller_pinned_emitted"
         and actual["source_intact"] and actual["checked_source_intact"]
         and actual["checked_snapshot_sha256"]==actual["project_snapshot_sha256"],
         "different actual pinned diagnosis/immutable source custody")
    cargo=actual["cargo_check"]
    need(cargo["process"]["exit_code"]==(0 if want_code==0 else 101)
         and cargo["succeeded"]==(want_code==0) and cargo["build_finished"]==(want_code==0)
         and cargo["stream_issues"]==[] and cargo["source_map_issues"]==[],
         "different actual Cargo process/protocol result")
    records=[json.loads(line) for line in base64.b64decode(cargo["stdout"],validate=True).splitlines() if line.strip()]
    errors=[row for row in cargo["diagnostics"] if row["level"]=="error"]
    if want_code==0:
        need(actual["status"]=="checked" and actual["phase"]=="complete" and not errors,
             "actual mapped maintenance Cargo success missing")
    else:
        need(actual["status"]=="failed" and actual["phase"]=="cargo_check",
             "authored faulty hand did not reach actual Cargo check")
        errors=[row for row in errors if (row["compiler_message"]["message"].get("code") or {}).get("code")=="E0308"]
        need(len(errors)==1 and errors[0]["primary_status"]=="mapped"
             and errors[0]["primary_owners"]==[{"declaration_id":IDENTITY,"ownership":"handwritten_adapter"}],
             "actual Rust type mismatch was not attributed to exact handwritten owner")
        error=errors[0]
        need(error["compiler_message"] in records and any(
            span["status"]=="mapped" and span["primary"] and
            span["range"]["declaration_id"]==IDENTITY and
            span["range"]["ownership"]=="handwritten_adapter"
            for span in error["span_mappings"]), "missing actual recorded primary source mapping")
    return {"report_sha256":sha(raw(report)), "status":actual["status"],"errors":len(errors),"map_sha256":pin}

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--compiler",type=Path,required=True)
    ap.add_argument("--out",type=Path,required=True)
    a=ap.parse_args()
    need(sys.platform=="linux" and os.uname().machine=="x86_64" and a.compiler.resolve(strict=True)==a.compiler
         and a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists(),
         "different isolated ordinary Linux proof")
    out=a.out;out.mkdir(mode=0o700)
    compiler=a.compiler;compiler_sha=sha(raw(compiler))
    env=dict(os.environ)
    env.update({"GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GOOS":"linux","GOARCH":"amd64",
                "GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GODEBUG":"",
                "GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GOSUMDB":"off","RUSTUP_TOOLCHAIN":"1.93.1"})
    source=out/"source";source.mkdir();(source/"owned").mkdir()
    (source/"go.mod").write_text("module "+MODULE+"\n\ngo 1.26.0\n")
    (source/"main.go").write_bytes(GO_MAIN);(source/"score.go").write_bytes(GO_SCORE)
    make_manifest(source,HAND_GOOD)
    good_source=census(source)
    emit_json(out/"initial-source.json",good_source)
    def generate(label,previous="",candidate=""):
        target=out/label
        argv=[compiler,"translate","--backend","typed-ir","--source",source,"--package",".",
              "--tests","omit","--postprocess","none","--manual-adapters",source/"owned/manual.json",
              "--manual-maintain","--rust-source-map","--out",target]
        if previous:argv+=["--manual-previous",out/previous]
        if candidate:argv+=["--manual-candidate",candidate]
        before=census(source)
        record(out,label+"-translate",argv,out,env)
        need(before==census(source),"translation changed actual original source")
        return target
    active=generate("active")
    active_snap,am,ar=verify_map(active,True,compiler_sha)
    good=verify_report(out,"active",compiler,active,am,env,0)

    make_manifest(source,HAND_BAD)
    bad_source=census(source)
    emit_json(out/"regenerated-source.json",bad_source)
    need({name for name in good_source if good_source[name]!=bad_source[name]}=={"owned/bridge.rs","owned/manual.json"},
         "hand edit changed unrelated original source")
    wrong=generate("regenerated","active")
    wrong_snap,wm,wr=verify_map(wrong,True,compiler_sha)
    need(census(active)==active_snap and raw(active/"src/go/main.rs")==raw(wrong/"src/go/main.rs")
         and raw(active/"src/go/score.rs")==raw(wrong/"src/go/score.rs"),
         "hand-only regeneration changed prior or generated original counterparts")
    error=verify_report(out,"regenerated",compiler,wrong,wm,env,2)

    candidate=generate("candidate","regenerated",IDENTITY)
    candidate_snap,cm,cr=verify_map(candidate,False,compiler_sha)
    need(cr["candidate_id"]==IDENTITY and cr["candidate_status"]=="compiler_generated_candidate_not_promoted"
         and cr["explicitly_promoted"]==[] and census(source)==bad_source
         and raw(source/"owned/bridge.rs")==HAND_BAD and census(wrong)==wrong_snap and census(active)==active_snap,
         "candidate modified hand/original/prior ownership")
    fresh=verify_report(out,"candidate",compiler,candidate,cm,env,0)

    # A test-owned clone with a missing outer marker must fail before
    # Cargo even though its map and the independently kept pin agree.
    stale=out/"missing-envelope";shutil.copytree(candidate,stale)
    (stale/OWNER).unlink()
    stale_report=out/"missing-envelope-rust-check.json"
    record(out,"missing-envelope-diagnose",[compiler,"diagnose-rust","--generated",stale,"--report",stale_report,
           "--expected-source-map-sha256",sha(raw(stale/MAP))],out,env,2)
    sr=doc(stale_report)
    need(sr["status"]=="failed" and sr["phase"]=="source_custody" and "cargo_check" not in sr and
         "checked_project" not in sr and census(candidate)==candidate_snap,
         "missing maintenance envelope reached a tool or changed genuine candidate")
    # Retagging the authenticated v2 envelope as v1, even with a
    # coherent rewritten outer hash and caller pin, must not fall back
    # to the old map-only contract. Never edit the genuine candidate.
    downgraded=out/"counterfeit-v1-envelope";shutil.copytree(candidate,downgraded)
    original_map=raw(downgraded/MAP)
    old_schema=b'"schema": "go2rust-rust-source-map/v2"'
    new_schema=b'"schema": "go2rust-rust-source-map/v1"'
    need(original_map.count(old_schema)==1, "different exact original schema token")
    map_raw=original_map.replace(old_schema,new_schema,1)
    need(len(map_raw)==len(original_map), "different counterfeit schema byte length")
    (downgraded/MAP).write_bytes(map_raw)
    original_outer=raw(downgraded/OWNER)
    old_hash=sha(original_map).encode()
    new_hash=sha(map_raw).encode()
    need(original_outer.count(old_hash)==1, "different exact outer map digest")
    (downgraded/OWNER).write_bytes(original_outer.replace(old_hash,new_hash,1))
    forged=doc(downgraded/OWNER)
    forged_rows={row["path"]:row for row in forged["files"]}
    need(forged_rows[MAP]["bytes"]==len(map_raw) and forged_rows[MAP]["sha256"]==sha(map_raw)
         and set(census(downgraded))==set(candidate_snap)
         and all(value==candidate_snap[path] for path,value in census(downgraded).items() if path not in {MAP,OWNER}),
         "counterfeit outer digest or non-envelope source changed")
    downgrade_report=out/"counterfeit-v1-envelope-rust-check.json"
    record(out,"counterfeit-v1-envelope-diagnose",[compiler,"diagnose-rust","--generated",downgraded,
           "--report",downgrade_report,"--expected-source-map-sha256",sha(map_raw)],out,env,2)
    dr=doc(downgrade_report)
    need(dr["status"]=="failed" and dr["phase"]=="source_custody" and "cargo_check" not in dr and
         "checked_project" not in dr and census(candidate)==candidate_snap,
         "retagged maintenance envelope reached a tool or changed genuine candidate")
    emit_json(out/"RESULT.json",{"schema":"typed-ir-emitted-maintenance-source-map/v2","status":"PASS",
        "compiler_sha256":compiler_sha,"active":good,"regenerated_actual_hand_error":error,"candidate":fresh,
        "missing_envelope_refused_before_cargo":True,"counterfeit_v1_envelope_refused_before_cargo":True,
        "source_unchanged_after_candidate":True,
        "prior_active_generations_preserved":True,"native_application_execution":False,"rust_application_execution":False,
        "actual_cargo_checks":3,"active_snapshot":active_snap,"regenerated_snapshot":wrong_snap,"candidate_snapshot":candidate_snap})

if __name__=="__main__":
    main()
