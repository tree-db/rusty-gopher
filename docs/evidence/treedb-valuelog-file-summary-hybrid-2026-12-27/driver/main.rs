#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
extern crate decoder_types_runtime;
extern crate reset_adapter;
extern crate strip_adapter;
extern crate split_adapter;
mod file_adapter;
mod summary_abi;
use file_adapter::{SummaryCodec,ConstructedPointer,OwnedReadFile};
use decoder_types_runtime::{decoder,go_root_observation_abi::RootCuts};
use summary_abi::{Slice,Ptr,Summary,Entry,ValuePtr,InterfaceValue};
use decoder_types_runtime::go_interface::{BoxBuilder,EqualityFault,TypeInfo,TypeKey,MethodKey};
use std::{cell::{Cell,RefCell},rc::Rc,path::Path,collections::BTreeMap,io::Write};
type Marker=Rc<Vec<u8>>;
const ERROR_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x52474401),name:"*errors.errorString",comparable:true};
const ERROR:MethodKey=MethodKey(0x52474402);
fn error_value(text:&[u8])->InterfaceValue{
    BoxBuilder::new(ERROR_TYPE,Rc::new(text.to_vec()),&[ERROR])
       .method(ERROR,|v:&Marker,():()|v.as_ref().clone())
       .comparable(|a,b|Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b)))
       .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
fn error_text(v:&InterfaceValue)->String{
    String::from_utf8(v.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(())).unwrap()
}
thread_local!{static SPLIT_CALLS:Cell<u64>=const{Cell::new(0)};static STRIP_CALLS:Cell<u64>=const{Cell::new(0)};static DECODE_CALLS:Cell<u64>=const{Cell::new(0)};static RESET_CALLS:Cell<u64>=const{Cell::new(0)};static CRC_CALLS:Cell<u64>=const{Cell::new(0)};static DECODER_NEW_CALLS:Cell<u64>=const{Cell::new(0)};}
fn bump(k:&'static std::thread::LocalKey<Cell<u64>>){k.with(|v|v.set(v.get()+1))}
fn count(k:&'static std::thread::LocalKey<Cell<u64>>)->u64{k.with(Cell::get)}
struct DecoderCuts;
impl RootCuts for DecoderCuts{
 fn cut_g_New_f0a5b47be176530d(arg0:Vec<u8>)->InterfaceValue{bump(&DECODER_NEW_CALLS);error_value(&arg0)}
 fn cut_g_IsValueLogFileID_07ed25fb6190342a(arg0:u32)->bool{arg0&0x80000000!=0}
 fn cut_g_Checksum_cc3471f5aee664c0(arg0:Slice<u8>)->u32{
    bump(&CRC_CALLS);
    let mut crc=0xffff_ffffu32;
    for i in 0..arg0.len(){
      crc^=u32::from(arg0.get(i));for _ in 0..8{crc=if crc&1!=0{(crc>>1)^0xedb8_8320}else{crc>>1};}
    }!crc
 }
 fn cut_g_Reset_fe1c0d8322a4883e(receiver:Ptr<Summary>){bump(&RESET_CALLS);reset_adapter::method::s_1_g_Reset(receiver)}
}
thread_local!{static CORRUPT:RefCell<Option<InterfaceValue>>=const{RefCell::new(None)};}
fn caller_corrupt()->InterfaceValue{CORRUPT.with(|cell|cell.borrow().as_ref().expect("explicit stable caller sentinel").clone())}
struct SplitCuts;
impl split_adapter::go_root_observation_abi::RootCuts for SplitCuts{
    fn cut_g_stripFrameSummaryTrailerBytes_e25a218b35a242c3(arg0:Slice<u8>,arg1:u8)->(Slice<u8>,Slice<u8>,InterfaceValue){
        bump(&STRIP_CALLS);
        strip_adapter::method::s_1_g_stripFrameSummaryTrailerBytes(arg0,arg1,caller_corrupt())
    }
}
struct Codec{corrupt:InterfaceValue,eof:InterfaceValue}
impl SummaryCodec for Codec{
    fn corrupt(&self)->InterfaceValue{self.corrupt.clone()}
    fn eof(&self)->InterfaceValue{self.eof.clone()}
    fn new_error(&self,text:&[u8])->InterfaceValue{error_value(text)}
    fn split(&self,body:Slice<u8>,prefix:i64,flags:u8)->(Slice<u8>,Slice<u8>,InterfaceValue){
        // The caller-owned source error is stable for this bounded call.
        // No hidden global initialization or general mutation authority.
        bump(&SPLIT_CALLS);
        CORRUPT.with(|cell|{let old=cell.replace(Some(self.corrupt.clone()));assert!(old.is_none())});
        let result=split_adapter::split::s_1_g_splitFrameSummaryTrailer::<SplitCuts>(body,prefix,flags,self.corrupt.clone());
        CORRUPT.with(|cell|{assert!(cell.replace(None).is_some())});
        result
    }
    fn decode(&self,k:u8,plain:Slice<u8>,dst:Ptr<Summary>)->InterfaceValue{
        bump(&DECODE_CALLS);
        decoder::s_1_g_decodeLeafValuePtrSummary::<DecoderCuts>(k,plain,dst,self.corrupt.clone())
    }
}
fn pointer(o:u64,n:u32,f:u32)->ValuePtr{ValuePtr{f_0_g_Offset:o,f_1_g_Length:n,f_2_g_FileID:f}}
fn entry(sub:u8,p:Slice<ValuePtr>)->Entry{Entry{f_0_g_SubIndex:sub,f_1_g_Ptrs:p}}
fn seed()->Ptr<Summary>{
    Ptr::new(Summary{f_0_g_K:19,f_1_g_DistinctFileIDs:Slice::literal(vec![9,11]),
        f_2_g_Entries:Slice::literal(vec![entry(7,Slice::literal(vec![pointer(5,6,7)]))]),
        f_3_g_ptrArena:Slice::literal(vec![pointer(8,9,10)])})
}
fn fmt_ptr(v:&ValuePtr)->String{format!("{{\"Offset\":{},\"Length\":{},\"FileID\":{}}}",v.f_0_g_Offset,v.f_1_g_Length,v.f_2_g_FileID)}
fn desc<T:Clone+'static>(s:&Slice<T>,show:impl Fn(&T)->String)->String{
    let rows=(0..s.len()).map(|i|show(&s.get(i))).collect::<Vec<_>>().join(",");
    format!("{{\"Nil\":{},\"Len\":{},\"Cap\":{},\"Rows\":[{}]}}",s.is_nil(),s.len(),s.cap(),rows)
}
fn fmt_entry(v:&Entry)->String{format!("{{\"SubIndex\":{},\"Ptrs\":{}}}",v.f_0_g_SubIndex,desc(&v.f_1_g_Ptrs,fmt_ptr))}
fn state(p:&Ptr<Summary>)->String{
    if p.is_nil(){
        return "{\"Nil\":true,\"K\":0,\"IDs\":{\"Nil\":false,\"Len\":0,\"Cap\":0,\"Rows\":null},\"Entries\":{\"Nil\":false,\"Len\":0,\"Cap\":0,\"Rows\":null},\"Arena\":{\"Nil\":false,\"Len\":0,\"Cap\":0,\"Rows\":null}}".into()
    }
    let s=p.deref_place().load();
    format!("{{\"Nil\":false,\"K\":{},\"IDs\":{},\"Entries\":{},\"Arena\":{}}}",s.f_0_g_K,desc(&s.f_1_g_DistinctFileIDs,|v|v.to_string()),desc(&s.f_2_g_Entries,fmt_entry),desc(&s.f_3_g_ptrArena,fmt_ptr))
}
fn quoted(s:&str)->String{
    // Exact bounded plan labels and known original error texts are ASCII.
    // This is not a general JSON escaping implementation.
    assert!(s.bytes().all(|b|(0x20..0x7f).contains(&b)&&b!=b'"'&&b!=b'\\'));
    format!("\"{}\"",s)
}
fn error_class(c:&Codec,e:&InterfaceValue)->(&'static str,String){
    if e.is_nil(){return("nil",String::new())}
    let text=error_text(e);
    if e.go_equal(&c.corrupt).unwrap(){return("corrupt",text)}
    if e.go_equal(&c.eof).unwrap(){return("eof",text)}
    match text.as_str(){
        "valuelog: nil file"=>("nil-file-fresh",text),
        "valuelog: nil summary dst"=>("nil-dst-fresh",text),
        _=>panic!("unqualified hybrid error class")
    }
}
struct Case{label:&'static str,path:&'static str,offset:u64,hint:u32,grouped:bool,mmap:bool,verify:bool,dst:&'static str,cls:&'static str,found:bool,hit:bool,requests:&'static [(usize,usize)]}
const CASES:&[Case]=&[
Case{label:"readat-noverify/actual-0/fresh",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-noverify/actual-0/reuse",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"reuse",cls:"nil",found:true,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-noverify/actual-1/fresh",path:"input/authentic.log",offset:3594,hint:3074,grouped:true,mmap:false,verify:false,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(3590,32),(6664,4),(5529,1135)]},
Case{label:"readat-noverify/actual-1/reuse",path:"input/authentic.log",offset:3594,hint:3074,grouped:true,mmap:false,verify:false,dst:"reuse",cls:"nil",found:true,hit:false,requests:&[(3590,32),(6664,4),(5529,1135)]},
Case{label:"readat-noverify/actual-2/fresh",path:"input/authentic.log",offset:6672,hint:3055,grouped:true,mmap:false,verify:false,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(6668,32),(9723,4),(8602,1121)]},
Case{label:"readat-noverify/actual-2/reuse",path:"input/authentic.log",offset:6672,hint:3055,grouped:true,mmap:false,verify:false,dst:"reuse",cls:"nil",found:true,hit:false,requests:&[(6668,32),(9723,4),(8602,1121)]},
Case{label:"readat-noverify/actual-3/fresh",path:"input/authentic.log",offset:9731,hint:2318,grouped:true,mmap:false,verify:false,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(9727,32),(12045,4),(11190,855)]},
Case{label:"readat-noverify/actual-3/reuse",path:"input/authentic.log",offset:9731,hint:2318,grouped:true,mmap:false,verify:false,dst:"reuse",cls:"nil",found:true,hit:false,requests:&[(9727,32),(12045,4),(11190,855)]},
Case{label:"readat-noverify/actual-omitted-hint",path:"input/authentic.log",offset:4,hint:0,grouped:true,mmap:false,verify:false,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-noverify/actual-nil-dst",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"nil",cls:"nil-dst-fresh",found:false,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-noverify/nil-file",path:"",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"nil-file-fresh",found:false,hit:false,requests:&[]},
Case{label:"readat-noverify/not-grouped-pointer",path:"input/authentic.log",offset:4,hint:3586,grouped:false,mmap:false,verify:false,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"readat-noverify/offset-before-crc",path:"input/authentic.log",offset:3,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"readat-noverify/wrong-hint",path:"input/authentic.log",offset:4,hint:3585,grouped:true,mmap:false,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-noverify/synthetic-bad-version",path:"input/bad-version.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-noverify/synthetic-not-grouped-header",path:"input/not-grouped-header.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"nil",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-noverify/synthetic-bad-frame-version",path:"input/bad-frame-version.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-noverify/synthetic-no-summary",path:"input/no-summary.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"nil",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-noverify/synthetic-zero-k",path:"input/zero-k.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-noverify/synthetic-zero-trailer",path:"input/zero-trailer.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32),(3586,4)]},
Case{label:"readat-noverify/synthetic-wide-trailer",path:"input/wide-trailer.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32),(3586,4)]},
Case{label:"readat-noverify/synthetic-bad-inner-crc",path:"input/bad-inner-crc.log",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-noverify/synthetic-short-header",path:"input/short-header.log",offset:4,hint:0,grouped:true,mmap:false,verify:false,dst:"seed",cls:"eof",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-verify/actual-0/fresh",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-verify/actual-0/reuse",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"reuse",cls:"nil",found:true,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-verify/actual-1/fresh",path:"input/authentic.log",offset:3594,hint:3074,grouped:true,mmap:false,verify:true,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(3590,32),(6664,4),(5529,1135)]},
Case{label:"readat-verify/actual-1/reuse",path:"input/authentic.log",offset:3594,hint:3074,grouped:true,mmap:false,verify:true,dst:"reuse",cls:"nil",found:true,hit:false,requests:&[(3590,32),(6664,4),(5529,1135)]},
Case{label:"readat-verify/actual-2/fresh",path:"input/authentic.log",offset:6672,hint:3055,grouped:true,mmap:false,verify:true,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(6668,32),(9723,4),(8602,1121)]},
Case{label:"readat-verify/actual-2/reuse",path:"input/authentic.log",offset:6672,hint:3055,grouped:true,mmap:false,verify:true,dst:"reuse",cls:"nil",found:true,hit:false,requests:&[(6668,32),(9723,4),(8602,1121)]},
Case{label:"readat-verify/actual-3/fresh",path:"input/authentic.log",offset:9731,hint:2318,grouped:true,mmap:false,verify:true,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(9727,32),(12045,4),(11190,855)]},
Case{label:"readat-verify/actual-3/reuse",path:"input/authentic.log",offset:9731,hint:2318,grouped:true,mmap:false,verify:true,dst:"reuse",cls:"nil",found:true,hit:false,requests:&[(9727,32),(12045,4),(11190,855)]},
Case{label:"readat-verify/actual-omitted-hint",path:"input/authentic.log",offset:4,hint:0,grouped:true,mmap:false,verify:true,dst:"fresh",cls:"nil",found:true,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-verify/actual-nil-dst",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"nil",cls:"nil-dst-fresh",found:false,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-verify/nil-file",path:"",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"nil-file-fresh",found:false,hit:false,requests:&[]},
Case{label:"readat-verify/not-grouped-pointer",path:"input/authentic.log",offset:4,hint:3586,grouped:false,mmap:false,verify:true,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"readat-verify/offset-before-crc",path:"input/authentic.log",offset:3,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"readat-verify/wrong-hint",path:"input/authentic.log",offset:4,hint:3585,grouped:true,mmap:false,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-verify/synthetic-bad-version",path:"input/bad-version.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-verify/synthetic-not-grouped-header",path:"input/not-grouped-header.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"nil",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-verify/synthetic-bad-frame-version",path:"input/bad-frame-version.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-verify/synthetic-no-summary",path:"input/no-summary.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"nil",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-verify/synthetic-zero-k",path:"input/zero-k.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32)]},
Case{label:"readat-verify/synthetic-zero-trailer",path:"input/zero-trailer.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32),(3586,4)]},
Case{label:"readat-verify/synthetic-wide-trailer",path:"input/wide-trailer.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32),(3586,4)]},
Case{label:"readat-verify/synthetic-bad-inner-crc",path:"input/bad-inner-crc.log",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[(0,32),(3586,4),(2465,1121)]},
Case{label:"readat-verify/synthetic-short-header",path:"input/short-header.log",offset:4,hint:0,grouped:true,mmap:false,verify:true,dst:"seed",cls:"eof",found:false,hit:false,requests:&[(0,32)]},
Case{label:"mmap-noverify/actual-0/fresh",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-0/reuse",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"reuse",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-1/fresh",path:"input/authentic.log",offset:3594,hint:3074,grouped:true,mmap:true,verify:false,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-1/reuse",path:"input/authentic.log",offset:3594,hint:3074,grouped:true,mmap:true,verify:false,dst:"reuse",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-2/fresh",path:"input/authentic.log",offset:6672,hint:3055,grouped:true,mmap:true,verify:false,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-2/reuse",path:"input/authentic.log",offset:6672,hint:3055,grouped:true,mmap:true,verify:false,dst:"reuse",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-3/fresh",path:"input/authentic.log",offset:9731,hint:2318,grouped:true,mmap:true,verify:false,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-3/reuse",path:"input/authentic.log",offset:9731,hint:2318,grouped:true,mmap:true,verify:false,dst:"reuse",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-omitted-hint",path:"input/authentic.log",offset:4,hint:0,grouped:true,mmap:true,verify:false,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-noverify/actual-nil-dst",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"nil",cls:"nil-dst-fresh",found:false,hit:true,requests:&[]},
Case{label:"mmap-noverify/nil-file",path:"",offset:4,hint:3586,grouped:true,mmap:false,verify:false,dst:"seed",cls:"nil-file-fresh",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/not-grouped-pointer",path:"input/authentic.log",offset:4,hint:3586,grouped:false,mmap:true,verify:false,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/offset-before-crc",path:"input/authentic.log",offset:3,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/wrong-hint",path:"input/authentic.log",offset:4,hint:3585,grouped:true,mmap:true,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/synthetic-bad-version",path:"input/bad-version.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/synthetic-not-grouped-header",path:"input/not-grouped-header.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/synthetic-bad-frame-version",path:"input/bad-frame-version.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/synthetic-no-summary",path:"input/no-summary.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/synthetic-zero-k",path:"input/zero-k.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/synthetic-zero-trailer",path:"input/zero-trailer.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/synthetic-wide-trailer",path:"input/wide-trailer.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-noverify/synthetic-bad-inner-crc",path:"input/bad-inner-crc.log",offset:4,hint:3586,grouped:true,mmap:true,verify:false,dst:"seed",cls:"corrupt",found:false,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-0/fresh",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-0/reuse",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"reuse",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-1/fresh",path:"input/authentic.log",offset:3594,hint:3074,grouped:true,mmap:true,verify:true,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-1/reuse",path:"input/authentic.log",offset:3594,hint:3074,grouped:true,mmap:true,verify:true,dst:"reuse",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-2/fresh",path:"input/authentic.log",offset:6672,hint:3055,grouped:true,mmap:true,verify:true,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-2/reuse",path:"input/authentic.log",offset:6672,hint:3055,grouped:true,mmap:true,verify:true,dst:"reuse",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-3/fresh",path:"input/authentic.log",offset:9731,hint:2318,grouped:true,mmap:true,verify:true,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-3/reuse",path:"input/authentic.log",offset:9731,hint:2318,grouped:true,mmap:true,verify:true,dst:"reuse",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-omitted-hint",path:"input/authentic.log",offset:4,hint:0,grouped:true,mmap:true,verify:true,dst:"fresh",cls:"nil",found:true,hit:true,requests:&[]},
Case{label:"mmap-verify/actual-nil-dst",path:"input/authentic.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"nil",cls:"nil-dst-fresh",found:false,hit:true,requests:&[]},
Case{label:"mmap-verify/nil-file",path:"",offset:4,hint:3586,grouped:true,mmap:false,verify:true,dst:"seed",cls:"nil-file-fresh",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/not-grouped-pointer",path:"input/authentic.log",offset:4,hint:3586,grouped:false,mmap:true,verify:true,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/offset-before-crc",path:"input/authentic.log",offset:3,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/wrong-hint",path:"input/authentic.log",offset:4,hint:3585,grouped:true,mmap:true,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/synthetic-bad-version",path:"input/bad-version.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/synthetic-not-grouped-header",path:"input/not-grouped-header.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/synthetic-bad-frame-version",path:"input/bad-frame-version.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/synthetic-no-summary",path:"input/no-summary.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"nil",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/synthetic-zero-k",path:"input/zero-k.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/synthetic-zero-trailer",path:"input/zero-trailer.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/synthetic-wide-trailer",path:"input/wide-trailer.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"corrupt",found:false,hit:false,requests:&[]},
Case{label:"mmap-verify/synthetic-bad-inner-crc",path:"input/bad-inner-crc.log",offset:4,hint:3586,grouped:true,mmap:true,verify:true,dst:"seed",cls:"corrupt",found:false,hit:true,requests:&[]},
];
fn main(){
    assert_eq!(CASES.len(),90);
    let args=std::env::args_os().collect::<Vec<_>>();assert_eq!(args.len(),2);
    let mut actual_requests=0usize;
    let c=Codec{corrupt:error_value(b"valuelog: corrupt record"),eof:error_value(b"EOF")};
    let persistent=Ptr::new(Summary::default());let mut previous_fresh:BTreeMap<&'static str,InterfaceValue>=BTreeMap::new();
    for row in CASES{
        let file=if row.path.is_empty(){None}else{Some(OwnedReadFile::open(Path::new(row.path),row.mmap).unwrap())};
        let dst=match row.dst{"nil"=>Ptr::default(),"fresh"=>Ptr::new(Summary::default()),"reuse"=>persistent.clone(),"seed"=>seed(),_=>panic!("different explicit destination")};
        let before=state(&dst);
        let ptr=ConstructedPointer{offset:row.offset,length:row.hint|if row.grouped{0x40000000}else{0}};
        let out=file_adapter::read_summary(&c,file.as_ref(),ptr,row.verify,dst.clone());
        let (class,text)=error_class(&c,&out.error);
        if class=="nil-file-fresh"||class=="nil-dst-fresh"{
            if let Some(old)=previous_fresh.insert(class,out.error.clone()){assert!(!old.go_equal(&out.error).unwrap())}
        }
        assert!(out.found==row.found&&class==row.cls&&out.mmap_hits==(row.hit as u64));
        let requests=file.as_ref().map_or_else(Vec::new,OwnedReadFile::positional_requests);assert_eq!(requests.as_slice(),row.requests);actual_requests+=requests.len();
        let after=state(&dst);
        println!("{{\"Label\":{},\"Found\":{},\"ErrorClass\":{},\"ErrorText\":{},\"MmapHits\":{},\"Before\":{},\"After\":{}}}",quoted(row.label),out.found,quoted(class),quoted(&text),out.mmap_hits,before,after);
    }
    let counts=(count(&SPLIT_CALLS),count(&STRIP_CALLS),count(&DECODE_CALLS),count(&RESET_CALLS),count(&CRC_CALLS),count(&DECODER_NEW_CALLS));
    assert_eq!(counts,(26,26,44,36,40,4));assert_eq!(actual_requests,88);
    let mut proof=std::fs::OpenOptions::new().write(true).create_new(true).open(&args[1]).unwrap();
    writeln!(&mut proof,"{{\"split\":{},\"strip\":{},\"decode\":{},\"reset\":{},\"inner_crc\":{},\"decoder_new_error\":{},\"logical_positional_requests\":{}}}",counts.0,counts.1,counts.2,counts.3,counts.4,counts.5,actual_requests).unwrap();
}
