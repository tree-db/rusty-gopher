#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_callable;
mod go_memory_types;
mod go_root_cut_abi;
@EXTRA_RUNTIME@
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::@NODE@ as Node;
use go_root_cut_abi::{RootCuts,RootCutError};
use std::cell::{Cell,RefCell};

// Only one independently selected live receiver is active. If the
// actual emitted complete Node record is authenticated, both checked
// cut receiver fields are read on this same projected carrier.
thread_local!{
    static CONTEXT:RefCell<Option<Ptr<Node>>>=RefCell::new(None);
    static COUNTS:Cell<(usize,usize,usize,usize)>=Cell::new((0,0,0,0));
}
fn read16(data:Slice<u8>,offset:i64)->u16 {
    let _=data.get(offset+1);
    (data.get(offset) as u16)|((data.get(offset+1) as u16)<<8)
}
struct Cuts;
impl RootCuts for Cuts{
    fn @COUNT@(receiver:Ptr<Node>)->u16{
        COUNTS.with(|c|{let (a,b,d,e)=c.get();c.set((a+1,b,d,e));});
        CONTEXT.with(|slot|{let state=slot.borrow();let expected=state.as_ref().expect("selected caller state");
            assert!(receiver.same(expected));receiver.deref_place().load().f_1_g_count})
    }
    fn @REVISIONS@(receiver:Ptr<Node>)->bool{
        COUNTS.with(|c|{let (a,b,d,e)=c.get();c.set((a,b+1,d,e));});
        CONTEXT.with(|slot|{let state=slot.borrow();let expected=state.as_ref().expect("selected caller state");
            assert!(receiver.same(expected));let n=receiver.deref_place().load();if n.f_2_g_ptype!=4{return false}
            read16(n.f_0_g_data,12)&0x40!=0})
    }
    fn @GET16@(data:Slice<u8>,offset:i64)->u16{
        COUNTS.with(|c|{let (a,b,d,e)=c.get();c.set((a,b,d+1,e));});read16(data,offset)
    }
    fn @READ_ERROR@()->RootCutError{
        COUNTS.with(|c|{let (a,b,d,e)=c.get();c.set((a,b,d,e+1));});RootCutError::NonNil
    }
}
fn bytes(data:&Slice<u8>)->Vec<u8>{(0..data.len()).map(|i|data.get(i)).collect()}
fn hex(data:&[u8])->String{data.iter().map(|v|format!("{:02x}",v)).collect::<Vec<_>>().join("")}
fn write(data:&Slice<u8>,at:i64,v:u16){data.index_place(at).store(v as u8);data.index_place(at+1).store((v>>8) as u8)}
fn input(size:i64,flags:u16,count:u16,key:u16)->Slice<u8>{
    let data=Slice::literal(vec![0u8;size as usize]);
    for (at,v) in [(12,flags),(14,count),(16,key)]{if at+2<=size{write(&data,at,v)}}
    data
}
fn fresh(data:Slice<u8>)->Ptr<Node>{
    let (ptype,count)=if data.len()>=16{(read16(data.clone(),12)&0x003f,read16(data.clone(),14))}else{(0,0)};
    Ptr::new(Node{f_0_g_data:data,f_1_g_count:count,f_2_g_ptype:ptype,..Node::default()})
}
fn observe(label:&str,n:&Ptr<Node>,count:u16,ptype:u16,want_bad:bool,want:&str,want_counts:(usize,usize,usize,usize)){
    let original=n.deref_place().load().f_0_g_data;
    let prior=bytes(&original);let before=(original.is_nil(),original.len(),original.cap());
    // These are independently fixed caller inputs, not observations
    // from the native transcript or a claimed Go object layout.
    CONTEXT.with(|slot|{assert!(slot.borrow().is_none());*slot.borrow_mut()=Some(n.clone());});
    COUNTS.with(|c|c.set((0,0,0,0)));
    let err=root::@ROOT@::<Cuts>(n.clone());
    let q=n.deref_place().load();assert_eq!((q.f_1_g_count,q.f_2_g_ptype),(count,ptype));let data=q.f_0_g_data;
    let cache=format!("{}/{}/{}/{}/{}/{}/{}/{}",q.f_11_g_leafColPrefixMetaValid,q.f_12_g_leafColPrefixMetaCount,
        q.f_13_g_leafColPrefixValDirStart,q.f_14_g_leafColPrefixFlagsStart,q.f_15_g_leafColPrefixPrefixStart,
        q.f_16_g_leafColPrefixRevisionStart,q.f_17_g_leafColPrefixHeaderEnd,q.f_18_g_leafColPrefixKeysBlobBase);
    let actual=bytes(&data);
    let unchanged=before==(data.is_nil(),data.len(),data.cap())&&prior==actual;
    assert_eq!(cache,want);assert_eq!(!err.is_nil(),want_bad);assert!(unchanged);
    COUNTS.with(|c|assert_eq!(c.get(),want_counts));CONTEXT.with(|slot|{assert!(slot.borrow_mut().take().is_some());});
    eprintln!("{}\t{}/{}\t{}\t{}\t{}/{}/{}/{}\t{}",label,count,ptype,!err.is_nil(),cache,data.is_nil(),data.len(),data.cap(),hex(&actual),unchanged);
}
fn main(){
    let nil_node=fresh(Slice::default());
    observe("nil-zero",&nil_node,0,0,false,"true/0/16/16/16/16/16/0",(1,0,0,0));
    let zero=fresh(input(16,4,0,0));
    observe("allocated-zero",&zero,0,4,false,"true/0/16/16/16/16/16/16",(1,0,0,0));
    let live=fresh(input(64,4,2,40));
    observe("initial",&live,2,4,false,"true/2/20/24/26/30/30/40",(1,1,1,0));
    let data=live.deref_place().load().f_0_g_data;write(&data,12,0x44);write(&data,16,1);
    observe("same-count-reuse",&live,2,4,false,"true/2/20/24/26/30/30/40",(1,0,0,0));
    {let mut q=live.deref_place().load();q.f_1_g_count=3;live.deref_place().store(q);}
    write(&data,14,3);write(&data,16,60);
    observe("new-count-bad-keys",&live,3,4,true,"true/2/20/24/26/30/30/40",(1,1,1,1));
    write(&data,16,62);
    observe("new-count-repaired",&live,3,4,false,"true/3/22/28/31/37/61/62",(1,1,1,0));
    let mut q=live.deref_place().load();q.f_0_g_data=q.f_0_g_data.view(None,Some(20),None);live.deref_place().store(q);
    observe("same-count-short-reuse",&live,3,4,false,"true/3/22/28/31/37/61/62",(1,0,0,0));
    {let mut q=live.deref_place().load();q.f_1_g_count=0;live.deref_place().store(q);}
    write(&live.deref_place().load().f_0_g_data,14,0);
    observe("rearmed-zero",&live,0,4,false,"true/0/16/16/16/16/16/20",(1,0,0,0));
    let nonleaf=fresh(input(32,0x43,1,25));
    observe("nonleaf-revision-bit",&nonleaf,1,3,false,"true/1/18/20/21/23/23/25",(1,1,1,0));
    let short=fresh(input(29,4,2,29));
    observe("short-header",&short,2,4,true,"false/0/0/0/0/0/0/0",(1,1,0,1));
    let low=fresh(input(64,4,2,29));
    observe("keys-below",&low,2,4,true,"false/0/0/0/0/0/0/0",(1,1,1,1));
    let high=fresh(input(64,4,2,65));
    observe("keys-above",&high,2,4,true,"false/0/0/0/0/0/0/0",(1,1,1,1));
}
