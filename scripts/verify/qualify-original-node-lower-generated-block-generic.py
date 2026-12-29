#!/usr/bin/env python3
"""Replace the reached handwritten BlockGeneric fallback with its actual generated root.
The independent original native14 reference and frozen writer fixture remain private;
only generated Rust debug/release leaves are newly executed. No old native/compiler,
synthetic or writer workload is replayed.
"""
import argparse,ast,hashlib,io,json,os,re,shutil,stat,subprocess,types,zipfile
from pathlib import Path,PurePosixPath
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
LOCK_PIN=(7158,"f2f6e094121c56f367500824b035afee295d2299b44a4297beac4f5c99e6c09a")
GENERIC_DIR="evidence/treedb-original-node-block-generic-executable-2026-12-29/"
BLOCK_DIR="evidence/treedb-original-node-block-with-meta-executable-2026-12-29/"
GENERIC_RESULT=(7457,"215279c41578ac15dbc7d62e4fb3de23169a9e054219306fea5153128218d9ab")
GENERIC_PINS={"root.rs":(17617,"1c90e9e1ab3d33819f16a345266313397935d24b18ed8787f6a20d90d0b6b259"),
 "go_root_cut_abi.rs":(259,"7f639c96cf1f1f6dc8d9ba59150359cffcf096706883aa974eaa8feefab5694d"),
 "go_memory_types.rs":(1718,"eae72aa2fcbdaa6933ac966855da8794ea7d09c33c46d20bc531bfa25ccb114b")}
GENERIC_COMPILER="209564fc697689f86e63417d9e89635db7aa9e29"
GENERIC_COMPILER_TREE="fde8400fd66941c252963fb2475fb5302379f26d"
GENERIC_BINARY="e96ea0911227dd296237b08070819f5011bcb160402b63c25f19e44551beeaa5"
GENERIC_ROOT="s_1_g_searchLeafColumnarPrefixV2BlockGeneric"
GENERIC_GET16="cut_26"
GENERIC_PREFIX="cut_19"
GENERIC_ERROR="read_error_25"
OLD_ADAPTER=(22033,"fe697fd8b197302c6a352c08f86aa65894dab485af410a7a968bef9cb5934503")
ADAPTER_CHANGES=[["fn read16_checked(a:&[u8],i:i64)->Option<usize>{let u=usize::try_from(i).ok()?;Some(u16::from_le_bytes([*a.get(u)?,*a.get(u.checked_add(1)?)?]) as usize)}\nfn fallback_decode(data:Slice<u8>,count:u16,base:i64,prefix:i64,start:u16,end:u16,restart_dir:i64,restart:Slice<u8>,restart_end:i64,target:Slice<u8>)->(u16,bool,InterfaceValue){\n // Explicit handwritten fallback: bounded independent decode of the\n // selected valid authenticated prefix block, not a generated original.\n // Its nested work is not counted as generated root cut invocations.\n let a=data.to_vec();let wanted=target.to_vec();let mut prev=restart.to_vec();\n let corrupt=||(0,false,bad());\n if prev.as_slice()>=wanted.as_slice(){return corrupt();}\n let mut cur_start=match usize::try_from(restart_end){Ok(v)=>v,Err(_)=>return corrupt()};\n let mut next_dir=match restart_dir.checked_add(4){Some(v)=>v,None=>return corrupt()};\n let mut pref_off=match prefix.checked_add(i64::from(start.wrapping_add(1))*2){Some(v)=>v,None=>return corrupt()};\n let mut idx=start.wrapping_add(1);\n while idx<end{\n  let cur_end=if idx.wrapping_add(1)<count{let v=match read16_checked(&a,next_dir){Some(v)=>v,None=>return corrupt()};next_dir=match next_dir.checked_add(2){Some(v)=>v,None=>return corrupt()};v}else{a.len()};\n  if i64::try_from(cur_start).unwrap_or(i64::MAX)<base||cur_end<cur_start||cur_end>a.len(){return corrupt();}\n  let n=match read16_checked(&a,pref_off){Some(v)=>v,None=>return corrupt()};\n  pref_off=match pref_off.checked_add(2){Some(v)=>v,None=>return corrupt()};\n  if n>prev.len(){return corrupt();}\n  let mut key=prev[..n].to_vec();key.extend_from_slice(&a[cur_start..cur_end]);cur_start=cur_end;\n  if key.as_slice()>=wanted.as_slice(){return(idx,key==wanted,InterfaceValue::nil())}\n  prev=key;idx=idx.wrapping_add(1);\n }\n (end,false,InterfaceValue::nil())\n}\n","\n#[derive(Clone,Default,Debug,PartialEq,Eq)]\nstruct GenericLedger{get16:u32,shared_prefix:u32,live_error:u32}\nthread_local!{\n    static GENERIC_LEDGER:RefCell<GenericLedger>=RefCell::new(GenericLedger::default());\n    static GENERIC_TOTAL:RefCell<[u32;4]>=RefCell::new([0;4]);\n}\nfn require_view_of(a:&Slice<u8>,b:&Slice<u8>){\n    assert!(!a.is_nil()&&!b.is_nil()&&a.len()>=0&&a.cap()>=a.len()&&a.cap()<=b.cap());\n    let start=b.cap()-a.cap();assert!(start<=b.len()&&start+a.len()<=b.len());\n    assert_eq!(a.to_vec(),b.view(Some(start),Some(start+a.len()),None).to_vec());\n    if a.len()>0{assert!(a.index_place(0).address().same(&b.index_place(start).address()));}\n}\nfn require_live_data_view(a:&Slice<u8>){\n    LIVE.with(|slot|{\n        let q=slot.borrow();let n=q.as_ref().expect(\"selected live Node\").deref_place().load();\n        require_view_of(a,&n.f_0_g_data);\n    });\n}\nfn require_live_query_view(a:&Slice<u8>){\n    QUERY.with(|slot|require_view_of(a,slot.borrow().as_ref().expect(\"active exact query\")));\n}\nstruct GenericCuts;\nimpl crate::block_generic_cut_abi::RootCuts for GenericCuts{\n    fn @GEN_GET16@(a:Slice<u8>,off:i64)->u16{\n        require_data(&a);GENERIC_LEDGER.with(|x|x.borrow_mut().get16+=1);\n        crate::node_get16_root::s_1_g_getUint16At(a,off)\n    }\n    fn @GEN_PREFIX@(a:Slice<u8>,b:Slice<u8>)->i64{\n        require_live_data_view(&a);require_live_query_view(&b);GENERIC_LEDGER.with(|x|x.borrow_mut().shared_prefix+=1);\n        // Explicit bounded hand sharedPrefixLen, not a generated original.\n        let n=a.len().min(b.len());for i in 0..n{if a.get(i)!=b.get(i){return i;}}n\n    }\n    fn @GEN_ERROR@()->InterfaceValue{GENERIC_LEDGER.with(|x|x.borrow_mut().live_error+=1);bad()}\n}\nfn expected_generic_ledger(data:&Slice<u8>,count:u16,prefix:i64,start:u16,end:u16,target:&[u8])->(u16,bool,GenericLedger){\n    KEYS.with(|all|{\n        let keys=all.borrow();assert!(keys[usize::from(start)].as_slice()<target);\n        let mut out=GenericLedger::default();\n        if start+1>=end{return(end,false,out);}\n        out.shared_prefix=1;\n        for idx in start+1..end{\n            out.get16+=if idx+1<count{2}else{1};\n            let pref=usize::from(read16(data,prefix+2*i64::from(idx)));\n            let prev=&keys[usize::from(idx-1)];assert!(pref<=prev.len());\n            let matched=prev.iter().zip(target.iter()).take_while(|(a,b)|a==b).count();\n            if pref<=matched{out.shared_prefix+=1;}\n            let current=keys[usize::from(idx)].as_slice();\n            if current>=target{return(idx,current==target,out);}\n        }\n        (end,false,out)\n    })\n}\n"],["        fallback_decode(a,count,base,prefix,start,end,restart_dir,restart,restart_end,target)\n","        let (want_index,want_found,expected)=expected_generic_ledger(&a,count,prefix,start,end,&target.to_vec());\n        GENERIC_LEDGER.with(|x|*x.borrow_mut()=GenericLedger::default());\n        let (index,found,error)=crate::block_generic_root::@GEN_ROOT@::<GenericCuts>(n,a,count,base,prefix,start,end,restart_dir,restart,restart_end,target);\n        assert!(error.is_nil());assert_eq!((index,found),(want_index,want_found));\n        GENERIC_LEDGER.with(|slot|{\n            let got=slot.borrow();assert_eq!(*got,expected);\n            GENERIC_TOTAL.with(|total|{\n                let mut row=total.borrow_mut();\n                for (slot,v) in row.iter_mut().zip([1,got.get16,got.shared_prefix,got.live_error]){*slot+=v;}\n            });\n        });\n        (index,found,error)\n"],["    ROOT_TOTAL.with(|total|writeln!(f,\"{:?}\",*total.borrow()).expect(\"compact ledger write\"));\n","    ROOT_TOTAL.with(|total|{\n        GENERIC_TOTAL.with(|extra|{\n            let mut all=total.borrow().to_vec();all.extend_from_slice(&*extra.borrow());\n            writeln!(f,\"{:?}\",all).expect(\"compact ledger write\");\n        });\n    });\n"]] 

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
# Held future direct public reconstruction: not executed, no private historical replay.
DIRECT_INPUTS=[["root.rs","lower","evidence/treedb-original-lower-leaf-search-composed/root.rs"],["metadata_root.rs","lower","evidence/treedb-original-lower-leaf-search-composed/metadata_root.rs"],["go_memory_types.rs","lower","evidence/treedb-original-lower-leaf-search-composed/go_memory_types.rs"],["go_root_cut_abi.rs","lower","evidence/treedb-original-lower-leaf-search-composed/go_root_cut_abi.rs"],["metadata_cut_abi.rs","lower","evidence/treedb-original-lower-leaf-search-composed/metadata_cut_abi.rs"],["leaf_compare_root.rs","lower","evidence/treedb-original-lower-leaf-search-composed/leaf_compare_root.rs"],["leaf_compare_types.rs","lower","evidence/treedb-original-lower-leaf-search-composed/leaf_compare_types.rs"],["node_get16_root.rs","get16","evidence/treedb-original-lower-leaf-search-composed-get16/node_get16_root.rs"],["node_count_root.rs","count","evidence/treedb-original-lower-leaf-search-composed-count/node_count_root.rs"],["node_leaf_revisions_root.rs","repo","evidence/treedb-original-lower-generated-block-with-meta-2026-12-29/node_leaf_revisions_root.rs"],["leaf_revisions_cut_abi.rs","repo","evidence/treedb-original-lower-generated-block-with-meta-2026-12-29/leaf_revisions_cut_abi.rs"],["node_rawflags_root.rs","repo","evidence/treedb-original-lower-generated-block-with-meta-2026-12-29/node_rawflags_root.rs"],["rawflags_cut_abi.rs","repo","evidence/treedb-original-lower-generated-block-with-meta-2026-12-29/rawflags_cut_abi.rs"],["lower_adapter.rs","repo","evidence/treedb-original-lower-generated-block-with-meta-2026-12-29/lower_adapter.rs"],["go_memory.rs","runtime","docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/go_memory.rs"],["go_callable.rs","runtime","docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/go_callable.rs"],["go_interface.rs","runtime","docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/go_interface.rs"],["go_interface_std.rs","runtime","docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/go_interface_std.rs"],["go_fmt_scalar.rs","runtime","docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/go_fmt_scalar.rs"],["compose_root.rs","repo","evidence/treedb-original-node-compose-executable-2026-12-28/root.rs"],["go_root_observation_abi.rs","repo","evidence/treedb-original-node-compose-executable-2026-12-28/go_root_observation_abi.rs"],["be16.rs","repo","evidence/treedb-original-node-compose-executable-2026-12-28/be16.rs"],["be32.rs","repo","evidence/treedb-original-node-compose-executable-2026-12-28/be32.rs"],["be64.rs","repo","evidence/treedb-original-node-compose-executable-2026-12-28/be64.rs"],["block_meta_root.rs","repo","evidence/treedb-original-node-block-with-meta-executable-2026-12-29/root.rs"],["block_meta_cut_abi.rs","repo","evidence/treedb-original-node-block-with-meta-executable-2026-12-29/go_root_cut_abi.rs"]]
REAL14_DURABLE_DIR="evidence/treedb-original-lower-generated-block-with-meta-2026-12-29/"
REAL14_MANIFEST_PIN=(12446,"a463436e4eb9860953818ac1f625513bc81dbd0b5eb235f54c91cbae474aeeb7")
REAL14_RESULT_PIN=(1718,"888d356d62caa754b0c5d905e9c798a36be7588868f9f1162f8aa4e1c8989ea6")
REAL14_CUSTODY_PIN=(7964,"23ea6c359b579dd08cbd41edb232bafe47aa5147a703898d99bee076b58fa24a")
def direct_prior_sources(repo,lower,get16,count,runtime):
    source_pin(lower,"25fbe3b8c8c320cc9812f0297e6510e6c9308751","f41b16c3d468610ee49e0436993f564e5c69e150")
    source_pin(get16,"2cbb08b1af47f1b7b563450771b6f93d9f9568db","2e533fd0688d78b54ab2cbd0b7d06beb44fafcf0")
    source_pin(count,"de1d8cb55c1f69203715112651b74086de0c0665","729e50aa98975c7d4a3636194c6e4a72aeca1575")
    source_pin(runtime,"51f957d4f9f9985808e77c7fa9de7800c532632e","9cd6e8f800d94c1d50ffb70ab81353b59c636905")
    def checked(name,want):
        raw=tracked(repo,REAL14_DURABLE_DIR+name);require(pin(raw)==want,"different exact direct durable real14 receipt")
        return json.loads(raw)
    manifest=checked("PROVENANCE.json",REAL14_MANIFEST_PIN);result=checked("RESULT.json",REAL14_RESULT_PIN);custody=checked("composition-source-custody.json",REAL14_CUSTODY_PIN)
    require(manifest["historical_actual"]["head"]=="27323cae864f5548169551c235bf01c7360f0d6c" and
        manifest["historical_actual"]["normal_qualification"]["checks_terminal"]==19 and manifest["historical_actual"]["normal_qualification"]["failures"]==0 and
        result["status"]=="PASS" and result["native_reference_rows"]==14 and result["all_private_rows_match_retained_native_oracle"] is True and
        result["generated_cut_totals_each_mode"]["fallback"]==3 and result["private_work_removed"] is True and
        manifest["linked_public_source_pins"]==custody["linked_public_source_pins"] and len(custody["linked_public_source_pins"])==34,
        "different exact historical real14 proved source scope")
    pins=custody["linked_public_source_pins"];generated={};roots={"repo":repo,"lower":lower,"get16":get16,"count":count,"runtime":runtime}
    for name,key,path in DIRECT_INPUTS:
        raw=tracked(roots[key],path)
        if name in ("block_meta_root.rs","block_meta_cut_abi.rs"):
            prior=raw;old=b"crate::go_memory_types::Record_10";new=b"crate::go_memory_types::Record_9";oldabi=b"crate::go_root_cut_abi::";newabi=b"crate::block_meta_cut_abi::"
            is_root=name=="block_meta_root.rs";want_count=3 if is_root else 1
            require(raw.count(old)==want_count and new not in raw and raw.count(oldabi)==int(is_root) and newabi not in raw,"different prior exact source namespace")
            raw=raw.replace(old,new)
            if is_root:raw=raw.replace(oldabi,newabi,1)
            inverse=raw.replace(new,old)
            if is_root:inverse=inverse.replace(newabi,oldabi,1)
            require(inverse==prior and raw.count(new)==want_count,"different prior exact source namespace inverse")
        require(name not in generated and pin(raw)==tuple(pins[name]),"different direct generated public source bytes")
        generated[name]=raw
    lock=tracked(count,"evidence/treedb-original-lower-leaf-search-composed-count/Cargo.lock")
    require(pin(lock)==(7158,"f2f6e094121c56f367500824b035afee295d2299b44a4297beac4f5c99e6c09a") and pin(lock)==tuple(manifest["lock"]["pin"]) and len(generated)==26,
        "different exact directly retained generated and lock roster")
    return generated,pins,lock
def direct_build_source_helper(count,fifth,lower,prior,get16,original,minlz,expected_linked=36):
    raw=tracked(count,"scripts/verify/qualify-original-node-lower-generated-count.py","aac8e49483ae97fcd9ac0377be76fd531d82e5d7")
    ns=dict(globals())
    selected_defs(raw,ns,("read_zip","original_native","named_records"),("FIFTH_COMMIT","FIFTH_TREE","LOWER","LOWER_TREE","DURABLE","DURABLE_TREE","MINLZ","MINLZ_TREE","GET16_DURABLE","GET16_DURABLE_TREE","NATIVE","OBS"))
    nodes=[r for r in ast.parse(raw).body if isinstance(r,ast.FunctionDef) and r.name=="helpers"]
    require(len(nodes)==1 and not nodes[0].decorator_list and expected_linked in (36,37),"different exact direct build helper domain")
    old=ast.get_source_segment(raw.decode(),nodes[0]);adapted=old
    changes=(('new_bound="len(paths)==20"',f'new_bound="len(paths)=={expected_linked}"'),('"only_source_count_changed":[16,20]',f'"only_source_count_changed":[16,{expected_linked}]'),("exact twenty-source census",f"exact {expected_linked}-source census"))
    for before,after in changes:
        require(adapted.count(before)==1 and after not in adapted,"different exact old helper count bound");adapted=adapted.replace(before,after,1)
    inverse=adapted
    for before,after in reversed(changes):inverse=inverse.replace(after,before,1)
    require(inverse==old,"different exact count helper inverse")
    tree=ast.parse(adapted);require(len(tree.body)==1 and isinstance(tree.body[0],ast.FunctionDef),"different direct build helper selected definition")
    exec(compile(tree,"<authenticated exact count helper, direct source bound>","exec"),ns)
    build,old,verifier,cleanup,receipt=ns["helpers"](count,fifth,lower,prior,get16,original,minlz)
    return build,old,cleanup,ns,receipt

# Held future real14 composition helper (not executed or published).
# Actual new generated root/trait names and source pins must be measured first.
GENERIC_NEW={"block_generic_root.rs","block_generic_cut_abi.rs"}
OLD_REAL14_TOTALS=[14,186,14,12,73,3,0,7,0,0]
def next_linked_sources(private,generated,pins,old_adapter):
    src=private/"rust-live/src"
    require(set(pins).isdisjoint(GENERIC_NEW) and {p.name for p in src.iterdir()}==set(pins)|GENERIC_NEW and len(pins)==34,
        "different exact thirty-six linked source roster")
    for name,want in pins.items():
        raw=physical(src/name)
        if name=="lower_adapter.rs":
            require(raw==generated[name] and tuple(want)==pin(old_adapter),"different exact linked generated fallback adapter")
        elif name=="main.rs":
            for module in sorted(GENERIC_NEW):
                declaration=("mod "+Path(module).stem+";\n").encode()
                require(raw.count(declaration)==1,"different exact new fallback linked module")
                raw=raw.replace(declaration,b"",1)
            require(pin(raw)==tuple(want),"different prior real14 main inverse")
        else:require(pin(raw)==tuple(want),"changed previously linked real14 public source")
    for name in GENERIC_NEW:require(physical(src/name)==generated[name],"different exact new fallback public source")
    return {p.name:pin(physical(p)) for p in sorted(src.iterdir())}

def observe_generated_fallback(build,private,proof):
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
        require(len(got)==14 and all(type(x) is int and 0<=x<=100000 for x in got) and got[:10]==OLD_REAL14_TOTALS and got[10]==3 and got[13]==0,
            "different exact old real14 or new generated fallback invocation/error aggregate")
        mode=tag.split("-")[1];require(mode not in rows,"duplicate whole-query mode");rows[mode]=got
        ledger.unlink();require(not ledger.exists(),"private aggregate ledger unremoved")
        return result
    build.__globals__["run"]=run
    return rows

def public_ascii(raw):
    require(raw.endswith(b"\n") and all(x==10 or 32<=x<=126 for x in raw),"different exact public ASCII/LF source")
    return raw
def assets(repo,generated):
    result_raw=tracked(repo,GENERIC_DIR+"PUBLIC_RESULT.json")
    require(pin(result_raw)==GENERIC_RESULT,"different exact actual generic public receipt")
    result=json.loads(result_raw)
    require(result["outcome"]=="original_node_block_generic_generated_dependency_native_debug_release_parity" and
        result["original_commit"]==ORIGINAL and result["compiler_source_commit"]==GENERIC_COMPILER and
        result["compiler_source_tree"]==GENERIC_COMPILER_TREE and result["compiler_source_authenticated"] is True and
        result["compiler_build_from_exact_source"] is True and result["compiler_observed_binary_sha256"]==GENERIC_BINARY and
        result["local_status"]=="local_ir_checked" and result["fragment_status"]=="fragment_rendered" and
        result["dispatcher"]=={"actual_blocks":44,"actual_instruction_rows":202,"exact_complete_ordered_dispatcher":True} and
        result["copied_positive_controls"]==10 and result["structural_ir"]["independent_compound_corruption_guard_operands"] is True and
        result["native_rows"]==19 and result["native_original_executed"] is True and result["native_matches_oracle"] is True and
        result["rust_rows_each"]==19 and result["rust_modes_executed"]==["debug","release"] and
        result["rust_cut_trace_per_observation_verified"] is True and result["rust_linked_sources_per_mode"]=={"debug":19,"release":19} and
        result["synthetic_matrix"]=={"canonical_corrupt":5,"directory_end_above_page_control":True,"fresh_native_builder_fixtures":3,
         "legal":14,"original_native_vs_independent_sorted_key_oracle":True,"rows":19,"short_restart_fast_BE_and_compose_count":0,
         "short_restart_first_fast_guard_control":True,"short_restart_generic_fallback_count":1} and
        result["actual_generic_own_runtime_assets"]==["go_fmt_scalar.rs","go_interface.rs","go_interface_std.rs","go_memory.rs"] and
        result["sharedPrefixLen_handwritten_bounded_oracle"] is True and result["historical_workload_replayed"] is False and
        result["database_opened"] is False and result["private_raw_exported"] is False and result["private_work_removed"] is True and
        result["whole_node_or_application_authority"] is False and result["panic_identity_authority"] is False,
        "different actual generic receipt scope")
    def receipt_pin(name,raw):
        p=result["linked_public_sources"][name]
        require(pin(raw)==(p["bytes"],p["sha256"]),"different actual linked generic source receipt")
    rows={name:public_ascii(tracked(repo,GENERIC_DIR+name)) for name in GENERIC_PINS}
    for name,raw in rows.items():
        require(pin(raw)==GENERIC_PINS[name],"different exact actual generic source")
        receipt_pin(name,raw)
        p=result["public_new_sources"][name];require(pin(raw)==(p["bytes"],p["sha256"]),"different exact generic source publication")
    for name in result["actual_generic_own_runtime_assets"]+["go_callable.rs","node_get16_root.rs","leaf_compare_root.rs","leaf_compare_types.rs","compose_root.rs","be16.rs","be32.rs","be64.rs","go_root_observation_abi.rs"]:
        receipt_pin(name,generated[name])
    p=result["retained_BlockMeta_bound_method_callable_runtime"]
    require(pin(generated["go_callable.rs"])==(p["bytes"],p["sha256"]) and b"crate::go_callable" not in rows["root.rs"],"different distinct retained callable dependency")
    typ=rows["go_memory_types.rs"]
    require(typ==tracked(repo,BLOCK_DIR+"go_memory_types.rs"),"different exact actual shared complete Node representation")
    mapping={b"Record_10":b"Record_9",b"Record_13":b"Record_12",b"Record_17":b"Record_17"}
    inverse={v:k for k,v in mapping.items()}
    ren=lambda raw,m:re.sub(rb"\bRecord_[0-9]+\b",lambda x:m.get(x.group(0),x.group(0)),raw)
    def same_type(raw):
        normalized=ren(raw,mapping)
        require(normalized==generated["go_memory_types.rs"] and ren(normalized,inverse)==raw,
            "different exact complete normalized retained Node record source")
    same_type(typ)
    first=b"f_1_g_count";second=b"f_12_g_leafColPrefixMetaCount";temp=b"f_copy_field_marker"
    require(typ.count(first)==typ.count(second)==1 and temp not in typ,"different exact copied same-typed field control")
    swapped=typ.replace(first,temp,1).replace(second,first,1).replace(temp,second,1)
    try:same_type(swapped)
    except ProbeError as error:require(str(error)=="different exact complete normalized retained Node record source","unexpected copied field refusal")
    else:raise ProbeError("copied same-typed Node field swap accepted")
    root=rows["root.rs"];trait=rows["go_root_cut_abi.rs"]
    exact_trait=(b"pub trait RootCuts: 'static {\n"
        b"    fn cut_19(arg_0: crate::go_memory::Slice<u8>, arg_1: crate::go_memory::Slice<u8>) -> i64;\n"
        b"    fn cut_26(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;\n"
        b"    fn read_error_25() -> crate::go_interface::InterfaceValue;\n}\n")
    require(trait==exact_trait and root.count(("pub fn "+GENERIC_ROOT+"<").encode())==1 and
        root.count(b"Cut::cut_19(")==2 and root.count(b"Cut::cut_26(")==2 and root.count(b"Cut::read_error_25(")==4,
        "different actual generated fallback symbol and exact cut ABI")
    original=b"crate::go_memory_types::Record_10";target=b"crate::go_memory_types::Record_9"
    oldabi=b"crate::go_root_cut_abi::";newabi=b"crate::block_generic_cut_abi::"
    def relocate(raw):
        require(raw.count(original)==raw.count(oldabi)==1 and target not in raw and newabi not in raw,
            "different exact two-token fallback namespace extent")
        cooked=raw.replace(original,target,1).replace(oldabi,newabi,1)
        require(cooked.replace(target,original,1).replace(newabi,oldabi,1)==raw and
            cooked.count(target)==cooked.count(newabi)==1,"different exact two-token fallback namespace inverse")
        return cooked
    cooked=relocate(root)
    copied=root.replace(original,original+b" "+original,1)
    try:relocate(copied)
    except ProbeError as error:require(str(error)=="different exact two-token fallback namespace extent","unexpected copied namespace refusal")
    else:raise ProbeError("copied duplicate fallback namespace accepted")
    require(not (GENERIC_NEW & set(generated)),"overlapping exact fallback module")
    generated.update({"block_generic_root.rs":cooked,"block_generic_cut_abi.rs":trait})
    return {"prior_actual_synthetic_result":GENERIC_RESULT,"exact_shared_full_Node_source":True,
        "normalized_inverse":True,"copied_same_typed_field_swap_refused":True,"exact_two_token_root_namespace_inverse":True,
        "copied_extra_namespace_token_refused":True,"actual_original_root":GENERIC_PINS["root.rs"],
        "actual_linked_root":pin(cooked),"actual_trait":pin(trait),"own_runtime_assets":result["actual_generic_own_runtime_assets"],
        "retained_BlockMeta_callable_runtime":p}

def one_next_adapter(raw):
    require(pin(raw)==OLD_ADAPTER,"different exact independently retained real14 adapter")
    before=public_ascii(raw).decode("ascii");after=before;changes=[]
    populate={"@GEN_ROOT@":GENERIC_ROOT,"@GEN_GET16@":GENERIC_GET16,"@GEN_PREFIX@":GENERIC_PREFIX,"@GEN_ERROR@":GENERIC_ERROR}
    for old,draft in ADAPTER_CHANGES:
        new=draft
        for k,v in populate.items():new=new.replace(k,v)
        require("@" not in new and after.count(old)==1 and new not in after,"different exact adapter replacement extent")
        after=after.replace(old,new,1);changes.append((old,new))
    inverse=after
    for old,new in reversed(changes):
        require(inverse.count(new)==1,"different exact adapter inverse extent");inverse=inverse.replace(new,old,1)
    require(inverse==before and "fallback_decode(" not in after and after.count("crate::block_generic_root::"+GENERIC_ROOT)==1,
        "different exact prior adapter inverse or retained hand fallback")
    # Keep the generated result as the returned value; the ordinary independent
    # oracle is used only for assertions and per-call counter expectations.
    require("    (index,found,error)" in after,"different actual generated fallback answer")
    return public_ascii(after.encode("ascii"))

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
    stage="direct-public-source-and-helper-custody";cleanup=None;failure=None;publication={}
    try:
        generated,pins,expected_lock=direct_prior_sources(a.repo,a.prior,a.get16,a.count_repo,a.runtime)
        build,old,cleanup,ns,helper=direct_build_source_helper(a.count_repo,a.fifth_repo,a.lower_repo,a.prior,a.get16,a.original,a.minlz)
        require(len(generated)==26 and len(pins)==34,"different exact direct prior real14 source roster")
        old_adapter=generated["lower_adapter.rs"]
        stage="actual-generated-fallback-source-and-ABI-custody";generic=assets(a.repo,generated)
        generated["lower_adapter.rs"]=one_next_adapter(old_adapter)
        require(len(generated)==28,"different exact new generated/runtime source roster")
        lock_receipt=exact_prelocked_build(build,a.fifth_repo,expected_lock)
        expected=ns["original_native"](a.native_diagnostic)
        stage="readonly-original-fixture";db=private/"db";old.restore_db(a.writer,db,private_proof)
        stage="real14-rust-debug-release";ledgers=observe_generated_fallback(build,private,private_proof)
        results=build(a.repo,a.original,a.minlz,private,db,private_proof,generated,expected)
        stage="final-source-and-fixture-custody";linked=next_linked_sources(private,generated,pins,old_adapter)
        require(set(results)=={"debug","release"} and set(ledgers)==set(results) and ledgers["debug"]==ledgers["release"] and
            all(results[m]["source_prerequisites"]==36 and results[m]["minlz_prerequisites"]==50 for m in results),
            "different exact real14 linked source or aggregate fallback parity")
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
        totals=dict(zip(("BlockWithMeta","get16","compare","be64","compose","fallback","live_error","compose_be16","compose_be32","compose_be64",
            "generated_BlockGeneric","generic_get16","generic_sharedPrefixLen_hand_cut","generic_live_error"),ledgers["debug"]))
        publication={name:generated[name] for name in GENERIC_NEW|{"lower_adapter.rs"}}
        publication["Cargo.lock"]=lock
        receipt={"retained_prior_real14_public_manifest":REAL14_MANIFEST_PIN,"retained_prior_real14_public_result":REAL14_RESULT_PIN,
            "retained_prior_real14_public_custody":REAL14_CUSTODY_PIN,"prior_adapter":pin(old_adapter),"actual_linked_adapter":pin(generated["lower_adapter.rs"]),
            "exact_adapter_inverse":True,"direct_prior_34_linked_source_reconstruction":True,"prior_public_archives_downloaded":0,
            "generic":generic,"authenticated_helper_sources":helper,"pre_vendor_lock":lock_receipt,
            "linked_public_source_pins":linked,"new_public_sources":{k:pin(v) for k,v in sorted(publication.items())}}
        publication["composition-source-custody.json"]=(json.dumps(receipt,sort_keys=True,indent=2)+"\n").encode()
        outcome.update({"status":"PASS","rust_modes_executed":["debug","release"],"native_reference_rows":14,"historical_native_reference_prior_guess_mismatches":2,
            "historical_native_reference_decoded_mismatches":0,"all_private_rows_match_retained_native_oracle":True,
            "independent_raw_sorted_key_oracle_and_per_row_generated_cut_ledger":True,"same_live_complete_Node":True,"existing_alias_and_counter_assertions_retained":True,
            "generated_cut_totals_each_mode":totals,"prior_real14_aggregate_cut_ledger_unchanged":True,"actual_generated_BlockGeneric_answers":True,
            "handwritten_BlockGeneric_remains":False,"sharedPrefixLen_handwritten_bounded_cut_remains":True,"hand_storage_and_initialization_remain":True,
            "outer_error_nilness_only_and_unentered":True,"generic_error_boundary_in_prior_synthetic19_only":True,"inlined_Equal_runtime_count_claimed":False,
            "linked_sources_each_mode":36,"linked_minlz_sources_each_mode":50,"authenticated_exact_Cargo_lock_staged_before_vendoring":True,
            "prior_public_archives_downloaded":0,"private_historical_inputs_reused_not_regenerated":True})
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
        print("RG_ORIGINAL_LOWER_GENERATED_BLOCK_GENERIC "+json.dumps(outcome,sort_keys=True),flush=True)
    if failure is not None:raise ProbeError("actual private generated fallback qualification failed at "+outcome["failure_stage"]) from None
if __name__=="__main__":main()
