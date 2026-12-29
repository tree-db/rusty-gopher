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
    NilPointerDereference,
    IntegerDivideByZero,
    NegativeShift,
    SliceIndexOutOfRange { index: i64, len: i64 },
    SliceHighOutOfRange { high: i64, cap: i64 },
    SliceLowOutOfRange { low: i64, high: i64 },
    InterfaceAssertion { dynamic: &'static str, asserted: &'static str },
    MissingInterfaceMethod { dynamic: &'static str, asserted: &'static str, missing: &'static str },
    UncomparableEquality { dynamic: &'static str },
    UnhashableMapKey { dynamic: &'static str },
    String(Vec<u8>),
}

// Copy only the closed runtime fault class and its exact parameters.
// Ordinary nilness-only recovery allocates no error string; formatting
// happens only when a checked Error() projection (or fatal output) asks.
#[derive(Clone, Copy)]
enum RecoveryErrorKind {
    InterfaceAssertion { dynamic: &'static str, asserted: &'static str },
    MissingInterfaceMethod { dynamic: &'static str, asserted: &'static str, missing: &'static str },
    UncomparableEquality { dynamic: &'static str },
    UnhashableMapKey { dynamic: &'static str },
    NilCallable,
    NilPointerDereference,
    IntegerDivideByZero,
    NegativeShift,
    SliceIndexOutOfRange { index: i64, len: i64 },
    SliceHighOutOfRange { high: i64, cap: i64 },
    SliceLowOutOfRange { low: i64, high: i64 },
}
impl GoLanguagePanicKind {
    fn runtime_error_kind(&self) -> Option<RecoveryErrorKind> {
        Some(match self {
            Self::NilCallable => RecoveryErrorKind::NilCallable,
            Self::NilPointerDereference => RecoveryErrorKind::NilPointerDereference,
            Self::IntegerDivideByZero => RecoveryErrorKind::IntegerDivideByZero,
            Self::NegativeShift => RecoveryErrorKind::NegativeShift,
            Self::SliceIndexOutOfRange { index, len } => RecoveryErrorKind::SliceIndexOutOfRange { index: *index, len: *len },
            Self::SliceHighOutOfRange { high, cap } => RecoveryErrorKind::SliceHighOutOfRange { high: *high, cap: *cap },
            Self::SliceLowOutOfRange { low, high } => RecoveryErrorKind::SliceLowOutOfRange { low: *low, high: *high },
            Self::InterfaceAssertion { dynamic, asserted } => RecoveryErrorKind::InterfaceAssertion { dynamic: *dynamic, asserted: *asserted },
            Self::MissingInterfaceMethod { dynamic, asserted, missing } => RecoveryErrorKind::MissingInterfaceMethod { dynamic: *dynamic, asserted: *asserted, missing: *missing },
            Self::UncomparableEquality { dynamic } => RecoveryErrorKind::UncomparableEquality { dynamic: *dynamic },
            Self::UnhashableMapKey { dynamic } => RecoveryErrorKind::UnhashableMapKey { dynamic: *dynamic },
            Self::String(_) => return None,
        })
    }
}
impl RecoveryErrorKind {
    // Same canonical presentation for the typed runtime Error method
    // and the unhandled Go language panic line.
    fn text(self) -> Vec<u8> {
        match self {
            Self::InterfaceAssertion { dynamic, asserted } => format!("interface conversion: interface {{}} is {}, not {}", dynamic, asserted).into_bytes(),
            Self::MissingInterfaceMethod { dynamic, asserted, missing } => format!("interface conversion: {} is not {}: missing method {}", dynamic, asserted, missing).into_bytes(),
            Self::UncomparableEquality { dynamic } => format!("runtime error: comparing uncomparable type {}", dynamic).into_bytes(),
            Self::UnhashableMapKey { dynamic } => format!("runtime error: hash of unhashable type {}", dynamic).into_bytes(),
            Self::NilCallable | Self::NilPointerDereference => b"runtime error: invalid memory address or nil pointer dereference".to_vec(),
            Self::IntegerDivideByZero => b"runtime error: integer divide by zero".to_vec(),
            Self::NegativeShift => b"runtime error: negative shift amount".to_vec(),
            Self::SliceIndexOutOfRange { index, len } => {
                if index < 0 { format!("runtime error: index out of range [{}]", index).into_bytes() } else { format!("runtime error: index out of range [{}] with length {}", index, len).into_bytes() }
            }
            Self::SliceHighOutOfRange { high, cap } => {
                if high < 0 { format!("runtime error: slice bounds out of range [:{}]", high).into_bytes() } else { format!("runtime error: slice bounds out of range [:{}] with capacity {}", high, cap).into_bytes() }
            }
            Self::SliceLowOutOfRange { low, high } => {
                if low < 0 { format!("runtime error: slice bounds out of range [{}:]", low).into_bytes() } else { format!("runtime error: slice bounds out of range [{}:{}]", low, high).into_bytes() }
            }
        }
    }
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
        if let Some(error) = kind.runtime_error_kind() {
            message.extend_from_slice(&error.text());
        } else if let GoLanguagePanicKind::String(bytes) = kind {
            for byte in bytes {
                message.push(byte);
                if byte == b'\n' { message.push(b'\t'); }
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

// Private finite runtime Error carrier. Default is uninitialized typed
// storage, not a fabricated error object; only a checked recovery
// assertion can produce the nonempty witness. No ordinary interface
// equality, assertion to another type, or dynamic object identity.
#[derive(Clone, Copy, Default)]
pub(crate) struct RecoveryError(Option<RecoveryErrorKind>);
impl RecoveryError {
    pub(crate) fn error_text(&self) -> Vec<u8> {
        self.0.expect("unproved uninitialized recovered error").text()
    }
}

// Existing nilness-only plans continue to observe the same boolean.
// A separately sealed callback payload profile may project a known
// runtime error; an ordinary explicit string panic remains nonnil but
// cannot masquerade as a runtime error assertion.
#[derive(Clone, Copy, Default)]
pub(crate) struct RecoveryObservation {
    seen: bool,
    error: Option<RecoveryError>,
}
impl RecoveryObservation {
    pub(crate) fn is_nil(&self) -> bool { !self.seen }
    pub(crate) fn assert_error(&self) -> RecoveryError {
        self.error.expect("unproved recovered runtime error assertion")
    }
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
        let error = known.current.runtime_error_kind().map(|kind| RecoveryError(Some(kind)));
        slot.consumed = known.recovered;
        slot.consumed.push(known.current);
        RecoveryObservation { seen: true, error }
    } else {
        RecoveryObservation::default()
    }
}
pub(crate) fn observe_no_recovery() -> RecoveryObservation {
    RecoveryObservation::default()
}

pub(crate) fn recover_nil_call<R>() -> R {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::NilCallable)))
}
pub(crate) fn recover_nil_pointer_dereference<R>() -> R {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::NilPointerDereference)))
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
// These markers are reachable only at independently checked finite
// dynamic-interface trap sites. The exact concrete Go type spelling
// comes from the checked source proof, not Rust type_name or a catch.
pub(crate) fn recover_interface_assertion(dynamic: &'static str, asserted: &'static str) -> ! {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::InterfaceAssertion { dynamic, asserted })))
}
pub(crate) fn recover_missing_interface_method(dynamic: &'static str, asserted: &'static str, missing: &'static str) -> ! {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::MissingInterfaceMethod { dynamic, asserted, missing })))
}
pub(crate) fn recover_uncomparable_equality(dynamic: &'static str) -> ! {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::UncomparableEquality { dynamic })))
}
pub(crate) fn recover_unhashable_map_key(dynamic: &'static str) -> ! {
    resume_unwind(Box::new(GoLanguagePanic::fresh(GoLanguagePanicKind::UnhashableMapKey { dynamic })))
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

// The first implicit fmt recovery domain contains only an explicit
// checked string panic or a checked integer division/remainder trap.
// There is no ambient recovery context and no fatal panic rendering.
// Propagate every other private or foreign unwind unchanged.
pub(crate) fn catch_fmt_callback(call:&dyn Fn()->Vec<u8>)->Result<Vec<u8>,Vec<u8>> {
    catch_fmt_callback_kind(call,false)
}
pub(crate) fn catch_fmt_pointer_callback(call:&dyn Fn()->Vec<u8>)->Result<Vec<u8>,Vec<u8>> {
    catch_fmt_callback_kind(call,true)
}
fn catch_fmt_callback_kind(call:&dyn Fn()->Vec<u8>,pointer:bool)->Result<Vec<u8>,Vec<u8>> {
    match catch_unwind(AssertUnwindSafe(call)) {
        Ok(bytes)=>Ok(bytes),
        Err(payload)=>match payload.downcast::<GoLanguagePanic>() {
            Ok(marker)=>{
                if !marker.recovered.is_empty(){resume_unwind(marker)}
                match &marker.current {
                    GoLanguagePanicKind::String(bytes)=>Err(bytes.clone()),
                    GoLanguagePanicKind::IntegerDivideByZero=>Err(RecoveryErrorKind::IntegerDivideByZero.text()),
                    GoLanguagePanicKind::NilPointerDereference if pointer=>Err(RecoveryErrorKind::NilPointerDereference.text()),
                    _=>resume_unwind(marker),
                }
            }
            Err(foreign)=>resume_unwind(foreign),
        }
    }
}
