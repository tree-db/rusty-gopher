// Typed Go function values. A/R are exact translated argument/result
// tuples (unit for absence). Non-nil values retain one callable and its
// captured shared-slot handles. No equality implementation: Go function
// values are comparable only to nil.
// This sequential implementation uses reference counting, not Go's
// tracing collector. A Func retaining a shared Place that stores that
// same callable may form an unreachable Rc cycle. Keep both semantic
// ownership edges: weakening either in general would invalidate escaped
// functions or variables. Cyclic reclamation/finalizer parity is not yet
// provided by this runtime.
use std::fmt;
use std::rc::Rc;

enum Target<A, R> {
    Local(Rc<dyn Fn(A) -> R>),
    Direct(fn(A) -> R),
}

pub struct Func<A, R> {
    target: Option<Target<A, R>>,
}

impl<A, R> Clone for Func<A, R> {
    fn clone(&self) -> Self {
        Self { target: self.target.as_ref().map(|target| match target {
            Target::Local(f) => Target::Local(f.clone()),
            Target::Direct(f) => Target::Direct(*f),
        }) }
    }
}

impl<A, R> Default for Func<A, R> {
    fn default() -> Self {
        Self { target: None }
    }
}

impl<A, R> fmt::Debug for Func<A, R> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        if self.is_nil() {
            f.write_str("Func(nil)")
        } else {
            f.write_str("Func(non-nil)")
        }
    }
}

impl<A, R> Func<A, R> {
    pub fn new(f: impl Fn(A) -> R + 'static) -> Self {
        Self { target: Some(Target::Local(Rc::new(f))) }
    }

    /// A checked receiverless generated function with no environment.
    /// A bare function pointer may be sampled on the caller thread; the
    /// surrounding Func, which can retain Rc state, never crosses a thread.
    pub fn direct(f: fn(A) -> R) -> Self {
        Self { target: Some(Target::Direct(f)) }
    }

    pub fn direct_target(&self) -> Option<fn(A) -> R> {
        match &self.target {
            Some(Target::Direct(f)) => Some(*f),
            _ => None,
        }
    }

    pub fn is_nil(&self) -> bool {
        self.target.is_none()
    }

    // The generic control/runtime owner supplies the exact nil-function
    // panic thunk, including the real Go recover behavior where admitted.
    // The callable's Rc is cloned before invocation, so recursion can
    // call through the same captured mutable variable without retaining
    // a borrow of that variable or its containing record during effects.
    pub fn call_or(&self, args: A, on_nil: impl FnOnce() -> R) -> R {
        match Self::clone(self).target {
            Some(Target::Local(f)) => f(args),
            Some(Target::Direct(f)) => f(args),
            None => on_nil(),
        }
    }
}

// This is an explicit diverging marker, not a fabricated zero return.
// The generic Go panic/recover authority must replace/recognize this
// marker before claiming observable recovered-panic parity.
#[derive(Debug)]
pub struct NilFunctionCall;
pub fn nil_call<R>() -> R {
    std::panic::panic_any(NilFunctionCall)
}

// A range-function iterator invokes one synchronous callback for each
// actual yield. Do not collect its values or run the loop independently
// of the producer. These states are retained by any copied yield Func,
// so calling a yield after break/iterator completion cannot resume it.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum RangeState { Ready, Active, Stop, Returned }
#[derive(Debug)]
pub enum RangeFunctionFault { ReentrantYield, YieldAfterStop, YieldAfterReturn, BodyPanicRecovered }

pub fn range_run<A: 'static>(iterator: Func<(Func<A, bool>,), ()>, body: Func<A, bool>) {
    use std::cell::Cell;
    let state = Rc::new(Cell::new(RangeState::Ready));
    let shared = state.clone();
    let yield_value = Func::new(move |args: A| {
        match shared.get() {
            RangeState::Ready => shared.set(RangeState::Active),
            RangeState::Active => std::panic::panic_any(RangeFunctionFault::ReentrantYield),
            RangeState::Stop => std::panic::panic_any(RangeFunctionFault::YieldAfterStop),
            RangeState::Returned => std::panic::panic_any(RangeFunctionFault::YieldAfterReturn),
        }
        let again = body.call_or(args, nil_call);
        shared.set(if again { RangeState::Ready } else { RangeState::Stop });
        again
    });
    iterator.call_or((yield_value,), nil_call);
    match state.get() {
        RangeState::Ready | RangeState::Stop => state.set(RangeState::Returned),
        // Iterator returned after intercepting a loop-body panic.
        // The full shared Go panic/recover layer will classify this
        // marker; it is not silently treated as successful completion.
        RangeState::Active => std::panic::panic_any(RangeFunctionFault::BodyPanicRecovered),
        RangeState::Returned => unreachable!("range invocation already returned"),
    }
}
