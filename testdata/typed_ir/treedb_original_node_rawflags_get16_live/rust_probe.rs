#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_root_cut_abi;
mod get16_root;
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::@RECORD@ as Node;
use std::io::Write;
thread_local!{static CUTS:std::cell::Cell<usize>=const {std::cell::Cell::new(0)};}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
    fn @CUT@(data:Slice<u8>,offset:i64)->u16{
        assert_eq!(offset,12);
        CUTS.with(|count|count.set(count.get()+1));
        get16_root::s_1_g_getUint16At(data,offset)
    }
}
fn node_view(data:Slice<u8>)->Node{
    // Explicit hand constructor only; both rawFlags and the entered
    // get16 cut body are the independently qualified generated originals.
    let mut node=Node::default();
    node.f_0_g_data=data.clone();
    if data.len()>=16{
        let bytes=data.to_vec();
        node.f_2_g_ptype=u16::from_le_bytes([bytes[12],bytes[13]])&0x003f;
        node.f_1_g_count=u16::from_le_bytes([bytes[14],bytes[15]]);
    }
    node
}
fn check(out:&mut Vec<u8>,n:Ptr<Node>,want:u16,trap:bool){
    let previous=if n.is_nil(){None}else{let v=n.deref_place().load();
        Some((v.f_1_g_count,v.f_2_g_ptype,v.f_0_g_data.is_nil(),v.f_0_g_data.len(),v.f_0_g_data.cap(),v.f_0_g_data.to_vec()))};
    let (caught,got)=if trap{
        match std::panic::catch_unwind(std::panic::AssertUnwindSafe(||root::@METHOD@::<Cuts>(n.clone()))){
            Ok(v)=>(false,v),Err(_)=>(true,0u16)}
    }else{(false,root::@METHOD@::<Cuts>(n.clone()))};
    assert_eq!((caught,got),(trap,want));
    if let Some(saved)=previous{
        let v=n.deref_place().load();
        assert_eq!(saved,(v.f_1_g_count,v.f_2_g_ptype,v.f_0_g_data.is_nil(),v.f_0_g_data.len(),v.f_0_g_data.cap(),v.f_0_g_data.to_vec()));
    }
    let bytes=got.to_le_bytes();out.extend_from_slice(&[u8::from(caught),bytes[0],bytes[1]]);
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),3);
    let page=std::fs::read(&args[1]).unwrap();assert_eq!(page.len(),4096);
    let scratch=Slice::literal(page.clone());let separate=Slice::literal(page.clone());
    let a=Ptr::new(node_view(scratch.clone()));let alias=a.clone();let b=Ptr::new(a.deref_place().load());
    let independent=Ptr::new(node_view(separate.clone()));
    let expected=u16::from_le_bytes([page[12],page[13]]);
    let mut out=Vec::with_capacity(45);
    std::panic::set_hook(Box::new(|_|{}));
    check(&mut out,a.clone(),expected,false);check(&mut out,alias.clone(),expected,false);
    check(&mut out,b.clone(),expected,false);check(&mut out,independent.clone(),expected,false);
    assert!(a.same(&alias)&&!a.same(&b)&&!a.same(&independent));
    let mut v=a.deref_place().load();v.f_1_g_count=65535;v.f_2_g_ptype=0;a.deref_place().store(v);
    check(&mut out,a.clone(),expected,false);
    scratch.set(12,0x34);scratch.set(13,0x12);
    check(&mut out,a.clone(),0x1234,false);check(&mut out,alias.clone(),0x1234,false);check(&mut out,b.clone(),0x1234,false);
    check(&mut out,independent.clone(),expected,false);
    let view=separate.view(Some(7),Some(23),Some(40));
    check(&mut out,Ptr::new(node_view(view)),u16::from_le_bytes([page[19],page[20]]),false);
    let exact=node_view(scratch.view(Some(0),Some(14),None));assert_eq!((exact.f_1_g_count,exact.f_2_g_ptype),(0,0));
    check(&mut out,Ptr::new(exact),0x1234,false);
    check(&mut out,Ptr::new(node_view(scratch.view(Some(0),Some(13),None))),0,true);
    check(&mut out,Ptr::new(node_view(Slice::default())),0,true);
    check(&mut out,Ptr::new(node_view(Slice::make(0,0))),0,true);
    check(&mut out,Ptr::default(),0,true);
    CUTS.with(|count|assert_eq!(count.get(),14));
    let mut final_page=page.clone();final_page[12]=0x34;final_page[13]=0x12;
    assert_eq!(scratch.to_vec(),final_page);assert_eq!(separate.to_vec(),page);
    assert_eq!(std::fs::read(&args[1]).unwrap(),page);assert_eq!(out.len(),45);
    let mut file=std::fs::OpenOptions::new().write(true).create_new(true).open(&args[2]).unwrap();
    file.write_all(&out).unwrap();file.sync_all().unwrap();
}
