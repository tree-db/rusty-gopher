#[path = "typed_ir_recover.rs"]
mod go_recover;

use std::cell::RefCell;
use std::panic::{catch_unwind, resume_unwind, AssertUnwindSafe};
use std::rc::Rc;

#[test]
fn bounded_recovery_lifo_and_foreign_payload() {
    let events = Rc::new(RefCell::new(Vec::new()));
    let capture = events.clone();
    go_recover::with_recover_defers(|queue| {
        let earlier = capture.clone();
        queue.push(Box::new(move |permit| {
            assert!(go_recover::observe_recovery(permit).is_nil());
            earlier.borrow_mut().push(3);
        }));
        let direct = capture.clone();
        queue.push(Box::new(move |permit| {
            assert!(go_recover::observe_no_recovery().is_nil());
            assert!(!go_recover::observe_recovery(permit).is_nil());
            assert!(go_recover::observe_recovery(permit).is_nil());
            direct.borrow_mut().push(2);
        }));
        queue.push(Box::new(move |_| go_recover::recover_nil_call::<()>()));
        capture.borrow_mut().push(1);
    });
    assert_eq!(&*events.borrow(), &[1, 2, 3]);

    go_recover::with_recover_defers(|queue| {
        queue.push(Box::new(|permit| {
            assert!(!go_recover::observe_recovery(permit).is_nil());
        }));
        queue.push(Box::new(|permit| {
            assert!(!go_recover::observe_recovery(permit).is_nil());
            go_recover::recover_string_panic(b"replacement".to_vec());
        }));
        go_recover::recover_string_panic(b"initial".to_vec());
    });

    let foreign = catch_unwind(AssertUnwindSafe(|| {
        go_recover::with_recover_defers(|queue| {
            let pending = events.clone();
            queue.push(Box::new(move |_| pending.borrow_mut().push(99)));
            resume_unwind(Box::new(41u32));
        })
    })).expect_err("foreign payload must not be recovered");
    assert_eq!(*foreign.downcast::<u32>().expect("unchanged foreign payload"), 41);
    assert_eq!(&*events.borrow(), &[1, 2, 3]);
}
