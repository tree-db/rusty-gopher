//! Bounded owned decoder for the actual original TreeDB leaf-log page
//! representation (0xf044, columnar prefix V2, packed ValuePtr, revisions).
//! Mirrors the checked original Node GetLeafEntryViewWithRevision data
//! layout for sequential owned observations. Other original layouts,
//! mutable node aliases and selected-root membership are not claimed.

use crate::vlog_read::ReadPtr;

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
    if page.len()!=PAGE_SIZE {return Err(LeafFault::Corrupt);}
    let hdr=LeafHeader{page_id:le64(page,0)?,checksum:le32(page,8)?,flags:le16(page,12)?,count:le16(page,14)?};
    if verify_checksum && checksum(page)!=hdr.checksum {return Err(LeafFault::Corrupt);}
    if hdr.flags!=PROFILE_FLAGS {return Err(LeafFault::UnsupportedLayout{flags:hdr.flags});}
    let count=usize::from(hdr.count);
    if count==0 {return Ok((hdr,Vec::new()));}
    // Exact original leafColumnarPrefixV2EnsureMeta directories.
    let val_dir=HEADER+count*2;
    let flags_dir=val_dir+count*2;
    let prefix_dir=flags_dir+count;
    let revision_dir=prefix_dir+count*2;
    let header_end=revision_dir+count*8;
    if header_end>page.len(){return Err(LeafFault::Corrupt);}
    let key_base=usize::from(le16(page,HEADER)?);
    if key_base<header_end || key_base>page.len(){return Err(LeafFault::Corrupt);}
    let mut entries:Vec<LeafEntry<'a>>=Vec::with_capacity(count);
    for ix in 0..count {
        let key_start=usize::from(le16(page,HEADER+ix*2)?);
        let key_end=if ix+1<count{usize::from(le16(page,HEADER+(ix+1)*2)?)}else{page.len()};
        if key_start<key_base || key_end<key_start || key_end>page.len(){return Err(LeafFault::Corrupt);}
        let previous=entries.last().map_or(&[][..],|row|row.key.as_slice());
        let prefix=usize::from(le16(page,prefix_dir+ix*2)?);
        if (ix%RESTART==0&&prefix!=0)||prefix>previous.len(){return Err(LeafFault::Corrupt);}
        let suffix=&page[key_start..key_end];
        let key_len=prefix.checked_add(suffix.len()).ok_or(LeafFault::Corrupt)?;
        if key_len>maximum_key_bytes{return Err(LeafFault::KeyBudget);}
        // Original key scratch is a reusable alias; this sequential
        // owned view copies only the visible logical key, not capacity.
        let mut key=Vec::with_capacity(key_len);
        key.extend_from_slice(&previous[..prefix]);key.extend_from_slice(suffix);
        let flags=*page.get(flags_dir+ix).ok_or(LeafFault::Corrupt)?;
        let rev=le64(page,revision_dir+ix*8)?;
        let val_start=usize::from(le16(page,val_dir+ix*2)?);
        let val_end=if ix+1<count{usize::from(le16(page,val_dir+(ix+1)*2)?)}else{key_base};
        if val_start<header_end || val_end<val_start || val_end>key_base{return Err(LeafFault::Corrupt);}
        // Actual original flags: tombstone precedes pointer interpretation.
        // PackedValuePtr exact 12 bytes Offset32|Length32|FileID32 LE.
        let value=if flags&TOMBSTONE!=0 {LeafValue::Tombstone}
        else if flags&POINTER!=0 {
            if val_end-val_start!=12{return Err(LeafFault::Corrupt);}
            LeafValue::Pointer(ReadPtr{offset:u64::from(le32(page,val_start)?),length:le32(page,val_start+4)?,
                file_id:le32(page,val_start+8)?})
        }else{LeafValue::Inline(&page[val_start..val_end])};
        entries.push(LeafEntry{key,value,flags,revision:rev});
    }
    Ok((hdr,entries))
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
    fn fixture()->Vec<u8>{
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
