#!/usr/bin/env python3
"""Rejoin exact previously emitted observer-only Rust bytes; no compiler/translation/native replay."""
import argparse, hashlib, io, json, os, stat, sys, zipfile
from pathlib import Path, PurePosixPath

SOURCE_ARCHIVE = (109400502,"c8e6eb4ec86ea136950bd14b71fdd22c23f01390bc8f55633a284e5bddbb969b")
STOP_ARCHIVE = (241,"072d2964c5007671385dbfdd2718dd75adf424634a4de4d348ad2de23c4f154c")
SOURCE_ROSTER = "dbb3e98f0757d35f201937115ffce93145f607e862596858d6bc4b6d4c228bef"
SOURCE_COUNTS = (621,179,172)
RETAINED = {
    "RESULT.json":(4206,"68382620fd4c56522b14f5d650a72e196e7467a033893bc0ccbb5143149fcfcc"),
    "GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json":(28349,"c8844b52257d052801209b287bc756297800ebe8ca5c5e7a3dd2a0560ba5a926"),
    "EXACT-OBSERVER-ONLY-INPUT.json":(1926,"dee4a7ce9d8122db87682ed67976bc0732e6eb55e4264090e3d612dab86558e3"),
    "compiler-build.request.json":(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1"),
    "compiler-build.status.json":(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"),
    "compiler-build.stdout":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "compiler-build.stderr":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "translation.request.json":(2044,"055917fb32d9c94f7a2ba94b994df1a494bcc1ffd144da3bcd4d8daf0380edd8"),
    "translation.status.json":(220,"3d104b206259a5088710341119ba4d181b36750e365b9bd05b1db7cd954bb713"),
    "translation.stdout":(177,"3097b43586da3999eb64c546e35fd9e0262ed4fb29ae22b3b703b0b2100f3f42"),
    "translation.stderr":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "candidate-observer-only-assets/observer-only-adapters.json":(894,"59870acbb86cd26b35a24ffcc9289b1bb9e5952ca3ca589bf3496092e32f6951"),
}
STOP_PIN = (143,"86f192d46674628cbf0ed6ee281d59c6c4c547a664ec6c154b2ecb771bad0a63")
PRIMARY="go2rust-archived-owned-observer-only-experiment.json"
LEDGER="go2rust-archived-owned-observer-only-ownership.json"

def require(ok,msg):
    if not ok: raise ValueError(msg)
def sha(data):return hashlib.sha256(data).hexdigest()
def pin(data):return {"bytes":len(data),"sha256":sha(data)}
def raw(path,expected=None):
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact physical ordinary archive")
    data=path.read_bytes()
    if expected is not None: require((len(data),sha(data))==expected,"different pinned actual archive")
    return data
def write(path,data):
    path.parent.mkdir(parents=True,exist_ok=True)
    require(not os.path.lexists(path),"refuse overwrite of actual retained source receipt")
    with path.open("xb") as out:out.write(data)
    path.chmod(0o444)
def checked_name(name):
    p=PurePosixPath(name)
    return name and p.as_posix()==name and not p.is_absolute() and ".." not in p.parts and "." not in p.parts and "\\" not in name
def archive_rows(z,count):
    rows=z.infolist();indexed={x.filename:x for x in rows}
    require(len(rows)==len(indexed)==count,"different actual exact archive member count")
    for name,x in indexed.items():
        require(checked_name(name) and not x.is_dir() and not x.flag_bits&1 and stat.S_IFMT(x.external_attr>>16) in (0,stat.S_IFREG),"different actual archive ordinary member")
    return indexed
def verified(z,item,expected):
    data=z.read(item)
    require((len(data),sha(data))==expected and len(data)==item.file_size,"different exact prior raw member bytes")
    return data
def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--source-archive",type=Path,required=True)
    p.add_argument("--stop-archive",type=Path,required=True)
    p.add_argument("--evidence",type=Path,required=True)
    a=p.parse_args();proof=a.evidence
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),"different fresh artifact-only physical restore")
    proof.mkdir(mode=0o700)
    with zipfile.ZipFile(io.BytesIO(raw(a.stop_archive,STOP_ARCHIVE))) as z:
        rows=archive_rows(z,1);require(set(rows)=={"STOP.json"},"different previous runtime host STOP raw roster")
        stop_data=verified(z,rows["STOP.json"],STOP_PIN)
        stop=json.loads(stop_data)
        require(stop=={"phase":"authenticate_actual_emitted_runnable_physical_source","reason":"different actual source mapping or startup span ownership"},"different measured pre-Cargo host stop")
        write(proof/"retained-prior-runtime-STOP.json",stop_data)
    with zipfile.ZipFile(io.BytesIO(raw(a.source_archive,SOURCE_ARCHIVE))) as z:
        members=archive_rows(z,SOURCE_COUNTS[0]);roster={}
        for name,member in members.items():
            data=z.read(member);require(len(data)==member.file_size,"different actual raw member size")
            roster[name]=pin(data)
        digest=sha("".join(f"{n} {r['bytes']} {r['sha256']}\n" for n,r in sorted(roster.items())).encode("utf-8"))
        require(digest==SOURCE_ROSTER,"different complete independently pinned actual source archive member roster")
        write(proof/"RETAINED-ACTUAL-OBSERVER-SOURCE-MEMBER-PINS.json",(json.dumps(roster,sort_keys=True,indent=2)+"\n").encode())
        for name,expected in RETAINED.items():
            write(proof/name,verified(z,members[name],expected))
        original=json.loads(raw(proof/"RESULT.json"))
        cbytes=raw(proof/"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json")
        census=json.loads(cbytes)
        require(original["status"]=="OBSERVER_ONLY_SOURCE_EMITTED_NOT_EXECUTED"
            and original["runnable_entrypoint"] is True and original["rust_emitted"] is True
            and original["source_startup_execution_authority"] is False and original["original_unentered_startup_executed"] is False
            and original["universal_original_startup_equivalence"] is False and original["original_runtime_parity"] is False
            and original["rust_runtime_executed"] is False and original["native_reexecution"] is False
            and original["manifest_author_reexecution"] is False and original["prior_graph_reexecution"] is False
            and original["actual_generated_census"]["sha256"]==sha(cbytes) and original["actual_generated_census"]["bytes"]==len(cbytes)
            and original["actual_source_files"]==len(census)==SOURCE_COUNTS[1]
            and original["actual_rust_source_files"]==sum(n.endswith(".rs") for n in census)==SOURCE_COUNTS[2],
            "different genuine previous observer-only emitted source receipt")
        require(json.loads(raw(proof/"compiler-build.status.json"))["exit"]==0 and json.loads(raw(proof/"translation.status.json"))["exit"]==0
            and not raw(proof/"translation.stderr"),"different previous actual successful compiler/source translation status")
        generated="generated-observer-only/"
        require({n[len(generated):] for n in members if n.startswith(generated)}==set(census),"different actual emitted crate complete physical paths")
        for name,row in sorted(census.items()):
            require(checked_name(name) and roster[generated+name]==row,"different actual retained emitted crate file digest")
            write(proof/generated/name,verified(z,members[generated+name],(row["bytes"],row["sha256"])))
        for name,key in ((PRIMARY,"actual_primary_receipt"),(LEDGER,"actual_ownership_ledger")):
            require(census[name]=={"bytes":original[key]["bytes"],"sha256":original[key]["sha256"]},"different actual primary/ownership receipt pin")
        primary=json.loads(raw(proof/generated/PRIMARY));ledger=json.loads(raw(proof/generated/LEDGER))
        pr={r["path"]:r for r in primary["physical_files"]};lr={r["path"]:r for r in ledger["physical_files"]}
        require(primary["runnable"] is True and primary["startup_authority"] is False and ledger["runnable"] is True and ledger["startup_authority"] is False
            and len(pr)==len(primary["physical_files"]) and len(lr)==len(ledger["physical_files"])
            and set(pr)==set(census)-{PRIMARY} and set(lr)==set(census)-{PRIMARY,LEDGER}
            and all(census[n]=={"bytes":row["bytes"],"sha256":row["sha256"]} for n,row in pr.items())
            and all(row==pr[n] for n,row in lr.items()),"different genuine exact physical primary/ownership ledger closure")
        primary_source=primary["source_files"];owned_source=ledger["actual_source_files"]
        key=lambda r:(r["package"],r["go_file"])
        pmap={key(r):r for r in primary_source};omap={key(r):r for r in owned_source}
        require(len(pmap)==len(primary_source)==387 and len(omap)==len(owned_source)==387 and pmap==omap
            and primary_source==sorted(primary_source,key=lambda r:r["go_file"]) and owned_source==sorted(owned_source,key=key)
            and primary_source!=owned_source and primary["runnable_startup_rust"]==ledger["current_startup_rust_spans"]
            and len(primary["runnable_startup_rust"])==34 and ledger["source_mapping_sha256"]==census["go2rust-manifest.json"]["sha256"],
            "different exact measured order-only host mismatch or startup/mapping custody")
        actual={p.relative_to(proof/generated).as_posix():pin(raw(p)) for p in (proof/generated).rglob("*") if p.is_file()}
        require(actual==census,"different exact restored actual emitted source physical bytes")
    write(proof/"ARTIFACT-ONLY-RESTORE.json",(json.dumps({"status":"ACTUAL_PREVIOUS_OBSERVER_ONLY_SOURCE_RESTORED_NOT_REEMITTED",
        "actual_source_archive":{"bytes":SOURCE_ARCHIVE[0],"sha256":SOURCE_ARCHIVE[1],"members":SOURCE_COUNTS[0],"roster_sha256":SOURCE_ROSTER},
        "actual_source_files":SOURCE_COUNTS[1],"actual_rust_source_files":SOURCE_COUNTS[2],"actual_source_census_sha256":sha(cbytes),
        "actual_primary_sha256":census[PRIMARY]["sha256"],"actual_ownership_sha256":census[LEDGER]["sha256"],
        "prior_runtime_host_stop":pin(stop_data),"current_compiler_execution":False,"current_translation_execution":False,"prior_native_reexecution":False,
        "current_rust_runtime_execution":False,"source_startup_execution_authority":False,"original_unentered_startup_executed":False,
        "universal_original_startup_equivalence":False},sort_keys=True,indent=2)+"\n").encode())

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,zipfile.BadZipFile) as e:
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
