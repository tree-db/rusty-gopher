#!/usr/bin/env python3
"""Ordinary source-valid per-function diagnostic author qualification.

Compare exact normal rejection with diagnostic reachable and explicit selected
scopes. No package-specific compiler path, Go application execution or partial
Rust output is allowed. This is a failure-inventory author test, not a runtime
or compiler-wide support claim.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import types

OLD_SHA = "c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
FIXTURE = {
  "go.mod": "6496c577749ecc13b7c04921aa4f5233562b4c2b5066d82ca9651c1cc04c427b",
  "functions.go": "3238477141a240bb8e99511fe771e8f205fbfc9400ee09eded7388bde1aa4b12",
  "main.go": "1b16a46217ce3d4a3acea5abd0835c7bc4478e247528bcb564af303ddd247503"
}
GLOBAL_FIXTURE = {
  "go.mod": "74962f3cbfcfd0116fcf42c72d8dd8e8cdfbcd09cfc44531ea794b4b8751c627",
  "main.go": "27cb0c37cca945d0d8433f177f1a05a10251718671684309c54b8c3a500d03d3"
}
MODULE = "example.invalid/manualbatchgaps"
GLOBAL_MODULE = "example.invalid/manualglobalgap"
ABI = "d8c1e427d5acddd0099fd5e015f29b1a85c9a7efc82d059db77f2791d021f743"
SOURCE = {
    "Choose": ("functions.go",3,6,"func(value int) int"),
    "discard": ("functions.go",10,6,"func(value int)"),
    "Launch": ("functions.go",12,6,"func(value int) int"),
    "Combine": ("functions.go",17,6,"func(value int) int"),
    "Plain": ("functions.go",21,6,"func(value int) int"),
    "Dormant": ("functions.go",25,6,"func(value int) int"),
    "Generic": ("functions.go",32,6,"func[T ~int](value T) T"),
    "main": ("main.go",3,6,"func()"),
}
GLOBAL_SOURCE = {
    "init": ("main.go",5,6,"func()"),
    "Plain": ("main.go",12,6,"func(value int) int"),
    "main": ("main.go",16,6,"func()"),
}
GLOBAL_INIT_ID = "go.source-region/v1:example.invalid/manualglobalgap#main.go:29"
FAILURES = {
    "Choose": (4,2,"select needs the IR channel selection runtime"),
    "Launch": (13,2,"go call needs the IR concurrent invocation runtime"),
    "Dormant": (26,2,"select needs the IR channel selection runtime"),
}
_PROOF = None
_PHASE = "prerequisite"


def require(ok,reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(name,module=MODULE):
    if name=="init" and module==GLOBAL_MODULE:
        return GLOBAL_INIT_ID
    return "go.func/v1:" + module + "#" + name


def load(path,pin,name):
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
            "different immutable diagnostic helper")
    raw=path.read_bytes()
    require(sha(raw)==pin,"different exact diagnostic helper source")
    mod=types.ModuleType(name)
    mod.__file__=str(path)
    exec(compile(raw,str(path),"exec"),mod.__dict__)
    return mod


def physical(nd,fixture,pins=FIXTURE):
    rows=nd.census(fixture)
    require({n:r["sha256"] for n,r in rows.items()}==pins,"different ordinary diagnostic source fixture")
    return rows


def relative_source(path,source):
    require(isinstance(path,str) and path,"missing actual checked diagnostic path")
    p=Path(path)
    if p.is_absolute():
        require(p.parent==source,"different actual physical diagnostic source path")
        p=p.relative_to(source)
    require(str(p) in ("functions.go","main.go") and p.parts==(str(p),),
            "different actual original source path")
    return p.as_posix()


def attempt(nd,proof,name,argv,source,env,out,report=None):
    require(not os.path.lexists(out) and (report is None or not os.path.lexists(report)),
            "preexisting diagnostic output")
    argv=[str(v) for v in argv]
    nd.emit_json(proof/(name+".request.json"),{"argv":argv,"cwd":str(source),"environment":env})
    try:
        r=subprocess.run(argv,cwd=source,env=env,stdin=subprocess.DEVNULL,
                         stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=600,check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof/(name+".stdout"),exc.stdout or b"")
        nd.emit(proof/(name+".stderr"),exc.stderr or b"")
        nd.emit_json(proof/(name+".status.json"),{"timed_out":True})
        raise
    nd.emit(proof/(name+".stdout"),r.stdout)
    nd.emit(proof/(name+".stderr"),r.stderr)
    nd.emit_json(proof/(name+".status.json"),{"exit":r.returncode,
                 "stdout_sha256":sha(r.stdout),"stderr_sha256":sha(r.stderr)})
    require(r.returncode==2 and not os.path.lexists(out),
            "actual ordinary rejection suppressed or partial Rust output published")
    reject=nd.object_json(r.stderr)
    require(set(reject)=={"code","path","line","column","detail"} and isinstance(reject["detail"],str),
            "different actual original Reject schema")
    if report is None:
        require(r.stdout==b"","different ordinary rejected translation stdout")
        return reject,r.stderr,r.stdout,None
    require(stat.S_ISREG(report.lstat().st_mode) and report.resolve(strict=True)==report,
            "missing actual regular diagnostic JSON")
    return reject,r.stderr,r.stdout,nd.object_json(nd.raw(report))


# Exact report schema and the original rejection wrapper will be
# independently checked here against the final C/E/F held source.
LIMITS = [
    "Local IR checks are not successful Rust compilation.",
    "Only independently checked receiverless nongeneric local bodies are probed.",
    "Known dependencies are compile-time local body requirements, not runtime reach or complete dynamic graphs.",
    "Initializer, method, generic, interface/provider, backend and global errors can limit coverage.",
    "Manual override candidates require a separately written implementation, exact Rust source hash and normal full qualification.",
]
STATUSES = ("direct_failure","dependency_blocked","local_ir_checked","unprobed","not_selected","manual_selected")


def original_region(nd,source,file,name):
    raw=nd.raw(source/file)
    prefix=("func "+name).encode()
    start=raw.index(prefix)
    require(raw.count(prefix)==1,"different exact original source declaration")
    body=raw.index(b"{",start)
    depth=0
    for pos in range(body,len(raw)):
        if raw[pos:pos+1]==b"{":
            depth+=1
        elif raw[pos:pos+1]==b"}":
            depth-=1
            if depth==0:
                return raw,start,body,pos+1
    raise ValueError("missing exact original source body")


def primary_choices(module):
    if module==GLOBAL_MODULE:
        return [("main.go",6,2,"select needs the IR channel selection runtime")]
    return [("functions.go",)+FAILURES[name] for name in ("Choose","Launch")]


def verify_primary(primary,source,module=MODULE):
    require(primary["code"]=="typed-ir-unsupported" and
            (relative_source(primary["path"],source),primary["line"],primary["column"],primary["detail"])
            in primary_choices(module),
            "ordinary original source-valid translation did not fail at expected actual unsupported source statement")


def compare_human(stdout,doc,path):
    report=doc["summary"]
    lines=[f'typed-ir diagnostics: {doc["scope"]} scope, {report["direct_failure"]} direct failures, '
           f'{report["dependency_blocked"]} dependency-blocked, {report["local_ir_checked"]} locally checked, '
           f'{report["unprobed"]} unprobed, {report["not_selected"]} not selected, '
           f'{report["manual_selected"]} manual']
    if "global_failure" in doc:
        lines.append(f'  global or unmatched {doc["stage"]}: {doc["global_failure"]["detail"]}')
    for status in ("direct_failure","dependency_blocked","unprobed","manual_selected","local_ir_checked","not_selected"):
        for row in doc["functions"]:
            if row["status"]!=status:
                continue
            line=f'  {status} {row["id"]} ({row["go_file"]}:{row["line"]}:{row["column"]})'
            if "failure" in row:
                f=row["failure"]
                line+=f': {f["path"]}:{f["line"]}:{f["column"]}: {f["detail"]}'
            elif "blocked_paths" in row:
                ids=sorted(p["failed_declaration_id"] for p in row["blocked_paths"])
                line+=": ["+" ".join(ids)+"]"
            elif "reason" in row:
                line+=": "+row["reason"]
            lines.append(line)
    lines.append("typed-ir diagnostics report: "+str(path))
    require(stdout==("\n".join(lines)+"\n").encode(),
            "different actual grouped batch diagnostics human report")


def verify_report(nd,doc,scope,primary,source,stdout,path,module=MODULE):
    is_global=module==GLOBAL_MODULE
    table=GLOBAL_SOURCE if is_global else SOURCE
    expected_keys={"schema","status","scope","stage","normal_failure","graph_state",
                   "functions","override_candidates","limits","summary"}
    if is_global:
        expected_keys.add("global_failure")
    require(set(doc)==expected_keys and doc["schema"]=="go2rust-typed-ir-diagnostics/v1"
            and doc["status"]=="failed" and doc["scope"]==scope and doc["stage"]=="lower"
            and doc["normal_failure"]==primary and doc["graph_state"]=="known_graph"
            and doc["limits"]==LIMITS,
            "different actual normal/source graph/diagnostic limits report")
    if is_global:
        require(doc["global_failure"]==primary,"actual nonprobeable original initializer failure was misattributed")
    else:
        require("global_failure" not in doc,"actual primary independently diagnosed body was reported as global")

    if is_global:
        statuses={"init":"unprobed","Plain":"local_ir_checked","main":"local_ir_checked"}
        reachable=set(table)
        edges={"Plain":[],"main":[("Plain",b"Plain(state)")]}
        failures=set()
        blocked={}
    else:
        statuses={"Choose":"direct_failure","Launch":"direct_failure","Combine":"dependency_blocked",
                  "main":"dependency_blocked","Plain":"local_ir_checked","discard":"local_ir_checked",
                  "Dormant":"direct_failure" if scope=="selected" else "not_selected",
                  "Generic":"unprobed" if scope=="selected" else "not_selected"}
        reachable=set(table)-{"Dormant","Generic"}
        edges={"Combine":[("Choose",b"Choose(value)"),("Launch",b"Launch(value)")],
               "main":[("Combine",b"Combine(7)"),("Plain",b"Plain(9)")],
               "Plain":[],"discard":[]}
        failures={"Choose","Launch"}|({"Dormant"} if scope=="selected" else set())
        blocked={"Combine":[["Combine","Choose"],["Combine","Launch"]],
                 "main":[["main","Combine","Choose"],["main","Combine","Launch"]]}

    rows=doc["functions"]
    by_id={identity(name,module):name for name in table}
    require(isinstance(rows,list) and [row["id"] for row in rows]==sorted(by_id)
            and len(rows)==len(table),"different complete actual checked original declaration census")
    source_regions={name:original_region(nd,source,table[name][0],name) for name in table}
    file_ids={}
    def span(value,file,start,end):
        require(isinstance(value,dict) and set(value)=={"File","Start","End"}
                and all(type(value[k]) is int for k in value)
                and 0<value["File"]<=len({row[0] for row in table.values()})
                and value["Start"]==start and value["End"]==end and end>start>=0,
                "different actual zero-based physical diagnostic source interval")
        if file in file_ids:
            require(file_ids[file]==value["File"],"different actual same physical file identity")
        else:
            require(value["File"] not in file_ids.values(),"different original physical file identities")
            file_ids[file]=value["File"]

    info={}
    observed_summary={status:0 for status in STATUSES}
    row_fields={"id","package","function","role","generic","go_file","go_sha256","go_file_version",
                "declaration_sha256","body_sha256","go_signature","line","column","probe_eligible",
                "reachability","status"}
    contract_fields={"id","package","function","go_file","go_sha256","go_file_version","declaration_sha256",
                     "body_sha256","signature_sha256","go_signature","argument_modes"}
    for row in rows:
        name=by_id[row["id"]]
        file,line,column,sig=table[name]
        raw,start,body,end=source_regions[name]
        role="entry" if name=="main" else ("generic_template" if name=="Generic" else ("init" if name=="init" else "function"))
        eligible=role in ("function","entry")
        manual_contract=(role=="function" and name!="discard")
        status=statuses[name]
        keys=set(row_fields)
        if manual_contract:
            keys.add("manual_contract")
        if status=="direct_failure":
            keys.add("failure")
        elif status in ("unprobed","not_selected","manual_selected"):
            keys.add("reason")
        else:
            keys.add("dependencies")
            if status=="dependency_blocked":
                keys.add("blocked_paths")
        require(set(row)==keys and row["package"]==module and row["function"]==name
                and row["role"]==role and row["generic"] is (name=="Generic")
                and row["probe_eligible"] is eligible and row["go_file"]==file
                and row["go_sha256"]==sha(raw) and row["go_file_version"] in ("go1.26","go1.26.0")
                and row["declaration_sha256"]==sha(raw[start:end]) and row["body_sha256"]==sha(raw[body:end])
                and row["go_signature"]==sig and row["line"]==line and row["column"]==column
                and row["reachability"]==("known_reachable" if name in reachable else "not_in_known_graph")
                and row["status"]==status, "different actual checked declaration/status/physical identity: "+name)
        if manual_contract:
            contract=row["manual_contract"]
            require(set(contract)==contract_fields
                    and all(contract[k]==row[k] for k in contract_fields-{"signature_sha256","argument_modes"})
                    and contract["signature_sha256"]==ABI and contract["argument_modes"]==["value"],
                    "different checked original declaration ABI candidate metadata: "+name)
        if status=="not_selected":
            require(row["reason"]=="not in the known original demand graph (use selected scope)",
                    "different explicit unselected declaration disposition")
        if status=="unprobed":
            require(row["reason"]=="method, generic, initializer, test or other non-ordinary body",
                    "different explicit unprobed declaration disposition")
        if status=="direct_failure":
            f=row["failure"]
            fl,fc,detail=FAILURES[name]
            require(set(f)=={"stage","code","path","line","column","detail","span","frame_span"}
                    and f["stage"]=="lower" and f["code"]=="typed-ir-unsupported"
                    and f["path"]==file and f["line"]==fl and f["column"]==fc and f["detail"]==detail,
                    "different actual independent original source failure: "+name)
            if name=="Launch":
                statement=raw.index(b"go discard(value)",body,end)
                statement_end=statement+len(b"go discard(value)")
            else:
                statement=raw.index(b"select",body,end)
                # Each exact original SelectStmt contains one case block.
                statement_end=raw.index(b"\n\t}",statement,end)+len(b"\n\t}")
            span(f["span"],file,statement,statement_end)
            span(f["frame_span"],file,start,end)
        if status in ("local_ir_checked","dependency_blocked"):
            deps=row["dependencies"]
            require(set(deps)=={"known","unresolved"} and isinstance(deps["known"],list)
                    and deps["unresolved"]==[] and len(deps["known"])==len(edges[name]),
                    "different actual checked local dependency inventory: "+name)
            for edge,(target_name,expression) in zip(deps["known"],edges[name],strict=True):
                target=edge["target"]
                target_raw,target_start,_,target_end=source_regions[target_name]
                target_file,_,_,target_sig=table[target_name]
                call=raw.index(expression,body,end)
                require(raw.count(expression)==1
                        and set(edge)=={"kind","target","span","block","instruction"} and edge["kind"]=="direct_call"
                        and type(edge["block"]) is int and edge["block"]>0
                        and type(edge["instruction"]) is int and edge["instruction"]>=0
                        and set(target)=={"declaration_id","role","instance","symbol","go_file","span","signature",
                                          "type_arguments","probe_eligible","manual_owned"}
                        and target["declaration_id"]==identity(target_name,module) and target["role"]=="function"
                        and type(target["instance"]) is int and target["instance"]>0
                        and type(target["symbol"]) is int and target["symbol"]>0
                        and target["go_file"]==target_file and target["signature"]==target_sig
                        and target["type_arguments"]==[] and target["probe_eligible"] is True
                        and target["manual_owned"] is False,
                        "different actual original direct call dependency: "+name+" -> "+target_name)
                span(edge["span"],file,call,call+len(expression))
                span(target["span"],target_file,target_start,target_end)
        if status=="dependency_blocked":
            expected=[{"failed_declaration_id":identity(route[-1],module),
                       "path":[identity(n,module) for n in route]} for route in blocked[name]]
            require(row["blocked_paths"]==expected,
                    "different actual checked known blocked dependency paths: "+name)
        info[name]=row
        observed_summary[status]+=1
    require(len({row["go_file_version"] for row in rows})==1 and doc["summary"]==observed_summary,
            "different actual status count or selected checked language version")

    candidates=doc["override_candidates"]
    expected_candidates=[]
    # An extra selected-only probe can diagnose an original body, but
    # cannot establish a normally reached override instance.
    for name in sorted(failures & reachable):
        row=info[name]
        expected_candidates.append({"id":row["id"],"package":module,"go_file":row["go_file"],
            "go_sha256":row["go_sha256"],"function":name,"args":["value"],"signature_sha256":ABI,
            "go_file_version":row["go_file_version"],"body_sha256":row["body_sha256"]})
    require(candidates==expected_candidates,
            "different individual direct failure override candidates or unproved Rust implementation fields")
    compare_human(stdout,doc,path)
    return {"summary":observed_summary,"function_ids":[row["id"] for row in rows],
            "direct_failures":[identity(name,module) for name in sorted(failures)],
            "override_candidates":candidates,
            "global_failure":doc.get("global_failure"),"original_report_sha256":sha(nd.raw(path))}



def main():
    global _PROOF,_PHASE
    p=argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","out"):
        p.add_argument("--"+key,required=True,type=Path)
    a=p.parse_args()
    require(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned author host")
    repo=a.repository
    require(repo.is_absolute() and repo.resolve(strict=True)==repo and repo.is_dir(),
            "different actual repository input")
    old=load(repo/"scripts/verify/qualify-typed-ir-manual-regeneration.py",OLD_SHA,"diagnostic_old_tools")
    nd=old.load_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py",
                       old.NATIVE_HELPER_SHA,"diagnostic_native_tools")
    compiler=nd.regular(a.compiler)
    compiler_pin=nd.record(compiler)
    fixture=nd.directory(repo/"testdata/typed_ir/manual_batch_failures_fixture")
    fixture_pin=physical(nd,fixture)
    global_fixture=nd.directory(repo/"testdata/typed_ir/manual_batch_global_initializer_fixture")
    global_fixture_pin=physical(nd,global_fixture,GLOBAL_FIXTURE)
    proof=a.out
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
            and not os.path.lexists(proof) and repo not in proof.parents,"different fresh proof directory")
    proof.mkdir(mode=0o700)
    _PROOF=proof
    for name in ("home","tmp","gopath","modcache","gocache"):
        (proof/name).mkdir()
    source=proof/"consumer"
    global_source=proof/"global-consumer"
    shutil.copytree(fixture,source)
    shutil.copytree(global_fixture,global_source)
    go=Path(shutil.which("go") or "").resolve(strict=True)
    goroot=nd.directory(go.parent.parent)
    go_pin=nd.record(go)
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),
         "TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC","GOENV":"off","GOWORK":"off",
         "GOTOOLCHAIN":"local","GO111MODULE":"","GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),
         "GOMODCACHE":str(proof/"modcache"),"GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"",
         "GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"",
         "GOFLAGS":"","GOFIPS140":"off","GODEBUG":"","GOPROXY":"off","GONOPROXY":"none",
         "GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":""}
    require(nd.command(proof,"go-version",[go,"version"],source,env)[0]
            ==b"go version go1.26.3 linux/amd64\n","different pinned original Go toolchain")
    profile=nd.effective(proof,"go-env-before",go,source,env)
    global_profile=nd.effective(proof,"global-go-env-before",go,global_source,env)
    def unchanged():
        require(physical(nd,fixture)==fixture_pin and physical(nd,source)==fixture_pin
                and physical(nd,global_fixture,GLOBAL_FIXTURE)==global_fixture_pin
                and physical(nd,global_source,GLOBAL_FIXTURE)==global_fixture_pin
                and nd.record(compiler)==compiler_pin and nd.record(go)==go_pin,
                "actual fixture/source/compiler input mutated by diagnostic")
    def argv(out,report=None,scope=None,consumer=source):
        result=[compiler,"translate","--backend","typed-ir","--source",consumer,"--package",".",
                "--tests","omit","--postprocess","none","--out",out]
        if report is not None:
            result.extend(("--diagnostics",report))
        if scope is not None:
            result.extend(("--diagnostic-scope",scope))
        return result
    _PHASE="ordinary_exact_primary_rejection"
    unchanged()
    target=proof/"generated-normal"
    primary,raw,_,_=attempt(nd,proof,"normal",argv(target),source,env,target)
    verify_primary(primary,source)
    unchanged()
    reports={}
    for name,flag in (("reachable",None),("selected","selected")):
        _PHASE="independent_actual_"+name+"_function_inventory"
        target=proof/("generated-"+name)
        report=proof/(name+"-diagnostics.json")
        reject,stderr,stdout,doc=attempt(nd,proof,name,argv(target,report,flag),source,env,target,report)
        require(reject==primary and stderr==raw,"diagnostic changed original normal failure bytes")
        reports[name]=verify_report(nd,doc,name,primary,source,stdout,report)
        unchanged()
    _PHASE="ordinary_valid_global_initializer_rejection"
    target=proof/"generated-global-normal"
    gprimary,graw,_,_=attempt(nd,proof,"global-normal",argv(target,consumer=global_source),global_source,env,target)
    verify_primary(gprimary,global_source,GLOBAL_MODULE)
    unchanged()
    _PHASE="actual_global_initializer_diagnostic_without_partial_output"
    target=proof/"generated-global-selected"
    report=proof/"global-selected-diagnostics.json"
    reject,stderr,stdout,doc=attempt(nd,proof,"global-selected",
            argv(target,report,"selected",global_source),global_source,env,target,report)
    require(reject==gprimary and stderr==graw,"diagnostic changed actual global original failure bytes")
    reports["global_selected"]=verify_report(nd,doc,"selected",gprimary,global_source,stdout,report,GLOBAL_MODULE)
    unchanged()
    require(nd.effective(proof,"go-env-after",go,source,env)==profile
            and nd.effective(proof,"global-go-env-after",go,global_source,env)==global_profile,
            "different effective Go profile during diagnostic")
    require(all(not os.path.lexists(proof/("generated-"+name))
                for name in ("normal","reachable","selected","global-normal","global-selected")),
            "diagnostic produced a partial crate")
    nd.emit_json(proof/"RESULT.json",{
        "schema":"go2rust-manual-batch-function-diagnostics-author/v1","status":"PASS",
        "compiler":compiler_pin,"original_reject":primary,"original_reject_sha256":sha(raw),
        "global_original_reject":gprimary,"global_original_reject_sha256":sha(graw),
        "reports":reports,"partial_crate":False,"native_application_run":False,
        "runtime_or_complete_compilation_claim":False})


if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
        stop={"schema":"go2rust-manual-batch-function-diagnostics-author/stop-v1","phase":_PHASE,"reason":str(exc)}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as f:
                json.dump(stop,f,sort_keys=True,indent=2)
                f.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
