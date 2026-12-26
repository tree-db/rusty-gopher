//! Explicit raw neutral upper-bound-only nil-append provider. Actual checked Go
//! GetAppend nil-spread, Tree.Get and owner.Get remain generated, including
//! the Go intermediate/final slice headers and all source error decisions.
use crate::go_native_owned_resource_lifecycle::Outcome;
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;
use std::cell::Cell;

pub(crate) struct State{limit:i64}
pub(crate) enum EntryBytesLookup{Found{bytes:Vec<u8>},Missing{},Other}
thread_local!{static AUDIT:Cell<(usize,usize,usize)>=const{Cell::new((0,0,0))};}
pub(crate) fn audit_counts()->(usize,usize,usize){AUDIT.with(Cell::get)}
pub(crate) fn construct_owner(limit:i64)->State{
    AUDIT.with(|c|{let (construct,retire,lookup)=c.get();c.set((construct+1,retire,lookup));});
    State{limit}
}
pub(crate) fn retire_owner(state:State){
    let _=state.limit;
    AUDIT.with(|c|{let (construct,retire,lookup)=c.get();c.set((construct,retire+1,lookup));});
}
pub(crate) fn lookup_entry_bytes(state:&State,key:Option<&[u8]>,maximum_value_bytes:usize)->Outcome<EntryBytesLookup,()>{
    let _=state.limit; // actual neutral GetAppend does not observe this field.
    AUDIT.with(|c|{let (construct,retire,lookup)=c.get();c.set((construct,retire,lookup+1));});
    let n=match key.unwrap_or(&[]){
        b"n32768"=>32768,b"n65535"=>65535,b"n65536"=>65536,b"n65537"=>65537,
        b"other"=>return Outcome::Success(EntryBytesLookup::Other),
        _=>return Outcome::Success(EntryBytesLookup::Missing{}),
    };
    if maximum_value_bytes==0||n>maximum_value_bytes{
        return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("neutral selected raw value budget"));
    }
    // Deliberately not the original Go slice capacity! The generated nil
    // spread must compute its own checked profile, including empty nil.
    let mut bytes=Vec::with_capacity(n+17);
    for i in 0..n{bytes.push(((i*17+n*13)&255) as u8);}
    Outcome::Success(EntryBytesLookup::Found{bytes})
}
