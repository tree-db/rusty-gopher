//! Distinct capacity-only observation driver for authenticated actual original
//! generated DB.Get, Tree.Get and the exact same nil-only lower adapter.
//! The old observer application's main call is never executed. The host binds
//! the three placeholders from exact physical source, not guessed IDs.
use crate::go_memory::Slice;
use crate::go_interface::InterfaceValue;
use crate::go_native_local_resource::{LocalResourceHandle,with_local_resource_projected_ref};
use crate::hand_operations::Database;
use crate::go_memory_types::Record_16;
use crate::ir_pkg_54_g_readonly as api;
use crate::ir_pkg_53_g_tree as tree;
type Db=LocalResourceHandle<Database>;
type Bytes=Slice<u8>;
type Error=InterfaceValue;
fn check(err:Error){assert!(err.go_equal(&Error::default()).expect("actual nil error equality"));}
fn missing()->Error{tree::__MISSING_ROOT__.with(|slot|slot.load())}
fn closed()->Error{api::__CLOSED_ROOT__.with(|slot|slot.load())}
fn hex(raw:&[u8])->String{raw.iter().map(|b|format!("{b:02x}")).collect()}
fn observe(checksum:bool,key:&[u8],op:&str,val:Bytes,err:Error){
    let bytes:Vec<u8>=(0..val.len()).map(|i|val.get(i)).collect();
    eprintln!("cap checksum={} key={} op={} nil={} len={} cap={} err_nil={} missing={} closed={} value_hex={}",
        checksum,hex(key),op,val.is_nil(),val.len(),val.cap(),
        err.go_equal(&Error::default()).expect("actual nil error equality"),
        err.go_equal(&missing()).expect("actual original Missing identity"),
        err.go_equal(&closed()).expect("actual original Closed identity"),hex(&bytes));
}
fn execute(checksum:bool){
    let mut opts=Record_16::default();
    opts.f_0_g_Dir=b".".to_vec();opts.f_2_g_VerifyChecksums=checksum;
    let (db,e):(Db,Error)=api::s_73_g_Open(opts);check(e);assert!(!db.is_nil());
    for key in [b"alpha/0000".as_slice(),b"alpha/0001".as_slice(),b"alpha/0002".as_slice(),
        b"alpha/0003".as_slice(),b"alpha/0005".as_slice()]{
        let slice=Bytes::literal(key.to_vec());
        let (v,e)=with_local_resource_projected_ref(&db,|projected_owner|
            tree::__LOWER_ALIAS__(&projected_owner,&slice))
            .expect("actual same checked live projected receiver");
        observe(checksum,key,"lower",v,e);
        let (v,e)=with_local_resource_projected_ref(&db,|projected_owner|
            tree::s_108_g_Get(projected_owner,slice.clone()))
            .expect("actual same checked live projected receiver");
        observe(checksum,key,"tree",v,e);
        let (v,e)=api::s_77_g_Get(db.clone(),slice);
        observe(checksum,key,"owner",v,e);
    }
    check(api::s_90_g_Close(db));
}
pub(crate) fn run(){execute(false);execute(true);}
