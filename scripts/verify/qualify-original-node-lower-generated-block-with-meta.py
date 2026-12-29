#!/usr/bin/env python3
"""Link actual emitted BlockWithMeta into the same independently decoded real14 path.
No old compiler, writer, native, or synthetic workload is replayed. The old
native transcript stays private, the selected-block answer comes from the
actual generated root, and original BlockGeneric remains an explicit hand cut.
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


BLOCK_HEAD="58c0317fd7d872875ddec78095ab59be98eff109"
BLOCK_TREE="bf63a2c9f92b9f00123792dd322e6ae98a84656d"
COMPILER="51f957d4f9f9985808e77c7fa9de7800c532632e"
COMPILER_TREE="9cd6e8f800d94c1d50ffb70ab81353b59c636905"
BLOCK_DIR="evidence/treedb-original-node-block-with-meta-executable-2026-12-29/"
COMPOSE_DIR="evidence/treedb-original-node-compose-executable-2026-12-28/"
RUNTIME_DIR="docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/"
OLD_WHOLE="scripts/verify/qualify-original-node-lower-generated-leaf-revisions.py"
OLD_WHOLE_BLOB="d22c2328aa8dc23063146f871f132070f9561002"
OLD_ADAPTER_PIN=(13463,"01e353022c0b7c2e8be662df21bc9512ff8270be4e9626f5d36a70d9addacf7b")
BLOCK_RESULT=(6264,"97ac001c12e98313bfc13ed9e6203c2d41e632395c5faa065aac1cdcbec54620")
OLD_WHOLE_ARC=(11937,"3cd05f93893bcf8aa23eccfbb9af7a221d2a9bec0f8a02566c301ab3a69d8b3c")
BLOCK_NEW={"block_meta_root.rs","block_meta_cut_abi.rs","compose_root.rs","go_root_observation_abi.rs","be16.rs","be32.rs","be64.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}
BLOCK_PINS={"root.rs":(29939,"55a72f5570e7227c3606481d90fe4c7702ebae938fde46e62eccd83cf7e4b807"),
 "go_root_cut_abi.rs":(750,"dcd268645ca7ae8be4fbd9970b37fd38af2ebfcb6147af7ddbd93da4346bb327"),
 "go_memory_types.rs":(1718,"eae72aa2fcbdaa6933ac966855da8794ea7d09c33c46d20bc531bfa25ccb114b")}
ADDED_ADAPTER_HELPERS="use crate::go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};\nuse std::rc::Rc;\ntype Marker=Option<Rc<u8>>;\nconst ERR_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x381ac091),name:\"bounded canonical corruption marker\",comparable:true};\nconst ERR_METHOD:MethodKey=MethodKey(0x381ac092);\nfn marker()->InterfaceValue {\n BoxBuilder::new(ERR_TYPE,Some(Rc::new(1u8)),&[ERR_METHOD]).method(ERR_METHOD,|_:&Marker,():()|b\"corrupt\".to_vec())\n .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))\n .key_validator(|_|Ok::<(),EqualityFault>(())).finish()\n}\n#[derive(Clone,Default,Debug,PartialEq,Eq)]\nstruct Ledger{get16:u32,compare:u32,be64:u32,compose:u32,fallback:u32,live_err:u32,compose_be16:u32,compose_be32:u32,compose_be64:u32}\nthread_local!{\n static BAD:InterfaceValue=marker();\n static ROOT_LEDGER:RefCell<Ledger>=RefCell::new(Ledger::default());\n static ROOT_TOTAL:RefCell<[u32;10]>=RefCell::new([0;10]);\n}\nfn bad()->InterfaceValue{BAD.with(Clone::clone)}\nfn read16_checked(a:&[u8],i:i64)->Option<usize>{let u=usize::try_from(i).ok()?;Some(u16::from_le_bytes([*a.get(u)?,*a.get(u.checked_add(1)?)?]) as usize)}\nfn fallback_decode(data:Slice<u8>,count:u16,base:i64,prefix:i64,start:u16,end:u16,restart_dir:i64,restart:Slice<u8>,restart_end:i64,target:Slice<u8>)->(u16,bool,InterfaceValue){\n // Explicit handwritten fallback: bounded independent decode of the\n // selected valid authenticated prefix block, not a generated original.\n // Its nested work is not counted as generated root cut invocations.\n let a=data.to_vec();let wanted=target.to_vec();let mut prev=restart.to_vec();\n let corrupt=||(0,false,bad());\n if prev.as_slice()>=wanted.as_slice(){return corrupt();}\n let mut cur_start=match usize::try_from(restart_end){Ok(v)=>v,Err(_)=>return corrupt()};\n let mut next_dir=match restart_dir.checked_add(4){Some(v)=>v,None=>return corrupt()};\n let mut pref_off=match prefix.checked_add(i64::from(start.wrapping_add(1))*2){Some(v)=>v,None=>return corrupt()};\n let mut idx=start.wrapping_add(1);\n while idx<end{\n  let cur_end=if idx.wrapping_add(1)<count{let v=match read16_checked(&a,next_dir){Some(v)=>v,None=>return corrupt()};next_dir=match next_dir.checked_add(2){Some(v)=>v,None=>return corrupt()};v}else{a.len()};\n  if i64::try_from(cur_start).unwrap_or(i64::MAX)<base||cur_end<cur_start||cur_end>a.len(){return corrupt();}\n  let n=match read16_checked(&a,pref_off){Some(v)=>v,None=>return corrupt()};\n  pref_off=match pref_off.checked_add(2){Some(v)=>v,None=>return corrupt()};\n  if n>prev.len(){return corrupt();}\n  let mut key=prev[..n].to_vec();key.extend_from_slice(&a[cur_start..cur_end]);cur_start=cur_end;\n  if key.as_slice()>=wanted.as_slice(){return(idx,key==wanted,InterfaceValue::nil())}\n  prev=key;idx=idx.wrapping_add(1);\n }\n (end,false,InterfaceValue::nil())\n}\nstruct ComposeCuts;\nimpl crate::go_root_observation_abi::RootCuts for ComposeCuts{\n fn cut_g_getUint16BEAt_47eb89f7e92d9960(a:Slice<u8>,off:i64)->u16{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().compose_be16+=1);crate::be16::s_1_g_getUint16BEAt(a,off)}\n fn cut_g_getUint32BEAt_27f39c5d07f6c73e(a:Slice<u8>,off:i64)->u32{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().compose_be32+=1);crate::be32::s_1_g_getUint32BEAt(a,off)}\n fn cut_g_getUint64BEAt_ae75635e0b1bcfda(a:Slice<u8>,off:i64)->u64{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().compose_be64+=1);crate::be64::s_1_g_getUint64BEAt(a,off)}\n}\n\nfn require_data_or_query(x:&Slice<u8>){\n    assert!(x.len()>0);\n    let is_page=LIVE.with(|slot|{\n        let state=slot.borrow();let q=state.as_ref().expect(\"selected live Node\").deref_place().load();\n        x.index_place(0).address().same(&q.f_0_g_data.index_place(0).address())\n    });\n    if is_page{require_data(x)}else{require_query(x)}\n}\nstruct BlockCuts;\nimpl crate::block_meta_cut_abi::RootCuts for BlockCuts{\n    fn read_error_17()->InterfaceValue{ROOT_LEDGER.with(|x|x.borrow_mut().live_err+=1);bad()}\n    fn cut_21(a:Slice<u8>,off:i64)->u16{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().get16+=1);crate::node_get16_root::s_1_g_getUint16At(a,off)}\n    fn cut_29(a:Slice<u8>,b:Slice<u8>)->i64{require_restart_key(&a);require_query(&b);ROOT_LEDGER.with(|x|x.borrow_mut().compare+=1);crate::leaf_compare_root::s_1_g_compareLeafKey(a,b)}\n    fn cut_35(a:Slice<u8>,off:i64)->u64{require_data_or_query(&a);ROOT_LEDGER.with(|x|x.borrow_mut().be64+=1);crate::be64::s_1_g_getUint64BEAt(a,off)}\n    fn cut_51(prev:u64,a:Slice<u8>,off:i64,suffix:i64)->u64{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().compose+=1);crate::compose_root::s_1_g_composePrefixVirtualKeyU64At::<ComposeCuts>(prev,a,off,suffix)}\n    fn cut_52(n:Ptr<Node>,a:Slice<u8>,count:u16,base:i64,prefix:i64,start:u16,end:u16,restart_dir:i64,restart:Slice<u8>,restart_end:i64,target:Slice<u8>)->(u16,bool,InterfaceValue){\n        require_live(&n);require_data(&a);require_restart_key(&restart);require_query(&target);\n        let q=n.deref_place().load();assert_eq!(count,q.f_1_g_count);\n        assert_eq!(base,q.f_18_g_leafColPrefixKeysBlobBase);assert_eq!(prefix,q.f_15_g_leafColPrefixPrefixStart);\n        assert_eq!(restart_dir,16+2*i64::from(start));assert_eq!(restart_end,i64::from(read16(&a,restart_dir+2)));\n        assert!(restart.index_place(0).address().same(&a.index_place(i64::from(read16(&a,restart_dir))).address()));\n        assert!(start<count&&start%16==0&&end==count.min(start+16));\n        ROOT_LEDGER.with(|x|x.borrow_mut().fallback+=1);\n        fallback_decode(a,count,base,prefix,start,end,restart_dir,restart,restart_end,target)\n    }\n}\n// Independent cut-ledger oracle: count valid physical directory/prefix\n// traversals against the separately decoded sorted keys, not generated SSA.\nfn expected_block_ledger(data:&Slice<u8>,count:u16,prefix:i64,start:u16,end:u16,key:&[u8])->Ledger{\n    let mut out=Ledger{get16:3,compare:1,..Ledger::default()};\n    KEYS.with(|all|{\n        let keys=all.borrow();\n        let restart=&keys[usize::from(start)];\n        if restart.as_slice()>=key{return out;}\n        let common=match restart.len().checked_sub(8){Some(x)=>x,None=>{out.fallback=1;return out;}};\n        if restart.len()!=key.len()||restart[..common]!=key[..common]{out.fallback=1;return out;}\n        out.be64=2;\n        for idx in start+1..end {\n            out.get16+=if idx+1<count{2}else{1};\n            let lo=i64::from(read16(data,16+2*i64::from(idx)));\n            let hi=if idx+1<count{i64::from(read16(data,16+2*i64::from(idx+1)))}else{data.len()};\n            let prefix_len=usize::from(read16(data,prefix+2*i64::from(idx)));\n            let suffix=usize::try_from(hi-lo).expect(\"valid decoded physical interval\");\n            let rel=prefix_len.checked_sub(common);\n            if rel.map_or(true,|n|n>8||suffix!=8-n){out.fallback=1;return out;}\n            out.compose+=1;\n            if [2,3,6,7].contains(&suffix){out.compose_be16+=1;}\n            if [4,5,6,7].contains(&suffix){out.compose_be32+=1;}\n            if suffix>=8{out.compose_be64+=1;}\n            if keys[usize::from(idx)].as_slice()>=key{return out;}\n        }\n        out\n    })\n}\n".encode("ascii")
OLD_SELECTED_CUT="    fn cut_19(receiver:Ptr<Node>,data:Slice<u8>,count:u16,keys_blob_base:i64,prefix_start:i64,start:u16,end:u16,key:Slice<u8>)->(u16,bool,RootCutError){\n        add(4);require_live(&receiver);require_data(&data);require_query(&key);\n        let q=receiver.deref_place().load();\n        assert_eq!(count,q.f_1_g_count);assert_eq!(count,160);\n        assert!(q.f_11_g_leafColPrefixMetaValid&&q.f_12_g_leafColPrefixMetaCount==count);\n        assert_eq!(keys_blob_base,q.f_18_g_leafColPrefixKeysBlobBase);\n        assert_eq!(prefix_start,q.f_15_g_leafColPrefixPrefixStart);\n        assert!(start<count&&start%16==0&&end==count.min(start+16));\n        let query=key.to_vec();\n        KEYS.with(|all|{\n            let keys=all.borrow();assert_eq!(keys.len(),usize::from(count));\n            // Independent global sorted-key oracle checks the generated\n            // interval; the returned index/found is then derived ONLY\n            // from that selected block, not from the global oracle.\n            let at=keys.partition_point(|k|k.as_slice()<query.as_slice());\n            let global_found=keys.get(at).is_some_and(|k|k.as_slice()==query.as_slice());\n            let wanted_start=if at==0{0}else if global_found{at/16*16}else{(at-1)/16*16};\n            assert_eq!(usize::from(start),wanted_start);\n            let selected=&keys[usize::from(start)..usize::from(end)];\n            let local=selected.partition_point(|k|k.as_slice()<query.as_slice());\n            let found=selected.get(local).is_some_and(|k|k.as_slice()==query.as_slice());\n            let answer=usize::from(start)+local;\n            assert_eq!(answer,at);\n            // When the next restart is the exact target, independently\n            // validated interval selection must have chosen its block.\n            assert_eq!(found,global_found);\n            (u16::try_from(answer).expect(\"bounded selected index\"),found,RootCutError::Nil)\n        })\n    }".encode("ascii")
NEW_SELECTED_CUT="    fn cut_19(receiver:Ptr<Node>,data:Slice<u8>,count:u16,keys_blob_base:i64,prefix_start:i64,start:u16,end:u16,key:Slice<u8>)->(u16,bool,RootCutError){\n        add(4);require_live(&receiver);require_data(&data);require_query(&key);\n        let q=receiver.deref_place().load();\n        assert_eq!(count,q.f_1_g_count);assert_eq!(count,160);\n        assert!(q.f_11_g_leafColPrefixMetaValid&&q.f_12_g_leafColPrefixMetaCount==count);\n        assert_eq!(keys_blob_base,q.f_18_g_leafColPrefixKeysBlobBase);\n        assert_eq!(prefix_start,q.f_15_g_leafColPrefixPrefixStart);\n        assert!(start<count&&start%16==0&&end==count.min(start+16));\n        let query=key.to_vec();\n        let expected=KEYS.with(|all|{\n            let keys=all.borrow();assert_eq!(keys.len(),usize::from(count));\n            // Independent global sorted-key oracle checks the generated\n            // interval and validates the independently decoded answer.\n            // The actual returned answer comes only from generated code.\n            let at=keys.partition_point(|k|k.as_slice()<query.as_slice());\n            let global_found=keys.get(at).is_some_and(|k|k.as_slice()==query.as_slice());\n            let wanted_start=if at==0{0}else if global_found{at/16*16}else{(at-1)/16*16};\n            assert_eq!(usize::from(start),wanted_start);\n            let selected=&keys[usize::from(start)..usize::from(end)];\n            let local=selected.partition_point(|k|k.as_slice()<query.as_slice());\n            let found=selected.get(local).is_some_and(|k|k.as_slice()==query.as_slice());\n            let answer=usize::from(start)+local;\n            assert_eq!(answer,at);\n            // When the next restart is the exact target, independently\n            // validated interval selection must have chosen its block.\n            assert_eq!(found,global_found);\n            (u16::try_from(answer).expect(\"bounded selected index\"),found)\n        });\n        let expected_ledger=expected_block_ledger(&data,count,prefix_start,start,end,&query);\n        ROOT_LEDGER.with(|x|*x.borrow_mut()=Ledger::default());\n        let (index,found,error)=crate::block_meta_root::s_1_g_searchLeafColumnarPrefixV2BlockWithMeta::<BlockCuts>(receiver,data,count,keys_blob_base,prefix_start,start,end,key);\n        assert!(error.is_nil());assert_eq!((index,found),expected);\n        ROOT_LEDGER.with(|x|{\n            let got=x.borrow();assert_eq!(*got,expected_ledger);\n            ROOT_TOTAL.with(|total|{\n                let mut t=total.borrow_mut();let values=[1,got.get16,got.compare,got.be64,got.compose,got.fallback,got.live_err,got.compose_be16,got.compose_be32,got.compose_be64];\n                for (slot,value) in t.iter_mut().zip(values){*slot+=value;}\n            });\n        });\n        (index,found,RootCutError::Nil)\n    }".encode("ascii")
OLD_TAIL="    KEYS.with(|all|all.borrow_mut().clear());".encode("ascii")
NEW_TAIL="    KEYS.with(|all|all.borrow_mut().clear());\n    // Owner-only compact counters in the isolated Rust TMPDIR; the\n    // driver reads and removes this file immediately after each mode.\n    use std::io::Write;\n    use std::os::unix::fs::OpenOptionsExt;\n    let ledger=std::path::Path::new(&std::env::var_os(\"TMPDIR\").expect(\"private TMPDIR\")).join(\"block-meta-counters.txt\");\n    let mut f=std::fs::OpenOptions::new().write(true).create_new(true).mode(0o600).open(ledger).expect(\"fresh private ledger\");\n    ROOT_TOTAL.with(|total|writeln!(f,\"{:?}\",*total.borrow()).expect(\"compact ledger write\"));".encode("ascii")
def one_adapter(old):
    require(pin(old)==OLD_ADAPTER_PIN,"different exact prior actual whole-query adapter")
    changes=((b"struct LeafRevisionCuts;",ADDED_ADAPTER_HELPERS+b"\nstruct LeafRevisionCuts;"),(OLD_SELECTED_CUT,NEW_SELECTED_CUT),(OLD_TAIL,NEW_TAIL))
    new=old
    for before,after in changes:
        require(new.count(before)==1 and after not in new,"different exact declared adapter seam")
        new=new.replace(before,after,1)
    def inverse(candidate):
        for before,after in reversed(changes):
            require(candidate.count(after)==1,"different exact inverse adapter seam")
            candidate=candidate.replace(after,before,1)
        require(candidate==old,"changed unrelated retained whole-query adapter")
    inverse(new)
    copied=new.replace(b"add(0);require_live(&receiver)",b"add(1);require_live(&receiver)",1)
    require(copied!=new,"different copied unrelated seam")
    try:inverse(copied)
    except ProbeError:pass
    else:raise ProbeError("copied unrelated adapter accepted")
    return new
def whole_helpers(repo):
    raw=tracked(repo,OLD_WHOLE,OLD_WHOLE_BLOB)
    ns=dict(globals())
    selected_defs(raw,ns,("public_ascii","retained_leaf","compose","linked_sources"),
        ("LEAF_ARC","LEAF_RESULT","LEAF_CUSTODY","LEAF_PINS","LEAF_NEW","OLD_META","NEW_META","NEW_CUTS","OLD_GUARD","NEW_GUARD"))
    rows=[row for row in ast.parse(raw).body if isinstance(row,ast.FunctionDef) and row.name=="load_prior"]
    require(len(rows)==1 and not rows[0].decorator_list,"different exact prior whole loader")
    old=ast.get_source_segment(raw.decode(),rows[0]);text=old
    changes=(('new_bound="len(paths)==24"','new_bound="len(paths)==34"'),('"only_source_count_changed":[16,24]','"only_source_count_changed":[16,34]'),("exact twenty-four-source census","exact thirty-four-source census"))
    for before,after in changes:
        require(text.count(before)==1 and after not in text,"different prior helper count seam")
        text=text.replace(before,after,1)
    inverse=text
    for before,after in reversed(changes):inverse=inverse.replace(after,before,1)
    require(inverse==old,"different exact whole-loader count inverse")
    tree=ast.parse(text);require(len(tree.body)==1 and isinstance(tree.body[0],ast.FunctionDef),"different exact adapted whole-loader definition")
    exec(compile(tree,"<authenticated previous whole loader, exact count change>","exec"),ns)
    return ns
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
def block_assets(repo,compiler,generated,ns):
    source_pin(compiler,COMPILER,COMPILER_TREE)
    result_raw=tracked(repo,BLOCK_DIR+"PUBLIC_RESULT.json")
    require(pin(result_raw)==BLOCK_RESULT,"different exact prior BlockWithMeta runtime proof bytes")
    result=json.loads(result_raw)
    require(result["outcome"]=="original_node_block_with_meta_generated_dependency_native_debug_release_parity" and
        result["original_commit"]==ORIGINAL and result["compiler_source_commit"]==COMPILER and result["compiler_source_tree"]==COMPILER_TREE and
        result["compiler_source_authenticated"] is True and result["compiler_build_from_exact_source"] is True and
        result["compiler_observed_binary_sha256"]=="c7b19f2960ccf7b836920c8a17debff3df717a804b18335585e375388a2988cd" and
        result["dispatcher"]=={"actual_blocks":77,"actual_instruction_rows":358,"exact_complete_ordered_dispatcher":True} and
        result["native_rows"]==22 and result["native_matches_oracle"] is True and result["native_original_executed"] is True and result["synthetic_original_builder_only"] is True and
        result["rust_rows_each"]==22 and result["rust_modes_executed"]==["debug","release"] and result["rust_cut_trace_per_observation_verified"] is True and
        result["rust_linked_sources_per_mode"]=={"debug":17,"release":17} and result["fallback_handwritten_bounded_oracle"] is True and
        result["historical_workload_replayed"] is False and result["private_raw_exported"] is False and result["private_work_removed"] is True and
        result["database_opened"] is False and result["whole_node_or_application_authority"] is False and result["panic_identity_authority"] is False,
        "different prior actual BlockWithMeta synthetic runtime scope")
    def check_pin(raw,name):
        p=result["linked_public_sources"][name]
        require(pin(raw)==(p["bytes"],p["sha256"]),"different exact prior actual linked public source "+name)
    old={name:tracked(repo,BLOCK_DIR+name) for name in BLOCK_PINS}
    for name,raw in old.items():
        require(pin(raw)==BLOCK_PINS[name],"different authenticated original public asset")
        check_pin(raw,name);ns["public_ascii"](raw)
    mapping={b"Record_10":b"Record_9",b"Record_13":b"Record_12",b"Record_17":b"Record_17"}
    prior=ns["public_ascii"](generated["go_memory_types.rs"]);new=ns["public_ascii"](old["go_memory_types.rs"])
    ren=lambda raw:re.sub(rb"\bRecord_[0-9]+\b",lambda m:mapping.get(m.group(0),m.group(0)),raw)
    # Caller field identifiers are fixed from the independently retained full
    # Node declaration, never selected from untrusted receipt substitutions.
    fixed={0:("data","crate::go_memory::Slice<u8>"),1:("count","u16"),2:("ptype","u16"),
        11:("leafColPrefixMetaValid","bool"),12:("leafColPrefixMetaCount","u16"),
        13:("leafColPrefixValDirStart","i64"),14:("leafColPrefixFlagsStart","i64"),
        15:("leafColPrefixPrefixStart","i64"),16:("leafColPrefixRevisionStart","i64"),
        17:("leafColPrefixHeaderEnd","i64"),18:("leafColPrefixKeysBlobBase","i64")}
    def normalized(raw,candidate_pin):
        require(pin(raw)==candidate_pin,"different candidate public type bytes")
        require(ren(raw)==generated["go_memory_types.rs"],"different exact complete normalized retained Node record source")
        lines=raw.split(b"\n")
        start=lines.index(b"pub struct Record_10 {");finish=lines.index(b"}",start+1)
        fields=lines[start+1:finish]
        require(len(fields)==23 and all(fields[idx]==f"    pub f_{idx}_g_{name}: {typ},".encode("ascii") for idx,(name,typ) in fixed.items()),
            "different fixed checked Node caller field identifiers")
    typ=old["go_memory_types.rs"];normalized(typ,BLOCK_PINS["go_memory_types.rs"])
    first=b"f_1_g_count";second=b"f_12_g_leafColPrefixMetaCount";temp=b"f_copy_field_marker"
    require(typ.count(first)==typ.count(second)==1 and temp not in typ,"different exact copied same-typed field control")
    swapped=typ.replace(first,temp,1).replace(second,first,1).replace(temp,second,1)
    require(pin(swapped)!=pin(typ),"different copied rehashed type")
    try:normalized(swapped,pin(swapped))
    except ProbeError as error:require(str(error)=="different exact complete normalized retained Node record source","unexpected copied same-typed field refusal")
    else:raise ProbeError("copied rehashed same-typed Node field swap accepted")
    require(len(prior)==len(new),"different exact Node record source roster")
    orig=b"crate::go_memory_types::Record_10";target=b"crate::go_memory_types::Record_9";oldabi=b"crate::go_root_cut_abi::";newabi=b"crate::block_meta_cut_abi::"
    links={}
    for name,dest,count,abi in (("root.rs","block_meta_root.rs",3,True),("go_root_cut_abi.rs","block_meta_cut_abi.rs",1,False)):
        raw=old[name];require(raw.count(orig)==count and target not in raw and raw.count(oldabi)==(1 if abi else 0) and newabi not in raw,"different exact emitted namespace extent")
        cooked=raw.replace(orig,target)
        if abi:cooked=cooked.replace(oldabi,newabi,1)
        inverse=cooked.replace(target,orig)
        if abi:inverse=inverse.replace(newabi,oldabi,1)
        require(inverse==raw and cooked.count(target)==count,"different exact public namespace inverse")
        ns["public_ascii"](cooked);links[dest]=cooked
    for name in ("compose_root.rs","go_root_observation_abi.rs","be16.rs","be32.rs","be64.rs"):
        raw=tracked(repo,COMPOSE_DIR+("root.rs" if name=="compose_root.rs" else name));check_pin(raw,name);links[name]=raw
    for name in ("go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"):
        raw=tracked(compiler,RUNTIME_DIR+name);check_pin(raw,name);links[name]=raw
    for name in ("go_memory.rs","go_callable.rs","leaf_compare_root.rs","leaf_compare_types.rs","node_get16_root.rs"):check_pin(generated[name],name)
    require(set(links)==BLOCK_NEW and not set(links)&set(generated),"different exact new public source roster")
    generated.update(links)
    return {"full_named_node_source_equal_after_exact_rename":True,"fixed_checked_Node_field_identifiers":True,"copied_rehashed_same_typed_field_swap_refused":True,"namespace_inverse":True,"prior_actual_synthetic_result":BLOCK_RESULT,"retained_source_pins":{k:pin(v) for k,v in sorted(links.items())}}

WHOLE_RESULT=(1361,"915b49b506c95b7add370cffc1f5744b345ccf0198ebf099c250f71a9ebdef85")
WHOLE_CUSTODY=(7745,"db131e11abb16158f1ecbf10b7d56c42b4bfcd78ec32452133af992e62857817")
def prior_whole_proof(ns,archive,generated,expected_lock):
    files=ns["read_zip"](archive,OLD_WHOLE_ARC,8)
    new={"leaf_revisions_cut_abi.rs","lower_adapter.rs","node_leaf_revisions_root.rs","node_rawflags_root.rs","rawflags_cut_abi.rs"}
    require(set(files)==new|{"Cargo.lock","composition-source-custody.json","RESULT.json"} and
        pin(files["RESULT.json"])==WHOLE_RESULT and pin(files["composition-source-custody.json"])==WHOLE_CUSTODY and
        files["Cargo.lock"]==expected_lock and pin(expected_lock)==LOCK_PIN,
        "different exact immutable prior real14 archive")
    r=json.loads(files["RESULT.json"]);cust=json.loads(files["composition-source-custody.json"])
    require(r["status"]=="PASS" and r["native_rows"]==14 and r["native_reference_prior_mismatch_count"]==2 and r["rust_modes_executed"]==["debug","release"] and
        r["all_rows_match_retained_native_oracle"] is True and r["same_live_complete_Node"] is True and r["existing_alias_and_counter_assertions_retained"] is True and
        r["linked_sources_per_mode"]==24 and r["linked_minlz_sources_per_mode"]==50 and r["new_native_executed"] is False and
        r["historical_compiler_native_writer_replayed"] is False and r["raw_private_observations_or_fingerprints_exported"] is False and r["private_work_removed"] is True and
        r["error_read_unentered"] is True and r["hand_storage_and_selected_final_block_remain"] is True and r["fresh_cargo_lock_matches_prior"] is True and
        r["Count_calls_per_mode"]==28 and r["generated_leaf_revisions_calls_per_mode"]==r["generated_rawflags_calls_per_mode"]==r["generated_leaf_rawflags_get16_calls_per_mode"]==1 and
        cust["prior_native_comparison_performed_privately"] is True and tuple(cust["fresh_cargo_lock"])==LOCK_PIN,"different prior actual real14 scope")
    pins=cust["linked_public_source_pins"]
    require(len(pins)==24 and set(generated)<=set(pins) and all(pin(raw)==tuple(pins[name]) for name,raw in generated.items()) and
        all(files[name]==generated[name] for name in new) and pin(generated["lower_adapter.rs"])==OLD_ADAPTER_PIN,"different exact prior real14 linked generated bytes")
    return pins
def new_linked_sources(private,generated,pins,old_adapter):
    src=private/"rust-live/src"
    require({p.name for p in src.iterdir()}==set(pins)|BLOCK_NEW and len(pins)==24,"different exact thirty-four linked source roster")
    for name,want in pins.items():
        raw=physical(src/name)
        if name=="lower_adapter.rs":
            require(raw==generated[name] and tuple(want)==pin(old_adapter),"different exact linked new adapter")
        elif name=="main.rs":
            for module in sorted(BLOCK_NEW):
                declaration=("mod "+Path(module).stem+";\n").encode()
                require(raw.count(declaration)==1,"different exact new linked module")
                raw=raw.replace(declaration,b"",1)
            require(pin(raw)==tuple(want),"different prior main inverse")
        else:require(pin(raw)==tuple(want),"changed previously linked public source")
    for name in BLOCK_NEW:require(physical(src/name)==generated[name],"different exact new public source")
    return {p.name:pin(physical(p)) for p in sorted(src.iterdir())}
def observe_build(build,private,proof):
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
            re.fullmatch(rb"\[[0-9]+(?:, [0-9]+){9}\]\n",raw) is not None,"different exact compact owner-only ledger")
        got=json.loads(raw)
        require(len(got)==10 and all(type(x) is int and 0<=x<=100000 for x in got) and got[0]==14 and got[2]==14 and got[6]==0 and got[1]>=42,
            "different exact generated real14 direct-cut ledger")
        mode=tag.split("-")[1];require(mode not in rows,"duplicate whole-query mode");rows[mode]=got
        ledger.unlink();require(not ledger.exists(),"private aggregate ledger unremoved")
        return result
    build.__globals__["run"]=run
    return rows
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
def main():
    p=argparse.ArgumentParser(description=__doc__)
    names=("repo","original","fifth-repo","lower-repo","prior","get16","count-repo","minlz","compiler","writer","count-runtime","leaf-runtime","native-diagnostic","prior-whole","work")
    for name in names:p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for name in names[:-1]:
        path=getattr(a,name.replace("-","_"))
        require(path.is_absolute() and path.resolve(strict=True)==path,"different physical whole-query input")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different exclusive whole-query work")
    os.umask(0o077);work.mkdir(mode=0o700);private=work/"private";private.mkdir(mode=0o700);proof=work/"proof";proof.mkdir(mode=0o700);private_proof=private/"proof";private_proof.mkdir(mode=0o700)
    require(all(stat.S_IMODE(path.lstat().st_mode)==0o700 and path.lstat().st_uid==os.getuid() for path in (work,private,proof,private_proof)) and
        all(stat.S_IMODE(path.lstat().st_mode)&0o077==0 for path in (a.writer,a.count_runtime,a.leaf_runtime,a.native_diagnostic,a.prior_whole)),"different owner-only private composition input/work")
    outcome={"status":"failed","new_native_executed":False,"historical_compiler_native_writer_replayed":False,"prior_synthetic_rows_replayed":0,"rust_modes_executed":[],
        "general_application_authority":False,"private_raw_observations_or_fingerprints_exported":False}
    stage="helper-and-prior-public-source-custody";cleanup=None;failure=None;publication={}
    try:
        whole=whole_helpers(a.repo)
        generated,manifest,expected_lock,build,old,cleanup,ns,helper=whole["load_prior"](a.count_repo,a.prior,a.get16,a.fifth_repo,a.lower_repo,a.original,a.minlz,a.count_runtime)
        leaf=whole["retained_leaf"](ns,a.leaf_runtime,generated);whole["compose"](generated)
        require(len(generated)==16,"different exact retained original seven-method roster")
        pins=prior_whole_proof(ns,a.prior_whole,generated,expected_lock)
        old_adapter=generated["lower_adapter.rs"]
        stage="actual-block-source-and-abi-custody";block=block_assets(a.repo,a.compiler,generated,whole)
        generated["lower_adapter.rs"]=one_adapter(old_adapter)
        require(len(generated)==26,"different exact new generated/runtime source roster")
        lock_receipt=exact_prelocked_build(build,a.fifth_repo,expected_lock)
        expected=ns["original_native"](a.native_diagnostic)
        stage="readonly-original-fixture";db=private/"db";old.restore_db(a.writer,db,private_proof)
        stage="real14-rust-debug-release";ledgers=observe_build(build,private,private_proof)
        results=build(a.repo,a.original,a.minlz,private,db,private_proof,generated,expected)
        stage="final-source-and-fixture-custody";linked=new_linked_sources(private,generated,pins,old_adapter)
        require(set(results)=={"debug","release"} and set(ledgers)==set(results) and ledgers["debug"]==ledgers["release"] and
            all(results[m]["source_prerequisites"]==34 and results[m]["minlz_prerequisites"]==50 for m in results),
            "different exact real14 linked source or aggregate cut parity")
        for mode in ("debug","release"):
            require(physical(private_proof/("rust-"+mode+"-lower-search.stderr"))==expected and physical(private_proof/("rust-"+mode+"-lower-search.stdout"))==b"",
                "different actual private retained native whole query parity")
        old.check_db(db)
        for root,commit,tree in ((a.original,ORIGINAL,ORIGINAL_TREE),(a.count_repo,COUNT_DURABLE,COUNT_DURABLE_TREE),(a.fifth_repo,ns["FIFTH_COMMIT"],ns["FIFTH_TREE"]),
            (a.lower_repo,ns["LOWER"],ns["LOWER_TREE"]),(a.prior,ns["DURABLE"],ns["DURABLE_TREE"]),(a.get16,ns["GET16_DURABLE"],ns["GET16_DURABLE_TREE"]),(a.minlz,ns["MINLZ"],ns["MINLZ_TREE"]),(a.compiler,COMPILER,COMPILER_TREE)):source_pin(root,commit,tree)
        require(pin(physical(a.writer))==old.WRITER and pin(physical(a.count_runtime))==COUNT_ARC and pin(physical(a.leaf_runtime))==LEAF_ARC and
            pin(physical(a.native_diagnostic))==ns["NATIVE"] and pin(physical(a.prior_whole))==OLD_WHOLE_ARC,"changed exact retained archive")
        lock=physical(private_proof/"fresh-Cargo.lock");require(lock==expected_lock==physical(private/"rust-live/Cargo.lock"),"different actual retained Cargo lock")
        dep=json.loads(physical(private_proof/"rust-source-dependency-custody.json"));require(tuple(dep["lock"])==pin(lock)==LOCK_PIN,"different exact retained build lock custody")
        totals=dict(zip(("BlockWithMeta","get16","compare","be64","compose","fallback","live_error","compose_be16","compose_be32","compose_be64"),ledgers["debug"]))
        publication={name:generated[name] for name in BLOCK_NEW|{"lower_adapter.rs"}}
        publication["Cargo.lock"]=lock
        receipt={"retained_prior_whole_public_custody":WHOLE_CUSTODY,"retained_prior_whole_public_result":WHOLE_RESULT,"prior_adapter":pin(old_adapter),
            "actual_linked_adapter":pin(generated["lower_adapter.rs"]),"exact_adapter_inverse_and_unrelated_control":True,
            "block":block,"pre_vendor_lock":lock_receipt,"linked_public_source_pins":linked,"new_public_sources":{k:pin(v) for k,v in sorted(publication.items())}}
        publication["composition-source-custody.json"]=(json.dumps(receipt,sort_keys=True,indent=2)+"\n").encode()
        outcome.update({"status":"PASS","rust_modes_executed":["debug","release"],"native_reference_rows":14,"native_reference_prior_mismatches":2,
            "all_private_rows_match_retained_native_oracle":True,"independent_raw_sorted_key_oracle_and_per_row_generated_cut_ledger":True,
            "same_live_complete_Node":True,"existing_alias_and_counter_assertions_retained":True,"generated_cut_totals_each_mode":totals,
            "handwritten_fallback_BlockGeneric_remains":True,"hand_storage_and_initialization_remain":True,"outer_error_nilness_only_and_unentered":True,
            "actual_generated_selected_block_answer":True,"canonical_error_boundary_in_prior_synthetic22_only":True,"inlined_Equal_runtime_count_claimed":False,
            "linked_sources_each_mode":34,"linked_minlz_sources_each_mode":50,"authenticated_exact_Cargo_lock_staged_before_vendoring":True,
            "generated_methods":METHODS+["Node.searchLeafColumnarPrefixV2BlockWithMeta","composePrefixVirtualKeyU64At","getUint16BEAt","getUint32BEAt","getUint64BEAt"]})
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
        print("RG_ORIGINAL_LOWER_GENERATED_BLOCK_WITH_META "+json.dumps(outcome,sort_keys=True),flush=True)
    if failure is not None:raise ProbeError("actual private real14 qualification failed at "+outcome["failure_stage"]) from None
if __name__=="__main__":main()
