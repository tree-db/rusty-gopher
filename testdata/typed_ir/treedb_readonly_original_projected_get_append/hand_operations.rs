//! Candidate hand operation bodies for the *already validated* bounded
//! local V1 TreeDB Reader. No generated Go caller, wrapper, source type or
//! ABI grant is claimed here. The generated source bridge must establish
//! the actual checked readonly.DB + concrete *tree.Iterator contracts.
//! A valid compact-root source/observer profile is explicit; unknown host,
//! format, codec or source error equivalence is never silently invented.

use crate::reader::{Reader,ReaderError,OpenOptions,CursorCore};
pub(crate) use crate::reader::{EntryFlagsLookup,LeafValueViewLookup,RawOriginalValuePtr,SelectedPointerWitness};
use crate::go_native_owned_resource_lifecycle::Outcome;
use crate::go_native_readonly_snapshot::{ReadonlyBytes,ReadonlyByteView,LocalResourceOperationFault};
use crate::generated_resource::RootRole;
use std::{ffi::OsStr,os::unix::ffi::OsStrExt,path::Path};

pub(crate) struct Database{reader:Reader}
pub(crate) struct Cursor{core:CursorCore}

fn unsupported<T>(message:&'static str)->Outcome<T,RootRole>{
    Outcome::Unsupported(LocalResourceOperationFault::Unsupported(message))
}
fn owner_failure<T>(e:ReaderError)->Outcome<T,RootRole>{
    match e{
        ReaderError::Closed=>Outcome::SourceError(RootRole::ErrClosed),
        ReaderError::Locked=>unsupported("local readonly lock error equivalence unproved"),
        ReaderError::RecoveryRequired=>unsupported("readonly recovery error wrapper equivalence unproved"),
        ReaderError::StoreMismatch=>unsupported("readonly store mismatch error wrapper equivalence unproved"),
        ReaderError::Unsupported(_)=>unsupported("readonly profile unsupported"),
        ReaderError::InvalidFormat|ReaderError::Root(_)|ReaderError::Layout(_)=>unsupported("readonly format or root error equivalence unproved"),
        ReaderError::Io(_)|ReaderError::Other(_)=>unsupported("readonly host/codec error equivalence unproved"),
    }
}
fn owner_result<T>(result:Result<T,ReaderError>)->Outcome<T,RootRole>{
    match result{Ok(value)=>Outcome::Success(value),Err(e)=>owner_failure(e)}
}
fn cursor_result<T>(result:Result<T,ReaderError>)->Outcome<T,RootRole>{
    match result{
        Ok(value)=>Outcome::Success(value),
        Err(_)=>unsupported("iterator source error identity/profile unproved"),
    }
}
fn snapshot_view(value:Vec<u8>)->Outcome<Option<ReadonlyByteView>,RootRole>{
    match ReadonlyBytes::from_snapshot(value){
        Ok(bytes)=>match bytes.view(0,bytes.len()){
            Ok(view)=>Outcome::Success(Some(view)),
            Err(_)=>unsupported("iterator read-only current view extent"),
        },
        Err(_)=>unsupported("iterator read-only current snapshot allocation"),
    }
}

/// Canonical selected fields of original Options. Dir is raw Go string
/// bytes, not Rust UTF-8. The caller bridge must check the actual source
/// record fields and sample in source order. The exact local observed
/// profile does not supply remote segments or requireLatestRoot.
pub(crate) fn open_fields(dir:&[u8],remote_segments_count:i64,verify_checksums:bool,require_latest_root:bool)->Outcome<Database,RootRole>{
    if dir.is_empty(){return unsupported("empty readonly path error equivalence unproved");}
    if remote_segments_count!=0||require_latest_root{
        return unsupported("readonly remote or require-latest profile not admitted");
    }
    let opts=OpenOptions{verify_checksums,require_latest:false,..OpenOptions::default()};
    match Reader::open(Path::new(OsStr::from_bytes(dir)),opts){
        Ok(reader)=>Outcome::Success(Database{reader}),
        Err(e)=>owner_failure(e),
    }
}

/// Lower selected original tree.GetEntry projection for generated Tree.Has.
/// Missing maps only through the checked original ErrKeyNotFound singleton.
/// All other host/source identity equivalence is unproved here, including a
/// retired owner that should already have been rejected by generated DB.Has.
pub(crate) fn lookup_entry_flags(db:&Database,key:Option<&[u8]>)->Outcome<EntryFlagsLookup,RootRole>{
    match db.reader.lookup_entry_flags(key.unwrap_or(&[])){
        Ok(observed)=>Outcome::Success(observed),
        Err(_)=>unsupported("original tree.GetEntry nonmissing error equivalence unproved"),
    }
}

/// Lower of the new generated original GetAppend. Only the source-checked
/// nil destination/direct lookup request is admitted by this raw contract.
/// Unknown host/format/lifecycle errors never masquerade as a source miss.
pub(crate) fn lookup_leaf_value_view(db:&Database,key:Option<&[u8]>,maximum_value_bytes:usize)
    ->Outcome<LeafValueViewLookup,RootRole>{
    match db.reader.lookup_leaf_value_view(key.unwrap_or(&[]),maximum_value_bytes){
        Ok(value)=>Outcome::Success(value),
        Err(_)=>unsupported("checked original selected leaf view lookup unsupported"),
    }
}
/// Only the same key and original raw pointer with the opaque one-use
/// witness from the selected leaf lookup may request a user value record.
/// The generated source owns the original nil-spread value/capacity/error.
pub(crate) fn append_pointer_value_for_key_raw(db:&Database,key:Option<&[u8]>,value_ptr:RawOriginalValuePtr,
    witness:SelectedPointerWitness,maximum_value_bytes:usize)->Outcome<Vec<u8>,RootRole>{
    match db.reader.append_pointer_value_for_key_raw(key.unwrap_or(&[]),value_ptr,witness,maximum_value_bytes){
        Ok(value)=>Outcome::Success(value),
        Err(_)=>unsupported("checked original selected pointer value lookup unsupported"),
    }
}


/// The exact original observer only passes nil or fresh literal byte
/// bounds with a checked no-post-construction-mutation lifetime.
pub(crate) fn iterator(db:&Database,start:Option<&[u8]>,end:Option<&[u8]>)->Outcome<Cursor,RootRole>{
    owner_result(db.reader.cursor_core(start,end,false).map(|core|Cursor{core}))
}
pub(crate) fn reverse_iterator(db:&Database,start:Option<&[u8]>,end:Option<&[u8]>)->Outcome<Cursor,RootRole>{
    owner_result(db.reader.cursor_core(start,end,true).map(|core|Cursor{core}))
}
pub(crate) fn close(mut db:Database)->Outcome<(),RootRole>{
    owner_result(db.reader.close())
}

/// The original observer never operates a cursor after parent retirement.
pub(crate) fn valid(_:&Database,c:&Cursor)->Outcome<bool,RootRole>{
    Outcome::Success(c.core.valid())
}
pub(crate) fn next(db:&Database,c:&mut Cursor)->Outcome<(),RootRole>{
    if !c.core.valid(){return unsupported("original invalid Iterator.Next panic path outside qualified observer");}
    c.core.next(&db.reader);
    Outcome::Success(())
}
/// The original observer does not call Seek; its actual full method-set
/// semantics still need separate qualification before source admission.
pub(crate) fn seek(db:&Database,c:&mut Cursor,key:Option<&[u8]>)->Outcome<(),RootRole>{
    cursor_result(c.core.seek(&db.reader,key))
}
/// Read-only snapshot equivalence is scoped to the original immediate
/// Key/Value/Copy consumer proof, not arbitrary live Go slice identity.
pub(crate) fn unsafe_key(_:&Database,c:&Cursor)->Outcome<Option<ReadonlyByteView>,RootRole>{
    if !c.core.valid(){return unsupported("unqualified invalid iterator borrowed key observation");}
    match c.core.key_copy(){Ok(value)=>snapshot_view(value),Err(_)=>unsupported("iterator key observation")}
}
pub(crate) fn unsafe_value(db:&Database,c:&mut Cursor)->Outcome<Option<ReadonlyByteView>,RootRole>{
    if !c.core.valid(){return unsupported("unqualified invalid iterator borrowed value observation");}
    match c.core.value_copy(&db.reader){Ok(value)=>snapshot_view(value),Err(_)=>unsupported("iterator value error identity/profile unproved")}
}
/// Original generated Key/Value should delegate to the checked Unsafe
/// operation, and generated KeyCopy/ValueCopy must implement Go append
/// over the actual destination Slice. No hand copy wrapper here.

/// For the exact valid original observer only nil iterator Error is
/// represented. Other original error identities require separate proof.
pub(crate) fn error(_:&Database,c:&Cursor)->Outcome<(),RootRole>{
    if c.core.error().is_none(){Outcome::Success(())}
    else{unsupported("iterator nonnil Error identity/profile unproved")}
}
pub(crate) fn close_cursor(mut c:Cursor)->Outcome<(),RootRole>{
    cursor_result(c.core.close())
}
