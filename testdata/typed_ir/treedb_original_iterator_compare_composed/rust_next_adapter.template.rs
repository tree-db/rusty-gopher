// Selected bounded restart: six generated iterator/comparison bodies and one authenticated hand SearchLeaf cut.
use crate::go_memory::{Ptr,Slice};
use crate::go_root_cut_abi::{RootCutError,RootCuts};
use crate::go_memory_types::*;
use sha2::{Digest,Sha256};
use std::sync::atomic::{AtomicUsize,Ordering};
static NEXT_ADVANCES:AtomicUsize=AtomicUsize::new(0);
static GET16_CALLS:AtomicUsize=AtomicUsize::new(0);
static ENSURE_CALLS:AtomicUsize=AtomicUsize::new(0);
static SETKEY_CALLS:AtomicUsize=AtomicUsize::new(0);
static COMPARE_CALLS:AtomicUsize=AtomicUsize::new(0);
static SEARCH_CALLS:AtomicUsize=AtomicUsize::new(0);
fn count(c:&AtomicUsize){c.fetch_add(1,Ordering::Relaxed);}
struct AdvanceCuts;
@ADVANCE_CUT_IMPL@

pub struct SelectedCuts;
@CUT_IMPL@

fn search_checked(receiver:Ptr<@NODE@>,key:Slice<u8>)->(u16,bool,RootCutError) {
    let node=receiver.deref_place().load();
    let raw=node.@N_data@.to_vec();
    let (header,entries)=crate::leaf_read::decode_leaf(&raw,true,65536).expect("unsupported authenticated prefix-V2 selected leaf");
    assert_eq!(header.flags,0xf044);assert_eq!(header.count,node.@N_count@);
    assert_eq!(node.@N_ptype@,4);assert_eq!(usize::from(header.count),entries.len());
    assert!(entries.windows(2).all(|w|w[0].key<w[1].key));
    assert!(!key.is_nil()&&key.len()==10);
    let key=key.to_vec();let index=entries.partition_point(|e|e.key.as_slice()<key.as_slice());
    let found=entries.get(index).is_some_and(|e|e.key==key);
    count(&SEARCH_CALLS);
    (u16::try_from(index).expect("bounded leaf count"),found,RootCutError::Nil)
}


fn seed_get16(s:&Slice<u8>, off:i64)->u16 {
    assert!(off>=0&&off.checked_add(1).unwrap()<s.len(),"out of scope leaf offset");
    u16::from_le_bytes([s.get(off),s.get(off+1)])
}
// Hand construction seed only: actual seek/rebuild is not generated.
fn seed_key(s:&mut @LEAF@,index:u16,key:Slice<u8>,flags:u8,start:i64,end:i64,in_scratch:bool) {
    s.@L_index@=index; s.@L_key@=key; s.@L_flags@=flags;
    s.@L_keyValid@=true; s.@L_keyStart@=start; s.@L_keyEnd@=end; s.@L_keyInScratch@=in_scratch;
}
// Independent physical initialization only; all subsequent scratch movement is generated.
fn initialize(reader:&crate::reader::Reader)->(Ptr<@ITER@>,u16,Vec<Vec<u8>>){
    let (file,offset,hint,sub,raw)=reader.next_witness_first_leaf().expect("authenticated first leaf");
    let (header,entries)=crate::leaf_read::decode_leaf(&raw,true,65536).expect("authenticated exact prefix-V2 first leaf");
    assert_eq!(header.flags,0xf044);assert!(entries.windows(2).all(|w|w[0].key<w[1].key));
    let at=entries.partition_point(|e|e.key.as_slice()<b"alpha/0078".as_slice());
    assert!(at==77&&entries[at].key.as_slice()==b"alpha/0078");
    let expected=entries[at..=81].iter().map(|e|{assert_eq!(e.flags&2,0);e.key.clone()}).collect::<Vec<_>>();
    for (i,key) in expected.iter().enumerate(){assert_eq!(key.as_slice(),format!("alpha/{:04}",78+i).as_bytes());}
    assert_eq!(entries[82].key.as_slice(),b"alpha/0083");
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
    let mut log:@LOG@=Default::default();
    log.@R_FileID@=file;log.@R_Offset@=offset;
    log.@R_RecordLengthHint@=hint;log.@R_SubIndex@=sub;
    let mut reference:@REF@=Default::default();
    reference.@F_Kind@=1;reference.@F_Log@=log;
    let mut leaf:@LEAF@=Default::default();
    leaf.@L_valid@=true;leaf.@L_ref@=reference;leaf.@L_data@=data.clone();
    leaf.@L_count@=count;leaf.@L_valDirStart@=val_dir;leaf.@L_flagsStart@=flags_start;
    leaf.@L_prefixStart@=prefix_start;leaf.@L_headerEnd@=header_end;
    leaf.@L_keysBlobBase@=keys_blob_base;leaf.@L_packedPtr@=true;leaf.@L_keyScratch@=scratch;
    seed_key(&mut leaf,index,key.clone(),flags,key_start,key_end,in_scratch);
    let mut node:@NODE@=Default::default();
    node.@N_data@=data;node.@N_count@=count;node.@N_ptype@=4;
    let mut top:@ITEM@=Default::default();top.@C_Node@=node;top.@C_Index@=i64::from(index);
    let stack:Slice<@ITEM@>=Slice::make(2,16);stack.set(1,top);
    // The first stack element does not enter this in-leaf route; its
    // inactive projected fields are zero, not a claim about Go layout.
    let mut out:@ITER@=Default::default();
    out.@I_stack@=stack;out.@I_leafState@=leaf;out.@I_valid@=true;
    out.@I_currKey@=key;out.@I_flags@=flags;out.@I_ptrOK@=flags&1==0;
    out.@I_leafEndBound@=-1;
    out.@I_end@=Slice::literal(b"alpha/0083".to_vec());
    (Ptr::new(out),index,expected)
}
fn hex(data:&[u8])->String { data.iter().map(|b|format!("{b:02x}")).collect() }
fn observe(it:&Ptr<@ITER@>,index:i64,step:i64,key:&[u8]){
    let state=it.deref_place().load();let s=&state.@I_leafState@;let top=state.@I_stack@.get(1);
    assert_eq!(state.@I_currKey@.to_vec(),key);assert_eq!(s.@L_key@.to_vec(),key);
    let valid=step<5;let leaf_index=if valid{index}else{81};
    assert!(state.@I_valid@==valid&&state.@I_err@.is_nil()&&state.@I_prefetchArmed@==(step!=0));
    assert!(!state.@I_end@.is_nil());assert_eq!(state.@I_leafEndBound@,if step<4{-1}else{82});
    assert_eq!(state.@I_leafSamePageSteps@,step.min(4));
    assert_eq!(top.@C_Index@,index);assert_eq!(i64::from(s.@L_index@),leaf_index);
    let r=&s.@L_ref@;let l=&r.@F_Log@;let data=s.@L_data@.to_vec();
    eprintln!("index {} key={} leafkey={} root=9 stack={}/{}/{} ref={}/{}/{}/{}/{}/{} data={}/{:x}",index,
       hex(&state.@I_currKey@.to_vec()),hex(&s.@L_key@.to_vec()),state.@I_stack@.len(),state.@I_stack@.cap(),top.@C_Index@,
       r.@F_Kind@,r.@F_Page@,l.@R_FileID@,l.@R_Offset@,l.@R_RecordLengthHint@,l.@R_SubIndex@,data.len(),Sha256::digest(&data));
    eprintln!("leaf {}/{} layout={}/{}/{}/{}/{} keyrange={}/{} scratch={}/{} state={}/{}/{}/{}/{} flags={}/{}",
       s.@L_index@,s.@L_count@,s.@L_valDirStart@,s.@L_flagsStart@,s.@L_prefixStart@,s.@L_headerEnd@,s.@L_keysBlobBase@,
       s.@L_keyStart@,s.@L_keyEnd@,s.@L_keyScratch@.len(),s.@L_keyScratch@.cap(),s.@L_valid@,s.@L_keyValid@,
       s.@L_packedPtr@,s.@L_keyInScratch@,s.@L_fixedScratch@,state.@I_flags@,s.@L_flags@);
    let p=&state.@I_currPtr@;
    eprintln!("iterator {}/{}/{}/{}/{}/{} ptr={} val={}/{} mode={} bound={}/{} valueptr={}/{}/{}",
       state.@I_valid@,state.@I_prefetchArmed@,state.@I_reverse@,state.@I_includeTombstones@,state.@I_end@.is_nil(),state.@I_err@.is_nil(),
       state.@I_ptrOK@,state.@I_valOK@,state.@I_currVal@.is_nil(),state.@I_mode@,state.@I_leafEndBound@,state.@I_leafSamePageSteps@,
       p.@P_Offset@,p.@P_Length@,p.@P_FileID@);
    if !valid{return;}
    let backing=if s.@L_keyInScratch@{s.@L_keyScratch@.clone()}else{s.@L_data@.view(Some(s.@L_keyStart@),Some(s.@L_keyEnd@),None)};
    let alias=s.@L_key@.index_place(0).address().same(&backing.index_place(0).address());
    let current=state.@I_currKey@.index_place(0).address().same(&s.@L_key@.index_place(0).address());
    let capacity=s.@L_key@.cap()==backing.cap();
    assert!(alias&&current&&capacity&&s.@L_key@.len()==10&&!(index==80&&s.@L_keyInScratch@)&&!(index==81&&!s.@L_keyInScratch@));
    eprintln!("alias {}/{}/{} len={} caps={}/{}/{}",alias,current,capacity,s.@L_key@.len(),s.@L_key@.cap(),state.@I_currKey@.cap(),backing.cap());
}
pub fn run(reader:&crate::reader::Reader){
    let (it,start,expected)=initialize(reader);
    let mut saved=Vec::new();
    for index in start..=81 {
        let key=&expected[usize::from(index-start)];
        observe(&it,i64::from(index),i64::from(index-start),key);
        saved.push(it.deref_place().load().@I_currKey@.to_vec());
        crate::root::@ROOT@::<SelectedCuts>(it.clone());
    }
    observe(&it,82,5,expected.last().unwrap());
    assert_eq!(saved,expected);
    let steps=usize::from(81-start);
    assert_eq!(NEXT_ADVANCES.load(Ordering::Relaxed),steps);
    assert_eq!(GET16_CALLS.load(Ordering::Relaxed),2*steps);
    assert_eq!(SETKEY_CALLS.load(Ordering::Relaxed),steps);
    assert_eq!(ENSURE_CALLS.load(Ordering::Relaxed),1);
    assert_eq!(COMPARE_CALLS.load(Ordering::Relaxed),3);
    assert_eq!(SEARCH_CALLS.load(Ordering::Relaxed),1);
    eprint!("saved");for key in &saved{eprint!(" {}",hex(key));}eprintln!();
}
