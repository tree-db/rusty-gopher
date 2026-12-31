//! Private original durable scalar validator bridge for the V1 reader.
//! Physical page/header/CRC/SHA/frontier/resource authority remains in the host.
//! Record types and method/error exports below are bound only to the freshly
//! emitted complete original nominal declarations by the separate ABI checker.
use crate::go_interface::InterfaceValue;
use crate::go_memory::Array;
use crate::go_memory_types::{__META_RECORD__ as MetaRecord,__ROOT_RECORD__ as RootRecord,
    __FREELIST_RECORD__ as FreelistRecord,__MANIFEST_RECORD__ as ManifestRecord,
    __DIRECTORY_RECORD__ as DirectoryRecord};
use crate::__PAGE_PKG__::{__META_VALIDATE__ as original_meta_validate,__META_ERROR__ as META_ERROR};
use crate::__ROOTPUBLICATION_PKG__::{__ROOT_VALIDATE__ as original_root_validate,__ROOT_ERROR__ as ROOT_ERROR};
use crate::root_read::{RootFault,u32at,u64at};
use serde_json::{json,Value};
use std::{cell::RefCell,fs,io::{self,Write},path::Path,os::unix::fs::OpenOptionsExt};

type R<T>=Result<T,RootFault>;
const SIZE:usize=4096;

thread_local! {
    static CONTEXT:RefCell<Option<String>>=const { RefCell::new(None) };
    static ROWS:RefCell<Vec<Value>>=const { RefCell::new(Vec::new()) };
}
/// Private provenance context only; no expected result or bytes enter Rust.
pub(crate) fn begin_context(label:&str)->R<()>{
    CONTEXT.with(|cell|{
        let mut c=cell.borrow_mut();
        if c.is_some(){return Err(RootFault::GeneratedValidator);}
        *c=Some(label.to_owned());Ok(())
    })
}
pub(crate) fn end_context(label:&str)->R<()>{
    CONTEXT.with(|cell|{
        if cell.borrow_mut().take().as_deref()!=Some(label){return Err(RootFault::GeneratedValidator);}
        Ok(())
    })
}
fn sentinels()->R<(InterfaceValue,InterfaceValue)>{
    let meta=META_ERROR.with(|slot|slot.clone()).load();
    let root=ROOT_ERROR.with(|slot|slot.clone()).load();
    if meta.is_nil()||root.is_nil()||
        !matches!(meta.go_equal(&meta),Ok(true))||!matches!(root.go_equal(&root),Ok(true))||
        !matches!(meta.go_equal(&root),Ok(false))||!matches!(root.go_equal(&meta),Ok(false)){
        return Err(RootFault::GeneratedValidator);
    }
    Ok((meta,root))
}
/// Only the exact original own initialized typed singleton maps to ordinary
/// corrupt; any other value or equality fault is fatal, not fallback eligible.
fn classify(result:&InterfaceValue,own:&InterfaceValue,other:&InterfaceValue)->R<()>{
    if result.is_nil(){return Ok(());}
    match (result.go_equal(own),result.go_equal(other)){
        (Ok(true),Ok(false))=>Err(RootFault::Corrupt),
        _=>Err(RootFault::GeneratedValidator),
    }
}
fn record(role:&str,slot:u64,page_id:u64,input:Value,result:&R<()>){
    let context=CONTEXT.with(|cell|cell.borrow().clone()).unwrap_or_else(||"unscoped".to_owned());
    let tag=match result{
        Ok(())=>"nil",
        Err(RootFault::Corrupt)=>"format",
        Err(_)=>"adapter_fault",
    };
    // This row is emitted only after an actual generated original call.
    ROWS.with(|cell|cell.borrow_mut().push(json!({
        "context":context,"role":role,"slot":slot,"page_id":page_id,
        "input":input,"tag":tag
    })));
}
fn digest(page:&[u8],off:usize)->R<Array<u8,32>>{
    let end=off.checked_add(32).ok_or(RootFault::GeneratedValidator)?;
    let bytes=page.get(off..end).ok_or(RootFault::GeneratedValidator)?;
    Ok(Array(bytes.try_into().map_err(|_|RootFault::GeneratedValidator)?))
}

pub(crate) fn validate_meta(page:&[u8],slot:u64,seq:u64,durable:u64,record_id:u64)->R<()>{
    // Existing caller already checked exact full page and these decoded fields.
    // Inconsistency here would be an internal adapter fault, not native corrupt.
    if page.len()!=SIZE||u64at(page,0)!=slot||u64at(page,32)!=seq||
        u64at(page,40)!=durable||u64at(page,48)!=record_id{
        return Err(RootFault::GeneratedValidator);
    }
    let (meta_error,root_error)=sentinels()?;
    let value=MetaRecord{
        f_0_g_CommitSeq:seq,
        f_1_g_DurableSeq:durable,
        f_2_g_RootRecordPageID:record_id,
        f_3_g_MetaProjectionDigest:digest(page,56)?,
        f_4_g_RootRecordDigest:digest(page,88)?,
    };
    // Complete actual generated carrier, not an alternate host predicate.
    let observed=json!({
        "CommitSeq":value.f_0_g_CommitSeq,
        "DurableSeq":value.f_1_g_DurableSeq,
        "RootRecordPageID":value.f_2_g_RootRecordPageID,
        "MetaProjectionDigest":value.f_3_g_MetaProjectionDigest.0,
        "RootRecordDigest":value.f_4_g_RootRecordDigest.0
    });
    let actual=original_meta_validate(value);
    let classified=classify(&actual,&meta_error,&root_error);
    record("meta",slot,slot,observed,&classified);
    classified
}
pub(crate) fn validate_root(page:&[u8],slot:u64,record_id:u64)->R<()>{
    // Same caller-owned page that has passed existing V1/CRC/SHA gates.
    if page.len()!=SIZE||u64at(page,0)!=record_id{return Err(RootFault::GeneratedValidator);}
    let (meta_error,root_error)=sentinels()?;
    let value=RootRecord{
        f_0_g_CommitSeq:u64at(page,32),
        f_1_g_DurableSeq:u64at(page,40),
        f_2_g_UserRootPageID:u64at(page,48),
        f_3_g_SystemRootPageID:u64at(page,56),
        f_4_g_TotalPages:u64at(page,64),
        f_5_g_MaxEntryRevision:u64at(page,72),
        f_6_g_AppliedCommandLSN:u64at(page,80),
        f_7_g_LastCommitHeight:u64at(page,88),
        f_8_g_Freelist:FreelistRecord{
            f_0_g_HeaderPageID:u64at(page,96),
            f_1_g_GenerationID:u64at(page,104),
            f_2_g_CommitSeq:u64at(page,112),
            f_3_g_HighWater:u64at(page,120),
            f_4_g_Digest:digest(page,128)?,
        },
        f_9_g_FreelistFreeCount:u64at(page,160),
        f_10_g_FreelistRetiredCount:u64at(page,168),
        f_11_g_Manifest:ManifestRecord{
            f_0_g_FirstPageID:u64at(page,176),
            f_1_g_ByteLength:u64at(page,184),
            f_2_g_EntryCount:u32at(page,192),
            f_3_g_PageCount:u32at(page,196),
            f_4_g_Digest:digest(page,200)?,
        },
        // Original canonical V1 decode leaves the explicit V2 alternative zero.
        // This adapter does not admit V2 or interpret its wire layout.
        f_12_g_Directory:DirectoryRecord{
            f_0_g_RootPageID:0,
            f_1_g_PhysicalCount:0,
            f_2_g_LogicalCount:0,
        },
        f_13_g_ParentRecordPageID:u64at(page,232),
        f_14_g_ParentCommitSeq:u64at(page,240),
        f_15_g_ParentRecordDigest:digest(page,248)?,
        f_16_g_MetaProjectionDigest:digest(page,280)?,
        f_17_g_StoreID:u64at(page,344),
    };
    // Complete actual nominal value; [312..344] is the wire digest and is
    // deliberately not a member of this original record.
    let observed=json!({
        "CommitSeq":value.f_0_g_CommitSeq,
        "DurableSeq":value.f_1_g_DurableSeq,
        "UserRootPageID":value.f_2_g_UserRootPageID,
        "SystemRootPageID":value.f_3_g_SystemRootPageID,
        "TotalPages":value.f_4_g_TotalPages,
        "MaxEntryRevision":value.f_5_g_MaxEntryRevision,
        "AppliedCommandLSN":value.f_6_g_AppliedCommandLSN,
        "LastCommitHeight":value.f_7_g_LastCommitHeight,
        "Freelist":{
            "HeaderPageID":value.f_8_g_Freelist.f_0_g_HeaderPageID,
            "GenerationID":value.f_8_g_Freelist.f_1_g_GenerationID,
            "CommitSeq":value.f_8_g_Freelist.f_2_g_CommitSeq,
            "HighWater":value.f_8_g_Freelist.f_3_g_HighWater,
            "Digest":value.f_8_g_Freelist.f_4_g_Digest.0
        },
        "FreelistFreeCount":value.f_9_g_FreelistFreeCount,
        "FreelistRetiredCount":value.f_10_g_FreelistRetiredCount,
        "Manifest":{
            "FirstPageID":value.f_11_g_Manifest.f_0_g_FirstPageID,
            "ByteLength":value.f_11_g_Manifest.f_1_g_ByteLength,
            "EntryCount":value.f_11_g_Manifest.f_2_g_EntryCount,
            "PageCount":value.f_11_g_Manifest.f_3_g_PageCount,
            "Digest":value.f_11_g_Manifest.f_4_g_Digest.0
        },
        "Directory":{
            "RootPageID":value.f_12_g_Directory.f_0_g_RootPageID,
            "PhysicalCount":value.f_12_g_Directory.f_1_g_PhysicalCount,
            "LogicalCount":value.f_12_g_Directory.f_2_g_LogicalCount
        },
        "ParentRecordPageID":value.f_13_g_ParentRecordPageID,
        "ParentCommitSeq":value.f_14_g_ParentCommitSeq,
        "ParentRecordDigest":value.f_15_g_ParentRecordDigest.0,
        "MetaProjectionDigest":value.f_16_g_MetaProjectionDigest.0,
        "StoreID":value.f_17_g_StoreID
    });
    let actual=original_root_validate(value,record_id);
    let classified=classify(&actual,&root_error,&meta_error);
    record("root",slot,record_id,observed,&classified);
    classified
}
pub(crate) fn write_ledger(path:&Path)->io::Result<()>{
    if CONTEXT.with(|cell|cell.borrow().is_some()){
        return Err(io::Error::new(io::ErrorKind::InvalidData,"active scalar context"));
    }
    ROWS.with(|cell|{
        let rows=cell.borrow();
        let mut out=fs::OpenOptions::new().write(true).create_new(true).mode(0o600).open(path)?;
        for row in rows.iter(){writeln!(out,"{row}")?;}
        out.flush()
    })
}
#[cfg(test)]
mod tests{
    use super::*;
    #[test]
    fn actual_typed_scalar_fault_boundary(){
        // Rust test threads do not execute generated main startup.
        assert!(matches!(sentinels(),Err(RootFault::GeneratedValidator)),
                "uninitialized scalar singleton accepted");
        __ACTUAL_UNION_STARTUP__
        let (meta,root)=sentinels().expect("actual distinct initialized scalar sentinels");
        assert_eq!(classify(&InterfaceValue::nil(),&meta,&root),Ok(()));
        assert_eq!(classify(&meta,&meta,&root),Err(RootFault::Corrupt));
        assert_eq!(classify(&root,&root,&meta),Err(RootFault::Corrupt));
        // Opposite actual singleton is a classifier control only. The
        // original validators are not claimed to return that value.
        assert_eq!(classify(&root,&meta,&root),Err(RootFault::GeneratedValidator));
        assert_eq!(classify(&meta,&root,&meta),Err(RootFault::GeneratedValidator));
    }
}
