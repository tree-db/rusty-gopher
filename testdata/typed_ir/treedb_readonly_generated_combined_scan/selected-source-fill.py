#!/usr/bin/env python3
"""Prepare exact private selected source map ONLY after actual native gate.
No compiler, Go, archive, dependency acquisition or filesystem writes.
"""
import base64
import hashlib
import json
import sys
from pathlib import Path

PINS={
  "go.mod": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2",
  "engine/page/page.go": "920204f9a331bd39db78a3d257cfd9b2b4f85f51eafe45ed2ac21e7278ac9dff",
  "internal/node/node.go": "38c41690394708d3940676d0b6bed7658e1bb06eeb9d17e7f7d9f1410f93e737",
  "internal/node/internal.go": "d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
  "internal/node/leaf.go": "347506c0f13572e8378a897dbee8c6c4e703c52ec00c108f3e7d32a32af117ce",
  "main.go": "2baf0ff8a6b6890407a4907de400e72f58f34c764f51e9f3da92a1278966487c",
  "internal/node/leaf_prefix_v2.go": "c23f1ac75921a51ca9c9adee5ef2e62b785e699ba54f4f3c9eb693177c5a81d3",
  "internal/node/leaf_columnar.go": "fe86ffaa72f474af60f74267e86a55e31c88d22d671d3ed36924e0d3348ee5c7",
  "internal/node/leaf_valueptr.go": "98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f",
  "internal/node/value_bridge.go": "338cacc7e530fb9b2dda5935a38c60e282ea0dfffe1a03e2f8e0108a6b2142d1",
  "internal/node/builder.go": "0256b6783ea7eb027fc04c99eb9836c46cf35a72a34bb8408759bae0a256a49b",
  "internal/node/search_bridge.go": "fd8897700c43f2d575446acf73abd0f25aa276f50ab49ec924ceb6188b3b1823",
  "internal/node/internal_prefix.go": "7762e7d89c9b0a806fa02930d2948f697f89f798aa5274dd8aad329d8496786a",
  "engine/page/child_ref.go": "7dfdc51c569213a6fe2334dec56097077cc52347bbac39451286f39a298d02e2",
  "engine/page/value_ptr_flags.go": "cc54e83e652c842ec4b084b4a4da56b1a8de241a71f23b8b38cfc01b05b3e205",
  "engine/page/value_log.go": "d947904e44d8fbf4031448e820c05901a2b27bbf11215061211897a1c5a0f4e9",
  "internal/node/root_bridge.go": "fd09d0e7d2b0f64577ca14b36ebfdba45ef571cad24c7f43163c74ae365dde27"
}
ORIGINAL_SHA="33ec335d9c4ec0a5a217857be3b845990eb0c29aac836f4456215d1809f83eca"
BRIDGE_SHA="4f06c5f54fa5231dd1f3e61427502966841faf78f65b46486b3f27259f13c81c"
DRIVER_SHA="b8e301d94a7a536c4e8691dfc4621c518e60de3f0a807f8bc97441192ce21fa9"
DATA_SHA="719da81d66b55dba6bd8ac588f83ca4eedab69ae25d5f6631d64e65ffb8f8bc0"
def require(x,msg):
    if not x: raise ValueError(msg)
def sha(x):return hashlib.sha256(x).hexdigest()
def read(p):
    p=Path(p)
    require(p.is_absolute() and not p.is_symlink() and p.resolve(strict=True)==p and p.is_file(),"nonphysical private source")
    return p.read_bytes()
def exact(p,pin):
    b=read(p);require(sha(b)==pin,"changed exact source");return b
def once(b,a,z):
    require(b.count(a)==1,"nonunique source splice")
    return b.replace(a,z,1)
def go_bytes(raw):return '"'+"".join("\\x%02x"%v for v in raw)+'"'
def uint(v,bits):
    require(type(v) is int and 0<=v<2**bits,"invalid actual original reference")
    return str(v)
def make(base,original,bridge,driver,data,proofp,checkp):
    base=Path(base)
    require(base.is_absolute() and base.resolve(strict=True)==base and base.is_dir(),"nonphysical prior selected source")
    paths={p.relative_to(base).as_posix() for p in base.rglob("*") if p.is_file()}
    require(paths==set(PINS) and not any(p.is_symlink() for p in base.rglob("*")),"different prior source closure")
    old={p:exact(base/p,pin) for p,pin in PINS.items()};s=dict(old)
    original=exact(original,ORIGINAL_SHA);bridge=exact(bridge,BRIDGE_SHA);driver=exact(driver,DRIVER_SHA);data=exact(data,DATA_SHA)
    raw=read(proofp);proof=json.loads(raw);gate=json.loads(read(checkp))
    require(gate["schema"]=="TREEDB_COMBINED_LEAF_NATIVE_CHECK_V1" and gate["proof_sha256"]==sha(raw) and gate["actual_key_calls"]==gate["actual_valid"]+gate["actual_errors"] and gate["actual_scratch_growth"]>0 and gate["actual_adjacent_scratch_reuse"]>0 and gate["base_geometry_inverse"] and gate["actual_owned_copy"],"native gate missing")
    require(proof["Schema"]=="TREEDB_ORIGINAL_COMBINED_LEAF_NATIVE_V1" and len(proof["Pages"])==4,"different authenticated native proof")
    g=proof["Geometry"]
    require(sum(l["Count"] for l in g["Leaves"])==381 and all(l["Count"]>0 for l in g["Leaves"]) and sum(len(l["Boundaries"]) for l in g["Leaves"])>0,"different actual native geometry")
    wanted_calls=2*sum(l["Count"] for l in g["Leaves"])+4*sum(len(p["Restarts"]) for p in proof["Pages"])+8*len(proof["Pages"])+4
    require(gate["actual_key_calls"]==wanted_calls and gate["actual_valid"]==wanted_calls-len(proof["Pages"]) and gate["actual_errors"]==len(proof["Pages"]) and gate["actual_inits"]==len(proof["Pages"])+4,"different fresh actual native schedule")
    lines=["","func combinedNativePagesProbe(){"," pages:=make([]combinedProbePage,0,4)"]
    for i,(p,l) in enumerate(zip(proof["Pages"],g["Leaves"])):
        b=base64.b64decode(p["Data"],validate=True);r=p["Ref"];log=r["Log"]
        require(p["RootIndex"]==i and l["RootIndex"]==i and len(b)==4096 and sha(b)==l["SHA256"] and p["Restarts"]==[v["RestartIndex"] for v in l["Boundaries"]],"different native page payload")
        require(set(r)=={"Kind","Page","Log"} and set(log)=={"FileID","Offset","RecordLengthHint","SubIndex"} and r["Kind"]==1 and r["Page"]==0,"different actual ChildRef")
        root=g["Root"]["Indexed"][i]
        require((r["Kind"],r["Page"],log["FileID"],log["Offset"],log["RecordLengthHint"],log["SubIndex"])==(root["Kind"],root["Page"],root["FileID"],root["Offset"],root["RawHint"],root["SubIndex"]),"different actual indexed reference")
        ref="page.ChildRef{Kind:page.ChildRefKind("+uint(r["Kind"],8)+"),Page:"+uint(r["Page"],64)+",Log:page.LogRecordRef{FileID:"+uint(log["FileID"],32)+",Offset:"+uint(log["Offset"],64)+",RecordLengthHint:"+uint(log["RecordLengthHint"],32)+",SubIndex:"+uint(log["SubIndex"],16)+"}}"
        lines += [" raw"+str(i)+":=[]byte("+go_bytes(b)+")"," data"+str(i)+":=make([]byte,len(raw"+str(i)+"))"," copy(data"+str(i)+",raw"+str(i)+")",
          " pages=append(pages,combinedProbePage{"+ref+",data"+str(i)+",[]uint16{"+",".join(uint(v,16) for v in p["Restarts"])+"}})"]
    lines += [" combinedProbe(pages)","}",""]
    filled="\n".join(lines).encode()
    main=s["main.go"]
    require(main.startswith(b"package main\n") and b'"treedb.dev/internal/tree"' not in main,"unexpected prior main envelope")
    main=once(main,b"package main\n",b'package main\n\nimport "treedb.dev/internal/tree"\n')
    main=once(main,b";internalRootProbe()}",b";internalRootProbe();combinedNativePagesProbe()}")
    s["main.go"]=main+driver+filled
    require(once(once(s["main.go"][:-len(driver+filled)],b";internalRootProbe();combinedNativePagesProbe()}",b";internalRootProbe()}"),b'package main\n\nimport "treedb.dev/internal/tree"\n',b"package main\n")==old["main.go"],"main source inverse")
    node="internal/node/node.go"
    sig=b"func (n *Node) Data() []byte {"
    if sig in s[node]:
        require(s[node].count(data)==1 and s[node].count(sig)==1,"different existing Node.Data")
    else:
        s[node]+=b"\n"+data
        require(s[node][:-len(data)-1]==old[node],"Node.Data inverse")
    s["internal/tree/combined_leaf_state.go"]=original
    s["internal/tree/combined_leaf_bridge.go"]=bridge
    require(set(s)==set(old)|{"internal/tree/combined_leaf_state.go","internal/tree/combined_leaf_bridge.go"} and all(s[k]==old[k] for k in old if k not in (node,"main.go")),"source closure inverse")
    return {"schema":"TREEDB_ORIGINAL_COMBINED_LEAF_SELECTED_SOURCE_V1","prior_source":PINS,"native_proof_sha256":sha(raw),"selected_source":{p:sha(v) for p,v in s.items()},"files":{p:v.decode("utf-8") for p,v in s.items()}}
if __name__=="__main__":
    require(len(sys.argv)==8,"expected seven private input paths")
    print(json.dumps(make(*sys.argv[1:]),sort_keys=True,separators=(",",":")))
