
use crate::go_closed_any::ScalarAny;

use std::rc::Rc;

#[derive(Clone, Default)]
pub(crate) struct AnyErrorPull(Option<Rc<dyn Fn() -> (ScalarAny, GError)>>);

impl AnyErrorPull {
    pub(crate) fn from_numbered(decoder: NumberedDecoder) -> Self {
        Self(Some(Rc::new(move || {
            // Go makes fresh zero named results on each invocation. The
            // decoder/persistent Reader is captured once by pointer.
            let mut value = ScalarAny::default();
            let error = decoder.decode_into(&mut value);
            (value, error)
        })))
    }

    pub(crate) fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub(crate) fn call(&self) -> (ScalarAny, GError) {
        (self.0.as_ref().expect("nil Go function value"))()
    }
}

impl std::fmt::Debug for AnyErrorPull {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("AnyErrorPull").field("present", &self.0.is_some()).finish()
    }
}
