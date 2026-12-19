// Isolated runtime for a proved closed modern Go timer demo.
use std::collections::hash_map::RandomState;
use std::hash::{BuildHasher, Hasher};
use std::sync::{Arc, Condvar, Mutex};
use std::time::{Duration, Instant};

#[derive(Clone, Copy)]
enum Timer {
    Pending(Instant),
    Consumed,
    Stopped,
}

#[derive(Default)]
struct State {
    shutting_down: bool,
    timers: Vec<Timer>,
    // The planned source graph proves each of these buffers is empty
    // before exactly one producer send, and has no observable close.
    buffers: Vec<Option<Vec<u8>>>,
}

#[derive(Default)]
struct Shared {
    state: Mutex<State>,
    wake: Condvar,
}

#[derive(Clone, Default)]
pub struct Hub(Arc<Shared>);

// Owner exists only on the source main path. Do not use Drop as Go
// Timer.Stop or channel close: shutdown is an internal run boundary.
#[derive(Default)]
pub struct MainOwner(pub Hub);

impl Drop for MainOwner {
    fn drop(&mut self) {
        let mut s = self.0.0.state.lock().unwrap();
        s.shutting_down = true;
        self.0.0.wake.notify_all();
    }
}

pub enum Selected {
    Data(Vec<u8>),
    Deadline,
}

impl Hub {
    pub fn only_while_running(&self, effect: impl FnOnce()) {
        // An effect can block on stdout. Go main does not join that
        // detached goroutine; never hold the run-state lock while it runs.
        let running = !self.0.state.lock().unwrap().shutting_down;
        if running { effect(); }
    }


    pub fn timer(&self, d: Duration) -> usize {
        self.timer_at(Instant::now().checked_add(d).expect("proved timer duration"))
    }

    fn timer_at(&self, ready_at: Instant) -> usize {
        let mut s = self.0.state.lock().unwrap();
        let i = s.timers.len();
        s.timers.push(Timer::Pending(ready_at));
        i
    }

    pub fn buffered(&self) -> usize {
        let mut s = self.0.state.lock().unwrap();
        let i = s.buffers.len();
        s.buffers.push(None);
        i
    }

    pub fn send(&self, id: usize, payload: Vec<u8>) -> bool {
        let mut s = self.0.state.lock().unwrap();
        if s.shutting_down {
            return false;
        }
        assert!(s.buffers[id].is_none(), "violated single-send proof");
        s.buffers[id] = Some(payload);
        self.0.wake.notify_all();
        true
    }

    pub fn stop(&self, id: usize) -> bool {
        let mut s = self.0.state.lock().unwrap();
        let changed = matches!(s.timers[id], Timer::Pending(_));
        if changed {
            s.timers[id] = Timer::Stopped;
            self.0.wake.notify_all();
        }
        changed
    }

    // Returns false only for the hidden run boundary, not for Stop.
    // A user-visible receive after Stop continues to wait.
    pub fn take_timer(&self, id: usize) -> bool {
        matches!(self.wait_select(id, None, || false), Some(Selected::Deadline))
    }

    pub fn data_or_timeout(&self, timer: usize, buffer: usize) -> Option<Selected> {
        self.wait_select(timer, Some(buffer), || {
            // Both alternatives remain eligible under a tie. The source
            // qualification asserts admissible traces, not RNG equivalence.
            RandomState::new().build_hasher().finish() & 1 == 0
        })
    }

    fn wait_select(
        &self,
        timer: usize,
        buffer: Option<usize>,
        mut prefer_timer: impl FnMut() -> bool,
    ) -> Option<Selected> {
        let mut s = self.0.state.lock().unwrap();
        loop {
            if s.shutting_down {
                return None;
            }
            let now = Instant::now();
            let deadline = match s.timers[timer] {
                Timer::Pending(d) => Some(d),
                _ => None,
            };
            let ready = deadline.is_some_and(|deadline| deadline <= now);
            let has_data = buffer.is_some_and(|id| s.buffers[id].is_some());
            if ready && (!has_data || prefer_timer()) {
                s.timers[timer] = Timer::Consumed;
                return Some(Selected::Deadline);
            }
            if has_data {
                return Some(Selected::Data(s.buffers[buffer.unwrap()].take().unwrap()));
            }
            s = if let Some(deadline) = deadline {
                self.0.wake.wait_timeout(s, deadline.saturating_duration_since(now)).unwrap().0
            } else {
                self.0.wake.wait(s).unwrap()
            };
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn owner_drop_does_not_wait_for_a_running_effect() {
        let owner = MainOwner::default();
        let hub = owner.0.clone();
        let (started_tx, started_rx) = std::sync::mpsc::channel();
        let (release_tx, release_rx) = std::sync::mpsc::channel();
        let (dropped_tx, dropped_rx) = std::sync::mpsc::channel();
        let worker = std::thread::spawn(move || hub.only_while_running(|| {
            started_tx.send(()).unwrap();
            release_rx.recv().unwrap();
        }));
        started_rx.recv().unwrap();
        let dropper = std::thread::spawn(move || {
            drop(owner);
            dropped_tx.send(()).unwrap();
        });
        let dropped_before_release = dropped_rx.recv_timeout(Duration::from_secs(2)).is_ok();
        release_tx.send(()).unwrap();
        worker.join().unwrap();
        dropper.join().unwrap();
        assert!(dropped_before_release, "owner drop waited for a detached effect");
    }

    #[test]
    fn pending_after_deadline_is_stoppable_until_consumed() {
        let main = MainOwner::default();
        let pending = main.0.timer_at(Instant::now());
        let live = main.0.timer_at(Instant::now());
        assert!(main.0.stop(pending));
        assert!(!main.0.stop(pending));
        assert!(main.0.take_timer(live));
        assert!(!main.0.stop(live));
        let worker = main.0.clone();
        drop(main);
        assert!(!worker.take_timer(pending));
    }

    #[test]
    fn each_tied_alternative_is_possible_without_consuming_the_loser() {
        let main = MainOwner::default();
        let id = main.0.buffered();
        let t = main.0.timer_at(Instant::now());
        assert!(main.0.send(id, vec![0, 255]));
        assert!(matches!(main.0.wait_select(t, Some(id), || true), Some(Selected::Deadline)));
        let second = main.0.timer_at(Instant::now());
        match main.0.wait_select(second, Some(id), || false) {
            Some(Selected::Data(bytes)) => assert_eq!(bytes, vec![0, 255]),
            _ => panic!("previous losing data disappeared"),
        }
        assert!(main.0.stop(second));
    }
}

pub fn require_modern_runtime() {
    let Some(raw) = std::env::var_os("GODEBUG") else { return; };
    let modern = raw.to_str().is_some_and(|raw| {
        raw.split(',').filter_map(|x| x.split_once('='))
            .filter(|(k,_)| *k == "asynctimerchan")
            .last().is_none_or(|(_, value)| value == "0")
    });
    if !modern {
        eprintln!("unsupported legacy Go timer mode; this executable implements synchronous Go 1.26.3 timers only");
        std::process::exit(2);
    }
}

// These races are distinct from NewTimer.Stop. The typed closure has
// one cap-1 send and one time.After event, no aliases and no close.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum TimeoutArm { Data, Deadline }

#[derive(Default)]
struct TimeoutState {
    waiting: bool,
    winner: Option<TimeoutArm>,
    data: Option<&'static [u8]>,
    closed: bool,
}

impl TimeoutState {
    fn publish(&mut self, arm: TimeoutArm) {
        if self.waiting && self.winner.is_none() && !self.closed {
            self.winner = Some(arm);
        }
    }

    fn choose_or_register(&mut self, deadline_ready: bool, prefer_deadline: bool) {
        assert!(!self.waiting && self.winner.is_none() && !self.closed);
        self.winner = match (self.data.is_some(), deadline_ready) {
            (true, true) if prefer_deadline => Some(TimeoutArm::Deadline),
            (true, _) => Some(TimeoutArm::Data),
            (false, true) => Some(TimeoutArm::Deadline),
            (false, false) => None,
        };
        self.waiting = self.winner.is_none();
    }

    fn put(&mut self, bytes: &'static [u8]) {
        assert!(self.data.is_none(), "violated the one-send proof");
        self.data = Some(bytes);
        self.publish(TimeoutArm::Data);
    }

    fn take(&mut self) -> TimeoutResult {
        match self.winner.expect("registered select never woke before commit") {
            TimeoutArm::Data => TimeoutResult::Data(self.data.take().expect("missing selected data")),
            TimeoutArm::Deadline => TimeoutResult::Expired,
        }
    }
}

enum TimeoutResult { Data(&'static [u8]), Expired }

#[derive(Default)]
struct TimeoutShared {
    state: Mutex<TimeoutState>,
    wake: Condvar,
}

#[derive(Default)]
struct TimeoutOwner(Arc<TimeoutShared>);

impl Drop for TimeoutOwner {
    fn drop(&mut self) {
        self.0.state.lock().unwrap().closed = true;
        self.0.wake.notify_all();
    }
}

impl TimeoutShared {
    fn wait_for_delivery(&self, deadline: Instant) {
        let mut s = self.state.lock().unwrap();
        while !s.closed && s.winner.is_none() {
            let now = Instant::now();
            if now >= deadline {
                // If main has not yet registered, a subsequent entry
                // will poll its own deadline and data together.
                s.publish(TimeoutArm::Deadline);
                self.wake.notify_all();
                break;
            }
            let (next, _) = self.wake.wait_timeout(s, deadline.saturating_duration_since(now)).unwrap();
            s = next;
        }
    }

    fn take_or_wait(&self, deadline: Instant) -> TimeoutResult {
        let mut s = self.state.lock().unwrap();
        let tie: bool = RandomState::new().build_hasher().finish() & 1 == 0;
        s.choose_or_register(Instant::now() >= deadline, tie);
        while s.winner.is_none() {
            s = self.wake.wait(s).unwrap();
        }
        s.take()
    }
}

pub fn run_timeout(sleep: u64, after: u64, data: &'static [u8], expired: &'static [u8]) {
    let owner = TimeoutOwner::default();
    let sender = owner.0.clone();
    std::thread::spawn(move || {
        std::thread::sleep(Duration::from_nanos(sleep));
        sender.state.lock().unwrap().put(data);
        sender.wake.notify_all();
    });
    let deadline = Instant::now().checked_add(Duration::from_nanos(after)).expect("proved timeout duration");
    let timer = owner.0.clone();
    std::thread::spawn(move || timer.wait_for_delivery(deadline));
    let bytes = match owner.0.take_or_wait(deadline) {
        TimeoutResult::Data(data) => data,
        TimeoutResult::Expired => expired,
    };
    // Main performs the only source stdout effect, after the lock is released.
    use std::io::Write as _;
    let mut stdout = std::io::stdout().lock();
    let _ = stdout.write_all(bytes);
    let _ = stdout.flush();
}

#[cfg(test)]
mod timeout_tests {
    use super::*;

    #[test]
    fn ready_entry_arbitrates_both_ways_without_consuming_loser() {
        let mut s = TimeoutState::default();
        s.put(b"raw\xff");
        s.choose_or_register(true, true);
        assert!(matches!(s.take(), TimeoutResult::Expired));
        assert_eq!(s.data, Some(b"raw\xff".as_slice()));
        let mut s = TimeoutState::default();
        s.put(b"other");
        s.choose_or_register(true, false);
        assert!(matches!(s.take(), TimeoutResult::Data(b"other")));
    }

    #[test]
    fn registered_first_delivery_is_not_overwritten() {
        let mut s = TimeoutState::default();
        s.choose_or_register(false, false);
        s.publish(TimeoutArm::Deadline);
        s.put(b"late\0");
        assert!(matches!(s.take(), TimeoutResult::Expired));
        assert_eq!(s.data, Some(b"late\0".as_slice()));
        let mut s = TimeoutState::default();
        s.choose_or_register(false, false);
        s.put(b"first");
        s.publish(TimeoutArm::Deadline);
        assert!(matches!(s.take(), TimeoutResult::Data(b"first")));
    }

    #[test]
    fn dropping_owner_cancels_only_hidden_timer_work() {
        let owner = TimeoutOwner::default();
        let worker = owner.0.clone();
        let child = std::thread::spawn(move || {
            worker.wait_for_delivery(Instant::now() + Duration::from_secs(5));
        });
        drop(owner);
        child.join().unwrap();
    }
}
