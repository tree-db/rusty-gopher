"""Pure independent verifier of the actual V1 pre-emission no-grant diagnostic.

The native/source/manifest inputs have separate authenticated custody.  This
checker consumes the only actual compiler process result, not a generated Rust
sidecar or a replacement provider grant.  It validates the precise wire and
cross-receipt identities, independently pinned source spans where available,
and the absence of authority flags.  It does not establish source effects,
native startup, execution of a failure branch, or Rust parity.
"""
import hashlib
import json
import re

PHASE = b"GO2RUST_CAPSULE_PHASE "
CENSUS = "GO2RUST_DEPENDENCY_CAPSULE_OBSERVER_CENSUS:"
READONLY = "treedb.dev/readonly"
PAGER = "treedb.dev/internal/pager"
MAIN = "treedb.dev/cmd/page_manifest_probe"
RO = "readonly/readonly.go"
VLOG = "readonly/vlog.go"
PROBE = "readonly/zz_go2rust_manifest_v1_probe.go"
RO_SHA = "3f07c20009144a8a7d7e374b6f2476afefa46247f0db5d0f75b7502cda505761"
VLOG_SHA = "f6fa247c3c138cbadac8094d30597d305b487608655afffa7838719c58372b40"
PROBE_SHA = "111930b5c51d4e6d83bf5d347c17b10112f5343a8295f6505e9b9c294a11e27f"
ROW_KEYS = (
    "actual_local_use", "actual_dual_use", "local_owned_types",
    "bounded_spread_append", "copyout_receipt", "guarded_resource_wrap",
    "lexical_source", "parse_uint_source",
)
APPEND_REGIONS = {
    "declaration": (13560, 17264, "86f177c09f93aa1653a41c74d7fe1553ecf7d460e77436a150d9c6d3b5653da6"),
    "allocation": (14261, 14303, "65a207df9d7db462383285fcf6bd9353cb81e32a972690dc47e26c1c0b205034"),
    "remaining": (15622, 15665, "7518122a5c888627d70fac194313ebca827915c9daa0d580e75466eb3064c6b3"),
    "min_guard": (15719, 15774, "f112fb0b99c010b8c43bc83612cc34a389d6aa419af9cbfd5ad72515e1ba3539"),
    "reject_guard": (15777, 16022, "5d95dd7215ac70410d19e24dc5c599ab31d83937691fec4564c9c12a384d19ae"),
    "append": (16035, 16135, "f347aa33822b061a90d16e3c24a740cfce1eedee6f840e82dc193cad74500077"),
}
OWNED_TYPES = [
    ("frameCacheKey",3103,3156,"3ca3844d1c0b8f00584d10805483ef60eb583edb19a00e0e6e96491aa5eb309c"),
    ("cachedGroupedFrame",3163,3284,"2f9cd9d386b0ec3cda38d1d9c5efbe2d2599f903e464306516717086e128ba9c"),
    ("vlogSegment",3291,3468,"eeee96778394f5bfd3aa469ba26ecd66b5fe7512fdd6fcb5806200fdbccac414"),
]
LOCAL_CALLS = {
    ("vlog_construct",PROBE,800,818), ("vlog_scan",PROBE,836,864),
    ("vlog_scan",PROBE,1085,1112), ("vlog_contains",RO,20407,20454),
    ("vlog_retire",PROBE,3355,3365),
}
CALLBACKS = {"parse_id":"ParseSegmentFileID", "decode_id":"decodeFileID",
             "compact_leaf":"allowsCompactLeafPayload"}
EXPECTED_LEXICAL_ROLES = sorted(("filepath-base","filepath-dir","filepath-from-slash","strings-trim-space",
    "strings-has-prefix","strings-has-suffix","strings-trim-prefix","strings-trim-suffix","strings-index-byte"))
# Exact original retained source call-expression offsets/digests, not
# executed counts. H3f4a306d/cec1e908 and E56827442 authenticate these
# two original callback bodies. The new compact chain samples the same
# real original input through nested FromSlash -> Dir -> Base.
LEXICAL_CALLBACK_CALLS = {
    ("parse_id","path/filepath","Base",1912,1956): ("filepath-base","d2e529144a34bae45fb6b5cc5ce90876f754adda072380f366382839210955d6"),
    ("parse_id","strings","TrimSpace",1926,1955): ("strings-trim-space","18b44625a6c0f4a4bfb8679d73219f2e3c000185b7511048fda1d55130118df3"),
    ("parse_id","strings","HasPrefix",1962,1996): ("strings-has-prefix","55ff98fd1f31555eb279e61e4b1a64b6d2e85b920f6e6b3670f71101f7118bfb"),
    ("parse_id","strings","HasSuffix",2001,2032): ("strings-has-suffix","5ce49bdcf67b30652059be356a89a10895dd7cab0abb2209f4c178186c6ef61b"),
    ("parse_id","strings","TrimSuffix",2065,2128): ("strings-trim-suffix","b134325483f725876e5995d4f7423fd2c405d983078f46a69bba593dc0321f05"),
    ("parse_id","strings","TrimPrefix",2084,2119): ("strings-trim-prefix","93f053c5fb9d943b9e920ea5af46b9e5184cdffeff6fe4eb12c317543b854e83"),
    ("parse_id","strings","IndexByte",2138,2166): ("strings-index-byte","bd8a7ab7558508c7579bbdb2eb99685c71c136087e73819dccc780db34cda4c5"),
    ("compact_leaf","path/filepath","Base",6127,6183): ("filepath-base","a8ec2a71fd8b2b22dad702ba9cc6ed52cd4ed6568a3952ba0bb3c163a9b2c62c"),
    ("compact_leaf","path/filepath","Dir",6141,6182): ("filepath-dir","d412b0573c1521fa880c0914aff2238178ac86aec8179b7734a59be2ddb6e446"),
    ("compact_leaf","path/filepath","FromSlash",6154,6181): ("filepath-from-slash","435a372add33c144baa243b575815b198549a912eee89a4fe1591a6ec970ab4a"),
}
# Exact actual original Linux filepathlite source regions measured after
# the first source preflight refused the previously unproved delegate.
FILEPATHLITE_PATH_SHA = "dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"
FILEPATH_PATH_SHA = "eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a"
FILEPATHLITE_NONWINDOWS_SHA = "11ed265feded7213c38bff7b28ed9924fd4d664f81ed5cb408f76d5aed9d8fc5"
# H cd421db0/fcf5a345/70fc729d exact selected public wrapper and
# private Linux source regions, independent of the compiler receipt.
# The checked source proof, not this physical pin map, owns semantics.
FILEPATH_SOURCE_HELPERS = {
    ("internal/filepathlite","VolumeName"): ("path.go",FILEPATHLITE_PATH_SHA,5663,5748,"7614c64aa6728fe343cef72faa2912e84696ab482836b8cf4a3ebd8c3de80871"),
    ("internal/filepathlite","FromSlash"): ("path.go",FILEPATHLITE_PATH_SHA,4097,4223,"e7d633d38b1c685ee476d058b5d4e8978b77cd3cb8d78480effea217ed634c44"),
    ("path/filepath","Dir"): ("path.go",FILEPATH_PATH_SHA,15538,15601,"d381a5ce976e01dfb52ae10d04e898c7913bb5377161b62b3e265353ad686f54"),
    ("path/filepath","FromSlash"): ("path.go",FILEPATH_PATH_SHA,3775,3850,"b80cee604a637089b29681f709a1a38a136af82098464a1c8262a17bfc85dc53"),
    ("internal/filepathlite","Dir"): ("path.go",FILEPATHLITE_PATH_SHA,5367,5623,"165b1e7370259cf0f751a867065e51016d411f58aa6ca24cf647d7e25aa7e481"),
    ("internal/filepathlite","Clean"): ("path.go",FILEPATHLITE_PATH_SHA,1416,3262,"2c70d172f868e97737b48e97ec0c4a40f8c47ae93cb0bb0feadea0d206969333"),
    ("internal/filepathlite","lazybuf"): ("path.go",FILEPATHLITE_PATH_SHA,697,809,"30b47653f2efab688eaf6ac6e24c393e47d06eef4fd94424a0db6a1609805054"),
    ("internal/filepathlite","lazybuf.index"): ("path.go",FILEPATHLITE_PATH_SHA,811,908,"942e4c9844b23023b51969138c4048f44388d6fbec36fa85f09b957dd356c8ea"),
    ("internal/filepathlite","lazybuf.append"): ("path.go",FILEPATHLITE_PATH_SHA,910,1123,"8a70165bfb79b50d0dcee9d95cae746eabbbce679510074f9268e3dcba5fa07a"),
    ("internal/filepathlite","lazybuf.string"): ("path.go",FILEPATHLITE_PATH_SHA,1236,1386,"d75b51388de161ff9a64a17464482be0e009a2f2a38204e594ff91085aa7139b"),
    ("internal/filepathlite","postClean"): ("path_nonwindows.go",FILEPATHLITE_NONWINDOWS_SHA,203,234,"6ec77ebe1edce69e79ce31a043e1f77e30a2e90e714fb2ebd350ca5b5eb4a1c9"),
}


def need(ok, why):
    if not ok:
        raise ValueError(why)


def sha(b):
    return hashlib.sha256(b).hexdigest()


def digest(s):
    return type(s) is str and re.fullmatch(r"[0-9a-f]{64}",s) is not None


def integer(v, minimum=0):
    return type(v) is int and v >= minimum


def keys(v, names, detail):
    need(type(v) is dict and set(v) == set(names.split()), detail)


def seq(v, detail, nonempty=True):
    need(type(v) is list and (v or not nonempty), detail)
    return v


def unique(rows, key, detail):
    out={}
    for row in seq(rows, detail):
        need(type(row) is dict and key in row and isinstance(row[key],str)
             and row[key] and row[key] not in out, detail)
        out[row[key]]=row
    return out


def decode(raw):
    def pairs(items):
        out={}
        for key,value in items:
            need(key not in out,"duplicate actual diagnostic JSON field")
            out[key]=value
        return out
    def unsupported(_):
        raise ValueError("unexpected non-integer actual diagnostic JSON number")
    return json.loads(raw,object_pairs_hook=pairs,parse_float=unsupported,parse_constant=unsupported)


def compact(v, go=False):
    # json.Marshal serializes typed structs in declaration order and maps
    # in sorted key order. The actual decoded nested object retains exactly
    # that order from the wire. Do not sort typed receipt fields.
    s=json.dumps(v,ensure_ascii=False,separators=(",",":"),allow_nan=False)
    if go:
        s=s.replace("&",r"\u0026").replace("<",r"\u003c").replace(">",r"\u003e")
        s=s.replace("\u2028",r"\u2028").replace("\u2029",r"\u2029")
    return s.encode("utf-8")


def physical_span(v):
    keys(v,"File Start End","different actual checked physical source span")
    need(integer(v["File"],1) and integer(v["Start"]) and
         integer(v["End"],v["Start"]+1),"invalid actual checked source span")
    return (v["File"],v["Start"],v["End"])


def site_ids(row, names="function instance block", zero="index"):
    need(all(integer(row.get(k),1) for k in names.split()) and
         all(integer(row.get(k)) for k in zero.split()),"missing actual checked IR site IDs")


def phase_records(lines):
    """Recognize the exact optional compiler progress transport, not grants."""
    current=None
    last_sequence=0
    elapsed=-1
    for line in lines:
        need(line.startswith(PHASE),"unexpected compiler stderr before fail-closed census")
        row=decode(line[len(PHASE):])
        keys(row,"schema sequence phase event total_elapsed_ns phase_elapsed_ns","different actual capsule phase row")
        need(row["schema"]=="go2rust-typed-ir-capsule-phase/v1" and
             type(row["phase"]) is str and row["phase"] and
             integer(row["sequence"],1) and integer(row["total_elapsed_ns"],max(0,elapsed)) and
             integer(row["phase_elapsed_ns"]),"different actual capsule phase progress")
        elapsed=row["total_elapsed_ns"]
        if row["event"]=="start":
            need(current is None and row["sequence"]==last_sequence+1 and
                 row["phase_elapsed_ns"]==0,"different actual capsule phase start")
            current=(row["sequence"],row["phase"],elapsed)
            last_sequence=row["sequence"]
        else:
            need(row["event"]=="done" and current is not None and
                 (row["sequence"],row["phase"])==current[:2] and
                 elapsed-current[2]==row["phase_elapsed_ns"],
                 "different actual capsule phase completion")
            current=None
    # A refusal is allowed to leave exactly the last phase incomplete.


def manifest_inventory(manifest):
    need(type(manifest) is dict and manifest.get("schema")=="go2rust-dependency-capsules/v5"
         and manifest.get("provider_observers")==[]
         and manifest.get("bounded_spread_append")=="checked_preallocated_no_growth"
         and manifest.get("guarded_resource_error_wrap")=="direct_guarded_selected_resource_error",
         "different explicit V1 empty-observer manifest")
    stock=unique(manifest["packages"],"path","duplicate actual stock source owner")
    local=unique(manifest["local_packages"],"path","duplicate actual local source owner")
    need(not set(stock)&set(local) and len(local)==18 and len(stock)==150 and
         MAIN in local and READONLY in local and PAGER in local and
         local[READONLY]["disposition"]=="generated" and local[MAIN]["disposition"]=="generated",
         "different explicit complete V1 source owners")
    # Distinct measured V1 source-only policy: Base-only remains a
    # separate compiler profile. Do not conflate the two public roles.
    filepath_owner=stock.get("path/filepath",{})
    need(filepath_owner.get("role")=="stock_checked" and
         filepath_owner.get("provider")=="stock_filepath_base_dir_fromslash_checked" and
         [(row["name"],row["kind"]) for row in filepath_owner["supported"]]==
         [("Base","function"),("Dir","function"),("FromSlash","function")] and
         len(filepath_owner["unsupported"])==len({row["name"] for row in filepath_owner["unsupported"]})==24 and
         all(row["reason"]=="Candidate exact selected canonical operation only; actual checked source, operation, effect and no-grant observer proof required."
             for row in filepath_owner["supported"]) and
         not ({"Base","Dir","FromSlash"} & {row["name"] for row in filepath_owner["unsupported"]}),
         "different explicit measured V1 lexical source profile")
    owners=dict(stock,**local)
    files={}
    for pkg,row in owners.items():
        by_name=unique(row["files"],"name","different actual selected source file inventory")
        for name,f in by_name.items():
            need(digest(f["sha256"]),"missing exact selected source file digest")
            files[pkg,name]=f["sha256"]
    def pin(pkg,file,file_sha):
        if pkg is None:
            # A transitive generated callback may have a different exact
            # local source owner. Resolve only an exact manifest file.
            matches=[p for p in local if p.startswith("treedb.dev/") and
                     file.startswith(p[len("treedb.dev/"):] + "/") and
                     (p,file[len(p)-len("treedb.dev/")+1:]) in files]
            need(len(matches)==1,"different exact callback source owner")
            pkg=matches[0]
        # Local IR paths are module-relative, stock source receipt paths
        # are basenames. Do not accept arbitrary suffix matching.
        need(type(file) is str and digest(file_sha),"invalid selected source file identity")
        name=file
        if pkg in local:
            need(pkg.startswith("treedb.dev/"),"different local module owner")
            prefix=pkg[len("treedb.dev/"):] + "/"
            need(file.startswith(prefix),"different local checked source path")
            name=file[len(prefix):]
        need((pkg,name) in files and files[pkg,name]==file_sha,
             "different exact selected source manifest file: "+pkg+"/"+file)
    for file,d in ((RO,RO_SHA),(VLOG,VLOG_SHA),(PROBE,PROBE_SHA)):
        pin(READONLY,file,d)
    need(len(manifest["manual_resources"])==len(manifest["local_resources"])==1 and
         manifest["manual_resources"][0]["package"]==PAGER and
         manifest["manual_resources"][0]["view_copy_out_mode"]=="bounded_spread_append_no_growth",
         "different explicit original Pager copy-out policy")
    spec=manifest["local_resources"][0]
    need(spec["package"]==READONLY and spec["type"]=="vlogStore" and spec["go_file"]==VLOG and
         spec["go_sha256"]==VLOG_SHA and
         spec["type_sha256"]=="9697d9b6b3ab56dc9d9b760acf5d612dc854fcbfbea640fc163480372ff831d8",
         "different explicit original local VLog owner")
    return owners,pin,spec


def local_and_dual(e,pin,spec):
    l=e["actual_local_use"];d=e["actual_dual_use"]
    keys(l,"schema type_id named_type pointer_type owner_function owner_instance owner_symbol owner_declare owner_store owner_place retire_error_symbol retire_declare retire_store retire_place sites forwards callbacks callback_demands callback_sites","different local nominal actual checked receipt fields")
    keys(d,"schema owner_function owner_instance outer_named_type outer_pointer_type local_named_type local_pointer_type outer_owner_symbol local_owner_symbol nested_normal_lifetime shared_forwards","different actual dual nominal receipt fields")
    need(l["schema"]=="go2rust-local-nominal-resource-use/v1" and
         l["type_id"]=="go.type/v1:"+READONLY+"#vlogStore" and
         d["schema"]=="go2rust-dual-nominal-resource-use/v1" and d["nested_normal_lifetime"] is True,
         "different actual original VLog/dual source use identity")
    site_ids(l,"named_type pointer_type owner_function owner_instance owner_symbol owner_place retire_error_symbol retire_place",
             "owner_declare owner_store retire_declare retire_store")
    site_ids(d,"owner_function owner_instance outer_named_type outer_pointer_type local_named_type local_pointer_type outer_owner_symbol local_owner_symbol","")
    need((d["owner_function"],d["owner_instance"],d["local_named_type"],d["local_pointer_type"],d["local_owner_symbol"])==
         (l["owner_function"],l["owner_instance"],l["named_type"],l["pointer_type"],l["owner_symbol"]) and
         d["outer_owner_symbol"]!=d["local_owner_symbol"] and d["outer_named_type"]!=d["local_named_type"] and
         d["outer_pointer_type"]!=d["local_pointer_type"],"different actual same-owner dual resource identity")
    ops=unique(spec["operations"],"role","different explicit local operation roster")
    need(set(ops)=={x[0] for x in LOCAL_CALLS},"different explicit local operation roles")
    seen=set();targets={}
    for row in seq(l["sites"],"missing actual local operation sites"):
        role=row["role"];op=ops.get(role)
        site_ids(row,"function instance target target_instance block","index")
        file=row["go_file"];pin(READONLY,file,row["go_sha256"])
        _,a,b=physical_span(row["go_span"])
        key=(role,file,a,b)
        need(op is not None and key in LOCAL_CALLS and key not in seen,"different actual original local operation source call")
        ident=("go.func/v1:"+READONLY+"#" if role=="vlog_construct" else
               "go.method/v1:"+READONLY+"#vlogStore.")+op["function"]
        need(row["id"]==ident and row["mode"]==op["mode"],"different actual local member identity")
        seen.add(key)
        pair=(row["target"],row["target_instance"])
        need(targets.setdefault(role,pair)==pair,"different actual local operation target")
    need(seen==LOCAL_CALLS,"incomplete original static local operation call census")
    cb=unique(l["callbacks"],"role","different actual callback roots")
    cs=unique(spec["callbacks"],"role","different actual explicit callback source roster")
    demands=unique(spec["callback_calls"],"callback_role","different actual explicit callback demands")
    need(set(cb)==set(cs)==set(demands)==set(CALLBACKS),"incomplete actual callback roles")
    for role,row in cb.items():
        keys(row,"role id signature_sha256 function instance","different checked callback root fields")
        site_ids(row,"function instance","")
        need(cs[role]["function"]==CALLBACKS[role] and
             row["id"]=="go.func/v1:"+READONLY+"#"+CALLBACKS[role] and
             row["signature_sha256"]==demands[role]["signature_sha256"],
             "different actual checked callback source ABI")
    need(len({r["instance"] for r in cb.values()})==len(cb),"different actual callback instances")
    seen=set()
    by_id={row["id"]:role for role,row in cb.items()}
    for row in seq(l["callback_demands"],"missing actual checked generated callback demands"):
        keys(row,"owner_instance target_instance caller_id target_id signature_sha256 go_file go_sha256 start end call_sha256","different actual callback demand fields")
        role=by_id.get(row["target_id"])
        need(role is not None and role not in seen,"different actual callback demand target")
        want=demands[role]
        need(row["owner_instance"]==targets["vlog_scan"][1] and
             row["target_instance"]==cb[role]["instance"] and
             row["caller_id"]=="go.method/v1:"+READONLY+"#vlogStore.scanLocalDir" and
             all(row[k]==want[k] for k in ("signature_sha256","go_file","go_sha256","start","end","call_sha256")),
             "different actual original callback source demand or same hand owner")
        seen.add(role)
    need(seen==set(cb),"incomplete checked callback demands")
    lexical_calls=set()
    lexical_instances={}
    callback_identities={(row["function"],row["instance"]):role for role,row in cb.items()}
    lexical_file_id=None
    for row in seq(l["callback_sites"],"missing actual retained generated callback-body source sites"):
        site_ids(row,"function instance target_instance","")
        pin(None,row["go_file"],row["go_sha256"]);file_id,start,end=physical_span(row["go_span"])
        need(type(row["external"]) is bool and type(row["target_package"]) is str and row["target_package"]
             and type(row["target_function"]) is str and row["target_function"],"different actual callback body call metadata")
        if row["target_package"] in ("path/filepath","strings"):
            role=callback_identities.get((row["function"],row["instance"]))
            pkg,name=row["target_package"],row["target_function"]
            key=(role,pkg,name,start,end)
            need(row["external"] is True and row["go_file"]==VLOG and row["go_sha256"]==VLOG_SHA and
                 key in LEXICAL_CALLBACK_CALLS and key not in lexical_calls and
                 (lexical_file_id is None or lexical_file_id==file_id) and
                 lexical_instances.setdefault((pkg,name),row["target_instance"])==row["target_instance"],
                 "different exact original checked lexical callback operation site")
            lexical_file_id=file_id
            lexical_calls.add(key)
    need(lexical_calls==set(LEXICAL_CALLBACK_CALLS) and len(set(lexical_instances.values()))==9,
         "incomplete original checked lexical callback graph")
    forwards=seq(l["forwards"],"missing actual local resource forwards")
    by_site={}
    for row in forwards:
        site_ids(row,"function instance target target_instance block from_symbol to_symbol sample place","index argument load_index")
        file=row["go_file"];pin(READONLY,file,row["go_sha256"])
        _,a,b=physical_span(row["go_span"])
        key=(row["function"],row["instance"],row["block"],row["index"])
        need(key not in by_site and row["load_index"]<row["index"],"different actual local forwarding sample order")
        by_site[key]=row
    seen_shared=set()
    for row in seq(d["shared_forwards"],"missing same-call actual two-resource forwarding"):
        site_ids(row,"function instance target target_instance block outer_from_symbol local_from_symbol outer_to_symbol local_to_symbol outer_sample local_sample outer_place local_place","index outer_argument local_argument outer_load_index local_load_index")
        key=(row["function"],row["instance"],row["block"],row["index"])
        local=by_site.get(key)
        need(local is not None and key not in seen_shared and row["outer_argument"]==0 and row["local_argument"]==1 and
             row["outer_from_symbol"]==d["outer_owner_symbol"] and row["local_from_symbol"]==l["owner_symbol"] and
             row["function"]==l["owner_function"] and row["instance"]==l["owner_instance"] and
             row["outer_sample"]!=row["local_sample"] and row["outer_place"]!=row["local_place"] and
             row["outer_load_index"]<row["index"] and row["local_load_index"]<row["index"] and
             all(row[k]==local[k] for k in ("target","target_instance","go_span","go_file","go_sha256")) and
             all(row["local_"+a]==local[b] for a,b in (("argument","argument"),("from_symbol","from_symbol"),("to_symbol","to_symbol"),("sample","sample"),("place","place"),("load_index","load_index"))),
             "different same checked dual-handle forwarding site")
        pin(READONLY,row["go_file"],row["go_sha256"])
        need(row["go_file"]==PROBE and physical_span(row["go_span"])[1:]==(3137,3184),
             "different original shared V1 call source anchor")
        seen_shared.add(key)


def owned_receipt(e,pin,spec):
    v=e["local_owned_types"]
    keys(v,"schema owned_types unentered_original_observers","different actual owned TypeSpec source receipt fields")
    need(v["schema"]=="go2rust-capsule-local-owned-types/v1","different actual owned type source proof")
    rows=seq(v["owned_types"],"missing checked owned types")
    need(len(rows)==len(spec["owned_types"])==len(OWNED_TYPES),"different explicit TypeSpec roster")
    for row,decl,want in zip(rows,spec["owned_types"],OWNED_TYPES):
        keys(row,"type go_file go_sha256 type_sha256 go_span no_independent_observer","different actual original owned type fields")
        n,a,b,h=want
        need(decl=={"type":n,"go_file":VLOG,"go_sha256":VLOG_SHA,"type_sha256":h} and
             all(row[k]==decl[k] for k in decl) and row["no_independent_observer"] is True and
             physical_span(row["go_span"])[1:]==(a,b),"different actual checked owned TypeSpec source pin")
    seen=set()
    for row in seq(v["unentered_original_observers"],"missing actual original private-layout observer census",False):
        keys(row,"id go_file go_sha256 declaration_sha256 body_sha256 go_span body_span type_uses unentered","different actual original unentered observer fields")
        need(type(row["id"]) is str and row["id"].startswith(("go.func/v1:"+READONLY+"#","go.method/v1:"+READONLY+"#")) and
             row["id"] not in seen and row["unentered"] is True and
             digest(row["declaration_sha256"]) and digest(row["body_sha256"]),"different explicit checked unentered observer")
        pin(READONLY,row["go_file"],row["go_sha256"])
        f,a,b=physical_span(row["go_span"]);bf,ba,bb=physical_span(row["body_span"])
        need(f==bf and a<ba<bb<=b,"different original source declaration/body span")
        for use in seq(row["type_uses"],"missing actual typed original source-use evidence"):
            keys(use,"go_span sha256 checked_object checked_expression","different actual typed source-use row")
            uf,ua,ub=physical_span(use["go_span"])
            need(uf==f and a<=ua<ub<=b and digest(use["sha256"]) and
                 type(use["checked_object"]) is bool and type(use["checked_expression"]) is bool and
                 (use["checked_object"] or use["checked_expression"]),"different actual typed original source-use region")
        seen.add(row["id"])


def spread_receipts(e,pin):
    v=e["bounded_spread_append"];c=e["copyout_receipt"]
    keys(v,"schema no_growth_only sites","different bounded spread source receipt fields")
    keys(c,"mode sites","different copy-out checked source receipt fields")
    need(v["schema"]=="go2rust-bounded-spread-append/receipt-v1" and v["no_growth_only"] is True and
         c["mode"]=="bounded_spread_append_no_growth" and len(v["sites"])==len(c["sites"])==1,
         "different independently pinned V1 checked spread/copy-out census")
    b,r=v["sites"][0],c["sites"][0]
    keys(b,"go_package go_file go_sha256 declaration allocation remaining min_guard reject_guard append function instance block instruction destination_symbol destination suffix result capacity_field_ordinal copy_out_no_growth","different actual bounded append fields")
    keys(r,"function instance block index go_span go_file go_sha256 destination_symbol destination suffix result","different actual copy-out fields")
    need(b["go_package"]==READONLY and b["go_file"]==RO and b["capacity_field_ordinal"]==6 and
         b["copy_out_no_growth"] is True,"different checked original V1 no-growth append source")
    pin(READONLY,b["go_file"],b["go_sha256"])
    site_ids(b,"function instance block destination_symbol destination suffix result","instruction")
    need(len({b[k] for k in ("destination","suffix","result")})==3,"different actual independent append SSA values")
    fid=None
    for name,(a,z,h) in APPEND_REGIONS.items():
        x=b[name];keys(x,"span sha256","different bounded original source span/hash fields")
        file,start,end=physical_span(x["span"])
        need((start,end,x["sha256"])==(a,z,h) and (fid is None or fid==file),
             "different exact original bounded spread source region: "+name)
        fid=file
    need(all(r[k]==b[k] for k in ("function","instance","block","go_file","go_sha256","destination_symbol","destination","suffix","result")) and
         r["index"]==b["instruction"] and r["go_span"]==b["append"]["span"],
         "different same actual bounded append and owned copy-out SSA site")
    return b


def guarded_receipt(e,pin,b):
    g=e["guarded_resource_wrap"]
    keys(g,"schema mode requested_root_role checked_source_and_ssa native_root_bound source_effect_authority observer_grant executed_failure_branch sites","different guarded source-only receipt fields")
    need(g["schema"]=="go2rust-guarded-selected-resource-error-wrap-preflight-source/v1" and
         g["mode"]=="direct_guarded_selected_resource_error" and
         g["requested_root_role"]=="out_of_bounds" and g["checked_source_and_ssa"] is True and
         all(g[x] is False for x in ("native_root_bound","source_effect_authority","observer_grant","executed_failure_branch")),
         "unexpected guarded error root/effect/runtime authority")
    rows=seq(g["sites"],"missing actual guarded Get/Errorf source sites")
    # The retained original validator has one such call. Check source/SSA
    # identity only; never infer execution of its guarded failure branch.
    need(len(rows)==1,"different exact original guarded manifest call census")
    row=rows[0]
    keys(row,"caller_package caller_function function instance get_declaration_id get_go_file get_body_sha256 error_local wrapped_index loaded boxed format_sha256 source ir terminators","different guarded source/SSA site fields")
    need(row["caller_package"]==READONLY and row["function"]==b["function"] and row["instance"]==b["instance"] and
         row["get_declaration_id"]=="go.method/v1:"+PAGER+"#Pager.Get" and
         type(row["get_go_file"]) is str and row["get_go_file"].startswith("internal/pager/") and
         digest(row["get_body_sha256"]) and row["wrapped_index"]==1 and
         row["format_sha256"]==sha(b"readonly: read dependency manifest page %d: %w"),
         "different exact original guarded manifest source and %w slot")
    site_ids(row,"function instance error_local loaded boxed","")
    def region(x):
        keys(x,"file file_id file_sha256 start end sha256","different actual guarded region receipt fields")
        pin(READONLY,x["file"],x["file_sha256"])
        need(x["file"]==RO and x["file_id"]==b["append"]["span"]["File"] and
             integer(x["start"]) and integer(x["end"],x["start"]+1) and
             digest(x["sha256"]),"different actual guarded original source region")
        return (x["start"],x["end"],x["sha256"])
    source=unique(row["source"],"role","different actual guarded original source regions")
    need(set(source)==set("caller get assignment guard condition guard_sample wrapped_sample errorf return".split()),
         "incomplete actual guarded original source regions")
    regions={role:region(x["region"]) for role,x in source.items()}
    need(regions["caller"]==APPEND_REGIONS["declaration"] and
         regions["get"]==(14421,14431,"7798c5102fa7660ad88e696a313daad5f193c08e77603fc1935aa8643666a6e6") and
         regions["errorf"]==(14460,14530,"374511987b539e60a5f47670279b0ce4da056e474a53801d58e3fc87f7121a5d"),
         "different authenticated original guarded Get/Errorf source anchors")
    roles=[]
    for op in seq(row["ir"],"missing actual guarded IR rows"):
        site_ids(op,"block","index");region(op["region"]);roles.append(op["role"])
    need(set("get declare store guard_load guard_test wrap_load format_producer variadic_pack errorf".split())<=set(roles) and
         set(roles)<=set("get declare store guard_load guard_test wrap_load interface_forward format_producer variadic_pack errorf".split()),
         "different actual guarded source/SSA evidence roles")
    terms=unique(row["terminators"],"role","missing actual guarded terminators")
    need(set(terms)=={"guard_branch","guarded_return"},"different actual guarded CFG evidence")
    for x in terms.values():site_ids(x,"block","");region(x["region"])


def lexical_and_numeric(e,pin):
    l=e["lexical_source"]
    keys(l,"schema operations regions space_ranges sites","different selected extended lexical source receipt fields")
    need(l["schema"]=="go2rust-selected-byte-lexical-source/v1" and
         l["operations"]==EXPECTED_LEXICAL_ROLES,"different exact selected lexical operation source roles")
    seen=set()
    helper_names=set()
    for r in seq(l["regions"],"missing actual lexical source regions"):
        keys(r,"package file name start end sha256 file_sha256 prior_observed","different selected lexical source region fields")
        pin(r["package"],r["file"],r["file_sha256"])
        q=(r["package"],r["file"],r["name"],r["start"],r["end"])
        need(q not in seen and type(r["name"]) is str and r["name"] and
             integer(r["start"]) and integer(r["end"],r["start"]+1) and
             digest(r["sha256"]) and type(r["prior_observed"]) is bool,
             "different checked lexical source region")
        seen.add(q)
        helper=(r["package"],r["name"])
        if helper in FILEPATH_SOURCE_HELPERS:
            need(helper not in helper_names and r["prior_observed"] is True and
                 (r["file"],r["file_sha256"],r["start"],r["end"],r["sha256"])==FILEPATH_SOURCE_HELPERS[helper],
                 "different exact measured Linux lexical source region: "+r["name"])
            helper_names.add(helper)
    need(helper_names==set(FILEPATH_SOURCE_HELPERS),"missing exact measured Linux lexical source regions")
    last=-1
    for row in seq(l["space_ranges"],"missing actual selected Unicode space ranges"):
        need(type(row) is list and len(row)==2 and integer(row[0],last+1) and
             integer(row[1],row[0]) and row[1]<=0x10ffff,"different checked Unicode source space range")
        last=row[1]
    # Extended-only D source receipt independently records the original
    # checked AST and IR operation sites. Rejoin those exact physical
    # caller regions with the actual E callback roots/call graph above.
    callback_identities={(r["function"],r["instance"]):r["role"] for r in e["actual_local_use"]["callbacks"]}
    by_region={(r["function"],r["instance"],r["go_span"]["Start"],r["go_span"]["End"]):r
               for r in e["actual_local_use"]["callback_sites"]
               if r["target_package"] in ("path/filepath","strings")}
    seen_calls=set();seen_ir=set()
    for row in seq(l["sites"],"missing actual extended lexical checked operation sites"):
        keys(row,"role caller_package function instance block index region","different lexical operation source site row")
        site_ids(row,"function instance block","index")
        region=row["region"]
        keys(region,"package file start end sha256 file_sha256","different lexical operation physical source region")
        need(row["caller_package"]==region["package"]==READONLY and region["file"]==VLOG and
             region["file_sha256"]==VLOG_SHA,"different actual original lexical operation caller source")
        pin(READONLY,region["file"],region["file_sha256"])
        call=by_region.get((row["function"],row["instance"],region["start"],region["end"]))
        need(call is not None,"missing same actual generated lexical callback operation")
        key=(callback_identities.get((row["function"],row["instance"])),call["target_package"],
             call["target_function"],region["start"],region["end"])
        loc=(row["function"],row["instance"],row["block"],row["index"])
        need(key in LEXICAL_CALLBACK_CALLS and key not in seen_calls and loc not in seen_ir and
             (row["role"],region["sha256"])==LEXICAL_CALLBACK_CALLS[key],
             "different exact original checked lexical source/IR operation site")
        seen_calls.add(key);seen_ir.add(loc)
    need(seen_calls==set(LEXICAL_CALLBACK_CALLS),"incomplete actual extended lexical operation source sites")
    n=e["parse_uint_source"]
    keys(n,"schema mode public_source private_numeric_source cause_sources error_method unwrap_method record_type pointer_type provider_metadata_types sites nil_observed_error_slots","different actual selected numeric source receipt fields")
    need(n["schema"]=="go2rust-selected-parse-uint/v1" and n["mode"]=="nil_observed" and
         integer(n["record_type"],1) and integer(n["pointer_type"],1) and n["record_type"]!=n["pointer_type"],
         "different actual selected numeric nil-observed source proof")
    def region(r,package):
        keys(r,"package file start end sha256 file_sha256","different numeric checked source region")
        need(r["package"]==package and integer(r["start"]) and
             integer(r["end"],r["start"]+1) and digest(r["sha256"]),
             "different checked numeric source physical interval")
        pin(package,r["file"],r["file_sha256"])
        return (r["start"],r["end"],r["sha256"])
    region(n["public_source"],"strconv");region(n["private_numeric_source"],"internal/strconv")
    causes=seq(n["cause_sources"],"missing two original numeric source cause rows")
    need(len(causes)==2 and [(r["role"],r["variable"]) for r in causes]==[("range","ErrRange"),("syntax","ErrSyntax")],
         "different original numeric cause identities")
    previous=-1
    for row,text in zip(causes,(b"value out of range",b"invalid syntax")):
        need(integer(row["source_init_ordinal"],previous+1) and row["text_sha256"]==sha(text),
             "different original numeric source cause order/text")
        previous=row["source_init_ordinal"]
        a,b,_=region(row["declaration"],"strconv");x,y,_=region(row["rhs"],"strconv")
        need(a<x<y<=b,"different original numeric cause source RHS")
    expected={(2243,2281,"b8ff4492603d66f6aa8800d9624e5dfd90d4d41157e6fb4c5fc2bfed00fe4d97"),
              (2357,2397,"4cfc1e5bafe121435d49442746b4369f0a512879851f9e8831a8a67799bfc318")}
    seen=set()
    for row in seq(n["sites"],"missing actual original numeric call sites"):
        site_ids(row,"function instance block error_result","index")
        need(row["caller_package"]==READONLY and row["region"]["file"]==VLOG,
             "different original ParseUint caller")
        anchor=region(row["region"],READONLY)
        need(anchor in expected and anchor not in seen,"different actual original ParseUint source call")
        seen.add(anchor)
    need(seen==expected,"incomplete original checked ParseUint source sites")
    for row in seq(n["nil_observed_error_slots"],"missing actual numeric nil-only slots",False):
        site_ids(row,"function symbol","")


def verify_v1_no_grant_census(stderr,stdout,exit_status,manifest,manifest_sha256,source_sha256,native_binary_sha256):
    """Return the actual checked-source census only. Other refusal is STOP."""
    need(type(stderr) is bytes and stdout==b"" and type(exit_status) is int and exit_status==2,
         "missing exact actual fail-closed compiler process status/streams")
    need(all(digest(x) for x in (manifest_sha256,source_sha256,native_binary_sha256)) and
         sha(compact(manifest))==manifest_sha256,"different exact materialized manifest/source/native custody")
    owners,pin,spec=manifest_inventory(manifest)
    lines=stderr.split(b"\n")
    if lines and lines[-1]==b"":lines.pop()
    need(lines and all(lines),"different actual compiler stderr line transport")
    phase_records(lines[:-1])
    reject=decode(lines[-1])
    keys(reject,"code path line column detail","different actual fail-closed CLI Reject object")
    need(reject["code"]=="typed-ir-unsupported" and reject["path"]=="" and
         type(reject["line"]) is int and type(reject["column"]) is int and reject["line"]==reject["column"]==0 and
         type(reject["detail"]) is str,"different actual fail-closed CLI typed Reject")
    detail=reject["detail"]
    need(detail.startswith(CENSUS) and detail.count(CENSUS)==1,
         "compiler STOP before requested no-grant observer census: "+detail)
    actual=decode(detail[len(CENSUS):])
    keys(actual,"schema program_scope source_sha256 native_binary_sha256 manifest_sha256 roles v5_source_evidence","different actual v5 observer census envelope")
    need(actual["schema"]=="typed-ir-dependency-capsule-observer-census/v1" and
         actual["program_scope"]=="fixed_command_pre_emission_no_grant" and
         actual["source_sha256"]==source_sha256 and actual["native_binary_sha256"]==native_binary_sha256 and
         actual["manifest_sha256"]==manifest_sha256,"different actual no-grant source/manifest/native receipt identity")
    roles=unique(actual["roles"],"role","different actual provider observer role roster")
    need(list(roles)==sorted(roles) and {"capsule.resource","capsule.local_resource","capsule.endian","capsule.crc","capsule.text_errors","capsule.values","stock","interface"}<=set(roles),
         "incomplete or noncanonical actual observer owner roles")
    for role,row in roles.items():
        keys(row,"role observed_packages","different actual observer role fields")
        observed=seq(row["observed_packages"],"different actual provider observer package rows",False)
        need(all(type(p) is str and p in owners for p in observed) and observed==sorted(set(observed)),
             "different actual canonical observed source owner list: "+role)
    e=actual["v5_source_evidence"]
    need(type(e) is dict and set(e)=={"schema","provider_grant","source_effect_authority","rust_emitted"}|set(ROW_KEYS)|{k+"_sha256" for k in ROW_KEYS}
         and e["schema"]=="go2rust-v5-checked-source-preflight/v1" and
         all(e[k] is False for k in ("provider_grant","source_effect_authority","rust_emitted")),
         "different actual no-grant source proof authority flags or complete evidence roster")
    for name in ROW_KEYS:
        need(type(e[name]) is dict and digest(e[name+"_sha256"]) and
             sha(compact(e[name],go=True))==e[name+"_sha256"],
             "different actual nested Go receipt digest: "+name)
    local_and_dual(e,pin,spec)
    owned_receipt(e,pin,spec)
    b=spread_receipts(e,pin)
    guarded_receipt(e,pin,b)
    lexical_and_numeric(e,pin)
    return actual
