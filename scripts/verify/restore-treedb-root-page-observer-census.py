#!/usr/bin/env python3
"""Pure custody rejoin for the actual independently retained successful
root-page source/no-grant census, before separately reviewed final
observer authorization. No old compiler is executed here. No source or
provider grant is inferred from this archive. Caller must pin the exact
independently reviewed ledger/source and the separate reviewed scope.
"""
import hashlib
import os
from pathlib import Path
import re
import stat
import subprocess
import zipfile

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def digest(value):
    return type(value) is str and re.fullmatch(r"[0-9a-f]{64}",value) is not None

def gitid(value):
    return type(value) is str and re.fullmatch(r"[0-9a-f]{40}",value) is not None

def restore_root_page_observer_census(nd,driver,collector,wire,archive,proof,ledger,
                                      source_sha,native_sha,empty_manifest_pin,candidate_pin,native_artifact_pin):
    req(type(ledger) is dict and set(ledger)=={"schema","head_commit","head_tree","compiler_tree","internal_tree",
        "archive","members"} and ledger["schema"]=="treedb-original597-root-page-actual-no-grant-member-ledger/v1"
        and all(gitid(ledger[k]) for k in ("head_commit","head_tree","compiler_tree","internal_tree")),
        "missing exact independently retained actual successful root-page source census ledger")
    outer=ledger["archive"]
    req(type(outer) is dict and set(outer)=={"bytes","sha256"} and type(outer["bytes"]) is int
        and 0<outer["bytes"]<=128*1024*1024 and digest(outer["sha256"]),
        "different exact retained root-page census archive bounds")
    nd.raw(archive,outer["bytes"],outer["sha256"])
    rows=ledger["members"]
    req(type(rows) is list and 20<=len(rows)<=100,"different actual retained source census physical roster")
    pins={}
    for row in rows:
        req(type(row) is list and len(row)==4,"different actual retained source census row")
        name,size,checksum,mode=row
        req(type(name) is str and name==nd.rel(name).as_posix() and Path(name).name==name and name not in pins
            and type(size) is int and 0<=size<=nd.LIMIT and digest(checksum)
            and mode in ("0o100644","0o100755") and (mode=="0o100755")== (name=="go2rust"),
            "different exact retained regular source census member")
        pins[name]=(size,checksum,mode)
    required={
        "go2rust","RESULT.json","ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json","PRE-EMISSION-SOURCE-MANIFEST.json",
        "compiler-build.request.json","compiler-build.status.json","compiler-build.stdout","compiler-build.stderr",
        "root-page-preflight.request.json","root-page-preflight.status.json","root-page-preflight.stdout","root-page-preflight.stderr",
        "ACTUAL-PRIOR-ROOT-PAGE-CUSTODY.json","actual-root-page-rejoin-go-list.stdout",
        "actual-root-page-rejoin-go-list.status.json","actual-root-page-rejoin-go-list.stderr",
    }
    req(required.issubset(pins) and "STOP.json" not in pins
        and (pins["PRE-EMISSION-SOURCE-MANIFEST.json"][0],pins["PRE-EMISSION-SOURCE-MANIFEST.json"][1])==tuple(empty_manifest_pin),
        "different actual retained successful no-grant census source roster")
    selected=proof/"retained-actual-no-grant"
    req(not os.path.lexists(selected),"unexpected prior retained source census destination")
    selected.mkdir(mode=0o700)
    contents={}
    expanded=sum(pin[0] for pin in pins.values())
    req(expanded<=160*1024*1024,"overlong retained current source census expanded bytes")
    with zipfile.ZipFile(archive) as z:
        actual_rows=driver.archive_rows(nd,z,len(pins),expanded)
        req(set(actual_rows)==set(pins),"different actual retained source census member census")
        for name,(size,checksum,mode) in pins.items():
            entry=actual_rows[name]
            req(oct(entry.external_attr>>16)==mode and stat.S_IFMT(entry.external_attr>>16)==stat.S_IFREG,
                "different actual retained source census file mode: "+name)
            raw=driver.take(nd,collector,z,actual_rows,name,(size,checksum))
            # Copy only the source proof records and current compiler.
            # The compiler is retained as a non-executable data file until
            # an explicitly matching final current source tree authorizes
            # its use; this pure stage never launches it.
            if name in required:
                path=selected/nd.rel(name)
                nd.emit(path,raw)
                path.chmod(0o400)
                contents[name]=path
    actual_result=nd.object_json(nd.raw(contents["RESULT.json"],*pins["RESULT.json"][:2]))
    req(actual_result["schema"]=="treedb-original597-root-page-generated-subset-pre-emission-census/v1"
        and actual_result["status"]=="PASS"
        and actual_result["source_scope"]=="actual v4 original checked selected local subset"
        and actual_result["actual_original_native_root_page_checks"]==4
        and all(actual_result[k] is False for k in ("provider_observer_grant","generated_output","native_reexecution",
            "rust_execution","new_source_acquisition","selected_root_claim","node_traversal","database_open"))
        and actual_result["empty_manifest_sha256"]==empty_manifest_pin[1],
        "different actual successful no-grant source result scope")
    def record_matches(record,pin,name):
        req(type(record) is dict and set(record)=={"path","bytes","sha256"}
            and type(record["path"]) is str and Path(record["path"]).name==name
            and (record["bytes"],record["sha256"])==tuple(pin),"different retained actual source member receipt: "+name)
    record_matches(actual_result["compiler"],pins["go2rust"][:2],"go2rust")
    record_matches(actual_result["observer_census"],pins["ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json"][:2],"ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json")
    record_matches(actual_result["candidate_json"],candidate_pin,Path(actual_result["candidate_json"]["path"]).name)
    record_matches(actual_result["current_native_artifact"],native_artifact_pin,Path(actual_result["current_native_artifact"]["path"]).name)
    compiler_request=nd.object_json(nd.raw(contents["compiler-build.request.json"]))
    request=nd.object_json(nd.raw(contents["root-page-preflight.request.json"]))
    status=nd.object_json(nd.raw(contents["root-page-preflight.status.json"]))
    compiler_status=nd.object_json(nd.raw(contents["compiler-build.status.json"]))
    stdout=nd.raw(contents["root-page-preflight.stdout"]);stderr=nd.raw(contents["root-page-preflight.stderr"])
    req(compiler_status["exit"]==0 and nd.raw(contents["compiler-build.stdout"])==b""
        and nd.raw(contents["compiler-build.stderr"])==b""
        and compiler_status["stdout_sha256"]==compiler_status["stderr_sha256"]==sha(b"")
        and status["exit"]==2 and type(status["elapsed_ns"]) is int and status["elapsed_ns"]>=0
        and status["stdout_sha256"]==sha(stdout) and status["stderr_sha256"]==sha(stderr)
        and stdout==b"" and request["timeout_seconds"]==1200,
        "different retained actual compiler build and fail-closed no-grant process")
    exe=actual_result["compiler"]["path"]
    build=compiler_request["argv"]
    req(type(build) is list and len(build)==9 and Path(build[0]).name=="go"
        and build[1:]==["build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",exe,"."],
        "different actual original compiler build request")
    argv=request["argv"]
    req(type(argv) is list and len(argv)==20 and argv[:4]==[exe,"translate","--backend","typed-ir"]
        and argv[4]=="--source" and argv[6:14]==["--package","./cmd/page_root_page_probe","--tests","omit","--postprocess","none","--out",argv[13]]
        and argv[14]=="--manual-adapters" and argv[16]=="--manual-dependency-capsules"
        and argv[18]=="--native-init-evidence",
        "different actual retained no-grant command")
    source=Path(argv[5]);out=Path(argv[13]);manifest=Path(argv[17]);manual=Path(argv[15]);native=Path(argv[19])
    req(source.is_absolute() and request["cwd"]==str(source) and source.name=="original-source"
        and out.name=="no-observer-output" and str(out.parent)==str(Path(exe).parent)
        and manifest==source/"cmd/page_root_page_probe/dependency-capsules.json"
        and manual==source/"cmd/page_root_page_probe/page-local-adapters.json"
        and native.is_absolute() and native.name=="fixed-native-artifact-v2.json",
        "different actual source/no-grant native evidence paths")
    # Re-decode the exact prior actual raw exit-2 transport with the
    # existing strict independent generic census parser; not a rerun.
    measured=wire.observed_census(nd,subprocess.CompletedProcess(argv,2,stdout,stderr),
        contents["PRE-EMISSION-SOURCE-MANIFEST.json"],selected/"no-observer-output",source_sha,native_sha)
    recorded=nd.object_json(nd.raw(contents["ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json"]))
    req(measured==recorded and len(measured["roles"])==actual_result["actual_observer_roles"],
        "different raw actual no-grant provider census")
    req(not os.access(contents["go2rust"],os.X_OK),"retained current compiler unexpectedly executable during source-only rejoin")
    return {"observed":measured,"actual_result":actual_result,"compiler_data":contents["go2rust"],
            "compiler_pin":pins["go2rust"][:2],"ledger":ledger,"manifest":contents["PRE-EMISSION-SOURCE-MANIFEST.json"]}
