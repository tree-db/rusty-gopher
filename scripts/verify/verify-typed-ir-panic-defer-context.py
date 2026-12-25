#!/usr/bin/env python3
"""Qualify exact ordinary fatal messages in a checked no-active-defer context.

Every source in this manifest is freshly authored. Historical official
source is context only and is never fetched, compiled or run here.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess

MODULE = b"module example.invalid/panic-defer-context\n\ngo 1.26.3\n"
RUNTIME_PINS = [
    {"path":"src/runtime/error.go","bytes":10023,"sha256":"138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f","git":"f95b14d7808189ef79ad6bd5747023f689a2b636"},
    {"path":"src/runtime/panic.go","bytes":49636,"sha256":"4951c11983710ee957881d230290aa8cb130a873d83c55c86a0e4c7ecd35d190","git":"d467e9305d12e6c71dd32055f34601e0d0419432"},
]

def need(ok, reason):
    if not ok:
        raise RuntimeError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def pin(raw):
    return {"bytes":len(raw),"sha256":sha(raw)}

def status(q):
    return {"exit":q.returncode,"stdout":pin(q.stdout),"stderr":pin(q.stderr)}


RETAINED_SHA="c9edfd3c1c1dcb374d3a0043815ddd73b6be9481b57094718c3941f8ae41feae"
RETAINED_BYTES=31660

def render_batch_summary(report, report_path):
    """Exact current compiler reporter format, derived from its actual JSON."""
    need(report["schema"]=="go2rust-typed-ir-diagnostics/v1" and report["status"]=="failed" and
         report["scope"]=="reachable" and isinstance(report["graph_state"],str) and report["graph_state"],
         "different actual diagnostic report schema")
    order=("direct_failure","dependency_blocked","unprobed","manual_selected","local_ir_checked","not_selected")
    summary=report["summary"]
    need(isinstance(summary,dict) and all(type(v) is int and v>=0 for v in summary.values()),
         "invalid diagnostic summary counts")
    count=lambda k: summary.get(k,0)
    lines=[f"typed-ir diagnostics: reachable scope, {count('direct_failure')} direct failures, "
           f"{count('dependency_blocked')} dependency-blocked, {count('local_ir_checked')} locally checked, "
           f"{count('unprobed')} unprobed, {count('not_selected')} not selected, {count('manual_selected')} manual"]
    def at(f):
        return f"{f['path']}:{f['line']}:{f['column']}"
    if report.get("global_failure"):
        lines.append(f"  global or unmatched {report['stage']}: {report['global_failure']['detail']}")
    emission=report.get("emission")
    if emission:
        bodies=emission.get("bodies") or ([emission["original_body"]] if emission.get("original_body") else [])
        failed=[b for b in bodies if b["status"]=="direct_emit_failure"]
        lines.append(f"  Rust body rendering ({emission['status']}): {len(failed)} refusals, "
                     f"{emission['attempted']} attempted, {emission['unmapped']} unmapped")
        for body in failed:
            inst=body["instance"]
            line=f"    emit_failure {inst['declaration_id']} instance {inst['instance']} closure {inst.get('closure',0)}"
            if body.get("failure"):line+=f" ({at(body['failure'])})"
            lines.append(line+": "+body["detail"])
    fmt=report.get("interface_fmt")
    if fmt:
        sites=fmt.get("sites") or ([fmt["original_site"]] if fmt.get("original_site") else [])
        failed=[z for z in sites if z["status"]=="direct_fmt_domain_failure"]
        lines.append(f"  Native formatter domains ({fmt['status']}): {len(failed)} refusals, "
                     f"{fmt['attempted']} attempted, {fmt['unmapped']} unmapped")
        for z in failed:
            inst=z["instance"]
            line=f"    interface_fmt_failure {inst['declaration_id']} instance {inst['instance']} block {z['block']} instruction {z['instruction']}"
            if z.get("failure"):line+=f" ({at(z['failure'])})"
            lines.append(line+": "+z["detail"])
    # Potential override rows are diagnostic suggestions, never
    # actual handwritten authority. This source profile supplies no
    # overrides and can have no existing override replacement risk.
    need(isinstance(report.get("override_candidates"),list) and not report.get("override_batch_risks"),
         "unexpected actual override risk in plain ordinary control")
    functions=report["functions"]
    need(isinstance(functions,list) and all(f["status"] in order for f in functions),
         "unknown diagnostic function status")
    for kind in order:
        for row in functions:
            if row["status"]!=kind:continue
            line=f"  {kind} {row['id']} ({row['go_file']}:{row['line']}:{row['column']})"
            concrete=row.get("instance_diagnostics") or []
            if concrete:line+=f": {len(concrete)} observed concrete instances"
            elif row.get("failure"):line+=f": {at(row['failure'])}: {row['failure']['detail']}"
            elif row.get("blocked_paths"):
                line+=": ["+" ".join(sorted(x["failed_declaration_id"] for x in row["blocked_paths"]))+"]"
            elif row.get("reason"):line+=": "+row["reason"]
            lines.append(line)
            for z in concrete:
                inst=z["instance"]
                args="["+" ".join(inst["type_arguments"] or [])+"]"
                line=f"    concrete instance {inst['instance']} {z['status']} {args} ({inst['signature']})"
                if z.get("failure"):line+=f": {at(z['failure'])}: {z['failure']['detail']}"
                elif z.get("reason"):line+=": "+z["reason"]
                lines.append(line)
    lines.append("typed-ir diagnostics report: "+str(report_path))
    return ("\n".join(lines)+"\n").encode()

def read_completed(manifest, out):
    raw=(manifest.parent/"retained-completed-1079.json").read_bytes()
    need(len(raw)==RETAINED_BYTES and sha(raw)==RETAINED_SHA,"different prior completed artifact custody")
    held=json.loads(raw)
    need(held["schema"]=="rusty-gopher-panic-context-completed-artifact/v1" and
         held["artifact"]==17876530840 and held["artifact_bytes"]==213322 and
         held["artifact_sha256"]=="56d1705f070185cf11cfa999efd8a8e9b987c1771a573d35593a6c780e7e506f" and
         held["head"]=="77644cf7ccf0776fa91e84d0d3c061d5f501520f" and
         held["tree"]=="4faa222173d30c38d20f74cd699cb17fe0d27edc" and
         held["checkout"]=="260b70ba1783bb33305ac09238ee73ae46067728" and
         held["run"]==51857105029 and held["job"]==160323234972,"different prior actual artifact")
    completed=["disjoint-direct-fatal","disjoint-range-fatal","disjoint-normal-return","active-transitive-caller"]
    need(held["completed"]==completed,"different prior completed roster")
    pins=held["member_pins"]
    need(len(pins)==161 and all(set(p)=={"bytes","sha256"} and type(p["bytes"]) is int and p["bytes"]>=0 and
        re.fullmatch("[0-9a-f]{64}",p["sha256"]) for p in pins.values()),"invalid exact prior member inventory")
    (out/"retained-completed-1079.json").write_bytes(raw)
    return held, pins

def completed_case(row, held, pins):
    prefix="panic-context-proof/"+row["id"]+"/"
    old=lambda leaf:pins[prefix+leaf]
    def result(name, code):
        need(old(name+".status")==pin(f"{code}\n".encode()),"different actual prior status "+name)
        return {"exit":code,"stdout":old(name+".stdout"),"stderr":old(name+".stderr")}
    source=row["source"].encode()
    need(old("source/main.go")==pin(source) and old("source/go.mod")==pin(MODULE),
         "different exact retained source/module")
    native_build=result("native-build",0)
    oracle=result("native",row["exit"])
    need(native_build["stdout"]==native_build["stderr"]==pin(b"") and
         oracle["stdout"]==pin(b"") and oracle["stderr"]==pin(row["stderr"].encode()),
         "different exact prior native oracle")
    rec={"id":row["id"],"source":pin(source),"module":pin(MODULE),"native_build":native_build,
         "native":oracle,"native_reexecution":False,"new_native_executed":False,"retained_prior_actual":True,
         "historical_artifact":held["artifact"],"profiles":{},"new_batch_executed":False}
    if "refusal" in row:
        need(row["id"]==held["first_negative"]["id"],"different prior negative")
        neg=held["first_negative"];normal=neg["normal_stderr"].encode();stdout=neg["batch_stdout"].encode()
        tr=result("translate",2);batch=result("batch",2);reject=json.loads(normal)
        need(tr["stdout"]==pin(b"") and tr["stderr"]==batch["stderr"]==pin(normal) and
             batch["stdout"]==pin(stdout) and reject==neg["normal_failure"] and
             reject["code"]=="typed-ir-unsupported" and row["refusal"] in reject["detail"] and
             neg["report_schema"]=="go2rust-typed-ir-diagnostics/v1" and neg["report_status"]=="failed" and
             neg["report_scope"]=="reachable" and neg["report_stage"]=="emit" and neg["graph_state"]=="known_graph" and
             neg["emission_status"]=="complete" and neg["emission_attempted"]==5 and neg["emission_unmapped"]==0 and
             neg["local_ir_checked"]==5 and stdout.startswith(
                b"typed-ir diagnostics: reachable scope, 0 direct failures, 0 dependency-blocked, 5 locally checked, 0 unprobed, 0 not selected, 0 manual\n"
                b"  Rust body rendering (complete): 1 refusals, 5 attempted, 0 unmapped\n") and
             stdout.endswith(b"typed-ir diagnostics report: /home/runner/work/_temp/panic-context-proof/active-transitive-caller/batch.json\n") and
             old("batch.json")=={"bytes":12556,"sha256":"14b2f6c970829a1992afc4d909a168e3840465ac8d33d22ccb8234b5e50c0651"} and
             not any(k.startswith(prefix+"generated/") or k.startswith(prefix+"batch-generated/") for k in pins),
             "prior actual structured refusal/report custody differs")
        # Exercise the revised reporter formatter against the exact
        # prior authenticated display projection (not a reconstructed
        # full report; the actual full report is separately hash-pinned).
        projection={"schema":neg["report_schema"],"status":neg["report_status"],"scope":neg["report_scope"],
            "stage":neg["report_stage"],"graph_state":neg["graph_state"],"normal_failure":reject,
            "summary":{"local_ir_checked":5},"override_candidates":[],
            "emission":{"status":"complete","attempted":5,"unmapped":0,
                "bodies":[{"status":"direct_emit_failure","instance":{
                    "declaration_id":"go.func/v1:example.invalid/panic-defer-context#crash","instance":5},
                    "failure":reject,"detail":reject["detail"]}]},
            "functions":[{"status":"local_ir_checked","id":"go.func/v1:example.invalid/panic-defer-context#"+name,
                          "go_file":"main.go","line":line,"column":6}
                         for name,line in (("caller",5),("crash",3),("main",6),("mid",4),("note",2))]}
        need(render_batch_summary(projection,Path("/home/runner/work/_temp/panic-context-proof/active-transitive-caller/batch.json"))==stdout,
             "revised summary formatter does not reproduce exact retained actual display projection")
        rec.update(status="structured-refusal",translation=tr,diagnostic=reject,batch=old("batch.json"),
                   batch_process=batch)
        return rec
    tr=result("translate",0)
    need(tr["stderr"]==pin(b""),"prior successful translation has different stderr")
    links={k[len(prefix+"generated/"):]:v for k,v in pins.items()
           if k.startswith(prefix+"generated/src/") and k.endswith(".rs")}
    need(len(links)==13 and "src/go/main.rs" in links and "src/typed_ir_runtime.rs" in links,
         "invalid prior independently authenticated linked source roster")
    rec.update(status="pass",translation=tr,mapped={"path":"src/go/main.rs",**links["src/go/main.rs"]},
               physical_links=links)
    for mode in ("debug","release"):
        build=result(mode+"-build",0);execution=result(mode,row["exit"])
        dep=old(mode+"-actual-rustc.d")
        need(execution==oracle and dep["bytes"]>0,"prior actual D/R does not match retained native")
        rec["profiles"][mode]={"build":build,"run":execution,"dependencies":dep,
             "linked":sorted(links),"binary_unretained_in_prior_artifact":True}
    return rec


SECOND_RETAINED_SHA="729380ad85ae6243908eedb5a9c34bd5b5aac664add3acd4f84f6c16b84c44e8"
SECOND_RETAINED_BYTES=17539

def read_second_completed(manifest, out, first):
    raw=(manifest.parent/"retained-second-1079.json").read_bytes()
    need(len(raw)==SECOND_RETAINED_BYTES and sha(raw)==SECOND_RETAINED_SHA,
         "different second retained artifact custody")
    held=json.loads(raw)
    need(held["schema"]=="rusty-gopher-panic-context-second-artifact/v1" and
         held["artifact"]==17876677155 and held["artifact_bytes"]==31391 and
         held["artifact_sha256"]=="18acfa8c6a40ca2ca1dcbf06ca0fe2555135e611111f1ec65a048c3a60769b70" and
         held["head"]=="3bd20d2d7b7e1ee57edcc99054b4153db1162f43" and
         held["tree"]=="c87c86faba337423ff84fe734c0475404227d5e1" and
         held["checkout"]=="313de1e4f389c9c259bdb74cb67dd3f0fe3c774f" and
         held["run"]==51858695660 and held["job"]==160328337364,"different second prior actual artifact")
    completed=["active-dynamic-ancestor","active-deferred-invocation","active-range-lexical-owner"]
    need(held["completed"]==completed and held["pending_batch"]=="recover-boundary" and
         set(held["completed_reports"])==set(held["completed_normal_stderr"])==set(completed),
         "different second prior case roster")
    pins=held["member_pins"]
    need(len(pins)==79 and all(set(p)=={"bytes","sha256"} and type(p["bytes"]) is int and p["bytes"]>=0 and
         re.fullmatch("[0-9a-f]{64}",p["sha256"]) for p in pins.values()) and
         pins["panic-context-proof/retained-completed-1079.json"]=={"bytes":RETAINED_BYTES,"sha256":RETAINED_SHA},
         "invalid second artifact inventory or first artifact custody")
    for label in first["completed"]:
        prefix="panic-context-proof/"+label+"/"
        need({k[len(prefix):] for k in pins if k.startswith(prefix)}=={"source/main.go","source/go.mod"},
             "prior completed case unexpectedly replayed")
    need(not any(k.startswith("panic-context-proof/recover-boundary/batch") or
                 k.startswith("panic-context-proof/worker-boundary/") or
                 k.startswith("panic-context-proof/opaque-import-boundary/") for k in pins),
         "different second stop boundary")
    (out/"retained-second-1079.json").write_bytes(raw)
    return held,pins

def second_completed_case(row,held,pins):
    label=row["id"]
    prefix="panic-context-proof/"+label+"/"
    old=lambda leaf:pins[prefix+leaf]
    def result(name,code):
        need(old(name+".status")==pin(f"{code}\n".encode()),"different second prior actual status "+name)
        return {"exit":code,"stdout":old(name+".stdout"),"stderr":old(name+".stderr")}
    source=row["source"].encode()
    need("refusal" in row and old("source/main.go")==pin(source) and old("source/go.mod")==pin(MODULE),
         "different second retained source/module")
    native_build=result("native-build",0);oracle=result("native",row["exit"]);tr=result("translate",2)
    pending=label==held["pending_batch"]
    normal=(held["recover_normal_stderr"] if pending else held["completed_normal_stderr"][label]).encode()
    reject=json.loads(normal)
    need(native_build["stdout"]==native_build["stderr"]==oracle["stdout"]==tr["stdout"]==pin(b"") and
         oracle["stderr"]==pin(row["stderr"].encode()) and tr["stderr"]==pin(normal) and
         reject["code"]=="typed-ir-unsupported" and reject["detail"]==row["refusal"] and
         not any(k.startswith(prefix+"generated/") or k.startswith(prefix+"batch-generated/") for k in pins),
         "different exact second native or primary refusal custody")
    rec={"id":label,"source":pin(source),"module":pin(MODULE),"native_build":native_build,
         "native":oracle,"native_reexecution":False,"new_native_executed":False,"retained_prior_actual":True,
         "historical_artifact":held["artifact"],"profiles":{},"translation":tr,
         "diagnostic":reject,"status":"structured-refusal","new_batch_executed":False}
    if pending:
        need(label=="recover-boundary" and row["exit"]==0 and reject["line"]==2 and reject["column"]==69 and
             pin(normal)=={"bytes":158,"sha256":"d7487c10950c480961afef3c32400cfd96b272f0e727782d7c4acde5bfcd115a"},
             "different pending recover primary")
    else:
        batch=result("batch",2);report=held["completed_reports"][label]
        need(batch["stderr"]==tr["stderr"] and batch["stdout"]["bytes"]>0 and
             report["schema"]=="go2rust-typed-ir-diagnostics/v1" and report["status"]=="failed" and
             report["scope"]=="reachable" and report["stage"]=="emit" and report["graph_state"]=="known_graph" and
             report["normal_failure"]==reject and old("batch.json")["bytes"]>0,
             "different second completed actual diagnostic report")
        # The exact prior target already ran and passed full report-derived
        # stdout checking for this case. Preserve the raw process/report pins.
        rec.update(batch=old("batch.json"),batch_process=batch)
    return rec,normal

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("compiler","go","cargo","rustc","manifest","out"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    compiler,go,cargo,rustc,manifest=(x.absolute() for x in (a.compiler,a.go,a.cargo,a.rustc,a.manifest))
    out=a.out.absolute()
    out.mkdir()
    manifest_raw=manifest.read_bytes()
    m=json.loads(manifest_raw)
    need(m["schema"]=="rusty-gopher-ordinary-panic-context/v1" and m["go"]=="go1.26.3" and
         m["target"]=="linux/amd64" and m["rust"]=="1.93.1" and
         m["prior_context"]["no_original_execution"] is True,"incorrect scoped manifest")
    rows=m["cases"]
    held,prior_pins=read_completed(manifest,out)
    need([r["id"] for r in rows[:4]]==held["completed"],"prior cases not exact manifest prefix")
    second,second_pins=read_second_completed(manifest,out,held)
    need([r["id"] for r in rows[4:7]]==second["completed"] and rows[7]["id"]==second["pending_batch"] and
         [r["id"] for r in rows[8:]]==["worker-boundary","opaque-import-boundary"],
         "different exact remaining first-native roster")
    need(len(rows)==10 and len({r["id"] for r in rows})==10 and
         sum("refusal" not in r for r in rows)==3,"different case roster")
    need(all(set(r) in ({"id","source","exit","stderr"},{"id","source","exit","stderr","refusal"}) and
             re.fullmatch(r"[a-z0-9-]+",r["id"]) and type(r["exit"]) is int and
             r["exit"] in (0,2) and isinstance(r["source"],str) and
             isinstance(r["stderr"],str) and ("refusal" not in r or isinstance(r["refusal"],str) and r["refusal"])
             for r in rows),"invalid fresh source/status expectation")
    env={k:v for k,v in os.environ.items() if not k.startswith(("GO","CGO","RUST","CARGO"))}
    env.update(PATH=os.pathsep.join((str(go.parent),str(cargo.parent),env.get("PATH",""))),
        GOTOOLCHAIN="local",GOENV="off",GOWORK="off",GOFLAGS="",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
        CGO_ENABLED="0",GOEXPERIMENT="",GODEBUG="",GOFIPS140="off",GOCACHEPROG="",GOTELEMETRY="off",
        GOMAXPROCS="2",GOPROXY="off",GOSUMDB="off",GONOPROXY="none",GOVCS="*:off")
    runtime={"PATH":"","HOME":str(out),"TZ":"UTC","GOTRACEBACK":"none","LC_ALL":"C"}
    def run(root,label,cmd,*,cwd=out,e=env,expected=0):
        q=subprocess.run(cmd,cwd=cwd,env=e,capture_output=True,timeout=180)
        for kind,raw in (("stdout",q.stdout),("stderr",q.stderr),("status",f"{q.returncode}\n".encode())):
            (root/(label+"."+kind)).write_bytes(raw)
        need(q.returncode==expected,f"{root.name}/{label}: expected {expected}, see exact streams")
        return q
    gv=run(out,"go-version",[go,"version"]).stdout
    rv=run(out,"rustc-version",[rustc,"-Vv"]).stdout
    cv=run(out,"cargo-version",[cargo,"-V"]).stdout
    need(gv==b"go version go1.26.3 linux/amd64\n" and b"\nrelease: 1.93.1\n" in rv and
         b"\nhost: x86_64-unknown-linux-gnu\n" in rv and cv.startswith(b"cargo 1.93.1 "),
         "incorrect actual pinned toolchain")
    sdk=Path(run(out,"goroot",[go,"env","GOROOT"]).stdout.decode().strip()).resolve(strict=True)
    for p in RUNTIME_PINS:
        file=sdk/p["path"];need(file.resolve(strict=True)==file and file.is_file(),"nonphysical Go runtime source")
        raw=file.read_bytes()
        need((len(raw),sha(raw),hashlib.sha1((f"blob {len(raw)}\0").encode()+raw).hexdigest())==
             (p["bytes"],p["sha256"],p["git"]),"different pinned Go runtime source")
    (out/"runtime-source-pins.json").write_text(json.dumps(RUNTIME_PINS,indent=2)+"\n")
    tools=out/"rust-link-tools";tools.mkdir()
    for name in ("cc","ld","as","ar","strip","ranlib","nm","objcopy","sh"):
        path=shutil.which(name,path="/usr/bin:/bin")
        if path:(tools/name).symlink_to(Path(path).resolve())
    need((tools/"cc").exists() and (tools/"ld").exists(),"missing actual link tools")
    home=out/"rust-home";home.mkdir()
    cargo_home=out/"cargo-home";cargo_home.mkdir()
    rust_env={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rustc),
        "CARGO_NET_OFFLINE":"true","CARGO_INCREMENTAL":"0","LC_ALL":"C"}
    need(shutil.which("go",path=rust_env["PATH"]) is None,"Go exposed to Rust build")
    receipts=[]
    for row in rows:
        label=row["id"]; root=out/label;root.mkdir()
        src=root/"source";src.mkdir()
        source=row["source"].encode();(src/"main.go").write_bytes(source);(src/"go.mod").write_bytes(MODULE)
        if label in held["completed"]:
            receipts.append(completed_case(row,held,prior_pins))
            continue
        if label in second["completed"] or label==second["pending_batch"]:
            rec,normal=second_completed_case(row,second,second_pins)
            if label==second["pending_batch"]:
                # Exact native and normal CLI already ran. Only the never
                # executed batch invocation is new for this source.
                batch_crate=root/"batch-generated";batch=root/"batch.json"
                command=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
                    "--out",batch_crate,"--tests","omit","--postprocess","none","--diagnostics",batch,
                    "--diagnostic-scope","reachable"]
                probe=run(root,"batch",command,expected=2)
                need(probe.stderr==normal and batch.is_file() and not batch.is_symlink() and
                     not batch_crate.exists(),label+": current batch changed exact prior primary/output")
                report_raw=batch.read_bytes();report=json.loads(report_raw)
                need(report["normal_failure"]==rec["diagnostic"] and probe.stdout==render_batch_summary(report,batch),
                     label+": current batch report or exact summary differs from retained primary")
                rec.update(batch=pin(report_raw),batch_process=status(probe),new_batch_executed=True)
            receipts.append(rec)
            continue
        native=run(root,"native-build",[go,"build","-p=2","-mod=readonly","-o",root/"native","."],cwd=src)
        oracle=run(root,"native",[root/"native"],e=runtime,expected=row["exit"])
        need(not oracle.stdout and oracle.stderr==row["stderr"].encode(),label+": actual native bytes differ")
        crate=root/"generated"
        command=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
                 "--out",crate,"--tests","omit","--postprocess","none"]
        tr=run(root,"translate",command,expected=2 if "refusal" in row else 0)
        rec={"id":label,"source":pin(source),"module":pin(MODULE),"native_build":status(native),
             "native":status(oracle),"native_reexecution":False,"new_native_executed":True,"retained_prior_actual":False,
             "translation":status(tr),"profiles":{},"new_batch_executed":False}
        if "refusal" in row:
            need(not tr.stdout and not crate.exists(),label+": refusal generated output")
            reject=json.loads(tr.stderr)
            need(isinstance(reject,dict) and reject["code"]=="typed-ir-unsupported" and
                 row["refusal"] in reject["detail"],label+": different actual refusal")
            batch_crate=root/"batch-generated";batch=root/"batch.json"
            batch_command=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
                "--out",batch_crate,"--tests","omit","--postprocess","none","--diagnostics",batch,
                "--diagnostic-scope","reachable"]
            probe=run(root,"batch",batch_command,expected=2)
            need(not tr.stdout and probe.stderr==tr.stderr and batch.is_file() and
                 not batch.is_symlink() and not batch_crate.exists(),label+": diagnostic mode changed actual refusal/output")
            report_raw=batch.read_bytes();report=json.loads(report_raw)
            need(report["normal_failure"]==reject and probe.stdout==render_batch_summary(report,batch),
                 label+": different actual structured primary or reporter summary")
            rec.update(status="structured-refusal",diagnostic=reject,batch=pin(report_raw),batch_process=status(probe),
                       new_batch_executed=True)
            receipts.append(rec)
            continue
        report=json.loads((crate/"go2rust-typed-ir.json").read_bytes())
        need(report["backend"]=="typed-ir" and report["legacy_fallback"] is False,"not actual typed IR")
        mapped=crate/"src/go/main.rs"
        generated=mapped.read_bytes()
        need(b"std::process::exit(2)" in generated and b"go_panic_message" in generated,
             label+": real lowered panic missing")
        physical={f.resolve():f for f in (crate/"src").rglob("*.rs") if f.is_file() and not f.is_symlink()}
        need(len(physical)==len(list((crate/"src").rglob("*.rs"))) and mapped.resolve() in physical,
             label+": invalid physical source inventory")
        links={f.relative_to(crate).as_posix():pin(f.read_bytes()) for f in physical.values()}
        rec.update(status="pass",mapped={"path":"src/go/main.rs",**pin(generated)},physical_links=links)
        for mode in ("debug","release"):
            extra=["--release"] if mode=="release" else []
            build=run(root,mode+"-build",[cargo,"build","--offline","--locked","--jobs","1",
                "--message-format=json-render-diagnostics"]+extra,cwd=crate,e=rust_env)
            artifacts=[json.loads(line) for line in build.stdout.splitlines()]
            entry,=[x for x in artifacts if x.get("reason")=="compiler-artifact" and x.get("executable")
                    and x.get("target",{}).get("kind")==["bin"]]
            binary=Path(entry["executable"])
            need(entry.get("fresh") is False and binary.parent==crate/"target"/mode and
                 entry.get("manifest_path")==str(crate/"Cargo.toml") and binary.is_file() and
                 not binary.is_symlink(),label+": not actual freshly linked executable")
            crate_name=entry["target"]["name"].replace("-","_")
            linked,=[p for p in (binary.parent/"deps").iterdir() if
                    re.fullmatch(re.escape(crate_name)+r"-[0-9a-f]+",p.name) and
                    p.is_file() and not p.is_symlink() and p.samefile(binary)]
            dep_path=linked.with_suffix(".d")
            need(dep_path.is_file() and not dep_path.is_symlink(),label+": missing actual link dep-info")
            dep=dep_path.read_bytes()
            target_rule=str(linked).replace("\\","\\\\").replace(" ","\\ ")+": "
            rules=[line[len(target_rule):] for line in dep.decode("utf-8","strict").splitlines()
                   if line.startswith(target_rule)]
            need(len(rules)==1,label+": missing unique actual executable dependency rule")
            tokens=re.findall(r"(?:\\[^\r\n]|[^\\\s])+",rules[0])
            dependencies={(crate/Path(re.sub(r"\\(.)",r"\1",token))).resolve() for token in tokens}
            need(len(tokens)==len(dependencies) and dependencies==set(physical) and
                 (crate/"src/typed_ir_runtime.rs").resolve() in dependencies,
                 label+": actual linked source roster differs")
            (root/(mode+"-actual-rustc.d")).write_bytes(dep)
            actual=run(root,mode,[binary],e=runtime,expected=row["exit"])
            need((actual.stdout,actual.stderr)==(oracle.stdout,oracle.stderr),
                 label+"/"+mode+": actual native/Rust bytes differ")
            rec["profiles"][mode]={"build":status(build),"run":status(actual),"binary":pin(binary.read_bytes()),
                "dependencies":pin(dep),"linked":sorted(f.relative_to(crate).as_posix() for f in dependencies)}
        need(all(pin(path.read_bytes())==links[path.relative_to(crate).as_posix()] for path in physical.values()),
             label+": generated source changed after actual execution")
        receipts.append(rec)
    for row,rec in zip(rows,receipts):
        src=out/row["id"]/"source"
        need(pin((src/"main.go").read_bytes())==rec["source"] and (src/"go.mod").read_bytes()==MODULE,
             row["id"]+": source changed")
    (out/"receipt.json").write_text(json.dumps({
        "compiler":pin(compiler.read_bytes()),"manifest":pin(manifest_raw),
        "runtime_GOTRACEBACK":"none","full_default_traceback_parity":False,
        "prior_context":m["prior_context"],"runtime_source_pins":RUNTIME_PINS,
        "retained_completed_artifact":held["artifact"],"retained_completed_sha256":RETAINED_SHA,
        "retained_second_artifact":second["artifact"],"retained_second_sha256":SECOND_RETAINED_SHA,
        "cases":receipts},indent=2)+"\n")
    print("PASS: 3 retained exact D/R, 4 retained complete refusals, recover batch only on prior oracle, 2 first-native refusals; no completed workload replay")

if __name__=="__main__":
    main()
