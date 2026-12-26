use std::panic::{catch_unwind, resume_unwind, AssertUnwindSafe};

// Exact zero-capture, zero-argument directly deferred literal formation.
// The checked SSA result is single-use by its own registration; the
// ordinary Func ABI is not affected and no observable nil value is invented.
#[derive(Clone, Copy, Default)]
pub(crate) struct RecoveryLiteral(bool);
impl RecoveryLiteral {
    pub(crate) fn formed() -> Self { Self(true) }
    pub(crate) fn require_formed(self) {
        assert!(self.0, "unexecuted checked recovery literal formation");
    }
}

// A distinct checked ordinary void-return recover profile. The private
// payload is never a fabricated Go dynamic interface value or a foreign
// Rust panic. Only direct deferred callbacks with an explicit borrowed
// permission can observe its nilness under the compiler's finite proof.
#[derive(Debug)]
enum GoLanguagePanic {
    NilCallable,
    String(Vec<u8>),
}

#[derive(Clone, Copy, Default)]
pub(crate) struct RecoveryObservation(bool);
impl RecoveryObservation {
    pub(crate) fn is_nil(self) -> bool { !self.0 }
}

#[derive(Default)]
pub(crate) struct RecoverySlot {
    active: Option<GoLanguagePanic>,
}

pub(crate) fn observe_recovery(slot: &mut RecoverySlot) -> RecoveryObservation {
    RecoveryObservation(slot.active.take().is_some())
}
pub(crate) fn observe_no_recovery() -> RecoveryObservation {
    RecoveryObservation::default()
}

pub(crate) fn recover_nil_call<R>() -> R {
    resume_unwind(Box::new(GoLanguagePanic::NilCallable))
}
pub(crate) fn recover_string_panic(bytes: Vec<u8>) -> ! {
    resume_unwind(Box::new(GoLanguagePanic::String(bytes)))
}

pub(crate) type RecoverDeferred<'a> = Box<dyn FnOnce(&mut RecoverySlot) + 'a>;

// The entered profile has void source frames and separately proves that
// a deferred callback cannot begin a second panic with an active earlier
// panic still present. A direct recover consumes the slot; a new verified
// panic after recovery can then be observed by an earlier deferred call.
// Do not consume or convert any arbitrary panic payload.
pub(crate) fn with_recover_defers<'a>(
    body: impl FnOnce(&mut Vec<RecoverDeferred<'a>>),
) {
    let mut deferred = Vec::new();
    let mut slot = RecoverySlot::default();
    let enter = |slot: &mut RecoverySlot, payload: Box<dyn std::any::Any + Send>| {
        match payload.downcast::<GoLanguagePanic>() {
            Ok(known) => {
                if slot.active.is_some() {
                    // This is outside the prepared source invariant;
                    // never report a fabricated recovered return.
                    resume_unwind(Box::new("unproved overlapping Go language panics"));
                }
                slot.active = Some(*known);
            }
            Err(foreign) => resume_unwind(foreign),
        }
    };
    if let Err(payload) = catch_unwind(AssertUnwindSafe(|| body(&mut deferred))) {
        enter(&mut slot, payload);
    }
    while let Some(call) = deferred.pop() {
        if let Err(payload) = catch_unwind(AssertUnwindSafe(|| call(&mut slot))) {
            enter(&mut slot, payload);
        }
    }
    if let Some(active) = slot.active {
        resume_unwind(Box::new(active));
    }
}

// Only the explicitly prepared command profile installs this boundary.
// No default traceback, dynamic payload, Goexit or foreign panic parity.
pub(crate) fn run_recover_command(body: impl FnOnce()) {
    if let Err(payload) = catch_unwind(AssertUnwindSafe(body)) {
        match payload.downcast::<GoLanguagePanic>() {
            Ok(known) => {
                let mut message = b"panic: ".to_vec();
                match *known {
                    GoLanguagePanic::NilCallable => message.extend_from_slice(b"runtime error: invalid memory address or nil pointer dereference"),
                    GoLanguagePanic::String(bytes) => {
                        for byte in bytes {
                            message.push(byte);
                            if byte == b'\n' { message.push(b'\t'); }
                        }
                    }
                }
                message.push(b'\n');
                use std::io::Write;
                let _ = std::io::stderr().lock().write_all(&message);
                std::process::exit(2);
            }
            Err(foreign) => resume_unwind(foreign),
        }
    }
}
