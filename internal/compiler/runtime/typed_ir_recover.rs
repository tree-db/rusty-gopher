#[cfg(not(panic = "unwind"))]
compile_error!("generated Go recovery requires Rust panic=unwind");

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
enum GoLanguagePanicKind {
    NilCallable,
    IntegerDivideByZero,
    NegativeShift,
    SliceIndexOutOfRange { index: i64, len: i64 },
    SliceHighOutOfRange { high: i64, cap: i64 },
    SliceLowOutOfRange { low: i64, high: i64 },
    String(Vec<u8>),
}

#[derive(Debug)]
struct GoLanguagePanic {
    current: GoLanguagePanicKind,
    recovered: Vec<GoLanguagePanicKind>,
}
impl GoLanguagePanic {
    fn fresh(current: GoLanguagePanicKind) -> Self {
        Self { current, recovered: Vec::new() }
    }
    fn append_line(message: &mut Vec<u8>, kind: GoLanguagePanicKind, recovered: bool) {
        message.extend_from_slice(b"panic: ");
        match kind {
            GoLanguagePanicKind::NilCallable => message.extend_from_slice(b"runtime error: invalid memory address or nil pointer dereference"),
            GoLanguagePanicKind::IntegerDivideByZero => message.extend_from_slice(b"runtime error: integer divide by zero"),
            GoLanguagePanicKind::NegativeShift => message.extend_from_slice(b"runtime error: negative shift amount"),
            GoLanguagePanicKind::SliceIndexOutOfRange { index, len } => {
                let text = if index < 0 { format!("runtime error: index out of range [{}]", index) } else { format!("runtime error: index out of range [{}] with length {}", index, len) };
                message.extend_from_slice(text.as_bytes());
            }
            GoLanguagePanicKind::SliceHighOutOfRange { high, cap } => {
                let text = if high < 0 { format!("runtime error: slice bounds out of range [:{}]", high) } else { format!("runtime error: slice bounds out of range [:{}] with capacity {}", high, cap) };
                message.extend_from_slice(text.as_bytes());
            }
            GoLanguagePanicKind::SliceLowOutOfRange { low, high } => {
                let text = if low < 0 { format!("runtime error: slice bounds out of range [{}:]", low) } else { format!("runtime error: slice bounds out of range [{}:{}]", low, high) };
                message.extend_from_slice(text.as_bytes());
            }
            GoLanguagePanicKind::String(bytes) => {
                for byte in bytes {
                    message.push(byte);
                    if byte == b'\n' { message.push(b'\t'); }
                }
            }
        }
        if recovered { message.extend_from_slice(b" [recovered]"); }
        message.push(b'\n');
    }
    fn format(self) -> Vec<u8> {
        let mut message = Vec::new();
        for kind in self.recovered {
            Self::append_line(&mut message, kind, true);
            message.push(b'\t');
        }
        Self::append_line(&mut message, self.current, false);
        message
    }
}

#[derive(Clone, Copy, Default)]
pub(crate) struct RecoveryObservation(bool);
impl RecoveryObservation {
    pub(crate) fn is_nil(self) -> bool { !self.0 }
}

#[derive(Default)]
pub(crate) struct RecoverySlot {
    active: Option<GoLanguagePanic>,
    // Only the directly deferred callback that consumed an active marker
    // can begin its replacement while that recovered history is live.
    consumed: Vec<GoLanguagePanicKind>,
}

pub(crate) fn observe_recovery(slot: &mut RecoverySlot) -> RecoveryObservation {
    if let Some(known) = slot.active.take() {
        slot.consumed = known.recovered;
        slot.consumed.push(known.current);
        RecoveryObservation(true)
    } else {
        RecoveryObservation(false)
    }
}
pub(crate) fn observe_no_recovery() -> RecoveryObservation {
    RecoveryObservation::default()
}

pub(crate) fn recover_nil_call<R>() -> R {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::NilCallable)))
}
pub(crate) fn recover_integer_divide_by_zero<R>() -> R {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::IntegerDivideByZero)))
}
pub(crate) fn recover_negative_shift<R>() -> R {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::NegativeShift)))
}
pub(crate) fn recover_slice_index_out_of_range<R>(index: i64, len: i64) -> R {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::SliceIndexOutOfRange { index, len })))
}
pub(crate) fn recover_slice_high_out_of_range<R>(high: i64, cap: i64) -> R {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::SliceHighOutOfRange { high, cap })))
}
pub(crate) fn recover_slice_low_out_of_range<R>(low: i64, high: i64) -> R {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::SliceLowOutOfRange { low, high })))
}
pub(crate) fn recover_string_panic(bytes: Vec<u8>) -> ! {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::String(bytes))))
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
                let mut known = *known;
                let mut history = std::mem::take(&mut slot.consumed);
                history.append(&mut known.recovered);
                known.recovered = history;
                slot.active = Some(known);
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
        // A successful callback return completes its recovery. A later
        // independent deferred callback must not inherit that history.
        slot.consumed.clear();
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
                let message = known.format();
                use std::io::Write;
                let _ = std::io::stderr().lock().write_all(&message);
                std::process::exit(2);
            }
            Err(foreign) => resume_unwind(foreign),
        }
    }
}
