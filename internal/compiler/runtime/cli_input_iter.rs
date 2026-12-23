use crate::go_closed_any::ScalarAny;
use crate::go_error::GoError;
use crate::go_owned_pull::Pull;
use crate::go_ptr::Ptr;
use crate::go_string::Str;
use std::rc::Rc;

struct Live {
    pull: Pull,
    name: Box<dyn Fn() -> Str>,
    close: Box<dyn Fn() -> GoError>,
}

#[derive(Clone, Default)]
pub(crate) struct InputIter(Option<Rc<Live>>);

impl InputIter {
    pub(crate) fn own<T: 'static>(
        owner: Ptr<T>,
        next: fn(Ptr<T>) -> (ScalarAny, bool),
        name: fn(Ptr<T>) -> Str,
        close: fn(Ptr<T>) -> GoError,
    ) -> Self {
        let pull = Pull::own(owner.clone(), next);
        let named = owner.clone();
        Self(Some(Rc::new(Live {
            pull,
            name: Box::new(move || name(named.clone())),
            close: Box::new(move || close(owner.clone())),
        })))
    }

    pub(crate) fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    fn live(&self) -> &Live {
        self.0.as_deref().expect("Go nil inputIter invocation")
    }

    pub(crate) fn next(&self) -> (ScalarAny, bool) {
        self.live().pull.next()
    }

    pub(crate) fn name(&self) -> Str {
        (self.live().name)()
    }

    pub(crate) fn close(&self) -> GoError {
        (self.live().close)()
    }

    // Upcasting an existing interface neither creates a new iterator
    // nor snapshots a child/filename. Both views replay the same actual
    // Next owner, and a typed nil pointer remains a non-nil interface.
    pub(crate) fn as_pull(&self) -> Pull {
        match &self.0 {
            Some(live) => live.pull.clone(),
            None => Pull::default(),
        }
    }
}

impl std::fmt::Debug for InputIter {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("InputIter").field("nil", &self.is_nil()).finish()
    }
}
