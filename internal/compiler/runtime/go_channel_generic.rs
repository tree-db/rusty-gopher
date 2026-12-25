// Ordinary Go channel header and shared state. Future OS-thread
// invocations can send Chan<T> precisely when T is Send; no unsafe or
// blanket Send assertion for the separate Rc-based Go memory runtime.
//
#![allow(dead_code)]

use std::collections::VecDeque;
use std::sync::{Arc, Condvar, Mutex, MutexGuard};
use std::sync::atomic::{AtomicBool, Ordering};

struct Pending<T> {
    value: T,
    accepted: Arc<AtomicBool>,
}

struct State<T> {
    buffered: VecDeque<T>,
    pending: VecDeque<Pending<T>>,
    waiting_buffered_senders: usize,
    waiting_receivers: usize,
    closed: bool,
}

struct Shared<T> {
    capacity: usize,
    state: Mutex<State<T>>,
    changed: Condvar,
}

impl<T> Shared<T> {
    fn lock(&self) -> MutexGuard<'_, State<T>> {
        self.state.lock().unwrap_or_else(|poison| poison.into_inner())
    }

    fn wait<'a>(&'a self, state: MutexGuard<'a, State<T>>) -> MutexGuard<'a, State<T>> {
        self.changed.wait(state).unwrap_or_else(|poison| poison.into_inner())
    }
}

/// Nil or a shared Go channel identity. The queue and logical capacity
/// remain distinct even when T is zero-sized and Rust needs no storage
/// for the elements themselves.
pub struct Chan<T>(Option<Arc<Shared<T>>>);

impl<T> Clone for Chan<T> {
    fn clone(&self) -> Self { Self(self.0.clone()) }
}

impl<T> Default for Chan<T> {
    fn default() -> Self { Self(None) }
}

impl<T> Chan<T> {
    pub fn make(capacity: i64) -> Self {
        let capacity = usize::try_from(capacity).expect("makechan: size out of range");
        let mut buffered = VecDeque::new();
        buffered.try_reserve_exact(capacity).expect("makechan: size out of range");
        Self(Some(Arc::new(Shared {
            capacity,
            state: Mutex::new(State { buffered, pending: VecDeque::new(), waiting_buffered_senders: 0, waiting_receivers: 0, closed: false }),
            changed: Condvar::new(),
        })))
    }

    pub fn is_nil(&self) -> bool { self.0.is_none() }

    pub fn same(&self, other: &Self) -> bool {
        match (&self.0, &other.0) {
            (None, None) => true,
            (Some(a), Some(b)) => Arc::ptr_eq(a, b),
            _ => false,
        }
    }

    pub fn len(&self) -> i64 {
        self.0.as_ref().map_or(0, |shared| {
            i64::try_from(shared.lock().buffered.len()).expect("Go channel length overflow")
        })
    }

    pub fn cap(&self) -> i64 {
        self.0.as_ref().map_or(0, |shared| {
            i64::try_from(shared.capacity).expect("Go channel capacity overflow")
        })
    }

    /// Close leaves buffered values for future receives. An unpaired
    /// waiting send is woken to panic; a send already accepted by a
    /// receiver remains successful even if close follows it.
    pub fn close(&self) {
        let shared = self.0.as_ref().expect("close of nil channel");
        let mut state = shared.lock();
        if state.closed {
            drop(state);
            panic!("close of closed channel");
        }
        state.closed = true;
        let pending = std::mem::take(&mut state.pending);
        shared.changed.notify_all();
        drop(state);
        // Drop moved values after releasing the channel lock.
        drop(pending);
    }

    /// Real blocking transfer, including synchronous rendezvous.
    /// No scheduler-wide deadlock detection is claimed in this runtime.
    pub fn send(&self, value: T) {
        let Some(shared) = &self.0 else {
            // Nil channels cannot become non-nil through an alias of a
            // sampled nil header. A Go runtime may terminate all blocked
            // goroutines; this local blocking primitive does not decide it.
            loop { std::thread::park(); }
        };
        let mut state = shared.lock();
        if shared.capacity == 0 {
            if state.closed {
                drop(state);
                panic!("send on closed channel");
            }
            let accepted = Arc::new(AtomicBool::new(false));
            state.pending.push_back(Pending { value, accepted: accepted.clone() });
            shared.changed.notify_all();
            loop {
                if accepted.load(Ordering::Acquire) { return; }
                if state.closed {
                    drop(state);
                    panic!("send on closed channel");
                }
                state = shared.wait(state);
            }
        }
        loop {
            if state.closed {
                drop(state);
                panic!("send on closed channel");
            }
            if state.buffered.len() < shared.capacity {
                state.buffered.push_back(value);
                shared.changed.notify_all();
                return;
            }
            state.waiting_buffered_senders += 1;
            state = shared.wait(state);
            state.waiting_buffered_senders -= 1;
        }
    }

    /// These readiness-only probes are used by the sole-source-thread
    /// select compiler scope. They do not reserve an operation and must
    /// not be used for concurrent multi-channel selection.
    pub fn select_ready_send(&self) -> bool {
        let Some(shared) = &self.0 else { return false; };
        let state = shared.lock();
        state.closed || (shared.capacity != 0 && state.buffered.len() < shared.capacity)
    }
    pub fn select_ready_recv(&self) -> bool {
        let Some(shared) = &self.0 else { return false; };
        let state = shared.lock();
        state.closed || !state.buffered.is_empty() || !state.pending.is_empty()
    }

    #[cfg(test)]
    pub(crate) fn waiting_counts(&self) -> (usize, usize, usize) {
        let state = self.0.as_ref().expect("test requires channel").lock();
        (state.pending.len(), state.waiting_buffered_senders, state.waiting_receivers)
    }
}

impl<T> Chan<T> {
    /// The backend supplies the checked Go zero-value constructor.
    /// It is invoked only after a closed, drained receive, outside
    /// the channel lock; no arbitrary callback executes under the lock.
    pub fn recv_with(&self, zero: impl FnOnce() -> T) -> (T, bool) {
        let Some(shared) = &self.0 else { loop { std::thread::park(); } };
        let mut state = shared.lock();
        loop {
            if let Some(value) = state.buffered.pop_front() {
                shared.changed.notify_all();
                return (value, true);
            }
            if let Some(pending) = state.pending.pop_front() {
                pending.accepted.store(true, Ordering::Release);
                shared.changed.notify_all();
                return (pending.value, true);
            }
            if state.closed {
                drop(state);
                return (zero(), false);
            }
            state.waiting_receivers += 1;
            state = shared.wait(state);
            state.waiting_receivers -= 1;
        }
    }
}

/// Uniformly sample one of the ready cases, not a circular first-ready
/// probe (which biases sparse ready sets). The platform random hash seed
/// supplies fresh pseudorandomness and rejection removes modulo bias.
pub fn select_ready_case(ready: &[bool]) -> i64 {
    use std::hash::{BuildHasher, Hasher};
    let count = ready.iter().filter(|&&r| r).count() as u64;
    if count == 0 { return -1; }
    let random = std::collections::hash_map::RandomState::new();
    let threshold = count.wrapping_neg() % count;
    let mut attempt = 0u64;
    let selected = loop {
        let mut hash = random.build_hasher();
        hash.write_u64(attempt);
        let value = hash.finish();
        if value >= threshold { break (value % count) as usize; }
        attempt = attempt.wrapping_add(1);
    };
    ready.iter().enumerate().filter(|(_, r)| **r).nth(selected)
        .map(|(i, _)| i64::try_from(i).expect("select case index overflow"))
        .expect("selected ready case")
}

impl<T: Default> Chan<T> {
    pub fn recv(&self) -> (T, bool) { self.recv_with(T::default) }
}

impl<T> PartialEq for Chan<T> {
    fn eq(&self, other: &Self) -> bool { self.same(other) }
}
impl<T> Eq for Chan<T> {}
impl<T> std::hash::Hash for Chan<T> {
    fn hash<H: std::hash::Hasher>(&self, state: &mut H) {
        match &self.0 {
            None => std::hash::Hash::hash(&0u8, state),
            Some(shared) => {
                std::hash::Hash::hash(&1u8, state);
                std::hash::Hash::hash(&Arc::as_ptr(shared), state);
            }
        }
    }
}
