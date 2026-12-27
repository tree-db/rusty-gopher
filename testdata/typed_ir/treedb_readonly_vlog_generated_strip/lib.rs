//! Stable caller ABI around the exact retained generated original fragment.
//! Generated source/runtime assets remain byte-identical provenance inputs.
//! The grouped reader only receives a checked original payload length.
#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
mod method;

use go_memory::Slice;
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::rc::Rc;

type ErrorMarker=Option<Rc<u8>>;
const CORRUPT_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x52470001),name:"*valuelog.callerCorruptMarker",comparable:true};
const ERROR_METHOD:MethodKey=MethodKey(0x52470002);
type OriginalStripABI=fn(Slice<u8>,u8,InterfaceValue)->(Slice<u8>,Slice<u8>,InterfaceValue);
const ORIGINAL_STRIP:OriginalStripABI=method::s_1_g_stripFrameSummaryTrailerBytes;

#[derive(Clone,Copy,Debug,PartialEq,Eq)]
pub enum StripFault {
    Corrupt,
    Allocation,
    Contract,
}

fn caller_corrupt()->InterfaceValue {
    // Explicit caller-owned identity, not an original package initializer.
    // The stable hand bridge maps only this exact value to Corrupt.
    let marker:ErrorMarker=Some(Rc::new(1u8));
    BoxBuilder::new(CORRUPT_TYPE,marker,&[ERROR_METHOD])
        .method(ERROR_METHOD,|_:&ErrorMarker,():()|b"valuelog: corrupt record".to_vec())
        .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){
            (None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false,
        }))
        .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}

#[cfg(feature="observe_calls")]
static CALLS:std::sync::atomic::AtomicUsize=std::sync::atomic::AtomicUsize::new(0);
#[cfg(feature="observe_calls")]
pub fn observed_calls()->usize {
    CALLS.load(std::sync::atomic::Ordering::Relaxed)
}

/// The immutable hand caller already owns and physically bounds the record
/// payload. Copy it once into the generated slice representation, call the
/// actual original body, and expose its returned prefix length only. No
/// duplicate trailer geometry or fallback decoder lives in this adapter.
pub fn strip_payload_len(payload:&[u8],flags:u8)->Result<usize,StripFault>{
    let mut owned=Vec::new();
    owned.try_reserve_exact(payload.len()).map_err(|_|StripFault::Allocation)?;
    owned.extend_from_slice(payload);
    let data=Slice::literal(owned);
    let corrupt=caller_corrupt();
    #[cfg(feature="observe_calls")]
    CALLS.fetch_add(1,std::sync::atomic::Ordering::Relaxed);
    let (frame,_summary,error)=ORIGINAL_STRIP(data,flags,corrupt.clone());
    if !error.is_nil(){
        return if matches!(error.go_equal(&corrupt),Ok(true)){
            Err(StripFault::Corrupt)
        }else{
            Err(StripFault::Contract)
        };
    }
    let useful=usize::try_from(frame.len()).map_err(|_|StripFault::Contract)?;
    if frame.is_nil()||useful>payload.len()||usize::try_from(frame.cap()).ok()!=Some(payload.len()){
        return Err(StripFault::Contract);
    }
    Ok(useful)
}
