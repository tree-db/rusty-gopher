//! Explicit neutral concrete appender test double, not an original database.
//! The selected pointer witness is private custody, never a Go value.
use crate::go_native_owned_resource_lifecycle::Outcome;
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;
use std::{cell::Cell,sync::Arc};

pub(crate) struct State{owner:Arc<()>,reads:Cell<usize>}
pub(crate) fn construct_owner()->State{State{owner:Arc::new(()),reads:Cell::new(0)}}
pub(crate) fn counts(state:&State)->usize{state.reads.get()}

#[derive(Clone,Copy,Debug,PartialEq,Eq)]
pub(crate) struct RawOriginalValuePtr{pub(crate) offset:u64,pub(crate) length:u32,pub(crate) file_id:u32}
pub(crate) struct SelectedPointerWitness{owner:Arc<()>,key:Vec<u8>,ptr:RawOriginalValuePtr,maximum_value_bytes:usize}
pub(crate) enum PointerAppendLookup{Found{bytes:Vec<u8>},Other}
fn unsupported<T>()->Outcome<T,()>{Outcome::Unsupported(LocalResourceOperationFault::Unsupported("neutral exact concrete pointer input or value budget"))}
fn selected_role(key:Option<&[u8]>,ptr:RawOriginalValuePtr)->Option<u8>{
    if ptr.length!=17||ptr.file_id!=23{return None;}
    match (key,ptr.offset){
        (Some(k),1099511627785) if k==[255,0]=>Some(1),
        (Some(k),88) if k==b"empty"=>Some(2),
        (Some(k),99) if k==b"error"=>Some(3),
        _=>None,
    }
}
// Explicit driver-selected direct pointer input, not a fabricated preceding
// tree lookup. One nonclone witness ties this to the same live owner.
pub(crate) fn witness_for_selected_input(state:&State,key:Option<&[u8]>,ptr:RawOriginalValuePtr,
    maximum_value_bytes:usize)->Option<SelectedPointerWitness>{
    if maximum_value_bytes!=65536||selected_role(key,ptr).is_none(){return None;}
    Some(SelectedPointerWitness{owner:Arc::clone(&state.owner),key:key?.to_vec(),ptr,maximum_value_bytes})
}
pub(crate) fn append_pointer_value_for_key_raw(state:&State,key:Option<&[u8]>,ptr:RawOriginalValuePtr,
    witness:SelectedPointerWitness,maximum_value_bytes:usize)->Outcome<PointerAppendLookup,()>{
    if !Arc::ptr_eq(&state.owner,&witness.owner)||key!=Some(witness.key.as_slice())||ptr!=witness.ptr
        ||maximum_value_bytes!=witness.maximum_value_bytes||maximum_value_bytes!=65536{return unsupported();}
    let role=match selected_role(key,ptr){Some(role)=>role,None=>return unsupported()};
    state.reads.set(state.reads.get().checked_add(1).expect("actual neutral concrete appender read count"));
    let raw:&[u8]=match role{1=>&[5,0,9],2=>&[],3=>return Outcome::Success(PointerAppendLookup::Other),_=>return unsupported()};
    if raw.len()>maximum_value_bytes{return unsupported();}
    // Rust allocation capacity is deliberately not the Go nil-spread cap.
    let mut bytes=Vec::with_capacity(raw.len()+11);bytes.extend_from_slice(raw);
    Outcome::Success(PointerAppendLookup::Found{bytes})
}
