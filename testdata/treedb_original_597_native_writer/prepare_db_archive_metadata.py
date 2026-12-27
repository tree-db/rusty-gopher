#!/usr/bin/env python3
"""Prepare and independently verify an exact deterministic database-only archive.

This is input-only. The archive stays in the temporary inspection workspace;
the only published output is JSON metadata. No writer, reader, application,
binary extraction, raw payload output or repository write is performed.
"""
import argparse
import gzip
import io
import importlib.util
import json
from pathlib import Path
import stat
import sys
import tarfile
import zlib

helper=Path(__file__).resolve(strict=True).with_name("inspect_db_input.py")
spec=importlib.util.spec_from_file_location("inspect_db_input",helper)
if spec is None or spec.loader is None:raise RuntimeError("missing exact inspection helper")
checked=importlib.util.module_from_spec(spec);spec.loader.exec_module(checked)
DB, DIRS, inspect, physical, pin, require=checked.DB,checked.DIRS,checked.inspect,checked.physical,checked.pin,checked.require

def archive_bytes(root, input_order):
    output=io.BytesIO()
    with gzip.GzipFile(filename="", mode="wb", fileobj=output, compresslevel=9, mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w", format=tarfile.USTAR_FORMAT) as tar:
            for name in sorted(input_order):
                path=root/name
                actual=path.lstat()
                member=tarfile.TarInfo(name)
                member.uid=member.gid=0
                member.uname=member.gname=""
                member.mtime=0
                member.mode=stat.S_IMODE(actual.st_mode)
                if name in DIRS:
                    require(stat.S_ISDIR(actual.st_mode) and member.mode==0o500,"different directory input "+name)
                    member.type=tarfile.DIRTYPE
                    member.size=0
                    tar.addfile(member)
                else:
                    data=physical(path)
                    require(name in DB and pin(data)==DB[name][:2] and member.mode==DB[name][2],"different file input "+name)
                    member.type=tarfile.REGTYPE
                    member.size=len(data)
                    tar.addfile(member,io.BytesIO(data))
    return output.getvalue()

def verify_archive(archive):
    files={};dirs={}
    with tarfile.open(fileobj=io.BytesIO(archive), mode="r:gz") as tar:
        rows=tar.getmembers()
        require([m.name for m in rows]==sorted([*DB,*DIRS]) and len(rows)==15,"different exact archive member order/roster")
        for m in rows:
            require(m.uid==m.gid==m.mtime==0 and m.uname==m.gname=="" and not m.issym() and not m.islnk(),"different archive metadata "+m.name)
            if m.name in DIRS:
                require(m.isdir() and m.size==0 and m.mode==0o500,"different archive directory "+m.name)
                dirs[m.name]={"mode":oct(m.mode)}
            else:
                require(m.isreg() and m.mode==DB[m.name][2] and m.size==DB[m.name][0],"different archive file "+m.name)
                f=tar.extractfile(m)
                require(f is not None,"missing exact archive content "+m.name)
                with f: data=f.read()
                require(pin(data)==DB[m.name][:2],"different archived physical file bytes "+m.name)
                files[m.name]={"size":m.size,"sha256":DB[m.name][1],"mode":oct(m.mode)}
    return files,dirs

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("archive","original","work","proof"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    require(a.original.is_absolute() and a.original.resolve(strict=True)==a.original,"different original source checkout")
    for path in (a.work,a.proof):
        require(path.is_absolute() and not path.exists() and path.parent.resolve(strict=True)==path.parent,"different fresh inspection path")
    inspect(a.archive,a.original,a.work,a.proof)
    db=a.work/"database"
    names=[*DB,*DIRS]
    first=archive_bytes(db,names)
    second=archive_bytes(db,list(reversed(names)))
    require(first==second,"different independent deterministic archive bytes")
    files,dirs=verify_archive(first)
    require(len(files)==11 and len(dirs)==4 and sum(x["size"] for x in files.values())==338868,"different exact DB-only archive census")
    archive=a.work/"database.tar.gz"
    with archive.open("xb") as f:require(f.write(first)==len(first),"short temporary deterministic archive write")
    require(physical(archive)==first,"different temporary archive bytes")
    for name,data in DB.items():require(pin(physical(db/name))==data[:2],"different source after archive verification "+name)
    result={"schema":"go2rust-frozen-synthetic-database-archive-metadata/v1",
        "archive":"database.tar.gz","format":"ustar+gzip","archive_size":len(first),"archive_sha256":pin(first)[1],
        "compression_level":9,"gzip_mtime":0,"tar_mtime":0,"uid":0,"gid":0,"python":sys.version.split()[0],"zlib":zlib.ZLIB_RUNTIME_VERSION,
        "database_bytes":338868,"files":files,"directories":dirs,"equal_two_encodings":True,
        "independent_roundtrip_verified":True,"only_metadata_published":True,"raw_payload_published":False,
        "writer_or_reader_executed":False,"original_zip_published":False,
        "inspection_manifest_pin":pin(physical(a.proof/"synthetic-db-input-inspection.json"))}
    out=a.proof/"database-archive-metadata.json"
    with out.open("x",encoding="utf-8") as f:json.dump(result,f,sort_keys=True,indent=2);f.write("\n")
    print("ACTUAL DETERMINISTIC DB-ONLY ARCHIVE METADATA "+json.dumps(result,sort_keys=True),flush=True)

if __name__=="__main__":
    main()
