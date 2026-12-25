"""Independently check the current actual RootPage Node physical source proof.

Pure verifier only: no Go command, Rust build, native or Rust process
launch, source acquisition, generated-code change, or provider grant.
The actual generic selected source/body/initializer/effect/no-live
receipts are separately required by the enclosing independent checker.
"""
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import stat
import types

NODE = "treedb.dev/internal/node"
PREFIX = "internal/node/"
EVIDENCE_SHA = "cc88bb4a169b53033b3581f494614c9bc5e80c9c5b12f05b009a358e9d4f4a81"
EVIDENCE_BYTES = 19619
MANUAL_SHA = "ec2434135eaed44f037d9d82df8c9007f7f9a72dcc31b76c4055b41ce3530912"
SOURCE_SHA = "a0af5553ea4ef15d1325008b3120b1548cbb1147888abede621760bb82e39170"
BINARY_SHA = "ae280d91e0a170383d0f6e1297b99cd704619377a6930c6e49e9770de70ba29b"
INDEX_SHA = "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"
NATIVE_STDERR_SHA = "0079767a877007bc353cf5f3afedc3b54d157595cf18aadb1c39dcd64b62bdc3"
NATIVE_CHECKER_SHA = "aaa9ab72d4b14f83f11d3383077cc2725914a2bdbb0fbf3f1beba6e37865a738"

# The earlier ordinary exact verifier uses this same balanced token
# inventory; here only physical symbol/call presence is asserted,
# not original method invocation runtime order from text.
TOKEN = re.compile(rb'//[^\n]*|/\*.*?\*/|(?:b|c)?"(?:\\.|[^"\\])*"|(?:b)?\'(?:\\.|[^\'\\])\'|[{}()]|[A-Za-z_][A-Za-z_0-9]*', re.S)


def req(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def is_sha(value):
    return isinstance(value,str) and re.fullmatch(r"[0-9a-f]{64}",value) is not None


def raw(path, pin=None, size=None):
    path = Path(path).absolute()
    req(path.resolve(strict=True) == path and stat.S_ISREG(path.lstat().st_mode),
        "different canonical regular physical evidence: " + str(path))
    data = path.read_bytes()
    req((pin is None or is_sha(pin) and sha(data) == pin) and (size is None or len(data) == size),
        "different exact physical evidence bytes: " + str(path))
    return data


def directory(path):
    path = Path(path).absolute()
    req(path.resolve(strict=True) == path and stat.S_ISDIR(path.lstat().st_mode),
        "different canonical physical proof directory: " + str(path))
    return path


def relative(name):
    req(isinstance(name,str) and name and "\\" not in name and "\x00" not in name,
        "invalid actual module-relative evidence path")
    p = PurePosixPath(name)
    req(not p.is_absolute() and all(x not in (".","..") for x in p.parts)
        and p.as_posix() == name, "different canonical physical path")
    return Path(*p.parts)


def doc(data):
    def unique(items):
        out = {}
        for k,v in items:
            req(k not in out,"duplicate actual evidence key: "+k)
            out[k] = v
        return out
    def invalid(value):
        raise ValueError("invalid actual JSON constant: "+value)
    return json.loads(data.decode("utf-8"), object_pairs_hook=unique, parse_constant=invalid)


def keys(value,names,detail):
    req(isinstance(value,dict) and set(value) == set(names.split()),
        "different exact "+detail+" keys")


def evidence(path):
    x = doc(raw(path,EVIDENCE_SHA,EVIDENCE_BYTES))
    keys(x,"schema current_native_source_sha256 current_native_binary_sha256 current_source_candidate_sha256 manual_manifest_sha256 unsafe_import_count unsafe_occurrence_count selected_go_files unsafe_occurrences relevant_original_callable_regions actual_builder_initializer_source bodyless_declarations ordinary_generated_source_regions actual_native_four_ordered_checks actual_native_stdout_sha256 actual_native_stderr_sha256 actual_native_stderr_bytes frozen_index_sha256 frozen_index_bytes",
         "current independent physical source evidence")
    req(x["schema"] == "treedb-root-page-actual883-node-physical-source-evidence/v1"
        and x["current_native_source_sha256"] == SOURCE_SHA and x["current_native_binary_sha256"] == BINARY_SHA
        and x["current_source_candidate_sha256"] == "6ab86b7dd585cac1069090e821c3e310ba224cf2d7c1cb88bac052088ba8e181"
        and x["manual_manifest_sha256"] == MANUAL_SHA and x["unsafe_import_count"] == 3
        and x["unsafe_occurrence_count"] == 11 and len(x["relevant_original_callable_regions"]) == 6
        and len(x["selected_go_files"]) == 16 and len(x["unsafe_occurrences"]) == 11
        and len(x["bodyless_declarations"]) == 6,
        "different actual native current Node source role evidence")
    return x


def span(x,detail):
    keys(x,"File Start End",detail+" physical span")
    req(all(type(x[k]) is int for k in ("File","Start","End")) and x["File"] > 0
        and 0 <= x["Start"] < x["End"], "invalid actual "+detail+" span")
    return x["File"],x["Start"],x["End"]


def physical_region(region,go_file,start,end,digest,source_bytes,file_ids,detail):
    keys(region,"go_file go_sha256 span sha256",detail+" original region")
    fid,lo,hi = span(region["span"],detail)
    source = source_bytes[go_file]
    req(region["go_file"] == go_file and region["go_sha256"] == sha(source)
        and (lo,hi) == (start,end) and hi <= len(source)
        and region["sha256"] == digest == sha(source[lo:hi]),
        "different exact actual "+detail+" physical original bytes")
    req(file_ids.setdefault(go_file,fid) == fid
        and sum(known == fid for known in file_ids.values()) == 1,
        "different actual original IR file identity")
    return region["span"]


def source_checks(source_root,x):
    root = directory(source_root)
    out = {}
    for f in x["selected_go_files"]:
        go_file = PREFIX+f["name"]
        req(go_file not in out,"duplicate current selected Node Go file")
        source = raw(root/relative(go_file),f["sha256"],f["bytes"])
        out[go_file] = source
    for f in x["ordinary_generated_source_regions"]:
        name = f["file"]
        if name not in out:
            out[name] = raw(root/relative(name),f["go_sha256"])
        source = out[name]
        lo,hi = f["span"]
        req(sha(source) == f["go_sha256"] and 0 <= lo < hi <= len(source)
            and sha(source[lo:hi]) == f["sha256"],"different actual original generated source body: "+f["name"])
    init = x["actual_builder_initializer_source"]
    source = out[PREFIX+init["file"]]
    for key,r in (("value_spec",init["value_spec"]),("rhs",init["rhs"])):
        lo,hi = init[key+"_start"],init[key+"_end"]
        req(0 <= lo < hi <= len(source) and source[lo:hi] == r.encode()
            and sha(source[lo:hi]) == init[key+"_sha256"], "different exact original Node initializer "+key)
    return out


def omission_id(entry):
    p = entry["package"]
    r = entry["receiver_type"]
    return ("go.method/v1:"+p+"#"+r+"."+entry["function"]) if r else ("go.func/v1:"+p+"#"+entry["function"])


def original_entry(x,owner):
    f = next(v for v in x["selected_go_files"] if v["name"] == owner["file"])
    return {"package":NODE,"go_file":PREFIX+owner["file"],"go_sha256":f["sha256"],
            "function":owner["name"],"receiver_type":owner.get("receiver_base",""),
            "pointer":owner.get("receiver_pointer",False)}


def checked_region_ledger(generated,manifest,subset,source_bytes,x,subset_sha):
    explicit = doc(raw(manifest,MANUAL_SHA))
    req(explicit["schema"] == "go2rust-manual-adapters/v3" and len(explicit["adapters"]) == 1
        and len(explicit["initializers"]) == 2 and len(explicit["omissions"]) == 10,
        "different exact original selected manual-v3 roster")
    old_unsafe = doc(raw(generated/"go2rust-manual-unsafe-regions.json"))
    req(old_unsafe["schema"] == "go2rust-manual-unsafe-regions/v1"
        and old_unsafe["manifest_sha256"] == MANUAL_SHA
        and [r["entry"] for r in old_unsafe["omitted_declarations"]] == explicit["omissions"],
        "different actual original complete manually selected unsafe omission ledger")
    old_node = [r for r in old_unsafe["uses"] if r["package"] == NODE]
    req(len(old_node) == 2*x["unsafe_occurrence_count"],"different actual complete Node checked unsafe identifier census")
    keys(subset,"schema manual_manifest_sha256 selected_subset_use_sha256 closed_selected_command_only owners omitted_bodies unsafe_imports unsafe_selectors",
         "selected subset unsafe physical source receipt")
    req(subset["schema"] == "go2rust-selected-subset-unsafe-body-regions/v1"
        and subset["manual_manifest_sha256"] == MANUAL_SHA
        and is_sha(subset_sha) and subset["selected_subset_use_sha256"] == subset_sha
        and subset["closed_selected_command_only"] is True
        and subset["owners"] == [{"go_package":NODE,"go_files":sorted(PREFIX+f["name"] for f in x["selected_go_files"])}],
        "different actual generated-subset closed selected-source unsafe receipt")
    file_ids = {}
    expected = {omission_id(original_entry(x,r)):r for r in x["relevant_original_callable_regions"]}
    omitted = {}
    body_uses = {}
    for row in subset["omitted_bodies"]:
        keys(row,"id role entry exported omission declaration body","original omitted unsafe body")
        identity = row["id"]
        req(identity in expected and identity not in omitted,
            "different actual original omitted Node callable identity")
        orig = expected[identity]
        entry = original_entry(x,orig)
        i = row["omission"]
        req(row["entry"] == entry and row["role"] == "closed_selected_command_only_unentered_unsafe_body"
            and row["exported"] is orig["name"][0].isupper()
            and type(i) is int and 1 <= i <= len(old_unsafe["omitted_declarations"])
            and old_unsafe["omitted_declarations"][i-1]["entry"] == entry
            and old_unsafe["omitted_declarations"][i-1]["role"] == "omitted_unreached",
            "different actual checked original omitted source body owner")
        go_file = entry["go_file"]
        declaration = physical_region(row["declaration"],go_file,orig["declaration_start"],orig["declaration_end"],
                                      orig["declaration_sha256"],source_bytes,file_ids,"omitted declaration")
        physical_region(row["body"],go_file,orig["body_start"],orig["body_end"],orig["body_sha256"],
                        source_bytes,file_ids,"omitted body")
        req(old_unsafe["omitted_declarations"][i-1]["declaration"] == declaration
            and orig["declaration_start"] <= orig["body_start"] < orig["body_end"] <= orig["declaration_end"],
            "different exact original omitted declaration owner span")
        omitted[identity] = row
        body_uses[identity] = 0
    req(set(omitted) == set(expected) and len(omitted) == 6,"missing current explicit original Node omitted body")

    imports = {(PREFIX+f["name"],v[0]):v for f in x["selected_go_files"] for v in f["unsafe_imports"]}
    seen_imports = set()
    for row in subset["unsafe_imports"]:
        keys(row,"go_package name path import","actual original qualified unsafe import receipt")
        go_file = row["path"]["go_file"]
        start = row["path"]["span"]["Start"]
        k = go_file,start
        req(row["go_package"] == NODE and row["name"] == "unsafe" and k in imports and k not in seen_imports,
            "different actual original named unsafe import")
        lo,hi,digest,text = imports[k]
        path_span = physical_region(row["path"],go_file,lo,hi,digest,source_bytes,file_ids,"unsafe import path")
        req(text == '"unsafe"' and source_bytes[go_file][lo:hi] == b'"unsafe"',
            "different original exact unsafe import literal")
        full = row["import"]["span"]
        fid,a,b = span(full,"unsafe import declaration")
        full_raw = source_bytes[go_file][a:b]
        physical_region(row["import"],go_file,a,b,sha(full_raw),source_bytes,file_ids,"unsafe import declaration")
        req(fid == path_span["File"] and a <= lo < hi <= b
            and (full_raw == b'"unsafe"' or re.fullmatch(rb'unsafe[ \t]+"unsafe"',full_raw) is not None),
            "different exact original qualified import source region")
        seen_imports.add(k)
    req(seen_imports == set(imports) and len(imports) == 3,"missing actual complete Node unsafe import census")

    expected_selectors = {(PREFIX+o["file"],o["span"][0]):o for o in x["unsafe_occurrences"]}
    used, pairs, manual_pairs = set(), [], []
    for row in subset["unsafe_selectors"]:
        keys(row,"go_package selector qualifier member qualifier_use member_use","actual paired original unsafe selector")
        go_file = row["selector"]["go_file"]
        lo = row["selector"]["span"]["Start"]
        k = go_file,lo
        req(row["go_package"] == NODE and k in expected_selectors and k not in used,
            "different actual current original unsafe selector")
        orig = expected_selectors[k]
        lo,hi,digest,text,_ = orig["span"]
        req(text.startswith("unsafe.") and source_bytes[go_file][lo:hi] == text.encode(),
            "different exact current original unsafe selector bytes")
        physical_region(row["selector"],go_file,lo,hi,digest,source_bytes,file_ids,"unsafe selector")
        q = physical_region(row["qualifier"],go_file,lo,lo+6,sha(b"unsafe"),source_bytes,file_ids,"unsafe qualifier")
        name = text[7:]
        m = physical_region(row["member"],go_file,lo+7,hi,sha(name.encode()),source_bytes,file_ids,"unsafe member")
        qu,mu = row["qualifier_use"],row["member_use"]
        for use,sp,member in ((qu,q,"qualifier:unsafe"),(mu,m,name)):
            common = {"package","file","go_sha256","span","member","role","owner"}
            allowed = common|{"function_symbol","instance","manual_id","omission"}
            req(common.issubset(use) and set(use).issubset(allowed)
                and use["package"] == NODE and use["file"] == go_file and use["go_sha256"] == sha(source_bytes[go_file])
                and use["span"] == sp and use["member"] == member and use in old_node,
                "different actual paired original unsafe checker use")
            req(span(use["owner"],"unsafe use owner")[0] == sp["File"],"different actual unsafe owner file")
        for key in ("role","owner","function_symbol","instance","manual_id","omission"):
            req(qu.get(key) == mu.get(key),"different actual paired unsafe original source role")
        if orig["owner"] is not None:
            identity = omission_id(original_entry(x,orig["owner"]))
            body = omitted[identity]
            req(qu["role"] == "omitted_unreached" and qu["omission"] == body["omission"]
                and qu["owner"] == body["declaration"]["span"]
                and not any(key in qu or key in mu for key in ("function_symbol","instance","manual_id"))
                and body["body"]["span"]["Start"] <= lo < hi <= body["body"]["span"]["End"],
                "different actual original unentered unsafe body role")
            body_uses[identity] += 1
        else:
            init = x["actual_builder_initializer_source"]
            req(go_file == PREFIX+init["file"] and qu["role"] == "manual_initializer"
                and qu["owner"] == {"File":q["File"],"Start":init["rhs_start"],"End":init["rhs_end"]}
                and "omission" not in qu and "omission" not in mu
                and all(type(qu.get(key)) is int and qu[key] > 0 for key in ("function_symbol","instance","manual_id")),
                "different original represented Node target endian source role")
            manual_pairs.append(qu)
        pairs.extend((qu,mu));used.add(k)
    req(used == set(expected_selectors) and len(used) == 11 and all(body_uses.values())
        and len(manual_pairs) == 1 and len(pairs) == len(old_node) == 22
        and len({(v["span"]["File"],v["span"]["Start"],v["span"]["End"]) for v in pairs}) == 22
        and {json.dumps(v,sort_keys=True) for v in pairs} == {json.dumps(v,sort_keys=True) for v in old_node},
        "different complete original Node unsafe qualifier/member partition")
    return file_ids,manual_pairs[0],omitted,body_uses


def rust_function(data,name):
    search = re.compile(rb"s_[0-9]+_g_"+re.escape(name.encode())+rb"$")
    tokens = list(TOKEN.finditer(data))
    hits = []
    for i,t in enumerate(tokens[:-2]):
        if t.group() == b"fn" and search.fullmatch(tokens[i+1].group()) and tokens[i+2].group() == b"(":
            hits.append(i)
    req(len(hits) == 1,"different actual original generated Rust callable: "+name)
    i = hits[0]
    symbol = tokens[i+1].group()
    begin,depth = None,0
    for t in tokens[i+3:]:
        if begin is None:
            if t.group() == b"{": begin,depth = t.start(),1
        elif t.group() == b"{":
            depth += 1
        elif t.group() == b"}":
            depth -= 1
            if not depth:
                return symbol,data[begin:t.end()]
    raise ValueError("missing actual original Rust function interval: "+name)


def generated_source_checks(generated,source_bytes,x):
    mapping = doc(raw(generated/"go2rust-manifest.json"))
    req(mapping["schema"] == "go2rust-manifest/v1" and mapping["backend"] == "typed-ir",
        "different actual original generated mapping")
    mapped = {}
    for row in mapping["files"]:
        name = row["go"]
        req(name not in mapped,"duplicate actual original Go counterpart")
        mapped[name] = row
    actual = {}
    for go_file,source in source_bytes.items():
        row = mapped.get(go_file)
        owner = NODE if go_file.startswith(PREFIX) else "treedb.dev/readonly"
        rust = "src/go/"+go_file[:-3]+".rs"
        req(row is not None and row["package"] == owner and row["role"] == "production"
            and row["sha256"] == sha(source) and row["rust"] == rust,
            "different actual original generated Node/readonly source counterpart: "+go_file)
        data = raw(generated/relative(rust))
        req(data.startswith(("// Typed Go source counterpart: "+go_file+"\n").encode()),
            "different actual original Rust counterpart physical header")
        actual[go_file] = data
    req({name for name,row in mapped.items() if row["package"] == NODE}
        == {PREFIX+f["name"] for f in x["selected_go_files"]},
        "different physical actual complete selected original Node Go counterparts")
    for owner in x["relevant_original_callable_regions"]+x["bodyless_declarations"]:
        go_file = PREFIX+owner["file"]
        name = owner["name"]
        pattern = re.compile(rb"s_[0-9]+_g_"+re.escape(name.encode())+rb"$")
        tokens = [t.group() for t in TOKEN.finditer(actual[go_file])]
        req(not any(pattern.fullmatch(t) for t in tokens),
            "unentered original Node declaration has emitted callable symbol/reference: "+name)
    node = actual[PREFIX+"node.go"]
    get,u16body = rust_function(node,"getUint16At")
    new,viewbody = rust_function(node,"NewNodeView")
    typ,typebody = rust_function(node,"Type")
    validate,body = rust_function(actual["readonly/readonly.go"],"validateBTreeRootPage")
    refs = lambda data, sym:sum(t.group()==sym for t in TOKEN.finditer(data))
    req(len({get,new,typ,validate}) == 4 and refs(viewbody,get) == 2
        and refs(body,new) == 1 and refs(body,typ) == 1
        and not re.search(rb"crate::manual_adapter_[0-9]+::",body),
        "different actual generated Node source helper/caller/MethodRef physical symbol relationship")
    # E's actual typed record-carrier/use receipt is the authority for
    # live alias, method sampling/call and disjoint field observation;
    # this is only independent original physical source linkage.
    return {"physical_node_go_counterparts":16,
            "generated_original_symbols":{n:s.decode() for n,s in (
                ("getUint16At",get),("NewNodeView",new),("Type",typ),("validateBTreeRootPage",validate))},
            "original_generated_rust_body_sha256":{n:sha(b) for n,b in (
                ("getUint16At",u16body),("NewNodeView",viewbody),("Type",typebody),("validateBTreeRootPage",body))},
            "unentered_original_declarations_checked_no_emitted_symbol":12,
            "actual_original_generated_helper_reference_count":refs(viewbody,get)}


def checked_manual_endian(generated,manifest,source_bytes,x,sidecar,manual_use,file_ids):
    receipt = doc(raw(generated/"go2rust-manual-adapters.json"))
    explicit = doc(raw(manifest,MANUAL_SHA))
    req(receipt["schema"] == "go2rust-manual-adapters/receipt-v2"
        and receipt["manifest_sha256"] == MANUAL_SHA and receipt["manual_bodies"] == 1
        and len(receipt["adapters"]) == 1 and receipt["manual_initializer_actions"] == len(receipt["initializers"]) == 2,
        "different exact original page and Node manual initializer asset receipt")
    rows = [r for r in receipt["initializers"] if r["go_package"] == NODE]
    specs = [r for r in explicit["initializers"] if r["package"] == NODE]
    req(len(rows) == len(specs) == 1,"missing actual distinct original Node endian hand asset")
    row,spec = rows[0],specs[0]
    i = x["actual_builder_initializer_source"]
    go_file = PREFIX+i["file"]
    fid = file_ids[go_file]
    owner = {"File":fid,"Start":i["rhs_start"],"End":i["rhs_end"]}
    integer_fields = ("id","owner_symbol","instance","symbol","result_type","block","result","place","owner_file_id")
    req(all(type(row.get(k)) is int and row[k] > 0 for k in integer_fields)
        and row["symbol"] != row["owner_symbol"] and row["variable"] == spec["variable"] == i["name"]
        and row["go_file"] == spec["go_file"] == go_file
        and row["go_sha256"] == spec["go_sha256"] == sha(source_bytes[go_file])
        and row["input_rust_file"] == spec["rust_file"] == "node_target_endian.rs"
        and row["rust_sha256"] == spec["rust_sha256"]
        and row["go_result"] == "bool" and row["span"] == owner
        and type(row["init_ordinal"]) is int and row["init_ordinal"] >= 0
        and type(row["instruction"]) is int and row["instruction"] >= 0
        and row["store_instruction"] == row["instruction"]+1
        and (row["owner_symbol"],row["instance"],row["id"],row["span"]) ==
            (manual_use["function_symbol"],manual_use["instance"],manual_use["manual_id"],manual_use["owner"]),
        "different exact physical original Node represented endian initializer/unsafe pair")
    variable = row["variable_span"]
    _,a,b = span(variable,"original Node endian variable")
    req(variable["File"] == fid and a == i["value_spec_start"]
        and a+len(i["name"].encode()) <= b <= i["value_spec_end"]
        and source_bytes[go_file][a:a+len(i["name"].encode())] == i["name"].encode(),
        "different actual original Node endian variable source identity")
    use = sidecar["selected_subset_use"]
    req(isinstance(use,dict) and isinstance(use.get("packages"),list),
        "missing actual generated subset complete original source/use receipt")
    pack = [p for p in use["packages"] if p["package"] == NODE]
    req(len(pack) == 1, "missing actual original generated Node package source/use owner")
    pack = pack[0]
    original = pack["initializers"]
    selected = [r for r in original if r["lhs"] == [i["name"]]]
    req(len(original) == 21 and len(selected) == 1 and [r["ordinal"] for r in original] == list(range(21))
        and len(pack["omitted_globals"]) == 8 and len(set(pack["omitted_globals"])) == 8
        and i["name"] not in pack["omitted_globals"]
        and pack["init_owner_instance"] == row["instance"] and pack["init_owner_symbol"] == row["owner_symbol"],
        "different actual original full Node initializer and represented source group")
    r = selected[0]
    req(r["ordinal"] == row["init_ordinal"] and r["go_file"] == go_file
        and (r["start"],r["end"],r["rhs_sha256"]) == (i["rhs_start"],i["rhs_end"],i["rhs_sha256"])
        and r.get("disposition") == "represented" and not r.get("omitted_id"),
        "different actual original represented endian checked InitOrder row")
    original_hand = raw(manifest.parent/relative(spec["rust_file"]),spec["rust_sha256"])
    hand = raw(generated/relative(row["source_path"]),spec["rust_sha256"])
    wrapper = raw(generated/relative(row["wrapper_path"]),row["wrapper_sha256"])
    req(hand == original_hand and b"#[forbid(unsafe_code)]" in wrapper and b"source::invoke" in wrapper,
        "different actual distinct Node target-endian hand source and generated ABI")
    return {"stable_original_initializer_id":"go.init-value/v1:"+NODE+"#"+i["name"],
            "actual_original_init_ordinal":row["init_ordinal"],"actual_manual_id":row["id"],
            "actual_init_owner_symbol":row["owner_symbol"],"actual_destination_symbol":row["symbol"],
            "actual_init_owner_instance":row["instance"],"hand_sha256":row["rust_sha256"]}


def verify_root_page_node(source_root,generated,local_manifest,sidecar,source_evidence_path):
    """Check exact actual Node source/unsafe/body ownership in the emitted crate.

    Caller separately validates whole generated source/IR/operation/
    initializer/native task projection, resource carrier and Cargo source
    receipts. This verifier neither considers source metadata a runtime
    grant nor evaluates the original native or generated application.
    """
    generated = directory(generated)
    manifest = Path(local_manifest).absolute()
    x = evidence(source_evidence_path)
    source_bytes = source_checks(source_root,x)
    req(sidecar["schema"] == "go2rust-dependency-capsules/receipt-v4"
        and sidecar["source_snapshot_sha256"] == SOURCE_SHA and sidecar["native_binary_sha256"] == BINARY_SHA
        and is_sha(sidecar["selected_subset_use_sha256"]),
        "different actual current RootPage generated subset sidecar authority")
    # The same actual typed E no-live receipt digest is independently
    # rejoined; JSON source fields are ASCII here (Go struct key order).
    checked = sidecar["selected_subset_use"]
    explicit = doc(raw(manifest,MANUAL_SHA))
    req(checked.get("unentered_unsafe") == explicit["omissions"],
        "different actual complete original page and Node no-entry unsafe roster")
    compact = json.dumps(checked,ensure_ascii=False,separators=(",",":"),allow_nan=False)
    compact = compact.replace("<","\\u003c").replace(">","\\u003e").replace("&","\\u0026").replace(chr(0x2028),"\\u2028").replace(chr(0x2029),"\\u2029")
    req(sha(compact.encode("utf-8")) == sidecar["selected_subset_use_sha256"],
        "different actual complete selected subset source-use receipt digest")
    subset = sidecar["selected_subset_unsafe_body_regions"]
    ids,manual_use,omissions,body_uses = checked_region_ledger(generated,manifest,subset,source_bytes,x,
        sidecar["selected_subset_use_sha256"])
    manual = checked_manual_endian(generated,manifest,source_bytes,x,sidecar,manual_use,ids)
    physical = generated_source_checks(generated,source_bytes,x)
    return {"schema":"treedb-root-page-node-physical-original-unsafe-role-proof/v1",
            "actual_source_owner":NODE,"actual_current_source_sha256":SOURCE_SHA,
            "actual_selected_subset_use_sha256":sidecar["selected_subset_use_sha256"],
            "actual_closed_selected_command_only":True,"actual_selected_original_go_files":16,
            "actual_qualified_unsafe_imports":3,"actual_original_unsafe_selectors":11,
            "actual_original_unsafe_identifier_uses":22,"actual_omitted_unentered_unsafe_bodies":sorted(omissions),
            "actual_omitted_unsafe_selector_counts":body_uses,
            "actual_original_manual_endian_selector":manual,
            "actual_physical_generated_source_relationship":physical,
            "native_or_rust_execution_by_verifier":False,"provider_or_generic_package_grant":False}


def verify_root_page_rust_transcript(index,prior_root_record_observation,native_stdout,native_stderr,
                                    rust_stdout,rust_stderr,source_root,native_checker_path,*,rust_exit):
    """Rejoin each already-measured Go-free Rust process to the one native oracle.

    No process execution here. Caller obtains actual separate current
    debug/release status and raw streams, verifies immutable CWD index
    and complete physical generated/hand/Rust source linkage.
    """
    req(type(rust_exit) is int and rust_exit == 0 and isinstance(index,bytes)
        and len(index) == 262144 and sha(index) == INDEX_SHA
        and native_stdout == b"" and len(native_stderr) == 370 and sha(native_stderr) == NATIVE_STDERR_SHA
        and rust_stdout == native_stdout and rust_stderr == native_stderr,
        "different actual historical native vs current Rust root-page process transcript")
    path = Path(native_checker_path).absolute()
    code = raw(path,NATIVE_CHECKER_SHA,19934)
    checker = types.ModuleType("retained_root_page_native_transcript")
    checker.__file__ = str(path)
    exec(compile(code,str(path),"exec"),checker.__dict__)
    root = directory(source_root)
    node_sources = {name:raw(root/relative(PREFIX+name),pin[1],pin[0])
                    for name,pin in checker.NODE_SOURCES.items()}
    native = checker.verify(index,prior_root_record_observation,native_stdout,native_stderr,node_sources=node_sources)
    rust = checker.verify(index,prior_root_record_observation,rust_stdout,rust_stderr,node_sources=node_sources)
    req(native == rust and rust["physical_page_count"] == 64
        and rust["root_page_checks"] == rust["valid_root_page_checks"] == 4
        and rust["unique_physical_root_pages"] == 3 and rust["pager_closed"] is True
        and rust["selected_root_claim"] is False and rust["root_closure_validation"] is False
        and rust["database_open_claim"] is False and rust["node_traversal"] is False,
        "different actual current RootPage independent ordered check evidence")
    return {"schema":"treedb-original597-rust-root-page-transcript-proof/v1",
            "rust_exit":rust_exit,"rust_stdout_sha256":sha(rust_stdout),"rust_stderr_sha256":sha(rust_stderr),
            "rust_stderr_bytes":len(rust_stderr),"actual_byte_equal_historical_native_streams":True,
            "actual_independent_ordered_root_page_checks":rust["observations"],
            "actual_accepted_candidate_records":rust["accepted_record_candidates"],
            "actual_pager_closed":True,"selected_root_claim":False,"root_closure_validation":False,
            "database_open_claim":False,"node_traversal":False,"native_reexecuted":False}
