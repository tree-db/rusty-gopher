#!/usr/bin/env python3
"""Independent held, ordinary positive maintenance lifecycle; no external application or dependency."""
import argparse, hashlib, json, os, re, shutil, stat, subprocess, sys, types
from pathlib import Path

PACKET_SHA = "00ce7c43cc36fe616002efa7cc26deb04c45bdb31d66f381c36beea3504d2826"
NATIVE_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
AUTHOR_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
MANUAL_SHA = "5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf"
LIFECYCLE_SHA = "c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
MAINTENANCE = "go2rust-manual-maintenance.json"
OWNERSHIP = "go2rust-generated-ownership.json"

def need(value, detail):
    if not value:
        raise ValueError(detail)
def sha(raw):
    return hashlib.sha256(raw).hexdigest()
def digest(v):
    return type(v) is str and re.fullmatch(r"[0-9a-f]{64}", v) is not None
def helper(path, pin, name):
    need(path.is_absolute() and path.resolve(strict=True) == path
         and stat.S_ISREG(path.lstat().st_mode), "noncanonical helper")
    raw = path.read_bytes()
    need(sha(raw) == pin, "helper changed: " + str(path))
    h = types.ModuleType(name)
    h.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), h.__dict__)
    return h
def bytesmap(doc):
    return {name: body.encode("utf-8") for name, body in doc.items()}
def census(raw):
    return {name: {"bytes": len(body), "sha256": sha(body)} for name, body in raw.items()}
def stable(row):
    return {name: row[name] for name in ("id", "package", "function", "go_file",
            "go_sha256", "go_file_version", "declaration_sha256", "body_sha256", "signature_sha256",
            "go_signature", "argument_modes")}
def actual_json(nd, path):
    return nd.object_json(nd.raw(path))

def checked(nd, c, out, raw, phase, compiler):
    manual_selected = phase in ("base", "repeat", "generatedEdit", "manualEdit")
    candidate = phase == "candidate"
    promoted = phase == "promoted"
    manifest = json.loads(raw[c["manifestPath"]])
    spec, = manifest["adapters"]
    go = sorted(name for name in raw if name.endswith(".go"))
    packages = {c["module"] + ("/" + str(Path(name).parent) if Path(name).parent != Path(".") else "")
                for name in go}
    ir = actual_json(nd, out / "go2rust-typed-ir.json")
    need(ir["backend"] == "typed-ir" and ir["legacy_fallback"] is False
         and ir["packages"] == len(packages) and ir["files"] == len(go)
         and all(type(ir[x]) is int and ir[x] > 0 for x in ("functions","blocks","operations")),
         "different actual generic typed IR")
    mapping = actual_json(nd, out / "go2rust-manifest.json")
    need(mapping["backend"] == "typed-ir" and len(mapping["files"]) == len(go),
         "different original counterpart census")
    physical, owners = {}, {}
    for item in mapping["files"]:
        name, path = item["go"], str(nd.rel(item["rust"]))
        package = c["module"] + ("/" + str(Path(name).parent) if Path(name).parent != Path(".") else "")
        need(name in go and name not in physical and path not in physical.values()
             and path.endswith(".rs") and item["package"] == package and item["role"] == "production"
             and item["sha256"] == sha(raw[name]), "different actual source mapping")
        nd.raw(out / path)
        physical[name], owners[path] = path, package
    need(set(physical) == set(go), "missing actual original counterpart")
    doc = actual_json(nd, out / MAINTENANCE)
    fields = {"schema","entry_package","source_sha256","compiler_sha256","manual_manifest_sha256",
              "candidate_id","generated_bodies","manual_bodies","explicitly_promoted","declarations"}
    if candidate:
        fields |= {"candidate_status","candidate_original_rust","candidate_original_rust_sha256"}
    inputs = [{"Path": n, "SHA256": sha(raw[n])} for n in go + ["go.mod"]]
    inputs.append({"Path":"go.sum","SHA256":"absent"})
    source = {"Files":sorted(inputs,key=lambda x:x["Path"]),"GoVersion":"go1.26.3",
              "GoOS":"linux","GoArch":"amd64","GoFlags":"","IntBits":64}
    expected_manifest = "" if promoted else sha(raw[c["manifestPath"]])
    need(set(doc)==fields and doc["schema"]=="go2rust-manual-maintenance/v1"
         and doc["entry_package"]==c["module"]
         and doc["source_sha256"]==sha(json.dumps(source,separators=(",",":")).encode())
         and doc["compiler_sha256"]==compiler["sha256"]
         and doc["manual_manifest_sha256"]==expected_manifest
         and doc["candidate_id"]==(c["id"] if candidate else "")
         and doc["explicitly_promoted"]==([c["id"]] if promoted else [])
         and doc["manual_bodies"]==int(manual_selected)
         and doc["manual_bodies"]+doc["generated_bodies"]==ir["functions"],
         "different actual entry/source/compiler/manual ownership report")
    if candidate:
        need(doc["candidate_status"]=="compiler_generated_candidate_not_promoted"
             and doc["candidate_original_rust"]==c["manualPath"]
             and doc["candidate_original_rust_sha256"]==sha(raw[c["manualPath"]]),
             "candidate is not actual unpromoted body")
    rows=doc["declarations"]
    need([r["id"] for r in rows]==sorted(set(r["id"] for r in rows)), "duplicate declarations")
    selected, = [r for r in rows if r["id"]==c["id"]]
    need(selected["package"]==spec["package"] and selected["function"]==spec["function"]
         and selected["go_file"]==c["goFile"] and selected["go_sha256"]==spec["go_sha256"]==sha(raw[c["goFile"]])
         and selected["argument_modes"]==spec["args"]
         and selected["counterpart"]==physical[c["goFile"]]
         and selected["ownership"]==("manual" if manual_selected else "generated")
         and selected["go_file_version"] == "go1.26.0"
         and digest(selected["signature_sha256"]), "different actual selected body source/ABI")
    old=raw[c["goFile"]]
    start=old.index(("func "+spec["function"]+"(").encode())
    end=old.rindex(b"}")+1
    body=old.index(b"{",start)
    need(selected["declaration_sha256"]==sha(old[start:end])
         and selected["body_sha256"]==sha(old[body:end]), "actual physical declaration/body digest differs")
    selected_body=nd.raw(out/physical[c["goFile"]])
    generated_symbol=re.findall(rb"\bfn\s+(s_[0-9]+_g_"+spec["function"].encode()+rb")\s*\(",selected_body)
    need(len(generated_symbol)==1 and any(generated_symbol[0]+b"(" in nd.raw(out/physical[x])
             for x in physical if x!=c["goFile"]), "missing generated counterpart/caller")
    required=set(physical.values())
    hand=None
    receipt_path=out/"go2rust-manual-adapters.json"
    if manual_selected:
        evidence=actual_json(nd,receipt_path)
        need(evidence["schema"]=="go2rust-manual-adapters/receipt-v1"
             and evidence["manifest_sha256"]==expected_manifest and evidence["manual_bodies"]==1,
             "different actual selected manual receipt")
        hand,=evidence["adapters"]
        sp,wp=str(nd.rel(hand["source_path"])),str(nd.rel(hand["wrapper_path"]))
        need(hand["go_package"]==spec["package"] and hand["go_file"]==c["goFile"]
             and hand["function"]==spec["function"] and hand["go_sha256"]==spec["go_sha256"]
             and hand["go_signature"]==selected["go_signature"] and hand["argument_modes"]==spec["args"]
             and hand["role"]=="manual" and hand["original_rust"]==physical[c["goFile"]]
             and hand["readonly_bytes"]==("readonly_visible_bytes" in spec["args"])
             and hand["input_rust_file"]==Path(c["manualPath"]).name
             and hand["rust_sha256"]==spec["rust_sha256"]==sha(raw[c["manualPath"]])
             and selected["rust_input"]==c["manualPath"] and selected["rust_sha256"]==hand["rust_sha256"]
             and selected["snapshot_path"]==sp and selected["wrapper_path"]==wp
             and sp!=wp and sp not in required and wp not in required
             and nd.raw(out/sp)==raw[c["manualPath"]]
             and sha(nd.raw(out/wp))==hand["wrapper_sha256"]
             and ("crate::"+hand["module"]+"::").encode() in selected_body,
             "actual manual snapshot/wrapper source/ABI mismatch")
        required.update((sp,wp))
    else:
        need(not os.path.lexists(receipt_path) and "snapshot_path" not in selected and "wrapper_path" not in selected
             and b"crate::manual_adapter_" not in selected_body, "actual generated candidate retains selected hand adapter")
        for name in nd.census(out):
            if name.endswith(".rs"):
                need(nd.raw(out/nd.rel(name))!=raw[c["manualPath"]],"hand source copied into automatic candidate")
    ownership=actual_json(nd,out/OWNERSHIP)
    physical_census=nd.census(out)
    by={r["path"]:r for r in ownership["files"]}
    need(ownership["schema"]=="go2rust-generated-ownership/v1"
         and list(by)==sorted(set(by)) and len(by)==len(ownership["files"])
         and set(by)==set(physical_census)-{OWNERSHIP},"physical ownership ledger differs from output")
    copied={}
    inverse={v:k for k,v in physical.items()}
    for path,r in by.items():
        f=physical_census[path]
        need(r["bytes"]==f["bytes"] and r["sha256"]==f["sha256"],"physical ownership bytes differ")
        if path in inverse:
            need(r["role"]=="go_counterpart" and r["owner"]==owners[path] and r["input"]==inverse[path]
                 and r["input_role"]=="production" and r["input_sha256"]==sha(raw[inverse[path]]),
                 "original Go counterpart ownership differs")
        elif r["role"]=="generated":
            need(r["owner"]=="compiler","different compiler-owned role")
        else:
            need(r["role"] in ("manual_snapshot","manual_wrapper") and r["owner"]==c["id"]
                 and r["input"]==c["manualPath"] and r["input_sha256"]==sha(raw[c["manualPath"]]),
                 "manual ownership provenance differs")
            copied[path]=r["role"]
    if hand:
        need(copied=={hand["source_path"]:"manual_snapshot",hand["wrapper_path"]:"manual_wrapper"},
             "different physical selected manual roles")
    else:
        need(not copied,"automatic candidate retains manual source ownership")
    return {"declaration":selected,"counterparts":physical,"required":sorted(required),
            "manual":hand,"common":ir,"maintenance":doc,"ownership":ownership}

def case(nd,author,manual,lifecycle,c,proof,compiler,compiler_pin,packet,packet_pin):
    proof.mkdir()
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):
        (proof/name).mkdir()
    source=proof/"consumer";source.mkdir()
    baseline,update,revision=[bytesmap(c[k]) for k in ("base","generatedEdit","manualEdit")]
    need(set(baseline)==set(update)==set(revision) and set(k for k in baseline if baseline[k]!=update[k])=={c["editedGo"]}
         and {k for k in update if update[k]!=revision[k]}=={c["manualPath"],c["manifestPath"]},
         "frozen ordinary edit boundary differs")
    for k,v in baseline.items():
        path=source/nd.rel(k);path.parent.mkdir(parents=True,exist_ok=True);path.write_bytes(v)
    go=Path(shutil.which("go") or "").resolve(strict=True);goroot=nd.directory(go.parent.parent)
    go_pin=nd.record(go)
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),"TMPDIR":str(proof/"tmp"),
         "LC_ALL":"C","TZ":"UTC","GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"",
         "GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),"GOMODCACHE":str(proof/"modcache"),
         "GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
         "CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"","GOPROXY":"off",
         "GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":""}
    need(nd.command(proof,"go-version",[go,"version"],source,env)[0]==b"go version go1.26.3 linux/amd64\n",
         "different pinned Go toolchain")
    profile=nd.effective(proof,"go-env-before",go,source,env)
    records,docs,outputs,native={}, {}, {}, {}
    def check(raw, location=source):
        need(nd.census(location)==census(raw) and nd.record(compiler)==compiler_pin
             and nd.record(go)==go_pin and nd.record(packet)==packet_pin,
             "original source/hand/compiler/packet custody changed")
        for key,(path,snapshot) in records.items():
            need(manual.generated_snapshot(path)==snapshot and nd.census(path)==outputs[key],
                 "earlier generated directory changed")
    def edit(raw):
        for name,body in raw.items():
            f=source/nd.rel(name)
            if nd.raw(f)!=body:f.write_bytes(body)
        check(raw)
    def oracle(label,raw,analytic):
        check(raw);exe=proof/("native-"+label)
        nd.command(proof,"native-"+label+"-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",exe,"."],
                   source,env,timeout=600)
        pin=nd.record(exe)
        actual=nd.command(proof,"native-"+label+"-run",[exe],proof/"native-run-cwd",env,timeout=30,silent=False)
        need(actual==(b"",analytic.encode()) and nd.record(exe)==pin,"native raw stream differs frozen independent oracle")
        native[label]=actual;check(raw)
    def generate(label,raw,previous=None):
        check(raw);target=proof/("generated-"+label)
        args=[compiler,"translate","--backend","typed-ir","--source",source,"--package",".","--tests","omit",
              "--postprocess","none","--manual-maintain","--out",target]
        if label!="promoted":args.extend(("--manual-adapters",source/c["manifestPath"]))
        if previous:args.extend(("--manual-previous",records[previous][0]))
        if label=="candidate":args.extend(("--manual-candidate",c["id"]))
        nd.emit_json(proof/(label+"-source-before.json"),census(raw))
        nd.command(proof,label+"-translate",args,source,env,timeout=600)
        doc=checked(nd,c,target,raw,label,compiler_pin)
        docs[label]=doc;records[label]=(target,manual.generated_snapshot(target));outputs[label]=nd.census(target)
        lifecycle.human_report(nd,proof,label,doc,doc["ownership"],docs[previous]["ownership"] if previous else None)
        nd.emit_json(proof/(label+"-independent-receipt.json"),doc)
        nd.emit_json(proof/(label+"-generated-snapshot.json"),records[label][1])
        nd.emit_json(proof/(label+"-source-after.json"),nd.census(source));check(raw)
    oracle("base",baseline,c["stages"]["base"])
    generate("base",baseline);generate("repeat",baseline,"base")
    need(outputs["base"]==outputs["repeat"],"same-input full generated output differs")
    edit(update);oracle("generatedEdit",update,c["stages"]["generatedEdit"])
    generate("generatedEdit",update,"repeat")
    oldpath=docs["base"]["counterparts"][c["editedGo"]];newpath=docs["generatedEdit"]["counterparts"][c["editedGo"]]
    need(nd.raw(records["base"][0]/oldpath)!=nd.raw(records["generatedEdit"][0]/newpath),
         "generated source edit not reflected in real counterpart")
    edit(revision);generate("manualEdit",revision,"generatedEdit")
    need(all(stable(d["declaration"])==stable(docs["base"]["declaration"]) for d in docs.values())
         and docs["generatedEdit"]["declaration"]["rust_sha256"]!=docs["manualEdit"]["declaration"]["rust_sha256"]
         and all(nd.raw(records["manualEdit"][0]/v)==nd.raw(records["generatedEdit"][0]/docs["generatedEdit"]["counterparts"][k])
                 for k,v in docs["manualEdit"]["counterparts"].items()),
         "manual-only edit changed checked Go contract/generated counterparts or failed to update hand digest")
    generate("candidate",revision,"manualEdit")
    need(stable(docs["candidate"]["declaration"])==stable(docs["base"]["declaration"]),
         "candidate does not implement same checked declaration")
    # Prove the real candidate before deliberate promotion. Same-parent move
    # retains exact private files while actual translation paths are absent.
    for name in ("consumer","modcache","gocache"):
        (proof/name).rename(proof/("detached-"+name));need(not os.path.lexists(proof/name),"Go input remains")
    check(revision,proof/"detached-consumer")
    tools=lifecycle.tool_environment(nd,proof)
    results={"candidate":lifecycle.qualify_rust(nd,author,manual,proof,"candidate",*records["candidate"],
                 docs["candidate"],native["generatedEdit"],tools)}
    check(revision,proof/"detached-consumer")
    for name in ("consumer","modcache","gocache"):(proof/("detached-"+name)).rename(proof/name)
    check(revision);generate("promoted",revision,"manualEdit")
    need(stable(docs["promoted"]["declaration"])==stable(docs["base"]["declaration"]),
         "promoted body contract differs")
    need(nd.effective(proof,"go-env-after",go,source,env)==profile,"effective Go profile changed")
    for name in ("consumer","modcache","gocache"):
        (proof/name).rename(proof/("detached-"+name));need(not os.path.lexists(proof/name),"Go input remains")
    for label in ("base","generatedEdit","manualEdit","promoted"):
        results[label]=lifecycle.qualify_rust(nd,author,manual,proof,label,*records[label],docs[label],
                            native["base" if label=="base" else "generatedEdit"],tools)
    check(revision,proof/"detached-consumer")
    result={"status":"PASS","entry_package":c["module"],"id":c["id"],"native_oracles":2,
            "actual_rounds":results,"manual_base_sha256":sha(baseline[c["manualPath"]]),
            "manual_edited_sha256":sha(revision[c["manualPath"]]),
            "same_input_full_generated_equal":True,"manual_only_edit_preserved_generated_go_counterparts":True,
            "candidate_qualified_before_promotion":True,"prior_outputs_unmodified":True,
            "source_at_translation_paths":False,"go_on_rust_path":False,"compiler":compiler_pin}
    nd.emit_json(proof/"RESULT.json",result)
    return result

def main():
    ap=argparse.ArgumentParser()
    for k in ("repository","compiler","packet","out"):ap.add_argument("--"+k,required=True,type=Path)
    a=ap.parse_args();repo=a.repository
    need(sys.platform=="linux" and os.uname().machine=="x86_64" and repo.resolve(strict=True)==repo,
         "different approved ordinary host/repository")
    d=repo/"scripts/verify"
    nd=helper(d/"capture-treedb-page-native-baseline.py",NATIVE_SHA,"held_native")
    author=helper(d/"verify-typed-ir.py",AUTHOR_SHA,"held_author")
    manual=helper(d/"verify-typed-ir-manual.py",MANUAL_SHA,"held_manual")
    lifecycle=helper(d/"qualify-typed-ir-manual-regeneration.py",LIFECYCLE_SHA,"held_lifecycle")
    compiler=nd.regular(a.compiler);compiler_pin=nd.record(compiler)
    packet=nd.regular(a.packet);packet_pin=nd.record(packet);raw=nd.raw(packet)
    need(packet_pin["sha256"]==PACKET_SHA,"different independent frozen source packet")
    cases=json.loads(raw)["cases"]
    need(len(cases)==2 and a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent
         and not os.path.lexists(a.out) and repo not in a.out.parents,"invalid isolated proof")
    a.out.mkdir(mode=0o700)
    nd.emit(a.out/"LOCKED-SOURCE.json",raw)
    results=[case(nd,author,manual,lifecycle,c,a.out/("case-"+str(j+1)),compiler,compiler_pin,packet,packet_pin)
             for j,c in enumerate(cases)]
    nd.emit_json(a.out/"RESULT.json",{"schema":"independent-maintenance-v1-positive/v1","status":"PASS",
                "packet_sha256":PACKET_SHA,"compiler":compiler_pin,"cases":results,
                "native_oracles":4,"actual_go_free_rust_runs":20})

if __name__=="__main__":
    main()
