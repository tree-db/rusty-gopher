mod go_memory;
mod go_native_local_resource;
mod go_native_readonly_snapshot;
mod go_native_owned_resource_lifecycle;
#[forbid(unsafe_code)]
mod go_native_local_inventory;
#[forbid(unsafe_code)]
mod codec;
#[forbid(unsafe_code)]
mod vlog_read;
#[forbid(unsafe_code)]
mod leaf_read;
#[forbid(unsafe_code)]
mod root_read;
#[forbid(unsafe_code)]
mod root_v1;
#[forbid(unsafe_code)]
mod reader;
#[forbid(unsafe_code)]
mod hand_operations;
#[path="go/internal/tree/iterator.rs"]
mod original_valid;

// The source role type is the checked original ErrClosed descriptor.
// No error identity/source startup/close parity is claimed by this pair.
mod generated_resource {
    #[derive(Clone,Copy,Debug)]
    pub(crate) enum RootRole { ErrClosed }
}
use crate::generated_resource::RootRole;
use crate::go_native_local_resource::new_local_resource;
use crate::go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,construct_derived_resource,checked_derived_read,checked_derived_write};
use std::os::unix::ffi::OsStrExt;

type Child=DerivedHandle<hand_operations::Database,hand_operations::Cursor>;
fn fail(label:&str)->!{
    eprintln!("unproved fresh real cursor pair state: {label}");
    std::process::exit(1)
}
fn success<T>(o:Outcome<T,RootRole>,label:&str)->T{
    match o{Outcome::Success(v)=>v,_=>fail(label)}
}
fn policy()->ReceiverErrorPolicy<RootRole>{ReceiverErrorPolicy{nil:None,retired:None}}
fn sample(child:&Child,label:&str,want:bool)->(bool,bool){
    let sampled=success(checked_derived_read(child,policy(),policy(),hand_operations::valid_observations),label);
    // Actual selected original generated Go counterpart and exact
    // caller-compatible bool boundary, never the retired hand Valid.
    let generated=original_valid::invoke(child.clone());
    if sampled!=(want,true)||generated!=want{fail(label)}
    (generated,sampled.1)
}
fn observe(left:&Child,right:&Child,label:&str,want_left:bool,want_right:bool){
    let (lv,lc)=sample(left,label,want_left);
    let (rv,rc)=sample(right,label,want_right);
    eprintln!("{label} {lv} {lc} {rv} {rc}");
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();
    if args.len()!=2{fail("argument count")}
    let parent=new_local_resource(success(hand_operations::open_fields(args[1].as_os_str().as_bytes(),0,true,false),"open"));
    let start=b"alpha/0000";let end=b"alpha/0001";
    let left=success(construct_derived_resource(&parent,policy(),|db|hand_operations::iterator(db,Some(start),Some(end))),"left");
    let right=success(construct_derived_resource(&parent,policy(),|db|hand_operations::iterator(db,Some(start),Some(end))),"right");
    // Both actual derived constructors take the exact same live parent.
    // Existing runtime captures that parent; these two identities must differ.
    if left.same(&right){fail("distinct live child handles")}
    observe(&left,&right,"initial",true,true);
    success(checked_derived_write(&left,policy(),policy(),hand_operations::next),"next left");
    observe(&left,&right,"next-left",false,true);
    success(checked_derived_write(&left,policy(),policy(),|db,c|hand_operations::seek(db,c,Some(start))),"seek left");
    observe(&left,&right,"seek-left",true,true);
    success(checked_derived_write(&right,policy(),policy(),hand_operations::next),"next right");
    observe(&left,&right,"next-right",true,false);
}
