//! Hand operation bodies only, no generated owner wrapper or caller.
//! The checked compiler-owned field carrier extracts original Options.Seed
//! and Options.Enabled; the Rust hand asset never sees an opaque Go record.
//! The role of each error is resolved to the source initialized sentinel by
//! generated code, not by this asset.

use crate::go_native_owned_resource_lifecycle::{Outcome,OwnedBytes};
use crate::go_native_readonly_snapshot::ReadonlyBytes;
use crate::generated_resource::RootRole;
pub(crate) struct Roster { entries: Vec<ReadonlyBytes> }
pub(crate) fn open_fields(seed:u8,enabled:bool)->Outcome<Roster,RootRole>{
    if !enabled{return Outcome::SourceError(RootRole::ErrDisabled);}
    let entries=[vec![seed,seed.wrapping_add(1)],Vec::new(),vec![seed.wrapping_add(2)]]
        .into_iter().map(|v|ReadonlyBytes::from_snapshot(v).unwrap()).collect();
    Outcome::Success(Roster{entries})
}
fn indexed<'a>(r:&'a Roster,key:Option<&[u8]>)->Option<&'a ReadonlyBytes>{
    let index=match key {
        Some([])=>1,
        Some([b'a'])=>0,
        Some([b'b'])=>2,
        _=>return None,
    };
    r.entries.get(index)
}
pub(crate) fn read(r:&Roster,key:Option<&[u8]>)->Outcome<OwnedBytes,RootRole>{
    let bytes=match indexed(r,key){
        None=>OwnedBytes::Nil,
        Some(row)=>{
            let view=row.view(0,row.len()).unwrap();
            OwnedBytes::NonNil((0..view.len()).map(|i|view.get(i).unwrap()).collect())
        }
    };
    Outcome::Success(bytes)
}
pub(crate) fn has(r:&Roster,key:Option<&[u8]>)->Outcome<bool,RootRole>{
    Outcome::Success(indexed(r,key).is_some())
}
pub(crate) fn close(_r:Roster)->Outcome<(),RootRole>{Outcome::Success(())}
