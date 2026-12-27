#!/usr/bin/env python3
"""Exact frozen database-only input and fresh native probe helpers.

No old writer or application executable is extracted or replayed. This
module has no standalone application entrypoint.
"""
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import zipfile

# Reuse the exact source-only assembly and custody functions.
shared_path=Path(__file__).resolve(strict=True).with_name("owned-observer-component-custody.py")
spec=importlib.util.spec_from_file_location("current_owned_valid_source_custody",shared_path)
if spec is None or spec.loader is None: raise ValueError("missing current source custody module")
shared=importlib.util.module_from_spec(spec)
spec.loader.exec_module(shared)
require,sha,pin,physical,blob,write,jsonfile,git,source_pin,tracked,census,run=(
    getattr(shared,name) for name in ("require","sha","pin","physical","blob","write","jsonfile","git","source_pin","tracked","census","run")
)

ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
MINLZ="46b55a4e86b79c6a11a69af23345277524996004"
MINLZ_TREE="b6980d45264f6c9950c6780bcb576e6d26f6fa07"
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
SOURCE_SELECTOR="cmd/rustygopher_source_author_valid/main.go"
SELECTOR_BYTES=b'package main\n\nimport "treedb.dev/readonly"\n\nvar _ = readonly.Open\n\nfunc main() {}\n'

# Exact approved frozen database-only input extraction (no writer
# executable, native-reader transcript or other archive member emitted).
def restore_db(archive,root,proof):
    raw=physical(archive);require(pin(raw)==WRITER,"different exact writer artifact")
    root.mkdir()
    for name in DIRS:(root/name).mkdir()
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist();rows={r.filename:r for r in members}
        require(len(rows)==len(members)==59,"different writer artifact member roster")
        def take(name,p,mode=None):
            m=rows[name]
            require(not m.is_dir() and stat.S_IFMT(m.external_attr>>16)==stat.S_IFREG and not m.flag_bits&1
                and m.file_size==p[0] and (mode is None or stat.S_IMODE(m.external_attr>>16)==mode),"different writer member "+name)
            b=z.read(m);require(pin(b)==p,"different frozen member "+name)
            return b
        freeze=take("FROZEN-ORIGINAL-597.json",FREEZE)
        info=json.loads(freeze)
        expected={name:{"bytes":p[0],"sha256":p[1]} for name,p in DB.items()}
        require(info["schema"]=="treedb-original-597-frozen-writer/v1" and info["original_commit"]==ORIGINAL
            and info["original_tree"]==ORIGINAL_TREE and info["actual_database"]==expected
            and info["actual_database_directories"]==list(DIRS) and info["one_targeted_native_writer"] is True
            and info["native_reader_execution"] is False and info["rust_translation"] is False,"different frozen writer receipt")
        ref=take("expected-reference.tsv",REFERENCE)
        lines=ref.splitlines();require(len(lines)==598 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597","different actual reference grammar")
        keys=[bytes.fromhex(x.split(b"\t")[0].decode()) for x in lines[1:]]
        require(keys==sorted(set(keys)) and [k for k in keys if b"alpha/0000"<=k<b"alpha/0001"]==[b"alpha/0000"],
            "different independently pinned singleton range")
        for name,(size,digest,mode) in DB.items():
            path=root/name;write(path,take("database/"+name,(size,digest),mode));path.chmod(mode)
    write(proof/"frozen-input.json",freeze)
    print("ACTUAL FROZEN DB INPUT "+json.dumps({"files":{k:v[:2] for k,v in DB.items()},"directories":DIRS,"archive":WRITER,"freeze":FREEZE},sort_keys=True),flush=True)
    for name in DIRS:(root/name).chmod(0o500)
    root.chmod(0o500)
    check_db(root)
def check_db(root):
    require(census(root)=={name:p[:2] for name,p in DB.items()} and
        sorted(p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_dir())==list(DIRS) and
        all(stat.S_IMODE((root/name).lstat().st_mode)==p[2] for name,p in DB.items()) and
        all(stat.S_IMODE((root/name).lstat().st_mode)==0o500 for name in DIRS) and stat.S_IMODE(root.lstat().st_mode)==0o500,
        "actual original frozen DB changed")


def restore_original_checkout(original):
    require(git(original,"rev-parse","HEAD")==ORIGINAL and git(original,"rev-parse","HEAD^{tree}")==ORIGINAL_TREE and
        git(original,"status","--porcelain","--untracked-files=all")=="?? "+SOURCE_SELECTOR,
        "different actual pinned original source and uniquely fresh neutral selector")
    selector=original/SOURCE_SELECTOR
    require(physical(selector)==SELECTOR_BYTES,"different actual temporary checked source selector")
    # This one exact assistant-created file and exclusive directory are
    # removed only after today's checked source-only gate has emitted
    # the complete overlay. No original tracked source is modified.
    selector.unlink();selector.parent.rmdir()
    source_pin(original,ORIGINAL,ORIGINAL_TREE)

def native_probe(repo,original,work,db,proof,env,go_tool,*,fixture,native,module,binary_name,expected,tag,source_proof):
    root=work/"native";root.mkdir()
    original_mod=physical(original/"go.mod")
    require(blob(original_mod)=="01d10380cb96f256d108836a4a5dce102752068d" and
        original_mod.startswith(b"module treedb.dev\n"),"different original mod pin")
    sum_bytes=physical(original/"go.sum")
    require(blob(sum_bytes)=="fe7fef4db2959524b6e3cd89c721a31c540924ea","different original sum pin")
    mod=original_mod.replace(b"module treedb.dev\n",("module "+module+"\n").encode(),1)
    mod+=b"\nrequire treedb.dev v0.0.0\nreplace treedb.dev => "+shared.go_module_string(str(original)).encode()+b"\n"
    write(root/"go.mod",mod);write(root/"go.sum",sum_bytes)
    native_source=tracked(repo,fixture+native)
    write(root/"main.go",native_source);write(proof/source_proof,native_source)
    before=census(root)
    listed=run(proof,"native-selected-source",shared.verified_tool_command(go_tool,"list","-mod=readonly","-deps","-compiled","-json","."),root,env)
    dec=json.JSONDecoder();unread=listed.decode();rows={}
    while unread.strip():
        value,i=dec.raw_decode(unread.lstrip());unread=unread.lstrip()[i:]
        name=value["ImportPath"];require(name not in rows,"duplicate native selected package");rows[name]=value
    require(module in rows and "treedb.dev/readonly" in rows and "treedb.dev/internal/tree" in rows,
        "different actual native original package graph")
    local={}
    for name,row in rows.items():
        if not row.get("Dir"):
            require(not name.startswith("treedb.dev/"),"missing actual original selected native source directory "+name)
            continue
        directory=Path(row["Dir"])
        if not directory.is_relative_to(original):continue
        explicit={str(directory/x) for x in row.get("GoFiles",[])}
        compiled={str(Path(x) if Path(x).is_absolute() else directory/x) for x in row.get("CompiledGoFiles",[])}
        require(explicit and explicit==compiled and (name!="treedb.dev/internal/tree" or len(compiled)==16),"different actual native original physical source selection "+name)
        local[name]=[]
        for path in sorted(compiled):
            rel=Path(path).relative_to(original).as_posix()
            raw=tracked(original,rel);local[name].append({"path":rel,"blob":blob(raw),"pin":pin(raw)})
    require("treedb.dev/readonly" in local and "treedb.dev/internal/tree" in local,"missing actual original selected native sources")
    jsonfile(proof/"native-original-local-source-custody.json",local)
    binary=work/binary_name
    run(proof,"native-build",shared.verified_tool_command(go_tool,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."),root,env)
    source_pin(original,ORIGINAL,ORIGINAL_TREE)
    require(census(root)==before and binary.is_file() and os.access(binary,os.X_OK),"different native probe source/binary")
    binary_pin=pin(physical(binary));check_db(db)
    if isinstance(expected,bytes):
        run(proof,tag,[binary,db],root,env,timeout=60,expect=(b"",expected))
    else:
        require(isinstance(expected,tuple) and len(expected)>=2 and all(isinstance(v,bytes) for v in expected) and len(set(expected))==len(expected),"invalid explicit native observation alternatives")
        observed=run(proof,tag,[binary,db],root,env,timeout=60)
        require(observed==b"" and physical(proof/(tag+".stderr")) in expected,"different actual native source observation alternatives")
    check_db(db);source_pin(original,ORIGINAL,ORIGINAL_TREE)
    require(pin(physical(binary))==binary_pin and census(root)==before,"changed native probe binary/source")
    return binary_pin

