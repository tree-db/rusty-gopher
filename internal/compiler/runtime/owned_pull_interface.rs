use crate::go_closed_any::ScalarAny;
use std::rc::Rc;

type Next = dyn Fn() -> (ScalarAny, bool);

#[derive(Clone, Default)]
pub struct Pull(Option<Rc<Next>>);

impl Pull {
    pub fn own<T: Clone + 'static>(receiver: T, next: fn(T) -> (ScalarAny, bool)) -> Self {
        Self(Some(Rc::new(move || next(receiver.clone()))))
    }

    pub fn next(&self) -> (ScalarAny, bool) {
        (self.0.as_ref().expect("Go nil iterator interface invocation"))()
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub fn into_any(self) -> ScalarAny {
        if self.is_nil() { ScalarAny::Nil } else { ScalarAny::OwnedPull(self) }
    }
}

impl std::fmt::Debug for Pull {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        // Internal data record formatting only, not Go fmt or a public observer.
        f.debug_struct("OwnedPull").field("nil", &self.is_nil()).finish()
    }
}
