//! Explicit neutral direct selected-pointer observer, not original Go main.
use crate::go_memory::Slice;
use crate::go_native_local_resource::{new_local_resource,with_local_resource_projected_ref};
use crate::neutral_bridge::{OwnerHandle,Error,pointer_append_nil,other_error};
use crate::neutral_hand::{self,RawOriginalValuePtr};
use std::io::{self,Write};

fn observe(owner:&OwnerHandle,label:&str,key:&[u8],offset:u64){
    let ptr=RawOriginalValuePtr{offset,length:17,file_id:23};
    let witness=with_local_resource_projected_ref(owner,|projected_owner|
        projected_owner.with_state(|state|neutral_hand::witness_for_selected_input(state,Some(key),ptr,65536))
            .expect("actual same neutral reader state").expect("exact direct selected pointer input"))
        .expect("actual live neutral reader");
    let (val,err)=pointer_append_nil(owner.clone(),Slice::literal(key.to_vec()),ptr,witness);
    let reads=with_local_resource_projected_ref(owner,|projected_owner|
        projected_owner.with_state(neutral_hand::counts).expect("actual same neutral reader state"))
        .expect("actual live neutral reader");
    let mut out=io::stderr().lock();
    writeln!(out,"{} {} {} {} {} {} {}",label,val.is_nil(),val.len(),val.cap(),
        err.go_equal(&Error::default()).expect("actual nil error equality"),
        err.go_equal(&other_error()).expect("actual original Other identity"),
        reads).unwrap();
    let raw:Vec<u8>=(0..val.len()).map(|i|val.get(i)).collect();
    out.write_all(b"raw ").unwrap();out.write_all(&raw).unwrap();out.write_all(b"\n").unwrap();
}
pub(crate) fn run(){
    let owner:OwnerHandle=new_local_resource(neutral_hand::construct_owner());
    observe(&owner,"found",&[255,0],1099511627785);
    observe(&owner,"empty",b"empty",88);
    observe(&owner,"other",b"error",99);
    let reads=with_local_resource_projected_ref(&owner,|p|
        p.with_state(neutral_hand::counts).expect("actual neutral state"))
        .expect("actual live neutral reader");
    assert_eq!(reads,3);
}
