//! Explicit test-only neutral raw selected leaf and pointer provider.
//! Actual original GetAppend CFG and nil-byte-spread decisions remain generated.
use crate::go_native_owned_resource_lifecycle::Outcome;
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;
use std::{cell::Cell,sync::Arc};

pub(crate) struct State{owner:Arc<()>,lookups:Cell<usize>,pointer_reads:Cell<usize>}
pub(crate) fn construct_owner()->State{State{owner:Arc::new(()),lookups:Cell::new(0),pointer_reads:Cell::new(0)}}
pub(crate) fn counts(state:&State)->(usize,usize){(state.lookups.get(),state.pointer_reads.get())}

#[derive(Clone,Copy,Debug,PartialEq,Eq)]
pub(crate) struct RawOriginalValuePtr{pub(crate) offset:u64,pub(crate) length:u32,pub(crate) file_id:u32}
pub(crate) struct SelectedPointerWitness{owner:Arc<()>,key:Vec<u8>,ptr:RawOriginalValuePtr,maximum_value_bytes:usize}
pub(crate) enum LeafValueViewLookup{
    Missing{},
    Other,
    Tombstone{flags:u8,revision:u64},
    Inline{bytes:Vec<u8>,flags:u8,revision:u64,appended_direct:bool,value_nil:bool},
    Pointer{value_ptr:RawOriginalValuePtr,flags:u8,revision:u64,witness:SelectedPointerWitness},
}
const PTR:RawOriginalValuePtr=RawOriginalValuePtr{offset:1099511627785,length:17,file_id:23};
fn unsupported<T>()->Outcome<T,()>{Outcome::Unsupported(LocalResourceOperationFault::Unsupported("neutral checked selected pointer or value budget"))}
fn inline(raw:&[u8],revision:u64,appended_direct:bool,value_nil:bool,maximum:usize)->Outcome<LeafValueViewLookup,()>{
    if maximum==0||raw.len()>maximum{return unsupported();}
    // Deliberately different Rust allocation capacity; actual checked Go
    // nil-spread/default class must be computed by the generated adapter.
    let mut bytes=Vec::with_capacity(raw.len()+11);bytes.extend_from_slice(raw);
    Outcome::Success(LeafValueViewLookup::Inline{bytes,flags:0,revision,appended_direct,value_nil})
}
pub(crate) fn lookup_leaf_value_view(state:&State,key:Option<&[u8]>,maximum_value_bytes:usize)->Outcome<LeafValueViewLookup,()>{
    state.lookups.set(state.lookups.get().checked_add(1).expect("neutral lookup counter"));
    if maximum_value_bytes==0{return unsupported();}
    // Source distinguishes nil from nonnil empty before string conversion.
    let key=match key{Some(k)=>k,None=>return Outcome::Success(LeafValueViewLookup::Missing{})};
    match key{
        b""=>inline(&[],1,false,true,maximum_value_bytes),
        b"direct"=>inline(&[255,0,7],2,true,false,maximum_value_bytes),
        b"direct-empty"=>inline(&[],3,true,true,maximum_value_bytes),
        b"fallback"=>inline(&[9,0,255],4,false,false,maximum_value_bytes),
        b"fallback-empty"=>inline(&[],5,false,false,maximum_value_bytes),
        b"ptr"=>Outcome::Success(LeafValueViewLookup::Pointer{value_ptr:PTR,flags:1,revision:6,
            witness:SelectedPointerWitness{owner:Arc::clone(&state.owner),key:key.to_vec(),ptr:PTR,maximum_value_bytes}}),
        b"tomb"=>Outcome::Success(LeafValueViewLookup::Tombstone{flags:3,revision:7}),
        b"other"=>Outcome::Success(LeafValueViewLookup::Other),
        b"\xff\x00"=>inline(&[0,255],8,true,false,maximum_value_bytes),
        _=>Outcome::Success(LeafValueViewLookup::Missing{}),
    }
}
pub(crate) fn append_pointer_value_for_key_raw(state:&State,key:Option<&[u8]>,value_ptr:RawOriginalValuePtr,
    witness:SelectedPointerWitness,maximum_value_bytes:usize)->Outcome<Vec<u8>,()>{
    // The source-proved same receiver/key/pointer call is the only admitted
    // pointer effect. Adapter misuse is unsupported, not a fabricated Other.
    if !Arc::ptr_eq(&state.owner,&witness.owner)||key!=Some(witness.key.as_slice())
        ||key!=Some(&b"ptr"[..])||value_ptr!=PTR||value_ptr!=witness.ptr
        ||maximum_value_bytes!=witness.maximum_value_bytes||maximum_value_bytes<3{return unsupported();}
    state.pointer_reads.set(state.pointer_reads.get().checked_add(1).expect("neutral pointer counter"));
    let mut bytes=Vec::with_capacity(14);bytes.extend_from_slice(&[5,0,9]);
    Outcome::Success(bytes)
}
