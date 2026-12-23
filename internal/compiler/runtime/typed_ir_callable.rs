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

pub struct Func<A, R> {
    target: Option<Rc<dyn Fn(A) -> R>>,
}

impl<A, R> Clone for Func<A, R> {
    fn clone(&self) -> Self {
        Self { target: self.target.clone() }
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
        Self { target: Some(Rc::new(f)) }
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
        match self.target.clone() {
            Some(f) => f(args),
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
