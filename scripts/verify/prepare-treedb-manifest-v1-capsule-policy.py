"""Pure exact-custody preparation for the actual retained V1 manifest observer.

This source-only component authenticates the current #891 selected metadata
and materializes an INCOMPLETE proposed policy template from the exact prior
no-grant v3 manifest. It does not produce an active capsule manifest. In
particular, unknown current source-layout/hand/effect authority is never
silently promoted or removed. No Go, Rust, native program, or translation is
run. The later exact checked-source review must complete the explicit local
resource and effect roles before a separate no-grant compiler preflight.
"""
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import stat
import types

INDEX_SHA = "6356b9d6777cdc2ebe4723d7c73e56236c68725aec8fb21f3c53df432221037c"
INDEX_BYTES = 2323
OLD_HELPER_SHA = "4a6fc44b6c1dba1b23bdef545be9d79288439447fbfda8733bca01d916dff15a"
OLD_HELPER_BYTES = 20489
SOURCE_PIN = (1227505,"5dfc52f45cf79f8c7d50b3105c238ed7566a0d66b02c059dac3701e7895bff1c")
CANDIDATE_PIN = (15223609,"004d23ef63a03d5cf28af5441a74d79b824cd81b8e37f6eb8821129d75c00fe4")
LIST_PIN = (440620,"cbd9bee3877b52eaf8dff675967447cdf19c67deaeb6bf5e29a4db7a200edd36")
LINKED_PIN = (31859,"021302781dfdc7ccabad865eeee1f3177c80a4115e33e8ec39983aeb819115c6")
NATIVE_PIN = (3525335,"2b506c05fb0832bae172677b2493f28b102b33b800ba2694ced7c30b3fbcb0c1")
MAIN = "treedb.dev/cmd/page_manifest_probe"
READONLY = "treedb.dev/readonly"
NODE = "treedb.dev/internal/node"
HAND_FIXTURE = "testdata/typed_ir/treedb_page_manifest_native/cmd/page_manifest_probe"
HAND_PINS = {
    "vlog_construct": ("manual-vlog-construct.rs",2321,"794e4ad5c4bdce8cc9ea92c03a00a4ebf44a88cfb51153ab8bd8097faafd1718"),
    "vlog_scan": ("manual-vlog-scan.rs",2640,"902b5a2859b4be6b9585e88789188c9fe1c5dff9a757541d3e57e4824b3b0b35"),
    "vlog_contains": ("manual-vlog-contains.rs",570,"9311dfdcef1a80f4b202d3c9a215635e3f6a3bf8c2967100720169073b22e2a2"),
    "vlog_retire": ("manual-vlog-retire.rs",593,"b7ab274535ef4f844ae6b254d08dc819c50b16c0ac723c6999ee1b66b18016e4"),
}
PRIMITIVES = {"bool","string","int","int8","int16","int32","int64","uint","uint8","uint16","uint32","uint64"}
INTEGER_PRIMITIVES = PRIMITIVES - {"bool","string"}
EXPECTED_CANDIDATE_TOTALS = {
    "files":2971, "members":17157, "effects":1875, "blockers":2625,
    "ignored":112, "local":18, "source_members":26348,
    "declarations":13885, "go_files":1145, "compiled_go_files":1144,
}
ROLES = (
    ("path/filepath","stock_filepath_base_checked",("Base",)),
    ("strings","stock_strings_byte_lexical",("HasPrefix","HasSuffix","IndexByte","TrimPrefix","TrimSpace","TrimSuffix")),
    ("strconv","stock_strconv_parse_uint",("ParseUint",)),
)


def req(ok, message):
    if not ok:
        raise ValueError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def pinned(raw, pin, detail):
    req(isinstance(raw, bytes) and (len(raw),sha(raw)) == pin, detail)
    return raw


def old_helper():
    path = Path(__file__).absolute().with_name("prepare-treedb-root-record-capsule-policy.py")
    req(path.resolve(strict=True) == path and stat.S_ISREG(path.lstat().st_mode),
        "different original reviewed v3 materializer path")
    raw = pinned(path.read_bytes(),(OLD_HELPER_BYTES,OLD_HELPER_SHA),
                 "different original reviewed v3 materializer")
    old = types.ModuleType("retained_actual_v3_policy")
    old.__file__ = str(path)
    exec(compile(raw,str(path),"exec"),old.__dict__)
    return old


def checked_packet(old, index_path):
    path = old.anchored(index_path)
    idx = old.decode(old.read_exact(path,INDEX_SHA,INDEX_BYTES))
    old.exact_keys(idx,"schema compact_sha256 compact_bytes parts authority manifest_output_authorized",
                   "V1 metadata-custody index")
    req(idx["schema"] == "treedb-v1-manifest-actual891-source-policy-custody-index/v1"
        and idx["manifest_output_authorized"] is False
        and len(idx["parts"]) == 13
        and idx["compact_bytes"] == 307472
        and idx["compact_sha256"] == "b7a6b56b63a951462485238b8f74422139fd7f067f376713081dcc505a0dd603",
        "different source-only current V1 review index")
    chunks = []
    for i,item in enumerate(idx["parts"],1):
        old.exact_keys(item,"file bytes sha256","V1 metadata fragment")
        req(item["file"] == f"part-{i:02d}.json.chunk"
            and type(item["bytes"]) is int and item["bytes"] > 0 and old.is_sha(item["sha256"]),
            "different ordered V1 metadata fragment")
        chunks.append(old.read_exact(path.parent/item["file"],item["sha256"],item["bytes"]))
    raw = pinned(b"".join(chunks),(idx["compact_bytes"],idx["compact_sha256"]),
                 "different complete actual current V1 metadata packet")
    packet = old.decode(raw)
    old.exact_keys(packet,
        "schema raw_authority source_header candidate_header actual_owner_rows ordered_effective_native_groups actual_native_binary local_source_candidate planned_roles pending scope",
        "V1 metadata-custody packet")
    req(packet["schema"] == "treedb-v1-manifest-actual891-source-policy-custody/v1"
        and len(packet["actual_owner_rows"]) == 168
        and len(packet["ordered_effective_native_groups"]) == 61
        and packet["actual_native_binary"] == {"bytes":NATIVE_PIN[0],"sha256":NATIVE_PIN[1]}
        and len(packet["pending"]) == 5
        and packet["local_source_candidate"]["owned_layout_or_unentered_body_grant"] is False
        and packet["local_source_candidate"]["local_hand_input_pins_pending"] is True
        and [(r["path"],r["provider"],tuple(r["supported"])) for r in packet["planned_roles"]] == list(ROLES)
        and all(r["role"] == "stock_checked" for r in packet["planned_roles"]),
        "different exact current no-authority source policy proposal")
    return packet


def checked_selection_rows(old, raw):
    pinned(raw,LIST_PIN,"different exact current actual Go selection stream")
    def invalid_constant(value):
        raise ValueError("invalid selection JSON constant "+value)
    decoder = json.JSONDecoder(object_pairs_hook=old.no_duplicate_keys,parse_constant=invalid_constant)
    txt = raw.decode("utf-8")
    pos = 0
    result = {}
    while pos < len(txt):
        while pos < len(txt) and txt[pos] in " \t\r\n":
            pos += 1
        if pos == len(txt):
            break
        row,pos = decoder.raw_decode(txt,pos)
        req(type(row) is dict and type(row.get("ImportPath")) is str and row["ImportPath"]
            and row["ImportPath"] not in result,
            "different unique actual selected Go package row")
        result[row["ImportPath"]] = row
    req(len(result) == 168,"different complete actual selection row census")
    return result


def checked_current_owner_rows(old, packet, candidate_raw, source_raw, listed_raw, content_dir,
                               prior_candidate_raw, prior_source_raw):
    c = old.decode(pinned(candidate_raw,CANDIDATE_PIN,"different actual retained current V1 candidate"))
    src = old.decode(pinned(source_raw,SOURCE_PIN,"different actual retained current V1 source"))
    prior_c = old.decode(pinned(prior_candidate_raw,(15223609,old.CANDIDATE_SHA),
                               "different authenticated prior v3 candidate"))
    prior_s = old.decode(pinned(prior_source_raw,(1227517,old.SOURCE_SHA),
                               "different authenticated prior v3 source"))
    listed = checked_selection_rows(old,listed_raw)
    old.exact_keys(src,"schema root main packages","actual current native source")
    old.exact_keys(c,
        "schema root main go_version go_list_sha256 source_snapshot_sha256 physical_content_count package_count local_package_count nonlocal_package_count ignored_test_count no_provider_grant source_effect_authority program_execution rust_translation packages",
        "actual current candidate")
    req({k:v for k,v in src.items() if k!="packages"} == packet["source_header"]
        and {k:v for k,v in c.items() if k!="packages"} == packet["candidate_header"]
        and src["root"] == c["root"] == prior_c["root"] == prior_s["root"]
        and src["main"] == c["main"] == MAIN and prior_c["main"] == prior_s["main"] == old.MAIN
        and len(c["packages"]) == len(src["packages"]) == len(prior_c["packages"]) == len(prior_s["packages"]) == 168,
        "different exact current and prior selected source identity")
    paths,physical,changed,totals = set(),{},set(),Counter()
    owner_rows = packet["actual_owner_rows"]
    for i,(r,row,source,before,before_source) in enumerate(zip(
            owner_rows,c["packages"],src["packages"],prior_c["packages"],prior_s["packages"],strict=True),1):
        old.exact_keys(row,
            "path name standard module files export_path export_sha256 imports members local_effects blockers local member_basis source_members declaration_candidates ignored_test_files",
            "actual current candidate owner")
        old.exact_keys(source,
            "path name dir module_path module_version module_sum go_mod_sum go_mod_sha256 go_version go_files compiled_go_files files export_path export_sha256 imports import_map",
            "actual current native source owner")
        old.exact_keys(r,
            "ordinal path name export_path export_sha256 source_row_sha256 source_row_insertion_sha256 candidate_row_sha256 selection_row_sha256 standard local module member_basis files members effects blockers source_members declarations file_triples_sha256 member_sha256 effect_sha256 blocker_sha256 source_member_sha256 declaration_sha256 imports_sha256 go_files compiled_go_files",
            "actual H current owner digest row")
        name = row["path"]
        req(i==r["ordinal"] and name==r["path"]==source["path"] and name not in paths
            and row["name"]==r["name"]==source["name"] and name in listed
            and row["local"] is r["local"] and row["standard"] is r["standard"]
            and row["module"]==r["module"] and row["member_basis"]==r["member_basis"]
            and sha(old.canonical(row))==r["candidate_row_sha256"]
            and sha(old.canonical(source,sort_keys=True))==r["source_row_sha256"]
            and sha(old.canonical(source))==r["source_row_insertion_sha256"]
            and sha(old.canonical(listed[name],sort_keys=True))==r["selection_row_sha256"]
            and row["files"]==source["files"] and row["imports"]==source["imports"]
            and row["export_path"]==source["export_path"]==r["export_path"]
            and row["export_sha256"]==source["export_sha256"]==r["export_sha256"]
            and all(dep in paths for dep in row["imports"]),
            "different actual current source/candidate/selected export owner: "+name)
        paths.add(name)
        module = row["module"]
        if module is None:
            req(row["standard"] is True and row["local"] is False
                and source["module_path"]==source["module_version"]=="",
                "different actual canonical stock owner "+name)
        else:
            old.exact_keys(module,"path version sum go_mod_sum go_mod_sha256 go_version","candidate module")
            req(module=={"path":source["module_path"],"version":source["module_version"],
                        "sum":source["module_sum"],"go_mod_sum":source["go_mod_sum"],
                        "go_mod_sha256":source["go_mod_sha256"],"go_version":source["go_version"]}
                and row["standard"] is False and row["local"] is (module["path"]=="treedb.dev"),
                "different exact actual local/module owner "+name)
        triples = [[f["name"],f["role"],f["sha256"]] for f in row["files"]]
        for values,count_key,digest_key in (
            (triples,"files","file_triples_sha256"),(row["members"],"members","member_sha256"),
            (row["local_effects"],"effects","effect_sha256"),(row["blockers"],"blockers","blocker_sha256"),
            (row["source_members"],"source_members","source_member_sha256"),
            (row["declaration_candidates"],"declarations","declaration_sha256")):
            req(len(values)==r[count_key] and sha(old.canonical(values))==r[digest_key],
                "different exact original V1 lexical "+count_key+" inventory: "+name)
        req(sha(old.canonical(row["imports"]))==r["imports_sha256"]
            and len(source["go_files"] or [])==r["go_files"]
            and len(source["compiled_go_files"] or [])==r["compiled_go_files"],
            "different exact actual selected source/import row "+name)
        if i<=166:
            req(row==before and source==before_source,
                "different complete unchanged prior and current owner: "+name)
        else:
            expected = READONLY if i==167 else MAIN
            prior_name = READONLY if i==167 else old.MAIN
            req(name==expected and before["path"]==before_source["path"]==prior_name
                and row["local"] is True and before["local"] is True
                and row["module"]==before["module"] and row["imports"]==before["imports"]
                and row["local_effects"]==before["local_effects"] and row["blockers"]==before["blockers"],
                "different exact revised current original generated owner")
            changed.add(name)
        totals.update(files=len(row["files"]),members=len(row["members"]),
                      effects=len(row["local_effects"]),blockers=len(row["blockers"]),
                      ignored=len(row["ignored_test_files"]),local=int(row["local"]),
                      source_members=len(row["source_members"]),declarations=len(row["declaration_candidates"]),
                      go_files=len(source["go_files"] or []),compiled_go_files=len(source["compiled_go_files"] or []))
        for f in row["files"]:
            old.exact_keys(f,"name role physical sha256 bytes","actual current physical source")
            pin,size = f["sha256"],f["bytes"]
            req(old.is_sha(pin) and type(size) is int and size>=0
                and (pin not in physical or physical[pin] in (None,size)),
                "different actual current physical file extent/digest")
            physical[pin] = size
        if row["export_sha256"]:
            req(old.is_sha(row["export_sha256"]) and row["export_path"],
                "different actual current selected archive")
            physical.setdefault(row["export_sha256"],None)
        else:
            req(name=="unsafe" and not row["export_path"],"missing actual current selected archive")
    req(len(paths)==168 and set(listed)==paths and changed=={READONLY,MAIN}
        and dict(totals)==EXPECTED_CANDIDATE_TOTALS and len(physical)==3063,
        "different complete current V1 source/candidate/export census")
    root = old.anchored(content_dir,directory=True)
    req({p.name for p in root.iterdir()}==set(physical),"different exact retained V1 content roster")
    for digest,size in physical.items():
        old.read_exact(root/digest,digest,size)
    return {row["path"]:row for row in c["packages"]}


def checked_linked_groups(old,packet,raw,paths):
    linked = old.decode(pinned(raw,LINKED_PIN,"different actual current V1 native linked metadata"))
    req(linked["binary_sha256"]==NATIVE_PIN[1] and linked["binary_bytes"]==NATIVE_PIN[0]
        and linked["build_path"]==MAIN and linked["go_version"]=="go1.26.3"
        and linked["other_linked_task_symbols"]==[],
        "different actual current native linkage identity")
    seen,ordered = {},[]
    raw_functions = 0
    for kind,count in (("runtime",3),("main",61)):
        group = linked[kind+"_list"]
        req(group["len"]==count and len(group["tasks"])==count,
            "different actual current raw linked task array")
        for ordinal,task in enumerate(group["tasks"],1):
            old.exact_keys(task,"symbol record state nfns functions","current actual linked task")
            sym = task["symbol"]
            req(sym.endswith("..inittask") and sym.removesuffix("..inittask") in paths
                and task["nfns"]==len(task["functions"]),
                "different actual native task/function identity")
            raw_functions += len(task["functions"])
            if sym in seen:
                req(task==seen[sym],"different repeated raw actual native task")
                continue
            seen[sym]=task
            ordered.append((kind,ordinal,task))
    req(len(ordered)==61 and raw_functions==96
        and sum(len(t["functions"]) for _,_,t in ordered)==87,
        "different complete current raw/effective actual native groups")
    result = []
    for i,((kind,ordinal,task),r) in enumerate(zip(ordered,packet["ordered_effective_native_groups"],strict=True),1):
        name = task["symbol"].removesuffix("..inittask")
        got={"effective_ordinal":i,"first_list":kind,"first_list_ordinal":ordinal,
             "symbol":task["symbol"],"package":name,"task_record_sha256":sha(old.canonical(task)),
             "record_sha256":task["record"]["sha256"],
             "functions":[[f["symbol"],f["code"]["sha256"],f["code"]["size"]] for f in task["functions"]]}
        req(got==r,"different exact current runtime-first effective native task: "+name)
        result.append(got)
    return result


def checked_local_source_candidate(old,packet,readonly,content_dir):
    local = packet["local_source_candidate"]
    req(local["owner"]==readonly["path"]==READONLY and local["kind"]=="local_nominal_resource_v1"
        and local["file"]=="readonly/vlog.go" and local["source_effects"]==readonly["local_effects"]
        and len(local["source_effects"])==13 and readonly["blockers"]==[],
        "different exact original readonly source lexical effect roster")
    file = [f for f in readonly["files"] if f["name"]=="vlog.go"]
    req(len(file)==1 and file[0]["sha256"]==local["file_sha256"],
        "different actual original local nominal source file")
    raw = old.read_exact(old.anchored(content_dir,directory=True)/file[0]["sha256"],file[0]["sha256"],file[0]["bytes"])
    decls = readonly["declaration_candidates"]
    def region(row):
        req(sum(x==row for x in decls)==1 and row["file"]=="vlog.go",
            "different actual checked-source candidate declaration row")
        lo,hi=row["declaration_start"],row["declaration_end"]
        req(0<=lo<hi<=len(raw) and sha(raw[lo:hi])==row["declaration_sha256"],
            "different actual original declaration bytes "+row["name"])
        if "body_start" in row:
            lo,hi=row["body_start"],row["body_end"]
            req(row["declaration_start"]<=lo<hi<=row["declaration_end"]
                and sha(raw[lo:hi])==row["body_sha256"],
                "different actual original body bytes "+row["name"])
    region(local["type_spec"])
    for row in local["operations"]+local["callbacks"]+local["owned_body_candidates"]:
        region(row["original"])
        if "source_call" in row:
            call=row["source_call"]
            lo,hi=call["start"],call["end"]
            req(0<=lo<hi<=len(raw) and raw[lo:hi]==call["literal"].encode("utf-8")
                and sha(raw[lo:hi])==call["sha256"],
                "different original lexical callback/owned-body call source anchor")
    for row in local["private_nested_type_candidates"]+local["other_same_receiver_source_declarations"]:
        region(row)
    req(len(local["operations"])==4 and len(local["callbacks"])==3
        and len(local["owned_body_candidates"])==1 and len(local["private_nested_type_candidates"])==3
        and len(local["other_same_receiver_source_declarations"])==18
        and local["owned_layout_or_unentered_body_grant"] is False
        and local["local_hand_input_pins_pending"] is True,
        "different explicit original local source candidate only")
    return local


def primitive_tuple(text):
    """Only textual flat primitive fields, no checked-type assumption.

    All actual callback source signature bytes have already been pinned.
    This grammar permits a wholly unnamed list or a wholly named list,
    including a comma group before its explicit primitive type. It
    refuses ambiguity, aliases, generics, variadics, and nested types.
    The actual compiler must still verify canonical Go type identities.
    """
    text=text.strip()
    if not text:
        return []
    fields=[part.strip().split() for part in text.split(",")]
    req(all(1<=len(x)<=2 for x in fields),"unsupported original callback field grammar")
    if all(len(x)==1 for x in fields):
        result=[x[0] for x in fields]
        req(all(t in PRIMITIVES for t in result),"unsupported original unnamed callback primitive")
        return result
    result,pending=[],[]
    names=set()
    for part in fields:
        name=part[0]
        req(re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",name) is not None
            and name not in PRIMITIVES and (name=="_" or name not in names),
            "ambiguous or unsupported original named callback primitive")
        if name!="_":
            names.add(name)
        pending.append(name)
        if len(part)==2:
            t=part[1]
            req(t in PRIMITIVES,"unsupported original named callback type")
            result.extend([t]*len(pending))
            pending=[]
    req(not pending,"incomplete original named callback field group")
    return result


def callback_header_candidate(old,raw,row):
    lo,hi=row["declaration_start"],row["body_start"]
    req(0<=lo<hi<row["body_end"]<=len(raw)
        and sha(raw[lo:row["declaration_end"]])==row["declaration_sha256"]
        and sha(raw[hi:row["body_end"]])==row["body_sha256"],
        "different actual original callback source region")
    header=raw[lo:hi]
    text=header.decode("ascii")
    match=re.fullmatch(r"func[ \t\r\n]+([A-Za-z_][A-Za-z0-9_]*)[ \t\r\n]*\(([^()]*)\)[ \t\r\n]*(.*?)\s*",
                       text,re.DOTALL)
    req(match is not None and match[1]==row["name"],
        "unsupported original receiverless primitive callback signature")
    args=primitive_tuple(match[2])
    ret=match[3].strip()
    if ret.startswith("(") and ret.endswith(")"):
        result=primitive_tuple(ret[1:-1])
    else:
        req(ret in PRIMITIVES,"unsupported original single callback result")
        result=[ret]
    signature={"domain":"go.local-resource-callback-abi/v1","mode":"callback","owner":"","args":args,"results":result}
    return {"function":row["name"],"source_header_start":lo,"source_header_end":hi,
            "source_header_sha256":sha(header),"source_primitive_tags":signature,
            "signature_sha256":sha(old.canonical(signature)),
            "actual_checked_signature_authority":False}


def local_resource_input_candidate(old,packet,current,content_dir,repository):
    local=checked_local_source_candidate(old,packet,current[READONLY],content_dir)
    file=[f for f in current[READONLY]["files"] if f["name"]=="vlog.go"][0]
    raw=old.read_exact(old.anchored(content_dir,directory=True)/file["sha256"],file["sha256"],file["bytes"])
    repo=old.anchored(repository,directory=True)
    def member(row):
        original=row["original"]
        return {"role":row["role"],"function":original["name"],"go_file":local["file"],
                "go_sha256":local["file_sha256"],"declaration_sha256":original["declaration_sha256"],
                "body_sha256":original["body_sha256"]}
    ops=[]
    hands=[]
    for row in local["operations"]:
        role=row["role"]
        req(role in HAND_PINS,"different exact selected original VLog member role")
        name,size,digest=HAND_PINS[role]
        path=HAND_FIXTURE+"/"+name
        old.read_exact(repo/path,digest,size)
        op=member(row)
        op["mode"]=row["mode"]
        # The actual capsule v5 local hand loader joins RustFile to the
        # directory of cmd/page_manifest_probe/dependency-capsules.json.
        # Preserve the separate actual module-relative physical staging
        # path; never repeat the command directory in the manifest field.
        op["rust_file"]=name
        op["rust_sha256"]=digest
        ops.append(op)
        hands.append({"role":role,"repository_path":path,"staged_go_module_path":"cmd/page_manifest_probe/"+name,
                      "manifest_relative_rust_file":name,"bytes":size,"sha256":digest})
    req(len(ops)==4 and {op["role"] for op in ops}==set(HAND_PINS),
        "different exact four source-bound hand input roles")
    callbacks=[]
    calls=[]
    headers=[]
    by_role={}
    for row in local["callbacks"]:
        callbacks.append(member(row))
        role=row["role"]
        header=callback_header_candidate(old,raw,row["original"])
        req(role not in by_role,"duplicate actual original callback candidacy")
        by_role[role]=header["source_primitive_tags"]
        headers.append(dict(header,role=role))
        call=row["source_call"]
        calls.append({"caller_role":"vlog_scan","callback_role":role,"go_file":local["file"],
                      "go_sha256":local["file_sha256"],"start":call["start"],"end":call["end"],
                      "call_sha256":call["sha256"],"signature_sha256":header["signature_sha256"]})
    req(set(by_role)=={"parse_id","decode_id","compact_leaf"},
        "different exact selected original callback role roster")
    parse,decode,compact=(by_role[x] for x in ("parse_id","decode_id","compact_leaf"))
    req(parse["args"]==["string"] and parse["results"]==["uint32","bool"]
        and decode["args"]==["uint32"] and len(decode["results"])==2
        and all(t in INTEGER_PRIMITIVES for t in decode["results"])
        and compact["args"]==[decode["results"][0],"string"] and compact["results"]==["bool"],
        "different original primitive VLog callback ABI candidate")
    # This is the exact source/hand input candidate. Header digests come
    # from physically restored original source, never a guessed type
    # signature. Its resource body/source/graph and effect proof is not
    # yet complete, so do not place it in any compiler input manifest.
    # Three exact same-owner private TypeSpecs directly mentioned by the
    # original nominal layout. These are candidate source rows only. The
    # actual canonical source checker must rejoin the typed closure,
    # classify every other original source mention and refuse any
    # independently reached source/registry/Graph/IR observer. No wildcard
    # private package or method-body omission follows from this array.
    candidates=sorted(local["private_nested_type_candidates"],key=lambda row:row["declaration_start"])
    req([(row["name"],row["declaration_start"],row["declaration_end"]) for row in candidates]==
        [("frameCacheKey",3103,3156),("cachedGroupedFrame",3163,3284),("vlogSegment",3291,3468)],
        "different exact selected original nested private type candidate roster")
    owned_types=[{"type":row["name"],"go_file":local["file"],"go_sha256":local["file_sha256"],
                  "type_sha256":row["declaration_sha256"]} for row in candidates]
    spec={"kind":"local_nominal_resource_v1","package":READONLY,"type":"vlogStore",
          "go_file":local["file"],"go_sha256":local["file_sha256"],
          "type_sha256":local["type_spec"]["declaration_sha256"],"operations":ops,
          "owned_bodies":[member(row) for row in local["owned_body_candidates"]],
          "callbacks":callbacks,"callback_calls":calls,"owned_types":owned_types}
    return {"schema":"treedb-v1-original-local-resource-input-candidate/v1","source_spec":spec,
            "exact_hand_inputs":hands,"source_callback_header_candidates":headers,
            "private_nested_type_candidates":local["private_nested_type_candidates"],
            "other_same_receiver_source_declarations":local["other_same_receiver_source_declarations"],
            "actual_checked_source_ownership_authority":False,"actual_checked_signature_authority":False,
            "source_effect_authority":False,"preflight_manifest_output_authorized":False}


def policy_candidate(old,packet,old_manifest,current,groups,local_input_candidate):
    # Only the exact earlier no-grant v3 template may be the starting
    # point. It predates the v4 Node source subset; never import that
    # later selected generated Node or its prior observer grants.
    pinned(old.canonical(old_manifest),(old.PREFLIGHT_BYTES,old.PREFLIGHT_SHA),
           "different exact original prior v3 policy template")
    req(old_manifest["schema"]=="go2rust-dependency-capsules/v3"
        and old_manifest["provider_observers"]==[],
        "different exact earlier no-grant policy")
    rowset={p["path"]:p for p in old_manifest["packages"]}
    req(len(rowset)==150 and len(old_manifest["local_packages"])==18,
        "different prior exact complete selected role roster")
    # Exact authenticated prior v3 role rows were independently read from
    # the immutable old policy chunks. They are not inferred from package
    # names. The six plain-Go lexical graph nodes reuse their exact stock
    # roles; bytealg is a separately authenticated transitive assembly
    # inventory, never a seventh plain-Go graph node.
    for name,count in (("internal/bytealg",28),("internal/stringslite",0),
                       ("internal/filepathlite",1),("unicode",507),("unicode/utf8",2),
                       ("path/filepath",4),("strings",1),("strconv",8)):
        p=rowset[name]
        req(p["role"]=="stock_inventory" and p["provider"]=="implementation_private"
            and p["supported"]==[] and len(p["effects"])==count
            and all(e["disposition"]=="unrepresented" and e["phase"]=="source_only" for e in p["effects"]),
            "different exact prior lexical/NumError source-only candidate row "+name)
    # Clone authenticated source bytes, not caller-editable prior policy
    # state. Keep all existing effect rows unchanged; their disposition
    # is still only a candidate. Current lexical tables and NumError
    # roots have unresolved actual source/native phase proof.
    base=old.decode(old.canonical(old_manifest))
    rows={p["path"]:p for p in base["packages"]}
    for name,provider,supported in ROLES:
        row=rows[name]
        req(not row["supported"] and row["module"] is None
            and row["role"]=="stock_inventory" and row["provider"]=="implementation_private"
            and [(p["name"],p["kind"]) for p in row["unsupported"]]
                ==[(p["name"],p["kind"]) for p in current[name]["members"]],
            "different authenticated prior unentered stock member roster: "+name)
        chosen=set(supported)
        found=[]
        remaining=[]
        for member in row["unsupported"]:
            if member["name"] in chosen:
                req(member["kind"]=="function","different actual selected original stock callable")
                found.append({"name":member["name"],"kind":member["kind"],
                    "reason":"Candidate exact selected canonical operation only; actual checked source, operation, effect and no-grant observer proof required."})
            else:
                remaining.append(member)
        req({m["name"] for m in found}==chosen and len(found)==len(chosen),
            "missing exact selected original canonical stock function "+name)
        row["role"]="stock_checked"
        row["provider"]=provider
        row["supported"],row["unsupported"]=found,remaining
    fmt = rows["fmt"]
    req(fmt["provider"]=="stock_fmt_errorf_single_wrap"
        and [(m["name"],m["kind"]) for m in fmt["supported"]]==[("Errorf","function")],
        "different exact prior selected Errorf role")
    fmt["provider"]="stock_fmt_errorf_scalar_and_single_wrap"
    for row in base["local_packages"]:
        name=MAIN if row["path"]==old.MAIN else row["path"]
        req(name in current,"different actual current local package")
        if name in (READONLY,MAIN):
            req(row["disposition"]=="generated" and row["provider"]=="generated_local"
                and row["supported"]==row["unsupported"]==row["effects"]==[],
                "different prior exact ordinary generated source role")
            row["path"]=name
            row["files"]=[{"name":f["name"],"role":f["role"],"sha256":f["sha256"]} for f in current[name]["files"]]
        else:
            req(row["files"]==[{"name":f["name"],"role":f["role"],"sha256":f["sha256"]} for f in current[name]["files"]],
                "different unchanged actual local source inventory")
        if name==NODE:
            req(row["disposition"]=="source_only" and row["provider"]=="omitted_local",
                "different original source-only Node policy")
    req(len({r["path"] for r in base["local_packages"]})==18,
        "different complete current local source role census")
    prior_omissions={r["package"]:r for r in base["native_task_group_omissions"]}
    req(len(prior_omissions)==56 and NODE in prior_omissions and "path/filepath" in prior_omissions,
        "different exact prior candidate omission roster")
    new=[]
    for g in groups:
        before=prior_omissions.pop(g["package"],None)
        if before is not None:
            req(before["task_symbol"]==g["symbol"] and before["reason"],
                "different exact candidate native group identity")
            # Rebind the current measured raw task. The old omission
            # reason remains provisional; final actual source/effect
            # closure must independently validate every omission.
            new.append(dict(before,native_task_sha256=g["task_record_sha256"]))
    req(not prior_omissions and len(new)==56,"different complete current native group candidates")
    # Retain the previous absolute ordering of those same effective
    # native groups from the newly authenticated runtime-first sequence.
    base["native_task_group_omissions"]=new
    manual=base["manual_resources"]
    req(len(manual)==1 and manual[0]["package"]=="treedb.dev/internal/pager"
        and "view_carrier_mode" not in manual[0] and "view_copy_out_mode" not in manual[0],
        "different prior exact readonly Pager resource candidate")
    manual[0]["view_carrier_mode"]=""
    manual[0]["view_copy_out_mode"]="bounded_spread_append_no_growth"
    base["schema"]="go2rust-dependency-capsules/v5"
    base["bounded_spread_append"]="checked_preallocated_no_growth"
    base["guarded_resource_error_wrap"]="direct_guarded_selected_resource_error"
    req("local_resources" not in base and base["provider_observers"]==[],
        "unexpected complete or granted candidate")
    # Intentionally no local_resources key: exact later D hand inputs
    # and prospective primitive source header digests are separate, but
    # actual nested type/no-live and source effect proof is still absent.
    # This is rejected by the v5 decoder, not a stageable manifest.
    req(local_input_candidate["preflight_manifest_output_authorized"] is False,
        "unexpected active local resource input authority")
    return {"schema":"treedb-v1-manifest-source-policy-candidate-incomplete/v1",
            "candidate_template":base,"local_source_candidate":packet["local_source_candidate"],
            "local_resource_input_candidate":local_input_candidate,
            "explicit_unresolved":["Actual Go checker canonical typed callback signature equality."]
                +packet["pending"][1:],
            "preflight_manifest_output_authorized":False,
            "provider_observers":[],"source_effect_authority":False,"native_reexecution":False,
            "rust_translation":False}


def measured_v1_source_policy_candidate(actual_candidates_json,native_source,native_listed,linked,content_dir,
                                        reviewed_policy_index,prior_candidates_json,prior_native_source,
                                        prior_linked,prior_content_dir,prior_reviewed_policy_index,repository):
    """Pure exact-current partial source-policy candidate. Not a compiler input."""
    old=old_helper()
    prior=old.measured_root_record_policy(prior_candidates_json,prior_native_source,prior_linked,
                                         prior_content_dir,prior_reviewed_policy_index)
    packet=checked_packet(old,reviewed_policy_index)
    current=checked_current_owner_rows(old,packet,actual_candidates_json,native_source,native_listed,
                                       content_dir,prior_candidates_json,prior_native_source)
    groups=checked_linked_groups(old,packet,linked,set(current))
    local=local_resource_input_candidate(old,packet,current,content_dir,repository)
    return policy_candidate(old,packet,prior,current,groups,local)



# The measured third no-grant invocation rebuilt these exact old canonical
# bytes and reached the original nested Linux filepath operation. The old
# compact input and old Base-only candidate stay intact. This separate
# operation changes exactly one package role and its two actual members.
MEASURED_BASE_ONLY_MANIFEST_PIN = (6696996,
    "ad8d24503f4b55c02bcd261f4f50e2922c69d22dc568e45b24371491dbb01ea9")
FILEPATH_ROLE_BEFORE = "stock_filepath_base_checked"
FILEPATH_ROLE_AFTER = "stock_filepath_base_dir_fromslash_checked"
FILEPATH_SELECTED_BEFORE = ["Base"]
FILEPATH_SELECTED_AFTER = ["Base","Dir","FromSlash"]
FILEPATH_ROLE_DELTA_SCHEMA = "treedb-v1-measured-linux-filepath-role-delta/v1"
FILEPATH_SOURCE_PIN = (24121,"f6fa247c3c138cbadac8094d30597d305b487608655afffa7838719c58372b40")
FILEPATH_DECLARATION_PIN = (5996,6215,
    "c9f4dc8c23081752553a8f7108f9e1dfe56d78d6c0baac1c219e81b52b5650c1")
FILEPATH_CALLS = (
    ("Base",6127,6183,"filepath.Base(filepath.Dir(filepath.FromSlash(segPath)))",
        "a8ec2a71fd8b2b22dad702ba9cc6ed52cd4ed6568a3952ba0bb3c163a9b2c62c"),
    ("Dir",6141,6182,"filepath.Dir(filepath.FromSlash(segPath))",
        "d412b0573c1521fa880c0914aff2238178ac86aec8179b7734a59be2ddb6e446"),
    ("FromSlash",6154,6181,"filepath.FromSlash(segPath)",
        "435a372add33c144baa243b575815b198549a912eee89a4fe1591a6ec970ab4a"),
)


def checked_filepath_delta_source(old,content_dir):
    raw=old.read_exact(old.anchored(content_dir,directory=True)/FILEPATH_SOURCE_PIN[1],
                       FILEPATH_SOURCE_PIN[1],FILEPATH_SOURCE_PIN[0])
    lo,hi,digest=FILEPATH_DECLARATION_PIN
    req(0<=lo<hi<=len(raw) and sha(raw[lo:hi])==digest,
        "different actual original allowsCompactLeafPayload declaration")
    calls=[]
    for name,start,end,literal,call_digest in FILEPATH_CALLS:
        req(lo<=start<end<=hi and raw[start:end]==literal.encode("ascii")
            and sha(raw[start:end])==call_digest,
            "different measured nested original Linux filepath call: "+name)
        calls.append({"member":name,"start":start,"end":end,"sha256":call_digest,"literal":literal})
    start=FILEPATH_CALLS[-1][1]
    line=raw[:start].count(b"\n")+1
    column=start-raw.rfind(b"\n",0,start)
    req((line,column)==(243,39),"different measured actual original rejection source coordinate")
    return {"file":"readonly/vlog.go","file_bytes":len(raw),"file_sha256":sha(raw),
            "declaration":"allowsCompactLeafPayload","declaration_start":lo,"declaration_end":hi,
            "declaration_sha256":digest,"calls":calls,
            "observed_refusal":{"run":51718189402,"job":159878203728,
                "head":"7051ce36ea525478b11773ff785be4fc293fefa3",
                "path":"readonly/vlog.go","line":line,"column":column,
                "code":"typed-ir-unsupported","detail":"unrepresented actual selected byte lexical dependency operation"}}


def filepath_role_row(manifest):
    found=[(i,row) for i,row in enumerate(manifest["packages"]) if row["path"]=="path/filepath"]
    req(len(manifest["packages"])==150 and len(found)==1 and manifest["provider_observers"]==[],
        "different exactly selected original filepath package or nonempty observer input")
    return found[0]


def apply_measured_filepath_role_delta(old,base_manifest,content_dir):
    before_raw=pinned(old.canonical(base_manifest),MEASURED_BASE_ONLY_MANIFEST_PIN,
                      "different previous actual Base-only canonical no-grant manifest")
    original=old.decode(before_raw)
    index,before=filepath_role_row(original)
    req(before["role"]=="stock_checked" and before["provider"]==FILEPATH_ROLE_BEFORE
        and len(before["supported"])==1
        and [(m["name"],m["kind"]) for m in before["supported"]]==[("Base","function")]
        and before["supported"][0]["reason"]==
            "Candidate exact selected canonical operation only; actual checked source, operation, effect and no-grant observer proof required.",
        "different exact prior original Base-only supported member")
    old.exact_keys(before["supported"][0],"name kind reason","prior original Base-only candidate member")
    names=[m["name"] for m in before["unsupported"]]
    req(len(names)==26 and len(names)==len(set(names)) and "Base" not in names,
        "different authenticated old filepath unsupported roster")
    added=set(FILEPATH_SELECTED_AFTER)-set(FILEPATH_SELECTED_BEFORE)
    moved=[{"index":i,"member":m} for i,m in enumerate(before["unsupported"]) if m["name"] in added]
    req(len(moved)==2 and [r["member"]["name"] for r in moved]==["Dir","FromSlash"]
        and all(x["member"]["kind"]=="function" for x in moved),
        "different exact existing original filepath candidate functions")
    source=checked_filepath_delta_source(old,content_dir)
    modified=old.decode(before_raw)
    other_index,after=filepath_role_row(modified)
    req(index==other_index,"different original filepath owner position")
    after["provider"]=FILEPATH_ROLE_AFTER
    after["supported"]+= [dict(after["supported"][0],name=x["member"]["name"]) for x in moved]
    after["unsupported"]=[m for m in after["unsupported"] if m["name"] not in added]
    req([m["name"] for m in after["supported"]]==FILEPATH_SELECTED_AFTER
        and len(after["unsupported"])==24
        and all(after[k]==v for k,v in before.items() if k not in ("provider","supported","unsupported"))
        and set(after)==set(before),
        "different exact sole filepath package delta")
    # Independently bind all other package entries and top-level fields.
    req(original.keys()==modified.keys()
        and all(original[k]==modified[k] for k in original if k!="packages")
        and len(original["packages"])==len(modified["packages"])
        and all(a==b for i,(a,b) in enumerate(zip(original["packages"],modified["packages"],strict=True)) if i!=index),
        "unexpected non-filepath manifest member change")
    new_raw=old.canonical(modified)
    return modified,{"schema":FILEPATH_ROLE_DELTA_SCHEMA,
        "source":source,"package":"path/filepath","package_index":index,
        "old_manifest":{"bytes":len(before_raw),"sha256":sha(before_raw)},
        "new_manifest":{"bytes":len(new_raw),"sha256":sha(new_raw)},
        "old_package_sha256":sha(old.canonical(before)),"new_package_sha256":sha(old.canonical(after)),
        "old_provider":FILEPATH_ROLE_BEFORE,"new_provider":FILEPATH_ROLE_AFTER,
        "old_supported":before["supported"],"new_supported":after["supported"],
        "moved_unsupported":moved,"only_changed_fields":["provider","supported","unsupported"],
        "provider_observers":[],"provider_grant":False,"source_effect_authority":False,
        "native_reexecution":False,"rust_translation":False}


def verify_measured_filepath_role_delta(old,manifest,delta,content_dir):
    # Invert the two exact member moves at their actual original indices,
    # re-prove the measured previous canonical manifest byte pin, then
    # reapply independently. Rechecking only the current manifest hash
    # could not establish that other policy roles were unchanged.
    req(type(delta) is dict and delta.get("schema")==FILEPATH_ROLE_DELTA_SCHEMA,
        "unexpected measured filepath role delta receipt")
    current_raw=old.canonical(manifest)
    req(delta.get("new_manifest")=={"bytes":len(current_raw),"sha256":sha(current_raw)},
        "different current canonical lexical no-grant manifest")
    prior=old.decode(current_raw)
    index,row=filepath_role_row(prior)
    req(delta.get("package_index")==index and row["role"]=="stock_checked"
        and row["provider"]==FILEPATH_ROLE_AFTER and len(row["supported"])==3
        and delta.get("new_supported")==row["supported"]
        and [m["name"] for m in row["supported"]]==FILEPATH_SELECTED_AFTER,
        "different actual explicit extended lexical source roster")
    moved=delta.get("moved_unsupported")
    req(type(moved) is list and len(moved)==2,"different exact two moved original members")
    row["provider"]=FILEPATH_ROLE_BEFORE
    row["supported"]=row["supported"][:1]
    previous=-1
    for item,name in zip(moved,("Dir","FromSlash"),strict=True):
        old.exact_keys(item,"index member","moved original unsupported member")
        i,m=item["index"],item["member"]
        req(type(i) is int and previous<i<=len(row["unsupported"]) and m["name"]==name
            and m["kind"]=="function" and all(x["name"]!=name for x in row["unsupported"]),
            "different exact indexed original unsupported filepath member")
        row["unsupported"].insert(i,m)
        previous=i
    pinned(old.canonical(prior),MEASURED_BASE_ONLY_MANIFEST_PIN,
           "different restored exact original Base-only no-grant manifest")
    regenerated,recomputed=apply_measured_filepath_role_delta(old,prior,content_dir)
    req(old.canonical(regenerated)==current_raw and recomputed==delta,
        "different exact two-member source-only lexical manifest delta")
    return recomputed


def materialize_no_grant_candidate(actual_candidates_json,native_source,native_listed,linked,content_dir,
                                   reviewed_policy_index,prior_candidates_json,prior_native_source,
                                   prior_linked,prior_content_dir,prior_reviewed_policy_index,repository):
    """Explicit source-only complete v5 INPUT candidate for the first no-grant compiler.

    The separately root-selected current compiler and exact source schema
    must be independently authenticated by its actual normal driver.
    This helper derives all input pins from the restored exact source.
    It does not pre-judge the actual checked source/IR, typed callback,
    nested layout, effect or observer proof. An actual compiler refusal
    remains a STOP; this is not a qualified final manifest.
    """
    old=old_helper()
    proposed=measured_v1_source_policy_candidate(actual_candidates_json,native_source,native_listed,linked,
        content_dir,reviewed_policy_index,prior_candidates_json,prior_native_source,prior_linked,
        prior_content_dir,prior_reviewed_policy_index,repository)
    req(proposed["schema"]=="treedb-v1-manifest-source-policy-candidate-incomplete/v1"
        and proposed["preflight_manifest_output_authorized"] is False
        and proposed["provider_observers"]==[] and proposed["source_effect_authority"] is False,
        "different exact source-only incomplete authority")
    candidate=proposed["candidate_template"]
    req(candidate["schema"]=="go2rust-dependency-capsules/v5"
        and candidate["provider_observers"]==[] and "local_resources" not in candidate,
        "unexpected previous active selected capsule candidate")
    actual=proposed["local_resource_input_candidate"]
    req(actual["schema"]=="treedb-v1-original-local-resource-input-candidate/v1"
        and actual["actual_checked_source_ownership_authority"] is False
        and actual["actual_checked_signature_authority"] is False
        and actual["source_effect_authority"] is False
        and actual["preflight_manifest_output_authorized"] is False,
        "different exact source-derived local resource candidate")
    spec=actual["source_spec"]
    old.exact_keys(spec,"kind package type go_file go_sha256 type_sha256 operations owned_bodies callbacks callback_calls owned_types",
                   "current explicit v5 candidate local source spec")
    req(spec["kind"]=="local_nominal_resource_v1" and spec["package"]==READONLY
        and spec["type"]=="vlogStore" and spec["go_file"]=="readonly/vlog.go"
        and len(spec["operations"])==4 and len(spec["owned_bodies"])==1
        and len(spec["callbacks"])==len(spec["callback_calls"])==3
        and [row["type"] for row in spec["owned_types"]]==["frameCacheKey","cachedGroupedFrame","vlogSegment"],
        "different exact current local source candidate roster")
    req(all(op["rust_file"]==HAND_PINS[op["role"]][0] and op["rust_sha256"]==HAND_PINS[op["role"]][2]
            for op in spec["operations"]),
        "different actual manifest-relative selected local hand input")
    # Copy only the exact measured source candidate, not a previous
    # observer grant. The actual compiler must establish all source and
    # use facts independently before an empty observer list is meaningful.
    manifest=old.decode(old.canonical(candidate))
    manifest["local_resources"]=[old.decode(old.canonical(spec))]
    old.exact_keys(manifest,
        "schema target launch default_godebug packages provider_observers native_task_group_omissions local_packages manual_resources local_resources bounded_spread_append guarded_resource_error_wrap",
        "explicit empty-observer v5 candidate")
    req(manifest["provider_observers"]==[] and len(manifest["packages"])==150
        and len(manifest["local_packages"])==18 and len(manifest["native_task_group_omissions"])==56
        and len(manifest["manual_resources"])==len(manifest["local_resources"])==1
        and all(r["disposition"]!="generated_subset" for r in manifest["local_packages"])
        and manifest["bounded_spread_append"]=="checked_preallocated_no_growth"
        and manifest["guarded_resource_error_wrap"]=="direct_guarded_selected_resource_error",
        "different current explicit closed no-grant candidate profile")
    manifest,delta=apply_measured_filepath_role_delta(old,manifest,content_dir)
    verify_measured_filepath_role_delta(old,manifest,delta,content_dir)
    raw=old.canonical(manifest)
    return {"schema":"treedb-v1-manifest-no-grant-candidate-materialization/v1",
            "manifest":manifest,"manifest_sha256":sha(raw),"manifest_bytes":len(raw),
            "filepath_lexical_role_delta":delta,
            "source_candidate":{k:v for k,v in proposed.items() if k!="candidate_template"},
            "manifest_relative_path":"cmd/page_manifest_probe/dependency-capsules.json",
            "requires_first_actual_checked_preflight":True,"provider_grant":False,
            "source_effect_authority":False,"native_reexecution":False,"rust_translation":False}
