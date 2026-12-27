// Selected fourth prefix restart: actual generated Next, advanceOne and setKey on one live checked leaf.
use crate::go_memory::{Ptr,Slice};
use crate::go_root_cut_abi::{RootCutError,RootCuts};
use crate::go_memory_types::*;
use sha2::{Digest,Sha256};
use std::sync::atomic::{AtomicUsize,Ordering};
static NEXT_ADVANCES:AtomicUsize=AtomicUsize::new(0);
static GET16_CALLS:AtomicUsize=AtomicUsize::new(0);
static ENSURE_CALLS:AtomicUsize=AtomicUsize::new(0);
static SETKEY_CALLS:AtomicUsize=AtomicUsize::new(0);
fn count(c:&AtomicUsize){c.fetch_add(1,Ordering::Relaxed);}
struct AdvanceCuts;
impl crate::go_advance_cut_abi::RootCuts for AdvanceCuts {
    fn cut_9(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16 { count(&GET16_CALLS); crate::get16_generated::s_1_g_getUint16LEAt(arg_0,arg_1) }
    fn cut_17(receiver: crate::go_memory::Ptr<crate::go_advance_types::Record_8>, arg_0: u16, arg_1: crate::go_memory::Slice<u8>, arg_2: u8, arg_3: i64, arg_4: i64, arg_5: bool) -> () { count(&SETKEY_CALLS); crate::setkey_generated::s_1_g_setKey(receiver,arg_0,arg_1,arg_2,arg_3,arg_4,arg_5) }
    fn cut_25(receiver: crate::go_memory::Ptr<crate::go_advance_types::Record_8>, arg_0: i64) -> crate::go_memory::Slice<u8> { count(&ENSURE_CALLS); crate::ensure_generated::s_1_g_ensureScratch(receiver,arg_0) }
    fn read_error_11() -> crate::go_advance_cut_abi::RootCutError { panic!("unsupported unentered private advanceOne error read") }
}

pub struct SelectedCuts;
impl RootCuts for SelectedCuts {
    fn cut_13(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_19>, arg_0: crate::go_memory::Slice<u8>) -> (u16, bool, crate::go_root_cut_abi::RootCutError) { panic!("unsupported unentered private Next cut") }
    fn cut_17(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_201>, arg_0: u16) -> (crate::go_memory::Slice<u8>, u8, crate::go_root_cut_abi::RootCutError) { count(&NEXT_ADVANCES); let value=crate::advance_generated::s_1_g_advanceOne::<AdvanceCuts>(receiver,arg_0); assert!(value.2.is_nil()); value }
    fn cut_20(arg_0: crate::go_memory::Slice<u8>, arg_1: crate::go_memory::Slice<u8>) -> i64 { panic!("unsupported unentered private Next cut") }
    fn cut_22(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_3>) -> () { panic!("unsupported unentered private Next cut") }
}

fn seed_get16(s:&Slice<u8>, off:i64)->u16 {
    assert!(off>=0&&off.checked_add(1).unwrap()<s.len(),"out of scope leaf offset");
    u16::from_le_bytes([s.get(off),s.get(off+1)])
}
// Hand construction seed only: actual seek/rebuild is not generated.
fn seed_key(s:&mut Record_201,index:u16,key:Slice<u8>,flags:u8,start:i64,end:i64,in_scratch:bool) {
    s.f_15_g_index=index; s.f_13_g_key=key; s.f_14_g_flags=flags;
    s.f_16_g_keyValid=true; s.f_17_g_keyStart=start; s.f_18_g_keyEnd=end; s.f_10_g_keyInScratch=in_scratch;
}
// Independently typed, selected successful nonzero scratch primitive.
// The original generated root alone decides when this is called.
fn initialize(reader:&crate::reader::Reader)->(Ptr<Record_3>,u16,Vec<Vec<u8>>){
    let (file,offset,hint,sub,raw)=reader.next_witness_first_leaf().expect("authenticated first leaf");
    let (header,entries)=crate::leaf_read::decode_leaf(&raw,true,65536).expect("authenticated exact prefix-V2 first leaf");
    assert_eq!(header.flags,0xf044);assert!(entries.windows(2).all(|w|w[0].key<w[1].key));
    let at=entries.partition_point(|e|e.key.as_slice()<b"alpha/0062".as_slice());
    assert!((60..=63).contains(&at)&&entries[at].key.as_slice()==b"alpha/0062");
    let expected=entries[at..=66].iter().map(|e|{assert_eq!(e.flags&2,0);e.key.clone()}).collect::<Vec<_>>();
    let data=Slice::literal(raw);
    assert!(data.len()>=16 && seed_get16(&data,12)==0xf044);
    let count=seed_get16(&data,14);assert_eq!(count,160);
    let val_dir=16+2*i64::from(count);
    let flags_start=val_dir+2*i64::from(count);
    let prefix_start=flags_start+i64::from(count);
    let header_end=prefix_start+2*i64::from(count)+8*i64::from(count);
    let keys_blob_base=i64::from(seed_get16(&data,16));
    assert!(header_end<=keys_blob_base&&keys_blob_base<=data.len());
    let index=u16::try_from(at).unwrap();
    let restart=index-(index&15);
    let read_meta=|i:u16|{
        let start=i64::from(seed_get16(&data,16+2*i64::from(i)));
        let end=if i+1<count{i64::from(seed_get16(&data,16+2*i64::from(i+1)))}else{data.len()};
        let prefix=i64::from(seed_get16(&data,prefix_start+2*i64::from(i)));
        assert!(keys_blob_base<=start&&start<=end&&end<=data.len());
        (start,end,prefix,data.get(flags_start+i64::from(i)))
    };
    let (mut key_start,mut key_end,first_prefix,mut flags)=read_meta(restart);
    assert_eq!(first_prefix,0);
    let mut key=data.view(Some(key_start),Some(key_end),None);
    let mut in_scratch=false;
    let mut scratch:Slice<u8>=Slice::default();
    // Independently reconstruct selected initial key using the original
    // bounded prefix restart sequence; no native state values are inputs.
    for i in restart+1..=index{
        let (start,end,prefix,next_flags)=read_meta(i);
        let suffix=data.view(Some(start),Some(end),None);
        assert!(prefix<=key.len());
        if prefix==0 {key=suffix;in_scratch=false;}
        else {
            let total=prefix.checked_add(suffix.len()).unwrap();
            let prev=key.clone();
            if scratch.cap()<total {scratch=Slice::make(total,total);}
            let cur=scratch.view(None,Some(total),None);
            if !in_scratch||!prev.index_place(0).address().same(&cur.index_place(0).address()){
                cur.view(None,Some(prefix),None).copy_from(&prev.view(None,Some(prefix),None));
            }
            cur.view(Some(prefix),None,None).copy_from(&suffix);
            scratch=cur.clone();key=cur;in_scratch=true;
        }
        key_start=start;key_end=end;flags=next_flags;
    }
    assert_eq!(key.to_vec(),expected[0]);assert_eq!(flags&2,0);
    let mut log:Record_15=Default::default();
    log.f_0_g_FileID=file;log.f_1_g_Offset=offset;
    log.f_2_g_RecordLengthHint=hint;log.f_3_g_SubIndex=sub;
    let mut reference:Record_12=Default::default();
    reference.f_0_g_Kind=1;reference.f_2_g_Log=log;
    let mut leaf:Record_201=Default::default();
    leaf.f_0_g_valid=true;leaf.f_1_g_ref=reference;leaf.f_2_g_data=data.clone();
    leaf.f_3_g_count=count;leaf.f_4_g_valDirStart=val_dir;leaf.f_5_g_flagsStart=flags_start;
    leaf.f_6_g_prefixStart=prefix_start;leaf.f_7_g_headerEnd=header_end;
    leaf.f_8_g_keysBlobBase=keys_blob_base;leaf.f_9_g_packedPtr=true;leaf.f_11_g_keyScratch=scratch;
    seed_key(&mut leaf,index,key.clone(),flags,key_start,key_end,in_scratch);
    let mut node:Record_19=Default::default();
    node.f_0_g_data=data;node.f_1_g_count=count;node.f_2_g_ptype=4;
    let mut top:Record_9=Default::default();top.f_2_g_Node=node;top.f_4_g_Index=i64::from(index);
    let stack:Slice<Record_9>=Slice::make(2,16);stack.set(1,top);
    // The first stack element does not enter this in-leaf route; its
    // inactive projected fields are zero, not a claim about Go layout.
    let mut out:Record_3=Default::default();
    out.f_5_g_stack=stack;out.f_7_g_leafState=leaf;out.f_11_g_valid=true;
    out.f_13_g_currKey=key;out.f_16_g_flags=flags;out.f_18_g_ptrOK=flags&1==0;
    out.f_37_g_leafEndBound=-1;
    (Ptr::new(out),index,expected)
}
fn hex(data:&[u8])->String { data.iter().map(|b|format!("{b:02x}")).collect() }
fn observe(it:&Ptr<Record_3>,index:i64,initial:bool,key:&[u8]){
    let state=it.deref_place().load();let s=&state.f_7_g_leafState;let top=state.f_5_g_stack.get(1);
    assert_eq!(state.f_13_g_currKey.to_vec(),key);assert_eq!(s.f_13_g_key.to_vec(),key);
    assert!(state.f_11_g_valid&&state.f_12_g_err.is_nil()&&state.f_36_g_prefetchArmed==!initial);
    assert_eq!(top.f_4_g_Index,index);assert_eq!(i64::from(s.f_15_g_index),index);
    let r=&s.f_1_g_ref;let l=&r.f_2_g_Log;let data=s.f_2_g_data.to_vec();
    eprintln!("index {} key={} leafkey={} root=9 stack={}/{}/{} ref={}/{}/{}/{}/{}/{} data={}/{:x}",index,
       hex(&state.f_13_g_currKey.to_vec()),hex(&s.f_13_g_key.to_vec()),state.f_5_g_stack.len(),state.f_5_g_stack.cap(),top.f_4_g_Index,
       r.f_0_g_Kind,r.f_1_g_Page,l.f_0_g_FileID,l.f_1_g_Offset,l.f_2_g_RecordLengthHint,l.f_3_g_SubIndex,data.len(),Sha256::digest(&data));
    eprintln!("leaf {}/{} layout={}/{}/{}/{}/{} keyrange={}/{} scratch={}/{} state={}/{}/{}/{}/{} flags={}/{}",
       s.f_15_g_index,s.f_3_g_count,s.f_4_g_valDirStart,s.f_5_g_flagsStart,s.f_6_g_prefixStart,s.f_7_g_headerEnd,s.f_8_g_keysBlobBase,
       s.f_17_g_keyStart,s.f_18_g_keyEnd,s.f_11_g_keyScratch.len(),s.f_11_g_keyScratch.cap(),s.f_0_g_valid,s.f_16_g_keyValid,
       s.f_9_g_packedPtr,s.f_10_g_keyInScratch,s.f_12_g_fixedScratch,state.f_16_g_flags,s.f_14_g_flags);
    let p=&state.f_15_g_currPtr;
    eprintln!("iterator {}/{}/{}/{}/{}/{} ptr={} val={}/{} mode={} bound={}/{} valueptr={}/{}/{}",
       state.f_11_g_valid,state.f_36_g_prefetchArmed,state.f_43_g_reverse,state.f_40_g_includeTombstones,state.f_10_g_end.is_nil(),state.f_12_g_err.is_nil(),
       state.f_18_g_ptrOK,state.f_17_g_valOK,state.f_14_g_currVal.is_nil(),state.f_39_g_mode,state.f_37_g_leafEndBound,state.f_38_g_leafSamePageSteps,
       p.f_0_g_Offset,p.f_1_g_Length,p.f_2_g_FileID);
    let backing=if s.f_10_g_keyInScratch{s.f_11_g_keyScratch.clone()}else{s.f_2_g_data.view(Some(s.f_17_g_keyStart),Some(s.f_18_g_keyEnd),None)};
    let alias=s.f_13_g_key.index_place(0).address().same(&backing.index_place(0).address());
    let current=state.f_13_g_currKey.index_place(0).address().same(&s.f_13_g_key.index_place(0).address());
    let capacity=s.f_13_g_key.cap()==backing.cap();
    assert!(alias&&current&&capacity&&s.f_13_g_key.len()==10&&!(index==64&&s.f_10_g_keyInScratch)&&!(index==65&&!s.f_10_g_keyInScratch));
    eprintln!("alias {}/{}/{} len={} caps={}/{}/{}",alias,current,capacity,s.f_13_g_key.len(),s.f_13_g_key.cap(),state.f_13_g_currKey.cap(),backing.cap());
}
pub fn run(reader:&crate::reader::Reader){
    let (it,start,expected)=initialize(reader);
    let mut saved=Vec::new();
    for index in start..=66 {
        let key=&expected[usize::from(index-start)];
        observe(&it,i64::from(index),index==start,key);
        saved.push(it.deref_place().load().f_13_g_currKey.to_vec());
        if index<66{crate::root::s_1_g_Next::<SelectedCuts>(it.clone());}
    }
    assert_eq!(saved,expected);
    let steps=usize::from(66-start);
    assert_eq!(NEXT_ADVANCES.load(Ordering::Relaxed),steps);
    assert_eq!(GET16_CALLS.load(Ordering::Relaxed),2*steps);
    assert_eq!(SETKEY_CALLS.load(Ordering::Relaxed),steps);
    assert_eq!(ENSURE_CALLS.load(Ordering::Relaxed),1);
    eprint!("saved");for key in &saved{eprint!(" {}",hex(key));}eprintln!();
}
