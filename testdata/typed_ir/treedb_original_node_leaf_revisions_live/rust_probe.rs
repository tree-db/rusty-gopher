#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_callable;
mod go_memory_types;
mod go_root_cut_abi;
mod rawflags_cut_abi;
mod rawflags_root;
mod get16_root;
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::Record_4 as Node;
use std::io::Write;
thread_local!{
    static FLAGS_CALLS:std::cell::Cell<usize>=const {std::cell::Cell::new(0)};
    static GET16_CALLS:std::cell::Cell<usize>=const {std::cell::Cell::new(0)};
}
struct FlagsCuts;
impl rawflags_cut_abi::RootCuts for FlagsCuts{
    fn cut_4(data:Slice<u8>,offset:i64)->u16{
        assert_eq!(offset,12);
        GET16_CALLS.with(|count|count.set(count.get()+1));
        get16_root::s_1_g_getUint16At(data,offset)
    }
}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
    fn cut_4(receiver:Ptr<Node>)->u16{
        FLAGS_CALLS.with(|count|count.set(count.get()+1));
        rawflags_root::s_1_g_rawFlags::<FlagsCuts>(receiver)
    }
}
fn node_view(data:Slice<u8>)->Node{
    // Explicit hand constructor, not a generated root claim.
    let mut node=Node::default();
    node.f_0_g_data=data.clone();
    if data.len()>=16{
        let bytes=data.to_vec();
        node.f_2_g_ptype=u16::from_le_bytes([bytes[12],bytes[13]])&0x003f;
        node.f_1_g_count=u16::from_le_bytes([bytes[14],bytes[15]]);
    }
    node
}
fn raw(data:&[u8])->bool{u16::from_le_bytes([data[12],data[13]])&0x0040!=0}
fn set_ptype(n:&Ptr<Node>,ptype:u16){let mut v=n.deref_place().load();v.f_2_g_ptype=ptype;n.deref_place().store(v);}
fn check(out:&mut Vec<u8>,n:Ptr<Node>,want:bool,trap:bool){
    let expected_cut=if n.is_nil(){0}else if n.deref_place().load().f_2_g_ptype==4{1}else{0};
    let before_flags=FLAGS_CALLS.with(|c|c.get());let before_get16=GET16_CALLS.with(|c|c.get());
    let previous=if n.is_nil(){None}else{let v=n.deref_place().load();
        Some((v.f_1_g_count,v.f_2_g_ptype,v.f_0_g_data.is_nil(),v.f_0_g_data.len(),v.f_0_g_data.cap(),v.f_0_g_data.to_vec()))};
    let (caught,got)=if trap{
        match std::panic::catch_unwind(std::panic::AssertUnwindSafe(||root::s_1_g_leafEntryRevisions::<Cuts>(n.clone()))){
            Ok(v)=>(false,v),Err(_)=>(true,false)}
    }else{(false,root::s_1_g_leafEntryRevisions::<Cuts>(n.clone()))};
    assert_eq!((caught,got),(trap,want));
    assert_eq!(FLAGS_CALLS.with(|c|c.get())-before_flags,expected_cut);
    assert_eq!(GET16_CALLS.with(|c|c.get())-before_get16,expected_cut);
    if let Some(saved)=previous{
        let v=n.deref_place().load();
        assert_eq!(saved,(v.f_1_g_count,v.f_2_g_ptype,v.f_0_g_data.is_nil(),v.f_0_g_data.len(),v.f_0_g_data.cap(),v.f_0_g_data.to_vec()));
    }
    out.extend_from_slice(&[u8::from(caught),u8::from(got)]);
}
fn targeted(path:&std::ffi::OsStr){
    std::panic::set_hook(Box::new(|_|{}));
    let scratch=Slice::literal(vec![0u8;16]);scratch.set(12,0x44);
    let a=Ptr::new(node_view(scratch.clone()));let b=Ptr::new(a.deref_place().load());
    assert!(!a.same(&b));assert_eq!(a.deref_place().load().f_2_g_ptype,4);assert_eq!(b.deref_place().load().f_2_g_ptype,4);
    let mut out=Vec::with_capacity(24);
    check(&mut out,a.clone(),true,false);check(&mut out,b.clone(),true,false);
    scratch.set(12,0x04);check(&mut out,a.clone(),false,false);check(&mut out,b.clone(),false,false);
    scratch.set(12,0x44);set_ptype(&a,0);check(&mut out,a,false,false);
    let short=Ptr::new(node_view(scratch.view(Some(0),Some(13),None)));
    check(&mut out,short.clone(),false,false);set_ptype(&short,4);check(&mut out,short,false,true);
    let nil_data=Ptr::new(node_view(Slice::default()));check(&mut out,nil_data.clone(),false,false);set_ptype(&nil_data,4);check(&mut out,nil_data,false,true);
    let empty=Ptr::new(node_view(Slice::make(0,0)));check(&mut out,empty.clone(),false,false);set_ptype(&empty,4);check(&mut out,empty,false,true);
    check(&mut out,Ptr::default(),false,true);
    FLAGS_CALLS.with(|count|assert_eq!(count.get(),7));GET16_CALLS.with(|count|assert_eq!(count.get(),7));
    assert_eq!(scratch.get(12),0x44);assert_eq!(out.len(),24);
    let mut file=std::fs::OpenOptions::new().write(true).create_new(true).open(path).unwrap();
    file.write_all(&out).unwrap();file.sync_all().unwrap();
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),3);
    if args[1].as_os_str()==std::ffi::OsStr::new("--targeted"){targeted(args[2].as_os_str());return;}
    let page=std::fs::read(&args[1]).unwrap();assert_eq!(page.len(),4096);
    let scratch=Slice::literal(page.clone());let separate=Slice::literal(page.clone());
    let a=Ptr::new(node_view(scratch.clone()));let alias=a.clone();let b=Ptr::new(a.deref_place().load());
    let independent=Ptr::new(node_view(separate.clone()));
    assert!(a.same(&alias)&&!a.same(&b)&&!a.same(&independent));
    assert_eq!(a.deref_place().load().f_2_g_ptype,4);
    let initial=raw(&page);assert!(initial);let mut out=Vec::with_capacity(48);
    std::panic::set_hook(Box::new(|_|{}));
    check(&mut out,a.clone(),initial,false);check(&mut out,alias.clone(),initial,false);
    check(&mut out,b.clone(),initial,false);check(&mut out,independent.clone(),initial,false);
    let mut v=a.deref_place().load();v.f_1_g_count=65535;a.deref_place().store(v);
    check(&mut out,a.clone(),initial,false);
    set_ptype(&a,0);check(&mut out,a.clone(),false,false);
    scratch.set(12,0x44);scratch.set(13,0);
    check(&mut out,a.clone(),false,false);check(&mut out,alias.clone(),false,false);check(&mut out,b.clone(),true,false);
    scratch.set(12,0x40);set_ptype(&a,4);
    check(&mut out,a.clone(),true,false);check(&mut out,alias.clone(),true,false);
    check(&mut out,b.clone(),true,false);
    scratch.set(12,0x04);check(&mut out,a.clone(),false,false);check(&mut out,independent.clone(),initial,false);
    scratch.set(12,0x84);check(&mut out,a.clone(),false,false);
    let view=Ptr::new(node_view(separate.view(Some(7),Some(23),Some(40))));set_ptype(&view,4);
    check(&mut out,view,raw(&page[7..23]),false);
    scratch.set(12,0x44);
    let short=Ptr::new(node_view(scratch.view(Some(0),Some(13),None)));assert_eq!(short.deref_place().load().f_2_g_ptype,0);
    check(&mut out,short.clone(),false,false);set_ptype(&short,4);check(&mut out,short,false,true);
    let exact=Ptr::new(node_view(scratch.view(Some(0),Some(14),None)));assert_eq!(exact.deref_place().load().f_2_g_ptype,0);
    set_ptype(&exact,4);check(&mut out,exact,true,false);
    let nil_data=Ptr::new(node_view(Slice::default()));check(&mut out,nil_data.clone(),false,false);set_ptype(&nil_data,4);check(&mut out,nil_data,false,true);
    let empty=Ptr::new(node_view(Slice::make(0,0)));check(&mut out,empty.clone(),false,false);set_ptype(&empty,4);check(&mut out,empty,false,true);
    check(&mut out,Ptr::default(),false,true);
    FLAGS_CALLS.with(|count|assert_eq!(count.get(),17));GET16_CALLS.with(|count|assert_eq!(count.get(),17));
    let mut final_page=page.clone();final_page[12]=0x44;final_page[13]=0;
    assert_eq!(scratch.to_vec(),final_page);assert_eq!(separate.to_vec(),page);
    assert_eq!(std::fs::read(&args[1]).unwrap(),page);assert_eq!(out.len(),48);
    let mut file=std::fs::OpenOptions::new().write(true).create_new(true).open(&args[2]).unwrap();
    file.write_all(&out).unwrap();file.sync_all().unwrap();
}
