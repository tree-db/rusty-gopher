#!/usr/bin/env python3
"""Reconstruct exact predecessor finalizer template from pinned actual original
declaration bytes; no formatting normalization or source substitution."""
import hashlib,json,stat,sys
from pathlib import Path
TEMPLATE=(4141,"0a4f75eca22fa71f41031a5281d312a69891037d727072b2495063fbe5310f15")
FILES=[
  {
    "path": "readonly/vlog.go",
    "bytes": 24121,
    "sha256": "f6fa247c3c138cbadac8094d30597d305b487608655afffa7838719c58372b40",
    "git": "c067259f82c37b7b55b7fb5e6820dc017253c7f1"
  },
  {
    "path": "readonly/readonly.go",
    "bytes": 28688,
    "sha256": "3f07c20009144a8a7d7e374b6f2476afefa46247f0db5d0f75b7502cda505761",
    "git": "8d2b6110f98e4edb55a2738f88da854d61927257"
  },
  {
    "path": "engine/page/page.go",
    "bytes": 11054,
    "sha256": "912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40",
    "git": "fa4c8cffe1867a3d27013114be62233a4c87cce7"
  },
  {
    "path": "internal/node/node.go",
    "bytes": 17532,
    "sha256": "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    "git": "19d2e66ed14bf807759a152419c17c4abf7fd0e1"
  }
]
SPECS=[
  {
    "path": "readonly/vlog.go",
    "line": 56,
    "bytes_including_LF": 38,
    "sha256": "8c61d88ac3569cbe0ca3effa302693344500bc64efbbc5bef1b9db847d3fba0e"
  },
  {
    "path": "readonly/vlog.go",
    "line": 60,
    "bytes_including_LF": 79,
    "sha256": "94828bac6a828a2c26ef453e87e4527c2edb99c18bf38dfc10901c76e2f70429"
  },
  {
    "path": "readonly/vlog.go",
    "line": 62,
    "bytes_including_LF": 70,
    "sha256": "b368971d732e1f8145ae396aad2ea470f9edca3e156a651d657bb470f7a4224b"
  },
  {
    "path": "readonly/readonly.go",
    "line": 55,
    "bytes_including_LF": 101,
    "sha256": "c70301c4deca510903f32fc59c7630700f6c1bcc657bbf3403aa1f2fc6fa2c8e"
  },
  {
    "path": "engine/page/page.go",
    "line": 15,
    "bytes_including_LF": 17,
    "sha256": "073e7aab49b51019902036aec68d1f52c133a2cd2d137627e37a3b689f46a564"
  },
  {
    "path": "engine/page/page.go",
    "line": 21,
    "bytes_including_LF": 21,
    "sha256": "2fcb758ab8a811eed30732dd6553979283924169e2c3e954962924692c43b806"
  },
  {
    "path": "internal/node/node.go",
    "line": 23,
    "bytes_including_LF": 38,
    "sha256": "bfb256210a742f584ff20276429e4029cbd55f126008b23d1f03a313d1f22bab"
  }
]
FUNCS=[
  {
    "name": "finalizeValue",
    "path": "readonly/vlog.go",
    "line": 852,
    "bytes_including_LF": 582,
    "sha256": "7884aae576857048e9ddf81c569042863a3e62a3f88f59746521f1db3246e3e6"
  },
  {
    "name": "hasCompactLeafPayload",
    "path": "readonly/vlog.go",
    "line": 875,
    "bytes_including_LF": 190,
    "sha256": "add0c1fa998910c5eb48fb17164c2d551ed01261585a5fb66374808f0a91e23c"
  },
  {
    "name": "isTemplateEncodedPayload",
    "path": "readonly/vlog.go",
    "line": 882,
    "bytes_including_LF": 394,
    "sha256": "5427f66def64c13781cde46cd8f735e7cbb7bbd3cff891d64e3e059ab82b5180"
  },
  {
    "name": "decodeCompactLeafPayload",
    "path": "readonly/vlog.go",
    "line": 897,
    "bytes_including_LF": 863,
    "sha256": "79497409d5ea34a32cfc5a0ab4d66406d501ff7099401c8bcc5a1bb7b390c487"
  }
]
BRIDGE=(318,"c04674d578722ad494dc4eebdaae83eebbfd6f626a0083795b2c6d9ea8d0f161")
def req(x,msg):
    if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"nonphysical exact finalizer provenance input");return p.read_bytes()
def verify(root,template):
    t=raw(template);req((len(t),sha(t))==TEMPLATE and root.resolve(strict=True)==root and root.is_dir(),"different exact predecessor finalizer template")
    j=json.loads(t);req(j["schema"]=="TREEDB_ORIGINAL_FINALIZER_SELECTED_TEMPLATE_V1" and j["original"]=="2981ed978647a4c197912596e2581eec663cd9fd","different original selected template scope")
    full={}
    for x in FILES:
        b=raw(root/x["path"]);req((len(b),sha(b),blob(b))==(x["bytes"],x["sha256"],x["git"]),"different actual original finalizer whole file");full[x["path"]]=b
    values=[]
    for s in SPECS:
        line=full[s["path"]].splitlines(keepends=True)[s["line"]-1]
        req((len(line),sha(line))==(s["bytes_including_LF"],s["sha256"]),"different exact original value specification")
        values.append(line)
    bodies=[]
    for x in FUNCS:
        lines=full[x["path"]].splitlines(keepends=True);start=x["line"]-1
        prefix=b"".join(lines[start:]);body=prefix[:x["bytes_including_LF"]]
        req(sha(body)==x["sha256"] and body.startswith(("func "+x["name"]+"(").encode()) and body.endswith(b"}\n") and full[x["path"]].count(body)==1,"different unique complete original finalizer body")
        bodies.append(body)
    envelope=b'package readonly\n\nimport (\n "bytes"\n "encoding/binary"\n "errors"\n "treedb.dev/engine/page"\n "treedb.dev/internal/node"\n)\n\n'
    selected=envelope+b"const (\n"+values[0]+b")\nvar (\n"+b"".join(values[1:4])+b")\n\n"+b"\n".join(bodies)
    page=b"package page\n\nconst (\n"+values[4]+values[5]+b")\n"
    node=b'package node\n\nimport "treedb.dev/engine/page"\n\nconst (\n'+values[6]+b")\n"
    bridge=j["files"]["readonly/qualification_finalize_bridge.go"].encode()
    req((len(bridge),sha(bridge))==BRIDGE,"different exact authored synthetic bridge")
    expected={"go.mod":b"module treedb.dev\n\ngo 1.23\n","engine/page/page.go":page,"internal/node/node.go":node,"readonly/vlog_finalize_selected.go":selected,"readonly/qualification_finalize_bridge.go":bridge}
    req(set(expected)==set(j["files"])==set(j["sha256"]) and all(expected[k]==j["files"][k].encode() and sha(expected[k])==j["sha256"][k] for k in expected),"different exact reconstructed finalizer declaration template")
    req(raw(template)==t and all(raw(root/k)==b for k,b in full.items()),"actual finalizer provenance input inverse")
    return {"schema":"M_ORIGINAL_FINALIZER_CHECKOUT_TEMPLATE_IDENTITY_V1","actual_original_source_identity":True,"authored_bridge_separate":True,"source_template":pin(t),"original_files":{k:pin(b) for k,b in full.items()},"selected":{k:pin(b) for k,b in expected.items()},"input_inverse":True}
if __name__=="__main__":
    req(len(sys.argv)==3,"expected exact pinned original checkout and template")
    print(json.dumps(verify(*map(Path,sys.argv[1:])),sort_keys=True,separators=(",",":")))
