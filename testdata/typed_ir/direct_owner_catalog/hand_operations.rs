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
fn indexed(r:&Roster,index:i64)->Option<&ReadonlyBytes>{
    usize::try_from(index).ok().and_then(|n|r.entries.get(n))
}
pub(crate) fn read(r:&Roster,index:i64)->Outcome<OwnedBytes,RootRole>{
    let bytes=match indexed(r,index){
        None=>OwnedBytes::Nil,
        Some(row)=>{
            let view=row.view(0,row.len()).unwrap();
            OwnedBytes::NonNil((0..view.len()).map(|i|view.get(i).unwrap()).collect())
        }
    };
    Outcome::Success(bytes)
}
pub(crate) fn has(r:&Roster,index:i64)->Outcome<bool,RootRole>{
    Outcome::Success(indexed(r,index).is_some())
}
pub(crate) fn close(_r:Roster)->Outcome<(),RootRole>{Outcome::Success(())}
