//! Actual V1 frozen closure composition, not an independently general Open.
//! Prior candidate closure authority is supplied only by the external exact
//! index/log/candidate qualification. Actual roots and compact child pointers
//! are read from index bytes; no record-derived input pointer is accepted.
use crate::vlog_read::ReadPtr;
const SIZE:usize=4096;
#[derive(Debug,PartialEq,Eq)]
pub(crate) enum RootFault{Corrupt,PriorClosureMismatch,UnsupportedLayout,KeyBudget}
type R<T>=Result<T,RootFault>;
pub(crate) fn req(ok:bool)->R<()>{if ok{Ok(())}else{Err(RootFault::Corrupt)}}
pub(crate) fn u16at(b:&[u8],i:usize)->u16{u16::from_le_bytes(b[i..i+2].try_into().unwrap())}
pub(crate) fn u32at(b:&[u8],i:usize)->u32{u32::from_le_bytes(b[i..i+4].try_into().unwrap())}
pub(crate) fn u64at(b:&[u8],i:usize)->u64{u64::from_le_bytes(b[i..i+8].try_into().unwrap())}
pub(crate) fn page(b:&[u8],id:u64)->R<&[u8]>{
    let n=usize::try_from(id).ok().and_then(|x|x.checked_mul(SIZE)).ok_or(RootFault::Corrupt)?;
    let end=n.checked_add(SIZE).ok_or(RootFault::Corrupt)?;
    let p=b.get(n..end).ok_or(RootFault::Corrupt)?;
    req(u64at(p,0)==id)?;
    let mut crc=0xffff_ffffu32;
    for (i,&x) in p.iter().enumerate(){
        crc^=u32::from(if (8..12).contains(&i){0}else{x});
        for _ in 0..8{crc=if crc&1!=0{(crc>>1)^0xedb8_8320}else{crc>>1};}
    }
    req(!crc==u32at(p,8))?;Ok(p)
}
#[derive(Clone,Copy,Debug,PartialEq,Eq)]
pub(crate) struct PriorClosure{pub slot:u64,pub seq:u64,pub record:u64,pub manifest:u64,pub bytes:u64,pub entries:u32,pub pages:u32,pub total:u64}
#[derive(Clone,Copy,Debug,PartialEq,Eq)]
pub(crate) struct Selected{pub proof:PriorClosure,pub user:u64,pub system:u64,pub store:u64}
pub(crate) fn candidate(index:&[u8],slot:u64)->R<Selected>{
    let m=page(index,slot)?;
    req(u16at(m,12)&0x003f==1&&u16at(m,14)==0&&&m[16..24]==b"TDMETV1\0"
        &&u16at(m,24)==1&&u16at(m,26)==1&&u16at(m,28)==104&&u16at(m,30)==0)?;
    let seq=u64at(m,32);let durable=u64at(m,40);let record=u64at(m,48);
    req(seq!=0&&durable<=seq&&record>=2&&m[88..120].iter().any(|&x|x!=0))?;
    let r=page(index,record)?;
    req(u16at(r,12)&0x003f==10&&u16at(r,14)==0&&&r[16..24]==b"DROOTV1\0"
        &&u16at(r,24)==1&&u16at(r,26)==384&&r[28..32].iter().all(|&x|x==0)
        &&r[352..].iter().all(|&x|x==0)&&r[312..344]==m[88..120]
        &&r[280..312]==m[56..88]&&u64at(r,32)==seq&&u64at(r,40)==durable)?;
    let user=u64at(r,48);let system=u64at(r,56);let total=u64at(r,64);
    req(total>=2&&total<=index.len() as u64/SIZE as u64&&user>=2&&user<total&&
        (system==0||(system>=2&&system<total)))?;
    for id in [user,system].into_iter().filter(|&id|id!=0){
        let p=page(index,id)?;
        req(matches!(u16at(p,12)&0x003f,3|4))?;
    }
    let manifest=u64at(r,176);let bytes=u64at(r,184);
    let entries=u32at(r,192);let pages=u32at(r,196);
    req(manifest>=2&&manifest<total&&bytes>=16&&pages!=0&&u64::from(pages)<=total-manifest)?;
    Ok(Selected{proof:PriorClosure{slot,seq,record,manifest,bytes,entries,pages,total},
        user,system,store:u64at(r,344)})
}
/// Only for the exact externally authenticated frozen index input and both
/// successful prior V1 manifest validations. Never substitutes unproved data.
pub(crate) fn select_rejoined(index:&[u8],prior:&[PriorClosure])->R<Selected>{
    if index.len()%SIZE!=0||prior.len()!=2{return Err(RootFault::PriorClosureMismatch);}
    let mut selected=None;
    for slot in 0..2{
        let c=candidate(index,slot)?;
        if prior.iter().filter(|p|**p==c.proof).count()!=1{return Err(RootFault::PriorClosureMismatch);}
        if selected.as_ref().is_none_or(|p:&Selected|c.proof.seq>p.proof.seq){selected=Some(c);}
    }
    selected.ok_or(RootFault::PriorClosureMismatch)
}
#[derive(Debug,Clone)]
pub(crate) struct Child{pub key:Vec<u8>,pub pointer:ReadPtr,pub raw_hint:u32,pub sub_index:u16}
fn next(data:&[u8],pos:&mut usize)->R<u8>{
    let x=*data.get(*pos).ok_or(RootFault::Corrupt)?;*pos+=1;Ok(x)
}
fn var(data:&[u8],pos:&mut usize)->R<u64>{
    let mut value=0u64;
    for i in 0..10{
        let x=next(data,pos)?;
        req(i!=9||x<=1)?;
        value|=u64::from(x&0x7f)<<(7*i);
        if x<128{return Ok(value);}
    }
    Err(RootFault::Corrupt)
}
fn pointer(file:u32,offset:u64,hint:u32,sub:u16)->ReadPtr{
    let length=if hint&0x40000000!=0{
        let i=u32::from(sub&0xff);
        (hint&0x007fffff)|0x40000000|((i&15)<<26)|((i&0x60)<<19)|
            ((i&0x10)<<27)|((i&0x80)<<16)
    }else{hint};
    ReadPtr{file_id:file|0x80000000,offset,length}
}
/// Checked raw structural preflight, not accepted key or pointer decoding.
/// The complete compact root stream is validated before creating Node.
struct RootRowProof{prefix:usize,suffix_start:usize,suffix_end:usize,key_len:usize,
    file:u32,offset:u64,raw_hint:u32,sub_index:u16}
fn preflight_children(p:&[u8],key_budget:usize)->R<Vec<RootRowProof>>{
    if u16at(p,12)!=0x9083{return Err(RootFault::UnsupportedLayout);}
    let count=usize::from(u16at(p,14));let tail=SIZE-4;
    let end=usize::from(u16at(p,tail));let meta_size=usize::from(u16at(p,tail+2));
    let meta=tail.checked_sub(meta_size).ok_or(RootFault::Corrupt)?;
    let start=16+((count+15)/16)*2;
    req(count>0&&start<=end&&end<=meta&&meta_size>=2)?;
    let files=usize::from(u16at(p,meta));req(meta_size==2+files*4)?;
    let stream=&p[..end];let mut pos=start;let mut rows:Vec<RootRowProof>=Vec::with_capacity(count);
    let mut previous_len=0usize;
    let(mut previous_offset,mut flags,mut len24)=(0u64,0u8,0u32);
    for i in 0..count{
        let restart=i%16==0;
        let prefix=if restart{
            req(usize::from(u16at(p,16+(i/16)*2))==pos)?;
            previous_offset=0;flags=0;len24=0;0
        }else{usize::try_from(var(stream,&mut pos)?).map_err(|_|RootFault::Corrupt)?};
        req(prefix<=previous_len)?;
        let suffix=usize::try_from(var(stream,&mut pos)?).map_err(|_|RootFault::Corrupt)?;
        let key_len=prefix.checked_add(suffix).ok_or(RootFault::Corrupt)?;
        if key_len>key_budget{return Err(RootFault::KeyBudget);}
        let suffix_start=pos;
        let suffix_end=pos.checked_add(suffix).ok_or(RootFault::Corrupt)?;
        req(stream.get(suffix_start..suffix_end).is_some())?;
        pos=suffix_end;
        let tag=next(stream,&mut pos)?;
        let mut file=usize::from(tag&15);let mut sub=0u16;
        if tag>=15{
            if file==15{file=usize::try_from(var(stream,&mut pos)?).map_err(|_|RootFault::Corrupt)?;}
            if tag&16!=0{sub=u16::try_from(var(stream,&mut pos)?).map_err(|_|RootFault::Corrupt)?;}
            if tag&32!=0{flags=next(stream,&mut pos)?;}
            if tag&64!=0{let n=var(stream,&mut pos)?;req(n<=0xffffff)?;len24=n as u32;}
        }
        req(file<files)?;
        let delta=var(stream,&mut pos)?;
        previous_offset=if restart{delta}else{previous_offset.wrapping_add((delta>>1)^0u64.wrapping_sub(delta&1))};
        let file_id=u32at(p,meta+2+file*4);let raw_hint=(u32::from(flags)<<24)|len24;
        rows.push(RootRowProof{prefix,suffix_start,suffix_end,key_len,file:file_id,offset:previous_offset,raw_hint,sub_index:sub});
        previous_len=key_len;
    }
    req(pos==end)?;Ok(rows)
}
/// Actual generated original indexed root entry and its own ValuePtr.
/// Host computes only independent raw proofs and guards; generated keys
/// and pointers are sole accepted values, no reconstruction/fallback.
pub(crate) fn decode_children(index:&[u8],root:Selected,key_budget:usize)->R<(Vec<Child>,crate::generated_root::ValidatedRootSearch)>{
    let p=page(index,root.user)?;
    decode_root_page(p,key_budget)
}
fn decode_root_page(p:&[u8],key_budget:usize)->R<(Vec<Child>,crate::generated_root::ValidatedRootSearch)>{
    let proof=preflight_children(p,key_budget)?;
    let mut generated=crate::generated_root::GeneratedRootRows::new(p)?;
    let mut rows:Vec<Child>=Vec::with_capacity(proof.len());
    for (i,raw) in proof.iter().enumerate(){
        let (observed,original)=generated.observe(i,raw.key_len)?;
        let previous=rows.last().map_or(&[][..],|x|x.key.as_slice());
        // Compare actual generated returned bytes without constructing a
        // host accepted key; each previous accepted key is already verified.
        req(observed.key.get(..raw.prefix)==previous.get(..raw.prefix)
            &&observed.key.get(raw.prefix..)==p.get(raw.suffix_start..raw.suffix_end)
            &&observed.key.len()==raw.key_len)?;
        if i!=0{req(observed.key.as_slice()>previous)?;}
        req(observed.kind==1&&observed.page==0&&observed.file==raw.file&&observed.offset==raw.offset
            &&observed.raw_hint==raw.raw_hint&&observed.sub_index==raw.sub_index)?;
        // The existing independently decoded scalar pointer is a check
        // only. Do not return it or substitute it for generated ValuePtr.
        let expected=pointer(raw.file,raw.offset,raw.raw_hint,raw.sub_index);
        req(observed.ptr_file==expected.file_id&&observed.ptr_offset==expected.offset&&observed.ptr_length==expected.length)?;
        rows.push(Child{key:observed.key.clone(),pointer:observed.accepted_pointer(),raw_hint:observed.raw_hint,sub_index:observed.sub_index});
        generated.accept(observed,original)?;
    }
    let owner=generated.finish(p,proof.len())?;
    Ok((rows,owner))
}
#[cfg(test)]
mod root_tests{
    use super::*;
    #[test]fn varint_and_subindex(){
        let mut p=0;assert_eq!(var(&[0x80,1],&mut p),Ok(128));assert_eq!(p,2);
        assert_eq!(var(&[0x80],&mut 0),Err(RootFault::Corrupt));
        assert_eq!(var(&[255;10],&mut 0),Err(RootFault::Corrupt));
        for i in 0..=254u16{let x=pointer(1,4,0x40000012,i);
            assert_eq!(x.length&0x007fffff,18);
            let got=((x.length>>26)&15)|((x.length>>19)&0x60)|((x.length>>27)&0x10)|((x.length>>16)&0x80);
            assert_eq!(got,u32::from(i));}
    }
    #[test]fn compact_root_preflight_before_generated_node(){
        use sha2::{Digest,Sha256};
        let fixture=std::env::var_os("RG_ROOT_CONTROL_PAGE").expect("private actual native Builder root page");
        let bytes=std::fs::read(fixture).expect("read exact actual native Builder root page");
        assert_eq!(bytes.len(),SIZE);
        assert_eq!(format!("{:x}",Sha256::digest(&bytes)),"4de81f5fb22bc98ccd43dea420c521c70999790a9469d75a01a5c44af3ae7a31");
        // The actual original Builder20 page is independently qualified.
        // This pure preflight must accept its geometry without Node entry.
        assert_eq!(crate::generated_root::construction_attempts(),0);
        assert_eq!(preflight_children(&bytes,4096).unwrap().len(),20);
        assert_eq!(crate::generated_root::construction_attempts(),0);
        // Key budget alone rejects an otherwise valid physical fixture.
        assert!(matches!(decode_root_page(&bytes,0),Err(RootFault::KeyBudget)));
        assert_eq!(crate::generated_root::construction_attempts(),0);
        // Independent empty synthetic compact-root envelope: no entries.
        // Not a modification of the native fixture or a claim about Open.
        let mut empty=[0u8;SIZE];
        empty[12..14].copy_from_slice(&0x9083u16.to_le_bytes());
        assert!(matches!(decode_root_page(&empty,4096),Err(RootFault::Corrupt)));
        assert_eq!(crate::generated_root::construction_attempts(),0);
    }
    #[test]fn no_unproved_index(){
        assert_eq!(select_rejoined(&[],&[]),Err(RootFault::PriorClosureMismatch));
        assert_eq!(select_rejoined(&[0;4096],&[]),Err(RootFault::PriorClosureMismatch));
    }
}
