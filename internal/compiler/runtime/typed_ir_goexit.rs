// Generic Goexit transport for the ordinary test/defer backend.
// Goexit is not panic and has no recoverable payload. It terminates the
// current logical Go invocation stack after its deferred calls; only the
// actual owning test/goroutine boundary can consume the marker.
// This module does not implement full Go panic/recover or a scheduler.
use std::panic::{catch_unwind, resume_unwind, AssertUnwindSafe};

#[derive(Debug)]
struct Goexit;

// A private checked Go language trap, not an arbitrary Rust panic or
// a recoverable Go panic value. Only the qualified command consumes it.
#[derive(Debug)]
struct NegativeShift;

pub(crate) type Deferred<'a> = Box<dyn FnOnce() + 'a>;

pub(crate) fn goexit() -> ! {
    // Private language control transfer: resume_unwind starts it without a Rust panic hook.
    resume_unwind(Box::new(Goexit))
}

pub(crate) fn negative_shift() -> ! {
    resume_unwind(Box::new(NegativeShift))
}

// Only actual qualified ordinary command entry points call this.
// Preserve foreign Rust panic/Goexit as their original payloads.
pub(crate) fn run_negative_shift_command(body: impl FnOnce()) {
    if let Err(payload) = catch_unwind(AssertUnwindSafe(body)) {
        if payload.is::<NegativeShift>() {
            use std::io::Write;
            // Go's fatal runtime output is best effort; failure to
            // write the diagnostic must not replace the language exit.
            let _ = std::io::stderr().lock().write_all(b"panic: runtime error: negative shift amount\n");
            std::process::exit(2);
        }
        resume_unwind(payload);
    }
}

// Each generated function with deferred invocations wraps its own body,
// executes already sampled calls in LIFO order on ordinary return,
// Goexit, or a known body-origin negative shift marker, and rethrows
// the marker to the enclosing Go frame. A foreign
// backend panic is never consumed or presented as normal Go termination.
pub(crate) fn with_defers<'a, R>(
    body: impl FnOnce(&mut Vec<Deferred<'a>>) -> R,
) -> R {
    let mut deferred = Vec::new();
    let mut returned = None;
    let mut exiting = match catch_unwind(AssertUnwindSafe(|| body(&mut deferred))) {
        Ok(value) => { returned = Some(value); None }
        Err(payload) => {
            if !payload.is::<Goexit>() && !payload.is::<NegativeShift>() { resume_unwind(payload); }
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


// The actual lexical function is the sole strong owner of its deferred
// queue. Synthetic synchronous range bodies carry only this weak,
// compiler-private registration capability, never a Go source capture.
// An escaped callback cannot extend the lifetime of its owner's queue.
struct OwnedDeferred {
    accepting: bool,
    pending: Vec<Deferred<'static>>,
}

#[derive(Clone)]
pub(crate) struct DeferredScope {
    owner: std::rc::Weak<std::cell::RefCell<OwnedDeferred>>,
}

impl DeferredScope {
    pub(crate) fn push(&self, captured: Deferred<'static>) {
        let owner = self.owner.upgrade().expect("range defer outside its lexical owner");
        let mut queue = owner.borrow_mut();
        if !queue.accepting {
            drop(queue);
            panic!("range defer after its lexical owner returned");
        }
        queue.pending.push(captured);
    }
}

// The owner drains only after the complete original body leaves its
// synchronous iterator calls. Share the same ordinary-return and
// private body marker boundary as with_defers, without arbitrary unwind.
// No queue borrow is held while any Go callable executes.
pub(crate) fn with_owned_defers<R>(
    body: impl FnOnce(DeferredScope) -> R,
) -> R {
    let owner = std::rc::Rc::new(std::cell::RefCell::new(OwnedDeferred {
        accepting: true,
        pending: Vec::new(),
    }));
    let scope = DeferredScope { owner: std::rc::Rc::downgrade(&owner) };
    let mut returned = None;
    let outcome = catch_unwind(AssertUnwindSafe(|| body(scope)));
    owner.borrow_mut().accepting = false;
    let mut exiting = match outcome {
        Ok(value) => { returned = Some(value); None }
        Err(payload) => {
            if !payload.is::<Goexit>() && !payload.is::<NegativeShift>() { resume_unwind(payload); }
            Some(payload)
        }
    };
    loop {
        let next = { owner.borrow_mut().pending.pop() };
        let Some(captured_call) = next else { break };
        if let Err(payload) = catch_unwind(AssertUnwindSafe(captured_call)) {
            if !payload.is::<Goexit>() { resume_unwind(payload); }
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
