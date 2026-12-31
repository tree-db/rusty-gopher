//! Bounded owned decoder for the actual original TreeDB leaf-log page
//! representation (0xf044, columnar prefix V2, packed ValuePtr, revisions).
//! Mirrors the checked original Node GetLeafEntryViewWithRevision data
//! layout for sequential owned observations. Other original layouts,
//! mutable node aliases and selected-root membership are not claimed.

use crate::vlog_read::ReadPtr;
use crate::generated_keyflags::GeneratedPageKeys;
use crate::generated_combined::GeneratedCombinedScan;
use crate::go_memory_types::Record_32;

const PAGE_SIZE:usize=4096;
const HEADER:usize=16;
const PROFILE_FLAGS:u16=0xf044;
const RESTART:usize=16;
const POINTER:u8=1;
const TOMBSTONE:u8=2;

#[derive(Debug,PartialEq,Eq)]
pub(crate) enum LeafFault {
    Corrupt,
    UnsupportedLayout { flags:u16 },
    KeyBudget,
    GeneratedKey,
}
#[derive(Clone,Copy,Debug)]
pub(crate) enum LeafValue<'a> {
    Inline(&'a [u8]),
    Pointer(ReadPtr),
    Tombstone,
}
#[derive(Clone,Debug)]
pub(crate) struct LeafEntry<'a> {
    pub(crate) key:Vec<u8>,
    pub(crate) value:LeafValue<'a>,
    pub(crate) flags:u8,
    pub(crate) revision:u64,
}
pub(crate) struct LeafHeader {
    pub(crate) page_id:u64,
    pub(crate) checksum:u32,
    pub(crate) flags:u16,
    pub(crate) count:u16,
}

fn le16(raw:&[u8],offset:usize)->Result<u16,LeafFault>{
    let end=offset.checked_add(2).ok_or(LeafFault::Corrupt)?;
    Ok(u16::from_le_bytes(raw.get(offset..end).ok_or(LeafFault::Corrupt)?.try_into().map_err(|_|LeafFault::Corrupt)?))
}
fn le32(raw:&[u8],offset:usize)->Result<u32,LeafFault>{
    let end=offset.checked_add(4).ok_or(LeafFault::Corrupt)?;
    Ok(u32::from_le_bytes(raw.get(offset..end).ok_or(LeafFault::Corrupt)?.try_into().map_err(|_|LeafFault::Corrupt)?))
}
fn le64(raw:&[u8],offset:usize)->Result<u64,LeafFault>{
    let end=offset.checked_add(8).ok_or(LeafFault::Corrupt)?;
    Ok(u64::from_le_bytes(raw.get(offset..end).ok_or(LeafFault::Corrupt)?.try_into().map_err(|_|LeafFault::Corrupt)?))
}

/// Independent portable IEEE page checksum, bytes [8:12] treated as zero,
/// exactly as original engine/page.CalculateChecksum. Leaf-log page ID0
/// is legitimate; original leaf-log validation doesn't require a pager ID.
fn checksum(page:&[u8])->u32{
    let mut crc=0xffff_ffffu32;
    for (i,&byte) in page.iter().enumerate(){
        crc ^= u32::from(if (8..12).contains(&i){0}else{byte});
        for _ in 0..8 {crc=if crc&1==1{(crc>>1)^0xedb8_8320}else{crc>>1};}
    }
    !crc
}

pub(crate) fn decode_leaf<'a>(page:&'a [u8],verify_checksum:bool,maximum_key_bytes:usize)
    ->Result<(LeafHeader,Vec<LeafEntry<'a>>),LeafFault>{
    let (hdr,rows,search)=decode_leaf_query(page,verify_checksum,maximum_key_bytes,None)?;
    if search.is_some(){return Err(LeafFault::GeneratedKey);}
    Ok((hdr,rows))
}
pub(crate) fn decode_leaf_query<'a>(page:&'a [u8],verify_checksum:bool,maximum_key_bytes:usize,target:Option<&[u8]>)
    ->Result<(LeafHeader,Vec<LeafEntry<'a>>,Option<(usize,bool)>),LeafFault>{
    decode_leaf_impl(page,verify_checksum,maximum_key_bytes,target,None)
}
pub(crate) fn decode_leaf_scan<'a>(page:&'a [u8],verify_checksum:bool,maximum_key_bytes:usize,scan:&mut GeneratedCombinedScan,reference:Record_32)
    ->Result<(LeafHeader,Vec<LeafEntry<'a>>,Option<(usize,bool)>),LeafFault>{
    decode_leaf_impl(page,verify_checksum,maximum_key_bytes,None,Some((scan,reference)))
}
fn decode_leaf_impl<'a>(page:&'a [u8],verify_checksum:bool,maximum_key_bytes:usize,target:Option<&[u8]>,mut range:Option<(&mut GeneratedCombinedScan,Record_32)>)
    ->Result<(LeafHeader,Vec<LeafEntry<'a>>,Option<(usize,bool)>),LeafFault>{
    if target.is_some()&&range.is_some(){return Err(LeafFault::GeneratedKey);}
    if page.len()!=PAGE_SIZE {return Err(LeafFault::Corrupt);}
    let hdr=LeafHeader{page_id:le64(page,0)?,checksum:le32(page,8)?,flags:le16(page,12)?,count:le16(page,14)?};
    if verify_checksum && checksum(page)!=hdr.checksum {return Err(LeafFault::Corrupt);}
    if hdr.flags!=PROFILE_FLAGS {return Err(LeafFault::UnsupportedLayout{flags:hdr.flags});}
    let count=usize::from(hdr.count);
    if count==0 {if range.is_some(){return Err(LeafFault::Corrupt);}GeneratedPageKeys::new(page)?.finish(page,0,0,0)?;return Ok((hdr,Vec::new(),None));}
    // Exact original leafColumnarPrefixV2EnsureMeta directories.
    let val_dir=HEADER+count*2;
    let flags_dir=val_dir+count*2;
    let prefix_dir=flags_dir+count;
    let revision_dir=prefix_dir+count*2;
    let header_end=revision_dir+count*8;
    if header_end>page.len(){return Err(LeafFault::Corrupt);}
    let key_base=usize::from(le16(page,HEADER)?);
    if key_base<header_end || key_base>page.len(){return Err(LeafFault::Corrupt);}
    // Finish all handwritten structural validation before entering any
    // generated function. Store only checked lengths/offsets and flags;
    // never reconstruct key bytes, value pointer fields or revisions.
    let mut checked:Vec<(usize,Option<usize>,u8,usize,usize,u64,usize,usize,usize)>=Vec::with_capacity(count);
    let mut previous_len=0usize;
    let mut expected_packed=0usize;
    for ix in 0..count {
        let key_start=usize::from(le16(page,HEADER+ix*2)?);
        let key_end=if ix+1<count{usize::from(le16(page,HEADER+(ix+1)*2)?)}else{page.len()};
        if key_start<key_base || key_end<key_start || key_end>page.len(){return Err(LeafFault::Corrupt);}
        let prefix=usize::from(le16(page,prefix_dir+ix*2)?);
        if (ix%RESTART==0&&prefix!=0)||prefix>previous_len{return Err(LeafFault::Corrupt);}
        let key_len=prefix.checked_add(key_end-key_start).ok_or(LeafFault::Corrupt)?;
        if key_len>maximum_key_bytes{return Err(LeafFault::KeyBudget);}
        let flags=*page.get(flags_dir+ix).ok_or(LeafFault::Corrupt)?;
        let direct_offset=if prefix==0{Some(key_start)}else{None};
        let rev_start=revision_dir+ix*8;
        let checked_revision=le64(page,rev_start)?; // independent scalar oracle, never an accepted revision
        let val_start=usize::from(le16(page,val_dir+ix*2)?);
        let val_end=if ix+1<count{usize::from(le16(page,val_dir+(ix+1)*2)?)}else{key_base};
        if val_start<header_end || val_end<val_start || val_end>key_base{return Err(LeafFault::Corrupt);}
        // Actual original flags: tombstone precedes pointer interpretation.
        // PackedValuePtr exact 12 bytes Offset32|Length32|FileID32 LE.
        if flags&TOMBSTONE==0 && flags&POINTER!=0 {
            if val_end-val_start!=12{return Err(LeafFault::Corrupt);}
            expected_packed+=1;
        }
        checked.push((key_len,direct_offset,flags,val_start,val_end,checked_revision,prefix,key_start,key_end));
        previous_len=key_len;
    }
    let mut keys=if let Some((scan,reference))=range.as_mut(){
        let (data,node)=scan.begin_page(reference.clone(),page,count)?;
        GeneratedPageKeys::from_checked_page(data,node,page)?
    }else{GeneratedPageKeys::new(page)?};
    let mut entries:Vec<LeafEntry<'a>>=Vec::with_capacity(count);
    for (ix,(key_len,direct_offset,raw_flags,raw_start,raw_end,checked_revision,prefix,key_start,key_end)) in checked.into_iter().enumerate(){
        let before=if range.is_some(){entries.last().map(|row|row.key.clone())}else{None};
        let (key,flags)=if let Some((scan,_))=range.as_mut(){
            let answer=scan.key_flags(ix,key_len,direct_offset,raw_flags)?;
            keys.record_combined_key(ix,direct_offset.is_some()&&key_len>0)?;answer
        }else{keys.key_flags(ix,key_len,direct_offset,raw_flags)?};
        // Validate against raw bytes and the previous already-owned generated
        // key only. A mismatch refuses; no host reconstruction or fallback.
        let previous=entries.last().map_or(&[][..],|row|row.key.as_slice());
        if range.is_some()&&(before.as_deref()!=entries.last().map(|row|row.key.as_slice())||key.get(..prefix)!=previous.get(..prefix)||key.get(prefix..)!=page.get(key_start..key_end)){return Err(LeafFault::GeneratedKey);}
        let (start,end,revision,pointer)=keys.value_parts(ix,flags,raw_start,raw_end)?;
        if revision!=checked_revision{return Err(LeafFault::GeneratedKey);}
        let value=if flags&TOMBSTONE!=0{LeafValue::Tombstone}
        else if flags&POINTER!=0{LeafValue::Pointer(pointer.ok_or(LeafFault::GeneratedKey)?)}
        else{LeafValue::Inline(page.get(start..end).ok_or(LeafFault::GeneratedKey)?)};
        entries.push(LeafEntry{key,value,flags,revision});
    }
    // Preserve the existing outer reader's exact invalid-order refusal.
    // Only a fully decoded, locally sorted page reaches original search;
    // the reader still checks parent bounds and the selected value closure.
    let sorted=!entries.windows(2).any(|p|p[0].key>=p[1].key);
    let search=match target{
        Some(key) if sorted=>{crate::reader_driver::observe_tagged_page(key,page)?;Some(keys.search(key,&entries)?)},
        _=>None,
    };
    let expected_search=if target.is_some()&&sorted{1}else{0};
    keys.finish(page,count,expected_packed,expected_search)?;
    if let Some((scan,_))=range.as_mut(){scan.finish_page(page,count)?;}
    Ok((hdr,entries,search))
}

#[cfg(test)]
mod stored_leaf_tests {
    use super::*;
    fn p16(page:&mut [u8],off:usize,v:u16){page[off..off+2].copy_from_slice(&v.to_le_bytes());}
    fn p32(page:&mut [u8],off:usize,v:u32){page[off..off+4].copy_from_slice(&v.to_le_bytes());}
    fn p64(page:&mut [u8],off:usize,v:u64){page[off..off+8].copy_from_slice(&v.to_le_bytes());}
    /// Neutral authored columnar prefix V2 page. 3 entries: first pointer,
    /// second empty inline, third tombstone. Exact source dir order and
    /// prefix/revision/packed pointer bits; no fixture-specific key schema.
    pub(crate) fn fixture()->Vec<u8>{
        let mut p=vec![0;PAGE_SIZE];p16(&mut p,12,PROFILE_FLAGS);p16(&mut p,14,3);
        // key offsets 16,18,20; values offsets 22,24,26; flags28..31;
        // prefix31,33,35; revisions37,45,53; header end61.
        p16(&mut p,16,4090);p16(&mut p,18,4093);p16(&mut p,20,4094);
        p16(&mut p,22,4078);p16(&mut p,24,4090);p16(&mut p,26,4090);
        p[28]=POINTER;p[29]=0;p[30]=TOMBSTONE;
        p16(&mut p,31,0);p16(&mut p,33,2);p16(&mut p,35,2);
        p64(&mut p,37,7);p64(&mut p,45,8);p64(&mut p,53,9);
        p32(&mut p,4078,0x12345678);p32(&mut p,4082,0x40000055);p32(&mut p,4086,0x80000001);
        p[4090..].copy_from_slice(b"abcdfg");
        let crc=checksum(&p);p32(&mut p,8,crc);p
    }
    #[test]
    fn packed_ptr_prefix_inline_empty_and_revision_tombstone() {
        let p=fixture();let (h,rows)=decode_leaf(&p,true,4096).unwrap();
        assert_eq!(h.count,3);assert_eq!(rows[0].key,b"abc".to_vec());
        assert_eq!(rows[1].key,b"abd".to_vec());assert_eq!(rows[2].key,b"abfg".to_vec());
        assert_eq!((rows[0].revision,rows[1].revision,rows[2].revision),(7,8,9));
        match rows[0].value {LeafValue::Pointer(ptr)=>assert_eq!((ptr.offset,ptr.length,ptr.file_id),(0x12345678,0x40000055,0x80000001)),
            _=>panic!("different packed ptr")};
        assert!(matches!(rows[1].value,LeafValue::Inline(v) if v.is_empty()));
        assert!(matches!(rows[2].value,LeafValue::Tombstone));
    }
    #[test]
    fn combined_preflight_refuses_before_any_original_state_attempt(){
        let page=fixture();
        let mut reference=Record_32::default();
        reference.f_0_g_Kind=1;
        let initial=crate::generated_combined::attempt_counts();
        let mut scan=GeneratedCombinedScan::lazy();
        let mut bad=page.clone();p16(&mut bad,35,9); // late row checked prefix > previous key
        assert!(matches!(decode_leaf_scan(&bad,false,4096,&mut scan,reference.clone()),Err(LeafFault::Corrupt)));
        assert_eq!(crate::generated_combined::attempt_counts(),initial);
        assert!(matches!(decode_leaf_scan(&page,true,2,&mut scan,reference),Err(LeafFault::KeyBudget)));
        assert_eq!(crate::generated_combined::attempt_counts(),initial);
        assert_eq!(scan.attempts(),0);
    }
    #[test]
    fn same_ref_mismatch_refuses_before_original_init(){
        // The Rust test harness replaces main: run its exact generated
        // initializer sequence once on this isolated positive test thread.
        crate::go_iter_startup::initialize();
        crate::ir_pkg_3_g_node::s_9_g_init_vars_3();
        let page=fixture();
        let mut reference=Record_32::default();
        reference.f_0_g_Kind=1;
        reference.f_2_g_Log.f_0_g_FileID=7;
        reference.f_2_g_Log.f_1_g_Offset=64;
        reference.f_2_g_Log.f_2_g_RecordLengthHint=128;
        let mut scan=GeneratedCombinedScan::lazy();
        let (_,rows,search)=decode_leaf_scan(&page,true,4096,&mut scan,reference.clone()).expect("RG_A19_SR_FIRST_DECODE");
        assert!(search.is_none(),"RG_A19_SR_FIRST_SEARCH");
        assert_eq!(scan.attempts(),1,"RG_A19_SR_FIRST_ATTEMPTS");
        assert_eq!(scan.short_scratch_calls(),0,"RG_A19_SR_FIRST_SHORT_SCRATCH");
        let initial=crate::generated_combined::attempt_counts();
        let saved=rows[1].key.clone();
        let mut wrong=reference.clone();
        wrong.f_2_g_Log.f_2_g_RecordLengthHint=129;
        assert!(matches!(scan.begin_page(wrong,&page,3),Err(LeafFault::GeneratedKey)),"RG_A19_SR_DESCRIPTOR_REFUSAL");
        assert_eq!(scan.attempts(),1,"RG_A19_SR_DESCRIPTOR_LOCAL_ATTEMPTS");
        assert_eq!(crate::generated_combined::attempt_counts(),initial,"RG_A19_SR_DESCRIPTOR_GLOBAL_ATTEMPTS");
        let mut other=page.clone();other[4095]^=1;
        assert!(matches!(scan.begin_page(reference.clone(),&other,3),Err(LeafFault::GeneratedKey)),"RG_A19_SR_BACKING_REFUSAL");
        assert_eq!(scan.attempts(),1,"RG_A19_SR_BACKING_LOCAL_ATTEMPTS");
        assert_eq!(crate::generated_combined::attempt_counts(),initial,"RG_A19_SR_BACKING_GLOBAL_ATTEMPTS");
        let (_,again,_)=decode_leaf_scan(&page,true,4096,&mut scan,reference).expect("RG_A19_SR_SECOND_DECODE");
        assert_eq!(scan.attempts(),2,"RG_A19_SR_SECOND_ATTEMPTS");
        assert_eq!(scan.short_scratch_calls(),1,"RG_A19_SR_SECOND_SHORT_SCRATCH");
        assert_eq!(crate::generated_combined::attempt_counts(),(initial.0,initial.1+1),"RG_A19_SR_SECOND_GLOBAL_ATTEMPTS");
        assert_eq!(saved,b"abd".to_vec(),"RG_A19_SR_EXPECTED_KEY");
        assert_eq!(rows[1].key,saved,"RG_A19_SR_OWNED_KEY");
        assert_eq!(again[1].key,saved,"RG_A19_SR_REPEATED_KEY");
    }
    #[test]
    fn checksum_flags_budget_prefix_and_bounds_fail_closed() {
        let mut p=fixture();p[8]^=1;
        assert!(matches!(decode_leaf(&p,true,4096),Err(LeafFault::Corrupt)));
        assert!(decode_leaf(&p,false,4096).is_ok());
        assert!(matches!(decode_leaf(&p,false,2),Err(LeafFault::KeyBudget)));
        p16(&mut p,31,1);assert!(matches!(decode_leaf(&p,false,4096),Err(LeafFault::Corrupt)));
        let mut p=fixture();p16(&mut p,24,4089);
        assert!(matches!(decode_leaf(&p,false,4096),Err(LeafFault::Corrupt)));
        let mut p=fixture();p16(&mut p,12,4);
        assert!(matches!(decode_leaf(&p,false,4096),Err(LeafFault::UnsupportedLayout{flags:4})));
    }
}
