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
mod original_iterator;

mod generated_resource {
    #[derive(Clone,Copy,Debug)]
    pub(crate) enum RootRole { ErrClosed }
}
use crate::generated_resource::RootRole;
use crate::go_memory::Slice;
use crate::go_native_local_resource::new_local_resource;
use crate::go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,construct_derived_resource,checked_derived_read,checked_derived_write};
use sha2::{Digest,Sha256};
use std::os::unix::ffi::OsStrExt;
type Child=DerivedHandle<hand_operations::Database,hand_operations::Cursor>;
fn fail(label:&str)->!{eprintln!("unproved fresh real ValueCopy state: {label}");std::process::exit(1)}
fn success<T>(o:Outcome<T,RootRole>,label:&str)->T{match o{Outcome::Success(v)=>v,_=>fail(label)}}
fn policy()->ReceiverErrorPolicy<RootRole>{ReceiverErrorPolicy{nil:None,retired:None}}
fn observe(child:&Child,key:&[u8]){
    let sampled=success(checked_derived_read(child,policy(),policy(),hand_operations::valid_observations),"live status");
    if sampled!=(true,true){fail("different actual live value cursor status")}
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
    if actual.as_slice()!=key{fail("different independently observed live key")}
}
fn digest(s:&Slice<u8>)->String{
    let hash=Sha256::digest(s.to_vec());
    hash.iter().map(|v|format!("{:02x}",v)).collect::<Vec<_>>().join("")
}
fn move_next(child:&Child,key:&[u8]){
    success(checked_derived_write(child,policy(),policy(),hand_operations::next),"move");
    observe(child,key);
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();
    if args.len()!=2{fail("argument count")}
    let parent=new_local_resource(success(hand_operations::open_fields(args[1].as_os_str().as_bytes(),0,true,false),"open"));
    let child=success(construct_derived_resource(&parent,policy(),|db|hand_operations::iterator(db,Some(b"alpha/0000"),Some(b"alpha/0004"))),"cursor");
    let inline=b"inline-0-0";
    let compressed=b"compressible-alpha/-0001|".repeat(20);
    let random:Vec<u8>=(0..512).map(|j|((2*31+j*17)&0xff) as u8).collect();
    observe(&child,b"alpha/0000");
    let first=original_iterator::invoke_value_copy(child.clone(),Slice::default());
    if first.is_nil()||first.to_vec().as_slice()!=inline||first.len()!=10||first.cap()!=16{fail("inline nil copy")}
    observe(&child,b"alpha/0000");
    eprintln!("inline {} {} {}",first.len(),first.cap(),digest(&first));
    move_next(&child,b"alpha/0001");
    let second=original_iterator::invoke_value_copy(child.clone(),Slice::default());
    if second.is_nil()||second.to_vec()!=compressed||second.len()!=500||second.cap()!=512||first.to_vec().as_slice()!=inline{fail("compressed nil copy")}
    observe(&child,b"alpha/0001");
    eprintln!("compressed {} {} {}",second.len(),second.cap(),digest(&second));
    move_next(&child,b"alpha/0002");
    let dst=Slice::make(3,1024);let full=dst.view(None,Some(1024),None);
    for i in 0..1024{full.set(i,0xa5)}
    let reused=original_iterator::invoke_value_copy(child.clone(),dst.clone());
    if reused.is_nil()||reused.to_vec()!=random||reused.len()!=512||reused.cap()!=1024||dst.len()!=3||dst.cap()!=1024||
        !reused.index_place(0).address().same(&dst.index_place(0).address())||(512..1024).any(|i|full.get(i)!=0xa5){fail("pointer adequate destination")}
    observe(&child,b"alpha/0002");
    eprintln!("pointer {} {} {} {} {} {}",reused.len(),reused.cap(),dst.len(),dst.cap(),digest(&reused),full.get(1023));
    reused.set(0,0xab);
    let mut altered=random.clone();altered[0]=0xab;
    if dst.get(0)!=0xab||reused.to_vec()!=altered||first.to_vec().as_slice()!=inline||second.to_vec()!=compressed||full.get(1023)!=0xa5{
        fail("actual caller alias")
    }
    let independent=original_iterator::invoke_value_copy(child.clone(),Slice::default());
    if independent.is_nil()||independent.to_vec()!=random||independent.len()!=512||independent.cap()!=512{fail("caller copy aliases actual source value")}
    observe(&child,b"alpha/0002");
    eprintln!("alias {} {} {} {}",dst.get(0),full.get(1023),digest(&reused),digest(&independent));
    move_next(&child,b"alpha/0003");
    let nil_empty=original_iterator::invoke_value_copy(child.clone(),Slice::default());
    if !nil_empty.is_nil()||nil_empty.len()!=0||nil_empty.cap()!=0{fail("empty copy to nil")}
    let empty_dst=Slice::make(3,1024);let empty_full=empty_dst.view(None,Some(1024),None);
    for i in 0..1024{empty_full.set(i,0x5a)}
    let empty=original_iterator::invoke_value_copy(child.clone(),empty_dst.clone());
    let alias=if empty.is_nil(){
        if empty.len()!=0||empty.cap()!=0{fail("different nil empty descriptor")}
        false
    }else{
        if empty.len()!=0||empty.cap()!=1024{fail("different nonnil empty descriptor")}
        let alias=empty.view(None,Some(1024),None).index_place(0).address().same(&empty_dst.index_place(0).address());
        if !alias{fail("different empty reused backing")}
        alias
    };
    observe(&child,b"alpha/0003");
    if (0..1024).any(|i|empty_full.get(i)!=0x5a)||first.to_vec().as_slice()!=inline||second.to_vec()!=compressed||
        reused.to_vec()!=altered||independent.to_vec()!=random||dst.get(0)!=0xab||full.get(1023)!=0xa5{fail("saved copies after movement")}
    eprintln!("empty {} {} {} {} {} {} {}",nil_empty.is_nil(),empty.is_nil(),empty.len(),empty.cap(),alias,empty_full.get(0),empty_full.get(1023));
    eprintln!("saved {} {} {} {} {} {}",digest(&first),digest(&second),digest(&reused),digest(&independent),dst.get(0),full.get(1023));
}
