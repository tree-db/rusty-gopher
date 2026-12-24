#!/usr/bin/env python3
"""Independent locked ordinary Go source batch diagnostics; never run an application."""
import argparse, hashlib, json, os, shutil, stat, subprocess, sys, types
from pathlib import Path

PACKET_SHA = "35f5b6e199df5f87561ea7addd95f6e637afd4453ca61ed47d2c4f7cd8877597"
HELPER_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"

def require(ok, message):
    if not ok:
        raise ValueError(message)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def checked_helper(path):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "noncanonical exact static helper")
    raw = path.read_bytes()
    require(sha(raw) == HELPER_SHA, "different exact retained evidence helper")
    h = types.ModuleType("independent_batch_receipts")
    h.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), h.__dict__)
    return h

def region(raw, row):
    # The frozen independent original modules contain only ordinary ASCII
    # top-level declarations. Rejoin the actual checked function/line bytes.
    lines = raw.splitlines(keepends=True)
    line, column = row["line"], row["column"]
    require(1 <= line <= len(lines) and 1 <= column <= len(lines[line-1]),
            "different actual independent original declaration coordinate")
    offset = sum(len(x) for x in lines[:line-1])
    start = offset
    require(raw[start:start+5] == b"func " and raw[start+column-1:].startswith(row["function"].encode()),
            "different actual original checked declaration location")
    first = raw.index(b"{", start)
    i, depth = first+1, 1
    while i < len(raw) and depth:
        if raw[i] == 123: depth += 1
        if raw[i] == 125: depth -= 1
        i += 1
    require(depth == 0 and row["declaration_sha256"] == sha(raw[start:i])
            and row["body_sha256"] == sha(raw[first:i]), "different actual source body receipt")
    return start, i

def exact_failure(raw, row, start, end):
    f = row["failure"]
    frame = f["frame_span"]
    span = f["span"]
    require(f["stage"] in ("lower", "verify") and f["code"] == "typed-ir-unsupported"
            and f["path"] == row["go_file"] and f["detail"]
            and frame["File"] == span["File"] == 1 and (frame["Start"],frame["End"]) == (start,end)
            and start <= span["Start"] < span["End"] <= end
            and raw[:span["Start"]].count(b"\n")+1 == f["line"]
            and span["Start"]-raw.rfind(b"\n",0,span["Start"]) == f["column"],
            "nonphysical independently reported direct source failure")

def source_census(h, source, frozen):
    return h.census(source) == {k:{"bytes":len(v),"sha256":sha(v)} for k,v in frozen.items()}

def inspect(h, case, raw, report, original):
    require(report["schema"] == "go2rust-typed-ir-diagnostics/v1"
            and report["status"] == "failed" and report["scope"] == "selected"
            and report["normal_failure"] == original and report["limits"],
            "different actual original failure or selected diagnostic scope")
    rows = report["functions"]
    ids = [r["id"] for r in rows]
    require(ids == sorted(set(ids)), "duplicate or unstable reported declaration IDs")
    by = {r["id"]:r for r in rows}
    module = case["module"]
    regions = {}
    for row in rows:
        require(row["package"] == module and row["go_file"] == "main.go"
                and row["go_sha256"] == sha(raw) and row["go_file_version"]
                and row["id"] == "go.func/v1:"+module+"#"+row["function"],
                "different actual checked function identity")
        a,b = region(raw,row)
        regions[row["id"]] = (a,b)
        if row["status"] == "direct_failure":
            exact_failure(raw,row,a,b)
    counts = {key:sum(r["status"] == key for r in rows) for key in report["summary"]}
    require(counts == report["summary"] and sum(counts.values()) == len(rows),
            "different actual diagnostic summary census")
    for row in rows:
        dep = row.get("dependencies") or {}
        for call in dep.get("known",[]):
            target = call["target"]["declaration_id"]
            require(target in by and call["kind"] == "direct_call"
                    and call["span"]["File"] == call["target"]["span"]["File"] == 1
                    and (call["target"]["span"]["Start"],call["target"]["span"]["End"]) == regions[target]
                    and raw[call["span"]["Start"]:call["span"]["End"]].startswith(by[target]["function"].encode()+b"("),
                    "different exact checked source call relationship")
        for path in row.get("blocked_paths",[]):
            route = path["path"]
            require(route[0]==row["id"] and route[-1]==path["failed_declaration_id"]
                    and by[route[-1]]["status"]=="direct_failure"
                    and all(any(c["target"]["declaration_id"]==nxt for c in (by[cur].get("dependencies") or {}).get("known",[]))
                            for cur,nxt in zip(route,route[1:])), "different actual dependency-blocked path")
    planned_direct = []
    for item in case["direct"]:
        row = by.get(item["id"])
        status = "absent" if row is None else row["status"]
        if status == "direct_failure":
            require(item["spanLines"][0] <= row["failure"]["line"] <= item["spanLines"][1],
                    "claimed direct diagnostic outside frozen original declaration")
        planned_direct.append({"id":item["id"],"status":status,
                               "actual_reason":None if row is None else row.get("failure",row.get("reason"))})
    planned_blocked=[]
    for item in case["blocked"]:
        row = by.get(item["id"])
        resolved = [] if row is None else sorted(p["failed_declaration_id"].split("#")[-1] for p in row.get("blocked_paths",[]))
        actual_direct = sorted(x["id"].split("#")[-1] for x in planned_direct if x["status"]=="direct_failure")
        planned_blocked.append({"id":item["id"],"status":"absent" if row is None else row["status"],
                                "actual_direct_dependencies":resolved,"all_actual_expected_direct_dependencies":resolved==actual_direct})
    controls={name:(by.get("go.func/v1:"+module+"#"+name) or {}).get("status","absent") for name in case["supportedControls"]}
    candidates=report["override_candidates"]
    require(all(c["id"] in by and by[c["id"]]["status"]=="direct_failure"
                and by[c["id"]]["reachability"]=="known_reachable" and by[c["id"]].get("manual_contract")
                for c in candidates), "non-actionable candidate claimed as an actual override")
    global_plan=case.get("global",[])
    global_actual=report.get("global_failure")
    if global_actual is not None:
        require(global_actual.get("detail"),"missing actual global diagnostic reason")
        if global_plan:
            require(global_actual["path"]=="main.go"
                    and all(x["spanLines"][0]<=global_actual["line"]<=x["spanLines"][1] for x in global_plan),
                    "different actual global initializer/type failure")
        # A newly encountered global/type/profile limitation in the first
        # module remains an explicit actual limitation, never a fabricated
        # independent function failure.
    return {"scope":"selected","graph_state":report["graph_state"],"normal_failure":original,
            "global_failure":global_actual,"actual_summary":counts,"planned_direct":planned_direct,
            "planned_blocked":planned_blocked,"controls":controls,
            "candidate_ids":[c["id"] for c in candidates],"physical_declarations":len(regions)}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","compiler","packet","evidence"):
        p.add_argument("--"+name,required=True,type=Path)
    a=p.parse_args()
    require(sys.platform=="linux" and os.uname().machine=="x86_64", "different pinned host")
    repo=a.repository.resolve(strict=True)
    h=checked_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py")
    compiler=h.regular(a.compiler); compiler_pin=h.record(compiler)
    packet=h.regular(a.packet); packet_raw=h.raw(packet)
    require(sha(packet_raw)==PACKET_SHA, "different independently locked original source bytes")
    data=h.object_json(packet_raw)
    proof=a.evidence
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),
            "different fresh independent proof root")
    proof.mkdir(mode=0o700)
    h.emit(proof/"LOCKED-SOURCE.json",packet_raw)
    go=Path(shutil.which("go") or "").resolve(strict=True);go_pin=h.record(go)
    require((go_pin["bytes"],go_pin["sha256"])==(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65"),"different actual pinned Go tool binary")
    receipts=[]
    for i,case in enumerate(data["cases"]):
        work=proof/("case-"+str(i+1)); work.mkdir()
        for n in ("consumer","home","tmp","gopath","modcache","gocache"):(work/n).mkdir()
        source=work/"consumer"; frozen={k:v.encode() for k,v in case["files"].items()}
        require(set(frozen)=={"go.mod","main.go"},"different original independent physical source roster")
        for k,v in frozen.items():h.emit(source/h.rel(k),v)
        goroot=go.parent.parent
        env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(work/"home"),"TMPDIR":str(work/"tmp"),"LC_ALL":"C","TZ":"UTC",
             "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"","GOROOT":str(goroot),"GOPATH":str(work/"gopath"),
             "GOMODCACHE":str(work/"modcache"),"GOCACHE":str(work/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
             "CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"","GOPROXY":"off",
             "GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":""}
        h.command(work,"go-version",[go,"version"],source,env)
        before=h.effective(work,"go-env-before",go,source,env)
        require(source_census(h,source,frozen),"different actual original frozen independent source")
        out=work/"generated"; report=work/"diagnostics.json"
        argv=[str(x) for x in (compiler,"translate","--backend","typed-ir","--source",source,"--package",".","--tests","omit",
                               "--postprocess","none","--out",out,"--diagnostics",report,"--diagnostic-scope","selected")]
        h.emit_json(work/"translate.request.json",{"argv":argv,"cwd":str(source),"environment":env})
        result=subprocess.run(argv,cwd=source,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=600,check=False)
        h.emit(work/"translate.stdout",result.stdout);h.emit(work/"translate.stderr",result.stderr)
        h.emit_json(work/"translate.status.json",{"exit":result.returncode,"stdout_sha256":sha(result.stdout),"stderr_sha256":sha(result.stderr)})
        require(source_census(h,source,frozen) and h.record(go)==go_pin and h.record(compiler)==compiler_pin
                and h.raw(packet)==packet_raw and h.effective(work,"go-env-after",go,source,env)==before,
                "different actual source/compiler/Go profile after diagnostic-only translation")
        if result.returncode==0:
            require(out.is_dir() and not report.exists(), "ambiguous successful translation and failed report")
            info={"status":"full_translation_accepted_not_executed","output_census":h.census(out)}
        else:
            require(result.returncode==2 and not os.path.lexists(out),
                    "failed diagnostic translation created partial output or unexpected exit")
            original=h.object_json(result.stderr)
            if report.is_file():
                info=inspect(h,case,frozen["main.go"],h.object_json(h.raw(report)),original)
                info["status"]="independent_diagnostic_observed"
            else:
                info={"status":"diagnostic_report_missing","normal_failure":original}
        h.emit_json(work/"INDEPENDENT-CHECK.json",info)
        receipts.append(info)
    require(len(receipts)==2, "incomplete independent original source cases")
    first,second=receipts
    if first["status"]=="independent_diagnostic_observed":
        direct=first["planned_direct"]
        known=sum(x["status"]=="direct_failure" for x in direct)
        direct_or_local=all(x["status"] in ("direct_failure","local_ir_checked") for x in direct)
        controls=all(x=="local_ir_checked" for x in first["controls"].values())
        blocked=all(x["status"]=="dependency_blocked" and x["all_actual_expected_direct_dependencies"] for x in first["planned_blocked"])
        first_ok=known>=2 and direct_or_local and controls and blocked and first["global_failure"] is None
    else:first_ok=False
    second_ok=(second["status"]=="independent_diagnostic_observed" and second["global_failure"] is not None
               and second["actual_summary"].get("direct_failure",0)==0 and not second["candidate_ids"])
    final={"schema":"independent-locked-batch-function-diagnostics-qualification/v1",
           "status":"PASS" if first_ok and second_ok else "INDEPENDENT_COVERAGE_LIMIT",
           "packet_sha256":PACKET_SHA,"compiler":compiler_pin,"native_application_runs":0,"rust_application_runs":0,
           "frozen_source_unchanged":True,"cases":receipts}
    h.emit_json(proof/"RESULT.json",final)
    if not first_ok or not second_ok:raise SystemExit(1)

if __name__=="__main__":main()
