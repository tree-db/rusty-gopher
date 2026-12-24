#!/usr/bin/env python3
"""Independent locked ordinary Go source batch diagnostics; never run an application."""
import argparse, hashlib, io, json, os, re, shutil, stat, subprocess, sys, types, zipfile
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
    return start, first, i

def complete_call(raw, name, span, caller):
    start, end = span["Start"], span["End"]
    decl_start, body_start, body_end = caller
    prefix = name.encode() + b"("
    if not (span["File"] == 1 and decl_start <= body_start < start < end < body_end
            and raw[start:end].startswith(prefix)):
        return False
    # Locked ASCII sources contain simple direct/nested calls, not quoted
    # operands/comments. Require the actual complete matching parentheses.
    if start > body_start + 1 and (raw[start-1:start].isalnum() or raw[start-1:start] in (b"_",b".")):
        return False
    depth = 0
    for i in range(start+len(name), end):
        c = raw[i]
        if c in (34,39,96) or raw[i:i+2] in (b"//",b"/*"):
            return False
        if c == 40: depth += 1
        if c == 41:
            depth -= 1
            if depth == 0: return i+1 == end
            if depth < 0: return False
    return False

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
        a,body,b = region(raw,row)
        regions[row["id"]] = (a,body,b)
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
                    and (call["target"]["span"]["Start"],call["target"]["span"]["End"]) == (regions[target][0],regions[target][2])
                    and complete_call(raw,by[target]["function"],call["span"],regions[row["id"]]),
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
    candidate_ids=[c["id"] for c in candidates]
    require(candidate_ids == sorted(set(candidate_ids)), "duplicate or unstable actual override candidates")
    candidate_keys={"id","package","go_file","go_sha256","function","args","signature_sha256",
                    "go_file_version","body_sha256"}
    contract_keys={"id","package","function","go_file","go_sha256","go_file_version","declaration_sha256",
                   "body_sha256","signature_sha256","go_signature","argument_modes"}
    for candidate in candidates:
        candidate_id=candidate["id"]
        require(candidate_id in by, "actual override candidate has no checked declaration")
        row=by[candidate_id]
        contract=row.get("manual_contract")
        require(set(candidate)==candidate_keys and isinstance(contract,dict)
                and set(contract)==contract_keys and row["status"]=="direct_failure"
                and row["reachability"]=="known_reachable" and row["probe_eligible"]
                and row["role"]=="function" and not row["generic"],
                "non-actionable candidate claimed as an actual override")
        for key in contract_keys-{"argument_modes","signature_sha256"}:
            require(contract[key]==row[key], "different actual original checked candidate contract")
        require(isinstance(contract["signature_sha256"],str)
                and re.fullmatch(r"[0-9a-f]{64}",contract["signature_sha256"])
                and isinstance(contract["argument_modes"],list)
                and all(isinstance(mode,str) and mode for mode in contract["argument_modes"]),
                "invalid actual candidate ABI contract")
        expected={key:contract[key] for key in candidate_keys-{"args"}}
        expected["args"]=contract["argument_modes"]
        require(candidate==expected, "different full actual actionable candidate payload")
    # Positive coverage independent of the recommendation/contract:
    # identify physically checked ordinary int-returning direct cases
    # with zero/one int parameter and source-verified reachability.
    roots={"go.func/v1:"+module+"#main"}
    reachable=set()
    while roots:
        current=roots.pop()
        if current in reachable or current not in by: continue
        reachable.add(current)
        roots.update(c["target"]["declaration_id"] for c in
                     (by[current].get("dependencies") or {}).get("known",[]))
    eligible={}
    for item in case["direct"]:
        row=by.get(item["id"])
        if row is None or row["status"]!="direct_failure" or row["id"] not in reachable: continue
        start,body,_=regions[row["id"]]
        declaration=raw[start:body]
        m=re.fullmatch(rb"func "+re.escape(row["function"].encode())+rb"\((?:([A-Za-z_][A-Za-z_0-9]*) int)?\) int ",declaration)
        if m is None: continue
        modes=["value"] if m[1] is not None else []
        require(row["go_signature"] == ("func("+m[1].decode()+" int) int" if m[1] is not None else "func() int"),
                "different independently checked simple value signature")
        eligible[row["id"]]=modes
    require(set(eligible)<=set(candidate_ids), "missing positively required actionable override recommendation")
    for candidate in candidates:
        if candidate["id"] in eligible:
            require(candidate["args"]==eligible[candidate["id"]], "different independent ordinary value argument modes")
    candidate_coverage="positive" if eligible else "untested_no_independently_eligible_direct_failure"
    global_plan=case.get("global",[])
    global_actual=report.get("global_failure")
    if global_actual is not None:
        require(global_actual==original and global_actual.get("detail"),
                "different actual global diagnostic versus structured rejection")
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
            "candidate_ids":candidate_ids,"positive_candidate_coverage":candidate_coverage,
             "independently_eligible_candidate_ids":sorted(eligible),"physical_declarations":len(regions)}

RETAINED_OUTER=(20592554,"483b85d9fe04bc99b582c07d76685150cd0589909ee86992c1b0ed3340e26f17")
RETAINED_MEMBERS={
  "independent-batch-diagnostics-compiler": [
    37693827,
    "24af882d2a5297a84d12687e4fecd5c6b5e9921a24e0e860b6d3ed1a9516eed1"
  ],
  "independent-batch-diagnostics-proof/LOCKED-SOURCE.json": [
    3048,
    "35f5b6e199df5f87561ea7addd95f6e637afd4453ca61ed47d2c4f7cd8877597"
  ],
  "independent-batch-diagnostics-proof/RESULT.json": [
    4190,
    "e080db762638afc69f74c2f8c33e4bbc19e5052a71d098d28e20c3db2d016d4a"
  ],
  "independent-batch-diagnostics-proof/case-1/INDEPENDENT-CHECK.json": [
    2396,
    "8dc0c6b25e1ba20fb0c8dce3890a6c3e8345dc44b6ae14b9decb0dbb67d9b06c"
  ],
  "independent-batch-diagnostics-proof/case-1/consumer/go.mod": [
    63,
    "b882901bacdcb669caa5b57fa4fbef8a2be8489320f9f29e27474ebefa7c322d"
  ],
  "independent-batch-diagnostics-proof/case-1/consumer/main.go": [
    420,
    "494a20d563f8d6a85bc36bd94431c244e88b0ea7cafefa14b697258923d26d7c"
  ],
  "independent-batch-diagnostics-proof/case-1/diagnostics.json": [
    17908,
    "9378a7055128b438770de20cb8ecca9f61e02d175525a2728ca11ee3dd8bb8f8"
  ],
  "independent-batch-diagnostics-proof/case-1/go-env-after.request.json": [
    1665,
    "f6a90137e1a7b5bc396d360fc8c325229678a1a058e5630da69669edbecb879e"
  ],
  "independent-batch-diagnostics-proof/case-1/go-env-after.status.json": [
    190,
    "cf0938ceb303ae3d53674c928e1c383eae63c61548329277abc98fbb8bf731e3"
  ],
  "independent-batch-diagnostics-proof/case-1/go-env-after.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "independent-batch-diagnostics-proof/case-1/go-env-after.stdout": [
    736,
    "c6126696a2f52d928af9dea04dab5257e8e0953344f97295a080d41ce4b9f213"
  ],
  "independent-batch-diagnostics-proof/case-1/go-env-before.request.json": [
    1665,
    "f6a90137e1a7b5bc396d360fc8c325229678a1a058e5630da69669edbecb879e"
  ],
  "independent-batch-diagnostics-proof/case-1/go-env-before.status.json": [
    190,
    "cf0938ceb303ae3d53674c928e1c383eae63c61548329277abc98fbb8bf731e3"
  ],
  "independent-batch-diagnostics-proof/case-1/go-env-before.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "independent-batch-diagnostics-proof/case-1/go-env-before.stdout": [
    736,
    "c6126696a2f52d928af9dea04dab5257e8e0953344f97295a080d41ce4b9f213"
  ],
  "independent-batch-diagnostics-proof/case-1/go-version.request.json": [
    1255,
    "6eb4d53e203263656a78c1a13e82423a9000c402dccf4432f6c9c278a3ca6dc4"
  ],
  "independent-batch-diagnostics-proof/case-1/go-version.status.json": [
    190,
    "f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"
  ],
  "independent-batch-diagnostics-proof/case-1/go-version.stdout": [
    32,
    "8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"
  ],
  "independent-batch-diagnostics-proof/case-1/go-version.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "independent-batch-diagnostics-proof/case-1/translate.request.json": [
    1747,
    "3d87e6605ab0ea69b0dad1ebf3957b206f0cea2731be18feb863ce8355135196"
  ],
  "independent-batch-diagnostics-proof/case-1/translate.status.json": [
    190,
    "ad0084f2d1fc423847234a5a62ef8fd417bdeadc30ddd8864f40d2e44758f7db"
  ],
  "independent-batch-diagnostics-proof/case-1/translate.stderr": [
    131,
    "5ab97886fbb62b7faf69e39f9fa0db2928f05f846d93f8fb76b5f6e3daf1448e"
  ],
  "independent-batch-diagnostics-proof/case-1/translate.stdout": [
    1349,
    "624dc0090822042b0cd96ed89f3bc9f7cc048c2a1409754be9b81743de222a6a"
  ],
  "independent-batch-diagnostics-proof/case-2/INDEPENDENT-CHECK.json": [
    783,
    "76952db7319159031098e990adfaaa5d55f67eb269ade981bf158adbb0c1134f"
  ],
  "independent-batch-diagnostics-proof/case-2/consumer/go.mod": [
    63,
    "ecb7ff8df9d4adba35daa7ac59f71c6118d523b5ecdd14bf123dbb44240e9521"
  ],
  "independent-batch-diagnostics-proof/case-2/consumer/main.go": [
    113,
    "b3fc4959aa6de477aab505cd45e142b4bb7809c84201e438a29388088354d981"
  ],
  "independent-batch-diagnostics-proof/case-2/diagnostics.json": [
    4359,
    "1fa3436d956816691ee1d6c68b52a67f9f3d2eef047fd9b87790ca7df75e923f"
  ],
  "independent-batch-diagnostics-proof/case-2/go-env-after.request.json": [
    1665,
    "a57d315e59456af28c8270bd8f12d07be1aeed7e84d56843eddc66f3fc2b2838"
  ],
  "independent-batch-diagnostics-proof/case-2/go-env-after.status.json": [
    190,
    "723f0db3702586fa4fb800564a18a22cca194219b731871449ddf6c78af99fa9"
  ],
  "independent-batch-diagnostics-proof/case-2/go-env-after.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "independent-batch-diagnostics-proof/case-2/go-env-after.stdout": [
    736,
    "fcf14b8b930f41f54349e6c5ec8a6226a563abee19e2c134b39f98f4a3f19c85"
  ],
  "independent-batch-diagnostics-proof/case-2/go-env-before.request.json": [
    1665,
    "a57d315e59456af28c8270bd8f12d07be1aeed7e84d56843eddc66f3fc2b2838"
  ],
  "independent-batch-diagnostics-proof/case-2/go-env-before.status.json": [
    190,
    "723f0db3702586fa4fb800564a18a22cca194219b731871449ddf6c78af99fa9"
  ],
  "independent-batch-diagnostics-proof/case-2/go-env-before.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "independent-batch-diagnostics-proof/case-2/go-env-before.stdout": [
    736,
    "fcf14b8b930f41f54349e6c5ec8a6226a563abee19e2c134b39f98f4a3f19c85"
  ],
  "independent-batch-diagnostics-proof/case-2/go-version.request.json": [
    1255,
    "45f75c3ab539ad24b8b9989b0b762c8459d50dcce7c1feaaa060e5342919c333"
  ],
  "independent-batch-diagnostics-proof/case-2/go-version.status.json": [
    190,
    "f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"
  ],
  "independent-batch-diagnostics-proof/case-2/go-version.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "independent-batch-diagnostics-proof/case-2/go-version.stdout": [
    32,
    "8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"
  ],
  "independent-batch-diagnostics-proof/case-2/translate.request.json": [
    1747,
    "ab1f979cfbdde904490a1318d99966ad9f2315dd656fc5661791dcdb98ac2965"
  ],
  "independent-batch-diagnostics-proof/case-2/translate.stderr": [
    120,
    "f73d00f748cba8e091363e3a10080b9743c715212256c397a755025a5f7b0542"
  ],
  "independent-batch-diagnostics-proof/case-2/translate.status.json": [
    190,
    "616285427c4b290d2f203d8bcf476921516625111f97f73e08acab11353f5584"
  ],
  "independent-batch-diagnostics-proof/case-2/translate.stdout": [
    505,
    "45ca6f2e88de7d9c13ed26cc2c7c80e194ba2b07503e0aaaf9a774ce1b8e1db1"
  ]
}

def qualification(receipts,compiler_pin):
    require(len(receipts)==2, "incomplete independent original source cases")
    first,second=receipts
    if first["status"]=="independent_diagnostic_observed":
        direct=first["planned_direct"]
        known=sum(x["status"]=="direct_failure" for x in direct)
        direct_or_local=all(x["status"] in ("direct_failure","local_ir_checked") for x in direct)
        controls=all(x=="local_ir_checked" for x in first["controls"].values())
        blocked=all(x["status"]=="dependency_blocked" and x["all_actual_expected_direct_dependencies"] for x in first["planned_blocked"])
        first_ok=known>=2 and direct_or_local and controls and blocked and first["global_failure"] is None and first["positive_candidate_coverage"]=="positive"
    else:first_ok=False
    second_ok=(second["status"]=="independent_diagnostic_observed" and second["global_failure"] is not None
               and second["actual_summary"].get("direct_failure",0)==0 and not second["candidate_ids"])
    final={"schema":"independent-locked-batch-function-diagnostics-qualification/v1",
           "status":"PASS" if first_ok and second_ok else "INDEPENDENT_COVERAGE_LIMIT",
           "packet_sha256":PACKET_SHA,"compiler":compiler_pin,"native_application_runs":0,"rust_application_runs":0,
           "frozen_source_unchanged":True,"cases":receipts}
    return final

def verify_retained(h, archive, packet_raw, data, proof):
    raw=h.raw(h.regular(archive))
    require((len(raw),sha(raw))==RETAINED_OUTER,"different actual retained independent proof archive")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        roster=z.infolist()
        require(len(roster)==len(RETAINED_MEMBERS)==43 and len({e.filename for e in roster})==len(roster)
                and {e.filename for e in roster}==set(RETAINED_MEMBERS)
                and all(not e.is_dir() for e in roster),"different actual retained exact physical proof roster")
        def member(path):
            value=z.read(path)
            require([len(value),sha(value)]==RETAINED_MEMBERS[path],"different actual retained member")
            return value
        for path in RETAINED_MEMBERS:member(path)
        prefix="independent-batch-diagnostics-proof/"
        require(member(prefix+"LOCKED-SOURCE.json")==packet_raw,"different retained immutable independent source packet")
        previous_raw=member(prefix+"RESULT.json")
        previous=h.object_json(previous_raw)
        compiler=previous["compiler"]
        require(previous["status"]=="PASS" and previous["packet_sha256"]==PACKET_SHA
                and previous["native_application_runs"]==previous["rust_application_runs"]==0
                and compiler["bytes"]==RETAINED_MEMBERS["independent-batch-diagnostics-compiler"][0]
                and compiler["sha256"]==RETAINED_MEMBERS["independent-batch-diagnostics-compiler"][1],
                "different actual prior independent qualification")
        receipts=[]
        for i,case in enumerate(data["cases"]):
            work=prefix+"case-"+str(i+1)+"/"
            frozen={k:v.encode() for k,v in case["files"].items()}
            require(set(frozen)=={"go.mod","main.go"} and
                    all(member(work+"consumer/"+k)==v for k,v in frozen.items()),
                    "different retained original independently locked source")
            stdout,stderr=member(work+"translate.stdout"),member(work+"translate.stderr")
            status=h.object_json(member(work+"translate.status.json"))
            require(status=={"exit":2,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr)}
                    and member(work+"go-env-before.stdout")==member(work+"go-env-after.stdout"),
                    "different retained original process/environment receipt")
            actual=h.object_json(member(work+"diagnostics.json"))
            original=h.object_json(stderr)
            info=inspect(h,case,frozen["main.go"],actual,original)
            info["status"]="independent_diagnostic_observed"
            previous_case=h.object_json(member(work+"INDEPENDENT-CHECK.json"))
            require(info=={**previous_case,
                           "positive_candidate_coverage":info["positive_candidate_coverage"],
                           "independently_eligible_candidate_ids":info["independently_eligible_candidate_ids"]},
                    "different previously observed diagnostic result beyond new verification fields")
            receipts.append(info)
        final=qualification(receipts,compiler)
        require(final["status"]=="PASS","retained independent coverage limitation")
        final["retained_report_only"]={"artifact_id":17799817541,"bytes":len(raw),"sha256":sha(raw),
                                      "previous_result_sha256":sha(previous_raw),"physical_members":43,
                                      "translation_runs":0,"compiler_execution":False}
        h.emit_json(proof/"RESULT.json",final)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","packet","evidence"):
        p.add_argument("--"+name,required=True,type=Path)
    mode=p.add_mutually_exclusive_group(required=True)
    mode.add_argument("--compiler",type=Path)
    mode.add_argument("--retained-proof",type=Path)
    a=p.parse_args()
    require(sys.platform=="linux" and os.uname().machine=="x86_64", "different pinned host")
    repo=a.repository.resolve(strict=True)
    h=checked_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py")
    packet=h.regular(a.packet); packet_raw=h.raw(packet)
    require(sha(packet_raw)==PACKET_SHA, "different independently locked original source bytes")
    data=h.object_json(packet_raw)
    proof=a.evidence
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),
            "different fresh independent proof root")
    proof.mkdir(mode=0o700)
    h.emit(proof/"LOCKED-SOURCE.json",packet_raw)
    if a.retained_proof is not None:
        verify_retained(h,a.retained_proof,packet_raw,data,proof)
        return
    compiler=h.regular(a.compiler); compiler_pin=h.record(compiler)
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
    final=qualification(receipts,compiler_pin)
    h.emit_json(proof/"RESULT.json",final)
    if final["status"]!="PASS":raise SystemExit(1)

if __name__=="__main__":main()
