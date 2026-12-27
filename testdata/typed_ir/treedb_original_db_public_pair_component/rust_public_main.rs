mod go_memory;
mod go_native_local_resource;
mod go_native_readonly_snapshot;
mod go_native_owned_resource_lifecycle;
mod go_native_visible_byte_input;
#[forbid(unsafe_code)] mod go_native_local_inventory;
#[forbid(unsafe_code)] mod codec;
#[forbid(unsafe_code)] mod vlog_read;
#[forbid(unsafe_code)] mod leaf_read;
#[forbid(unsafe_code)] mod root_read;
#[forbid(unsafe_code)] mod root_v1;
#[forbid(unsafe_code)] mod reader;
#[forbid(unsafe_code)] mod hand_operations;
#[path="go/readonly/readonly.rs"] mod original_readonly;
#[path="go/internal/tree/iterator.rs"] mod original_iterator;
#[path="go/cmd/rustygopher_source_author_valid/main.rs"] mod public_caller;
mod generated_resource {
    #[derive(Clone,Copy,Debug)] pub(crate) enum RootRole{ErrClosed}
}
use crate::generated_resource::RootRole;
use crate::go_memory::Slice;
use crate::go_native_local_resource::new_local_resource;
use crate::go_native_owned_resource_lifecycle::{Outcome,ReceiverErrorPolicy,checked_resource_read,checked_derived_read};
use crate::go_native_visible_byte_input::VisibleBytes;
use std::os::unix::ffi::OsStrExt;
type Child=original_readonly::Child;

fn fail(label:&str)->!{eprintln!("unproved fresh selected public caller state: {label}");std::process::exit(1)}
fn success<T>(o:Outcome<T,RootRole>,label:&str)->T{match o{Outcome::Success(v)=>v,_=>fail(label)}}
fn policy()->ReceiverErrorPolicy<RootRole>{ReceiverErrorPolicy{nil:None,retired:None}}
fn check_class(child:&Child,root:(u64,u16,u16)){
    let observed=success(checked_derived_read(child,policy(),policy(),|db,_|
        Outcome::Success(hand_operations::factory_root_class_observation(db))),"actual selected child owner class");
    if observed!=root{fail("different actual same-live-root class")}
}
fn print(label:&str,expected_first:&[u8],expected_second:&[u8],value:(bool,Slice<u8>,bool,Slice<u8>,bool,bool)){
    let (first,first_key,second,second_key,after,error_nil)=value;
    if !first||!second||first_key.is_nil()||second_key.is_nil()||first_key.to_vec().as_slice()!=expected_first||second_key.to_vec().as_slice()!=expected_second||
       first_key.len()!=10||second_key.len()!=10||first_key.cap()!=16||second_key.cap()!=16||after||!error_nil{
        fail("different checked public caller direction/copy/exhaustion")
    }
    if first_key.index_place(0).address().same(&second_key.index_place(0).address()){fail("same saved public copy allocation")}
    first_key.set(0,b'!');
    let independent=first_key.get(0)==b'!' && second_key.to_vec().as_slice()==expected_second;
    first_key.set(0,b'a');
    if !independent || first_key.to_vec().as_slice()!=expected_first || second_key.to_vec().as_slice()!=expected_second{fail("different saved-copy write independence")}
    let first_text=String::from_utf8(first_key.to_vec()).unwrap_or_else(|_|fail("synthetic owned key encoding"));
    let second_text=String::from_utf8(second_key.to_vec()).unwrap_or_else(|_|fail("synthetic owned key encoding"));
    eprintln!("{label} {first} {first_text} {} {} {second} {second_text} {} {} {after} {error_nil} {independent}",first_key.len(),first_key.cap(),second_key.len(),second_key.cap());
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();
    if args.len()!=2{fail("argument count")}
    let parent=new_local_resource(success(hand_operations::open_fields(args[1].as_os_str().as_bytes(),0,true,false),"open"));
    let root=success(checked_resource_read(&parent,policy(),|db|Outcome::Success(hand_operations::factory_root_class_observation(db))),"actual selected root");
    if root!=(9,0x9083,0x0003){fail("different selected physical root")}
    let start=VisibleBytes::NonNil(b"alpha/0001".to_vec());
    let end=VisibleBytes::NonNil(b"alpha/0003".to_vec());
    let forward=success(original_readonly::generated_iterator(&parent,&start,&end),"generated forward factory");
    let reverse=success(original_readonly::generated_reverse_iterator(&parent,&start,&end),"generated reverse factory");
    check_class(&forward,root);check_class(&reverse,root);
    if forward.same(&reverse){fail("distinct live original selected child handles")}
    eprintln!("distinct {}",!forward.same(&reverse));
    let f=public_caller::selected(forward);
    let r=public_caller::selected(reverse);
    print("forward",b"alpha/0001",b"alpha/0002",success(public_caller::observe_public(&f,original_iterator::QUALIFIED_BYTE_CLASSES),"checked forward public caller"));
    print("reverse",b"alpha/0002",b"alpha/0001",success(public_caller::observe_public(&r,original_iterator::QUALIFIED_BYTE_CLASSES),"checked reverse public caller"));
}
