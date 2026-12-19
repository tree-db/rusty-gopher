package compiler

const modernTimeoutRuntime = `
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
`
