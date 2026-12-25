//! Operation-only hand state. All source callers, forwarders and
//! bridge ownership/error identity are created by the compiler.
use crate::go_native_owned_resource_lifecycle::{Outcome,OwnedBytes};
use crate::go_native_readonly_snapshot::ReadonlyBytes;
use crate::generated_resource::RootRole;
pub(crate) struct State { rows: Vec<ReadonlyBytes> }
pub(crate) fn start_fields(base:u8,active:bool)->Outcome<State,RootRole>{
 if !active{return Outcome::SourceError(RootRole::ErrDisabled)}
 let rows=[vec![base,base.wrapping_add(1)],Vec::new(),vec![base.wrapping_add(2)]]
  .into_iter().map(|v|ReadonlyBytes::from_snapshot(v).unwrap()).collect();
 Outcome::Success(State{rows})
}
fn find<'a>(s:&'a State,key:Option<&[u8]>)->Option<&'a ReadonlyBytes>{
 match key{Some([b'x'])=>s.rows.get(0),Some([])=>s.rows.get(1),Some([b'y'])=>s.rows.get(2),_=>None}
}
pub(crate) fn fetch(s:&State,key:Option<&[u8]>)->Outcome<OwnedBytes,RootRole>{
 let out=match find(s,key){
  None=>OwnedBytes::Nil,
  Some(row)=>{let view=row.view(0,row.len()).unwrap();OwnedBytes::NonNil((0..view.len()).map(|i|view.get(i).unwrap()).collect())}
 };
 Outcome::Success(out)
}
pub(crate) fn contains(s:&State,key:Option<&[u8]>)->Outcome<bool,RootRole>{Outcome::Success(find(s,key).is_some())}
pub(crate) fn shutdown(_s:State)->Outcome<(),RootRole>{Outcome::Success(())}
