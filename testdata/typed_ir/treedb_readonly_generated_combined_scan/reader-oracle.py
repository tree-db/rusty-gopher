#!/usr/bin/env python3
"""Private combined range reader oracle. Independent native geometry and
observations; no expected digest/value or private ledger enters the binary.
"""
import base64,bisect,hashlib,importlib.util,json,stat,sys
from pathlib import Path
PRIOR="testdata/typed_ir/treedb_readonly_generated_root_long/reader-oracle.py"
PRIOR_SHA="a79325837e393122bc2b8e8199855eaf90dd39d8f6830b5706427f03288596e0"
def req(x,msg):
    if not x:raise ValueError(msg)
def raw(path):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"noncanonical private evidence")
    return path.read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def prior(repo):
    p=repo/PRIOR
    req(sha(raw(p))==PRIOR_SHA,"different previously qualified root reader oracle")
    sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location("qualified_root_reader_oracle",p)
    mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    req(sha(raw(p))==PRIOR_SHA,"changed previous oracle")
    return mod
def physical(g,proofp,checkedp):
    b=raw(proofp);proof=json.loads(b);gate=json.loads(raw(checkedp))
    req(proof["Schema"]=="TREEDB_ORIGINAL_COMBINED_LEAF_NATIVE_V1" and proof["Geometry"]==g and gate["proof_sha256"]==sha(b) and gate["actual_key_calls"]==gate["actual_valid"]+gate["actual_errors"] and gate["actual_scratch_growth"]>0 and gate["actual_adjacent_scratch_reuse"]>0 and gate["actual_owned_copy"] and gate["base_geometry_inverse"],"different independently checked native state/geometry")
    req(len(proof["Pages"])==len(g["Leaves"])==len(g["Root"]["Indexed"])==4,"different native actual range pages")
    wanted=2*sum(l["Count"] for l in g["Leaves"])+4*sum(len(p["Restarts"]) for p in proof["Pages"])+8*len(proof["Pages"])+4
    req(gate["actual_key_calls"]==wanted and gate["actual_valid"]==wanted-len(proof["Pages"]) and gate["actual_errors"]==len(proof["Pages"]) and gate["actual_inits"]==len(proof["Pages"])+4,"native direct state schedule inverse")
    refs=[];by_digest={}
    for i,(p,l,r) in enumerate(zip(proof["Pages"],g["Leaves"],g["Root"]["Indexed"])):
        data=base64.b64decode(p["Data"],validate=True);digest=sha(data);c=l["Count"]
        ref=p["Ref"];log=ref["Log"]
        req(p["RootIndex"]==l["RootIndex"]==i and len(data)==4096 and digest==l["SHA256"] and digest not in by_digest and c==int.from_bytes(data[14:16],"little") and l["Flags"]==int.from_bytes(data[12:14],"little")==0xf044,"different physical checked leaf")
        req((ref["Kind"],ref["Page"],log["FileID"],log["Offset"],log["RecordLengthHint"],log["SubIndex"])==(r["Kind"],r["Page"],r["FileID"],r["Offset"],r["RawHint"],r["SubIndex"]),"different actual original indexed ref")
        # Read the independently native physical page geometry. Don't
        # reconstruct an accepted reader key or provide expected bytes to Rust.
        keydir=16;flags=16+4*c;prefix=flags+c;rev=prefix+2*c
        req(rev+8*c<=4096,"invalid checked native directory")
        direct=empty=scratch=packed=nonzero=0
        for ix,k in enumerate(l["Keys"]):
            at=int.from_bytes(data[keydir+2*ix:keydir+2*ix+2],"little")
            end=int.from_bytes(data[keydir+2*(ix+1):keydir+2*(ix+1)+2],"little") if ix+1<c else len(data)
            pre=int.from_bytes(data[prefix+2*ix:prefix+2*ix+2],"little")
            f=data[flags+ix]
            req(k["Index"]==ix and k["Flags"]==f and at<=end<=len(data) and len(bytes.fromhex(k["KeyHex"]))==pre+end-at,"different actual native scalar geometry")
            if pre: scratch+=1
            elif end>at: direct+=1
            else: empty+=1
            packed+=int(bool(f&1) and not bool(f&2))
            nonzero+=int(any(data[rev+8*ix:rev+8*ix+8]))
        req(direct+empty+scratch==c,"native key geometry row sum")
        row={"digest":digest,"count":c,"direct":direct,"scratch":scratch,"empty":empty,"packed":packed,"nonzero":nonzero,"raw_ref":[r[k] for k in ("FileID","Offset","RawHint","SubIndex")]}
        refs.append(row);by_digest[digest]=row
    return refs,by_digest
def schedule(n,refs):
    out=[];counts={x["digest"]:0 for x in refs}
    for mode in n["Modes"]:
        g=mode["Geometry"]
        roots=[bytes.fromhex(r["KeyHex"]) for r in g["Root"]["Indexed"]]
        req(roots==sorted(set(roots)) and roots[0]==b"" and len(roots)==len(refs),"independent native range roots")
        start=bisect.bisect_right(roots,b"long/B/")-1;stop=bisect.bisect_left(roots,b"long/C/")
        req(0<=start<stop<=len(refs),"independent actual bounded range interval")
        tags=[("forward",list(range(len(refs)))),("reverse",list(reversed(range(len(refs))))),("long-B-forward",list(range(start,stop))),("long-B-reverse",list(reversed(range(start,stop))))]
        req([s["Tag"] for s in mode["Scans"]]==[tag for tag,_ in tags],"different actual native public scan schedule")
        for tag,indices in tags:
            selected=[refs[i] for i in indices]
            out.append((str(mode["Verify"]).lower(),tag,selected))
            for row in selected:counts[row["digest"]]+=1
    return out,counts
def scan_ledger(path,schedule_rows):
    lines=raw(path).decode("ascii").splitlines()
    req(lines and lines[0]=="RG_GENERATED_COMBINED_RANGE_V1","actual combined state ledger schema")
    states=len(schedule_rows);inits=sum(len(rows) for _,_,rows in schedule_rows)
    req(lines[1].split("\t")==["attempts",str(states),str(inits)],"actual constructor/init attempted census")
    at=2;calls=direct=scratch=empty=growth=reuse=mutated=0
    for verify,tag,rows in schedule_rows:
        state_id=str(at-2)
        req(lines[at].split("\t")==["state",state_id,verify,tag],"actual retained state/scan tag order")
        at+=1
        for row in rows:
            digest=row["digest"];count=row["count"]
            req(lines[at].split("\t")==["init",state_id,digest]+list(map(str,row["raw_ref"]))+[str(count),"false"],"actual retained state/physical child ref order")
            at+=1
            fields=lines[at].split("\t");at+=1
            req(fields[:4]==["page",state_id,digest,str(count)] and len(fields)==10,"actual combined page ledger")
            d,s,g,r,m,e=map(int,fields[4:])
            req((d,s,e)==(row["direct"],row["scratch"],row["empty"]) and d+s+e==count and 0<=g<=s and 0<=r<=s and 0<=m<=count,"actual original direct/scratch/growth/reuse/mutated view receipt")
            calls+=count;direct+=d;scratch+=s;empty+=e;growth+=g;reuse+=r;mutated+=m
    req(at==len(lines) and states==8 and inits>0 and calls>0 and direct>0 and scratch>0 and growth>0 and reuse>0 and mutated>0,"missing measured original combined state transition coverage")
    return {"actual_combined_states":states,"actual_combined_init_attempts":inits,"actual_combined_calls":calls,"actual_combined_direct":direct,"actual_combined_scratch":scratch,"actual_combined_empty_direct":empty,"actual_combined_growth":growth,"actual_combined_reuse":reuse,"actual_prior_generated_view_mutation_witnesses":mutated,"exact_native_range_page_order":True}
def verify_leaf(path,pmod,g,keys,oracle,native_rows,range_reads):
    rows=raw(path).decode("ascii").splitlines()
    req(rows[0]=="RG_GENERATED_KEYFLAGS_VALUES_SEARCH_V4\tpage_sha256\tpage_count\tpage_reads\tgenerated_calls\tdirect_alias_rows\tvalue_meta_calls\trevision_calls\tpacked_pointer_calls\texpected_packed_pointer_calls\tnonzero_revision_rows\tsearch_calls\texpected_search_calls\tsearch_hits\tsearch_misses\tsearch_at_end\tcombined_calls","actual split leaf ledger schema")
    pmod.check_physical_search_oracle()
    expected=pmod.expected_physical_leaf_search(g,keys+pmod.o_tags(oracle))
    seen=set();sums={k:0 for k in ("page_decodes","point_key_calls","combined_calls","meta_calls","revision_calls","packed_calls","direct_alias","nonzero_revisions","search_calls","search_hits","search_misses","search_at_end")}
    for line in rows[1:]:
        label,digest,*numbers=line.split("\t")
        c,n,k,a,m,v,p,e,z,t,q,h,w,j,u=map(int,numbers)
        req(label=="page" and digest in expected and digest not in seen,"actual unique physical leaf")
        seen.add(digest);row=native_rows[digest];point=expected[digest];range_count=range_reads[digest]
        req(c==row["count"]==point["count"] and n==point["search"]+range_count and k==point["search"]*c and u==range_count*c and k+u==m==v==c*n and a==row["direct"]*n and p==e==row["packed"]*n and z==row["nonzero"]*n and t==q==point["search"] and h==point["hit"] and w==point["miss"] and j==point["at_end"],"actual split point/range/original metadata and physical search counts differ")
        for name,value in zip(sums,(n,k,u,m,v,p,a,z,t,h,w,j)):sums[name]+=value
    req(seen==set(expected) and sums["search_calls"]==oracle["expected_generated_search_calls"]+4*len(oracle["tagged_routes"]) and sums["combined_calls"]>0 and sums["point_key_calls"]>0 and sums["search_at_end"]>0,"missing actual distinct point/range generated work")
    return sums
def verify(repo,native,oracle,proof,checked,keysfile,expectfile,tagsfile,stdout,stderr,status,rootledger,leafledger,routeledger,rootsearchledger,scanledger):
    p=prior(repo);n,o,keys=p.load_native(native,oracle)
    req(raw(keysfile)==("\n".join(k.hex() for k in keys)+"\n").encode() and raw(expectfile)==p.expected_transcript(n) and raw(tagsfile)==p.tagged_key_bytes(o),"actual private native expected inverse")
    req(raw(status)==b"0\n" and raw(stdout)==b"" and raw(stderr)==raw(expectfile),"actual complete native reader mismatch")
    g=n["Modes"][0]["Geometry"];req(all(mode["Geometry"]==g for mode in n["Modes"]),"different physical native geometry between modes")
    refs,by_digest=physical(g,proof,checked);scheduled,range_reads=schedule(n,refs)
    scans=scan_ledger(scanledger,scheduled);leaf=verify_leaf(leafledger,p,g,keys,o,by_digest,range_reads)
    req(scans["actual_combined_calls"]==leaf["combined_calls"] and leaf["meta_calls"]==leaf["point_key_calls"]+leaf["combined_calls"],"cross-ledger original generated key authority")
    return {"actual_reader_rows_equal":len(raw(stderr).splitlines()),"actual_status":0,"root":p.verify_root(rootledger,g),"root_search":p.verify_root_search(rootsearchledger,n,o,keys),"tagged":p.verify_tagged_routes(routeledger,g,o),"leaf":leaf,"range":scans,"raw_private_ledger_not_published":True}
if __name__=="__main__":
    print(json.dumps(verify(*(Path(x) for x in sys.argv[1:])),sort_keys=True,separators=(",",":")))
