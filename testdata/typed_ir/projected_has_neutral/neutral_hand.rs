//! Handwritten lower provider for the neutral owned-projection fixture only.
//! The actual generated owner and child methods must implement Has and error
//! dispatch. This boundary returns raw flags or one of the explicitly selected
//! source error roles, never a boolean or a text-derived error identity.

use std::sync::atomic::{AtomicUsize, Ordering};
use crate::go_native_owned_resource_lifecycle::Outcome;

pub(crate) struct State{
    limit:i64,
}

pub(crate) enum EntryFlagsLookup{
    Found{flags:u8},
    Missing{},
    Other,
}

static CONSTRUCTS:AtomicUsize=AtomicUsize::new(0);
static RETIRES:AtomicUsize=AtomicUsize::new(0);
static LOOKUPS:AtomicUsize=AtomicUsize::new(0);

pub(crate) fn construct_owner(limit:i64)->State{
    CONSTRUCTS.fetch_add(1,Ordering::Relaxed);
    State{limit}
}

pub(crate) fn retire_owner(state:State){
    let _=state.limit;
    RETIRES.fetch_add(1,Ordering::Relaxed);
}

pub(crate) fn projected_lookup(state:&State,key:Option<&[u8]>)->Outcome<EntryFlagsLookup,()>{
    let _=state.limit;
    LOOKUPS.fetch_add(1,Ordering::Relaxed);
    Outcome::Success(match key.unwrap_or(&[]){
        b""|b"live"=>EntryFlagsLookup::Found{flags:0},
        b"pointer"|b"\xff\x00"=>EntryFlagsLookup::Found{flags:1},
        b"other-flag"=>EntryFlagsLookup::Found{flags:8},
        b"tombstone"=>EntryFlagsLookup::Found{flags:2},
        b"mixed"=>EntryFlagsLookup::Found{flags:3},
        b"other"=>EntryFlagsLookup::Other,
        _=>EntryFlagsLookup::Missing{},
    })
}

/// Explicit neutral harness audit, not source state and not part of the
/// generated public ABI. A caller can distinguish an actual lower invocation
/// from an early nil/closed guard and observe one actual retirement.
pub(crate) fn audit_counts()->(usize,usize,usize){
    (CONSTRUCTS.load(Ordering::Relaxed),RETIRES.load(Ordering::Relaxed),LOOKUPS.load(Ordering::Relaxed))
}
