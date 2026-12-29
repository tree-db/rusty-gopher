#!/usr/bin/env python3
"""Replace the final reached pure sharedPrefixLen hand cut with actual ordinary generated Rust.
The original historical native14 oracle and frozen writer fixture are reused
privately; only generated Rust debug/release are newly executed.
"""
import argparse,ast,hashlib,io,json,os,re,shutil,stat,subprocess,types,zipfile
from pathlib import Path,PurePosixPath
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
LOCK_PIN=(7158,"f2f6e094121c56f367500824b035afee295d2299b44a4297beac4f5c99e6c09a")
OLD_DRIVER="scripts/verify/qualify-original-node-lower-generated-block-generic.py"
OLD_DRIVER_BLOB="0bed47f50ac4ca28d6c373d3be5ef0d052924aa6"
OLD_DIR="evidence/treedb-original-lower-generated-block-generic-2026-12-29/"
OLD_RESULT=(1751,"10810051c0cbf635558e9b9782882bfb1feeaea533002572b713c9d606b892bf")
OLD_CUSTODY=(9043,"8403457650d11197bd8ee12352cd45526db6af60eb04e7baba5a6db5c60ee6b3")
OLD_ADAPTER=(23664,"b02abb6629c961fc1e607f6833ebbe6dbbf31cb39eae572ce70ff2afcbac9a8e")
SOURCE_DIR="evidence/treedb-original-shared-prefix-ordinary-emitted-2026-12-29/"
PROVENANCE_PIN=(5098,"36b1132cf254e9eb8afc0fea1c82574455ea2c64a4f4650ab3ab3eacb4b8f771")
COUNTERPART_PIN=(7165,"594df13b6418d396b76ac58eed29b99abfa28d55bfc68f7608a26ef9bc9d4a94")
TYPE_PIN=(82,"d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1")
MANIFEST_PIN=(344,"23d644af7a8b0d3fbd0e1ccf25ebf107df3327f508e835864ee2b37fbd54d663")
IR_SUMMARY_PIN=(310,"90b01b057e58b4e57ea55f3b95631ecb0ef09548769b10045965d694762ddc66")
ROOT_PIN=(6177,"48622f8c64fd160a269246100d5fa0477a5c467ed103bf237369208eaa9710a9")
ROOT_RELOCATED_PIN=(6201,"34f85cbeaae84aa8d95154ce7a154229944bec8c824d271e75bb35d1a2ca31b2")
WRAPPER_PIN=(988,"b74d8b0ca445b210c37375d5c5516677b1d1f70b64938d48fd913974ba5d3bc3")
PREFIX_NEW={"shared_prefix_root.rs","shared_prefix_types.rs"}
OLD_TOTALS=[14,186,14,12,73,3,0,7,0,0,3,88,5,0]
OLD_TOTAL_NAMES=("BlockWithMeta","get16","compare","be64","compose","fallback","live_error","compose_be16","compose_be32","compose_be64",
    "generated_BlockGeneric","generic_get16","generic_sharedPrefixLen_hand_cut","generic_live_error")
NEW_TOTAL_NAMES=OLD_TOTAL_NAMES[:12]+("generated_sharedPrefixLen","generic_live_error")
ADAPTER_OLD="        // Explicit bounded hand sharedPrefixLen, not a generated original.\n        let n=a.len().min(b.len());for i in 0..n{if a.get(i)!=b.get(i){return i;}}n\n"
ADAPTER_NEW="        // Actual generated original sharedPrefixLen; the separately computed\n        // expected prefix is an assertion, never the returned value.\n        let old_a=(a.is_nil(),a.len(),a.cap(),a.to_vec());\n        let old_b=(b.is_nil(),b.len(),b.cap(),b.to_vec());\n        let want=old_a.3.iter().zip(old_b.3.iter()).take_while(|(x,y)|x==y).count() as i64;\n        let got=crate::shared_prefix_root::s_2_g_sharedPrefixLen(a.clone(),b.clone());\n        assert_eq!(got,want);\n        assert_eq!((a.is_nil(),a.len(),a.cap(),a.to_vec()),old_a);\n        assert_eq!((b.is_nil(),b.len(),b.cap(),b.to_vec()),old_b);\n        require_live_data_view(&a);require_live_query_view(&b);\n        got\n"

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
def exact_prelocked_build(build,fifth,expected_lock):
    # Reuse only the exact authenticated prior shared build function.
    # The sole source change stages the immutable actual prior lock
    # before the first registry/vendor action; all checks remain.
    raw=tracked(fifth,"scripts/verify/owned-observer-component-custody.py","39a9eb0f809cf06d3275fd9841fd7a9e649e5080")
    rows=[r for r in ast.parse(raw).body if isinstance(r,ast.FunctionDef) and r.name=="prepare_rust_build"]
    require(len(rows)==1 and not rows[0].decorator_list,"different exact prior cargo preparation")
    old=ast.get_source_segment(raw.decode(),rows[0])
    before='run(proof,"fresh-lock",[cargo,"generate-lockfile"],crate,acquire_env,timeout=300)'
    after='write(crate/"Cargo.lock",retained_exact_lock)'
    require(old.count(before)==1 and after not in old and old.index(before)<old.index('run(proof,"fresh-vendor"'),"different exact pre-vendor lock seam")
    text=old.replace(before,after,1);require(text.replace(after,before,1)==old,"different exact prepare lock inverse")
    module=build.__globals__["shared"];ns=dict(vars(module));ns["retained_exact_lock"]=expected_lock
    tree=ast.parse(text);require(len(tree.body)==1 and isinstance(tree.body[0],ast.FunctionDef),"different exact lock-adapted source")
    exec(compile(tree,"<authenticated Cargo prepare with exact retained lock>","exec"),ns)
    prepare=ns["prepare_rust_build"]
    def checked(*args,**kwargs):
        row=prepare(*args,**kwargs)
        require(isinstance(row,tuple) and row[-1]==expected_lock and pin(row[-1])==LOCK_PIN,"different exact retained lock")
        return row
    module.prepare_rust_build=checked
    return {"prior_prepare":pin(old.encode()),"retained_lock_prepare":pin(text.encode()),"exact_pre_vendor_lock_inverse":True}
def cleanup_owned(private,cleanup):
    # This exclusively created private directory is never an input.
    # Attempt cleanup independently of all prior qualification failures.
    require(private.is_absolute() and private.resolve(strict=True)==private and private.name=="private" and
        private.lstat().st_uid==os.getuid() and stat.S_IMODE(private.lstat().st_mode)==0o700 and stat.S_ISDIR(private.lstat().st_mode),
        "different exact owner-only private cleanup root")
    try:
        if cleanup is not None:cleanup(private)
    finally:
        if private.exists():
            require(private.resolve(strict=True)==private and private.lstat().st_uid==os.getuid() and
                stat.S_ISDIR(private.lstat().st_mode),"different physical owned cleanup fallback")
            # Even if the separately authenticated helper raised, independently
            # attempt only our fresh private directory; a prior error is preserved.
            for root,dirs,files in os.walk(private,topdown=True,followlinks=False):
                directory=Path(root)
                require(directory.is_relative_to(private) and not directory.is_symlink() and directory.lstat().st_uid==os.getuid(),
                    "different exact owned private cleanup directory")
                directory.chmod(0o700)
            shutil.rmtree(private)
    require(not private.exists(),"private work not removed")
def load_prior(repo,prior,get16,count,runtime,fifth,lower,original,minlz):
    raw=tracked(repo,OLD_DRIVER,OLD_DRIVER_BLOB)
    ns=dict(globals())
    prior_old_result=tracked(repo,OLD_DIR+"RESULT.json")
    prior_old_custody=tracked(repo,OLD_DIR+"composition-source-custody.json")
    retained_adapter=public_ascii(tracked(repo,OLD_DIR+"lower_adapter.rs"))
    require(pin(prior_old_result)==OLD_RESULT and pin(prior_old_custody)==OLD_CUSTODY and pin(retained_adapter)==OLD_ADAPTER,
        "different exact retained actual real14 public source and receipt")
    result=json.loads(prior_old_result);custody=json.loads(prior_old_custody)
    require(result["status"]=="PASS" and result["native_reference_rows"]==14 and result["new_native_executed"] is False and
        result["all_private_rows_match_retained_native_oracle"] is True and result["independent_raw_sorted_key_oracle_and_per_row_generated_cut_ledger"] is True and
        result["generated_cut_totals_each_mode"]==dict(zip(OLD_TOTAL_NAMES,OLD_TOTALS)) and result["linked_sources_each_mode"]==36 and
        result["linked_minlz_sources_each_mode"]==50 and result["handwritten_BlockGeneric_remains"] is False and
        result["sharedPrefixLen_handwritten_bounded_cut_remains"] is True and result["private_work_removed"] is True and
        result["private_raw_observations_or_fingerprints_exported"] is False and result["historical_compiler_native_writer_replayed"] is False and
        result["prior_public_archives_downloaded"]==0 and custody["direct_prior_34_linked_source_reconstruction"] is True and
        tuple(custody["actual_linked_adapter"])==OLD_ADAPTER and len(custody["linked_public_source_pins"])==36,
        "different exact actual prior real14 fallback parity scope")
    selected_defs(raw,ns,["direct_prior_sources","assets","one_next_adapter","public_ascii"],["DIRECT_INPUTS","REAL14_DURABLE_DIR","REAL14_MANIFEST_PIN","REAL14_RESULT_PIN","REAL14_CUSTODY_PIN","GENERIC_DIR","BLOCK_DIR","GENERIC_RESULT","GENERIC_PINS","GENERIC_COMPILER","GENERIC_COMPILER_TREE","GENERIC_BINARY","GENERIC_ROOT","GENERIC_GET16","GENERIC_PREFIX","GENERIC_ERROR","OLD_ADAPTER","ADAPTER_CHANGES","GENERIC_NEW"])
    generated,old34,lock=ns["direct_prior_sources"](repo,prior,get16,count,runtime)
    generic=ns["assets"](repo,generated)
    require(len(old34)==34 and len(generated)==28 and ns["one_next_adapter"](generated["lower_adapter.rs"])==retained_adapter,
        "different exact reconstructed generated fallback source and adapter")
    generated["lower_adapter.rs"]=retained_adapter
    pins=custody["linked_public_source_pins"]
    require(all(pin(v)==tuple(pins[k]) for k,v in generated.items()) and set(old34)|ns["GENERIC_NEW"]==set(pins),
        "different exact direct previous real14 source roster/pins")
    # Only adapt the authenticated existing helper's allowed new source-count
    # argument. Its own exact 16->38 ordinary build definition inverse remains.
    rows=[r for r in ast.parse(raw).body if isinstance(r,ast.FunctionDef) and r.name=="direct_build_source_helper"]
    require(len(rows)==1 and not rows[0].decorator_list,"different prior exact direct build helper")
    old=ast.get_source_segment(raw.decode(),rows[0]);before="expected_linked in (36,37)";after="expected_linked in (38,)"
    require(old.count(before)==1 and after not in old,"different prior exact source count domain")
    cooked=old.replace(before,after,1);require(cooked.replace(after,before,1)==old,"different exact prior helper domain inverse")
    tree=ast.parse(cooked);require(len(tree.body)==1 and isinstance(tree.body[0],ast.FunctionDef),"different adapted helper definition")
    exec(compile(tree,"<authenticated direct helper new exact 38-source domain>","exec"),ns)
    build,old_native,cleanup,build_ns,helper=ns["direct_build_source_helper"](count,fifth,lower,prior,get16,original,minlz,expected_linked=38)
    return generated,pins,lock,build,old_native,cleanup,build_ns,{"prior_generic_source_custody":generic,"actual_historical_result":OLD_RESULT,
        "actual_historical_custody":OLD_CUSTODY,"exact_prior_adapter_and_36_linked_pins":True,
        "exact_direct_helper_domain_inverse":True,"authenticated_build_helper_sources":helper}

def public_ascii(raw):
    require(raw.endswith(b"\n") and all(x==10 or 32<=x<=126 for x in raw),"different exact public ASCII/LF source")
    return raw

def generated_prefix_assets(repo,original,generated):
    provenance=tracked(repo,SOURCE_DIR+"PROVENANCE.json")
    require(pin(provenance)==PROVENANCE_PIN,"different exact local extraction provenance")
    info=json.loads(provenance);emission=info["actual_source_extraction"]
    require(info["schema"]=="rg-original-shared-prefix-ordinary-source-extraction/v1" and
        emission["compiler_commit"]=="35fb0441809f1d769c5dd72b43832343517c67e3" and emission["compiler_tree"]=="ee9eacddcef04021317f2a39cc61894fcce549af" and
        emission["compiler_binary_sha256"]=="12acd850824dd2f20ee7c2c26c7933238e0b8e50b96b2d84f5ca422570a4cb4e" and
        emission["go_version"]=="go1.26.3" and emission["host"]=={"GOHOSTOS":"darwin","GOHOSTARCH":"arm64"} and
        emission["target"]=={"GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0"} and emission["actual_target_translation_status"]==0 and
        emission["native_executed"] is False and emission["rust_executed"] is False and emission["historical_workload_replayed"] is False,
        "different exact source-only cross-target extraction scope")
    source_pin(original,ORIGINAL,ORIGINAL_TREE)
    whole=tracked(original,"internal/node/builder.go","80eb7b7cd620478ff2deb74c4a13fe90e09db655")
    require(sha(whole)=="305c92b87be83af6f5d210281294fe69ec905cbe9ece1c86dc840c788b3d0c7d","different exact original builder source")
    body=whole[61573:61910]
    require(pin(body)==(337,"10eb87a92963c6aa365d7faf653e2ca1155a1f9c36efef51b16894a5b2a74604"),"different exact original sharedPrefixLen declaration")
    fixture=info["fixture"]
    command=fixture["source_prefix_utf8"].encode("ascii")+body+fixture["source_suffix_utf8"].encode("ascii")
    require(pin(command)==(451,"e83c589d0d0ff3b5ae3d5bbc0c5f3fac14ca6fcfdfc1c11c852a24930c7fd5fd") and
        pin(fixture["go_mod_utf8"].encode("ascii"))==(61,"59c905a640c745603d70a4df0732adaa47b3f5111ae568a6d7a338eb1ccf1eca"),
        "different exact original ordinary source fixture")
    def checked(name,want):
        raw=public_ascii(tracked(repo,SOURCE_DIR+name));require(pin(raw)==want,"different exact actual ordinary public asset")
        return raw
    counterpart=checked("counterpart.rs",COUNTERPART_PIN);typ=checked("go_memory_types.rs",TYPE_PIN)
    manifest=json.loads(checked("go2rust-manifest.json",MANIFEST_PIN));summary=json.loads(checked("go2rust-typed-ir.json",IR_SUMMARY_PIN))
    require(manifest=={"schema":"go2rust-manifest/v1","backend":"typed-ir","files":[{"go":"main.go","rust":"src/go/main.rs",
        "package":"example.invalid/original-shared-prefix-len","role":"production","sha256":sha(command)}],"not_selected":[]} and
        summary=={"schema":"go2rust-typed-ir/v1","backend":"typed-ir","packages":1,"files":1,"functions":2,"blocks":19,"operations":69,
        "declared_functions":2,"concrete_instances":2,"closure_bodies":0,"package_initializers":0,"original_test_roots":0,"legacy_fallback":False},
        "different exact ordinary emission manifest and summary")
    marker=b"pub fn s_2_g_sharedPrefixLen("
    require(counterpart.count(marker)==1 and counterpart.index(marker)==988 and pin(counterpart[:988])==WRAPPER_PIN,
        "different exact actual ordinary root boundary")
    root=counterpart[988:]
    require(pin(root)==ROOT_PIN and counterpart[:988]+root==counterpart and root.count(b"pub fn ")==1 and
        root.startswith(b"pub fn s_2_g_sharedPrefixLen(mut v_3_g_a: crate::go_memory::Slice<u8>, mut v_4_g_b: crate::go_memory::Slice<u8>) -> i64 {\n") and
        set(re.findall(rb"crate::([A-Za-z_0-9]+)::",root))=={b"go_memory",b"go_callable",b"go_memory_types"},
        "different exact original ordinary root ABI or module seam")
    require(typ==b"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct Record_11 {\n}\n" and
        pin(generated["go_memory.rs"])==(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523") and
        pin(generated["go_callable.rs"])==(4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"),
        "different exact empty stock record or shared runtime ABI")
    old=b"crate::go_memory_types::Record_11";new=b"crate::shared_prefix_types::Record_11"
    def relocated(raw):
        require(raw.count(old)==6 and new not in raw,"different exact six-token stock record namespace")
        cooked=raw.replace(old,new)
        require(cooked.count(new)==6 and old not in cooked and cooked.replace(new,old)==raw,
            "different exact stock type namespace inverse")
        return cooked
    cooked=relocated(root)
    require(pin(cooked)==ROOT_RELOCATED_PIN,"different exact linked ordinary source pin")
    copied=root.replace(old,old+b" "+old,1)
    try:relocated(copied)
    except ProbeError as error:require(str(error)=="different exact six-token stock record namespace","unexpected copied namespace refusal")
    else:raise ProbeError("copied additional stock type token accepted")
    require(not (PREFIX_NEW&set(generated)),"different exact distinct new ordinary source modules")
    generated.update({"shared_prefix_root.rs":cooked,"shared_prefix_types.rs":typ})
    return {"actual_source_only_provenance":PROVENANCE_PIN,"actual_full_source_counterpart":COUNTERPART_PIN,
        "exact_root_boundary_and_inverse":True,"exact_root":ROOT_PIN,"exact_six_token_namespace_inverse":True,
        "copied_extra_namespace_token_refused":True,"actual_linked_root":pin(cooked),"actual_separate_empty_stock_type":pin(typ),
        "memory_runtime_and_callable_exact_existing_bytes":True,"other_ordinary_command_modules_not_linked":True}

def one_prefix_adapter(raw):
    require(pin(raw)==OLD_ADAPTER,"different exact prior actual generated fallback adapter")
    old=public_ascii(raw).decode("ascii")
    require(old.count(ADAPTER_OLD)==1 and ADAPTER_NEW not in old,"different exact hand sharedPrefixLen substitution extent")
    new=old.replace(ADAPTER_OLD,ADAPTER_NEW,1)
    require(new.count(ADAPTER_NEW)==1 and new.replace(ADAPTER_NEW,ADAPTER_OLD,1)==old and
        new.count("crate::shared_prefix_root::s_2_g_sharedPrefixLen(")==1 and
        "Explicit bounded hand sharedPrefixLen" not in new,"different exact prior adapter inverse")
    return public_ascii(new.encode("ascii"))

def next_linked_sources(private,generated,pins,old_adapter):
    src=private/"rust-live/src"
    require(set(pins).isdisjoint(PREFIX_NEW) and {p.name for p in src.iterdir()}==set(pins)|PREFIX_NEW and len(pins)==36,
        "different exact thirty-eight linked source roster")
    for name,want in pins.items():
        raw=physical(src/name)
        if name=="lower_adapter.rs":
            require(raw==generated[name] and tuple(want)==pin(old_adapter),"different exact linked generated shared-prefix adapter")
        elif name=="main.rs":
            for module in sorted(PREFIX_NEW):
                declaration=("mod "+Path(module).stem+";\n").encode()
                require(raw.count(declaration)==1,"different exact new shared-prefix linked module")
                raw=raw.replace(declaration,b"",1)
            require(pin(raw)==tuple(want),"different prior real14 main inverse")
        else:require(pin(raw)==tuple(want),"changed previously linked real14 public source")
    for name in PREFIX_NEW:require(physical(src/name)==generated[name],"different exact new shared-prefix public source")
    return {p.name:pin(physical(p)) for p in sorted(src.iterdir())}

def observe_generated_prefix(build,private,proof):
    rows={}
    def run(proof_,tag,argv,cwd,env,timeout=300,expect=None):
        if tag not in ("rust-debug-lower-search","rust-release-lower-search"):
            return private_run(proof_,tag,argv,cwd,env,timeout,expect)
        require(proof_==proof and cwd==private/"rust-live" and expect and len(expect)==2,
            "different private whole-query invocation")
        tmp=Path(env["TMPDIR"])
        require(tmp==private/"rust-tmp" and tmp.resolve(strict=True)==tmp and tmp.lstat().st_uid==os.getuid() and stat.S_ISDIR(tmp.lstat().st_mode) and
            not (stat.S_IMODE(tmp.lstat().st_mode)&0o077),"different exact owner-only Rust ledger directory")
        ledger=tmp/"block-meta-counters.txt";require(not ledger.exists() and not ledger.is_symlink(),"unexpected prior ledger")
        result=private_run(proof_,tag,argv,cwd,env,timeout,expect)
        raw=physical(ledger)
        require(ledger.lstat().st_uid==os.getuid() and stat.S_IMODE(ledger.lstat().st_mode)==0o600 and len(raw)<=256 and
            re.fullmatch(rb"\[[0-9]+(?:, [0-9]+){13}\]\n",raw) is not None,"different exact compact owner-only generated fallback ledger")
        got=json.loads(raw)
        require(len(got)==14 and all(type(x) is int and 0<=x<=100000 for x in got) and got==OLD_TOTALS,
            "different exact retained real14 or generated shared-prefix invocation/error aggregate")
        mode=tag.split("-")[1];require(mode not in rows,"duplicate whole-query mode");rows[mode]=got
        ledger.unlink();require(not ledger.exists(),"private aggregate ledger unremoved")
        return result
    build.__globals__["run"]=run
    return rows

def main():
    p=argparse.ArgumentParser(description=__doc__)
    names=("repo","original","fifth-repo","lower-repo","prior","get16","count-repo","minlz","runtime","writer","native-diagnostic","work")
    for name in names:p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for name in names[:-1]:
        path=getattr(a,name.replace("-","_"))
        require(path.is_absolute() and path.resolve(strict=True)==path,"different physical whole-query input")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different exclusive whole-query work")
    os.umask(0o077);work.mkdir(mode=0o700);private=work/"private";private.mkdir(mode=0o700);proof=work/"proof";proof.mkdir(mode=0o700);private_proof=private/"proof";private_proof.mkdir(mode=0o700)
    require(all(stat.S_IMODE(path.lstat().st_mode)==0o700 and path.lstat().st_uid==os.getuid() for path in (work,private,proof,private_proof)) and
        all(stat.S_IMODE(path.lstat().st_mode)==0o600 and path.lstat().st_uid==os.getuid() for path in (a.writer,a.native_diagnostic)),
        "different owner-only private composition input/work")
    outcome={"status":"failed","new_native_executed":False,"historical_compiler_native_writer_replayed":False,"prior_synthetic_rows_replayed":0,
        "rust_modes_executed":[],"general_application_authority":False,"private_raw_observations_or_fingerprints_exported":False}
    stage="direct-public-prior-real14-and-helper-custody";cleanup=None;failure=None;publication={}
    try:
        generated,pins,expected_lock,build,old,cleanup,ns,prior=load_prior(a.repo,a.prior,a.get16,a.count_repo,a.runtime,a.fifth_repo,a.lower_repo,a.original,a.minlz)
        require(len(generated)==28 and len(pins)==36,"different exact direct prior real14 source roster")
        old_adapter=generated["lower_adapter.rs"]
        stage="actual-ordinary-shared-prefix-source-and-ABI-custody"
        prefix=generated_prefix_assets(a.repo,a.original,generated)
        generated["lower_adapter.rs"]=one_prefix_adapter(old_adapter)
        require(len(generated)==30,"different exact new generated/runtime source roster")
        lock_receipt=exact_prelocked_build(build,a.fifth_repo,expected_lock)
        expected=ns["original_native"](a.native_diagnostic)
        stage="readonly-original-fixture";db=private/"db";old.restore_db(a.writer,db,private_proof)
        stage="real14-rust-debug-release";ledgers=observe_generated_prefix(build,private,private_proof)
        results=build(a.repo,a.original,a.minlz,private,db,private_proof,generated,expected)
        stage="final-source-and-fixture-custody";linked=next_linked_sources(private,generated,pins,old_adapter)
        require(set(results)=={"debug","release"} and set(ledgers)==set(results) and ledgers["debug"]==ledgers["release"]==OLD_TOTALS and
            all(results[m]["source_prerequisites"]==38 and results[m]["minlz_prerequisites"]==50 for m in results),
            "different exact real14 linked source or generated shared-prefix parity")
        for mode in ("debug","release"):
            require(physical(private_proof/("rust-"+mode+"-lower-search.stderr"))==expected and physical(private_proof/("rust-"+mode+"-lower-search.stdout"))==b"",
                "different actual private retained native whole query parity")
        old.check_db(db)
        for root,commit,tree in ((a.original,ORIGINAL,ORIGINAL_TREE),(a.count_repo,"de1d8cb55c1f69203715112651b74086de0c0665","729e50aa98975c7d4a3636194c6e4a72aeca1575"),
            (a.fifth_repo,ns["FIFTH_COMMIT"],ns["FIFTH_TREE"]),(a.lower_repo,ns["LOWER"],ns["LOWER_TREE"]),
            (a.prior,ns["DURABLE"],ns["DURABLE_TREE"]),(a.get16,ns["GET16_DURABLE"],ns["GET16_DURABLE_TREE"]),(a.minlz,ns["MINLZ"],ns["MINLZ_TREE"]),
            (a.runtime,"51f957d4f9f9985808e77c7fa9de7800c532632e","9cd6e8f800d94c1d50ffb70ab81353b59c636905")):source_pin(root,commit,tree)
        require(pin(physical(a.writer))==old.WRITER and pin(physical(a.native_diagnostic))==ns["NATIVE"],"changed exact retained private archive")
        lock=physical(private_proof/"fresh-Cargo.lock");require(lock==expected_lock==physical(private/"rust-live/Cargo.lock"),"different actual retained Cargo lock")
        dep=json.loads(physical(private_proof/"rust-source-dependency-custody.json"));require(tuple(dep["lock"])==pin(lock)==LOCK_PIN,"different actual retained build lock custody")
        totals=dict(zip(NEW_TOTAL_NAMES,ledgers["debug"]))
        publication={name:generated[name] for name in PREFIX_NEW|{"lower_adapter.rs"}}
        publication["Cargo.lock"]=lock
        receipt={"prior_actual_public_real14":prior,"prior_adapter":pin(old_adapter),"actual_linked_adapter":pin(generated["lower_adapter.rs"]),
            "exact_adapter_inverse":True,"direct_prior_36_linked_source_reconstruction":True,"prior_public_archives_downloaded":0,
            "shared_prefix":prefix,"pre_vendor_lock":lock_receipt,"linked_public_source_pins":linked,
            "new_public_sources":{k:pin(v) for k,v in sorted(publication.items())}}
        publication["composition-source-custody.json"]=(json.dumps(receipt,sort_keys=True,indent=2)+"\n").encode()
        outcome.update({"status":"PASS","rust_modes_executed":["debug","release"],"native_reference_rows":14,
            "historical_native_reference_prior_guess_mismatches":2,"historical_native_reference_decoded_mismatches":0,
            "all_private_rows_match_retained_native_oracle":True,"independent_raw_sorted_key_oracle_and_per_row_generated_cut_ledger":True,
            "same_live_complete_Node":True,"existing_alias_and_counter_assertions_retained":True,
            "all_five_actual_generated_sharedPrefixLen_calls_match_independent_per_call_byte_oracle_and_descriptor_snapshots":True,
            "generated_cut_totals_each_mode":totals,"prior_real14_aggregate_cut_ledger_unchanged":True,
            "actual_generated_BlockGeneric_answers":True,"handwritten_BlockGeneric_remains":False,"sharedPrefixLen_handwritten_bounded_cut_remains":False,
            "hand_storage_and_initialization_remain":True,"outer_error_nilness_only_and_unentered":True,"generic_error_boundary_in_prior_synthetic19_only":True,
            "inlined_Equal_runtime_count_claimed":False,"linked_sources_each_mode":38,"linked_minlz_sources_each_mode":50,
            "authenticated_exact_Cargo_lock_staged_before_vendoring":True,"prior_public_archives_downloaded":0,
            "private_historical_inputs_reused_not_regenerated":True,"prior_ordinary_69_native_rows_replayed":0,
            "new_ordinary_compiler_source_extraction_replayed":False})
    except Exception as exc:
        failure=exc;outcome["failure_stage"]=stage;outcome["failure_type"]=type(exc).__name__
    finally:
        try:cleanup_owned(private,cleanup)
        except Exception as exc:
            if failure is None:failure=exc;outcome["failure_stage"]="cleanup"
            outcome["cleanup_failure_type"]=type(exc).__name__
        outcome["private_work_removed"]=not private.exists()
        if failure is None and outcome["private_work_removed"]:
            for name,raw in publication.items():write(proof/name,raw)
        else:outcome["status"]="failed"
        jsonfile(proof/"RESULT.json",outcome)
        print("RG_ORIGINAL_LOWER_GENERATED_SHARED_PREFIX "+json.dumps(outcome,sort_keys=True),flush=True)
    if failure is not None:raise ProbeError("actual private generated shared-prefix qualification failed at "+outcome["failure_stage"]) from None
if __name__=="__main__":main()
