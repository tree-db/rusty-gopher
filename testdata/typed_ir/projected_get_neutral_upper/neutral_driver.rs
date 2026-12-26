//! Explicit handwritten neutral observation driver, not original Go main.
//! Calls actual checked owner.Get/tree.Get and the same emitted nil-only
//! lower projection used by tree.Get. Records binary-safe raw bytes and
//! actual Go slice nil/len/cap, without a native expected input.
use crate::go_memory::Slice;
use crate::go_native_local_resource::{new_local_resource,take_local_resource_state};
use crate::neutral_bridge::{OwnerHandle,Error,lower_get_append_nil,tree_get,owner_get,
    closed_error,missing_error,other_error};
use crate::neutral_hand;
use std::io::{self,Write};

fn observe(label:&str,val:Slice<u8>,err:Error){
    let mut out=io::stderr().lock();
    writeln!(out,"{} {} {} {} {} {} {} {}",label,val.is_nil(),val.len(),val.cap(),
        err.go_equal(&Error::default()).expect("actual nil source error equality"),
        err.go_equal(&closed_error()).expect("actual closed source error equality"),
        err.go_equal(&missing_error()).expect("actual missing source error equality"),
        err.go_equal(&other_error()).expect("actual other source error equality")).unwrap();
    let bytes:Vec<u8>=(0..val.len()).map(|i|val.get(i)).collect();
    out.write_all(b"raw ").unwrap();out.write_all(&bytes).unwrap();out.write_all(b"\n").unwrap();
}
fn check_lookup(before:(usize,usize,usize),count:usize){
    assert_eq!(neutral_hand::audit_counts(),(before.0,before.1,before.2+count),
        "actual lower lookup audit");
}
fn probe(label:&str,key:Slice<u8>,view:&OwnerHandle,owner:&OwnerHandle){
    let before=neutral_hand::audit_counts();
    let (val,err)=lower_get_append_nil(view.clone(),key.clone());
    check_lookup(before,1);observe(&format!("{label}/lower"),val,err);
    let before=neutral_hand::audit_counts();
    let (val,err)=tree_get(view.clone(),key.clone());
    check_lookup(before,1);observe(&format!("{label}/tree"),val,err);
    let before=neutral_hand::audit_counts();
    let (val,err)=owner_get(owner.clone(),key);
    check_lookup(before,1);observe(&format!("{label}/owner"),val,err);
}
fn retire(owner:&OwnerHandle)->bool{
    if owner.is_nil(){return true;}
    if let Some(state)=take_local_resource_state(owner).expect("actual neutral monotone retire"){
        neutral_hand::retire_owner(state);
    }
    true
}
pub(crate) fn run(){
    assert_eq!(neutral_hand::audit_counts(),(0,0,0));
    if std::env::var_os("RG_PROJECTED_GET_NEUTRAL_UPPER_REFUSAL").is_some(){
        assert_eq!(std::env::var("RG_PROJECTED_GET_NEUTRAL_UPPER_REFUSAL").unwrap(),"1");
        let view:OwnerHandle=new_local_resource(neutral_hand::construct_owner(1));
        let before=neutral_hand::audit_counts();
        let previous=std::panic::take_hook();
        std::panic::set_hook(Box::new(|_|{}));
        let observed=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||{
            lower_get_append_nil(view.clone(),Slice::literal(b"n65537".to_vec()))
        }));
        std::panic::set_hook(previous);
        let payload=match observed{Err(payload)=>payload,Ok(_)=>panic!("unsupported max+1 unexpectedly returned")};
        let message=payload.downcast_ref::<&str>().copied().or_else(||payload.downcast_ref::<String>().map(String::as_str));
        assert_eq!(message,Some("unsupported projected lower bytes or byte budget"));
        check_lookup(before,1);
        assert!(retire(&view));
        assert_eq!(neutral_hand::audit_counts(),(1,1,1));
        eprintln!("max+1 explicitly refused");
        return;
    }
    let view:OwnerHandle=new_local_resource(neutral_hand::construct_owner(1));
    let owner:OwnerHandle=new_local_resource(neutral_hand::construct_owner(1));
    eprintln!("open {} {}",!owner.is_nil(),true);
    for key in ["n32768","n65535","n65536"]{
        probe(key,Slice::literal(key.as_bytes().to_vec()),&view,&owner);
    }
    eprintln!("close {}",retire(&owner));
    assert_eq!(neutral_hand::audit_counts(),(2,1,9));
}
