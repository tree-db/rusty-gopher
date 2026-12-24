#!/usr/bin/env python3
"""Restore only exact selected content from the already completed native oracle.

This is source evidence for an independent lexical/export candidate census.
No source checkout, Go-list, native binary materialization or application run.
"""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import stat
import zipfile

OUTER = (59461154, "e8b428cf32ee60122f8788e3a48c1d62cbab310b435e9750961a144f4c544134")
COUNT = 3160
EXPANDED = 162843568
CONTENT_COUNT = 3063
PINS = {
    "ROOT-RECORD-NATIVE-BASELINE.json": [
        2683,
        "20c2d01dc64fa0ded4061e4b94637595469c5225d9c23fd12f0264f563999e96"
    ],
    "reader-proof/source.json": [
        1227517,
        "7f9e5da0380be010d7a76382c59a1ff4b968a9c6b9ad63d9fb4191ef7b1cd8d8"
    ],
    "reader-proof/selection.stdout": [
        440632,
        "d6919f76d4eece9b07c7f71861ef9d05cedce1ea041c50cfa65a6d5abbeafc99"
    ],
    "reader-proof/linked-native-init.stdout": [
        31862,
        "c326a57883bbeeb641ed35b23fcf99e3671d37ecea169d9e6c7b02c87f167ef9"
    ],
    "reader-proof/native-artifact.json": [
        1102,
        "77ea0ca0c23423047fa391d9cf1ef50ef39bbfa5cd2f0180f97d8f769597fbb4"
    ],
    "reader-proof/selection.status.json": [
        190,
        "f2c0832e7fa1e8dec21726ab412f5473f42b36476796d814dccd8cdf28cc57a2"
    ],
    "reader-proof/process.status.json": [
        190,
        "78a0b51dae006c1d6aece756acfbd20640472daaf0d7146f2e1ed46ddf4de3d9"
    ]
}

def require(ok, detail):
    if not ok:
        raise ValueError(detail)

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def regular(path):
    path = Path(path)
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
            "noncanonical retained input file")
    return path

def sha_file(path):
    h=hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda:f.read(1024*1024),b""):
            h.update(chunk)
    return h.hexdigest()

def safe_name(name):
    p=PurePosixPath(name)
    return (bool(name) and not p.is_absolute() and p.as_posix()==name and
            all(x not in ("",".","..") for x in p.parts) and "\\" not in name and "\x00" not in name)

def canonical_sha(value):
    return isinstance(value,str) and len(value)==64 and all(x in "0123456789abcdef" for x in value)

def write_once(root,name,raw):
    require(safe_name(name),"invalid selected physical output path")
    path=root/name
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as out:
        out.write(raw)
    path.chmod(0o444)
    return {"bytes":len(raw),"sha256":digest(raw)}

def restore(artifact,output):
    artifact=regular(artifact)
    output=Path(output)
    require(output.is_absolute() and output.parent.resolve(strict=True)==output.parent and
            not output.exists() and not output.is_symlink(),"expected fresh canonical source-candidate input directory")
    require(artifact.stat().st_size==OUTER[0] and sha_file(artifact)==OUTER[1],
            "different actual retained native root-record archive")
    output.mkdir()
    written={}
    with zipfile.ZipFile(artifact) as z:
        entries=z.infolist()
        require(len(entries)==COUNT and sum(x.file_size for x in entries)==EXPANDED,
                "different actual native archive physical dimensions")
        by={}
        for item in entries:
            mode=(item.external_attr>>16)&0xffff
            require(safe_name(item.filename) and item.filename not in by and not item.is_dir() and
                    stat.S_IFMT(mode) in (0,stat.S_IFREG) and not (item.flag_bits&1) and item.file_size>=0,
                    "unsafe or different actual native archive member")
            by[item.filename]=item
        pinned={}
        for name,(size,want) in PINS.items():
            item=by.get(name)
            require(item is not None and item.file_size==size,"different actual retained source proof size")
            raw=z.read(item)
            require(len(raw)==size and digest(raw)==want,"different actual retained source proof bytes")
            pinned[name]=raw
            written[name]=write_once(output,name,raw)
        baseline=json.loads(pinned["ROOT-RECORD-NATIVE-BASELINE.json"])
        require(baseline["schema"]=="treedb-original597-native-root-record-candidates/v1"
                and baseline["native_oracle_run_count"]==1 and baseline["selected_rows"]==168
                and baseline["selected_root_claim"] is False and baseline["rust_translation"] is False,
                "different actual prior bounded root-record observation")
        snapshot=json.loads(pinned["reader-proof/source.json"])
        require(snapshot["schema"]=="go2rust-dependency-capsules/source-snapshot-v1"
                and snapshot["main"]=="treedb.dev/cmd/page_root_record_probe"
                and len(snapshot["packages"])==168,
                "different actual retained source snapshot")
        digests={}
        owner_paths=set()
        exports=0
        for row in snapshot["packages"]:
            path=row["path"]
            require(isinstance(path,str) and path not in owner_paths,"duplicate actual source owner")
            owner_paths.add(path)
            for f in row["files"]:
                sha,size=f["sha256"],f["bytes"]
                require(canonical_sha(sha) and type(size) is int and size>=0,
                        "invalid actual physical source object")
                prior=digests.get(sha)
                require(prior is None or prior==size,"conflicting actual content address size")
                digests[sha]=size
            sha=row["export_sha256"]
            if sha:
                require(canonical_sha(sha) and row["export_path"],"invalid selected archive content address")
                if sha not in digests:
                    digests[sha]=None
                exports+=1
            else:
                require(path=="unsafe" and not row["export_path"],"missing actual selected export content")
        require(exports==167 and len(digests)==CONTENT_COUNT,
                "different actual selected source/export content census")
        prefix="native-selected-content/"
        expected={prefix+sha for sha in digests}
        require({name for name in by if name.startswith(prefix)}==expected,"different actual native content roster")
        for sha,size in sorted(digests.items()):
            name=prefix+sha
            item=by[name]
            require(size is None or item.file_size==size,"different actual content object size")
            raw=z.read(item)
            require((size is None or len(raw)==size) and digest(raw)==sha,
                    "different actual content-addressed physical object")
            written[name]=write_once(output,name,raw)
    require(artifact.stat().st_size==OUTER[0] and sha_file(artifact)==OUTER[1],
            "changed actual retained native artifact during source intake")
    receipt={"schema":"treedb-root-record-selected-source-candidate-input/v1",
             "artifact_id":17796978066,"outer":{"bytes":OUTER[0],"sha256":OUTER[1]},
             "selected_packages":168,"selected_exports":167,"physical_content_objects":CONTENT_COUNT,
             "restored_members":written,"native_binary_restored":False,
             "application_run":False,"new_source_acquisition":False}
    raw=(json.dumps(receipt,sort_keys=True,indent=2)+"\n").encode("utf-8")
    write_once(output,"SOURCE-CANDIDATE-INPUT.json",raw)
    for child in sorted((x for x in output.rglob("*") if x.is_dir()),key=lambda x:len(x.parts),reverse=True):
        child.chmod(0o555)
    output.chmod(0o555)
    return receipt

if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("--artifact",required=True,type=Path)
    p.add_argument("--out",required=True,type=Path)
    a=p.parse_args()
    restore(a.artifact,a.out)
