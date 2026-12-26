//! Generic opaque local resource identity and scoped owner-state bridge.
//!
//! The source-selected user owns the definition of S and all operations;
//! S need not be Clone, Default, or a representation of a Go struct.
//! The ordinary generated pointer header is still a stable Ptr root.
//! This is not an authorization to copy or project a Go resource value,
//! synthesize a Go error, expose a raw receiver, change its lifetime, or
//! claim arbitrary reentry, concurrency, host-error or panic parity.

#![forbid(unsafe_code)]

use crate::go_memory::Ptr;
use std::cell::RefCell;
use std::rc::Rc;

/// An internal contract fault, not a Go error value.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum LocalResourceFault {
    NilReceiver,
    BusyReceiver,
    Retired,
}

/// Only this internal header is cloneable. All header clones share
/// the same Option<S>; S itself is never copied by the bridge.
pub(crate) struct LocalResourceHeader<S: 'static> {
    owner: Rc<RefCell<Option<S>>>,
}

impl<S: 'static> Clone for LocalResourceHeader<S> {
    fn clone(&self) -> Self {
        Self { owner: self.owner.clone() }
    }
}

pub(crate) type LocalResourceHandle<S: 'static> = Ptr<LocalResourceHeader<S>>;

/// Every successful source-owned construction creates a distinct
/// stable Go pointer root and one independently owned user state.
/// No hidden construction or default initialization of S.
pub(crate) fn new_local_resource<S: 'static>(state: S) -> LocalResourceHandle<S> {
    Ptr::new(LocalResourceHeader {
        owner: Rc::new(RefCell::new(Some(state))),
    })
}

fn owner_of<S: 'static>(
    handle: &LocalResourceHandle<S>,
) -> Result<Rc<RefCell<Option<S>>>, LocalResourceFault> {
    if handle.is_nil() {
        return Err(LocalResourceFault::NilReceiver);
    }
    // The ordinary stable Place load copies only our private header,
    // never S. There is no inner state borrow during this load.
    Ok(handle.deref_place().load().owner)
}

/// Read only the private single-owner retirement discriminant. A
/// missing Go pointer is not the same as a retired nonnil owner, and a
/// conflicting borrow is not proof of either state. No user S is
/// exposed and the temporary borrow ends before returning. The
/// compiler must independently prove the selected source lifecycle
/// field, nil short-circuit, and sequential retirement transition.
pub(crate) fn local_resource_is_retired<S: 'static>(
    handle: &LocalResourceHandle<S>,
) -> Result<bool, LocalResourceFault> {
    let owner = owner_of(handle)?;
    let current = owner.try_borrow().map_err(|_| LocalResourceFault::BusyReceiver)?;
    Ok(current.is_none())
}

/// An ephemeral read-only projection of the *same* owner, not a
/// separately allocated source pointer or a new resource owner. This
/// capability deliberately cannot clone, expose the handle, write or
/// retire state. Only an exact source/IR-proven projected field may
/// enter a generated direct method through the scoped callback.
pub(crate) struct LocalResourceProjectedRef<'a, S: 'static> {
    handle: &'a LocalResourceHandle<S>,
}

impl<S: 'static> LocalResourceProjectedRef<'_, S> {
    pub(crate) fn with_state<R>(
        &self,
        operation: impl for<'b> FnOnce(&'b S) -> R,
    ) -> Result<R, LocalResourceFault> {
        LocalResourceRef { handle: self.handle }.with_state(operation)
    }
}

/// Validate the same live owner, then release the discriminant
/// borrow before calling the explicitly selected generated method.
/// The HRTB prevents the projected reference from escaping in R.
/// The source/IR proof must forbid storing, returning, asynchronously
/// passing or invoking unproved methods through this projection.
pub(crate) fn with_local_resource_projected_ref<S: 'static, R>(
    handle: &LocalResourceHandle<S>,
    invoke: impl for<'a> FnOnce(LocalResourceProjectedRef<'a, S>) -> R,
) -> Result<R, LocalResourceFault> {
    if local_resource_is_retired(handle)? {
        return Err(LocalResourceFault::Retired);
    }
    Ok(invoke(LocalResourceProjectedRef { handle }))
}

/// A scoped view of the actual sampled receiver. No Clone, raw
/// Ptr/Place, RefCell guard, state-owner clone or raw state accessor.
pub(crate) struct LocalResourceRef<'a, S: 'static> {
    handle: &'a LocalResourceHandle<S>,
}

/// The generated bridge binds one explicit hand invocation to the
/// actual sampled receiver. The HRTB prevents the receiver or its
/// borrowed state reference from escaping through R.
pub(crate) fn with_local_resource_ref<S: 'static, R>(
    handle: &LocalResourceHandle<S>,
    invoke: impl for<'a> FnOnce(LocalResourceRef<'a, S>) -> R,
) -> R {
    invoke(LocalResourceRef { handle })
}

impl<S: 'static> LocalResourceRef<'_, S> {
    /// A scoped trusted hand read of the live user state. No reference
    /// or borrow guard tied to this state can be returned in R.
    ///
    /// User Rust is trusted, not sandboxed by crate visibility. The
    /// selected source/hand operation contract must not retain state,
    /// export a cloned interior owner, or invoke generated callbacks
    /// while the state is borrowed. The bridge itself performs no
    /// callback other than this explicit hand state operation.
    pub(crate) fn with_state<R>(
        &self,
        operation: impl for<'b> FnOnce(&'b S) -> R,
    ) -> Result<R, LocalResourceFault> {
        let owner = owner_of(self.handle)?;
        let current = owner.try_borrow().map_err(|_| LocalResourceFault::BusyReceiver)?;
        let state = current.as_ref().ok_or(LocalResourceFault::Retired)?;
        Ok(operation(state))
    }

    /// A scoped trusted hand mutation of the same live user state.
    /// The contract forbids replacing/moving out the complete S or
    /// exporting any interior owner, invoking generated callbacks or
    /// arbitrary destructor/reentrant work under the borrow. This
    /// API is not a general proof about arbitrary user Rust.
    pub(crate) fn with_state_mut<R>(
        &self,
        operation: impl for<'b> FnOnce(&'b mut S) -> R,
    ) -> Result<R, LocalResourceFault> {
        let owner = owner_of(self.handle)?;
        let mut current = owner.try_borrow_mut().map_err(|_| LocalResourceFault::BusyReceiver)?;
        let state = current.as_mut().ok_or(LocalResourceFault::Retired)?;
        Ok(operation(state))
    }
}

/// The explicit generated retirement entry takes actual S from the
/// same live owner, marking every header alias retired. Return the
/// owned state only AFTER the inner borrow has been released. The
/// separate hand retire function, its actual files, and destructors
/// can then run outside the state borrow. A repeat returns None,
/// never a default S or a second retirement of the former owner.
///
/// Only the exact source-bound generated retirement path may invoke
/// this function in an admitted transaction. This does not give a
/// saved/raw/dynamic/unknown receiver or arbitrary escape authority.
pub(crate) fn take_local_resource_state<S: 'static>(
    handle: &LocalResourceHandle<S>,
) -> Result<Option<S>, LocalResourceFault> {
    let owner = owner_of(handle)?;
    let retired = {
        let mut current = owner.try_borrow_mut().map_err(|_| LocalResourceFault::BusyReceiver)?;
        current.take()
    };
    Ok(retired)
}

// Source-level neutral runtime contract unit; no dependency or
// package-shaped resource semantics.
#[cfg(test)]
mod tests {
    use super::*;
    use std::cell::Cell;

    // Intentionally not Clone or Default.
    struct State {
        count: u64,
        drops: Rc<Cell<u64>>,
    }

    impl Drop for State {
        fn drop(&mut self) {
            self.drops.set(self.drops.get() + 1);
        }
    }

    #[test]
    fn distinct_owner_same_alias_and_consumed_nonclone_state() {
        let drops = Rc::new(Cell::new(0));
        let first = new_local_resource(State { count: 3, drops: drops.clone() });
        let alias = first.clone();
        let second = new_local_resource(State { count: 11, drops: drops.clone() });
        assert!(first.same(&alias));
        assert!(!first.same(&second));

        with_local_resource_ref(&first, |receiver| {
            receiver.with_state_mut(|state| state.count += 4).unwrap();
        });
        with_local_resource_ref(&alias, |receiver| {
            assert_eq!(receiver.with_state(|state| state.count).unwrap(), 7);
        });
        with_local_resource_ref(&second, |receiver| {
            assert_eq!(receiver.with_state(|state| state.count).unwrap(), 11);
        });
        let retired = take_local_resource_state(&alias).unwrap().unwrap();
        assert_eq!(retired.count, 7);
        assert_eq!(drops.get(), 0);
        assert!(take_local_resource_state(&first).unwrap().is_none());
        drop(retired);
        assert_eq!(drops.get(), 1);
        let remaining = take_local_resource_state(&second).unwrap().unwrap();
        assert_eq!(remaining.count, 11);
        drop(remaining);
        assert_eq!(drops.get(), 2);
    }
    #[test]
    fn projected_owner_discriminant_distinguishes_nil_busy_and_retired() {
        let drops = Rc::new(Cell::new(0));
        let owner = new_local_resource(State { count: 9, drops: drops.clone() });
        let alias = owner.clone();
        let unrelated = new_local_resource(State { count: 17, drops: drops.clone() });
        let nil: LocalResourceHandle<State> = Default::default();
        assert_eq!(local_resource_is_retired(&nil), Err(LocalResourceFault::NilReceiver));
        assert_eq!(local_resource_is_retired(&owner), Ok(false));
        assert_eq!(local_resource_is_retired(&alias), Ok(false));
        assert_eq!(with_local_resource_projected_ref(&nil, |_| 0), Err(LocalResourceFault::NilReceiver));
        assert_eq!(with_local_resource_projected_ref(&alias, |view| view.with_state(|s| s.count)), Ok(Ok(9)));
        assert_eq!(with_local_resource_projected_ref(&unrelated, |view| view.with_state(|s| s.count)), Ok(Ok(17)));

        with_local_resource_ref(&owner, |receiver| {
            receiver.with_state_mut(|state| {
                assert_eq!(local_resource_is_retired(&alias), Err(LocalResourceFault::BusyReceiver));
                assert_eq!(with_local_resource_projected_ref(&alias, |_| 0), Err(LocalResourceFault::BusyReceiver));
                state.count += 1;
            }).unwrap();
        });
        assert_eq!(with_local_resource_projected_ref(&alias, |view| view.with_state(|s| s.count)), Ok(Ok(10)));
        let retired = take_local_resource_state(&owner).unwrap().unwrap();
        assert_eq!(local_resource_is_retired(&alias), Ok(true));
        assert_eq!(with_local_resource_projected_ref(&alias, |_| 0), Err(LocalResourceFault::Retired));
        assert_eq!(local_resource_is_retired(&unrelated), Ok(false));
        assert!(take_local_resource_state(&alias).unwrap().is_none());
        drop(retired);
        assert_eq!(drops.get(), 1);
    }

}
