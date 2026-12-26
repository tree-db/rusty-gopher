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
    let absent:OwnerHandle=OwnerHandle::default();
    let before=neutral_hand::audit_counts();
    let (val,err)=owner_get(absent,Slice::literal(b"n1".to_vec()));
    check_lookup(before,0);observe("nil-owner",val,err);
    let view:OwnerHandle=new_local_resource(neutral_hand::construct_owner(1));
    let owner:OwnerHandle=new_local_resource(neutral_hand::construct_owner(1));
    eprintln!("open {} {}",!owner.is_nil(),true);
    probe("nil-key",Slice::default(),&view,&owner);
    probe("empty-key",Slice::literal(Vec::new()),&view,&owner);
    for key in ["n0","n1","n7","n8","n9","n15","n16","n17","n31","n32","n33","n32759","n32760","n32761",
        "missing","tombstone","other"]{
        probe(key,Slice::literal(key.as_bytes().to_vec()),&view,&owner);
    }
    let alias=owner.clone();
    eprintln!("close {}",retire(&owner));
    let before=neutral_hand::audit_counts();
    let (val,err)=owner_get(alias.clone(),Slice::literal(b"n1".to_vec()));
    check_lookup(before,0);observe("closed-alias",val,err);
    eprintln!("close-again {}",retire(&alias));
    assert_eq!(neutral_hand::audit_counts(),(2,1,57));
}
