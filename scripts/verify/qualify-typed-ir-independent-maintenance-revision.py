#!/usr/bin/env python3
"""Explicit corrected independent v1 hand revision, same old compiler and retained native oracle.
Original frozen pair and its actual hand ABI failure are immutable. No native replay.
"""
import argparse, hashlib, json, os, re, shutil, stat, subprocess, sys, types
from pathlib import Path, PurePosixPath
import io, zipfile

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


REVISION_SHA = "c883db8b3345304041f4a19c68bd8482887ad88db8d330727556e32797580871"
ARTIFACT_BYTES = 37000987
ARTIFACT_SHA = "b2e003fb02fe5dc439c55b9e95c45930d5182cc2ed6fcd6ad118a4f66c1186c3"
COMPILER_BYTES = 37228796
COMPILER_SHA = "5f4844ecebcbf32a2271ea37e43d1cd56166fbce6932729c7c0e13e97479e12f"
OFFICIAL_GO_BYTES = 15434598
OFFICIAL_GO_SHA = "d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65"
OLD_FAILURE_SHA = "d24dfa7a7b21b09c224bffed4716deb5f868b84b0975d55568d7d13a63fdfbc5"
OLD_NATIVE_SHA = "565a55bcc9197f438ad332942f6dc2b11a63a61b4efdc576ab31fffcfb6b4dfb"
OLD_NATIVE_EXE_SHA = "81360c15b960472796999571cca8430c1d752e3aabf2d16f7c91754c2a0a4b43"
OLD_NATIVE_EXE_BYTES = 1821916
H_PROOF = "a0ff6ca0afb1367dc67cd3189c844dbbaf4f4d40768e43e920972add147df0c5"
PRIOR = "independent-maintenance-proof/case-2"
_PHASE, _PROOF = "prerequisites", None

def restore_actual_prior(nd, proof, archive, revision_pin):
    raw = nd.raw(archive, ARTIFACT_BYTES, ARTIFACT_SHA)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        files = {}
        expanded = 0
        for item in z.infolist():
            name = item.filename
            nd.rel(name)
            need(not item.is_dir() and name not in files and
                 stat.S_IFMT(item.external_attr >> 16) in (0,stat.S_IFREG)
                 and 0 <= item.file_size <= 64*1024*1024,
                 "different prior independent proof regular member")
            expanded += item.file_size
            files[name] = item
        need(len(files)==707 and expanded<256*1024*1024,
             "different bounded original independent proof roster")
        def take(name, pin=None, size=None):
            need(name in files, "missing retained exact prior member: "+name)
            value=z.read(files[name])
            need(len(value)==files[name].file_size and (size is None or len(value)==size)
                 and (pin is None or sha(value)==pin), "different retained prior bytes: "+name)
            return value
        packet=take("independent-maintenance-proof/LOCKED-SOURCE.json",PACKET_SHA,10752)
        nd.emit(proof/"ORIGINAL-LOCKED-SOURCE.json",packet)
        locked=nd.object_json(packet)
        need(len(locked["cases"])==2 and revision_pin["case_index"]==1,
             "different original frozen independent pair")
        c=locked["cases"][1]
        pre=bytesmap(c["generatedEdit"])
        invalid=bytesmap(c["manualEdit"])
        revision=dict(invalid)
        hand, manifest = c["manualPath"], c["manifestPath"]
        need(revision_pin["schema"]=="rusty-gopher-independent-v1-explicit-hand-edit-revision/v1"
             and revision_pin["historical_frozen_packet_sha256"]==PACKET_SHA
             and revision_pin["historical_failed_proof_sha256"]==H_PROOF
             and revision_pin["historical_artifact"]=={"id":17793278466,"bytes":ARTIFACT_BYTES,
                                                        "sha256":ARTIFACT_SHA,"members":707}
             and (hand,manifest)==(revision_pin["hand_path"],revision_pin["manifest_path"])
             and set(pre)==set(invalid)
             and {k for k in pre if pre[k]!=invalid[k]}=={hand,manifest}
             and sha(invalid[hand])==revision_pin["original_hand_sha256"]
             and sha(invalid[manifest])==revision_pin["original_manifest_sha256"]
             and invalid[hand].count(b"0usize")==1,
             "different actual original and explicit hand revision boundary")
        revision[hand]=revision_pin["revised_hand_source"].encode()
        revision[manifest]=revision_pin["revised_manifest_source"].encode()
        need(revision[hand]==invalid[hand].replace(b"0usize",b"0i64")
             and sha(revision[hand])==revision_pin["revised_hand_sha256"]
             and invalid[manifest].count(revision_pin["original_hand_sha256"].encode())==1
             and revision[manifest]==invalid[manifest].replace(
                 revision_pin["original_hand_sha256"].encode(),revision_pin["revised_hand_sha256"].encode())
             and sha(revision[manifest])==revision_pin["revised_manifest_sha256"]
             and {k for k in invalid if invalid[k]!=revision[k]}=={hand,manifest},
             "explicit hand edit altered original Go or non-hand metadata")
        for suffix in ("before","after"):
            row=nd.object_json(take(PRIOR+"/generatedEdit-source-"+suffix+".json"))
            need(row==census(pre),"different actual original generated-edit oracle source custody")
        old_fail=take(PRIOR+"/manualEdit-debug-build.stderr",OLD_FAILURE_SHA)
        old_fail_status=take(PRIOR+"/manualEdit-debug-build.status.json")
        need(nd.object_json(old_fail_status)=={"exit":101,"stdout_sha256":sha(b""),
                                               "stderr_sha256":OLD_FAILURE_SHA}
             and take(PRIOR+"/manualEdit-debug-build.stdout")==b""
             and b"error[E0308]" in old_fail and b"expected "+bytes([96])+b"usize"+bytes([96])+b", found "+bytes([96])+b"i64"+bytes([96]) in old_fail
             and take(PRIOR+"/generated-manualEdit/src/manual_adapter_1_source.rs")==invalid[hand],
             "different actual previously rejected handwritten Rust ABI")
        nd.emit(proof/"ORIGINAL-HAND-EDIT-FAILURE.stderr",old_fail)
        nd.emit(proof/"ORIGINAL-HAND-EDIT-FAILURE.status.json",old_fail_status)
        nd.emit(proof/"ORIGINAL-FAILED-HAND.rs",invalid[hand])
        oracle_dir=proof/"retained-native-oracle"
        oracle_dir.mkdir()
        stdout=take(PRIOR+"/native-generatedEdit-run.stdout")
        stderr=take(PRIOR+"/native-generatedEdit-run.stderr",OLD_NATIVE_SHA)
        native_status=take(PRIOR+"/native-generatedEdit-run.status.json")
        native_exe=take(PRIOR+"/native-generatedEdit",OLD_NATIVE_EXE_SHA,OLD_NATIVE_EXE_BYTES)
        need(stdout==b"" and stderr==c["stages"]["generatedEdit"].encode()
             and nd.object_json(native_status)=={"exit":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr)}
             and nd.object_json(take(PRIOR+"/native-generatedEdit-build.status.json"))["exit"]==0,
             "different actual original native Go oracle status/stream")
        for n,data in (("stdout",stdout),("stderr",stderr),("status.json",native_status),("native.bin",native_exe)):
            nd.emit(oracle_dir/n,data)  # retained native binary is evidence, never executed
        compiler=proof/"original-locked-compiler"
        nd.emit(compiler,take("independent-maintenance-compiler",COMPILER_SHA,COMPILER_BYTES))
        compiler.chmod(0o755)
        compiler_pin=nd.record(compiler)
        previous=proof/"prior-active-generated"
        previous.mkdir()
        base=PRIOR+"/generated-generatedEdit/"
        prior_members={n.removeprefix(base):take(n) for n in files if n.startswith(base)}
        need(len(prior_members)==27,"different complete actual previous active physical generation")
        for n,data in sorted(prior_members.items()):
            nd.emit(previous/nd.rel(n),data)
        actual=checked(nd,c,previous,pre,"generatedEdit",compiler_pin)
        stored=nd.object_json(take(PRIOR+"/generatedEdit-independent-receipt.json"))
        need(actual==stored and nd.census(previous)==census(prior_members),
             "different independently retained previous active generation")
        nd.readonly(previous)
        nd.emit_json(proof/"PRIOR-ACTIVE-RECEIPT.json",actual)
        nd.emit_json(proof/"PRIOR-ACTIVE-PHYSICAL-CENSUS.json",nd.census(previous))
        nd.emit_json(proof/"ACTUAL-RETAINED-ORACLE.json",{"artifact_sha256":ARTIFACT_SHA,
           "native_binary_sha256":OLD_NATIVE_EXE_SHA,"native_binary_bytes":OLD_NATIVE_EXE_BYTES,
           "stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),"status":0,
           "native_reexecution":False,"original_go_files":census({k:v for k,v in pre.items() if k.endswith(".go") or k=="go.mod"})})
    need(nd.raw(archive,ARTIFACT_BYTES,ARTIFACT_SHA)==raw,"historical input archive changed")
    return c,pre,invalid,revision,previous,actual,compiler,compiler_pin,(stdout,stderr)

def main():
    global _PHASE,_PROOF
    ap=argparse.ArgumentParser()
    for k in ("repository","artifact","revision","out"):
        ap.add_argument("--"+k,required=True,type=Path)
    a=ap.parse_args();repo=a.repository
    need(sys.platform=="linux" and os.uname().machine=="x86_64" and repo.resolve(strict=True)==repo
         and a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent
         and not os.path.lexists(a.out) and repo not in a.out.parents,
         "different fixed ordinary host/repository/output")
    d=repo/"scripts/verify"
    nd=helper(d/"capture-treedb-page-native-baseline.py",NATIVE_SHA,"revision_native")
    author=helper(d/"verify-typed-ir.py",AUTHOR_SHA,"revision_author")
    manual=helper(d/"verify-typed-ir-manual.py",MANUAL_SHA,"revision_manual")
    lifecycle=helper(d/"qualify-typed-ir-manual-regeneration.py",LIFECYCLE_SHA,"revision_lifecycle")
    revision_raw=nd.raw(a.revision,digest=REVISION_SHA)
    revision_pin=nd.object_json(revision_raw)
    proof=a.out;proof.mkdir(mode=0o700);_PROOF=proof
    nd.emit(proof/"EXPLICIT-HAND-REVISION.json",revision_raw)
    _PHASE="restore_exact_original_failed_proof_and_successful_native_oracle"
    c,pre,invalid,revision,previous,prior,compiler,compiler_pin,native=restore_actual_prior(nd,proof,a.artifact,revision_pin)
    source=proof/"consumer";source.mkdir()
    for n,data in sorted(revision.items()):nd.emit(source/nd.rel(n),data)
    for name in ("home","tmp","gopath","modcache","gocache"):
        (proof/name).mkdir()
    go=Path(shutil.which("go") or "").resolve(strict=True)
    goroot=nd.directory(go.parent.parent);go_pin=nd.record(go)
    need(go_pin["bytes"]==OFFICIAL_GO_BYTES and go_pin["sha256"]==OFFICIAL_GO_SHA,
         "different exact official Go1.26.3 binary from retained source profile")
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),"TMPDIR":str(proof/"tmp"),
         "LC_ALL":"C","TZ":"UTC","GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"",
         "GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),"GOMODCACHE":str(proof/"modcache"),
         "GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
         "CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"",
         "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"",
         "GONOSUMDB":"none","GOINSECURE":""}
    need(nd.command(proof,"go-version",[go,"version"],source,env)[0]==b"go version go1.26.3 linux/amd64\n",
         "different pinned current Go version")
    profile=nd.effective(proof,"go-env-before",go,source,env)
    nd.emit_json(proof/"EXACT-TOOL-PINS.json",{"compiler":compiler_pin,"go":go_pin,
                                             "historical_compiler_restored":True})
    records={"prior":(previous,manual.generated_snapshot(previous))}
    docs={"prior":prior}
    full={"prior":nd.census(previous)}
    def check(location=source):
        need(nd.census(location)==census(revision) and nd.record(compiler)==compiler_pin
             and nd.record(go)==go_pin and nd.raw(a.revision,digest=REVISION_SHA)==revision_raw
             and nd.record(a.artifact)["sha256"]==ARTIFACT_SHA,
             "different explicit new hand revision or retained compiler/prior artifact")
        for key,(path,snapshot) in records.items():
            need(manual.generated_snapshot(path)==snapshot and nd.census(path)==full[key],
                 "earlier actual generated physical ownership drift")
    def generate(label,previous_label):
        check()
        target=proof/("generated-"+label)
        args=[compiler,"translate","--backend","typed-ir","--source",source,"--package",".","--tests","omit",
              "--postprocess","none","--manual-maintain","--out",target,
              "--manual-previous",records[previous_label][0]]
        if label!="promoted":args.extend(("--manual-adapters",source/c["manifestPath"]))
        if label=="candidate":args.extend(("--manual-candidate",c["id"]))
        nd.emit_json(proof/(label+"-source-before.json"),census(revision))
        nd.command(proof,label+"-translate",args,source,env,timeout=600)
        doc=checked(nd,c,target,revision,label,compiler_pin)
        docs[label]=doc
        records[label]=(target,manual.generated_snapshot(target));full[label]=nd.census(target)
        lifecycle.human_report(nd,proof,label,doc,doc["ownership"],docs[previous_label]["ownership"])
        nd.emit_json(proof/(label+"-independent-receipt.json"),doc)
        nd.emit_json(proof/(label+"-generated-snapshot.json"),records[label][1])
        nd.emit_json(proof/(label+"-source-after.json"),nd.census(source));check()
        need(stable(doc["declaration"])==stable(prior["declaration"]),
             "actual selected original body contract changed")
    _PHASE="explicitly_revised_hand_implementation_and_generated_candidate"
    generate("manualEdit","prior")
    need(docs["manualEdit"]["declaration"]["rust_sha256"]==revision_pin["revised_hand_sha256"]
         and prior["declaration"]["rust_sha256"]==sha(pre[c["manualPath"]])
         and all(nd.raw(records["manualEdit"][0]/v)==nd.raw(previous/prior["counterparts"][k])
                 for k,v in docs["manualEdit"]["counterparts"].items()),
         "explicit hand edit changed generated original Go counterparts")
    generate("candidate","manualEdit")
    def detach():
        for name in ("consumer","modcache","gocache"):
            (proof/name).rename(proof/("detached-"+name))
            need(not os.path.lexists(proof/name),"Go input path remains")
        check(proof/"detached-consumer")
    def restore_paths():
        for name in ("consumer","modcache","gocache"):
            (proof/("detached-"+name)).rename(proof/name)
        check()
    _PHASE="corrected_hand_and_candidate_debug_release_before_explicit_promotion"
    detach()
    tools=lifecycle.tool_environment(nd,proof)
    outcomes={}
    for label in ("manualEdit","candidate"):
        outcomes[label]=lifecycle.qualify_rust(nd,author,manual,proof,label,*records[label],docs[label],native,tools)
        check(proof/"detached-consumer")
    restore_paths()
    _PHASE="explicit_not_automatic_promotion_after_actual_candidate_parity"
    generate("promoted","manualEdit")
    need(nd.effective(proof,"go-env-after",go,source,env)==profile,
         "different actual effective ordinary Go profile")
    detach()
    outcomes["promoted"]=lifecycle.qualify_rust(nd,author,manual,proof,"promoted",*records["promoted"],
                                                docs["promoted"],native,tools)
    check(proof/"detached-consumer")
    need(nd.raw(proof/"retained-native-oracle/native.bin",OLD_NATIVE_EXE_BYTES,OLD_NATIVE_EXE_SHA)
         and all(not os.path.lexists(proof/name) for name in ("consumer","modcache","gocache")),
         "different retained oracle or detached Go paths")
    nd.emit_json(proof/"RESULT.json",{"schema":"rusty-gopher-independent-v1-explicit-hand-revision-positive/v1",
       "status":"PASS","historical_original_pair_status":"FAILED","historical_failed_proof_sha256":H_PROOF,
       "historical_artifact_sha256":ARTIFACT_SHA,"revision_sha256":REVISION_SHA,
       "case_index":1,"original_frozen_hand_sha256":revision_pin["original_hand_sha256"],
       "explicit_revised_hand_sha256":revision_pin["revised_hand_sha256"],
       "same_original_checked_go_contract":True,"unchanged_prior_active_generated":True,
       "old_native_oracle_sha256":OLD_NATIVE_SHA,"native_reexecution":False,"new_native_oracles":0,
       "actual_new_rust_runs":6,"candidate_qualified_before_promotion":True,
       "compiler":compiler_pin,"go":go_pin,"go_on_rust_path":False,"source_at_translation_path":False,
       "rust":outcomes})

if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,RuntimeError,TypeError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        result={"schema":"rusty-gopher-independent-v1-explicit-hand-revision/stop-v1",
                "phase":_PHASE,"reason":str(exc),"native_reexecution":False,
                "historical_original_pair_status":"FAILED"}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as f:
                json.dump(result,f,sort_keys=True,indent=2);f.write("\n")
        print(json.dumps(result,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
