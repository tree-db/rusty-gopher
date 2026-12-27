#!/usr/bin/env python3
"""Input-only independent synthetic fixture inspection.

Read only the exact previously approved writer archive and selected
11 database members; no original writer, reader, Rust or app execution,
no durable payload publication, and no other archive member extraction.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import stat
import subprocess
import zipfile

ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
WRITER=(23347868,"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
FREEZE=(3291,"c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005")
REFERENCE=(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")
DB={
 "INIT.LOCK":(9,"b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7",0o400),
 "LOCK":(9,"b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7",0o400),
 "format.json":(552,"18740044b3108800dcbfb9f3b2580a1b65cea2b36d71eefe654b850beeec218e",0o400),
 "index.db":(262144,"d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931",0o400),
 "leaf_vlog/manifest.durable.0000000000000001.json":(343,"fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5",0o400),
 "leaf_vlog/manifest.durable.0000000000000002.json":(391,"3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4",0o400),
 "leaf_vlog/value-l255-000001.log":(12049,"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4",0o400),
 "value_vlog/value-l0-000001.log":(62650,"2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0",0o400),
 "vlog_ref_counts.meta":(156,"8be2b9ce30421dfbb6d7d47ef322e0086c1e6b06090854838c9b8bc6e448f9f6",0o444),
 "vlog_rid_watermark.json":(357,"a9ae71352c5d2381ff23d1e6a1afacd8310112228290c4e61f62ec6614f1c6fd",0o400),
 "vlog_seg_ledger.meta":(208,"a1280b8f234b24981683271147e28cf43604c82f29d4409248f4b7f67cea90c9",0o400),
}
DIRS=("column_assets","leaf_vlog","value_vlog","wal")

SOURCE_PATH="readonly/readonly_test.go"
SOURCE_BLOB="d94f24932d81e7c032b1b0c680aace82502a8866"
SOURCE_PIN=(22986,"5e24b9a8cfbaacc28778f3dc21232a6016455a22c9b45abc749d42248f2f5ae2")
PREFIX_PIN=(1520,"671ec85bd4942b4acf1fd906e3394fae8dcec77a5c2345b1ccc5a2ee3d7bcb7a")

def require(ok,reason):
    if not ok: raise ValueError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return (len(raw),sha(raw))
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(path):
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different regular physical source "+str(path))
    return path.read_bytes()
def git(root,*args):return subprocess.check_output(["git","--no-replace-objects","-C",str(root),*args],text=True).strip()
def source(root):
    require(git(root,"rev-parse","HEAD")==ORIGINAL and git(root,"rev-parse","HEAD^{tree}")==ORIGINAL_TREE and not git(root,"status","--porcelain","--untracked-files=all"),"different pinned original source")
    raw=physical(root/SOURCE_PATH)
    require(pin(raw)==SOURCE_PIN and blob(raw)==git(root,"rev-parse","HEAD:"+SOURCE_PATH)==SOURCE_BLOB,"different original writer source bytes")
    prefix=b"".join(raw.splitlines(keepends=True)[42:97])
    require(pin(prefix)==PREFIX_PIN,"different exact original synthetic writer prefix")
    return {"original_commit":ORIGINAL,"original_tree":ORIGINAL_TREE,"source_path":SOURCE_PATH,"source_git_blob":SOURCE_BLOB,"source_pin":SOURCE_PIN,"writer_lines":[43,97],"writer_prefix_pin":PREFIX_PIN}

def synthetic_reference(raw):
    # Independent deterministic comparison against the exact pinned
    # original writer source formula. The actual retained reference
    # must naturally equal these bytes; no generated replacement output.
    expected={}
    for p_idx,prefix in enumerate(("alpha/","beta/","gamma/")):
        for i in range(200):
            key=f"{prefix}{i:04d}".encode()
            kind=i%4
            if kind==0:value=f"inline-{p_idx}-{i}".encode()
            elif kind==1:value=(f"compressible-{prefix}-{i:04d}|".encode())*20
            elif kind==2:value=bytes((i*31+j*17+p_idx*7)&255 for j in range(512))
            else:value=b""
            expected[key]=value
    deleted=(b"alpha/0005",b"beta/0042",b"gamma/0199")
    for key in deleted:del expected[key]
    require(len(expected)==597 and sum(not v for v in expected.values())==149,"different pinned synthetic formula census")
    formula=b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597\n"+b"".join(key.hex().encode()+b"\t"+expected[key].hex().encode()+b"\t0\n" for key in sorted(expected))
    require(raw==formula,"actual complete retained original reference differs from independently evaluated synthetic formula")
    return {"actual_reference_pin":pin(raw),"live_key_value_rows":len(expected),"nonnull_empty_values":149,"deleted_keys":list(k.decode() for k in deleted),"all_actual_reference_bytes_match_pinned_synthetic_formula":True}

def inspect(archive,original,work,proof):
    writer_source=source(original)
    raw=physical(archive);require(pin(raw)==WRITER,"different exact authorized writer artifact")
    work.mkdir();proof.mkdir()
    db=work/"database";db.mkdir()
    for name in DIRS:(db/name).mkdir()
    files={}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows={r.filename:r for r in z.infolist()}
        require(len(rows)==len(z.infolist())==59,"different actual writer artifact member roster")
        def read_member(name,want,mode=None):
            m=rows[name]
            require(not m.is_dir() and stat.S_IFMT(m.external_attr>>16)==stat.S_IFREG and not m.flag_bits&1
                and m.file_size==want[0] and (mode is None or stat.S_IMODE(m.external_attr>>16)==mode),"different exact archive member "+name)
            data=z.read(m);require(pin(data)==want,"different exact archive member bytes "+name)
            return data
        freeze=read_member("FROZEN-ORIGINAL-597.json",FREEZE)
        old=json.loads(freeze)
        expected={name:{"bytes":p[0],"sha256":p[1]} for name,p in DB.items()}
        require(old["schema"]=="treedb-original-597-frozen-writer/v1" and old["original_commit"]==ORIGINAL and old["original_tree"]==ORIGINAL_TREE and
            old["actual_database"]==expected and old["actual_database_directories"]==list(DIRS) and old["one_targeted_native_writer"] is True and
            old["native_reader_execution"] is False and old["rust_translation"] is False,"different actual frozen original writer receipt")
        reference=synthetic_reference(read_member("expected-reference.tsv",REFERENCE))
        for name,(size,digest,mode) in DB.items():
            data=read_member("database/"+name,(size,digest),mode)
            path=db/name
            with path.open("xb") as out:require(out.write(data)==len(data),"short DB-only inspection extraction "+name)
            path.chmod(mode)
            actual=physical(path);require(pin(actual)==(size,digest),"different physical extracted database bytes "+name)
            files[name]={"bytes":size,"sha256":digest,"mode":oct(stat.S_IMODE(path.lstat().st_mode))}
    for name in DIRS:(db/name).chmod(0o500)
    db.chmod(0o500)
    actual_files={p.relative_to(db).as_posix():pin(physical(p)) for p in db.rglob("*") if not p.is_dir()}
    actual_dirs=sorted(p.relative_to(db).as_posix() for p in db.rglob("*") if p.is_dir())
    require(actual_files=={name:p[:2] for name,p in DB.items()} and actual_dirs==list(DIRS) and
        all(not p.is_symlink() for p in db.rglob("*")) and all(stat.S_IMODE((db/name).lstat().st_mode)==0o500 for name in DIRS),
        "different exact physical DB-only inspection tree")
    require(source(original)==writer_source,"changed actual pinned original writer source")
    result={"schema":"go2rust-frozen-synthetic-fixture-input-only-inspection/v1","writer_artifact_id":17790590179,"writer_artifact_pin":WRITER,
        "writer_source":writer_source,"actual_freeze_pin":FREEZE,"reference":reference,"actual_database":files,
        "actual_database_directories":actual_dirs,"database_bytes":sum(p[0] for p in actual_files.values()),
        "only_database_members_extracted":True,"writer_application_executed":False,"database_reader_or_writer_executed":False,
        "raw_payload_published":False,"other_archive_members_extracted":False,
        "scope":"Exact physical DB-only input identity and complete synthetic reference values; does not newly decode every raw padding/metadata byte.",
        "publication_authority":False}
    out=proof/"synthetic-db-input-inspection.json"
    with out.open("x",encoding="utf-8") as f:json.dump(result,f,sort_keys=True,indent=2);f.write("\n")
    print("ACTUAL SYNTHETIC INPUT-ONLY INSPECTION "+json.dumps(result,sort_keys=True),flush=True)

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("archive","original","work","proof"):parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    require(a.original.is_absolute() and a.original.resolve(strict=True)==a.original,"different original source checkout")
    for p in (a.work,a.proof):require(p.is_absolute() and not p.exists() and p.parent.resolve(strict=True)==p.parent,"different fresh inspection path")
    inspect(a.archive,a.original,a.work,a.proof)
if __name__=="__main__":
    main()
