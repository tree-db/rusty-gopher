//! Hand-authored neutral witness for compiler-generated resource wrappers.
//! The eight selected calls use actual generated_resource entrypoints.
//! The interface boxing, root resolution, child Read/Has/View/Copy witness
//! remain handwritten fixture-only, not generated Go ABI authority.
mod go_memory;
mod go_native_local_resource;
mod go_native_readonly_snapshot;
mod go_native_owned_resource_lifecycle;
mod hand_operations;
mod generated_resource;

use crate::go_memory::Slice;
use crate::generated_resource::{RootRole,Owner,Child};
use crate::hand_operations::Options;
use crate::go_native_owned_resource_lifecycle::*;
use crate::go_native_readonly_snapshot::materialize_readonly_view;
use std::rc::Rc;

 struct ErrorToken {message:&'static str}
type ErrRef=Rc<ErrorToken>;
struct Roots {closed:ErrRef,disabled:ErrRef}
impl Roots{
    fn new()->Self{Self{closed:Rc::new(ErrorToken{message:"roster closed"}),disabled:Rc::new(ErrorToken{message:"roster disabled"})}}
    fn resolve(&self,role:RootRole)->ErrRef{match role{RootRole::ErrClosed=>self.closed.clone(),RootRole::ErrDisabled=>self.disabled.clone()}}
    fn is(&self,error:&Option<ErrRef>,role:RootRole)->bool{
        error.as_ref().is_some_and(|e|Rc::ptr_eq(e,&self.resolve(role)))
    }
}
fn result<T>(o:Outcome<T,RootRole>,roots:&Roots)->Result<T,ErrRef>{
    match o{
        Outcome::Success(v)=>Ok(v),
        Outcome::SourceError(role)=>Err(roots.resolve(role)),
        Outcome::Unsupported(fault)=>panic!("explicit prototype unsupported fault: {fault:?}"),
    }
}
fn policy()->ReceiverErrorPolicy<RootRole>{ReceiverErrorPolicy{nil:Some(RootRole::ErrClosed),retired:Some(RootRole::ErrClosed)}}
type CursorOwner=Child;

/// Fixture-only concrete interface representation, not generated Go
/// interface boxing authority. The real binder must prove/deliver that.
#[derive(Clone)]
enum CursorInterface{RosterCursor(CursorOwner)}
impl CursorInterface{
    fn handle(&self)->&CursorOwner{match self{Self::RosterCursor(h)=>h}}
    fn same(&self,other:&Self)->bool{self.handle().same(other.handle())}
    fn is_concrete(&self)->bool{matches!(self,Self::RosterCursor(_))}
}
fn open(opts:Options,roots:&Roots)->(Owner,Option<ErrRef>){
    match result(generated_resource::open(opts),roots){
        Ok(h)=>(h,None),Err(e)=>(Owner::default(),Some(e))
    }
}
fn materialized(outcome:Outcome<OwnedBytes,RootRole>,roots:&Roots)->(Slice<u8>,Option<ErrRef>){
    match result(outcome,roots){
        Ok(bytes)=>(materialize_owned_bytes(bytes).unwrap(),None),
        Err(e)=>(Slice::default(),Some(e)),
    }
}
fn bool_result(outcome:Outcome<bool,RootRole>,roots:&Roots)->(bool,Option<ErrRef>){
    match result(outcome,roots){Ok(v)=>(v,None),Err(e)=>(false,Some(e))}
}
fn read(r:&Owner,index:i64,roots:&Roots)->(Slice<u8>,Option<ErrRef>){
    match result(generated_resource::read(r,index),roots){
        Ok(v)=>(v,None),Err(e)=>(Slice::default(),Some(e))
    }
}
fn has(r:&Owner,index:i64,roots:&Roots)->(bool,Option<ErrRef>){
    bool_result(generated_resource::has(r,index),roots)
}
fn cursor(r:&Owner,roots:&Roots)->(Option<CursorInterface>,Option<ErrRef>){
    match result(generated_resource::cursor(r),roots){
        Ok(c)=>(Some(CursorInterface::RosterCursor(c)),None),Err(e)=>(None,Some(e)),
    }
}
fn close(r:&Owner,roots:&Roots)->Option<ErrRef>{
    result(generated_resource::close(r),roots).err()
}
fn cursor_read(c:&CursorInterface,roots:&Roots)->(Slice<u8>,Option<ErrRef>){
    materialized(checked_derived_read(c.handle(),policy(),policy(),hand_operations::cursor_read),roots)
}
fn cursor_has(c:&CursorInterface,roots:&Roots)->(bool,Option<ErrRef>){
    bool_result(checked_derived_read(c.handle(),policy(),policy(),hand_operations::cursor_has),roots)
}
fn next(c:&CursorInterface,roots:&Roots)->Option<ErrRef>{
    result(generated_resource::next(c.handle()),roots).err()
}
fn seek(c:&CursorInterface,index:i64,roots:&Roots)->Option<ErrRef>{
    result(generated_resource::seek(c.handle(),index),roots).err()
}
fn view(c:&CursorInterface,roots:&Roots)->(Slice<u8>,Option<ErrRef>){
    let o=checked_derived_read(c.handle(),policy(),policy(),hand_operations::cursor_view);
    match result(o,roots){
        Ok(Some(v))=>(materialize_readonly_view(v),None),
        Ok(None)=>(Slice::default(),None),Err(e)=>(Slice::default(),Some(e)),
    }
}
// Explicit prototype mirror of ordinary Go Copy(dst). Source fixture checks
// the no-growth backing path; a real generated wrapper owns authenticated
// Go growth policy for any selected growing append. This prototype refuses
// unexpected growth rather than deriving capacity from Rust Vec.
fn copy(c:&CursorInterface,dst:Slice<u8>,roots:&Roots)->(Slice<u8>,Option<ErrRef>){
    let (v,e)=view(c,roots);
    if e.is_some()||v.is_nil(){return (Slice::default(),e);}
    (dst.view(Some(0),Some(0),None).append_slice(&v,|_,_|panic!("unqualified prototype growth")),None)
}
fn close_cursor(c:&CursorInterface,roots:&Roots)->Option<ErrRef>{
    result(generated_resource::close_cursor(c.handle()),roots).err()
}
fn main(){
    let roots=Roots::new();
    let (bad,bad_err)=open(Options{seed:0,enabled:false},&roots);
    eprintln!("disabled {} {} {}",bad.is_nil(),roots.is(&bad_err,RootRole::ErrDisabled),roots.is(&bad_err,RootRole::ErrClosed));
    let nil:Owner=Owner::default();let(_,nil_read_err)=read(&nil,0,&roots);
    eprintln!("nil-owner {} {}",close(&nil,&roots).is_none(),roots.is(&nil_read_err,RootRole::ErrClosed));

    let(a,a_err)=open(Options{seed:17,enabled:true},&roots);
    let(b,b_err)=open(Options{seed:29,enabled:true},&roots);let alias=a.clone();
    eprintln!("owners {} {} {} {}",a_err.is_none(),b_err.is_none(),a.same(&alias),a.same(&b));
    let(first,first_err)=read(&alias,0,&roots);
    eprintln!("first {} {} {} {} {}",first_err.is_none(),!first.is_nil(),first.len(),first.get(0),first.get(1));
    first.set(0,99);let(again,again_err)=read(&a,0,&roots);
    eprintln!("fresh {} {} {}",again_err.is_none(),again.get(0),first.index_place(0).address().same(&again.index_place(0).address()));
    let(empty,empty_err)=read(&a,1,&roots);let(missing,missing_err)=read(&a,9,&roots);
    let(h1,h1_err)=has(&a,1,&roots);let(h9,h9_err)=has(&a,9,&roots);
    eprintln!("empty-missing {} {} {} {} {} {} {} {} {}",empty_err.is_none(),!empty.is_nil(),empty.len(),missing_err.is_none(),missing.is_nil(),h1,h1_err.is_none(),h9,h9_err.is_none());

    let(c,c_err)=cursor(&a,&roots);let(d,d_err)=cursor(&a,&roots);
    let c=c.unwrap();let d=d.unwrap();let c_alias=c.clone();
    eprintln!("cursors {} {} {} {} {}",c_err.is_none(),d_err.is_none(),c.same(&c_alias),c.same(&d),c.is_concrete());
    {
        let(v,e)=view(&c,&roots);
        eprintln!("view {} {} {}",e.is_none(),!v.is_nil(),v.get(0));
    }
    let dst=Slice::<u8>::make(0,8);let backing=dst.view(Some(0),Some(8),None);
    let(out,out_err)=copy(&c,dst,&roots);
    eprintln!("copy {} {} {} {} {} {}",out_err.is_none(),out.len(),out.cap(),out.get(0),out.get(1),out.index_place(0).address().same(&backing.index_place(0).address()));
    let next_err=next(&c_alias,&roots);let(current,current_err)=cursor_read(&c,&roots);let(other,other_err)=cursor_read(&d,&roots);
    eprintln!("next {} {} {} {} {} {}",next_err.is_none(),current_err.is_none(),!current.is_nil(),current.len(),other_err.is_none(),other.get(0));
    let seek_err=seek(&c,2,&roots);let(last,last_err)=cursor_read(&c,&roots);
    eprintln!("seek {} {} {}",seek_err.is_none(),last_err.is_none(),last.get(0));
    let seek_miss=seek(&c,99,&roots);let(no,no_err)=cursor_has(&c,&roots);let(no_read,no_read_err)=cursor_read(&c,&roots);
    eprintln!("cursor-miss {} {} {} {} {}",seek_miss.is_none(),no,no_err.is_none(),no_read.is_nil(),no_read_err.is_none());

    let close_a=close(&a,&roots);let close_alias=close(&alias,&roots);
    let(_,parent_read_err)=read(&alias,0,&roots);let(_,cursor_read_err)=cursor_read(&c,&roots);
    let(closed_cursor,closed_cursor_err)=cursor(&alias,&roots);
    eprintln!("retired {} {} {} {} {} {}",close_a.is_none(),close_alias.is_none(),roots.is(&parent_read_err,RootRole::ErrClosed),roots.is(&cursor_read_err,RootRole::ErrClosed),closed_cursor.is_none(),roots.is(&closed_cursor_err,RootRole::ErrClosed));
    eprintln!("close-cursor {} {} {}",close_cursor(&c,&roots).is_none(),close_cursor(&c_alias,&roots).is_none(),close_cursor(&d,&roots).is_none());
    let(remaining,remaining_err)=read(&b,0,&roots);
    eprintln!("independent {} {} {}",remaining_err.is_none(),remaining.get(0),close(&b,&roots).is_none());
    let same_text=Rc::new(ErrorToken{message:"roster closed"});
    assert_eq!(same_text.message,roots.closed.message);
    eprintln!("root-identity {}",roots.is(&Some(same_text),RootRole::ErrClosed));
}
