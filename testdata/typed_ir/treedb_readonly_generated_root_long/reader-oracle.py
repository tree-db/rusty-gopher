#!/usr/bin/env python3
"""Private oracle/counter seam for authored long fixture.
The independent native checker must have already accepted original real
writer reference and native capture. Expected values aren't passed to Rust.
"""
import bisect,hashlib,json,re,sys
from pathlib import Path

def req(x,why):
    if not x:raise ValueError(why)
def read(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"noncanonical input")
    return p.read_bytes()
def write(p,b):
    req(p.is_absolute() and p.parent.resolve(strict=True)==p.parent and not p.exists() and not p.is_symlink(),"nonfresh output")
    with p.open("xb") as f:f.write(b)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def load_native(native,oracle):
    raw=read(native);n=json.loads(raw);o=json.loads(read(oracle))
    req(o["native"]==pin(raw) and o["actual_native_two_modes_exact_reference"] is True,"unjoined independent native proof")
    req(n["Schema"]=="TREEDB_AUTHORED_LONG381_NATIVE_V1" and [m["Verify"] for m in n["Modes"]]==[True,False],"native modes")
    req(o["actual_live"]==381 and o["actual_empty_live"]==95 and o["actual_long_restart_boundaries"]>0 and o["actual_distinct_leaf_pages"]>=2,"actual long fixture coverage")
    keys=[bytes.fromhex(k) for k in o["query_keys_hex"]]
    req(keys==sorted(set(keys)) and len(keys)==o["point_queries"] and keys[0]==b"","actual key-only query roster")
    req(all([p["KeyHex"] for p in m["Points"]]==o["query_keys_hex"] for m in n["Modes"]),"actual query inverse")
    req(len(o["tagged_routes"])==o["actual_tagged_query_keys"]==9 and all([p for p in m["Tagged"]]==[{k:v for k,v in x.items() if k!="ChildSHA256"} for x in o["tagged_routes"]] for m in n["Modes"]),"actual tagged query inverse")
    return n,o,keys
def expected_transcript(n):
    lines=[]
    def add(*x):lines.append(" ".join(str(y).lower() if isinstance(y,bool) else str(y) for y in x))
    for m in n["Modes"]:
        verify=m["Verify"];add("reader_open",verify,True)
        for p in m["Points"]:add("point",verify,p["KeyHex"],p["ValueHex"],p["Nil"],p["Has"])
        for t in m["Tagged"]:
            add("tagged_get",verify,t["Boundary"],t["Kind"],t["KeyHex"],t["ValueHex"],t["Nil"])
            add("tagged_has",verify,t["Boundary"],t["Kind"],t["KeyHex"],t["Has"])
        for scan in m["Scans"]:
            # Existing bounded Rust copied-value API owns Vec bytes rather
            # than Go nil slice identity. Get/Has nil distinction is exact;
            # scans compare actual copied bytes, not a new nil-copy claim.
            for row in scan["Rows"]:add("scan_row",verify,scan["Tag"],row["KeyHex"],row["ValueHex"])
            add("scan_done",verify,scan["Tag"],len(scan["Rows"]),scan["ErrorNil"],scan["CloseNil"])
        add("reader_closed",verify,m["Close1"],m["Close2"],m["ClosedGet"],m["ClosedHas"],m["ClosedIterator"])
    add("reader_done",True)
    return ("\n".join(lines)+"\n").encode()
def tagged_key_bytes(o):
    return ("".join(f'{p["Boundary"]}\t{p["Kind"]}\t{p["KeyHex"]}\n' for p in o["tagged_routes"])).encode()
def prepare(native,oracle,keysout,expectout,tagsout):
    n,o,keys=load_native(native,oracle)
    k=("\n".join(x.hex() for x in keys)+"\n").encode()
    expected=expected_transcript(n)
    write(keysout,k);write(expectout,expected);write(tagsout,tagged_key_bytes(o))
    return {"key_only":pin(k),"expected_transcript":pin(expected),"rows":len(expected.splitlines()),"points":len(keys)}
def verify_root(path,g):
    rows=read(path).decode("ascii").splitlines()
    req(rows and rows[0]=="RG_GENERATED_ROOT_ROWS_V1","actual root ledger schema")
    root=g["Root"];digest=root["PageSHA256"];count=root["Count"]
    # Only the two actual qualifying reader opens, one for each checksum
    # mode; independent negative controls have separate ledger paths.
    req(len(rows)==3+count and rows[1].split("\t")==["attempts","2"] and rows[2].split("\t")==["root",digest,str(count),"2",str(2*count),str(2*count)],"actual exact generated root construction/entry call/closure")
    for i,r in enumerate(root["Indexed"]):
        expected=[r["KeyHex"],r["Kind"],r["Page"],r["FileID"],r["Offset"],r["RawHint"],r["SubIndex"],r["PtrFileID"],r["PtrOffset"],r["PtrLength"]]
        req(rows[i+3].split("\t")==["row",digest,str(i)]+list(map(str,expected)),"actual generated original root row differs from native original root")
    return {"actual_root_rows":count,"actual_root_opens":2,"actual_generated_root_construction_attempts":2,"actual_generated_root_entry_calls":2*count,"actual_generated_root_pointer_calls":2*count,"all_rows_exact_native":True}
def expected_physical_leaf_search(g,keys):
    # Search returns physical row equality before public Get/Has filters
    # tombstones. Route each query using the independently native root
    # separators, then compute the exact physical per-leaf lower bound.
    leaves=g["Leaves"];rootkeys=[bytes.fromhex(x["KeyHex"]) for x in g["Root"]["Indexed"]]
    req(rootkeys==sorted(set(rootkeys)) and len(rootkeys)==len(leaves),"actual native root/leaf correspondence")
    ex={}
    for leaf in leaves:
        physical=[bytes.fromhex(x["KeyHex"]) for x in leaf["Keys"]]
        req(physical==sorted(set(physical)) and len(physical)==leaf["Count"] and leaf["SHA256"] not in ex,"actual native physical key roster")
        ex[leaf["SHA256"]]={"count":leaf["Count"],"search":0,"hit":0,"miss":0,"at_end":0,"physical":physical}
    for key in keys:
        idx=bisect.bisect_right(rootkeys,key)-1
        req(0<=idx<len(leaves),"independent query root route")
        row=ex[leaves[idx]["SHA256"]];physical=row["physical"]
        pos=bisect.bisect_left(physical,key);hit=pos<len(physical) and physical[pos]==key
        row["search"]+=4
        if hit:row["hit"]+=4
        else:
            row["miss"]+=4
            if pos==len(physical):row["at_end"]+=4
    return ex
def check_physical_search_oracle():
    # Neutral synthetic logical rows only; no database bytes are touched.
    # A queried tombstone is a physical match despite public absence.
    g={"Root":{"Indexed":[{"KeyHex":""},{"KeyHex":"63"}]},"Leaves":[
        {"SHA256":"left","Count":2,"Keys":[{"KeyHex":"61","Flags":0},{"KeyHex":"62","Flags":2}]},
        {"SHA256":"right","Count":1,"Keys":[{"KeyHex":"63","Flags":0}]}]}
    got=expected_physical_leaf_search(g,[b"a",b"b",b"bb",b"c",b"z"])
    req([got["left"][k] for k in ("search","hit","miss","at_end")]==[12,8,4,4] and
        [got["right"][k] for k in ("search","hit","miss","at_end")]==[8,4,4,4],"physical-search tombstone oracle self-check")
def o_tags(oracle):return [bytes.fromhex(x["KeyHex"]) for x in oracle["tagged_routes"]]
def verify_leaf(path,g,keys,oracle):
    rows=read(path).decode("ascii").splitlines()
    req(rows and rows[0]=="RG_GENERATED_KEYFLAGS_VALUES_SEARCH_V3\tpage_sha256\tpage_count\tpage_reads\tgenerated_calls\tdirect_alias_rows\tvalue_meta_calls\trevision_calls\tpacked_pointer_calls\texpected_packed_pointer_calls\tnonzero_revision_rows\tsearch_calls\texpected_search_calls\tsearch_hits\tsearch_misses\tsearch_at_end","actual leaf ledger schema")
    check_physical_search_oracle()
    tagged=o_tags(oracle)
    ex=expected_physical_leaf_search(g,keys+tagged)
    seen=set();search=hits=misses=at_end=decodes=calls=meta=rev=packed=direct=nonzero=0
    for line in rows[1:]:
        label,digest,count,reads,used,alias,m,v,p,e,z,t,q,h,w,j=line.split("\t")
        c,n,k,a,m,v,p,e,z,t,q,h,w,j=map(int,(count,reads,used,alias,m,v,p,e,z,t,q,h,w,j))
        req(label=="page" and digest in ex and digest not in seen and c==ex[digest]["count"] and n>0 and k==c*n==m==v and 0<=a<=k and 0<=p==e<=k and 0<=z<=k and t==q==ex[digest]["search"] and h==ex[digest]["hit"] and w==ex[digest]["miss"] and j==ex[digest]["at_end"] and h+w==t and 0<=j<=w,"actual generated leaf page/point route mismatch")
        seen.add(digest);search+=t;hits+=h;misses+=w;at_end+=j;decodes+=n;calls+=k;meta+=m;rev+=v;packed+=p;direct+=a;nonzero+=z
    req(seen==set(ex) and search==oracle["expected_generated_search_calls"]+4*len(tagged) and hits==sum(row["hit"] for row in ex.values()) and hits>=oracle["expected_generated_search_hits_at_least"]+4*sum(p["Has"] for p in oracle["tagged_routes"]) and misses==search-hits and at_end>0 and direct>0 and packed>0 and nonzero>0,"actual full long reader generated coverage")
    return {"actual_distinct_leaf_pages":len(seen),"actual_search_calls":search,"actual_search_hits":hits,"actual_search_misses":misses,"actual_search_at_end":at_end,"actual_physical_search_hits":hits,"public_live_hit_calls":oracle["expected_generated_search_hits_at_least"]+4*sum(p["Has"] for p in oracle["tagged_routes"]),"base_search_calls":oracle["expected_generated_search_calls"],"tagged_search_calls":4*len(tagged),"actual_page_decodes":decodes,"actual_generated_key_calls":calls,"actual_value_meta_calls":meta,"actual_revision_calls":rev,"actual_packed_pointer_calls":packed,"actual_direct_alias":direct,"actual_nonzero_revision_rows":nonzero,"exact_native_route_counts":True}
def verify_tagged_routes(path,g,o):
    rows=read(path).decode("ascii").splitlines()
    req(rows and rows[0]=="RG_ROOT_TAGGED_ROUTE_V1","actual tagged route schema")
    rootkeys=[bytes.fromhex(r["KeyHex"]) for r in g["Root"]["Indexed"]]
    leaves=g["Leaves"];expected=[]
    for verify in ("true","false"):
        for route in o["tagged_routes"]:
            key=bytes.fromhex(route["KeyHex"]);i=bisect.bisect_right(rootkeys,key)-1
            req(0<=i<len(leaves) and i==(route["Boundary"]-1 if route["Kind"]=="left" else route["Boundary"]) and route["ChildSHA256"]==leaves[i]["SHA256"],"independent tagged physical route inverse")
            for method in ("get","has"):
                expected.append(["route",verify,method,str(route["Boundary"]),route["Kind"],route["KeyHex"],route["ChildSHA256"]])
    req([line.split("\t") for line in rows[1:]]==expected and len(expected)==36,"actual tagged generated point-search route mismatch")
    return {"actual_tagged_queries":len(o["tagged_routes"]),"actual_get_routes":len(expected)//2,"actual_has_routes":len(expected)//2,"actual_total_routes":len(expected),"exact_independent_native_geometry_routes":True}
def verify_root_search(path,n,o,keys):
    rows=read(path).decode("ascii").splitlines()
    req(rows and rows[0]=="RG_GENERATED_POINT_ROOT_SEARCH_V1","actual generated root point search ledger schema")
    expected=[]
    schedule=[(0,"base",k.hex()) for k in keys]+[(t["Boundary"],t["Kind"],t["KeyHex"]) for t in o["tagged_routes"]]
    for mode in n["Modes"]:
        g=mode["Geometry"];root=g["Root"];rootkeys=[bytes.fromhex(r["KeyHex"]) for r in root["Indexed"]]
        native=mode["RootSearch"]
        req(len(native)==2*len(schedule),"actual native root search observation census")
        k=0
        for boundary,kind,keyhex in schedule:
            target=bytes.fromhex(keyhex);i=bisect.bisect_right(rootkeys,target)-1
            req(0<=i<len(rootkeys),"independent exact root predecessor")
            ref=dict(root["Indexed"][i],KeyHex="")
            for method in ("get","has"):
                row=native[k];k+=1
                req(row=={"KeyHex":keyhex,"Method":method,"RootSHA256":root["PageSHA256"],"Found":True,"Ref":ref},"actual direct original native root search inverse")
                fields=[ref["Kind"],ref["Page"],ref["FileID"],ref["Offset"],ref["RawHint"],ref["SubIndex"],ref["PtrFileID"],ref["PtrOffset"],ref["PtrLength"]]
                expected.append(["root-search",str(mode["Verify"]).lower(),method,str(boundary),kind,keyhex,root["PageSHA256"],str(i),"true"]+list(map(str,fields)))
    req([line.split("\t") for line in rows[1:]]==expected and len(expected)==o["expected_generated_root_search_calls"]==o["actual_native_root_search_observations"],"actual generated original root search index/descriptor/pointer inverse")
    return {"actual_root_search_calls":len(expected),"actual_root_search_pointer_calls":len(expected),"actual_native_direct_root_search_observations":len(expected),"actual_base_root_search_calls":4*len(keys),"actual_tagged_root_search_calls":4*len(o["tagged_routes"]),"all_actual_generated_root_search_rows_equal_native":True}
def verify(native,oracle,keysfile,expectfile,tagsfile,stdout,stderr,status,rootledger,leafledger,routeledger,rootsearchledger):
    n,o,keys=load_native(native,oracle)
    req(read(keysfile)==("\n".join(x.hex() for x in keys)+"\n").encode() and read(expectfile)==expected_transcript(n) and read(tagsfile)==tagged_key_bytes(o),"private actual expected inverse")
    req(read(status)==b"0\n" and read(stdout)==b"" and read(stderr)==read(expectfile),"actual Go-free integrated long reader different from native")
    g=n["Modes"][0]["Geometry"]
    actual=read(stderr).splitlines();base=[line for line in actual if not line.startswith((b"tagged_get ",b"tagged_has "))]
    req(len(actual)-len(base)==36,"actual tagged result rows")
    return {"actual_rows_equal":len(actual),"actual_base_rows_equal":len(base),"actual_status":0,"tagged":verify_tagged_routes(routeledger,g,o),"root_search":verify_root_search(rootsearchledger,n,o,keys),"root":verify_root(rootledger,g),"leaf":verify_leaf(leafledger,g,keys,o),"root_ledger":pin(read(rootledger)),"leaf_ledger":pin(read(leafledger))}
if __name__=="__main__":
    mode=sys.argv[1];p=[Path(x) for x in sys.argv[2:]]
    req(mode in ("prepare","verify"),"unknown qualification phase")
    print(json.dumps(prepare(*p) if mode=="prepare" else verify(*p),sort_keys=True,separators=(",",":")))
