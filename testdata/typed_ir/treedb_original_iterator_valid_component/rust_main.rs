mod go_memory;
mod go_native_local_resource;
mod go_native_readonly_snapshot;
mod go_native_owned_resource_lifecycle;
mod go_native_local_inventory;
mod codec;
mod vlog_read;
mod leaf_read;
mod root_read;
mod root_v1;
mod reader;
mod hand_operations;
mod observer_generated;

// This private component enum only satisfies the existing retained hand
// ABI. No source error identity is claimed or observed on this profile.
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
    eprintln!("unproved fresh real cursor state: {label}");
    std::process::exit(1)
}
fn success<T>(o:Outcome<T,RootRole>,label:&str)->T{
    match o{Outcome::Success(v)=>v,_=>fail(label)}
}
fn policy()->ReceiverErrorPolicy<RootRole>{ReceiverErrorPolicy{nil:None,retired:None}}
fn observe(child:&Child,label:&str,want:bool){
    let sampled=success(checked_derived_read(child,policy(),policy(),hand_operations::valid_observations),label);
    let generated=success(observer_generated::generated_iterator_valid(child),label);
    if sampled!=(want,true)||generated!=want{fail(label)}
    eprintln!("{label} {generated} {}",sampled.1);
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();
    if args.len()!=2{fail("argument count")}
    let parent=new_local_resource(success(hand_operations::open_fields(args[1].as_os_str().as_bytes(),0,true,false),"open"));
    let start=b"alpha/0000";let end=b"alpha/0001";
    let child=success(construct_derived_resource(&parent,policy(),|db|hand_operations::iterator(db,Some(start),Some(end))),"iterator");
    observe(&child,"initial",true);
    success(checked_derived_write(&child,policy(),policy(),|db,c|hand_operations::seek(db,c,Some(end))),"seek upper");
    observe(&child,"upper",false);
    success(checked_derived_write(&child,policy(),policy(),|db,c|hand_operations::seek(db,c,Some(start))),"seek start");
    observe(&child,"reseek",true);
}
