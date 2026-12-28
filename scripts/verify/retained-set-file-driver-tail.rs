
// Fresh authored Set to File adapter. The original generated Set method and
// retained File facade are unchanged. No complete File layout is claimed.
extern crate set_adapter;
use set_adapter::go_memory_types::{Record_19 as Set,Record_33 as SetFile,Record_556 as NotFound};
use set_adapter::go_map::{Map,concrete_key_ops};
use set_adapter::go_root_cut_abi::RootCuts as SetRootCuts;
const FILE_ID:u32=0xff800001;
const FILE_NOT_FOUND:TypeInfo=TypeInfo{key:TypeKey(0x52474411),name:"*valuelog.fileNotFoundError",comparable:true};
const IS:MethodKey=MethodKey(0x52474412);
thread_local!{
 static SET_GLOBAL:RefCell<Option<(InterfaceValue,InterfaceValue)>>=const{RefCell::new(None)};
 static SET_ACTIVE:RefCell<Option<ActiveFile>>=const{RefCell::new(None)};
 static SET_READS:Cell<u64>=const{Cell::new(0)};
 static SET_BOXES:Cell<u64>=const{Cell::new(0)};
 static SET_CUTS:Cell<u64>=const{Cell::new(0)};
}
fn global_error(idx:usize)->InterfaceValue{
 SET_GLOBAL.with(|x|{let b=x.borrow();let pair=b.as_ref().expect("explicit caller-owned stable sentinel");if idx==0{pair.0.clone()}else{assert_eq!(idx,1);pair.1.clone()}})
}
fn file_not_found_text(p:&Ptr<NotFound>,():())->Vec<u8>{
 if p.is_nil(){return error_text(&global_error(1)).into_bytes();}
 let n=p.deref_place().load();
 if n.f_1_g_inSnapshot{format!("valuelog file {} not found in snapshot",n.f_0_g_id).into_bytes()}
 else{format!("valuelog file {} not found",n.f_0_g_id).into_bytes()}
}
fn file_not_found_is(_: &Ptr<NotFound>,target:InterfaceValue)->bool{
 target.go_equal(&global_error(1)).unwrap()
}
fn boxed_not_found(p:Ptr<NotFound>)->InterfaceValue{
 assert!(!p.is_nil());
 BoxBuilder::new(FILE_NOT_FOUND,p,&[ERROR,IS]).method(ERROR,file_not_found_text)
  .method(IS,file_not_found_is).comparable(|a,b|Ok::<bool,EqualityFault>(a.same(b)))
  .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
fn matches_file_not_found(e:&InterfaceValue,target:&InterfaceValue)->bool{
 if e.go_equal(target).unwrap(){return true;}
 e.bind_method::<InterfaceValue,bool>(IS).map(|m|m.call(target.clone())).unwrap_or(false)
}
struct ActiveFile{
 receiver:Ptr<SetFile>,file:Option<OwnedReadFile>,codec:Codec,
 ptr:ValuePtr,verify:bool,dst:Ptr<Summary>,observation:Option<(u64,Vec<(usize,usize)>)>,
}
fn exact_file_receiver(actual:&Ptr<SetFile>,expected:&Ptr<SetFile>)->bool{actual.same(expected)}
fn file_identity_controls(){
 let a=Ptr::new(SetFile::default());let b=Ptr::new(SetFile::default());let nil=Ptr::<SetFile>::default();
 assert!(exact_file_receiver(&a,&a.clone())&&exact_file_receiver(&nil,&Ptr::default()));
 assert!(!exact_file_receiver(&a,&b)&&!exact_file_receiver(&a,&nil));
}
struct SetCuts;
impl SetRootCuts for SetCuts{
 fn read_caller_error()->InterfaceValue{bump(&SET_READS);global_error(0)}
 fn box_checked_error_record(record:Ptr<NotFound>)->InterfaceValue{bump(&SET_BOXES);boxed_not_found(record)}
 fn cut_selected_213e9cfaf4fb02d5(receiver:Ptr<SetFile>,ptr:ValuePtr,verify:bool,dst:Ptr<Summary>)->(bool,InterfaceValue){
  bump(&SET_CUTS);
  SET_ACTIVE.with(|cell|{
   let mut b=cell.borrow_mut();let a=b.as_mut().expect("explicit caller File registry");
   assert!(exact_file_receiver(&receiver,&a.receiver)&&a.observation.is_none());
   assert_eq!((ptr.f_0_g_Offset,ptr.f_1_g_Length,ptr.f_2_g_FileID,verify),(a.ptr.f_0_g_Offset,a.ptr.f_1_g_Length,a.ptr.f_2_g_FileID,a.verify));
   assert!(dst.same(&a.dst));
   assert_eq!(receiver.is_nil(),a.file.is_none());
   let out=file_adapter::read_summary(&a.codec,a.file.as_ref(),ConstructedPointer{offset:ptr.f_0_g_Offset,length:ptr.f_1_g_Length},verify,dst);
   a.observation=Some((out.mmap_hits,a.file.as_ref().map_or_else(Vec::new,OwnedReadFile::positional_requests)));
   (out.found,out.error)
  })
 }
}
fn set_map(value:Option<Ptr<SetFile>>)->Ptr<Set>{
 let map=Map::make(0);
 if let Some(p)=value{map.put(FILE_ID,p,&concrete_key_ops());}
 Ptr::new(Set{f_3_g_Files:map})
}
fn find(s:Ptr<Set>,ptr:ValuePtr,verify:bool,dst:Ptr<Summary>)->(bool,InterfaceValue){
 set_adapter::set::s_1_g_ReadLeafFrameValuePtrSummary::<SetCuts>(s,ptr,verify,dst)
}
fn copy_codec(c:&Codec)->Codec{Codec{corrupt:c.corrupt.clone(),eof:c.eof.clone()}}
fn file_call(c:&Codec,s:Ptr<Set>,receiver:Ptr<SetFile>,file:Option<OwnedReadFile>,ptr:ValuePtr,verify:bool,dst:Ptr<Summary>)->(bool,InterfaceValue,u64,Vec<(usize,usize)>){
 SET_ACTIVE.with(|cell|assert!(cell.replace(Some(ActiveFile{receiver,file,codec:copy_codec(c),ptr:ptr.clone(),verify,dst:dst.clone(),observation:None})).is_none()));
 let (f,e)=find(s,ptr,verify,dst);
 let (hits,requests)=SET_ACTIVE.with(|cell|cell.replace(None).unwrap().observation.expect("exact one caller cut"));
 (f,e,hits,requests)
}
fn run_set_controls(c:&Codec){
 let id=FILE_ID;
 let ptr=pointer(4,3586|0x40000000,id);
 let sentinel=global_error(1);
 let alternative=error_value(b"valuelog: file not found");
 let roles=[("nil-set",Ptr::default()),("missing-key",set_map(None)),("present-nil-file",set_map(Some(Ptr::default())))];
 for (role,s) in roles{
  let dst=Ptr::new(Summary{f_0_g_K:19,..Default::default()});let before=state(&dst);
  let old=(count(&SET_READS),count(&SET_BOXES),count(&SET_CUTS));
  let (found,e,found2,e2)=if role=="present-nil-file"{
   let (a,b,h,q)=file_call(c,s.clone(),Ptr::default(),None,ptr.clone(),true,dst.clone());
   let (d,e,i,r)=file_call(c,s.clone(),Ptr::default(),None,ptr.clone(),true,dst.clone());
   assert_eq!((h,i),(0,0));assert!(q.is_empty()&&r.is_empty());(a,b,d,e)
  }else{
   let (a,b)=find(s.clone(),ptr.clone(),true,dst.clone());
   let (d,e)=find(s,ptr.clone(),true,dst.clone());(a,b,d,e)
  };
  assert!(!found&&!found2&&!e.is_nil()&&!e2.is_nil()&&before==state(&dst));
  let delta=(count(&SET_READS)-old.0,count(&SET_BOXES)-old.1,count(&SET_CUTS)-old.2);
  let type_name=e.dynamic_type().unwrap().name;let text=error_text(&e);
  let corrupt=e.go_equal(&c.corrupt).unwrap();let identity=e.go_equal(&sentinel).unwrap();
  let found_match=matches_file_not_found(&e,&sentinel);let fresh=!e.go_equal(&e2).unwrap();
  assert!(!matches_file_not_found(&e,&alternative));
  match role{
    "nil-set"=>assert_eq!((delta,corrupt,identity,found_match,fresh),((2,0,0),true,false,false,false)),
    "missing-key"=>{
      assert_eq!((delta,corrupt,identity,found_match,fresh),((0,2,0),false,false,true,true));
      let x=e.assert_concrete::<Ptr<NotFound>>(FILE_NOT_FOUND.key).unwrap().deref_place().load();
      assert_eq!((x.f_0_g_id,x.f_1_g_inSnapshot),(FILE_ID,true));
    }
    "present-nil-file"=>assert_eq!((delta,corrupt,identity,found_match,fresh),((0,0,2),false,false,false,true)),
    _=>unreachable!()
  }
  println!("{{\"Role\":{},\"Found\":{},\"ErrorType\":{},\"ErrorText\":{},\"CorruptIdentity\":{},\"FileNotFoundIdentity\":{},\"FileNotFoundMatch\":{},\"DistinctFresh\":{}}}",quoted(role),found,quoted(type_name),quoted(&text),corrupt,identity,found_match,fresh);
 }
 assert_eq!((count(&SET_READS),count(&SET_BOXES),count(&SET_CUTS)),(2,2,2));
}
fn main(){
 assert_eq!(CASES.len(),90);
 let args=std::env::args_os().collect::<Vec<_>>();assert_eq!(args.len(),2);
 let c=Codec{corrupt:error_value(b"valuelog: corrupt record"),eof:error_value(b"EOF")};
 SET_GLOBAL.with(|cell|assert!(cell.replace(Some((c.corrupt.clone(),error_value(b"valuelog: file not found")))).is_none()));
 file_identity_controls();
 run_set_controls(&c);
 let mut actual_requests=0usize;
 let persistent=Ptr::new(Summary::default());let mut previous_fresh:BTreeMap<&'static str,InterfaceValue>=BTreeMap::new();
 for row in CASES{
  let file=if row.path.is_empty(){None}else{Some(OwnedReadFile::open(Path::new(row.path),row.mmap).unwrap())};
  let receiver=if file.is_some(){Ptr::new(SetFile::default())}else{Ptr::default()};
  let s=set_map(Some(receiver.clone()));
  let dst=match row.dst{"nil"=>Ptr::default(),"fresh"=>Ptr::new(Summary::default()),"reuse"=>persistent.clone(),"seed"=>seed(),_=>panic!("different explicit destination")};
  let before=state(&dst);
  let ptr=pointer(row.offset,row.hint|if row.grouped{0x40000000}else{0},FILE_ID);
  let (found,error,hits,requests)=file_call(&c,s,receiver,file,ptr,row.verify,dst.clone());
  let (class,text)=error_class(&c,&error);
  if class=="nil-file-fresh"||class=="nil-dst-fresh"{
   if let Some(old)=previous_fresh.insert(class,error.clone()){assert!(!old.go_equal(&error).unwrap())}
  }
  assert!(found==row.found&&class==row.cls&&hits==(row.hit as u64));
  assert_eq!(requests.as_slice(),row.requests);actual_requests+=requests.len();
  let after=state(&dst);
  println!("{{\"Label\":{},\"Found\":{},\"ErrorClass\":{},\"ErrorText\":{},\"MmapHits\":{},\"Before\":{},\"After\":{}}}",quoted(row.label),found,quoted(class),quoted(&text),hits,before,after);
 }
 let counts=(count(&SPLIT_CALLS),count(&STRIP_CALLS),count(&DECODE_CALLS),count(&RESET_CALLS),count(&CRC_CALLS),count(&DECODER_NEW_CALLS));
 assert_eq!(counts,(26,26,44,36,40,4));assert_eq!(actual_requests,88);
 assert_eq!((count(&SET_READS),count(&SET_BOXES),count(&SET_CUTS)),(2,2,92));
 assert!(SET_ACTIVE.with(|cell|cell.borrow().is_none()));assert!(SET_GLOBAL.with(|cell|cell.replace(None).is_some()));
 let mut proof=std::fs::OpenOptions::new().write(true).create_new(true).open(&args[1]).unwrap();
 writeln!(&mut proof,"{{\"split\":{},\"strip\":{},\"decode\":{},\"reset\":{},\"inner_crc\":{},\"decoder_new_error\":{},\"logical_positional_requests\":{},\"set_global_reads\":2,\"set_fresh_error_boxes\":2,\"set_file_cuts\":92,\"set_opaque_identity_controls\":true}}",counts.0,counts.1,counts.2,counts.3,counts.4,counts.5,actual_requests).unwrap();
}
