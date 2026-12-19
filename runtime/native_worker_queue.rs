use std::{
    collections::VecDeque,
    sync::{Condvar, Mutex},
};

struct State<T> {
    pending: VecDeque<T>,
    closed: bool,
}

pub(crate) struct Queue<T> {
    cap: usize,
    state: Mutex<State<T>>,
    ready: Condvar,
}

impl<T> Queue<T> {
    pub(crate) fn new(cap: usize) -> Self {
        Self {
            cap,
            state: Mutex::new(State {pending: VecDeque::with_capacity(cap), closed: false}),
            ready: Condvar::new(),
        }
    }

    // Only emitted for proved finite single-phase senders: N total sends
    // per queue against capacity >= N, no sends after closure. This is not
    // the generic Go send path for arbitrary bounded channels.
    pub(crate) fn send_with_proved_room(&self, val: T) {
        let mut state = self.state.lock().expect("queue lock");
        assert!(!state.closed && state.pending.len() < self.cap);
        state.pending.push_back(val);
        drop(state);
        self.ready.notify_one();
    }

    pub(crate) fn recv(&self) -> Option<T> {
        let mut state = self.state.lock().expect("queue lock");
        loop {
            if let Some(item) = state.pending.pop_front() {return Some(item)}
            if state.closed {return None}
            state = self.ready.wait(state).expect("queue wait");
        }
    }

    pub(crate) fn close(&self) {
        let mut state = self.state.lock().expect("queue lock");
        assert!(!state.closed);
        state.closed = true;
        drop(state);
        self.ready.notify_all();
    }
}

#[cfg(test)]
mod tests {
    use super::Queue;
    use std::sync::{Barrier, Mutex};

    #[test]
    fn drains_fifo_before_reporting_close() {
        let q = Queue::new(3);
        for n in [19, -5, 1] {q.send_with_proved_room(n)}
        q.close();
        for n in [19, -5, 1] {assert_eq!(q.recv(), Some(n))}
        assert_eq!(q.recv(), None);
        assert_eq!(q.recv(), None);
    }

    #[test]
    fn wakes_all_consumers_with_no_duplicate_deliveries() {
        for n in [0, 13] {
            let q = Queue::new(13);
            let gate=Barrier::new(5);
            let out=Mutex::new(Vec::new());
            std::thread::scope(|s| {
                for _ in 0..4 {
                    s.spawn(|| {
                        gate.wait();
                        while let Some(i)=q.recv() {out.lock().unwrap().push(i)}
                    });
                }
                gate.wait();
                for i in 0..n {q.send_with_proved_room(i)}
                q.close();
            });
            let mut values=out.into_inner().unwrap(); values.sort_unstable();
            assert_eq!(values,(0..n).collect::<Vec<_>>());
        }
    }
}
