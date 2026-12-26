//! Explicit test-only neutral observation driver, not original Go main.
//! Calls the actual generated original-shaped nil GetAppend method and records
//! exact binary bytes, nil/len/cap, singleton identity and actual state counters.
use crate::go_memory::Slice;
use crate::go_native_local_resource::{new_local_resource,with_local_resource_projected_ref};
use crate::neutral_bridge::{OwnerHandle,Error,get_append_nil,missing_error,other_error};
use crate::neutral_hand;
use std::io::{self,Write};

fn observe(owner:&OwnerHandle,label:&str,key:Slice<u8>){
    let (val,err)=get_append_nil(owner.clone(),key);
    let (lookups,pointer_reads)=with_local_resource_projected_ref(owner,|projected_owner|
        projected_owner.with_state(neutral_hand::counts).expect("actual same neutral reader state"))
        .expect("actual live neutral reader");
    let mut out=io::stderr().lock();
    writeln!(out,"{} {} {} {} {} {} {} {} {}",label,val.is_nil(),val.len(),val.cap(),
        err.go_equal(&Error::default()).expect("actual nil error equality"),
        err.go_equal(&missing_error()).expect("actual source Missing identity"),
        err.go_equal(&other_error()).expect("actual source Other identity"),
        lookups,pointer_reads).unwrap();
    let bytes:Vec<u8>=(0..val.len()).map(|i|val.get(i)).collect();
    out.write_all(b"raw ").unwrap();out.write_all(&bytes).unwrap();out.write_all(b"\n").unwrap();
}
pub(crate) fn run(){
    let owner:OwnerHandle=new_local_resource(neutral_hand::construct_owner());
    observe(&owner,"nil-key",Slice::default());
    observe(&owner,"empty-key",Slice::literal(Vec::new()));
    for key in ["direct","direct-empty","fallback","fallback-empty","ptr","tomb","missing","other"]{
        observe(&owner,key,Slice::literal(key.as_bytes().to_vec()));
    }
    observe(&owner,"binary-hit",Slice::literal(vec![255,0]));
    observe(&owner,"binary-reversed-miss",Slice::literal(vec![0,255]));
    let counts=with_local_resource_projected_ref(&owner,|p|p.with_state(neutral_hand::counts).expect("actual neutral state"))
        .expect("actual live neutral reader");
    assert_eq!(counts,(12,1));
}
