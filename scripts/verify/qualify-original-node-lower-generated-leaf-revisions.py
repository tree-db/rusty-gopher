#!/usr/bin/env python3
"""Compose actual generated leaf revisions/rawFlags with the retained real lower query path.
Use previous actual native reference privately, no native/compiler/writer replay.
One former handwritten metadata method cut is replaced; hand storage,
selected final block and the unentered nilness-only error cut remain explicit.
"""
import argparse,ast,hashlib,io,json,os,re,shutil,stat,subprocess,types,zipfile
from pathlib import Path,PurePosixPath
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
COUNT_DURABLE="de1d8cb55c1f69203715112651b74086de0c0665"
COUNT_DURABLE_TREE="729e50aa98975c7d4a3636194c6e4a72aeca1575"
COUNT_DIR="evidence/treedb-original-lower-leaf-search-composed-count/"
COUNT_ARC=(34204,"d990b64147285d2418cfd5b37045133f4d9f6c9b4e12d79f77ebf769f6521abd")
COUNT_MANIFEST=(7096,"6963d6aa827c732960ef089fb1af149cc141034a8b318208b499ebfb42b1bf61")
LOCK_PIN=(7158,"f2f6e094121c56f367500824b035afee295d2299b44a4297beac4f5c99e6c09a")
LEAF_ARC=(15373,"a6887d16d425d6769a9aad20f9212f1ecff00c376d7ef93577cce381e87728ff")
LEAF_RESULT=(1977,"9ad1c72234a1af83fbf461c9b6dfe95e14f56d653baceaf5055dc0ee7e196d49")
LEAF_CUSTODY=(3041,"406242139f919473772935fdc100ab4715838ad224df899616f2d315963581a1")
LEAF_PINS={
    "root.rs":(1555,"13b2ea25083bdc34db045712e3ffe527c84a5f7e1a157418344bd92a7a9421ab"),
    "go_memory_types.rs":(1717,"a2ceb728f37cf022d65ee709ccd28acfbc1eef8372e5c709f79a7f8c88e10cfd"),
    "go_root_cut_abi.rs":(281,"67a12d9a9f0e07be559e56d952a88346b08a12226bf4836cabae7edf1fd7a53f"),
    "rawflags_root.rs":(849,"3e29cd3bcaa4419be4b3a7781d7b7540149a624e4f8ba5d007a7c28b38a550ba"),
    "rawflags_cut_abi.rs":(262,"435421778bb08f17a42497574dd24292bdd9489e28c1418ea0240d01fa99c1ee"),
    "get16_root.rs":(1713,"33e8cf0647f7b51c460d2a8da188ab42ef0acf347bb650aed4d2419643dd080f"),
    "go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
    "go_callable.rs":(4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90")}
LEAF_NEW={"node_leaf_revisions_root.rs","leaf_revisions_cut_abi.rs","node_rawflags_root.rs","rawflags_cut_abi.rs"}
METHODS=["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta","compareLeafKey","getUint16At","Node.Count","Node.leafEntryRevisions","Node.rawFlags"]
HAND_CUTS=["selected final BlockWithMeta (hand read16)","ErrCorruptedNode nilness"]
class ProbeError(ValueError):pass
def require(ok,reason):
    if not ok:raise ProbeError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return len(raw),sha(raw)
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(path):
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different physical regular input")
    return path.read_bytes()
def write(path,raw):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as f:f.write(raw)
def jsonfile(path,obj):write(path,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode())
def git(root,*args):
    result=subprocess.run(["git","--no-replace-objects","-C",str(root),*args],capture_output=True,timeout=120)
    require(result.returncode==0,"different exact Git source custody")
    return result.stdout.decode().strip()
def source_pin(root,commit,tree):
    require(root.is_absolute() and root.resolve(strict=True)==root and git(root,"rev-parse","HEAD")==commit and git(root,"rev-parse","HEAD^{tree}")==tree and
        not git(root,"status","--porcelain","--untracked-files=normal"),"different pinned source checkout")
def tracked(repo,name,want=None):
    raw=physical(repo/name)
    require(git(repo,"ls-files","--error-unmatch","--",name)==name and git(repo,"rev-parse","HEAD:"+name)==blob(raw) and
        (want is None or blob(raw)==want),"different exact tracked source "+name)
    return raw
def census(root):
    result={}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(),"different exact physical source census")
        if not p.is_dir():result[p.relative_to(root).as_posix()]=pin(physical(p))
    return result
def private_run(proof,tag,argv,cwd,env,timeout=300,expect=None):
    # Exact subprocess status and byte comparison, retaining actual raw
    # streams in the isolated private proof only, never printing them.
    try:
        command=subprocess.run([str(x) for x in argv],cwd=cwd,env=env,stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout,check=False)
    except subprocess.TimeoutExpired as error:
        write(proof/(tag+".stdout"),error.stdout or b"");write(proof/(tag+".stderr"),error.stderr or b"")
        require(all(stat.S_IMODE((proof/(tag+"."+kind)).lstat().st_mode)==0o600 for kind in ("stdout","stderr")),"different exact owner-only private observation mode")
        jsonfile(proof/(tag+".status.json"),{"timed_out":True})
        raise ProbeError("actual timed out private phase "+tag) from None
    write(proof/(tag+".stdout"),command.stdout);write(proof/(tag+".stderr"),command.stderr)
    require(all(stat.S_IMODE((proof/(tag+"."+kind)).lstat().st_mode)==0o600 for kind in ("stdout","stderr")),"different exact owner-only private observation mode")
    jsonfile(proof/(tag+".status.json"),{"exit":command.returncode,"stdout":pin(command.stdout),"stderr":pin(command.stderr)})
    require(command.returncode==0 and (expect is None or (command.stdout,command.stderr)==expect),"actual failed private phase "+tag)
    return command.stdout
def selected_defs(raw,ns,functions,constants=()):
    tree=ast.parse(raw);rows={};wanted=set(functions)|set(constants)
    for row in tree.body:
        name=None
        if isinstance(row,ast.FunctionDef) and not row.decorator_list:name=row.name
        elif isinstance(row,ast.Assign) and len(row.targets)==1 and isinstance(row.targets[0],ast.Name):name=row.targets[0].id
        if name in wanted:
            require(name not in rows,"duplicate exact helper declaration");rows[name]=row
    require(set(rows)==wanted and all(isinstance(rows[n],ast.FunctionDef) for n in functions) and
        all(isinstance(rows[n],ast.Assign) for n in constants),"different exact selected helper declarations")
    selected=ast.Module(body=[rows[n] for n in constants]+[rows[n] for n in functions],type_ignores=[])
    exec(compile(selected,"<authenticated selected definitions>","exec"),ns)
def sealed_module(raw,name):
    # All actual files have been authenticated first. These three
    # dependency modules and the durable verifier are stdlib-only,
    # with definitions/literal assignments and optional main guard.
    tree=ast.parse(raw);allowed_imports={"argparse","hashlib","io","json","os","pathlib","shutil","stat","subprocess","tomllib","tempfile","types","zipfile"}
    body=[]
    for row in tree.body:
        if isinstance(row,ast.Import):
            require(all(a.name in allowed_imports and a.asname is None for a in row.names),"different exact stdlib helper import")
            body.append(row)
        elif isinstance(row,ast.ImportFrom):
            require(row.level==0 and row.module in allowed_imports and all(a.name!="*" and a.asname is None for a in row.names),"different exact stdlib helper import")
            body.append(row)
        elif isinstance(row,ast.Assign):
            require(len(row.targets)==1 and isinstance(row.targets[0],ast.Name),"different bounded helper constant")
            ast.literal_eval(row.value);body.append(row)
        elif isinstance(row,ast.FunctionDef):
            require(not row.decorator_list,"unexpected helper decorator");body.append(row)
        elif isinstance(row,ast.Expr) and isinstance(row.value,ast.Constant) and isinstance(row.value.value,str):continue
        elif isinstance(row,ast.If):
            require(ast.dump(row.test,include_attributes=False)=="Compare(left=Name(id='__name__', ctx=Load()), ops=[Eq()], comparators=[Constant(value='__main__')])",
                "unexpected executable helper branch")
        else:raise ProbeError("different bounded helper module statement")
    module=types.ModuleType(name)
    exec(compile(ast.Module(body=body,type_ignores=[]),"<authenticated helper declarations>","exec"),vars(module))
    return module

def load_prior(count_repo,prior,get16,fifth,lower,original,minlz,count_archive):
    source_pin(count_repo,COUNT_DURABLE,COUNT_DURABLE_TREE)
    # Authenticate both exact prior source snapshots before executing any
    # definition. The verifier's source-only archive/manifest joins and
    # the build helper's ordinary Cargo/dep-info guards are preserved.
    driver=tracked(count_repo,"scripts/verify/qualify-original-node-lower-generated-count.py","aac8e49483ae97fcd9ac0377be76fd531d82e5d7")
    ver=tracked(count_repo,"scripts/verify/verify-original-lower-composed-count-durable-source.py","56239504b820d0f85135ab4953b2ec8966ae729b")
    vn=dict(globals());selected_defs(ver,vn,("need","pin","physical","canonical","git","archive_source","source_checkout","previous_refs","manifest_for","verify"),
        ("ARCHIVE","RESULT","CUSTODY","LOCK","PRIOR","PRIOR_TREE","PRIOR_MANIFEST","PRIOR_DIR","GET16","GET16_TREE","GET16_MANIFEST","GET16_DIR","QUALIFIED","CHANGED","PREVIOUS","RUNTIME","OBS","ORIGINAL_COUNT"))
    vn["UNCHANGED"]=vn["PREVIOUS"]|{"node_get16_root.rs"}
    files,result,cust=vn["archive_source"](count_archive)
    refs=vn["previous_refs"](prior,get16,files,cust);expected=vn["manifest_for"](files,result,cust,refs)
    manifest_raw=tracked(count_repo,COUNT_DIR+"manifest.json","9ab4ad7d96a1af35f584854acf675804f030b368")
    require(pin(manifest_raw)==COUNT_MANIFEST,"different exact durable actual Count manifest")
    changed={name:tracked(count_repo,COUNT_DIR+name) for name in vn["CHANGED"]}
    vn["verify"](files,expected,manifest_raw,changed)
    require(pin(files["Cargo.lock"])==LOCK_PIN and changed["Cargo.lock"]==files["Cargo.lock"],"different exact actual fresh Count lock")
    ns=dict(globals())
    selected_defs(driver,ns,("read_zip","original_native","named_records"),
        ("FIFTH_COMMIT","FIFTH_TREE","LOWER","LOWER_TREE","DURABLE","DURABLE_TREE","MINLZ","MINLZ_TREE","GET16_DURABLE","GET16_DURABLE_TREE","NATIVE","OBS"))
    # Adapt only the already qualified build source-count bound and its
    # receipt, preserving all ordinary source/alias/lock/dependency checks.
    parsed=ast.parse(driver);nodes=[x for x in parsed.body if isinstance(x,ast.FunctionDef) and x.name=="helpers"]
    require(len(nodes)==1 and not nodes[0].decorator_list,"different exact old lower helper definition")
    text=ast.get_source_segment(driver.decode(),nodes[0])
    changes=(('new_bound="len(paths)==20"','new_bound="len(paths)==24"'),('"only_source_count_changed":[16,20]','"only_source_count_changed":[16,24]'),
        ("<authenticated lower build exact twenty-source census>","<authenticated lower build exact twenty-four-source census>"))
    adapted=text
    for before,after in changes:
        require(adapted.count(before)==1 and after not in adapted,"different exact old build-count seam")
        adapted=adapted.replace(before,after,1)
    inverse=adapted
    for before,after in reversed(changes):inverse=inverse.replace(after,before,1)
    require(inverse==text,"different exact build helper inverse")
    parsed=ast.parse(adapted);require(len(parsed.body)==1 and isinstance(parsed.body[0],ast.FunctionDef) and parsed.body[0].name=="helpers","different exact adapted helper definition")
    exec(compile(parsed,"<authenticated count build helper exact count adaptation>","exec"),ns)
    build,old,_,cleanup,helper=ns["helpers"](count_repo,fifth,lower,prior,get16,original,minlz)
    # The exact prior fresh Cargo lock must also agree before the new
    # build is allowed to run, not only on final receipt readback.
    shared=build.__globals__["shared"];prepare=shared.prepare_rust_build;expected_lock=changed["Cargo.lock"]
    def checked_prepare(*args,**kwargs):
        row=prepare(*args,**kwargs)
        require(isinstance(row,tuple) and row[-1]==expected_lock,"different exact prior fresh Cargo lock before Rust compile")
        return row
    shared.prepare_rust_build=checked_prepare
    generated={name:files[name] for name in (vn["CHANGED"]-{"Cargo.lock"})|vn["UNCHANGED"]|vn["RUNTIME"]}
    require(len(generated)==12,"different exact retained generated lower/Count source roster")
    return generated,json.loads(manifest_raw),expected_lock,build,old,cleanup,ns,helper
def public_ascii(raw):
    require(raw.endswith(b"\n") and all(c==10 or 32<=c<=126 for c in raw),"different exact ASCII/LF public emitted source")
    return [line.strip(b" \t") for line in raw.split(b"\n") if line.strip(b" \t")]
def retained_leaf(ns,archive,generated):
    files=ns["read_zip"](archive,LEAF_ARC,10)
    require(set(files)==set(LEAF_PINS)|{"RESULT.json","source-custody.json"} and pin(files["RESULT.json"])==LEAF_RESULT and
        pin(files["source-custody.json"])==LEAF_CUSTODY,"different exact immutable actual leaf revision runtime/source receipt")
    result=json.loads(files["RESULT.json"]);cust=json.loads(files["source-custody.json"])
    require(result["status"]=="PASS" and result["observation_rows"]==24 and result["native_original_executed"] is True and
        result["rust_modes_executed"]==["debug","release"] and result["all_private_rows_match_independent_oracle"] is True and
        result["generated_rawflags_calls_per_rust_mode"]==result["generated_get16_calls_per_rust_mode"]==17 and
        result["exact_ordered_guarded_dispatch"] is True and result["same_complete_node_receiver"] is True and
        result["cache_vs_raw_header_distinguished"] is True and result["independent_receiver_revision_divergence_control"] is True and
        result["getter_nilness_length_capacity_cached_fields_and_visible_bytes_unchanged"] is True and result["nonleaf_short_and_nil_data_skip_cut"] is True and
        result["private_work_removed"] is True and result["no_raw_page_or_observation_export"] is True and result["no_private_scalar_or_observation_fingerprint_export"] is True and
        result["historical_writer_search_compiler_replayed"] is False and result["general_application_authority"] is False and result["panic_identity_authority"] is False and
        all(result["rust"][m]["observation_rows"]==24 and result["rust"][m]["all_private_rows_match"] is True and result["rust"][m]["linked_source_prerequisites"]==9 and
            result["rust"][m]["rawflags_entries"]==result["rust"][m]["get16_entries"]==17 for m in ("debug","release")),
        "different actual original three-root private parity scope")
    require(cust["rawflags_namespace_inverse"] is True and cust["original_commit"]==ORIGINAL and cust["original_tree"]==ORIGINAL_TREE and
        set(cust["linked_public_sources"])==set(LEAF_PINS)|{"main.rs"} and tuple(cust["root"])==LEAF_PINS["root.rs"] and
        all(pin(files[name])==want==tuple(cust["linked_public_sources"][name]) for name,want in LEAF_PINS.items()),
        "different exact actual linked public source assets")
    for name in ("root.rs","go_memory_types.rs","go_root_cut_abi.rs","rawflags_root.rs","rawflags_cut_abi.rs"):public_ascii(files[name])
    # The previous Unicode stripping witness is not reused: exact ASCII
    # source bytes are required even for a recomputed candidate digest.
    original=files["root.rs"];copied=original.replace(b"\n",b"\n\xc2\xa0",1);candidate_pin=pin(copied)
    require(candidate_pin!=pin(original),"different copied public whitespace control")
    try:public_ascii(copied)
    except ProbeError:pass
    else:raise ProbeError("copied rehashed non-ASCII indentation accepted")
    require(files["go_memory.rs"]==generated["go_memory.rs"] and files["go_callable.rs"]==generated["go_callable.rs"] and
        files["get16_root.rs"]==generated["node_get16_root.rs"],"different already linked memory/callable/get16 sources")
    mapping={b"Record_4":b"Record_9",b"Record_10":b"Record_12",b"Record_15":b"Record_17"}
    prior=ns["named_records"](generated["go_memory_types.rs"]);new=ns["named_records"](files["go_memory_types.rs"])
    require(set(new)==set(mapping) and set(prior)==set(mapping.values()),"different exact complete checked Node record roster")
    for before,after in mapping.items():
        translated=re.sub(rb"\bRecord_[0-9]+\b",lambda m:mapping.get(m.group(0),m.group(0)),new[before])
        require(translated==prior[after],"different exact fully normalized original Node record source")
    typ=b"crate::go_memory_types::Record_4";target=b"crate::go_memory_types::Record_9"
    oldabi=b"crate::go_root_cut_abi::";leafabi=b"crate::leaf_revisions_cut_abi::"
    linked={}
    for src,dest,count,namespace in (("root.rs","node_leaf_revisions_root.rs",5,True),
        ("go_root_cut_abi.rs","leaf_revisions_cut_abi.rs",1,False),("rawflags_root.rs","node_rawflags_root.rs",3,False),
        ("rawflags_cut_abi.rs","rawflags_cut_abi.rs",0,False)):
        raw=files[src]
        require(raw.count(typ)==count and target not in raw and leafabi not in raw and raw.count(oldabi)==(1 if namespace else 0),
            "different exact original receiver/ABI namespace extent")
        value=raw.replace(typ,target)
        if namespace:value=value.replace(oldabi,leafabi,1)
        inverse=value.replace(target,typ)
        if namespace:inverse=inverse.replace(leafabi,oldabi,1)
        require(value.count(target)==count and inverse==raw,"different exact original receiver/ABI namespace inverse")
        public_ascii(value);linked[dest]=value
    require(set(linked)==LEAF_NEW and not set(linked)&set(generated),"different exact added generated method/ABI roster")
    generated.update(linked)
    return {"complete_record_normalization":{k.decode():v.decode() for k,v in mapping.items()},
        "full_named_record_source_equal_after_rename":True,"exact_receiver_and_abi_namespace_inverse":True,
        "copied_rehashed_non_ascii_refused":True,"prior_public_sources":{name:pin(files[name]) for name in LEAF_PINS}}
OLD_META=b"add(6);require_live(&receiver);let q=receiver.deref_place().load();\n        q.f_2_g_ptype==4&&read16(&q.f_0_g_data,12)&0x40!=0"
NEW_META=b"add(6);require_live(&receiver);crate::node_leaf_revisions_root::s_1_g_leafEntryRevisions::<LeafRevisionCuts>(receiver)"
NEW_CUTS=b"""struct LeafRevisionCuts;
impl crate::leaf_revisions_cut_abi::RootCuts for LeafRevisionCuts{
    fn cut_4(receiver:Ptr<Node>)->u16{
        add(10);require_live(&receiver);crate::node_rawflags_root::s_1_g_rawFlags::<RawFlagsCuts>(receiver)
    }
}
struct RawFlagsCuts;
impl crate::rawflags_cut_abi::RootCuts for RawFlagsCuts{
    fn cut_4(data:Slice<u8>,offset:i64)->u16{
        add(11);require_data(&data);assert_eq!(offset,12);crate::node_get16_root::s_1_g_getUint16At(data,offset)
    }
}
"""
OLD_GUARD=b"assert_eq!((v[6],v[7]),if i==0{(1,1)}else{(0,0)});"
NEW_GUARD=OLD_GUARD+b"assert_eq!((v[10],v[11]),if i==0{(1,1)}else{(0,0)});"
def compose(generated):
    old=generated["lower_adapter.rs"]
    require(old.count(OLD_META)==1 and NEW_META not in old and NEW_CUTS not in old and
        b"fn cut_13(receiver:Ptr<Node>)->bool{\n        "+OLD_META+b"\n    }" in old and
        old.count(b"struct MetaCuts;")==1 and old.count(b"Cell<[usize;10]>")==1 and old.count(b"[0;10]")==2 and
        old.count(OLD_GUARD)==1 and NEW_GUARD not in old and b"assert_eq!(v[2],3*v[3]);" in old,
        "different exact retained hand metadata cut and counter geometry")
    new=old.replace(OLD_META,NEW_META,1).replace(b"struct MetaCuts;",NEW_CUTS+b"struct MetaCuts;",1).replace(b"Cell<[usize;10]>",b"Cell<[usize;12]>",1).replace(b"[0;10]",b"[0;12]").replace(OLD_GUARD,NEW_GUARD,1)
    def inverse(candidate):
        require(candidate.count(NEW_META)==1 and candidate.count(NEW_CUTS)==1 and candidate.count(NEW_GUARD)==1 and 
            candidate.count(b"Cell<[usize;12]>")==1 and candidate.count(b"[0;12]")==2 and
            candidate.replace(NEW_META,OLD_META,1).replace(NEW_CUTS+b"struct MetaCuts;",b"struct MetaCuts;",1).replace(b"Cell<[usize;12]>",b"Cell<[usize;10]>",1).replace(b"[0;12]",b"[0;10]").replace(NEW_GUARD,OLD_GUARD,1)==old,
            "different exact generated metadata cut and additive counter inverse")
    inverse(new)
    fake=new.replace(b"add(4);require_live",b"add(5);require_live",1)
    require(fake!=new,"different copied unrelated adapter control")
    try:inverse(fake)
    except ProbeError:pass
    else:raise ProbeError("copied unrelated lower adapter change accepted")
    generated["lower_adapter.rs"]=new
    return old,{"prior_adapter":pin(old),"linked_adapter":pin(new),"adapter_inverse_exact":True,
        "copied_unrelated_change_refused":True,"all_prior_alias_counter_controls_retained":True,"other_hand_read16_sites_unchanged":True}
def linked_sources(private,generated,manifest,old_adapter):
    src=private/"rust-live/src";prior=manifest["linked_source_pins"]
    require({p.name for p in src.iterdir()}==set(prior)|LEAF_NEW and len(prior)==20,"different exact twenty-four linked source roster")
    for name,want in prior.items():
        raw=physical(src/name)
        if name=="lower_adapter.rs":
            require(raw==generated[name] and tuple(want)==pin(old_adapter),"different exact linked composed adapter bytes")
        elif name=="main.rs":
            for module in sorted(LEAF_NEW):
                declaration=("mod "+Path(module).stem+";\n").encode()
                require(raw.count(declaration)==1,"different exact added module declaration")
                raw=raw.replace(declaration,b"",1)
            require(pin(raw)==tuple(want),"different exact prior main module inverse")
        else:require(pin(raw)==tuple(want),"changed exact previously linked public source")
    for name in LEAF_NEW:require(physical(src/name)==generated[name],"different exact newly linked public source")
    return {p.name:pin(physical(p)) for p in sorted(src.iterdir())}
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","fifth-repo","lower-repo","prior","get16","count-repo","minlz","writer","count-runtime","leaf-runtime","native-diagnostic","work"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,a.fifth_repo,a.lower_repo,a.prior,a.get16,a.count_repo,a.minlz,a.writer,a.count_runtime,a.leaf_runtime,a.native_diagnostic):
        require(path.is_absolute() and path.resolve(strict=True)==path,"different exact physical composition input")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different exclusive whole query work")
    os.umask(0o077);work.mkdir(mode=0o700);private=work/"private";private.mkdir(mode=0o700);proof=work/"proof";proof.mkdir(mode=0o700);private_proof=private/"proof";private_proof.mkdir(mode=0o700)
    require(all(stat.S_IMODE(path.lstat().st_mode)==0o700 for path in (work,private,proof,private_proof)) and
        all(stat.S_IMODE(path.lstat().st_mode)&0o077==0 for path in (a.writer,a.count_runtime,a.leaf_runtime,a.native_diagnostic)),"different owner-only private composition input/work")
    outcome={"status":"failed","new_native_executed":False,"historical_compiler_native_writer_replayed":False,"rust_modes_executed":[],
        "general_application_authority":False,"raw_private_observations_or_fingerprints_exported":False}
    stage="helper-and-prior-source-custody";cleanup=None
    try:
        generated,manifest,expected_lock,build,old,cleanup,ns,helper=load_prior(a.count_repo,a.prior,a.get16,a.fifth_repo,a.lower_repo,a.original,a.minlz,a.count_runtime)
        stage="new-public-source-custody";leaf=retained_leaf(ns,a.leaf_runtime,generated)
        old_adapter,adapter=compose(generated)
        require(len(generated)==16,"different exact generated/runtime source roster")
        expected=ns["original_native"](a.native_diagnostic)
        stage="readonly-db";db=private/"db";old.restore_db(a.writer,db,private_proof)
        stage="rust-composition";results=build(a.repo,a.original,a.minlz,private,db,private_proof,generated,expected)
        stage="final-custody";linked=linked_sources(private,generated,manifest,old_adapter)
        require(set(results)=={"debug","release"} and all(results[m]["source_prerequisites"]==24 and results[m]["minlz_prerequisites"]==50 for m in results),
            "different actual linked whole query dependency count")
        for mode in ("debug","release"):
            require(physical(private_proof/("rust-"+mode+"-lower-search.stderr"))==expected and physical(private_proof/("rust-"+mode+"-lower-search.stdout"))==b"",
                "different actual private retained native whole query parity")
        old.check_db(db)
        for root,commit,tree in ((a.original,ORIGINAL,ORIGINAL_TREE),(a.count_repo,COUNT_DURABLE,COUNT_DURABLE_TREE),(a.fifth_repo,ns["FIFTH_COMMIT"],ns["FIFTH_TREE"]),
            (a.lower_repo,ns["LOWER"],ns["LOWER_TREE"]),(a.prior,ns["DURABLE"],ns["DURABLE_TREE"]),(a.get16,ns["GET16_DURABLE"],ns["GET16_DURABLE_TREE"]),(a.minlz,ns["MINLZ"],ns["MINLZ_TREE"])):source_pin(root,commit,tree)
        require(pin(physical(a.writer))==old.WRITER and pin(physical(a.count_runtime))==COUNT_ARC and pin(physical(a.leaf_runtime))==LEAF_ARC and
            pin(physical(a.native_diagnostic))==ns["NATIVE"],"changed exact retained archive")
        lock=physical(private_proof/"fresh-Cargo.lock");require(lock==expected_lock==physical(private/"rust-live/Cargo.lock"),"different actual prior fresh Cargo lock")
        dep=json.loads(physical(private_proof/"rust-source-dependency-custody.json"));require(tuple(dep["lock"])==pin(lock)==LOCK_PIN,"different actual exact build lock custody")
        # Only changed public generated source/adapter and the exact
        # public lock, never raw fixture, transcript, binary or fingerprint.
        for name in LEAF_NEW|{"lower_adapter.rs"}:write(proof/name,generated[name])
        write(proof/"Cargo.lock",lock)
        jsonfile(proof/"composition-source-custody.json",{"helper_public_source_receipts":helper,"adapter":adapter,"leaf":leaf,
            "fresh_cargo_lock":pin(lock),"linked_public_source_pins":linked,"new_public_sources":{name:pin(generated[name]) for name in sorted(LEAF_NEW|{"lower_adapter.rs"})},
            "retained_count_public_manifest":COUNT_MANIFEST,"prior_native_comparison_performed_privately":True})
        outcome.update({"status":"PASS","rust_modes_executed":["debug","release"],"native_rows":14,"native_reference_prior_mismatch_count":2,"all_rows_match_retained_native_oracle":True,
            "generated_methods":METHODS,"explicit_hand_cuts":HAND_CUTS,"same_live_complete_Node":True,"error_read_unentered":True,
            "generated_leaf_revisions_calls_per_mode":1,"generated_rawflags_calls_per_mode":1,"generated_leaf_rawflags_get16_calls_per_mode":1,
            "Count_calls_per_mode":28,"existing_alias_and_counter_assertions_retained":True,"other_hand_read16_sites_unchanged":True,
            "hand_storage_and_selected_final_block_remain":True,"hand_initialization_read16_unchanged":True,"linked_sources_per_mode":24,"linked_minlz_sources_per_mode":50,
            "fresh_cargo_lock_matches_prior":True,"copied_rehashed_non_ascii_refused":True})
    except Exception:
        outcome["failure_stage"]=stage;outcome["failure_type"]="qualification_failure"
        raise ProbeError("actual private generated leaf whole query qualification failed at "+stage) from None
    finally:
        if cleanup is None:
            require(set(private.iterdir())=={private_proof} and not any(private_proof.iterdir()),"unexpected private preflight content")
            private_proof.rmdir();private.rmdir()
        else:cleanup(private)
        outcome["private_work_removed"]=True
        jsonfile(proof/"RESULT.json",outcome);print("RG_ORIGINAL_LOWER_GENERATED_LEAF_REVISIONS "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
