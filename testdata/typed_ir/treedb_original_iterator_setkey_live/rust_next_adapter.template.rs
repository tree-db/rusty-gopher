// Selected first-leaf consecutive advance with generated original setKey. Other cuts refuse.
use crate::go_memory::{Ptr,Slice};
use crate::go_root_cut_abi::{RootCutError,RootCuts};
use crate::go_memory_types::*;
use sha2::{Digest,Sha256};

pub struct SelectedCuts;
@CUT_IMPL@

fn get16(s:&Slice<u8>, off:i64)->u16 {
    assert!(off>=0&&off.checked_add(1).unwrap()<s.len(),"out of scope leaf offset");
    u16::from_le_bytes([s.get(off),s.get(off+1)])
}
// Hand construction seed only: actual seek/rebuild is not generated.
fn seed_key(s:&mut @LEAF@,index:u16,key:Slice<u8>,flags:u8,start:i64,end:i64,in_scratch:bool) {
    s.@L_index@=index; s.@L_key@=key; s.@L_flags@=flags;
    s.@L_keyValid@=true; s.@L_keyStart@=start; s.@L_keyEnd@=end; s.@L_keyInScratch@=in_scratch;
}
fn advance_checked(receiver:Ptr<@LEAF@>,index:u16)->(Slice<u8>,u8,RootCutError) {
    let place=receiver.deref_place();
    let mut s=place.load();
    // Scope is successful consecutive prefix-V2 leaf movement only.
    // The original generated Next, not this cut, chooses the iterator
    // branch and updates its stack/current fields.
    assert!(s.@L_valid@&&s.@L_keyValid@&&index<s.@L_count@&&s.@L_index@.checked_add(1)==Some(index));
    let data=s.@L_data@.clone();
    let flags=data.get(s.@L_flagsStart@+i64::from(index));
    let prefix=i64::from(get16(&data,s.@L_prefixStart@+2*i64::from(index)));
    assert!(prefix<=s.@L_key@.len());
    let start=s.@L_keyEnd@;
    let end=if index+1<s.@L_count@{i64::from(get16(&data,16+2*i64::from(index+1)))}else{data.len()};
    assert!(start>=s.@L_keysBlobBase@&&end>=start&&end<=data.len());
    let suffix=data.view(Some(start),Some(end),None);
    let key;
    let in_scratch;
    if index&15==0 || prefix==0 {
        assert!(index&15!=0 || prefix==0);
        key=suffix;
        in_scratch=false;
    } else {
        let total=prefix.checked_add(suffix.len()).unwrap();
        if s.@L_keyInScratch@&&s.@L_keyScratch@.cap()>=total {
            let cur=s.@L_keyScratch@.view(None,Some(total),None);
            cur.view(Some(prefix),None,None).copy_from(&suffix);
            s.@L_keyScratch@=cur.clone();
            key=cur;
        } else {
            let prev=s.@L_key@.clone();
            if s.@L_keyScratch@.cap()<total{
                assert!(!s.@L_fixedScratch@,"out of scope fixed scratch refusal");
                s.@L_keyScratch@=Slice::make(total,total);
            }
            let cur=s.@L_keyScratch@.view(None,Some(total),None);
            cur.copy_from(&prev.view(None,Some(prefix),None));
            cur.view(Some(prefix),None,None).copy_from(&suffix);
            s.@L_keyScratch@=cur.clone();key=cur;
        }
        in_scratch=true;
    }
    // Commit only the preceding original scratch descriptor mutation,
    // then call the independently type-bound generated original method
    // on the SAME live receiver pointer (not a detached copied record).
    place.store(s);
    crate::setkey_generated::@SETKEY@(receiver.clone(),index,key.clone(),flags,start,end,in_scratch);
    let actual=place.load();assert_eq!(actual.@L_index@,index);
    assert!(actual.@L_key@.index_place(0).address().same(&key.index_place(0).address()));
    (key,flags,RootCutError::Nil)
}
fn initialize(reader:&crate::reader::Reader)->(Ptr<@ITER@>,u16,Vec<Vec<u8>>){
    let (file,offset,hint,sub,raw)=reader.next_witness_first_leaf().expect("authenticated first leaf");
    let (header,entries)=crate::leaf_read::decode_leaf(&raw,true,65536).expect("authenticated exact prefix-V2 first leaf");
    assert_eq!(header.flags,0xf044);assert!(entries.windows(2).all(|w|w[0].key<w[1].key));
    let at=entries.partition_point(|e|e.key.as_slice()<b"alpha/0014".as_slice());
    assert!((12..=15).contains(&at)&&entries[at].key.as_slice()==b"alpha/0014");
    let expected=entries[at..=17].iter().map(|e|{assert_eq!(e.flags&2,0);e.key.clone()}).collect::<Vec<_>>();
    let data=Slice::literal(raw);
    assert!(data.len()>=16 && get16(&data,12)==0xf044);
    let count=get16(&data,14);assert_eq!(count,160);
    let val_dir=16+2*i64::from(count);
    let flags_start=val_dir+2*i64::from(count);
    let prefix_start=flags_start+i64::from(count);
    let header_end=prefix_start+2*i64::from(count)+8*i64::from(count);
    let keys_blob_base=i64::from(get16(&data,16));
    assert!(header_end<=keys_blob_base&&keys_blob_base<=data.len());
    let index=u16::try_from(at).unwrap();
    let restart=index-(index&15);
    let read_meta=|i:u16|{
        let start=i64::from(get16(&data,16+2*i64::from(i)));
        let end=if i+1<count{i64::from(get16(&data,16+2*i64::from(i+1)))}else{data.len()};
        let prefix=i64::from(get16(&data,prefix_start+2*i64::from(i)));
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
    (Ptr::new(out),index,expected)
}
fn hex(data:&[u8])->String { data.iter().map(|b|format!("{b:02x}")).collect() }
fn observe(it:&Ptr<@ITER@>,index:i64,initial:bool,key:&[u8]){
    let state=it.deref_place().load();let s=&state.@I_leafState@;let top=state.@I_stack@.get(1);
    assert_eq!(state.@I_currKey@.to_vec(),key);assert_eq!(s.@L_key@.to_vec(),key);
    assert!(state.@I_valid@&&state.@I_err@.is_nil()&&state.@I_prefetchArmed@==!initial);
    assert_eq!(top.@C_Index@,index);assert_eq!(i64::from(s.@L_index@),index);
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
    let backing=if s.@L_keyInScratch@{s.@L_keyScratch@.clone()}else{s.@L_data@.view(Some(s.@L_keyStart@),Some(s.@L_keyEnd@),None)};
    let alias=s.@L_key@.index_place(0).address().same(&backing.index_place(0).address());
    let current=state.@I_currKey@.index_place(0).address().same(&s.@L_key@.index_place(0).address());
    let capacity=s.@L_key@.cap()==backing.cap();
    assert!(alias&&current&&capacity&&s.@L_key@.len()==10&&!(index==16&&s.@L_keyInScratch@)&&!(index==17&&!s.@L_keyInScratch@));
    eprintln!("alias {}/{}/{} len={}",alias,current,capacity,s.@L_key@.len());
}
pub fn run(reader:&crate::reader::Reader){
    let (it,start,expected)=initialize(reader);
    let mut saved=Vec::new();
    for index in start..=17 {
        let key=&expected[usize::from(index-start)];
        observe(&it,i64::from(index),index==start,key);
        saved.push(it.deref_place().load().@I_currKey@.to_vec());
        if index<17{crate::root::@ROOT@::<SelectedCuts>(it.clone());}
    }
    assert_eq!(saved,expected);
    eprint!("saved");for key in &saved{eprint!(" {}",hex(key));}eprintln!();
}
