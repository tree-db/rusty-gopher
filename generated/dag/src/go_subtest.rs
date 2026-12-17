use std::cell::Cell;
use std::panic::{catch_unwind, resume_unwind, AssertUnwindSafe};

pub(crate) struct Fatal;

pub(crate) fn run(name: crate::go_string::Str, f: impl FnOnce(&Cell<bool>)) -> bool {
    let failed = Cell::new(false);
    match catch_unwind(AssertUnwindSafe(|| f(&failed))) {
        Ok(()) => (),
        Err(reason) if reason.is::<Fatal>() => failed.set(true),
        Err(reason) => resume_unwind(reason),
    }
    if failed.get() {
        eprintln!("Go subtest failed: {}", name);
    }
    !failed.get()
}
