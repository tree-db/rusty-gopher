//! Native ownership of the selected sync startup effects.
//! The compiler must prove every selected represented caller before an
//! ordinary source package can acquire this owner. The initial installed
//! caller is the existing checked WaitGroup path only.
//
// No Go heap or collector is installed by this module. Only a runtime
// event that actually owns cleanup may invoke the registered callback.

use std::sync::{Arc, Mutex, OnceLock};

type Cleanup = Arc<dyn Fn() + Send + Sync + 'static>;

#[derive(Debug, PartialEq, Eq)]
pub enum StartupError {
    NotifyListLayoutMismatch,
    DuplicateStartup,
    DuplicatePoolOwner,
    MissingStartup,
}

// A non-cloning owner identity is separate from every sampled handle.
pub struct PoolCleanupOwner {
    identity: u64,
    callback: Cleanup,
}

impl PoolCleanupOwner {
    pub fn new(identity: u64, callback: Cleanup) -> Self {
        Self { identity, callback }
    }
}

struct State {
    callback: Option<fn(&SyncStartup)>,
    ready: bool,
    pools: Vec<PoolCleanupOwner>,
}

pub struct SyncStartup {
    state: Mutex<State>,
}

impl SyncStartup {
    pub const fn new() -> Self {
        Self { state: Mutex::new(State { callback: None, ready: false, pools: Vec::new() }) }
    }

    // These sizes must derive independently from the actual selected
    // Go source and runtime layouts. Neither is the Rust host struct size.
    pub fn start(&self, source_notify_size: usize, runtime_notify_size: usize)
        -> Result<(), StartupError>
    {
        let mut state = self.state.lock().expect("sync startup monitor poisoned");
        if state.callback.is_some() {
            return Err(StartupError::DuplicateStartup);
        }
        // Selected Go source order: pool.go registration precedes runtime.go size check.
        // A failed startup is terminal; it must not become a retryable clean state.
        state.callback = Some(Self::cleanup_pools);
        if source_notify_size != runtime_notify_size {
            return Err(StartupError::NotifyListLayoutMismatch);
        }
        state.ready = true;
        Ok(())
    }

    // Each admitted represented operation must observe completed startup.
    // The actual generated application fails immediately if the scheduler
    // did not execute the checked registration and size comparison.
    pub fn require_ready(&self) -> Result<(), StartupError> {
        let state = self.state.lock().expect("sync startup monitor poisoned");
        if !state.ready || state.callback.is_none() {
            return Err(StartupError::MissingStartup);
        }
        Ok(())
    }

    // Only a physically represented pool owner can register work.
    // Nothing here authorizes a compiler to invent a pool identity.
    pub fn register_pool(&self, owner: PoolCleanupOwner) -> Result<(), StartupError> {
        let mut state = self.state.lock().expect("sync startup monitor poisoned");
        if !state.ready {
            return Err(StartupError::MissingStartup);
        }
        if state.pools.iter().any(|p| p.identity == owner.identity) {
            return Err(StartupError::DuplicatePoolOwner);
        }
        state.pools.push(owner);
        Ok(())
    }

    // The callback snapshot is taken under the monitor, not executed
    // while the monitor is held. Actual provider collector ownership
    // must establish the event's admissible synchronization semantics.
    fn cleanup_pools(&self) {
        let callbacks: Vec<Cleanup> = {
            let state = self.state.lock().expect("sync startup monitor poisoned");
            state.pools.iter().map(|p| Arc::clone(&p.callback)).collect()
        };
        for callback in callbacks {
            callback();
        }
    }

    // Explicit collector boundary only; not a synthetic GC trigger.
    pub fn invoke_registered_cleanup(&self) -> Result<(), StartupError> {
        let callback = {
            let state = self.state.lock().expect("sync startup monitor poisoned");
            if !state.ready { return Err(StartupError::MissingStartup); }
            state.callback.ok_or(StartupError::MissingStartup)?
        };
        callback(self);
        Ok(())
    }
}

pub fn ordinary_sync_startup() -> &'static SyncStartup {
    static STARTUP: OnceLock<SyncStartup> = OnceLock::new();
    STARTUP.get_or_init(SyncStartup::new)
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicUsize, Ordering};

    #[test]
    fn source_runtime_size_and_once_are_independent() {
        let owner = SyncStartup::new();
        assert_eq!(owner.require_ready(), Err(StartupError::MissingStartup));
        assert_eq!(owner.invoke_registered_cleanup(), Err(StartupError::MissingStartup));
        assert_eq!(owner.start(32, 24), Err(StartupError::NotifyListLayoutMismatch));
        assert_eq!(owner.invoke_registered_cleanup(), Err(StartupError::MissingStartup));
        assert_eq!(owner.start(32, 32), Err(StartupError::DuplicateStartup));
        let owner = SyncStartup::new();
        assert_eq!(owner.start(32, 32), Ok(()));
        assert_eq!(owner.require_ready(), Ok(()));
        assert_eq!(owner.invoke_registered_cleanup(), Ok(()));
        assert_eq!(owner.start(32, 32), Err(StartupError::DuplicateStartup));
    }

    #[test]
    fn exact_owner_callbacks_execute_and_duplicate_is_refused() {
        let owner = SyncStartup::new();
        let counter = Arc::new(AtomicUsize::new(0));
        let c = Arc::clone(&counter);
        let callback: Cleanup = Arc::new(move || { c.fetch_add(1, Ordering::SeqCst); });
        assert_eq!(owner.register_pool(PoolCleanupOwner::new(7, Arc::clone(&callback))),
            Err(StartupError::MissingStartup));
        owner.start(32, 32).unwrap();
        owner.register_pool(PoolCleanupOwner::new(7, Arc::clone(&callback))).unwrap();
        assert_eq!(owner.register_pool(PoolCleanupOwner::new(7, Arc::clone(&callback))),
            Err(StartupError::DuplicatePoolOwner));
        owner.register_pool(PoolCleanupOwner::new(8, callback)).unwrap();
        assert_eq!(counter.load(Ordering::SeqCst), 0);
        owner.invoke_registered_cleanup().unwrap();
        assert_eq!(counter.load(Ordering::SeqCst), 2);
        owner.invoke_registered_cleanup().unwrap();
        assert_eq!(counter.load(Ordering::SeqCst), 4);
    }
}
