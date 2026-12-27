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
mod generated_resource {
    #[derive(Clone,Copy,Debug)] pub(crate) enum RootRole{ErrClosed}
}
use crate::generated_resource::RootRole;
use crate::go_native_local_resource::new_local_resource;
use crate::go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,checked_resource_read,checked_derived_read,checked_derived_write};
use crate::go_native_visible_byte_input::VisibleBytes;
use std::os::unix::ffi::OsStrExt;
type Child=DerivedHandle<hand_operations::Database,hand_operations::Cursor>;
fn fail(label:&str)->!{eprintln!("unproved fresh real factory state: {label}");std::process::exit(1)}
fn success<T>(o:Outcome<T,RootRole>,label:&str)->T{match o{Outcome::Success(v)=>v,_=>fail(label)}}
fn policy()->ReceiverErrorPolicy<RootRole>{ReceiverErrorPolicy{nil:None,retired:None}}
fn observe(child:&Child,key:&[u8],root:(u64,u16,u16))->String{
    let same_root=success(checked_derived_read(child,policy(),policy(),|db,_|
        Outcome::Success(hand_operations::factory_root_class_observation(db))),"same sampled owner class");
    if same_root!=root{fail("different actual live parent class receipt")}
    let sampled=success(checked_derived_read(child,policy(),policy(),hand_operations::valid_observations),"live status");
    if sampled!=(true,true){fail("different actual live factory cursor status")}
    let actual=success(checked_derived_read(child,policy(),policy(),|db,c|{
        match hand_operations::unsafe_key(db,c){
            Outcome::Success(Some(view))=>{
                let mut value=Vec::new();
                for i in 0..view.len(){match view.get(i){Some(b)=>value.push(b),None=>fail("actual key extent")}}
                Outcome::Success(value)
            }
            _=>fail("actual valid-only independent key observation"),
        }
    }),"sample current key");
    if actual.as_slice()!=key{fail("different actual independently observed key")}
    String::from_utf8(actual).unwrap_or_else(|_|fail("non-ASCII synthetic key"))
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();
    if args.len()!=2{fail("argument count")}
    let parent=new_local_resource(success(hand_operations::open_fields(args[1].as_os_str().as_bytes(),0,true,false),"open"));
    let root=success(checked_resource_read(&parent,policy(),|db|Outcome::Success(hand_operations::factory_root_class_observation(db))),"actual selected root receipt");
    if root!=(9,0x9083,0x0003){fail("different selected physical root class")}
    let forward=success(original_readonly::generated_iterator(&parent,&VisibleBytes::NonNil(b"alpha/0000".to_vec()),&VisibleBytes::NonNil(b"alpha/0003".to_vec())),"generated forward factory");
    let reverse=success(original_readonly::generated_reverse_iterator(&parent,&VisibleBytes::NonNil(b"alpha/0000".to_vec()),&VisibleBytes::NonNil(b"alpha/0003".to_vec())),"generated reverse factory");
    eprintln!("forward {} true",observe(&forward,b"alpha/0000",root));
    eprintln!("reverse {} true",observe(&reverse,b"alpha/0002",root));
    if forward.same(&reverse){fail("distinct live selected child identities")}
    eprintln!("distinct {}",!forward.same(&reverse));
    success(checked_derived_write(&forward,policy(),policy(),hand_operations::next),"forward move");
    eprintln!("forward-step {} {}",observe(&forward,b"alpha/0001",root),observe(&reverse,b"alpha/0002",root));
    success(checked_derived_write(&reverse,policy(),policy(),hand_operations::next),"reverse move");
    eprintln!("reverse-step {} {}",observe(&forward,b"alpha/0001",root),observe(&reverse,b"alpha/0001",root));
    let unbounded=success(original_readonly::generated_iterator(&parent,&VisibleBytes::Nil,&VisibleBytes::Nil),"generated nil bounds factory");
    eprintln!("nil-bounds {} true",observe(&unbounded,b"alpha/0000",root));
    let empty=success(original_readonly::generated_iterator(&parent,&VisibleBytes::Nil,&VisibleBytes::NonNil(Vec::new())),"generated empty upper factory");
    let sampled=success(checked_derived_read(&empty,policy(),policy(),hand_operations::valid_observations),"initial empty-domain status");
    if sampled!=(false,true){fail("different nonnil empty domain initial status")}
    eprintln!("empty-upper {} {}",sampled.0,sampled.1);
}
