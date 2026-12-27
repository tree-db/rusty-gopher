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
use std::os::unix::ffi::OsStrExt;
type Child=DerivedHandle<hand_operations::Database,hand_operations::Cursor>;
fn fail(label:&str)->!{eprintln!("unproved fresh real KeyCopy state: {label}");std::process::exit(1)}
fn success<T>(o:Outcome<T,RootRole>,label:&str)->T{match o{Outcome::Success(v)=>v,_=>fail(label)}}
fn policy()->ReceiverErrorPolicy<RootRole>{ReceiverErrorPolicy{nil:None,retired:None}}
fn check_live(child:&Child,key:&[u8]){
    let actual=success(checked_derived_read(child,policy(),policy(),|db,c|{
        match hand_operations::unsafe_key(db,c){
            Outcome::Success(Some(view))=>{
                let mut value=Vec::new();
                for i in 0..view.len(){match view.get(i){Some(b)=>value.push(b),None=>fail("view extent")}}
                Outcome::Success(value)
            }
            _=>fail("live original hand key snapshot"),
        }
    }),"sample current key");
    if actual.as_slice()!=key{fail("different independently observed live key")}
}
fn text(s:&Slice<u8>)->String{String::from_utf8(s.to_vec()).unwrap_or_else(|_|fail("synthetic copied key encoding"))}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();
    if args.len()!=2{fail("argument count")}
    let parent=new_local_resource(success(hand_operations::open_fields(args[1].as_os_str().as_bytes(),0,true,false),"open"));
    let child=success(construct_derived_resource(&parent,policy(),|db|hand_operations::iterator(db,Some(b"alpha/0000"),Some(b"alpha/0002"))),"cursor");
    check_live(&child,b"alpha/0000");
    let first=original_iterator::invoke_key_copy(child.clone(),Slice::default());
    if first.is_nil()||text(&first)!="alpha/0000"||first.len()!=10||first.cap()!=16{fail("nil copy")}
    eprintln!("nil {} {} {}",text(&first),first.len(),first.cap());
    let dst=Slice::make(3,24);
    let full=dst.view(None,Some(24),None);
    for i in 0..24{full.set(i,0xa5)}
    let reused=original_iterator::invoke_key_copy(child.clone(),dst.clone());
    if reused.is_nil()||dst.len()!=3||dst.cap()!=24||reused.len()!=10||reused.cap()!=24||
        !reused.index_place(0).address().same(&dst.index_place(0).address())||text(&reused)!="alpha/0000"||
        (10..24).any(|i|full.get(i)!=0xa5){fail("adequate backing reuse")}
    eprintln!("reuse {} {} {} {} {} {}",text(&reused),reused.len(),reused.cap(),dst.len(),dst.cap(),full.get(23));
    reused.set(0,b'X');
    if dst.get(0)!=b'X'||first.get(0)!=b'a'||full.get(23)!=0xa5{fail("caller alias")}
    eprintln!("alias {} {} {} {}",text(&reused),text(&first),dst.get(0),full.get(23));
    success(checked_derived_write(&child,policy(),policy(),hand_operations::next),"move");
    check_live(&child,b"alpha/0001");
    let next=original_iterator::invoke_key_copy(child.clone(),Slice::default());
    if next.is_nil()||text(&next)!="alpha/0001"||next.len()!=10||next.cap()!=16||text(&first)!="alpha/0000"||
        text(&reused)!="Xlpha/0000"||dst.get(0)!=b'X'||full.get(23)!=0xa5{fail("saved copy after move")}
    eprintln!("move {} {} {} {} {} {} {}",text(&next),next.len(),next.cap(),text(&first),text(&reused),dst.get(0),full.get(23));
}
