#!/usr/bin/env python3
"""Independent original neutral ordinary dual-resource emitted-byte verifier.

Rejoin the exact separately proved typed-use receipt with the physical
original counterparts, actual generated wrappers/callbacks, immutable
user Rust snapshots, runtime assets and original canonical error cells.
No process execution or additional provider/source authority.
"""
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import stat

TOP={"schema","input_sha256","operations","actual_use","host","assets","physical_sites","body_ranges","root_ranges","main_range","owned_types","stock_startup_ranges"}
OP={"owner","role","mode","id","abi_sha256","go_file","go_sha256","declaration_sha256","body_sha256","declaration_start","declaration_end","body_start","body_end","function_symbol","instance","function_rust","wrapper","wrapper_sha256","hand_input","hand_snapshot","hand_sha256","result_contract","callbacks","source_root_roles"}
CALLBACK={"role","id","abi_sha256","target_symbol","target_instance","target_rust"}
HOST={"schema","host_imports","error_roots","ordinary_error_initializers","host_fault_policy","stock_startup"}
IMPORT={"owner","source","go_span","use_spans","contract"}
ROOT={"owner","source","symbol","constructor_symbol","initializer_function","initializer_instance","initializer_block","initializer_store_index","initializer_rhs_span","error_method","operation_roles"}
INIT={"package","variable","symbol","constructor_symbol","initializer_function","initializer_instance","initializer_block","initializer_call_index","initializer_store_index","initializer_rhs_span"}
ASSET={"path","sha256","bytes","role"}
BODY={"kind","owner","role","function","instance","rust_symbol","rust_file","rust_start","rust_end","rust_sha256"}
ROOT_RANGE={"owner","role","symbol","rust_symbol","rust_file","rust_start","rust_end","rust_sha256"}
SITE={"roles","function","instance","block","index","go_span","rust_file","rust_start","rust_end","rust_sha256"}
MAIN={"rust_file","rust_start","rust_end","rust_sha256"}

CONTRACTS={"reader_open":"fresh_resource_pointer_or_canonical_source_error","reader_verify":"scoped_void",
           "reader_count":"owned_scalar","reader_get":"same_backing_readonly_view_or_canonical_source_error",
           "reader_close":"consumed_state_successful_checked_nil_error_only","construct":"fresh_resource_pointer",
           "scan":"successful_checked_nil_error_only","contains":"owned_scalar","retire":"consumed_state_successful_checked_nil_error_only"}
ROOT_ROLES={"reader_open":{"extent"},"reader_get":{"extent","bounds"}}
ROLE_ARGS={"reader_open":["Vec<u8>","i64"],"reader_verify":["bool"],"reader_count":[],
           "reader_get":["u64"],"reader_close":[],"construct":["bool"],"scan":["Vec<u8>"],
           "contains":["u32","u64"],"retire":[]}
CALLBACK_SIGNATURES={"parse_id":(", a0: Vec<u8>","(u32, bool)","a0"),
                     "decode_id":(", a0: u32","(u32, u32)","a0"),
                     "keep_tag":(", a0: u32, a1: Vec<u8>","bool","a0, a1")}
ROOT_TEXT={"extent":("ErrExtent",'errors.New("invalid original block extent")'),
           "bounds":("ErrBounds",'errors.New("block outside original snapshot")')}
INITIALIZERS={
 ("example.invalid/dualparcel/blocksource","ErrExtent"):("reader","extent","blocksource/read.go",ROOT_TEXT["extent"][1]),
 ("example.invalid/dualparcel/blocksource","ErrBounds"):("reader","bounds","blocksource/read.go",ROOT_TEXT["bounds"][1]),
 ("example.invalid/dualparcel/catalog","errInventory"):("inventory","ordinary:errInventory","catalog/inventory.go",
    'errors.New("inventory is closed or parcel id already exists")')}
RUNTIME={
 "src/go_native_local_resource.rs":("state_runtime","47b0e19f3a8ca0276c5713be08cb271084aed383da28060a404a210c55a07ebc",6909),
 "src/go_native_local_inventory.rs":("inventory_runtime","f7b22ba1119296fa431b136c628b93dca1662a9cda1411b2e8b6abdd2654b3b6",15781),
 "src/go_manual_local_resource_abi.rs":("fault_abi","9c1d3ce59ac1f45f253e4701fa90b7f3c3068e9877c9378d7cea49ee8a8e347d",497),
 "src/go_native_readonly_snapshot.rs":("readonly_runtime","378137f4b0780812167dc20ccd6f0db79b604065f3b61bf88e9299bfb1f9825d",8816)}
MAX_BYTES=128*1024*1024


def require(ok,reason):
    if not ok:
        raise RuntimeError(reason)


def sha(x):
    return hashlib.sha256(x).hexdigest()


def keys(row,expected):
    require(type(row) is dict and set(row)==expected,"different exact ordinary physical receipt keys")


def positive(row,*names):
    require(all(type(row[n]) is int and row[n]>0 for n in names),"invalid actual typed identity")


def natural(row,*names):
    require(all(type(row[n]) is int and row[n]>=0 for n in names),"invalid actual instruction coordinate")


def raw(root,name):
    require(type(name) is str and name and not any(x in name for x in ("\\","\r","\n","\0",":")),
            "different canonical physical path")
    p=PurePosixPath(name)
    require(not p.is_absolute() and p.as_posix()==name and all(x not in ("",".","..") for x in p.parts),
            "noncanonical physical source member")
    path=Path(root)/Path(*p.parts)
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode)
            and path.stat().st_size<=MAX_BYTES,"different canonical bounded physical file "+name)
    data=path.read_bytes()
    require(len(data)<=MAX_BYTES,"oversized physical file")
    return data


def original_span(source,file,span,file_ids):
    keys(span,{"File","Start","End"})
    positive(span,"File")
    natural(span,"Start","End")
    data=raw(source,file)
    require(0<=span["Start"]<span["End"]<=len(data)
            and file_ids.setdefault(file,span["File"])==span["File"]
            and len(set(file_ids.values()))==len(file_ids),"different original physical source/ID span")
    return data[span["Start"]:span["End"]]


def unique(data,text):
    if type(text) is str:
        text=text.encode("ascii")
    start=data.find(text)
    require(start>=0 and data.find(text,start+len(text))<0,"different unique original source region")
    return start,start+len(text)


def once(data,needle,reason):
    if type(needle) is str:
        needle=needle.encode("ascii")
    require(data.count(needle)==1,reason)


def region(generated,row,files):
    path=row["rust_file"]
    require(path in files and path.endswith(".rs"),"different actual physical Rust range owner")
    data=raw(generated,path)
    require(files[path]=={"sha256":sha(data),"bytes":len(data)},"different actual generated file bytes")
    natural(row,"rust_start","rust_end")
    a,b=row["rust_start"],row["rust_end"]
    require(a<b<=len(data) and sha(data[a:b])==row["rust_sha256"],"different actual Rust byte interval hash")
    return data[a:b]


def symbol_name(name,identity):
    require(type(identity) is int and identity>0 and type(name) is str
            and re.fullmatch(r"crate::ir_pkg_[0-9]+_[A-Za-z0-9_]+::s_"+str(identity)+r"_[A-Za-z0-9_]+",name),
            "different actual generated full Rust symbol identity")
    return name.rsplit("::",1)[1]


def inside(inner,outer):
    return inner["rust_file"]==outer["rust_file"] and outer["rust_start"]<=inner["rust_start"]<inner["rust_end"]<=outer["rust_end"]


def no_overlap(rows,label):
    groups={}
    for row in rows:
        groups.setdefault(row["rust_file"],[]).append((row["rust_start"],row["rust_end"]))
    for name,bounds in groups.items():
        prior=0
        for a,b in sorted(bounds):
            require(prior<=a<b,"overlapping actual "+label+" range in "+name)
            prior=b


def source_decl(source,op,submitted):
    for name in ("go_file","go_sha256","declaration_sha256","body_sha256"):
        require(op[name]==submitted[name],"different exact original declaration source pin")
    data=raw(source,op["go_file"])
    require(sha(data)==op["go_sha256"],"different exact original source bytes")
    natural(op,"declaration_start","declaration_end","body_start","body_end")
    a,b,c,d=(op[x] for x in ("declaration_start","declaration_end","body_start","body_end"))
    require(a<c<d==b<=len(data) and data[a:a+5]==b"func " and data[c:c+1]==b"{" and data[d-1:d]==b"}"
            and sha(data[a:b])==op["declaration_sha256"] and sha(data[c:d])==op["body_sha256"],
            "different exact original operation/body half-open physical source spans")


def operation_assets(source,generated,submitted,receipt,typed,files):
    expected=[(r["id"],op) for r in submitted["resources"] for op in r["source"]["operations"]]
    require(type(receipt["operations"]) is list and len(receipt["operations"])==len(expected)==9,
            "different complete exact explicitly owned hand operation roster")
    ops={}
    for op,(owner,original) in zip(receipt["operations"],expected):
        keys(op,OP)
        role=original["role"]
        actual=typed["operations"][role]
        require(op["owner"]==owner and op["role"]==role and role not in ops
                and all(op[k]==actual[k] for k in ("role","mode","id","abi_sha256","function_symbol","instance"))
                and op["result_contract"]==CONTRACTS[role]
                and op["hand_input"]==original["rust_file"] and op["hand_sha256"]==original["rust_sha256"],
                "different exact actual typed operation and stable handwritten ABI")
        symbol_name(op["function_rust"],op["function_symbol"])
        source_decl(source,op,original)
        stem="manual_local_resource_"+owner+"_"+role
        require(op["wrapper"]=="src/"+stem+".rs" and op["hand_snapshot"]=="src/"+stem+"_source.rs",
                "different actual physical wrapper/snapshot role path")
        wrapper=raw(generated,op["wrapper"])
        hand=raw(generated,op["hand_snapshot"])
        require(hand==raw(source,op["hand_input"]) and sha(hand)==op["hand_sha256"]
                and sha(wrapper)==op["wrapper_sha256"]
                and files[op["wrapper"]]=={"sha256":sha(wrapper),"bytes":len(wrapper)}
                and files[op["hand_snapshot"]]=={"sha256":sha(hand),"bytes":len(hand)},
                "different immutable actual user hand copy or wrapper bytes")
        once(wrapper,'#[path = "'+stem+'_source.rs"]\nmod source;',"different actual user hand module source")
        once(wrapper,"pub(crate) fn call(","different actual wrapper function")
        once(wrapper,"source::invoke(","different actual sole handwritten call")
        require(b"new_text_error(" not in wrapper and b"new_text_error(" not in hand,
                "fabricated error instead of actual original canonical root")
        roots=op["source_root_roles"]
        require(type(roots) is list and roots==[r for r in ("extent","bounds") if r in ROOT_ROLES.get(role,set())],
                "different exact closed per-operation source root roles")
        ctor="reader_open" if owner=="reader" else "construct"
        if role==ctor:
            once(wrapper,"pub(crate) use source::State;","different true private owned state origin")
        else:
            once(wrapper,"pub(crate) type State = crate::manual_local_resource_"+owner+"_"+ctor+"::State;",
                 "different exact same private State alias")
            if op["mode"]!="retire":
                once(wrapper,"pub(crate) type Receiver<'a> = crate::go_native_local_resource::LocalResourceRef<'a, State>;",
                     "different checked sampled receiver ABI")
        expected_fault=("pub(crate) use crate::go_native_readonly_snapshot::LocalResourceOperationFault as Fault;"
                        if owner=="reader" else "pub(crate) use crate::go_manual_local_resource_abi::Fault;")
        once(wrapper,expected_fault,"different explicit non-Go host fault ABI")
        for j,t in enumerate(ROLE_ARGS[role]):
            once(wrapper,"pub(crate) type Arg"+str(j)+" = "+t+";","different actual primitive/raw-string hand ABI")
        require(len(re.findall(rb"pub\(crate\) type Arg[0-9]+ =",wrapper))==len(ROLE_ARGS[role]),
                "unexpected extra hand argument ABI")
        if roots:
            enum=("pub(crate) enum SourceRoot {\n"+"".join("    Role_"+r+",\n" for r in roots)+"}\n"
                  +"pub(crate) type Outcome<T> = crate::go_native_readonly_snapshot::LocalResourceOutcome<T, SourceRoot>;")
            once(wrapper,enum,"different exact closed canonical source error union ABI")
        else:
            require(b"pub(crate) enum SourceRoot" not in wrapper,"unselected extra canonical source root enum")
        want=list(typed["callbacks"]) if role=="scan" else []
        require(type(op["callbacks"]) is list and [x["role"] for x in op["callbacks"]]==want,
                "different actual generated callback capability list")
        for cb in op["callbacks"]:
            keys(cb,CALLBACK)
            t=typed["callbacks"][cb["role"]]
            require((cb["id"],cb["abi_sha256"],cb["target_symbol"],cb["target_instance"])==
                    (t["id"],t["signature_sha256"],t["function"],t["instance"]),
                    "different actual typed stable generated callback target")
            symbol_name(cb["target_rust"],cb["target_symbol"])
            args,result,values=CALLBACK_SIGNATURES[cb["role"]]
            signature="    pub(crate) fn callback_"+cb["role"]+"(&self"+args+") -> "+result+" { "+cb["target_rust"]+"("+values+") }"
            once(wrapper,signature,"different exact generated original callback primitive/raw-byte ABI direct target")
            once(hand,"callbacks.callback_"+cb["role"]+"(","missing actual user hand callback use")
        if role in ("reader_open","construct"):
            once(wrapper,"::new_local_resource(","different actual fresh owned resource pointer")
        elif role in ("reader_close","retire"):
            once(wrapper,"::take_local_resource_state(","different actual consumed owner state")
            require(b"::with_local_resource_ref(" not in wrapper,"retirement under resource borrow")
        else:
            once(wrapper,"::with_local_resource_ref(","different actual sampled receiver borrow")
        if role=="reader_get":
            once(wrapper,"::materialize_readonly_view(","missing generated same backing readonly view transfer")
            require(all(x not in wrapper and x not in hand for x in (b"Slice::literal",b".to_vec()"))
                    and b"materialize_readonly_view" not in hand,"copied borrowed view or raw hand materialization")
        ops[role]=op
    return ops



def host_proof(source,submitted,receipt,typed):
    h=receipt["host"]
    keys(h,HOST)
    require(h["schema"]=="go2rust-ordinary-local-resource-host/v1"
            and h["host_fault_policy"]=="explicit_unsupported_no_close_errno_parity",
            "different exact ordinary closed host policy")
    expected={(r["id"],v["import_path"]):v for r in submitted["resources"] for v in r["host_imports"]}
    require(type(h["host_imports"]) is list and len(h["host_imports"])==len(expected)==5,
            "different exact original hand-only host import roster")
    file_ids=dict(typed["source_file_ids"])
    seen=set()
    for row in h["host_imports"]:
        keys(row,IMPORT)
        spec=row["source"]
        key=(row["owner"],spec["import_path"])
        require(key in expected and key not in seen and spec==expected[key]
                and row["contract"]=="explicit_hand_only_no_generated_host_observer_no_general_startup_parity",
                "different actual explicit checked original host import boundary")
        seen.add(key)
        file=spec["go_file"]
        data=raw(source,file)
        require(sha(data)==spec["go_sha256"],"different exact original host import file")
        span=original_span(source,file,row["go_span"],file_ids)
        require(span==json.dumps(spec["import_path"]).encode("ascii") and sha(span)==spec["import_sha256"],
                "different exact original checked Go ImportSpec physical source")
        name=spec["import_path"].rsplit("/",1)[-1].encode("ascii")
        wanted={(m.start(),m.end()) for m in re.finditer(rb"(?<![A-Za-z0-9_])"+re.escape(name)+rb"(?=\.)",data)}
        require(wanted and type(row["use_spans"]) is list and len(row["use_spans"])==len(wanted),
                "different complete original qualified host identifier use roster")
        seen_uses=set()
        for v in row["use_spans"]:
            require(original_span(source,file,v,file_ids)==name,"different original checked host package identifier use")
            seen_uses.add((v["Start"],v["End"]))
        require(seen_uses==wanted,"different complete host import actual Uses spans")
    roots={}
    expected={(r["id"],v["role"]):v for r in submitted["resources"] for v in r["error_roots"]}
    require(type(h["error_roots"]) is list and len(h["error_roots"])==len(expected)==2,
            "different selected canonical original error root roster")
    for row in h["error_roots"]:
        keys(row,ROOT)
        spec=row["source"]
        owner,role=row["owner"],spec["role"]
        require((owner,role) in expected and spec==expected[owner,role] and role not in roots,
                "different exact explicitly bound original canonical source root")
        positive(row,"symbol","constructor_symbol","initializer_function","initializer_instance","initializer_block","error_method")
        natural(row,"initializer_store_index")
        name,rhs=ROOT_TEXT[role]
        data=raw(source,spec["go_file"])
        value_spec=(name+" = "+rhs).encode("ascii")
        unique(data,value_spec)
        require(sha(data)==spec["go_sha256"] and spec["variable"]==name and sha(value_spec)==spec["declaration_sha256"]
                and original_span(source,spec["go_file"],row["initializer_rhs_span"],file_ids)==rhs.encode("ascii")
                and sha(rhs.encode("ascii"))==spec["rhs_sha256"],"different exact original canonical error ValueSpec/RHS")
        want={op for op,roles in ROOT_ROLES.items() if role in roles}
        require(type(row["operation_roles"]) is list and len(row["operation_roles"])==len(want)
                and set(row["operation_roles"])==want,"different exact per-operation canonical source root roles")
        roots[role]=row
    require(roots["extent"]["symbol"]!=roots["bounds"]["symbol"]
            and roots["extent"]["error_method"]==roots["bounds"]["error_method"],
            "different distinct original singleton errors and canonical Error method")
    initializers={}
    require(type(h["ordinary_error_initializers"]) is list and len(h["ordinary_error_initializers"])==len(INITIALIZERS),
            "different whole original ordinary errors.New startup declaration roster")
    for row in h["ordinary_error_initializers"]:
        keys(row,INIT)
        key=(row["package"],row["variable"])
        require(key in INITIALIZERS and key not in initializers,"different unique original ordinary error initializer")
        owner,role,file,text=INITIALIZERS[key]
        positive(row,"symbol","constructor_symbol","initializer_function","initializer_instance","initializer_block")
        natural(row,"initializer_call_index","initializer_store_index")
        require(row["initializer_call_index"]<row["initializer_store_index"]
                and original_span(source,file,row["initializer_rhs_span"],file_ids)==text.encode("ascii"),
                "different actual original errors.New initializer source and call/store")
        if role in roots:
            root=roots[role]
            require(all(root[k]==row[k] for k in ("symbol","constructor_symbol","initializer_function","initializer_instance",
                 "initializer_block","initializer_store_index","initializer_rhs_span")),
                 "different actual same selected original and full ordinary initializer identity")
        initializers[key]={"owner":owner,"role":role,"source_file":file,"rhs":text,"actual":row}
    a=initializers["example.invalid/dualparcel/blocksource","ErrExtent"]["actual"]
    b=initializers["example.invalid/dualparcel/blocksource","ErrBounds"]["actual"]
    c=initializers["example.invalid/dualparcel/catalog","errInventory"]["actual"]
    require(len({a["symbol"],b["symbol"],c["symbol"]})==3
            and len({a["constructor_symbol"],b["constructor_symbol"],c["constructor_symbol"]})==1
            and a["initializer_function"]==b["initializer_function"]!=c["initializer_function"]
            and a["initializer_instance"]==b["initializer_instance"]!=c["initializer_instance"]
            and a["initializer_block"]==b["initializer_block"] and a["initializer_store_index"]<b["initializer_call_index"],
            "different whole actual ordered original error initializer groups")
    return {"host_imports":h["host_imports"],"roots":roots,"initializers":list(initializers.values()),"source_file_ids":file_ids}


def assets(generated,receipt,ops,files):
    expected={path:r[0] for path,r in RUNTIME.items()}
    for op in ops.values():
        expected[op["wrapper"]]="wrapper"
        expected[op["hand_snapshot"]]="hand_snapshot"
    rows=receipt["assets"]
    require(type(rows) is list and len(rows)==len(expected)==22,"different actual complete ordinary local-resource asset roster")
    seen=set()
    for row in rows:
        keys(row,ASSET)
        path=row["path"]
        require(path in expected and path not in seen and row["role"]==expected[path]
                and type(row["bytes"]) is int and row["bytes"]>0,"different actual emitted asset ownership role")
        seen.add(path)
        data=raw(generated,path)
        require(files[path]=={"sha256":row["sha256"],"bytes":row["bytes"]}
                and sha(data)==row["sha256"] and len(data)==row["bytes"],"different actual emitted asset bytes")
        if path in RUNTIME:
            require((row["role"],row["sha256"],row["bytes"])==RUNTIME[path],"different exact reviewed runtime donor bytes")
    require(seen==set(expected) and {p for p in files if p.startswith("src/manual_local_resource_")}==
            {p for p in expected if p.startswith("src/manual_local_resource_")},
            "unowned additional or missing actual hand wrapper/snapshot asset")
    return expected


def root_ranges(generated,receipt,host,ops,original):
    files=original["inventory"]["files"]
    expected={(v["owner"],v["role"]):v for v in host["initializers"]}
    rows=receipt["root_ranges"]
    require(type(rows) is list and len(rows)==len(expected)==3,"different actual original canonical error root declaration range roster")
    roots={}
    for row in rows:
        keys(row,ROOT_RANGE)
        key=(row["owner"],row["role"])
        require(key in expected and row["role"] not in roots,"different exact generated original error root storage role")
        old=expected[key]
        require(row["symbol"]==old["actual"]["symbol"]
                and row["rust_file"]==original["counterparts"][old["source_file"]],
                "different actual original canonical root counterpart or symbol")
        data=region(generated,row,files)
        name=symbol_name(row["rust_symbol"],row["symbol"])
        once(data,name,"different actual emitted local root cell symbol")
        require(b"thread_local!" in data and b"static " in data and b"Place<" in data,
                "different actual original canonical error storage declaration")
        roots[row["role"]]=row
    no_overlap(rows,"root declaration")
    for role,op in ops.items():
        wrapper=raw(generated,op["wrapper"])
        want=ROOT_ROLES.get(role,set())
        for err in ("extent","bounds"):
            load=roots[err]["rust_symbol"]+".with(|slot| slot.load())"
            if err in want:
                nil_value="crate::go_memory::Ptr::default()" if role=="reader_open" else "crate::go_memory::Slice::default()"
                arm="        Outcome::SourceError(SourceRoot::Role_"+err+") => ("+nil_value+", "+load+"),"
                once(wrapper,arm,"missing actual exact original canonical error singleton load and typed nil result")
            else:
                require(load.encode("ascii") not in wrapper,"unadmitted root cell loaded by unrelated hand operation")
        if want:
            if role=="reader_open":
                success="        Outcome::Success(state) => (crate::go_native_local_resource::new_local_resource(state), crate::go_interface::InterfaceValue::nil()),"
            else:
                success="        Outcome::Success(view) => (crate::go_native_readonly_snapshot::materialize_readonly_view(view), crate::go_interface::InterfaceValue::nil()),"
            once(wrapper,success,"different actual exact checked source result success/nil-error branch")
            once(wrapper,'        Outcome::Unsupported(fault) => panic!("unsupported explicit local resource operation: {:?}", fault),',
                 "different explicit unsupported host branch")
        require(b"new_text_error(" not in wrapper,"fabricated fresh per-call error factory")
    return roots



def body_ranges(generated,receipt,typed,host,ops,original):
    files=original["inventory"]["files"]
    expected={}
    for role,op in ops.items():
        expected["operation",op["owner"],role]=(op["function_symbol"],op["instance"],op["function_rust"],
                                                original["counterparts"][op["go_file"]])
    for cb in ops["scan"]["callbacks"]:
        expected["callback","inventory",cb["role"]]=(cb["target_symbol"],cb["target_instance"],cb["target_rust"],
                                                       original["counterparts"]["catalog/inventory.go"])
    for item in host["initializers"]:
        a=item["actual"]
        t=("initializer",item["owner"],"")
        value=(a["initializer_function"],a["initializer_instance"],None,original["counterparts"][item["source_file"]])
        require(expected.setdefault(t,value)==value,"different actual same original initializer owner identity")
    expected["entry","",""]=(None,None,None,original["counterparts"]["cmd/probe/main.go"])
    rows=receipt["body_ranges"]
    require(type(rows) is list and len(rows)==len(expected)==15,
            "different exact actual operation/callback/initializer/entry body range roster")
    body_by_role={}
    body_by_function={}
    for row in rows:
        keys(row,BODY)
        name=(row["kind"],row["owner"],row["role"])
        require(name in expected and name not in body_by_role,"different actual physical complete body owner role")
        f,i,rust,file=expected[name]
        positive(row,"function","instance")
        if f is not None:
            require(row["function"]==f and row["instance"]==i,"different actual typed body function/instance")
        if rust is not None:
            require(row["rust_symbol"]==rust,"different actual generated typed wrapper/callback Rust symbol")
        require(row["rust_file"]==file,"different actual original physical counterpart body")
        data=region(generated,row,files)
        local=symbol_name(row["rust_symbol"],row["function"])
        require(len(re.findall(rb"\bfn "+re.escape(local.encode("ascii"))+rb"\s*\(",data))==1,
                "missing actual emitted function body declaration for selected typed original")
        body_by_role[name]=row
        pair=(row["function"],row["instance"])
        require(pair not in body_by_function,"conflated selected physical Rust body identity")
        body_by_function[pair]=row
    no_overlap(rows,"body")
    require(set(body_by_role)==set(expected),"omitted selected actual body range")
    # For the ordinary generated Probe/inspect borrowers the emitter
    # does not claim a body range. Independently locate only the unique
    # actual typed symbol declaration in the mapped original file. The
    # original site range must lie within it, not a nearby hand shell.
    catalog=original["counterparts"]["catalog/inventory.go"]
    data=raw(generated,catalog)
    for name,t in typed["generated_functions"].items():
        f,i=t["function"],t["instance"]
        # The actual common emitter has unindented CFG block braces.
        # Its per-file source appends public functions in complete
        # strings; the next actual function header, not the first
        # column-zero closing brace, bounds this original body.
        methods=list(re.finditer(rb"(?m)^pub fn (s_[0-9]+_[A-Za-z0-9_]+)\(",data))
        matches=[(j,v) for j,v in enumerate(methods)
                 if re.fullmatch(rb"s_"+str(f).encode("ascii")+rb"_[A-Za-z0-9_]+",v[1])]
        require(len(matches)==1,"missing distinct actual typed generated original borrower/owner body")
        j,match=matches[0]
        end=methods[j+1].start() if j+1<len(methods) else len(data)
        require(data[match.start():end].endswith(b"}\n"),
                "different bounded complete actual generated caller body interval")
        pair=(f,i)
        require(pair not in body_by_function,"ordinary original borrower was a selected hand/callback/init shell")
        body_by_function[pair]={"rust_file":catalog,"rust_start":match.start(),"rust_end":end,
                                "rust_sha256":sha(data[match.start():end]),"rust_symbol":match[1].decode("ascii"),
                                "function":f,"instance":i}
    entry=body_by_role["entry","",""]
    main=receipt["main_range"]
    keys(main,MAIN)
    require(main["rust_file"]=="src/main.rs","different actual generated Rust executable entry")
    data=region(generated,main,files)
    once(data,"fn main(","different actual generated executable entry body")
    # Original initialization actual dependency order: blocksource
    # then its catalog dependent, then the generated Go command.
    a=body_by_role["initializer","reader",""]["rust_symbol"]
    b=body_by_role["initializer","inventory",""]["rust_symbol"]
    c=entry["rust_symbol"]
    n=[]
    for name in (a,b,c):
        # At crate root, canonical full path can be spelled with or
        # without crate:: in this existing renderer; the entire package
        # and actual symbol remain mandatory, never a suffix-only test.
        name=name.removeprefix("crate::")+"("
        n.append(unique(data,name)[0])
    require(n[0]<n[1]<n[2],"different actual original dependency-first initialization/entry execution order")
    whole_main=raw(generated,"src/main.rs")
    for path in list(RUNTIME)+[op["wrapper"] for op in ops.values()]:
        once(whole_main,"mod "+PurePosixPath(path).stem+";","missing actual generated resource/runtime module wiring")
    return body_by_role,body_by_function


ITER_MODULE="src/go_iter_startup.rs"
ITER_SOURCE_RECEIPT="go2rust-stock-iter-init.json"
ITER_ACTION="crate::go_iter_startup::initialize"
ITER_MAIN_CALL=b"    crate::go_iter_startup::initialize();\n"
ITER_SOURCE_PINS={"iter.go":"ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019"}
ITER_NONRACE_PINS={"doc.go":"4e6670414ce0c94fffd41e26536671f0122f8ac54bdfe65277de014a8d1fd4dd",
                  "norace.go":"d195ef03f406d7a3e636709cccf6fc55e0fc99aa4a6a5291800364b4c308d828",
                  "race.go":"f5244134310fc209a46a5fe4864029c896b9d10a3acca5e757bea5854c01ffc9"}
ITER_RUNTIME_SHA="b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6"
ITER_LOCAL_ORDER=("example.invalid/dualparcel/blocksource","example.invalid/dualparcel/catalog",
                  "example.invalid/dualparcel/cmd/probe")

def expected_iter_module(payload_type):
    # Exact existing typed stock renderer and ordinary interface box:
    # original new(int), not a new user-owned manual provider. The
    # checked pointer dynamic descriptor has an empty method set, is
    # comparable by live pointer identity, and retains one private box.
    repr_type="crate::go_memory::Ptr<i64>"
    box=(f"crate::go_interface::BoxBuilder::<{repr_type}>::new(crate::go_interface::TypeInfo {{ "
         f"key: crate::go_interface::TypeKey({payload_type}), name: \"*int\", comparable: true }}, "
         "(pointer).clone(), &[])"
         f".comparable(|left: &{repr_type}, right: &{repr_type}| -> Result<bool, crate::go_interface::EqualityFault> "
         "{ Ok::<bool,crate::go_interface::EqualityFault>((left).same(right)) })"
         f".key_validator(|key: &{repr_type}| -> Result<(), crate::go_interface::EqualityFault> "
         "{ Ok::<(),crate::go_interface::EqualityFault>(()) }).finish()")
    return ("// Actual selected iter private initializer: goexitPanicValue any = new(int).\n"
            "// Sequential runtime: one retained private interface slot, no Pull/Pull2 provider.\n"
            "thread_local! { static GOEXIT_PANIC_VALUE: std::cell::OnceCell<crate::go_interface::InterfaceValue> = const { std::cell::OnceCell::new() }; }\n"
            "pub(crate) fn initialize() {\n"
            "    let pointer = crate::go_memory::Ptr::new(0i64);\n"
            f"    let boxed = {box};\n"
            "    GOEXIT_PANIC_VALUE.with(|slot| assert!(slot.set(boxed).is_ok(), \"duplicate iter private initialization\"));\n"
            "}\n").encode("ascii")


def unique_json(data):
    def distinct(pairs):
        result={}
        for k,v in pairs:
            require(k not in result,"duplicate original stock source receipt key")
            result[k]=v
        return result
    return json.loads(data,object_pairs_hook=distinct)


def verify_iter_startup(generated,receipt,body_by_role,files):
    # Only this existing canonical action is expected for the exact
    # ordinary neutral original sources. The checked stock transaction,
    # not source spelling or an arbitrary module name, supplies due
    # packages, type IDs and private initializer facts in the host row.
    rows=receipt["host"]["stock_startup"]
    require(type(rows) is list and len(rows)==1,"different exact ordinary canonical stock startup roster")
    row=rows[0]
    keys(row,{"schema","owner","action","private_var","initializer","action_symbol",
              "payload_type","payload_name","payload_comparable","payload_method_count","interface_type","due_packages","init_packages","first_due_package",
              "before_initializer_count","selected_provider_dependencies","direct_type_use_count",
              "push_operation_count","sort_operation_count","consumers","private_use_count",
              "go_files","compiled_go_files","ignored_go_files","source_pins","nonrace_source_pins",
              "runtime_baseline","runtime_baseline_sha256"})
    require(row["schema"]=="go2rust-ordinary-resource-stock-iter-startup/v1"
            and row["owner"]=="iter" and row["action"]=="private_init"
            and row["private_var"]=="goexitPanicValue" and row["initializer"]=="new(int) boxed into any"
            and row["action_symbol"]==ITER_ACTION
            and row["selected_provider_dependencies"]==[]
            and all(type(row[k]) is int and row[k]==0 for k in
                    ("direct_type_use_count","push_operation_count","sort_operation_count"))
            and row["consumers"]==["Pull","Pull2"],"different actual bounded no-provider iter private startup")
    positive(row,"payload_type","interface_type","private_use_count")
    require(row["payload_type"]!=row["interface_type"]
            and row["payload_name"]=="*int" and row["payload_comparable"] is True
            and type(row["payload_method_count"]) is int and row["payload_method_count"]==0
            and row["go_files"]==row["compiled_go_files"]==["iter.go"]
            and row["ignored_go_files"]==[""]
            and row["source_pins"]==ITER_SOURCE_PINS and row["nonrace_source_pins"]==ITER_NONRACE_PINS
            and row["runtime_baseline"]=="runtime/proc.go"
            and row["runtime_baseline_sha256"]==ITER_RUNTIME_SHA,
            "different original pinned iter source, private checked type or stock runtime baseline")
    # The three separately checked local package bodies are immutable
    # original source owners in dependency order. Rejoin actual numeric
    # initializer/entry functions, not an assumed due package or index.
    schedule=row["init_packages"]
    require(type(schedule) is list and len(schedule)==len(ITER_LOCAL_ORDER),
            "different complete original local initialization roster")
    call_bodies=[body_by_role["initializer","reader",""],body_by_role["initializer","inventory",""],
                 body_by_role["entry","",""]]
    for j,(pkg,path,body) in enumerate(zip(schedule,ITER_LOCAL_ORDER,call_bodies)):
        keys(pkg,{"id","path","initializer_symbol"})
        positive(pkg,"id")
        natural(pkg,"initializer_symbol")
        require(pkg["path"]==path
                and body["rust_symbol"].startswith(f"crate::ir_pkg_{pkg['id']}_")
                and pkg["initializer_symbol"]==(body["function"] if j<2 else 0),
                "different actual local package/function identity in stock startup schedule")
    require(len({v["id"] for v in schedule})==len(schedule),"conflated actual local startup package")
    due=row["due_packages"]
    require(type(due) is list and due,"missing actual nonempty canonical iter due roster")
    for v in due:
        keys(v,{"id","path"})
        positive(v,"id")
    # Each local package imports the preceding local package. With an
    # actual canonical iter due package in this linear original source
    # dependency order, the complete actual due set is a nonempty suffix.
    local_ids=[{"id":v["id"],"path":v["path"]} for v in schedule]
    require(type(due) is list and due and due[0] in local_ids
            and row["first_due_package"]==due[0]
            and due==local_ids[local_ids.index(due[0]):]
            and due[0]["path"]!=ITER_LOCAL_ORDER[-1],
            "different complete actual iter due-local closure or first due package")
    first=local_ids.index(due[0])
    count=sum(v["initializer_symbol"]!=0 for v in schedule[:first])
    natural(row,"before_initializer_count")
    require(row["before_initializer_count"]==count,"different exact first actual iter startup boundary")
    source_rows=receipt["stock_startup_ranges"]
    require(type(source_rows) is list and len(source_rows)==1,"different complete physical stock startup roster")
    physical=source_rows[0]
    keys(physical,{"owner","action","main","module","source_receipt"})
    require(physical["owner"]==row["owner"] and physical["action"]==row["action"],
            "different actual physical stock action identity")
    for key,path in (("module",ITER_MODULE),("source_receipt",ITER_SOURCE_RECEIPT)):
        asset=physical[key]
        keys(asset,{"path","sha256","bytes"})
        data=raw(generated,path)
        require(asset["path"]==path and files[path]=={"sha256":sha(data),"bytes":len(data)}
                and asset["sha256"]==sha(data) and asset["bytes"]==len(data) and type(asset["bytes"]) is int,
                "different exact actual stock startup physical asset")
    source_receipt=unique_json(raw(generated,ITER_SOURCE_RECEIPT))
    expected={"Package":"iter","PrivateVar":row["private_var"],"Initializer":row["initializer"],
              "PayloadType":row["payload_type"],"InterfaceType":row["interface_type"],
              "DuePackages":[v["path"] for v in due],"SelectedProviderDependencies":[],
              "Consumers":row["consumers"],"PrivateUseCount":row["private_use_count"],
              "GoFiles":row["go_files"],"CompiledGoFiles":row["compiled_go_files"],
              "IgnoredGoFiles":row["ignored_go_files"],"SourcePins":row["source_pins"],
              "NonraceSourcePins":row["nonrace_source_pins"],"RuntimeBaseline":row["runtime_baseline"],
              "RuntimeBaselineSHA256":row["runtime_baseline_sha256"]}
    keys(source_receipt,set(expected))
    positive(source_receipt,"PayloadType","InterfaceType","PrivateUseCount")
    require(source_receipt==expected,"different exact existing stock source receipt and checked host action")
    require(raw(generated,ITER_MODULE)==expected_iter_module(row["payload_type"]),
            "different physical actual boxed private iter allocation or single retained startup slot")
    whole_main=raw(generated,"src/main.rs")
    once(whole_main,"mod go_iter_startup;","different actual private stock module wiring")
    main=receipt["main_range"]
    site=physical["main"]
    keys(site,MAIN)
    require(inside(site,main) and region(generated,site,files)==ITER_MAIN_CALL,
            "different actual exact startup statement span in main")
    main_bytes=region(generated,main,files)
    ordered=[f"    {b['rust_symbol']}();\n".encode("ascii") for b in call_bodies]
    ordered.insert(count,ITER_MAIN_CALL)
    expected_main=b"fn main() {\n"+b"".join(ordered)+b"}\n"
    require(main_bytes==expected_main and whole_main.count(ITER_MAIN_CALL)==1
            and site["rust_start"]==main["rust_start"]+expected_main.index(ITER_MAIN_CALL),
            "different exact physical main startup allocation and original initializer/entry order")
    return {"semantic":row,"physical":physical,"source_receipt":source_receipt}


def physical_sites(source,generated,receipt,typed,host,ops,roots,bodies,original):
    files=original["inventory"]["files"]
    expected={}
    def add(f,instance,block,index,owner,role,span=None):
        key=f,instance,block,index
        data=expected.setdefault(key,{"roles":set(),"spans":[]})
        r=(owner,role)
        require(r not in data["roles"],"duplicate expected actual resource instruction role")
        data["roles"].add(r)
        if span is not None:
            data["spans"].append(span)
    for owner,row in typed["owners"].items():
        f,i=row["owner_function"],row["owner_instance"]
        for site in row["sites"]:
            sf,si,block,index=(site[k] for k in ("function","instance","block","index"))
            role=site["role"]
            add(sf,si,block,index,owner,"operation:"+role,site["go_span"])
            if site["receiver_index"]>=0:
                add(sf,si,block,site["receiver_index"],owner,"receiver:"+role)
        add(f,i,row["constructor_block"],row["constructor_store"],owner,"construct-store")
        add(f,i,row["retire_block"],row["retire_store"],owner,"retire-store")
        if "guard" in row:
            g=row["guard"]
            for field,role in (("error_store","guard-error-store"),("guard_load","guard-load"),("guard_test","guard-test")):
                add(f,i,g["block"],g[field],owner,role)
        for v in row["borrowed_views"]:
            vf,vi,b=(v[k] for k in ("function","instance","block"))
            add(vf,vi,b,v["view_store"],owner,"view-store")
            add(vf,vi,b,v["error_store"],owner,"view-error-store")
            for u in v["uses"]:
                add(vf,vi,u["load_block"],u["load_index"],owner,"view-load:"+u["kind"])
                add(vf,vi,u["block"],u["index"],owner,"view-use:"+u["kind"],u["go_span"])
        for e in row["forwards"]:
            ef,ei,b,n=(e[k] for k in ("function","instance","block","index"))
            add(ef,ei,b,e["load_index"],owner,"forward-receiver")
            add(ef,ei,b,n,owner,"forward-invoke",e["go_span"])
        require(row["callback_sites"]==[],"unexpected ordinary generated callback call observer")
    for item in host["initializers"]:
        a=item["actual"]
        f,i,b=(a[k] for k in ("initializer_function","initializer_instance","initializer_block"))
        add(f,i,b,a["initializer_call_index"],item["owner"],"initializer-ctor",a["initializer_rhs_span"])
        add(f,i,b,a["initializer_store_index"],item["owner"],"initializer-store")
    # Shell invocation is the actual entry instruction after formal
    # parameter loads. Its block ID comes from the real physical site,
    # never a guessed literal. The other physical sites are joined at
    # exact proved function/instance/block/index from typed use/host.
    formals={"reader_open":2,"reader_verify":2,"reader_count":1,"reader_get":2,"reader_close":1,
             "construct":1,"scan":2,"contains":3,"retire":1}
    rows=receipt["physical_sites"]
    require(type(rows) is list,"different actual physical instruction range list")
    found_shells=set()
    for row in rows:
        keys(row,SITE)
        require(type(row["roles"]) is list and row["roles"],"missing actual physical role labels")
        for role in row["roles"]:
            keys(role,{"owner","role"})
            label=role["role"]
            if label.startswith("shell:"):
                name=label.split(":",1)[1]
                require(name in ops and name not in found_shells and row["index"]==formals[name]
                        and role["owner"]==ops[name]["owner"] and row["function"]==ops[name]["function_symbol"]
                        and row["instance"]==ops[name]["instance"],
                        "different actual original selected shell invoke/formal count")
                found_shells.add(name)
                add(row["function"],row["instance"],row["block"],row["index"],role["owner"],label)
    require(found_shells==set(ops) and len(rows)==len(expected),"different complete actual physical selected instruction census")
    file_ids=dict(host["source_file_ids"])
    paths={i:p for p,i in file_ids.items()}
    by_coord={}
    bytes_by_coord={}
    for row in rows:
        positive(row,"function","instance","block")
        natural(row,"index")
        coord=tuple(row[k] for k in ("function","instance","block","index"))
        require(coord in expected and coord not in by_coord,"different exact unique physical actual IR instruction identity")
        actual_roles={(r["owner"],r["role"]) for r in row["roles"]}
        check=expected[coord]
        require(len(actual_roles)==len(row["roles"]) and actual_roles==check["roles"]
                and all(row["go_span"]==v for v in check["spans"]),
                "different actual exact per-instruction role/source binding")
        sf=row["go_span"]["File"]
        require(sf in paths,"different physical instruction original source file")
        original_span(source,paths[sf],row["go_span"],file_ids)
        require((coord[0],coord[1]) in bodies and inside(row,bodies[coord[:2]]),
                "physical actual instruction interval is outside its actual original Rust function")
        by_coord[coord]=row
        bytes_by_coord[coord]=region(generated,row,files)
    require(set(by_coord)==set(expected),"omitted actual selected physical instruction range")
    no_overlap(rows,"instruction")
    # Physical call targets, receiver sampling, rooted positional
    # forwards, actual original guard and readonly visible loads.
    def code(f,i,b,n):
        return bytes_by_coord[f,i,b,n]
    for owner,row in typed["owners"].items():
        f,i=row["owner_function"],row["owner_instance"]
        for s in row["sites"]:
            role=s["role"]
            op=ops[role]
            sf,si,b,n=(s[k] for k in ("function","instance","block","index"))
            data=code(sf,si,b,n)
            once(data,op["function_rust"]+"(","missing physical actual original operation shell call")
            if s["receiver_index"]>=0:
                sample=code(sf,si,b,s["receiver_index"])
                token=rb"\bt_"+str(s["receiver_value"]).encode("ascii")+rb"\b"
                require(re.search(token,sample) and re.search(token,data) and b".load()" in sample,
                        "different physical original sampled receiver/header")
        for field1,field2 in (("constructor_block","constructor_store"),("retire_block","retire_store")):
            require(b".store(" in code(f,i,row[field1],row[field2]),"different actual materialized owner result store")
        if "guard" in row:
            g=row["guard"]
            require(b".store(" in code(f,i,g["block"],g["error_store"])
                    and b".load()" in code(f,i,g["block"],g["guard_load"])
                    and b".is_nil()" in code(f,i,g["block"],g["guard_test"]),
                    "different actual physical original constructor guard sequence")
        for v in row["borrowed_views"]:
            vf,vi,b=(v[k] for k in ("function","instance","block"))
            require(b".store(" in code(vf,vi,b,v["view_store"]) and b".store(" in code(vf,vi,b,v["error_store"]),
                    "different physical readonly materialized view and error")
            for u in v["uses"]:
                sample=code(vf,vi,u["load_block"],u["load_index"])
                use=code(vf,vi,u["block"],u["index"])
                token=rb"\bt_"+str(u["value"]).encode("ascii")+rb"\b"
                require(re.search(token,sample) and b".load()" in sample
                        and (b".len()" in use if u["kind"]=="len" else b".load()" in use),
                        "different actual physical visible-only byte header/element observation")
        for e in row["forwards"]:
            ef,ei,b,n=(e[k] for k in ("function","instance","block","index"))
            sample=code(ef,ei,b,e["load_index"])
            invoke=code(ef,ei,b,n)
            token=rb"\bt_"+str(e["sample"]).encode("ascii")+rb"\b"
            target=rb"crate::ir_pkg_[0-9]+_[A-Za-z0-9_]+::s_"+str(e["target"]).encode("ascii")+rb"_[A-Za-z0-9_]+\("
            require(re.search(token,sample) and re.search(token,invoke) and re.search(target,invoke) and b".load()" in sample,
                    "different actual physical rooted positional borrower sampled invoke")
    for share in receipt["actual_use"]["shared_forwards"]:
        f,i,b,n=(share[k] for k in ("function","instance","block","index"))
        data=code(f,i,b,n)
        a=re.search(rb"\bt_"+str(share["outer_sample"]).encode("ascii")+rb"\b",data)
        c=re.search(rb"\bt_"+str(share["local_sample"]).encode("ascii")+rb"\b",data)
        require(a is not None and c is not None and a.start()<c.start(),
                "different physical order of two distinct sampled resource arguments")
    for role,op in ops.items():
        row=next(r for r in rows if {"owner":op["owner"],"role":"shell:"+role} in r["roles"])
        data=region(generated,row,files)
        once(data,"crate::"+PurePosixPath(op["wrapper"]).stem+"::call(","missing actual physical hand-owned shell invoke")
    factory_key=host["roots"]["extent"]["error_method"]
    initializer_sites=[]
    for item in host["initializers"]:
        a=item["actual"]
        f,i,b=(a[k] for k in ("initializer_function","initializer_instance","initializer_block"))
        call=code(f,i,b,a["initializer_call_index"])
        store=code(f,i,b,a["initializer_store_index"])
        once(call,"crate::go_interface_std::new_text_error(","missing actual canonical generated errors.New factory")
        require(("crate::go_interface::MethodKey("+str(factory_key)+")").encode("ascii") in call,
                "different actual canonical original Error method key")
        result=re.search(rb"\b(t_[0-9]+)\s*=",call)
        root_symbol=roots[item["role"]]["rust_symbol"]
        require(result is not None and re.search(rb"\b"+result[1]+rb"\b",store)
                and root_symbol.encode("ascii") in store and b".store(" in store,
                "different actual canonical error factory SSA result and original root cell store")
        initializer_sites.append((f,i,b,a["initializer_call_index"]))
    require(len(set(initializer_sites))==3,"conflated actual original canonical error initializer sites")
    # No extra ordinary generated error factory call in the original
    # counterparts. The original registered-but-unobserved error global
    # still receives its actual generated initializer.
    all_rust=b"\n".join(raw(generated,p) for p in original["counterparts"].values())
    require(all_rust.count(b"crate::go_interface_std::new_text_error(")==3,
            "different complete actual original canonical error factory physical census")
    return by_coord



def callback_source(source,variant,submitted):
    # Exact original authored source declarations. The sole +100 parser
    # revision shifts later source offsets by six bytes. No exported
    # declaration identity is inferred from a generated Rust spelling.
    spec=next(r["source"] for r in submitted["resources"] if r["id"]=="inventory")
    original={"parse_id":(866,1149,915,1149),
              "decode_id":(1151,1227,1199,1227),
              "keep_tag":(1229,1316,1274,1316)}
    data=raw(source,"catalog/inventory.go")
    rows={}
    for row in spec["callbacks"]:
        role=row["role"]
        a,b,c,d=original[role]
        if variant=="revised":
            if role=="parse_id":
                b+=6;d+=6
            else:
                a+=6;b+=6;c+=6;d+=6
        require(data[a:a+5]==b"func " and data[c:c+1]==b"{" and data[d-1:d]==b"}"
                and sha(data)==row["go_sha256"] and sha(data[a:b])==row["declaration_sha256"]
                and sha(data[c:d])==row["body_sha256"],"different exact original generated callback physical source")
        rows[role]={"go_file":row["go_file"],"go_sha256":row["go_sha256"],
                    "declaration_sha256":row["declaration_sha256"],"body_sha256":row["body_sha256"],
                    "declaration_start":a,"declaration_end":b,"body_start":c,"body_end":d}
    require(set(rows)==set(original),"different exact original generated callback source roster")
    return rows


def verify_owned_types(source,generated,submitted,receipt,host,original):
    rows=receipt["owned_types"]
    require(type(rows) is list and len(rows)==len(submitted["resources"])==2,
            "different exact explicit owned private source type proof roster")
    ids=dict(host["source_file_ids"])
    for row,resource in zip(rows,submitted["resources"]):
        keys(row,{"owner","types"})
        require(row["owner"]==resource["id"] and type(row["types"]) is list
                and len(row["types"])==len(resource["owned_types"]),
                "different actual original owned private source type owner")
        for t,spec in zip(row["types"],resource["owned_types"]):
            keys(t,{"type","go_file","go_sha256","type_sha256","go_span","no_independent_observer"})
            require(all(t[k]==v for k,v in spec.items()) and t["no_independent_observer"] is True
                    and t["type"]=="parcel" and t["go_file"]=="catalog/inventory.go",
                    "different exact checked original private parcel source metadata or no-independent-observer proof")
            data=raw(source,t["go_file"])
            require(sha(data)==t["go_sha256"] and (t["go_span"]["Start"],t["go_span"]["End"])==(200,291)
                    and sha(original_span(source,t["go_file"],t["go_span"],ids))==t["type_sha256"],
                    "different actual private original TypeSpec physical source span")
            out=raw(generated,original["counterparts"][t["go_file"]])
            require(not re.search(rb"\b(?:struct|enum|type)\s+[A-Za-z0-9_]*parcel\b",out,re.IGNORECASE),
                    "independently emitted generated private parcel storage/type")
    require(rows[0]["types"]==[] and len(rows[1]["types"])==1,
            "different explicit reader empty/inventory parcel-only type disposition")
    return rows


def verify_generated(source,generated,variant,input_manifest,original,typed_helper):
    receipt=original["receipt"]
    keys(receipt,TOP)
    require(receipt["schema"]=="go2rust-manual-local-resources/ordinary-receipt-v1"
            and receipt["input_sha256"]==sha(raw(source,"manual-local-resources.json")),
            "different actual explicitly selected exact ordinary input manifest receipt")
    files=original["inventory"]["files"]
    typed=typed_helper.verify_use(source,variant,input_manifest,receipt["actual_use"])
    ops=operation_assets(source,generated,input_manifest,receipt,typed,files)
    host=host_proof(source,input_manifest,receipt,typed)
    owned=verify_owned_types(source,generated,input_manifest,receipt,host,original)
    emitted_assets=assets(generated,receipt,ops,files)
    roots=root_ranges(generated,receipt,host,ops,original)
    by_role,by_function=body_ranges(generated,receipt,typed,host,ops,original)
    physical_sites(source,generated,receipt,typed,host,ops,roots,by_function,original)
    stock_startup=verify_iter_startup(generated,receipt,by_role,files)
    callback_origins=callback_source(source,variant,input_manifest)
    # Actual ordinary canonical error shape. This is not a new error
    # provider: the original generated factory is the same canonical
    # Rc-identity family used by the protected standard interface
    # adapter. The independently pinned final driver also compares
    # these emitted runtime bytes to the exact supplied compiler source.
    std=raw(generated,"src/go_interface_std.rs")
    require(b"fn new_text_error(" in std and b"NATIVE_ERROR_STRING" in std and b"Rc::ptr_eq" in std,
            "different canonical standard error identity runtime")
    required=set(emitted_assets)|set(original["counterparts"].values())|{"src/main.rs","src/go_interface_std.rs",ITER_MODULE}
    require(required<=set(files),"missing actual physically required resource/runtime/source file")
    return {"schema":"go2rust-neutral-original-ordinary-dual-resource-independent-physical-proof/v1",
            "input_sha256":receipt["input_sha256"],"receipt_sha256":sha(raw(generated,"go2rust-manual-local-resources.json")),
            "operations":ops,"roots":host["roots"],"initializers":receipt["host"]["ordinary_error_initializers"],
            "host":receipt["host"],"owned_types":owned,"actual_use":receipt["actual_use"],
            "callback_origins":callback_origins,"body_ranges":receipt["body_ranges"],"root_ranges":receipt["root_ranges"],
            "physical_sites":receipt["physical_sites"],"assets":receipt["assets"],"main_range":receipt["main_range"],
            "std_error_runtime_sha256":sha(std),"stock_startup":stock_startup,"required_linked_sources":sorted(required)}


def verify_regeneration(first,second,baseline_work,revised_work):
    # Compare actual physical generated callback counterpart and stable
    # source/typed contracts, not compiler transient numeric IDs.
    a=first["verified_physical_resource"]
    b=second["verified_physical_resource"]
    keys(a,set(b))
    before=raw(baseline_work/"source","catalog/inventory.go")
    after=raw(revised_work/"source","catalog/inventory.go")
    old=b"return uint32(a-'0')*10 + uint32(b-'0'), true"
    new=b"return uint32(a-'0')*10 + uint32(b-'0') + 100, true"
    require(before.count(old)==1 and before.replace(old,new)==after and after.replace(new,old)==before,
            "different sole explicit generated original callback body edit")
    require(a["input_sha256"]!=b["input_sha256"] and a["receipt_sha256"]!=b["receipt_sha256"],
            "different newly explicit actual source/manifest receipt")
    require(set(a["operations"])==set(b["operations"])==set(CONTRACTS),
            "different stable original explicit operation role roster")
    stable={}
    for role,x in a["operations"].items():
        y=b["operations"][role]
        fixed=("owner","role","mode","id","abi_sha256","declaration_sha256","body_sha256","hand_input",
               "hand_snapshot","hand_sha256","result_contract","source_root_roles")
        require(all(x[k]==y[k] for k in fixed),"different actual stable typed hand contract across callback-only revision")
        one=raw(baseline_work/"generated",x["hand_snapshot"])
        two=raw(revised_work/"generated",y["hand_snapshot"])
        require(one==two and sha(one)==x["hand_sha256"],"changed immutable actual hand snapshot")
        require([(v["role"],v["id"],v["abi_sha256"]) for v in x["callbacks"]]
                ==[(v["role"],v["id"],v["abi_sha256"]) for v in y["callbacks"]],
                "different actual stable generated callback declared ABI")
        stable[role]={"id":x["id"],"abi_sha256":x["abi_sha256"],"hand_sha256":sha(one)}
    ao,bo=a["callback_origins"],b["callback_origins"]
    require(set(ao)==set(bo)=={"parse_id","decode_id","keep_tag"}
            and {r for r in ao if ao[r]["body_sha256"]!=bo[r]["body_sha256"]}=={"parse_id"}
            and {r for r in ao if ao[r]["declaration_sha256"]!=bo[r]["declaration_sha256"]}=={"parse_id"},
            "different sole original generated callback source declaration/body revision")
    bodya={r["role"]:r for r in a["body_ranges"] if r["kind"]=="callback"}
    bodyb={r["role"]:r for r in b["body_ranges"] if r["kind"]=="callback"}
    require(set(bodya)==set(bodyb)==set(ao),"different complete actual generated callback body physical roster")
    x,y=bodya["parse_id"],bodyb["parse_id"]
    require(x["rust_sha256"]!=y["rust_sha256"]
            and first["generated"]["files"][x["rust_file"]]["sha256"]!=second["generated"]["files"][y["rust_file"]]["sha256"],
            "unchanged actual original generated parser Rust body/counterpart after explicit source revision")
    require(a["std_error_runtime_sha256"]==b["std_error_runtime_sha256"],"different actual standard error identity runtime")
    for name in RUNTIME:
        ar=next(v for v in a["assets"] if v["path"]==name)
        br=next(v for v in b["assets"] if v["path"]==name)
        require(ar==br,"different actual immutable resource runtime across generated callback revision")
    # Stable source facts and actual due path/order survive the
    # generated-only callback revision. Numeric IDs are independently rebound.
    iter_a,iter_b=a["stock_startup"]["semantic"],b["stock_startup"]["semantic"]
    dynamic={"payload_type","interface_type","due_packages","init_packages","first_due_package"}
    require({k:v for k,v in iter_a.items() if k not in dynamic}
            =={k:v for k,v in iter_b.items() if k not in dynamic}
            and [v["path"] for v in iter_a["due_packages"]]==[v["path"] for v in iter_b["due_packages"]]
            and [(v["path"],v["initializer_symbol"]!=0) for v in iter_a["init_packages"]]
                ==[(v["path"],v["initializer_symbol"]!=0) for v in iter_b["init_packages"]]
            and iter_a["first_due_package"]["path"]==iter_b["first_due_package"]["path"],
            "changed original private stock startup source or due order across callback revision")
    return {"schema":"go2rust-neutral-ordinary-dual-resource-actual-regeneration-proof/v1",
            "sole_changed_original_callback":"parse_id","stable_typed_hand_abis":stable,
            "original_parser_body_sha256":{"baseline":ao["parse_id"]["body_sha256"],"revised":bo["parse_id"]["body_sha256"]},
            "physical_parser_body_sha256":{"baseline":x["rust_sha256"],"revised":y["rust_sha256"]},
            "stable_iter_startup":{"owner":"iter","action":"private_init","private_var":iter_a["private_var"],
                                   "due_packages":[v["path"] for v in iter_a["due_packages"]],
                                   "before_initializer_count":iter_a["before_initializer_count"],
                                   "source_pins":iter_a["source_pins"]},
            "same_original_data_and_hand_inputs":True,
            "no_previous_generated_adoption":True}
