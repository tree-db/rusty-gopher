mod go_memory;
mod root;
use go_memory::Slice;
use std::panic::{catch_unwind, AssertUnwindSafe};

fn main() {
    // The comparison is only normal value vs caught panic, not the
    // panic's textual message or Go runtime identity.
    std::panic::set_hook(Box::new(|_|{}));
    let raw=Slice::literal(vec![0xaau8,0x12,0x34,0xff,0x80,0x01]);
    let cases:Vec<(&str,Slice<u8>,i64)>=vec![
        ("whole-first",raw.clone(),0),("whole-middle",raw.clone(),1),("whole-high",raw.clone(),3),("whole-last-pair",raw.clone(),4),
        ("shifted-view",raw.view(Some(1),Some(5),Some(6)),1),("zero-word",Slice::literal(vec![0,0]),0),("max-word",Slice::literal(vec![255,255]),0),
        ("nil",Slice::default(),0),("allocated-empty",Slice::literal(vec![]),0),("short",Slice::literal(vec![7]),0),
        ("cap-tail",raw.view(None,Some(1),None),0),("negative",raw.clone(),-1),("last-only",raw.clone(),5),("equal-length",raw.clone(),6),
        ("max-int",raw.clone(),i64::MAX),("min-int",raw.clone(),i64::MIN),
        ("after-panics",raw.clone(),1),
    ];
    for (name,b,off) in cases {
        let result=catch_unwind(AssertUnwindSafe(||root::s_1_g_getUint16LEAt(b.clone(),off)));
        let (value,bad)=match result {Ok(v)=>(v,false),Err(_)=>(0,true)};
        eprintln!("{}\t{}\t{}\t{}\t{}\t{}\t{:04x}",name,off,b.is_nil(),b.len(),b.cap(),bad,value);
    }
}
