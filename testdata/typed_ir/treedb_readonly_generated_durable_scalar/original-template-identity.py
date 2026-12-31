#!/usr/bin/env python3
"""Direct actual original scalar source declaration/nominal/sentinel identity."""
import hashlib,json,stat
from pathlib import Path
SCHEMA="M_DURABLE_SCALAR_VALIDATORS_SELECTED_SOURCE_TEMPLATE_V1"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
TEMPLATE={"bytes":8725,"sha256":"4111b602e06e144dc840aa80df2bd3b7588914a86a53e9b10a5677b4fc3d5f08"}
OWNERS={
 "meta":"engine/page/durable_meta_v1.go","metaValidate":"engine/page/durable_meta_v1.go","metaError":"engine/page/durable_meta_v1.go",
 "record":"internal/rootpublication/durable_format_v1.go","rootValidate":"internal/rootpublication/durable_format_v1.go",
 "rootError":"internal/rootpublication/durable_format_v1.go","manifest":"internal/rootpublication/durable_format_v1.go",
 "freelist":"internal/freelist/generation_v1_format.go","directory":"internal/rootpublication/dependency_directory_v2.go"}
BRIDGES={
 "engine/page/qualification_scalar_meta_bridge.go":{"bytes":174,"sha256":"40c94257e1d8f69bd71eff0e599817ec14e5c2afcd9ac33f0468e7db5c93c063"},
 "internal/rootpublication/qualification_scalar_root_bridge.go":{"bytes":217,"sha256":"94c04f39f44c572d223cd0e78c3a62e820ca8235ce77ad990865275ddb5c14f1"}}
def req(x,m):
    if not x:raise ValueError(m)
def pin(b):return {"bytes":len(b),"sha256":hashlib.sha256(b).hexdigest()}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical original identity input")
    return p.read_bytes()
def git(b):return hashlib.sha1(("blob "+str(len(b))+"\0").encode()+b).hexdigest()
def verify(original,template,bridges):
    data=raw(template);req(pin(data)==TEMPLATE,"different exact scalar template")
    d=json.loads(data);req(d["schema"]==SCHEMA and d["original_commit"]==ORIGINAL and d["original_tree"]==TREE
         and set(d["whole_files"])==set(OWNERS.values()) and set(d["spans"])==set(OWNERS)
         and set(d["selected_source"])==set(OWNERS.values()) and set(bridges)==set(BRIDGES),"different actual original scalar roster")
    before={p:raw(original/p) for p in d["whole_files"]}
    for p,b in before.items():req({**pin(b),"git":git(b)}==d["whole_files"][p],"different complete original source bytes")
    spans={}
    for k,span in d["spans"].items():
        b=before[OWNERS[k]];a,z=span["start"],span["end"]
        req(type(a)is int and type(z)is int and 0<=a<z<=len(b),"different exact declaration span")
        part=b[a:z];req(pin(part)=={k:span[k] for k in ("bytes","sha256")},"different actual original declaration bytes")
        spans[k]=part
    selected={}
    for p,row in d["selected_source"].items():
        req(row["prior"]==p and all(OWNERS[k]==p for k in row["sections"]),"different exact selected declaration owner")
        parts=[spans[k] for k in row["sections"]]
        b=row["head"].encode()
        if row["sections"][0].endswith("Error"):b+=parts.pop(0)+b")\n\n"
        b+=b"\n".join(parts)
        req(b==row["body"].encode() and pin(b)=={k:row[k] for k in ("bytes","sha256")},"different direct original selected source reconstruction")
        selected[p]=b
    for p,path in bridges.items():
        b=raw(path);req(pin(b)==BRIDGES[p] and p not in selected,"different separately authored transparent bridge")
        selected[p]=b
    req(len(selected)==6 and all(raw(original/p)==b for p,b in before.items()) and raw(template)==data
        and all(raw(path)==selected[p] for p,path in bridges.items()),"direct original identity input inverse")
    return selected,{"actual_original_source_identity":True,"original":{p:{**pin(b),"git":git(b)} for p,b in before.items()},
                   "declarations":{k:pin(v) for k,v in spans.items()},"selected":{p:pin(b) for p,b in selected.items()},
                   "transparent_bridges_separate":True,"input_inverse":True}
