use std::{
    collections::{HashMap, VecDeque, hash_map::RandomState},
    hash::BuildHasher,
    io::{self, Write},
    sync::{
        Arc, Condvar, Mutex,
        atomic::{AtomicU64, Ordering},
        mpsc::{Receiver, SyncSender, sync_channel},
    },
    thread,
    time::Duration,
};

// This is deliberately not a port of math/rand's global state. The source
// proof requires each sampled value and its resulting reply to stay private.
// Go's Intn range is preserved with real entropy-seeded native sampling.
struct Sampler {
    seed: RandomState,
    sequence: u64,
}

impl Sampler {
    fn new() -> Self {
        Self { seed: RandomState::new(), sequence: 0 }
    }

    fn below(&mut self, n: u64) -> u64 {
        assert!(n > 0);
        let skip = n.wrapping_neg() % n;
        loop {
            self.sequence = self.sequence.wrapping_add(1);
            let word = self.seed.hash_one(self.sequence);
            if word >= skip {
                return word % n;
            }
        }
    }
}

struct Read {
    key: i64,
    reply: SyncSender<i64>,
}

struct WriteRequest {
    key: i64,
    value: i64,
    reply: SyncSender<bool>,
}

enum Request {
    Read(Read),
    Write(WriteRequest),
}

// These are queues of *blocked senders*, not var-capacity Go channels.
// There is only one outstanding request per source worker, and neither
// source lane's sender can run past receive/reply until its own reply
// rendezvous completes. The only consumer is the actor's select.
#[derive(Default)]
struct Waiters {
    readers: VecDeque<Read>,
    writers: VecDeque<WriteRequest>,
}

#[derive(Default)]
struct Lanes {
    waiting: Mutex<Waiters>,
    ready: Condvar,
}

fn private_reply<T>() -> (SyncSender<T>, Receiver<T>) {
    sync_channel(0)
}

impl Lanes {
    fn enqueue_read(&self, request: Read) {
        self.waiting.lock().expect("read rendezvous").readers.push_back(request);
        self.ready.notify_one();
    }

    fn enqueue_write(&self, request: WriteRequest) {
        self.waiting.lock().expect("write rendezvous").writers.push_back(request);
        self.ready.notify_one();
    }

    fn receive(&self, selector: &mut Sampler) -> Request {
        let mut waiting = self.waiting.lock().expect("select rendezvous");
        loop {
            let take_read = match (waiting.readers.is_empty(), waiting.writers.is_empty()) {
                (true, true) => {
                    waiting = self.ready.wait(waiting).expect("waiting for a request");
                    continue;
                }
                (false, true) => true,
                (true, false) => false,
                (false, false) => selector.below(2) == 0,
            };
            return if take_read {
                Request::Read(waiting.readers.pop_front().expect("ready read sender"))
            } else {
                Request::Write(waiting.writers.pop_front().expect("ready write sender"))
            };
        }
    }

    fn read_once(&self, key: i64, completed: &AtomicU64) {
        let (tx, rx) = private_reply();
        self.enqueue_read(Read { key, reply: tx });
        let _ = rx.recv().expect("private read reply");
        completed.fetch_add(1, Ordering::SeqCst);
    }

    fn write_once(&self, key: i64, value: i64, completed: &AtomicU64) {
        let (tx, rx) = private_reply();
        self.enqueue_write(WriteRequest {key, value, reply: tx});
        let _ = rx.recv().expect("private write reply");
        completed.fetch_add(1, Ordering::SeqCst);
    }
}

struct Owner(HashMap<i64, i64>);

impl Owner {
    fn step(&mut self, lanes: &Lanes, selector: &mut Sampler) {
        match lanes.receive(selector) {
            Request::Read(r) => {
                let value = *self.0.get(&r.key).unwrap_or(&0);
                r.reply.send(value).expect("read client receives its reply");
            }
            Request::Write(w) => {
                self.0.insert(w.key, w.value);
                w.reply.send(true).expect("write client receives its acknowledgement");
            }
        }
    }
}

fn detached(work: impl FnOnce() + Send + 'static) {
    let worker = thread::Builder::new()
        .stack_size(128 * 1024)
        .spawn(work)
        .expect("private stateful worker thread");
    // This is an ordinary g_main command. Returning from main must not
    // wait for, cancel while still observable, or drain active workers.
    drop(worker);
}

pub(crate) struct Command {
    lanes: Arc<Lanes>,
    reads: Arc<AtomicU64>,
    writes: Arc<AtomicU64>,
}

impl Command {
    pub(crate) fn start() -> Self {
        let lanes = Arc::new(Lanes::default());
        let mailbox = Arc::clone(&lanes);
        detached(move || {
            let mut owner = Owner(HashMap::new());
            let mut selector = Sampler::new();
            loop {
                owner.step(&mailbox, &mut selector);
            }
        });
        Self {
            lanes,
            reads: Arc::new(AtomicU64::new(0)),
            writes: Arc::new(AtomicU64::new(0)),
        }
    }

    pub(crate) fn start_readers(&self, workers: usize, keys: u64, nanos: u64) {
        for _ in 0..workers {
            let lanes = Arc::clone(&self.lanes);
            let completed = Arc::clone(&self.reads);
            detached(move || {
                let mut rng = Sampler::new();
                loop {
                    let key = rng.below(keys) as i64;
                    lanes.read_once(key, &completed);
                    thread::sleep(Duration::from_nanos(nanos));
                }
            });
        }
    }

    pub(crate) fn start_writers(
        &self, workers: usize, keys: u64, values: u64, nanos: u64, value_first: bool,
    ) {
        for _ in 0..workers {
            let lanes = Arc::clone(&self.lanes);
            let completed = Arc::clone(&self.writes);
            detached(move || {
                let mut rng = Sampler::new();
                loop {
                    let (key, value) = if value_first {
                        let value = rng.below(values) as i64;
                        let key = rng.below(keys) as i64;
                        (key, value)
                    } else {
                        let key = rng.below(keys) as i64;
                        let value = rng.below(values) as i64;
                        (key, value)
                    };
                    lanes.write_once(key, value, &completed);
                    thread::sleep(Duration::from_nanos(nanos));
                }
            });
        }
    }

    fn count_line(&self, label: &[u8], reads: bool) -> Vec<u8> {
        // Like Go, each argument is evaluated before the print, and the
        // two snapshots are separate rather than one artificial joint load.
        let counter = if reads { &self.reads } else { &self.writes };
        let count = counter.load(Ordering::SeqCst);
        let mut data = Vec::with_capacity(label.len() + 22);
        data.extend_from_slice(label);
        // Println always separates operands, even an empty string.
        data.push(b' ');
        write!(&mut data, "{count}\n").expect("write private log line");
        data
    }

    pub(crate) fn print_count(&self, label: &[u8], reads: bool) {
        let data = self.count_line(label, reads);
        let mut stdout = io::stdout().lock();
        let _ = stdout.write_all(&data);
        let _ = stdout.flush();
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    // Queued, selected and replied are distinct. Neither worker increments
    // when admitted or selected but not yet handed its own reply.
    #[test]
    fn completion_is_after_own_reply() {
        let lanes = Lanes::default();
        let reads = AtomicU64::new(0);
        let writes = AtomicU64::new(0);
        let mut selector = Sampler::new();
        let (initial, second) = thread::scope(|scope| {
            scope.spawn(|| lanes.read_once(7, &reads));
            scope.spawn(|| lanes.write_once(8, 92, &writes));
            let first = lanes.receive(&mut selector);
            let initial = (reads.load(Ordering::SeqCst), writes.load(Ordering::SeqCst));
            let second = match first {
                Request::Read(r) => {
                    assert_eq!(r.key, 7);
                    r.reply.send(31).unwrap();
                    let Request::Write(w) = lanes.receive(&mut selector) else {panic!("lost writer")};
                    assert_eq!((w.key, w.value), (8, 92));
                    let blocked = writes.load(Ordering::SeqCst);
                    w.reply.send(true).unwrap();
                    blocked
                }
                Request::Write(w) => {
                    assert_eq!((w.key, w.value), (8, 92));
                    w.reply.send(true).unwrap();
                    let Request::Read(r) = lanes.receive(&mut selector) else {panic!("lost reader")};
                    assert_eq!(r.key, 7);
                    let blocked = reads.load(Ordering::SeqCst);
                    r.reply.send(31).unwrap();
                    blocked
                }
            };
            (initial, second)
        });
        // Assert only after both handoffs, so an intentional eager-increment
        // mutant fails the assertion rather than parking a test scope.
        assert_eq!(initial, (0, 0));
        assert_eq!(second, 0);
        assert_eq!(reads.load(Ordering::SeqCst), 1);
        assert_eq!(writes.load(Ordering::SeqCst), 1);
    }

    #[test]
    fn dequeues_fifo_in_each_ready_lane() {
        let lanes = Lanes::default();
        let mut selector = Sampler::new();
        // Both lanes are ready. Cross-lane order is intentionally
        // unconstrained, but the ordinal sequence within each is not.
        let mut read_receivers = Vec::new();
        let mut write_receivers = Vec::new();
        for (r, w, value) in [(7, 92, 61), (19, 18, 41), (2, 43, 12)] {
            let (tx, rx) = private_reply();
            lanes.enqueue_read(Read {key: r, reply: tx});
            read_receivers.push(rx);
            let (tx, rx) = private_reply();
            lanes.enqueue_write(WriteRequest {key: w, value, reply: tx});
            write_receivers.push(rx);
        }
        let mut reads = Vec::new();
        let mut writes = Vec::new();
        for _ in 0..6 {
            match lanes.receive(&mut selector) {
                Request::Read(r) => reads.push(r.key),
                Request::Write(w) => writes.push((w.key, w.value)),
            }
        }
        assert_eq!(reads.as_slice(), &[7, 19, 2]);
        assert_eq!(writes.as_slice(), &[(92, 61), (18, 41), (43, 12)]);
    }

    #[test]
    fn owner_cannot_step_past_withheld_reply() {
        use std::{
            sync::mpsc::{RecvTimeoutError, TrySendError, channel},
            time::Instant,
        };
        let lanes = Arc::new(Lanes::default());
        let (first_tx, first_rx) = private_reply();
        let (second_tx, second_rx) = private_reply();
        // Deterministic capacity-0 observation through the same constructor
        // used by both production workers. No receiver is waiting yet.
        assert!(matches!(first_tx.try_send(true), Err(TrySendError::Full(true))));
        lanes.enqueue_write(WriteRequest {key: 7, value: 41, reply: first_tx});
        lanes.enqueue_write(WriteRequest {key: 7, value: 89, reply: second_tx});
        let (done_tx, done_rx) = channel();
        let actor_lanes = Arc::clone(&lanes);
        let actor = thread::spawn(move || {
            let mut owner = Owner(HashMap::new());
            let mut selector = Sampler::new();
            owner.step(&actor_lanes, &mut selector);
            done_tx.send(1).unwrap();
            owner.step(&actor_lanes, &mut selector);
            done_tx.send(2).unwrap();
            owner.0
        });
        let enough = Duration::from_secs(2);
        let begun = Instant::now();
        // Observe actual dequeue first. Merely observing no response from
        // an actor which may never have been scheduled would be vacuous.
        loop {
            let waiting = lanes.waiting.lock().unwrap().writers.len();
            if waiting == 1 {
                break;
            }
            assert_eq!(waiting, 2, "actor consumed the second request before first reply");
            assert!(begun.elapsed() < enough, "actor did not dequeue first request");
            thread::yield_now();
        }
        assert_eq!(done_rx.recv_timeout(Duration::from_millis(40)), Err(RecvTimeoutError::Timeout));
        assert_eq!(lanes.waiting.lock().unwrap().writers.len(), 1);
        // Now allow the withheld handoff, and require actual forward progress.
        assert!(first_rx.recv_timeout(enough).unwrap());
        assert_eq!(done_rx.recv_timeout(enough).unwrap(), 1);
        assert!(second_rx.recv_timeout(enough).unwrap());
        assert_eq!(done_rx.recv_timeout(enough).unwrap(), 2);
        assert_eq!(actor.join().unwrap().get(&7), Some(&89));
    }

    #[test]
    fn formats_current_distinct_counter_values() {
        let command = Command {
            lanes: Arc::new(Lanes::default()),
            reads: Arc::new(AtomicU64::new(7)),
            writes: Arc::new(AtomicU64::new(19)),
        };
        assert_eq!(command.count_line(b"raw\xff:", true).as_slice(), b"raw\xff: 7\n");
        assert_eq!(command.count_line(b"", false).as_slice(), b" 19\n");
        command.reads.fetch_add(24, Ordering::SeqCst);
        assert_eq!(command.count_line(b"reads:", true).as_slice(), b"reads: 31\n");
        assert_eq!(command.count_line(b"writes:", false).as_slice(), b"writes: 19\n");
    }

    #[test]
    fn map_state_and_reply_identity() {
        let lanes = Lanes::default();
        let mut owner = Owner(HashMap::new());
        let mut selector = Sampler::new();
        for (key, replacement, expected) in [(7,None,0),(7,Some(41),0),(2,None,0),
            (2,Some(22),0),(7,None,41),(7,Some(63),0),(2,None,22),(7,None,63)] {
            if let Some(value) = replacement {
                let (tx, rx) = sync_channel(0);
                lanes.enqueue_write(WriteRequest { key, value, reply: tx });
                thread::scope(|s| {
                    let client = s.spawn(move || rx.recv().unwrap());
                    owner.step(&lanes, &mut selector);
                    assert!(client.join().unwrap());
                });
            } else {
                let (tx, rx) = sync_channel(0);
                lanes.enqueue_read(Read {key, reply: tx});
                thread::scope(|s| {
                    let client = s.spawn(move || rx.recv().unwrap());
                    owner.step(&lanes, &mut selector);
                    assert_eq!(client.join().unwrap(), expected);
                });
            }
        }
        // Two same-lane queued senders must not pick up one another's reply.
        let (a_tx,a_rx) = sync_channel(0);
        let (b_tx,b_rx) = sync_channel(0);
        lanes.enqueue_read(Read {key:7,reply:a_tx});
        lanes.enqueue_read(Read {key:2,reply:b_tx});
        thread::scope(|s| {
            let a = s.spawn(move || a_rx.recv().unwrap());
            let b = s.spawn(move || b_rx.recv().unwrap());
            owner.step(&lanes, &mut selector);
            owner.step(&lanes, &mut selector);
            assert_eq!((a.join().unwrap(), b.join().unwrap()),(63,22));
        });
    }
}
