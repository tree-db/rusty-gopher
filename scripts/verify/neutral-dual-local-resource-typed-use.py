#!/usr/bin/env python3
"""Independent selected neutral original typed-use receipt comparator.

Consumes the exact completed E ordinary resource-use receipt, not a new
schema or a substitute source admission. The final actual physical
emitter receipt checker must independently rejoin these observed typed
function/instance/Place/SSA identities to the emitted wrappers,
hand snapshots, actual callbacks, generated owner/borrower bodies and
original error root loads. No process execution.
"""
import hashlib
import json
from pathlib import Path
import stat

SCHEMA="go2rust-ordinary-local-resource-use/v1"
CATALOG="catalog/inventory.go"
READER="blocksource/read.go"
PREFIX="example.invalid/dualparcel"
SOURCE_SHAS={"baseline":"924b7b75c8781df4424d4a3f13207db32a2672cebc24a3ca4f583e72032bf492",
             "revised":"a7f8350d9c6ea73f64ef78c6aa426413fd35b650d9e12a651650e4ac154c826e"}
READER_SHA="2f228945bb851a5171985f0c0389afb13a35499314776e43b84342877ddb373b"
OPERATIONS={
    "reader_open":("reader","construct_checked","OpenBlocks",["string","int64"],["fresh_resource_pointer","checked_error"]),
    "reader_verify":("reader","operation_void","EnableCheck",["bool"],[]),
    "reader_count":("reader","operation","Blocks",[],["uint64"]),
    "reader_get":("reader","read_view","ReadBlock",["uint64"],["borrowed_readonly_bytes","checked_error"]),
    "reader_close":("reader","retire","Close",[],["checked_error"]),
    "construct":("inventory","construct","newInventory",["bool"],["fresh_resource_pointer"]),
    "scan":("inventory","operation","scan",["string"],["checked_error"]),
    "contains":("inventory","operation","contains",["uint32","uint64"],["bool"]),
    "retire":("inventory","retire","close",[],["checked_error"]),
}
CALLBACKS={"parse_id":("parseParcelName",["string"],["uint32","bool"]),
           "decode_id":("decodeParcelID",["uint32"],["uint32","uint32"]),
           "keep_tag":("keepTag",["uint32","string"],["bool"])}
# Original lexical calls only, not runtime invocation counts. Keep the
# repeated direct contains sites: their actual source/IR owner identity
# is independently required, not inferred from one borrower call.
CALLS=[
    ("reader_open","Probe","blocksource.OpenBlocks(blockPath, 16)"),
    ("reader_verify","Probe","r.EnableCheck(true)"),
    ("reader_count","Probe","r.Blocks()"),
    ("reader_get","inspectBlock","r.ReadBlock(block)"),
    ("reader_close","Probe","r.Close()"),
    ("construct","Probe","newInventory(true)"),
    ("scan","Probe","s.scan(firstDir)"),
    ("scan","Probe","s.scan(secondDir)"),
    ("contains","inspectBlock","s.contains(id, uint64(view[0]))"),
    ("contains","Probe","s.contains(12, 5)"),
    ("contains","Probe","s.contains(12, 6)"),
    ("contains","Probe","s.contains(34, 9)"),
    ("contains","Probe","s.contains(34, 10)"),
    ("contains","Probe","s.contains(112, 5)"),
    ("contains","Probe","s.contains(112, 6)"),
    ("contains","Probe","s.contains(134, 9)"),
    ("contains","Probe","s.contains(134, 10)"),
    ("retire","Probe","s.close()"),
]
FORWARDS=[
    ("Probe","inspectPair","inspectPair(r, s, 12, count)"),
    ("Probe","inspectPair","inspectPair(r, s, 34, count)"),
    ("Probe","inspectPair","inspectPair(r, s, 112, count)"),
    ("Probe","inspectPair","inspectPair(r, s, 134, count)"),
    ("inspectPair","inspectBlock","inspectBlock(r, s, id, count-1)"),
]
SITE_KEYS={"role","mode","id","function","instance","target","target_instance","block","index","go_span",
           "go_file","go_sha256","receiver_index"}
RECEIVER_KEYS={"receiver_symbol","receiver_value","receiver_place"}
FORWARD_KEYS={"function","instance","target","target_instance","block","index","argument","from_symbol","to_symbol",
              "sample","place","load_index","go_span","go_file","go_sha256"}
SHARED_KEYS={"function","instance","target","target_instance","block","index","outer_argument","local_argument",
             "outer_from_symbol","local_from_symbol","outer_to_symbol","local_to_symbol","outer_sample","local_sample",
             "outer_place","local_place","outer_load_index","local_load_index","go_span","go_file","go_sha256"}
GUARD_KEYS={"block","error_block","success_block","error_symbol","error_place","guard_place",
            "error_store","guard_load","guard_test","go_span"}
OWNER_KEYS={"id","kind","package","type","named_type","pointer_type","owner_function","owner_instance","owner_local",
            "constructor_block","constructor_index","constructor_store","retire_block","retire_index","retire_store",
            "sites","forwards","callbacks","callback_demands","callback_sites","borrowed_views"}
VIEW_KEYS={"function","instance","block","index","go_span","go_file","go_sha256",
           "view_symbol","error_symbol","view_place","view_store","error_store","visible_only","uses"}
VIEW_USE_KEYS={"kind","block","index","load_block","load_index","value","header_place","go_span"}
CALLBACK_KEYS={"role","id","signature_sha256","function","instance"}
DEMAND_KEYS={"owner_instance","target_instance","caller_id","target_id","signature_sha256",
             "go_file","go_sha256","start","end","call_sha256"}


def require(condition,detail):
    if not condition:
        raise RuntimeError(detail)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def object_keys(row,keys):
    require(type(row) is dict and set(row)==keys,"different exact typed ordinary receipt keys")


def positive(row,*fields):
    require(all(type(row[x]) is int and row[x]>0 for x in fields),"different actual positive typed identity")


def nonnegative(row,*fields):
    require(all(type(row[x]) is int and row[x]>=0 for x in fields),"different actual typed instruction coordinate")


def sid(spec,mode,name):
    if mode in ("construct","construct_checked","callback"):
        return "go.func/v1:"+spec["package"]+"#"+name
    return "go.method/v1:"+spec["package"]+"#"+spec["type"]+"."+name


def abi(mode,spec,args,results):
    owner="" if mode=="callback" else spec["package"]+"#"+spec["type"]
    domain="go.local-resource-callback-abi/v1" if mode=="callback" else "go.local-resource-operation-abi/v1"
    return sha(json.dumps({"domain":domain,"mode":mode,"owner":owner,"args":args,"results":results},
                          ensure_ascii=False,separators=(",",":")).encode("utf-8"))


def unique_span(raw,text):
    b=text.encode("ascii")
    start=raw.find(b)
    require(start>=0 and raw.find(b,start+len(b))<0,"different unique original lexical source anchor: "+text)
    return start,start+len(b)


def location(row):
    return row["function"],row["instance"],row["block"],row["index"]


def use_span(span,raw,file_ids,path):
    object_keys(span,{"File","Start","End"})
    positive(span,"File")
    nonnegative(span,"Start","End")
    require(span["Start"]<span["End"]<=len(raw),"invalid actual physical half-open source span")
    old=file_ids.setdefault(path,span["File"])
    require(old==span["File"] and len(set(file_ids.values()))==len(file_ids),
            "different actual source file identity")
    return span["Start"],span["End"]


def anchored_row(row,raw,digest,file_ids,expected):
    require(row["go_file"]==CATALOG and row["go_sha256"]==digest,
            "different exact original caller physical source")
    bounds=use_span(row["go_span"],raw,file_ids,CATALOG)
    require(bounds in expected,"unrecognized actual original caller physical span")
    return bounds


def physical_source(source,relative):
    p=Path(source)/relative
    require(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),
            "different canonical actual original source file")
    require(p.stat().st_size<1024*1024,"oversized actual original neutral source")
    return p.read_bytes()


def verify_use(source,variant,input_manifest,receipt):
    require(variant in SOURCE_SHAS,"different original source variant")
    raw=physical_source(source,CATALOG)
    require(sha(raw)==SOURCE_SHAS[variant] and sha(physical_source(source,READER))==READER_SHA,
            "different original exact neutral caller/readonly implementation source")
    object_keys(receipt,{"schema","owners","nested_normal_lifetime","shared_forwards"})
    require(receipt["schema"]==SCHEMA and receipt["nested_normal_lifetime"] is True
            and type(receipt["owners"]) is list and len(receipt["owners"])==2,
            "different actual ordinary dual resource ownership proof")
    specs={r["id"]:r["source"] for r in input_manifest["resources"]}
    require(list(specs)==["reader","inventory"] and [r["id"] for r in receipt["owners"]]==list(specs),
            "different actual original explicit owner order")
    owners={r["id"]:r for r in receipt["owners"]}
    reader,inventory=owners["reader"],owners["inventory"]
    require(reader["owner_function"]==inventory["owner_function"]
            and reader["owner_instance"]==inventory["owner_instance"]
            and reader["owner_local"]!=inventory["owner_local"]
            and len({reader["named_type"],reader["pointer_type"],inventory["named_type"],inventory["pointer_type"]})==4,
            "different actual distinct resource type/owner identities")
    file_ids={}
    expected_sites={unique_span(raw,text):(role,caller,text) for role,caller,text in CALLS}
    expected_forwards={unique_span(raw,text):(caller,target,text) for caller,target,text in FORWARDS}
    all_sites={}
    all_forwards={}
    functions={"Probe":(reader["owner_function"],reader["owner_instance"])}
    slot_by_owner={k:{"Probe":r["owner_local"]} for k,r in owners.items()}
    operation_assets={}
    callback_assets={}
    checked_sites={}
    def bind_function(name,pair):
        require(all(type(x) is int and x>0 for x in pair),"different actual generated caller function/instance")
        require(functions.setdefault(name,pair)==pair and len(set(functions.values()))==len(functions),
                "different actual generated caller identity for "+name)
    for k,row in owners.items():
        spec=specs[k]
        keys=OWNER_KEYS|({"guard"} if k=="reader" else set())
        object_keys(row,keys)
        require((row["kind"],row["package"],row["type"])==(spec["kind"],spec["package"],spec["type"]),
                "different actual checked original nominal resource owner")
        positive(row,"named_type","pointer_type","owner_function","owner_instance","owner_local",
                 "constructor_block","retire_block")
        nonnegative(row,"constructor_index","constructor_store","retire_index","retire_store")
        require(row["constructor_index"]<row["constructor_store"] and row["retire_index"]<row["retire_store"],
                "different actual owner constructor/retirement result materialization")
        if k=="reader":
            g=row["guard"]
            object_keys(g,GUARD_KEYS)
            positive(g,"block","error_block","success_block","error_symbol","error_place","guard_place")
            nonnegative(g,"error_store","guard_load","guard_test")
            require(g["error_symbol"] not in (row["owner_local"],inventory["owner_local"])
                    and g["block"]==row["constructor_block"] and len({g["block"],g["error_block"],g["success_block"]})==3
                    and row["constructor_store"]<g["error_store"]<g["guard_load"]<g["guard_test"],
                    "different actual stored constructor tuple and original guarded-success identity")
            guard_text='if err != nil {\n\t\tprintln("open_error", err.Error())\n\t\treturn false\n\t}'
            require(use_span(g["go_span"],raw,file_ids,CATALOG)==unique_span(raw,guard_text),
                    "different original constructor failure guard physical span")
        role_specs={op["role"]:op for op in spec["operations"]}
        require(set(role_specs)=={role for role,shape in OPERATIONS.items() if shape[0]==k},
                "different actual explicit operation role roster")
        require(type(row["sites"]) is list,"different actual operation source site roster")
        seen=set()
        for site in row["sites"]:
            role=site["role"]
            require(role in role_specs and role in OPERATIONS,"different typed operation role")
            owner,mode,name,args,results=OPERATIONS[role]
            is_ctor=mode in ("construct","construct_checked")
            object_keys(site,SITE_KEYS|(set() if is_ctor else RECEIVER_KEYS))
            require((owner,site["mode"],site["id"])==(k,mode,sid(spec,mode,name)),
                    "different actual original stable operation identity")
            positive(site,"function","instance","target","target_instance","block")
            nonnegative(site,"index")
            bounds=anchored_row(site,raw,SOURCE_SHAS[variant],file_ids,expected_sites)
            want_role,caller,text=expected_sites[bounds]
            require(want_role==role and bounds not in seen and bounds not in checked_sites,
                    "different unique actually reached original operation site")
            seen.add(bounds)
            checked_sites[bounds]=site
            bind_function(caller,(site["function"],site["instance"]))
            target=(site["target"],site["target_instance"])
            asset={"resource":k,"role":role,"id":site["id"],"mode":mode,
                   "abi_sha256":abi(mode,spec,args,results),"function_symbol":target[0],"instance":target[1]}
            require(operation_assets.setdefault(role,asset)==asset,
                    "different actual same-role operation target identity")
            require(location(site) not in all_sites,"duplicate actual physical operation instruction site")
            all_sites[location(site)]=(k,role)
            if is_ctor:
                require(caller=="Probe" and site["block"]==row["constructor_block"]
                        and site["index"]==row["constructor_index"] and site["receiver_index"]==-1,
                        "different actual constructor owner site")
            else:
                positive(site,"receiver_symbol","receiver_value","receiver_place")
                nonnegative(site,"receiver_index")
                require(site["receiver_index"]<site["index"],"different actual sampled receiver order")
                slots=slot_by_owner[k]
                require(slots.setdefault(caller,site["receiver_symbol"])==site["receiver_symbol"],
                        "different actual resource receiver local/formal")
                if mode=="retire":
                    require(caller=="Probe" and site["block"]==row["retire_block"]
                            and site["index"]==row["retire_index"],"different actual retire owner site")
        require(seen=={b for b,v in expected_sites.items() if OPERATIONS[v[0]][0]==k},
                "incomplete actual independently expected operation source sites")
        # Direct source callbacks are rooted in the original hand-owned scan.
        # These three pure callback bodies contain no additional actual
        # named calls; conversions and len are not generated callback edges.
        require(type(row["callbacks"]) is list and type(row["callback_demands"]) is list
                and row["callback_sites"]==[],
                "unexpected actual generated callback dependency")
        if k=="reader":
            require(row["callbacks"]==[] and row["callback_demands"]==[],"unexpected reader callback")
        else:
            require([c["role"] for c in row["callbacks"]]==[c["role"] for c in spec["callbacks"]]
                    and set(CALLBACKS)=={c["role"] for c in row["callbacks"]},
                    "different exact typed generated callback root roster")
            for callback in row["callbacks"]:
                object_keys(callback,CALLBACK_KEYS)
                role=callback["role"]
                name,args,results=CALLBACKS[role]
                positive(callback,"function","instance")
                require(callback["id"]==sid(spec,"callback",name)
                        and callback["signature_sha256"]==abi("callback",spec,args,results),
                        "different checked generated callback stable ABI")
                callback_assets[role]=dict(callback)
            expected_demands={(v["start"],v["end"]):v for v in spec["callback_calls"]}
            require(len(row["callback_demands"])==len(expected_demands)==3,
                    "different actual source-declared callback demand count")
            seen_demands=set()
            for d in row["callback_demands"]:
                object_keys(d,DEMAND_KEYS)
                positive(d,"owner_instance","target_instance")
                bounds=d["start"],d["end"]
                require(bounds in expected_demands and bounds not in seen_demands,
                        "different original callback source edge span")
                seen_demands.add(bounds)
                e=expected_demands[bounds]
                cb=callback_assets[e["callback_role"]]
                op=operation_assets[e["caller_role"]]
                require(d["go_file"]==e["go_file"]==CATALOG
                        and d["go_sha256"]==e["go_sha256"]==SOURCE_SHAS[variant]
                        and d["call_sha256"]==e["call_sha256"]==sha(raw[bounds[0]:bounds[1]])
                        and d["owner_instance"]==op["instance"] and d["caller_id"]==op["id"]
                        and d["target_instance"]==cb["instance"] and d["target_id"]==cb["id"]
                        and d["signature_sha256"]==e["signature_sha256"]==cb["signature_sha256"],
                        "different actual original generated callback source/graph/ABI edge")
        require(type(row["forwards"]) is list and len(row["forwards"])==len(expected_forwards),
                "different actual independent resource forwarding roster")
        per_owner={}
        for f in row["forwards"]:
            object_keys(f,FORWARD_KEYS)
            positive(f,"function","instance","target","target_instance","block","from_symbol","to_symbol","sample","place")
            nonnegative(f,"index","argument","load_index")
            bounds=anchored_row(f,raw,SOURCE_SHAS[variant],file_ids,expected_forwards)
            caller,target,text=expected_forwards[bounds]
            require(bounds not in per_owner and f["argument"]==(0 if k=="reader" else 1)
                    and f["load_index"]<f["index"],"different actual positional sampled header read")
            per_owner[bounds]=f
            bind_function(caller,(f["function"],f["instance"]))
            bind_function(target,(f["target"],f["target_instance"]))
            slots=slot_by_owner[k]
            require(slots.setdefault(caller,f["from_symbol"])==f["from_symbol"]
                    and slots.setdefault(target,f["to_symbol"])==f["to_symbol"],
                    "different actual rooted caller/borrower slot")
        all_forwards[k]=per_owner
        require(set(per_owner)==set(expected_forwards) and set(slot_by_owner[k])=={"Probe","inspectPair","inspectBlock"},
                "different complete original resource borrow DAG")
    # Original Probe performs the guarded reader acquisition first,
    # enters one successful straight-line verify/count/inventory
    # constructor sequence, then retires the inventory and reader in
    # the same final straight-line block. Do not presume numeric IDs.
    verify=checked_sites[unique_span(raw,"r.EnableCheck(true)")]
    count=checked_sites[unique_span(raw,"r.Blocks()")]
    require(verify["block"]==count["block"]==inventory["constructor_block"]
            and verify["block"] not in (reader["constructor_block"],reader["guard"]["error_block"])
            and verify["index"]<count["index"]<inventory["constructor_index"]
            and reader["retire_block"]==inventory["retire_block"]
            and inventory["retire_index"]<inventory["retire_store"]<reader["retire_index"]<reader["retire_store"],
            "different actual original straight-line nested normal acquisition/retirement order")
    require(set(operation_assets)==set(OPERATIONS) and set(callback_assets)==set(CALLBACKS)
            and len({r["function_symbol"] for r in operation_assets.values()})==9
            and len({r["instance"] for r in operation_assets.values()})==9
            and len({r["function"] for r in callback_assets.values()})==3
            and len({r["instance"] for r in callback_assets.values()})==3,
            "different distinct actual operation/callback shells")
    shell_symbols={(r["function_symbol"],r["instance"]) for r in operation_assets.values()}
    callbacks={(r["function"],r["instance"]) for r in callback_assets.values()}
    require(not shell_symbols&callbacks and not (shell_symbols|callbacks)&set(functions.values()),
            "generated callback or borrower reuses a hand-owned shell")
    # Individually proved resource graphs must agree exactly on every
    # shared call instruction without conflating their nominal root,
    # local/formal slots, sampled values or Places.
    require(type(receipt["shared_forwards"]) is list and len(receipt["shared_forwards"])==len(expected_forwards),
            "different shared dual-resource forward roster")
    seen=set()
    for share in receipt["shared_forwards"]:
        object_keys(share,SHARED_KEYS)
        bounds=anchored_row(share,raw,SOURCE_SHAS[variant],file_ids,expected_forwards)
        require(bounds not in seen,"duplicate actual shared original source forwarding")
        seen.add(bounds)
        a,b=all_forwards["reader"][bounds],all_forwards["inventory"][bounds]
        for key in ("function","instance","target","target_instance","block","index","go_span","go_file","go_sha256"):
            require(share[key]==a[key]==b[key],"different actual shared direct invocation coordinate")
        for key in ("argument","from_symbol","to_symbol","sample","place","load_index"):
            require(share["outer_"+key]==a[key] and share["local_"+key]==b[key] and a[key]!=b[key],
                    "different and nonconflated actual sampled owner/borrower identities")
    require(all(slot_by_owner["reader"][name]!=slot_by_owner["inventory"][name]
                for name in ("Probe","inspectPair","inspectBlock")),
            "conflated two actual resource slots")
    require(inventory["borrowed_views"]==[] and type(reader["borrowed_views"]) is list
            and len(reader["borrowed_views"])==1,"different exact readonly borrowed view roster")
    view=reader["borrowed_views"][0]
    object_keys(view,VIEW_KEYS)
    positive(view,"function","instance","block","view_symbol","error_symbol","view_place")
    nonnegative(view,"index","view_store","error_store")
    read=checked_sites[unique_span(raw,"r.ReadBlock(block)")]
    require(location(view)==location(read) and view["visible_only"] is True
            and view["go_file"]==read["go_file"] and view["go_sha256"]==read["go_sha256"]
            and view["go_span"]==read["go_span"] and view["view_symbol"]!=view["error_symbol"]
            and view["index"]<view["view_store"]<view["error_store"],
            "different actual borrowed view/error pair materialization")
    expect_view={"len":unique_span(raw,"len(view)"),"index":unique_span(raw,"view[0]")}
    require(type(view["uses"]) is list and len(view["uses"])==2,
            "different actual visible-only borrowed view observation roster")
    seen=set()
    for u in view["uses"]:
        kind=u["kind"]
        require(kind in expect_view and kind not in seen,"unexpected actual borrowed view observer kind")
        seen.add(kind)
        object_keys(u,VIEW_USE_KEYS|({"element_place"} if kind=="index" else set()))
        positive(u,"block","load_block","value","header_place")
        nonnegative(u,"index","load_index")
        if kind=="index":
            positive(u,"element_place")
            require(u["element_place"]!=u["header_place"],"different actual visible byte Place")
        require(use_span(u["go_span"],raw,file_ids,CATALOG)==expect_view[kind],
                "different original visible-only borrowed byte observation span")
        if u["load_block"]==u["block"]:
            require(u["load_index"]<u["index"],"different actual sampled borrowed view load order")
    require(seen==set(expect_view) and set(checked_sites)==set(expected_sites),
            "incomplete original readonly view/operation witness")
    return {"owners":owners,"operations":operation_assets,"callbacks":callback_assets,
            "generated_functions":{name:{"function":pair[0],"instance":pair[1]} for name,pair in functions.items()},
            "actual_source_sites":len(checked_sites),"actual_shared_forward_sites":len(expected_forwards),
            "actual_visible_view_sites":1,"actual_visible_view_uses":2,"source_file_ids":file_ids}
