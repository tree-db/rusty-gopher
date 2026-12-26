//! Explicit handwritten neutral observation driver only. The checked Go
//! owner/child Has bodies and selected error-root initializers are generated;
//! this driver never implements their flags, guard or error decisions.

use crate::go_memory::Slice;
use crate::go_native_local_resource::{new_local_resource,take_local_resource_state};
use crate::neutral_bridge::{OwnerHandle,Error,owner_has,closed_error,missing_error,other_error};
use crate::neutral_hand;

fn observe(owner:&OwnerHandle,label:&str,key:Slice<u8>,expect_lookup:bool){
    let before=neutral_hand::audit_counts();
    let (present,err)=owner_has(owner.clone(),key);
    let after=neutral_hand::audit_counts();
    assert_eq!(after,(before.0,before.1,before.2+if expect_lookup{1}else{0}),
        "actual generated owner guard/lower lookup call count");
    eprintln!("{} {} {} {} {} {}",label,present,err.go_equal(&Error::default()).expect("checked neutral nil equality"),
        err.go_equal(&closed_error()).expect("checked neutral closed equality"),err.go_equal(&missing_error()).expect("checked neutral missing equality"),err.go_equal(&other_error()).expect("checked neutral other equality"));
}

fn retire(owner:&OwnerHandle)->bool{
    // Explicit handwritten lifetime bridge corresponding to the qualified
    // monotone source Close contract; no source Has branch is implemented.
    if owner.is_nil(){return true;}
    if let Some(state)=take_local_resource_state(owner).expect("actual neutral retire owner"){
        neutral_hand::retire_owner(state);
    }
    true
}

pub(crate) fn run(){
    assert_eq!(neutral_hand::audit_counts(),(0,0,0));
    let closed=closed_error();let missing=missing_error();let other=other_error();
    let nil=Error::default();
    assert!(!closed.go_equal(&nil).expect("checked nonnil singleton")&&!missing.go_equal(&nil).expect("checked nonnil singleton")&&!other.go_equal(&nil).expect("checked nonnil singleton"));
    assert!(!closed.go_equal(&missing).expect("checked distinct singleton")&&!closed.go_equal(&other).expect("checked distinct singleton")&&!missing.go_equal(&other).expect("checked distinct singleton"),
        "actual original same-text singleton identities must remain distinct");
    let absent=OwnerHandle::default();
    observe(&absent,"nil",Slice::default(),false);
    let owner:OwnerHandle=new_local_resource(neutral_hand::construct_owner(64));
    assert_eq!(neutral_hand::audit_counts(),(1,0,0));
    eprintln!("open {}",!owner.is_nil());
    observe(&owner,"nil-key",Slice::default(),true);
    observe(&owner,"empty-key",Slice::literal(Vec::new()),true);
    for (label,key) in [
        ("live",&b"live"[..]),("pointer",&b"pointer"[..]),("other-flag",&b"other-flag"[..]),
        ("tombstone",&b"tombstone"[..]),("mixed",&b"mixed"[..]),("missing",&b"missing"[..]),
        ("other",&b"other"[..]),
    ]{observe(&owner,label,Slice::literal(key.to_vec()),true);}
    observe(&owner,"binary-hit",Slice::literal(vec![0xff,0x00]),true);
    observe(&owner,"binary-reversed-miss",Slice::literal(vec![0x00,0xff]),true);
    let alias=owner.clone();
    assert_eq!(neutral_hand::audit_counts(),(1,0,11));
    eprintln!("close {}",retire(&owner));
    assert_eq!(neutral_hand::audit_counts(),(1,1,11));
    observe(&alias,"closed",Slice::default(),false);
    eprintln!("repeated-close {}",retire(&alias));
    assert_eq!(neutral_hand::audit_counts(),(1,1,11),
        "closed guard and repeated retire must not call lower/retire again");
}
