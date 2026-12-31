#!/usr/bin/env python3
"""Independent authored long fixture and native observer receipt checker.
No DB opening, file mutation, generated answer, or external dependencies.
"""
import bisect
import hashlib
import json
import re
import sys
from pathlib import Path

def require(ok,why):
    if not ok:
        raise ValueError(why)
def key(sector,i):
    return f"long/{sector}/".encode()+b"p"*192+b"/"+f"{2*i:04d}".encode()
def value(s,i):
    if i%4==0:return f"inline-{s}-{i}".encode()
    if i%4==1:return f"compressible-{s}-{i:04d}|".encode()*20
    if i%4==2:return bytes((i*31+j*17+s*7)&255 for j in range(512))
    return b""
TOMBSTONE=2
POINTER=1
def read(p):
    require(p.is_absolute() and not p.is_symlink() and p.resolve(strict=True)==p and p.is_file(),"nonphysical receipt")
    b=p.read_bytes()
    return json.loads(b),{"bytes":len(b),"sha256":hashlib.sha256(b).hexdigest()}
def run(reference,native):
    expected={key(sector,i):value(s,i) for s,sector in enumerate("ABC") for i in range(128)}
    deleted={key("A",5),key("B",42),key("C",127)}
    require(len(expected)==384,"initial independent roster")
    for k in deleted:del expected[k]
    require(len(expected)==381 and sum(v==b"" for v in expected.values())==95 and all(len(k)==204 for k in expected),"independent writer census")
    want=[{"KeyHex":k.hex(),"ValueHex":expected[k].hex(),"Nil":False} for k in sorted(expected)]
    require(reference=={"Schema":"TREEDB_AUTHORED_LONG381_REFERENCE_V1","InitialSets":384,"Deletes":3,"Live":381,"Empty":95,"Rows":want},"actual writer reference differs from independent inputs")
    require(native["Schema"]=="TREEDB_AUTHORED_LONG381_NATIVE_V1" and [x["Verify"] for x in native["Modes"]]==[True,False],"actual native two modes")
    first,second=native["Modes"]
    require({k:v for k,v in first.items() if k!="Verify"}=={k:v for k,v in second.items() if k!="Verify"},"native modes different")
    g=first["Geometry"];root=g["Root"];leaves=g["Leaves"];rows=root["Indexed"]
    require(root["Flags"]==0x9083 and root["UserRootPageID"]>=2 and root["UserRootPageID"]<root["TotalPages"] and root["Count"]==len(rows)==len(leaves)>=2 and root["Sequential"]==rows and rows[0]["KeyHex"]=="" and re.fullmatch("[0-9a-f]{64}",root["PageSHA256"]),"actual native root profile/custody")
    root_keys=[bytes.fromhex(r["KeyHex"]) for r in rows]
    long_root_separators=sum(len(k)>=128 for k in root_keys[1:])
    require(long_root_separators>0,"actual native root lacks a long nonempty separator")
    require(root_keys==sorted(set(root_keys)) and [r["Index"] for r in rows]==list(range(len(rows))) and all(r["Kind"]==1 and r["Page"]==0 and r["PtrOffset"]==r["Offset"] and r["PtrLength"]>=0 for r in rows),"actual root descriptors/order")
    queries=set(expected)|deleted|{b"",b"0000",b"zzzz",b"long/B/"+b"p"*192+b"/"}
    actual_live=[];actual_dead=[];pointer=inline=tombstones=boundaries=0;all_keys=[];digests=set()
    for n,leaf in enumerate(leaves):
        require(leaf["RootIndex"]==n and leaf["Flags"]==0xf044 and leaf["Count"]==len(leaf["Keys"])>0 and re.fullmatch("[0-9a-f]{64}",leaf["SHA256"]) and leaf["SHA256"] not in digests,"actual native leaf profile/custody")
        digests.add(leaf["SHA256"])
        keys=[bytes.fromhex(x["KeyHex"]) for x in leaf["Keys"]]
        flags=[x["Flags"] for x in leaf["Keys"]]
        require([x["Index"] for x in leaf["Keys"]]==list(range(len(keys))) and keys==sorted(set(keys)) and all(len(k)==204 and k>=root_keys[n] and (n+1==len(rows) or k<root_keys[n+1]) for k in keys),"actual physical leaf keys/order/parent bounds")
        all_keys+=keys
        for k,f in zip(keys,flags):
            if f&TOMBSTONE:tombstones+=1;actual_dead.append(k)
            else:
                actual_live.append(k)
                if f&POINTER:pointer+=1
                else:inline+=1
        found=[]
        for i in range(16,len(keys)-1,16):
            if any(flags[j]&TOMBSTONE for j in (i-1,i,i+1)):continue
            shared=min(next((j for j,(a,b) in enumerate(zip(keys[i-1],keys[i])) if a!=b),204),
                       next((j for j,(a,b) in enumerate(zip(keys[i],keys[i+1])) if a!=b),204))
            if shared<128:continue
            idx=int(keys[i][-4:]);require(idx%2==0 and idx<=254,"actual logical even restart key")
            odd=keys[i][:-4]+f"{idx+1:04d}".encode();nul=keys[i]+b"\0"
            if any(q<root_keys[n] or (n+1<len(rows) and q>=root_keys[n+1]) for q in (odd,nul)):continue
            require(odd not in keys and nul not in keys and odd not in expected and nul not in expected,"independent boundary miss")
            found.append({"RestartIndex":i,"BeforeHex":keys[i-1].hex(),"RestartHex":keys[i].hex(),"AfterHex":keys[i+1].hex(),"SharedBytes":shared,"OddQueryHex":odd.hex(),"NULQueryHex":nul.hex(),"OddIndex":bisect.bisect_left(keys,odd),"NULIndex":bisect.bisect_left(keys,nul)})
            require(all(k in expected for k in keys[i-1:i+2]),"independent restart hit roster")
            queries|={odd,nul}
        require((leaf["Boundaries"] or [])==found,"native SearchLeaf boundary evidence vs independent lower bound")
        boundaries+=len(found)
    require(all_keys==sorted(set(all_keys)) and actual_live==sorted(expected) and set(actual_dead)<=deleted,"actual complete physical map inverse")
    require(g["Live"]==len(actual_live)==381 and g["Tombstones"]==tombstones and g["PointerLive"]==pointer>0 and g["InlineLive"]==inline>0 and g["LongBoundaries"]==boundaries>0,"actual real long boundary and value profile census")
    tags=[];seen_tags=set()
    require(len(rows)==len(leaves)==4,"different actual separator fixture geometry")
    for i in range(1,len(rows)):
        sep=root_keys[i]
        require(len(sep)>=128 and bytes.fromhex(leaves[i]["Keys"][0]["KeyHex"])==sep,"actual long separator tie")
        left=max((bytes.fromhex(x["KeyHex"]) for x in leaves[i-1]["Keys"] if not x["Flags"]&TOMBSTONE and root_keys[i-1]<=bytes.fromhex(x["KeyHex"])<sep),default=b"")
        right=sep+b"\0"
        require(left and (i+1==len(rows) or right<root_keys[i+1]),"missing actual neighboring separator route")
        for kind,target_key,child in (("left",left,i-1),("tie",sep,i),("right",right,i)):
            require(target_key not in seen_tags and bisect.bisect_right(root_keys,target_key)-1==child,"independent tagged root route")
            seen_tags.add(target_key)
            tags.append({"Boundary":i,"Kind":kind,"KeyHex":target_key.hex(),"ValueHex":expected.get(target_key,b"").hex(),"Nil":target_key not in expected,"Has":target_key in expected,"ChildSHA256":leaves[child]["SHA256"]})
    require(len(tags)==9 and all(not p["Nil"] for p in tags if p["Kind"]=="left"),"actual tagged route roster")
    native_search=[]
    for target_key in sorted(queries)+[bytes.fromhex(p["KeyHex"]) for p in tags]:
        i=bisect.bisect_right(root_keys,target_key)-1
        require(0<=i<len(rows),"independent native root search index")
        ref=dict(rows[i],KeyHex="")
        for method in ("get","has"):
            native_search.append({"KeyHex":target_key.hex(),"Method":method,"RootSHA256":root["PageSHA256"],"Found":True,"Ref":ref})
    for mode in native["Modes"]:
        require(mode["RootSearch"]==native_search,"actual direct original native root search differs from independent predecessor/descriptor")
        require(mode["Tagged"]==[{k:v for k,v in p.items() if k!="ChildSHA256"} for p in tags],"actual tagged native Get/Has differs from independent map")
        point=[{"KeyHex":k.hex(),"ValueHex":expected.get(k,b"").hex(),"Nil":k not in expected,"Has":k in expected} for k in sorted(queries)]
        require(mode["Points"]==point,"actual public native Get/Has differs from independent map")
        ranges=[("forward",sorted(expected)),("reverse",sorted(expected,reverse=True)),("long-B-forward",sorted(k for k in expected if k.startswith(b"long/B/"))),("long-B-reverse",sorted((k for k in expected if k.startswith(b"long/B/")),reverse=True))]
        for actual,(tag,ks) in zip(mode["Scans"],ranges,strict=True):
            require(actual["Tag"]==tag and actual["ErrorNil"] and actual["CloseNil"] and len(actual["Rows"])==len(ks),"actual native range status/count")
            for row,k in zip(actual["Rows"],ks,strict=True):
                require(row["KeyHex"]==k.hex() and row["ValueHex"]==expected[k].hex() and (not row["Nil"] or expected[k]==b""),"actual native copied range map; empty-copy nil marker explicitly observed")
        require(all(mode[k] is True for k in ("Close1","Close2","ClosedGet","ClosedHas","ClosedIterator")),"native close")
    return {"actual_native_root_search_observations":len(native_search)*len(native["Modes"]),"expected_generated_root_search_calls":len(native_search)*len(native["Modes"]),"tagged_routes":tags,"actual_tagged_query_keys":len(tags),"actual_root_rows":len(rows),"actual_long_root_separators":long_root_separators,"actual_distinct_leaf_pages":len(leaves),"actual_long_restart_boundaries":boundaries,"actual_live":len(expected),"actual_empty_live":95,"actual_tombstones":tombstones,"actual_pointer_live":pointer,"actual_inline_live":inline,"point_queries":len(queries),"point_hits":381,"point_misses":len(queries)-381,"expected_generated_search_calls":4*len(queries),"expected_generated_search_hits_at_least":4*381,"query_keys_hex":[k.hex() for k in sorted(queries)],"actual_native_two_modes_exact_reference":True}
if __name__=="__main__":
    require(len(sys.argv)==3,"expected distinct writer and native observer receipts")
    rp=Path(sys.argv[1]);np=Path(sys.argv[2]);require(rp!=np,"distinct receipts")
    reference,rpin=read(rp);native,npin=read(np)
    result=run(reference,native);result["reference"]=rpin;result["native"]=npin
    print(json.dumps(result,sort_keys=True,separators=(",",":")))
