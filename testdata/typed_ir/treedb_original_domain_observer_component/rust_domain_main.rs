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
#[path="go/cmd/rustygopher_source_author_valid/main.rs"] mod domain_caller;
mod generated_resource {
    #[derive(Clone,Copy,Debug)] pub(crate) enum RootRole{ErrClosed}
}
use crate::generated_resource::RootRole;
use crate::go_native_local_resource::new_local_resource;
use crate::go_native_owned_resource_lifecycle::{Outcome,ReceiverErrorPolicy,checked_resource_read,checked_derived_read,checked_derived_write};
use crate::go_native_visible_byte_input::VisibleBytes;
use std::os::unix::ffi::OsStrExt;
type Parent=original_readonly::Parent;
type Child=original_readonly::Child;
type SourceInput<'a>=Option<(&'a [u8],usize)>;

fn fail(label:&str)->!{eprintln!("unproved fresh selected concrete Domain state: {label}");std::process::exit(1)}
fn success<T>(o:Outcome<T,RootRole>,label:&str)->T{match o{Outcome::Success(v)=>v,_=>fail(label)}}
fn policy()->ReceiverErrorPolicy<RootRole>{ReceiverErrorPolicy{nil:None,retired:None}}
fn check_class(child:&Child,root:(u64,u16,u16)){
    let observed=success(checked_derived_read(child,policy(),policy(),|db,_|
        Outcome::Success(hand_operations::factory_root_class_observation(db))),"actual selected child owner class");
    if observed!=root{fail("different actual same-live-root class")}
}
fn visible(input:SourceInput<'_>)->VisibleBytes{
    match input{None=>VisibleBytes::Nil,Some((raw,_))=>VisibleBytes::NonNil(raw.to_vec())}
}
fn print(label:&str,child:&Child,receipt:&hand_operations::RetainedBoundInputReceipt,start:SourceInput<'_>,end:SourceInput<'_>){
    let (sn,sl,sc,s,en,el,ec,e)=success(domain_caller::generated_bounds_observer(child,receipt),"checked selected concrete Domain observer");
    fn exact(n:bool,len:i64,cap:i64,raw:&[u8],input:SourceInput<'_>)->bool{
        match input{
            None=>n&&len==0&&cap==0&&raw.is_empty(),
            Some((expected,source_cap))=>!n&&len==expected.len() as i64&&cap==source_cap as i64&&raw==expected,
        }
    }
    if !exact(sn,sl,sc,&s,start)||!exact(en,el,ec,&e,end){fail("different actual source-bound descriptor")}
    let s=String::from_utf8(s).unwrap_or_else(|_|fail("synthetic bound source string"));
    let e=String::from_utf8(e).unwrap_or_else(|_|fail("synthetic bound source string"));
    eprintln!("{label} {sn} {sl} {sc} {s:?} {en} {el} {ec} {e:?}");
}
fn check(parent:&Parent,root:(u64,u16,u16),label:&str,start:SourceInput<'_>,end:SourceInput<'_>,reverse:bool,expect_valid:bool){
    let supplied=success(hand_operations::exact_fresh_bound_input_receipt(start,end),"independent source input descriptor");
    let sv=visible(start);let ev=visible(end);
    let child=if reverse{
        success(original_readonly::generated_reverse_iterator(parent,&sv,&ev),"generated reverse factory")
    }else{
        success(original_readonly::generated_iterator(parent,&sv,&ev),"generated forward factory")
    };
    check_class(&child,root);
    if success(original_iterator::generated_iterator_valid(&child),"checked original Valid")!=expect_valid{fail("different actual live validity")}
    // A same-type receipt of other bytes cannot observe this actual child.
    let wrong=success(hand_operations::exact_fresh_bound_input_receipt(Some((b"other",5)),end),"adjacent source receipt");
    if !matches!(domain_caller::generated_bounds_observer(&child,&wrong),Outcome::Unsupported(_)){fail("accepted unrelated source input receipt")}
    print(&format!("{label}-before"),&child,&supplied,start,end);
    if expect_valid{
        success(checked_derived_write(&child,policy(),policy(),hand_operations::next),"selected live Next");
        print(&format!("{label}-after"),&child,&supplied,start,end);
    }
    // No descriptor escape or observation after cleanup.
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();if args.len()!=2{fail("argument count")}
    let parent=new_local_resource(success(hand_operations::open_fields(args[1].as_os_str().as_bytes(),0,true,false),"open"));
    let root=success(checked_resource_read(&parent,policy(),|db|Outcome::Success(hand_operations::factory_root_class_observation(db))),"actual selected root");
    if root!=(9,0x9083,0x0003){fail("different selected physical root")}
    if !matches!(hand_operations::exact_fresh_bound_input_receipt(Some((b"x",2)),None),Outcome::Unsupported(_)){fail("accepted unqualified extra source capacity")}
    // These are independently specified *input* Go slice header receipts
    // fixed by the exact prospective native fixture before it runs.
    // No expected observer output is passed to these receipt constructors.
    check(&parent,root,"nil",None,None,false,true);
    check(&parent,root,"empty-start",Some((b"",0)),Some((b"alpha/0002",10)),false,true);
    check(&parent,root,"reverse",Some((b"alpha/0001",10)),Some((b"alpha/0003",10)),true,true);
    check(&parent,root,"empty-end",None,Some((b"",0)),false,false);
}
