//! Reusable bounded V1 durable-root validation for the Linux local reader.
//! This path recomputes the actual SHA256 and CRC/manifest/frontier closure.
//! It does not consume any prior proof, fixture digest, expected pointer or key.
use crate::root_read::{RootFault,Selected,u16at,u32at,u64at,page,candidate};
use crate::go_native_local_inventory::{LocalInventoryHandle,with_local_inventory_ref};
use sha2::{Sha256,Digest};
use std::collections::BTreeMap;

#[derive(Debug)]
pub(crate) enum V1Fault{Corrupt,UnsupportedVersion,UnsupportedResourceProfile,NoValidRoot,Host(String),Root(RootFault)}
type R<T>=Result<T,V1Fault>;
const SIZE:usize=4096;
const MAX_MANIFEST:u64=64<<20;
const PAYLOAD:u64=(SIZE-96)as u64;
fn require(ok:bool)->R<()>{if ok{Ok(())}else{Err(V1Fault::Corrupt)}}
fn get_page(index:&[u8],id:u64)->R<&[u8]>{page(index,id).map_err(V1Fault::Root)}
fn sha(b:&[u8])->[u8;32]{Sha256::digest(b).into()}
fn zero(b:&[u8])->bool{b.iter().all(|&x|x==0)}

/// Original ParseSegmentFileID for UTF8, Go Unicode-space and ASCII-decimal
/// segment names. Other names are not interpreted as segment identifiers.
pub(crate) fn parse_segment_id(s:&[u8])->Option<u32>{
    let s=std::str::from_utf8(s).ok()?.trim();
    let base=s.trim_end_matches('/').rsplit('/').next()?;
    let body=base.strip_prefix("value-l")?.strip_suffix(".log")?;
    let (lane,seq)=body.split_once('-')?;
    if lane.is_empty()||seq.is_empty()||!lane.bytes().all(|x|x.is_ascii_digit())||!seq.bytes().all(|x|x.is_ascii_digit()){return None;}
    let lane=lane.parse::<u32>().ok()?;let seq=seq.parse::<u32>().ok()?;
    if lane>255||seq==0||seq>0x7fffff{return None;}
    Some(0x80000000|(lane<<23)|seq)
}
struct Body<'a>{b:&'a[u8],off:usize}
impl<'a> Body<'a>{
    fn take(&mut self,n:usize)->R<&'a[u8]>{
        let end=self.off.checked_add(n).ok_or(V1Fault::Corrupt)?;
        let b=self.b.get(self.off..end).ok_or(V1Fault::Corrupt)?;
        self.off=end;Ok(b)
    }
    fn u32(&mut self)->R<u32>{Ok(u32::from_le_bytes(self.take(4)?.try_into().unwrap()))}
    fn u64(&mut self)->R<u64>{Ok(u64::from_le_bytes(self.take(8)?.try_into().unwrap()))}
    fn bytes(&mut self)->R<&'a[u8]>{let n=self.u32()? as usize;self.take(n)}
}
#[derive(Debug)]
pub(crate) struct CheckedRoot{pub selected:Selected,pub frontiers:BTreeMap<u32,u64>}
fn validate_entry(owner:&LocalInventoryHandle<bool>,entry:&[u8])->R<(u32,u64)>{
    let mut c=Body{b:entry,off:0};
    let kind=c.bytes()?;let lane=c.bytes()?;
    let resource=c.bytes()?;let path=c.bytes()?;let platform=c.bytes()?;
    let _volume=c.u64()?;let object=c.take(16)?;let identity_gen=c.u64()?;let gen=c.u64()?;
    let digest=c.take(32)?;let frontier=c.u64()?;
    // This reader deliberately admits the actual local physical leaf/value
    // resource contracts only, not arbitrary writer-side logical/namespace
    // obligations. These are stable source-defined resource roles, not
    // fixture-specific file IDs, object identifiers or expected values.
    let (expected_lane,dir,reach,leaf)=match kind{
        b"value-log"=>(b"db/value-log".as_slice(),b"value_vlog/".as_slice(),b"leaf.value_ptr".as_slice(),false),
        b"outer-leaf-log"=>(b"db/outer-leaf-raw".as_slice(),b"leaf_vlog/".as_slice(),b"leaf.outer_raw_ref".as_slice(),true),
        _=>return Err(V1Fault::UnsupportedResourceProfile),
    };
    if lane!=expected_lane||platform!=b"linux"||!zero(digest)||gen==0||identity_gen!=gen||zero(object){
        return Err(V1Fault::UnsupportedResourceProfile);
    }
    let name=path.strip_prefix(dir).ok_or(V1Fault::Corrupt)?;
    require(!name.contains(&b'/'))?;
    let id=parse_segment_id(name).ok_or(V1Fault::Corrupt)?;
    let resource_id=std::str::from_utf8(resource).ok().and_then(|s|{
        if s.bytes().all(|x|x.is_ascii_digit())&&!s.is_empty(){s.parse::<u32>().ok()}else{None}
    }).ok_or(V1Fault::Corrupt)?;
    require(resource_id==id&&resource==id.to_string().as_bytes()&&gen==u64::from(id)&&(((id&0x7fffffff)>>23)==255)==leaf)?;
    let max_lsn=c.u64()?;let rids=c.u32()?;
    if max_lsn!=0||rids!=0{return Err(V1Fault::UnsupportedResourceProfile);}
    if c.u32()?!=1||c.bytes()?!=reach{return Err(V1Fault::UnsupportedResourceProfile);}
    let logical_count=c.u32()?;let namespace_present=c.u32()?;
    if logical_count!=0||namespace_present!=0{return Err(V1Fault::UnsupportedResourceProfile);}
    require(c.off==entry.len())?;
    let found=with_local_inventory_ref(owner,|r|r.has_captured_minimum(id,frontier))
        .map_err(|e|V1Fault::Host(format!("{e:?}")))?;
    require(found)?;Ok((id,frontier))
}
fn validate_manifest(index:&[u8],owner:&LocalInventoryHandle<bool>,selected:Selected)->R<BTreeMap<u32,u64>>{
    let p=selected.proof;let record=get_page(index,p.record)?;let digest=&record[200..232];
    require(p.manifest>=2&&p.bytes>=16&&p.bytes<=MAX_MANIFEST&&p.pages>0&&!zero(digest))?;
    let want=(p.bytes+PAYLOAD-1)/PAYLOAD;
    require(u64::from(p.pages)==want&&p.manifest<=p.total&&want<=p.total-p.manifest)?;
    let mut payload=Vec::new();
    payload.try_reserve_exact(p.bytes as usize).map_err(|_|V1Fault::Corrupt)?;
    for ix in 0..p.pages{
        let id=p.manifest+u64::from(ix);let data=get_page(index,id)?;
        require(u16at(data,12)&0x003f==9&&u16at(data,14)==0&&&data[16..24]==b"DPMPGV1\0"
            &&u16at(data,24)==1&&u16at(data,26)==96&&u32at(data,28)==ix
            &&u32at(data,32)==p.pages&&u32at(data,36)==p.entries
            &&u64at(data,40)==p.bytes&&&data[56..88]==digest&&zero(&data[92..96]))?;
        let next=if ix+1<p.pages{id+1}else{0};
        let n=u32at(data,88)as usize;
        let remaining=p.bytes-payload.len()as u64;
        require(u64at(data,48)==next&&n as u64==remaining.min(PAYLOAD)&&n<=SIZE-96
            &&zero(&data[96+n..]))?;
        payload.extend_from_slice(&data[96..96+n]);
    }
    require(payload.len()as u64==p.bytes&&sha(&payload).as_slice()==digest
        &&payload.len()>=16&&&payload[..8]==b"DPMANV1\0"
        &&u16at(&payload,8)==1&&u16at(&payload,10)==16&&u32at(&payload,12)==p.entries)?;
    let mut c=Body{b:&payload,off:16};let mut frontiers=BTreeMap::new();
    for _ in 0..p.entries{
        let entry=c.bytes()?;require(!entry.is_empty())?;
        let (id,frontier)=validate_entry(owner,entry)?;
        require(frontiers.insert(id,frontier).is_none())?;
    }
    require(c.off==payload.len())?;Ok(frontiers)
}
/// Validate the complete canonical V1 durable root scalar format as
/// defined by the original writer-side DurableRootRecordV1.validate.
/// No writer allocator reconstruction or parent traversal is claimed.
fn validate_root_structure(record:&[u8],s:Selected)->R<()>{
    let p=s.proof;let free_header=u64at(record,96);let free_gen=u64at(record,104);
    let free_seq=u64at(record,112);let high=u64at(record,120);
    require(p.record>=2&&p.total>p.record&&s.user>=2&&s.user<p.total&&s.system>=2&&s.system<p.total
        &&free_header>=2&&free_gen!=0&&free_seq==p.seq&&high>free_header&&high<=p.total
        &&!zero(&record[128..160])&&!zero(&record[280..312]))?;
    // Version 1 exclusively carries the contiguous manifest projection;
    // version2 directory records are explicitly rejected before this call.
    require(p.manifest>=2&&p.pages>0&&p.bytes>=16&&!zero(&record[200..232])
        &&p.manifest<p.total&&u64::from(p.pages)<=p.total-p.manifest)?;
    let parent=u64at(record,232);let seq=u64at(record,240);let digest=&record[248..280];
    if parent==0{require(seq==0&&zero(digest))}
    else{require(parent>=2&&parent<p.total&&seq>0&&seq<p.seq&&!zero(digest))}
}
fn checked_candidate(index:&[u8],owner:&LocalInventoryHandle<bool>,slot:u64)->R<CheckedRoot>{
    let meta=get_page(index,slot)?;
    // Scope only V1 durable meta/records; a valid unsupported version is
    // refused rather than silently serving an older different profile.
    if u16at(meta,12)&0x003f!=1||u16at(meta,14)!=0{return Err(V1Fault::Corrupt);}
    if &meta[16..24]!=b"TDMETV1\0"{
        if zero(&meta[16..]){return Err(V1Fault::Corrupt);}return Err(V1Fault::UnsupportedVersion);
    }
    if u16at(meta,24)!=1||u16at(meta,26)!=1{return Err(V1Fault::UnsupportedVersion);}
    let record=get_page(index,u64at(meta,48))?;
    if &record[16..24]==b"DROOTV1\0"&&(u16at(record,24)!=1||u64at(record,176)==0){return Err(V1Fault::UnsupportedVersion);}
    let selected=candidate(index,slot).map_err(V1Fault::Root)?;
    require(sha(&meta[16..56]).as_slice()==&meta[56..88])?;
    let mut canonical=record.to_vec();canonical[8..12].fill(0);canonical[312..344].fill(0);
    let hash=sha(&canonical);
    require(hash.as_slice()==&meta[88..120]&&hash.as_slice()==&record[312..344])?;
    validate_root_structure(record,selected)?;
    let frontiers=validate_manifest(index,owner,selected)?;
    Ok(CheckedRoot{selected,frontiers})
}
pub(crate) fn select_checked(index:&[u8],owner:&LocalInventoryHandle<bool>,require_latest:bool)->R<CheckedRoot>{
    require(index.len()>=SIZE*2&&index.len()%SIZE==0)?;
    // The exact supported local reader uses Open default require_latest=false.
    // Explicit latest mode is not accepted until its meta-first selection rule
    // is implemented; do not conflate it with fallback selection.
    if require_latest{return Err(V1Fault::UnsupportedVersion);}
    let mut selected=None;
    for slot in 0..2{
        match checked_candidate(index,owner,slot){
            Ok(c)=>{if selected.as_ref().is_none_or(|p:&CheckedRoot|c.selected.proof.seq>p.selected.proof.seq){selected=Some(c);}}
            Err(V1Fault::UnsupportedVersion)=>return Err(V1Fault::UnsupportedVersion),
            Err(V1Fault::UnsupportedResourceProfile)=>return Err(V1Fault::UnsupportedResourceProfile),
            Err(V1Fault::Host(e))=>return Err(V1Fault::Host(e)),
            Err(_)=>{}
        }
    }
    selected.ok_or(V1Fault::NoValidRoot)
}
#[cfg(test)]
mod checked_v1_tests{
    use super::*;
    #[test]fn segment_file_id(){
        assert_eq!(parse_segment_id(b" /x/value-l0-000001.log "),Some(0x80000001));
        assert_eq!(parse_segment_id(b"leaf_vlog/value-l255-3.log"),Some(0xff800003));
        for name in [b"value-l256-1.log".as_slice(),b"value-l0-0.log",b"value-l+1-1.log",b"value-l1-8388608.log",b"x.log"]{
            assert_eq!(parse_segment_id(name),None);
        }
    }
}
