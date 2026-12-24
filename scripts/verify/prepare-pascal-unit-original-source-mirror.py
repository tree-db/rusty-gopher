#!/usr/bin/env python3
"""Recover only the already-pinned original Pascal unit input, source-only.

Reuse three exact original files from the authenticated existing paired
source cache. Acquire only the one missing committed test blob, once, with
both its existing SHA-256 and actual pinned Git tree identity. No compiler,
Go test, Rust, source checkout expansion, fallback or unrelated download.
"""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import stat
import types
import urllib.request

REPO="TheAlgorithms/Go"
COMMIT="5ba447ec5ff3d1213de65b92e726ee74c5d5cc19"
TREE="1a7ced1fa12ae31e2771a8f870395d818b70e815"
CACHE_KEY="paired-int-slice-original-source-v1-7996ff126df27b97054346073d35a1c4f7d2ede3aa252adee01e5f3dd3014116"
PAIRED_HELPER_SHA="54b6dc5b738a057a58e1667d3206b0471d58593e3ec8840eab6343a81aec2dbe"
PINS={
    "LICENSE":(1088,"71b9656b7a203eb1a87bc0fb403488e26b60b4a5","77d6707839a16c78953ce11b9ce9be3ca8ffe4bb43fbef2cc47cbe713fee3bfe"),
    "go.mod":(44,"5a3e15ba44530e0d23a3ecebf5d4df177da3c7b0","7e371862c2309929d7917464badc04283e53e8b9c426ca07883207d8c52f9515"),
    "math/pascal/pascaltriangle.go":(996,"742b735d76af9e9d0678bcc63cde610671850847","9bb2e62523b4c01b0ae06f1e0d5e4723aee06af9c61c9a375dad5242f7185f50"),
    "math/pascal/pascaltriangle_test.go":(1015,"33fe53e2cc52980c16c9e01921fa51f54ae6e47e","b9f0844e77f082bfc6076192935dd418e7216b4ac6564e8c72e4e29f1fd3d538"),
}
MISSING="math/pascal/pascaltriangle_test.go"
URL="https://api.github.com/repos/TheAlgorithms/Go/git/blobs/33fe53e2cc52980c16c9e01921fa51f54ae6e47e"
MATH_TREE="000987a519c3d5a702cfcb2051eabef2235e3d23"
PASCAL_TREE="969b954190a77b38234d8f4d66ad3929d2c9a9e8"
_PHASE,_OUTPUT,_ATTEMPT="prerequisite",None,False

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):return hashlib.sha256(raw).hexdigest()
def git_blob(raw):
    return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()

def regular(path):
    req(path.is_absolute() and path.resolve(strict=True)==path
        and stat.S_ISREG(path.lstat().st_mode),"noncanonical pinned original source")
    return path

def canonical_json(value):
    return (json.dumps(value,sort_keys=True,indent=2,ensure_ascii=True)+"\n").encode()

def strict_json(raw):
    def unique(pairs):
        out={}
        for key,val in pairs:
            req(key not in out,"duplicate exact source response key")
            out[key]=val
        return out
    out=json.loads(raw,object_pairs_hook=unique)
    req(isinstance(out,dict),"different exact source response")
    return out

def validate(raw,name):
    size,blob,digest=PINS[name]
    req(type(raw) is bytes and len(raw)==size and git_blob(raw)==blob and sha(raw)==digest,
        "different exact original Pascal source: "+name)
    return raw

def read_exact(path,name):
    return validate(regular(path).read_bytes(),name)

def write_once(path,raw):
    path.parent.mkdir(mode=0o700,parents=True,exist_ok=True)
    with path.open("xb") as out:out.write(raw)
    req(regular(path).read_bytes()==raw,"different retained exact original source")

def cached_inputs(cache,helper_path):
    raw=regular(helper_path).read_bytes()
    req(sha(raw)==PAIRED_HELPER_SHA,"different actual paired source custody helper")
    helper=types.ModuleType("prior_paired_source_custody")
    helper.__file__=str(helper_path)
    exec(compile(raw,str(helper_path),"exec"),helper.__dict__)
    req(helper.CACHE_KEY==CACHE_KEY,"different exact old paired source cache key")
    helper.verify(cache)
    spec=helper.SOURCES[0]
    req(spec["label"]=="pascal" and spec["repository"]==REPO and spec["commit"]==COMMIT and spec["tree"]==TREE,
        "different actual original paired Pascal owner")
    expected=set(PINS)-{MISSING}
    req({row["path"] for row in spec["files"]}==expected and all(
        (row["bytes"],row["git_blob"],row["sha256"])==PINS[row["path"]] for row in spec["files"]),
        "different actual exact old paired Pascal source roster")
    return {name:read_exact(cache/"pascal"/name,name) for name in sorted(expected)},helper

def verify_mit_license(raw):
    validate(raw,"LICENSE")
    notice=raw.decode("utf-8","strict")
    norm=" ".join(notice.split()).lower()
    req(("mit license" in norm or "the mit license (mit)" in norm) and "copyright" in norm
        and "permission is hereby granted, free of charge" in norm
        and "the above copyright notice and this permission notice shall be included" in norm
        and 'the software is provided "as is"' in norm,
        "actual exact original root license is not a recognized MIT notice; no source acquisition/publication")
    return "MIT"

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,req0,fp,code,msg,headers,newurl):
        raise ValueError("unexpected redirect from exact pinned test blob")

def acquire_one():
    global _ATTEMPT
    request=urllib.request.Request(URL,headers={"Accept":"application/vnd.github+json",
        "X-GitHub-Api-Version":"2022-11-28","User-Agent":"rusty-gopher-exact-pascal-unit-source-custody"})
    opener=urllib.request.build_opener(NoRedirect())
    _ATTEMPT=True
    with opener.open(request,timeout=20) as response:
        req(response.geturl()==URL and response.status==200,"different exact pinned Git blob response")
        raw=response.read(8193)
    req(len(raw)<=8192,"unexpected exact pinned Git blob response extent")
    result=strict_json(raw)
    size,blob,_=PINS[MISSING]
    req(result["sha"]==blob and type(result["size"]) is int and result["size"]==size
        and result["encoding"]=="base64" and isinstance(result["content"],str),
        "different exact pinned test Git blob metadata")
    encoded="".join(result["content"].split())
    return validate(base64.b64decode(encoded,validate=True),MISSING)

def main():
    global _PHASE,_OUTPUT
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--cache",type=Path,required=True)
    ap.add_argument("--repository",type=Path,required=True)
    ap.add_argument("--out",type=Path,required=True)
    a=ap.parse_args()
    repo=a.repository.resolve(strict=True)
    cache=a.cache
    req(cache.is_absolute() and cache.resolve(strict=True)==cache and cache.is_dir(),
        "missing actual exact paired source cache")
    out=a.out
    req(out.is_absolute() and out.parent.resolve(strict=True)==out.parent
        and not os.path.lexists(out) and repo not in out.parents and cache not in out.parents and out not in cache.parents,
        "expected fresh disjoint source-only mirror evidence")
    out.mkdir(mode=0o700);_OUTPUT=out
    _PHASE="authenticate_existing_same_commit_three_source_assets_and_license"
    files,helper=cached_inputs(cache,repo/"scripts/verify/prepare-paired-int-slice-source-custody.py")
    license_id=verify_mit_license(files["LICENSE"])
    old_manifest=regular(cache/helper.MANIFEST_NAME).read_bytes()
    req(sha(old_manifest)==helper.MANIFEST_SHA,"different exact paired source custody provenance")
    _PHASE="acquire_only_exact_already_pinned_missing_original_test"
    files[MISSING]=acquire_one()
    helper.verify(cache)
    req(all(read_exact(cache/"pascal"/name,name)==files[name] for name in PINS if name!=MISSING)
        and regular(cache/helper.MANIFEST_NAME).read_bytes()==old_manifest,"changed actual old paired source cache")
    _PHASE="retain_exact_licensed_original_bytes_and_provenance"
    spec=[]
    for name in sorted(PINS):
        raw=validate(files[name],name);size,blob,digest=PINS[name]
        write_once(out/"source"/name,raw)
        spec.append({"path":name,"bytes":size,"git_blob":blob,"sha256":digest,
            "custody":"exact_pinned_git_blob_once" if name==MISSING else "existing_authenticated_paired_source_cache"})
    provenance={"schema":"pascal-original-unit-exact-source-mirror-candidate/v1",
        "repository":REPO,"commit":COMMIT,"tree":TREE,"math_tree":MATH_TREE,"pascal_tree":PASCAL_TREE,
        "license":{"path":"LICENSE","recognized":license_id,"sha256":PINS["LICENSE"][2],
                   "source":"same original committed root LICENSE; exact copyright notice retained"},
        "existing_paired_cache_key":CACHE_KEY,"existing_paired_manifest_sha256":sha(old_manifest),
        "single_new_fixed_blob_url":URL,"files":spec,
        "original_test_sha256":PINS[MISSING][2],"source_only":True,
        "native_execution":False,"rust_execution":False,"compiler_execution":False,
        "durable_redistribution_approved":False}
    write_once(out/"SOURCE-PROVENANCE.json",canonical_json(provenance))
    write_once(out/"RESULT.json",canonical_json({"status":"PASS","source_only":True,
        "new_source_acquisitions":1,"reused_cached_files":3,"source_files":4,
        "source_provenance_sha256":sha(canonical_json(provenance)),
        "recognized_license":license_id,"original_test_unchanged":True,
        "native_execution":False,"compiler_execution":False,"durable_redistribution_approved":False}))
    print("Authenticated exact original Pascal unit source only; no replay")

if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError) as exc:
        stop={"status":"STOP","phase":_PHASE,"reason":str(exc),"source_only":True,
              "single_missing_blob_attempted":_ATTEMPT,"native_execution":False,
              "compiler_execution":False,"durable_redistribution_approved":False}
        if _OUTPUT is not None:
            write_once(_OUTPUT/"STOP.json",canonical_json(stop))
        print(json.dumps(stop,sort_keys=True));raise SystemExit(1)
