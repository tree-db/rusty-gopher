//! Distinct direct generated original Tree.GetAppend(key,nil) observation.
//! Actual prior native direct rows are external evidence only, never input.
//! Host binds every symbol from current actual emitted source and ownership.
use crate::go_memory::Slice;
use crate::go_interface::InterfaceValue;
use crate::go_native_local_resource::{LocalResourceHandle,with_local_resource_projected_ref};
use crate::hand_operations::Database;
use crate::go_memory_types::__OPTIONS_RECORD__ as Options;
use crate::__READONLY_ALIAS__ as api;
use crate::__TREE_ALIAS__ as tree;
type Db=LocalResourceHandle<Database>;
type Bytes=Slice<u8>;
type Error=InterfaceValue;
fn check(err:Error){assert!(err.go_equal(&Error::default()).expect("actual nil error equality"));}
fn missing()->Error{tree::__MISSING_ROOT__.with(|slot|slot.load())}
fn closed()->Error{api::__CLOSED_ROOT__.with(|slot|slot.load())}
fn hex(raw:&[u8])->String{raw.iter().map(|b|format!("{b:02x}")).collect()}
fn observe(checksum:bool,key:&[u8],val:Bytes,err:Error){
    let bytes:Vec<u8>=(0..val.len()).map(|i|val.get(i)).collect();
    eprintln!("cap checksum={} key={} op=lower nil={} len={} cap={} err_nil={} missing={} closed={} value_hex={}",
        checksum,hex(key),val.is_nil(),val.len(),val.cap(),
        err.go_equal(&Error::default()).expect("actual nil error equality"),
        err.go_equal(&missing()).expect("actual original Missing identity"),
        err.go_equal(&closed()).expect("actual original Closed identity"),hex(&bytes));
}
fn execute(checksum:bool){
    let mut opts=Options::default();
    opts.f_0_g_Dir=b".".to_vec();opts.f_2_g_VerifyChecksums=checksum;
    let (db,e):(Db,Error)=api::__OPEN__(opts);check(e);assert!(!db.is_nil());
    for key in [b"alpha/0000".as_slice(),b"alpha/0001".as_slice(),b"alpha/0002".as_slice(),
        b"alpha/0003".as_slice(),b"alpha/0005".as_slice()]{
        let (v,e)=with_local_resource_projected_ref(&db,|projected_owner|
            tree::__GENERATED_APPEND__(&projected_owner,Bytes::literal(key.to_vec()),Bytes::default()))
            .expect("actual same checked live projected receiver with literal nil destination");
        observe(checksum,key,v,e);
    }
    check(api::__CLOSE__(db));
}
pub(crate) fn run(){execute(false);execute(true);}
