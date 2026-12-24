#!/usr/bin/env python3
"""Independent bounded whole-program, unchanged-package and original-root replay for typed IR v7."""

import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import runpy
import shutil
import stat
import tempfile
import time

HELPER_SHA = "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6"
NATIVE = {
    "GOTOOLCHAIN":"local", "GOWORK":"off", "GOENV":"off", "GOFLAGS":"",
    "GOPROXY":"off", "GOSUMDB":"off", "GOOS":"linux", "GOARCH":"amd64",
    "GOAMD64":"v1", "CGO_ENABLED":"0", "GOEXPERIMENT":"", "GOMAXPROCS":"2",
    "GOTELEMETRY":"off", "LC_ALL":"C",
}
LIMIT = 2 << 20
FIRST = {"V7-original-complete-root-package", "V7-original-production-with-independent-api-command", "V7-independent-authored-multipackage"}
HEAP = "go1.26.3-linux-amd64-v1-heap"
HEAP_ORACLE = "-gcflags=all=-d=variablemakethreshold=0"
ROOT = re.compile(r"v7-[0-9]{2}\Z")

AUTHOR_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def git_oid(kind, raw):
    return hashlib.sha1(("%s %d\x00" % (kind, len(raw))).encode("ascii")+raw).hexdigest()

def stock_tree_lookup(witness, pin):
    # The pin is independent of the run capsule and of the witness.
    # The complete canonical Git objects prove presence *and* absence.
    nodes=witness["nodes"]
    assert 0<len(nodes)<=16 and pin["tree"] in nodes
    fixed={}
    for oid, rows in nodes.items():
        assert re.fullmatch("[0-9a-f]{40}", oid)
        assert isinstance(rows,list) and len(rows)<=2048
        items={}
        for mode, name, target in rows:
            assert mode in ("100644","100755","120000","40000","160000")
            assert isinstance(name,str) and name not in ("",".","..") and "/" not in name and "\x00" not in name
            assert re.fullmatch("[0-9a-f]{40}", target) and name not in items
            items[name]=(mode,target)
        suffix=lambda row: row[1].encode("utf-8")+(b"/" if row[0]=="40000" else b"")
        raw=b"".join((mode+" "+name+"\x00").encode("utf-8")+bytes.fromhex(target)
                     for mode,name,target in sorted(rows,key=suffix))
        assert git_oid("tree",raw)==oid, "Go Git tree object digest does not match the pinned index"
        fixed[oid]=items

    def lookup(path):
        parts=rel(path).parts
        at=pin["tree"]
        for i,piece in enumerate(parts):
            node=fixed.get(at)
            assert node is not None, "upstream tree proof omits an ancestor"
            found=node.get(piece)
            if found is None:
                return None
            mode, target=found
            if i+1==len(parts):
                return mode,target
            assert mode=="40000", "source ancestor not a tree"
            at=target
        raise AssertionError("upstream source path has no components")
    return lookup, fixed

def rel(name):
    p = PurePosixPath(name)
    assert not p.is_absolute() and p.parts and all(x not in (".","..") for x in p.parts)
    assert p.as_posix()==name
    return Path(*p.parts)

def write(path, raw):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as f:
        assert f.write(raw)==len(raw)

def snapshot(root):
    out={}
    for p in sorted(root.rglob("*")):
        st=p.lstat()
        if stat.S_ISDIR(st.st_mode):
            continue
        assert stat.S_ISREG(st.st_mode) and st.st_size <= LIMIT
        want=p.relative_to(root).as_posix()
        assert want!= "target"
        out[want]=digest(p.read_bytes())
    assert out and len(out) <= 1000
    return out

def make_inputs(work, case):
    root=work/"source"
    root.mkdir()
    assert ROOT.fullmatch(case["id"])
    assert case["files"] and len(case["files"]) <= 24
    for path, text in case["files"].items():
        assert path in ("go.mod","go.sum","LICENSE","NOTICE","PATENTS") or path.endswith(".go")
        write(root/rel(path), text.encode("utf-8"))
    return root


def verify_original(case, anchors):
    # Complete pinned Git objects prove source ownership; no source-name
    # renderer or admission logic. The source scope is data.
    assert case["group"] in FIRST and case["profile"] is None
    selected=case["original_files"]
    authored=case["authored_files"]
    assert not (set(selected)&set(authored))
    assert set(case["files"])==set(selected)|set(authored)
    for path,pin in authored.items():
        raw=case["files"][path].encode("utf-8")
        assert (git_oid("blob",raw),digest(raw),len(raw))==(pin["git"],pin["sha256"],pin["bytes"])
        rel(path)
    key=case["source_pin"]
    if key is None:
        assert case["group"]=="V7-independent-authored-multipackage" and case["mode"]=="command"
        assert not selected and authored and not case["test_roots"]
        return None
    assert key in anchors and key==case["id"]
    anchor,lookup,fixed=anchors[key]
    assert case["group"] in ("V7-original-complete-root-package","V7-original-production-with-independent-api-command")
    is_test=case["group"]=="V7-original-complete-root-package"
    assert case["mode"]==("test" if is_test else "command")
    directories=anchor["complete_directories"]
    assert directories and len(directories)==len(set(directories)) and "" in directories
    actual=set()
    for directory in directories:
        if directory:
            located=lookup(directory)
            assert located is not None and located[0]=="40000" and located[1] in fixed
            entries=fixed[located[1]]
        else:
            entries=fixed[anchor["tree"]]
        prefix=directory+"/" if directory else ""
        for name,(mode,_) in entries.items():
            # This ordinary cohort uses complete pure-Go selected
            # directories; no platform assembly, cgo or build assets.
            if name.endswith((".s",".S",".c",".cc",".cpp",".h",".syso")):
                raise AssertionError("original selected directory contains non-Go code")
            chosen=name.endswith(".go") and (is_test or not name.endswith("_test.go"))
            chosen=chosen or (not directory and name in ("go.mod","go.sum","LICENSE","NOTICE","PATENTS"))
            if chosen:
                assert mode=="100644"
                actual.add(prefix+name)
    assert actual==set(selected)==set(anchor["files"])
    for path,upstream in selected.items():
        assert path==upstream and lookup(upstream)==("100644",anchor["files"][upstream]["git"])
        pin=anchor["files"][upstream]
        raw=case["files"][path].encode("utf-8")
        assert (git_oid("blob",raw),digest(raw),len(raw))==(pin["git"],pin["sha256"],pin["bytes"])
    assert "LICENSE" in selected
    if is_test:
        assert case["test_roots"] and len(case["test_roots"])==len(set(case["test_roots"]))
        if "go.mod" in selected:
            assert not authored
        else:
            assert set(authored)=={"go.mod"} and lookup("go.mod") is None
    else:
        assert not case["test_roots"] and "go.mod" in selected
        assert case["package"].startswith("./")
        command_dir=case["package"].removeprefix("./")+"/"
        assert authored and all(path.startswith(command_dir) and path.endswith(".go") and lookup(path) is None for path in authored)
    return None

def selected_go_files(raw, source, selector, before, mode, author):
    selected=source if selector=="." else source/rel(selector.removeprefix("./"))
    assert selected.is_dir() and selected.resolve(strict=True)==selected
    native_meta=author["native_test_package"](raw, selected, source) if mode=="test" else None
    package=native_meta["package"] if native_meta is not None else None
    decoded=raw.decode("utf-8","strict")
    at,decoder=0,json.JSONDecoder()
    files,packages={},set()
    root=False
    while True:
        while at<len(decoded) and decoded[at].isspace():at+=1
        if at==len(decoded):break
        item,at=decoder.raw_decode(decoded,at)
        if item.get("Standard") and item.get("Goroot"):continue
        ident=item["ImportPath"]
        if mode=="test" and ident==package+".test":continue
        if item.get("ForTest"):
            assert mode=="test" and item["ForTest"]==package
            suffix=" ["+package+".test]"
            assert ident.endswith(suffix)
            ident=ident[:-len(suffix)]
        metadata=item["Module"]
        assert metadata.get("Main") is True and Path(metadata["Dir"]).resolve(strict=True)==source
        directory=Path(item["Dir"])
        assert directory.is_relative_to(source) and directory.resolve(strict=True)==directory
        assert not item.get("CgoFiles")
        if mode=="command" and not item.get("DepOnly",False):
            assert not root and directory==selected and item["Name"]=="main"
            root=True
        if mode=="test" and ident==package and directory==selected:root=True
        for n in item["GoFiles"]:
            p=directory/rel(n)
            assert p.suffix==".go" and p.resolve(strict=True)==p and p.is_file()
            name=p.relative_to(source).as_posix()
            assert name in before and digest(p.read_bytes())==before[name]
            role="test" if native_meta and name in native_meta["files"] else "production"
            if role=="test":assert native_meta["files"][name]["package"]==ident
            entry=(ident,role)
            if name in files:assert files[name]==entry
            files[name]=entry
            packages.add(ident)
    assert root and files
    if native_meta:
        assert {k for k,v in files.items() if v[1]=="test"}==set(native_meta["files"])
    return files,packages,native_meta

def select_binary(stdout, target):
    artifacts=[]
    for line in stdout.splitlines():
        j=json.loads(line)
        if j.get("reason")=="compiler-artifact" and j.get("target",{}).get("kind")==["bin"] and j.get("executable"):
            artifacts.append(Path(j["executable"]))
    [binary]=artifacts
    assert binary.is_absolute() and binary.parent.is_relative_to(target)
    st=binary.lstat()
    assert stat.S_ISREG(st.st_mode) and os.access(binary,os.X_OK)
    return binary

def structured_unsupported(exit_status, records):
    if exit_status!=2 or len(records)!=1:
        return False
    record=records[0]
    return (set(record)=={"code","path","line","column","detail"}
            and record["code"]=="typed-ir-unsupported"
            and isinstance(record["path"],str)
            and type(record["line"]) is int and record["line"]>=0
            and type(record["column"]) is int and record["column"]>=0
            and isinstance(record["detail"],str) and bool(record["detail"].strip()))


def case_scope(opt, case, sessions, tools, native, clean, run_clean, anchors, author, r):
    assert case["group"] in FIRST and case["mode"] in ("command","test")
    expected_original=verify_original(case,anchors)
    evidence=opt.evidence/case["id"]
    evidence.mkdir()
    if case["source_pin"] is not None:
        anchor=anchors[case["source_pin"]][0]
        r["original_anchor"]={k:anchor[k] for k in ("repo","commit","tree")}
        r["original_files"]=case["original_files"]
    with tempfile.TemporaryDirectory(prefix="rg-v7-ordinary-") as temp:
        work=Path(temp).resolve()
        source=make_inputs(work,case)
        original=snapshot(source)
        write(evidence/"input-source-snapshot.json",(json.dumps(original,sort_keys=True,indent=2)+"\n").encode())
        def run(label,args,cwd,env,limit=LIMIT,timeout=60):
            return sessions.command(label,args,cwd,env,evidence,limit=limit,timeout=timeout)
        selector=case["package"]
        profile=case["profile"]
        assert profile in (None,HEAP)
        flags=[HEAP_ORACLE] if profile==HEAP else []
        r["profile"]=profile
        is_test=case["mode"]=="test"
        args=[tools["go"],"list","-deps","-json","-mod=readonly"]
        if is_test:args+=["-test"]
        code,listing,_=run("go-selected",args+[selector],source,native,timeout=60)
        if code:
            r["phase"]="native-selection-failed"
            return
        paths,packages,meta=selected_go_files(listing,source,selector,original,case["mode"],author)
        r["actual_go_selected_sources"]={k:{"package":v[0],"role":v[1]} for k,v in sorted(paths.items())}
        r["actual_go_packages"]=sorted(packages)
        if is_test:
            native_code,native_out,native_err=run("native-test",
                [tools["go"],"test","-json","-mod=readonly","-count=1","-parallel=1","-run","^Test",*flags,selector],
                source,native,timeout=90)
            r["native"]={"exit":native_code,"stdout":digest(native_out),"stderr":digest(native_err)}
            if native_code:
                r["phase"]="native-test-failed"
                return
            native_events=author["native_test_events"](native_out,meta["package"])
            assert native_events["roots"]==case["test_roots"]
            assert all(status=="pass" for _,status in native_events["completions"])
            r["native"]["events"]=native_events
            r["native"]["package"]=meta
        else:
            executable=work/"native"
            rc,_,_=run("native-build",[tools["go"],"build","-trimpath","-buildvcs=false","-mod=readonly",*flags,"-o",executable,selector],source,native,timeout=90)
            if rc:
                r["native"]="build-failed"
                r["phase"]="native-build-failed"
                return
            native_code,native_out,native_err=run("native-run",[executable],source,native,timeout=8)
            r["native"]={"exit":native_code,"stdout":digest(native_out),"stderr":digest(native_err)}
            if expected_original is not None:
                r["original_oracle_match"]=(native_code,native_out,native_err)==expected_original
                if not r["original_oracle_match"]:
                    r["phase"]="native-original-oracle-mismatch"
                    return
            if native_code:
                r["phase"]="native-process-failed"
                return

        out=work/"crate"
        def tr(dst,label):
            extra=["--append-profile",profile] if profile else []
            return run(label,[opt.compiler,"translate","--backend","typed-ir","--source",source,"--package",selector,
                        "--out",dst,"--tests","unit" if is_test else "omit","--postprocess","none",*extra],source,native,timeout=90)
        def checked_refusal(exit_code,diagnostics):
            return (exit_code==2 and len(diagnostics)==1 and set(diagnostics[0])=={"code","path","line","column","detail"}
                    and isinstance(diagnostics[0]["code"],str) and diagnostics[0]["code"].startswith("typed-ir")
                    and isinstance(diagnostics[0]["path"],str) and isinstance(diagnostics[0]["detail"],str)
                    and bool(diagnostics[0]["detail"].strip()) and type(diagnostics[0]["line"]) is int
                    and type(diagnostics[0]["column"]) is int and diagnostics[0]["line"]>=0 and diagnostics[0]["column"]>=0)
        rc,_,err=tr(out,"translate")
        if rc:
            assert snapshot(source)==original and not out.exists()
            diagnostics=[]
            for line in err.splitlines():
                try:
                    d=json.loads(line)
                    if isinstance(d,dict):diagnostics.append(d)
                except (ValueError,UnicodeError):
                    pass
            r["phase"]="structured-unsupported" if structured_unsupported(rc,diagnostics) else (
                "structured-compiler-refusal" if checked_refusal(rc,diagnostics) else "translation-failed")
            r["translation"]={"exit":rc,"structured":diagnostics,"stderr":digest(err)}
            return
        frozen=snapshot(out)
        repeat=work/"repeat"
        rc,_,_=tr(repeat,"translate-repeat")
        assert snapshot(source)==original and rc==0 and snapshot(repeat)==frozen
        shutil.rmtree(repeat)
        m=json.loads((out/"go2rust-manifest.json").read_bytes())
        proof=json.loads((out/"go2rust-typed-ir.json").read_bytes())
        assert m["schema"]=="go2rust-manifest/v1" and m["backend"]=="typed-ir"
        assert proof["schema"]=="go2rust-typed-ir/v1" and proof["backend"]=="typed-ir" and proof["legacy_fallback"] is False
        assert all(type(proof[k]) is int and proof[k]>=1 for k in ("packages","files","functions","blocks"))
        assert type(proof["operations"]) is int and proof["operations"]>=0
        rows={x["go"]:x for x in m["files"]}
        assert len(rows)==len(m["files"])==proof["files"] and set(rows)==set(paths)
        assert proof["packages"]==len(packages)
        assert not m.get("not_selected")
        mapped=set()
        for name in sorted(rows):
            item=rows[name]
            rust=rel(item["rust"]).as_posix()
            assert (item["package"],item["role"])==paths[name]
            assert item["sha256"]==original[name] and rust=="src/go/"+name.removesuffix(".go")+".rs" and rust in frozen and rust not in mapped
            mapped.add(rust)
        if profile:
            hp=json.loads((out/"go2rust-append-profile.json").read_bytes())
            assert hp["profile"]==profile and hp["oracle_go_flag"]==flags[0]
        else:assert not (out/"go2rust-append-profile.json").exists()
        assert not m.get("admission_counts",{}).get("root_site",0)
        r["translation"]={"status":"typed-ir","manifest":frozen["go2rust-manifest.json"],"backend_receipt":proof,
                         "map":{name:rows[name] for name in sorted(rows)},"deterministic":True}
        if is_test:
            tests=json.loads((out/"go2rust-testing-profile.json").read_bytes())
            assert tests["schema"]=="go2rust-testing-profile/v1" and tests["go_version"]==tests["translator_go_version"]=="go1.26.3"
            code,raw,_=run("testing-go-root",[tools["go"],"env","GOROOT"],source,native)
            assert code==0
            goroot=Path(raw.decode().strip()).resolve(strict=True)
            pins=tests["stock_sources"]
            assert len(pins)==3 and {x["Path"] for x in pins}=={"testing/match.go","testing/testing.go","strconv/quote.go"}
            assert all(digest((goroot/"src"/x["Path"]).read_bytes())==x["Digest"] for x in pins)
            rootrows=author["exact_test_roots"]((out/"go2rust-original-test-roots.json").read_bytes(),m["files"],
                     proof["original_test_roots"],native_events,meta)
            harness=author["original_test_harness"](out)
            r["translation"]["test_roots"]=rootrows
        else:
            assert proof["original_test_roots"]==0
        generated=evidence/"generated"
        for path,pin in frozen.items():
            actual=(out/rel(path)).read_bytes()
            assert digest(actual)==pin
            write(generated/rel(path),actual)
        assert snapshot(generated)==frozen
        write(evidence/"source-map.json",(json.dumps({"source_root":str(source),"rust_root":str(out),
                   "input_hashes":original,"generated_hashes":frozen},sort_keys=True,indent=2)+"\n").encode())
        assert snapshot(source)==original
        shutil.rmtree(source)
        assert not source.exists() and all(shutil.which("go",path=e["PATH"]) is None for e in (clean,run_clean))
        for mode in ("debug","release"):
            row={"phase":"build"}
            r[mode]=row
            try:
                target=work/("build-"+mode)
                env=dict(clean,CARGO_TARGET_DIR=str(target))
                args=[tools["cargo"],"test","--no-run","--test","original_go","--offline","--locked","--message-format=json"] if is_test else [
                     tools["cargo"],"build","--offline","--locked","--message-format=json"]
                if mode=="release":args+=["--release"]
                rc,cout,_=run("rust-"+mode+"-build",args,out,env,timeout=95)
                row["build_exit"]=rc
                if rc:continue
                exe=author["test_executable"](cout,target,mode,harness) if is_test else select_binary(cout,target)
                dep=exe.with_suffix(".d")
                raw=dep.read_bytes()
                linked=author["direct_rustc_test_sources"](raw,dep,exe,out) if is_test else author["bound_dependency_sources"](raw,dep,exe,out)
                if is_test:
                    assert {harness,out/"src/go_testing.rs",out/"src/go_test_report.rs",out/"src/go_exit.rs"}<=linked
                refs={p.relative_to(out).as_posix():digest(p.read_bytes()) for p in linked}
                assert mapped<=set(refs) and all(frozen.get(p)==v for p,v in refs.items()) and snapshot(out)==frozen
                write(evidence/("rust-"+mode+"-sources.d"),raw)
                row.update(phase="run",binary=str(exe),binary_sha256=digest(exe.read_bytes()),linked=refs)
                run_env=run_clean
                if is_test:
                    report=evidence/("rust-"+mode+"-original-tests.json")
                    run_env=dict(run_clean,GO2RUST_TEST_RECEIPT=str(report))
                rc,stdout,stderr=run("rust-"+mode+"-run",[exe],out,run_env,timeout=8)
                row.update(exit=rc,stdout=digest(stdout),stderr=digest(stderr))
                if is_test:
                    observed=author["rust_test_events"](report,rootrows)
                    row["events"]=observed
                    row["parity"]=rc==native_code and observed==native_events
                else:
                    row["parity"]=(rc,stdout,stderr)==(native_code,native_out,native_err)
                row["phase"]="complete"
            except (AssertionError,OSError,RuntimeError,ValueError,TypeError,KeyError,IndexError) as ex:
                row["fault"]=str(ex) or type(ex).__name__
        r["phase"]="native-runtime-parity" if all(isinstance(r[x],dict) and r[x].get("parity") for x in ("debug","release")) else "regression-or-mismatch"

def qualify(opt,sessions):
    opt.evidence.mkdir()
    payload=opt.capsule.read_bytes()
    assert len(payload)<=196608 and digest(payload)==opt.capsule_sha256
    assert digest(opt.compiler.read_bytes())==opt.compiler_sha256
    data=json.loads(payload)
    assert data["schema"]=="rg-independent-v7-frozen/v1" and data["issue"]==802
    pins=data["source_owners"]
    assert isinstance(pins,dict) and len(pins)==6
    proof=opt.upstream.read_bytes()
    assert len(proof)<=131072 and digest(proof)==opt.upstream_sha256
    upstream=json.loads(proof)
    assert upstream["schema"]=="rg-independent-v7-upstream-trees/v1" and set(upstream["anchors"])==set(pins)
    anchors={}
    for name,pin in pins.items():
        assert set(pin)=={"repo","commit","tree"} and re.fullmatch("[0-9a-f]{40}",pin["commit"]) and re.fullmatch("[0-9a-f]{40}",pin["tree"])
        anchor=upstream["anchors"][name]
        assert all(anchor[key]==value for key,value in pin.items())
        lookup,fixed=stock_tree_lookup(anchor,pin)
        anchors[name]=(anchor,lookup,fixed)
    write(opt.evidence/"original-upstream-tree-proof.json",proof)
    assert digest(opt.author_verifier.read_bytes())==AUTHOR_SHA
    # Only pure metadata, dep-info and report validators are reused from
    # the exact reviewed author verifier; this driver owns all execution,
    # process custody, independent source selection, and outcome decisions.
    author=runpy.run_path(str(opt.author_verifier))
    cases=data["cases"]
    assert len(cases)==7 and len({c["id"] for c in cases})==len(cases)
    assert [c["group"] for c in cases]==["V7-original-complete-root-package"]*3+["V7-original-production-with-independent-api-command"]*3+["V7-independent-authored-multipackage"]
    assert sum(len(c["test_roots"]) for c in cases)==9 and all(c["profile"] is None for c in cases)
    for case in cases:verify_original(case,anchors)
    rows=[]
    with tempfile.TemporaryDirectory(prefix="rg-generic-verify-") as stage:
        p=Path(stage).resolve()
        for n in ("tools","empty","home","tmp","cargo","gocache","gomodcache"):
            (p/n).mkdir()
        tools={n:Path(shutil.which(n)).resolve(strict=True) for n in ("go","as","ld","cc","gcc","ar")}
        sysroot=opt.rust_bin.resolve(strict=True)
        native={"PATH":os.environ["PATH"],"HOME":str(p/"home"),"TMPDIR":str(p/"tmp"),
                "GOCACHE":str(p/"gocache"),"GOMODCACHE":str(p/"gomodcache"),**NATIVE}
        def raw(label, args):
            rc,out,_=sessions.command(label,args,p,native,opt.evidence,limit=65536,timeout=12)
            assert rc==0
            return out.decode().strip()
        for name in ("rustc","cargo","rustdoc"):
            tools[name]=(sysroot/name).resolve(strict=True)
            assert tools[name].parent==sysroot and os.access(tools[name],os.X_OK)
        assert raw("go-version",[tools["go"],"version"])=="go version go1.26.3 linux/amd64"
        for name in ("rustc","cargo"):
            assert raw(name+"-version",[tools[name],"--version"]).split()[1]=="1.93.1"
        for name in ("as","ld","cc","gcc","ar","rustc","cargo","rustdoc"):
            (p/"tools"/name).symlink_to(tools[name])
        clean={"PATH":str(p/"tools"),"HOME":str(p/"home"),"TMPDIR":str(p/"tmp"),"CARGO_HOME":str(p/"cargo"),
               "RUSTC":str(tools["rustc"]),"RUSTDOC":str(tools["rustdoc"]),
               "CARGO_NET_OFFLINE":"true","CARGO_BUILD_JOBS":"1","CARGO_INCREMENTAL":"0","LC_ALL":"C"}
        run_clean=dict(clean,PATH=str(p/"empty"))
        assert all(shutil.which("go",path=e["PATH"]) is None for e in (clean,run_clean))

        for case in cases:
            r={"id":case["id"],"claim_group":case["group"],"families":case["features"],"mode":case["mode"],
               "native":"not-run","translation":"not-run","debug":"not-run","release":"not-run"}
            if sessions.interrupted or time.monotonic()>=sessions.deadline:
                r["phase"]="not-run-replay-deadline"
                rows.append(r)
                continue
            try:
                case_scope(opt,case,sessions,tools,native,clean,run_clean,anchors,author,r)
            except TimeoutError as ex:
                receipts=list((opt.evidence/case["id"]).glob("*.receipt.json"))
                r["phase"]="incomplete-replay-deadline" if receipts else "not-run-replay-deadline"
                r["fault"]=str(ex) or type(ex).__name__
            except (AssertionError,OSError,RuntimeError,ValueError,TypeError,KeyError,IndexError) as ex:
                r["phase"]="regression-or-mismatch"
                r["fault"]=str(ex) or type(ex).__name__
            if r.get("phase")!="native-runtime-parity":
                receipts=list((opt.evidence/case["id"]).glob("*.receipt.json"))
                if any(json.loads(p.read_bytes()).get("exit_status")==124 for p in receipts):
                    r["phase"]="incomplete-replay-timeout-or-exit124"
            rows.append(r)
    assert len({row["id"] for row in rows})==len(cases)
    assert digest(opt.compiler.read_bytes())==opt.compiler_sha256
    phases={}
    for row in rows:
        group=row["claim_group"]
        phase=row.get("phase","not-run")
        counts=phases.setdefault(group,{})
        counts[phase]=counts.get(phase,0)+1
    missing=[row["id"] for row in rows if row.get("phase")!="native-runtime-parity"]
    write(opt.evidence/"status.json",(json.dumps({
        "schema":"rg-independent-v7-holdout-verdict/v1","capsule_sha256":opt.capsule_sha256,
        "upstream_sha256":opt.upstream_sha256,"original_anchors":pins,
        "compiler_sha256":opt.compiler_sha256,"source_selection_parent":data["source_selection_parent"],
        "phase":"complete","missing_independent_runtime_parity":missing,"counts_by_group_and_phase":phases,
        "cases":rows
    },sort_keys=True,indent=2)+"\n").encode())
    if missing:
        raise SystemExit("frozen independent runtime parity incomplete: "+",".join(missing))

def main():
    if not __debug__:raise SystemExit("refusing Python assert optimization in qualification")
    p=argparse.ArgumentParser()
    for name in ("compiler","capsule","upstream","author-verifier","evidence","cleanup-marker","proof-helper","rust-bin"):
        p.add_argument("--"+name,type=Path,required=True)
    for name in ("compiler","capsule","upstream"):
        p.add_argument("--"+name+"-sha256",required=True)
    opt=p.parse_args()
    for name in ("compiler","capsule","upstream","author_verifier"):
        setattr(opt,name,getattr(opt,name).resolve(strict=True))
    assert not opt.evidence.exists() and not opt.cleanup_marker.exists() and opt.evidence.is_absolute()
    assert opt.rust_bin.is_absolute()
    assert digest(opt.proof_helper.read_bytes())==HELPER_SHA
    helpers=runpy.run_path(str(opt.proof_helper))
    helpers["replay_with_custody"](opt,qualify)

if __name__=="__main__":
    main()
