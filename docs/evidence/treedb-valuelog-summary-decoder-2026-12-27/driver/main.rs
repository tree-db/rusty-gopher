#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
extern crate decoder_types_runtime;
extern crate reset_adapter;
use decoder_types_runtime::{decoder,go_root_observation_abi::RootCuts};
use decoder_types_runtime::go_memory::{Slice,Ptr};
use decoder_types_runtime::go_memory_types::{Record_5 as Summary,Record_10 as Entry,Record_13 as ValuePtr};
use decoder_types_runtime::go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::rc::Rc;
type Marker=Rc<Vec<u8>>;
const ERROR_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x52474401),name:"*errors.errorString",comparable:true};
const ERROR:MethodKey=MethodKey(0x52474402);
fn error_value(text:Vec<u8>)->InterfaceValue{
 BoxBuilder::new(ERROR_TYPE,Rc::new(text),&[ERROR])
    .method(ERROR,|v:&Marker,():()|v.as_ref().clone())
    .comparable(|a,b|Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b)))
    .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
fn error_text(v:&InterfaceValue)->String{
 String::from_utf8(v.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(())).unwrap()
}
struct Cuts;
impl RootCuts for Cuts{
 fn cut_g_New_f0a5b47be176530d(arg0:Vec<u8>)->InterfaceValue{error_value(arg0)}
 fn cut_g_IsValueLogFileID_07ed25fb6190342a(arg0:u32)->bool{arg0&0x80000000!=0}
 fn cut_g_Checksum_cc3471f5aee664c0(arg0:Slice<u8>)->u32{
  let mut crc=0xffff_ffffu32;
  for i in 0..arg0.len(){
   crc^=u32::from(arg0.get(i));
   for _ in 0..8{crc=if crc&1!=0{(crc>>1)^0xedb8_8320}else{crc>>1};}
  }
  !crc
 }
 fn cut_g_Reset_fe1c0d8322a4883e(receiver:Ptr<Summary>){reset_adapter::method::s_1_g_Reset(receiver)}
}
fn point(p:&ValuePtr)->String{format!("{},{},{}",p.f_0_g_Offset,p.f_1_g_Length,p.f_2_g_FileID)}
fn ptr(o:u64,n:u32,f:u32)->ValuePtr{ValuePtr{f_0_g_Offset:o,f_1_g_Length:n,f_2_g_FileID:f}}
fn ent(sub:u8,p:Slice<ValuePtr>)->Entry{Entry{f_0_g_SubIndex:sub,f_1_g_Ptrs:p}}
fn desc<T:Clone+'static>(s:&Slice<T>,fmt:impl Fn(&T)->String)->String{
 let rows=(0..s.len()).map(|i|fmt(&s.get(i))).collect::<Vec<_>>();
 format!("{},{},{}[{}]",s.is_nil(),s.len(),s.cap(),rows.join(";"))
}
fn fmt_id(v:&u32)->String{v.to_string()}
fn fmt_entry(e:&Entry)->String{format!("{}{{{}}}",e.f_0_g_SubIndex,desc(&e.f_1_g_Ptrs,point))}
#[derive(Default)] struct Old{ids:Slice<u32>,entries:Slice<Entry>,arena:Slice<ValuePtr>,nested:Slice<ValuePtr>}
fn setup(mode:u8,persistent:&Ptr<Summary>)->(Ptr<Summary>,Old){
 if mode==4{return (Ptr::default(),Old::default())}
 if mode==1{return (persistent.clone(),Old::default())}
 if mode==0{return (Ptr::new(Summary::default()),Old::default())}
 if mode==5{return (Ptr::new(Summary{f_0_g_K:0,f_1_g_DistinctFileIDs:Slice::literal(vec![]),f_2_g_Entries:Slice::literal(vec![]),f_3_g_ptrArena:Slice::literal(vec![])}),Old::default())}
 if mode==2{
  let ids=Slice::literal(vec![9001,11,12,13,14,15,9002]);
  let arena=Slice::literal(vec![ptr(9001,91,901),ptr(10,1,101),ptr(20,2,102),ptr(30,3,103),ptr(40,4,104),ptr(50,5,105),ptr(60,6,106),ptr(9002,92,902)]);
  let entries=Slice::literal(vec![ent(90,Slice::default()),ent(7,arena.view(Some(1),Some(3),Some(4))),ent(8,arena.view(Some(3),Some(4),Some(5))),ent(9,Slice::default()),ent(91,arena.view(Some(6),Some(7),Some(8)))]);
  let s=Ptr::new(Summary{f_0_g_K:9,f_1_g_DistinctFileIDs:ids.view(Some(1),Some(3),Some(6)),f_2_g_Entries:entries.view(Some(1),Some(3),Some(4)),f_3_g_ptrArena:arena.view(Some(1),Some(3),Some(7))});
  let nested=entries.get(1).f_1_g_Ptrs;return (s,Old{ids,entries,arena,nested})
 }
 if mode==3{
  let ids=Slice::literal(vec![13]);let arena=Slice::literal(vec![ptr(500,5,500)]);let entries=Slice::literal(vec![ent(8,arena.view(Some(0),Some(1),Some(1)))]);
  let s=Ptr::new(Summary{f_0_g_K:9,f_1_g_DistinctFileIDs:ids.clone(),f_2_g_Entries:entries.clone(),f_3_g_ptrArena:arena.clone()});
  let nested=entries.get(0).f_1_g_Ptrs;return(s,Old{ids,entries,arena,nested})
 }
 panic!("different fixture mode")
}
fn state(label:&str,phase:&str,code:&str,text:&str,s:&Ptr<Summary>,old:&Old){
 let (a,b,c,d)=if s.is_nil(){("nil".to_string(),"-".to_string(),"-".to_string(),"-".to_string())}
 else{let q=s.deref_place().load();(q.f_0_g_K.to_string(),desc(&q.f_1_g_DistinctFileIDs,fmt_id),desc(&q.f_2_g_Entries,fmt_entry),desc(&q.f_3_g_ptrArena,point))};
 println!("{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}",label,phase,code,text,a,b,c,d,desc(&old.ids,fmt_id),desc(&old.entries,fmt_entry),desc(&old.arena,point),desc(&old.nested,point))
}
fn classify(err:&InterfaceValue,corrupt:&InterfaceValue)->(&'static str,String){
 if err.is_nil(){return("nil",String::new())}
 let text=error_text(err);
 if err.go_equal(corrupt).unwrap(){return("corrupt",text)}
 if text=="valuelog: nil summary dst"{return("fresh",text)}
 panic!("different actual error")
}
fn take<'a>(raw:&mut &'a [u8],n:usize)->&'a [u8]{assert!(n<=raw.len());let (head,tail)=raw.split_at(n);*raw=tail;head}
fn invoke(k:u8,plain:&[u8],s:&Ptr<Summary>,corrupt:&InterfaceValue)->InterfaceValue{
 decoder::s_1_g_decodeLeafValuePtrSummary::<Cuts>(k,Slice::literal(plain.to_vec()),s.clone(),corrupt.clone())
}
fn main(){
 let args=std::env::args_os().collect::<Vec<_>>();assert_eq!(args.len(),2);
 let bytes=std::fs::read(&args[1]).unwrap();assert!(bytes.len()<=65536&&bytes.len()>=4);
 let mut raw=bytes.as_slice();let count=u32::from_le_bytes(take(&mut raw,4).try_into().unwrap());assert_eq!(count,27);
 let persistent=Ptr::new(Summary::default());let corrupt=error_value(b"valuelog: corrupt record".to_vec());
 for _ in 0..count{
  let hdr=take(&mut raw,8);let label=std::str::from_utf8(take(&mut raw,usize::from(hdr[0]))).unwrap();
  let (mode,k,action)=(hdr[1],hdr[2],hdr[3]);let plain=take(&mut raw,u32::from_le_bytes(hdr[4..8].try_into().unwrap()) as usize);assert!(plain.len()<=2048);
  let(s,old)=setup(mode,&persistent);
  state(label,"before","-","",&s,&old);
  let err=invoke(k,plain,&s,&corrupt);let(code,text)=classify(&err,&corrupt);
  state(label,"after",code,&text,&s,&old);
  if action!=0{
   assert_eq!(code,"nil");assert!(!s.is_nil());let q=s.deref_place().load();assert!(q.f_3_g_ptrArena.len()>=3&&q.f_2_g_Entries.len()>0);
   let mut p=q.f_3_g_ptrArena.get(0);p.f_0_g_Offset=0x123456789abcdef0;q.f_3_g_ptrArena.set(0,p);
   let idx=if action==1{1}else{assert_eq!(action,2);0};let mut p=old.nested.get(idx);p.f_1_g_Length=77;old.nested.set(idx,p);
   let first=q.f_2_g_Entries.get(0).f_1_g_Ptrs;assert_eq!(first.len(),2);assert_eq!(first.cap(),2);
   let mut p=first.get(1);p.f_0_g_Offset=0x0fedcba987654321;first.set(1,p);
   assert_eq!(point(&first.get(0)),point(&q.f_3_g_ptrArena.get(0)));assert_eq!(point(&first.get(1)),point(&q.f_3_g_ptrArena.get(1)));
   state(label,"mutated",code,&text,&s,&old);
  }
  if mode==4{
   let other=invoke(k,plain,&s,&corrupt);
   assert_eq!(code,"fresh");assert!(!other.is_nil()&&!other.go_equal(&err).unwrap()&&!other.go_equal(&corrupt).unwrap());
   assert_eq!(error_text(&other),text);println!("{}|identity|true",label);
  }
 }
 assert!(raw.is_empty());
}
