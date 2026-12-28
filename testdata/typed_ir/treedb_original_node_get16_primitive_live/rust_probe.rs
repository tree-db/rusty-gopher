#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod root;
use go_memory::Slice;
use std::io::Write;
fn check(out:&mut Vec<u8>,whole:&Slice<u8>,page:&[u8],v:Slice<u8>,off:i64,trap:bool){
    let old_nil=v.is_nil();let old_len=v.len();let old_cap=v.cap();let old_visible=v.to_vec();
    let (caught,value)=if trap{
        match std::panic::catch_unwind(std::panic::AssertUnwindSafe(||root::@METHOD@(v.clone(),off))){
            Ok(value)=>(false,value),Err(_)=>(true,0u16)
        }
    }else{(false,root::@METHOD@(v.clone(),off))};
    assert_eq!(caught,trap);
    assert!(v.is_nil()==old_nil&&v.len()==old_len&&v.cap()==old_cap&&v.to_vec()==old_visible&&whole.to_vec()==page);
    let bytes=value.to_le_bytes();out.extend_from_slice(&[u8::from(caught),bytes[0],bytes[1],1]);
    out.extend_from_slice(&off.to_le_bytes());
    out.extend_from_slice(&u32::try_from(old_len).unwrap().to_le_bytes());
    out.extend_from_slice(&u32::try_from(old_cap).unwrap().to_le_bytes());
    out.push(u8::from(old_nil));
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),3);
    let page=std::fs::read(&args[1]).unwrap();assert_eq!(page.len(),4096);
    let whole=Slice::literal(page.clone());assert_eq!((whole.len(),whole.cap(),whole.is_nil()),(4096,4096,false));
    let mut out=Vec::with_capacity((4095+4+12)*21);
    // The host panic catcher is only a bounded observation of failure;
    // no source or runtime Go panic identity is claimed.
    std::panic::set_hook(Box::new(|_|{}));
    for i in 0..4095i64{check(&mut out,&whole,&page,whole.clone(),i,false)}
    let view=|lo:i64,hi:i64,max:Option<i64>|{
        let v=whole.view(Some(lo),Some(hi),max);
        assert!(!v.is_nil());assert_eq!((v.len(),v.cap()),(hi-lo,max.unwrap_or(4096)-lo));
        assert_eq!(v.to_vec().as_slice(),&page[lo as usize..hi as usize]);v
    };
    check(&mut out,&whole,&page,view(17,33,None),0,false);
    check(&mut out,&whole,&page,view(17,33,None),14,false);
    check(&mut out,&whole,&page,view(17,33,Some(64)),6,false);
    check(&mut out,&whole,&page,view(4094,4096,None),0,false);
    for off in [-1,4095,4096,i64::MAX,i64::MIN]{check(&mut out,&whole,&page,whole.clone(),off,true)}
    for off in [15,16,-1]{check(&mut out,&whole,&page,view(17,33,None),off,true)}
    check(&mut out,&whole,&page,view(17,33,Some(64)),15,true);
    check(&mut out,&whole,&page,Slice::default(),0,true);
    check(&mut out,&whole,&page,view(0,0,None),0,true);
    check(&mut out,&whole,&page,view(0,1,None),0,true);
    assert_eq!(out.len(),(4095+4+12)*21);
    let mut file=std::fs::OpenOptions::new().write(true).create_new(true).open(&args[2]).unwrap();
    file.write_all(&out).unwrap();file.sync_all().unwrap();
}
