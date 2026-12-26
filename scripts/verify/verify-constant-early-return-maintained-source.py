#!/usr/bin/env python3
"""Current ordinary constant return source-only rejoin. Preserve prior actual native/Rust proofs; never build or run a historical app."""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/constant_early_return_atomic_startup_neutral")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(44,"94c5f9f018e934b71f08d397b4d731305231f53b4d742c2254dd6b152325fa0b"),
    "main.go.txt":(369,"b7746bb51e8efa4e8488f34006494563a10254a4d2b7000f29bdbdfce60ac6d3"),
}
TEST_FILTER="^(TestTypedIRCheckedConstantEarlyReturnAtomicStartupOnlyActualEmit|TestTypedIRCheckedConstantEarlyReturnPlainArchiveKeepsExpansion)$"
PHASE="initial";PROOF=None;NATIVE_STARTED=False

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def checked_json(raw):
    def unique(pairs):
        out={}
        for k,v in pairs:
            req(k not in out,"duplicate JSON key in actual evidence")
            out[k]=v
        return out
    return json.loads(raw,object_pairs_hook=unique)

def load_helpers(repo):
    source=repo/HELPER
    req(source.resolve(strict=True)==source and stat.S_ISREG(source.lstat().st_mode)
        and sha(source.read_bytes())==HELPER_SHA,"different exact existing generic process/census helper source")
    nd=types.ModuleType("neutral_process_helpers_only");nd.__file__=str(source)
    exec(compile(source.read_bytes(),str(source),"exec"),nd.__dict__)
    return nd

ORDINARY_FIXTURE=Path("testdata/typed_ir/constant_early_return_neutral")
ORDINARY_PINS={"go.mod.txt":(42,"989f8540e82d7626e1bce66896c8d221c48d6df3c013ed92b8439eb230de1281"),
    "flags/flags.go.txt":(80,"47391a87fa6ce0f94315b20dea9a0073d4b05af789c539016dc6246384645c96"),
    "cmd/probe/main.go.txt":(1497,"ffefb51c582c8fe549eec0fc5ec9cc73295bbc3c57b6531cf87dab931f555013")}
STARTUP_RAW=(18995031,"7084f7eef4d1a1f0af2290ae95890d56c9491a742fcdb5e29ad07f11c38c9ae7")
ORDINARY_RAW=(3818304,"31be1ea9ffdbf78016f8cad3c49e8a3bd370a89fb4042a4bd82e3ea5b39006c6")
TEST_FILTER="^(TestTypedIRCheckedConstantEarlyReturnAtomicStartupOnlyActualEmit|TestTypedIRCheckedConstantEarlyReturnPlainArchiveKeepsExpansion|TestTypedIRCheckedConstantEarlyReturnActualEmit|TestTypedIRCheckedConstantEarlyReturnTransitiveAtomicTailKeepsExpansion|TestTypedIRCheckedConstantEarlyReturnIndependentRootDonor|TestTypedIRCheckedConstantEarlyReturnConfiguredRoutesKeepExpansion)$"

def archive_members(nd,raw,count,expanded,roster):
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist();ix={r.filename:r for r in rows}
        req(len(rows)==len(ix)==count and sum(r.file_size for r in rows)==expanded,"different exact actual prior raw roster")
        data={}
        for name,row in ix.items():
            path=Path(name);req(name and not path.is_absolute() and path.as_posix()==name and ".." not in path.parts and "." not in path.parts and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG) and 0<=row.file_size<=128*1024*1024,"different exact prior regular archive member")
            got=z.read(row);req(len(got)==row.file_size,"different expanded prior member size");data[name]=got
    pins={n:nd.pin(v) for n,v in data.items()}
    req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())==roster,"different prior independently authenticated raw roster")
    return data,pins

def prior_source(nd,proof,name,data,receipt_pin,result_pin,stderr_pin):
    result_raw=data["RESULT.json"];req(nd.pin(result_raw)=={"bytes":result_pin[0],"sha256":result_pin[1]},"different actual prior RESULT")
    result=checked_json(result_raw);req(result["status"]=="PASS" and result["actual_native_new_run_count"]==1 and result["prior_native_or_rust_reexecution"] is False,"different actual prior ordinary proof scope")
    receipt_raw=data["actual-generated-neutral-crate.receipt.json"];req(nd.pin(receipt_raw)=={"bytes":receipt_pin[0],"sha256":receipt_pin[1]},"different exact actual prior source receipt")
    for stage in ("actual-compiler-ordinary-emission","debug-build","release-build","native-build","native-run","debug-generated-run","release-generated-run"):
        req(checked_json(data[stage+".status.json"])["exit"]==0,"different actual previous successful process")
    for stage in ("native-run","debug-generated-run","release-generated-run"):
        req(data[stage+".stdout"]==b"" and nd.pin(data[stage+".stderr"])=={"bytes":stderr_pin[0],"sha256":stderr_pin[1]},"different actual prior native/Rust raw equality")
    prefix="actual-generated-neutral-crate/";crate=proof/("RETAINED-"+name+"-SOURCE");crate.mkdir()
    prior_census=checked_json(data["ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json"])
    physical={n[len(prefix):]:v for n,v in data.items() if n.startswith(prefix)}
    req(set(physical)==set(prior_census) and all(nd.pin(v)==prior_census[n] for n,v in physical.items()),"different exact previous emitted physical source")
    for rel,v in physical.items():nd.write(crate/rel,v)
    req(nd.census(crate)==prior_census,"different actual extracted immutable historical source");nd.freeze(crate)
    nd.write(proof/("RETAINED-"+name+"-RECEIPT.json"),receipt_raw)
    return crate,prior_census,receipt_raw

def current_fixture(nd,repo,path,pins):
    fixture=repo/path;req(fixture.resolve(strict=True)==fixture and nd.census(fixture)=={p:{"bytes":v[0],"sha256":v[1]} for p,v in pins.items()},"different current exact fixture source")
    return fixture,{rel.removesuffix(".txt"):{"bytes":spec[0],"sha256":spec[1]} for rel,spec in pins.items()}

def compare_current(nd,proof,label,path,prior,census,prior_receipt,fixture_pins):
    current=nd.census(path);receipt_raw=nd.raw(path.with_suffix(".receipt.json"));receipt=checked_json(receipt_raw)
    req(receipt["runtime_executed"] is False and receipt["actual_checked_source_files"]==fixture_pins and receipt["actual_emitted_rust_files"]==current,"different actual current source/receipt custody")
    old=checked_json(prior_receipt);req(receipt["schema"]==old["schema"] and receipt["status"]==old["status"],"different current exact source proof schema/status")
    req(set(current)==set(census),"different actual current emitted physical file set")
    differences=[name for name in sorted(census) if current[name]!=census[name] or nd.raw(path/name)!=nd.raw(prior/name)]
    req(not differences,"material emitted source changed; current source-only rejoin cannot inherit runtime proof: "+repr(differences))
    req(nd.census(prior)==census,"different retained actual previous physical bytes")
    nd.emit(proof/("CURRENT-"+label+"-PHYSICAL-CENSUS.json"),current)
    nd.emit(proof/("CURRENT-"+label+"-SOURCE-EQUIVALENCE.json"),{"physical_files":len(current),"rust_files":sum(n.endswith(".rs") for n in current),
        "all_physical_bytes_identical":True,"receipt_bytes_identical":receipt_raw==prior_receipt,"old_receipt":nd.pin(prior_receipt),"current_receipt":nd.pin(receipt_raw),"runtime_reexecuted":False})
    return {"files":len(current),"rust":sum(n.endswith(".rs") for n in current),"all_physical_bytes_identical":True}

def retain_previous_current_source_only(nd,proof,archive,startup_prior,startup_census,startup_receipt,ordinary_prior,ordinary_census,ordinary_receipt):
    raw=nd.raw(archive,(23053527,"2c10000c3495415b346beee31a3158b7a9c4ecb4ba4e7f1166504d0dcd3c7008"))
    data,pins=archive_members(nd,raw,103,23527898,"ee52c33977be1af74e4587e3684e87494f2fd5924e026937c3a6881733559c26")
    result=checked_json(data["RESULT.json"])
    req(result["status"]=="PASS" and result["current_source_only"] is True and result["prior_native_or_rust_reexecution"] is False
        and result["cargo_or_native_or_rust_launched"] is False and checked_json(data["current-source-only-ordinary-emission.status.json"])["exit"]==0
        and nd.pin(data["current-source-only-ordinary-emission.stdout"])=={"bytes":497,"sha256":"9d9d710ed1c081b338662d4214c7b02bbe8ac99ed554b4c4fdce24ae80c83c8f"}
        and data["current-source-only-ordinary-emission.stderr"]==b"","different exact previous current actual source-only and no runtime")
    for label,prior,census,receipt in (("STARTUP",startup_prior,startup_census,startup_receipt),("ORDINARY",ordinary_prior,ordinary_census,ordinary_receipt)):
        prefix="current-"+label.lower()+"-source/"
        req({n[len(prefix):] for n in data if n.startswith(prefix)}==set(census)
            and all(data[prefix+n]==nd.raw(prior/n) for n in census)
            and data[prefix[:-1]+".receipt.json"]==receipt,"different exact previous current physical source vs previously qualified actual")
        eq=checked_json(data["CURRENT-"+label+"-SOURCE-EQUIVALENCE.json"])
        req(eq["all_physical_bytes_identical"] is True and eq["receipt_bytes_identical"] is True and eq["runtime_reexecuted"] is False,"different actual previous source-only equivalence proof")
    req(data["RETAINED-ACTUAL-QUALIFIED-STARTUP.zip"]==nd.raw(proof/"RETAINED-ACTUAL-QUALIFIED-STARTUP.zip")
        and data["RETAINED-ACTUAL-QUALIFIED-ORDINARY.zip"]==nd.raw(proof/"RETAINED-ACTUAL-QUALIFIED-ORDINARY.zip"),"different actual nested historical qualified artifacts")
    nd.write(proof/"RETAINED-PREVIOUS-CURRENT-SOURCE-ONLY.zip",raw)
    nd.emit(proof/"RETAINED-PREVIOUS-CURRENT-SOURCE-ONLY-RAW-PINS.json",pins)

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True);p.add_argument("--qualified-startup-artifact",type=Path,required=True);p.add_argument("--previous-current-source-only-artifact",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),"different exact fresh source-only ordinary rejoin")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir();nd=load_helpers(repo)
    PHASE="authenticate_exact_actual_startup_and_nested_ordinary_qualification_without_reexecution"
    raw=nd.raw(a.qualified_startup_artifact,STARTUP_RAW);data,pins=archive_members(nd,raw,94,23778187,"d8f9a2521f8563efb53fd58710883c46576e08ee6b94fbab11a86e89b169cdcb")
    nd.write(proof/"RETAINED-ACTUAL-QUALIFIED-STARTUP.zip",raw)
    ordinary_raw=data["RETAINED-PRIOR-ACTUAL-ORDINARY-PROOF.zip"]
    req((len(ordinary_raw),sha(ordinary_raw))==ORDINARY_RAW,"different exact nested actual ordinary raw")
    ordinary,ordinary_pins=archive_members(nd,ordinary_raw,89,8822138,"8fc3a07277663b5ee538d6ec9ef75e965ad74b48a2480f6397ce57334059f0b7")
    nd.write(proof/"RETAINED-ACTUAL-QUALIFIED-ORDINARY.zip",ordinary_raw)
    startup_prior,startup_census,startup_receipt=prior_source(nd,proof,"STARTUP",data,(4312,"184f4bfd5f9c445329fc0264d3c4f65b603abd17972ee83a5458622c075a0e25"),(5048,"bfa318d4f28ecd797fe67d08aebeb0b638393d87ab456de1425b29ca6869e44b"),(17,"34a10b46eb9579f674ed2f85144df6e04741b1123c76e31b9cb0a71309af6ced"))
    # Exact previous ordinary raw roster above binds independently retained
    # native bytes and both Rust profile bytes, not inferred from source.
    ordinary_stderr=ordinary["native-run.stderr"]
    req(len(ordinary_stderr)==140 and ordinary_stderr==ordinary["debug-generated-run.stderr"]==ordinary["release-generated-run.stderr"],"different prior ordinary actual stream")
    ordinary_prior,ordinary_census,ordinary_receipt=prior_source(nd,proof,"ORDINARY",ordinary,(8018,"a43d6229c51f20598ac9c97033136264fcde4bc08846daaf27b1d34b018ff194"),(5342,"41a0eca97831055fc360d07d090edbbb68c87f20e7c8cb7471bfc1ee26d6659c"),(140,sha(ordinary_stderr)))
    retain_previous_current_source_only(nd,proof,a.previous_current_source_only_artifact,startup_prior,startup_census,startup_receipt,ordinary_prior,ordinary_census,ordinary_receipt)
    sf,sp=current_fixture(nd,repo,FIXTURE,INPUT_PINS);of,op=current_fixture(nd,repo,ORDINARY_FIXTURE,ORDINARY_PINS)
    go=Path(shutil.which("go") or "").resolve(strict=True);nd.raw(go,GO_PIN)
    home=work/"home";tmp=work/"tmp";gcache=work/"go-cache";gopath=work/"go-path";modcache=work/"go-modcache"
    for path in (home,tmp,gcache,gopath,modcache):path.mkdir()
    go_env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),"GOPATH":str(gopath),"GOMODCACHE":str(modcache),"GOCACHE":str(gcache),
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOMAXPROCS":"2",
        "GOTELEMETRY":"off","GOEXPERIMENT":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","LC_ALL":"C","TZ":"UTC"}
    nd.run(proof,"go-telemetry-off",[go,"telemetry","off"],repo,go_env)
    keys=sorted(k for k in go_env if (k.startswith("GO") and k!="GOMAXPROCS") or k=="CGO_ENABLED")+["GOVERSION","GOROOT"]
    observed=checked_json(nd.run(proof,"go-effective-env",[go,"env","-json",*keys],repo,go_env)[0])
    req(all(observed[k]==("go1.26.3" if k=="GOVERSION" else str(go.parent.parent) if k=="GOROOT" else "" if k=="GOENV" else go_env[k]) for k in keys),"different current exact Go profile")
    PHASE="fresh_current_compiler_source_only_both_ordinary_emitters_and_archive_control"
    startup=proof/"current-startup-source";ordinary_out=proof/"current-ordinary-source"
    stream,err=nd.run(proof,"current-source-only-ordinary-emission",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler","-run",TEST_FILTER],repo,
        dict(go_env,RG_CONSTANT_EARLY_RETURN_STARTUP_OUT=str(startup),RG_CONSTANT_EARLY_RETURN_OUT=str(ordinary_out)),timeout=900)
    req(err==b"" and all(stream.count(b"--- PASS: "+name+b" ")==1 for name in (b"TestTypedIRCheckedConstantEarlyReturnAtomicStartupOnlyActualEmit",
        b"TestTypedIRCheckedConstantEarlyReturnPlainArchiveKeepsExpansion",b"TestTypedIRCheckedConstantEarlyReturnActualEmit",b"TestTypedIRCheckedConstantEarlyReturnTransitiveAtomicTailKeepsExpansion",b"TestTypedIRCheckedConstantEarlyReturnIndependentRootDonor",b"TestTypedIRCheckedConstantEarlyReturnConfiguredRoutesKeepExpansion")),"different actual current source-only test identities")
    PHASE="compare_complete_current_emitted_physical_source_with_prior_actual_qualified_sources"
    sr=compare_current(nd,proof,"STARTUP",startup,startup_prior,startup_census,startup_receipt,sp)
    orr=compare_current(nd,proof,"ORDINARY",ordinary_out,ordinary_prior,ordinary_census,ordinary_receipt,op)
    req(current_fixture(nd,repo,FIXTURE,INPUT_PINS)==(sf,sp) and current_fixture(nd,repo,ORDINARY_FIXTURE,ORDINARY_PINS)==(of,op),"different immutable source after source-only rejoin")
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-ordinary-constant-return-current-source-only-rejoin/v1","status":"PASS",
        "startup":sr,"ordinary":orr,"current_source_only":True,"prior_native_or_rust_reexecution":False,"cargo_or_native_or_rust_launched":False})
if __name__=="__main__":
    try:main()
    except Exception as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"prior_native_or_rust_reexecution":False,"cargo_or_native_or_rust_launched":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
