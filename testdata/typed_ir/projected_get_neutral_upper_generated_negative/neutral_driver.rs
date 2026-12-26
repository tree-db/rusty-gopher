//! Test-only hostile provider control; no original native or positive replay.
use crate::go_memory::Slice;
use crate::go_native_local_resource::{new_local_resource,take_local_resource_state};
use crate::neutral_bridge::{OwnerHandle,lower_get_append_nil};
use crate::neutral_hand;
pub(crate) fn run(){
    assert_eq!(neutral_hand::audit_counts(),(0,0,0));
    assert_eq!(neutral_hand::returned_found_bytes(),0);
    let view:OwnerHandle=new_local_resource(neutral_hand::construct_owner(1));
    let previous=std::panic::take_hook();
    std::panic::set_hook(Box::new(|_|{}));
    let observed=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||{
        lower_get_append_nil(view.clone(),Slice::literal(b"n65537".to_vec()))
    }));
    std::panic::set_hook(previous);
    let payload=match observed{Err(payload)=>payload,Ok(_)=>panic!("malformed provider Found65537 unexpectedly admitted")};
    let message=payload.downcast_ref::<&str>().copied().or_else(||payload.downcast_ref::<String>().map(String::as_str));
    assert_eq!(message,Some("unsupported projected lower bytes or byte budget"));
    assert_eq!(neutral_hand::returned_found_bytes(),65537);
    assert_eq!(neutral_hand::audit_counts(),(1,0,1));
    let state=take_local_resource_state(&view).expect("actual neutral monotone retire").expect("live owner");
    neutral_hand::retire_owner(state);
    assert_eq!(neutral_hand::audit_counts(),(1,1,1));
    eprintln!("generated adapter refused Found65537");
}
