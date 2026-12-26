// Isolated new timing driver for the exact preserved generated #1113
// runtime modules and source-derived public API wrappers. This file is
// not a transpiled original caller and is not installed in the source
// archive. Only the final old main call is replaced in a detached copy.
use crate::go_memory::Slice;
use crate::go_interface::{InterfaceValue,MethodKey};
use crate::go_native_local_resource::LocalResourceHandle;
use crate::hand_operations::Database;
use crate::go_memory_types::Record_16;
use crate::ir_pkg_54_g_readonly as api;
use std::time::Instant;

type Db = LocalResourceHandle<Database>;
type Bytes = Slice<u8>;
const FNV_OFFSET:u64=14695981039346656037;
const FNV_PRIME:u64=1099511628211;
const REPEATS:usize=5;
const SCAN_REPEATS:usize=20;
const RANGE_REPEATS:usize=40;

fn fnv(mut h:u64,raw:&[u8])->u64 {
    for &b in raw { h=(h^u64::from(b)).wrapping_mul(FNV_PRIME); }
    h
}
fn field(h:u64,raw:&[u8])->u64 { fnv(fnv(h,&(raw.len() as u64).to_le_bytes()),raw) }
fn record(mut h:u64,key:&[u8],val:&[u8],present:bool)->u64 {
    h=field(h,key);h=fnv(h,&[u8::from(present)]);field(h,val)
}
fn mini(raw:&Bytes)->u64 {
    let mut n=(raw.len() as u64)*257+u64::from(!raw.is_nil());
    if raw.len()>0 {
        n=n*257+u64::from(raw.get(0));n=n*257+u64::from(raw.get(raw.len()-1));
    }
    n
}
fn mix(h:u64,v:u64)->u64 {(h^v).wrapping_mul(FNV_PRIME)}
fn check(err:InterfaceValue) {assert!(err.is_nil(),"unexpected original API error")}
fn decode(s:&str)->Vec<u8> {
    assert!(s.len()%2==0);
    s.as_bytes().chunks_exact(2).map(|pair|{
        fn nibble(b:u8)->u8 {match b {b'0'..=b'9'=>b-b'0',b'a'..=b'f'=>b-b'a'+10,_=>panic!("invalid plan hex")}}
        (nibble(pair[0])<<4)|nibble(pair[1])
    }).collect()
}
fn plan(path:&str)->(Vec<Bytes>,Vec<Bytes>){
    let raw=std::fs::read_to_string(path).expect("key-only plan");
    let lines:Vec<_>=raw.split('\n').collect();
    assert_eq!(lines.len(),16386);
    assert_eq!(lines[0],"TREEDB_READONLY_BENCH_KEYS_V1");assert_eq!(lines[lines.len()-1],"");
    let mut hits=Vec::new();let mut misses=Vec::new();
    for line in &lines[1..lines.len()-1] {
        let (role,hex)=line.split_once('\t').expect("key record");
        let key=Bytes::literal(decode(hex));
        match role {"hit"=>hits.push(key),"miss"=>misses.push(key),_=>panic!("unknown key role")}
    }
    assert_eq!(hits.len(),8192);assert_eq!(misses.len(),8192);
    (hits,misses)
}
fn point(db:&Db,keys:&[Bytes],get:bool,full:bool)->(usize,u64) {
    let mut h=FNV_OFFSET;
    if get {
        for k in keys {
            let (v,e)=api::s_77_g_Get(db.clone(),k.clone());check(e);
            if full {h=record(h,&k.to_vec(),&v.to_vec(),!v.is_nil())}
            else {h=mix(h,mini(&v))}
        }
    } else {
        for k in keys {
            let (v,e)=api::s_82_g_Has(db.clone(),k.clone());check(e);
            if full {h=record(h,&k.to_vec(),&[],v)}
            else {h=mix(h,u64::from(v))}
        }
    }
    (keys.len(),h)
}
// Use the actual InterfaceValue boxed method table from original
// Iterator wrapper (keys 1 Close,2 Error,4 KeyCopy,5 Next,7 Valid,
// 9 ValueCopy), not a new hand shortcut around generated methods.
fn invoke<A:'static,R:'static>(it:&InterfaceValue,key:u32,args:A)->R {
    it.bind_method::<A,R>(MethodKey(key)).expect("actual cursor interface method").call(args)
}
fn scan(db:&Db,start:&Bytes,end:&Bytes,times:usize,full:bool)->(usize,u64) {
    let mut h=FNV_OFFSET;let mut n=0;
    for _ in 0..times {
        let (it,e)=api::s_102_g_Iterator(db.clone(),start.clone(),end.clone());check(e);
        while invoke::<(),bool>(&it,7,()) {
            let k=invoke::<(Bytes,),Bytes>(&it,4,(Bytes::default(),));
            let v=invoke::<(Bytes,),Bytes>(&it,9,(Bytes::default(),));
            if full {h=record(h,&k.to_vec(),&v.to_vec(),!v.is_nil())}
            else {h=mix(mix(h,mini(&k)),mini(&v))}
            n+=1;invoke::<(),()>(&it,5,());
        }
        check(invoke::<(),InterfaceValue>(&it,2,()));
        check(invoke::<(),InterfaceValue>(&it,1,()));
    }
    (n,h)
}
fn emit(verify:bool,name:&str,j:usize,n:usize,elapsed:u128,sink:u64,digest:u64) {
    let ns=u64::try_from(elapsed).expect("timing bound");
    println!("{}",serde_json::json!({
        "verify_checksums":verify,"workload":name,"repeat":j,
        "operations":n,"elapsed_ns":ns,"sink":sink,"digest":format!("{digest:016x}")
    }));
}
fn execute(verify:bool,hits:&[Bytes],misses:&[Bytes]) {
    let mut opts=Record_16::default();
    opts.f_0_g_Dir=b".".to_vec();opts.f_2_g_VerifyChecksums=verify;
    let (db,e)=api::s_73_g_Open(opts);check(e);assert!(!db.is_nil());
    for (name,keys,get) in [("get_hit",hits,true),("get_miss",misses,true),("has_hit",hits,false),("has_miss",misses,false)]{
        let (n,digest)=point(&db,keys,get,true);assert_eq!(n,keys.len());
        for j in 0..REPEATS {
            let start=Instant::now();
            let (count,sink)=point(&db,keys,get,false);
            let elapsed=start.elapsed().as_nanos();
            assert_eq!(count,n);assert!(elapsed>0);
            emit(verify,name,j,count,elapsed,sink,digest);
        }
    }
    for (name,start,end,times,rows) in [
        ("forward_full",Bytes::default(),Bytes::default(),SCAN_REPEATS,597),
        ("forward_beta_range",Bytes::literal(b"beta/".to_vec()),Bytes::literal(b"beta0".to_vec()),RANGE_REPEATS,199),
    ] {
        let (n,digest)=scan(&db,&start,&end,1,true);assert_eq!(n,rows);
        for j in 0..REPEATS {
            let now=Instant::now();
            let (count,sink)=scan(&db,&start,&end,times,false);
            let elapsed=now.elapsed().as_nanos();
            assert_eq!(count,rows*times);assert!(elapsed>0);
            emit(verify,name,j,count,elapsed,sink,digest);
        }
    }
    check(api::s_90_g_Close(db))
}
pub(crate) fn run() {
    let args:Vec<String>=std::env::args().collect();assert_eq!(args.len(),2);
    let(hits,misses)=plan(&args[1]);
    execute(true,&hits,&misses);execute(false,&hits,&misses);
}
