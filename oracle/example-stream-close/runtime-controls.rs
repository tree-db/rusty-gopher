#[cfg(test)]
mod scoped_close_controls {
    use super::*;
    use crate::go_io::WriteCloser;
    use std::cell::RefCell;
    use std::panic::{catch_unwind, AssertUnwindSafe};
    use std::rc::Rc;

    #[test]
    fn closes_once_after_unwind_and_preserves_original_payload() {
        let events = Rc::new(RefCell::new(Vec::new()));
        let recorded = events.clone();
        let writer = WriteCloser::from_fns(
            |buf| (buf.len(), None),
            move || {
                recorded.borrow_mut().push("close");
                append(b"close output is still captured");
                None
            },
        );
        let caught = catch_unwind(AssertUnwindSafe(|| {
            run_with_close(
                |registered| {
                    *registered = Some(writer);
                    events.borrow_mut().push("body");
                    panic!("original body payload")
                },
                b"",
            )
        }))
        .expect_err("the original body must fail");
        assert_eq!(caught.downcast_ref::<&str>(), Some(&"original body payload"));
        assert_eq!(*events.borrow(), ["body", "close"]);
    }

    #[test]
    fn unexpected_double_unwind_retains_both_payloads_without_abort() {
        // This synthetic Rust callback is not an admitted Go Close body.
        // It verifies the defensive path without claiming Go recover rules.
        let writer = WriteCloser::from_fns(
            |buf| (buf.len(), None),
            || panic!("unexpected cleanup payload"),
        );
        let caught = catch_unwind(AssertUnwindSafe(|| {
            run_with_close(
                |registered| {
                    *registered = Some(writer);
                    panic!("first body payload")
                },
                b"",
            )
        }))
        .expect_err("the scope must report both failures");
        let both = caught.downcast::<ExampleCleanupPanics>().unwrap();
        assert_eq!(both.body.downcast_ref::<&str>(), Some(&"first body payload"));
        assert_eq!(
            both.close.downcast_ref::<&str>(),
            Some(&"unexpected cleanup payload"),
        );
    }
}
