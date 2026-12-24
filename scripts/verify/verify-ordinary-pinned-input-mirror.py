#!/usr/bin/env python3
"""Validate the exact approved partial ordinary input mirror without network.

All four retained MIT owners have their exact original notices and all
existing pinned sources. The one existing unmirrored owner remains explicit
online acquisition under its immutable source verifier; do not claim a
fully offline corpus. No package, compiler, application or upstream code
is executed here.
"""
import argparse
import ast
import hashlib
import json
from pathlib import Path, PurePosixPath
import stat
import sys

OWNERS={
    "minearithmeticop":("core_a","minearithmeticop/leetcode-practice-2025","91724075a4011178e101676db9e828fa5bf203b4"),
    "techoc":("core_a","techoc/leetcodego","bddcb229cebbcb29dfd7c1b38df69450469416e8"),
    "architagr":("core_a","architagr/leetcode_solutions","897e2c8503abc7d6cf0bb641f4c2f30b3b933f0d"),
    "ric-v":("core_c","ric-v/scaler-academy-interviewbit","9bde67b57c72944462db98a90751c88a46b36589"),
    "xingxingso":("core_c","xingxingso/leetcode","a70e5fa41bdb74e72dfefe2fec90a2fe9b22ff9f"),
}
LOCAL=("techoc","architagr","ric-v","xingxingso")
ONLINE=("minearithmeticop",)
LIMIT=16384

def req(ok,why):
    if not ok:raise ValueError(why)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def git(raw):
    return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()

def rel(s):
    req(isinstance(s,str) and s and "\\" not in s and "\0" not in s,"different canonical mirror path")
    p=PurePosixPath(s)
    req(not p.is_absolute() and p.as_posix()==s and all(k not in (".","..") for k in p.parts),
        "different canonical mirror path")
    return s

def regular(path):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "different canonical regular mirror/verifier file")
    return path.read_bytes()

def object_pairs(rows):
    out={}
    for k,v in rows:
        req(k not in out,"duplicate mirror manifest key")
        out[k]=v
    return out

def assignment(repo,script,name):
    raw=regular(repo/script)
    nodes=[n for n in ast.parse(raw,filename=script).body if isinstance(n,ast.Assign)
           and len(n.targets)==1 and isinstance(n.targets[0],ast.Name) and n.targets[0].id==name]
    req(len(nodes)==1,"different existing source pin declaration")
    return nodes[0].value

def exact_original_pins(repo):
    found={}
    a=ast.literal_eval(assignment(repo,"scripts/verify/verify-local-int-test-tables.py","CORPUS"))
    req(isinstance(a,dict) and len(a)==3,"different existing Core A original owner scope")
    for s in a.values():
        slug=s["slug"]
        req(slug not in found and OWNERS[slug]==("core_a",s["repo"],s["commit"]),
            "different exact original Core A source owner")
        found[slug]=(s["files"],None)
    c=assignment(repo,"scripts/verify/verify-original-matrix-input-wrappers.py","SUITES")
    req(isinstance(c,ast.Tuple) and len(c.elts)==2,"different existing Core C original owner scope")
    for call in c.elts:
        req(isinstance(call,ast.Call) and isinstance(call.func,ast.Name) and call.func.id=="Suite"
            and not call.keywords and len(call.args)==10,"different exact existing Core C source declaration")
        slug,origin,revision,prefix,_,_,_,_,sources,notice=[ast.literal_eval(x) for x in call.args]
        req(slug not in found and OWNERS[slug]==("core_c",origin,revision),"different exact original Core C source owner")
        found[slug]=({prefix+path:d for path,d in sources.items()},notice)
    req(list(found)==list(OWNERS) and sum(len(v[0]) for v in found.values())==15
        and all(len(v[0])==3 for v in found.values()),"different complete existing pinned ordinary source closure")
    return found

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--repository",type=Path,required=True)
    p.add_argument("--manifest-sha256",required=True)
    a=p.parse_args()
    repo=a.repository.resolve(strict=True)
    root=repo/"oracle/ordinary-pinned-inputs"
    req(root.resolve(strict=True)==root and root.is_dir() and not root.is_symlink(),
        "different canonical ordinary source mirror root")
    manifest_raw=regular(root/"manifest.json")
    req(sha(manifest_raw)==a.manifest_sha256,"different independently pinned actual mirror manifest")
    m=json.loads(manifest_raw,object_pairs_hook=object_pairs)
    req(m["schema"]=="rustygopher-ordinary-pinned-input-mirror/v1" and m["retained_source_files"]==12
        and m["retained_license_files"]==4 and m["fully_offline_all_original_inputs"] is False,
        "different explicit partial source mirror scope")
    expected=exact_original_pins(repo)
    owners=m["owners"]
    req([r["slug"] for r in owners]==list(OWNERS),"different exact complete mirror owner roster")
    expected_files={}
    for r in owners:
        slug=r["slug"]
        req((r["suite"],r["repo"],r["revision"])==OWNERS[slug],"different original mirror owner provenance")
        source={s["path"]:s for s in r["source_pins"]}
        req(len(source)==3 and {k:v["sha256"] for k,v in source.items()}==expected[slug][0],
            "different exact original source pin hashes")
        if slug in ONLINE:
            req(r["disposition"]=="existing_pinned_online_unmirrored"
                and r["license"]["status"]=="absent_exact_LICENSE_path"
                and expected[slug][1] is None,
                "different explicit unmirrored owner; no license inference or copied bytes")
            continue
        req(slug in LOCAL and r["disposition"]=="exact_mit_local_mirror" and r["license"]["status"]=="mit_template_candidate",
            "different exact retained MIT owner")
        license=r["license"]
        if expected[slug][1] is not None:
            req(license["sha256"]==expected[slug][1],"different already pinned original LICENSE")
        expected_files[slug+"/LICENSE"]={k:license[k] for k in ("bytes","sha256","git_blob")}
        for path,rec in source.items():
            req(rel(path)==path and 0<=rec["bytes"]<=LIMIT,"different bounded original source file")
            expected_files[slug+"/"+path]={k:rec[k] for k in ("bytes","sha256","git_blob")}
    actual_files={r["path"]:{k:r[k] for k in ("bytes","sha256","git_blob")} for r in m["files"]}
    req(len(actual_files)==len(m["files"])==16 and actual_files==expected_files,
        "different exact complete retained source/notice pin roster")
    actual_dirs=set()
    actual_paths=set()
    for path in root.rglob("*"):
        name=path.relative_to(root).as_posix()
        kind=stat.S_IFMT(path.lstat().st_mode)
        if kind==stat.S_IFDIR:actual_dirs.add(name)
        elif kind==stat.S_IFREG:actual_paths.add(name)
        else:raise ValueError("nonregular mirror path: "+name)
    dirs={str(p) for name in expected_files for p in PurePosixPath(name).parents if str(p)!="."}
    req(actual_paths==set(expected_files)|{"manifest.json"} and actual_dirs==dirs,
        "different complete actual mirror file/directory roster")
    for name,pin in expected_files.items():
        raw=regular(root/name)
        req((len(raw),sha(raw),git(raw))==(pin["bytes"],pin["sha256"],pin["git_blob"]),
            "different exact original retained mirror bytes: "+name)
    grant="Permission is hereby granted"
    reference=" ".join(regular(root/"ric-v/LICENSE").decode("utf-8").split()).partition(grant)[2]
    req(reference,"missing original MIT grant template")
    for slug in LOCAL:
        prefix,sep,suffix=" ".join(regular(root/slug/"LICENSE").decode("utf-8").split()).partition(grant)
        req(sep and prefix.startswith("MIT License Copyright ") and len(prefix)>22 and suffix==reference,
            "different exact recognized MIT grant/copyright notice")
    print(json.dumps({"schema":"rustygopher-ordinary-pinned-input-mirror-verification/v1","status":"PASS",
        "manifest_sha256":a.manifest_sha256,"actual_local_source_files":12,"actual_local_license_files":4,
        "local_pinned_owners":list(LOCAL),"existing_online_pinned_owners":list(ONLINE),
        "fully_offline_all_original_inputs":False,"network_execution":False,
        "compiler_native_application_execution":False},sort_keys=True))

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError) as exc:
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)
