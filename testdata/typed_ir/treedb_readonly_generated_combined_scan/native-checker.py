#!/usr/bin/env python3
"""Private independent combined-leaf native observation checker.
No database access, code generation, network or source modification.
"""
import base64
import hashlib
import importlib.util
import json
import sys
from pathlib import Path

BASE_SHA="9d4e506b5fcc309a2dcf4c6f389d8e6f7ec7013af8c04331bbf827a7b5ecb4ec"
def req(x,msg):
    if not x: raise ValueError(msg)
def read(path):
    p=Path(path)
    req(p.is_absolute() and not p.is_symlink() and p.resolve(strict=True)==p and p.is_file(),"nonphysical private input")
    return p.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def boolean(s):
    req(s in ("true","false"),"invalid observed boolean")
    return s=="true"
def u16(b,i):return int.from_bytes(b[i:i+2],"little")
def proof(basep,referencep,base_nativep,proofp,stderrp):
    bp=Path(basep);req(sha(read(bp))==BASE_SHA,"different base independent checker")
    sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location("prior_native_exact_checker",bp)
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    nraw=read(base_nativep)
    native=json.loads(nraw);reference=json.loads(read(referencep))
    module.run(reference,native)
    req(sha(read(bp))==BASE_SHA,"changed prior checker")
    raw=read(proofp);new=json.loads(raw)
    req(new["Schema"]=="TREEDB_ORIGINAL_COMBINED_LEAF_NATIVE_V1" and new["Geometry"]==native["Modes"][0]["Geometry"],"different fresh native geometry")
    g=new["Geometry"];roots=g["Root"]["Indexed"];leaves=g["Leaves"];pages=new["Pages"]
    req(len(pages)==len(leaves)==len(roots)==4,"different physical page roster")
    req(sum(l["Count"] for l in leaves)==381 and all(l["Count"]>0 for l in leaves) and sum(len(l["Boundaries"]) for l in leaves)>0,"different fresh physical coverage")
    decoded=[]
    for ix,(p,r,l) in enumerate(zip(pages,roots,leaves)):
        b=base64.b64decode(p["Data"],validate=True)
        ref={"Kind":r["Kind"],"Page":r["Page"],"Log":{"FileID":r["FileID"],"Offset":r["Offset"],"RecordLengthHint":r["RawHint"],"SubIndex":r["SubIndex"]}}
        req(p["RootIndex"]==ix and p["Ref"]==ref and len(b)==4096 and sha(b)==l["SHA256"] and u16(b,12)==0xf044 and u16(b,14)==l["Count"],"different actual native page/ref")
        req(p["Restarts"]==[x["RestartIndex"] for x in l["Boundaries"]],"different physical restart roster")
        count=l["Count"];key_roster=[];previous=b""
        for i,row in enumerate(l["Keys"]):
            start=u16(b,16+2*i);end=u16(b,16+2*(i+1)) if i+1<count else len(b)
            flag=b[16+4*count+i];prefix=u16(b,16+5*count+2*i)
            req(16+15*count<=start<=end<=4096 and prefix<=len(previous) and (i%16!=0 or prefix==0),"actual raw geometry invalid")
            independent=previous[:prefix]+b[start:end]
            req(independent.hex()==row["KeyHex"] and flag==row["Flags"] and len(independent)==204 and row["Index"]==i,"independent actual raw key/flag differs")
            req(independent in {bytes.fromhex(x["KeyHex"]) for x in reference["Rows"]},"actual key missing from independent reference")
            key_roster.append((independent.decode("ascii"),flag,prefix,start))
            previous=independent
        decoded.append(key_roster)
    rows=read(stderrp);req(rows.endswith(b"\n"),"truncated native observations")
    lines=rows.decode("ascii").splitlines()
    at=0;growth=reuse=direct=scratch=errors=0
    state=None
    def take(kind,tag,root,fields):
        nonlocal at
        req(at<len(lines),"missing native observation")
        parts=lines[at].split(" ");at+=1
        req(len(parts)==fields and parts[:3]==[kind,tag,str(root)],"different observation kind/order/width")
        return parts
    def init(tag,root,fresh,same):
        nonlocal state
        a=take("combined-init",tag,root,16)
        ok,enil,valid,kv,ks=map(boolean,a[3:8]);idx,count,bcap,acap=map(int,a[8:12]);ss,olddata,newdata,current=map(boolean,a[12:16])
        req(ok and enil and valid and newdata and count==len(decoded[root]),"original init result/data")
        if fresh:
            req(not kv and not ks and idx==0 and bcap==acap==0 and not ss and not olddata and not current,"fresh original state not zero")
            state={"index":0,"valid":False,"inscratch":False,"keylen":0,"keycap":0,"scratchlen":0,"scratchcap":0}
        elif same:
            req(state is not None and kv==state["valid"] and ks==state["inscratch"] and idx==state["index"] and bcap==acap==state["scratchcap"] and ss==(bcap>0) and olddata and current==state["valid"],"same ref failed original retained state")
        else:
            req(state is not None and not kv and not ks and idx==0 and bcap==acap==state["scratchcap"] and ss==(bcap>0) and not olddata and not current,"different ref did not reset page/preserve scratch")
            state.update(index=0,valid=False,inscratch=False,keylen=0,keycap=0)
    def key(tag,root,i):
        nonlocal state,growth,reuse,direct,scratch,errors
        a=take("combined-key",tag,root,26)
        req(int(a[3])==i,"different actual index")
        text=a[4];flag=int(a[5]);enil,corrupt,nil,valid,kv,ks=map(boolean,a[6:12])
        idx,count,klen,kcap,blen,bcap,alen,acap=map(int,a[12:20])
        ss,dp,sp,cur,data,retained=map(boolean,a[20:26])
        req(state is not None and valid and count==len(decoded[root]) and data and retained and blen==state["scratchlen"] and bcap==state["scratchcap"] and 0<=alen<=acap and acap>=bcap and ss==(bcap>0 and bcap==acap),"actual native retained scratch/data evidence")
        if i==count:
            req(not enil and corrupt and nil and text=="-" and flag==0 and not dp and not sp and not cur and (kv,ks,idx,klen,kcap,alen,acap)==(state["valid"],state["inscratch"],state["index"],state["keylen"],state["keycap"],state["scratchlen"],state["scratchcap"]),"actual ordinary OOR/state result")
            errors+=1;return
        want,wflag,prefix,start=decoded[root][i]
        req(enil and not corrupt and not nil and kv and idx==i and text==want and flag==wflag and klen==len(want) and cur and dp==(prefix==0) and sp==(prefix!=0) and ks==(prefix!=0),"native original key/flags or backing mismatch")
        if prefix==0:
            req(kcap==len(base64.b64decode(pages[root]["Data"]))-start,"different actual native direct key cap")
            direct+=1
        else:
            req(kcap==acap and alen==klen,"actual native reconstructed scratch length/cap")
            scratch+=1
        if acap>bcap:
            req(not ss and acap>=klen,"actual growth not distinct")
            growth+=1
        if state["valid"] and state["inscratch"] and state["index"]+1==i and prefix>0 and ss and bcap>=klen:
            reuse+=1
        state={"index":idx,"valid":kv,"inscratch":ks,"keylen":klen,"keycap":kcap,"scratchlen":alen,"scratchcap":acap}
    for root,p in enumerate(pages):
        count=len(decoded[root]);init("fresh",root,True,False)
        for i in range(count):key("forward",root,i)
        for i in range(count-1,-1,-1):key("reverse",root,i)
        for r in p["Restarts"]:
            for i in (r-1,r,r+1,r+1):key("restart",root,i)
        for i in (0,0,count-1,1,count-1,count-1,0,count):key("seek",root,i)
    init("cross-first",0,True,False);key("cross-first",0,1)
    init("cross-same",0,False,True);key("cross-same",0,1)
    init("cross-next",1,False,False);key("cross-next",1,1)
    init("cross-return",0,False,False);key("cross-return",0,1)
    req(at+1==len(lines) and lines[at]=="combined-cross-copy true true","cross-page owned copy or excess observation")
    wanted_calls=2*sum(l["Count"] for l in leaves)+4*sum(len(p["Restarts"]) for p in pages)+8*len(pages)+4
    wanted_inits=len(pages)+4
    req(direct+scratch+errors==wanted_calls and errors==len(pages) and len(lines)==wanted_calls+wanted_inits+1 and growth>0 and reuse>0,"actual fresh observation census/growth/reuse")
    # Do not assume growth/reuse occurred: report measured positive/zero.
    out={"schema":"TREEDB_COMBINED_LEAF_NATIVE_CHECK_V1","actual_key_calls":direct+scratch+errors,"actual_valid":direct+scratch,"actual_errors":errors,"actual_inits":wanted_inits,"actual_direct_alias":direct,"actual_scratch_alias":scratch,"actual_scratch_growth":growth,"actual_adjacent_scratch_reuse":reuse,"actual_owned_copy":True,"base_geometry_inverse":True,"proof_sha256":sha(raw),"stderr_sha256":sha(rows)}
    return out
if __name__=="__main__":
    req(len(sys.argv)==6,"expected five exact private input paths")
    print(json.dumps(proof(*sys.argv[1:]),sort_keys=True,separators=(",",":")))
