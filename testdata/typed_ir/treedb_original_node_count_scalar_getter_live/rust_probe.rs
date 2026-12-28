#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::@RECORD@ as Node;
use std::io::Write;
fn node_view(data:Slice<u8>) -> Node{
    // Explicit hand constructor boundary identical to original NewNodeView
    // on these checked input descriptors; the Count body itself is generated.
    let mut node=Node::default();
    node.f_0_g_data=data.clone();
    if data.len()>=16{
        let bytes=data.to_vec();
        node.f_2_g_ptype=u16::from_le_bytes([bytes[12],bytes[13]])&0x003f;
        node.f_1_g_count=u16::from_le_bytes([bytes[14],bytes[15]]);
    }
    node
}
fn check(out:&mut Vec<u8>,n:Ptr<Node>,want:u16){
    let before=n.deref_place().load();
    let descriptor=(before.f_0_g_data.is_nil(),before.f_0_g_data.len(),before.f_0_g_data.cap(),before.f_0_g_data.to_vec());
    let got=root::@METHOD@(n.clone());
    let after=n.deref_place().load();
    assert_eq!(got,want);
    assert_eq!(before.f_1_g_count,after.f_1_g_count);
    assert_eq!(before.f_2_g_ptype,after.f_2_g_ptype);
    assert_eq!(descriptor,(after.f_0_g_data.is_nil(),after.f_0_g_data.len(),after.f_0_g_data.cap(),after.f_0_g_data.to_vec()));
    let bytes=got.to_le_bytes();out.extend_from_slice(&[0,bytes[0],bytes[1]]);
}
fn change(n:&Ptr<Node>,count:u16){
    let mut v=n.deref_place().load();v.f_1_g_count=count;n.deref_place().store(v);
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),3);
    let page=std::fs::read(&args[1]).unwrap();assert_eq!(page.len(),4096);
    let scratch=Slice::literal(page.clone());
    let a=Ptr::new(node_view(scratch.clone()));let alias=a.clone();let b=Ptr::new(a.deref_place().load());
    let mut out=Vec::with_capacity(45);
    check(&mut out,a.clone(),160);check(&mut out,alias.clone(),160);check(&mut out,b.clone(),160);
    assert!(a.same(&alias)&&!a.same(&b));
    scratch.set(14,0x34);scratch.set(15,0x12);
    check(&mut out,a.clone(),160);check(&mut out,b.clone(),160);
    check(&mut out,Ptr::new(node_view(scratch.clone())),0x1234);
    change(&a,7);check(&mut out,a.clone(),7);check(&mut out,alias.clone(),7);check(&mut out,b.clone(),160);
    change(&a,65535);check(&mut out,a.clone(),65535);
    change(&a,0);check(&mut out,a.clone(),0);
    check(&mut out,Ptr::new(node_view(scratch.view(Some(0),Some(1),None))),0);
    check(&mut out,Ptr::new(node_view(Slice::default())),0);
    check(&mut out,Ptr::new(node_view(Slice::make(0,0))),0);
    std::panic::set_hook(Box::new(|_|{}));
    let caught=std::panic::catch_unwind(||root::@METHOD@(Ptr::default())).is_err();
    assert!(caught);out.extend_from_slice(&[1,0,0]);
    assert_eq!(out.len(),45);
    let mut expected=page.clone();expected[14]=0x34;expected[15]=0x12;
    assert_eq!(scratch.to_vec(),expected);
    assert_eq!(std::fs::read(&args[1]).unwrap(),page);
    let file=std::fs::OpenOptions::new().write(true).create_new(true).open(&args[2]).unwrap();
    let mut file=file;file.write_all(&out).unwrap();file.sync_all().unwrap();
}
