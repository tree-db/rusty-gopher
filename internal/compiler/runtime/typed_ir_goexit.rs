// Generic Goexit transport for the ordinary test/defer backend.
// Goexit is not panic and has no recoverable payload. It terminates the
// current logical Go invocation stack after its deferred calls; only the
// actual owning test/goroutine boundary can consume the marker.
// This module does not implement full Go panic/recover or a scheduler.
use std::panic::{catch_unwind, resume_unwind, AssertUnwindSafe};

#[derive(Debug)]
struct Goexit;

pub(crate) type Deferred<'a> = Box<dyn FnOnce() + 'a>;

pub(crate) fn goexit() -> ! {
    // Private language control transfer: resume_unwind starts it without a Rust panic hook.
    resume_unwind(Box::new(Goexit))
}

// Each generated function with deferred invocations wraps its own body,
// executes already sampled calls in LIFO order on ordinary return or
// Goexit, and rethrows Goexit to the enclosing Go frame. A foreign
// backend panic is never consumed or presented as normal Go termination.
pub(crate) fn with_defers<'a, R>(
    body: impl FnOnce(&mut Vec<Deferred<'a>>) -> R,
) -> R {
    let mut deferred = Vec::new();
    let mut returned = None;
    let mut exiting = match catch_unwind(AssertUnwindSafe(|| body(&mut deferred))) {
        Ok(value) => { returned = Some(value); None }
        Err(payload) => {
            if !payload.is::<Goexit>() { resume_unwind(payload); }
            Some(payload)
        }
    };
    while let Some(captured_call) = deferred.pop() {
        if let Err(payload) = catch_unwind(AssertUnwindSafe(captured_call)) {
            if !payload.is::<Goexit>() { resume_unwind(payload); }
            // Another Goexit inside a deferred call still exits the
            // same logical goroutine; it does not skip earlier defers.
            if exiting.is_none() {
                exiting = Some(payload);
            }
        }
    }
    if let Some(payload) = exiting { resume_unwind(payload); }
    returned.expect("generated normal return lost its staged value")
}

pub(crate) enum TestExit<R> {
    Returned(R),
    Exited,
}

// The actual testing.T owner decides whether this is FailNow,
// SkipNow, or unexpected bare Goexit, using its live test state.
// This helper deliberately does not turn Exited into test success.
pub(crate) fn catch_test<R>(body: impl FnOnce() -> R) -> TestExit<R> {
    match catch_unwind(AssertUnwindSafe(body)) {
        Ok(value) => TestExit::Returned(value),
        Err(payload) => {
            if payload.is::<Goexit>() { TestExit::Exited }
            else { resume_unwind(payload) }
        }
    }
}
