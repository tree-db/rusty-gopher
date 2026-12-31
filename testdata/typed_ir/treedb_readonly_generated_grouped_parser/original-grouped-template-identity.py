#!/usr/bin/env python3
"""Actual pinned original checkout to selected grouped parser template.
Read-only reconstruction with exact full-file/fragment and synthetic envelope pins.
No native/compiler execution or private data.
"""
import hashlib,json,stat,sys
from pathlib import Path
TEMPLATE=(6295,"d53e53d4c6f3e1ec4e95584da0774ed0a4594d5668eab24eed7ff59a15951265")
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
SPECS={
"internal/valuelog/read_grouped_batch.go":{
 "git":"6af19a6af750bee5921ce4e3d2d7650cb30586da","sha256":"873e884192b8d57cd82b643de41ccee55959b865a7b9226211b5012d1f7262ad","bytes":15774,
 "import":"encoding/binary","spans":[(363,418,1739,"42743aa49bc8d247c2e57e441a6a2d6c9cd04aa81d4f2d2d4c6d7494831b9b0b")]},
"internal/valuelog/vptr_summary.go":{
 "git":"0b2720966b72bc39300b9f573d246348a455c1a4","sha256":"912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04","bytes":17624,
 "import":"encoding/binary","spans":[(16,24,371,"ba9a49e2b269f5a8495cc0e154856ee977e47a62f931380bf57fac8c02b48d50"),(125,141,721,"1d9ec9aec0c6ac6c72ce2919f2d039e9b073d75abae7372aa733dad0aeec4621"),(145,150,265,"718a6281e7233ef6461c363ece7b425943e2f77dd7d8ae9867bab9112ea13e39")]},
"internal/valuelog/valuelog.go":{
 "git":"ade8e1a9a0cb91d79bf4bc5b3ed6f0fdba2f59fd","sha256":"0091f02f4c45db6577f93d2efe62a249450dabe919f48d3cfcb7d17ce8e44552","bytes":10308,
 "import":"errors","spans":[(21,25,76,"dc0143119b4598b5fcd2c9cfe697c85088d1ee37fd99a91b4f8e43ca001fd45c"),(27,33,323,"eb4e3b1bff2c2a140d1743cbe1592e41e239f02d8903ab0388dcde2a45bd9ac1"),(35,40,266,"4434ca569a1a83293cda2fbcf00a5f46e30ee7a37e137773ba3c446e53a55b78"),(62,73,450,"29a953a8af705ca818850237e149c0b4481cfe578254ce202aa6355aa517536e")]}
}
def req(x,msg):
    if not x:raise ValueError(msg)
def raw(p):
    p=Path(p);req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical original/template file")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def verify(repo,templatep):
    # Reviewed caller first authenticates exact original immutable Git
    # commit/tree and all file extraction. Independently rejoin selected files.
    repo=Path(repo);req(repo.is_absolute() and repo.resolve(strict=True)==repo and repo.is_dir(),"noncanonical pinned original root")
    t=raw(templatep);req((len(t),sha(t))==TEMPLATE,"different exact original selected template")
    j=json.loads(t);req(j["schema"]=="TREEDB_ORIGINAL_GROUPED_FRAME_SOURCE_WITNESS_TEMPLATE_V1" and j["original"]==ORIGINAL and j["original_tree"]==TREE and set(j["files"])==set(SPECS)|{"go.mod"} and j["physical_upstream"]=={k:v["git"] for k,v in SPECS.items()},"different exact selected original counterpart roster")
    result={}
    for k,s in SPECS.items():
        b=raw(repo/k);req(len(b)==s["bytes"] and sha(b)==s["sha256"] and git_blob(b)==s["git"],"different immutable original grouped parser source")
        lines=b.splitlines(keepends=True);parts=[]
        for start,end,n,h in s["spans"]:
            frag=b"".join(lines[start-1:end]);req(len(frag)==n and sha(frag)==h and b.count(frag)==1,"different unique complete original declaration span")
            parts.append(frag)
        envelope=f'package valuelog\n\nimport "{s["import"]}"\n\n'.encode()
        selected=envelope+b"\n".join(parts)
        req(selected==j["files"][k].encode() and pin(selected)==j["pins"][k] and raw(repo/k)==b,"different exact original declaration envelope/template inverse")
        result[k]={"original":pin(b),"git_blob":s["git"],"selected":pin(selected),"spans":len(parts)}
    module=b"module treedb.dev\n\ngo 1.23\n"
    req(j["files"]["go.mod"].encode()==module and j["pins"]["go.mod"]==pin(module) and raw(templatep)==t,"different explicit synthetic module or template inverse")
    return {"schema":"TREEDB_GROUPED_PARSER_PINNED_CHECKOUT_TEMPLATE_IDENTITY_V1","original_commit":ORIGINAL,"original_tree":TREE,"original_counterparts":result,"synthetic_module":True,"actual_selected_source_byte_identity":True,"input_inverse":True}
if __name__=="__main__":
    req(len(sys.argv)==3,"expected original checkout and exact template")
    print(json.dumps(verify(*sys.argv[1:]),sort_keys=True,separators=(",",":")))
