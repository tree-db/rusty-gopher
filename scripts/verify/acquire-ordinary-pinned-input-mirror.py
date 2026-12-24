#!/usr/bin/env python3
"""One source-only acquisition of the exact ordinary CI inputs already pinned.

No compiler, Go/native/application, benchmark, package manager, or upstream
checkout runs. Existing verifier constants, not a mutable request or arbitrary
repository, determine the complete closed input roster. Retain raw originals
only for a positively identified license template, with the exact notice,
pending separate human/project review before a durable mirror is authorized.
"""
import argparse
import ast
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat
import sys
import urllib.error
import urllib.request
from urllib.parse import quote

A_VERIFIER=("scripts/verify/verify-local-int-test-tables.py",
            "8e36ed4062e26a2b69ae94e421c28be80774f6c9a2976d41c2e0fab5c522fb4a")
C_VERIFIER=("scripts/verify/verify-original-matrix-input-wrappers.py",
            "4ba283ce30138f177290737aeef81a012729daba0e49f4947eb9d1a96e554b32")
# These exact two actual upstream MIT LICENSE members were retained in
# successful protected #872 normal artifact17799727295, no new source
# acquisition or inferred license for either. The literal preserves every byte.
PRIOR_LICENSE_TEXT={"ric-v":"MIT License\n\nCopyright (c) 2023 Richie Varghese\n\nPermission is hereby granted, free of charge, to any person obtaining a copy\nof this software and associated documentation files (the \"Software\"), to deal\nin the Software without restriction, including without limitation the rights\nto use, copy, modify, merge, publish, distribute, sublicense, and/or sell\ncopies of the Software, and to permit persons to whom the Software is\nfurnished to do so, subject to the following conditions:\n\nThe above copyright notice and this permission notice shall be included in all\ncopies or substantial portions of the Software.\n\nTHE SOFTWARE IS PROVIDED \"AS IS\", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR\nIMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,\nFITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE\nAUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER\nLIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,\nOUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE\nSOFTWARE.\n","xingxingso":"MIT License\n\nCopyright (c) 2021 xingxingso\n\nPermission is hereby granted, free of charge, to any person obtaining a copy\nof this software and associated documentation files (the \"Software\"), to deal\nin the Software without restriction, including without limitation the rights\nto use, copy, modify, merge, publish, distribute, sublicense, and/or sell\ncopies of the Software, and to permit persons to whom the Software is\nfurnished to do so, subject to the following conditions:\n\nThe above copyright notice and this permission notice shall be included in all\ncopies or substantial portions of the Software.\n\nTHE SOFTWARE IS PROVIDED \"AS IS\", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR\nIMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,\nFITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE\nAUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER\nLIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,\nOUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE\nSOFTWARE.\n"}
PRIOR_LICENSE_PINS={
    "ric-v":(1072,"59c3fc09b87fff15a1d0886108dc4104be468d9a6167cdd76f1b56f243c689a2",
             "replay/ric-v/upstream-LICENSE"),
    "xingxingso":(1067,"c3d21d84d915950116c3089cb84e25b17e8fec0b9c54425ee82693aa738dde25",
                  "replay/xingxingso/upstream-LICENSE"),
}
PRIOR_LICENSE_ARTIFACT={"run":51664158241,"artifact":17799727295,"bytes":65417,
    "sha256":"7f1866fe1b18d6f0639ced9e6aa47c8c8f4240235b71a8898f0bfc9060048780"}
OWNER_PINS={
    "minearithmeticop":("core_a","minearithmeticop/leetcode-practice-2025","91724075a4011178e101676db9e828fa5bf203b4"),
    "techoc":("core_a","techoc/leetcodego","bddcb229cebbcb29dfd7c1b38df69450469416e8"),
    "architagr":("core_a","architagr/leetcode_solutions","897e2c8503abc7d6cf0bb641f4c2f30b3b933f0d"),
    "ric-v":("core_c","ric-v/scaler-academy-interviewbit","9bde67b57c72944462db98a90751c88a46b36589"),
    "xingxingso":("core_c","xingxingso/leetcode","a70e5fa41bdb74e72dfefe2fec90a2fe9b22ff9f"),
}
SOURCE_LIMIT=16384
LICENSE_LIMIT=65536

def req(ok,message):
    if not ok:raise ValueError(message)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def git(data):
    return hashlib.sha1(b"blob "+str(len(data)).encode()+b"\0"+data).hexdigest()

def rel(value):
    req(isinstance(value,str) and value and "\\" not in value and "\0" not in value,
        "different canonical original input path")
    p=PurePosixPath(value)
    req(not p.is_absolute() and all(part not in (".","..") for part in p.parts) and p.as_posix()==value,
        "different canonical original input path")
    return value

def is_digest(value):
    return isinstance(value,str) and re.fullmatch(r"[0-9a-f]{64}",value) is not None

def anchored_file(root,relative):
    path=root/rel(relative)
    req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact physical verifier/input")
    return path

def source_assignment(repo,pin,name):
    raw=anchored_file(repo,pin[0]).read_bytes()
    req(sha(raw)==pin[1],"different exact existing ordinary test verifier: "+pin[0])
    nodes=[n for n in ast.parse(raw,filename=pin[0]).body if isinstance(n,ast.Assign)
        and len(n.targets)==1 and isinstance(n.targets[0],ast.Name) and n.targets[0].id==name]
    req(len(nodes)==1,"different exact original source pin assignment")
    return nodes[0].value

def existing_roster(repo):
    rows={}
    fixed=ast.literal_eval(source_assignment(repo,A_VERIFIER,"CORPUS"))
    req(isinstance(fixed,dict) and len(fixed)==3,"different fixed Core A corpus")
    for spec in fixed.values():
        slug,origin,revision=spec["slug"],spec["repo"],spec["commit"]
        req(slug not in rows and OWNER_PINS[slug]==("core_a",origin,revision),
            "different exact Core A original owner")
        rows[slug]={"suite":"core_a","repo":origin,"revision":revision,
            "sources":spec["files"],"prior_license_sha256":None}
    suites=source_assignment(repo,C_VERIFIER,"SUITES")
    req(isinstance(suites,ast.Tuple) and len(suites.elts)==2,"different fixed Core C corpus")
    for call in suites.elts:
        req(isinstance(call,ast.Call) and isinstance(call.func,ast.Name) and call.func.id=="Suite"
            and not call.keywords and len(call.args)==10,"different exact original Suite declaration")
        slug,origin,revision,prefix,_,_,_,_,sources,license_sha=[ast.literal_eval(arg) for arg in call.args]
        req(slug not in rows and OWNER_PINS[slug]==("core_c",origin,revision)
            and PRIOR_LICENSE_PINS[slug][1]==license_sha,"different exact Core C owner/license")
        rows[slug]={"suite":"core_c","repo":origin,"revision":revision,
            "sources":{prefix+path:digest for path,digest in sources.items()},
            "prior_license_sha256":license_sha}
    req(list(rows)==list(OWNER_PINS) and sum(len(row["sources"]) for row in rows.values())==15,
        "different closed ordinary source scope")
    for slug,row in rows.items():
        req(rel(slug)==slug and len(row["sources"])==3 and "LICENSE" not in row["sources"]
            and all(rel(path)==path and is_digest(digest) for path,digest in row["sources"].items()),
            "different original source pin roster")
    return rows

def emit(path,raw):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as f:f.write(raw)
    os.chmod(path,0o444)

def dump(path,obj):
    emit(path,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode("utf-8"))

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,req,fp,code,msg,headers,newurl):
        return None


RAW_OPENER=urllib.request.build_opener(NoRedirect)


def fetch(row,path,limit):
    # Only exact existing pinned public raw locations. No alternate
    # names, moving branches, repository clone, source discovery or retry.
    url="https://raw.githubusercontent.com/"+row["repo"]+"/"+row["revision"]+"/"+quote(rel(path),safe="/")
    try:
        with RAW_OPENER.open(url,timeout=20) as response:
            req(response.geturl()==url and response.status==200,"different or redirected original request: "+url)
            raw=response.read(limit+1)
            req(len(raw)<=limit,"original source exceeds fixed size cap: "+url)
    except urllib.error.HTTPError as exc:
        if path=="LICENSE" and exc.code==404 and exc.geturl()==url:
            return None,url
        raise
    return raw,url

def mit_template(raw):
    # Candidate classification is intentionally narrow. Both previously
    # authenticated original MIT notices have the same complete normalized
    # grant/disclaimer text; accept only that full template with a distinct
    # nonempty copyright notice. Preserve actual bytes and owner.
    try:
        text=" ".join(raw.decode("utf-8").split())
    except UnicodeDecodeError:
        return False
    expected=" ".join(PRIOR_LICENSE_TEXT["ric-v"].split())
    grant="Permission is hereby granted"
    left,sep,right=text.partition(grant)
    return bool(sep) and left.startswith("MIT License Copyright ") and len(left)>22 and right==expected.partition(grant)[2]

def acquire_license(slug,row,out):
    if slug in PRIOR_LICENSE_PINS:
        raw=PRIOR_LICENSE_TEXT[slug].encode("utf-8")
        size,digest,member=PRIOR_LICENSE_PINS[slug]
        req(len(raw)==size and sha(raw)==digest and row["prior_license_sha256"]==digest,
            "different actual retained upstream license")
        url="https://raw.githubusercontent.com/"+row["repo"]+"/"+row["revision"]+"/LICENSE"
        origin={"kind":"exact_prior_retained_member","artifact":PRIOR_LICENSE_ARTIFACT,"member":member}
    else:
        raw,url=fetch(row,"LICENSE",LICENSE_LIMIT)
        origin={"kind":"exact_same_commit_raw_request"}
    if raw is None:
        return None,{"status":"absent_exact_LICENSE_path","url":url,"origin":origin}
    record={"status":"mit_template_candidate" if mit_template(raw) else "unreviewed_license_text",
        "url":url,"origin":origin,"bytes":len(raw),"sha256":sha(raw),"git_blob":git(raw)}
    # The exact license text is retained for source review; the original
    # source files below are archived only when the complete known grant
    # template and copyright notice are present. No durable mirror grant.
    emit(out/"licenses"/slug/"LICENSE",raw)
    return raw,record

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--repository",type=Path,required=True)
    p.add_argument("--out",type=Path,required=True)
    a=p.parse_args()
    repo=a.repository.resolve(strict=True)
    out=a.out
    req(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not os.path.lexists(out)
        and not out.is_relative_to(repo) and not repo.is_relative_to(out),"different fresh source-only output")
    rows=existing_roster(repo)
    out.mkdir(mode=0o700)
    observations=[]
    try:
        for slug,row in rows.items():
            license_raw,license_receipt=acquire_license(slug,row,out)
            record={"slug":slug,"suite":row["suite"],"repo":row["repo"],"revision":row["revision"],
                "license":license_receipt,"sources":[],"raw_source_candidate_retained":False}
            observations.append(record)
            permitted=license_receipt["status"]=="mit_template_candidate"
            held={}
            for path,digest in row["sources"].items():
                raw,url=fetch(row,path,SOURCE_LIMIT)
                req(raw is not None and sha(raw)==digest,"different original pinned source: "+url)
                record["sources"].append({"path":path,"url":url,"bytes":len(raw),"sha256":digest,"git_blob":git(raw)})
                if permitted:held[path]=raw
            if permitted:
                req(license_raw is not None and len(held)==3,"different complete licensed candidate source")
                for path,raw in held.items():emit(out/"candidate-inputs"/slug/path,raw)
                emit(out/"candidate-inputs"/slug/"LICENSE",license_raw)
                record["raw_source_candidate_retained"]=True
        dump(out/"RESULT.json",{"schema":"rustygopher-ordinary-pinned-source-mirror-candidates/v1",
            "status":"SOURCE_ONLY_COMPLETE","source_owner_count":len(observations),
            "source_file_count":sum(len(r["sources"]) for r in observations),
            "original_verifier_pins":[A_VERIFIER,C_VERIFIER],"owners":observations,
            "durable_mirror_authorized":False,"normal_workflow_changed":False,
            "native_application_compiler_execution":False,"benchmark_execution":False})
    except (OSError,ValueError,KeyError,TypeError,urllib.error.URLError) as exc:
        dump(out/"STOP.json",{"schema":"rustygopher-ordinary-pinned-source-mirror-candidates/stop-v1",
            "status":"STOP","reason":str(exc),"owners":observations,
            "durable_mirror_authorized":False,"native_application_compiler_execution":False})
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)

if __name__=="__main__":
    main()
