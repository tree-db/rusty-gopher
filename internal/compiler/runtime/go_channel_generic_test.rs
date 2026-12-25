#[path = "go_channel_generic.rs"]
mod go_channel;
use go_channel::Chan;
use std::panic::{catch_unwind, AssertUnwindSafe};
use std::sync::mpsc;
use std::thread;
use std::time::{Duration, Instant};

fn until(mut condition: impl FnMut() -> bool) {
    let deadline = Instant::now() + Duration::from_secs(3);
    while !condition() {
        assert!(Instant::now() < deadline, "channel operation did not enter waiting state");
        thread::yield_now();
    }
}

#[test]
fn channel_headers_zero_size_and_buffered_drain() {
    let nil = Chan::<[u8;0]>::default();
    assert!(nil.is_nil());
    assert_eq!((nil.len(), nil.cap()), (0,0));
    assert!(nil.same(&Chan::default()));
    let z = Chan::<[u8;0]>::make(2);
    assert!(!z.is_nil());
    assert!(z.same(&z.clone()));
    assert!(!z.same(&Chan::make(2)));
    z.send([]);
    z.send([]);
    assert_eq!((z.len(), z.cap()), (2,2));
    assert_eq!(z.recv(), ([],true));
    z.close();
    assert_eq!((z.len(), z.cap()), (1,2));
    assert_eq!(z.recv(), ([],true));
    assert_eq!(z.recv(), ([],false));
    assert_eq!((z.len(), z.cap()), (0,2));

    let q = Chan::<i64>::make(3);
    let alias = q.clone();
    q.send(41);
    alias.send(42);
    alias.close();
    assert_eq!((q.len(), q.cap()), (2,3));
    assert_eq!(q.recv(), (41,true));
    assert_eq!(alias.recv(), (42,true));
    assert_eq!(q.recv(), (0,false));
    let mut zero_calls = 0;
    q.recv_with(|| { zero_calls += 1; 0 });
    assert_eq!(zero_calls, 1);
    let live=Chan::<i64>::make(1);
    live.send(9);
    assert_eq!(live.recv_with(|| { zero_calls += 1; 0 }), (9,true));
    assert_eq!(zero_calls, 1);
    assert!(catch_unwind(AssertUnwindSafe(|| q.close())).is_err());
    assert!(catch_unwind(AssertUnwindSafe(|| q.send(3))).is_err());
    assert!(catch_unwind(AssertUnwindSafe(|| nil.close())).is_err());
    assert!(catch_unwind(|| Chan::<i64>::make(-1)).is_err());
}

#[test]
fn synchronous_channel_send_waits_for_actual_receive() {
    let q = Chan::<i64>::make(0);
    let producer = q.clone();
    let (signal,done)=mpsc::channel();
    let join=thread::spawn(move || { producer.send(73); signal.send(()).unwrap(); });
    until(|| q.waiting_counts().0==1);
    assert!(done.try_recv().is_err());
    assert_eq!((q.len(),q.cap()),(0,0));
    assert_eq!(q.recv(),(73,true));
    done.recv_timeout(Duration::from_secs(3)).unwrap();
    join.join().unwrap();
}

#[test]
fn full_buffer_send_waits_for_space() {
    let q=Chan::<i64>::make(1);
    q.send(1);
    let producer=q.clone();
    let (signal,done)=mpsc::channel();
    let join=thread::spawn(move || { producer.send(2); signal.send(()).unwrap(); });
    until(|| q.waiting_counts().1==1);
    assert!(done.try_recv().is_err());
    assert_eq!(q.len(),1);
    assert_eq!(q.recv(),(1,true));
    done.recv_timeout(Duration::from_secs(3)).unwrap();
    join.join().unwrap();
    assert_eq!(q.recv(),(2,true));
}

#[test]
fn close_wakes_unpaired_send_and_empty_receive() {
    let q=Chan::<i64>::make(0);
    let producer=q.clone();
    let (signal,done)=mpsc::channel();
    let join=thread::spawn(move || {
        let failed=catch_unwind(AssertUnwindSafe(||producer.send(7))).is_err();
        signal.send(failed).unwrap();
    });
    until(|| q.waiting_counts().0==1);
    q.close();
    assert!(done.recv_timeout(Duration::from_secs(3)).unwrap());
    join.join().unwrap();
    assert_eq!(q.recv(),(0,false));

    let q=Chan::<i64>::make(1);
    let receiver=q.clone();
    let (signal,done)=mpsc::channel();
    let join=thread::spawn(move ||signal.send(receiver.recv()).unwrap());
    until(|| q.waiting_counts().2==1);
    q.close();
    assert_eq!(done.recv_timeout(Duration::from_secs(3)).unwrap(),(0,false));
    join.join().unwrap();
}
