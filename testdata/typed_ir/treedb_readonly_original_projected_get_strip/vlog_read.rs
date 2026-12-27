//! Bounded original readonly VLog owned-byte read composition.
//! Direct real same-owned File positional reads, source record layout,
//! IEEE CRC, grouped offsets/trailer, dict0 ZSTD/MinLZ and compact leaves.
//! This is not yet an admitted Go ABI/resource method. Host faults and
//! valid but unsupported codec scopes stay distinct from original sentinels.

use crate::codec::{decompress_dict0_frame, DecodedFrame, FrameDecodeFailure};
use crate::go_native_local_inventory::{LocalInventoryHandle, LocalInventoryReadFault, with_local_inventory_ref};

const RECORD_HEADER: usize = 20;
const GROUPED: u32 = 0x4000_0000;
const COMPRESSED: u32 = 0x8000_0000;
const SUB_LOW: u32 = 0x3c00_0000;
const SUB_HI: u32 = 0x0300_0000;
const SUB_TOP: u32 = 0x0080_0000;
const COMPACT_MAGIC: &[u8;8] = b"\x8aLFPG\x01\x91\x3c";

#[derive(Clone, Copy, Debug)]
pub(crate) struct ReadPtr {
    pub(crate) offset: u64,
    pub(crate) length: u32,
    pub(crate) file_id: u32,
}

#[derive(Debug)]
pub(crate) enum ReadFault {
    Corrupt,
    RecordTooLarge,
    UnsupportedTemplatePayload,
    // UnsupportedProfile is not an original Go error mapping.
    UnsupportedProfile { codec_id: u8, dict_id: u64 },
    DecodedBudget { length: usize, maximum: usize },
    Zstd(std::io::Error),
    Host(LocalInventoryReadFault),
    DifferentOwnerMetadata,
    GeneratedTrailerBridge(rg_valuelog_strip_fragment::StripFault),
    CheckpointFrontier,
}

fn record_len_hint(ptr: ReadPtr) -> u32 {
    let mut mask = COMPRESSED | GROUPED | SUB_LOW;
    if ptr.length & GROUPED != 0 { mask |= SUB_HI | SUB_TOP; }
    ptr.length & !mask
}
fn sub_index(ptr: ReadPtr) -> usize {
    if ptr.length & GROUPED == 0 { return 0; }
    let mut idx = ((ptr.length & SUB_LOW) >> 26) as u8;
    idx |= (((ptr.length & SUB_HI) >> 24) as u8) << 5;
    if ptr.length & COMPRESSED != 0 { idx |= 0x10; }
    if ptr.length & SUB_TOP != 0 { idx |= 0x80; }
    usize::from(idx)
}

const fn make_ieee() -> [u32;256] {
    let mut table=[0u32;256];let mut i=0;
    while i<256 {
        let mut n=i as u32;let mut j=0;
        while j<8 {n=if n&1==1 {(n>>1)^0xedb8_8320} else {n>>1};j+=1;}
        table[i]=n;i+=1;
    }
    table
}
const IEEE: [u32;256]=make_ieee();
fn crc_parts(parts:&[&[u8]]) -> u32 {
    let mut crc=0xffff_ffffu32;
    for part in parts {
        for &b in *part { crc=IEEE[((crc as u8)^b)as usize]^(crc>>8); }
    }
    !crc
}

fn le32(x:&[u8]) -> Result<u32,ReadFault> {
    Ok(u32::from_le_bytes(x.try_into().map_err(|_|ReadFault::Corrupt)?))
}
fn le64(x:&[u8]) -> Result<u64,ReadFault> {
    Ok(u64::from_le_bytes(x.try_into().map_err(|_|ReadFault::Corrupt)?))
}
fn exceeds_limit(n:u64,max:i64)->bool { max>0 && n>max as u64 }

fn codec_error(err:FrameDecodeFailure)->ReadFault {
    match err {
        FrameDecodeFailure::RecordTooLarge=>ReadFault::RecordTooLarge,
        FrameDecodeFailure::Corrupt=>ReadFault::Corrupt,
        FrameDecodeFailure::Zstd(e)=>ReadFault::Zstd(e),
        FrameDecodeFailure::UnsupportedProfile{codec_id,dict_id}=>ReadFault::UnsupportedProfile{codec_id,dict_id},
    }
}

/// Original finalizeValue for the owned Read/ReadUnsafe return path.
/// Both original public methods call readTo(ptr, nil, true). The
/// result is always independent owned bytes, including nonnil empty.
/// Destination-buffer reuse and Go error identity remain separate ABI work.
fn finalize(allow_compact:bool,val:&[u8],maximum_decoded:usize)->Result<Vec<u8>,ReadFault>{
    if allow_compact && val.len()>=12 && &val[..8]==COMPACT_MAGIC {
        let pref=u16::from_le_bytes([val[8],val[9]]) as usize;
        let suff=u16::from_le_bytes([val[10],val[11]]) as usize;
        if pref<16 || pref+suff>4096 || 12+pref+suff>4096 || 12+pref+suff!=val.len() {
            return Err(ReadFault::Corrupt);
        }
        if 4096>maximum_decoded {return Err(ReadFault::DecodedBudget{length:4096,maximum:maximum_decoded});}
        let mut page=vec![0u8;4096];
        page[..pref].copy_from_slice(&val[12..12+pref]);
        page[4096-suff..].copy_from_slice(&val[12+pref..]);
        return Ok(page);
    }
    if val.len()>=4 && val[0]==b'T' && val[1]==b'M' && val[2]==1 && val[3]&1!=0 {
        return Err(ReadFault::UnsupportedTemplatePayload);
    }
    if val.len()>maximum_decoded {return Err(ReadFault::DecodedBudget{length:val.len(),maximum:maximum_decoded});}
    Ok(val.to_vec())
}

/// Source equivalent grouped frame closure for owned output, with the
/// existing explicit codec profile. Original allows monotone first
/// offset even when nonzero; do NOT replace that condition by offset0.
fn grouped(body:&[u8],ptr:ReadPtr,allow_compact:bool,max_record:i64,go_max_int:u64,maximum_decoded:usize)
    ->Result<Vec<u8>,ReadFault>{
    grouped_with_selected_limit(body,ptr,allow_compact,max_record,go_max_int,maximum_decoded,None)
}
fn grouped_with_selected_limit(body:&[u8],ptr:ReadPtr,allow_compact:bool,max_record:i64,go_max_int:u64,maximum_decoded:usize,
    maximum_selected:Option<usize>)->Result<Vec<u8>,ReadFault>{
    if body.len()<12 || body[0]!=1 { return Err(ReadFault::Corrupt); }
    let flags=body[1];let k=usize::from(body[2]);let codec_id=body[3];let dict_id=le64(&body[4..12])?;
    if k==0 || k>255 {return Err(ReadFault::Corrupt);}
    let header_end=12+k*8+(k+1)*4;
    if body.len()<header_end {return Err(ReadFault::Corrupt);}
    let mut off=12;
    for _ in 0..k {
        if le64(&body[off..off+8])?==0 {return Err(ReadFault::Corrupt);}
        off+=8;
    }
    let mut offsets=[0u32;256];let mut prev=0;
    for cur in offsets.iter_mut().take(k+1) {
        *cur=le32(&body[off..off+4])?;
        if *cur<prev {return Err(ReadFault::Corrupt);}
        prev=*cur;off+=4;
    }
    let raw_len=offsets[k];
    if exceeds_limit(u64::from(raw_len),max_record){return Err(ReadFault::RecordTooLarge);}
    let decoded_len=usize::try_from(raw_len).map_err(|_|ReadFault::RecordTooLarge)?;
    if decoded_len>maximum_decoded {return Err(ReadFault::DecodedBudget{length:decoded_len,maximum:maximum_decoded});}
    if flags&!5!=0 {return Err(ReadFault::Corrupt);}
    if let Some(maximum)=maximum_selected {
        if allow_compact{return Err(ReadFault::Corrupt);}
        let ix=sub_index(ptr);
        if ix>=k{return Err(ReadFault::Corrupt);}
        let length=usize::try_from(offsets[ix+1]-offsets[ix]).map_err(|_|ReadFault::RecordTooLarge)?;
        if length>maximum{return Err(ReadFault::DecodedBudget{length,maximum});}
    }
    let mut payload=&body[header_end..];
    if flags&4!=0 {
        let useful=rg_valuelog_strip_fragment::strip_payload_len(payload,flags)
            .map_err(|fault|match fault {
                rg_valuelog_strip_fragment::StripFault::Corrupt=>ReadFault::Corrupt,
                other=>ReadFault::GeneratedTrailerBridge(other),
            })?;
        payload=payload.get(..useful).ok_or(ReadFault::GeneratedTrailerBridge(
            rg_valuelog_strip_fragment::StripFault::Contract))?;
    }
    if payload.is_empty() && raw_len!=0 {return Err(ReadFault::Corrupt);}
    let decoded;
    let raw=if flags&1==0 {
        if payload.len()!=raw_len as usize {return Err(ReadFault::Corrupt);}
        payload
    } else {
        decoded=decompress_dict0_frame(codec_id,dict_id,payload,raw_len,max_record,go_max_int).map_err(codec_error)?;
        match &decoded {DecodedFrame::Nil=>&[][..],DecodedFrame::Bytes(v)=>v.as_slice()}
    };
    let ix=sub_index(ptr);
    if ix>=k {return Err(ReadFault::Corrupt);}
    finalize(allow_compact,&raw[offsets[ix] as usize..offsets[ix+1] as usize],maximum_decoded)
}

/// Source-owned readTo(ptr,nil,true) behavior for the bounded local
/// File/dict0 profile. No cache retention is necessary for this immutable
/// selected input, and no cache concurrency/effect parity is claimed.
/// Explicit caller maximum caps compressed physical read bytes even if
/// the original mutable Go record max is disabled. No raw File escape.
pub(crate) fn read_owned(
    owner:&LocalInventoryHandle<bool>,ptr:ReadPtr,verify_checksums:bool,
    max_record:i64,go_max_int:u64,maximum_physical_record:usize,maximum_decoded:usize,
) -> Result<Vec<u8>,ReadFault> {
    read_owned_impl(owner,ptr,verify_checksums,max_record,go_max_int,maximum_physical_record,maximum_decoded,None,None)
}

/// Additional explicit selected-checkpoint bound for the independent local
/// reader. No header/body read beyond the admitted segment frontier. Original
/// standalone owned-read API remains identical and does not add this policy.
pub(crate) fn read_owned_before(
    owner:&LocalInventoryHandle<bool>,ptr:ReadPtr,verify_checksums:bool,
    max_record:i64,go_max_int:u64,maximum_physical_record:usize,maximum_decoded:usize,frontier:u64,
) -> Result<Vec<u8>,ReadFault> {
    read_owned_impl(owner,ptr,verify_checksums,max_record,go_max_int,maximum_physical_record,maximum_decoded,Some(frontier),None)
}
/// Separate selected user-value budget for checked nil-destination GetAppend.
/// The physical compressed record and full grouped decode retain their own
/// existing bounds; selected bytes are checked before copying the subvalue.
pub(crate) fn read_owned_value_before(
    owner:&LocalInventoryHandle<bool>,ptr:ReadPtr,verify_checksums:bool,
    max_record:i64,go_max_int:u64,maximum_physical_record:usize,maximum_decoded:usize,frontier:u64,maximum_selected:usize,
) -> Result<Vec<u8>,ReadFault> {
    if maximum_selected==0||maximum_selected>maximum_decoded||((ptr.file_id&0x7fffffff)>>23)==255{return Err(ReadFault::Corrupt);}
    read_owned_impl(owner,ptr,verify_checksums,max_record,go_max_int,maximum_physical_record,maximum_decoded,Some(frontier),Some(maximum_selected))
}
fn read_owned_impl(
    owner:&LocalInventoryHandle<bool>,ptr:ReadPtr,verify_checksums:bool,
    max_record:i64,go_max_int:u64,maximum_physical_record:usize,maximum_decoded:usize,frontier:Option<u64>,maximum_selected:Option<usize>,
) -> Result<Vec<u8>,ReadFault> {
    if ptr.offset<4 {return Err(ReadFault::Corrupt);}
    let start=ptr.offset-4;
    if frontier.is_some_and(|f|start.checked_add(RECORD_HEADER as u64).is_none_or(|end|end>f)){
        return Err(ReadFault::CheckpointFrontier);
    }
    let (hdr,meta)=with_local_inventory_ref(owner,|r|r.read_exact_at(ptr.file_id,start,RECORD_HEADER,maximum_physical_record))
        .map_err(ReadFault::Host)?.into_parts();
    if hdr[4]!=1 || hdr[5]&!1!=0 {return Err(ReadFault::Corrupt);}
    let n=le32(&hdr[16..20])?;
    if let Some(maximum)=maximum_selected {
        if meta{return Err(ReadFault::Corrupt);}
        if hdr[5]&1==0 {
            let length=usize::try_from(n).map_err(|_|ReadFault::RecordTooLarge)?;
            if length>maximum{return Err(ReadFault::DecodedBudget{length,maximum});}
        }
    }
    if frontier.is_some_and(|f|start.checked_add(RECORD_HEADER as u64+u64::from(n)).is_none_or(|end|end>f)){
        return Err(ReadFault::CheckpointFrontier);
    }
    if exceeds_limit(RECORD_HEADER as u64+u64::from(n),max_record) {return Err(ReadFault::RecordTooLarge);}
    let hint=record_len_hint(ptr);
    if hint!=0 && hint!=16u32.wrapping_add(n) {return Err(ReadFault::Corrupt);}
    let payload=if n==0 {Vec::new()} else {
        let start=start.checked_add(RECORD_HEADER as u64).ok_or(ReadFault::Corrupt)?;
        let cap=maximum_physical_record.checked_sub(RECORD_HEADER).ok_or(ReadFault::RecordTooLarge)?;
        let n=usize::try_from(n).map_err(|_|ReadFault::RecordTooLarge)?;
        let (payload,meta2)=with_local_inventory_ref(owner,|r|r.read_exact_at(ptr.file_id,start,n,cap))
            .map_err(ReadFault::Host)?.into_parts();
        if meta2!=meta {return Err(ReadFault::DifferentOwnerMetadata);}
        payload
    };
    if verify_checksums && crc_parts(&[&hdr[4..],&payload])!=le32(&hdr[..4])? {
        return Err(ReadFault::Corrupt);
    }
    if hdr[5]&1==0 {
        if le64(&hdr[8..16])?==0 {return Err(ReadFault::Corrupt);}
        finalize(meta,&payload,maximum_decoded)
    } else {
        grouped_with_selected_limit(&payload,ptr,meta,max_record,go_max_int,maximum_decoded,maximum_selected)
    }
}

#[cfg(test)]
mod grouped_read_tests {
    use super::*;
    const MAX:i64=64*1024*1024;
    const MAXINT:u64=i64::MAX as u64;
    fn ptr(length:u32)->ReadPtr {ReadPtr{offset:4,length,file_id:1}}
    fn frame(k:u8,flags:u8,codec:u8,dict:u64,rids:&[u64],offsets:&[u32],payload:&[u8])->Vec<u8>{
        let mut x=vec![1,flags,k,codec];x.extend_from_slice(&dict.to_le_bytes());
        for r in rids{x.extend_from_slice(&r.to_le_bytes());}
        for off in offsets{x.extend_from_slice(&off.to_le_bytes());}
        x.extend_from_slice(payload);x
    }
    #[test]
    fn ieee_known_and_split_identity() {
        assert_eq!(crc_parts(&[b"1234",b"56789"]),0xcbf4_3926);
        assert_eq!(crc_parts(&[b"123456789"]),0xcbf4_3926);
    }
    #[test]
    fn actual_flag_layout_all_grouped_subindices_and_hint() {
        for ix in 0u8..=255 {
            let mut value=GROUPED|17|((u32::from(ix&15))<<26)|((u32::from((ix>>5)&3))<<24);
            if ix&0x10!=0{value|=COMPRESSED;}
            if ix&0x80!=0{value|=SUB_TOP;}
            assert_eq!(sub_index(ptr(value)),usize::from(ix));assert_eq!(record_len_hint(ptr(value)),17);
        }
        assert_eq!(sub_index(ptr(17)),0);
    }
    #[test]
    fn grouped_original_offsets_trailer_hints_and_no_silent_fallback() {
        let valid=frame(2,0,0,0,&[1,2],&[1,3,5],b"abcde");
        assert_eq!(grouped(&valid,ptr(GROUPED),false,MAX,MAXINT,MAX as usize).unwrap(),b"bc".to_vec());
        assert_eq!(grouped(&valid,ptr(GROUPED|(1<<26)),false,MAX,MAXINT,MAX as usize).unwrap(),b"de".to_vec());
        assert!(matches!(grouped(&valid,ptr(GROUPED|(2<<26)),false,MAX,MAXINT,MAX as usize),Err(ReadFault::Corrupt)));
        assert!(matches!(grouped(&valid,ptr(GROUPED),false,MAX,MAXINT,4),Err(ReadFault::DecodedBudget{length:5,maximum:4})));
        let badrid=frame(1,0,0,0,&[0],&[0,1],b"x");
        assert!(matches!(grouped(&badrid,ptr(GROUPED),false,MAX,MAXINT,MAX as usize),Err(ReadFault::Corrupt)));
        let badflags=frame(1,2,0,0,&[1],&[0,1],b"x");
        assert!(matches!(grouped(&badflags,ptr(GROUPED),false,MAX,MAXINT,MAX as usize),Err(ReadFault::Corrupt)));
        let trailer=frame(1,4,0,0,&[1],&[0,1],b"xz\x01\x00\x00\x00");
        assert_eq!(grouped(&trailer,ptr(GROUPED),false,MAX,MAXINT,MAX as usize).unwrap(),b"x".to_vec());
        let badtrailer=frame(1,4,0,0,&[1],&[0,1],b"x\x00\x00\x00\x00");
        assert!(matches!(grouped(&badtrailer,ptr(GROUPED),false,MAX,MAXINT,MAX as usize),Err(ReadFault::Corrupt)));
        let unsupported=frame(1,1,2,0,&[1],&[0,1],b"x");
        assert!(matches!(grouped(&unsupported,ptr(GROUPED),false,MAX,MAXINT,MAX as usize),
            Err(ReadFault::UnsupportedProfile{codec_id:2,dict_id:0})));
    }
    #[test]
    fn selected_value_budget_is_distinct_from_group_decode_budget() {
        let valid=frame(2,0,0,0,&[1,2],&[0,3,9],b"abcdefghi");
        assert_eq!(grouped_with_selected_limit(&valid,ptr(GROUPED),false,MAX,MAXINT,MAX as usize,Some(4)).unwrap(),b"abc".to_vec());
        assert!(matches!(grouped_with_selected_limit(&valid,ptr(GROUPED|(1<<26)),false,MAX,MAXINT,MAX as usize,Some(4)),
            Err(ReadFault::DecodedBudget{length:6,maximum:4})));
        assert_eq!(grouped(&valid,ptr(GROUPED|(1<<26)),false,MAX,MAXINT,MAX as usize).unwrap(),b"defghi".to_vec());
    }
    #[test]
    fn selected_single_value_budget_precedes_payload_read() {
        use crate::go_native_local_inventory::{LocalDirectory,new_local_inventory};
        use std::{fs,os::unix::ffi::OsStrExt,path::PathBuf};
        struct Fixture(PathBuf);
        impl Drop for Fixture{fn drop(&mut self){let _=fs::remove_dir_all(&self.0);}}
        let dir=Fixture(std::env::temp_dir().join(format!("vlog-selected-budget-unit-{}",std::process::id())));
        fs::create_dir(&dir.0).unwrap();
        let mut header=[0u8;20];header[4]=1;
        header[8..16].copy_from_slice(&9u64.to_le_bytes());header[16..20].copy_from_slice(&8u32.to_le_bytes());
        // Authored adverse truncated file: the selected header budget
        // refuses before any payload access. With a sufficient selected
        // bound, the same physical missing payload is a host read fault.
        fs::write(dir.0.join("only"),header).unwrap();
        let token=LocalDirectory::from_canonical_path(dir.0.as_os_str().as_bytes().to_vec()).unwrap();
        let file=token.list_complete().unwrap().pop().unwrap().classify().unwrap().open_regular().unwrap();
        let state=new_local_inventory::<bool>();
        with_local_inventory_ref(&state,|r|r.insert(1,file,false)).unwrap();
        let p=ptr(24);
        assert!(matches!(read_owned_value_before(&state,p,false,MAX,MAXINT,64,64,28,4),
            Err(ReadFault::DecodedBudget{length:8,maximum:4})));
        assert!(matches!(read_owned_value_before(&state,p,false,MAX,MAXINT,64,64,28,8),Err(ReadFault::Host(_))));
    }
    // Distinct new high-octet counterfactuals. Ignoring any one upper
    // trailer length byte turns that malformed frame into a valid
    // one-byte summary. The original exact full-width read must refuse it.
    #[test]
    fn generated_trailer_bridge_upper_byte_controls(){
        for trailer in [[1u8,1,0,0],[1,0,1,0],[1,0,0,1]]{
            let mut malformed=vec![b'x'];
            malformed.extend_from_slice(&trailer);
            let body=frame(1,4,0,0,&[1],&[0,0],&malformed);
            assert!(matches!(grouped(&body,ptr(GROUPED),false,MAX,MAXINT,MAX as usize),Err(ReadFault::Corrupt)));
        }
        let valid=frame(1,4,0,0,&[1],&[0,0],b"x\x01\x00\x00\x00");
        assert_eq!(grouped(&valid,ptr(GROUPED),false,MAX,MAXINT,MAX as usize).unwrap(),Vec::<u8>::new());
    }
    #[test]
    fn actual_host_checksum_flag_hint_and_subindex_error_classes() {
        use crate::go_native_local_inventory::{LocalDirectory,new_local_inventory};
        use std::{fs,os::unix::ffi::OsStrExt,path::PathBuf};
        struct Fixture(PathBuf);
        impl Drop for Fixture { fn drop(&mut self) { let _=fs::remove_dir_all(&self.0); } }
        let dir=Fixture(std::env::temp_dir().join(format!("vlog-owned-read-unit-{}",std::process::id())));
        fs::create_dir(&dir.0).unwrap();
        let body=frame(1,0,0,0,&[9],&[0,3],b"xyz");
        let mut header=[0u8;20];header[4]=1;header[5]=1;
        header[16..20].copy_from_slice(&(body.len() as u32).to_le_bytes());
        // Deliberately corrupt only the stored outer checksum.
        let bad=crc_parts(&[&header[4..],&body])^1;
        header[..4].copy_from_slice(&bad.to_le_bytes());
        fs::write(dir.0.join("only"),[&header[..],&body[..]].concat()).unwrap();
        let dir_token=LocalDirectory::from_canonical_path(dir.0.as_os_str().as_bytes().to_vec()).unwrap();
        let file=dir_token.list_complete().unwrap().pop().unwrap().classify().unwrap().open_regular().unwrap();
        let state=new_local_inventory::<bool>();
        with_local_inventory_ref(&state,|r|r.insert(1,file,false)).unwrap();
        let good_hint=GROUPED|(16+body.len() as u32);
        let g=ptr(good_hint);
        assert!(matches!(read_owned(&state,g,true,MAX,MAXINT,64,64),Err(ReadFault::Corrupt)));
        assert_eq!(read_owned(&state,g,false,MAX,MAXINT,64,64).unwrap(),b"xyz".to_vec());
        assert_eq!(read_owned(&state,ptr(GROUPED),false,MAX,MAXINT,64,64).unwrap(),b"xyz".to_vec());
        assert!(matches!(read_owned(&state,ptr(good_hint+1),false,MAX,MAXINT,64,64),Err(ReadFault::Corrupt)));
        assert!(matches!(read_owned(&state,ptr(good_hint|(1<<26)),false,MAX,MAXINT,64,64),Err(ReadFault::Corrupt)));
        assert!(matches!(read_owned(&state,ReadPtr{offset:3,..g},false,MAX,MAXINT,64,64),Err(ReadFault::Corrupt)));
        assert!(matches!(read_owned(&state,g,false,20,MAXINT,64,64),Err(ReadFault::RecordTooLarge)));
        with_local_inventory_ref(&state,|r|r.retire()).unwrap();
        let plain_dir=dir.0.join("plain");fs::create_dir(&plain_dir).unwrap();
        let mut plain=[0u8;20];plain[4]=1;plain[8..16].copy_from_slice(&9u64.to_le_bytes());
        plain[16..20].copy_from_slice(&3u32.to_le_bytes());
        let checksum=crc_parts(&[&plain[4..],b"xyz"]);plain[..4].copy_from_slice(&checksum.to_le_bytes());
        fs::write(plain_dir.join("only"),[&plain[..],&b"xyz"[..]].concat()).unwrap();
        let token=LocalDirectory::from_canonical_path(plain_dir.as_os_str().as_bytes().to_vec()).unwrap();
        let file=token.list_complete().unwrap().pop().unwrap().classify().unwrap().open_regular().unwrap();
        let state=new_local_inventory::<bool>();with_local_inventory_ref(&state,|r|r.insert(1,file,false)).unwrap();
        assert!(matches!(read_owned(&state,ptr(19),true,MAX,MAXINT,64,2),
            Err(ReadFault::DecodedBudget{length:3,maximum:2})));
        assert_eq!(read_owned(&state,ptr(19),true,MAX,MAXINT,64,3).unwrap(),b"xyz".to_vec());
    }
    #[test]
    fn checkpoint_frontier_owned_read(){
        use crate::go_native_local_inventory::{LocalDirectory,new_local_inventory};
        use std::{fs,os::unix::ffi::OsStrExt,path::PathBuf};
        struct Fixture(PathBuf);
        impl Drop for Fixture {fn drop(&mut self){let _=fs::remove_dir_all(&self.0);}}
        let dir=Fixture(std::env::temp_dir().join(format!("vlog-frontier-unit-{}",std::process::id())));
        fs::create_dir(&dir.0).unwrap();
        let mut hdr=[0u8;20];hdr[4]=1;hdr[8..16].copy_from_slice(&9u64.to_le_bytes());
        hdr[16..20].copy_from_slice(&3u32.to_le_bytes());let sum=crc_parts(&[&hdr[4..],b"xyz"]);
        hdr[..4].copy_from_slice(&sum.to_le_bytes());
        fs::write(dir.0.join("only"),[&hdr[..],&b"xyz"[..]].concat()).unwrap();
        let d=LocalDirectory::from_canonical_path(dir.0.as_os_str().as_bytes().to_vec()).unwrap();
        let f=d.list_complete().unwrap().pop().unwrap().classify().unwrap().open_regular().unwrap();
        let owner=new_local_inventory::<bool>();with_local_inventory_ref(&owner,|r|r.insert(1,f,false)).unwrap();
        for frontier in [0,19,20,22]{
            assert!(matches!(read_owned_before(&owner,ptr(19),true,MAX,MAXINT,64,64,frontier),
                Err(ReadFault::CheckpointFrontier)));
        }
        assert_eq!(read_owned_before(&owner,ptr(19),true,MAX,MAXINT,64,64,23).unwrap(),b"xyz".to_vec());
        assert_eq!(read_owned(&owner,ptr(19),true,MAX,MAXINT,64,64).unwrap(),b"xyz".to_vec());
    }
    #[test]
    fn source_compact_reconstitution_template_and_empty_owned_result() {
        let mut compact=COMPACT_MAGIC.to_vec();compact.extend_from_slice(&16u16.to_le_bytes());
        compact.extend_from_slice(&2u16.to_le_bytes());compact.extend_from_slice(&[7;16]);compact.extend_from_slice(&[9;2]);
        let out=finalize(true,&compact,4096).unwrap();
        assert!(matches!(finalize(true,&compact,4095),Err(ReadFault::DecodedBudget{length:4096,maximum:4095})));
        assert_eq!(&out[..16],&[7;16]);assert!(out[16..4094].iter().all(|&x|x==0));assert_eq!(&out[4094..],&[9;2]);
        assert_eq!(finalize(false,&compact,4096).unwrap(),compact);
        assert!(matches!(finalize(false,b"TM\x01\x01",4096),Err(ReadFault::UnsupportedTemplatePayload)));
        assert_eq!(finalize(false,b"",0).unwrap(),Vec::<u8>::new());
    }
}
