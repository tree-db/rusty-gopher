//! Hand body asset for the neutral checked resource binding candidate.
//! Not a generated wrapper, not a claim of Go source ABI authorization.
//! The generated layer must construct and retire the checked owner, pass
//! the exact source error role, resolve it to the actual initialized
//! source sentinel, enforce receiver/parent policies, and box interfaces.

use crate::go_native_owned_resource_lifecycle::{Outcome, OwnedBytes};
use crate::generated_resource::RootRole;
use crate::go_native_readonly_snapshot::{ReadonlyBytes, ReadonlyByteView};

pub(crate) struct Roster { rows: Vec<ReadonlyBytes> }
pub(crate) struct Cursor { index: i64 }
pub(crate) struct Options { pub(crate) seed:u8, pub(crate) enabled:bool }

pub(crate) fn open(opts:Options)->Outcome<Roster,RootRole>{
    if !opts.enabled { return Outcome::SourceError(RootRole::ErrDisabled); }
    let seed=opts.seed;
    let rows=[vec![seed,seed.wrapping_add(1)],Vec::new(),vec![seed.wrapping_add(2)]]
        .into_iter().map(|v|ReadonlyBytes::from_snapshot(v).unwrap()).collect();
    Outcome::Success(Roster{rows})
}
fn indexed(r:&Roster,index:i64)->Option<&ReadonlyBytes>{
    usize::try_from(index).ok().and_then(|n|r.rows.get(n))
}
fn owned_at(r:&Roster,index:i64)->OwnedBytes{
    match indexed(r,index){
        None=>OwnedBytes::Nil,
        Some(row)=>{
            let view=row.view(0,row.len()).unwrap();
            OwnedBytes::NonNil((0..view.len()).map(|i|view.get(i).unwrap()).collect())
        }
    }
}
pub(crate) fn read(r:&Roster,index:i64)->Outcome<OwnedBytes,RootRole>{
    Outcome::Success(owned_at(r,index))
}
pub(crate) fn has(r:&Roster,index:i64)->Outcome<bool,RootRole>{
    Outcome::Success(indexed(r,index).is_some())
}
pub(crate) fn derive(_r:&Roster)->Outcome<Cursor,RootRole>{
    Outcome::Success(Cursor{index:0})
}
pub(crate) fn close(_r:Roster)->Outcome<(),RootRole>{Outcome::Success(())}

pub(crate) fn cursor_read(r:&Roster,c:&Cursor)->Outcome<OwnedBytes,RootRole>{
    Outcome::Success(owned_at(r,c.index))
}
pub(crate) fn cursor_has(r:&Roster,c:&Cursor)->Outcome<bool,RootRole>{
    Outcome::Success(indexed(r,c.index).is_some())
}
pub(crate) fn next(_:&Roster,c:&mut Cursor)->Outcome<(),RootRole>{
    c.index=c.index.wrapping_add(1);Outcome::Success(())
}
pub(crate) fn seek(_:&Roster,c:&mut Cursor,index:i64)->Outcome<(),RootRole>{
    c.index=index;Outcome::Success(())
}
pub(crate) fn cursor_view(r:&Roster,c:&Cursor)->Outcome<Option<ReadonlyByteView>,RootRole>{
    Outcome::Success(indexed(r,c.index).map(|row|row.view(0,row.len()).unwrap()))
}
pub(crate) fn close_cursor(_c:Cursor)->Outcome<(),RootRole>{Outcome::Success(())}
