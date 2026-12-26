#[path = "typed_ir_goexit.rs"]
mod typed_ir_goexit;

use std::cell::RefCell;
use std::panic::{catch_unwind,AssertUnwindSafe,panic_any};
use std::rc::Rc;
use typed_ir_goexit::{negative_shift,with_defers,with_owned_defers};

// New runtime-only regression, not execution of previous Goexit
// qualification. Marker propagation and LIFO order are deterministic.
#[test]
fn negative_shift_body_marker_and_foreign_panic_boundary() {
    let trace=Rc::new(RefCell::new(Vec::new()));
    let outer=trace.clone();
    let inner=trace.clone();
    let caught=catch_unwind(AssertUnwindSafe(||{
        let _:()=with_defers(|queue|{
            let q=outer.clone();
            queue.push(Box::new(move||q.borrow_mut().push(1)));
            let _:()=with_defers(|nested|{
                let q=inner.clone();
                nested.push(Box::new(move||q.borrow_mut().push(2)));
                let q=inner.clone();
                nested.push(Box::new(move||q.borrow_mut().push(3)));
                negative_shift();
            });
        });
    }));
    assert!(caught.is_err());
    assert_eq!(*trace.borrow(),vec![3,2,1]);

    let trace=Rc::new(RefCell::new(Vec::new()));
    let owner=trace.clone();
    let caught=catch_unwind(AssertUnwindSafe(||{
        let _:()=with_owned_defers(|queue|{
            let q=owner.clone();
            queue.push(Box::new(move||q.borrow_mut().push(4)));
            let q=owner.clone();
            queue.push(Box::new(move||q.borrow_mut().push(5)));
            negative_shift();
        });
    }));
    assert!(caught.is_err());
    assert_eq!(*trace.borrow(),vec![5,4]);

    // Foreign backend panic retains the original payload and does not
    // become a qualified language trap or execute newly authorized
    // source cleanup. This profile deliberately does not generalize it.
    #[derive(Debug)]
    struct Foreign(u8);
    let trace=Rc::new(RefCell::new(Vec::<u8>::new()));
    let owner=trace.clone();
    let caught=catch_unwind(AssertUnwindSafe(||{
        let _:()=with_defers(|queue|{
            let q=owner.clone();
            queue.push(Box::new(move||q.borrow_mut().push(7)));
            panic_any(Foreign(71));
        });
    })).expect_err("foreign panic was consumed");
    assert_eq!(caught.downcast_ref::<Foreign>().unwrap().0,71);
    assert!(trace.borrow().is_empty());
}
