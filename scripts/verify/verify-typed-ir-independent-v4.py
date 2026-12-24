#!/usr/bin/env python3
"""Independent, bounded authored and stock native/Rust replay for typed-IR semantics."""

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

HELPER_SHA = "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6"
NATIVE = {
    "GOTOOLCHAIN":"local", "GOWORK":"off", "GOENV":"off", "GOFLAGS":"",
    "GOPROXY":"off", "GOSUMDB":"off", "GOOS":"linux", "GOARCH":"amd64",
    "GOAMD64":"v1", "CGO_ENABLED":"0", "GOEXPERIMENT":"", "GOMAXPROCS":"2",
    "GOTELEMETRY":"off", "LC_ALL":"C",
}
LIMIT = 2 << 20
FIRST = {"V4-authored", "V4-multipackage", "V4-original"}
REQUIRED = FIRST
HEAP = "go1.26.3-linux-amd64-v1-heap"
HEAP_ORACLE = "-gcflags=all=-d=variablemakethreshold=0"
ROOT = re.compile(r"rg-[0-9]{2}\Z")
STOCK_PIN = {
    "repository": "golang/go",
    "commit": "2dc996f71b0ebafb77e64433e58333e049488a3c",
    "tree": "aa39b939def054e746fd52fb5483aadf462c29fd",
    "go": "go1.26.3",
    "target": "linux/amd64",
}

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def git_oid(kind, raw):
    return hashlib.sha1(("%s %d\x00" % (kind, len(raw))).encode("ascii")+raw).hexdigest()

def stock_tree_lookup(witness):
    # The pin is independent of the run capsule and of the witness.
    # The complete canonical Git objects prove presence *and* absence.
    assert witness["schema"]=="rg-stock-git-tree-inclusion-v1"
    assert witness["pin"]==STOCK_PIN
    nodes=witness["nodes"]
    assert 0<len(nodes)<=16 and STOCK_PIN["tree"] in nodes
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
        at=STOCK_PIN["tree"]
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
    return lookup

def verified_original(case, upstream):
    source_path, source_git, source_sha = case["original_source"]
    leaf = rel(source_path).name
    assert set(case["files"])=={"go.mod", leaf}
    raw = case["files"][leaf].encode("utf-8")
    assert upstream(source_path)==("100644",source_git), "source is not the pinned Go tree member"
    assert raw.startswith(b"// run\n") and git_oid("blob",raw)==source_git and digest(raw)==source_sha
    assert case["expected_stdout"]=="" and case["expected_exit"]==0
    output = case["expected_stderr"].encode("utf-8")
    sibling=PurePosixPath(source_path).with_suffix(".out").as_posix()
    if case["original_out"] is None:
        assert output==b"" and upstream(sibling) is None, "pinned Go tree has a stock .out file"
    else:
        out_path, out_git, out_sha = case["original_out"]
        assert out_path==sibling
        assert upstream(out_path)==("100644",out_git), "output is not the pinned Go tree member"
        assert git_oid("blob",output)==out_git and digest(output)==out_sha
    return case["expected_exit"], case["expected_stdout"].encode("utf-8"), output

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
        assert path=="go.mod" or path.endswith(".go")
        write(root/rel(path), text.encode("utf-8"))
    return root

def selected_go_files(raw, source, selector, before):
    # Pin the independent Go tool's complete actual selected local package set,
    # not merely the Go counterpart names reported by the translator itself.
    selected = source
    if selector != ".":
        assert selector.startswith("./")
        selected = source / rel(selector[2:])
    assert selected.is_dir() and selected.resolve(strict=True) == selected
    decoded = raw.decode("utf-8", "strict")
    at, decoder = 0, json.JSONDecoder()
    paths, packages = set(), set()
    roots = 0
    while True:
        while at < len(decoded) and decoded[at].isspace():
            at += 1
        if at == len(decoded):
            break
        item, at = decoder.raw_decode(decoded, at)
        if item.get("Standard") and item.get("Goroot"):
            continue
        identity = item["ImportPath"]
        assert isinstance(identity, str) and identity and identity not in packages
        packages.add(identity)
        metadata = item["Module"]
        assert metadata.get("Main") is True and Path(metadata["Dir"]).resolve(strict=True) == source
        directory = Path(item["Dir"])
        assert directory.is_relative_to(source) and directory.resolve(strict=True) == directory
        assert not item.get("CgoFiles"), "unexpected foreign source files in ordinary replay"
        if not item.get("DepOnly", False):
            assert directory == selected and item["Name"] == "main"
            roots += 1
        for n in item["GoFiles"]:
            actual = directory / rel(n)
            assert actual.suffix == ".go" and actual.resolve(strict=True) == actual and actual.is_file()
            relative = actual.relative_to(source).as_posix()
            assert relative in before and relative not in paths and digest(actual.read_bytes()) == before[relative]
            paths.add(relative)
    assert roots == 1 and paths
    return paths, packages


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

def linked_files(binary, crate, frozen, mapped):
    dep=binary.with_suffix(".d")
    raw=dep.read_bytes()
    first=raw.decode("utf-8").replace("\\\n","").splitlines()[0]
    before, sep, after=first.partition(":")
    assert sep and Path(before)==binary
    assert after and "\\" not in after, "no escaped Make-path syntax in this bounded workspace"
    linked=set()
    for word in after.split():
        p=Path(os.path.normpath(str(crate/word)))
        assert p.is_relative_to(crate) and p.suffix==".rs"
        assert p.resolve(strict=True)==p
        rp=p.relative_to(crate).as_posix()
        assert rp in frozen and digest(p.read_bytes())==frozen[rp]
        linked.add(rp)
    assert mapped <= linked
    return raw, {k:frozen[k] for k in sorted(linked)}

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

def case_scope(opt, case, sessions, tools, native, clean, run_clean, upstream):
    assert case["group"] in FIRST, "later semantic cohorts use their own approved normal gate"
    expected_original = verified_original(case,upstream) if case["group"]=="V4-original" else None
    evidence=opt.evidence/case["id"]
    evidence.mkdir()
    r={"id":case["id"],"claim_group":case["group"],"families":case["features"],
       "native":"not-run", "translation":"not-run", "debug":"not-run","release":"not-run"}
    if expected_original is not None:
        r["original_source"]=case["original_source"]
        r["original_out"]=case["original_out"]
    with tempfile.TemporaryDirectory(prefix="rg-general-ir-") as t:
        w=Path(t).resolve()
        source=make_inputs(w,case)
        original=snapshot(source)
        def run(label,args,cwd,env,limit=LIMIT,timeout=60):
            return sessions.command(label,args,cwd,env,evidence,limit=limit,timeout=timeout)
        selector=case.get("package",".")
        assert type(selector) is str
        profile=case["profile"]
        assert profile in (None,HEAP)
        flags=[HEAP_ORACLE] if profile==HEAP else []
        r["profile"]=profile
        list_status, listing, _ = run("go-selected",[tools["go"],"list","-deps","-json","-mod=readonly",selector],source,native,timeout=60)
        if list_status:
            r["phase"]="native-selection-failed"
            return r
        selected_paths,selected_packages=selected_go_files(listing,source,selector,original)
        r["actual_go_selected_sources"]=sorted(selected_paths)
        r["actual_go_packages"]=sorted(selected_packages)
        native_bin=w/"native"
        rc,_,_=run("native-build",[tools["go"],"build","-trimpath","-buildvcs=false","-mod=readonly",*flags,"-o",native_bin,selector],source,native,timeout=90)
        if rc:
            r["native"]="build-failed"
            r["phase"]="native-build-failed"
            return r
        native_code,native_out,native_err=run("native-run",[native_bin],source,native,timeout=8)
        r["native"]={"exit":native_code,"stdout":digest(native_out),"stderr":digest(native_err)}
        if expected_original is not None:
            r["original_oracle_match"] = (native_code,native_out,native_err)==expected_original
            if not r["original_oracle_match"]:
                r["phase"]="native-original-oracle-mismatch"
                return r
        if native_code:
            r["phase"]="native-process-failed"
            return r
        out=w/"crate"
        def tr(dst, label):
            extra=["--append-profile",profile] if profile is not None else []
            return run(label,[opt.compiler,"translate","--backend","typed-ir","--source",source,"--package",selector,"--out",dst,"--tests","omit","--postprocess","none",*extra],source,native,timeout=90)
        rc,_,err=tr(out,"translate")
        if rc:
            assert snapshot(source)==original, "Go source changed during a refused translation"
            assert not out.exists(), "failed translation published a crate"
            diagnostics=[]
            for l in err.splitlines():
                try:
                    d=json.loads(l)
                    if isinstance(d,dict):
                        diagnostics.append(d)
                except (ValueError, UnicodeError):
                    pass
            r["phase"]="structured-unsupported" if structured_unsupported(rc,diagnostics) else "translation-failed"
            r["translation"]={"exit":rc,"structured":diagnostics,"stderr":digest(err)}
            return r
        frozen=snapshot(out)
        repeat=w/"repeat"
        rc,_,_=tr(repeat,"translate-repeat")
        assert snapshot(source)==original, "Go source changed during native or translation phase"
        assert rc==0 and snapshot(repeat)==frozen, "same source produced different Rust"
        shutil.rmtree(repeat)
        m=json.loads((out/"go2rust-manifest.json").read_bytes())
        assert m["schema"]=="go2rust-manifest/v1" and m["backend"]=="typed-ir", "not the generic route"
        proof=json.loads((out/"go2rust-typed-ir.json").read_bytes())
        assert proof["schema"]=="go2rust-typed-ir/v1" and proof["backend"]=="typed-ir"
        counts = tuple(proof[k] for k in ("functions", "blocks", "operations"))
        assert all(type(n) is int for n in counts), "noninteger typed IR count"
        assert proof["legacy_fallback"] is False and counts[0]>=1 and counts[1]>=1 and counts[2]>=0
        assert proof["files"]==len(m["files"])
        rows={x["go"]:x for x in m["files"]}
        assert len(rows)==len(m["files"])
        assert set(rows)==selected_paths
        assert {x["package"] for x in rows.values()}==selected_packages
        assert proof["packages"]==len(selected_packages)
        assert all(row["role"]=="production" for row in rows.values())
        capacity_receipt=out/"go2rust-append-profile.json"
        if profile is None:
            assert not capacity_receipt.exists()
        else:
            hp=json.loads(capacity_receipt.read_bytes())
            assert hp["profile"]==profile and hp["oracle_go_flag"]==flags[0]
        mapped=set()
        for p in sorted(rows):
            row=rows[p]
            rp=rel(row["rust"]).as_posix()
            assert row["sha256"]==digest(case["files"][p].encode("utf-8"))
            assert rp.endswith(".rs") and rp in frozen and rp not in mapped
            mapped.add(rp)
        route=m.get("admission_counts",{})
        assert not route.get("root_site",0)
        r["translation"]={"status":"typed-ir","manifest":frozen["go2rust-manifest.json"],"backend_receipt":proof,"map":{p:rows[p]["rust"] for p in sorted(rows)},"counts_if_provided":route,"deterministic":True}
        evidence_crate=evidence/"generated"
        for rp, pinned in frozen.items():
            body=(out/rel(rp)).read_bytes()
            assert digest(body)==pinned
            write(evidence_crate/rel(rp),body)
        assert snapshot(evidence_crate)==frozen
        write(evidence/"source-map.json",(json.dumps({"source_root":str(source),"rust_root":str(out),
            "input_hashes":original,"generated_hashes":frozen},sort_keys=True,indent=2)+"\n").encode())
        shutil.rmtree(source)
        assert not source.exists() and all(shutil.which("go",path=e["PATH"]) is None for e in (clean,run_clean))
        for profile in ("debug","release"):
            target=w/("build-"+profile)
            env=dict(clean,CARGO_TARGET_DIR=str(target))
            args=[tools["cargo"],"build","--offline","--message-format=json"]
            if (out/"Cargo.lock").is_file():
                args+=["--locked"]
            if profile=="release":
                args+=["--release"]
            rc,cout,_=run("rust-"+profile+"-build",args,out,env,timeout=95)
            if rc:
                r[profile]={"build_exit":rc}
                continue
            executable=select_binary(cout,target)
            dep,refs=linked_files(executable,out,frozen,mapped)
            write(evidence/("rust-"+profile+"-sources.d"),dep)
            rc,stdout,stderr=run("rust-"+profile+"-run",[executable],out,run_clean,timeout=8)
            r[profile]={"exit":rc,"stdout":digest(stdout),"stderr":digest(stderr),
                        "binary":str(executable),"binary_sha256":digest(executable.read_bytes()),"linked":refs,
                        "parity":(rc,stdout,stderr)==(native_code,native_out,native_err)}
        r["phase"]="native-runtime-parity" if all(isinstance(r[x],dict) and r[x].get("parity") for x in ("debug","release")) else "regression-or-mismatch"
        return r

def qualify(opt,sessions):
    opt.evidence.mkdir()
    payload=opt.capsule.read_bytes()
    assert len(payload)<=65536 and digest(payload)==opt.capsule_sha256
    assert digest(opt.compiler.read_bytes())==opt.compiler_sha256
    data=json.loads(payload)
    assert data["schema"]=="rg-independent-v4-frozen-authored/v1" and data["issue"]==802
    stock_payload=opt.original_capsule.read_bytes()
    assert len(stock_payload)<=65536 and digest(stock_payload)==opt.original_capsule_sha256
    stock=json.loads(stock_payload)
    assert stock["schema"]=="rg-independent-v4-frozen-stock/v1" and stock["issue"]==802
    assert stock["pin"]==STOCK_PIN, "unexpected Go stock source anchor"
    tree_payload=opt.original_tree_proof.read_bytes()
    assert len(tree_payload)<=131072 and digest(tree_payload)==opt.original_tree_proof_sha256
    upstream=stock_tree_lookup(json.loads(tree_payload))
    write(opt.evidence/"original-go-tree-proof.json",tree_payload)
    assert all(c["group"]=="V4-original" for c in stock["cases"])
    assert all(c["group"] in FIRST-{"V4-original"} for c in data["cases"])
    assert len(data["cases"])==5 and len(stock["cases"])==2
    cases=[*data["cases"], *stock["cases"]]
    assert len({c["id"] for c in cases})==len(cases)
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
            try:
                if case["group"] in FIRST:
                    rows.append(case_scope(opt,case,sessions,tools,native,clean,run_clean,upstream))
                else:
                    rows.append({"id":case["id"],"families":case["features"],"phase":"not-scheduled"})
            except (AssertionError, OSError, RuntimeError, ValueError, TypeError) as e:
                rows.append({"id":case["id"],"claim_group":case["group"],"families":case["features"],"phase":"regression-or-mismatch","fault":str(e)})
    index={row["id"]:row for row in rows}
    assert set(index)=={case["id"] for case in cases}
    assert digest(opt.compiler.read_bytes())==opt.compiler_sha256
    failed=[x["id"] for x in rows if x.get("claim_group") in REQUIRED and x.get("phase")!="native-runtime-parity"]
    phases={}
    for row in rows:
        group=row.get("claim_group","not-scheduled")
        phase=row.get("phase","not-run")
        groups=phases.setdefault(group,{})
        groups[phase]=groups.get(phase,0)+1
    write(opt.evidence/"status.json",(json.dumps({
        "schema":"rg-generic-holdout-verdict/v1","capsule_sha256":opt.capsule_sha256,
        "original_capsule_sha256":opt.original_capsule_sha256,"original_anchor":STOCK_PIN,
        "original_tree_proof_sha256":opt.original_tree_proof_sha256,
        "compiler_sha256":opt.compiler_sha256,"regression_anchor":data["baseline"],"phase":"complete",
        "failed_claimed_core":failed,"counts_by_group_and_phase":phases,"cases":rows
        },sort_keys=True,indent=2)+"\n").encode())
    if failed:
        raise SystemExit("claimed generic core missing independent runtime parity: "+",".join(failed))

def main():
    if not __debug__:
        raise SystemExit("refusing Python assert optimization in qualification")
    p=argparse.ArgumentParser()
    for item in ("compiler","capsule","original-capsule","original-tree-proof","evidence","cleanup-marker","proof-helper","rust-bin"):
        p.add_argument("--"+item,type=Path,required=True)
    p.add_argument("--compiler-sha256",required=True)
    p.add_argument("--capsule-sha256",required=True)
    p.add_argument("--original-capsule-sha256",required=True)
    p.add_argument("--original-tree-proof-sha256",required=True)
    opt=p.parse_args()
    opt.compiler=opt.compiler.resolve(strict=True)
    opt.capsule=opt.capsule.resolve(strict=True)
    opt.original_capsule=opt.original_capsule.resolve(strict=True)
    opt.original_tree_proof=opt.original_tree_proof.resolve(strict=True)
    assert not opt.evidence.exists() and not opt.cleanup_marker.exists()
    assert opt.rust_bin.is_absolute(), "pass the verified real installed Rust toolchain bin, not rustup proxies"
    assert digest(opt.proof_helper.read_bytes())==HELPER_SHA
    helpers=runpy.run_path(str(opt.proof_helper))
    helpers["replay_with_custody"](opt,qualify)

if __name__=="__main__":
    main()
