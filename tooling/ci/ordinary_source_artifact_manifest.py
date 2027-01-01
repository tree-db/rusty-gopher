#!/usr/bin/env python3
"""Read-only manifest generator for exact ordinary source bundles or retained source pairs.
No compiler, Cargo, network, subprocess, extraction, or writes. JSON stdout.
"""
import argparse, gzip, hashlib, io, json, os, pathlib, stat, sys, tarfile
if sys.flags.optimize: raise SystemExit('validation requires Python without -O')
P=pathlib.Path
def pin(b):
    return {"bytes":len(b),"sha256":hashlib.sha256(b).hexdigest(),"git":hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()}
def stat_key(s):
    return (s.st_dev,s.st_ino,s.st_uid,s.st_mode,s.st_nlink,s.st_size,s.st_mtime_ns,s.st_ctime_ns)
def read(p,limit=64*1024*1024,expected=None):
    assert p.is_absolute() and p.resolve(strict=True)==p
    before=p.lstat(); assert stat.S_ISREG(before.st_mode) and before.st_nlink==1 and before.st_size<=limit
    key=stat_key
    if expected is not None: assert key(before)==expected
    # Validate the descriptor before reading; a racing FIFO must not block open.
    fd=os.open(p,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK)
    try:
        assert key(os.fstat(fd))==key(before)
        with os.fdopen(fd,"rb",closefd=False) as f:b=f.read(limit+1)
        assert len(b)==before.st_size and key(os.fstat(fd))==key(before)
    finally:os.close(fd)
    assert key(p.lstat())==key(before)
    return b
def parents(names):
    return {str(p) for n in names for p in pathlib.PurePosixPath(n).parents if str(p)!="."}
def triple(b):
    p=pin(b);return [p["bytes"],p["sha256"],p["git"]]
def safe_name(n):
    assert n and not n.startswith("/") and all(x not in ("",".","..") for x in n.split("/"))
def walk_entries(root,limit=8192):
    """Yield a bounded directory roster without materializing a wide listing."""
    pending=[root]; count=0
    while pending:
        directory=pending.pop()
        assert directory.resolve(strict=True)==directory and not directory.is_symlink()
        with os.scandir(directory) as entries:
            for entry in entries:
                assert count<limit
                count+=1
                p=P(entry.path)
                yield p
                if entry.is_dir(follow_symlinks=False):pending.append(p)
def bundle(root):
    assert root.is_dir() and not root.is_symlink() and root.resolve(strict=True)==root
    rows={};dirs=set(); total=0; snapshot={".":stat_key(root.lstat())}
    for p in walk_entries(root):
        n=p.relative_to(root).as_posix();safe_name(n);st=p.lstat()
        assert not p.is_symlink() and p.resolve(strict=True)==p and n not in snapshot
        snapshot[n]=stat_key(st)
        if stat.S_ISDIR(st.st_mode):dirs.add(n);continue
        assert n!="runner.py" # pass only exact original input files, not runner
        assert n not in rows; b=read(p,8*1024*1024,expected=snapshot[n]); total+=len(b); assert total<=256*1024*1024
        rows[n]=triple(b)
    assert rows and dirs==parents(rows) and len(rows)<=8192
    # Re-enumerate names and metadata, including every directory and the root.
    # Detect changes during traversal, without claiming an atomic OS snapshot.
    assert root.resolve(strict=True)==root and stat_key(root.lstat())==snapshot["."]
    seen={"."}
    for p in walk_entries(root):
        n=p.relative_to(root).as_posix();safe_name(n)
        assert n in snapshot and n not in seen and not p.is_symlink() and p.resolve(strict=True)==p
        assert stat_key(p.lstat())==snapshot[n]
        seen.add(n)
    assert seen==set(snapshot) and stat_key(root.lstat())==snapshot["."]
    return {"kind":"input_bundle","PINS":rows}
def reject_duplicate_keys(pairs):
    result={}
    for key,value in pairs:
        if key in result: raise ValueError("duplicate receipt key: "+key)
        result[key]=value
    return result
def reject_constant(value):
    raise ValueError("nonstandard receipt constant: "+value)
def archive(p):
    data=read(p); rows={}; payload={}; dirs=set(); seen=set(); total=0
    # Drain and validate the complete compressed stream in a bounded snapshot.
    limit=320*1024*1024
    with gzip.GzipFile(fileobj=io.BytesIO(data),mode="rb") as f: tar=f.read(limit+1)
    assert len(tar)<=limit and len(tar)%tarfile.BLOCKSIZE==0
    end=0
    with tarfile.open(fileobj=io.BytesIO(tar),mode="r:") as t:
        for m in t:
            assert len(seen)<8192
            # Ordinary retained pairs need only contiguous physical file/directory records.
            # Reject hidden PAX/GNU extension records rather than validating a partial roster.
            assert m.offset==end and m.offset_data==m.offset+tarfile.BLOCKSIZE and not m.pax_headers
            n=m.name.rstrip("/") if m.isdir() else m.name
            safe_name(n);assert n not in seen;seen.add(n)
            payload_end=m.offset_data+m.size
            padded_end=m.offset_data+((m.size+tarfile.BLOCKSIZE-1)//tarfile.BLOCKSIZE)*tarfile.BLOCKSIZE
            assert 0<=payload_end<=padded_end<=len(tar)
            assert not any(memoryview(tar)[payload_end:padded_end])
            end=max(end,padded_end)
            if m.isdir():
                assert m.size==0;dirs.add(n);continue
            assert m.isfile() and m.mode==0o600 and 0<=m.size<=8*1024*1024
            total+=m.size; assert total<=256*1024*1024
            b=t.extractfile(m).read(); assert len(b)==m.size
            rows[n]={**pin(b),"mode":m.mode};payload[n]=b
    # Tar parsing stops at the first end marker; every remaining byte must be padding.
    assert len(tar)-end>=2*tarfile.BLOCKSIZE and not any(memoryview(tar)[end:])
    assert dirs==parents(rows) and seen==set(rows)|dirs
    sums="".join(rows[n]["sha256"]+"  "+n+"\n" for n in sorted(rows) if n!="SHA256SUMS").encode()
    assert payload["SHA256SUMS"]==sums
    receipt=json.loads(payload["receipt.json"],object_pairs_hook=reject_duplicate_keys,parse_constant=reject_constant); outputs=receipt["source"]; natives=receipt["native"]
    assert receipt["no_rust"] is True and receipt["no_sdk_adoption"] is True
    if "case" in receipt:
        tag=receipt["case"]; safe_name(tag); assert "/" not in tag and set(outputs)=={"default","readable"}
        outputs={tag:outputs}; natives={tag:natives}; prefixes={tag:""}
        schema="single-flat"
    else:
        assert set(outputs)==set(natives) and outputs
        for tag in outputs: safe_name(tag); assert "/" not in tag
        prefixes={tag:tag+"/" for tag in outputs};schema="case-tagged"
    case_pins=receipt["source_pins"]; assert isinstance(case_pins,dict) and case_pins
    if any(isinstance(v,dict) for v in case_pins.values()):
        assert set(case_pins)==set(outputs) and all(isinstance(v,dict) for v in case_pins.values())
    else:
        assert len(outputs)==1
        case_pins={next(iter(outputs)):case_pins}
    cases={}; generated=set()
    for tag,layouts in sorted(outputs.items()):
        assert set(layouts)=={"default","readable"}
        src_prefix=prefixes[tag]+"source/"; inputs={n.removeprefix(src_prefix):triple(b) for n,b in payload.items() if n.startswith(src_prefix)}
        assert inputs and inputs==case_pins[tag]
        native=natives[tag]
        status=payload[prefixes[tag]+"native.status"];out=payload[prefixes[tag]+"native.stdout"];err=payload[prefixes[tag]+"native.stderr"]
        assert status==(str(native["status"])+"\n").encode() and triple(out)[:2]==native["stdout"] and triple(err)[:2]==native["stderr"]
        layout_data={}
        for layout,r in sorted(layouts.items()):
            prefix=prefixes[tag]+"generated/"+layout+"/"
            physical={n.removeprefix(prefix):x for n,x in rows.items() if n.startswith(prefix)}
            assert r["status"]==0 and r["accepted"] is True and physical==r["files"]
            rs=sorted(n for n in physical if n.endswith(".rs"));assert rs and len(rs)==r["rust_files"]
            generated.update(prefix+n for n in physical)
            layout_data[layout]={"files":len(physical),"rust":len(rs),"rust_paths":rs,"roles":r["roles"],"typed_ir":r["typed_ir"]}
        cases[tag]={"source_pins":inputs,"native":native,"layouts":layout_data}
    assert set(rows)=={"receipt.json","SHA256SUMS"}|generated|{prefixes[tag]+"source/"+n for tag,c in cases.items() for n in c["source_pins"]}|{prefixes[tag]+"native."+ext for tag in cases for ext in ("status","stdout","stderr")}
    return {"kind":"retained_pair","schema":schema,"archive":pin(data),"regular":len(rows),"dirs":len(dirs),"members":len(seen),"generated":len(generated),"expected":[{"name":n,**x} for n,x in sorted(rows.items())],"checksum":pin(sums),"receipt":pin(payload["receipt.json"]),"base":receipt["base"],"tree":receipt["tree"],"cases":cases}
def main():
    a=argparse.ArgumentParser(description="Generate exact ordinary acceptance artifact pins without executing a compiler or extracting an archive.",epilog="Pass an absolute canonical path. The JSON output is a manifest of observed bytes, not a runtime qualification. Validate the actual staged runner prebuild guard separately.");g=a.add_mutually_exclusive_group(required=True);g.add_argument("--archive",type=P,help="retained source-pair.tar.gz (case-tagged or single-flat)");g.add_argument("--input-bundle",type=P,help="original input directory without runner; exact recursive files and parent directories")
    q=a.parse_args(); print(json.dumps(archive(q.archive) if q.archive else bundle(q.input_bundle),sort_keys=True,indent=2,allow_nan=False))
if __name__=="__main__":main()
