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
    implicit_fmt_marker_is_local_and_foreign_unwind_escapes();
}

fn implicit_fmt_marker_is_local_and_foreign_unwind_escapes() {
    let calls=std::cell::Cell::new(0);
    assert_eq!(go_recover::catch_fmt_callback(&||{calls.set(calls.get()+1);b"normal".to_vec()}),Ok(b"normal".to_vec()));
    assert_eq!(go_recover::catch_fmt_callback(&||{
        calls.set(calls.get()+1);
        go_recover::recover_string_panic(vec![0xff,0,b'\n']);
    }),Err(vec![0xff,0,b'\n']));
    assert_eq!(go_recover::catch_fmt_callback(&||{
        calls.set(calls.get()+1);
        go_recover::recover_integer_divide_by_zero::<Vec<u8>>()
    }),Err(b"runtime error: integer divide by zero".to_vec()));
    assert_eq!(calls.get(),3);
    // A nested independent catcher returns its diagnostic bytes normally
    // to its caller. No global recovery state is retained by either.
    assert_eq!(go_recover::catch_fmt_callback(&||{
        go_recover::catch_fmt_callback(&||go_recover::recover_string_panic(b"inner".to_vec())).unwrap_err()
    }),Ok(b"inner".to_vec()));
    let foreign=catch_unwind(AssertUnwindSafe(||go_recover::catch_fmt_callback(&||resume_unwind(Box::new(99u32)))))
        .expect_err("foreign unwind must escape implicit fmt");
    assert_eq!(*foreign.downcast::<u32>().unwrap(),99);
    let other=catch_unwind(AssertUnwindSafe(||go_recover::catch_fmt_callback(&||go_recover::recover_nil_call::<Vec<u8>>())));
    assert!(other.is_err(),"unproved Go marker class must escape");
    // The pointer-only marker is distinct; an ordinary scalar catcher
    // cannot observe it, nor may pointer catch swallow unrelated markers.
    assert_eq!(go_recover::catch_fmt_pointer_callback(&||go_recover::recover_nil_pointer_dereference::<Vec<u8>>()),
        Err(b"runtime error: invalid memory address or nil pointer dereference".to_vec()));
    let scalar=catch_unwind(AssertUnwindSafe(||go_recover::catch_fmt_callback(&||go_recover::recover_nil_pointer_dereference::<Vec<u8>>())));
    assert!(scalar.is_err(),"pointer dereference marker escaped scalar boundary");
    let nil_callable=catch_unwind(AssertUnwindSafe(||go_recover::catch_fmt_pointer_callback(&||go_recover::recover_nil_call::<Vec<u8>>())));
    assert!(nil_callable.is_err(),"unproved nil callable marker escaped pointer boundary");
    let foreign=catch_unwind(AssertUnwindSafe(||go_recover::catch_fmt_pointer_callback(&||resume_unwind(Box::new(71u32)))))
        .expect_err("foreign unwind must escape pointer fmt");
    assert_eq!(*foreign.downcast::<u32>().unwrap(),71);
}
